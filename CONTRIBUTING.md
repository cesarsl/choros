# Contributing to choros

Thank you for your interest in contributing to **choros**!

## Development Requirements

- Go **1.24+** (tested in CI on Linux with Go 1.24 and 1.27, on Windows with Go 1.27, and weekly on macOS)
- Zero external runtime dependencies (standard library only)

## Common Commands

```bash
# Run all tests with race detector
go test -race ./...

# Run vet and formatting checks
go vet ./...
gofmt -l .

# Verify snapshots against MANIFEST.json and regenerate *_gen.go files
go generate ./...

# Run benchmarks
go test -bench=. -benchmem ./...
```

## Coverage and fuzzing

Run `make coverage` to include cross-package tests and write `coverage.out`. Inspect individual functions with `go tool cover -func=coverage.out` or open the source report with `go tool cover -html=coverage.out`.

The Go 1.27 CI job publishes a statement coverage summary. It checks a 93% minimum for the public packages combined and 85% for the generator. To run the same checks locally, use `MIN_PUBLIC_COVERAGE=93 MIN_GEN_COVERAGE=85 make coverage`.

Run `make fuzz` to exercise each fuzz target available on your Go version for five seconds with two workers. For a longer session, use `make fuzz FUZZTIME=30s FUZZWORKERS=4`. Keep failing inputs as regression cases. A weekly workflow fuzzes each target for one minute and prints any failing input in its log.

## Consumer performance

Go 1.27 CI runs the same `internal/footprint.py` probe against the first parent and the proposed tree. Each case uses a stripped executable for size and initialization, then measures the first call and 200 repeated calls. Results are medians across seven runs. Times are advisory.

CI fails when a metric grows by at least 15% **and** the increase reaches its minimum below. From a zero baseline the minimum alone applies.

| Metric | Minimum increase |
|---|---:|
| Binary size, initialization bytes or first-call bytes | 4,096 bytes |
| First-call allocations | 16 allocations |
| Repeated-call bytes | 16 bytes per call |
| Repeated-call allocations | 1 allocation per call |

To reproduce locally, set `BASE` to a checkout of the comparison revision and run these commands from the proposed tree. Choose cases that run on both revisions.

```sh
probe="$PWD/internal/footprint.py"
out=$(mktemp -d)
(cd "$BASE" && python3 "$probe") > "$out/before.csv"
python3 "$probe" > "$out/after.csv"
python3 "$probe" --check --report "$out/before.csv" "$out/after.csv"
```

Omit `--check` for a report without enforcement. Run `python3 -B -m unittest internal.test_footprint` to test the comparison logic.

## Public API review

Run `sh internal/api.sh` with release tags available locally, or pass a baseline such as `sh internal/api.sh v1.20261220.1`. CI compares the current checkout with the nearest reachable v1 release tag under both supported toolchains. CI fails if an exported declaration was removed or changed. Additions pass. Each summary shows exported declaration changes, including constants, struct fields, tags, comparability and declared methods.

Run `sh internal/api.sh --check` for the same check locally. Parameter names are ignored. To accept an intended break, copy the reported line into [internal/api-breaking.txt](internal/api-breaking.txt) and describe it in the changelog. Clear the list after the release.

The check does not cover behavior or wire formats beyond struct tags, so review those separately. Run `go run docs/api-audit.go` for the cross-package checks described in the [audit](docs/api-audit.md). Prefer keeping existing entry points and documenting replacements before removing a public symbol.

## Updating Standards Data

Edit the generator or its inputs instead of editing `*_gen.go` files. Run `go generate ./...` to verify the local snapshots and rebuild the catalogs offline.

To fetch the same upstream branches as the monthly workflow, run the following from the repository root with a clean working tree.

```bash
go run ./internal/gen -fetch -iso-codes-ref=main -cldr-ref=main -libphonenumber-ref=master -tz-ref=main
go generate ./...
git diff --stat
```

With no ref flags, `-fetch` uses the four commit IDs defined in [fetch.go](internal/gen/fetch.go). It still downloads the live IANA language registry and address data. You can select a branch, tag or commit for each Git source. The generator resolves branches and tags before downloading.

| Partial refresh | Command |
|---|---|
| Localized names, symbols, endonyms and timezone cities | `go run ./internal/gen -fetch-names -cldr-ref=main -verify` |
| Address formats and postal data | `go run ./internal/gen -fetch-address -verify` |
| Published holiday calendars | `go run ./internal/gen -fetch-holidays -verify` |

The fetch commands and `-write-manifest` stage snapshots, the manifest and generated Go files in a temporary directory under the repository root. Publication starts only after generation succeeds. The generator journals changed paths and saves original files before publication. If a file replacement fails, it rolls back earlier replacements. If the process stops during publication, the next generator invocation rolls back the unfinished transaction from the journal. If recovery itself fails, the error gives the backup directory. Avoid concurrent edits or refreshes.

Review the [manifest](internal/gen/data/MANIFEST.json) and generated diff before committing. Top-level refs identify the last full refresh. `source_releases` records readable release anchors for unchanged top-level refs; the commit SHAs remain authoritative. If a full refresh changes a ref, the generator clears that source's old release anchor so it can be updated from the new upstream metadata. For a names-only update, check the revision in each affected file URL. Use `-verify` to check the recorded hashes. The `-write-manifest` option replaces them with hashes of the current files.

## Pull Requests

1. Keep changes focused and well-tested (table-driven tests).
2. Ensure `gofmt -l .` is empty, `go vet ./...` passes, and `go test -race ./...` passes.
3. If you modified `internal/gen/`, run `go generate ./...` and include the regenerated `*_gen.go` files.
