import Shot from '@site/src/components/Shot'

# Test cases

A test case is the stable entity across runs ("login works", not
"login works in tonight's nightly"). Its page answers three questions:
how has it behaved, who owns it, and what has happened to it.

<Shot name="cases-list" alt="The test cases list: status, owner, flake and duration stats">
  The test cases list: status, owner, flake and duration stats.
</Shot>

## History

The case's cross-run history: every attempt with its run, status,
duration and dimensions (labels, parameters, environment). Status
chips filter it, the flat stats (run count, flaky share, p50/p95
duration, last seen) summarize it, and every entry links into its
run's report with the exact test selected. In a run's report the
per-test *History* tab shows the same series with client-side filters
and a columns picker.

<Shot name="case-detail" alt="A test case: cross-run history with statuses and durations">
  A test case: the cross-run history with statuses and durations.
</Shot>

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
first) and none is fine. The cases list carries an **Owner** column
with a one-click *assign me* for owner-less cases, and the case's
Comments tab carries the members panel with the same action.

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
