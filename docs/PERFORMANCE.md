# Performance

Measured on a 12-core Windows dev machine (Go 1.22, `go test -bench=. -benchmem`).
Run them yourself with:

```bash
make bench
```

## Results (2026-08-07)

| Benchmark | Input | ns/op | B/op | allocs/op |
|---|---|---|---|---|
| `Format` | 100-record document | 4.0 µs | 5.6 KB | 31 |
| `Minify` | 100-record document | 3.9 µs | 5.7 KB | 34 |
| `GetStats` | 100-record document | 5.9 µs | 6.3 KB | 46 |
| `Parse` | 1,000 records (~11k elements) | 9.4 ms | 4.85 MB | 102k |
| `Validate` | 1,000 records | 2.6 ms | 710 KB | 23k |
| `XPath Query` (`//book[@kind='fiction']/title`) | 1,000 records | 1.3 ms | 1.06 MB | 23k |

## Notes

- Streaming commands (`format`, `minify`, `validate`, `stats`) process tokens in
  a single pass and use constant memory regardless of document size.
- DOM commands (`parse`, `xpath`, `search`, `tree`, `diff`, `tui`) build the
  full tree; memory scales with document size. A 1,000-record document parses
  in ~9 ms and consumes ~4.9 MB including the tree.
- These numbers are not claims of superiority over other tools — they are the
  honest baseline for this implementation, so future regressions are visible.
