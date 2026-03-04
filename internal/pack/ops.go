// Package pack contains the shared internals for bitpacking implementations.
package pack

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
)

const BlockLen = 128

func CompressedBlockSize(numBits uint8) int {
	return int(numBits) * BlockLen / 8
}

// ---------------------------------------------------------------------------
// 4-wide scalar data type and operations
// ---------------------------------------------------------------------------

type DataType [4]uint32

func Set1(v uint32) DataType { return DataType{v, v, v, v} }

func RightShift32(el DataType, shift int) DataType {
	s := uint(shift)
	return DataType{el[0] >> s, el[1] >> s, el[2] >> s, el[3] >> s}
}

func LeftShift32(el DataType, shift int) DataType {
	s := uint(shift)
	return DataType{el[0] << s, el[1] << s, el[2] << s, el[3] << s}
}

func OpOr(a, b DataType) DataType {
	return DataType{a[0] | b[0], a[1] | b[1], a[2] | b[2], a[3] | b[3]}
}

func OpAnd(a, b DataType) DataType {
	return DataType{a[0] & b[0], a[1] & b[1], a[2] & b[2], a[3] & b[3]}
}

func OrCollapseToU32(acc DataType) uint32 {
	return (acc[0] | acc[1]) | (acc[2] | acc[3])
}

func ComputeDelta(curr, prev DataType) DataType {
	return DataType{
		curr[0] - prev[3],
		curr[1] - curr[0],
		curr[2] - curr[1],
		curr[3] - curr[2],
	}
}

func IntegrateDelta(offset, delta DataType) DataType {
	el0 := offset[3] + delta[0]
	el1 := el0 + delta[1]
	el2 := el1 + delta[2]
	el3 := el2 + delta[3]
	return DataType{el0, el1, el2, el3}
}

func DtAdd(a, b DataType) DataType {
	return DataType{a[0] + b[0], a[1] + b[1], a[2] + b[2], a[3] + b[3]}
}

func DtSub(a, b DataType) DataType {
	return DataType{a[0] - b[0], a[1] - b[1], a[2] - b[2], a[3] - b[3]}
}

// ---------------------------------------------------------------------------
// Load / Store helpers
// ---------------------------------------------------------------------------

func LoadFromU32s(data []uint32, groupIdx int) DataType {
	i := groupIdx << 2
	_ = data[i+3]
	return DataType{data[i], data[i+1], data[i+2], data[i+3]}
}

func StoreToU32s(data []uint32, groupIdx int, val DataType) {
	i := groupIdx << 2
	_ = data[i+3]
	data[i] = val[0]
	data[i+1] = val[1]
	data[i+2] = val[2]
	data[i+3] = val[3]
}

func LoadFromBytes(data []byte, groupIdx int) DataType {
	i := groupIdx << 4
	_ = data[i+15]
	return DataType{
		binary.LittleEndian.Uint32(data[i:]),
		binary.LittleEndian.Uint32(data[i+4:]),
		binary.LittleEndian.Uint32(data[i+8:]),
		binary.LittleEndian.Uint32(data[i+12:]),
	}
}

func StoreToBytes(data []byte, groupIdx int, val DataType) {
	i := groupIdx << 4
	_ = data[i+15]
	binary.LittleEndian.PutUint32(data[i:], val[0])
	binary.LittleEndian.PutUint32(data[i+4:], val[1])
	binary.LittleEndian.PutUint32(data[i+8:], val[2])
	binary.LittleEndian.PutUint32(data[i+12:], val[3])
}

