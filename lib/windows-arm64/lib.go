//go:build windows && arm64

// Package lib holds the Rustleaks DLL for Windows on ARM64.
//
// It is part of github.com/joshgarnett/rustleaks-go, which imports it on
// this platform and writes the DLL to the user cache folder on first use.
// Release 0.3.1 of Rustleaks built rustleaks_ffi.dll.
package lib

import _ "embed"

// DLLGzip is rustleaks_ffi.dll, compressed with gzip.
//
//go:embed rustleaks_ffi.dll.gz
var DLLGzip []byte

const (
	// Version is the Rustleaks version of the DLL.
	Version = "0.3.1"
	// DLLSHA256 is the SHA-256 of the uncompressed DLL, in lowercase hex.
	DLLSHA256 = "02eb4c4529277aef973fb4b6702d7733210db28c7d701b1dbc2cc0bfc376b2b8"
	// DLLGzipSHA256 is the SHA-256 of DLLGzip, in lowercase hex.
	DLLGzipSHA256 = "191cd19aba3b2621797f0121e343b44675c1aba8b270ae08983e71a1e2006f14"
)
