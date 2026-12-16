package main

import (
	"bytes"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

func serveFolderIndex(w http.ResponseWriter, r *http.Request, prefix string, pages []page) {
	sort.Slice(pages, func(i, j int) bool { return pages[i].Route < pages[j].Route })
	escapedPrefix := (&url.URL{Path: prefix}).EscapedPath()
	var out strings.Builder
	fmt.Fprintf(&out, "<!doctype html><html lang=\"ja\" data-serve-folder=\"%s\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>%s — 目次</title><style>%s%s</style></head><body><main><header><div><span class=\"kind\">FOLDER</span><h1>%s</h1><p id=\"folder-count\" class=\"meta\">%d ファイル</p></div><a href=\"/\">ポータルへ</a></header><ul id=\"folder-pages\" class=\"contents\">", html.EscapeString(escapedPrefix), html.EscapeString(prefix), viewerCSS, indexCSS, html.EscapeString(strings.TrimPrefix(prefix, "/")), len(pages))
	for _, p := range pages {
		label := strings.TrimPrefix(p.Route, prefix)
		if label == "" {
			label = "/"
		}
		href := (&url.URL{Path: p.Route}).EscapedPath()
		fmt.Fprintf(&out, "<li><a href=\"%s\">%s</a></li>", html.EscapeString(href), html.EscapeString(label))
	}
	out.WriteString("</ul></main></body></html>")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(inject([]byte(out.String()))))
}

const indexCSS = `main{max-width:1100px;margin:auto}.contents{margin:0;padding:0;list-style:none;border:1px solid var(--border);border-radius:8px;overflow:hidden}.contents li+li{border-top:1px solid var(--border)}.contents a{display:block;border:0;border-radius:0;padding:12px 16px;overflow-wrap:anywhere}.contents a:hover{background:var(--surface)}`
