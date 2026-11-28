//go:build darwin && amd64

// Package native links librustleaks_ffi.a, the Rustleaks native library for
// macOS on x86_64, through cgo. It has no API.
//
// The folder holds only the archive and Go files, because Go checks every
// library-named file under a cgo -L folder.
package native

// #cgo LDFLAGS: -L${SRCDIR} -lrustleaks_ffi -lc -lm
import "C"
