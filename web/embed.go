// Package web embeds the adapted SM809-Control user interface.
package web

import "embed"

// Files contains the static user interface served by the local application.
//
//go:embed index.html app.js style.css keys.js icon.png
var Files embed.FS
