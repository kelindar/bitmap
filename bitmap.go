// Copyright (c) Roman Atachiants and contributors. All rights reserved.
// Licensed under the MIT license. See LICENSE file in the project root for details.

package bitmap

import (
	"math"
	"math/bits"
	"unsafe"
)

// Bitmap represents a scalar-backed bitmap index
type Bitmap []uint64

// Set sets the bit x in the bitmap and grows it if necessary.
func (dst *Bitmap) Set(x uint32) {
	blkAt := int(x >> 6)
	bitAt := int(x % 64)
	if size := len(*dst); blkAt >= size {
		dst.grow(blkAt)
	}

	(*dst)[blkAt] |= (1 << bitAt)
}

// Remove removes the bit x from the bitmap, but does not shrink it.
func (dst *Bitmap) Remove(x uint32) {
	if blkAt := int(x >> 6); blkAt < len(*dst) {
		bitAt := int(x % 64)
		(*dst)[blkAt] &^= (1 << bitAt)
	}
}

// Contains checks whether a value is contained in the bitmap or not.
func (dst Bitmap) Contains(x uint32) bool {
	blkAt := int(x >> 6)
	if size := len(dst); blkAt >= size {
		return false
	}

	bitAt := int(x % 64)
	return (dst[blkAt] & (1 << bitAt)) > 0
}

// Ones sets the entire bitmap to one.
func (dst Bitmap) Ones() {
	for i := 0; i < len(dst); i++ {
		dst[i] = 0xffffffffffffffff
	}
}

// Min get the smallest value stored in this bitmap, assuming the bitmap is not empty.
func (dst Bitmap) Min() (uint32, bool) {
	for blkAt, blk := range dst {
		if blk != 0x0 {
			return uint32(blkAt<<6 + bits.TrailingZeros64(blk)), true
		}
	}

	return 0, false
}

// Max get the largest value stored in this bitmap, assuming the bitmap is not empty.
func (dst Bitmap) Max() (uint32, bool) {
	var blk uint64
	for blkAt := len(dst) - 1; blkAt >= 0; blkAt-- {
		if blk = dst[blkAt]; blk != 0x0 {
			return uint32(blkAt<<6 + (63 - bits.LeadingZeros64(blk))), true
		}
	}
	return 0, false
}

// MinZero finds the first zero bit and returns its index, assuming the bitmap is not empty.
func (dst Bitmap) MinZero() (uint32, bool) {
	for blkAt, blk := range dst {
		if blk != 0xffffffffffffffff {
			return uint32(blkAt<<6 + bits.TrailingZeros64(^blk)), true
		}
	}
	return 0, false
}

// MaxZero get the last zero bit and return its index, assuming bitmap is not empty
func (dst Bitmap) MaxZero() (uint32, bool) {
	var blk uint64
	for blkAt := len(dst) - 1; blkAt >= 0; blkAt-- {
		if blk = dst[blkAt]; blk != 0xffffffffffffffff {
			return uint32(blkAt<<6 + (63 - bits.LeadingZeros64(^blk))), true
		}
	}
	return 0, false
}

// CountTo counts the number of elements in the bitmap up until the specified index. If until
// is math.MaxUint32, it will return the count. The count is non-inclusive of the index.
func (dst Bitmap) CountTo(until uint32) int {
	// Figure out the index of the last block
	blkUntil := int(until >> 6)
	bitUntil := until % 64

	// Compare blocks and not bits, a bitmap of the full range has 1<<32 bits which
	// does not fit in uint32.
	if until == math.MaxUint32 || blkUntil >= len(dst) {
		return dst.Count()
	}

	// Count the bits right before the last block
	sum := dst[:blkUntil].Count()

	// Count the bits at the end
	if bitUntil > 0 {
		sum += bits.OnesCount64(dst[blkUntil] << (64 - uint64(bitUntil)))
	}
	return sum
}

// Grow grows the bitmap size until we reach the desired bit.
func (dst *Bitmap) Grow(desiredBit uint32) {
	dst.grow(int(desiredBit >> 6))
}

