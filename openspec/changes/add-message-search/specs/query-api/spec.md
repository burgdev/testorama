# query-api spec delta: the message/trace full-text filter dimension (add-message-search)

## ADDED Requirements

### Requirement: Full-text contains over failure texts

The results RSQL grammar SHALL accept `message~=<text>` and
`trace~=<text>` (contains) over result failure texts, resolving
full-text matches to dictionary hashes and joining to results through
`message_id`/`trace_id`. The operator takes a single search term;
value lists and ordering on these fields SHALL be rejected with
guidance. The dimension is ADDITIVE: structured fields and every
existing operator keep their semantics unchanged, and the predicate
composes with `;`/`,` like any other. On SQLite the term's
whitespace tokens SHALL match as case-insensitive word-prefixes
(AND-ed); on Postgres the term SHALL match as a case-insensitive
substring over the same dictionary. The predicate SHALL flow through
every results-grammar consumer (list/count/CSV, report tree, case
history) without per-surface wiring.

#### Scenario: exact matches at the owner shape

- **WHEN** a run carries 802 failed results over 145 distinct messages
  and the filter is `message~=<a distinctive term>`
- **THEN** the listing returns exactly the results whose message
  matches, in under 100 ms, with the total reflecting the match count

#### Scenario: honest empty

- **WHEN** the term matches no dictionary text
- **THEN** the listing is empty — never an error, never a fallback scan

#### Scenario: unsupported operators refuse loudly

- **WHEN** the filter is `message==x`, `message=gt=x` or
  `message=in=(a,b)`
- **THEN** the API returns 400 with the field's supported operator
  (`~=`) in the message

### Requirement: The report search box carries the message dimension

The report search box's token grammar SHALL accept `message:` tokens —
a bare term (`message:timeout`) or a quoted phrase
(`message:"connection timeout"`) — rendered as chips in the bar (the
tag-chip pattern), ANDed when several are active. Message tokens SHALL
ride the server filter (the flat fetch and the tree filter compose the
`message~=` RSQL), because the client page cap (500) is below a real
run's result count (802 at the owner shape) — only the server sees the
full set. The client-side row filter SHALL apply the tokens as well
(idempotent over the wire-filtered set).

#### Scenario: beyond the client page cap

- **WHEN** a message search matches results that sit beyond the flat
  page's 500-row load
- **THEN** the visible list still shows them (the wire filter resolved
  the full set server-side)

#### Scenario: suggestion chips

- **WHEN** the tag/message menu is open
- **THEN** it offers the run's top failure messages with counts (the
  failure census), click-to-add as a quoted `message:` chip
