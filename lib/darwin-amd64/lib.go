//go:build darwin && amd64

// Package lib links the Rustleaks native library for macOS on x86_64.
//
// It is part of github.com/joshgarnett/rustleaks-go, which imports it on
// this platform. It has no API. Release 0.3.0-alpha.2 of Rustleaks built
// native/librustleaks_ffi.a.
package lib

// The native package holds the archive and links it with cgo.
import _ "github.com/joshgarnett/rustleaks-go/lib/darwin-amd64/native"
