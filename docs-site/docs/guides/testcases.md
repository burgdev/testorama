import Shot from '@site/src/components/Shot'

# Test cases

A test case is the stable entity across runs ("login works", not
"login works in tonight's nightly"). The cases page mirrors the test
runs experience: the names on the left (a flat list or the full-name
hierarchy tree). At open the flat list **loads everything** — pages
stream in behind a keyset cursor while you scroll, the row window is
virtualized so ten thousand cases browse at viewport cost, and the
scrollbar is the interface (no load-more button). Quick filters sit
beside the list (failing, flaky, muted — composed with the RSQL filter
bar), and the status row counts the **whole match set** from the
server (true totals, like the run view's counters — not the loaded
window's sums).

<Shot name="cases-list" alt="The test cases list: status, flake stats and quick filters">
  The test cases list: status, flake stats and quick filters.
</Shot>

## History

The case's cross-run history, newest first, **one row per run**: the
status of its latest attempt, the run's name (a link into that run's
report with the exact test selected), the first line of a failure, the
duration and the age. A run that retried the test carries **×2** (or
more); it opens the earlier attempts in place, each with its own link.
From two runs up, a strip of the latest runs stands above the list,
oldest to newest. The defects of the latest failure stand above the
runs, with the way to attach one by hand. The page's header carries the
flaky share and the p50/p95 duration. In a run's report the per-test
*History* tab shows the same series with client-side filters and a
columns picker, under its own strip of the test's last runs.

<Shot name="case-detail" alt="A test case: cross-run history with statuses and durations">
  A test case: the cross-run history with statuses and durations.
</Shot>

## Description, labels, and revisions

The case page opens on its **Test runs**; what describes the case (the
description and the promoted labels) stands on the second tab,
**Metadata** (`?tab=metadata`), as on a test in the report.

Every case carries a **markdown description**. It syncs automatically
from the case's **last result** — newest by the result's own time, so
a late-imported old run never overwrites it — until someone edits it
by hand. The first manual edit **pins** the case: later results stop
overwriting, and *reset to latest* un-pins and re-syncs. A result's
`descriptionHtml` (what `allure generate` reports carry) is sanitized
server-side through a GitLab-style allowlist and stored as markdown;
the plain `description` field passes through verbatim. Unchanged
descriptions cost nothing: the sync writes only when the value really
changed.

**Labels** promote to the case level from the same last result — but
only the kinds an operator curates: the label-kind registry's
*promote to case* flag (`severity`, `epic`, `feature`, `story` and
`owner` default on; every other kind stays result-level). The churny
adapter labels never touch the case.

Every **manual edit** appends a revision: a plain per-case increment
(`v3`) plus — when the project's `cases.version_label` setting names a
qualified key (`label:epic` or `property:app_version`) — the value
that key carried on the case's latest result at edit time, recorded as
the revision's **tag** (`v3 · 2.4.1`). The tag never replaces the
increment. Revisions and every other case change land in one place:
the Activity timeline (the change log below).

## Comments

The case's comment thread: markdown bodies (up to 16 KiB), up to five
screenshot attachments per comment (4 MiB each), oldest first.
Comments record their author with the display name captured at write,
so the thread stays readable even after a user row is gone.

- **Edit** is author-only and keeps an edit trail (`edited` flag).
- **Delete** is author-or-maintainer and is a **soft delete**: the row
  stays as an honest placeholder instead of vanishing mid-thread.
- Comment and membership changes arrive live: the Comments tab
  updates from the project's event stream.

```sh
curl -X POST "$API/api/v1/projects/acme/testcases/$CASE/comments" \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{"body": "Flaky on im910 since the retry bump"}'
```

## Members: who owns the case

Membership rows assign responsibility: `owner`, `reviewer`,
`watcher`. There is at most **one** owner (a second is refused; demote
first) and none is fine. The case's header carries the owner badge
with a one-click *assign me* for owner-less cases, and the Comments
tab carries the members panel with the same action.

```sh
curl -X PUT "$API/api/v1/projects/acme/testcases/$CASE/members/$USER" \
  -H "Authorization: Bearer $KEY" -d '{"role": "owner"}'
```

The case list can filter by membership and comment text (RSQL):
`owner==u-42`, `member=in=(u-42,u-7)`, `comment==im910`.

## The change log

The case's **Activity** tab renders one chronological, newest-first
history: every membership change, comment create/edit/delete,
defect/requirement link change, and hide/unhide action, each with
actor and field-level before/after. It is a view over the append-only
audit log: nothing can be edited away.

## Hiding a case

Obsolete cases can be [hidden](testruns.md#hide-and-delete) from the
case list and every statistic; a hidden case re-ingested in a new run
auto-unhides. The list also flags cases not seen within the project's
stale window.
