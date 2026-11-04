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

## 2. UI slice — QUEUED (rides the web wave)

- [ ] 2.1 Case detail tabs: comments thread (markdown render,
      attachments, live SSE append), members panel, changelog view
- [ ] 2.2 Owner column/badge in the cases list; "assign me"
      one-click self-assign (sessions exist)

## 3. Later

- [ ] 3.1 Notification router subscribes case.comment.* events
- [ ] 3.2 RSQL surface: owner==x, comment body filters, member
      facets (spec says later — left out)
- [ ] 3.3 Case-field edits from manual authoring write their
      changelog rows
