// Package scalar provides a pure-Go scalar BitPacker4x implementation.
// It is available on all platforms.
package scalar

import (
	"fmt"
	"math"

	"github.com/embedded-momo/momopack/internal/pack"
)

const BlockLen = pack.BlockLen

// BitPacker4x packs integers in groups of 4.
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
		return pack32(decompressed, compressed, noDelta{})
	}
	return packN(decompressed, compressed, int(numBits), noDelta{})
}

func (BitPacker4x) CompressSorted(initial uint32, decompressed []uint32, compressed []byte, numBits uint8) int {
	if numBits == 0 {
		return 0
	}
	dc := &deltaComputer{previous: pack.Set1(initial)}
	if numBits == 32 {
		return pack32(decompressed, compressed, dc)
	}
	return packN(decompressed, compressed, int(numBits), dc)
}

func (BitPacker4x) CompressStrictlySorted(initial *uint32, decompressed []uint32, compressed []byte, numBits uint8) int {
	initVal := uint32(math.MaxUint32)
	if initial != nil {
		initVal = *initial
	}
	if numBits == 0 {
		return 0
	}
	dc := &strictDeltaComputer{previous: pack.Set1(initVal)}
	if numBits == 32 {
		return pack32(decompressed, compressed, dc)
	}
	return packN(decompressed, compressed, int(numBits), dc)
}

func (BitPacker4x) Decompress(compressed []byte, decompressed []uint32, numBits uint8) int {
	pack.AssertOutputLen(decompressed)
	s := &storeSink{output: decompressed}
	if numBits == 0 {
		fillZero(s)
		return 0
	}
	if numBits == 32 {
		return unpack32(compressed, s)
	}
	return unpackN(compressed, s, int(numBits))
}

func (BitPacker4x) DecompressSorted(initial uint32, compressed []byte, decompressed []uint32, numBits uint8) int {
	pack.AssertOutputLen(decompressed)
	s := &deltaIntegrateSink{current: pack.Set1(initial), output: decompressed}
	if numBits == 0 {
		fillZero(s)
		return 0
	}
	if numBits == 32 {
		return unpack32(compressed, s)
	}
	return unpackN(compressed, s, int(numBits))
}

