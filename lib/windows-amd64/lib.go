//go:build windows && amd64

// Package lib holds the Rustleaks DLL for Windows on x86_64.
//
// It is part of github.com/joshgarnett/rustleaks-go, which imports it on
// this platform and writes the DLL to the user cache folder on first use.
// Release 0.3.0-alpha.1 of Rustleaks built rustleaks_ffi.dll.
package lib

import _ "embed"

// DLLGzip is rustleaks_ffi.dll, compressed with gzip.
//
//go:embed rustleaks_ffi.dll.gz
var DLLGzip []byte

const (
	// Version is the Rustleaks version of the DLL.
	Version = "0.3.0-alpha.1"
	// DLLSHA256 is the SHA-256 of the uncompressed DLL, in lowercase hex.
	DLLSHA256 = "8886271f0af91492649d3ff23ce9818d7f6cf709fe95c332069a461e6077d4d2"
	// DLLGzipSHA256 is the SHA-256 of DLLGzip, in lowercase hex.
	DLLGzipSHA256 = "4df001d26e06ec859fba42b04c678bf38ed20b61db3bedc7bdd9a622a053a623"
)