func MostSignificantBit(v uint32) uint8 {
	if v == 0 {
		return 0
	}
	return uint8(32 - bits.LeadingZeros32(v))
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func AssertBlockLen(data []uint32) {
	if len(data) != BlockLen {
		panic(fmt.Sprintf("`decompressed`'s len is not `BLOCK_LEN=%d`", BlockLen))
	}
}

func AssertOutputLen(data []uint32) {
	if len(data) < BlockLen {
		panic(fmt.Sprintf("output array too small: %d < %d", len(data), BlockLen))
	}
}

// ---------------------------------------------------------------------------
// Pack32 / Unpack32 for numBits=32 (simple copy)
// ---------------------------------------------------------------------------

func Pack32Plain(input []uint32, output []byte) int {
	const numBytes = 32 * BlockLen / 8
	if len(input) != BlockLen {
		panic(fmt.Sprintf("input length %d, expected %d", len(input), BlockLen))
	}
	if len(output) < numBytes {
		panic(fmt.Sprintf("output too small: %d < %d", len(output), numBytes))
	}
	for i := 0; i < 32; i++ {
		StoreToBytes(output, i, LoadFromU32s(input, i))
	}
	return numBytes
}

func Unpack32Plain(compressed []byte, decompressed []uint32) int {
	const numBytes = 32 * BlockLen / 8
	if len(compressed) < numBytes {
		panic(fmt.Sprintf("compressed too small: %d < %d", len(compressed), numBytes))
	}
	for i := 0; i < 32; i++ {
		StoreToU32s(decompressed, i, LoadFromBytes(compressed, i))
	}
	return numBytes
}

// ---------------------------------------------------------------------------
// Delta encode / decode helpers
// ---------------------------------------------------------------------------

func DeltaEncode(input, output []uint32, initial uint32) {
	prev := Set1(initial)
	for i := 0; i < 32; i++ {
		cur := LoadFromU32s(input, i)
		StoreToU32s(output, i, ComputeDelta(cur, prev))
		prev = cur
	}
}

func StrictDeltaEncode(input, output []uint32, initial uint32) {
	prev := Set1(initial)
	one := Set1(1)
	for i := 0; i < 32; i++ {
		cur := LoadFromU32s(input, i)
		StoreToU32s(output, i, DtSub(ComputeDelta(cur, prev), one))
		prev = cur
	}
}

func DeltaIntegrateInPlace(data []uint32, initial uint32) {
	prev := Set1(initial)
	for i := 0; i < 32; i++ {
		delta := LoadFromU32s(data, i)
		prev = IntegrateDelta(prev, delta)
		StoreToU32s(data, i, prev)
	}
}

func StrictDeltaIntegrateInPlace(data []uint32, initial uint32) {
	prev := Set1(initial)
	one := Set1(1)
	for i := 0; i < 32; i++ {
		delta := LoadFromU32s(data, i)
		prev = IntegrateDelta(prev, DtAdd(delta, one))
		StoreToU32s(data, i, prev)
	}
}

// ---------------------------------------------------------------------------
// NumBits (shared logic, called by both scalar and neon)
// ---------------------------------------------------------------------------

func NumBits(decompressed []uint32) uint8 {
	AssertBlockLen(decompressed)
	acc := LoadFromU32s(decompressed, 0)
	for i := 1; i < 32; i++ {
		acc = OpOr(acc, LoadFromU32s(decompressed, i))
	}
	return MostSignificantBit(OrCollapseToU32(acc))
}

func NumBitsSorted(initial uint32, decompressed []uint32) uint8 {
	AssertBlockLen(decompressed)
	initialVec := Set1(initial)
	first := LoadFromU32s(decompressed, 0)
	acc := ComputeDelta(first, initialVec)
	prev := first

	for i := 1; i < 31; i++ {
		cur := LoadFromU32s(decompressed, i)
		acc = OpOr(acc, ComputeDelta(cur, prev))
		prev = cur
	}

	cur := LoadFromU32s(decompressed, 31)
	acc = OpOr(acc, ComputeDelta(cur, prev))
	return MostSignificantBit(OrCollapseToU32(acc))
}

func NumBitsStrictlySorted(initial *uint32, decompressed []uint32) uint8 {
	AssertBlockLen(decompressed)
	initVal := uint32(math.MaxUint32)
	if initial != nil {
		initVal = *initial
	}
	initialVec := Set1(initVal)
	first := LoadFromU32s(decompressed, 0)
	one := Set1(1)
	acc := DtSub(ComputeDelta(first, initialVec), one)
	prev := first

	for i := 1; i < 31; i++ {
		cur := LoadFromU32s(decompressed, i)
		acc = OpOr(acc, DtSub(ComputeDelta(cur, prev), one))
		prev = cur
	}

	cur := LoadFromU32s(decompressed, 31)
	acc = OpOr(acc, DtSub(ComputeDelta(cur, prev), one))
	return MostSignificantBit(OrCollapseToU32(acc))
}
