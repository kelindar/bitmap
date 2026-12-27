package bitmap

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
)

/*
cpu: Intel(R) Core(TM) i7-9700K CPU @ 3.60GHz
BenchmarkRange/range-8         	    1891	    674656 ns/op	       0 B/op	       0 allocs/op
BenchmarkRange/filter-8        	    2222	    535359 ns/op	       0 B/op	       0 allocs/op
*/
func BenchmarkRange(b *testing.B) {
	var i uint32
	run(b, "range", func(index Bitmap) {
		index.Range(func(x uint32) {
			i = x
		})
	})

	run(b, "filter", func(index Bitmap) {
		index.Filter(func(x uint32) bool {
			return x%2 == 0
		})
	})

	_ = i
}

/*
cpu: Intel(R) Core(TM) i7-9700K CPU @ 3.60GHz
BenchmarkAggregate/sum-8         	    1849	    627004 ns/op	       0 B/op	       0 allocs/op
BenchmarkAggregate/sum-full-8    	   16939	     68971 ns/op	       0 B/op	       0 allocs/op
BenchmarkAggregate/min-8         	    1474	    868868 ns/op	       0 B/op	       0 allocs/op
BenchmarkAggregate/min-full-8    	   17082	     68719 ns/op	       0 B/op	       0 allocs/op
BenchmarkAggregate/max-8         	    1322	    864578 ns/op	       0 B/op	       0 allocs/op
BenchmarkAggregate/max-full-8    	   17354	     69015 ns/op	       0 B/op	       0 allocs/op
*/
func BenchmarkAggregate(b *testing.B) {
	target := make([]float32, 1000000)
	run(b, "sum", func(index Bitmap) {
		Sum(target, index)
	})

	runFull(b, "sum-full", func(index Bitmap) {
		Sum(target, index)
	})

	run(b, "min", func(index Bitmap) {
		Min(target, index)
	})

	runFull(b, "min-full", func(index Bitmap) {
		Min(target, index)
	})

	run(b, "max", func(index Bitmap) {
		Max(target, index)
	})

	runFull(b, "max-full", func(index Bitmap) {
		Max(target, index)
	})
}

func TestFilter(t *testing.T) {
	a := make(Bitmap, 4)
	a.Ones()
	assert.Equal(t, 256, a.Count())

	// Filter out odd
	a.Filter(func(x uint32) bool {
		return x%2 == 0
	})
	assert.Equal(t, 128, a.Count())

	// Filter out even
	a.Filter(func(x uint32) bool {
		assert.Equal(t, 0, int(x%2)) // Must be odd
		return x%2 == 1
	})
	assert.Equal(t, 0, a.Count())

	// Filter cases
	for i := 0; i < 512; i++ {
		b := Bitmap{uint64(i)}
		c1 := b.Count()
		c2 := 0
		b.Filter(func(x uint32) bool {
			c2++
			return true
		})

		// We must have the minimum number of function calls
		assert.Equal(t, c1, c2)
		assert.Equal(t, uint64(i), b[0])
	}
}

func TestRangeCases(t *testing.T) {
	for i := 0; i < 512; i++ {
		b := Bitmap{uint64(i)}
		c1 := b.Count()
		c2 := 0
		b.Range(func(x uint32) {
			c2++
			return
		})

		// We must have the minimum number of function calls
		assert.Equal(t, c1, c2)
		assert.Equal(t, uint64(i), b[0])
	}
}

func TestRangeIndex(t *testing.T) {
	a := make(Bitmap, 2)
	a.Ones()

	triangular := 0
	a.Range(func(x uint32) {
		triangular += int(x)
		return
	})
	assert.Equal(t, 8128, triangular)
}

// ----------------------------- Aggregation -----------------------------

func TestAggSum(t *testing.T) {
	{ // Empty Bitmap
		arr, index := makeAggregateInput(0x0, 0x0)
		assert.Equal(t, sumNaive(arr, index), Sum(arr, index))
	}

	{ // Partial Bitmap
		arr, index := makeAggregateInput(0xffffffffffffffff, 0x0123456789abcdef)
		assert.Equal(t, sumNaive(arr, index), Sum(arr, index))
	}

	{ // Full Bitmap
		arr, index := makeAggregateInput(0xffffffffffffffff, 0xffffffffffffffff)
		assert.Equal(t, sumNaive(arr, index), Sum(arr, index))
	}
	{ // Nil Bitmap
		arr, _ := makeAggregateInput(0x0, 0x0)
		assert.Equal(t, sumNaive(arr, nil), Sum(arr, nil))
	}

	{ // Nil Array
		_, index := makeAggregateInput(0x0, 0x0)
		assert.Equal(t, sumNaive([]int{}, index), Sum([]int{}, index))
	}
}

