// Package assets embeds the static web frontend.
// The //go:embed directive cannot use ".." path components so the embed
// declaration lives at the module root level in this package.
package assets

import "embed"

// FS holds the embedded web/ directory tree.
//
//go:embed web
var FS embed.FS
