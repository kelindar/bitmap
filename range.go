// Copyright (c) Roman Atachiants and contributors. All rights reserved.
// Licensed under the MIT license. See LICENSE file in the project root for details.

package bitmap

import "math/bits"

const full = 0xffffffffffffffff

// With at most four holes, processing contiguous groups beats individual bit scans.
const denseBits = 60

// Range iterates over all of the bits set to one in this bitmap.
func (dst Bitmap) Range(fn func(x uint32)) {
	for i, word := range dst {
		base := uint32(i << 6)
		if word == full {
			for j := uint32(0); j < 64; j += 8 {
				x := base + j
				fn(x)
				fn(x + 1)
				fn(x + 2)
				fn(x + 3)
				fn(x + 4)
				fn(x + 5)
				fn(x + 6)
				fn(x + 7)
			}
			continue
		}
		for ; word != 0; word &= word - 1 {
			fn(base + uint32(bits.TrailingZeros64(word)))
		}
	}
}

// Filter visits set bits in ascending order and clears those rejected by f.
func (dst *Bitmap) Filter(f func(x uint32) bool) {
	keep := func(x uint32) uint64 {
		if f(x) {
			return 1
		}
		return 0
	}

	for i := 0; i < len(*dst); i++ {
		word := (*dst)[i]
		base := uint32(i << 6)
		var mask uint64
		switch {
		case word == 0:
			continue
		case bits.OnesCount64(word) >= denseBits:
			// Combine four answers at a time where all four bits are set.
			for j := uint32(0); j < 64; j += 4 {
				x := base + j
				if word>>j&15 != 15 {
					for w := word >> j & 15; w != 0; w &= w - 1 {
						mask |= keep(x+uint32(bits.TrailingZeros64(w))) * (w & -w) << j
					}
					continue
				}
				mask |= (keep(x) | keep(x+1)<<1 | keep(x+2)<<2 | keep(x+3)<<3) << j
			}
		default:
			for ; word != 0; word &= word - 1 {
				mask |= keep(base+uint32(bits.TrailingZeros64(word))) * (word & -word)
			}
		}
		(*dst)[i] &= mask
	}
}

// fullPrefix skips groups of four full words. The reduction loop handles
// any remaining words and flushes the entire run together.
func fullPrefix(words Bitmap) int {
	i := 0
	for ; i+4 <= len(words); i += 4 {
		if words[i]&words[i+1]&words[i+2]&words[i+3] != full {
			break
		}
	}
	return i
}

// Sum computes a horizontal sum of a slice, filtered by the provided bitmap
func Sum[T number](src []T, filter Bitmap) (sum T) {
	tail := minint(len(src)/64, len(filter)) << 6 // End of complete words
	last := minint(len(src), len(filter)*64)      // End of slice or mask

	var frame [64]T
	i0 := 0
	words := filter[:tail>>6]
	for i := fullPrefix(words); i < len(words); i++ {
		word := words[i]
		i1 := i << 6
		switch word {
		case full:
			continue // Continue buffering
		case 0:
		default:
			sum += partialSum(&frame, src[i1:i1+64], word)
		}

		// Flush the current buffer
		if i1 > i0 {
			sum += reduce(src[i0:i1], opSum)
		}
		i0 = i1 + 64
	}

	// Flush the last run of full words.
	if tail > i0 {
		sum += reduce(src[i0:tail], opSum)
	}

	// Process the tail
	for i := tail; i < last; i++ {
		if filter.Contains(uint32(i)) {
			sum += src[i]
		}
	}
	return sum
}

// Min finds the smallest value in a slice, filtered by the provided bitmap
func Min[T number](src []T, filter Bitmap) (min T, hit bool) {
	tail := minint(len(src)/64, len(filter)) << 6 // End of complete words
	last := minint(len(src), len(filter)*64)      // End of slice or mask

	var frame [64]T
	i0 := 0
	words := filter[:tail>>6]
	for i := fullPrefix(words); i < len(words); i++ {
		word := words[i]
		i1 := i << 6
		switch word {
		case full:
			continue // Continue buffering
		case 0:
		default:
			if m := partialMin(&frame, src[i1:i1+64], word); m < min || !hit {
				hit = true
				min = m
			}
		}

		// Flush the current buffer
		if i1 > i0 {
			if m := reduce(src[i0:i1], opMin); m < min || !hit {
				hit = true
				min = m
			}
		}
		i0 = i1 + 64
	}

	// Flush the last run of full words.
	if tail > i0 {
		if m := reduce(src[i0:tail], opMin); m < min || !hit {
			hit = true
			min = m
		}
	}

	// Process the tail
	for i := tail; i < last; i++ {
		if filter.Contains(uint32(i)) && (src[i] < min || !hit) {
			hit = true
			min = src[i]
		}
	}
	return
}

// Max finds the largest value in a slice, filtered by the provided bitmap
func Max[T number](src []T, filter Bitmap) (max T, hit bool) {
	tail := minint(len(src)/64, len(filter)) << 6 // End of complete words
	last := minint(len(src), len(filter)*64)      // End of slice or mask

	var frame [64]T
	i0 := 0
	words := filter[:tail>>6]
	for i := fullPrefix(words); i < len(words); i++ {
		word := words[i]
		i1 := i << 6
		switch word {
		case full:
			continue // Continue buffering
		case 0:
		default:
			if m := partialMax(&frame, src[i1:i1+64], word); m > max || !hit {
				hit = true
				max = m
			}
		}

		// Flush the current buffer
		if i1 > i0 {
			if m := reduce(src[i0:i1], opMax); m > max || !hit {
				hit = true
				max = m
			}
		}
		i0 = i1 + 64
	}

	// Flush the last run of full words.
	if tail > i0 {
		if m := reduce(src[i0:tail], opMax); m > max || !hit {
			hit = true
			max = m
		}
	}

	// Process the tail
	for i := tail; i < last; i++ {
		if filter.Contains(uint32(i)) && (src[i] > max || !hit) {
			hit = true
			max = src[i]
		}
	}
	return
}

// leftPack gathers selected values in order for the SIMD reductions.
func leftPack[T any](dst *[64]T, src []T, word uint64) []T {
	n := 0
	if bits.OnesCount64(word) >= denseBits {
		// Copy contiguous spans between the few missing values.
		start := 0
		for holes := ^word; holes != 0; holes &= holes - 1 {
			end := bits.TrailingZeros64(holes)
			n += copy(dst[n:], src[start:end])
			start = end + 1
		}
		n += copy(dst[n:], src[start:64])
		return dst[:n]
	}
	for ; word != 0; word &= word - 1 {
		dst[n] = src[bits.TrailingZeros64(word)]
		n++
	}
	return dst[:n]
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
