# typed-dimensions Specification

## Purpose
TBD - created by archiving change add-analytics-foundations. Update Purpose after archive.
## Requirements

### Requirement: One type system for property keys and label kinds

One typed registry SHALL cover BOTH run property keys and label kinds:
the `property_keys` registry (beside `label_kinds`, which gains the same
type column) types them with the enum
text|int|float|semver|date|enum|commit. Types SHALL auto-infer on first
seen (int: `-?\d+` within int64; float: any other parseable decimal incl.
scientific, with nan/inf/hex-float refused; semver: the semver grammar
with prerelease/build; date: ISO 8601 / RFC 3339 / yyyy-MM-dd / epoch
seconds (10-digit) / epoch millis (13-digit), stored as ms; commit:
all-hex length 6-64 with ULID-shaped bodies staying text and short hashes
counting as commits; enum: <=20 distinct values in the first N runs as a
suggestion only; text fallback) and SHALL be overridable in settings — a
confirmed type is never re-inferred.

#### Scenario: Short hash is a commit, ULID is not
- **WHEN** values `abc1234` (7-hex) and `01ARZ3NDEKTSV4RRFFQ69G5FAV`
  (ULID body) are first seen
- **THEN** the key infers commit and text respectively — equality/filter
  only on commits, never numeric sort

#### Scenario: Confirmed types stick
- **WHEN** a user confirms a key as date and later values arrive that
  would infer int
- **THEN** the confirmed date type wins; no re-inference ever runs on a
  confirmed key


### Requirement: Named-group regex derivation with the semver preset
A typed key SHALL accept an optional regex with named groups; each group
registers as a queryable derived field (parent key, group name, group
type) materialized as projection rows on parse, and the semver preset
SHALL provide major/minor/patch int groups out of the box (so
`version.major > 1` works on `1.2.3-rc.4` unconfigured).

#### Scenario: The user's major.minor falls out free
- **WHEN** key `version` carries `1.2.3-rc.4` and the semver preset
- **THEN** `version.major == 1` and `version.minor == 2` resolve as int
  comparisons in RSQL without any user-written regex


### Requirement: Typed RSQL comparisons
RSQL SHALL honor the confirmed registry type for comparisons (`>`
`<` `==` on typed keys and derived fields: semver-aware version
comparison, date comparison on stored ms, git.commit equality) instead of
lexical text ordering.

#### Scenario: Version comparison is semver, not lexical
- **WHEN** a filter reads `version>1.9.0` and a run carries
  `version=1.10.0`
- **THEN** the run matches (1.10 > 1.9 numerically), where lexical text
  ordering would have excluded it
