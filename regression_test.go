package bitmap

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEmptyAndOutOfRangeBits(t *testing.T) {
	for _, dst := range []Bitmap{nil, {}, {0}} {
		for _, x := range []uint32{0, 63, 64, math.MaxUint32} {
			dst.Remove(x)
			assert.False(t, dst.Contains(x))
			assert.Zero(t, dst.CountTo(x))
		}
		_, ok := dst.Min()
		assert.False(t, ok)
		_, ok = dst.Max()
		assert.False(t, ok)
		dst.Range(func(uint32) { t.Fatal("visited an unset bit") })
		dst.Filter(func(uint32) bool {
			t.Fatal("filtered an unset bit")
			return true
		})
	}

	dst := Bitmap{1, 1}
	dst.Remove(128)
	dst.Remove(math.MaxUint32)
	assert.Equal(t, Bitmap{1, 1}, dst)
	assert.False(t, dst.Contains(math.MaxUint32))
	assert.Equal(t, 2, dst.CountTo(math.MaxUint32))
	dst.And(Bitmap{1}, nil)
	assert.Empty(t, dst)
	dst.Set(63)
	dst.Set(64)
	assert.Equal(t, Bitmap{1 << 63, 1}, dst)
}

func TestAggregateBounds(t *testing.T) {
	for _, tc := range []struct{ size, words, tail, last int }{
		{0, 1, 0, 0},
		{65, 0, 0, 0},
		{65, 1, 64, 64},
		{65, 2, 64, 65},
		{65, 1 << 26, 64, 65},
		{math.MaxInt, math.MaxInt, math.MaxInt &^ 63, math.MaxInt},
	} {
		tail, last := aggregateBounds(tc.size, tc.words)
		assert.Equal(t, tc.tail, tail)
		assert.Equal(t, tc.last, last)
	}
}

func TestGrowWithSharedSource(t *testing.T) {
	src := Bitmap{1, 2, 4}
	dst := src[:0]
	src.Clone(&dst)
	assert.Equal(t, Bitmap{1, 2, 4}, dst)

	src = Bitmap{1, 2, 4}
	dst = src[:1]
	dst.Or(src)
	assert.Equal(t, Bitmap{1, 2, 4}, dst)

	src = Bitmap{1, 2, 4}
	dst = src[:1]
	dst.Xor(nil, src)
	assert.Equal(t, Bitmap{0, 2, 4}, dst)

	buf := Bitmap{1, 2, 4}
	dst = buf[:1]
	dst.Or(buf[1:])
	assert.Equal(t, Bitmap{3, 4}, dst)
}

func TestGrowReusesCapacityZeroesNewWords(t *testing.T) {
	buf := Bitmap{1, 2, 4, 8}
	dst := buf[:1]
	dst.Grow(127)
	if want := (Bitmap{1, 0}); !equalBitmap(dst, want) {
		t.Fatalf("Grow reused stale words: got %v, want %v", dst, want)
	}
}

func TestMinMaxIntExtremes(t *testing.T) {
	if got := minint(math.MinInt, math.MaxInt); got != math.MinInt {
		t.Fatalf("minint returned %d", got)
	}
	if got := maxint(math.MinInt, math.MaxInt); got != math.MaxInt {
		t.Fatalf("maxint returned %d", got)
	}
}

func TestReadFromRejectsInvalidSizeAndPreservesDestination(t *testing.T) {
	var header [4]byte
	for _, size := range []uint32{7, 9, 1<<29 + 8, math.MaxUint32 - 7} {
		binary.BigEndian.PutUint32(header[:], size)
		stream := bytes.NewReader(append(header[:], 1, 2, 3))
		dst := Bitmap{42}
		n, err := dst.ReadFrom(stream)
		assert.Error(t, err)
		assert.Equal(t, int64(4), n)
		assert.Equal(t, 3, stream.Len())
		assert.Equal(t, Bitmap{42}, dst)
	}
}

func TestReadFromTruncatedPayload(t *testing.T) {
	var encoded bytes.Buffer
	src := Bitmap{1, 2}
	if _, err := src.WriteTo(&encoded); err != nil {
		t.Fatal(err)
	}
	for size := 4; size < encoded.Len(); size++ {
		dst := Bitmap{42}
		n, err := dst.ReadFrom(bytes.NewReader(encoded.Bytes()[:size]))
		assert.ErrorIs(t, err, io.ErrUnexpectedEOF)
		assert.Equal(t, int64(size), n)
		assert.Equal(t, Bitmap{42}, dst)
	}
}

func TestBinaryRecordByteOrder(t *testing.T) {
	src := Bitmap{1, 1 << 63}
	// The original stream format prefixes native-endian words with a big-endian byte count.
	want := make([]byte, 20)
	binary.BigEndian.PutUint32(want, 16)
	binary.NativeEndian.PutUint64(want[4:], 1)
	binary.NativeEndian.PutUint64(want[12:], 1<<63)

	var stream bytes.Buffer
	n, err := src.WriteTo(&stream)
	assert.NoError(t, err)
	assert.Equal(t, int64(20), n)
	assert.Equal(t, want, stream.Bytes())
	dst, err := ReadFrom(bytes.NewReader(want))
	assert.NoError(t, err)
	assert.Equal(t, src, dst)
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return len(p) - 1, nil
}

func TestWriteToReportsShortWrite(t *testing.T) {
	src := Bitmap{1}
	if _, err := src.WriteTo(shortWriter{}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("WriteTo error = %v, want io.ErrShortWrite", err)
	}
}

type headerWriter struct{ bytes.Buffer }

func (w *headerWriter) Write(p []byte) (int, error) {
	if w.Len() == 0 {
		return w.Buffer.Write(p)
	}
	if len(p) == 0 {
		return 0, io.ErrClosedPipe
	}
	return w.Buffer.Write(p[:len(p)-1])
}

func TestWriteToPayloadBoundaries(t *testing.T) {
	var dst Bitmap
	var w headerWriter
	n, err := dst.WriteTo(&w)
	assert.NoError(t, err)
	assert.Equal(t, int64(4), n)
	assert.Equal(t, []byte{0, 0, 0, 0}, w.Bytes())

	w.Reset()
	dst = Bitmap{1}
	n, err = dst.WriteTo(&w)
	assert.ErrorIs(t, err, io.ErrShortWrite)
	assert.Equal(t, int64(11), n)
	assert.Equal(t, int64(w.Len()), n)
}

func equalBitmap(a, b Bitmap) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