func TestAggMin(t *testing.T) {
	{ // Empty Bitmap
		arr, index := makeAggregateInput(0x0, 0x0)
		expect, ok1 := minNaive(arr, index)
		result, ok2 := Min(arr, index)
		assert.Equal(t, expect, result)
		assert.Equal(t, ok1, ok2)
	}

	{ // Partial Bitmap
		arr, index := makeAggregateInput(0xffffffffffffffff, 0x0123456789abcdef)
		expect, ok1 := minNaive(arr, index)
		result, ok2 := Min(arr, index)
		assert.Equal(t, expect, result)
		assert.Equal(t, ok1, ok2)
	}

	{ // Full Bitmap
		arr, index := makeAggregateInput(0xffffffffffffffff, 0xffffffffffffffff)
		expect, ok1 := minNaive(arr, index)
		result, ok2 := Min(arr, index)
		assert.Equal(t, expect, result)
		assert.Equal(t, ok1, ok2)
	}

	{ // Nil Bitmap
		arr, _ := makeAggregateInput(0x0, 0x0)
		expect, ok1 := minNaive(arr, nil)
		result, ok2 := Min(arr, nil)
		assert.Equal(t, expect, result)
		assert.Equal(t, ok1, ok2)
	}

	{ // Nil Array
		_, index := makeAggregateInput(0x0, 0x0)
		expect, ok1 := minNaive([]int{}, index)
		result, ok2 := Min([]int{}, index)
		assert.Equal(t, expect, result)
		assert.Equal(t, ok1, ok2)
	}
}

func TestAggMax(t *testing.T) {
	{ // Empty Bitmap
		arr, index := makeAggregateInput(0x0, 0x0)
		expect, ok1 := maxNaive(arr, index)
		result, ok2 := Max(arr, index)
		assert.Equal(t, expect, result)
		assert.Equal(t, ok1, ok2)
	}

	{ // Partial Bitmap
		arr, index := makeAggregateInput(0xffffffffffffffff, 0x0123456789abcdef)
		expect, ok1 := maxNaive(arr, index)
		result, ok2 := Max(arr, index)
		assert.Equal(t, expect, result)
		assert.Equal(t, ok1, ok2)
	}

	{ // Full Bitmap
		arr, index := makeAggregateInput(0xffffffffffffffff, 0xffffffffffffffff)
		expect, ok1 := maxNaive(arr, index)
		result, ok2 := Max(arr, index)
		assert.Equal(t, expect, result)
		assert.Equal(t, ok1, ok2)
	}

	{ // Nil Bitmap
		arr, _ := makeAggregateInput(0x0, 0x0)
		expect, ok1 := maxNaive(arr, nil)
		result, ok2 := Max(arr, nil)
		assert.Equal(t, expect, result)
		assert.Equal(t, ok1, ok2)
	}

	{ // Nil Array
		_, index := makeAggregateInput(0x0, 0x0)
		expect, ok1 := maxNaive([]int{}, index)
		result, ok2 := Max([]int{}, index)
		assert.Equal(t, expect, result)
		assert.Equal(t, ok1, ok2)
	}
}

func TestLeftPack(t *testing.T) {
	src, index := makeAggregateInput(0x0123456789abcdef, 0x0123456789abcdef)
	for _, word := range []uint64{index[0], full ^ 1, full ^ (1 << 63), full ^ 0x8000000000000007, full ^ 31} {
		var want []int
		for i, v := range src[:64] {
			if word&(1<<i) != 0 {
				want = append(want, v)
			}
		}
		assert.Equal(t, want, leftPack(&[64]int{}, src, word))
	}
}

// ----------------------------- Naive Aggregation Funcs -----------------------------

func sumNaive[T number](src []T, index Bitmap) (out T) {
	size := minint(len(src), len(index)*64)
	for i := 0; i < size; i++ {
		if index.Contains(uint32(i)) {
			out += src[i]
		}
	}
	return
}

func minNaive[T number](src []T, index Bitmap) (T, bool) {
	size := minint(len(src), len(index)*64)
	var out T
	var hit bool
	for i := 0; i < size; i++ {
		if index.Contains(uint32(i)) && (!hit || src[i] < out) {
			out, hit = src[i], true
		}
	}
	return out, hit
}

func maxNaive[T number](src []T, index Bitmap) (T, bool) {
	size := minint(len(src), len(index)*64)
	var out T
	var hit bool
	for i := 0; i < size; i++ {
		if index.Contains(uint32(i)) && (!hit || src[i] > out) {
			out, hit = src[i], true
		}
	}
	return out, hit
}

func makeAggregateInput(filter1, filter2 uint64) ([]int, Bitmap) {
	index := make(Bitmap, 0, 80)
	for i := 0; i < 80; i += 2 {
		index = append(index, filter1, filter2)
	}

	var arr []int
	for i := 0; i < 5000; i++ {
		arr = append(arr, 100+i)
	}

	arr[102] = 50
	arr[101] = 5000
	arr[152] = 40
	arr[151] = 6000
	arr[4999] = 30
	arr[4998] = 20000
	return arr, index
}

