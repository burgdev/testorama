# Case collaboration: comments, members, and the change log

Test cases carry a collaboration layer: **comments** (markdown, with
screenshot attachments), **members** (who owns or reviews a case), and a
per-case **change log** — an immutable, actor-attributed history rendered
from the audit plane. All three live on the case path:

```
/api/v1/projects/{project}/testcases/{case}/comments      list | create
/api/v1/projects/{project}/testcases/{case}/comments/{id} edit | delete
/api/v1/projects/{project}/testcases/{case}/comments/{id}/attachments/{hash}   bytes
/api/v1/projects/{project}/testcases/{case}/members       list
/api/v1/projects/{project}/testcases/{case}/members/{user}   put | delete
/api/v1/projects/{project}/testcases/{case}/changelog     read
```

Who can do what: **viewer** roles (and `read:*` keys) read everything;
**editor** and above comment and manage membership (`comments:write` is
part of the editor bundle). Comment edits are **author-only**; deletes
are author-or-**maintainer+**. Under a standing visibility filter, all
collaboration surfaces follow the case boundary — a case outside your
boundary answers exactly like a missing one.

## Comment on a case

```sh
curl -X POST "$URL/api/v1/projects/acme/testcases/$CASE/comments" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"body": "Flaky on im910 since the retry bump — looks like a race in setup"}'
```

The thread lists **chronologically** (oldest first; `?order=desc`
flips it), paginated with `limit`/`offset`. Bodies are markdown capped
at 16 KiB. Each comment records the author (`user:<id>`, `key:<id>`,
`admin`, or `anonymous`) plus the **display name captured at write** —
the author renders even after the user row is gone.

Editing is author-only and records an edit trail:

```sh
curl -X PATCH ".../testcases/$CASE/comments/$ID" -d '{"body": "fixed wording"}'
# → edited: true, editedAt set; the change log keeps before/after
```

Deleting is a **soft delete**: the row stays as an honest `deleted:
true` placeholder (body withheld, attachments dropped) instead of
vanishing mid-thread. The author or a maintainer+ may delete.

## Attach a screenshot

Attachments ride the existing blob plane — content-addressed
(sha256), deduplicated, and reference-counted by the storage ledger
(they are never orphan-swept while a comment references them):

```sh
curl -X POST ".../testcases/$CASE/comments" -d '{
  "body": "screenshot of the failure",
  "attachments": [{
    "name": "login-flake.png",
    "mime": "image/png",
    "data": "'"$(base64 -w0 login-flake.png)"'"
  }]
}'
```

Caps: at most **5 attachments** per comment, **4 MiB** each (before
base64). The response (and the listing) carries each attachment's
`hash` — stream the bytes from
`.../comments/{id}/attachments/{hash}` (immutable, content-addressed
caching). If a blob was pruned, the listing marks the ref `missing`
and the byte stream answers an explicit 404 — never fabricated bytes.

Deleting the comment drops its attachment refs (and the ledger
refcounts) in the same transaction: a deleted comment pins no storage.

## Assign responsibility

Membership rows say who owns or watches a case:

```sh
curl -X PUT ".../testcases/$CASE/members/$USER_ID" -d '{"role": "owner"}'
curl -X PUT ".../testcases/$CASE/members/$USER_ID" -d '{"role": "reviewer"}'
curl -X PUT ".../testcases/$CASE/members/$USER_ID" -d '{"role": "watcher"}'
```

Roles: `owner` (exactly **one** per case, and optional — the empty
state stays empty), `reviewer`, `watcher`. A second owner is refused
with 409 — demote the current owner first; there is no silent
transfer. The owner surfaces in the case list payload (`ownerId`,
`ownerName`) so "who owns this" is answerable in the list view.
Display names are captured at write (auth=none deployments render
member lists too); removing a member (DELETE) is immediate and
reflected in the case payload.

In the web UI the cases list carries an **Owner** column (a quiet
`assign me` action sits in it for owner-less cases when you hold the
editor role), and the case's **Comments** tab carries the members
panel with the same one-click self-assign.

### Filtering by membership or comment text

The cases list RSQL surface exposes the collaboration layer:

```text
GET /api/v1/projects/acme/testcases?filter=owner==u-42
GET /api/v1/projects/acme/testcases?filter=member=in=(u-42,u-7)
GET /api/v1/projects/acme/testcases?filter=reviewer==u-7
GET /api/v1/projects/acme/testcases?filter=comment==im910
```

`owner` / `reviewer` / `watcher` / `member` are set filters:
`==` and `=in=` select cases carrying those users; `!=` and `=out=`
are the honest complements (an owner-less case matches
`owner!=someone`). `comment==<term>` matches cases with at least one
live comment containing the term (case-insensitive substring; `%`
and `_` in the term are literal; deleted comment bodies never
match). Ordering by these filters refuses with a 400 — they are set
predicates, not columns.

## The change log

`GET .../testcases/{case}/changelog` renders one chronological,
**newest-first** history per case — a *view* over the append-only
audit log, not a separate store. Every membership change, comment
create/edit/delete, and defect/requirement link change lands there
with actor, action, and field-level before/after snapshots:

```json
{
  "data": [
    { "id": "…", "actor": "user:u-42", "action": "case.comment.edit",
      "before": {"body": "old text"}, "after": {"body": "new text"},
      "createdAt": 1793741509000 },
    { "id": "…", "actor": "user:u-7", "action": "case.member.set",
      "after": {"userId": "u-42", "role": "owner"}, "createdAt": … },
    { "id": "…", "actor": "anonymous", "action": "testcase.hide",
      "before": {"hidden": false}, "after": {"hidden": true}, "createdAt": … }
  ],
  "page": {"limit": 50, "offset": 0, "total": 3}
}
```

Case-field edits are part of the log: hide, unhide, purge and the
auto-resurrect rows (target `testcase:<id>`) land in the same view
with their field-level snapshots. Audit rows are immutable — nothing
can be edited away. (When manual test authoring arrives, its edits
join the same log through the same audit plane.)

## Live updates

Every comment or membership mutation emits a `case.comment.*` /
`case.member.*` event on the project topic — subscribe the SSE stream
and refresh the thread when your case's events arrive:

```sh
curl -N "$URL/api/v1/events?topics=project.acme" -H "Authorization: Bearer $TOKEN"
```

The notification router tails the same outbox: subscriptions may
select `case.comment.created`, `case.comment.edited` or
`case.comment.deleted` (immediate, per-run or daily digest; the
events are run-less, so per-run digests flush on the next pass —
the defect rule). Predicates filter on the payload (`caseId`,
`commentId`, `author`). In the web UI the case detail's **Comments**
tab and **Activity** tab live-update from these frames; the
notifications settings page lists the three types in its picker.
