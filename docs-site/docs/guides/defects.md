import Shot from '@site/src/components/Shot'

# Defects

What this is for: turning a stream of failures into a short list of
known problems, each with a state, an owner trail, and tracker links.
Two surfaces drive it: the **triage queue** (unreviewed failure
groups waiting for a decision) and the **defect registry** (everything
known). A defect moves `new` → `known` → `fixed` → `verified` (or
`invalid`), and linked defects shape the run verdict: a run whose
failures all link to open defects is `unstable`, not `failed`.

<Shot name="defects-registry" alt="The defect registry: triage suggestions and known defects">
  The defect registry: triage suggestions and known defects.
</Shot>

## The state marks

Every state mark is a circle you can read at a glance: the **ring** says
where the item is in its life (dashed = a candidate suggestion, outline =
active, filled = closed), the **mark inside** says which state (plus =
newly found, dot = acknowledged, check = fixed, minus = withdrawn), and
the **color** is the lane (violet for suggestions, red for the open lane,
amber while verifying, green closed as fixed, grey closed as not a
defect). The shape carries the meaning on its own; color never travels
without it.

| State | Word | The mark |
| --- | --- | --- |
| `queue` | Suggested | dashed ring (a candidate, not yet a defect) |
| `dismissed` | Dismissed | broken ring (the quiet candidate) |
| `new` | New | outline ring with a plus |
| `known` | Open | outline ring with a dot |
| `fixed` | Fixed, verifying | outline ring with a check |
| `verified` | Closed: fixed | filled disc with a check |
| `invalid` | Closed: not a defect | filled disc with a minus |
| muted | Muted | a bell-off modifier over the row |

The same circles follow you everywhere: registry rows, the detail
header's state pill, the report's defect badges, the lifecycle track
under a defect, and the two Defects badges on the navigation (an open
defect count in red, a suggestions count in violet, each with its small
circle mark beside the number).

## The triage queue

Failures arrive as **suggestions**: groups the signature engine could
not fully match, and message-only matches (same message, different
trace) that never attach on their own. Confirm a suggestion to create
(or extend) a defect in state `known` with the case linked; a dismiss
asks what you mean (below). The queue lives in the web UI and the CLI:

```console
$ testo triage                    # the open queue
$ testo triage confirm s91 -n "INFRA-41 infra flake"
$ testo triage dismiss s91
```

Confirming is safe to repeat: the same failure never creates a second
defect, and every decision lands in the triage log. Confirming also
attaches **all** of the suggestion's failures, not just the first one:
a re-triage pass picks up the historical members in the background.

### Dismissing: this run or in future

A dismiss is a decision with a scope, so the web UI asks which one
you mean:

- **Dismiss for this run** hides the row from that run's pending list
  only. The suggestion stays open: the next failing run surfaces it
  again. Use it when the failure is known and only this run's noise
  matters.
- **Ignore in future** makes the row sticky. It leaves the open queue
  but stays live: later failures of the same shape bump the dismissed
  row quietly (a `dismissed` filter in the registry shows them, with
  the quiet failure count and the last-seen time) instead of opening a
  new suggestion. Optionally set a date and the row resurfaces on its
  own after it; with no date it stays quiet until someone reopens it
  from the same filter.

The CLI's `testo triage dismiss` and a plain API `POST …/dismiss`
are the second choice without a date (the back-compat default).

### Imported Allure categories

A results upload that carries a `categories.json` (or its
`categories.js` module spelling) seeds **category suggestions**: the
category name as the title and its `messageRegex`/`traceRegex` as a
pre-filled draft pattern — confirming creates the defect with that
pattern applied, and the run's other matching failures attach through
it. Importing is on by default; turn it off per project with the
`import.categories` setting (`false`, project over global).

The reader adapts Allure's semantics to the pattern engine honestly:
Allure 2 matches categories with **full-match** Java regexes, so the
seeded draft carries the anchor; catch-alls (a bare `.*` or a
status-only default category) never seed, `matchedStatuses` without
`failed`/`broken` ("Ignored tests") never seeds, and regexes Java
accepts but RE2 rejects (look-aheads) warn in the log and skip. The
`.js` variant is parsed **statically — never executed**: files with
computed exports, function matchers or side-effect code at the top
level warn and seed nothing, and the upload itself always stands.

## Mutes

`testo triage mute <case> --reason …` (or the UI) mutes a case's
failures out of new-failure counts, optionally with an expiry
(`-u 7d`). Defect-driven mutes lift automatically when the defect
resolves.

## Resolution: how a defect closes

How a `fixed` defect becomes `verified` is a **resolution policy**,
layered global → project → the defect itself (an answer lower in the
stack wins; every answer states where it came from). Set it in
Settings, under Defects:

| Mode | Effect |
| --- | --- |
| `occurrence` (default) | N consecutive green runs verify. Linked defects need N runs whose latest attempt of every linked case is green. |
| `manual` | Never auto-verify; a human flips it. |
| `quietWindow` (legacy) | D days with no matching failure verify. |

