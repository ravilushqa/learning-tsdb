package gorilla

import (
	"math"
	"math/rand"
	"testing"
)

// --- BitWriter / BitReader ---

func TestBitRoundtrip(t *testing.T) {
	var w BitWriter
	// write: 1, 0, 1, 1, 0  (5 bits)
	for _, b := range []uint8{1, 0, 1, 1, 0} {
		w.WriteBit(b)
	}
	r := NewBitReader(w.Bytes())
	for i, want := range []uint8{1, 0, 1, 1, 0} {
		got, err := r.ReadBit()
		if err != nil {
			t.Fatalf("bit %d: unexpected error: %v", i, err)
		}
		if got != want {
			t.Errorf("bit %d: got %d, want %d", i, got, want)
		}
	}
}

func TestWriteBitsRoundtrip(t *testing.T) {
	cases := []struct {
		v uint64
		n uint8
	}{
		{0b1, 1},
		{0b101, 3},
		{0xFF, 8},
		{0x1234, 13},
		{math.MaxUint32, 32},
		{math.MaxUint64, 64},
	}
	var w BitWriter
	for _, c := range cases {
		w.WriteBits(c.v, c.n)
	}
	r := NewBitReader(w.Bytes())
	for _, c := range cases {
		got, err := r.ReadBits(c.n)
		if err != nil {
			t.Fatalf("ReadBits(%d): unexpected error: %v", c.n, err)
		}
		// mask to n bits
		mask := uint64(math.MaxUint64) >> (64 - c.n)
		if got != c.v&mask {
			t.Errorf("ReadBits(%d): got %b, want %b", c.n, got, c.v&mask)
		}
	}
}

// --- GorillaChunk ---

func collect(c *GorillaChunk) []Sample {
	var out []Sample
	it := c.Iterator()
	for it.Next() {
		out = append(out, it.At())
	}
	if it.Err() != nil {
		panic(it.Err())
	}
	return out
}

func TestSingleSample(t *testing.T) {
	c := NewGorillaChunk()
	_ = c.Appender().Append(1000, 3.14)
	got := collect(c)
	if len(got) != 1 {
		t.Fatalf("expected 1 sample, got %d", len(got))
	}
	if got[0].T != 1000 || got[0].V != 3.14 {
		t.Errorf("got {%d, %v}, want {1000, 3.14}", got[0].T, got[0].V)
	}
}

func TestConstantInterval(t *testing.T) {
	// Steady 15s scrape — delta is always 15000, dod always 0.
	// This is the hot path in real TSDBs.
	c := NewGorillaChunk()
	app := c.Appender()
	var want []Sample
	for i := 0; i < 120; i++ {
		s := Sample{T: int64(i+1) * 15000, V: float64(i) * 0.1}
		want = append(want, s)
		if err := app.Append(s.T, s.V); err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
	}
	got := collect(c)
	if len(got) != len(want) {
		t.Fatalf("expected %d samples, got %d", len(want), len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("sample %d: got {%d, %v}, want {%d, %v}",
				i, got[i].T, got[i].V, want[i].T, want[i].V)
		}
	}
}

func TestConstantValue(t *testing.T) {
	// Same value repeated — XOR is always 0, so each value costs 1 bit.
	c := NewGorillaChunk()
	app := c.Appender()
	for i := 0; i < 10; i++ {
		if err := app.Append(int64(i+1)*1000, 42.0); err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
	}
	got := collect(c)
	for i, s := range got {
		if s.V != 42.0 {
			t.Errorf("sample %d: got %v, want 42.0", i, s.V)
		}
	}
}

func TestSpecialFloats(t *testing.T) {
	c := NewGorillaChunk()
	app := c.Appender()
	vals := []float64{0.0, math.Inf(1), math.Inf(-1), math.NaN(), -0.0, 1e308, -1e-308}
	for i, v := range vals {
		if err := app.Append(int64(i+1)*1000, v); err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
	}
	got := collect(c)
	if len(got) != len(vals) {
		t.Fatalf("expected %d samples, got %d", len(vals), len(got))
	}
	for i := range vals {
		// compare as bits: NaN != NaN in IEEE754
		wantBits := math.Float64bits(vals[i])
		gotBits := math.Float64bits(got[i].V)
		if gotBits != wantBits {
			t.Errorf("sample %d: got bits %064b, want %064b", i, gotBits, wantBits)
		}
	}
}

func TestOutOfOrder(t *testing.T) {
	c := NewGorillaChunk()
	app := c.Appender()
	_ = app.Append(2000, 1.0)
	if err := app.Append(1000, 2.0); err == nil {
		t.Error("expected ErrOutOfOrder, got nil")
	}
	if err := app.Append(2000, 2.0); err == nil {
		t.Error("expected ErrOutOfOrder for equal timestamp, got nil")
	}
}

func TestHitLimit(t *testing.T) {
	c := NewGorillaChunk()
	app := c.Appender()
	for i := 0; i < MaxChunkSize; i++ {
		_ = app.Append(int64(i+1)*1000, float64(i))
	}
	if err := app.Append(int64(MaxChunkSize+1)*1000, 0); err != ErrHitLimit {
		t.Errorf("expected ErrHitLimit, got %v", err)
	}
}

func TestCompressionRatio(t *testing.T) {
	// 120 samples at steady interval with slowly-varying values.
	// Gorilla should beat raw storage (12 bytes/sample = 1440 bytes).
	c := NewGorillaChunk()
	app := c.Appender()
	v := 100.0
	for i := 0; i < 120; i++ {
		v += rand.NormFloat64() * 0.01
		_ = app.Append(int64(i+1)*15000, v)
	}
	raw := 120 * 12 // 12 bytes per sample (8 T + 8 V, minus 4 for int64 overhead)... just use 16
	raw = 120 * 16
	got := len(c.buf.Bytes())
	if got >= raw {
		t.Errorf("compression made things worse: %d bytes encoded vs %d bytes raw", got, raw)
	}
	t.Logf("compression: %d bytes for 120 samples (raw would be %d)", got, raw)
}
