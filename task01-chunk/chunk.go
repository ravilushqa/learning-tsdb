package chunk

import "fmt"

const MaxChunkSize = 120

var (
	ErrOutOfOrder = fmt.Errorf("out of order")
	ErrHitLimit   = fmt.Errorf("hit limit")
)

// Sample is a single (timestamp, value) observation.
type Sample struct {
	T int64 // Unix milliseconds
	V float64
}

// Chunk is a fixed-capacity, append-only sequence of samples with monotone timestamps.
type Chunk struct {
	samples []Sample
}

// Appender writes samples into a single Chunk.
type Appender struct {
	c *Chunk
}

// Iterator is a forward-only cursor over the samples in a Chunk.
// pos starts at -1; each call to Next() advances it by one.
type Iterator struct {
	c   *Chunk
	pos int
}

// NewChunk returns an empty Chunk ready for appending.
func NewChunk() *Chunk {
	return &Chunk{samples: make([]Sample, 0, MaxChunkSize)}
}

// Appender returns an Appender bound to this chunk.
func (c *Chunk) Appender() *Appender {
	return &Appender{c: c}
}

// Append adds a sample to the chunk.
// Returns ErrHitLimit when the chunk already holds MaxChunkSize samples.
// Returns ErrOutOfOrder when t <= the last stored timestamp (equal timestamps are rejected).
func (a *Appender) Append(t int64, v float64) error {
	if len(a.c.samples) >= MaxChunkSize {
		return ErrHitLimit
	}

	if len(a.c.samples) > 0 && a.c.samples[len(a.c.samples)-1].T >= t {
		return ErrOutOfOrder
	}

	a.c.samples = append(a.c.samples, Sample{
		T: t,
		V: v,
	})

	return nil
}

// Iterator returns a new forward-only iterator positioned before the first sample.
func (c *Chunk) Iterator() *Iterator {
	return &Iterator{c: c, pos: -1}
}

// Next advances the iterator to the next sample.
// Returns false when all samples have been visited.
func (i *Iterator) Next() bool {
	i.pos++
	return i.pos < len(i.c.samples)
}

// At returns the sample at the current iterator position.
// Behaviour is undefined if the most recent Next() returned false.
func (i *Iterator) At() Sample {
	return i.c.samples[i.pos]
}
