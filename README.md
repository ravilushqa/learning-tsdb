# TSDB

A Prometheus-architecture time-series database built from scratch. Covers compressed chunks (Gorilla encoding), in-memory head block with WAL, label-based inverted index, immutable on-disk blocks, range querier, and basic compaction — the Prometheus TSDB architecture that Grafana Mimir builds on.

## Core concept: what makes a TSDB different

A regular relational database is optimized for arbitrary reads and writes — any row, any time. A time series database is optimized for one specific access pattern: you almost always **write at now** and **query a range of the past**. That single constraint unlocks a set of aggressive storage choices that make TSDBs far more efficient for this use case.

The fundamental unit is a **sample**: a `(timestamp, float64)` pair. Millions arrive per second. The database's job is to ingest them without falling over, compress them aggressively, and answer range queries fast.

## How Prometheus TSDB works

The storage is split into two layers: an in-memory write path and an on-disk read path.

![TSDB write path](assets/tsdb_write_path.svg)

**Key ideas to internalize:**

- **WAL** is your durability guarantee. Every sample gets appended there first — sequential disk writes are fast. If the process crashes, you replay the WAL to reconstruct in-memory state.
- **Head block** is an in-memory structure holding ~2 hours of data as compressed chunks per time series. It's the hot path. Writes are lock-striped so concurrent ingestion doesn't serialize.
- When the head block crosses the 2h boundary, it gets **flushed to a persisted block** on disk. A block is an immutable directory containing: `chunks/` (compressed samples), `index` (maps label sets → series → chunk positions), and `meta.json`.
- **Compaction** merges small blocks into larger ones (2h → 6h → 24h → …). This is where downsampling and tombstone deletion happen.

## The compression story

Two algorithms do the heavy lifting:

- **Delta-of-delta timestamps**: Instead of storing absolute timestamps, store deltas of deltas. At a steady 15s scrape interval the delta is always 15000ms; the delta-of-delta is 0, encoded in 1 bit. Real Prometheus data compresses to ~1.3 bytes per sample vs ~16 bytes raw.
- **XOR float compression (values)**: Most metrics change slowly — CPU stays near 30% for a while. XOR-ing consecutive floats leaves mostly zeros in the mantissa, which compresses trivially. Only the "meaningful bits" between leading and trailing zeros need to be stored.

## Plan

1. ✅ task01-chunk — Raw chunk with Appender/Iterator; understand the 120-sample limit and monotone timestamp invariant
2. 🔄 task02-delta — Bit-level I/O + delta-of-delta timestamps; values still stored raw (timestamps compress, values don't yet)
3. ⏳ task03-gorilla — XOR float compression on top of task02-delta; result is the full Gorilla-encoded chunk at the heart of every TSDB
4. ⏳ task04-head — MemSeries + Head block: route samples to the right series, manage the mutable in-memory write buffer
5. ⏳ task05-labels — Label sets, matchers, and posting lists: the inverted index for series selection (built before WAL because WAL series records reference labels)
6. ⏳ task06-wal — Write-ahead log: durability via sequential append, plus checkpointing to keep replay bounded
7. ⏳ task07-block — Immutable on-disk block: chunks segments, `index` (with symbol table to intern label strings), `meta.json`
8. ⏳ task08-querier — Range query: label-match → series → overlapping chunks at the boundary → merged iterator
9. ⏳ task09-compaction — Merge 2+ blocks: deduplicate samples, apply tombstones, advance through levels (2h → 6h → 24h)

## Notes

- task01: limit check must precede out-of-order check; `pos: -1` cursor avoids a `total` field entirely
