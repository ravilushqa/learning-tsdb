package delta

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

// DeltaChunk stores samples with delta-of-delta-encoded timestamps.
// Values are written raw (full 64 bits each) — task03-gorilla layers XOR
// compression on top of this same bitstream.
//
// Layout in the bitstream:
//   - First sample:       full 64-bit T, full 64-bit V
//   - Subsequent samples: dod-encoded T (variable width, see WriteDoD),
//                         then full 64-bit V
type DeltaChunk struct {
	buf   BitWriter
	count int
	lastT int64
	lastD int64 // last delta (for delta-of-delta)
}

// Appender writes samples into a DeltaChunk.
type Appender struct {
	c *DeltaChunk
}

// Iterator decodes samples from a DeltaChunk.
type Iterator struct {
	r     BitReader
	total int
	pos   int
	cur   Sample
	lastD int64
	err   error
}

// NewDeltaChunk returns an empty chunk ready for appending.
func NewDeltaChunk() *DeltaChunk {
	return &DeltaChunk{}
}

// Appender returns an Appender bound to this chunk.
func (c *DeltaChunk) Appender() *Appender {
	return &Appender{c: c}
}

// Append encodes and stores a sample.
// Returns ErrHitLimit when the chunk already holds MaxChunkSize samples.
// Returns ErrOutOfOrder when t <= the last stored timestamp.
func (a *Appender) Append(t int64, v float64) error {
	panic("TODO: implement Append")
}

// WriteDoD writes a delta-of-delta value into w.
//
// Bucket layout (signed dod ranges; "n bits" means n-bit signed two's-complement
// stored as dod + (1<<(n-1))):
//
//	dod == 0              → write 1 bit:  0
//	-63   ≤ dod ≤ 64      → write 2 bits: 10,   then dod in 7 bits
//	-255  ≤ dod ≤ 256     → write 3 bits: 110,  then dod in 9 bits
//	-2047 ≤ dod ≤ 2048    → write 4 bits: 1110, then dod in 12 bits
//	otherwise             → write 4 bits: 1111, then dod in 64 bits
//
// Exposed for task03-gorilla, which reuses dod for timestamps and adds XOR
// compression for values.
func WriteDoD(w *BitWriter, dod int64) {
	panic("TODO: implement WriteDoD")
}

// ReadDoD reads the next delta-of-delta value from r. Inverse of WriteDoD.
func ReadDoD(r *BitReader) (int64, error) {
	panic("TODO: implement ReadDoD")
}

// Iterator returns a forward-only iterator that decodes samples on demand.
func (c *DeltaChunk) Iterator() *Iterator {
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
