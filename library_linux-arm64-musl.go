//go:build linux && arm64 && musl

package rustleaks

// The platform module links the native library through cgo.
import _ "github.com/joshgarnett/rustleaks-go/lib/linux-arm64-musl"
