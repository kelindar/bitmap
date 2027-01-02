// Copyright (c) Roman Atachiants and contributors. All rights reserved.
// Licensed under the MIT license. See LICENSE file in the project root for details.

//go:build !noasm && arm64

package bitmap

import (
	"golang.org/x/sys/cpu"
)

var (
	hasNEON = cpu.ARM64.HasASIMD

	hasAvx2   = false
	hasAvx512 = false
)

// And computes the intersection between two bitmaps and stores the result in the current bitmap
func (dst *Bitmap) And(other Bitmap, extra ...Bitmap) {
	max := minlen(*dst, other, extra)
	dst.shrink(max)
	if max == 0 {
		return
	}

	switch {
	case hasNEON:
		switch len(extra) {
		case 0:
			_and(*dst, other)
		default:
			_and_many(*dst, pointersOf(other, extra))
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
	case hasNEON:
		switch len(extra) {
		case 0:
			_andn(*dst, other)
		default:
			if max == len(*dst) {
				_andn_many(*dst, pointersOf(other, extra))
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
	case hasNEON:
		switch len(extra) {
		case 0:
			_or(*dst, other)
		default:
			// _or_many applies one word count to every input, so it only fits
			// sources that share a length; ragged ones are folded in one by one.
			if n := uniformLen(other, extra); n > 0 {
				_or_many((*dst)[:n], pointersOf(other, extra))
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
	case hasNEON:
		switch len(extra) {
		case 0:
			_xor(*dst, other)
		default:
			// _xor_many applies one word count to every input, so it only fits
			// sources that share a length; ragged ones are folded in one by one.
			if n := uniformLen(other, extra); n > 0 {
				_xor_many((*dst)[:n], pointersOf(other, extra))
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
	case hasNEON:
		res := _count(dst)
		return int(res)
	default:
		return count(dst)
	}
}
