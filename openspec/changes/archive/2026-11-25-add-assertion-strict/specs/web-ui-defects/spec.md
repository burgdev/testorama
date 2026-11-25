# web-ui-defects Specification

## ADDED Requirements

### Requirement: The assertion-strict fingerprint window (the fifth)

The system SHALL provide `assertion_strict` as a fifth builtin
fingerprint type: a sync-placement Go detector whose key contains
top's FULL input (the status render, the M normalized message
lines, the N top-window frames — the same renders and passes the
`top` type hashes) PLUS the extras (the M literals-kept message
lines, and the first surviving RAW trace frame with its line
number), framed so every assertion_strict group is a subset of
exactly one top group by construction.

#### Scenario: Literal values and line numbers join identity

- **WHEN** two failures share status, normalized message, and trace
  window but differ in an assertion literal ("expected 5" vs
  "expected 6"), a quote style, or the failing line's number
- **THEN** they hash EQUAL under `top` and DIFFERENT under
  `assertion_strict` (masked noise — paths, retry counts,
  timestamps, vendor frames — never separates them under either)

#### Scenario: The subset property holds by construction

- **WHEN** any two failures hash equal under `assertion_strict`
- **THEN** their decoded leading sections (status, M normalized
  lines, N top frames) are identical, hence their `top` hashes are
  identical — the strict group never spans two top groups (checked
  on the corpus, not assumed)

#### Scenario: Trace-less failures carry no strict fact

- **WHEN** a failing result has no surviving trace frame
- **THEN** no `assertion_strict` fact row is written for it (never
  a hash of the extras alone) and its matching runs under the other
  tiers unchanged

#### Scenario: The encoding is unambiguous

- **WHEN** two key tuples differ in any section content or
  sectionization (quotes, embedded newlines and carriage returns,
  delimiter-lookalike bytes, multi-byte or invalid UTF-8, empty
  sections beside non-empty ones, ["ab","c"] vs ["a","bc"])
- **THEN** their encodings differ (fixed-width section count and
  per-section byte lengths; decode(encode(t)) == t)

#### Scenario: The existing four windows are byte-identical

- **WHEN** the frozen normalizer corpus (testdata/fingerprints.json)
  runs before and after the fifth window lands
- **THEN** the four windows' stored hashes and groupings are
  unchanged and the fixture file is untouched

### Requirement: Assertion-strict is opt-in and never a fallback

The system SHALL gate assertion_strict's fact computation on the
project's active set (enabled[]), SHALL keep it selectable as a
primary, and SHALL refuse it as a declared fallback (its fact
family has holes — trace-less failures mint no fact).

#### Scenario: Opt-in via the active set

- **WHEN** no plane lists assertion_strict in enabled[]
- **THEN** its facts never compute and never store (the detector is
  skipped entirely — stock projects pay nothing), and the default
  active set stays [top, bottom]

#### Scenario: Enabling seeds history

- **WHEN** a project adds assertion_strict to enabled[] (or spells
  it primary with the coherence law pulling it active)
- **THEN** its facts seed at ingest, heal on the consumer, and the
  bounded seed job backfills the 30d/10k window under the
  triage.detection.seed marker discipline

#### Scenario: The fallback refusal

- **WHEN** a policy layer spells fallback: "assertion_strict"
- **THEN** the write is refused with the honest 400 naming the four
  concrete windows (on both the triage parse and the settings KV
  write surface)

#### Scenario: The selector never silently degrades

- **WHEN** a resolved primary is assertion_strict
- **THEN** matching probes exactly the assertion_strict key (an
  explicit branch, never the scope×anchor fall-through that would
  answer top's hash under the strict name — the differs-from-top
  gate)

### Requirement: Strictness is a refinement relation, not a rank

The detector registry's type metadata SHALL carry refinement edges
(assertion_strict refines top; case_top refines top; case_bottom
refines bottom) and the over-merge guidance SHALL branch on those
edges — assertion_strict and case_top are incomparable.

#### Scenario: Incomparability is observable

- **WHEN** a fixture pair shares the case stable key and signature
  but differs in assertion literals, and a mirror pair shares the
  literals but differs in case
- **THEN** each of assertion_strict and case_top separates what the
  other merges, and neither is presented as "stricter" than the
  other in any warning surface (the edges, never a linear rank)

#### Scenario: The line-number warning ships with the type

- **WHEN** a surface lists or enables assertion_strict (validation
  help, OpenAPI, and the future policy picker rendering the
  registry metadata)
- **THEN** it carries the pinned warning: line numbers and literal
  values split groups — identical messages at different lines or
  with different values are different defects under this window
