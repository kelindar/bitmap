// Copyright (c) Roman Atachiants and contributors. All rights reserved.
// Licensed under the MIT license. See LICENSE file in the project root for details.

package bitmap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func BenchmarkCodec(b *testing.B) {
	tmp := bytes.NewBuffer(nil)
	run(b, "write-to", func(index Bitmap) {
		tmp.Reset()
		index.WriteTo(tmp)
	})

	run(b, "read-from", func(index Bitmap) {
		ReadFrom(tmp)
	})
}

func TestReadHeader(t *testing.T) {
	for size := 0; size < 4; size++ {
		dst := Bitmap{42}
		n, err := dst.ReadFrom(bytes.NewReader(make([]byte, size)))
		want := io.ErrUnexpectedEOF
		if size == 0 {
			want = io.EOF
		}
		assert.ErrorIs(t, err, want)
		assert.Equal(t, int64(size), n)
		assert.Equal(t, Bitmap{42}, dst)
	}
}

func TestSaveLoad(t *testing.T) {
	m := Bitmap{}
	for i := 0; i <= 5000; i += 10 {
		m.Set(uint32(i))
	}

	// Save the map
	enc := new(bytes.Buffer)
	cloned := m.Clone(nil)
	n, err := cloned.WriteTo(enc)
	assert.NoError(t, err)
	assert.Equal(t, int64(636), n)

	// Load the map back
	out, err := ReadFrom(enc)
	assert.NoError(t, err)
	assert.Equal(t, len(m), len(out))
	assert.Equal(t, m, out)
}

func TestFromBytes(t *testing.T) {
	m := Bitmap{}
	for i := 0; i <= 5000; i += 10 {
		m.Set(uint32(i))
	}

	out := FromBytes(m.ToBytes())
	assert.Equal(t, m, out)
}

func TestFromBytesNil(t *testing.T) {
	out := FromBytes(nil)
	assert.Nil(t, out)
}

func TestFromBytesInvalid(t *testing.T) {
	m := make([]byte, 10)
	for i := 1; i < 8; i++ {
		assert.Panics(t, func() {
			FromBytes(m[:i])
		})
	}
}

func TestToBytesNil(t *testing.T) {
	var m Bitmap
	out := m.ToBytes()
	assert.Nil(t, out)
}

func TestMarshalJSONWords(t *testing.T) {
	for _, tc := range []struct {
		bits Bitmap
		want string
	}{
		{nil, "\"\""},
		{Bitmap{0}, "\"0000000000000000\""},
		{Bitmap{0xabcdef, 0, 0x123456789abcdef0}, "\"123456789ABCDEF000000000000000000000000000ABCDEF\""},
	} {
		data, err := tc.bits.MarshalJSON()
		assert.NoError(t, err)
		assert.Equal(t, tc.want, string(data))
	}
}

func BenchmarkMarshalJSONWords(b *testing.B) {
	for _, size := range []int{1, 64, 4096} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			bits := make(Bitmap, size)
			for i := range bits {
				bits[i] = 0xfedcba9876543210 ^ uint64(i)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := bits.MarshalJSON(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestJSON(t *testing.T) {
	mp := Bitmap{}

	for i := 0; i < 1000; i++ {
		mp.Set(uint32(rand.Intn(10000)))
	}

	data, err := json.Marshal(mp)
	assert.NoError(t, err)

	newMp := Bitmap{}
	assert.NoError(t, json.Unmarshal(data, &newMp))
	assert.Equal(t, mp, newMp)

	assert.NoError(t, mp.UnmarshalJSON(nil))
	assert.Empty(t, mp)

	assert.Error(t, mp.UnmarshalJSON([]byte("\"notvalid")))
	assert.Error(t, mp.UnmarshalJSON([]byte("\"Z\"")))
}

func TestToHexadecimal(t *testing.T) {
	type Case struct {
		Input  uint64
		Pad    bool
		Output string
	}
	tests := []Case{{
		Input:  0,
		Pad:    false,
		Output: "0",
	}, {
		Input:  42,
		Pad:    false,
		Output: "2A",
	}, {
		Input:  math.MaxUint64,
		Pad:    false,
		Output: "FFFFFFFFFFFFFFFF",
	}, {
		Input:  15,
		Pad:    true,
		Output: "000000000000000F",
	},
	}

	for _, tc := range tests {
		sb := strings.Builder{}
		writeHexdecimal(&sb, tc.Input, tc.Pad)
		assert.Equal(t, tc.Output, sb.String())
	}

}

func TestFromHex(t *testing.T) {
	bm, err := fromHex("FFA001")
	assert.NoError(t, err)
	assert.Equal(t, Bitmap{0xFFA001}, bm)

	bm, err = fromHex("000000000000000000000000000000000001")
	assert.NoError(t, err)
	assert.Equal(t, Bitmap{1, 0, 0}, bm)

	_, err = fromHex("Not Valid")
	assert.Error(t, err)

	bm, err = fromHex("")
	assert.NoError(t, err)
	assert.Nil(t, bm)
}

func TestFromHexOrder(t *testing.T) {
	bm, err := fromHex("0102030405060708")
	assert.NoError(t, err)
	assert.Equal(t, Bitmap{0x0102030405060708}, bm)
}

func TestPointersOf(t *testing.T) {
	testCases := []struct {
		inputOther Bitmap
		inputExtra []Bitmap
	}{
		{Bitmap{1}, []Bitmap{{2}}},
		{Bitmap{1}, []Bitmap{{2}, {3}}},
	}

	for _, tc := range testCases {
		ptrs := pointersOf(tc.inputOther, tc.inputExtra)
		assert.Len(t, ptrs, len(tc.inputExtra)+1)
		assert.Same(t, &tc.inputOther[0], ptrs[0])
		for i := range tc.inputExtra {
			assert.Same(t, &tc.inputExtra[i][0], ptrs[i+1])
		}
	}
}

func TestCloneIntoLargerDestination(t *testing.T) {
	var src Bitmap
	src.Set(1)

	into := Bitmap{}
	into.Set(300)
	into.Set(500)

	clone := src.Clone(&into)
	assert.Equal(t, src, into)
	assert.Equal(t, src, clone)

	clone.Set(400)
	assert.False(t, clone.Contains(300))
}

func TestReadReuse(t *testing.T) {
	for _, first := range []Bitmap{{1}, {}} {
		var stream bytes.Buffer
		second := Bitmap{2}
		size, err := first.WriteTo(&stream)
		assert.NoError(t, err)
		_, err = second.WriteTo(&stream)
		assert.NoError(t, err)

		dst := Bitmap{9, 9}
		n, err := dst.ReadFrom(&stream)
		assert.NoError(t, err)
		assert.Equal(t, size, n)
		assert.Equal(t, first, dst)
		dst.Grow(127)
		assert.Zero(t, dst[1])

		next, err := ReadFrom(&stream)
		assert.NoError(t, err)
		assert.Equal(t, second, next)
	}
}
