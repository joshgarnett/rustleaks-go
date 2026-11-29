//go:build windows && arm64

// Package lib holds the Rustleaks DLL for Windows on ARM64.
//
// It is part of github.com/joshgarnett/rustleaks-go, which imports it on
// this platform and writes the DLL to the user cache folder on first use.
// Release 0.3.0-alpha.3 of Rustleaks built rustleaks_ffi.dll.
package lib

import _ "embed"

// DLLGzip is rustleaks_ffi.dll, compressed with gzip.
//
//go:embed rustleaks_ffi.dll.gz
var DLLGzip []byte

const (
	// Version is the Rustleaks version of the DLL.
	Version = "0.3.0-alpha.3"
	// DLLSHA256 is the SHA-256 of the uncompressed DLL, in lowercase hex.
	DLLSHA256 = "73b592357b3516d7b3002b5e8754535c3db15cca04a1d3874454c3ff4bd8c582"
	// DLLGzipSHA256 is the SHA-256 of DLLGzip, in lowercase hex.
	DLLGzipSHA256 = "9e2cb0222b8bb7f6ea5c65d6915544ad51995548b5fdb61cdbb8932a48701932"
)
