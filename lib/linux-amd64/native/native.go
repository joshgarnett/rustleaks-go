//go:build linux && amd64 && !musl

// Package native links librustleaks_ffi.a, the Rustleaks native library for
// Linux on x86_64 with glibc, through cgo. It has no API.
//
// The folder holds only the archive and Go files, because Go checks every
// library-named file under a cgo -L folder.
package native

// #cgo LDFLAGS: -L${SRCDIR} -lrustleaks_ffi -lgcc_s -lutil -lrt -lpthread -lm -ldl -lc
// #include <features.h>
// #ifndef __GLIBC__
// #error "rustleaks-go: the C library is not glibc. On musl, such as Alpine Linux, build with -tags musl."
// #endif
import "C"
