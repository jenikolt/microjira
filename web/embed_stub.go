//go:build !embedspa

// Package web carries the built single-page application (A-3).
package web

import (
	"io/fs"
)

// DistFS returns an empty FS: a default build has no SPA inside, so
// internal/spa serves its stub page. Build with -tags embedspa (task build) to
// embed the Vite output.
func DistFS() fs.FS {
	return emptyFS{}
}

// emptyFS is the FS of a binary without the SPA. Every Open reports
// fs.ErrNotExist, which is what fs.ReadFile of internal/spa expects.
type emptyFS struct{}

// Open always reports a missing file, for any name and any flag.
func (emptyFS) Open(name string) (fs.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}
