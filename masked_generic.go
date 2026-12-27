//go:build noasm || !amd64

package bitmap

const hasBMI1 = false

var _sum64, _min64, _max64 func([]int64, uint64) int64
