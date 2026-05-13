# task01-chunk

A Chunk is the atomic unit of TSDB storage: a fixed-capacity, append-only, in-memory sequence of (timestamp, value) samples with strictly monotone timestamps.

In Prometheus, a chunk holds ~120 samples — roughly 2 hours at a 15s scrape interval. This size is deliberate: small enough to compress well as a unit, large enough that per-chunk metadata overhead is negligible. The cap also bounds the worst-case iteration in a range query to a known constant.

The monotone timestamp invariant (`t > last_t`) is non-negotiable. Everything above this layer — delta encoding, binary search, merge-join across chunks — assumes it. A TSDB is fundamentally a write-once ordered log per series, not a general key-value store.

Prometheus's concrete chunk type is `chunkenc.XORChunk` (Gorilla-encoded). We start with raw `[]Sample` storage here; task02 adds delta-of-delta timestamp compression on top of this same Appender/Iterator interface, and task03 adds XOR value compression to complete the Gorilla format.
