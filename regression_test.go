package bitmap

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"testing"
)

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
	binary.BigEndian.PutUint32(header[:], 7)
	dst := Bitmap{42}
	n, err := dst.ReadFrom(bytes.NewReader(header[:]))
	if err == nil || n != 4 || !equalBitmap(dst, Bitmap{42}) {
		t.Fatalf("invalid size: n=%d err=%v dst=%v", n, err, dst)
	}

	var encoded bytes.Buffer
	src := Bitmap{1, 2}
	if _, err := src.WriteTo(&encoded); err != nil {
		t.Fatal(err)
	}
	dst = Bitmap{42}
	n, err = dst.ReadFrom(bytes.NewReader(encoded.Bytes()[:7]))
	if !errors.Is(err, io.ErrUnexpectedEOF) || n != 7 || !equalBitmap(dst, Bitmap{42}) {
		t.Fatalf("truncated payload: n=%d err=%v dst=%v", n, err, dst)
	}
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
