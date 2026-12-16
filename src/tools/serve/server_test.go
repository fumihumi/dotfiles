package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}
func registerFile(t *testing.T, s *server, p string) page {
	t.Helper()
	result, err := s.register(registration{Path: p})
	if err != nil {
		t.Fatal(err)
	}
	return result
}
func request(s *server, method, target string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, nil)
	r.Host = "localhost:8787"
	w := httptest.NewRecorder()
	s.serveHTTP(w, r)
	return w
}

func TestServingAndMounts(t *testing.T) {
	s := newServer(config{Port: 8787, Idle: time.Second})
	defer s.closeRoots()
	first, second := t.TempDir(), t.TempDir()
	a := registerFile(t, s, fixture(t, first, "a.html", `<!doctype html><html><head></head><body><script src="app.js"></script>first</body></html>`))
	fixture(t, first, "app.js", `window.works=true;`)
	b := registerFile(t, s, fixture(t, second, "a.html", "second"))
	if a.Route != "/a.html" || b.Route != "/2/a.html" {
		t.Fatalf("unexpected routes: %s %s", a.Route, b.Route)
	}
	again := registerFile(t, s, a.Path)
	if again.URL != a.URL || len(s.pages) != 2 {
		t.Fatal("duplicate registration")
	}
	for _, tt := range []struct{ path, body string }{{"/a.html", "first"}, {"/app.js", "window.works=true"}, {"/2/a.html", "second"}} {
		w := request(s, "GET", tt.path)
		if w.Code != 200 || !strings.Contains(w.Body.String(), tt.body) {
			t.Fatalf("%s: %d %s", tt.path, w.Code, w.Body)
		}
	}
	w := request(s, "GET", "/a.html")
	if !strings.Contains(w.Body.String(), "EventSource") || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing reload or cache policy")
	}
	fixture(t, first, "a.html", "updated")
	if got := request(s, "GET", "/a.html").Body.String(); !strings.Contains(got, "updated") {
		t.Fatal("file was cached")
	}
	markdown := registerFile(t, s, fixture(t, first, "日本語 space.md", "# Hello\n\n| A | B |\n|---|---|\n| 1 | 2 |\n\n<script>window.markdown=true;</script>"))
	w = request(s, "GET", markdown.URL)
	for _, want := range []string{`<h1 id="hello">Hello</h1>`, "<table>", "window.markdown=true", "EventSource"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("missing %q: %s", want, w.Body)
		}
	}
	if err := os.Remove(b.Path); err != nil {
		t.Fatal(err)
	}
	if got := s.snapshot().Pages[0].State; got != "読み込み不可" {
		t.Fatalf("missing file status: %s", got)
	}
}

func TestConfinement(t *testing.T) {
	s := newServer(config{Port: 8787})
	defer s.closeRoots()
	dir := t.TempDir()
	registerFile(t, s, fixture(t, dir, "a.html", "ok"))
	outside := fixture(t, t.TempDir(), "outside.txt", "outside")
	if err := os.Symlink(outside, filepath.Join(dir, "escape.txt")); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"/escape.txt", "/../outside.txt", "/%2e%2e/outside.txt", "/nested/", "/__serve/status"} {
		if got := request(s, "GET", target).Code; got != 404 {
			t.Fatalf("%s: %d", target, got)
		}
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "http://untrusted.example:8787/a.html", nil)
	s.serveHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("unexpected Host accepted")
	}
	if got := request(s, "POST", "/a.html").Code; got != 405 {
		t.Fatalf("POST: %d", got)
	}
}

func TestPortal(t *testing.T) {
	s := newServer(config{Port: 8787})
	defer s.closeRoots()
	check := func() {
		t.Helper()
		w := request(s, "GET", "/")
		if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "text/html; charset=utf-8" {
			t.Fatalf("portal response: %d %v", w.Code, w.Header())
		}
		for _, want := range []string{"data-serve-portal", "ページを選択してください", "__serve-sidebar", "EventSource"} {
			if !strings.Contains(w.Body.String(), want) {
				t.Fatalf("portal missing %q", want)
			}
		}
		if strings.Contains(w.Body.String(), "file-was-opened") || w.Header().Get("Location") != "" {
			t.Fatal("portal opened a registered file")
		}
	}
	check()
	dir := t.TempDir()
	p := registerFile(t, s, fixture(t, dir, "index.html", "file-was-opened"))
	check()
	if got := request(s, "GET", p.Route); !strings.Contains(got.Body.String(), "file-was-opened") {
		t.Fatal("index.html is no longer accessible by its URL")
	}
	if w := request(s, "HEAD", "/"); w.Code != http.StatusOK || w.Body.Len() != 0 {
		t.Fatalf("portal HEAD: %d %s", w.Code, w.Body)
	}
	if len(s.snapshot().Pages) != 1 {
		t.Fatal("portal changed registered files")
	}
}

