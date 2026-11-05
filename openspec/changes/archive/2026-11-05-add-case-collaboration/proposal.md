# Case collaboration: comments, members/ownership, activity history

## Why

User ask 2026-11: manual testing comes LATER, but comments, history,
and members (who is responsible for a test case) are useful now.
Storage question decided below (the principle, not a guess).

## The storage principle (decided)

- **Relational DB rows** for entity data that is queried, filtered,
  permission-checked, SSE-notified, or paginated: comments, membership,
  activity. Small rows, indexed, transactional with the outbox; RSQL
  surface later. A JSON-snapshot doc (the dashboards pattern) is for
  documents edited WHOLESALE — comments are appended/edited/deleted
  individually, so a blob would serialize concurrent writers and force
  read-modify-write for every post.
- **File storage (blobs)** only for large opaque bytes: comment
  ATTACHMENTS (screenshots) ride the existing attachment/blob plane
  (content-addressed, GC ladder) — the comment row holds refs.
- Nothing else here touches file storage.

## What changes

### Comments

- On test CASES (result-level comments are a triage concern — defect
  occurrences already carry context; do not duplicate).
- Row: id, case_id, author (user id + captured display name + the
  anonymous case), body (markdown, capped), created/edited, edited flag,
  soft-delete (author or maintainer; visible as "deleted" in the feed —
  honest, not vanishing). Attachments: refs into the blob plane.
- API: list (paginated, chronological), create, edit (author only),
  delete (author or maintainer+). SSE `case.comment` event; audit rows.
- Notification router (add-notifications) subscribes case events later.

### Members / responsibility

- `case_members(case_id, user_id, role)` — roles: `owner` (exactly one
  per case, optional), `reviewer`, `watcher`. References the existing
  users table (spec-08 scaffolding); display name captured on write so
  auth=none deployments still render. One-click "assign me" once
  sessions exist. Audit + SSE on changes. Owner surfaces in lists,
  RSQL `owner==x` later; the empty state stays empty (no forced owner).

### Change log (user clarification: changelog, not a feed)

- NOT a new store and not a social feed: the per-case CHANGE LOG is the
  existing audit plane (actor, action, before/after, timestamp)
  presented per entity — every membership change, comment edit/delete,
  defect/requirement link change, and (later) any case-field edit from
  manual authoring writes an immutable audit row with FIELD-LEVEL
  before/after. The API renders one chronological changelog per case
  (and per comment for edits), newest-first, paginated. Audit rows are
  append-only and actor-attributed — the changelog is a VIEW over
  them, so nothing is duplicated and nothing can be edited away.

## Impact

- Zones: migration (comments + case_members), case plane hooks
  (membership on the case surface), server routes + SSE, audit reads
  (the feed query), docs; UI slice later (case detail tabs — rides the
  web lane's next milestone). Queued behind add-user-management for the
  user-referencing parts; comments can land earlier if the wave has a
  free slot (they only need the users table as it exists).
