package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	htmlrenderer "github.com/yuin/goldmark/renderer/html"
)

type page struct {
	Root        string
	MountPrefix string
	Path        string
	URL         string
	Route       string
	Tabs        int
	State       string
}
type status struct {
	RootRegistration bool
	FolderRemoval    bool
	GroupRemoval     bool
	Blocked          []string
	Mounts           []savedMount
	PID              int
	Port             int
	ExitOnClose      bool
	Idle             string
	Pages            []page
}
type mount struct {
	Dir    string
	Prefix string
	Root   *os.Root
}
type subscriber struct {
	route   string
	updates chan uint64
	pages   chan struct{}
	removed chan struct{}
	revoked bool
}
type server struct {
	mu         sync.Mutex
	cfg        config
	pages      map[string]page
	mounts     []mount
	blocked    []string
	clients    map[*subscriber]bool
	revision   uint64
	epoch      string
	lastActive time.Time
	stop       chan struct{}
	stopOnce   sync.Once
}

func newServer(cfg config) *server {
	return &server{cfg: cfg, pages: map[string]page{}, clients: map[*subscriber]bool{}, epoch: fmt.Sprint(time.Now().UnixNano()), lastActive: time.Now(), stop: make(chan struct{})}
}
func (s *server) shutdown() { s.stopOnce.Do(func() { close(s.stop) }) }
func (s *server) closeRoots() {
	for _, m := range s.mounts {
		_ = m.Root.Close()
	}
}
func runDaemon(dir string, cfg config, restore string) error {
	s := newServer(cfg)
	defer s.closeRoots()
	if restore != "" {
		if err := s.restoreSession(restore); err != nil {
			return err
		}
	}
	listener, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", cfg.Port))
	if err != nil {
		return err
	}
	defer listener.Close()
	socket := filepath.Join(dir, "control.sock")
	// TCP binding succeeds before stale socket cleanup: another daemon cannot be replaced.
	if err := os.Remove(socket); err != nil && !os.IsNotExist(err) {
		return err
	}
	control, err := net.Listen("unix", socket)
	if err != nil {
		return err
	}
	defer control.Close()
	if err := os.Chmod(socket, 0600); err != nil {
		return err
	}
	web := &http.Server{Handler: http.HandlerFunc(s.serveHTTP), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	admin := &http.Server{Handler: http.HandlerFunc(s.controlHTTP), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 5 * time.Second}
	failures := make(chan error, 2)
	go func() { failures <- web.Serve(listener) }()
	go func() { failures <- admin.Serve(control) }()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signals)
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-s.stop:
			return closeServers(web, admin)
		case <-signals:
			s.shutdown()
			return closeServers(web, admin)
		case err := <-failures:
			s.shutdown()
			_ = closeServers(web, admin)
			return err
		case now := <-ticker.C:
			s.mu.Lock()
			expired := s.cfg.ExitOnClose && len(s.clients) == 0 && now.Sub(s.lastActive) >= s.cfg.Idle
			s.mu.Unlock()
			if expired {
				s.shutdown()
			}
		}
	}
}
func closeServers(servers ...*http.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for _, s := range servers {
		_ = s.Shutdown(ctx)
		_ = s.Close()
	}
	return nil
}
func (s *server) register(req registration) (page, error) {
	info, err := os.Stat(req.Path)
	if err != nil {
		return page{}, err
	}
	if !filepath.IsAbs(req.Path) || !info.Mode().IsRegular() || !previewFile(req.Path) {
		return page{}, fmt.Errorf("HTML / Markdown / JSON / CSV の絶対パスが必要です")
	}
	rootDir := req.Root
	if rootDir == "" {
		rootDir = filepath.Dir(req.Path)
	}
	if !filepath.IsAbs(rootDir) {
		return page{}, fmt.Errorf("公開ディレクトリの絶対パスが必要です")
	}
	if _, ok := relativeWithin(rootDir, req.Path); !ok {
		return page{}, fmt.Errorf("公開範囲外のファイルです")
	}
	if req.Prefix != "" && (!strings.HasPrefix(req.Prefix, "/") || !strings.HasSuffix(req.Prefix, "/") || req.Prefix == "/" || strings.HasPrefix(req.Prefix, "/__serve/")) {
		return page{}, fmt.Errorf("公開先が不正です")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var selected *mount
	for i := range s.mounts {
		m := &s.mounts[i]
		if req.Prefix != "" {
			if m.Prefix == req.Prefix {
				if m.Dir != rootDir {
					return page{}, fmt.Errorf("公開先 %s は別のディレクトリが使用中です", req.Prefix)
				}
				selected = m
				break
			}
		} else if _, ok := relativeWithin(m.Dir, rootDir); ok && (selected == nil || len(m.Dir) > len(selected.Dir)) {
			selected = m
		}
	}
	if req.Prefix == "" {
		for _, p := range s.pages {
			if p.Path == req.Path {
				if req.ExitOnClose {
					s.cfg.ExitOnClose = true
				}
				s.lastActive = time.Now()
				return p, nil
			}
		}
	}
	if selected == nil {
		prefix := req.Prefix
		if prefix == "" {
			prefix = "/"
			used := func(candidate string) bool {
				for _, m := range s.mounts {
					if m.Prefix == candidate {
						return true
					}
				}
				return false
			}
			if used(prefix) {
				for n := 2; ; n++ {
					prefix = fmt.Sprintf("/%d/", n)
					if !used(prefix) {
						break
					}
				}
			}
		}
		root, err := os.OpenRoot(rootDir)
		if err != nil {
			return page{}, err
		}
		s.mounts = append(s.mounts, mount{Dir: rootDir, Prefix: prefix, Root: root})
		selected = &s.mounts[len(s.mounts)-1]
	}
	rel, _ := filepath.Rel(selected.Dir, req.Path)
	route := selected.Prefix + filepath.ToSlash(rel)
	if req.Route != "" {
		if req.Route != selected.Prefix {
			return page{}, fmt.Errorf("公開先とルートが一致しません")
		}
	}
	if existing, ok := s.pages[route]; ok && existing.Path != req.Path {
		return page{}, fmt.Errorf("公開先 %s は別のファイルが使用中です", route)
	}
	p := page{Path: req.Path, Root: selected.Dir, MountPrefix: selected.Prefix, Route: route, URL: fmt.Sprintf("http://localhost:%d%s", s.cfg.Port, (&url.URL{Path: route}).EscapedPath())}
	s.pages[route] = p
	allowed := s.blocked[:0]
	for _, prefix := range s.blocked {
		if !blockedRoute(route, prefix) {
			allowed = append(allowed, prefix)
		}
	}
	s.blocked = allowed
	if req.ExitOnClose {
		s.cfg.ExitOnClose = true
	}
	s.lastActive = time.Now()
	for c := range s.clients {
		select {
		case c.pages <- struct{}{}:
		default:
		}
	}
	return p, nil
}

type navigationPage struct {
	Name string
	URL  string
}

func (s *server) navigationPages() []navigationPage {
	s.mu.Lock()
	defer s.mu.Unlock()
	pages := make([]navigationPage, 0, len(s.pages))
	for _, p := range s.pages {
		pages = append(pages, navigationPage{
			Name: filepath.Base(p.Path),
			URL:  (&url.URL{Path: p.Route}).EscapedPath(),
		})
	}
	sort.Slice(pages, func(i, j int) bool { return pages[i].URL < pages[j].URL })
	return pages
}
func (s *server) snapshot() status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshotLocked()
}
func (s *server) snapshotLocked() status {
	result := status{RootRegistration: true, FolderRemoval: true, GroupRemoval: true, Blocked: append([]string{}, s.blocked...), PID: os.Getpid(), Port: s.cfg.Port, ExitOnClose: s.cfg.ExitOnClose, Idle: s.cfg.Idle.String()}
	for _, m := range s.mounts {
		result.Mounts = append(result.Mounts, savedMount{Dir: m.Dir, Prefix: m.Prefix})
	}
	for _, p := range s.pages {
		p.State = "公開中"
		if _, err := os.Stat(p.Path); err != nil {
			p.State = "読み込み不可"
		}
		for c := range s.clients {
			if c.route == p.Route {
				p.Tabs++
			}
		}
		result.Pages = append(result.Pages, p)
	}
	sort.Slice(result.Pages, func(i, j int) bool { return result.Pages[i].Route < result.Pages[j].Route })
	return result
}
func (s *server) controlHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == "GET" && r.URL.Path == "/status":
		writeJSON(w, s.snapshot())
	case r.Method == "POST" && r.URL.Path == "/register":
		var req registration
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		p, err := s.register(req)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, p)
	case r.Method == "POST" && r.URL.Path == "/remove":
		var req folderRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if req.ID != "" {
			result, err := s.removeGroup(req.ID)
			if err != nil {
				http.Error(w, err.Error(), 404)
				return
			}
			writeJSON(w, result)
			return
		}
		prefix, err := normalizeFolder(req.Prefix)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, s.removeFolder(prefix))
	case r.Method == "POST" && r.URL.Path == "/reload":
		s.pruneMissing()
		s.mu.Lock()
		s.revision++
		for c := range s.clients {
			if c.revoked {
				continue
			}
			select {
			case c.updates <- s.revision:
			default:
			}
		}
		s.mu.Unlock()
		writeJSON(w, struct{}{})
	case r.Method == "POST" && r.URL.Path == "/stop":
		writeJSON(w, struct{}{})
		s.shutdown()
	default:
		http.NotFound(w, r)
	}
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
func (s *server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	// Reject alternate Host values, including DNS rebinding to loopback.
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil || (host != "localhost" && host != "127.0.0.1") {
		http.Error(w, "localhost からアクセスしてください", 403)
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		http.Error(w, "GET / HEAD only", 405)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Path == "/" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeContent(w, r, "portal.html", time.Time{}, bytes.NewReader(inject(portalHTML)))
		return
	}
	if r.URL.Path == "/__serve/events" {
		s.events(w, r)
		return
	}
	if r.URL.Path == "/__serve/pages" {
		writeJSON(w, s.navigationPages())
		return
	}
	if strings.HasPrefix(r.URL.Path, "/__serve/") {
		http.NotFound(w, r)
		return
	}
	s.mu.Lock()
	for _, prefix := range s.blocked {
		if blockedRoute(r.URL.Path, prefix) {
			s.mu.Unlock()
			http.NotFound(w, r)
			return
		}
	}
	if _, fileAlias := s.pages[r.URL.Path]; !fileAlias {
		prefix := strings.TrimRight(r.URL.Path, "/") + "/"
		var contents []page
		for route, p := range s.pages {
			if strings.HasPrefix(route, prefix) {
				contents = append(contents, p)
			}
		}
		if len(contents) > 0 {
			s.mu.Unlock()
			if r.URL.Path != prefix {
				target := *r.URL
				target.Path = prefix
				target.RawPath = ""
				http.Redirect(w, r, target.String(), http.StatusPermanentRedirect)
				return
			}
			serveFolderIndex(w, r, prefix, contents)
			return
		}
	}
	// Longest prefix wins, so /2/ cannot fall back to the first directory.
	var selected *mount
	for i := range s.mounts {
		m := &s.mounts[i]
		if strings.HasPrefix(r.URL.Path, m.Prefix) && (selected == nil || len(m.Prefix) > len(selected.Prefix)) {
			selected = m
		}
	}
	var root *os.Root
	var name string
	if selected != nil {
		root = selected.Root
		name = strings.TrimPrefix(r.URL.Path, selected.Prefix)
		if p, ok := s.pages[r.URL.Path]; ok {
			if p.Root != "" {
				for i := range s.mounts {
					m := &s.mounts[i]
					if m.Dir == p.Root && m.Prefix == p.MountPrefix {
						root = m.Root
						name, _ = filepath.Rel(m.Dir, p.Path)
						name = filepath.ToSlash(name)
						break
					}
				}
			} else {
				name, _ = filepath.Rel(selected.Dir, p.Path)
				name = filepath.ToSlash(name)
			}
		}
	}
	s.mu.Unlock()
	if root == nil || !fs.ValidPath(name) {
		http.NotFound(w, r)
		return
	}
	file, err := root.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	ext := strings.ToLower(path.Ext(name))
	if ext == ".json" || ext == ".csv" {
		serveDataViewer(w, r, file, info, name)
		return
	}
	if ext != ".html" && ext != ".htm" && ext != ".md" && ext != ".markdown" {
		http.ServeContent(w, r, name, info.ModTime(), file)
		return
	}
	var buf bytes.Buffer
	if _, err = buf.ReadFrom(file); err != nil {
		http.Error(w, "読み込みに失敗しました", 500)
		return
	}
	data := buf.Bytes()
	if ext == ".md" || ext == ".markdown" {
		var out bytes.Buffer
		md := goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithParserOptions(parser.WithAutoHeadingID()), goldmark.WithRendererOptions(htmlrenderer.WithUnsafe()))
		if err := md.Convert(data, &out); err != nil {
			http.Error(w, "Markdown の変換に失敗しました", 500)
			return
		}
		data = []byte("<!doctype html><html><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>" + html.EscapeString(path.Base(name)) + "</title><style>" + markdownCSS + "</style></head><body><main>" + out.String() + "</main></body></html>")
	}
	data = inject(data)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}
