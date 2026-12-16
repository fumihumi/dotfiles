package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

type jsonPage struct {
	Path  string `json:"path"`
	URL   string `json:"url"`
	Route string `json:"route"`
	Group string `json:"group"`
	Tabs  int    `json:"tabs"`
	State string `json:"state"`
}
type jsonGroup struct {
	ID          string `json:"id"`
	Prefix      string `json:"prefix"`
	Source      string `json:"source"`
	Files       int    `json:"files"`
	Tabs        int    `json:"tabs"`
	StopCommand string `json:"stop_command"`
}
type jsonStatus struct {
	Running     bool        `json:"running"`
	PID         int         `json:"pid"`
	Port        int         `json:"port"`
	ExitOnClose bool        `json:"exit_on_close"`
	Idle        string      `json:"idle_timeout"`
	Groups      []jsonGroup `json:"groups"`
	Pages       []jsonPage  `json:"pages"`
}
type statusGroup struct {
	jsonGroup
	Pages []page
}

func pageGroup(s status, p page) (prefix, source string) {
	prefix, source = p.MountPrefix, p.Root
	if source == "" {
		for _, m := range s.Mounts {
			if strings.HasPrefix(p.Route, m.Prefix) && (prefix == "" || len(m.Prefix) > len(prefix)) {
				prefix, source = m.Prefix, m.Dir
			}
		}
	}
	if prefix == "" || prefix == "/" {
		prefix = "/"
		if i := strings.Index(strings.TrimPrefix(p.Route, "/"), "/"); i >= 0 {
			prefix = p.Route[:i+2]
			if source != "" {
				source = filepath.Join(source, strings.Trim(prefix, "/"))
			}
		}
	}
	if source == "" {
		source = filepath.Dir(p.Path)
		relativeDir := path.Dir(strings.TrimPrefix(p.Route, prefix))
		if relativeDir != "." {
			for range strings.Split(relativeDir, "/") {
				source = filepath.Dir(source)
			}
		}
	}
	return prefix, source
}
func shellWord(value string) string {
	safe := strings.IndexFunc(value, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("/_-.", r))
	}) < 0
	if safe && value != "" {
		return value
	}
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}
func groupStatus(s status) []statusGroup {
	groups := make([]statusGroup, 0)
	indices := map[string]int{}
	for _, p := range s.Pages {
		prefix, source := pageGroup(s, p)
		index, exists := indices[prefix]
		if !exists {
			index = len(groups)
			indices[prefix] = index
			digest := sha256.Sum256([]byte(prefix + "\x00" + source))
			id := fmt.Sprintf("g-%x", digest[:4])
			command := "serve stop " + shellWord(strings.Trim(prefix, "/"))
			if prefix == "/" {
				command = "serve stop --id " + id
			}
			if s.Port != 8787 {
				command = fmt.Sprintf("SERVE_PORT=%d %s", s.Port, command)
			}
			groups = append(groups, statusGroup{jsonGroup: jsonGroup{ID: id, Prefix: prefix, Source: source, StopCommand: command}})
		}
		g := &groups[index]
		g.Files++
		g.Tabs += p.Tabs
		g.Pages = append(g.Pages, p)
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].Prefix < groups[j].Prefix })
	for i := range groups {
		sort.Slice(groups[i].Pages, func(a, b int) bool { return groups[i].Pages[a].Route < groups[i].Pages[b].Route })
	}
	return groups
}
func filterStatus(s status, query string) status {
	if query == "" {
		return s
	}
	query = strings.ToLower(query)
	pages := make([]page, 0, len(s.Pages))
	for _, p := range s.Pages {
		if strings.Contains(strings.ToLower(p.Path), query) || strings.Contains(strings.ToLower(p.URL), query) || strings.Contains(strings.ToLower(p.Route), query) {
			pages = append(pages, p)
		}
	}
	s.Pages = pages
	return s
}

func printStatus(w io.Writer, s status, search ...string) {
	query := ""
	if len(search) > 0 {
		query = search[0]
	}
	total := len(s.Pages)
	s = filterStatus(s, query)
	fmt.Fprintf(w, "起動中 PID=%d http://localhost:%d  自動終了=%t（猶予 %s）\n", s.PID, s.Port, s.ExitOnClose, s.Idle)
	if query != "" {
		fmt.Fprintf(w, "絞り込み: %q（%d / %d ファイル）\n", query, len(s.Pages), total)
	}
	groups := groupStatus(s)
	if len(groups) == 0 {
		if query != "" {
			fmt.Fprintln(w, "\n一致するファイルはありません")
		} else {
			fmt.Fprintln(w, "\n公開ファイルはありません")
		}
	}
	for _, g := range groups {
		fmt.Fprintf(w, "\n%s  %d ファイル / %d タブ\n  公開元: %s\n", g.Prefix, g.Files, g.Tabs, g.Source)
		if g.StopCommand != "" {
			fmt.Fprintf(w, "  停止: %s\n", g.StopCommand)
		} else {
			fmt.Fprintln(w, "  ルート直下（フォルダ単位の停止対象外）")
		}
		for _, p := range g.Pages {
			name := strings.TrimPrefix(p.Route, g.Prefix)
			if name == "" {
				name = filepath.Base(p.Path)
			}
			fmt.Fprintf(w, "    %s  タブ=%d  %s  %s\n", name, p.Tabs, p.State, p.URL)
		}
	}
	command := "serve stop"
	if s.Port != 8787 {
		command = fmt.Sprintf("SERVE_PORT=%d %s", s.Port, command)
	}
	fmt.Fprintf(w, "\n全体停止: %s\n", command)
}
func printStatusJSON(s status, running bool) error {
	out := jsonStatus{Running: running, PID: s.PID, Port: s.Port, ExitOnClose: s.ExitOnClose, Idle: s.Idle, Groups: make([]jsonGroup, 0), Pages: make([]jsonPage, 0, len(s.Pages))}
	for _, g := range groupStatus(s) {
		out.Groups = append(out.Groups, g.jsonGroup)
	}
	for _, p := range s.Pages {
		group, _ := pageGroup(s, p)
		out.Pages = append(out.Pages, jsonPage{Path: p.Path, URL: p.URL, Route: p.Route, Group: group, Tabs: p.Tabs, State: p.State})
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(out)
}
