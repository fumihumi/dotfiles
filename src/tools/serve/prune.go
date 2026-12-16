package main

import (
	"os"
	"path"
	"path/filepath"
	"strings"
)

func missingPage(p page) bool {
	info, err := os.Stat(p.Path)
	return os.IsNotExist(err) || (err == nil && !info.Mode().IsRegular())
}
func pageUsesMount(p page, dir, prefix string) bool {
	if p.Root != "" {
		return p.Root == dir && p.MountPrefix == prefix
	}
	return filepath.Dir(p.Path) == dir && strings.HasPrefix(p.Route, prefix)
}
func removedRules(removed, kept []page) []string {
	rules := []string{}
	seen := map[string]bool{}
	add := func(rule string) {
		if !seen[rule] {
			rules = append(rules, rule)
			seen[rule] = true
		}
	}
	for _, p := range removed {
		add(p.Route)
		for parent := path.Dir(strings.TrimRight(p.Route, "/")); parent != "/" && parent != "."; parent = path.Dir(parent) {
			prefix := parent + "/"
			alive := false
			for _, remaining := range kept {
				if strings.HasPrefix(remaining.Route, prefix) {
					alive = true
					break
				}
			}
			if !alive {
				add(prefix)
			}
		}
	}
	return rules
}
func (s *server) pruneMissing() {
	s.mu.Lock()
	defer s.mu.Unlock()
	missing := map[string]bool{}
	removed, kept := []page{}, []page{}
	for route, p := range s.pages {
		if missingPage(p) {
			missing[route] = true
			removed = append(removed, p)
		} else {
			kept = append(kept, p)
		}
	}
	s.removeMatching(func(route string) bool { return missing[route] }, removedRules(removed, kept))
}
func pruneRestartState(state *restartState) {
	kept := make([]page, 0, len(state.Pages))
	removed := []page{}
	for _, p := range state.Pages {
		if missingPage(p) {
			removed = append(removed, p)
		} else {
			kept = append(kept, p)
		}
	}
	state.Pages = kept
	state.Blocked = append(state.Blocked, removedRules(removed, kept)...)
	mounts := state.Mounts[:0]
	for _, m := range state.Mounts {
		for _, p := range state.Pages {
			if pageUsesMount(p, m.Dir, m.Prefix) {
				mounts = append(mounts, m)
				break
			}
		}
	}
	state.Mounts = mounts
}
