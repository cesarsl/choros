# Data freshness and provenance audit

Reviewed 2026-12-20 against the checked-in snapshots and upstream release
information available on that date.

## Snapshot status

The manifest contains 61 snapshot files with SHA-256 and byte size. Its four
Git-based inputs are pinned to 40-character commit SHAs. Every file now has a
source URL; aggregate CLDR files point to the relevant source directory, with
the locale-by-locale inputs defined in `internal/gen/fetch.go`.

- CLDR identifies itself as version 49, matching the latest published
  [CLDR release](https://cldr.unicode.org/index/downloads).
- libphonenumber is pinned to commit
  `48eba20d8b96f304d59d0a0f268949cb68b1103f`, dated December 17. Upstream
  tagged v9.0.46 that day, so the snapshot is current by release date, though
  the manifest does not name the release
  ([upstream release](https://github.com/google/libphonenumber/releases/tag/v9.0.46)).
- The IANA language-subtag snapshot carries `File-Date: 2026-11-30`.
- The timezone alias and zone catalog snapshots are pinned to a source commit.
  The latest official tzdb release at review time was 2026f, published October
  27 ([IANA release history](https://www.iana.org/time-zones/releases)). The
  project pins an upstream repository commit rather than naming a tzdb release.
- The ISO snapshot is pinned to an exact source commit and checksum, but the
  manifest has no human-readable ISO-codes version. The checked-in SHA cannot
  be mapped to a package version from the manifest alone.

## Refresh and verification changes

- `-fetch` resolves ISO, CLDR, libphonenumber, and tz branch or tag refs to
  commit SHAs before downloading. Those immutable SHAs are written into source
  URLs and the manifest. `-fetch-names` resolves its CLDR ref the same way.
- The upstream map now fetches `zone1970.tab` from the selected tz commit and
  records its URL.
- The manifest records source URLs for all 61 files, including the live
  libaddressinput endpoint. The live refresh retrieved 253 address
  entries at `2026-12-21T00:43:54Z`. A failed country request now stops the
  refresh before the updater replaces the address snapshot.
- Verification now rejects files in the data directory that are absent from
  the manifest.
- Names-only, address-only, and calendar refreshes preserve the recorded source
  URLs for files they did not refresh. Top-level revisions describe the last
  full refresh. For names fetched separately, use the revision in each file URL.

## Remaining limits

The libaddressinput endpoint is live and does not expose a pinned source
revision. Its content hash identifies the checked-in bytes, and the manifest
records when the endpoint was retrieved, but the source itself remains
mutable. ISO-codes and tz snapshots also lack human-readable release labels in
the manifest.

The monthly update workflow was added on the audit date and has no recorded
runs yet. It is scheduled for the first of each month, so its pull request
creation has not yet been confirmed in GitHub Actions.

Timezone conversion rules have a separate version source: the package resolves
them through Go's `time.LoadLocation`, using host zoneinfo or Go's `time/tzdata`.
The bundled IANA snapshots control the catalog of IDs and aliases, not the
transition rules used at runtime.

## Verification

- The monthly workflow's fetch command ran locally in an isolated copy.
  All four branches resolved to the recorded commits. All 61 snapshot files
  and 18 generated Go files matched the working tree byte for byte. The
  six holiday snapshots are refreshed separately.
- Rewriting and verifying the manifest preserved all source URLs, file hashes,
  sizes and the address retrieval timestamp.
- `go generate ./...`, `go vet ./...` and `go test -race ./...` passed on Go 1.27.5.
- Statement coverage reached 94.0% for public packages, 78.7% for the generator
  and 85.4% overall.
