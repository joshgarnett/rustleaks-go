//go:build windows && arm64

// Package lib holds the Rustleaks DLL for Windows on ARM64.
//
// It is part of github.com/joshgarnett/rustleaks-go, which imports it on
// this platform and writes the DLL to the user cache folder on first use.
// Release 0.3.0 of Rustleaks built rustleaks_ffi.dll.
package lib

import _ "embed"

// DLLGzip is rustleaks_ffi.dll, compressed with gzip.
//
//go:embed rustleaks_ffi.dll.gz
var DLLGzip []byte

const (
	// Version is the Rustleaks version of the DLL.
	Version = "0.3.0"
	// DLLSHA256 is the SHA-256 of the uncompressed DLL, in lowercase hex.
	DLLSHA256 = "8e94fcbb3ddb4bf1860ea8e0cfb8b580d1fcc52f11a7680083e6c6595c638675"
	// DLLGzipSHA256 is the SHA-256 of DLLGzip, in lowercase hex.
	DLLGzipSHA256 = "2fa0c531f9ee321a85564dd7cb9a08ccbeae12e27068e9d1bafddb3e353cd09c"
)