func inject(data []byte) []byte {
	lower := bytes.ToLower(data)
	pos := bytes.Index(lower, []byte("</head>"))
	if pos < 0 {
		pos = bytes.Index(lower, []byte("</body>"))
	}
	if pos < 0 {
		pos = len(data)
	}
	result := make([]byte, 0, len(data)+len(clientScript))
	result = append(result, data[:pos]...)
	result = append(result, clientScript...)
	return append(result, data[pos:]...)
}
func (s *server) events(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "GET only", 405)
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
		http.Error(w, "origin mismatch", 403)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "stream unavailable", 500)
		return
	}
	route := r.URL.Query().Get("page")
	if decoded, err := url.PathUnescape(route); err == nil {
		route = decoded
	}
	c := &subscriber{route: route, updates: make(chan uint64, 1), pages: make(chan struct{}, 1), removed: make(chan struct{}, 1)}
	s.mu.Lock()
	for _, prefix := range s.blocked {
		if blockedRoute(route, prefix) {
			c.removed <- struct{}{}
			break
		}
	}
	s.clients[c] = true
	revision := s.revision
	s.mu.Unlock()
	defer func() { s.mu.Lock(); delete(s.clients, c); s.lastActive = time.Now(); s.mu.Unlock() }()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	select {
	case <-c.removed:
		_, _ = fmt.Fprint(w, "event: removed\ndata: {}\n\n")
		flusher.Flush()
		return
	default:
	}
	if _, err := fmt.Fprintf(w, "event: revision\ndata: %s:%d\n\n", s.epoch, revision); err != nil {
		return
	}
	flusher.Flush()
	heartbeat := time.NewTicker(10 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-s.stop:
			return
		case <-c.removed:
			_, _ = fmt.Fprint(w, "event: removed\ndata: {}\n\n")
			flusher.Flush()
			return
		case <-c.pages:
			if _, err := fmt.Fprint(w, "event: pages\ndata: {}\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case version := <-c.updates:
			if _, err := fmt.Fprintf(w, "event: revision\ndata: %s:%d\n\n", s.epoch, version); err != nil {
				return
			}
			flusher.Flush()
		case <-heartbeat.C:
			if _, err := fmt.Fprint(w, ": heartbeat\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

const markdownCSS = `:root{color-scheme:light dark}body{font:16px/1.75 system-ui,sans-serif;margin:0;padding:32px 24px}main{max-width:880px;margin:auto}pre{padding:16px;overflow:auto;background:light-dark(#f3f4f6,#20242a);border-radius:8px}code{font-family:ui-monospace,monospace}img{max-width:100%}table{border-collapse:collapse}th,td{border:1px solid #888;padding:6px 12px}blockquote{border-left:4px solid #888;margin-left:0;padding-left:16px}a{color:light-dark(#0969da,#79b8ff)}`
