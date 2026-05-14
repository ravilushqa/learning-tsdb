package delta

import (
	"io"
)

// BitWriter appends bits to a growing []byte, MSB first within each byte.
type BitWriter struct {
	buf  []byte
	byte uint8 // current byte being filled
	bits uint8 // number of valid bits in `byte`, counting from MSB
}

// WriteBit appends a single bit (0 or 1).
func (w *BitWriter) WriteBit(v uint8) {
	w.byte = (w.byte << 1) | (v & 1)
	w.bits++

	if w.bits == 8 {
		w.buf = append(w.buf, w.byte)
		w.byte = 0
		w.bits = 0
	}
}

// WriteBits appends the low `n` bits of `v` (n must be 1..64), MSB first.
func (w *BitWriter) WriteBits(v uint64, n uint8) {
	for i := int(n) - 1; i >= 0; i-- {
		w.WriteBit(uint8((v >> i) & 1))
	}
}

// Bytes returns the encoded bytes. The last byte may be partially filled;
// unused low bits are zero.
func (w *BitWriter) Bytes() []byte {
	buf := w.buf
	if w.bits > 0 {
		buf = append(buf, w.byte<<(8-w.bits))
	}

	return buf
}

// BitReader reads bits from a []byte, MSB first within each byte.
type BitReader struct {
	buf  []byte
	byte uint8 // current byte being drained
	bits uint8 // number of unread bits remaining in `byte`
	pos  int   // index of next byte to load from buf
}

// NewBitReader returns a reader over b.
func NewBitReader(b []byte) *BitReader {
	return &BitReader{
		buf:  b,
		byte: 0,
		bits: 0,
		pos:  0,
	}
}

// ReadBit returns the next bit (0 or 1).
// Returns (0, io.EOF) when the stream is exhausted.
func (r *BitReader) ReadBit() (uint8, error) {
	if r.bits == 0 {
		if r.pos >= len(r.buf) {
			return 0, io.EOF
		}
		r.byte = r.buf[r.pos]
		r.pos++
		r.bits = 8
	}

	bit := (r.byte >> (r.bits - 1)) & 1
	r.bits--
	return bit, nil
}

// ReadBits reads the next n bits (n must be 1..64) and returns them
// right-aligned in a uint64. Returns io.EOF if the stream is exhausted.
func (r *BitReader) ReadBits(n uint8) (uint64, error) {
	var res uint64
	for range n {
		v, err := r.ReadBit()
		if err != nil {
			return 0, err
		}
		res = (res << 1) | uint64(v)
	}

	return res, nil
}
