//go:build linux && amd64 && musl

// Package native links librustleaks_ffi.a, the Rustleaks native library for
// Linux on x86_64 with musl, through cgo. It has no API.
//
// The folder holds only the archive and Go files, because Go checks every
// library-named file under a cgo -L folder.
package native

// #cgo LDFLAGS: -L${SRCDIR} -lrustleaks_ffi -lc
// #include <features.h>
// #ifdef __GLIBC__
// #error "rustleaks-go: -tags musl selects the musl library, but the C library is glibc. Build without -tags musl."
// #endif
import "C"
