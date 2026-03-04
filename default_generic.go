//go:build !arm64 && !amd64

package momopack

import "github.com/embedded-momo/momopack/scalar"

// BitPacker4x is an alias for the scalar implementation on other platforms.
type BitPacker4x = scalar.BitPacker4x

// NewBitPacker4x returns a BitPacker4x backed by the scalar implementation.
func NewBitPacker4x() BitPacker4x { return scalar.New() }
