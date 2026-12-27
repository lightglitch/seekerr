//go:build web

package web

import (
	"embed"
	"io/fs"
)

// Built from the web folder with "npm run build".
//
//go:embed all:dist
var dist embed.FS

var files, _ = fs.Sub(dist, "dist")
