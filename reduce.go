// Copyright (c) Roman Atachiants and contributors. All rights reserved.
// Licensed under the MIT license. See LICENSE file in the project root for details.

package bitmap

// Preserve the type set accepted by Sum, Min and Max, including plain uint.
type number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64
}

// These values match codegen/reduce.c.
const (
	opSum = iota
	opMin
	opMax
)

// reduceGo handles nonempty slices on unsupported CPUs and user-defined types.
// Min and max skip NaN, they return it only when there is no number at all.
func reduceGo[T number](src []T, op int) T {
	if op != opSum {
		// Start from a number, no value compares as smaller or larger than NaN.
		for len(src) > 1 && src[0] != src[0] {
			src = src[1:]
		}
	}

	var out T
	switch op {
	case opSum:
		for _, v := range src {
			out += v
		}
	case opMin:
		out = src[0]
		for _, v := range src[1:] {
			if v < out {
				out = v
			}
		}
	case opMax:
		out = src[0]
		for _, v := range src[1:] {
			if v > out {
				out = v
			}
		}
	}
	return out
}
