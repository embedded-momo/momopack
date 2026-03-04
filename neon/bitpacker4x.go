//go:build arm64

package neon

import (
	"math"

	"github.com/embedded-momo/momopack/internal/pack"
)

const BlockLen = pack.BlockLen

// BitPacker4x packs integers in groups of 4, using ARM NEON SIMD
// instructions to accelerate the core pack/unpack loops.
// One block must contain 128 integers.
type BitPacker4x struct{}

func New() BitPacker4x { return BitPacker4x{} }

func CompressedBlockSize(numBits uint8) int { return pack.CompressedBlockSize(numBits) }

// ---------------------------------------------------------------------------
// Public methods
// ---------------------------------------------------------------------------

func (BitPacker4x) Compress(decompressed []uint32, compressed []byte, numBits uint8) int {
	if numBits == 0 {
		return 0
	}
	if numBits == 32 {
		return pack.Pack32Plain(decompressed, compressed)
	}
	return neonPackDispatch(numBits, &decompressed[0], &compressed[0])
}

func (BitPacker4x) CompressSorted(initial uint32, decompressed []uint32, compressed []byte, numBits uint8) int {
	if numBits == 0 {
		return 0
	}
	var buf [BlockLen]uint32
	pack.DeltaEncode(decompressed, buf[:], initial)
	if numBits == 32 {
		return pack.Pack32Plain(buf[:], compressed)
	}
	return neonPackDispatch(numBits, &buf[0], &compressed[0])
}

func (BitPacker4x) CompressStrictlySorted(initial *uint32, decompressed []uint32, compressed []byte, numBits uint8) int {
	initVal := uint32(math.MaxUint32)
	if initial != nil {
		initVal = *initial
	}
	if numBits == 0 {
		return 0
	}
	var buf [BlockLen]uint32
	pack.StrictDeltaEncode(decompressed, buf[:], initVal)
	if numBits == 32 {
		return pack.Pack32Plain(buf[:], compressed)
	}
	return neonPackDispatch(numBits, &buf[0], &compressed[0])
}

func (BitPacker4x) Decompress(compressed []byte, decompressed []uint32, numBits uint8) int {
	pack.AssertOutputLen(decompressed)
	if numBits == 0 {
		for i := range decompressed[:BlockLen] {
			decompressed[i] = 0
		}
		return 0
	}
	if numBits == 32 {
		return pack.Unpack32Plain(compressed, decompressed)
	}
	return neonUnpackDispatch(numBits, &compressed[0], &decompressed[0])
}

func (BitPacker4x) DecompressSorted(initial uint32, compressed []byte, decompressed []uint32, numBits uint8) int {
	pack.AssertOutputLen(decompressed)
	if numBits == 0 {
		for i := range decompressed[:BlockLen] {
			decompressed[i] = 0
		}
	} else if numBits == 32 {
		pack.Unpack32Plain(compressed, decompressed)
	} else {
		neonUnpackDispatch(numBits, &compressed[0], &decompressed[0])
	}
	pack.DeltaIntegrateInPlace(decompressed[:BlockLen], initial)
	return pack.CompressedBlockSize(numBits)
}

func (BitPacker4x) DecompressStrictlySorted(initial *uint32, compressed []byte, decompressed []uint32, numBits uint8) int {
	pack.AssertOutputLen(decompressed)
	initVal := uint32(math.MaxUint32)
	if initial != nil {
		initVal = *initial
	}
	if numBits == 0 {
		for i := range decompressed[:BlockLen] {
			decompressed[i] = 0
		}
	} else if numBits == 32 {
		pack.Unpack32Plain(compressed, decompressed)
	} else {
		neonUnpackDispatch(numBits, &compressed[0], &decompressed[0])
	}
	pack.StrictDeltaIntegrateInPlace(decompressed[:BlockLen], initVal)
	return pack.CompressedBlockSize(numBits)
}

func (BitPacker4x) NumBits(decompressed []uint32) uint8 {
	return pack.NumBits(decompressed)
}

func (BitPacker4x) NumBitsSorted(initial uint32, decompressed []uint32) uint8 {
	return pack.NumBitsSorted(initial, decompressed)
}

func (BitPacker4x) NumBitsStrictlySorted(initial *uint32, decompressed []uint32) uint8 {
	return pack.NumBitsStrictlySorted(initial, decompressed)
}
