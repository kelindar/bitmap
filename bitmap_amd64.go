// Copyright (c) Roman Atachiants and contributors. All rights reserved.
// Licensed under the MIT license. See LICENSE file in the project root for details.

//go:build !noasm && amd64

package bitmap

import (
	"unsafe"

	"golang.org/x/sys/cpu"
)

var (
	hasBMI1 = cpu.X86.HasBMI1
	hasAvx2 = cpu.X86.HasAVX2

	// The AVX-512 kernels are built for the F, DQ and VPOPCNTDQ subsets: the
	// 512-bit VANDPS, VORPS and VXORPS they use belong to DQ, and Count uses
	// VPOPCNTQ.
	//
	// Asking for VPOPCNTDQ also keeps the path off the first processors with
	// AVX-512 (Skylake-X, Cascade Lake, Cooper Lake), which lack it. Those
	// lower the clock of a core that runs any 512-bit instruction, and keep
	// it low for a while: on a Xeon Platinum 8275CL from 3.6 to 3.1 GHz, which
	// made the code around the kernels 16% slower, while and, or and xor of
	// two bitmaps were no faster than with AVX2. They use the AVX2 kernels.
	hasAvx512 = cpu.X86.HasAVX512 && cpu.X86.HasAVX512DQ && cpu.X86.HasAVX512VPOPCNTDQ

	hasNEON = false
)

// And computes the intersection between two bitmaps and stores the result in the current bitmap
func (dst *Bitmap) And(other Bitmap, extra ...Bitmap) {
	max := minlen(*dst, other, extra)
	dst.shrink(max)
	if max == 0 {
		return
	}

	switch {
	case hasAvx512:
		switch len(extra) {
		case 0:
			_and_avx512(*dst, other)
		default:
			_and_many_avx512(*dst, pointersOf(other, extra))
		}
	case hasAvx2:
		switch len(extra) {
		case 0:
			_and(*dst, other)
		default:
			src := pointersOf(other, extra)
			if canFuse(*dst, src) {
				_and_four(*dst, src)
			} else {
				_and_many(*dst, src)
			}
		}
	default:
		and(*dst, max, other, extra)
		return
	}
}

// AndNot computes the difference between two bitmaps and stores the result in the current bitmap.
// Operation works as set subtract: dst - b
func (dst *Bitmap) AndNot(other Bitmap, extra ...Bitmap) {
	max := minlen(*dst, other, extra)
	if len(*dst) == 0 || (max == 0 && len(extra) == 0) {
		return
	}

	switch {
	case hasAvx512:
		switch len(extra) {
		case 0:
			_andn_avx512(*dst, other)
		default:
			if max == len(*dst) {
				_andn_many_avx512(*dst, pointersOf(other, extra))
			} else {
				foldEach(dst, _andn_avx512, other, extra)
			}
		}
	case hasAvx2:
		switch len(extra) {
		case 0:
			_andn(*dst, other)
		default:
			if max == len(*dst) {
				src := pointersOf(other, extra)
				if canFuse(*dst, src) {
					_andn_four(*dst, src)
				} else {
					_andn_many(*dst, src)
				}
			} else {
				foldEach(dst, _andn, other, extra)
			}
		}
	default:
		andn(*dst, other, extra)
		return
	}
}

// Or computes the union between two bitmaps and stores the result in the current bitmap
func (dst *Bitmap) Or(other Bitmap, extra ...Bitmap) {
	max := maxlen(*dst, other, extra)
	if max == 0 || (len(other) == 0 && len(extra) == 0) {
		return
	}

	dst.growFor(max, other, extra)
	switch {
	case hasAvx512:
		switch len(extra) {
		case 0:
			_or_avx512(*dst, other)
		default:
			// _or_many applies one word count to every input, so it only fits
			// sources that share a length; ragged ones are folded in one by one.
			if n := uniformLen(other, extra); n > 0 {
				_or_many_avx512((*dst)[:n], pointersOf(other, extra))
			} else {
				foldEach(dst, _or_avx512, other, extra)
			}
		}
	case hasAvx2:
		switch len(extra) {
		case 0:
			_or(*dst, other)
		default:
			if n := uniformLen(other, extra); n > 0 {
				out, src := (*dst)[:n], pointersOf(other, extra)
				if canFuse(out, src) {
					_or_four(out, src)
				} else {
					_or_many(out, src)
				}
			} else {
				foldEach(dst, _or, other, extra)
			}
		}
	default:
		or(*dst, other, extra)
	}
}

// Xor computes the symmetric difference between two bitmaps and stores the result in the current bitmap
func (dst *Bitmap) Xor(other Bitmap, extra ...Bitmap) {
	max := maxlen(*dst, other, extra)
	if max == 0 || (len(other) == 0 && len(extra) == 0) {
		return
	}

	dst.growFor(max, other, extra)
	switch {
	case hasAvx512:
		switch len(extra) {
		case 0:
			_xor_avx512(*dst, other)
		default:
			// _xor_many applies one word count to every input, so it only fits
			// sources that share a length; ragged ones are folded in one by one.
			if n := uniformLen(other, extra); n > 0 {
				_xor_many_avx512((*dst)[:n], pointersOf(other, extra))
			} else {
				foldEach(dst, _xor_avx512, other, extra)
			}
		}
	case hasAvx2:
		switch len(extra) {
		case 0:
			_xor(*dst, other)
		default:
			if n := uniformLen(other, extra); n > 0 {
				out, src := (*dst)[:n], pointersOf(other, extra)
				if canFuse(out, src) {
					_xor_four(out, src)
				} else {
					_xor_many(out, src)
				}
			} else {
				foldEach(dst, _xor, other, extra)
			}
		}
	default:
		xor(*dst, other, extra)
	}
}

// Count returns the number of elements in this bitmap
func (dst Bitmap) Count() int {
	if len(dst) == 0 {
		return 0
	}

	switch {
	case hasAvx512:
		res := _count_avx512(dst)
		return int(res)
	case hasAvx2:
		res := _count(dst)
		return int(res)
	default:
		return count(dst)
	}
}

// Each source covers dst. Fusion won through 64 KiB per bitmap on the i7-13700K.
// Keep larger batches on the chunked kernel. The fused C loop requires that
// no source overlaps dst, since earlier writes can affect subsequent reads.
func canFuse(dst Bitmap, src []*uint64) bool {
	if len(src) != 4 || len(dst) > 8192 {
		return false
	}
	start := uintptr(unsafe.Pointer(&dst[0]))
	size := uintptr(len(dst)) * unsafe.Sizeof(dst[0])
	for _, p := range src {
		addr := uintptr(unsafe.Pointer(p))
		if addr < start+size && start < addr+size {
			return false
		}
	}
	return true
}

func partialSum[T number](frame *[64]T, src []T, word uint64) T {
	if v, ok := any(src).([]int64); ok && hasBMI1 {
		return T(_sum64(v, word))
	}
	return reduce(leftPack(frame, src, word), opSum)
}

func partialMin[T number](frame *[64]T, src []T, word uint64) T {
	if v, ok := any(src).([]int64); ok && hasBMI1 {
		return T(_min64(v, word))
	}
	return reduce(leftPack(frame, src, word), opMin)
}

func partialMax[T number](frame *[64]T, src []T, word uint64) T {
	if v, ok := any(src).([]int64); ok && hasBMI1 {
		return T(_max64(v, word))
	}
	return reduce(leftPack(frame, src, word), opMax)
}
