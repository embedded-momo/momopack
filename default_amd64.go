//go:build amd64

package momopack

import "github.com/embedded-momo/momopack/avx2"

// BitPacker4x is an alias for the AVX2-accelerated implementation on amd64.
type BitPacker4x = avx2.BitPacker4x

// NewBitPacker4x returns a BitPacker4x backed by AVX2 acceleration.
func NewBitPacker4x() BitPacker4x { return avx2.New() }
