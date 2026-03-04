//go:generate go run ./cmd/gen

// Package momopack provides bit-packing compression for blocks of uint32 values.
//
// On arm64, BitPacker4x is backed by NEON-accelerated assembly.
// On amd64, BitPacker4x is backed by AVX2-accelerated assembly.
// On other platforms, a pure-Go scalar implementation is used.
//
// Users who need a specific implementation can import momopack/scalar,
// momopack/neon (arm64), or momopack/avx2 (amd64) directly.
package momopack

// BlockLen4x is the number of uint32 values per BitPacker4x block (32 groups of 4).
const BlockLen4x = 128

// CompressedBlockSize4x returns the byte size of a compressed block for the given bit width.
func CompressedBlockSize4x(numBits uint8) int {
	return int(numBits) * BlockLen4x / 8
}