// grow grows the size of the bitmap until we reach the desired block offset
func (dst *Bitmap) grow(blkAt int) {
	if len(*dst) > blkAt {
		return
	}

	// If there's space, resize the slice without copying.
	if cap(*dst) > blkAt {
		oldLen := len(*dst)
		*dst = (*dst)[:blkAt+1]
		clear((*dst)[oldLen:])
		return
	}

	old := *dst
	*dst = make(Bitmap, blkAt+1, resize(cap(old), blkAt+1))
	copy(*dst, old)
}

// growFor expands an Or or Xor destination without clearing an input that
// shares its spare capacity. Disjoint operands keep the usual in-place path.
func (dst *Bitmap) growFor(n int, other Bitmap, extra []Bitmap) {
	if n <= len(*dst) {
		return
	}
	if n <= cap(*dst) {
		tail := (*dst)[len(*dst):n]
		overlaps := func(src Bitmap) bool {
			return len(src) > 0 &&
				uintptr(unsafe.Pointer(&src[0])) <= uintptr(unsafe.Pointer(&tail[len(tail)-1])) &&
				uintptr(unsafe.Pointer(&tail[0])) <= uintptr(unsafe.Pointer(&src[len(src)-1]))
		}
		shared := overlaps(other)
		for _, src := range extra {
			shared = shared || overlaps(src)
		}
		if shared {
			// Force grow to allocate before it writes any new words.
			*dst = (*dst)[:len(*dst):len(*dst)]
		}
	}
	dst.grow(n - 1)
}

// shrink shrinks the size of the bitmap and resets to zero
func (dst *Bitmap) shrink(length int) {
	until := len(*dst)
	for i := length; i < until; i++ {
		(*dst)[i] = 0
	}

	// Trim without reallocating
	*dst = (*dst)[:length]
}

// minlen calculates the minimum length of all of the bitmaps
func minlen(a, b Bitmap, extra []Bitmap) int {
	size := minint(len(a), len(b))
	for _, v := range extra {
		if m := minint(len(a), len(v)); m < size {
			size = m
		}
	}
	return size
}

// maxlen calculates the maximum length of all of the bitmaps
func maxlen(a, b Bitmap, extra []Bitmap) int {
	size := maxint(len(a), len(b))
	for _, v := range extra {
		if m := maxint(len(a), len(v)); m > size {
			size = m
		}
	}
	return size
}

// maxint returns a maximum of two integers without branches.
func maxint(v1, v2 int) int {
	if v1 > v2 {
		return v1
	}
	return v2
}

// minint returns a minimum of two integers without branches.
func minint(v1, v2 int) int {
	if v1 < v2 {
		return v1
	}
	return v2
}

// resize calculates the new required capacity and a new index
func resize(capacity, v int) int {
	const threshold = 256
	if v < threshold {
		v |= v >> 1
		v |= v >> 2
		v |= v >> 4
		v |= v >> 8
		v |= v >> 16
		v++
		return int(v)
	}

	if capacity < threshold {
		capacity = threshold
	}

	for capacity <= v {
		next := capacity + (capacity+3*threshold)/4
		if next <= capacity {
			return v // Growth overflowed. Request only the required size.
		}
		capacity = next
	}
	return capacity
}

// simdBinary is one of the accelerated two-operand primitives. It works on the
// words its two arguments have in common.
type simdBinary func(dst, src []uint64)

// uniformLen returns the word count shared by every source, or zero when the sources
// differ in length. The _many primitives apply a single count to all of their inputs,
// so they can only combine sources that are all the same length.
func uniformLen(other Bitmap, extra []Bitmap) int {
	n := len(other)
	for i := range extra {
		if len(extra[i]) != n {
			return 0
		}
	}
	return n
}

// foldEach applies op to every source in turn, over the words it shares with dst. This is what
// ragged inputs need: a longer source would be truncated by a shared count, a shorter
// one read past its end.
func foldEach(dst *Bitmap, op simdBinary, other Bitmap, extra []Bitmap) {
	if len(other) > 0 {
		op(*dst, other)
	}
	for i := range extra {
		if len(extra[i]) > 0 {
			op(*dst, extra[i])
		}
	}
}

// pointersOf returns a pointer to the first word of each bitmap
func pointersOf(other Bitmap, extra []Bitmap) []*uint64 {
	out := make([]*uint64, len(extra)+1)
	out[0] = &other[0]
	for i := range extra {
		out[i+1] = &extra[i][0]
	}
	return out
}
