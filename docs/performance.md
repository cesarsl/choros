# Performance and footprint

The [v1.20261220.5 baseline](footprint-v1.20261220.5.csv) and [v1.20261220.6 results](footprint.csv) were measured on Linux amd64 with Go 1.27.5, an AMD Ryzen 7 5700G, CGO disabled and one Go scheduler thread. Both runs used the same consumer programs. Each row describes a single API and input.

## Search latency

The first text query builds a catalog index. Subsequent calls reuse that index. The table shows elapsed time per call and the change in live heap after building the index.

| Query | First call, ms (.5 → .6) | Warm, µs (.5 → .6) | Extra retained heap, KiB (.5 → .6) |
|---|---:|---:|---:|
| Languages, `alemao` | 47.78 → 34.06 | 526.8 → 88.3 | 960 → 1,122 |
| Timezones, `São Paulo` | 7.70 → 7.12 | 320.3 → 34.9 | 474 → 596 |
| Countries, `Brazli` | 3.79 → 3.70 | 119.5 → 10.4 | 195 → 263 |
| Currencies, `Real brasileiro` | 3.53 → 3.21 | 98.7 → 12.2 | 215 → 242 |
| Subdivisions, `São Paulo` within BR | 3.73 → 3.87 | 1.41 → 0.93 | 676 → 721 |
| Scripts, `cirilico` | 2.31 → 2.11 | 70.0 → 8.7 | 124 → 167 |
| Groups, `Uniao Europeia` | 0.18 → 0.17 | 2.92 → 1.40 | 6 → 10 |

Each normalized label now stores a 64-bit mask of its characters. A query with two or more distinct missing bits cannot match by substring or by a single edit. Short queries require all bits because typo matching starts at four characters. Collisions send extra labels to the original ranking function. This trades some retained index memory for less scanning on each query.

An allocation profile attributed 58% of the baseline language query's allocations by volume to building locale fallback chains. Caching the 24 bundled chains limits cache growth while allowing arbitrary input tags. Together with the search changes this reduced first-call allocations from 6.90 MB to 3.15 MB.

## Linking and startup

Statically declared lazy indexes let the Go linker discard unused catalogs. The table gives the full stripped executable size and memory allocated during choros package initialization. The amount saved depends on which other APIs the application uses.

| Consumer | Binary MB (.5 → .6) | Init MB (.5 → .6) |
|---|---:|---:|
| `choros.ByAlpha2("BR")` | 2.13 → 2.13 | 0.014 → 0.014 |
| `names.Country("BR", "pt")` | 3.63 → 2.45 | 2.86 → 1.03 |
| `names.CountryByName("Brasil", "pt")` | 3.71 → 2.55 | 2.34 → 0.52 |
| `search.Countries("BR")` | 6.11 → 2.73 | 3.66 → 1.12 |
| `search.Timezones("São Paulo")` | 6.00 → 2.82 | 3.59 → 1.37 |
| `search.Languages("alemao")` | 6.00 → 3.92 | 3.59 → 1.48 |

Use `choros.ByAlpha2` for known country codes. `search.Countries` bypasses the text index for exact codes but still links the text search path. The 200-call probe showed a slower exact-code lookup (331 → 421 ns). Five longer Go benchmark runs gave the opposite direction (median 483 → 429 ns). Both versions allocated 448 bytes in five allocations per call. Use longer benchmarks for sub-microsecond operations.

An alternative that wrapped generated country reverse maps in lazy builders grew the country search executable by about 440 KiB. The release keeps the generated tables and their existing collision ordering.

## Name catalog storage (2026-12-23)

Name catalogs are generated as sorted static slices instead of map literals, so the program does not build them on the heap during package initialization. This section compares `main` at 543d63e with this change, measured on the same machine. Values are medians from the footprint runs before and after the change.

| Consumer | Init bytes (main → change) | Init time, µs | Binary bytes | Warm time, ns |
|---|---:|---:|---:|---:|
| `names.Country("BR", "pt")` | 1,113,688 → 45,456 | 557 → 39 | 2,490,528 → 2,437,280 | 43 → 88 |
| `names.CountryByName("Brasil", "pt")` | 579,632 → 52,072 | 422 → 43 | 2,588,832 → 2,584,736 | 257 → 311 |
| `search.Timezones("São Paulo")` | 1,473,232 → 74,984 | 863 → 75 | 2,871,456 → 2,875,552 | 34,387 → 36,361 |
| `search.Languages("alemao")` | 1,562,680 → 484,888 | 1,115 → 425 | 3,977,376 → 4,038,816 | 90,499 → 88,484 |

Binaries that use these catalogs changed by between -53,248 and +61,440 bytes. Each single name lookup is about 50 ns slower because it uses a binary search instead of a map. In 25 fresh processes, the median first `search.Languages` query rose from about 35 to 42 ms, since building that index checks every language in every locale.

`search.Groups` labels are normalized by the generator. Its first query went from 184 to 14 µs and from 34,424 to 608 allocated bytes. The other searches still build their indexes on first use, because prepared labels for larger catalogs would grow binaries.

## Reproduction

From the module root with Python 3 and Go installed, run

```sh
python3 internal/footprint.py > /tmp/footprint.csv
python3 internal/footprint.py --report docs/footprint.csv /tmp/footprint.csv
go test -run '^$' -bench . -benchmem -count=5 ./...
```

The Python script uses only the standard library. It builds one minimal Go program per case with `-trimpath -ldflags="-s -w"`. Binary sizes include the Go runtime and linked standard-library dependencies. The empty executable was 1,216,672 bytes. Deltas from different programs overlap and cannot be summed. Each binary runs seven times with `GODEBUG=inittrace=1`. Init times and allocated bytes sum only choros packages, excluding process launch and standard-library initialization.

A second program without tracing measures seven fresh processes per case. It records heap bytes after GC before the call, elapsed time and total allocated bytes during the first call, the change in live heap after another GC, then average time, allocated bytes and allocation count over 200 warm calls. CSV values are medians. Retained heap excludes executable mappings and static data. Sub-microsecond timings and small heap differences are sensitive to noise. The programs test one successful input each, with no concurrency. These figures are a machine-specific baseline.


The Go 1.27 CI job runs the current measurement script against the first parent and the checked-out revision on the same runner. The job summary highlights increases of at least 15% that also exceed a minimum absolute change. These comparisons are advisory. Use the raw CSV for absolute measurements.