A recurrence at any point re-attaches the failure, reopens the defect,
and resets the count. And a defect reopened by a person (a user, an
API key, a tracker acting for one) is never auto-verified afterwards:
automation does not fight the person doing triage.

## Links: typed external links

A defect carries **Links** — typed references to anything with a URL:
the bug tracker issue, the requirement it violates, the spec, the
dashboard. Each link takes a **type** from the org-wide registry
(seeded with *Issue*, *Requirement* and *Other*; every type has an
icon), and the tab groups rows by type in registry order.

- **Paste any URL.** `github.com`/`gitlab.com` issue URLs parse into a
  tracker + issue ref chip; anything else http(s) links as-is. An
  unknown type falls back to *Other* — a paste never fails on typing.
- **The open/closed lifecycle.** Issue-type links (any type the
  registry marks *open/closed*) carry a close button: a closed link
  stays visible, dimmed, and never touches the defect's own state —
  "already closed upstream, but not fixed for us" is exactly the state
  it captures. Close and reopen are manual-link actions; links a
  tracker filed stay read-only (the tracker owns their state).
- **Counts count open issues.** The tab badge and the counts report
  *open issue-type* links only — closed issues and requirement
  references never inflate them.
- **Merges carry links.** Merging two defects moves the source's links
  to the survivor; a URL both carried keeps the survivor's row.

Link **types** are managed once for the whole org: Settings → Links
(global scope) edits the label, icon (a curated palette — no uploads),
the open/closed lifecycle flag, and the order via drag. The seeded
*Issue* type is built in — relabel it, but never remove it: the
tracker plane renders its links through it, and a type links still
use refuses deletion.

## Issue tracker sync

