# task02-delta

The first half of Gorilla. Compress timestamps; leave values raw for now.

Two ideas combine here:

**Bit-level I/O.** Variable-width encodings can't live inside a `[]byte` boundary. You need a writer that packs bits MSB-first across byte edges and a reader that pulls them back, regardless of how the byte boundaries fall. `BitWriter`/`BitReader` are tiny but surprisingly easy to get wrong — partial-byte flush, n=64 reads, buffer-end EOF. Get them right here and every later compression stage rides on top.

**Delta-of-delta timestamps.** Most metric scrapes happen at a steady interval. The delta between consecutive timestamps is constant; the *delta of that delta* is zero almost always. Encode dod==0 as a single bit and you crush the timestamp axis to ~1 bit per sample in steady state. Larger drifts fall into wider buckets (7/9/12 bits), with a 64-bit escape for jumps. See `WriteDoD` for the bucket layout.

Values in this task are written raw (full 64 bits each). The compression test confirms timestamps already buy you ~50% even before XOR encoding shows up.

`WriteDoD` and `ReadDoD` are exported because **task03-gorilla** imports this package — it reuses the bit primitives and the dod helpers, then layers XOR float compression on top to complete the Gorilla format.

Reference: Pelkonen et al., "Gorilla: A Fast, Scalable, In-Memory Time Series Database" (VLDB 2015), §4.1 (timestamps).
Prometheus source: `tsdb/chunkenc/xor.go` — same scheme, both halves in one file.
