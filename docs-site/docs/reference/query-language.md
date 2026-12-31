# Query language

List endpoints all speak the same RSQL grammar: the web UI's filter
bar, the CLI's `--filter` flag, and the HTTP API's `?filter=` query
filter grammar, and `?order=` sorts on the same field names. The server
is the parser of record: the web filter bar deliberately keeps anything
it cannot model verbatim, so a filter that works in the bar works in
the CLI and vice versa.

```console
$ testorama test runs --filter 'verdict==failed;created=ge=2026-11-01' -j
$ curl '…/api/v1/projects/acme/testruns?filter=verdict==failed;created=ge=2026-11-01'
```

## Shape of a filter

A filter is boolean combinations of `field operator value` comparisons:

```text
verdict==failed;total=gt=0              AND:  semicolon
verdict==failed,verdict==unstable       OR:   comma (AND binds tighter)
verdict==failed;(created=ge=2026-11-01,created=lt=2026-12-01)   parentheses group
name=='login screen',status==broken     quoted values keep spaces and specials
```

- **AND** is `;` and binds tighter than **OR** `,`; parentheses group.
- Values containing spaces, semicolons, commas, parentheses or operator
  characters must be quoted with single or double quotes; `\` escapes
  the next character (`'it\'s'`).
- Field names are letters, digits (not first), `_`, `.` (dotted
  property keys are the norm).
- Value lists `(a,b,c)` are valid **only** with `=in=` and `=out=`
  (≤ 1000 values; larger lists get `413 in-list-too-large`, with a
  pointer to split into `=out=` chunks or use facets).
- Empty filter = no restriction. Malformed filters are `400 bad-filter`
  with the offending token and position.

## Operators

| Operator | Meaning | Notes |
| --- | --- | --- |
| `==`, `!=` | equal / not-equal | on every kind; semantics per kind below |
| `=gt=`, `=ge=`, `=lt=`, `=le=` | greater / greater-equal / lower / lower-equal | not on booleans, membership, full-text, milestone identity |
| `=in=`, `=out=` | value in / not-in a `(…)` list | the only list operators; not on dates and booleans |
| `=isnull=` | NULL-ness of a column or key | `=isnull=true` / `=isnull=false`; see [properties](#properties-any-other-key) and milestones |
| `~=` | full-text contains | the failure-text fields `message` and `trace` only |

## Fields

Every field has a kind that decides which literals are accepted and how
comparison works. Anything that is not a built-in field is a
[property key](#properties-any-other-key).

### Test run fields

| Field | Kind | Notes |
| --- | --- | --- |
| `group` | text | the project id |
| `external_ref` | text | the CI ref (`ci#42`); nullable |
| `build_name` | property | the `build.name` run property |
| `build_order` | numeric property | the `build.order` property; numeric on every operator |
| `lifecycle` | vocab | `live`, `finished`, `closed` |
| `verdict` | vocab | `passed`, `failed`, `unstable`, `no-results` (the presented, defect-aware verdict; `order=verdict` sorts by severity, not alphabet |
| `start` | date | first result start |
| `finished` | date | finish time; nullable |
| `created` | date | testrun creation time |
| `passed`, `failed`, `broken`, `skipped`, `unknown`, `total` | number | the finish counters |
| `flaky` | number | flaky case count |
| `known_fails`, `new_fails` | number | fails linked to open defects at finish / without a link (snapshot) |
| `success_ratio` | number | passed ÷ total; null while total is 0 |
| `id` | text | the testrun id |
| `milestone` | milestone | name, alias, or the tokens `@current` / `@previous` |
| `milestone.status` | vocab | the assigned milestone's `open`, `released`, `archived` |
| `milestone.isnull` | boolean | `true` = no milestone assigned |

### Result fields

| Field | Kind | Notes |
| --- | --- | --- |
| `status` | vocab | `passed`, `failed`, `broken`, `skipped`, `unknown` |
| `name`, `full_name`, `filename`, `stable_key`, `case_id`, `id` | text | |
| `duration` | number | milliseconds |
| `start`, `stop`, `created` | date | |
| `seq` | number | ingest sequence (the default result order) |
| `latest` | boolean | the case's newest result |
| `flaky`, `flaky_hint` | boolean | |
| `retry` | boolean | true when this result reran an earlier one |
| `message` | full-text | failure message contains (`~=` only) |
| `trace` | full-text | stack trace contains (`~=` only) |
| `testrun.<field>` | any | cross-reference into the testrun registry: `testrun.verdict==failed` |

### Test case fields

| Field | Kind | Notes |
| --- | --- | --- |
| `name`, `full_name`, `stable_key`, `id` | text | |
| `key_kind` | vocab | `testcase-id`, `history-id`, `full-name-hash` |
| `first_seen`, `last_seen` | date | |
| `current_status` | vocab | the case's latest verdict |
| `runs` | number | |
| `flaky`, `muted` | boolean | |
| `owner`, `reviewer`, `watcher`, `member` | membership | user id in that role (`member` = any role) |
| `comment` | substring | comment body contains (case-insensitive) |
| `milestone` | milestone | any run carrying the case is assigned to it |

## Field kinds and their literal rules

**Text** compares exactly and case-sensitively (`==`), with lexical
ordering for `=gt=`/`=ge=`/`=lt=`/`=le=` and plain lists for
`=in=`/`=out=`.

**Closed vocabularies** (`status`, `lifecycle`, `verdict`, `key_kind`,
`current_status`, `milestone.status`) validate the literal against the
set; a bad value is `400 bad-filter` naming the valid choices.

**Numbers** accept one grammar only: a strict finite decimal
optional sign, digits with optional fraction, optional decimal
exponent (`42`, `-1.5`, `+0.25`, `6.02e23`). `inf`, `nan` and
hex-float spellings are rejected with `400`, not silently coerced. The
same grammar governs property values at write time, so what you
filtered is what was stored.

**Booleans** take `true`/`false` (also `1`/`0`), support `==` and `!=`
only, and never take value lists.

**Dates** take three literal shapes and expand day-granular ones to
bounds:

| Literal | Meaning |
| --- | --- |
| `2026-11-01` | the whole UTC day: `==` matches all of it, `=ge=` starts at day start, `=le=` ends at day end |
| `2026-11-01T09:30:00Z` | one exact instant (RFC 3339) |
| `1794757896330` | exact unix milliseconds |

Dates refuse `=in=`/`=out=`; use a range.

**The `verdict` vocabulary is presented, not stored**: `failed` with
every fail linked to an open defect presents `unstable`; a finished run
with zero results presents `no-results`, never `passed`.

## Properties (any other key)

Any field name that is not built-in addresses a **testrun property**
key verbatim (`git.branch==main`, `ci.exit_code==0`, dotted keys
included. A run **missing the key never matches**, whatever the
operator (inner-join semantics): `!=` means "carries the key with a
different value", not "does not have it". To ask about the key itself,
use `=isnull=`: `ci.exit_code=isnull=true` selects runs **without**
the key, `=isnull=false` runs carrying it. Keys starting with `_` are
internal and rejected as unknown fields.

The comparison rules depend on the key's type confirmation:

- **Unconfirmed key** (the default): `==`, `!=`, `=in=`, `=out=`
  compare the stored text **exactly**: `build==42` does not match a
  stored `42.0`. Ordering operators (`=gt=` … `=le=`) with a numeric
  literal compare numerically against the value's numeric projection;
  a stored value that is not a strict decimal has no projection and
  never matches. The consequence: `x=ge=5;x=le=5` matches a stored
  `5.0`, but `x==5` does not; equality needs either the exact text or
  a confirmed type. A `YYYY-MM-DD` literal keeps lexical ISO-date
  semantics on the stored text.
- **Confirmed key** (the project's property registry; the settings
  property-type page, `PUT /api/v1/projects/{project}/property-keys/
  {key}/type`): the confirmed type drives every operator. `int` and
  `float` compare numerically (`==5` matches `5.0` and `05`);
  `commit` is equality-only (commits never order); `semver` base keys
  match exactly and order through their derived groups
  (`version.major=gt=1`); `date` and `enum` compare as text (derive a
  normalized group for ranges).
- **Registry-built numeric fields** (`build_order`) are confirmed by
  construction: every operator is numeric.

`~=` on a property is refused with `400` and guidance: properties are
exact values, not free text; the full-text operators are `message~=`
and `trace~=`.

## Milestones

`milestone==v1.2` matches the assigned milestone's **name or alias**;
`@current` and `@previous` resolve to the project's newest open
milestone and the one before it (no referent → `==` matches nothing,
`!=` everything). `!=` and `=out=` are true complements: an
unassigned run matches "not v1.2". `milestone.isnull==true` selects
unassigned runs. Ordering operators refuse (names have no order);
order by `created` or `finished`.

## Full-text search

`message~='timeout while checkout'` and `trace~=ValueError` search the
failure-text dictionaries of a run's results (`~=` only, one search
term, no lists; other operators are refused with guidance). The term
splits on whitespace and every token must match; an empty term matches
nothing, by design.

**The match semantics depend on the deployment backend** (a known,
deliberate divergence: the engines have no common substring
primitive):

| | SQLite (default) | Postgres |
|---|---|---|
| a token matches… | as a **word prefix** (FTS5 `"term"*`) | the whole term as a **case-insensitive substring** (ILIKE) |
| `message~=tion` (mid-token, inside `assertion`) | **no match** (FTS matches tokens, not bytes | **matches** |
| `message~='conn timeout'` (two tokens) | both tokens prefix-match → matches `Connection timeout` | the literal phrase must appear → **no match** there |
| case folding | yes (unicode61 tokenizer) | yes (ILIKE) |

The **portable subset is whole words**: `message~=expected` and
single whole-word terms answer identically on both backends. A term
with a mid-token fragment or a multi-token phrase is where the two
backends part ways; a saved filter carried between SQLite and
Postgres deployments changes meaning in that subset. If you write
filters meant to survive a backend move, prefer whole words.

## Case collaboration fields

`owner`, `reviewer`, `watcher` and `member` test set membership by
user id: `==`/`=in=` select cases carrying that member,
`!=`/`=out=` the complement (an owner-less case matches "not
owned by x"). `comment==typo` is a case-insensitive contains over
live comment bodies (`==`/`!=` only); LIKE wildcards in the term are
literal.

## Ordering

`?order=field:asc|desc` (repeatable, multi-sort; the id tiebreaker is
always appended) sorts on the same registry. `order=verdict` sorts by
severity (passed < no-results < unstable < failed), not the alphabet.
Ordering by properties, membership sets, substrings or full-text
fields is refused with `400 bad-order`; order by a built-in field.

A test case's history (`/testcases/{id}/results`) defaults to
`created:desc`, the test run's creation time. Unless the order names
`seq`, the attempt's `start` and `seq` follow the named keys in the last
key's direction, so by default a run's attempts read newest first.

## Filtered report datasets (`?dims=`)

The report viewer's data files accept dimension filters over the
label / environment / parameter vocabulary shared with the filter
builder and the metrics series API (relocated from the retired
generated `reference/api` pages, fix-api-ref):

```sh
curl "http://localhost:8080/testruns/<runId>/report/awesome/widgets/statistic.json?dims=platform=android"
curl "http://localhost:8080/testruns/<runId>/report/awesome/widgets/default/tree.json?dims=label:severity=blocker&dims=param:env=staging"
```

| Entry | Matches |
| --- | --- |
| `key=value` | a label or a parameter named `key` (Allure's `platform` / `serial` style) |
| `label:key=value` | a label, pinned |
| `param:key=value` | a test parameter, pinned |
| `env:key=value` | a run-level environment property (the testrun's environment) |

Entries repeat (`?dims=a=1&dims=b=2`) or comma-separate (`?dims=a=1,b=2`);
values containing commas use the repeatable form. Filtered responses
carry their own ETag (a 304 is always the same bytes for the same
filter set). Requests without `dims=` are byte-identical to the
unfiltered dataset: filters are a derived view, never a rewrite.
