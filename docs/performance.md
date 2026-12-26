# Performance and footprint

The [v1.20261220.5 baseline](footprint-v1.20261220.5.csv) and later sections were measured on Linux amd64 with Go 1.27.5, an AMD Ryzen 7 5700G, CGO disabled and one Go scheduler thread. The latest machine-specific snapshot in [footprint.csv](footprint.csv) is from `main` at `f5b30a9` (after #58). Each row describes a single API and input.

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

## Static tables and search cold-start (v1.20261225.0)

In `v1.20261225.0`, `locale`, `subdivision`, `holidays` English translations, and `names` alias/parent tables moved to static sorted slices (`internal/table`), and `internal/textfold` replaced its package-level map with a `switch`-based folder. Shared CLDR tables moved to `internal/namedata` so `search` builds its lazy indexes directly from populated rows with slab-backed labels and zero-copy per-country subdivision subslices, while keeping linker dead-code elimination intact for `names` consumers.

The tables below compare `v1.20261223.2` (`45c5a1d`) with `v1.20261225.0` (`9a1eb56`) measured on the same machine. Full current medians are in [footprint.csv](footprint.csv).

| Consumer | Binary bytes | Init bytes | Init time, µs | Warm time, ns |
|---|---:|---:|---:|---:|
| `locale` | 3,260,576 → 3,063,968 (−6.0%) | 446,472 → 0 (−100.0%) | 400 → 0 | 146 → 168 |
| `subdivision` | 2,601,120 → 2,478,240 (−4.7%) | 218,480 → 0 (−100.0%) | 180 → 0 | 13 → 57 |
| `names` | 2,371,744 → 2,367,648 (−0.2%) | 17,288 → 13,656 (−21.0%) | 20 → 13 | 85 → 85 |
| `names.locale` | 2,494,624 → 2,502,816 (+0.3%) | 23,904 → 13,656 (−42.9%) | 24 → 13 | 330 → 387 |
| `names.any` | 2,396,320 → 2,396,320 (+0.0%) | 20,272 → 13,656 (−32.6%) | 19 → 12 | 287 → 316 |

| Search query | Binary | Init bytes | First call, ms | Cold bytes | Cold allocs |
|---|---:|---:|---:|---:|---:|
| `search.languages` | −5.3% | 456,720 → 0 (−100.0%) | 41.43 → 10.85 (−73.8%) | 3,201,944 → 2,146,216 (−33.0%) | 61,053 → 52,905 (−13.3%) |
| `search.subdivisions` | −3.8% | 453,808 → 228,712 (−49.6%) | 4.00 → 2.81 (−29.9%) | 2,463,704 → 1,178,656 (−52.2%) | 24,318 → 19,118 (−21.4%) |
| `search.timezones` | −1.1% | 74,896 → 50,992 (−31.9%) | 9.14 → 7.02 (−23.2%) | 1,406,728 → 1,414,272 (+0.5%) | 39,842 → 39,561 (−0.7%) |
| `search.countries` | −0.9% | 93,024 → 82,776 (−11.0%) | 4.47 → 3.90 (−12.8%) | 630,520 → 630,368 (−0.0%) | 20,283 → 20,277 (−0.0%) |
| `search.currencies` | −0.7% | 26,424 → 16,176 (−38.8%) | 4.08 → 3.56 (−12.7%) | 603,272 → 607,776 (+0.7%) | 14,707 → 14,661 (−0.3%) |
| `search.scripts` | −0.9% | 23,904 → 0 (−100.0%) | 2.69 → 2.50 (−7.1%) | 446,416 → 422,608 (−5.3%) | 12,566 → 10,657 (−15.2%) |
| `search.groups` | +0.0% | 7,600 → 984 (−87.1%) | 0.019 → 0.024 | 608 → 608 | 6 → 6 |

Warm `subdivision.ByCode` trades map hashing (~13 ns) for binary search (~57 ns, still 0 allocations) in exchange for 0-byte startup heap and a 4.7% smaller binary.

## Zero-allocation package init (post-v1.20261225.0, #58)

Following `v1.20261225.0`, PR #58 migrated all remaining generated maps (`data_gen.go`, `address`, `phone`, `timezone`, `currency`, `preferences`, `travel`, `historic`, `geo`, `group`, `holidays.sources`, and `sites_gen.go`) to static sorted slices (`internal/table`) or sorted slices with `slices.BinarySearch`, and converted the four small non-generated lookup maps in `travel` to `switch` functions.

Every consumer case measured in [footprint.csv](footprint.csv) (all 27 cases plus `baseline`) now initializes with **0 allocated bytes** and **0 µs** init time. The table below highlights the largest drops comparing `v1.20261225.0` (`9a1eb56`) with `main` (`f5b30a9`) on the same machine. Cold/warm allocation counts stayed flat (`0.0%`) across all 27 cases.

| Consumer | Binary bytes | Init bytes | Init time, µs | Warm time, ns |
|---|---:|---:|---:|---:|
| `search.subdivisions` | 2,998,432 → 2,986,144 (−0.4%) | 228,712 → 0 (−100.0%) | 176 → 0 | 895 → 999 |
| `phone` | 2,482,336 → 2,470,048 (−0.5%) | 83,456 → 0 (−100.0%) | 75 → 0 | 1,897 → 1,937 |
| `search.countries` | 2,637,984 → 2,621,600 (−0.6%) | 82,776 → 0 (−100.0%) | 82 → 0 | 11,503 → 11,918 |
| `search.timezones` | 2,842,784 → 2,826,400 (−0.6%) | 50,992 → 0 (−100.0%) | 67 → 0 | 36,441 → 35,659 |
| `timezone` | 2,068,640 → 2,064,544 (−0.2%) | 41,736 → 0 (−100.0%) | 47 → 0 | 46 → 110 |
| `geo` | 2,039,968 → 2,019,488 (−1.0%) | 35,056 → 0 (−100.0%) | 39 → 0 | 33 → 83 |
| `group` | 2,015,392 → 2,011,296 (−0.2%) | 29,240 → 0 (−100.0%) | 30 → 0 | 21 → 44 |
| `holidays` | 2,769,056 → 2,769,056 (+0.0%) | 23,216 → 0 (−100.0%) | 21 → 0 | 2,208 → 2,424 |
| `search.currencies` | 2,355,360 → 2,351,264 (−0.2%) | 16,176 → 0 (−100.0%) | 19 → 0 | 13,529 → 12,891 |
| `choros` | 2,125,984 → 2,125,984 (+0.0%) | 13,656 → 0 (−100.0%) | 12 → 0 | 188 → 184 |
| `address` | 2,072,736 → 2,068,640 (−0.2%) | 13,656 → 0 (−100.0%) | 12 → 0 | 116 → 164 |
| `preferences` | 2,064,544 → 2,060,448 (−0.2%) | 13,656 → 0 (−100.0%) | 12 → 0 | 16 → 33 |
| `travel` | 2,056,352 → 2,052,256 (−0.2%) | 13,656 → 0 (−100.0%) | 12 → 0 | 134 → 193 |
| `currency` | 2,027,680 → 2,027,680 (+0.0%) | 6,616 → 0 (−100.0%) | 7 → 0 | 41 → 56 |
| `historic` | 2,007,200 → 2,003,104 (−0.2%) | 1,880 → 0 (−100.0%) | 3 → 0 | 188 → 160 |
| `search.groups` | 2,085,024 → 2,080,928 (−0.2%) | 984 → 0 (−100.0%) | 3 → 0 | 5,229 → 4,752 |

Sub-microsecond lookups (`geo`, `group`, `preferences`, `timezone`, `address`, `travel`) trade map hashing for binary search (0 allocations) in exchange for eliminating package-init heap allocations across the entire module.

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
