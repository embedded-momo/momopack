// Package avx2 provides an AVX2-accelerated BitPacker4x implementation for amd64.
// It is used automatically by momopack when GOARCH=amd64.
//
// The implementation mirrors the NEON (arm64) algorithm: 4-wide SIMD (128-bit
// XMM registers) with fully unrolled pack/unpack for each bit width 1–31.
package avx2
