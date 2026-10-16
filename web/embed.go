//go:build embedspa

// Package web carries the built single-page application (A-3). `task build`
// runs `build:web` first and then compiles this file with -tags embedspa, so
// `web/dist` exists whenever this file is part of the build.
package web

import (
	"embed"
	"io/fs"
)

// dist holds the Vite output: index.html, color-scheme.js and the hashed files
// under assets/. `all:` also keeps names that start with `.` or `_`.
//
//go:embed all:dist
var dist embed.FS

// DistFS returns the built SPA below the dist directory, or an FS on which
// every Open reports fs.ErrNotExist when the binary was built without
// -tags embedspa (see embed_stub.go).
func DistFS() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		// fs.Sub on a constant path of a valid FS cannot fail.
		panic(err)
	}

	return sub
}
