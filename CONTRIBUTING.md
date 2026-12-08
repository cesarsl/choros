# Contributing to choros

Thank you for your interest in contributing to **choros**!

## Development Requirements

- Go **1.23+** (tested in CI on Go 1.23 and 1.27)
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

## Updating Standards Data

All `*_gen.go` files are generated from checksum-verified snapshots in `internal/gen/data/` tracked by `internal/gen/data/MANIFEST.json`.

- **Never hand-edit `*_gen.go` files.** Edit `internal/gen/` or refresh snapshots instead.
- To pull fresh upstream ISO, CLDR, and IANA snapshots and update `MANIFEST.json`:

```bash
go run ./internal/gen -fetch
```

- You can pin specific upstream refs with `-iso-codes-ref=<tag>` and `-cldr-ref=<tag>`.

## Pull Requests

1. Keep changes focused and well-tested (table-driven tests).
2. Ensure `gofmt -l .` is empty, `go vet ./...` passes, and `go test -race ./...` passes.
3. If you modified `internal/gen/`, run `go generate ./...` and include the regenerated `*_gen.go` files.
