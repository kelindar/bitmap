// Copyright (c) Roman Atachiants and contributors. All rights reserved.
// Licensed under the MIT license. See LICENSE file in the project root for details.

//go:build !noasm && (amd64 || arm64)

package bitmap

func reduce[T number](src []T, op int) T {
	if hasAvx2 || hasNEON {
		switch v := any(src).(type) {
		case []int8:
			return T(_reducei8(v, op))
		case []uint8:
			return T(_reduceu8(v, op))
		case []int16:
			return T(_reducei16(v, op))
		case []uint16:
			return T(_reduceu16(v, op))
		case []int32:
			return T(_reducei32(v, op))
		case []uint32:
			return T(_reduceu32(v, op))
		case []int64:
			return T(_reducei64(v, op))
		case []uint64:
			return T(_reduceu64(v, op))
		case []float32:
			return T(_reducef32(v, op))
		case []float64:
			return T(_reducef64(v, op))
		}
	}
	return reduceGo(src, op)
}
