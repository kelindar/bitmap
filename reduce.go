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
func reduceGo[T number](src []T, op int) T {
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
