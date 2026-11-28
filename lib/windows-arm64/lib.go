//go:build windows && arm64

// Package lib holds the Rustleaks DLL for Windows on ARM64.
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
	DLLSHA256 = "9a1fd86287e622f40ba2e6c8acc2631264ccc71c5d69a802e3abfad7cb87f27c"
	// DLLGzipSHA256 is the SHA-256 of DLLGzip, in lowercase hex.
	DLLGzipSHA256 = "242b85b252cf14495e49f4cca08b74995c4d9062195df277027e1eefe32d5c31"
)
