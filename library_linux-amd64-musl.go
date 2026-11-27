//go:build linux && amd64 && musl

package rustleaks

// The platform module links the native library through cgo.
import _ "github.com/joshgarnett/rustleaks-go/lib/linux-amd64-musl"
