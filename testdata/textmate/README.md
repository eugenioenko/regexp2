# TextMate scanner benchmarks

Run `go test -run '^$' -bench '^BenchmarkTextMate$' -benchmem .` to measure the
engine's capture-index searches. A batch is 18 calls. The benchmark reuses the
capture buffer and excludes compilation, tokenization and scanner memoization.

The calls come from [textmate-go v0.7.0](https://github.com/eugenioenko/textmate-go/tree/v0.7.0).
For each file, we tokenized lines in order, carrying the rule stack forward,
and recorded the pattern, input, rune start and exclusive start limit at
`oniguruma.OnigScanner.match`. A limit of -1 means unbounded. We selected the
six most-called patterns per file, breaking ties by first appearance, and
kept the first, middle and last call for each. This gives each pattern equal
weight. The benchmark is independent of a textmate-go checkout.

| Benchmark | Source fixture |
| --- | --- |
| TSX | `conformance/corpus/web/component.tsx` |
| TypeScript | `benchmarks/corpus/client.ts` |
| CPP | `benchmarks/corpus/matrix.cpp` |
| HTML | `conformance/corpus/web/multiline.html` |
| JSON | `benchmarks/corpus/package.json` |

The [grammar manifest](https://github.com/eugenioenko/textmate-go/blob/v0.7.0/grammars/MANIFEST.md)
records the VS Code grammar sources. The fixture excerpts and patterns are
covered by the accompanying MIT license.

## Comparing commits

From the repository root, with Python 3 and Go available, run

```sh
go install golang.org/x/perf/cmd/benchstat@v0.0.0-20260908200009-22c9c6c9d4da
python3 scripts/bench.py "$(git merge-base fork/master HEAD)" HEAD
```

Use the remote for this fork in the merge-base command. Both commits must
support `FindRunesCaptureIndicesWithMemo`. The script builds temporary snapshots
with the current TextMate workload and runs ten base/head pairs on one Go
scheduler thread. Each TextMate sample runs for 200 ms. The existing regexcmp,
search, string processing and helper benchmarks use 50 ms each. Adjust
`--count`, `--textmate-time` or `--time` for local experiments.

The ignored `benchmarks/` directory contains raw samples, benchstat text and
CSV tables for timing, bytes and allocations, and a Markdown summary. In CI
the same files are attached to the run. Nightly runs compare master against
its last commit at least 24 hours earlier. PR reports flag significant
TextMate slowdowns above 5% at p < 0.05. These warnings are advisory while
we measure runner variability. Missing suites or build failures fail the job.
