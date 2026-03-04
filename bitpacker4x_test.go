package momopack

import (
	"encoding/binary"
	"math"
	"math/bits"
	"math/rand"
	"testing"
)

func generateArray(n int, maxNumBits uint8) []uint32 {
	rng := rand.New(rand.NewSource(1))
	var maxVal uint64
	if maxNumBits >= 32 {
		maxVal = 1 << 32
	} else {
		maxVal = 1 << maxNumBits
	}
	result := make([]uint32, n)
	for i := range result {
		result[i] = uint32(rng.Int63n(int64(maxVal)))
	}
	return result
}

func integrateData(initial uint32, data []uint32) {
	cumul := initial
	for i := range data {
		cumul += data[i]
		data[i] = cumul
	}
}

func strictIntegrateData(initial *uint32, data []uint32) {
	cumul := uint32(math.MaxUint32)
	if initial != nil {
		cumul = *initial
	}
	for i := range data {
		cumul += data[i] + 1
		data[i] = cumul
	}
}

func computeMaxBits(block []uint32) uint8 {
	var m uint8
	for _, v := range block {
		if b := uint8(bits.Len32(v)); b > m {
			m = b
		}
	}
	return m
}

// ---------------------------------------------------------------------------
// NumBits
// ---------------------------------------------------------------------------

func TestNumBits(t *testing.T) {
	bp := NewBitPacker4x()
	for numBits := uint8(0); numBits < 32; numBits++ {
		for pos := 0; pos < BlockLen4x; pos++ {
			vals := make([]uint32, BlockLen4x)
			if numBits > 0 {
				vals[pos] = 1 << (numBits - 1)
			}
			got := bp.NumBits(vals)
			if got != numBits {
				t.Fatalf("NumBits: pos=%d expected=%d got=%d", pos, numBits, got)
			}
		}
	}
}

func TestNumBitsBlockTooLong(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for block too long")
		}
	}()
	bp := NewBitPacker4x()
	v := make([]uint32, BlockLen4x+1)
	bp.NumBits(v)
}

func TestNumBitsBlockTooShort(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic for block too short")
		}
	}()
	bp := NewBitPacker4x()
	v := make([]uint32, BlockLen4x-1)
	bp.NumBits(v)
}

// ---------------------------------------------------------------------------
// Round-trip: plain compress / decompress
// ---------------------------------------------------------------------------

func testCompressDecompress(t *testing.T, block []uint32, expectedNumBits uint8) {
	t.Helper()
	bp := NewBitPacker4x()

	numBits := bp.NumBits(block)
	if numBits != expectedNumBits {
		t.Fatalf("NumBits: expected=%d got=%d", expectedNumBits, numBits)
	}

	compressed := make([]byte, 4*BlockLen4x)
	bp.Compress(block, compressed, numBits)

	compressedLen := CompressedBlockSize4x(numBits)
	for _, b := range compressed[compressedLen:] {
		if b != 0 {
			t.Fatal("non-zero byte beyond compressed length")
		}
	}

	result := make([]uint32, BlockLen4x)
	bp.Decompress(compressed[:compressedLen], result, numBits)

	for i := range block {
		if block[i] != result[i] {
			t.Fatalf("mismatch at index %d: expected=%d got=%d (numBits=%d)", i, block[i], result[i], numBits)
		}
	}
}

func TestCompressDecompress(t *testing.T) {
	numBlocks := (1 << 15) / BlockLen4x
	n := numBlocks * BlockLen4x
	for numBits := uint8(0); numBits <= 32; numBits++ {
		data := generateArray(n, numBits)
		for i := 0; i < numBlocks; i++ {
			block := data[i*BlockLen4x : (i+1)*BlockLen4x]
			testCompressDecompress(t, block, computeMaxBits(block))
		}
	}
}

// ---------------------------------------------------------------------------
// Round-trip: delta (sorted) compress / decompress
// ---------------------------------------------------------------------------

