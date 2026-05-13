# TSDB

A Prometheus-architecture time-series database built from scratch. Covers compressed chunks (Gorilla encoding), in-memory head block with WAL, label-based inverted index, immutable on-disk blocks, range querier, and basic compaction — the full stack behind Grafana Mimir.

## Plan

1. ✅ task01-chunk — Raw chunk with Appender/Iterator; understand the 120-sample limit and monotone timestamp invariant
2. 🔄 task02-gorilla — Gorilla encoding: XOR floats + delta-of-delta timestamps; the compression at the heart of every TSDB
3. ⏳ task03-head — MemSeries + Head block: route samples to the right series, manage the mutable in-memory write buffer
4. ⏳ task04-wal — Write-ahead log: survive crashes, replay on startup
5. ⏳ task05-labels — Label sets, matchers, and posting lists: the inverted index for series selection
6. ⏳ task06-block — Immutable on-disk block: chunks file + index file
7. ⏳ task07-querier — Range query: label-match → series → overlapping chunks → merged iterator
8. ⏳ task08-compaction — Merge 2+ blocks: deduplicate samples, rewrite, delete old

## Notes

- task01: limit check must precede out-of-order check; `pos: -1` cursor avoids a `total` field entirely