func (BitPacker4x) DecompressStrictlySorted(initial *uint32, compressed []byte, decompressed []uint32, numBits uint8) int {
	pack.AssertOutputLen(decompressed)
	initVal := uint32(math.MaxUint32)
	if initial != nil {
		initVal = *initial
	}
	s := &strictDeltaIntegrateSink{current: pack.Set1(initVal), output: decompressed}
	if numBits == 0 {
		fillZero(s)
		return 0
	}
	if numBits == 32 {
		return unpack32(compressed, s)
	}
	return unpackN(compressed, s, int(numBits))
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

// ---------------------------------------------------------------------------
// Transformer / Sink
// ---------------------------------------------------------------------------

type transformer interface {
	transform(data pack.DataType) pack.DataType
}

type noDelta struct{}

func (noDelta) transform(d pack.DataType) pack.DataType { return d }

type deltaComputer struct{ previous pack.DataType }

func (c *deltaComputer) transform(current pack.DataType) pack.DataType {
	result := pack.ComputeDelta(current, c.previous)
	c.previous = current
	return result
}

type strictDeltaComputer struct{ previous pack.DataType }

func (c *strictDeltaComputer) transform(current pack.DataType) pack.DataType {
	result := pack.ComputeDelta(current, c.previous)
	c.previous = current
	return pack.DtSub(result, pack.Set1(1))
}

type sink interface {
	process(data pack.DataType)
}

type storeSink struct {
	output []uint32
	idx    int
}

func (s *storeSink) process(data pack.DataType) {
	pack.StoreToU32s(s.output, s.idx, data)
	s.idx++
}

type deltaIntegrateSink struct {
	current pack.DataType
	output  []uint32
	idx     int
}

func (s *deltaIntegrateSink) process(delta pack.DataType) {
	s.current = pack.IntegrateDelta(s.current, delta)
	pack.StoreToU32s(s.output, s.idx, s.current)
	s.idx++
}

type strictDeltaIntegrateSink struct {
	current pack.DataType
	output  []uint32
	idx     int
}

func (s *strictDeltaIntegrateSink) process(delta pack.DataType) {
	s.current = pack.IntegrateDelta(s.current, pack.DtAdd(delta, pack.Set1(1)))
	pack.StoreToU32s(s.output, s.idx, s.current)
	s.idx++
}

// ---------------------------------------------------------------------------
// Core scalar pack / unpack
// ---------------------------------------------------------------------------

func packN[T transformer](input []uint32, output []byte, numBits int, t T) int {
	numBytes := numBits * pack.BlockLen / 8
	if len(input) != pack.BlockLen {
		panic(fmt.Sprintf("input length %d, expected %d", len(input), pack.BlockLen))
	}
	if len(output) < numBytes {
		panic(fmt.Sprintf("output too small: %d < %d (numBits=%d)", len(output), numBytes, numBits))
	}

	outIdx := 0
	outReg := t.transform(pack.LoadFromU32s(input, 0))

	for i := 1; i < 31; i++ {
		bitsFilled := i * numBits
		innerCursor := bitsFilled % 32
		remaining := 32 - innerCursor

		inReg := t.transform(pack.LoadFromU32s(input, i))

		if innerCursor > 0 {
			outReg = pack.OpOr(outReg, pack.LeftShift32(inReg, innerCursor))
		} else {
			outReg = inReg
		}

		if remaining <= numBits {
			pack.StoreToBytes(output, outIdx, outReg)
			outIdx++
			if remaining < numBits {
				outReg = pack.RightShift32(inReg, remaining)
			}
		}
	}

	inReg := t.transform(pack.LoadFromU32s(input, 31))
	outReg = pack.OpOr(outReg, pack.LeftShift32(inReg, 32-numBits))
	pack.StoreToBytes(output, outIdx, outReg)
	return numBytes
}

func pack32[T transformer](input []uint32, output []byte, t T) int {
	numBytes := 32 * pack.BlockLen / 8
	if len(input) != pack.BlockLen {
		panic(fmt.Sprintf("input length %d, expected %d", len(input), pack.BlockLen))
	}
	if len(output) < numBytes {
		panic(fmt.Sprintf("output too small: %d < %d", len(output), numBytes))
	}
	for i := 0; i < 32; i++ {
		pack.StoreToBytes(output, i, t.transform(pack.LoadFromU32s(input, i)))
	}
	return numBytes
}

func unpackN[S sink](compressed []byte, s S, numBits int) int {
	numBytes := numBits * pack.BlockLen / 8
	if len(compressed) < numBytes {
		panic(fmt.Sprintf("compressed too small: %d < %d (numBits=%d)", len(compressed), numBytes, numBits))
	}

	inIdx := 0
	mask := pack.Set1(uint32((uint64(1) << uint(numBits)) - 1))

	inReg := pack.LoadFromBytes(compressed, inIdx)
	s.process(pack.OpAnd(inReg, mask))

	for i := 1; i < 32; i++ {
		innerCursor := (i * numBits) % 32
		innerCapacity := 32 - innerCursor

		outReg := pack.OpAnd(pack.RightShift32(inReg, innerCursor), mask)

		if innerCapacity <= numBits && i != 31 {
			inIdx++
			inReg = pack.LoadFromBytes(compressed, inIdx)
			if innerCapacity < numBits {
				outReg = pack.OpOr(outReg, pack.OpAnd(pack.LeftShift32(inReg, innerCapacity), mask))
			}
		}

		s.process(outReg)
	}

	return numBytes
}

func unpack32[S sink](compressed []byte, s S) int {
	numBytes := 32 * pack.BlockLen / 8
	if len(compressed) < numBytes {
		panic(fmt.Sprintf("compressed too small: %d < %d", len(compressed), numBytes))
	}
	for i := 0; i < 32; i++ {
		s.process(pack.LoadFromBytes(compressed, i))
	}
	return numBytes
}

func fillZero[S sink](s S) {
	zero := pack.Set1(0)
	for i := 0; i < 32; i++ {
		s.process(zero)
	}
}
