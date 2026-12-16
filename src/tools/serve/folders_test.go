package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRemoveFolder(t *testing.T) {
	s := newServer(config{Port: 8787})
	defer s.closeRoots()
	dir := t.TempDir()
	fixture(t, dir, "pitchfork/guide/a.md", "# A")
	fixture(t, dir, "pitchfork/app.js", "secret asset")
	fixture(t, dir, "pitchfork-other/b.html", "other group")
	fixture(t, dir, "root.html", "root")
	inputs, err := collectInputs([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range inputs.Entries {
		if _, err := s.register(entry); err != nil {
			t.Fatal(err)
		}
	}
	prefix, err := normalizeFolder("pitchfork")
	if err != nil {
		t.Fatal(err)
	}
	withSlash, err := normalizeFolder("pitchfork/")
	if err != nil || withSlash != prefix {
		t.Fatal("slash normalization failed")
	}
	if result := s.removeFolder(prefix); result.Removed != 1 {
		t.Fatalf("removed=%d", result.Removed)
	}
	verify := func(s *server) {
		t.Helper()
		for _, target := range []string{"/pitchfork/guide/a.md", "/pitchfork/app.js"} {
			if w := request(s, "GET", target); w.Code != 404 {
				t.Fatalf("removed subtree still accessible: %s %d", target, w.Code)
			}
		}
		for _, target := range []string{"/root.html", "/pitchfork-other/b.html", "/"} {
			if w := request(s, "GET", target); w.Code != 200 {
				t.Fatalf("unrelated route removed: %s %d", target, w.Code)
			}
		}
		for _, p := range s.navigationPages() {
			if strings.HasPrefix(p.URL, "/pitchfork/") {
				t.Fatal("removed group remains in navigation")
			}
		}
	}
	verify(s)
	if w := request(s, "GET", "/__serve/events?page=/pitchfork/guide/a.md"); !strings.Contains(w.Body.String(), "event: removed") || strings.Contains(w.Body.String(), "event: revision") {
		t.Fatal("a removed page must return to the portal before receiving a reload event")
	}
	snapshot := s.snapshot()
	data, err := json.Marshal(restartState{Mounts: snapshot.Mounts, Pages: snapshot.Pages, Blocked: snapshot.Blocked})
	if err != nil {
		t.Fatal(err)
	}
	saved := fixture(t, t.TempDir(), "state.json", string(data))
	restored := newServer(config{Port: 8787})
	defer restored.closeRoots()
	if err := restored.restoreSession(saved); err != nil {
		t.Fatal(err)
	}
	verify(restored)
	if result := s.removeFolder(prefix); result.Removed != 0 {
		t.Fatal("second stop is not idempotent")
	}
	for _, entry := range inputs.Entries {
		if _, err := s.register(entry); err != nil {
			t.Fatal(err)
		}
	}
	if w := request(s, "GET", "/pitchfork/guide/a.md"); w.Code != 200 {
		t.Fatal("re-registration did not reopen folder")
	}
	for _, invalid := range []string{"", "/", "../pitchfork", "/__serve/", "foo?bar"} {
		if _, err := normalizeFolder(invalid); err == nil {
			t.Fatalf("invalid folder accepted: %q", invalid)
		}
	}
}

func TestRemoveRootByID(t *testing.T) {
	s := newServer(config{Port: 8787})
	defer s.closeRoots()
	dir := t.TempDir()
	fixture(t, dir, "REPORT.md", "root report")
	fixture(t, dir, "prompt.md", "prompt")
	fixture(t, dir, "guide/keep.md", "keep")
	entries, err := collectInputs([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries.Entries {
		if _, err := s.register(entry); err != nil {
			t.Fatal(err)
		}
	}
	groups := groupStatus(s.snapshot())
	var rootID string
	for _, g := range groups {
		if g.Prefix == "/" {
			rootID = g.ID
		}
	}
	if rootID == "" {
		t.Fatal("root has no ID")
	}
	// IDs depend on the public group identity and survive a daemon restart.
	snap := s.snapshot()
	state, err := json.Marshal(restartState{Mounts: snap.Mounts, Pages: snap.Pages, Blocked: snap.Blocked})
	if err != nil {
		t.Fatal(err)
	}
	restored := newServer(config{Port: 8787})
	defer restored.closeRoots()
	if err := restored.restoreSession(fixture(t, t.TempDir(), "restore.json", string(state))); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, g := range groupStatus(restored.snapshot()) {
		if g.ID == rootID && g.Prefix == "/" {
			found = true
		}
	}
	if !found {
		t.Fatal("group ID changed on restart")
	}
	result, err := restored.removeGroup(rootID)
	if err != nil || result.Removed != 2 {
		t.Fatalf("remove root: %+v %v", result, err)
	}
	for _, target := range []string{"/REPORT.md", "/prompt.md"} {
		if w := request(restored, "GET", target); w.Code != 404 {
			t.Fatalf("root file still accessible: %s %d", target, w.Code)
		}
	}
	for _, target := range []string{"/", "/guide/keep.md"} {
		if w := request(restored, "GET", target); w.Code != 200 {
			t.Fatalf("other route removed: %s %d", target, w.Code)
		}
	}
	if _, err := restored.removeGroup("missing-id"); err == nil {
		t.Fatal("unknown ID accepted")
	}
}
