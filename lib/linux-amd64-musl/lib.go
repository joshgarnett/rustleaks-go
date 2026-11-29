//go:build linux && amd64 && musl

// Package lib links the Rustleaks native library for Linux on x86_64 with musl.
//
// It is part of github.com/joshgarnett/rustleaks-go, which imports it on
// this platform. It has no API. Release 0.3.0-alpha.3 of Rustleaks built
// native/librustleaks_ffi.a.
package lib

// The native package holds the archive and links it with cgo.
import _ "github.com/joshgarnett/rustleaks-go/lib/linux-amd64-musl/native"
