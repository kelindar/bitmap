// Copyright (c) Roman Atachiants and contributors. All rights reserved.
// Licensed under the MIT license. See LICENSE file in the project root for details.

//go:build noasm || !amd64

package bitmap

func partialSum[T number](frame *[64]T, src []T, word uint64) T {
	return reduce(leftPack(frame, src, word), opSum)
}

func partialMin[T number](frame *[64]T, src []T, word uint64) T {
	return reduce(leftPack(frame, src, word), opMin)
}

func partialMax[T number](frame *[64]T, src []T, word uint64) T {
	return reduce(leftPack(frame, src, word), opMax)
}
