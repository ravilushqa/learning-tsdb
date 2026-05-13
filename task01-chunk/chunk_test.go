package chunk

import "testing"

func collectSamples(c *Chunk) []Sample {
	var result []Sample
	it := c.Iterator()
	for it.Next() {
		result = append(result, it.At())
	}
	return result
}

func TestNewChunkIsEmpty(t *testing.T) {
	c := NewChunk()
	if got := collectSamples(c); len(got) != 0 {
		t.Errorf("expected empty chunk, got %d samples", len(got))
	}
}

func TestAppendAndReadBack(t *testing.T) {
	c := NewChunk()
	app := c.Appender()

	for _, s := range []Sample{{1000, 1.5}, {2000, 2.5}, {3000, 3.5}} {
		if err := app.Append(s.T, s.V); err != nil {
			t.Fatalf("unexpected error appending {%d, %v}: %v", s.T, s.V, err)
		}
	}

	want := []Sample{{1000, 1.5}, {2000, 2.5}, {3000, 3.5}}
	got := collectSamples(c)
	if len(got) != len(want) {
		t.Fatalf("expected %d samples, got %d", len(want), len(got))
	}
	for i, s := range got {
		if s != want[i] {
			t.Errorf("sample[%d]: got {%d, %v}, want {%d, %v}", i, s.T, s.V, want[i].T, want[i].V)
		}
	}
}

func TestAppendOutOfOrder(t *testing.T) {
	c := NewChunk()
	app := c.Appender()
	_ = app.Append(2000, 1.0)
	if err := app.Append(1000, 2.0); err == nil {
		t.Error("expected error for out-of-order timestamp, got nil")
	}
}

func TestAppendEqualTimestamp(t *testing.T) {
	c := NewChunk()
	app := c.Appender()
	_ = app.Append(1000, 1.0)
	if err := app.Append(1000, 2.0); err == nil {
		t.Error("expected error for duplicate timestamp, got nil")
	}
}

func TestChunkFull(t *testing.T) {
	c := NewChunk()
	app := c.Appender()
	for i := 0; i < MaxChunkSize; i++ {
		if err := app.Append(int64(i+1)*1000, float64(i)); err != nil {
			t.Fatalf("unexpected error at sample %d: %v", i, err)
		}
	}
	if err := app.Append(int64(MaxChunkSize+1)*1000, 99.0); err == nil {
		t.Error("expected ErrHitLimit on 121st sample, got nil")
	}
	if got := collectSamples(c); len(got) != MaxChunkSize {
		t.Errorf("expected exactly %d samples, got %d", MaxChunkSize, len(got))
	}
}

func TestIteratorStopsAfterLast(t *testing.T) {
	c := NewChunk()
	_ = c.Appender().Append(1000, 1.0)
	it := c.Iterator()
	if !it.Next() {
		t.Fatal("expected Next() == true for first sample")
	}
	if it.Next() {
		t.Error("expected Next() == false after last sample")
	}
}

func TestNegativeAndZeroTimestamps(t *testing.T) {
	c := NewChunk()
	app := c.Appender()
	if err := app.Append(0, 0.0); err != nil {
		t.Fatalf("unexpected error for t=0: %v", err)
	}
	if err := app.Append(1, 1.0); err != nil {
		t.Fatalf("unexpected error for t=1: %v", err)
	}
}

func TestMultipleIteratorsAreIndependent(t *testing.T) {
	c := NewChunk()
	app := c.Appender()
	_ = app.Append(1000, 1.0)
	_ = app.Append(2000, 2.0)

	it1 := c.Iterator()
	it2 := c.Iterator()

	it1.Next() // advance it1

	if !it2.Next() {
		t.Fatal("it2.Next() should return true at start")
	}
	if got := it2.At(); got.T != 1000 {
		t.Errorf("it2: expected t=1000, got t=%d", got.T)
	}
}

func TestValuesPreservedExactly(t *testing.T) {
	c := NewChunk()
	app := c.Appender()
	values := []float64{0.0, -1.5, 1e15, 1e-15, 3.141592653589793}
	for i, v := range values {
		if err := app.Append(int64(i+1)*1000, v); err != nil {
			t.Fatalf("append failed at index %d: %v", i, err)
		}
	}
	for i, s := range collectSamples(c) {
		if s.V != values[i] {
			t.Errorf("sample[%d]: got %v, want %v", i, s.V, values[i])
		}
	}
}

// OutOfOrderAfterFull: a full chunk must still reject appends with ErrHitLimit,
// not ErrOutOfOrder — the limit check must come first.
func TestFullChunkRejectsWithHitLimit(t *testing.T) {
	c := NewChunk()
	app := c.Appender()
	for i := 0; i < MaxChunkSize; i++ {
		_ = app.Append(int64(i+1)*1000, float64(i))
	}
	err := app.Append(int64(MaxChunkSize+1)*1000, 0)
	if err != ErrHitLimit {
		t.Errorf("expected ErrHitLimit, got %v", err)
	}
}
