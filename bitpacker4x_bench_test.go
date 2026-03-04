package momopack

import (
	"fmt"
	"testing"
)

var benchNumBits = []uint8{1, 4, 8, 12, 16, 20, 24, 28, 31}

func benchData(numBits uint8) []uint32 {
	return generateArray(BlockLen4x, numBits)
}

func sortedBenchData(numBits uint8, initial uint32) []uint32 {
	data := generateArray(BlockLen4x, numBits)
	integrateData(initial, data)
	return data
}

func strictSortedBenchData(numBits uint8, initial *uint32) []uint32 {
	data := generateArray(BlockLen4x, numBits)
	strictIntegrateData(initial, data)
	return data
}

// ---------------------------------------------------------------------------
// Compress
// ---------------------------------------------------------------------------

func BenchmarkCompress(b *testing.B) {
	bp := NewBitPacker4x()
	for _, nb := range benchNumBits {
		data := benchData(nb)
		compressed := make([]byte, 4*BlockLen4x)
		b.Run(fmt.Sprintf("bits=%d", nb), func(b *testing.B) {
			b.SetBytes(int64(BlockLen4x * 4))
			for b.Loop() {
				bp.Compress(data, compressed, nb)
			}
		})
	}
}

func BenchmarkCompressSorted(b *testing.B) {
	bp := NewBitPacker4x()
	for _, nb := range benchNumBits {
		data := sortedBenchData(nb, 0)
		compressed := make([]byte, 4*BlockLen4x)
		b.Run(fmt.Sprintf("bits=%d", nb), func(b *testing.B) {
			b.SetBytes(int64(BlockLen4x * 4))
			for b.Loop() {
				bp.CompressSorted(0, data, compressed, nb)
			}
		})
	}
}

func BenchmarkCompressStrictlySorted(b *testing.B) {
	bp := NewBitPacker4x()
	zero := uint32(0)
	for _, nb := range benchNumBits {
		data := strictSortedBenchData(nb, &zero)
		compressed := make([]byte, 4*BlockLen4x)
		b.Run(fmt.Sprintf("bits=%d", nb), func(b *testing.B) {
			b.SetBytes(int64(BlockLen4x * 4))
			for b.Loop() {
				bp.CompressStrictlySorted(&zero, data, compressed, nb)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Decompress
// ---------------------------------------------------------------------------

func BenchmarkDecompress(b *testing.B) {
	bp := NewBitPacker4x()
	for _, nb := range benchNumBits {
		data := benchData(nb)
		compressed := make([]byte, 4*BlockLen4x)
		bp.Compress(data, compressed, nb)
		cLen := CompressedBlockSize4x(nb)
		result := make([]uint32, BlockLen4x)
		b.Run(fmt.Sprintf("bits=%d", nb), func(b *testing.B) {
			b.SetBytes(int64(BlockLen4x * 4))
			for b.Loop() {
				bp.Decompress(compressed[:cLen], result, nb)
			}
		})
	}
}

func BenchmarkDecompressSorted(b *testing.B) {
	bp := NewBitPacker4x()
	for _, nb := range benchNumBits {
		data := sortedBenchData(nb, 0)
		compressed := make([]byte, 4*BlockLen4x)
		bp.CompressSorted(0, data, compressed, nb)
		cLen := CompressedBlockSize4x(nb)
		result := make([]uint32, BlockLen4x)
		b.Run(fmt.Sprintf("bits=%d", nb), func(b *testing.B) {
			b.SetBytes(int64(BlockLen4x * 4))
			for b.Loop() {
				bp.DecompressSorted(0, compressed[:cLen], result, nb)
			}
		})
	}
}

func BenchmarkDecompressStrictlySorted(b *testing.B) {
	bp := NewBitPacker4x()
	zero := uint32(0)
	for _, nb := range benchNumBits {
		data := strictSortedBenchData(nb, &zero)
		compressed := make([]byte, 4*BlockLen4x)
		bp.CompressStrictlySorted(&zero, data, compressed, nb)
		cLen := CompressedBlockSize4x(nb)
		result := make([]uint32, BlockLen4x)
		b.Run(fmt.Sprintf("bits=%d", nb), func(b *testing.B) {
			b.SetBytes(int64(BlockLen4x * 4))
			for b.Loop() {
				bp.DecompressStrictlySorted(&zero, compressed[:cLen], result, nb)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// NumBits
// ---------------------------------------------------------------------------

func BenchmarkNumBits(b *testing.B) {
	bp := NewBitPacker4x()
	data := benchData(16)
	b.SetBytes(int64(BlockLen4x * 4))
	for b.Loop() {
		bp.NumBits(data)
	}
}

func BenchmarkNumBitsSorted(b *testing.B) {
	bp := NewBitPacker4x()
	data := sortedBenchData(16, 0)
	b.SetBytes(int64(BlockLen4x * 4))
	for b.Loop() {
		bp.NumBitsSorted(0, data)
	}
}
