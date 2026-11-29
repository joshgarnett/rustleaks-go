//go:build windows && amd64

// Package lib holds the Rustleaks DLL for Windows on x86_64.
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
	DLLSHA256 = "f66255930924ab6f92f94ab66c8301446d9df21ccb589f0674fc64736c84a9d6"
	// DLLGzipSHA256 is the SHA-256 of DLLGzip, in lowercase hex.
	DLLGzipSHA256 = "87e23558095c8bb7bced8901686231e550cb544ee2ddef81964b500187261127"
)
