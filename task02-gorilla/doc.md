# task02-gorilla

Gorilla encoding compresses TSDB chunks to ~1.37 bytes per sample (vs 12 bytes raw). Two independent tricks:

Timestamps use delta-of-delta encoding. At a steady 15s scrape interval the delta is always 15000; the delta-of-delta is 0, encoded in 1 bit. Small drifts fit in 7 or 12 bits. Large jumps need a full 64-bit escape. In practice >96% of samples hit the 1-bit case.

Values use XOR of consecutive float64 bits. Adjacent metric readings share most bits; XOR zeros them out. You encode only the "meaningful bits" (between leading and trailing zeros) plus a short header describing how many. When XOR is 0 (value unchanged) you write a single 0 bit.

This task builds three things: a bit-level writer/reader over a []byte, and a GorillaChunk with Appender and Iterator that match the task01 interface shape. The encoding is self-contained — no import of task01-chunk needed.

Reference: Pelkonen et al., "Gorilla: A Fast, Scalable, In-Memory Time Series Database" (VLDB 2015).
Prometheus source: tsdb/chunkenc/xor.go.
