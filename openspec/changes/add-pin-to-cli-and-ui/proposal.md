# Pin a testrun from the CLI and the web UI

## Why

The owner's order of Dec 24, verbatim: "Yes add pin to ui and cli ." —
answering the master's record (the brief
`_work/briefs/ruling-1224-speed-and-pr-flow.md`), where the storage
question's proposal ends: "a CLI verb and a screen control for the pin
beside it."

The retention pin rung EXISTS and is law: a pinned testrun is exempt
from the TTL sweep and the quota tiers, its bytes still count toward
quota, and a pin never changes visibility (the storage letter's
"Layered retention ladder"; the owner's own example is a release run
that must never be removed). Two routes serve it (`POST
/api/v1/projects/{project}/testruns/{testRun}/pin` and `.../unpin`,
the handler `handleRunPin` in the server's storage routes, the scope
`testruns:write` in the auth route table, audited as `testrun.pin` /
`testrun.unpin`, evented as `testrun.pinned` / `testrun.unpinned` on
the live stream, guarded by the GC's `pinnedRunGuard`).

What does NOT exist (grep over the tree): any command-line verb, and
any screen control. The web UI's "pinned" mentions are the table's
pinned identity column (a sticky-column layout concept) and the triage
queue's row pinning — neither is the retention pin. The docs page for
storage documents the pin as an API curl call alone.

The owner wants a release run keepable without reading the API
reference: one verb on the CLI, one control on the run's screen.

## What Changes

1. **THE CLI VERB** (the `cli` delta): two run-scoped verbs in the
   runs family — `testorama test runs pin <run>` and `test runs unpin
   <run>` (the house's two-verb grammar for a state flip: the API's
   own two routes, the mute/unmute precedent) — fat-binary verbs only:
   the thin client (testo-client) carries the run/watch/upload family
   and is untouched. The argument accepts
   the ULID display form (`RUN-` plus the last seven, resolved through
   the project's resolve route) or the full id (passed through). One
   output line on the TTY; the API's document verbatim under `--json`;
   the standing connection block; `--reason` audited; exit 2 for
   usage, 1 for a refusal, an unknown run or a transport failure.
2. **THE ROW STATE** (the `api-query` delta): the testruns list and
   detail rows answer `pinned` on every read (the hidden state's own
   law: always populated), through the one scan seam every run read
   already flows through. Zero new requests for any consumer.
3. **THE SCREEN CONTROL** (the `web-ui-reports` delta): the report's
   3-dot menu offers "Keep forever" beside the Hide item (one click,
   no dialog) and "Stop keeping forever…" on a pinned run (an explicit
   confirmation whose copy names the resumed ladder — the hide
   family's always-confirm grammar for an off-screen consequence). A
   pinned tag on the report's sub row; a toast on success; a refetch;
   the run's pin events refresh every open view.
4. **THE BADGE** (the `web-ui-shell` delta): the runs list's row gains
   a pinned chip in the triage exceptions family (the pin glyph and
   the word, a title sentence); the list's live consumer patches the
   row in place on the pin events; the card view carries no chip.
5. **THE PERMISSION MIRROR**: the control renders only for a
   principal whose profile carries `testruns:write` on the run's
   project (the collab mirror law; admins and the auth=none
   anonymous-admin inherit; the server's 403 stays the final word).
   The badge is data: it shows for every reader.
6. **THE API: UNCHANGED.** No new route, no route behavior change, no
   scope change; the OpenAPI artifact untouched (the TestRun schema
   under-enumerates row state by standing practice — `hidden` and
   `uploading` ride the rows undescribed too); the pin outcome wire
   view joins the shared client's wire views. The docs page's pin
   paragraph names the verb and the control.

## Impact

- `internal/commands/full` (the verbs, the group dispatch and help),
  `internal/apiclient` (one wire view), `internal/query` (the run row
  seam), `web/src` (the report view, the runs row's triage family, the
  list's live consumer, the principal mirror, the run types), the
  journey seed and one docs paragraph.
- Specs: `cli`, `api-query`, `web-ui-reports`, `web-ui-shell` — four
  ADDED requirements, no standing law moves.
- The design (`design.md`) records the rulings: the one-control
  decision (the runs table has no row menu to host a second control),
  the label grammar, the unpin dialog, the badge forms, the live
  patching, the permission mirror, the artifact-untouched ruling.
