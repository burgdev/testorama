# Tasks — add-case-collaboration

## 1. Storage + API — LANDED (this lane)

- [x] 1.1 Migration 00024: `case_comments` (soft-delete, captured
      author names), `case_comment_attachments` (refs off the comment
      row), `case_members` (owner/reviewer/watcher, partial unique
      owner, captured display names) — portable SQL, goose Up/Down
- [x] 1.2 Model vocabulary (`internal/model/collab.go`, new file):
      case.* event types, member-role vocabulary, body/attachment
      caps, audit action names — model.go untouched
- [x] 1.3 Query store (`internal/query/collab.go`): comment
      CRUD (author-only edit, author-or-moderator soft delete with
      ref/ledger drop), attachment refs with the honest missing flag,
      membership put/remove (owner-exactly-one 409), the changelog
      read over audit_log (target UNION link-action payloads,
      newest-first, paginated), the boundary-gated case check
      (visible_cases CTE — same 404 as missing)
- [x] 1.4 Case-plane seam: CaseItem gains ownerId/ownerName,
      enriched per page in ListCases (one IN-list probe — no per-row
      subqueries); CSV export unchanged
- [x] 1.5 Routes (`internal/server/routes_comments.go`, new file):
      9 mounts — comments list/create/edit/delete, attachment bytes
      (hash-validated serve), members list/put/remove, changelog;
      audit rows target case:<id> on every mutation
- [x] 1.6 Scopes: comments:read|comments:write in the auth route
      table ({user}/{hash} param kinds added to ResolveRoute);
      comments:write joins the editor bundle; comments NOT an
      admin resource (read:* covers reads)
- [x] 1.7 Blob-plane integrity: create bumps / delete decrements the
      ledger transactionally; ops quota-reconcile + GC
      mark/re-check/orphan count comment refs (SQLite + Postgres
      pinned)
- [x] 1.8 OpenAPI: 9 route entries + 8 schemas; golden regenerated
      (`just openapi`; the regen also carries the quality-gates
      lane's /gates entries already mounted in the table)
- [x] 1.9 Tests: 6 ITs (lifecycle, attachments + integrity + caps,
      membership + case payload, changelog shape, scopes, visibility
      D5) + editor-bundle pins in auth
- [x] 1.10 Docs: how-to page + zensical nav entry

## 2. UI slice — LANDED (this lane, slices 2.1/2.2)

- [x] 2.1 Case detail tabs: comments thread (markdown render via the
      design system's MarkdownPreview island, attachments fetched through
      the API client so Bearer travels, live SSE append off the project
      topic), members panel, changelog view (`?tab=comments`,
      `?tab=activity`; Overview/Metrics untouched)
- [x] 2.2 Owner column/badge in the cases list (ownerName per row, quiet
      dash for the empty state); "assign me" one-click self-assign both
      in the list row (write-gated) and the members panel; the 409
      guidance surfaces verbatim

## 3. Later

- [x] 3.1 Notification router subscribes case.comment.* events
      (notify + plugin wire-contract mirrors; run-less events route like
      the defect set; membership events deliberately NOT subscribable
      yet)
- [x] 3.2 RSQL surface on the cases list: owner==x, reviewer==x,
      watcher==x, member==x (EXISTS set filters; != / =in= / =out= are
      the honest complements) + comment==term (substring over live
      comment bodies, escaped LIKE, case-insensitive); ordering by the
      set filters refuses with a clear 400
- [x] 3.3 Case-field edits write their changelog rows — DELIVERED for
      the case-field edits that exist today: hide/unhide/purge/resurrect
      audit rows (target `testcase:<id>`, field-level before/after) now
      land in the per-case changelog via the target UNION
- [ ] 3.3b BLOCKED: case-field edits from MANUAL AUTHORING (the
      proposal's original wording) — manual authoring does not exist as
      a feature yet (proposal: "manual testing comes LATER"); when that
      lane ships, its edits write `case:<id>`-targeted audit rows and
      the changelog needs zero further work
