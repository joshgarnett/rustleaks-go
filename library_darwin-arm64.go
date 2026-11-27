//go:build darwin && arm64

package rustleaks

// The platform module links the native library through cgo.
import _ "github.com/joshgarnett/rustleaks-go/lib/darwin-arm64"
