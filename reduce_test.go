package bitmap

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
)

func BenchmarkDense(b *testing.B) {
	b.Run("int8", benchmarkDense[int8])
	b.Run("uint8", benchmarkDense[uint8])
	b.Run("int16", benchmarkDense[int16])
	b.Run("uint16", benchmarkDense[uint16])
	b.Run("int32", benchmarkDense[int32])
	b.Run("uint32", benchmarkDense[uint32])
	b.Run("int64", benchmarkDense[int64])
	b.Run("uint64", benchmarkDense[uint64])
	b.Run("float32", benchmarkDense[float32])
	b.Run("float64", benchmarkDense[float64])
}

func benchmarkDense[T number](b *testing.B) {
	m := make(Bitmap, 256)
	m.Ones()
	src := make([]T, len(m)*64)
	r := rand.New(rand.NewPCG(1, 2))
	for i := range src {
		src[i] = T(int64(r.Uint64()))
	}
	b.Run("Sum", func(b *testing.B) {
		for b.Loop() {
			Sum(src, m)
		}
	})
	b.Run("Min", func(b *testing.B) {
		for b.Loop() {
			Min(src, m)
		}
	})
	b.Run("Max", func(b *testing.B) {
		for b.Loop() {
			Max(src, m)
		}
	})
}

func TestReductions(t *testing.T) {
	t.Run("int8", checkReductions[int8])
	t.Run("uint8", checkReductions[uint8])
	t.Run("int16", checkReductions[int16])
	t.Run("uint16", checkReductions[uint16])
	t.Run("int32", checkReductions[int32])
	t.Run("uint32", checkReductions[uint32])
	t.Run("int64", checkReductions[int64])
	t.Run("uint64", checkReductions[uint64])
	t.Run("float32", checkReductions[float32])
	t.Run("float64", checkReductions[float64])
	t.Run("int", checkReductions[int])
	t.Run("uint", checkReductions[uint])
	type amount int64
	t.Run("named", checkReductions[amount])
}

func checkReductions[T number](t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	src := make([]T, 1025)
	for i := range src {
		src[i] = T(r.IntN(255) - 127)
	}
	for n := 1; n <= 64; n++ {
		m := Bitmap{full >> (64 - n)}
		checkAggregate(t, src, m)
	}
	m := make(Bitmap, 17)
	m.Ones()
	checkAggregate(t, src, m)
	m[6], m[9] = 0, 0x8102
	checkAggregate(t, src, m)
	for i := range m {
		m[i] = r.Uint64()
	}
	checkAggregate(t, src, m)
}

func checkAggregate[T number](t *testing.T, src []T, m Bitmap) {
	t.Helper()
	assert.Equal(t, sumNaive(src, m), Sum(src, m))
	lo, ok := minNaive(src, m)
	got, hit := Min(src, m)
	assert.Equal(t, ok, hit)
	assert.Equal(t, lo, got)
	hi, ok := maxNaive(src, m)
	got, hit = Max(src, m)
	assert.Equal(t, ok, hit)
	assert.Equal(t, hi, got)
}

// Reassociating the four AVX2 accumulators in pairs loses the final one.
func TestSumOrder(t *testing.T) {
	if !hasAvx2 {
		return
	}
	var a [64]float32
	a[0], a[8], a[16], a[24] = 1e30, 1, -1e30, 1
	assert.Equal(t, float32(1), Sum(a[:], Bitmap{full}))
	var b [64]float64
	b[0], b[4], b[8], b[12] = 1e30, 1, -1e30, 1
	assert.Equal(t, float64(1), Sum(b[:], Bitmap{full}))
}

func TestReduceNaN(t *testing.T) {
	t.Run("float32", checkNaN[float32])
	t.Run("float64", checkNaN[float64])
	type amount float64
	t.Run("named", checkNaN[amount])
}

// A single NaN must not hide the numbers around it, wherever the two land.
func checkNaN[T ~float32 | ~float64](t *testing.T) {
	nan := T(math.NaN())
	dense, sparse := make(Bitmap, 3), make(Bitmap, 3)
	dense.Ones()
	for i := range sparse {
		sparse[i] = 0xaaaaaaaaaaaaaaaa
	}

	src := make([]T, 150) // Two complete words and a tail
	for _, index := range []Bitmap{dense, {full, sparse[0], full}, sparse} {
		for at := 1; at < len(src); at += 2 {
			for hole := 1; hole < len(src); hole += 2 {
				if at == hole {
					continue
				}
				for i := range src {
					src[i] = 5
				}
				src[hole] = nan

				src[at] = 1
				lo, hit := Min(src, index)
				if !hit || lo != 1 {
					t.Fatalf("Min is %v with 1 at %d and NaN at %d", lo, at, hole)
				}

				src[at] = 9
				hi, hit := Max(src, index)
				if !hit || hi != 9 {
					t.Fatalf("Max is %v with 9 at %d and NaN at %d", hi, at, hole)
				}
			}
		}
	}

	// The first word holds only NaN. The numbers after it come from a partial word,
	// a run of full words that is cut short, a run up to the end, or the tail.
	long := make([]T, 200)
	for i := range long {
		long[i] = 5
		if i < 64 {
			long[i] = nan
		}
	}
	for _, index := range []Bitmap{{2, 2}, {2, full, 0}, {2, full}, {2, 0, 0, 2}} {
		lo, _ := Min(long, index)
		assert.Equal(t, T(5), lo)
		hi, _ := Max(long, index)
		assert.Equal(t, T(5), hi)
	}

	// Only NaN, and then a lone infinity among them.
	for _, n := range []int{1, 64, 150} {
		src := src[:n]
		for i := range src {
			src[i] = nan
		}
		lo, hit := Min(src, dense)
		assert.True(t, hit)
		assert.True(t, lo != lo)
		hi, hit := Max(src, dense)
		assert.True(t, hit)
		assert.True(t, hi != hi)

		src[n/2] = T(math.Inf(1))
		lo, _ = Min(src, dense)
		assert.Equal(t, T(math.Inf(1)), lo)
		src[n/2] = T(math.Inf(-1))
		hi, _ = Max(src, dense)
		assert.Equal(t, T(math.Inf(-1)), hi)
	}
}
