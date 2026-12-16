package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

type folderRequest struct {
	Prefix string
	ID     string
}
type folderResult struct{ Removed int }

func normalizeFolder(value string) (string, error) {
	prefix := "/" + strings.Trim(value, "/") + "/"
	if prefix == "//" || strings.ContainsAny(prefix, "?#%\\") || strings.Contains(prefix, "//") || strings.HasPrefix(prefix, "/__serve/") {
		return "", fmt.Errorf("フォルダ名は pitchfork のような URL パスで指定してください")
	}
	for _, part := range strings.Split(prefix, "/") {
		if part == "." || part == ".." {
			return "", fmt.Errorf("フォルダ名に . や .. は指定できません")
		}
	}
	return prefix, nil
}
func blockedRoute(route, rule string) bool {
	if strings.HasSuffix(rule, "/") {
		return strings.HasPrefix(route, rule)
	}
	return route == rule
}
func stopFolder(dir string, client *http.Client, value string) error {
	prefix, err := normalizeFolder(value)
	if err != nil {
		return err
	}
	return stopPublication(dir, client, folderRequest{Prefix: prefix})
}
func stopGroupID(dir string, client *http.Client, id string) error {
	return stopPublication(dir, client, folderRequest{ID: id})
}
func stopPublication(dir string, client *http.Client, req folderRequest) error {
	lock, err := os.OpenFile(filepath.Join(dir, "startup.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	var current status
	if err = call(client, "GET", "/status", nil, &current); err != nil {
		if unavailable(err) {
			fmt.Println("停止中")
			return nil
		}
		return err
	}
	if !current.FolderRemoval || (req.ID != "" && !current.GroupRemoval) {
		return fmt.Errorf("サーバーの更新が必要です。serve restart を実行してください")
	}
	var result folderResult
	if err = call(client, "POST", "/remove", req, &result); err != nil {
		return err
	}
	label := req.Prefix
	if req.ID != "" {
		label = "ID=" + req.ID
	}
	fmt.Printf("%s の公開を解除しました（%d ファイル）\n", label, result.Removed)
	return nil
}
func (s *server) removeFolder(prefix string) folderResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.removeMatching(func(route string) bool { return strings.HasPrefix(route, prefix) }, []string{prefix})
}
func (s *server) removeGroup(id string) (folderResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, g := range groupStatus(s.snapshotLocked()) {
		if g.ID != id {
			continue
		}
		routes := map[string]bool{}
		blocks := []string{}
		for _, p := range g.Pages {
			routes[p.Route] = true
			blocks = append(blocks, p.Route)
		}
		if g.Prefix != "/" {
			other := false
			for route := range s.pages {
				if strings.HasPrefix(route, g.Prefix) && !routes[route] {
					other = true
					break
				}
			}
			if !other {
				blocks = []string{g.Prefix}
			}
		}
		return s.removeMatching(func(route string) bool { return routes[route] }, blocks), nil
	}
	return folderResult{}, fmt.Errorf("公開 ID %q が見つかりません。serve status で確認してください", id)
}

// The caller holds s.mu. Exact rules revoke root files without blocking the portal.
func (s *server) removeMatching(matches func(string) bool, blocks []string) folderResult {
	result := folderResult{}
	for route := range s.pages {
		if matches(route) {
			delete(s.pages, route)
			result.Removed++
		}
	}
	if result.Removed == 0 {
		return result
	}
	s.blocked = append(s.blocked, blocks...)
	kept := s.mounts[:0]
	for _, m := range s.mounts {
		used := false
		for _, p := range s.pages {
			if pageUsesMount(p, m.Dir, m.Prefix) {
				used = true
				break
			}
		}
		if used {
			kept = append(kept, m)
		} else {
			_ = m.Root.Close()
		}
	}
	s.mounts = kept
	for c := range s.clients {
		removed := matches(c.route)
		for _, rule := range blocks {
			if blockedRoute(c.route, rule) {
				removed = true
			}
		}
		if c.route != "/" && strings.HasSuffix(c.route, "/") {
			alive := false
			for route := range s.pages {
				if strings.HasPrefix(route, c.route) {
					alive = true
					break
				}
			}
			if !alive {
				removed = true
			}
		}
		if removed {
			c.revoked = true
			select {
			case c.removed <- struct{}{}:
			default:
			}
		}
		select {
		case c.pages <- struct{}{}:
		default:
		}
	}
	return result
}
