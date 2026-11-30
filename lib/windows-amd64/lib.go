//go:build windows && amd64

// Package lib holds the Rustleaks DLL for Windows on x86_64.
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
	DLLSHA256 = "b5c64e00ff22afa6474b40a5e50cf0d7aa7486b80ea77a91e4a6caee19fb4605"
	// DLLGzipSHA256 is the SHA-256 of DLLGzip, in lowercase hex.
	DLLGzipSHA256 = "23f55ff3af2565be91111f9300a2fb18eb0be993a7e2a207366abbf5410e337a"
)