func TestNavigationPages(t *testing.T) {
	s := newServer(config{Port: 8787})
	defer s.closeRoots()
	first, second := t.TempDir(), t.TempDir()
	registerFile(t, s, fixture(t, first, "日本語 space.html", "first"))
	registerFile(t, s, fixture(t, second, "日本語 space.html", "second"))
	w := request(s, "GET", "/__serve/pages")
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("navigation response: %d %v", w.Code, w.Header())
	}
	var pages []navigationPage
	if err := json.Unmarshal(w.Body.Bytes(), &pages); err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 || pages[0].URL == pages[1].URL {
		t.Fatalf("same-name pages were lost: %+v", pages)
	}
	for _, p := range pages {
		if p.Name != "日本語 space.html" || strings.Contains(p.URL, " ") {
			t.Fatalf("invalid navigation entry: %+v", p)
		}
		if got := request(s, "GET", p.URL).Code; got != http.StatusOK {
			t.Fatalf("navigation link is not usable: %s %d", p.URL, got)
		}
	}
	if strings.Contains(w.Body.String(), first) || strings.Contains(w.Body.String(), second) {
		t.Fatal("navigation exposed local filesystem paths")
	}
}

func TestReloadAndTabTracking(t *testing.T) {
	s := newServer(config{Port: 8787, Idle: time.Second})
	defer s.closeRoots()
	p := registerFile(t, s, fixture(t, t.TempDir(), "日本語.md", "# Hello"))
	srv := httptest.NewServer(http.HandlerFunc(s.serveHTTP))
	defer srv.Close()
	req, _ := http.NewRequest("GET", srv.URL+"/__serve/events?page="+url.QueryEscape((&url.URL{Path: p.Route}).EscapedPath()), nil)
	req.Host = "localhost:8787"
	client := &http.Client{Timeout: 3 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	reader := bufio.NewReader(res.Body)
	readEvent := func() string {
		t.Helper()
		var event strings.Builder
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				t.Fatal(err)
			}
			event.WriteString(line)
			if line == "\n" {
				return event.String()
			}
		}
	}
	if got := readEvent(); !strings.Contains(got, "data: "+s.epoch+":0") {
		t.Fatalf("initial: %s", got)
	}
	if got := s.snapshot().Pages[0].Tabs; got != 1 {
		t.Fatalf("tabs=%d", got)
	}
	registerFile(t, s, fixture(t, filepath.Dir(p.Path), "new.html", "new page"))
	if got := readEvent(); !strings.Contains(got, "event: pages") {
		t.Fatalf("missing registration notification: %s", got)
	}
	w := httptest.NewRecorder()
	s.controlHTTP(w, httptest.NewRequest("POST", "/reload", nil))
	if got := readEvent(); !strings.Contains(got, "data: "+s.epoch+":1") {
		t.Fatalf("reload: %s", got)
	}
	_ = res.Body.Close()
	deadline := time.Now().Add(time.Second)
	for {
		tabs := 0
		for _, p := range s.snapshot().Pages {
			tabs += p.Tabs
		}
		if tabs == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("tab did not disconnect")
		}
		time.Sleep(time.Millisecond)
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func TestCLI(t *testing.T) {
	dir := t.TempDir()
	// macOS Unix socket paths have a small length limit.
	state, err := os.MkdirTemp("/private/tmp", "serve-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(state)
	binary := filepath.Join(dir, "serve")
	build := exec.Command("go", "build", "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	port := freePort(t)
	env := append(os.Environ(), "SERVE_STATE_DIR="+state, fmt.Sprintf("SERVE_PORT=%d", port))
	cli := func(args ...string) (string, error) {
		cmd := exec.Command(binary, args...)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	must := func(args ...string) string {
		t.Helper()
		out, err := cli(args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return out
	}
	t.Cleanup(func() { _, _ = cli("stop") })
	if got := must("status"); got != "停止中" {
		t.Fatal(got)
	}
	var stopped jsonStatus
	if err := json.Unmarshal([]byte(must("status", "--json")), &stopped); err != nil || stopped.Running || stopped.Port != port || stopped.Pages == nil {
		t.Fatalf("stopped JSON: %+v %v", stopped, err)
	}
	p := fixture(t, dir, "a.html", "<script>document.body.dataset.works='yes'</script>")
	u := must("--no-open", p)
	if u != fmt.Sprintf("http://localhost:%d/a.html", port) {
		t.Fatal(u)
	}
	for i := 0; i < 2; i++ {
		res, err := http.Get(u)
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 200 || !strings.Contains(string(data), "EventSource") {
			t.Fatal(string(data))
		}
	}
	if got := must("status"); !strings.Contains(got, filepath.Dir(p)) || !strings.Contains(got, filepath.Base(p)) || !strings.Contains(got, "タブ=0") {
		t.Fatal(got)
	}
	var before jsonStatus
	if err := json.Unmarshal([]byte(must("--json", "status")), &before); err != nil || !before.Running || len(before.Pages) != 1 {
		t.Fatalf("running JSON: %+v %v", before, err)
	}
	if got := must("status", "--grep", "A.HTML"); !strings.Contains(got, "公開中  "+u) || !strings.Contains(got, "1 / 1 ファイル") {
		t.Fatalf("grep/link output: %s", got)
	}
	if got := must("status", "--grep", "not-a-registered-name"); !strings.Contains(got, "一致するファイルはありません") {
		t.Fatal(got)
	}
	var shortStatus jsonStatus
	if err := json.Unmarshal([]byte(must("status", "-g", "A.HTML", "-j", "-p", fmt.Sprint(port))), &shortStatus); err != nil || len(shortStatus.Pages) != 1 || shortStatus.Pages[0].URL != u {
		t.Fatalf("short options: %+v %v", shortStatus, err)
	}
	// The explicit short port must override SERVE_PORT, just like --port.
	shortPort := exec.Command(binary, "status", "-j", "-p="+fmt.Sprint(port))
	shortPort.Env = append(append([]string{}, env...), "SERVE_PORT=invalid")
	if out, err := shortPort.CombinedOutput(); err != nil {
		t.Fatalf("short port precedence: %v %s", err, out)
	}
	if out, err := cli("reload", "-g", "report"); err == nil || !strings.Contains(out, "--grep") {
		t.Fatalf("short grep ignored outside status: %s %v", out, err)
	}
	second := fixture(t, t.TempDir(), "a.html", "second directory")
	secondURL := must("--no-open", second)
	var grepJSON jsonStatus
	if err := json.Unmarshal([]byte(must("status", "--json", "--grep", u)), &grepJSON); err != nil || len(grepJSON.Pages) != 1 || grepJSON.Pages[0].URL != u || len(grepJSON.Groups) != 1 {
		t.Fatalf("filtered JSON: %+v %v", grepJSON, err)
	}
	missing := fixture(t, t.TempDir(), "missing.md", "deleted")
	missingURL := must("--no-open", missing)
	if err := os.Remove(missing); err != nil {
		t.Fatal(err)
	}
	must("restart")
	var after jsonStatus
	if err := json.Unmarshal([]byte(must("status", "--json")), &after); err != nil {
		t.Fatal(err)
	}
	if !after.Running || after.PID == before.PID || len(after.Pages) != 2 || after.Idle != before.Idle {
		t.Fatalf("restart lost state: before=%+v after=%+v", before, after)
	}
	for _, tt := range []struct{ url, body string }{{u, "EventSource"}, {secondURL, "second directory"}} {
		res, err := http.Get(tt.url)
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 200 || !strings.Contains(string(data), tt.body) {
			t.Fatalf("restart changed URL: %s %d %s", tt.url, res.StatusCode, data)
		}
	}
	foundMissing := false
	for _, p := range after.Pages {
		if p.URL == missingURL {
			foundMissing = true
		}
	}
	if foundMissing {
		t.Fatal("restart retained a deleted file")
	}
	must("reload")
	must("stop")
	if got := must("status"); got != "停止中" {
		t.Fatal(got)
	}
	docs := filepath.Join(dir, "docs")
	fixture(t, docs, "index.html", "directory index")
	fixture(t, docs, "guide/start.md", "# Nested guide")
	fixture(t, docs, "app.js", "asset")
	// bash expands the wildcard; the CLI receives multiple concrete paths.
	glob := exec.Command("/bin/bash", "--login", "-c", `"$1" --no-open "$2"/*`, "serve-test", binary, docs)
	glob.Env = env
	if out, err := glob.CombinedOutput(); err != nil {
		t.Fatalf("shell glob: %v %s", err, out)
	}
	var globStatus jsonStatus
	if err := json.Unmarshal([]byte(must("status", "--json")), &globStatus); err != nil || len(globStatus.Pages) != 2 {
		t.Fatalf("shell-expanded files: %+v %v", globStatus, err)
	}
	expected := fmt.Sprintf("http://localhost:%d/guide/start.md", port)
	foundNested := false
	for _, p := range globStatus.Pages {
		if p.URL == expected {
			foundNested = true
		}
	}
	if !foundNested {
		t.Fatalf("glob lost directory structure: %+v", globStatus.Pages)
	}
	must("stop")
	for _, destination := range []string{"pitchfork", "pitchfork/"} {
		cmd := exec.Command("/bin/bash", "--login", "-c", `"$1" --no-open "$2"/* "$3"`, "serve-test", binary, docs, destination)
		cmd.Env = env
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("glob with destination %q: %v %s", destination, err, out)
		}
		var named jsonStatus
		if err := json.Unmarshal([]byte(must("status", "--json")), &named); err != nil || len(named.Pages) != 2 {
			t.Fatalf("glob destination state: %+v %v", named, err)
		}
		if len(named.Groups) != 1 || named.Groups[0].Prefix != "/pitchfork/" || !strings.HasSuffix(named.Groups[0].StopCommand, "serve stop pitchfork") {
			t.Fatalf("missing actionable folder group: %+v", named.Groups)
		}
		for _, p := range named.Pages {
			if !strings.HasPrefix(p.Route, "/pitchfork/") || p.Route == "/pitchfork/" {
				t.Fatalf("glob destination lost filename: %+v", p)
			}
		}
	}
	must("restart")
	for _, target := range []string{"/pitchfork/guide/start.md", "/pitchfork/index.html", "/pitchfork/app.js"} {
		res, err := http.Get(fmt.Sprintf("http://localhost:%d%s", port, target))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatalf("glob destination restart: %s %d", target, res.StatusCode)
		}
	}
	must("stop")
	must("--no-open", docs)
	aliasURL := must("--no-open", p, "hoge/")
	if aliasURL != fmt.Sprintf("http://localhost:%d/hoge/a.html", port) {
		t.Fatal(aliasURL)
	}
	must("restart")
	for _, target := range []string{expected, aliasURL} {
		res, err := http.Get(target)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatalf("directory/alias restart: %s %d", target, res.StatusCode)
		}
	}
	var folderBefore jsonStatus
	if err := json.Unmarshal([]byte(must("status", "--json")), &folderBefore); err != nil {
		t.Fatal(err)
	}
	for _, folder := range []string{"hoge", "hoge/"} {
		must("--no-open", p, "--as", "hoge")
		must("stop", folder)
		var folderAfter jsonStatus
		if err := json.Unmarshal([]byte(must("status", "--json")), &folderAfter); err != nil {
			t.Fatal(err)
		}
		if !folderAfter.Running || folderAfter.PID != folderBefore.PID || len(folderAfter.Pages) != 2 {
			t.Fatalf("folder stop affected server: %+v", folderAfter)
		}
		res, err := http.Get(aliasURL)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 404 {
			t.Fatal("folder stop did not revoke alias")
		}
	}
	// Existing destination directories need --as, with or without a trailing slash.
	for _, destination := range []string{docs, docs + "/"} {
		if out, err := cli("--no-open", p, destination); err == nil || !strings.Contains(out, "--as") {
			t.Fatalf("ambiguous destination accepted: %s %v", out, err)
		}
	}
	must("--no-open", p, "--as", "preview")
	must("--as", "another", "--no-open", p)
	must("stop", "preview/")
	must("stop", "another")
	must("restart")
	resAfter, err := http.Get(aliasURL)
	if err != nil {
		t.Fatal(err)
	}
	resAfter.Body.Close()
	if resAfter.StatusCode != 404 {
		t.Fatal("restart reopened removed alias")
	}
	var idStatus jsonStatus
	if err := json.Unmarshal([]byte(must("status", "--json")), &idStatus); err != nil {
		t.Fatal(err)
	}
	rootID := ""
	for _, g := range idStatus.Groups {
		if g.Prefix == "/" {
			rootID = g.ID
		}
	}
	if rootID == "" {
		t.Fatal("no ID for root publication")
	}
	for _, bad := range [][]string{{"stop", "--id"}, {"stop", "--id", ""}, {"--id", "", "stop"}, {"stop", "--id", "unknown"}} {
		if out, err := cli(bad...); err == nil {
			t.Fatalf("invalid ID command succeeded: %v %s", bad, out)
		}
	}
	must("restart")
	must("stop", "--id", rootID)
	var remaining jsonStatus
	if err := json.Unmarshal([]byte(must("status", "--json")), &remaining); err != nil || !remaining.Running || len(remaining.Pages) != 1 {
		t.Fatalf("root ID stop affected other groups: %+v %v", remaining, err)
	}
	resKept, err := http.Get(expected)
	if err != nil {
		t.Fatal(err)
	}
	resKept.Body.Close()
	if resKept.StatusCode != 200 {
		t.Fatal("root ID stop removed nested group")
	}
	must("stop")
	filterDir := t.TempDir()
	for name, body := range map[string]string{"a.html": "html", "b.md": "# Markdown", "c.json": `{"json":true}`, "d.csv": "name,value\nrow,1\n"} {
		fixture(t, filterDir, name, body)
	}
	for _, tt := range []struct {
		args  []string
		count int
	}{
		{[]string{"--only", "html", filterDir}, 1},
		{[]string{filterDir, "--html", "--csv"}, 2},
		{[]string{filterDir, "--exclude", "--json"}, 3},
		{[]string{filterDir, "--only", "html,csv", "--exclude", "--csv"}, 1},
		{[]string{"--json", filterDir}, 1},
		{[]string{filterDir, "--exclude=json,csv"}, 2},
		{[]string{filterDir, "--ignore", "json"}, 3},
		{[]string{"--ignore=json,csv", filterDir}, 2},
		{[]string{filterDir, "--only", "html,csv", "--ignore", "csv"}, 1},
		{[]string{filterDir, "--html", "--csv", "--ignore", "json"}, 2},
	} {
		args := append([]string{"--no-open"}, tt.args...)
		must(args...)
		var filtered jsonStatus
		if err := json.Unmarshal([]byte(must("status", "--json")), &filtered); err != nil || len(filtered.Pages) != tt.count {
			t.Fatalf("filter %v: %d pages, err=%v", tt.args, len(filtered.Pages), err)
		}
		must("stop")
	}
	must("stop")
	// Restart and auto exit after an SSE client disconnects. Keep the client connected
	// past the timeout first, then prove closing it starts a fresh grace period.
	must("--no-open", "--exit-on-close", "--idle-timeout", "750ms", p)
	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Get(fmt.Sprintf("http://localhost:%d/__serve/events?page=/a.html", port))
	if err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(res.Body)
	if _, err = reader.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second)
	if got := must("status"); !strings.Contains(got, "タブ=1") {
		t.Fatal(got)
	}
	must("restart")
	var autoRestarted jsonStatus
	if err := json.Unmarshal([]byte(must("status", "--json")), &autoRestarted); err != nil || !autoRestarted.ExitOnClose || autoRestarted.Idle != "750ms" {
		t.Fatalf("restart lost auto-exit configuration: %+v %v", autoRestarted, err)
	}
	_ = res.Body.Close()
	if got := must("status"); got == "停止中" {
		t.Fatal("stopped without grace period")
	}
	deadline := time.Now().Add(4 * time.Second)
	for {
		out, err := cli("status")
		if err == nil && out == "停止中" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("auto exit failed: %s %v", out, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	// An unrelated occupied port must fail without taking over that service.
	occupied, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	if out, err := cli("--no-open", p); err == nil || !strings.Contains(out, "起動失敗") {
		t.Fatalf("occupied port: %s %v", out, err)
	}
}