Defects link to GitHub Issues and Jira; issue state flows back (issue
closed → defect fixed, per the tracker's state map). See
[Issue trackers](issue-trackers.md).

The first-party **defect-automation plugin** adds event-driven rules
on top (resolve when a linked tracker issue closes, per-project
overrides). Give it a dedicated API key so its audit rows read as the
plugin; its N-consecutive-greens rule is superseded by the core
resolution policy above.

<Shot name="defect-detail" alt="A defect: the visible signature, occurrences, and tracker links">
  A defect: the visible signature, its occurrences, and tracker links.
</Shot>

## Where defects surface

Run verdicts (a run whose failures all link to open defects is
`unstable`, not `failed`), the run report's Defects tab, the case page
(linked defects), dashboards (quality-stack widgets), and the API
(`defects` endpoints in the [API reference](/api/testorama-api)).

## Advanced

### The signature, in plain sight

Every failed or broken result gets a **failure signature**: its
status, the first lines of its message, and the first distinct frames
of its stack trace (vendor and stdlib frames dropped). Identical
signatures hash to one fingerprint, and that hash attaches new
failures to an existing defect automatically. Volatile values
(numbers, UUIDs, timestamps, durations) normalize to tokens before
signing, so the same failure shape matches across runs.

The signature is visible, not magic: every defect and suggestion
shows its stored signature plus the generated match rules it
round-trips to. Match confidence has two tiers: **full** (message and
trace both match: the occurrence attaches automatically) and
**message-only** (same message, different trace: a suggestion, one
click to merge). Over-splitting beats over-merging, always.

### Custom patterns (tier 0)

The editable pattern surface is **custom patterns**: project-level
routing rules (`/api/v1/projects/{id}/custom-patterns`) evaluated
**before** the fingerprint ladder — a matching custom wins over any
computed signature. One pattern is one regex pair (message, trace;
either side may be empty = wildcard, never both), routed to a
defect:

- **With a reference + auto-merge on** — matches attach directly to
  the target defect. The target's own computed shape is *abandoned*
  while a replace-mode pattern routes it (no resurrection).
- **With a reference + auto-merge off** — matches arrive as
  **suggestions** on the target (the confirm gate): nothing attaches
  until a human confirms.
- **Standalone (no reference)** — the pattern creates its **own
  defect** in the same transaction (a *pattern-born* defect whose
  signature is the regex itself); matches attach to it directly.
  Auto-merge needs a reference — a standalone create with it is a
  400.

Two modes apply **with a reference**: `replace` (the default — the
computed match is suppressed, today's override semantics) and
`supplement` (both: the computed match stays on the computed defect
and a *custom-kind* link lands on the target — evidence, not an
occurrence). When several patterns match one failure, the winner is
`priority` (higher first), then `created_at` (earlier first).

Saving is guarded: a **preview** (`POST …/custom-patterns/preview`)
walks the project's failures read-only, and a pattern matching more
than 10% of them asks for an explicit breadth confirm before it
saves. An identical active pair refuses 409 (dedup). A **narrowing**
edit still detaches the target's non-matching occurrences
synchronously and re-resolves them through the ladder; a **clear**
releases everything the pattern routed (occurrences and fingerprint
claims find their natural home). Saves never rescan the project —
**no backfill by default**; a pattern attaches only *new* incoming
results. The optional job
(`POST …/custom-patterns/{pid}/backfill`, with status and cancel)
replays the history in chunks, resumable, below consumer priority.

Each pattern carries `matchCount` / `lastMatchedAt` (the preview
surfaces the historical count too). The old per-defect endpoints
(`PUT`/`DELETE …/defects/{id}/pattern`) still work — they translate
to a custom-pattern upsert with the defect as the reference — but
are deprecated in favor of the project-level surface.

The same model answers **multiple defects on one test**: `POST
…/results/{id}/defects` attaches a **second defect by hand** (the
triage role; audited). Automatic matching keeps choosing one
*match* link per result (enforced by a partial unique index); manual
links are evidence — they survive re-triage, never count as
occurrences, and never rewrite the frozen first-match stamp. The
result detail and the case view list them beside the primary.

The signature card also shows the **root cause** (the raise chain the
trace bottoms out on), lists other open defects sharing it, and
offers a one-click **fast merge** of those twins.

Fingerprint shape is tunable per deployment (`triage.yaml`: message
and trace line counts, case scoping, the signature anchor).

### Typed fingerprints: every formula, stored per failure

Every failed or broken result stores one hash **per fingerprint
type** at ingest (`result_fingerprints`): the four builtin windows —
`top` (the failing line, the historical default), `bottom` (the raise
chain), `case_top` and `case_bottom` (the case-scoped variants) —
plus any plugin types the project gates on. The result's raw
signature stays the source of truth; the typed rows are its
point-lookup form, reclaimed with their result by the normal
retention GC.

The project's matching policy (`fingerprint_policy` in the project
settings; the global `triage.fingerprint` row beneath it) selects the
type matching runs under:

- `match_type` — `auto` (broken failures match by raise chain,
failed by failing line), a concrete builtin (`top`, `bottom`,
`case_top`, `case_bottom`), or a plugin type (`plugin:<id>`);
- `plugin_types` — the compute gate: which plugin types' hashes store
per failing result (empty by default; installing a plugin never
forces row growth).

**A flip changes matching only, never storage.** Because every
type is always stored AND every member a defect gains (confirm,
confirm-into, attach, merge) claims its shape in **every** stored
type, flipping the matching type keeps routing the same failures to
the same defects — no backfill, no re-run. `testorama admin
fingerprint-recompute` still exists for rows born before typed
fingerprints: it seeds the missing typed facts and the every-type
claims (idempotent; a typed-world database answers zero/zero).

A suggestion a human dismissed under one type stays dismissed under
it; the same shape under another type is a new question. The defect
detail's **related** surface uses the other anchor's stored hashes to
list defects sharing the raise chain — two top identities, one root
cause, one human merge call.

### Resolution policy details

The occurrence counter is **consecutive, never cumulative**: any
recurrence re-attaches and reopens the defect, resetting the clock. A
flaky pass counts for nothing. `withinDays` bounds the wait: past the
bound the defect stays fixed-unverified and surfaces in the queue for
a human decision. It never silently flips.

### Filtering the registry

The defect registry carries both a **search** and a structured
**filter** (the same filter bar every list surface speaks):

- **status**: `new | known | fixed | verified | invalid`
- **category**: `product | test | env | known`
- **test case**: the case id or stable key (linked or occurring)
- **test run**: only defects with occurrences in that run

The filter lives in the URL (`?filter=testrun==trn_…`), composes with
the search and the status chips, and narrows the defect feeds
server-side. While a filter is active the list shows defects only: a
suggestion or a mute is not a defect and cannot match the grammar
(the chip badges keep their whole-set counts).

The same `?filter=` grammar answers over HTTP
(`GET /api/v1/projects/{p}/defects?filter=…`).

### The run's pending suggestions

A failing run with **zero defects is normal**: defects are confirmed
entities, and until a failure's suggestion is confirmed there is no
defect to show. The run report's Defects tab therefore lists the
run's **pending suggestions** beside the confirmed defects: the open
fingerprint suggestions whose failures occurred in this run, each
with its per-run count (`3 in this run · 7 total`) and a link to its
own surface in the registry. A single-occurrence suggestion with no
merge candidate confirms right from the tab (the defect is created,
its failures attach, both lists update live); anything more complex
routes to the registry, where the consequence strip states what
confirming does before it fires.

The queue endpoint carries the same scoping over HTTP:
`GET /api/v1/projects/{p}/triage/queue?testrun=trn_…` answers only
the suggestions claiming failures in that run (each row with a
`runOccurrences` count). Rows dismissed **for this run** stay out of
exactly that feed.

### Claimed shapes: merges that stick

Confirming a suggestion **into** an existing defect (the Signature
tab's *Merge into this defect*, or a message-tier one-click merge)
also **claims the shape**: the defect's Signature tab lists the
claimed fingerprints beside its own, and future failures of a claimed
shape route to that defect instead of re-suggesting. Merges move the
claims to the surviving defect. Removing a claim (the list's *Remove*
verb) is the split: the shape's occurrences go back through triage
and its future failures ask again. Suggestion ids read `SUG-` plus
their last characters (the full id rides the tooltip), the same
collision-safe form defect ids use.
