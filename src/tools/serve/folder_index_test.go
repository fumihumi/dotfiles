package main

import (
	"strings"
	"testing"
)

func TestFolderIndex(t *testing.T) {
	s := newServer(config{Port: 8787})
	defer s.closeRoots()
	dir := t.TempDir()
	fixture(t, dir, "index.html", "original-index-file")
	fixture(t, dir, "guide/start.md", "# Guide")
	inputs, err := collectInputs([]string{dir, "--as", "pitchfork"})
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range inputs.Entries {
		if _, err := s.register(entry); err != nil {
			t.Fatal(err)
		}
	}
	redirect := request(s, "GET", "/pitchfork?x=1")
	if redirect.Code != 308 || redirect.Header().Get("Location") != "/pitchfork/?x=1" {
		t.Fatalf("folder canonical URL: %d %v", redirect.Code, redirect.Header())
	}
	w := request(s, "GET", "/pitchfork/")
	if w.Code != 200 {
		t.Fatalf("folder index: %d %s", w.Code, w.Body)
	}
	for _, want := range []string{`data-serve-folder="/pitchfork/"`, "2 ファイル", `href="/pitchfork/guide/start.md"`, "guide/start.md"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("index missing %q", want)
		}
	}
	if strings.Contains(w.Body.String(), "original-index-file") {
		t.Fatal("folder URL automatically opened index.html")
	}
	if head := request(s, "HEAD", "/pitchfork/"); head.Code != 200 || head.Body.Len() != 0 {
		t.Fatal("folder HEAD failed")
	}
	if nested := request(s, "GET", "/pitchfork/guide/"); nested.Code != 200 || !strings.Contains(nested.Body.String(), "1 ファイル") {
		t.Fatal("nested folder index failed")
	}
	if miss := request(s, "GET", "/pitchfork-other/"); miss.Code != 404 {
		t.Fatal("index crossed prefix boundary")
	}
	file := fixture(t, t.TempDir(), "alias.html", "explicit-alias-file")
	alias, err := collectInputs([]string{file, "--as", "hoge"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.register(alias.Entries[0]); err != nil {
		t.Fatal(err)
	}
	if w := request(s, "GET", "/hoge/"); !strings.Contains(w.Body.String(), `data-serve-folder="/hoge/"`) || strings.Contains(w.Body.String(), "explicit-alias-file") {
		t.Fatal("named single file did not get a folder index")
	}
	if w := request(s, "GET", "/hoge/alias.html"); !strings.Contains(w.Body.String(), "explicit-alias-file") {
		t.Fatal("named file is not available by filename")
	}
}
