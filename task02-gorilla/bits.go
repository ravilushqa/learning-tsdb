package gorilla

// BitWriter appends bits to a growing []byte, MSB first within each byte.
type BitWriter struct {
	buf  []byte
	byte uint8 // current byte being filled
	bits uint8 // number of valid bits in `byte`, counting from MSB
}

// WriteBit appends a single bit (0 or 1).
func (w *BitWriter) WriteBit(v uint8) {
	panic("TODO: implement WriteBit")
}

// WriteBits appends the low `n` bits of `v` (n must be 1..64), MSB first.
func (w *BitWriter) WriteBits(v uint64, n uint8) {
	panic("TODO: implement WriteBits")
}

// Bytes returns the encoded bytes. The last byte may be partially filled;
// unused low bits are zero.
func (w *BitWriter) Bytes() []byte {
	panic("TODO: implement Bytes")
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
	panic("TODO: implement NewBitReader")
}

// ReadBit returns the next bit (0 or 1).
// Returns (0, io.EOF) when the stream is exhausted.
func (r *BitReader) ReadBit() (uint8, error) {
	panic("TODO: implement ReadBit")
}

// ReadBits reads the next n bits (n must be 1..64) and returns them
// right-aligned in a uint64. Returns io.EOF if the stream is exhausted.
func (r *BitReader) ReadBits(n uint8) (uint64, error) {
	panic("TODO: implement ReadBits")
}
