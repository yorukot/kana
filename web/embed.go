// Package web embeds the compiled frontend. Run `make web` to produce dist.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Files returns the contents of dist.
func Files() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // the path is fixed at compile time
	}
	return sub
}
