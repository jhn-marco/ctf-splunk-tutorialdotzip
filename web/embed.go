// Package web embeds the single-page UI and its static assets into the binary.
package web

import "embed"

// IndexHTML is the embedded ticketing + CTF interface shell.
//
//go:embed index.html
var IndexHTML []byte

// Assets contains the CSS and JavaScript files served under /assets/.
//
//go:embed assets
var Assets embed.FS
