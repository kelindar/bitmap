package main

import (
	"bytes"
	"math/rand/v2"

	"github.com/kelindar/bench"
	"github.com/kelindar/bitmap"
)

// Keep results observable without boxing them in the timed loop.
var (
	index uint32
	found bool
	count int
	value int64
	bits  bitmap.Bitmap
	data  []byte
)

func main() {
	bench.Run(run)
}

func run(b *bench.B) {
	rng := rand.New(rand.NewPCG(1, 2))
	src := random(rng, 1563)
	points(b, src)
	storage(b, src)
	scans(b, src)
	logical(b, rng, "4K", 64)
	logical(b, rng, "100K", len(src))
	logical(b, rng, "10M", 156250)
}

func random(rng *rand.Rand, words int) bitmap.Bitmap {
	m := make(bitmap.Bitmap, words)
	for i := range m {
		m[i] = rng.Uint64()
	}
	return m
}

func points(b *bench.B, src bitmap.Bitmap) {
	// Batch cheap operations to amortize the runner's clock reads.
	const batch = 1024
	dst := src.Clone(nil)
	b.RunN("set", func(i int) int {
		for j := range batch {
			dst.Set(uint32(i+j) & 65535)
		}
		return batch
	})
	b.RunN("remove", func(i int) int {
		for j := range batch {
			dst.Remove(uint32(i+j) & 65535)
		}
		return batch
	})
	b.RunN("contains", func(i int) int {
		hits := 0
		for j := range batch {
			if src.Contains(uint32(i+j) & 65535) {
				hits++
			}
		}
		count = hits
		return batch
	})
	for _, op := range []struct {
		name string
		fn   func() (uint32, bool)
	}{
		{"min", src.Min}, {"max", src.Max},
		{"min-zero", src.MinZero}, {"max-zero", src.MaxZero},
	} {
		b.RunN(op.name, func(int) int {
			for range batch {
				index, found = op.fn()
			}
			return batch
		})
	}
}

func logical(b *bench.B, rng *rand.Rand, size string, words int) {
	src := random(rng, words)
	x, y, z, w := random(rng, words), random(rng, words), random(rng, words), random(rng, words)
	b.Run("count/"+size, func(int) { count = src.Count() })
	b.Run("count-to/"+size, func(int) { count = src.CountTo(uint32(words*32 + 7)) })

	// Reuse a full-sized destination so only the in-place operation is timed.
	for _, op := range []struct {
		name string
		fn   func(*bitmap.Bitmap, bitmap.Bitmap, ...bitmap.Bitmap)
	}{
		{"and", (*bitmap.Bitmap).And},
		{"andnot", (*bitmap.Bitmap).AndNot},
		{"or", (*bitmap.Bitmap).Or},
		{"xor", (*bitmap.Bitmap).Xor},
	} {
		dst := src.Clone(nil)
		b.Run(op.name+"/"+size, func(int) { op.fn(&dst, x) })
		copy(dst, src)
		extra := []bitmap.Bitmap{y, z, w}
		b.Run(op.name+"4/"+size, func(int) { op.fn(&dst, x, extra...) })
		copy(dst, src)
		b.Run(op.name+"4/loop/"+size, func(int) {
			op.fn(&dst, x)
			for _, m := range extra {
				op.fn(&dst, m)
			}
		})
		if op.name == "or" || op.name == "xor" {
			copy(dst, src)
			extra[1] = z[:words/2]
			b.Run(op.name+"4/ragged/"+size, func(int) { op.fn(&dst, x, extra...) })
		}
	}
}

func scans(b *bench.B, src bitmap.Bitmap) {
	values := make([]int64, len(src)*64)
	for i := range values {
		values[i] = int64(i)
	}
	sparse := make(bitmap.Bitmap, len(src))
	for i := 0; i < len(values); i += 257 {
		sparse.Set(uint32(i))
	}
	full := make(bitmap.Bitmap, len(src))
	full.Ones()
	dst := make(bitmap.Bitmap, len(src))
	for _, tc := range []struct {
		name string
		mask bitmap.Bitmap
	}{
		{"sparse", sparse}, {"half", src}, {"full", full},
	} {
		m := tc.mask
		b.Run("range/"+tc.name, func(int) {
			var sum int64
			m.Range(func(i uint32) { sum += int64(i) })
			value = sum
		})
		b.Run("copy-filter/"+tc.name, func(int) {
			copy(dst, m)
			dst.Filter(func(i uint32) bool { return i%2 == 0 })
		})
		b.Run("sum/"+tc.name, func(int) { value = bitmap.Sum(values, m) })
		b.Run("min/"+tc.name, func(int) { value, found = bitmap.Min(values, m) })
		b.Run("max/"+tc.name, func(int) { value, found = bitmap.Max(values, m) })
	}
}

func storage(b *bench.B, src bitmap.Bitmap) {
	dst := src.Clone(nil)
	b.Run("grow", func(int) {
		var m bitmap.Bitmap
		m.Grow(uint32(len(src)*64 - 1))
		bits = m
	})
	b.Run("clear", func(int) {
		dst = dst[:len(src)]
		dst.Clear()
	})
	dst = dst[:len(src)]
	b.Run("ones", func(int) { dst.Ones() })
	b.Run("clone/new", func(int) { bits = src.Clone(nil) })
	b.Run("clone/reuse", func(int) { bits = src.Clone(&dst) })

	raw := src.ToBytes()
	b.RunN("to-bytes", func(int) int {
		for range 1024 {
			data = src.ToBytes()
		}
		return 1024
	})
	b.RunN("from-bytes", func(int) int {
		for range 1024 {
			bits = bitmap.FromBytes(raw)
		}
		return 1024
	})

	var buf bytes.Buffer
	_, err := src.WriteTo(&buf)
	check(err)
	b.Run("write", func(int) {
		buf.Reset()
		_, err := src.WriteTo(&buf)
		check(err)
	})
	var reader bytes.Reader
	b.Run("read/new", func(int) {
		reader.Reset(buf.Bytes())
		m, err := bitmap.ReadFrom(&reader)
		check(err)
		bits = m
	})
	b.Run("read/reuse", func(int) {
		reader.Reset(buf.Bytes())
		_, err := dst.ReadFrom(&reader)
		check(err)
	})
	encoded, err := src.MarshalJSON()
	check(err)
	b.Run("json/encode", func(int) {
		out, err := src.MarshalJSON()
		check(err)
		data = out
	})
	b.Run("json/decode", func(int) { check(dst.UnmarshalJSON(encoded)) })
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
