// Package static embeds the static CSS and JavaScript assets served by the inspector application.
package static

import (
	"embed"
)

// FS contains the embedded CSS and JavaScript assets.
//
//go:embed css/* javascript/*
var FS embed.FS
