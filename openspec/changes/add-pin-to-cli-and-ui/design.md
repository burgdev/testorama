# Design: the pin verb and the keep control

The owner's order: "Yes add pin to ui and cli ." Everything below is a
ruling taken by this spec's author (GLM-5.4, the lane-worker), numbered,
each with its why; code is cited by symbol, never by line number.

## 0. The law that already binds everything

The pin rung is settled law (the storage letter's "Layered retention
ladder", landed by add-storage-analytics-retention): a pinned run is
exempt from the TTL sweep and the quota tiers; pinned bytes still
count toward quota; a pin never changes visibility and never
resurrects purged layers. The two routes exist (`handleRunPin` in the
server's storage routes), the scope is `testruns:write` (the auth
route table's own comment: "run-lifecycle management… the same scope
as close"), the audit actions `testrun.pin` / `testrun.unpin` exist,
the events `testrun.pinned` / `testrun.unpinned` ride the stream (the
events registry's comment: "these ride the stream like the unhide
events"), and the GC's `pinnedRunGuard` keeps every tier away. This
change adds NO server write path and moves NO law: it is a CLI verb, a
read-side field, and two web surfaces over what exists.

## 1. The CLI verb

### Ruling 1.1: two verbs, not a flag

`testorama test runs pin <run>` and `testorama test runs unpin <run>`.

Why: the house's grammar for a state flip is two verbs (the API's own
two routes; the triage group's `mute` / `unmute`). One verb with a
flag (`pin --off`) has no precedent and reads worse in help.

### Ruling 1.2: the verb's home is the runs family

The verbs dispatch inside the runs group (the `runsGroupCmd` switch
beside `list` and `detail`) and join the test group's help page.

Why: the brief's own instruction ("a run-scoped verb beside the run's
other verbs"), and the group IS the run's verb home: `test runs list`,
`test runs <id>`. The alternatives were rejected: the admin group is
deployment and maintenance ops (a pin is a per-run data action on the
project lane, not the admin plane); the triage group owns
suggestion-queue objects, not runs; a new top-level group for two
verbs is a surface nobody asked for.

### Ruling 1.3: the group's title carries the action

The test group's help title gains the run lifecycle action beside its
reads ("reads over the v1 API (test runs, cases, results,
properties)" becomes the same sentence naming the pin/unpin verbs).

Why: the title is the group's contract; a write verb under a
"reads" title is a lie the help would tell. The amendment is one
line; the root overview keeps one line for the group.

### Ruling 1.4: the argument: the display form resolves, the full id passes

`<run>` accepts the ULID display form (the `RUN-` prefix plus the
last seven characters, the display law's badge form) or the full id. A
display-form token resolves through the project's resolve route (the
autolink resolver: one call, one token, `RUN|`-typed, project-scoped,
backed by the suffix index — the standing road for display-form
tokens): count 0 fails naming the token; count above 1 fails naming
the count and asking for the full id; a hidden run never resolves (the
resolver's no-leak law) — the full id is the road for hidden runs. A
full id (anything not token-shaped) passes to the route as given: the
route's own 404 answers an unknown run.

Why: the brief asks for the display law's form as the CLI's argument;
the resolve route is the one standing resolver for that form, and it
is exactly the shape the mute verb already takes for its case
argument (`resolveCase`: successive reads, an ambiguous match listing
candidates, a miss naming the project). The scope note is honest and
recorded: the resolver rides `testcases:read`, so a key minted with
`testruns:write` alone cannot resolve a token — the error is the
server's own 403, and the full id needs no read scope. The help's
examples show both forms. (The mute verb has the same coarseness: its
resolution reads the cases list.)

### Ruling 1.5: the output: one line, the display form, the consequence

On a TTY: `pinned RUN-2S4RW67 (exempt from the retention sweep)` and
`unpinned RUN-2S4RW67 (the retention ladder resumes at the next
sweep)` — the run in the display law's form (a full id argument is
rendered as the display form; the display law is for ids shown to
readers), the state and the consequence in the triage action line's
own shape (`verb + bold(id) + dim(consequence)`). The bytes the run
keeps are NOT printed: the API's answer does not carry them (the
brief's "if the API answers them" — it does not). Under `--json`: the
API's own document, verbatim (the standing `--json` law).

Why: the triage action lines are the house shape for a write verb's
success output; one line, no table.

### Ruling 1.6: the exit codes

Success exits 0. A usage problem (a missing or extra positional, a bad
flag, a bad `--reason` shape) exits 2 through the standing
`UsageError`. A refused action (the server's 403), an unknown run (the
route's 404, an unresolved or ambiguous token) and any transport
failure exit 1 with the error on stderr.

Why: the shared CLI plumbing's law ("exit 2 vs exit 1: CI can tell
'wrong invocation' from 'command failed'"). No new exit class exists.

### Ruling 1.7: the transport and the wire view

The verbs use the shared client (the `apiclient.Client` the commands
package aliases) with `POST pathOf("/testruns/<id>/pin")`, the body
`{"reason": <text>}` when `--reason` is given (the server caps the
reason at 2000 characters; the CLI does not duplicate the cap — one
law, one place, the server's 400 answers). The pin outcome wire view
(`{data: {id, projectId, pinned}}`) joins the shared client's wire
views beside `TestRunView`.

Why: the triage verbs' exact transport shape; no per-endpoint typed
method exists on the client and none is invented here (the wire view
is the typed call the brief names, in the package the brief names).

### Ruling 1.8: the run detail render carries the word

`test runs <id>`'s TTY render (the detail's first line: verdict,
lifecycle, counters) shows `pinned` on that line when the run is
pinned. Why: the operator's read-back road ("did my pin land?" is the
detail verb, not a `--json` dump); the word costs one token on a line
that already carries state.

## 2. The row state

### Ruling 2.1: `pinned` rides the run row, always populated

The testruns list and detail rows answer `pinned` (true when pinned,
false otherwise) through the one scan seam every run read flows
through (the run column list and its scan in the query service, the
`TestRunItem` wire type).

Why: the hidden state's own law (always populated on every read, the
`TestRunItem` wire type's hidden block) — the UI's badge and the
control's initial state need the field on first paint, and the
pin route's own answer covers only the acting browser. The lease
state (`uploading`) is the same pattern: derived server-side, exposed
on the row, zero client heuristics. Grouped rows carry no field (a
group's pinned membership is not a statistic).

### Ruling 2.2: no new request anywhere

No consumer fetches more than it fetches today: the report reads the
detail it already reads; the list reads the rows it already reads. Why:
the read seam is one place; a second request per view for a boolean the
row can carry would be a regression on surfaces this change does not own.

## 3. The screen control

### Ruling 3.1: ONE control: the report's 3-dot menu

The control lives in the report view's actions menu (the ⋮ menu that
holds "Open in Allure", "Open external" and the Hide item), rendered
immediately before the Hide item. The runs table gets the badge
(ruling 4), not a control.

Why: the reader's road. The run's lifecycle actions live on the run's
page — the Hide item (the pin's sibling: both retention-family, both
run-scoped) lives there and nowhere else. The brief hypothesized "the
runs table's row menu"; the table has NO row menu (the row's only
affordance is opening the run; the grouped rows' More is a load-more
affordance), and the hide precedent says the run's actions belong on
the run's page — a per-row actions menu for one verb would be a new
surface pattern nobody asked for.

### Ruling 3.2: the label grammar: the label carries the state

"Keep forever" on an unpinned run; "Stop keeping forever…" on a
pinned one. The ellipsis marks the dialog that follows (the unpinned
label opens no dialog, so it carries none).

Why: the Hide item's own grammar ("Hide run…" / "Unhide run" — the
label names the action you would take; the state rides the label, not
a checkbox or a pressed state). The words are the owner's release use
("tag runs which should never be removed"): "Keep forever" says what
a release run's keeper actually means; "Pinned" is the state's NAME
(the badge's word), not the verb's. The menu is the report's
`TorPopover` engine (the stack owns Esc, outside-close and focus
return; the items are buttons with `role="menuitem"`, the family's
roving law unchanged).

### Ruling 3.3: pin: no dialog; unpin: the dialog

Pinning is one click (granting the sweep's protection is safe and
reversible). Unpinning opens a confirmation dialog — the hide
family's shape (`TorDialog`, transient, a title question, a body
sentence, Cancel and the action button): title "Stop keeping this
test run?", body naming the consequence and the escape ("The
retention ladder resumes at the next sweep; a layer past its TTL
goes then. Pinning again before that sweep restores the
protection."), buttons Cancel and "Stop keeping". The dialog's
testids follow the hide family's own (`pin-confirm-dialog`,
`pin-cancel`, `pin-confirm` — one dialog for the unpin direction,
named by the family's noun, the routes' and events' noun).

Why: the STYLEGUIDE's confirmation law — "a dialog is for global,
off-screen or irreversible ones". Unpin's consequence is off-screen
(the next sweep, a server-side job the reader cannot see) and
terminal once run; the hide family's members in the same menu ALWAYS
confirm. Pin's consequence is the run getting MORE protection: no
dialog, and the toast carries the fact.

### Ruling 3.4: the pinned tag on the report's sub row

The report's sub row (the row carrying the verdict chip, the
lifecycle word, the hidden tag and the entity id) shows a pinned tag
when the run answers pinned: the pin glyph (the registry's `pin`, the
concept's one glyph, the xs rung) and the word "pinned", a `title`
holding the whole sentence ("pinned: exempt from the retention sweep
and quota tiers; pinned bytes still count toward quota").

Why: the hidden tag's own form and place (the sub row is where the
run's states are said; the hidden tag is the direct precedent). The
tag is data: it renders for every reader, gated by nothing.

### Ruling 3.5: the feedback: a toast, a refetch, and the events

On success: a toast (the house toast store) — "Run pinned: exempt
from the retention sweep" / "Run unpinned: the retention ladder
resumes at the next sweep" — and a refetch of the run (the hide
flow's own sequence: post, toast, refetch). The verbs post a reason
naming the surface ("pinned from the report" / "unpinned from the
report"), the hide flow's own shape. An error renders through the
house error path (the 403's message reaches the toast as any API
error does). The report's live consumer treats `testrun.pinned` and
`testrun.unpinned` as a refresh of the run (the same treatment
`batch.ingested` gets): every OTHER open view follows without a
manual reload.

Why: the hide flow is the standing feedback shape for a run action;
the events already ride the stream (the events registry's comment:
the pin events ride like the unhide events — the frame carries the
run id, the project, the actor and the payload), so the consumer
change is two event names in one switch.

### Ruling 3.6: the permission mirror: hidden, never disabled

The menu item renders only when the caller's profile carries
`testruns:write` on the run's project — a pure helper in the
principal-mirror home (`canPinRun(profile, project)`, the
`canMaintainProject` / `canCollabWrite` family: global admin, the
admin bearer, the auth=none anonymous-admin inherit; a project row's
scopes carry the scope; a wildcard only unscoped). Hidden, not
disabled: a reader without the scope never gets it from the server,
so the UI does not offer it. The server's 403 stays the final word on
every click (the mirror home's own law).

Why: `testruns:write` is in NO human role bundle (the scope table's
own comment: "the CI lane, not a human bundle power") — an ungated
item would 403 for nearly every logged-in human; the mirror family
exists exactly for this ("keep the UI from offering actions the
server would refuse"). The hide item's ungated rendering is a
pre-existing wart this change does not copy: hide's scope IS in the
maintainer bundle, so its 403s are rare; pin's are the rule. The tag
and the badge are data and render ungated.

## 4. The badge

### Ruling 4.1: the runs list's row: a chip in the exceptions family

The runs list's row shows a pinned chip when its run answers pinned:
the pin glyph and the word "pinned", the `title` attribute holding
the whole sentence (the exemption and the quota law), rendered in the
triage exceptions family (the `RunTriage` component — one chip beside
the live badge, the hidden flag and the stability tags) and thereby
in every row form that family serves (the flat table row, the
grouped list's row, the narrow tier's two-line row).

Why: the family is the row's exceptions law ("only the EXCEPTIONS
render", each chip "text (a glyph beside it), so the row's accessible
name carries it and a title attribute holds the whole sentence") —
a pinned run IS the deliberate exception to the ladder every other
row rides. The position: after the hidden flag, before the finish
reason (no existing order moves).

### Ruling 4.2: the card view: no chip

The card view (the runs list's Cards choice) carries no pinned chip.
Why: the card renders neither the hidden flag nor the stability tags
(the exceptions family is the table row's; the card's law is identity,
lifecycle pulse, counters, freshness), and opening the run (the card's
one affordance) reaches the control and the tag.

### Ruling 4.3: the list follows the events in place

The list's live consumer (the project-topic subscriber) patches the
row's pinned state in place from the pin and unpin events (the frame
carries the run id and the payload carries the boolean) — the badge
appears or leaves with no refetch.

Why: the consumer's own grammar (progress patches in place; a full
refetch is for arrivals); a boolean field patch is the cheapest
honest form.

## 5. The API and the artifact

### Ruling 5.1: unchanged, and the artifact untouched

No route is added, no route's behavior or scope changes, no event
changes, no audit changes. The OpenAPI artifact is NOT recut.

Why: the brief's own ruling ("the API: unchanged"), and the standing
practice carries it: the artifact's TestRun schema under-enumerates
row state by design — `hidden`, `hiddenBy`, `uploading` and
`leaseRefreshedAt` all ride the rows undescribed — so `pinned` rides
the same way (the row's described fields are its identity and
verdict, not its state block). The pin routes' descriptions already
state the law. The artifact's byte-for-byte pin (`api/openapi-v1.json`
against `just openapi`) stays green with zero regeneration.

### Ruling 5.2: the docs paragraph

The self-hosting storage page's pin paragraph (which today teaches
the curl call) gains the two roads: the verb (`testorama test runs
pin <run>`) and the control (Keep forever in the run's report menu).
Why: docs ship with the change; the paragraph exists and is exactly
one short edit.

## 6. The acceptance

The cells and their named mutants (A4: what a test pins, which mutant
reds):

1. **The CLI cell** (`internal/commands/full`, a fake server): pin
   then unpin; the state read back through the detail route; the one
   line; the exit codes; the display-form resolution (resolved,
   unknown, ambiguous); the full-id passthrough; `--json` verbatim.
   Mutants: M1 the verb never posts (or posts the wrong path) — the
   read-back stays false and the cell reds; M2 the display form is
   passed through unresolved — the resolution legs red (the 404, not
   the pin).
2. **The row-state cell** (`internal/query`): a pinned run's list and
   detail rows answer `pinned: true`, an unpinned run answers false
   (never omitted), a hidden pinned run answers true under the
   show-hidden read. Mutant: M7 the scan drops the field — both reads
   red.
3. **The control cell** (the report view, the house component-cell
   shape): the item's two states; the pin flow (one click, the POST
   with the reason, the toast, the refetch, the tag, the label flip);
   the unpin flow (the dialog, Cancel leaves it pinned, the confirm);
   the permission's two states (the item present for a writer
   profile, absent for a viewer; the tag present for both); the live
   event refresh. Mutants: M3 the label ignores the run's pinned —
   the two-state cell reds; M4 the item renders ungated — the
   permission cell reds; M6 the unpin is one click with no dialog —
   the dialog cell reds; M8 the consumer ignores the events — the
   live cell reds.
4. **The badge cell** (the runs list, the mounted-grid shape): a
   pinned run's row shows the chip with its glyph, word and title in
   the row forms the family serves; the card shows none; the event
   patches the row in place. Mutant: M5 the chip is missing — the
   badge cell reds.
5. **The journey cell** (`web/tests/journey/pin.e2e.ts`, a dedicated
   seeded target `journey-pin#1` in the journey seed — pinning a
   demo-seed run would change what other journeys see, the
   hide journey's own law; setup and teardown through the public API):
   the runs list row unbadged → the report's ⋮ menu → Keep forever →
   the toast and the sub-row tag → back to the list, the badge → the
   report again → Stop keeping forever… → the dialog → confirm → the
   tag and the badge gone. Mutant: M3 again (the control's state not
   following the API) reds the journey's badge assertions. The cell
   takes its evidence-pair shots BEFORE its assertions (the base
   side's run reds only after the pictures exist — A18's law).

## 7. The UI review

The FULL form: the change adds a control, a dialog, a tag and a chip
on landed screens (markup, style and a control move — A18's full-form
trigger). The evidence pair: before at the change's base on main,
after at the tip, both shot by ONE committed recipe (the pin journey
cell itself, its shots named above: the open ⋮ menu, the tagged
report sub row, the badged runs-list row), at 1440 and 390, light and
dark, each side's log naming its commit and every shot's sha256. The
reviewer opens every shot that differs and builds a server only for a
side it doubts.

## 8. The zone map (the implementer's lanes)

- `internal/commands/full`: a new pin source file (the two verbs),
  the group dispatch and help (`groups.go`), the detail render's
  pinned word, the cell.
- `internal/apiclient`: the pin outcome wire view.
- `internal/query`: the run row seam (the column list, the scan, the
  wire type) and the row-state cell.
- `web/src/api/types.ts`: the row type's `pinned`.
- `web/src/lib/collab.ts`: `canPinRun`.
- `web/src/views/TestRunReportView.vue`: the menu item, the dialog,
  the sub-row tag, the pin action, the live consumer's two events.
- `web/src/components/runs/RunTriage.vue`: the pinned chip.
- `web/src/views/TestRunsView.vue`: the live consumer's row patch.
- `web/tests/`: the control cell, the badge cell.
- `web/tests/journey/`: the journey cell and the seed block.
- `docs-site`: the pin paragraph.
- UNTOUCHED: `internal/server` (routes, handler, scopes, audit,
  events), `internal/ops` (the GC), `internal/auth` (the route
  table), `api/openapi-v1.json` and `internal/server/openapi.go`.
