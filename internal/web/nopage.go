//go:build !web

package web

import "io/fs"

// The page needs Node to build, so "go build" works without it.
var files fs.FS
