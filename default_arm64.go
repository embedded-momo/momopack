//go:build arm64

package momopack

import "github.com/embedded-momo/momopack/neon"

// BitPacker4x is an alias for the NEON-accelerated implementation on arm64.
type BitPacker4x = neon.BitPacker4x

// NewBitPacker4x returns a BitPacker4x backed by NEON acceleration.
func NewBitPacker4x() BitPacker4x { return neon.New() }
