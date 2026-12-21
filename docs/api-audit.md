# Public API audit

Reviewed `v1.20261220.6` (`2b26c02`) on Linux amd64 with Go 1.24.0 and 1.27.5.

## Follow-up

The findings below describe the **v1.20261220.6 baseline**. The follow-up changes preserve exported declarations on both toolchains.

| Check | Baseline | After adjustments |
|---|---:|---:|
| Region counts inconsistent with ancestry | 3 | 0 |
| Empty country lookups for 102 language aliases | 102 | 0 |
| Ignored alias exclusions | 102 | 0 |
| Shared-code dial strings rejected out of 638 | 444 | 0 |
| Shared-code strings parsed to a different E.164 destination | 0 | 0 |
| National-format examples failing Parse round-trip for AR/BY | 2 | 0 |

The follow-up also rejects repeated variants, malformed weights and overlong international display numbers. Invalid nearest-location queries now yield zero values in both packages. Calendar JSON and coverage behavior are unchanged and documented. A later national-prefix parsing update now covers Argentina and Belarus formatted examples. Run `sh internal/api.sh` to compare the current declarations with a release.

Run the [consumer probe](api-audit.go) from the repository root with `go run docs/api-audit.go`. It imports all 15 public packages and prints observations for the installed catalog. It uses no internal APIs. The counts below describe the bundled data and do not measure real-world traffic.

## Baseline findings

### 1. Parent regions return empty results

