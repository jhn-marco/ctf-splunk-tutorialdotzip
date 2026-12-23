// Package web embeds the single-page UI into the binary.
package web

import _ "embed"

// IndexHTML is the embedded ticketing + CTF interface.
//
//go:embed index.html
var IndexHTML []byte