func testCompressDecompressDelta(t *testing.T, block []uint32, expectedNumBits uint8) {
	t.Helper()
	bp := NewBitPacker4x()

	for initial := uint32(0); initial < 2; initial++ {
		original := make([]uint32, len(block))
		copy(original, block)
		integrateData(initial, original)

		numBits := bp.NumBitsSorted(initial, original)
		if numBits != expectedNumBits {
			t.Fatalf("NumBitsSorted: initial=%d expected=%d got=%d", initial, expectedNumBits, numBits)
		}

		compressed := make([]byte, 4*BlockLen4x)
		bp.CompressSorted(initial, original, compressed, numBits)

		compressedLen := CompressedBlockSize4x(numBits)
		for _, b := range compressed[compressedLen:] {
			if b != 0 {
				t.Fatal("non-zero byte beyond compressed length")
			}
		}

		result := make([]uint32, BlockLen4x)
		bp.DecompressSorted(initial, compressed[:compressedLen], result, numBits)

		for i := range original {
			if original[i] != result[i] {
				t.Fatalf("mismatch at index %d: expected=%d got=%d (numBits=%d, initial=%d)",
					i, original[i], result[i], numBits, initial)
			}
		}
	}
}

func TestCompressDecompressDelta(t *testing.T) {
	numBlocks := (1 << 15) / BlockLen4x
	n := numBlocks * BlockLen4x
	for numBits := uint8(0); numBits <= 32; numBits++ {
		data := generateArray(n, numBits)
		for i := 0; i < numBlocks; i++ {
			block := data[i*BlockLen4x : (i+1)*BlockLen4x]
			testCompressDecompressDelta(t, block, computeMaxBits(block))
		}
	}
}

// ---------------------------------------------------------------------------
// Round-trip: strict delta (strictly sorted) compress / decompress
// ---------------------------------------------------------------------------

func testCompressDecompressStrictDelta(t *testing.T, block []uint32, expectedNumBits uint8) {
	t.Helper()
	bp := NewBitPacker4x()
	zero := uint32(0)
	one := uint32(1)
	initials := []*uint32{nil, &zero, &one}

	for _, initial := range initials {
		original := make([]uint32, len(block))
		copy(original, block)
		strictIntegrateData(initial, original)

		numBits := bp.NumBitsStrictlySorted(initial, original)
		if numBits != expectedNumBits {
			t.Fatalf("NumBitsStrictlySorted: expected=%d got=%d (initial=%v)",
				expectedNumBits, numBits, initial)
		}

		compressed := make([]byte, 4*BlockLen4x)
		bp.CompressStrictlySorted(initial, original, compressed, numBits)

		compressedLen := CompressedBlockSize4x(numBits)
		for _, b := range compressed[compressedLen:] {
			if b != 0 {
				t.Fatal("non-zero byte beyond compressed length")
			}
		}

		result := make([]uint32, BlockLen4x)
		bp.DecompressStrictlySorted(initial, compressed[:compressedLen], result, numBits)

		for i := range original {
			if original[i] != result[i] {
				t.Fatalf("mismatch at index %d: expected=%d got=%d (numBits=%d)",
					i, original[i], result[i], numBits)
			}
		}
	}
}

func TestCompressDecompressStrictDelta(t *testing.T) {
	numBlocks := (1 << 15) / BlockLen4x
	n := numBlocks * BlockLen4x
	for numBits := uint8(0); numBits <= 32; numBits++ {
		data := generateArray(n, numBits)
		for i := 0; i < numBlocks; i++ {
			block := data[i*BlockLen4x : (i+1)*BlockLen4x]
			testCompressDecompressStrictDelta(t, block, computeMaxBits(block))
		}
	}
}

// ---------------------------------------------------------------------------
// Edge cases
// ---------------------------------------------------------------------------

func TestCompressDecompressZeroBits(t *testing.T) {
	bp := NewBitPacker4x()
	block := make([]uint32, BlockLen4x)

	numBits := bp.NumBits(block)
	if numBits != 0 {
		t.Fatalf("expected 0 bits for all-zero block, got %d", numBits)
	}

	compressed := make([]byte, 4*BlockLen4x)
	n := bp.Compress(block, compressed, 0)
	if n != 0 {
		t.Fatalf("expected 0 compressed bytes, got %d", n)
	}

	result := make([]uint32, BlockLen4x)
	for i := range result {
		result[i] = 0xDEADBEEF
	}
	bp.Decompress(compressed[:0], result, 0)
	for i, v := range result {
		if v != 0 {
			t.Fatalf("index %d: expected 0, got %d", i, v)
		}
	}
}