[ByRegion](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/choros.go#L160) promises countries belonging to a region or subregion. The [generator](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/internal/gen/emit.go#L235) indexes only the two codes on each country. The catalog's own `Region.Parent` hierarchy contains additional levels.

| Region | ByRegion count | Distinct descendants via Parent |
|---|---:|---:|
| 001 World | 0 | 250 |
| 202 Sub-Saharan Africa | 0 | 53 |
| 419 Latin America and the Caribbean | 0 | 52 |

For example, Brazil has subregion 005, whose parent is 419. A consumer can resolve 419 with `RegionByCode` and still receive nil from `ByRegion`. This also affects applications using the region parsed from `es-419`.

**Recommendation.** Walk both region chains at generation time, deduplicate each country per ancestor, reject cycles, and preserve alpha-2 order. Test the exact member sets for every region, including the user-assigned entry in World. Document the newly nonempty results in the changelog.

### 2. Language aliases can bypass exclusions

For all 102 catalog languages with associated countries and a distinct three-letter Alpha3 alias, `locale.ByLanguage` and `search.Languages` resolved the alias. In every case, [choros.ByLanguage](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/choros.go#L255) returned zero countries for it. [MatchAcceptLanguage](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/locale/accept.go#L225) missed the supported canonical language, and an exclusion expressed through the alias failed to exclude it.

| Consumer operation | Observed result |
|---|---|
| `locale.ByLanguage("por")` | Code `pt`, 10 countries |
| `names.Language("por", "en")` | Portuguese |
| `choros.ByLanguage("por")` | nil |
| `choros.ByLanguage("pt")` | 10 countries |
| Header `por` with only `pt-BR` supported | No match |
| Header `por;q=0, *` with only `pt-BR` supported | Selects `pt-BR` |

[Maximize](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/locale/accept.go#L57) resolves the alias for the likely-subtags lookup, then retains the original language in its output. The [exclusion comparison](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/locale/accept.go#L202) and positive matching passes compare those original codes.

**Recommendation.** Use a shared canonical comparison key on both sides of negotiation, preserving the selected supported tag, variants and explicit `und` behavior. Generate the small subset of alias mappings needed by the root country index to avoid a package cycle. Test both directions, negative weights, and bibliographic aliases such as `ger`. For country lookup today, resolve the language first and use `Language.Countries`.

### 3. Shared calling codes expose a round-trip gap

The [existing dialing test](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/phone/phone_test.go#L354) intentionally skips shared calling codes. I tested all 638 ordered pairs of distinct territories sharing a calling code using each destination's bundled example number.

| FormatDialing followed by Parse with origin as default | Pairs |
|---|---:|
| Original E.164 number recovered | 194 |
| Formatted successfully, then rejected | 444 |
| Parsed to a different E.164 number | 0 |

Of the rejections, 441 used +1. The other three used +7, +262 and +599. For example, `phone.FormatDialing("AI", "AG", "2684641234")` returns `12684641234` and true. Parsing that string from AI returns `ErrInvalidNumber`.

[FormatDialing](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/phone/phone.go#L287) prepends the origin's national prefix for a shared calling code. [Parse](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/phone/phone.go#L245) requires the national number to pass the origin's pattern before trying the other territories. The public docs do not guarantee full dialing round trips, so this is an interoperability gap. The probe cannot establish whether a carrier accepts the generated dialing string.

**Recommendation.** After a domestic miss, evaluate shared-code candidates using the origin's trunk rules. Require destination evidence before accepting a fallback. Test ambiguous and invalid ranges alongside positive examples, and keep the original default-country preference for genuinely overlapping numbers. Store canonical E.164 numbers separately from dial strings.

## Other behavior and documentation decisions

| Area | Observed behavior | Recommended action |
|---|---|---|
| [Phone display](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/phone/format.go#L234) | `FormatInternational("DE", "21234567890123")` succeeds with `+49 212 34567890123`. `ValidateE164` rejects it and `FormatE164` fails. | Decide whether a successful international display must fit the E.164 limit. Document the distinction or enforce the shared length check. |
| [Domestic dialing](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/internal/consistency/catalog_test.go#L221) | All 243 international examples round-trip. National display failed to reparse for AR and BY in the baseline. | Apply bundled national-prefix parse rules and keep the formatted examples in the round-trip test. This is implemented in the current follow-up. |
| [Nearest locations](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/timezone/timezone.go#L275) | For a NaN latitude, timezone lookup returns `Europe/Andorra` and `math.MaxFloat64` km. [geo.Nearest](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/geo/geo.go#L117) returns an empty country and zero km. | Define valid input and a common failure policy. Avoid returning a real zone when no distance was comparable. Consider checked variants if callers need explicit errors. |
| [Language parsing](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/locale/locale.go#L270) | `de-1996-1996` parses and passes `IsValid`. `en-US-u-ca-gregory` is rejected. [ParseAcceptLanguage](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/locale/accept.go#L153) accepts `q=0x1p0` as 1 and bare `q` at the default weight. | State the supported tag subset, reject repeated variants in both validation paths, and add tests defining strict versus permissive weight parsing. |
| [Calendar coverage](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/holidays/business.go#L69) | For BR, 2027-01-01 back to 2026-12-31 returns −1 and no error. A zero-length interval on 2027-01-01 returns `ErrNoCoverage`. The [package comment](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/holidays/business.go#L136) and method comment differ. | Use the same documentation for both entry points. Nonempty ranges check the sorted half-open interval. Equal dates check that date's year. Preserve reversal symmetry. |
| [Calendar persistence](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/holidays/holidays.go#L91) | Encoding `ForCountry("BR")` yields `{}`. Decoding succeeds into a calendar with no coverage. The handle exposes no JSON contract. | Document that callers should persist the country or subdivision code and reconstruct the handle. Adding JSON methods would change the current wire format. |
| [Timezone IDs](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/timezone/timezone.go#L25) | `UTC` and `Etc/UTC` are valid and loadable but have no geographic record. `Canonical("UTC")` fails. `Resolve("US/Eastern")` succeeds while `ID("US/Eastern").LoadLocation()` rejects the alias. | Document the accepted inputs together. Use `Convert` for flexible input, `Resolve` for geographic metadata and `ID.LoadLocation` for canonical IDs or UTC. |

## Compatibility and conventions

A source inventory compared exported function and method declarations, named types and aliases, exported fields with tags, constants and variables across five earlier releases. A declaration comparison can miss behavioral and wire format changes. The behavior checks above used the current version.

- **v1.20261220.4 through .6** have identical public declarations in the inventory. The behavior of phone parsing, language exclusions and UTC decoding changed in .5.
- **Compared with v1.20261220.1**, four declarations disappeared. The [migration notes](https://github.com/tabularium-orbis/choros/blob/v1.20261220.6/CHANGELOG.md#breaking-changes--migration-guide) cover them. They also mention typed enums, but callers need explicit migration examples. A `string` variable passed to `travel.ByPlugType` now needs `travel.PlugType(s)`. `Info.PlugTypes` changed from `[]string` to `[]PlugType`. Fields on `group.Group`, `locale.Language` and `preferences.Preferences` acquired named types. `WeightedTag.Tag` gained `omitzero`, affecting wildcard JSON.
- **Compared with v1.20261219.1 and v1.20261217.2**, the finance package disappeared. Other migration concerns include the argument order of `timezone.Convert`, return shape of `historic.ByFormerAlpha2` and the locale parameter type for localized names. These changes occurred within the same major version.

**Release practice.** Compare the public packages with the latest published tag on Go 1.24 and 1.27 in CI. Start with an advisory compatibility report, include field-type and method-set changes, and review JSON fixtures separately. Keep wrappers and mark replacements deprecated when possible. Reserve incompatible removals for an explicit major-version decision. The existing performance workflow compares the first parent and serves a different purpose.

**Keep the existing lookup families.** Single results commonly use `(T, bool)`, collections typically return nil on misses, and parsers use errors for invalid input. A failed lookup and an empty collection can share the same representation. Validate the parent ID first if the distinction matters. `address.Validate` returns nil on success. Its postal validation helpers return false without a country pattern, while full validation skips that check. Unknown countries in `preferences` use default weekends. Holiday arithmetic requires covered calendars.

**Normalization and codecs.** Prefer documenting lookup normalization versus validation of stored values. For example, `ByAlpha2("br")` succeeds while `Alpha2("br").IsValid()` is false. The root currency, language and script code types check syntax separately from catalog membership. Direct construction bypasses validation. A zero Alpha2 marshals as an empty string and then fails to decode. Use optional fields or nullable SQL values where absence is meaningful. The public sentinels are `phone.ErrInvalidNumber`, `locale.ErrInvalidTag`, `holidays.ErrNoCoverage` and `timezone.ErrUnknownZone`. Decoder errors need separate handling. For example, an unknown timezone in `UnmarshalText` does not wrap `ErrUnknownZone`.

## Inventory and checks

All 15 packages have package documentation. All exported functions, methods and types have declaration or group comments. The 14 slice/iterator pairs returned deeply equal results in the same order and allowed early termination. Both Go versions passed `go test -count=1 ./...` and ran 60 examples successfully. The Go 1.27 inventory adds 26 JSON v2 methods across 13 types. Counts below cover declared methods on Go 1.27 and count aliases once at their declaration.

| Package | Types | Functions | Methods | Examples |
|---|---:|---:|---:|---:|
| address | 6 | 11 | 0 | 3 |
| choros | 11 | 19 | 95 | 4 |
| currency | 3 | 11 | 0 | 4 |
| geo | 0 | 11 | 0 | 2 |
| group | 3 | 8 | 11 | 3 |
| historic | 2 | 5 | 11 | 1 |
| holidays | 5 | 14 | 14 | 7 |
| locale | 11 | 15 | 16 | 4 |
| names | 1 | 29 | 0 | 9 |
| phone | 3 | 13 | 3 | 5 |
| preferences | 8 | 9 | 0 | 2 |
| search | 0 | 7 | 0 | 7 |
| subdivision | 2 | 8 | 12 | 2 |
| timezone | 2 | 15 | 12 | 4 |
| travel | 3 | 6 | 0 | 3 |
| **Total** | **60** | **181** | **174** | **60** |

The inventory also includes 158 exported fields, 767 constants and four variables. Method counts exclude methods inherited through aliases. Runnable examples are most useful next for shared dialing codes, language aliases and calendar coverage boundaries.
