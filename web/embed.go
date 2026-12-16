// Package web embeds the adapted SM809-Control user interface.
package web

import "embed"

// Files contains the static user interface served by the local application.
//
//go:embed index.html app.js style.css keys.js icon.png assets/sm809-mouse.jpg assets/sm809-mouse-dark.jpg
var Files embed.FS
