//go:build embedspa

// Package web carries the built single-page application (A-3). `task build`
// runs `build:web` first and then compiles this file with -tags embedspa, so
// `web/dist` exists whenever this file is part of the build.
package web

import (
	"embed"
	"io/fs"
	"strings"
)

// dist holds the Vite output: index.html, color-scheme.js, the hashed files
// under assets/ and the build stamp version.txt (034). `all:` also keeps names
// that start with `.` or `_`.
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

// SPAVersion returns the build stamp of the embedded SPA (dist/version.txt,
// written by `npm run build` from VITE_APP_VERSION) and true: this binary
// embeds a SPA. A missing stamp returns "" and true, because an embedded SPA
// without a stamp is a build error, not "no SPA" (A-16).
func SPAVersion() (string, bool) {
	b, err := fs.ReadFile(dist, "dist/version.txt")
	if err != nil {
		return "", true
	}

	return strings.TrimSpace(string(b)), true
}
