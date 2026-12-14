# Design: add-message-search

## Why a hash-keyed dictionary (the storage-v2 lesson, applied to text)

The specimen's owner shape: 802 failed results carry only 145 distinct
messages. Storing per-result text duplicates the same strings
(verbatim raw columns today) while FTS over `test_results.message`
directly would index the duplicates too. A content-addressed
dictionary — `messages(hash, text)`, hash = sha256 hex of the text —
dedupes globally: the dictionary holds each distinct text ONCE, the
FTS5 index covers the dictionary ONLY, and results carry the hash as
`message_id`. KBs at real scale (145 texts × ~50 bytes ≈ 7 KiB of
dictionary + a small index), not MBs.

Hash-keying buys one more thing the label dictionary needed a SELECT
for: the id IS deterministically computable from the content, so the
write path is a single `INSERT … ON CONFLICT (hash) DO NOTHING` with
NO read-back — idempotent by construction (retries, re-uploads, the
backfill re-walking a chunk all converge).

Scoping decision (proposal-verbatim shape): the dictionaries are
GLOBAL, not org/project-scoped. Unlike label VALUES (project-scoped
namespaces), a failure text's identity is its bytes: sharing a row
across orgs reveals only hash-equality of a text the querier already
possesses (no enumeration surface — every read joins through the
caller's own results, and the suggestion surfaces scope by run).
`label_values` stays the precedent for NAMESPACED identity; `messages`
is the precedent for CONTENT identity (the blob plane's sha256 refs
are the same law, at org-scoped blob addressing).

## FTS shape (SQLite) and the Postgres lane

- `messages_fts`/`traces_fts`: FTS5 external-content tables
  (`content='messages'`, `content_rowid='rowid'`, unicode61) with the
  standard AFTER INSERT/UPDATE/DELETE triggers. The dictionary is the
  single write path, so the index cannot drift; external content keeps
  the index ~1-2× the dictionary text with no second copy of it.
- Postgres has no FTS5: the twin migration ships the dictionaries +
  columns + indexes only, and the compiler emits a dialect-portable
  predicate — SQLite: FTS MATCH (word-prefix, `"term"*` per token,
  AND-ed); Postgres: dictionary JOIN + `ILIKE '%term%'` (literal
  substring). Same field, same operator, same error surface; the
  semantics differ exactly where the engines do (documented in the
  field label). The dictionary dedupe — the storage win — is identical
  on both engines.

## The `~=` operator (contains) — why not ==

`message==<text>` would read as exact-match; the owner's ask is
"search on message" = contains. `~=` is the RSQL family's contains
spelling (FIQL-adjacent grammars use `=~`/`~=` for like/contains); it
also cannot be confused with a structured equality field. Single
value only (a full-text term is one search phrase; `=in=` lists stay
structural), whitespace tokens AND as word-prefixes — the same shape
the suggestion chips insert.

Resolution path (proposal verbatim): FTS match → ids → join results.
SQLite compiles to `r.message_id IN (SELECT m.hash FROM messages m
JOIN messages_fts f ON f.rowid = m.rowid WHERE messages_fts MATCH ?)`
— the partial index `ix_results_message_id` carries the id → results
direction. The same predicate composes into resultsWhere, so the
list/count/CSV, the report tree and case history all gain the
dimension with zero per-surface wiring.

## Migration + backfill (the storage-v2 pattern, verbatim)

SQL cannot sha256 portably, so the dictionary backfill is the Go
content pass at Migrate (add-storage-v2's shape): keyset chunks of
200 rows over (created_at, rid), one bounded transaction per chunk
(the -wal never holds the whole pass), the storage_meta cursor
(`message_search_backfill`) advancing INSIDE each chunk's transaction,
'done' at the end. Interrupted → resumes at next boot; already-done →
one marker read. Rows born after the writer change carry ids at
insert and pass through untouched. The SQLite FTS triggers fire on
the dictionary inserts, so the index builds during the pass — no
rebuild command, no drift window.

Dual-write during migration (raw `message`/`trace` columns stay); the
raw columns retire in a follow-up change once every reader migrates —
same retirement discipline as `attachments_json`.

## The web surface

- The report search box's token grammar gains `message:` — bare terms
  (`message:timeout`) and quoted phrases
  (`message:"connection timeout"`); chips render IN the bar (the
  tag-chip pattern is the standing law).
- Message tokens ride the WIRE (the flat fetch + the tree filter
  compose `message~='…'`): the flat page caps at 500 rows while a run
  can carry 802 results — only the server side sees them all. The
  client-side row filter applies them too (idempotent over the
  filtered set, honest mid-refetch).
- The suggestion list (the tags menu) gains the message dimension from
  the failure-groups census the report already loads — top messages by
  count, click-to-add as a quoted chip. No new endpoint, no
  openapi/route churn.
- Tracebacks: `trace~=` ships server-side (results + history grammar)
  but the DEFECT DETAIL is its UI home per the owner's design (too
  long for suggestion lists) — and `web/src/components/defects/**` is
  read-only for this lane. The wiring is a flagged zone conflict, not
  a silent edit; the server dimension is ready for the defects lane.

## Evidence bar (owner shape)

802 failed results over 145 distinct messages seeded through the real
shape: `message~=<term>` must return EXACTLY the matching result set
(expected set computed independently of the FTS path) in <100ms
(best-of-5), with the dictionary + FTS index measured via dbstat in
KBs against the raw duplication it replaces. The env-gated specimen
instrument (the storage-v2 evidence pattern) re-runs the same
measurements over a snapshot of the owner's real DB.
