# Contributing to choros

Thank you for your interest in contributing to **choros**!

## Development Requirements

- Go **1.24+** (tested in CI on Go 1.24 and 1.27)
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

The Go 1.27 CI job publishes a statement coverage summary. It checks a 93% minimum for the public packages combined and 76% for the generator. To run the same checks locally, use `MIN_PUBLIC_COVERAGE=93 MIN_GEN_COVERAGE=76 make coverage`.

Run `make fuzz` to exercise each fuzz target available on your Go version for five seconds with two workers. For a longer session, use `make fuzz FUZZTIME=30s FUZZWORKERS=4`. Keep failing inputs as regression cases.

## Public API review

Run `sh internal/api.sh` with release tags available locally, or pass a baseline such as `sh internal/api.sh v1.20261220.1`. CI compares the current checkout with the nearest reachable v1 release tag under both supported toolchains. Each summary shows exported declaration changes, including constants, struct fields, tags, comparability and declared methods.

The report is advisory. Parameter renames can produce harmless differences. Review behavior and wire formats separately. Run `go run docs/api-audit.go` for the cross-package checks described in the [audit](docs/api-audit.md). Prefer keeping existing entry points and documenting replacements before removing a public symbol.

## Updating Standards Data

All `*_gen.go` files are generated from checksum-verified snapshots in `internal/gen/data/` tracked by `internal/gen/data/MANIFEST.json`.

- **Never hand-edit `*_gen.go` files.** Edit `internal/gen/` or refresh snapshots instead.
- To pull fresh upstream ISO, CLDR, and IANA snapshots and update `MANIFEST.json`:

```bash
go run ./internal/gen -fetch
```

- You can select upstream refs with `-iso-codes-ref=<tag>` and `-cldr-ref=<tag>`. Branch and tag refs are resolved to commit SHAs before downloading, and those SHAs are recorded in `MANIFEST.json`.

## Pull Requests

1. Keep changes focused and well-tested (table-driven tests).
2. Ensure `gofmt -l .` is empty, `go vet ./...` passes, and `go test -race ./...` passes.
3. If you modified `internal/gen/`, run `go generate ./...` and include the regenerated `*_gen.go` files.
