# Data freshness and provenance audit

Reviewed 2026-12-21 against the checked-in snapshots and upstream release
information available on that date.

See the [data license and attribution inventory](data-licenses.md) for the
terms that apply to bundled inputs and generated data tables.

## Snapshot status

The manifest contains 61 snapshot files with SHA-256 and byte size. Its four
Git-based inputs are pinned to 40-character commit SHAs. Every file now has a
source URL; aggregate CLDR files point to the relevant source directory, with
the locale-by-locale inputs defined in `internal/gen/fetch.go`. The manifest's
`source_releases` entries provide readable upstream release anchors; the commit
SHAs remain the exact snapshot identity.

- Note, 2026-12-23: the manifest gained `wikidata_group_names.json` (CC0-1.0
  Wikidata labels). `-fetch` does not refresh this file, and the counts in this
  audit do not include it.

- CLDR identifies itself as version 49.0.0, matching the latest published
  [CLDR release](https://cldr.unicode.org/index/downloads).
- libphonenumber is pinned to commit
  `48eba20d8b96f304d59d0a0f268949cb68b1103f`, dated December 17. Upstream
  tagged v9.0.46 that day, so the snapshot is current by release date
  ([upstream release](https://github.com/google/libphonenumber/releases/tag/v9.0.46)).
- The IANA language-subtag snapshot carries `File-Date: 2026-11-30`.
- The timezone alias and zone catalog snapshots use the 2026f release as their
  release anchor ([IANA release history](https://www.iana.org/time-zones/releases)).
  The pinned [commit `8ddc342`](https://github.com/eggert/tz/commit/8ddc342da873577625dd56cc5769dc168fc03907)
  also contains changes listed under tzdb's “Unreleased” section, so the SHA
  is needed to identify the exact snapshot.
- The ISO snapshot uses iso-codes 4.20.1 as its release anchor
  ([upstream tags](https://salsa.debian.org/iso-codes-team/iso-codes/-/tags)).
  Its pinned [commit `0fa2d0b`](https://salsa.debian.org/iso-codes-team/iso-codes/-/commit/0fa2d0bfa4a5e7e35c10dc26a892f359f42f22a4)
  is a later Weblate update, so the SHA remains the exact snapshot identity
  here as well.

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
- The manifest records readable release anchors for top-level refs. Exact
  commit refs remain authoritative. A full refresh that changes a ref clears
  that source's old release anchor for maintainers to update.

## Remaining limits

The libaddressinput endpoint is live and does not expose a pinned source
revision. Its content hash identifies the checked-in bytes, and the manifest
records when the endpoint was retrieved, but the source itself remains
mutable. ISO-codes and tzdb release anchors identify the nearest published
release; their pinned commits include later changes and remain authoritative.

## Workflow verification

The [monthly workflow](../.github/workflows/update-data.yml) runs on the
first of each month at 06:00 UTC and supports manual dispatch. Its
[first manual run](https://github.com/tabularium-orbis/choros/actions/runs/50703362442)
opened [PR #15](https://github.com/tabularium-orbis/choros/pull/15) with only a new
address retrieval timestamp. After [PR #16](https://github.com/tabularium-orbis/choros/pull/16),
the [next run](https://github.com/tabularium-orbis/choros/actions/runs/50706110577)
closed that PR without merging it. The workflow ignores timestamp-only
changes, so the checked-in timestamp can predate the most recent fetch.

Both the standards and [holiday](../.github/workflows/update-holidays.yml)
workflows request signed bot commits and dispatch CI on created or updated
review branches. A [manual branch dispatch](https://github.com/tabularium-orbis/choros/actions/runs/50706417322)
passed both Go jobs. The second standards run had no data changes, so it
did not exercise bot signing or automatic CI dispatch.

## Timezone rules

The bundled IANA snapshots supply zone IDs and aliases. For conversions,
Go's `time.LoadLocation` reads transition rules from the available zoneinfo
or embedded `time/tzdata`. Updating the snapshots alone leaves those rules
unchanged.

## Verification

- The monthly workflow's fetch command ran locally in an isolated copy.
  All four branches resolved to the recorded commits. All 61 snapshot files
  and 18 generated Go files matched the working tree byte for byte. The
  six holiday snapshots are refreshed separately.
- Rewriting and verifying the manifest preserved all source URLs, file hashes,
  sizes and the address retrieval timestamp.
- The [2026-12-21 CI run](https://github.com/tabularium-orbis/choros/actions/runs/50801824264)
  for `main` at `27e6d39` passed on Go 1.24 and Go 1.27. Both jobs passed vet
  and race tests. Go 1.27 also passed formatting, manifest and generated-code
  verification, `go fix`, and the consumer performance comparison.
- That run measured statement coverage at 95.0% for public packages, 89.8% for
  the generator and 92.1% for the repository, above the 93% and 85% CI gates.