// ----------------------------- Benchmark -----------------------------

// run runs a benchmark
func run(b *testing.B, name string, f func(index Bitmap)) {
	count := 1000064
	b.Run(name, func(b *testing.B) {
		index := make(Bitmap, count/64)
		index.Grow(uint32(count))
		for i := 0; i < len(index); i++ {
			index[i] = 0xf0f0f0f0f0f0f0f0
		}

		b.ReportAllocs()
		b.ResetTimer()
		for n := 0; n < b.N; n++ {
			f(index)
		}
	})
}

// run runs a benchmark on a full bitmap
func runFull(b *testing.B, name string, f func(index Bitmap)) {
	count := 1000000
	b.Run(name, func(b *testing.B) {
		index := make(Bitmap, count/64)
		index.Grow(uint32(count - 1))
		for i := 0; i < len(index); i++ {
			index[i] = 0xffffffffffffffff
		}

		b.ReportAllocs()
		b.ResetTimer()
		for n := 0; n < b.N; n++ {
			f(index)
		}
	})
}

// BenchmarkDensity uses a 16K-row column chunk. Restore the input on every Filter.
func BenchmarkDensity(b *testing.B) {
	const rows = 16384
	r := rand.New(rand.NewPCG(1, 2))
	values := make([]int64, rows)
	floats := make([]float32, rows)
	for i := range values {
		values[i] = int64(r.Uint64())
		floats[i] = float32(values[i])
	}
	for _, density := range []string{"1%", "50%", "95%", "99%", "runs", "full"} {
		b.Run(density, func(b *testing.B) {
			m := make(Bitmap, rows/64)
			for i := range m {
				switch density {
				case "runs":
					if i%8 < 4 {
						m[i] = full
					}
				case "full":
					m[i] = full
				default:
					pct := map[string]int{"1%": 1, "50%": 50, "95%": 95, "99%": 99}[density]
					for j := range 64 {
						if r.IntN(100) < pct {
							m[i] |= 1 << j
						}
					}
				}
			}
			dst := make(Bitmap, len(m))
			var sum int64
			visit := func(i uint32) { sum += int64(i) }
			keep := func(i uint32) bool { return values[i] > 0 }
			b.Run("Range", func(b *testing.B) {
				for b.Loop() {
					m.Range(visit)
				}
			})
			b.Run("Filter", func(b *testing.B) {
				for b.Loop() {
					copy(dst, m)
					dst.Filter(keep)
				}
			})
			b.Run("Sum", func(b *testing.B) {
				for b.Loop() {
					Sum(values, m)
				}
			})
			b.Run("Min", func(b *testing.B) {
				for b.Loop() {
					Min(values, m)
				}
			})
			b.Run("Max", func(b *testing.B) {
				for b.Loop() {
					Max(values, m)
				}
			})
			b.Run("SumFloat", func(b *testing.B) {
				for b.Loop() {
					Sum(floats, m)
				}
			})
			b.Run("MinFloat", func(b *testing.B) {
				for b.Loop() {
					Min(floats, m)
				}
			})
			b.Run("MaxFloat", func(b *testing.B) {
				for b.Loop() {
					Max(floats, m)
				}
			})
		})
	}
}

func TestVisitOrder(t *testing.T) {
	m := Bitmap{1<<63 | 1, 0, full, full ^ 3, full ^ 1<<63}
	var want, got []uint32
	for i := range uint32(len(m) * 64) {
		if m.Contains(i) {
			want = append(want, i)
		}
	}
	m.Range(func(i uint32) { got = append(got, i) })
	assert.Equal(t, want, got)
	got = nil
	m.Filter(func(i uint32) bool { got = append(got, i); return i%2 == 0 })
	assert.Equal(t, want, got)
	assert.Equal(t, Bitmap{1, 0, 0x5555555555555555, 0x5555555555555554, 0x5555555555555555}, m)
}

func TestMaskedInt64(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	values := make([]int64, 257)
	for i := range values {
		values[i] = int64(r.Uint64())
	}
	values[0], values[63] = math.MaxInt64, math.MinInt64
	for _, word := range []uint64{0, 1, 1 << 63, full ^ 1, full ^ 15, full ^ 31, r.Uint64(), full} {
		m := Bitmap{word, 0, full, r.Uint64(), full}
		for _, n := range []int{63, 64, 192, 255, 257} {
			src := values[:n]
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
	}
}

func TestNegativeMax(t *testing.T) {
	values := make([]int, 128)
	for i := range values {
		values[i] = -i - 1
	}
	for _, mask := range []Bitmap{{full}, {full, 0}} {
		got, ok := Max(values, mask)
		assert.True(t, ok)
		assert.Equal(t, -1, got)
	}
}