func TestCompressDecompress32Bits(t *testing.T) {
	bp := NewBitPacker4x()
	block := make([]uint32, BlockLen4x)
	for i := range block {
		block[i] = uint32(i) | (1 << 31)
	}

	numBits := bp.NumBits(block)
	if numBits != 32 {
		t.Fatalf("expected 32 bits, got %d", numBits)
	}

	compressed := make([]byte, 4*BlockLen4x)
	n := bp.Compress(block, compressed, 32)
	if n != 4*BlockLen4x {
		t.Fatalf("expected %d compressed bytes, got %d", 4*BlockLen4x, n)
	}

	result := make([]uint32, BlockLen4x)
	bp.Decompress(compressed, result, 32)
	for i := range block {
		if block[i] != result[i] {
			t.Fatalf("index %d: expected %d, got %d", i, block[i], result[i])
		}
	}
}

// ---------------------------------------------------------------------------
// Fuzz: round-trip
// ---------------------------------------------------------------------------

func bytesToBlock(data []byte) (block []uint32, ok bool) {
	const need = BlockLen4x * 4
	if len(data) < need {
		return nil, false
	}
	block = make([]uint32, BlockLen4x)
	for i := range block {
		block[i] = binary.LittleEndian.Uint32(data[i*4:])
	}
	return block, true
}

func FuzzCompressDecompress(f *testing.F) {
	f.Add(make([]byte, BlockLen4x*4))
	f.Add(func() []byte {
		b := make([]byte, BlockLen4x*4)
		for i := 0; i < BlockLen4x; i++ {
			binary.LittleEndian.PutUint32(b[i*4:], uint32(i*7+3))
		}
		return b
	}())

	f.Fuzz(func(t *testing.T, data []byte) {
		block, ok := bytesToBlock(data)
		if !ok {
			return
		}
		bp := NewBitPacker4x()
		numBits := bp.NumBits(block)

		compressed := make([]byte, 4*BlockLen4x)
		bp.Compress(block, compressed, numBits)

		result := make([]uint32, BlockLen4x)
		bp.Decompress(compressed[:CompressedBlockSize4x(numBits)], result, numBits)

		for i := range block {
			if block[i] != result[i] {
				t.Fatalf("index %d: expected %d got %d (numBits=%d)", i, block[i], result[i], numBits)
			}
		}
	})
}

func FuzzCompressDecompressSorted(f *testing.F) {
	f.Add(make([]byte, BlockLen4x*4), uint32(0))
	f.Add(make([]byte, BlockLen4x*4), uint32(42))

	f.Fuzz(func(t *testing.T, data []byte, initial uint32) {
		deltas, ok := bytesToBlock(data)
		if !ok {
			return
		}
		// Build non-decreasing sequence from deltas masked to 16 bits
		// to avoid overflow creating non-sorted data.
		block := make([]uint32, BlockLen4x)
		cumul := initial
		for i := range block {
			cumul += deltas[i] & 0xFFFF
			block[i] = cumul
		}

		bp := NewBitPacker4x()
		numBits := bp.NumBitsSorted(initial, block)

		compressed := make([]byte, 4*BlockLen4x)
		bp.CompressSorted(initial, block, compressed, numBits)

		result := make([]uint32, BlockLen4x)
		bp.DecompressSorted(initial, compressed[:CompressedBlockSize4x(numBits)], result, numBits)

		for i := range block {
			if block[i] != result[i] {
				t.Fatalf("index %d: expected %d got %d (numBits=%d, initial=%d)", i, block[i], result[i], numBits, initial)
			}
		}
	})
}

func FuzzCompressDecompressStrictlySorted(f *testing.F) {
	f.Add(make([]byte, BlockLen4x*4), uint32(0))
	f.Add(make([]byte, BlockLen4x*4), uint32(100))

	f.Fuzz(func(t *testing.T, data []byte, initial uint32) {
		deltas, ok := bytesToBlock(data)
		if !ok {
			return
		}
		// Build strictly increasing sequence: each step adds at least 1,
		// plus a delta masked to 14 bits to avoid overflow.
		block := make([]uint32, BlockLen4x)
		cumul := initial
		for i := range block {
			cumul += (deltas[i] & 0x3FFF) + 1
			block[i] = cumul
		}

		initPtr := &initial
		bp := NewBitPacker4x()
		numBits := bp.NumBitsStrictlySorted(initPtr, block)

		compressed := make([]byte, 4*BlockLen4x)
		bp.CompressStrictlySorted(initPtr, block, compressed, numBits)

		result := make([]uint32, BlockLen4x)
		bp.DecompressStrictlySorted(initPtr, compressed[:CompressedBlockSize4x(numBits)], result, numBits)

		for i := range block {
			if block[i] != result[i] {
				t.Fatalf("index %d: expected %d got %d (numBits=%d, initial=%d)", i, block[i], result[i], numBits, initial)
			}
		}
	})
}
