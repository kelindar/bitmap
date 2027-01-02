// Copyright (c) Roman Atachiants and contributors. All rights reserved.
// Licensed under the MIT license. See LICENSE file in the project root for details.

package bitmap

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unsafe"
)

// FromBytes reads a bitmap from a byte buffer without copying the buffer.
func FromBytes(buffer []byte) (out Bitmap) {
	switch {
	case len(buffer) == 0:
		return nil
	case len(buffer)%8 != 0:
		panic(fmt.Sprintf("bitmap: buffer length expected to be multiple of 8, was %d", len(buffer)))
	}

	return unsafe.Slice((*uint64)(unsafe.Pointer(&buffer[0])), len(buffer)/8)
}

// ToBytes converts the bitmap to binary representation without copying the underlying
// data. The output buffer should not be modified, since it would also change the bitmap.
func (dst *Bitmap) ToBytes() (out []byte) {
	if len(*dst) == 0 {
		return nil
	}

	return unsafe.Slice((*byte)(unsafe.Pointer(&(*dst)[0])), len(*dst)*8)
}

// ReadFrom reads one bitmap written by WriteTo.
func ReadFrom(r io.Reader) (Bitmap, error) {
	var output Bitmap
	_, err := output.ReadFrom(r)
	return output, err
}

// A uint32 index can address at most 2^32 bits.
const maxBitmapBytes = 1 << 29

// WriteTo writes a big-endian byte count followed by native-endian words,
// matching ToBytes. The payload must fit the uint32 bit index range.
func (dst *Bitmap) WriteTo(w io.Writer) (int64, error) {
	if len(*dst) > maxBitmapBytes/8 {
		return 0, fmt.Errorf("bitmap: %d words exceed the uint32 index range", len(*dst))
	}
	buffer := dst.ToBytes()

	// Write the header into the stream
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(buffer)))
	n1, err := w.Write(header[:])
	if err != nil {
		return int64(n1), err
	}
	if n1 != len(header) {
		return int64(n1), io.ErrShortWrite
	}
	if len(buffer) == 0 {
		return int64(n1), nil
	}

	// Write the buffer into the stream
	n2, err := w.Write(buffer)
	if err == nil && n2 != len(buffer) {
		err = io.ErrShortWrite
	}

	return int64(n1 + n2), err
}

// ReadFrom reads one bitmap written by WriteTo and returns the bytes read,
// including the four-byte length header. Errors leave dst unchanged.
func (dst *Bitmap) ReadFrom(r io.Reader) (int64, error) {
	var header [4]byte
	if n, err := io.ReadFull(r, header[:]); err != nil {
		return int64(n), err
	}

	byteSize := binary.BigEndian.Uint32(header[:])
	if byteSize%8 != 0 {
		return 4, fmt.Errorf("bitmap: encoded size %d is not a multiple of 8", byteSize)
	}
	if byteSize > maxBitmapBytes {
		return 4, fmt.Errorf("bitmap: encoded size %d exceeds the uint32 index range", byteSize)
	}

	// Read directly into the new words, publishing them only after a full record.
	decoded := make(Bitmap, byteSize/8)
	n, err := io.ReadFull(r, decoded.ToBytes())
	if err != nil {
		if err == io.EOF && byteSize > 0 {
			err = io.ErrUnexpectedEOF
		}
		return int64(n + 4), err
	}

	*dst = decoded
	return int64(n + 4), nil
}

// Clone clones the bitmap. If a destination bitmap is provided, the bitmap will be
// cloned inside, otherwise a new Bitmap will be allocated and returned
func (dst Bitmap) Clone(into *Bitmap) Bitmap {
	if into == nil {
		out := make(Bitmap, len(dst))
		copy(out, dst)
		return out
	}

	// append handles overlapping slices without clearing the source first.
	old := *into
	*into = append(old[:0], dst...)
	if len(old) > len(dst) {
		clear(old[len(dst):])
	}
	return *into
}

// Clear clears the bitmap and resizes it to zero.
func (dst *Bitmap) Clear() {
	for i := range *dst {
		(*dst)[i] = 0
	}
	*dst = (*dst)[:0]
}

// MarshalJSON returns encoded string representation for the bitmap
func (dst Bitmap) MarshalJSON() ([]byte, error) {
	var sb strings.Builder
	for i := len(dst) - 1; i >= 0; i-- {
		// convert each uint64 into 16 * 4-bit hexadecimal character
		writeHexdecimal(&sb, dst[i], true)
	}

	return json.Marshal(sb.String())
}

// writeHexdecimal write the hexdecimal representation for given value in buffer
func writeHexdecimal(sb *strings.Builder, value uint64, pad bool) {
	maxLen := 16 // 64 bits / 4

	hexadecimal := strings.ToUpper(strconv.FormatUint(value, 16))
	hexaLen := len(hexadecimal)

	if !pad || hexaLen == maxLen {
		sb.WriteString(hexadecimal)
		return
	}

	// Add padding
	for i := hexaLen; i < maxLen; i++ {
		sb.WriteString("0")
	}

	sb.WriteString(hexadecimal)
}

// UnmarshalJSON decodes the received bytes and loads it to bitmap object
func (dst *Bitmap) UnmarshalJSON(data []byte) (err error) {
	var str string
	if data == nil {
		*dst = make(Bitmap, 0)
		return
	}

	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	mp, err := fromHex(str)
	if err != nil {
		return err
	}

	*dst = mp
	return nil

}

// fromHex reads a hexadecimal string and converts it to bitmap, character at index 0 is the most significant
func fromHex(hexString string) (Bitmap, error) {
	b, err := hex.DecodeString(hexString)

	switch {
	case err != nil:
		return nil, err
	case len(b) == 0:
		return nil, nil
	}

	// reverse bytes into little-endian order (least significant = hexString tail = list head)
	for l, r := 0, len(b)-1; l < r; l, r = l+1, r-1 {
		b[l], b[r] = b[r], b[l]
	}

	for len(b)%8 != 0 {
		b = append(b, 0)
	}

	// Use explicit little-endian decoding instead of unsafe pointer cast
	// to produce correct results on big-endian architectures (e.g. s390x).
	out := make(Bitmap, len(b)/8)
	for i := range out {
		out[i] = binary.LittleEndian.Uint64(b[i*8 : (i+1)*8])
	}
	return out, nil
}
