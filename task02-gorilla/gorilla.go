package gorilla

import "fmt"

var (
	ErrOutOfOrder = fmt.Errorf("out of order")
	ErrHitLimit   = fmt.Errorf("hit limit")
)

const MaxChunkSize = 120

// Sample is a single (timestamp, value) observation.
type Sample struct {
	T int64
	V float64
}

// GorillaChunk stores samples in Gorilla-compressed form.
// Layout in the bitstream:
//   - First sample: full 64-bit T, full 64-bit V (no compression yet)
//   - Subsequent timestamps: delta-of-delta, variable-width (see appendTimestamp)
//   - Subsequent values: XOR with previous, variable-width (see appendValue)
type GorillaChunk struct {
	buf    BitWriter
	count  int
	lastT  int64
	lastD  int64    // last delta (for delta-of-delta)
	lastV  uint64   // last value bits (for XOR)
	lastLZ uint8    // leading zeros of last XOR (reuse hint)
	lastBL uint8    // bit length of last meaningful window
}

// Appender writes samples into a GorillaChunk.
type Appender struct {
	c *GorillaChunk
}

// Iterator decodes samples from a GorillaChunk.
type Iterator struct {
	r      BitReader
	total  int
	pos    int
	cur    Sample
	lastD  int64
	lastV  uint64
	lastLZ uint8
	lastBL uint8
	err    error
}

// NewGorillaChunk returns an empty chunk ready for appending.
func NewGorillaChunk() *GorillaChunk {
	return &GorillaChunk{}
}

// Appender returns an Appender bound to this chunk.
func (c *GorillaChunk) Appender() *Appender {
	return &Appender{c: c}
}

// Append encodes and stores a sample.
// Returns ErrHitLimit when the chunk already holds MaxChunkSize samples.
// Returns ErrOutOfOrder when t <= the last stored timestamp.
func (a *Appender) Append(t int64, v float64) error {
	panic("TODO: implement Append")
}

// appendTimestamp encodes t using delta-of-delta, writing into c.buf.
//
// Delta-of-delta encoding (dod = delta - lastDelta):
//   dod == 0              → write 1 bit:  0
//   -63  ≤ dod ≤ 64       → write 2 bits: 10, then dod in 7 bits (signed)
//   -255 ≤ dod ≤ 256      → write 3 bits: 110, then dod in 9 bits (signed)
//   -2047 ≤ dod ≤ 2048    → write 4 bits: 1110, then dod in 12 bits (signed)
//   otherwise             → write 4 bits: 1111, then dod in 64 bits (signed)
//
// Signed n-bit encoding: store dod + (1<<(n-1)) so it fits in an unsigned n-bit field.
func (c *GorillaChunk) appendTimestamp(t int64) {
	panic("TODO: implement appendTimestamp")
}

// appendValue encodes v using XOR with the previous value, writing into c.buf.
//
// Let xor = bits(v) XOR bits(lastV):
//   xor == 0         → write 1 bit: 0  (value unchanged)
//   meaningful bits fit within last window (same leading zeros, same length)
//                    → write 2 bits: 10, then the meaningful bits
//   otherwise        → write 2 bits: 11, then 5 bits leading-zero count,
//                      then 6 bits length, then the meaningful bits
//
// "Meaningful bits" are the bits between the leading and trailing zeros of xor.
// Length must be at least 1.
func (c *GorillaChunk) appendValue(v float64) {
	panic("TODO: implement appendValue")
}

// Iterator returns a forward-only iterator that decodes samples on demand.
func (c *GorillaChunk) Iterator() *Iterator {
	panic("TODO: implement Iterator")
}

// Next decodes the next sample. Returns false when exhausted or on error.
func (i *Iterator) Next() bool {
	panic("TODO: implement Next")
}

// At returns the current decoded sample.
// Behaviour is undefined if the most recent Next() returned false.
func (i *Iterator) At() Sample {
	return i.cur
}

// Err returns any decoding error encountered during iteration.
func (i *Iterator) Err() error {
	return i.err
}
