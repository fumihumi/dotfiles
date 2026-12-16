package main

import _ "embed"

//go:embed client.js
var browserScript string

//go:embed portal.html
var portalHTML []byte

var clientScript = "<script>" + browserScript + "</script>"
