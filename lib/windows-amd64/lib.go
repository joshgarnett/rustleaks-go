//go:build windows && amd64

// Package lib holds the Rustleaks DLL for Windows on x86_64.
//
// It is part of github.com/joshgarnett/rustleaks-go, which imports it on
// this platform and writes the DLL to the user cache folder on first use.
// Release 0.3.0-alpha.2 of Rustleaks built rustleaks_ffi.dll.
package lib

import _ "embed"

// DLLGzip is rustleaks_ffi.dll, compressed with gzip.
//
//go:embed rustleaks_ffi.dll.gz
var DLLGzip []byte

const (
	// Version is the Rustleaks version of the DLL.
	Version = "0.3.0-alpha.2"
	// DLLSHA256 is the SHA-256 of the uncompressed DLL, in lowercase hex.
	DLLSHA256 = "b39f7fe3f177b484b28225c6dd4a9482cb288a8f88407c175746b0662829f84c"
	// DLLGzipSHA256 is the SHA-256 of DLLGzip, in lowercase hex.
	DLLGzipSHA256 = "234a84f639adee6e536815ebe1d02a427d69c811dc17575da283b87530dc8105"
)
