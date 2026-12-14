package web

import "embed"

//go:embed static index.html faq.html
var StaticFiles embed.FS
