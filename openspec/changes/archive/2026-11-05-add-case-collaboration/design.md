# Design — add-case-collaboration

## Storage (the decided principle, restated)

Relational rows for the entity data — comments, membership, the
changelog — because all three are queried, permission-checked,
SSE-notified and paginated. A JSON-snapshot doc (the dashboards
pattern) is for documents edited wholesale; comments are
appended/edited/deleted individually, so a blob would serialize
concurrent writers and force read-modify-write per post.

Blobs only for large opaque bytes: comment attachment BYTES live in
the existing content-addressed blob store; the REFS live in
`case_comment_attachments` rows hanging off the comment row (not a
JSON column) — a real table is what lets the storage ledger's
reconcile count comment refs with portable set SQL.

## The changelog is a view, not a store

The per-case change log is the existing append-only `audit_log`
presented per entity. Case-plane mutations write audit rows with
target `case:<id>`; defect/requirement link mutations already carry
the case id inside their bounded JSON snapshots, so the changelog
read is a UNION: exact-match on target, plus a `LIKE '%"caseId"%'`
probe over the four link actions (case ids are 32-hex tokens — a
quoted match cannot false-positive). Nothing is duplicated, nothing
can be edited away, and the admin audit surface stays
`audit:read`-gated — the case-plane view rides `comments:read`
(read:*).

## Decisions where the spec was silent

- **Attachment intake**: inline base64 in the comment create body
  (≤ 5 attachments, ≤ 4 MiB each pre-encoding, 36 MiB body cap).
  Bytes go through `PutIfAbsent` before the row transaction; a failed
  tx leaves an unreferenced blob the GC orphan sweep reaps — the tus
  plane's failure model.
- **Ledger integrity**: create bumps `blobs.refcount` per new ref row
  (the tus/ingest discipline); soft-delete drops the refs and
  decrements in the same tx — a deleted comment pins no storage.
  `internal/ops` (quota reconcile, GC mark/recheck/orphan) counts
  `case_comment_attachments` as live refs on every path, so the
  reconcile can never strand a comment by reaping its blobs. A blob
  that dies anyway renders `missing: true` in listings and an honest
  404 on the byte stream (never fabricated bytes).
- **Edit scope**: PATCH changes the body only; attachments are set at
  create (immutable after). Author-only, enforced in the store (the
  honest 403 names the author); deleted comments refuse edits (409).
- **Moderation**: non-author deletes require the maintainer marker —
  `project-settings:write` held in the project (or admin kinds). The
  middleware stays scope-only; the role nuance is the handler's.
- **Owner transfer**: a second owner 409s (`case-owner-exists`) —
  demote first, then own. No silent transfer; the empty state stays
  empty.
- **Membership writes** ride `comments:write` (the collaboration
  bundle): editor+ manages members; `assign me` (one-click
  self-assign) waits for the UI wave.
- **Comments ordering**: chronological oldest-first (the thread
  shape), `?order=desc` flips; the changelog is newest-first.
- **Virtual projects**: collaboration rows live in the case's real
  project — a virtual id in the path matches no case and 404s, per
  the "every write stays in real projects" law.
- **Visibility (D5)**: all nine surfaces resolve the caller's
  standing boundary through the same `visible_cases` CTE the
  requirements link surfaces use — an invisible case is the SAME 404
  as a missing one, on reads and writes (the write path is not an
  existence oracle). SSE frames are run-less and pass the stream gate
  unchanged.

## Events (SSE, project topics)

`case.comment.created|edited|deleted`, `case.member.added|updated|
removed` — outbox rows written in the mutation transaction (the
requirement.* discipline); defined in `internal/model/collab.go`,
zero-touch on the shared events registry. The notification router
(add-notifications) subscribes later; the RSQL surface (owner==x,
comment filters) is explicitly LATER per the spec.

## Scopes

`comments:read` (non-admin resource — `read:*` covers it for
viewers) and `comments:write` (added to the editor bundle, so
maintainer/admin inherit). Editor+ roles comment; viewers are
read-only — pinned by `TestCaseCollabScopesIT` and the
`TestRoleBundleShapes` assertions.
