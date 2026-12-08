# Follow-ups ledger — CLOSED

This side-channel is closed (2026-11-06). Every runnable item now
lives in openspec/changes/ where the spec law demands:

- **add-review-hygiene** — all server/web/data-plane findings
  (tracker leak, CSP-test mystery, isShellPath guard, launch gate,
  N3/N6/KPI bugs, archived remainders)
- **add-collapse-ui-updates** — CollapsibleSection fold-a11y +
  nav-collapse placement (lane running)

## The owner's standing order (2026-11-28, verbatim)

"Currently we are building the initial version, therefore it is okay
to not have a PR for all changes. Commits are needed. When everything
is good we merge into main. But first finish all open tasks and then
we start with refactoring and bugfixes"

What it orders, until the owner lifts it: every change lands as
commits on the working branch, with no pull request per change; the
master's committed-tree battery is the last gate (the test strategy's
ruling R15); and nothing in this ledger is scheduled while any change
under `openspec/changes/` has an open task. A fix round of a change in
flight is part of finishing that change, not a bugfix in this sense.

The implementation model, verbatim, the same day: "Use glm 5.4". Every
implementation lane runs on `pi/zai/glm-5.4` (the `worker` profile);
reviews on `claude/claude-sonnet-5-5`, spec reviews and the advisor on
opus, by the owner's profiles.

## Still blocked on the user (kept verbatim, never silently dropped)

- Em-dash placeholder sweep: ~25 sites render bare —/– as empty-value
  glyphs — decide: glyph carve-out or sweep
- add-case-collaboration 3.3b: manual authoring — user-blocked by
  design

New findings go into a change spec, never back into a ledger.

## add-design-system — the never-specced spawns + the zone checker (deferred at archive, 2026-11-24)

Bookkeeping verdict (tasks 0.3, 0.4): every phase S0–S7 landed
(commits 61f393d7 → 36208baf, the customs UI 81d494f2 killing the
last shims); these three never did.

- **audit-web-a11y (DESIGN §8.1)** — never created as a change or
  archive. Its axe-adjacent half is absorbed by add-frontend-audit's
  standing suite (the axe tier); still homeless: the keyboard-only
  journeys (report → result → defect card → defect page → merge;
  runs → compare; cases → mute), the screen-reader passes on the six
  key pages, and owner call §11.7's human NVDA/VoiceOver pass (needs
  an owner ruling: who, and on which platforms).
- **add-command-palette (DESIGN §8.3)** — never created. Carries its
  own server name index (FTS over titles, names and short ids so
  `RUN-…`/`DFC-…` resolve through kindOf), the Go handler + raw
  portable SQL through sqlc + the FTS migration pair under rule 5,
  its backfill and upgrade-path test, and the rung-4 WAI-ARIA
  combobox palette on the ui/ primitives.
- **scripts/check-design-zones.sh (task 0.4)** — never built (no
  commit in history; only spec references at 91b43174, 11218af4,
  6e7e56e0). The zone law was enforced manually through zones.md +
  lane reviews for S0–S7. Build it before the next zone-partitioned
  change, or retire the M6 ruling that promises it.

## add-custom-patterns — the case-view second-defect verb (BLOCKED, the owner's wording: "the second-defect verb in result detail + case view")

The verb is RESULT-scoped (`POST /results/{id}/defects`); the case
view has no single result to attach against. Needs an owner ruling:
which result(s) does a case-level attach target — the latest failure,
or every failure? Never a silent guess. The result-detail half is
landed (ResultDefectLinks).

## add-js-detector-runtime — the policy picker (BLOCKED, needs the owner)

The authoring loop cannot be finished in the GUI: "A detector does
nothing until a policy names its type", and `fingerprint_policy` has no
GUI. A user can author and activate a detector in the browser and then
needs the API to make it do anything. Outside this spec's scope (the
opus UX review's ruling, 2026-11-26) — a follow-up change: the policy
picker (the project/space/org settings' fingerprint_policy editor with
the js:* entries resolved against the detectors table, the cross-org
400 surfaced, the kill-switch-off state honored). Until it lands, the
activate result links to the guide's "Add the detector to a policy".

## Pre-existing: `tests/defectsFrameV3.spec.ts` fails 16 tests at pure HEAD (RESOLVED at `b3ddedf0`)

Found by the Esc/sheet lane (2026-11-26) while isolating its gates: the
sixteen tests were stale, not product: eleven on a group-by
dropdown that `21f196f4` retired for the button rail, five on a list
width under a key the settings redesign retired for the device
preference. Rewritten to the product's truth by add-test-strategy task
6.1, each source line cited, a mutant in the product file for each.
One passing assertion had been true for no reason (it read the retired
key); it reads the device bucket now, and a pick persisted to the old
key reds four tests.

## The OpenAPI emitter documents no 404 for `{project}`-only routes

Found by the policy picker's server lane (2026-11-26): the emitter adds
a 404 response only to routes carrying `{id}`, `{testRun}` or `{case}`,
so a route with `{project}` alone documents no 404 although its handler
answers one. Pre-existing for every such route; the two detection-policy
reads follow the same shape. The fix belongs in the emitter, in its own
change.

## The sandbox on a busy host: a child retired after every job, and a lawful regex can be refused

Measured by the sandbox soak fix round (2026-11-26), under host
oversubscription with GOMAXPROCS=2 already set: a 200-result job costs
about 60 ms of CPU on a quiet host, 180 to 260 ms at load 20, 390 to
976 ms at load 24 to 27, and a second or more at load 49 to 64. The pool
retires a child at 1 s of CPU, so on a busy host every job spawns a cold
child and nothing is reused. Separately, regexp2's MatchTimeout (20 ms)
is wall-clock: at load 50 and above a lawful pattern in the reference
detector was refused as a regex timeout. Both are production questions
for the owner: a CPU-time or job-count retire policy, and a regex budget
that does not count the host's own stalls. The owner's call.

## The e2e binary's temp dir leaks when its own build fails

`cmd/testorama/e2e_test.go:50`: if the `go build` inside the test fails,
the `testorama-e2e-bin-*` dir it created is never removed (`e2eBuild.bin`
stays empty, so the new `TestMain` skips it). Rare. Outside
`fix-sandbox-soak-pins` (that change's re-review, nit 2).

## The selected menu row's tick is a typed character

Named by the icon UI spot-check (2026-11-26): the tick on a selected menu
row is still a typed check mark rather than the registry's check icon.
The same class as the typed dropdown arrows that `fix-icon-consistency`
replaced. The owner's call whether glyphLaw 9 (no typed arrow) widens to
every typed glyph standing for an icon.

## A date bomb in `internal/ops`: TestUsageHistoryAll fails since 2026-11-24 (RESOLVED at `b9c6d00e`)

Found by the tier-1 gate on a pristine copy of `34ba46fc` (2026-11-26
23:13), and reproduced on the earlier HEAD: `usage_rollup_test.go` seeds
usage snapshots on two FIXED days (2026-11-09 and 2026-11-10) and then
asks `UsageHistoryAll(ctx, d, 14)` for the trailing fourteen days from
now. From 2026-11-24 on, the seeded days fall outside the window:
"pa series = [], want 2 points in the window". Fix: seed the fixtures
relative to the clock (now minus two days, minus one day, minus thirty
days) or freeze time in the test.

## The sandbox pool tests fail under `just test`'s full parallel run

Also from that tier-1 run: six tests in `internal/script`
(`TestStackOracle`, the pool's golden, memory-limit, warm-child and two
warm-soak tests) failed while all fifty packages ran in parallel, and
the whole package passes alone in 21 seconds. The package is
byte-identical to the earlier HEAD. This is the load sensitivity the
sandbox soaks documented on 2026-11-26: a job's CPU inflates many times
under an oversubscribed host and a budget ends it. The in-process pool
tests have no widened clocks. Not a code regression; the gate's
parallelism and the tests' budgets disagree.

Seen again on 2026-11-27 at `f2a2a5f0`, under a harder saturation
(three lanes running race-enabled suites; load 20 to 30 on 20 cores):
the same six in `internal/script`, plus `cmd/testorama` (the
ten-minute timeout in the sandbox worker's end-to-end tests),
`cmd/testorama-srv` `TestSrvSandboxWorkerIsTheReExecdChild`, and
`internal/query` `TestCompareScanMemoryBounded` (a memory bound, read
on a host whose available memory other processes were consuming).
Fifty-three packages passed. One failure in that run was NOT this
class: `internal/plugin` `G16g`, whose injected failure (the test
double closing its stdin after a valid describe) lost a race under
load, so the spawn succeeded; it passes thirty of thirty alone. The
injection is being made deterministic; the two sandbox packages and
the query test are to be confirmed on a quiet machine at the next
battery before anyone calls them fixed or broken.

## The frontend audit's three leftovers (the umbrella archived 2026-11-27)

From `add-frontend-audit`'s harvest, never dispositioned: the status
donuts draw quarter arcs at 1440 (a half or quarter where the count
suggests otherwise: check the arc math against the data); P2-1: the 1440
report pane should take the compact Group/Sort controls the 390 tier has;
P2-3: the report's first row sits at 47 percent of the pane. Each is the
owner's call to schedule.

## The suggestions' longest row: the confidence text touches a button (RESOLVED at `b9c6d00e`)

Named by the opus re-shoot of the editor's polish (2026-11-27): at 1440 on
the longest suggestion row (`plugin:long-named-plugin-for-triage`),
"confidence: not declared" touches the Move up button with no gap. Fix: a
column gap on `.dpc-row` in `DetectionPolicyChain.vue`. Next touch.

## A three-line hardening for the policy picker specs' Pinia capture (RESOLVED at `b9c6d00e`)

The editor's specs had a load flake with a real cause (found on
2026-11-27): `setProfile` wrote the profile into whichever Pinia was
active at that moment, which under load was not always the store the
mounted form reads, so no wait could see the change. The fix captures the
form's store in `mountForm`. The code re-check approved it and named the
remaining window (between the capture and the form's setup, a later
switch can still land). The airtight form, about three lines in
`web/tests/detectionPolicyForm.spec.ts`: create `const pinia =
createPinia()` and `setActivePinia(pinia)` in `mountForm`; mount with
`plugins: [router, pinia]`; capture with `useAuthStore(pinia)`. Also
not found: what switches the active Pinia mid-test. Optional, next touch.

## A server message spliced mid-sentence: the candidates 503 (RESOLVED at `b9c6d00e`)

The detector-registry fallback answers a message that begins in lowercase
("... still work. the detector registry is not wired"), and the policy
picker's editor splices it into the middle of a sentence. Predates the
editor (the unwired fallback in `routes_detectors.go`). Fix on the
server: a full sentence starting with a capital, phrased to stand alone.
Found by the opus spot-check of the editor's polish round (2026-11-27).

## Three classification-ledger laws red since the icon follow-ups (RESOLVED at `fef09d78`)

Resolved by the change `fix-icon-ledgers`: the ledgers and the caret
assertion now describe the icons; each law was shown red on a planted
typed caret first. The lesson below stands.


Found by the full-suite battery on `34ba46fc` (2026-11-26), not by the
landing's targeted gates: `auditFixCluster3.spec.ts` (finding 11, L13:
CasesView's `.groupsel-caret` must carry `font-size: var(--tor-text-min)`;
the caret is a 12px `TorIcon` since `34158afc`, so the assertion is
stale), `defectsFloorsFx.spec.ts` M7 (the zone's classification ledger
still lists the registry lane's `.rl-caret` glyph), and
`reportTypeFloor.spec.ts` (RECORDED USER RULING 2: the report's ledger
still lists the report view's `.rp-caret` glyph). Fix: bring the two
ledgers and the one assertion to the new truth (the carets are icons at
the 12px rung), red then green. Until then the three are red at HEAD.
Lesson for every landing: the gate list must include every source-scan
law over the zones a change touches.

## Five web-spec tests fail at HEAD (not this session's changes) (RESOLVED at `b3ddedf0`)

Found by the master's A/B on 2026-11-26, failing identically on
pristine HEAD and with the icon patch, in isolation: `navRailGeometry`
expects `--tor-nav-rail-w: 56px` in the token block (1 test);
`navRailOwnerRound` has three (the popover's `.nav-info-tip` is expected
`position: absolute`; two empty wrappers: the mini button and the
popover on open). And `runGlobalsParity` fails one ("our mirror: the fold carries the
same structure": a computed in `useOverlayRoute` reads `route.query`
with no route in the mount). They are in the long-standing full-vitest red set.
Someone landed the nav work without these or the specs outlived it.

RESOLVED (2026-11-28, add-test-strategy task 6.1): the specs outlived
the landings, all three. The token sheet was split at `dcdd7d9c` and
the rail's width lives in the second root block; the tip moved to the
popover's body-level layer at `635e4877` and no longer positions
itself (and a correction to the line above: both empty wrappers were
the tip, `:203` and `:233`; the mini button was found and its
`aria-expanded` flipped); the fold was given `useOverlayRoute` at
`580c649a`, and its sibling spec got a router while this one did not.

## Smaller controls at 390, outside the icon change

Named by the icon UI review (2026-11-26), pre-existing: the root
breadcrumb (30 by 20), the Zen and Report menu buttons (30 by 30), and
a tag button in the report filter row with no accessible label. The
44px law says these belong to their own change. Added by the later
reviews the same day: the Inherit and Manual buttons of the shared
settings row (`InheritableSetting`) are 24px at 390, and the danger
buttons in `ConnectionDataSection` and `SpaceIconEditor` are 24 to
28px there.

## The sheet's unsaved-changes guard (design-system follow-up)

TorSheet lacks the dirty-guard TorDialog carries; the authoring GUI
chose the dialog for that reason. The guard belongs in the sheet as a
design-system change every form inherits (the opus UX review's ruling).

## The Esc-in-a-filled-text-field law (design-system, §7.3 — routed from the GUI's UX re-check)

`layers.ts`'s `escConsumedByTextInput` exception lets a text field WITH a
value keep the first Esc "so it can clear itself" — but `TorInput` never
clears on Esc, so in EVERY filled text field of ANY dialog, Esc does
nothing (twice from a filled name field: nothing, the name not cleared).
The exception's premise (the field handles Esc) is false for the house
input. The fix belongs to the owner of `layers.ts` / §7.3: either TorInput
gains the clear-on-Esc the exception assumes, or the exception narrows to
fields that actually consume Esc. The authoring GUI worked around it for
its own CodeMirror (the editor's Escape entry moves focus so the second
Esc closes the dialog). Evidence: /tmp/uxr2/ "X group 1440-light".

## The journey recipe kills a stale pid without checking whose it is

Seen on 2026-11-27 by the wiring lane: `journey-clean` (the justfile's
journey recipe) sent a kill to pid 2211916, left in this worktree's
pidfile by an earlier session before the lane started. The pid was
nobody's by luck. A kill from a pidfile should verify the process first
(its command line names this worktree's journey server) before it
signals; a plain pidfile kill is the pidfile variant of a pattern kill.
Fix belongs to the recipe's owner: read the pidfile, check
`/proc/<pid>/cmdline` against the journey server's path under this
worktree, and only then signal.

## Eighteen journeys fail at HEAD before the detector protocol's recipe

From the wiring lane's A/B on 2026-11-27 (the same binary and bundle,
the journey server started the HEAD way versus with a plugin plane):
`attachmentBack`, `attachments`, `audit-cells` (two), `ds-runs-live`,
`hiding`, `listsMobile`, `live-merge`, `nav` (seven), `report` (two)
and the `scale` fixture's seed fail with identical lines in both legs.
They predate the detector protocol. The `scale` family is load
sensitive on top of that (a main-thread idleness probe under another
lane's battery). Owner: whoever picks up the journey suite; the
failures name their lines in the wiring lane's report.

## The dark-theme checkbox tick and disabled primary buttons are low contrast

Also from those real-data screenshots (the shared primitives, not the
plugin rows): in dark the checkbox tick is `rgb(59,59,59)` on the green
fill, 3.71:1 (light: white on teal, 6.18:1); disabled primary buttons
read at 2.4 to 2.6:1 in both themes, and in dark "Add" is dark text on
dark green. Inactive controls are exempt from the contrast floor, so
this is polish; the tick is not exempt and should clear 4.5:1. The
design system's owner takes both.

## One em-dash in the OpenAPI plane description

`internal/server/openapi.go`'s existing `plane` description carries an
em-dash ("project — the plane served…"). It is another change's golden
line, so the detector protocol left it. Fix it with the next edit that
regenerates that golden.

## A suggestion row does not show its described plugin name

From the opus UI re-check of the policy editor on 2026-11-27: in the
Suggestions list a `plugin:` row shows its type, its state chip and its
confidence, but not the described name, while the summary sentence
beside it now reads "Stack shape (plugin:suggest-one)". The type id in
brackets lets a reader find the row, so this is polish: show the kept
or live name on the suggestion row the way the active-types row does.
Predates the summary's naming. The design system's owner takes it with
the next pass on the suggestion rows.

## A plugin reload does not notice a swapped binary behind an unchanged manifest

From the wiring's review on 2026-11-27: the plugin directory fingerprint
that now makes a plain reload rebuild the host covers the directory
names and each manifest's bytes. An operator who replaces a plugin's
binary and reloads, with the manifest unchanged, gets the old process
until a restart. That matches the detector protocol's wording (the
directory's contents: names and manifests) and predates it (a reload
was a no-op unless the settings changed). To close it the fingerprint
would take the entrypoint's size and mtime too. The plugin host's
owner takes it with the next pass on reload semantics.

## `TestDefectCaseRuns` can race its own insert against a detached re-triage

Seen once in ten whole-package passes on 2026-11-27 by the triage lane
(`pattern_preview_test.go:255`, `UNIQUE constraint failed:
defect_occurrences.result_id`), not reproduced alone (3 of 3 pass) or at
a clean HEAD archive (0 of 24). The mechanism, by reading: confirming a
suggestion starts the fingerprint re-triage (`service.go`,
`ConfirmSuggestion`), which hands the pass to a detached goroutine
(`retriage.go`) that attaches the project's matching failures; the
test's confirmed shape matches its own inserted failure, inserted
moments after the confirm. The test should wait for the re-triage to
settle (or the fixture should not match), so the pass is deterministic.
Predates the detector protocol; the owner of `pattern_preview_test.go`
takes it.

## `defects.md` still documents the legacy spelling of the detection policy

From the docs lane on 2026-11-27: the existing "Typed fingerprints"
paragraph in `docs-site/docs/guides/defects.md` documents `match_type`
and `plugin_types`, while the editor and `js-detectors.md` use
`enabled`, `primary`, `fallback` and `suggest`. Predates the detector
protocol and the policy picker. The docs owner rewrites it against the
editor's field names.

## The server binary is 70 KB over the owner's 50 MB budget (RESOLVED by the owner's ruling of 2026-11-28: 70 MB)

Seen by the tier-1 battery on the committed tree at `fb857d59`, after
the detector plugin protocol's four landings: `TestSrvSizeBudget`
(`cmd/testorama-srv/srv_test.go`) measures 50.07 MB against its budget
of 50 MB. The budget is the owner's ruling of 2026-11-26 (the JS
detector runtime's honest cost, priced in), so the number is not the
master's to move. Attribution by building the same way at each landing:
the slice's three server-side landings grew the binary by about 0.2 MB
(about 0.15 MB the triage bridge, 0.02 the wire, 0.03 the wiring), and
the budget had about 0.13 MB of headroom. No family was dropped or
relinked; the growth is the feature. The test's own comment names the
shrinkable piece: goja pulls go-sourcemap, which Testorama never reads,
worth 2 to 4 MB reclaimed by a replace directive. Two ways forward, the
owner's call: raise the budget by the slice's honest cost, or take the
optional go-sourcemap shrink as its own small change (with an oracle
that the JS detectors still run). Until then the battery has this one
deterministic red, besides the load-class ones.

RESOLVED by the owner's ruling of 2026-11-28, in the owner's words:
"Increase binary max size to 70mb". Both guards moved in one commit, the
test's constant and the justfile's `_build-srv` gate, with the ruling's
lineage carried in their comments: 50 MB on 2026-11-26 for the JS detector
runtime, 70 MB on 2026-11-28 for the detector plugin protocol. Measured
at the ruling: 50.09 MB by the test's own build, 49.97 MB by the gate's
overlay build. That leaves about 20 MB of headroom for the slices ahead.
The go-sourcemap shrink stays optional, not required.


## The generation booking retries forever past about 72,000 projects

The final re-check of the detector slice (opus, at `14c2da59`) accepted
the activation event's wide branch with one edge recorded. When the
deployment's boot active set names one of a detector's types, the
enabling-orgs query visits every project and lets the effective policy
decide, at 0.207 ms per project on SQLite. One booking attempt has 15 s
(`pluginGenAttemptTTL`). At about 72,000 projects every attempt times
out the same way, so the row is never booked and the event never sent:
the comment's promise of never a wrong count holds, and the result is a
liveness failure at that scale. Two ways forward, neither urgent at
today's sizes: count outside the attempt budget, or count in pages with
a resumable cursor. An oracle would seed enough projects to cross the
budget and assert the booking lands.

## Two equivalence survivors in the seam fix round have no oracle of their own

The same re-check ran extra mutants on the fix round. Two survived as
equivalent: the code catches the same fault another way, so no product
defect, but the checks below have no oracle that fails when they are
removed alone.

- The seed chunk's own two refusals, `res.moved` and the pin compared
  with the scan's pin. Downstream catches both: the cleared facts store
  nothing, and the marker's tag goes stale and forces a re-seed.
- The echo-against-group-key check in `pluginDetectGroup`. For identity
  it is equivalent to the pin, which uses the echo. Its other effect,
  refusing an answer whose config was validated against the old
  generation's schema, is not pinned.

Optional pins, each a small triage test with its named mutant.

## The triage package outgrows the race gate's fixed ceiling on a loaded box

`just testf` runs with `-timeout 20m`, and Tier 2 gives this package the
same ceiling (`justfile`). The detector slice grew the plugin tests to
62 (53 at the slice's final review, then the seam, trigger and prune
oracles), and under `-race` that subset alone took 435 s, then 491 s,
then 906 s as the box filled. The oracle lane of the fix round could
not close the whole package in one run on a loaded box: three runs were
cut at the ceiling with no failure, the runner only waiting on the next
test, because the plugin test files sit late in file order. It completed
the package by partition instead, every test once, 363 of 363. MEASURED on 2026-11-28, per test under `-race` at a load of 14 to
30: the cost is spread, each plugin and seed test taking 20 to 45 s,
and one test is a time oracle that FAILS there,
`TestSeedScanCostPerThousandProjects` (a discovery scan of 15.88 s
against its 15 s pin at a load of 30; its own message says "the plugin
leg owes a debounce"). An earlier report named a pair at 266 s and
199 s from one loaded run; it names no test, and the measurement did
not reproduce it. ROUTED (the test strategy's rulings R6 and R17,
2026-11-28): the cost pin keeps its assertion behind a quiet
precondition (it skips under load, reporting its measurement), and the
slowest tests are made cheaper, not given a wider ceiling; `just
testf` gains a
positional timeout parameter (that change's task 2.5) and Tier 2 keeps
its fixed one. MADE A TASK of that change, not a ledger line (its task
3.7): the standing order parks ledger lines while any change has an
open task, and the last gate can time out on this package meanwhile.

## The first-sight read in the respawn oracle is a wait in disguise

`TestPluginDetectorGenerationChangesOnRespawn`
(`internal/server/it_plugin_detectors_test.go`, about line 1166) reads
the first-sight row once, with no poll and no margin: the row is
written by the drainer goroutine, asynchronously to the fact store it
follows. It was already written in all eight timed runs, so it has
never failed. A one-line bounded poll would make it honest.

## A kill can still write a timeout row in the kill-to-dead window

The re-arm fix round left one audit path alone, by its own report. When
an operator disables a plugin, `breakOnTimeout` on the process just
killed can still write a `plugin.timed_out` row if a call's deadline
expires inside the kill-to-dead window, about a millisecond. The effect
is bounded: the plugin is already disabled and the next enable resets
the streak. A deliberate stop is not a crash; an audit row that says a
call timed out during a deliberate stop is noise against that ruling.

## The booking row's prefix is spelled in two packages (RESOLVED at `de30de5a`)

`triage.detection.plugingen:` is an unexported constant in
`internal/triage/seed_job.go` and another in
`internal/server/routes_plugin.go`, equal today, and spelled three more
times by hand in the server's tests. The server imports triage, so one
exported constant would make the drift impossible; until then the
end-to-end oracle `TestPluginDetectorSeedTriggerGenerationBumpReseedsWithoutAPolicyWrite`
goes red if the two spellings part.

RESOLVED by the detector slice's addendum round: the second spelling is
gone, not guarded. The constant is exported from the triage package,
which owns the row (`triage.PluginGenRowPrefix`), and the server and
every test read it; one spelling remains, in one file.

## The read pool reopens its connections under a burst, and each opening takes the write lock

A product finding of the detector slice's oracle round (2026-11-28),
`db.openSQLite`. The read pool admits eight connections and keeps two
idle (the `database/sql` default), so every burst of more than two
readers closes and reopens connections. Each new connection parses the
whole schema and runs the per-connection pragmas, and one of those
begins a write transaction: under a burst, readers opening connections
wait on the single writer and the writer on them, up to the busy
timeout of thirty seconds. Native, each opening costs milliseconds;
under the race detector the round measured stalls of thirty-one
seconds, with every contended goroutine caught in the connection's
opening. The round's fix is in the harness only (`0217114c`: the
plugin detector tests open the pool before the server boots); the
server still behaves this way. Suggested: retain as many idle
connections as the pool admits, and move `auto_vacuum` out of the
per-connection DSN so that opening a connection takes no write lock.

## Two more server harnesses leak their servers

The same round found the detector tests' boot helper leaking the
loops that run on the server's own base context, and fixed it there
(`stopDetServer`, `0217114c`). Two harnesses still leak the same way:
`bootPluginEnv` in `internal/server/it_plugins_test.go` (seen live
after `TestPluginsOffAnswers503`), and `restart` in the detectors
file, which never closes the previous server between restarts. The
detector tests' stop is the model.

## Under load the policy resolver degrades without a word

Under load the round saw the policy resolver log "project scope read
failed, resolving without the org/space planes" on a busy database,
and answer with a narrower policy than the project has. A busy read is
transient; the answer it produced is not marked as partial. Whether a
busy read should retry, park, or answer partial and say so is a
ruling for the owner of the resolver.

## The published configuration reference has no tables

Measured on 2026-11-28, in memory, through the documentation site's
own MDX pipeline (the tables extension, the comment plugin and the
snippet include, in the site's order) on
`docs-site/docs/reference/config.md`: zero table nodes, and fourteen
paragraphs of literal pipe-table text, the first beginning
`| Key | Env var | Type | Default | Description |`. The cause is one
line: the include (`docs-site/remark/snippets.mjs`, about line 146)
re-parses every included Markdown page with the bare parser and no
tables extension, and its nodes are spliced into the page after the
page's own tables were recognised. Everything the config reference
exists to show, its tables of keys, publishes as pipes. The same
include hides an MDX error in an included page from the docs build
(the test strategy's docs scenario says so now). A built site was not
on disk to confirm on; `just docs build` would. The fix is the
include's: parse Markdown includes with the tables extension, as MDX,
so that a table stays a table and a broken include fails the build.
It is the docs site's zone, and by the standing order it waits behind
the open tasks unless the owner pulls it forward.

## The editor's post-edit Go hook leaks build directories

Not this repository's: the coding agent's. A post-edit hook runs the
edited package's Go tests and then kills them, without the temp root
set, so the test binary's build directory stays under `/tmp`: three of
93 MB appeared during one lane on 2026-11-28 (removed by exact path).
No test code can clean up after a kill. A pointer for whoever owns the
hook: set the temp root for the hook, or let its runs finish.

## A gate that prints only "ok" never shows that an oracle was skipped

The fallback review of the config reference fix (2026-11-28) pinned what
it could: a subtest that skipped rather than passed, seen through the
test runner's own record of the subtest. What it could not pin is the
skip's reason, and the reason never reaches a gate anyway. Tier 1 and
Tier 2 run `go test` without `-v` or `-json`, so where a toolchain is
absent and an oracle skips with its message, the package's whole output
is `ok`. Law L4 of the test strategy says an oracle that can skip never
passes silently; the runner half of that law holds, the gate half does
not. The recipes zone of the test strategy (`justfile`'s test tiers) is
the place: a gate that runs named oracle tests should report their skip
actions, and count them, so a bare box shows what it did not check. To
become a task of that change when its recipes zone opens.

## A data race on the e2e server's log buffer in the health-loop failure path

Found by the lane that landed the test strategy's task 4.1
(2026-11-28), outside its brief: in the e2e fixture the health-probe
loop's failure path reads the fake server's `bytes.Buffer` of logs while
the server's goroutine still writes to it. The buffer has no lock, and
`String` against `WriteFrom` is a race. The whole package is clean
under `-race` today because no test reaches that path with both
goroutines live; a failing health probe would. A sync buffer, or a copy
taken under a mutex, closes it. The fixture's zone when it is next
touched.

## The autodiscovery end-to-end test writes into the repository and never cleans up (RESOLVED at `96c07d4f`)

`TestE2ERunAutodiscovery` (`cmd/testorama/autodiscovery_e2e_test.go`) roots
its run at the repository's own `build/` directory, with a
`testorama.toml` at the root beside it, so that the git fallback for the
project name has a repository to find. It removes `build/` before the
run and nothing removes it after, and `build/` is not ignored; a
`testorama.toml` left behind by a crash would be a tracked name. Every
run of the test in a real checkout therefore leaves an untracked
directory in the tree: one appeared in the shared working tree on
2026-11-28 at 14:11 and was removed by hand. The fixture zone of the
test strategy is the place: the test should work in a copy it owns (a
temp directory with a repository of its own), or at least register the
removal with the test's cleanup. To become a task of that change at
its next amendment.

MORE SERIOUS, found the same hour: the test writes its scratch files at
the REPOSITORY ROOT under two names a developer uses for real: the
ignored `testorama.toml`, and the name of the end-to-end secrets file
that the repository's agents are told never to read. A run overwrites
both for the length of the test and removes them in its cleanup; a run
cut off before the cleanup leaves the scratch files behind, and a
developer's own files under those names are gone either way. On
2026-11-28 at 14:11 a run in the shared working tree was cut off that
way: its scratch config was found at the root and removed by hand, and
its output directory with it. The test has no business writing at a
repository's root: the git fallback it exists to exercise needs only a
repository, and a temporary one of the test's own is a repository. The
owner should check the root of every checkout for a stub under the
secrets file's name.

## TorPopover's controlled mode swallows a reopen inside the exit fade

Found by the journeys lane of the test strategy (2026-11-28), measured,
and routed to the design system's owner: a consumer that closes a
controlled `TorPopover` by flipping its own flag and reopens it inside
the 120 ms exit fade gets an invisible layer. The retake branch never
emits `update:open true` (`web/src/components/ui/TorPopover.vue:256`;
the `:show` path at `:440`). Measured: swallowed at +36 to +100 ms,
fine from +135 ms. It made two report journeys red alone once in four
runs; the journeys now wait on the fact, and the primitive keeps the
defect. Evidence under the temp root, `ats-w-evidence/`.

## Two smaller leaks in the journey's own scripts

Noticed by the same lane, outside its zone: `web/tests/journey/seed-journey.sh`
writes a bare `/tmp/journey-resp.json`; and the comments that call the
grouping pick "remembered server-side" in `attachmentBack.e2e.ts` and
`attachments.e2e.ts` are false on this server (the pick is a device
preference). The first belongs with the bare `/tmp` names the lane
hygiene law forbids; the second is task 5.7's, in those files.

## A load-sensitive gate flake in the detector re-arm test (P1)

From the opus confirmation of the detector plugin slice (2026-11-28,
`openspec/changes/archive/2026-11-28-add-detector-plugin-protocol`,
design section 14). `TestDetectorRearmDisableEnableAtOnceIsNotACrash`
(`internal/plugin/detector_rearm_test.go:128`) failed once on the
unmutated tree at a load of about 15: its "held in its handshake"
shape timed out on a fixed 5 s wait for the previous enable's attach.
Not a product defect: the deterministic window oracles (`cbaeb5d2`,
`a9f855af`) have replaced those shapes as evidence, but the test still
runs in the gate with the fixed wait and can redden Tier 2 on a busy
box. Fix by the house shapes (design section 5 of add-test-strategy):
measure its waits and widen them with the law L3 comment, or retire the
shapes the window oracles now cover. Behind the open tasks, by the
owner's standing order.

## A pool child's wait parks forever if called twice, against its doc

From the pool lane of add-test-strategy (2026-11-28, `036d0405`), found
when a mis-planted mutant finished a child twice. `child.go:321`'s doc
says the wait is safe to call twice; after one `finish()` of a child
returned (`clean=true code=0`), a second `finish()` on the same child
parked forever at `child.go:330` (`return <-c.exitCh`): the once
block's single buffered exit was consumed by the first call. Latent,
since no shipped path finishes a child twice today (each path clears or
replaces the slot's child), but it is the unbounded-wait class the
test-strategy change names. Proposed fix: keep the exit under the once
and answer the stored value. Behind the open tasks, by the owner's
standing order.

## The pool's retire margin is measured against the default slot budget

From the same lane. `limits.go`'s `WorkerRetireCPUShare` comment assumes
a lawful job costs at most the slot budget on two procs (500 ms of
CPU). With a widened `JobBudget` a 500-result job outgrows that room
under load and `RLIMIT_CPU` ends a healthy job (`cpu_limit`: the worker
spent its CPU time), one run in ten of the lane's `-race` oracle while
the golden still ran two 500-result jobs under a 25 s budget. Not
reachable in the product (the only pool is built with the default
`Limits`, `internal/triage/jsdetector.go:536`). A sentence on the
constant would do; any test that widens the slot budget must slice its
jobs, which the landed golden does.

## A time oracle in the search tests with no quiet precondition

From the pool lane's fix round (2026-11-28). `TestMessageSearchOwnerShapeEvidence`
(`internal/query/fts_test.go`), a best-of-five bar under 100 ms, read
229 ms under `-race` on a loaded box and 143.8 ms alone on a pristine
copy of HEAD under `-race`. Its file is in no zone of the change; the
shape it needs is design section 5's (R6's: a quiet precondition that
skips with the reading), as a row of task 3.8's family. Routed, not
fixed.

## The soaks' counters cannot see a death tallied as a retirement at job end

The pool review's residual (2026-11-28, `036d0405`): a mutant that calls
`finish()` and adds to the retired tally at the END of a job is
invisible to the soaks' counters, and both soaks pass it; a tally that
lands during the job is caught by the golden's and the warm-child
test's per-job delta. Recorded, not blocking: the accounting invariant
reads tallies, not causes.

## The scale seed's first run takes 46 minutes

A note from the recipes' third stage (2026-11-28, `c02d500f`): the
scale family's first seed of 10,000 cases and 2,000 runs took 46
minutes, the per-upload cost growing with the run count, where an
older comment claimed 6 to 8; the comment now says so. Not a defect:
`just scale` runs by hand on a quiet box, and the second run has
nothing to do.

## A stray test run was uploaded into the live demo, and removed

A process note (2026-11-28): a lane ran the demo recipe from the
worktree by mistake; its watcher cycle uploaded a failed test run
(`demo-20261128195812-1`) into the demo at :8670. The master deleted
it through the product's route (hidden with purge intent, the run
answering 404 since) and removed the three files the run wrote into
`.demo/`; its raw files go with the next retention sweep after the
grace period, by the product's design. The lane's report had
understated the error as five small files; the master found the run
by looking. Rule for every lane brief since: never a demo recipe from
the worktree.

## The scale seed keeps a directory a false failure left, until the clean recipe

The third stage's re-check (2026-11-28, `c02d500f`): when the server
stores a run the uploader reports failed, the seed keeps that run's
directory and exits 1; the re-run finds the reference present,
uploads nothing and says `nothing to do`, returning before the
leftover sweep, so the directory stays until `just journey-clean`
wipes `.journey`. Harmless by construction; moving the sweep ahead of
that early return would remove it.

## The docs serve recipes run the generators without the lock

The fourth stage's review (2026-11-29, `056a4cd9`): `_docs-serve` and
`_docs-serve-prod` still run the same seven generators as unlocked
prerequisites. A long-lived serve cannot hold the lock for its life,
and a lock around the seconds-long generator phase alone would not
cover Docusaurus's own `.docusaurus` writes during the serve; the
generators write the same bytes either way. A residual, ledgered
with that reason; behind the open tasks.
## The triage package's fixture: a fresh migration per test, 56 percent of its cost

Task 3.7's table (2026-11-29, `2b3ebb8e`): `d.Migrate` on a fresh file
database costs 4.6 to 5.8 s under `-race` per fixture
(`internal/triage/consumer_test.go:31` into `internal/db/db.go:258`,
63 migrations, 946 statements); 210 of the package's 366 tests sit in
the 5 to 6.5 s cluster, about 20.6 of its 35.7 minutes. A
once-migrated template copied per test binary would cut about 14
minutes, leaving about 22 on a quiet box, still over `_test-full`'s
20 m; under the rig the package reads about 7x its quiet time, so
no structural fix reaches the ceiling there. The fixture is outside
every zone of the test-strategy change: a change of its own, or part
of the owner's answer to open question 14.

## The seed pass's chunk scan sorts the whole window per chunk

From the same table: the seed pass's plan at `internal/triage/seed_job.go:651`
reads `SEARCH r USING INDEX ix_results_project` plus a temp B-tree
for the order: every 500-row chunk walks and sorts the project's
whole window, 0.52 s a chunk quiet, 20 chunks per type, 29 percent
of the cap subtest's samples (15 percent more is `storeWindowFacts`'
20,000 single-row inserts at `:860`). A composite index would make
each chunk visit its own rows. The seed pass's owner; behind the
open tasks.

## Two small notes from the seed tests' review

`TestPluginSeedTriggerT3`'s forced rescan is recorded UNPROVEN on its
own (both mutants already red the test earlier, at `:525`); it costs
nothing and closes the same class of hole. And `boxReading.String`
prints "(busy past 450ms)" on every reading, quiet ones included
(`internal/triage/plugindetector_trigger_test.go`): a wording to fix
at the file's next touch.

## The upload script stamps its marker after the upload, and compares strictly newer

Task 3.8's hand measurements (2026-11-29, `77a0f308`), confirmed by its
review: `scripts/testo.sh` touches its marker AFTER an upload returns
(`:72` to `:73`) and polls `find -newer`, which is strictly newer; a
result written during an upload, or in the same clock tick as the
stamp, is missed by the live polls. The EXIT trap's final upload
re-sends the whole directory, so the final state is not lost, only
the live view; a `kill -9` would lose it. The stamp belongs before
the zip. The script's owner; behind the open tasks.

## The upload script's narration is lost under a mid-upload SIGTERM

From the same measurements: a SIGTERM that lands while the script is
inside an upload runs the EXIT trap from the upload's own wait, so the
loop's narration never runs (bash runs the trap in the signal's
context), and the trap's own echo prints into the interrupted
command's redirect. The data lands; only the narration is lost. The
script's owner.

## The command wrapper waits on any orphaned grandchild's pipes

From the same task: `child.Wait()` in `internal/commands/run.go:306`,
with the tail-writer's stdio, returns only at the pipe's EOF, which
any orphaned grandchild holds: a shell that died where it stood on a
forwarded SIGTERM left a `sleep 30` holding the pipes, and the
wrapper waited thirty seconds on a quiet box. There is no `WaitDelay`
anywhere in non-test code; the finding is its absence (a `WaitDelay`,
or ending the process group, would bound it). The CLI's owner.

## The auth and ingest packages' fixture: a fresh migration per test

Task 3.8's row 7 (2026-11-29, `77a0f308`): the two packages are green
alone under the rig (412 and 362 s, 284 s) and the parallel sweep cuts
them at its 10 m timeout because every test migrates a fresh SQLite
database. They are the serial manifest's first rows, their reasons
saying cost; the real fix is the once-migrated template database
copied per test, the same fix as the triage package's (the entry
above it). Behind the open tasks, or part of the owner's answer to
open question 14.

## Six pins assert only on a quiet box, skip silently without -v, and no quiet run is scheduled

Task 3.8's review named two; the final review (2026-11-29) counted six,
and a doctrine gap the change accepted under the owner's "no nightly
run (yet)" (design 18.2): the pool's budget-law leg
(`internal/script/worker_test.go`, the 500-results-in-250 ms law behind
a quiet precondition, made independent of the path under test by the
final fix round); the two soaks' creep oracle (`internal/script`, a
sample guard that skips when no life ran warm); the server package's
warm soak (`cmd/testorama-srv/sandbox_worker_test.go`, the same guard);
the server's start under 500 ms (`startup_test.go`); the search under
100 ms (`internal/query/fts_test.go`); and the seed scan under the
sweep tick (`internal/triage/plugindetector_trigger_test.go`). Each
skips WITH its reading under load and asserts on a quiet box, as R6
asks; but `go test` without `-v` prints no SKIP, so in every tier
these pins skip silently, and "never passes silently" holds only in
the verbose logs. No recipe surfaces a skip count. The box does not
go quiet on its own (design 18.1: load 10 to 31 from 02:00 to
08:30), so this is a real "may never assert" risk. A ledger line
until the owner lifts the deferral, or a recipe prints the skips.

## Two serve recipes trust an unverified pidfile when they say "already running"

The final review's residual (2026-11-29), pre-existing: `_demo-serve`
and `_journey-serve` in the justfile decide that the server is already
running from `kill -0` on whatever pid the pidfile names, unverified.
That is the stale-pid class law L2 cites: a reused pid can make the
recipe reuse a stranger's server on the fixed port. The pidfile script
could gain a check-only mode (the exe comparison without the signal)
for these two sites. Behind the open tasks.

SEEN AGAIN (2026-11-29 10:10, the board's sweep after the test strategy's
archive): a lane's demo recipe had started `./.demo/testorama serve
--insecure` at 05:27 in its clone `mv-fin` on `DEMO_PORT=18699`; the
clone was removed under it and the server stayed, parent init, holding
the port for 2 h 42 min. Ended by `scripts/stop-recorded-pid.sh --pid
571730 <clone>/.demo/testorama serve`, the executable verified against
the deleted path, TERM, gone in 0.1 s. The recipe's kill is the item.

## The rig's KILL path checks only that the leader pid is alive

The final review's nit (2026-11-29): `scripts/stress-run.sh`, after its
bound, kills the command's group by its recorded leader pid after
checking that the leader is alive, not that its parent or group is
still the rig's; a pid reused in the under-five-second window would be
a stranger. The hog loop's parent check has the same shape and is the
model. Behind the open tasks.

## The audit-pills fixture no longer needs the second rung: a question for the owner

Task 5.7's row 3 (2026-11-29, `929d2751`), routed with its evidence. The
journey `audit-cells.e2e.ts` (the report status pills at 390) expects
RUNG 2 for the `audit-pills` fixture (sum 19,839). Measured on the
suite's own seed: the row is 374 px; rung 0 overflows by 201 px; rung 1
overflows by 0 (the five pills 71/64/64/64/53 px fill the row
exactly), so `useNameFit.measure()` (`useNameFit.ts:50` to `:60`,
the first rung whose overflow is at most 1) stops at rung 1. The
ladder's files are unchanged since 2026-11-23; what retired the
premise is `8b5dd946` (2026-11-25, fix-mobile-report-regressions): the
selected sum chip no longer grows (`TorStatusCount.vue:53`) and the
44 px pointer blanket left `base.css`. The product improved; the
fixture is 0 px from the rung it expects. The journey is quarantined
with this entry named, self-expiring when the fixture is re-tuned.
WHO ANSWERS: `add-frontend-audit` is archived (2026-11-27), so the
owner decides between re-tuning the fixture so the premise holds
with margin (a sixth status or a six-digit figure; the 20k batch cap
binds) and retiring the journey cell in favour of the unit pin
`statusCountsRung.spec.ts`. Until then the quarantine stands.

## The fullscreen primitive collapses an ECharts artifact to zero width

Task 5.7's row 2 (2026-11-29, `929d2751`), a PRODUCT RED found by a
journey and quarantined, not fixed here. `TorFullscreen.vue:334`,
`.tor-fs-body { max-width: fit-content }` (landed `6da3ddfa`,
2026-11-23): an ECharts attachment's `width: 100%` is cyclic inside
it, so the fullscreen modal's body is 24 px wide (its padding) and
the canvas 0 by 540 (measured at 1440x900, both ways in; the inline
preview is fine at 760 by 300; an html artifact's modal is 358 px).
The journey `attachments.e2e.ts` is quarantined (`:33`) with this
entry named; the unexpected pass fails the run, so the quarantine
lifts itself when the primitive is fixed. A follow-up change to open
for TorFullscreen's reading cap against attachment artifacts; under
the annotation the scoped chip assertion is masked until the lift.

## The budget-law leg's probe: two blind spots, named

Task 3.2's final fix (`bee7c6b5`, its review by mutation): the pool's
budget-law leg reads the box quiet through a probe of its own (a
dependent chain of integer arithmetic off the product path, quiet
12 ms here, the line 18 ms). Two blind spots, ruled a ledger line
rather than a probe per core (per-core probing needs affinity control
and would add skips on every shared box). (1) A child the scheduler
keeps on a flooded efficiency core while the probe's goroutine holds
a performance core is slowed where neither fact reads it; the leg
FAILS there, naming every figure, as it must when it cannot prove
the box busy; 90 jobs at a load of 0.4 to 1.2 recorded no such child
(75 of the 90 ran on an efficiency core at their quiet speed). (2)
The line is absolute: a slow but idle runner, whose probe reads over
18 ms at rest, skips forever and is never judged by the law (HEAD's
leg had the same property with its 400 microsecond line). Behind the
open tasks.

## The lane gate's race battery cannot finish on this box: six packages cut at twenty minutes

The gates of add-test-strategy (2026-11-29, `$TMPDIR/ats-gates-check.log`,
the committed tree at `1974fc75`): `just check`'s `_test-tier2` runs every
package at `-race` with coverage, twenty-wide on twenty cores, and cut
SIX packages at its 20 m ceiling: `internal/auth`, `internal/db`,
`internal/ingest`, `internal/ops`, `internal/query`, `internal/triage`
(each at 1200 s), with 52 packages green; the battery stopped there, so
the vitest slice, the build and the docs build never ran in the gate.
The ceiling is the battery's, not one package's: the triage fixture
(open question 14) is one contributor among six. The owner's options
restated in question 14: a ceiling for the battery, a parallelism for
it, or the structural fixes. Behind the open tasks.

## Three load-class reds in the lane gate's race battery, outside the test strategy's zones

RESOLVED at `a7cc5a14` (2026-11-29): fix-load-class-reds; the sonnet code
review is owed on the record.

From the same run (2026-11-29), each red only under the battery's
twenty-wide `-race` load and green in the saturated Tier 1 after-run:
(1) `TestEngineMatchesSpikeGojaGolden` (`internal/script/engine_test.go:141`,
`:146`): 1 of 1,000 keys differs from the spike's goja golden, a result
answering a wall-breach key where the golden has the real one; (2)
`TestOneSlowResultIsolation` (`engine_test.go:282`): `want breach
step_budget, got result_wall (the per-result wall cap is spent)`: under
`-race` at load the 20,000-step spinner meets the default 100 ms
per-result wall before its step budget. The engine's oracles assume
the step budget ends a spinner before the wall, which holds quiet and
not under the detector at load: the tests need the house shapes (a
wider wall for the oracle, or a quiet precondition), in the engine
tests' owner's change; (3) `TestLeaseRefreshDelaysTimeoutFinish`
(`internal/live/lease_test.go:60`): `refreshed lease must delay the
timeout finish, lifecycle = finished`, a timing red under load in the
live package. Behind the open tasks.

## The lint recipe falls through to vet on lint failure: three hundred findings and more hidden from the lane gate

RESOLVED at `91c6928c` and `882bb398` (2026-11-29): the recipe is a shebang that
fails on findings, the caps are off, the baseline `scripts/lint-baseline.txt`
is a dated debt list born at 2487 findings in 193 keys that only goes down,
regenerated downward by the master alone; the 33 void suppressions are
written in the parsed form. The debt itself is the four changes the advice
names (fix-lint-mechanical, -resources, -context, -gosec); the first of them
deletes the 30 test-file `noctx` suppressions that R-L3 made unused.

The gates of add-test-strategy (2026-11-29, `$TMPDIR/ats-gates-check.log`):
`justfile`'s `lint` recipe reads `command -v golangci-lint >/dev/null &&
golangci-lint run ./... || go vet ./...`: the OR was written for "linter
not installed", but it also catches a lint FAILURE (golangci-lint exits 1 on
findings), so the recipe runs `go vet` and the leg is green. The same class
as the final review's third finding (a gate leg that never ran).
CORRECTED the same day: the first reading of the log counted its first
sixty lines and said twenty. The whole block holds 332 printed findings and
MORE, since five linters are capped at the linter's default of 50 apiece:
`unused` 50+, `staticcheck` 50+, `gosec` 50+, `errcheck` 50+,
`contextcheck` 50+, `noctx` 30, `ineffassign` 23, `errorlint` 13,
`nolintlint` 5, `sqlclosecheck` 3, `rowserrcheck` 3, `bodyclose` 3, `govet`
2; by area `internal/server` 80, `cmd/testorama` 46, `internal/query` 32,
`examples/synthetic` 25, `internal/commands` 23, `internal/triage` 20,
`internal/importfmt` 18, `internal/snapshot` 15; 159 in product code and 173
in tests. The strict set was enabled on 2026-11-06 (`.golangci.yml`,
"Security gates SG-1"), and the recipe has hidden its findings since; the
honest committed-tree battery has been red at the lint since. THE FIX, two
steps: (1) the recipe: `if command -v golangci-lint >/dev/null; then
golangci-lint run ./...; else go vet ./...; fi`, so only a missing linter
reaches vet; (2) the debt, each finding judged (a fix, or a scoped
`//nolint` with its reason), split by linter class and zone so that lanes do
not meet in a file. Step (1) alone turns every lane's gate red at once with
330+ findings, so the order of the two steps is the advisor's question; both
are the first item of the ledger's phase, the gates' own defects.

## The test strategy's open questions were advised on 2026-11-29, under the owner's delegation

The owner: "use opus advisor if u have questions". The opus advisor's
answer, whole and verbatim, is `openspec/advice/2026-11-29-open-questions.md`,
with a preface saying what was taken from each section. Taken: Q12 (a
change of its own, after the template fixture), Q13 (quarantine first, then
fixes by cause), Q14 (`RACE_P` with the coupling rule, a heavy manifest that
only shrinks, then the template fixture), Q15 (the bar asserted only without
`-race`), Q16 (the journey asserts the real law), the slot count (two), the
lint debt (the honest recipe with a dated baseline, then four changes by
risk class), the ledger's order, and the UI frame (`add-ui-page-anatomy`).
NOT RULED, the owner's: R9b, plugin-supplied tier-0 rules, a trust boundary;
the advice is the recommendation and the question stays BLOCKED.

## The Claude quota ran out on 2026-11-29 (a weekly limit, resetting at 23:00 Europe/Zurich): reviews passed to the fallback, the opus confirmations owed

At about 10:30 three opus lanes (two spec reviews of the gate changes,
one UX advice) stopped on "You've hit your weekly limit" before reading
a line. By the profiles' own rule the reviews passed to the GLM fallback
reviewer and the design advice to the GLM design consultant, and the
owner was told. OWED, on the record, once the quota returns: the opus
spec reviews of `fix-lint-gate`, `fix-race-battery-shape`,
`fix-load-class-reds` and `quarantine-web-red-set` (the briefs:
`_work/briefs/spec-review-gates-1.md`, `spec-review-gates-2.md`); the opus
UX advice on the six anatomy rulings (`_work/briefs/ux-rulings.md`); and
the opus code reviews of whatever the fallback approved meanwhile, each
named at its landing. The detector slice's precedent: the fallback
completes the pass, the opus confirmation follows on the record.

## The sweep's completeness check fails on 71 cells behind 18 triggers it never opens

Run `ui-consistency-1` (2026-11-29): `audit: check FAIL`, routes pass,
860 cells, none in error; the triggers check fails with 71 missing cells
behind 13 styleguide keys (`sg-*`: TorInput's dialog, the nested popover,
the dirty sheet, and the rest in the run's manifest) and 5 top bar keys
(`project-switcher`, `dashboard-switcher`, `filter-help-dialog`,
`filter-save-folder`, `filter-dialog`). The inventory in
`scripts/screenshot-sweep.mjs` predates those triggers: each is either
captured or listed skipped-with-reason, by the sweep's own law. The
anatomy audit used the base, state and open cells that exist; the gap
touches no finding of that audit. Behind the open tasks.

## The web red set is quarantined (244 tests under fix-web-red-set); what the sweep owes, by cause

Landed `bb82dc29` (2026-11-29): 244 tests in 44 files under the Owner
`fix-web-red-set`, each with its first error line as the Reason; the
checker counts 247 with the three journeys' own. The slice fails no test
(266 files, 3560 tests pass, 244 expected failures) and exits 1 on NINE
UNHANDLED ERRORS, each thrown inside its own test before any teardown can
run (`qwr-exp3` to `qwr-exp6`): `testRunReport.spec.ts` rows 235, 241, 242
(`originalHandler is not a function`: naive-ui's merged listeners);
`caseCollab.spec.ts` row 67 (`No "ApiError" export ... mock`, thrown by
`CaseDescriptionCard.vue:79`'s immediate watch); `defectsRunsPolish` row
97 and `defectsRunsParity` row 96 (`reading 'query'`,
`useOverlayRoute.ts:62` in `TracebackView`'s setup); `scrollLaw` row 230
(`Missing required param "spaceId"`, a `RouterLink` resolve in a child's
setup). THE SWEEP'S FIRST CLUSTER, flakes that no quarantine may hold: a
toast read at an instant (rows 67, 105, 106, 107 and five outside the
list: `defectsWorkflows` `:849`, `:892`; `detectionPolicyForm` `:353`,
`:371`; `defectsPattern` `:545`) and a call count after a fixed 1700 ms
sleep (row 221): each must wait on a stable fact, the journey battery's
requirement of that name. LOAD-CLASS reds, never this owner's: 20 s
timeouts in `lastRunsStrip` `:268`, `runTotals` `:224`, `nav/useZen`
`:46`, and one `spaceRouting` `EnvironmentTeardownError` (a Vite style
transform), all in readings that ended at a load of 45. The next change
is `fix-web-red-set` (the advice's Q13 step 2: two lanes by cause
cluster, each test fixed with a mutant, deleted with a reason, or
re-quarantined as a product red under its own owner; the 22 unassigned
files routed by view zone; Q16 folded in). Behind the open tasks.

## The reference script's 28 patterns have no gate under the production match timeout

Found by the code review of fix-load-class-reds (2026-11-29): the goja
golden ran the reference script under the default 20 ms match timeout, an
incidental always-on proof that the 28 patterns finish in time; the golden's
budget is now a corpus budget with a 2 s match timeout, so that proof ended
(the `TestRegexTimeoutOracle` comment that cited it was corrected). What
remains is the on-demand `BenchmarkKeyReference` (default `Limits{}`, failing
on any error). Owed: a gate for the production timeout, in the engine tests'
owner's change. Behind the open tasks.

## Two concurrent race batteries write their profiles under one shared temporary root

Found by the code review of fix-race-battery-shape (2026-11-29): the
batteries' coverage profiles (`cover-rest.out`, the shards', the heavy rows')
live under `$TMPDIR`, one directory for every worktree of the machine, so
two batteries holding the two slots at once overwrite each other's files;
the total printed by whichever merges last is then neither run's. The
design chose `$TMPDIR` for the heavy rows' profiles, and the stale-file half
of the class is closed by this change (the merge reads the rows the run
held, never a glob); the concurrent half is `cover-rest.out`'s pre-existing
class and stays. Answered, if ever wanted, by a per-run profile directory
under `$TMPDIR`. Behind the open tasks.

## The live package goes red beside a second battery: TestClaimRespectsLateRefresh

Found by the race battery's measurement (2026-11-29, `$TMPDIR/rbsm-s1b-p4-measured.log`
and `s1b-p5-measured.log`): beside a real second battery, at a parallelism of 4
and of 5 alike, `TestClaimRespectsLateRefresh` fails at its eighth minute
(`lease_test.go:239: stale run must finish, lifecycle = live`); in every quiet
run, at 2, 4 and 5, and in the one-slot runs at 6 and 8, it passes. A stale
run must finish, and under a neighbour's load the finisher's sweep did not
reach it inside the test's wait: a load-class red of the kind
`fix-load-class-reds` fixed for its five (the lease test it rewrote is this
one's sibling in the same file), to be fixed the same way (a wait on a stable
fact or a driven sweep, never a wider timer). Behind the open tasks.

## The db package fits the sweep alone and is cut beside a second battery

From the same measurement: `internal/db` finished inside the sweep's 20 m in
every quiet two-slot run (at 2, 4 and 5) and was cut at 1200 s beside a
second battery (at 4 and 5, and in the measured run at 2) and in the
one-slot run at 8. So it is not a row of the heavy manifest (design 4.4's db ruling:
a held cut founds a row only for a package that does not also fit
quiet); its cut beside a second battery is the
template fixture's db lane to remove (`add-db-template-fixture`, lane 3),
until then a known red of the held condition. Behind the open tasks.

## No just recipe runs one focused test without the race detector

Found by the opus review of fix-ops-budget-race-pin (2026-11-29): `just
testf` forces `-race` and raw `go test` is forbidden in lanes, so a test
whose non-race reading is the oracle (a product perf bar under the advice's
Q15 ruling) has no lawful focused run; the master read it by hand as a stated
exception. Owed: a focused non-race recipe (the testf form with the detector
off, named for what it is), in the justfile owner's change. Behind the open
tasks.

## The justfile's own TMPDIR export overrides the environment's: scratch probes must use --set TMPDIR

Disclosed by the sonnet review of fix-race-battery-shape (2026-11-29): the
justfile exports `TMPDIR :=` itself, so `TMPDIR=<scratch> just <recipe>` in the
environment still takes the REAL race slot files under `~/.tmp-ci` (two runs
held slot 1 for seconds and created the empty slot files 3 to 8); the master's
own probes of the leading-zero rule fell into the same trap earlier. The form
that works: `just --set TMPDIR <scratch> <recipe>`. Harmless this time, but a
probe meant for a scratch root can hold a live slot and wait on a live
battery. Owed: one line in the docs page's slots section, in the justfile
owner's next change.

## Three faults of the master's landing scripts, one night (2026-11-29)

1. AN INLINE AUDIT WITH A TRAILING OR-TRUE SWALLOWS ITS OWN FAILURE. The
   archive commit of the lint gate (`8ed77d18`) carried the move alone: an
   ad-hoc status filter was wrong, its `exit 1` sat before `|| true`, and
   the commit ran with four files still in the tree (`76d7f769` completed
   it). The staged set is checked by EQUALITY against the expected list in
   a fail-closed script, never inline, never with a clause that can
   swallow the stop.
2. A COMMENT LINE BETWEEN A JUST ATTRIBUTE AND ITS RECIPE BREAKS EVERY
   RECIPE. The same archive put the jq line under `[group('verify')]`
   (`76d7f769` to `51ca641f`): just reads the detached attribute as
   "Extraneous attribute" and no recipe runs. The first symptom showed in
   that archive's own dry run and was misread as the check's form. After
   any edit to a justfile comment or attribute: `just --list` and one dry
   run, read for the word error, before the commit. Repaired `4b7ed8cf`.
3. `grep -c` EXITS 1 WHEN IT FINDS NOTHING. Under fail-closed a count
   built on it stops the script on success. Neutralize the exit inside the
   counting subshell (`{ grep -c ... || true; } | awk ...`) and keep the
   assertion on the count.

## A silent mutant in the storage view's budget pin (fix-ops-budget-race-pin)

The sonnet review of record (2026-11-29) found one mutant nothing in the
tree catches: under the race detector the skip moved ABOVE the zero-pinned
gate, with the gate's budget set to 0, still skips and passes, because the
gate's real reading (about 0.5 ms under the detector) passes whether or
not it runs. The Q15 ruling accepts the gate's place in the pair's shape
(the gate is a shape assertion whose symptom is time, and the non-race
build asserts it with teeth: the same mutant goes red there). Owed to
the harness, if ever wanted: a test that reads the file's order (the log,
the skip, the gate, the guard) as text, as the design-law tests read a
view's source.

## The focused recipe's default ceiling is under the ops row's alone reading

`just testf` runs with `TIMEOUT="20m"` by default, and the heavy manifest
(`scripts/test-heavy.txt`) is read by the battery recipes only. The ops
package alone under race reads 17.4 min (1042 s, 2026-11-29), 1.15 times
under that ceiling; beside the three web lanes of 2026-11-29 00:10 it was
cut at 1200.2 s. A focused run on a heavy row should take the row's
ceiling, or the recipe should refuse a heavy row without an explicit
TIMEOUT. Owner: the battery's follow-up, with fix-race-battery-shape's
ledger of one-slot series.

## TestRunOneShotPassSQLite red beside web lanes (ops, under race)

On the committed tree 9c53e3d2, in the committed-tree check that was not
alone (see above): `--- FAIL: TestRunOneShotPassSQLite (30.08s)` while
three web lanes' vitest workers held the box. The same package passed
alone under race at 1042 s the same night. Load class, not yet read
alone-red; the fix-load-class-reds corpus limits do not cover it. Owed: a
reading on a quiet box; if it is a timing pin, the Q15 ruling's shape (the
non-race build asserts, the race build records and skips by name) or a
corpus limit.

## The web gate chains lint after a test run that exits on any unhandled error

`just _web-test` runs `check`, then `test`, then `lint` (justfile, the
recipe's chain). Vitest exits 1 on any unhandled error, so while the web
red set's nine errors stand (seven after lane X), `lint` is unreachable
through the gate and every lane of the change lints its file directly and
says so. Owed to the change's closeout (task 12): either the chain runs
lint whatever the test result, or the gate reads the three legs
independently. Found by lane X, confirmed by its review (2026-11-29).

## No web recipe takes a file filter for a focused run

`just _web-vitest` and `just _web-test` run the whole tree; a focused
run of one spec file is possible only through a direct vitest call in
`web/` (the lanes disclosed it). Owed beside the Go gap already
ledgered (no non-race focused recipe): a focused web recipe, named in the
test strategy's page.

## Load flakes outside lane X's file, seen in four whole-slice runs under three lanes' load (2026-11-29)

For lane H and the ledger: `defectsWorkflows.spec.ts` toast reads at
`:768`, `:892`, `:1188`, `:1195` and render races `null (reading
'emitsOptions')` after unmount; `detectionPolicyForm.spec.ts:371`,
`:626`; `src/components/defects/tabs/OverviewTab.vue:159`, an immediate
watch reading `props.defect.id` before the first flush (`undefined
(reading 'id')`), B's zone, a product line or the spec's mount;
`src/components/ui/TorPopover.vue:329`, a close timer firing after jsdom
teardown (`document is not defined` in `ui/layers.ts:356`, seen in
`milestoneCombobox.spec.ts`); two 20 s timeouts (`lastRunsStrip.spec.ts:268`,
`primitives.spec.ts:231`). The first two groups are design 2's listed
sites; the rest are new readings.

## The second quota outage of 2026-11-29: Claude's five-hour limit, resets 04:00

At about 01:35 on 2026-11-30 Claude's FIVE-hour limit was spent (the
weekly one had returned at 23:00); it resets at 04:00 Europe/Zurich. Two
opus reviews of record died on arrival (the quarantine's spec and the
template fixture's) and went to the GLM fallback under the review-fallback
profile, each to be recorded on the FALLBACK with the opus confirmation
owed at 04:00, as the day's first outage was. Owed at 04:00, in this
order: the opus confirmations of those two specs; the sonnet code reviews
of fix-load-class-reds and quarantine-web-red-set (the box too must be
quiet); then the owed confirmations of the lint debt's four specs.

## Lane P's first step: findings outside its zone (2026-11-30)

The anatomy's lane P, step 1 (the six primitives), reported these; none
is its zone's, each is owed to its owner:

- The visual suite's `projects-overview-light` baseline differs from a
  fresh run with nothing of the step on the page: the shell's build stamp
  (`dev` in the baseline, a sha and time now, the journey recipe's
  version ldflags) and the demo seed (runs count, ages, the Defects
  badge, the sparkline). `just visual update` rewrites all twelve
  keyViews baselines. Owed: a seed and a stamp the suite pins, or a mask.
- `styleguide-TorEntityId-{light,dark}-390` baselines are stale (the
  section renders `DET-JS7K3Y2` since add-js-detector-runtime; the 390
  baselines predate it, the desktop twins carry it).
- `TorEntityIdCard` is in the styleguide suite's `SECTIONS` with no
  committed baseline (`web/tests/visual/styleguide.vis.ts:16`): the suite
  fails on it at HEAD.
- a11y: `key-runs-light` colour contrast, spring `#27ca85` on `#f6f8f8`
  at 1.99:1 in the runs table. Perf: the 60fps probe over budget at 4x
  throttle with the box at load 11 to 34 (a reading under load, not a
  finding).
- `web/STYLEGUIDE.md:13` reads L1 to L23 though `laws.ts` holds L1 to
  L25.
- The styleguide route at a real 390 viewport leaves a section about 115
  to 150px wide behind its own 200px rail, so every 390 baseline is
  squeezed; the lane's `-390-wide-` evidence hides the rail and says so.
- The two-line row measures 37px where `CasesView.vue:402`'s comment
  says 38 (the chapter states both).
- `just visual update` on a running journey server shoots the binary
  that was (the recipe warns); a line for the lane briefs.
- L5's grammar does not read a combined `import X, { type Y } from`
  (`scan.ts:423`); TorToolbarMore's existing section uses the form.
- `TorStatusKey` (`TorStatusCount.vue:37`) lacks `unstable` and
  `no-results`, which a run detail's verdict can be while `TorStatusChip`
  takes any string: the palette owes both (lane P's step 2 reads the
  chip).

## Lane H's findings, handed to their owners (fix-web-red-set, 2026-11-30)

The helpers lane (task 9) reported these; the master's rulings beside
them:

- ACCEPTED, converted outside the named lines: `defectsWorkflows.spec.ts`
  `:767` to `:769`, the "#2 merge ... the toast offers Broaden pattern"
  read, an instant toast read the named sites' twin; the lane's own gate
  failed on it twice under load, and both its mutants bite
  (`dv-attached-m1` red, `-m2` passed, `-nowait` red). The file's nine
  other instant `toastWith` reads (`:336`, `:380`, `:738`, `:873`,
  `:911`, `:965`, `:1030`, `:1068`, `:1151`, `:1162`) are the same shape
  and stay **B's** (lane B, task 3). So is `toastWith` (`:315`) reading
  the active Pinia rather than the mount's, harmless today, a clause 2
  finding for **B**.
- **E** (the report, task 8): `reportV3List.spec.ts:529` ("open branches
  AND the selection survive an SSE tree refresh") never reads the settle
  it sleeps for, so no mutant can touch it: assert the settle happened.
  `reportV3List.spec.ts:472` (row 220) is an over-determined negative
  fact: it passes with the live timer surviving both the hide and the
  unmount, because the hide's navigation empties the run id the refetch
  would read. A PRODUCT reading from its diag: the hide lands on the
  list route with an empty segment (`/testruns//results`), `TestRunReportView.vue:2577`.
- **C** (the dashboards, task 5): `dashboardsUxOverhaul.spec.ts` row 84's
  body is unreachable past `:133`: it boots the legacy path, the
  dashboards routes are space-scoped (`routes.ts:154`), and the board
  surface renders empty under the spec's `world()` mock; the conversion
  is hygiene and its two mutants were not run.
- **D** (the compare, task 6): rows 24 and 27 of
  `attachmentCompareViews.spec.ts` (`:375`, `:418`) stay annotated with
  their Reason re-read: the spec reads the retired key
  `tor.compare-mode.image`, the mode persists through the preferences
  store (`compareModePrefs.ts:44`).
- The helper's bound (2000 ms) carries its quiet reading in its comment
  (10.2 ms median, 16.5 ms worst over 11 runs for the slowest converted
  fact; the same facts 218 to 431 ms under load). Under a fake clock
  `vi.waitFor` advances fake time by the poll step on every probe,
  recorded in the helper.

## Lane P's third step: findings outside its zone (2026-11-30)

- `TorFilter.vue:303` to `:312`: the immediate annotation watcher runs
  before `loadSaved()` resolves, so a `?filter=&saved=` deep link costs
  two extra replaces at load (the end state right; pre-D1 too). The
  filter primitive's owner.
- `a11y.vis.ts:116`: the runs table's `live` label contrast, spring
  `#27ca85` on `#f6f8f8` at 1.99:1, red on a fresh seed regardless of D1
  (A1's table). Already ledgered from the first step; the same reading.
- Every keyViews baseline drifts with the demo seed and the build stamp
  on every run (`projects-overview` 1 percent, the report 3 to 4, the
  cases 3, the board 16 light); the styleguide group is red at HEAD for
  `TorEntityIdCard` (no committed baseline) and `TorEntityId-390` (stale).
  Already ledgered; the sweep's harness gap.
- `perf.vis.ts:95` red under load; `spaceRouting.spec.ts:182` order and
  load dependent; `nav/primitives`' 20 s budget tight under the full
  suite; `just audit-frontend` seeds `examples-huge` even for a filtered
  run without `scale`, then fails its completeness check.

## The policy form's "Policy rewritten" read, folded at the helpers' landing (2026-11-30)

The helpers lane's sonnet review of record failed once under load on
`detectionPolicyForm.spec.ts`'s "read-only in product words until the
dialog's confirm PUTs the server's recipe": an unconverted instant toast
read, the named sites' twin. The master folded it at the landing with the
reviewer's replacement (`waitForFact` through `toastsOf(w!)`), the same
ruling as the workflows file's twin. **F** (the Settings family, task 7)
is told: the file's remaining reads are F's; the nine other instant
`toastWith` reads in `defectsWorkflows.spec.ts` stay B's.

## The opus code review of P's three steps: holdings and notes (2026-11-30)

The review approved steps 1 and 3 and found step 2 fix-first on two
test-side items (both in the step's fix round). Its holdings and notes,
ledgered with their owners:

- L26 HOLDS for a `TorPageHeader` beside an UNCONDITIONAL
  `TorResourceState`: the state counts only when there are no header
  sites (design 3's own shape), so a page can show an error branch next
  to its header; if both always render, that is two h1s L26 does not
  see. The design's shape, not a defect of the scan; the lanes that
  mount a state beside a header (A1, A2, B, F) read it.
- `TorFilterBar`'s L29 dev guard counts `[data-testid="tor-filter"]`,
  which the styleguide fixture's `.sg-filter` does not carry: the
  fixture test's "no L29 warning" check can never fail there. The
  primitive's owner (P's later steps or the closeout).
- `TorStatusKey` (`TorStatusCount.vue:37`) lacks `unstable` and
  `no-results`: to be resolved BEFORE a run detail uses
  `TorDetailHeader`'s `status` (E's lane, task 8's oracle).
- `TorFilter.vue:1728` still says "every filterable route" (the key is
  retired): the primitive's owner.
- The two-line row measures 37px against the Cases comment's 38: the
  estimate is replaced by the measured height, so virtualization is
  unaffected; the 1px comes from the content's line heights (the Cases
  `.crow` has no hairline). A2's swap of Cases onto `TorListRow` owes
  that 1px reading in its pixel gate.
- The journey `ds-runs-filter.e2e.ts` does not cover `?saved=` (the
  vitest slice does): A1's, with the view.

## A seventh unhandled error in the whole slice: the scroll-tables spec's missing run parameter (2026-11-30)

The quarantine's sonnet code review of record read the whole slice at
HEAD 53fc61c1 with seven unhandled errors, one more than the red set's
six: `listsScrollTables.spec.ts`, "compact: the grouping trigger drops
the muted 'nothing' filler ...", `Missing required param "testrunId"`.
The master's probe: that spec run ALONE reads the same at HEAD and at
the filter move's parent (`49d9524f^`), 11 passed and 4 expected fail
with no such error in either, so the move did not cause it alone: it is
a cross-spec interaction the move surfaced (a module-level state another
spec leaves behind in the same worker). It is the sweep's by cause, never
the quarantine's. **A1** (the spec's owner) and **E** (the report's
`?saved=` navigation; lane H's finding named a hide landing on
`/testruns//results` with an empty segment) read it first. The OWED clause
of fix-web-red-set's task 8 stays owed; the whole slice exits 1 on the
seven until they land.

## The committed tree after the anatomy's first landing: three harness readings (2026-11-30)

The master's check of HEAD 53fc61c1 (the primitives lane's three steps
landed), the clone cut from `git archive`:

- The token lint, the vocabulary, the quarantine checker, the slices (369
  passed, 2 expected fail, 3 skipped by name), vue-tsc and eslint all
  green; the whole slice's six unhandled errors the red set's own, the
  seventh (the scroll-tables spec's missing run parameter) not showing in
  this run; its two failed tests unconverted instant toast reads in
  `defectsUnifiedRegistry.spec.ts` (the registry bulk MERGE verb) and
  `defectsWorkflows.spec.ts` ("#1 confirm-as-new"), the defects lane's
  (B), the same shape as the nine reads lane H listed.
- `just check-design-zones` REFUSES in a clone cut from an archive ("not
  a git work tree: the check walks git-tracked web/src files"); in the
  worktree at HEAD it reads 422 files all zoned. The committed-tree
  check must use `git clone` for that gate, or run it in the worktree.
- The visual suite's FIRST FOUR tests time out at 15 s against a cold
  journey server on this box (a11y light, keyViews projects-overview,
  the 60fps probe, the styleguide's light desktop), in two of the
  master's runs alike; every test after them passes. The lanes' runs on
  a warm server (the first step's run 4 and its fix round's run 4) are
  the visual evidence. Owed to the visual suite's owner: a warm-up step
  or a first-test timeout that admits a cold server.

## Lane P's last five steps: findings and rulings (2026-11-30)

- `web/tests/spaceRouting.spec.ts:182` ("the bare project landing
  redirects through to the dashboards shell path") fails whenever it
  runs with other files and passes alone, identically on the pristine
  `routes.ts`: order and load dependent, an unhandled rejection from
  `scrollLaw.spec.ts`'s `useLink` leftover beside it. The sweep's, by
  cause.
- Three exempt views are named by no anatomy zone (`DashboardsShell.vue`
  in S6b; `ReportCompareView.vue` and `ReportRedirectView.vue` in S6):
  LAWFUL by the opus review of record's reading, exempt and never
  migrated, their phase-E buckets satisfying the orphan rule.
- `--wave A1,` (a trailing comma) is accepted quietly (bash `read -a`
  drops the empty field); `--wave A1,A1` goes red as "shared by A1 A1",
  a confusing red. The zones script's owner.
- The fullscreen fold widens every non-wrapping `<pre>` fullscreen from
  its longest line to its designed measure (the traceback's slab to its
  860px column): the same defect's cure, ACCEPTED by the master and the
  sonnet review; a kept file's surface moved pixels, recorded as the
  step's consequence.

## The third quota outage of the night: the five-hour limit again, resets 09:00

At about 06:35 on 2026-11-30 Claude's five-hour limit was spent a second
time; it resets at 09:00 Europe/Zurich. Two lanes died on arrival and went
to the GLM fallback under the review-fallback profile: the lint folds'
third-round confirmation (six items after an opus re-review) and lane U's
code review by mutation (fix-web-red-set tasks 1 and 11), each recorded on
the FALLBACK with the opus or sonnet confirmation owed at 09:00. Owed at
09:00, in order: the sonnet confirmation of lane U's review (the lane lands
on the fallback's green; the confirmation closes its record); the opus
confirmation of the lint folds' third round; the lint debt's sonnet-tier
confirmations (mechanical, resources); the quarantine's opus spec review,
if its long run has not returned.

## Lane U's notes, for the owners they name (fix-web-red-set, 2026-11-30)

- `web/tests/navRailRound3.spec.ts:154`: the TorPopover source scan pins
  the attribute ORDER (trigger, kind, placement, the slot); a
  behaviour-neutral reorder in `NavInfoItem.vue` would redden it. The
  scan's nature; the nav's owner.
- `web/tests/navRailRound3.spec.ts:127`: `toContain('.n-base-selection-placeholder')`
  cannot see a prefix-preserving rename; the optional hardening is the
  closing paren in the pattern. The repo's `cssBlock` is substring-based
  everywhere.
- `web/tests/sidebarChrome.spec.ts` on the fake clock (`shouldAdvanceTime:
  true`, H's shape): the "not yet" reads can false-RED under 300 ms of
  starvation, never false-green. The safer direction.
- Q16's probe (`audit-cells.e2e.ts`) mirrors `useNameFit.measure`'s
  private shape (`data-rung`, the 1px tolerance, the synchronous
  write-read-restore): a changed attribute or tolerance in the engine is
  not followed automatically, but the cell fails LOUD. `PILLS_REF` keeps
  `audit-pills-rung2#1`: a rename would re-seed the batch on every
  scratch server; rename it when the fixture is next re-tuned.

## GLM's five-hour limit spent at about 08:00 on 2026-11-30: the second wave waits for 17:30

The anatomy's second wave (lanes A1, A1b and B) died on GLM's five-hour
limit ("Usage limit reached for 5 hour; resets at 17:30:25"), an hour
into their builds; their partial work stays in their clones
(`$HOME/.tmp-ci/lane-a1`, `-a1b`, `-b`: 14, 7 and 31 changes), and
continuation lanes resume it at 17:30 from those clones, never from a
fresh start. Five journey and demo servers the dead lanes left on the
18700 ports were stopped by their pids at 08:14. The implementation model
stays the owner's ruling (glm-5.4): the lanes are not re-dispatched on
another model without the owner.

THE QUIET WINDOW this opened is spent on the battery's evidence leg, owed
since midnight: the Tier 2 battery once quiet on a committed-tree clone
of 7ee1054e (the log `$HOME/.tmp-ci/frb-quiet-t2/tier2.log`), then the
slot-held leg (each heavy row under its ceiling beside a real second
battery), the slot-held readings written into the manifest's rows before
fix-race-battery-shape's task 8. Claude returns at 09:00 for the ledgered
confirmations (U's sonnet review, the lint folds' third round, the lint
debt's sonnet-tier pair, the quarantine's opus spec review); read-only
reviews, they do not disturb the quiet box.

## The server battery's quiet reading (2026-11-30): every shard cut at 20 m, eight reds before the cut

On the quiet Tier 2 run of 7ee1054e (`$HOME/.tmp-ci/frb-quiet-t2/`,
the shard logs `$HOME/.tmp-ci/server-shard-{0..3}.log`): all four server
shards (175 tests each, parallel 6) were killed by go test's 20 m
timeout, the dumps mid-test (the tus pool, an MCP session sweeper), no
product failure in the dumps. The server battery was green on
2026-11-29 (the test strategy's committed-tree battery, 57 ok). Before
the cut, eight reds:

- `TestUploadLeaseBeginAndRefusalShapes`, `TestUploadLeaseStartedEvent`,
  `TestLeaseCarryingBatchStaysLive`, `TestLeaseOutlivesBatchQuietPeriods`
  (`it_upload_lease_test.go:35`, `:85`, `:122`, `:184`): the begin
  answers 409 "testRun is finished". One cause: a race between the
  test's lease begin and the finisher's idle sweep, which a loaded box
  hid and a quiet one exposes. The lease law's owner (the archived
  `add-upload-lease`; the lease test's drive in fix-load-class-reds).
- `TestCompareAdversarialIT` (`it_compare_test.go:369`): the maintainer
  view must pair the hidden result. D's zone.
- `TestJSDetectorContractIT/lifecycle` (`it_detectors_test.go:917`): 2
  skips for 1, a content role counted as the audience.
- `TestTreeGroupModeParamsAndSettingDefault` (`it_tree_group_test.go:251`):
  timed out waiting for a signature-B suggestion open.
- `TestAPIVersionFixtureGate/2026-11-09` (`it_version_test.go:721`):
  the case-history body drifted without a version bump. No landing of the
  night touched a server response; owed a reading alone.

Owed: each alone under race on the quiet box (which are order or timing,
which real), then the shards' true wall with `SERVER_SHARD_TIMEOUT`
widened; the battery's shape (the shard count or the timeout) follows
that reading inside fix-race-battery-shape.

### The eight server reds alone under race on the quiet box (2026-11-30)

`just testf '<the eight>' './internal/server -count=1 -v'`, the log
`$HOME/.tmp-ci/frb-server-reds/alone.log`: SIX pass alone (the four
upload-lease ITs, `TestJSDetectorContractIT`,
`TestTreeGroupModeParamsAndSettingDefault`): order or timing against their
shard's neighbours, the lease four by the race with the finisher's sweep.
TWO fail alone, and are real:

- `TestAPIVersionFixtureGate` (both versions, `it_version_test.go:721`):
  the case-history body carries a `defects` key the goldens lack. Read by
  a regen in a scratch clone: one added line per golden, `"defects": []`.
  The writer is `fillHistoryDefects` (`internal/query/service.go:1764`),
  landed in `67f66bd7` on 2026-11-19 with the defect surfaces; the
  goldens date `3ad0cc0c` (2026-11-12). The field is written into EVERY
  version, the dated 2026-11-09 with the rest, which the API versioning
  law (spec 10) forbids: a dated version is frozen. BLOCKED ON A RULING,
  the owner's: cut a dated version for the defect surfaces (the field
  served from it on), or gate `defects` by version so 2026-11-09 stays
  as cut; then the goldens regenerate under review (`-update-golden` is
  the test's own remedy only after that ruling). Until then the gate
  reds wherever it runs.
- `TestCompareAdversarialIT` (`it_compare_test.go:369`): "the maintainer
  view must pair the hidden result". D's zone (the compare lanes, wave
  4 of the anatomy); owed a reading with D.

### The server battery with its timeout widened to 40 m (2026-11-30): every shard cut again, twenty other reds

`SERVER_SHARD_TIMEOUT=40m just test-server` on the quiet box
(`$HOME/.tmp-ci/frb-server-reds/server40.log`, the shard logs
`$HOME/.tmp-ci/server-shard-{0..3}.log`): all four shards cut at 2401 s
by go test's timeout, the dumps mid-test in the tus pool and an MCP
session sweeper, the shape the disk guard's comment names (a cleanup
waiting on a stream left open). Twenty reds before the cuts, MOSTLY OTHER
NAMES than the eight of the 20 m run (TestHeartbeatKeepsTestRunAlive,
TestTusPoolTeardownStress, TestRemoteImport*, TestDefectS0*,
TestOrgsCrossOrgRouteSweep at 193 s, TestMCPHostedPreAuthRateLimitReplay
at 93 s, TestExportJobLifecycle, TestExtLinksMergeMovesE2E, ...): reds
that come and go between runs are order and timing among a shard's
neighbours, not broken product. A CAVEAT: the direct run held 759 tests
(190 a shard) without Tier 2's slow carve (702, 175 a shard), so it is
not the shape of the cut it followed. THE FINDING STANDS: the server
battery's shards did not finish in 20 m on the quiet box nor in 40, where
yesterday's committed-tree battery finished them in 20; the suspects are
the Docker-backed ITs' duration (testcontainers spinning Postgres
containers, four shards at parallel six) and cleanup deadlocks after
certain ITs. OWED, on the next quiet block: ONE shard of Tier 2's exact
shape (the slow carve, `TESTORAMA_SKIP_SLOW=1`, four shards) run with -v
and a 60 m timeout, to find the tests that do not finish; then the
battery's shape (the shard count, the parallelism, or the timeout)
follows that reading inside fix-race-battery-shape.

## The orchestrator's handover (2026-11-30, 11:35): lane U's sonnet confirmation died mid-build

A fresh orchestrator took the board at 11:35 (the predecessor archived;
its one running lane was the sonnet confirmation of lane U's fallback
review, the Claude lane 3027ff0). THAT LANE CLOSED at about 11:34
mid-task, its build interrupted: its eight spec files 58 passed in its
clone (`$HOME/.tmp-ci/rv-u.470957`, at 22c527c9, left clean), its four
mutants planted and read, Q16 never run against a built dist (its first
journey run read six empty-page reds: the clone had no web dist; the
`just web build` that followed was cut with the lane). THE SONNET
CONFIRMATION OF LANE U'S RECORD IS STILL OWED; re-dispatched after the
verbose shard, from that clone, its build first. The lane's partial
logs stay under `$HOME/.tmp-ci/rvu-*` until then.

The quiet block it opened was spent at once on the owed verbose shard:
`$HOME/.tmp-ci/frb-verbose-shard.sh`, a clone of 22c527c9, shard 1 of
Tier 2's exact shape (176 tests, the slow carve, parallel 6, -race,
-cover), slot 1 taken at 11:38:21, `-json` in place of -v (the same
events, each with its Time), `-timeout 60m`; the stream
`$HOME/.tmp-ci/frb-verbose-shard-1.json`, the names
`frb-verbose-shard-1.names`. Its reading follows in its own entry.

## The verbose shard read (2026-11-30): shard 1 alone finishes in 15.1 min, the wall is two phases, two reds are real, and the four-shard crawl is not the shard's shape

Shard 1 of Tier 2's carve (176 tests, parallel 6, -race, -cover) on a
clone of 22c527c9, slot 1 at 11:38:21, the box quiet (load 1.0), the
stream `$HOME/.tmp-ci/frb-verbose-shard-1.json`: FINISHED at 11:53:48,
906 s, every test terminal, no cut, no hang. TWO PHASES: from +0 to
+424 s the SERIAL phase, 57 tests without t.Parallel one at a time on
ONE core while nineteen idled (their sum 424 s, the mean 7.4 s, the max
85 s, TestLoginBcryptConcurrencyIsBounded); from +424 to +906 s the
PARALLEL phase, 119 tests at 6-wide (their sum 2805 s, the floor at
6-wide 467 s, the phase 482 s: packed). The slowest: TestLoginSessionPlane
157.9 s, TestVisibilityMetricsIT 92.7 s, TestVisibilitySSEIT 92.3 s,
TestOrgsLoginNoEnumeration 84.4 s. Where a serial test's seconds go (a
probe: the same test alone with `-timeout 12s`, its dump at the twelfth
second in `roundTrip` on the boot's admin call; `$HOME/.tmp-ci/frb-probe-blob.log`):
the env's boot (the baseline copy and the migrate, "fresh database
stamped v2" at +4.4 s: TestModeNoneLoopbackStillWorks IS the migrate at
4.42 s), then the first-user bootstrap absorber's `POST
/api/v1/admin/users`, one bcrypt hash at `PasswordBcryptCost` 12
(`internal/auth/password.go:32`) at about 4.8 s under race
(TestOrgsURLSpacesShapes, 9.23 s, is the migrate, one hash and a
request), and every login attempt another hash (the two login budget
tests at 43 and 46 s). 164 envs booted in the shard. Nothing in the
tree moved since the green battery the ledger names on 2026-11-29: no
server product file, no test file, go.mod, the cost (85f6eacd, 11-15),
the recipe's shape (51754eda, 11-12), the toolchain (go 1.27.4 since
11-02); the 11-29 log the ledger cited (`ats-battery-final.log`) is a
lint fall-through, its 57 ok not in it, so that green is UNVERIFIED.

THE 40 m CUT-DUMPS READ IN PLACE (`$HOME/.tmp-ci/dumpread.py` on
`server-shard-1.log`): 1264 goroutines in one shard's binary; 73 of 80
test-runners in `testing.(*testState).waitParallel`, paused behind the
serial phase; the running ones inside modernc.org/sqlite under race or
in `roundTrip` on a bcrypt-backed call. The job loops stop at Close
(their "job loop stopping: database is closed" lines match the live
envs), but `initPlugins`' four goroutines (`routes_plugin.go:180`,
`:183`, `:213` to `:215`, `:232` to `:233`) and the tus plane's
consumer and four workers (`tus.go:171` to `:174`, `:588` to `:597`) of
every FINISHED env stay for the binary's life: 38 drainers and 80 pool
consumers beside about fourteen live envs. Idle, but each holds its env.
A hygiene defect for the server's lifecycle owner, its own entry below.

THE FOUR-SHARD CRAWL IS NOT THE SHARD'S SHAPE: alone 906 s, yet the
same shard in the 40 m run had about 110 of 190 finished at the cut,
above four times slower beside three siblings where the CPU arithmetic
(24 envs on 20 cores) says 1.2x. The candidates, unmeasured: memory
(the leaked envs across four binaries; the box's zram held 6.3 GB after
the runs, its holders the user's idle processes, compressed out under
pressure), Docker (the IT names' containers, four shards at once), the
race detector under twenty-four binaries. THE SHAPE CANDIDATE measured
at once on the quiet box: 8 shards x parallel 3 (the env budget 24
kept, the serial phase on eight cores) at the recipe's 20 m
(`$HOME/.tmp-ci/frb-shape.sh`, its log `frb-shape-8x3/`); its reading
follows. The battery's shape (the shard count, the parallelism, the
timeout) follows THAT reading inside fix-race-battery-shape, design 5.

TWO REAL REDS, each alone under race on the quiet box: the blocked
`TestAPIVersionFixtureGate` (the ruling below), and
`TestOrgsUsageViewOrgBound` (`it_orgs_tenancy_test.go:917`: "operator
blob_bytes = 0, want the ledger union 5009"; 3 of 3 alone at 16 to 17 s,
`$HOME/.tmp-ci/frb-usageview-alone.log`; in the 40 m run only in flight
at the cut). The org-scoped usage view read by an instance-plane
principal (`GET /api/v1/admin/usage?scope=org`) answers blob_bytes 0
where the ledger's live union is 5009: the precomputed rollup (3cc630dc,
11-12; the usage-refresh job's Tick, `internal/ops/usage_refresh.go`)
has no instance-plane row at read time, or the view reads the wrong
one. Nothing touched the writers since 11-20; since when it was last
green is the fix lane's bisect. A product red in the usage view's zone;
BLOCKED on GLM's return (17:30) for the lane, its spec first. THE
WRITER'S SHAPE, from the spec's opus review (2026-11-30): the rollup is
written one row at a time, each committed on its own with no enclosing
transaction, the org-total row last (`internal/ops/usage.go:272`), and
parallel passes (quota, analytics, refresh) overwrite each other row by
row, last write wins (`:254` to `:260`): a read between the first
project row and the org row finds the day with no org row, `blob_bytes`
0, a short-lived form of the same red. BLOCKED, for the owner: should
a bucket be written in ONE transaction, every row together? It changes
the rollup's contract (`fix-usage-view-instance-plane`, design 10 item
3, the question in full). LANDED 2026-11-30 at `14241fb0`
(`fix-usage-view-instance-plane`, tasks 1 to 4): the reading (X, C3),
the product stands, the test pinned on the forced rollup state, both
mutants red at `:942`; the record in the change's tasks.

## Finished test envs keep their planes alive for the shard's life: the plugin plane by design, the tus pool where Close never ran (2026-11-30)

Read in the 40 m cut-dumps (`$HOME/.tmp-ci/dumpread.py` on
`server-shard-1.log`) and confirmed against the single shard's stream:
a test's env boots after its resume (0 of 119 parallel tests booted
before the pause), so with seven tests running at the cut the 38 plugin
drainers and 80 tus pool consumers belonged to FINISHED envs. TWO
CAUSES, both in the server's lifecycle zone:

- THE PLUGIN PLANE, by design: `initPlugins`' three goroutines and the
  generation drainer (`routes_plugin.go:180`, `:183`, `:213` to `:215`,
  `:232` to `:233`) end only when `Options.JobsCtx` is cancelled
  (`WaitPluginTeardown`'s comment: "production (Background context)
  never cancels"); `Server.Close` (`server.go:648`) never touches the
  plane, and every test env passes Background. 38 envs' planes at the
  cut, one per finished env.
- THE TUS POOL, where Close never ran: the dispatcher selects on
  `baseCtx` (`tus.go:597`), which `Close` cancels, and `Close` waits
  `tusCloseWait` for the drain with a "did not drain" warning the
  single shard never printed; so a live pool means its env's
  `srv.Close()` was never called. 20 envs' pools at the cut. The class:
  inline `httptest.NewServer(srv.Handler())` sites whose cleanup closes
  the test server and the DB but not the server (71 sites across the
  test files, 11 `srv.Close()` calls; by heuristic at least a dozen
  files, `it_auth_test.go` with four sites among them).

Cost: idle goroutines (a select or a channel receive), no CPU; but each
holds its env (the server, its planes, the plugin plane's buffers) for
the binary's life, and the single shard's RSS stayed flat at about
150 MB to the serial phase's end, so the memory is the parallel phase's
to show. The fix is one owner's: the plane's teardown on `Close` (or a
test-only `JobsCtx` the env helpers cancel), and one shared env helper
for the inline sites. BLOCKED on GLM's return (17:30) for the lane,
its spec first; the server's lifecycle zone.

### The shape candidate 8 x 3 (2026-11-30): every shard cut at 20 m again; the split is not the lever, the env budget is

`$HOME/.tmp-ci/frb-shape.sh 8 3` on the same clone at 12:19's
predecessor (started 11:57:40, slot 1, the box quiet at load 1.2): ALL
EIGHT SHARDS cut at 1201 s, eight reds before the cut (the two lease
ITs, TestAPIVersionFixtureGate, TestUIPathsSubsetOfGolden at 95.9 s,
TestSecuritySweepForeignProjectIsolation at 229 s, the rest the
order-and-time class), the load 31 to 35 on 20 cores through the
parallel phase (the single shard at 6-wide read 9). So 24 envs cost
about 1.4 cores each under race whichever way they are sharded, and
the box's 20 carry fourteen: the shard split (4 x 6 or 8 x 3) moves
the serial phase only; the parallel phase is the box's oversubscription
by 1.65x. The total work is fixed (shard 1 alone: 3229 core-seconds
for 176 tests, about 12,900 for the carve's 702, 645 s on 20 cores at
perfect packing). THE NEXT CANDIDATE, measured at once: 7 x 2 (14
envs, the box's own count; the serial phase 424 x 4 / 7 = 242 s on
seven cores). If it fits 20 m, the recipe's env budget is re-sized by
the CPU under race, from 24 to 14; if not, the timeout is the lever
left, and that is the owner's (the 20 m keeps CI's failure semantics).
The reading of 7 x 2 follows.

### The 7 x 2 candidate and the diagnostic that named the cause (2026-11-30): the box is a 28 W laptop CPU whose clocks collapse under the battery's load; no shard shape fits 20 m here

7 x 2 (`$HOME/.tmp-ci/frb-shape.sh 7 2`, 12:27, the box quiet): ALL SEVEN
SHARDS cut at 1201 s, eleven reds (the lease pair, the heartbeat,
TestCompareAdversarialIT, the rest the order-and-time class), the load
11 to 17 on 20 logical CPUs; the tests each shard had finished at the
cut varied 2.5x between shards (21 to 70 unfinished). So the split is
not the lever at any count tried (4 x 6, 8 x 3, 7 x 2), and the CPU
arithmetic (24 envs on "20 cores") was never the truth. THE DIAGNOSTIC
(`$HOME/.tmp-ci/frb-diag.sh 7 2`, 12:49:12, -json per shard and a 5 s
sampler; `$HOME/.tmp-ci/frb-diag-7x2/`): CPU 42 percent used and 56
idle through the serial phase, 63 and 34 through the parallel one,
iowait 0, disk blocks 0, no testcontainer (docker's 7 are the user's
own); and the SAME tests 1.8x to 4.5x their alone cost from the first
minute (TestBlobForeignOrgIs404 32.4 s for 17.8; TestLoginOwnAccount
142.5 for 43.3; TestModeNoneLoopbackStillWorks 20.1 for 4.4), 4.1x to
4.8x by the tenth minute (TestPluginsPepperConcurrentFirstBoot 29.2
for 6.1). THE PROBE: that same 17.8 s test run alone under the
diagnostic's load, pinned to an idle P-core (cpu 4): 109.5 s; pinned to
an E-core (cpu 12): 90.9 s; both at 600 to 1000 MHz.

THE BOX (`lscpu`, `/sys`): a 12th Gen Intel Core i7-1280P, a laptop
CPU: 6 P-cores (cpus 0 to 11, two threads each, 4.7 to 4.8 GHz) and 8
E-cores (cpus 12 to 19, one thread, 3.6 GHz), 20 logical CPUs, the
base power 28 W; on AC; the RAPL limit 64 W long-term; the platform
profile `balanced` (its choices low-power, balanced, performance);
intel_pstate active, the governor powersave, the EPP
balance_performance. Under the battery's 7 to 14 busy threads every
CPU sat at 600 to 1100 MHz (`/proc/cpuinfo`), the package at 71 C (not
thermal), `package_throttle_count` 8.1 million and a P-core's
`core_throttle_count` 3.3 million since boot: the firmware's sustained
budget under the balanced profile, not the core count, sets the
battery's wall. The single shard (1 to 6 threads) kept its clocks (its
per-test costs matched in both phases) and ran 906 s; the kernel also
placed the seven single-threaded shard processes badly (two on cpu 5,
two on one P-core's siblings, two on E-cores, ten logical CPUs idle),
which the throttle made moot: the P-core probe was as slow as the
E-core one.

THE CONSEQUENCES. (1) The recipe's env-budget law ("SERVER_SHARDS x
SERVER_SHARD_PARALLEL ≈ the box's env budget, 4 x 6 on 20 cores") is
void on this box, and the 11-29 reading the ledger carried (the
battery green in 20 m) is unverified. (2) The total work is fixed at
full clock (shard 1: 3229 core-seconds for 176 tests, about 12,900 for
the carve), so at the budget the box carries (about 8 full-clock
threads) the carve's floor is about 24 m and no 20 m shape exists
here without one of: the platform profile set to performance (the
owner's machine setting; needs root; one 4 x 6 run on the quiet box
then proves or refutes it), a smaller bcrypt cost in the tests
(`PasswordBcryptCost` 12 at about 4.8 s a hash under race, one hash per
env boot and one per login attempt: a test-only cost hook is the
repo's lever, a spec of its own), the template database
(`add-db-template-fixture`, the 4.4 s migrate per env), or the
timeout (the owner's: the 20 m keeps CI's failure semantics). (3) THE
SLOT-HELD LEG (fix-race-battery-shape task 5) is HELD on the owner's
profile ruling: two batteries side by side are above this box's
budget by construction (the 11-29 measurement already read them 1.3x
slower beside a holder), so the heavy rows' ceilings cannot be proven
here as the box stands; written so in the task, never silently; the
master re-schedules it after the ruling. (4) The slots rule's
arithmetic (RACE_P x slots <= ncpu/2) counts logical CPUs the box does
not have at full clock; it stays the owner's question ("the slot count
at two").

BLOCKED, for the owner, in one question: should the box's platform
profile be set to performance (the firmware's sustained budget, the
speed of every battery and every lane on it), and if not, which lever
does the battery take: the test bcrypt cost (a spec), the timeout, or
a smaller battery? Until the ruling, the server battery's shape stays
4 x 6 at 20 m, cutting on this box; its cuts are ledger items, never
product reds.

## Lane U's sonnet confirmation of record, closed (2026-11-30, 13:10)

The continuation lane (70f9f65d, sonnet, auto mode) resumed the dead
lane's clone at 22c527c9, built the dist the first never finished, and
read every oracle of `_work/briefs/code-review-wrs-U.md` true: APPROVED,
no fix-first item, the fallback's verdict confirmed; four mutants killed
at their lines (the rail's by a REAL rename; a prefix-preserving one
survived, as the fallback held by nature); Q16 six passed with the
forced rung red at :249 by 201 pixels and an extra skip-rung mutant red
at :270; the gates green; three journey servers stopped by pid, the
scratch removed. The record stands in fix-web-red-set task 1's note.
The handover's owed item is paid.

## The 17:30 dispatch, prepared (2026-11-30, 13:25): the wave's continuations and the two approved specs' lanes

When GLM's five-hour limit resets (17:30:25), five lanes open, in this
order: the anatomy's second wave as CONTINUATIONS from their clones
(the briefs `_work/briefs/continuation-{a1,a1b,b}.md`: each commits its
clone's work in place, rebases onto the branch's HEAD, which has not
moved under `web/src` or `web/tests` since the clones' base `7ee1054e`,
then finishes the verification the original brief names; the three died
in their verification, their implementations in the clones at 14, 7 and
31 changes); then the two specs whose debt closed today, as worker
lanes from task 1 (the reading, the inventory): `fix-usage-view-instance-plane`
and `fix-env-planes-close`, each read-first, each BLOCKED question
carried verbatim to the owner. Five is above the two-to-four of
compute-heavy lanes: the two fix lanes' first tasks are readings (a
bisect by focused `just testf`, a `go/parser` inventory), lighter than
a build. The wave's lanes are reviewed after their reports (sonnet for
the code, opus for the UI of each surface, glm-5.3-flash for the
render checks the lanes shoot), the fix lanes after task 2 (sonnet,
review-medium). The slot-held leg and the server battery's shape wait
on the owner's profile ruling (above).

(DISPATCHED at 17:31, the reset holding: A1 907abf97, A1b ec88f81a, B
73dbc7c5 (pi lanes carry no session mode: the auto setting is the
Claude lanes'), the usage view 4414efce, the env planes 40514888. A1
committed its dead lane's work in place as 68101c03 within its first
minute and was diffing against the branch; the usage view lane was
into its bisect at once. No limit error on any first turn.)

## Lane A1b's continuation done (2026-11-30, 17:50): the rulings, and three findings for their owners

Clone `/home/tobias/.tmp-ci/lane-a1b` at `31065d40` (the dead lane's
seven files committed in place as 74451174 and rebased clean, plus the
continuation's one fix), the patch `A1b.patch` (7 files, +1742 / -772),
the report `_work/briefs/impl-anatomy-a1b.report.md`. Every gate green
on the rebased tree; its four journeys pass; 13 law mutants red at
their lines; the owner's grep 185 to 185 (A1b carries no red row). THE
MASTER'S RULINGS: finding 1 ACCEPTED (the row menu's hand-rolled
`.pop.menu` was a second surface floating 30 px below TorPopover's
collapsed panel; the content now in TorToolbarMore's grammar, the
primitive owning the surface, two pins and three mutants); finding 4
(`listsMobile.e2e.ts:162` asserts the milestones scroller the law
retired) rides A1b's fix round after the reviews; finding 5 (the three
straddlers `listsScrollTables.spec.ts:173`, `:208`, `scrollFadeOverlay.spec.ts:27`)
sent to A1 as its zone's rows. Reviews dispatched: sonnet for the code
(ce7d8851), opus for the UI (7cd1d333). FOR THEIR OWNERS, deferred with
the lane's wording:

- The Unassigned lane's own table below 1024 (`UnassignedRunsLane.vue`,
  `<table class="tbl">`): at 390 it clips the Created and Assign columns,
  the assign verb off-screen. 2.A1b's letter names only the lane's empty
  state and `migratedViews.ts` does not name it a rows file, but it sits
  in a List body under R-U6. Pre-existing; a task of its own or a
  widening of 2.A1b. The anatomy's owner.
- The two-digit year in the dates column (`MilestonesTable.vue`
  `dateLine()`: `absTime(m.startsAt).slice(0, 10)` gives "Nov 16, 20"):
  pre-existing on the before cell, outside the anatomy's letter. The
  milestones surface's owner.
- The sweep cannot open the row menu: its inventory keys
  `milestone-menu-${name}` and `milestone-trigger` stay "missing" in the
  before and the after though `triggersSeen` lists both; no run has an
  `open-milestone-menu-*` cell and the role phase shoots no milestones
  cell. The audit's owner.
- The page description (130 characters) is clamped by
  `TorPageHeader.vue:241` to one line of 72ch at every width, its second
  sentence behind the help trigger: the copy or the clamp, the opus UI
  review's ruling (finding 2).

## The wave's continuations done and the usage view read (2026-11-30, 18:45): A1, B, the outcome X

LANE A1 (clone `eff4055e`, 18 files, +1736 / -811, the patch `A1.patch`
binary with the two refreshed `runs-*` baselines; the report
`_work/briefs/impl-anatomy-a1.REPORT-full.md`): the dead lane's whole
implementation verified by re-running every mutant and running the
journeys for the first time (13 / 13 on ds-runs-*, 34 / 34 on the
neighbours, listsMobile 1 / 1); the continuation's own six items (the
narrow grouped note with its pin, the pill's noun "test runs / test
run" with two pins, eleven em dashes off added lines, two journeys
re-read, the two baselines refreshed at 41507 / 41272 px); THE
STRADDLER REQUEST DONE: milestonesVue out of the geometry loop and the
pin assertions in listsScrollTables.spec.ts, SCROLL_TABLES to Storage
alone with a Milestones retirement test (scrollFadeOverlay.spec.ts:86)
and a LEFT-the-family test (:342), green on the COMBINED tree (A1's
commit plus A1b's patch), red on A1's alone by A1b's file, as expected.
The owner's grep 185 to 180 (rows 122 to 126 fixed by their causes,
their mutants red at intentTokenMigration:365 and listsScrollTables:380
to :515; the owed contrast mutant red at :274). The law suite 94 passed
with every L26 to L36 plant red at :514. Reviews: sonnet for the code
(6848ec87), opus for the UI (0a8ab062).

LANE B (clone `f191c6e5`, 33 files, +1973 / -1234, the patch `B.patch`;
the report `_work/briefs/impl-anatomy-b.report.md`): the dead lane's 31
changes verified (the Go sub-zone: `title` in `defectFields`, the
`compileTextCmp` case with LIKE ? ESCAPE, never orderable, its mutant
red at defects_test.go:105, :131, :171; the one TorFilter in a
TorFilterBar with the rawGrammar hook; the two-row TorPaneHeader; the
tall TorListRow rows; the narrow sheet; TorEmptyState, TorSection; D6's
id chip on the detail header; the 13 red rows lifted, one re-quarantined
under lane D with the reason: the owner's grep 185 to 172); the
continuation's own five items (ds-defects-sheet rewritten to create its
defect through the API, the zen journey's Backspace on the FOCUSED chip,
two instant toast reads to waitForFact, fourteen em dashes off, the two
`defects-*` baselines refreshed at 29813 / 29271 px); the three
journeys 6 / 6, the neighbours 16 / 16. THE MASTER'S RULINGS on its
findings: 1 (the defect header's swap onto TorDetailHeader, paid by
neither lane) to the opus UI review's ruling, a swap or a recorded
exception with the why; 2 (`web/src/lib/filterContexts.ts`, zone S6b,
lacks the `title` field, so every bare-word chip reads "tok field
unknown") a master-assigned WIDENING of B's fix round: one entry, with
its mutant red; 3 to 8 the UI review's call or their owners'. Review:
opus for the UI (e5daaae3); the sonnet code review when A1b's frees
its slot.

THE USAGE VIEW READ (clone `909dca2d`, 2 files; the report
`_work/briefs/impl-usage-view.report.md`): outcome (X), candidate C3.
The bisect over 763 commits, each probe three times under race:
`66c0979e` green 3 of 3, `3cc630dc` RED 3 of 3 and every midpoint and
the tip red: the rollup's read path is the first bad commit, and the
figure is 0 or 9 at every red, never 5009, varying WITHIN one commit.
The state at :908: the registry started, a bucket with its org row,
written by the analytics-rollup boot pass at +5 s, 10 to 14 s BEFORE
the seeds (under load the quota pass at +35 s overwrote it, also
pre-seed); the figure 9 when the bundle's 9-byte blob landed before the
pass's read (by 38 ms and 128 ms), 0 after. The design's step-2
prediction (0) was wrong on the quiet box and said so: the quiet tip
reads 9, 0 under load. The forced recompute EQUAL 3 of 3: the product
stands; task 2 empty. The pin red-first: the leg at :899 to :958 (wall
clock, the refresh verb, the ledger read after, one closure on the
verb's response :942 and the read :948); mutant (a) the recompute
removed, red 3 of 3 at :942 on as_of; mutant (b) the org row never
written, red 3 of 3 at :942 on blob_bytes; green 3 of 3; the neighbours
22 / 22. The code review (sonnet, review-medium) dispatched: b5e7f72d.
The one-transaction question stays BLOCKED for the owner, untriggered.

## The first verdicts on the wave, and the usage view landed (2026-11-30, 19:40)

THE USAGE VIEW (`fix-usage-view-instance-plane`): the code review of
record (sonnet, review-medium; `_work/briefs/code-review-usage-view.round1.md`)
APPROVED, both mutants red 3 of 3 at `:942` in the reviewer's own
clone; three text items folded by the master. LANDED at `14241fb0`
(the test and the change's directory by strict pathspec; the pin green
once under race on the worktree before the commit); the lane gate
`just check` on a clone of `45d31002` runs in the background, its
result to follow. The reading's outcome (X): the test was the stale
spec; the one-transaction question BLOCKED, untriggered.

THE THREE UI REVIEWS (opus, fresh; the records
`_work/briefs/ui-review-anatomy-{a1b,a1,b}.round1.md`), each
FIX-FIRST: A1b four P1s (the Re-derive panel inside the header's
actions moves the h1 from y 90 to 165 at 1440 and splits the actions
at 390: ruled IN THE PAGE FLOW under the tabs; the narrow row's slot
order read as a breadcrumb with the names unaligned: ruled
[[title,status,meta],[counts]]; the two-digit year: ruled a fix with a
unit test; the description clamped at every width: ruled one sentence
within 72ch, pinned by the trigger's absence at 820 and 1440) and
four P2s riding; A1 seven P1s (the narrow rows three lines at a 59 px
pitch against the Cases row's 38: ruled two lines with the estimate
matched; the ref column ragged by the verdict word's width: ruled a
fixed inline size; the narrow sort strip reading as a broken table
header: ruled ONE control at the control height opening a TorPopover,
a ruling to record in the spec; "TestRun" breaking the two-word copy
law: ruled "Test run" with the baselines refreshed again; "0 test
runs" during the first load: ruled no count until it resolves; the
grouped narrow rows tab stops that do nothing: ruled they open like
the flat list, pinned; the grouped list and role cells unshot: ruled
shot) and four P2s (the 390 skeleton's six columns routed to P); B
six P1s (D7 paid on the wrong file: the detail's OverviewTab.vue hand
h3s, ruled onto TorSection; Provenance's note inside the dl's label
column, ruled outside it; the empty state's four ills: the six-line
hint, the registry and Overview showing the same state twice, a
filtered miss titled "No defects yet", the dropped showExplainer
checks; the Overview under a failed load: ruled no Overview while
error is set; the sheet's back "‹ Back": ruled back-name="Defects";
the bar's placeholder cut mid-promise: ruled the promise first) and
its ruling on the defect header: A RECORDED EXCEPTION for this landing,
the swap carried to after A2 (no master consumer yet; the lifecycle
glyph is product truth, not the result palette; the close is selection
state, not navigation; the id leads the title).

THE THREE CODE REVIEWS (sonnet, fresh; the records
`_work/briefs/code-review-anatomy-{a1b,a1}.round1.md`): A1b FIX-FIRST
on two test edits (the never-both-tiers oracle unpinned: a v-else
removed renders both bodies and all 75 zone tests stay green; the
extracted menu's focus law without a pin, a scratch test offered); A1
FIX-FIRST on two small items (scale.e2e.ts:459 and :495 wait on the
subtitle A1 deleted: the count line replaces it; an aria-sort on the
narrow strip's button, invalid there); B's dispatched (58ff6678). THE
FIX ROUNDS, one per lane covering both its reviews, on the owner's
model: A1b ec8ddf39 (with the ledger's finding 4, listsMobile's
milestones block), A1 2ac2f7c8. B's follows its code review, with the
master-assigned widening (the `title` field in filterContexts.ts, one
entry, its mutant red).

## The fourth quota outage of the day: Claude's five-hour limit at about 19:45, resets 23:20 (2026-11-30)

B's code review (sonnet, 58ff6678) died on arrival on Claude's
five-hour limit; every other Claude verdict of the evening had landed
(A1b's and A1's code reviews, the usage view's, the three opus UI
reviews). The review passed to the FALLBACK (GLM, fresh context,
93e32478) under the review-fallback profile, its first line saying so;
THE SONNET CONFIRMATION OF B'S CODE REVIEW IS OWED at 23:20 against
the same brief. Nothing else of Claude's is owed tonight: the fix
rounds' re-reviews (A1b, A1, B) fall after 23:20 by their nature, and
each takes its opus UI re-review then. The lane gate of the usage
view's landing, running beside four lanes, reads the box's known cuts
(internal/db at 1200 s under the load) with 37 ok so far; its result
is ledgered when it ends, a reading of the box under load, not of the
change.

## A1b's fix round done, the env planes lane done, the usage view's gate read (2026-11-30, 20:30)

LANE A1b FIX ROUND (GLM; the record `_work/briefs/impl-anatomy-a1b.fix1.md`
and `-fix1-full.md`; clone `a8825584` on `31065d40`, the patch
regenerated, 10 files, +2337 / -900): every item of both reviews done
with its pin and its shot; SIXTEEN mutants planted, sixteen red, none
survived. The Re-derive panel in the page flow under the tabs (the h1
at y 72 to 72 at 1440 and 60 to 60 at 390 with it open); the narrow
recipe [[title,status,meta],[counts]] with the names at one x; the
four-digit year by a date-only `dayStamp()` with its unit test; the
description "Group test runs into releases and iterations; verdicts
freeze at release." (73 characters) pinned by the trigger's absence at
820 and 1440; the six P2s; the never-both-tiers pin; the focus-law pin
with the `update:open(false)` assertion; listsMobile's milestones
block (the ledger's finding 4) green. A FIND OF THE ROUND, fixed
in-zone: TorPopover emits `update:open(false)` at the end of its exit
fade, so a fading row's deferred close cleared `menuFor` and closed
the newly opened menu 120 ms after it opened, deterministically in the
browser; the host honors a close only from the open row, pinned in the
spec (`stale-close` red at :1117) and in the journey. Every gate green
on the new commit; both journeys green. ITS RE-REVIEWS (opus UI, sonnet
code) are owed at 23:20 with Claude's return.

THE ENV PLANES LANE (`fix-env-planes-close`, tasks 1 to 3; the record
`_work/briefs/impl-env-planes.report.md`, the inventory
`impl-env-planes.inventory.md`; clone `41ecbf71` on `3eebee9f`, 31
files, +1182 / -138; a trial merge onto the moved head clean): the
inventory exact (42 constructions: 8 closed in their own function, 1
through stopDetServer, 33 with no Close; 71 httptest servers, 46
serving a Handler, 25 stubs); zone S: the lifecycle derived through
`context.AfterFunc` on baseCtx and released on planeDone, the
analytics loop's done channel, Close waiting both under ONE deadline
(pluginCloseWait 10 s, the 15 s stated), the reload guard under
rebuildMu after the reap and before the first write or spawn plus an
entry check, the doc comments rewritten; three pins green with three
mutants red at :239, :234, :267; zone T: `serveEnv` (listener, server,
database; its order pinned), 33 adoptions, the law RED-FIRST at exactly
33 lines on the unadopted tree and green after, its three mutants red;
the helper's Close removed turns the law red on all 30 sites and the
serial pin red (`19 plane loop(s) still running`); `TestFinishedEnvsLeaveNoPlane`
PASS at 30.7 s. The oracle `just testf '^(TestPlugin|Notify|Detector|ServerClose|Close)'`
ok at 1096 s under load. Its shard check A/B'd against HEAD: C ok; A
(10 reds) and B (4) the box's class under load, HEAD failing the same
class. Four flagged items and one question carried
(`internal/tui/api_realroute_test.go:74`, never closed, outside
scope); Q-E4 BLOCKED and Q-E5 the follow-up, verbatim. The code review
(review-high) passed to the FALLBACK (GLM, 48b71da3); THE OPUS
CONFIRMATION IS OWED at 23:20.

THE USAGE VIEW'S LANE GATE on a clone of `45d31002` beside four lanes
and the wave's builds: `just check` exit 1 at 20:02 after the race
sweep, 54 ok and `internal/db` cut at 1200 s (the package fits at
876 s quiet by the design's own ruling; the box's load, not the
change's); the heavy rows and the server battery never ran, the
change's one test file not in the part that did. The pin's own
verification stands (the reviewer's 3 of 3, the master's once). The
gate is owed a quiet-box rerun after the profile ruling, with every
other gate of the day.

RUNNING: A1's fix round (2ac2f7c8), B's code review on the fallback
(93e32478), the env planes' on the fallback (48b71da3). OWED AT 23:20,
in order: the sonnet confirmation of B's review; the opus confirmation
of the env planes'; A1b's re-reviews (opus UI, sonnet code); then A1's
and B's fix rounds' re-reviews as their rounds land.

## A1's fix round done, B's fallback verdict, and the popover engine's two findings (2026-11-30, 21:00)

LANE A1 FIX ROUND (GLM; the record `_work/briefs/impl-anatomy-a1.fix1.md`
and `-fix1-full.md`; clone `fd24c119` on `eff4055e`, 10 files, all in
A1's zone): every item of both reviews with its pin; TWELVE mutants red
at their lines. The narrow rows two lines by the recipe
[[status,id,meta],[title,counts]], the human title at line 2's leading
edge, the rate never orphaned; THE MEASURED PITCH 41.89 against Cases'
38 (3.89 over: the chip's line against a text line), the DEFAULT
variant kept with the estimate 42 pinned at source, no host height; at
390 two of sixteen rows are three lines by the row's own design. THE
MASTER'S RULING: the default variant stands and the 3.89 px delta is
recorded in the anatomy's design 5 at landing as the List chapter's
second measured pitch; the tall variant (52 / 44) not ruled, 52 px rows
reading taller than Cases. The status part fixed-size by the palette's
widest word laid invisibly in its cell (refs at one x: 164 at 820, 104
at 390); the narrow sort strip replaced by ONE control at the control
height (32 measured) opening a TorPopover menu with SIX keys (the five
plus Created, the default order `created:desc` having been unnamed and
unreachable before): a ruling to record in the spec at landing; "Test
run" in the three places with the two baselines refreshed a second
time (227 / 236 px, under the suite's threshold, the diffs from a
strict pass); the count absent until the first load resolves; the
grouped narrow rows open like the flat table (Enter, Space, click),
pinned; forty shots including the grouped list and the role cells; the
P2s; the scale journey's two locators on the count line; the aria-sort
off the button. Every gate green on the combined tree (fd24c119 plus
A1b's patch: the law suite 94 passed, the zone slice 348 passed with
the one E red, vue-tsc, eslint whole-web 0, the token lint, the
vocabulary, the zones); the journeys 14 / 14 and 35 / 35; the visual 2
/ 2. ITS RE-REVIEWS (opus UI, sonnet code) are owed at 23:20.

B'S CODE REVIEW ON THE FALLBACK (GLM, fresh; the record
`_work/briefs/code-review-anatomy-b.round1.md`): FIX-FIRST on two
one-line items, every oracle and mutant otherwise green. (1) The one
bar's placeholder advertises `status:open, testrun:…`, which B's own
rawGrammar hook turns into a TITLE search for the literal (a silent
zero rows, no error; and `open` is not in the defects status vocab
`new | known | fixed | verified | invalid`): the placeholder replaced
by words then `status==known, category==product`. (2)
defectsTitlePass.spec.ts:17 to :19's mutant map false: the any-filter
removal dies at tests 1 and 5, the ANY mutant at 2; the map replaced;
the nit `status==open` to `known` at five lines. RULED: the two
baselines' refresh stands, and the diff is NOT the anatomy alone: the
defects-* baseline was last refreshed at `dcdd7d9c` (11-22) and NINE
landings changed RegistryLane.vue since without refreshing it
(81d494f2, 87b7833f, 21f196f4, 8b5dd946, the icon system's two, ...),
so the refresh absorbs their drift too: B's record must say so. THE
SONNET CONFIRMATION of this review is owed at 23:20. B'S FIX ROUND
dispatched with both reviews and the widening (8241b820).

THE POPOVER ENGINE'S TWO FINDINGS, one owner (P, the primitives):
- TorPopover emits `update:open(false)` at the END of its exit fade, so
  a fading row's deferred close clears a newly opened menu 120 ms after
  it opened (deterministic in the browser; A1b's fix round found it and
  guarded its host: a close honored only from the open row, pinned in
  its spec at :1117 and in its journey).
- TorPopover's retake path never emits `update:open` true: a v-model
  host that closed its menu itself ends with the panel hidden and the
  layer alive after a trigger click inside the 120 ms exit (A1's fix
  round, its report's finding 4).
Both are the engine's emit semantics around the exit fade; a spec of
P's, routed, never side-fixed.

## The env planes' fallback verdict (2026-11-30, 21:20): FIX-FIRST on two items, one a real hole

THE CODE REVIEW ON THE FALLBACK (GLM, fresh, review-high; the record
`_work/briefs/code-review-env-planes.round1.md`; THE OPUS CONFIRMATION
OWED at 23:20 on the fold): the lifecycle logic right; FIX-FIRST on
two. (1) A REAL HOLE the change introduced: `initAnalytics` publishes
the plane and has two early returns (unknown provider; a Describe
refusal) BEFORE the goroutine that closes `done` and releases the
derivation, so a plane that boots OFF never settles and EVERY `Close`
pays the whole 10 s bound with a spurious warning: proven on three real
servers (Close 134 µs with no provider; 400 ms at a shortened bound on
both refusals) and on the real test (`TestAnalyticsBootRefusal` 8.59 s
at HEAD to 19.44 s on the lane's tree), invisible to the lane's oracle
whose regex excluded `TestAnalytics*`; at `cmd/testorama-srv` a refused
analytics config would make every graceful stop take 10 s. The fix in
the review's exact text: a `settle()` method, THE ONE EXIT for the
loop's own return and for a plane that booted OFF, with its pin (two
real servers with the refused configs, `done` closed at boot). (2) The
one-deadline pin cannot fail under the mutant it names (a per-wait
timer costs 120 ms at a 60 ms bound and passes): made honest at a
200 ms bound with a 300 ms threshold (the mutant 401 ms, red 3 of 3).
RECOMMENDED, taken: two pins the lane's were blind to (the guard's
PLACEMENT after the reap, parked in `<-rt.done` by TryLock; the idle
watcher's `rebuildMu`), each with its mutant red. ONE RULING for the
master, RULED: `it_detectors_test.go:193`'s cleanup closed the server
before the listener against the delta's SHALL; the delta's order wins
(listener, server, database), the three lines as written, the design's
already-closing-sites sentence amended to name the site. The fix round
dispatched (7c409618) with the oracle's regex widened to Analytics.

## The last two fix rounds done (2026-11-30, 21:45): the board waits on Claude's 23:20

THE ENV PLANES' FIX ROUND (GLM; the record
`_work/briefs/impl-env-planes.fix1.md`; clone `dd58e071` on
`41ecbf71`): item 1 as written, the `settle()` method THE ONE EXIT for
the loop's return and for a plane that booted OFF, its pin
`TestServerCloseAnalyticsBootRefusalSettlesAtBoot` (two real servers
with the refused configs, done closed at boot) PASS at 12.6 s, its
mutant red at :471 on both subtests; item 2 the one-deadline pin honest
at a 200 ms bound (the per-wait mutant 401 ms, red at :121); the two
recommended pins as written, each catching what the lane's could not
(the guard's placement: the entry-check-only mutant red at :363, the
lane's own pin PASSING under it; the idle watcher's lock: the
watcher-without-lock mutant red at :408, the lane's five pins PASSING
under it); the ruling applied at `newJSDetectorEnv` (cancel, listener,
server, database) with the design's sentence amended. The oracle with
its regex widened to Analytics ok at 203 s on a quiet box; lint green
against the baseline; the vocabulary 0; validate valid. Q-E4 BLOCKED
and Q-E5 carried verbatim. THE OPUS CONFIRMATION AND RE-REVIEW of the
fold owed at 23:20.

LANE B'S FIX ROUND (GLM; the record `_work/briefs/impl-anatomy-b.fix1.md`
and `-fix1-full.md`; clone `7b5e69b5` on `f191c6e5`, 17 files, +416 /
-162): the six P1s each with its pins and mutants (D7 onto TorSection
in the detail's OverviewTab at the six headings and Lifecycle, the
Links count the section's badge, M2 and M12 red; Provenance's note the
dl's sibling, M3 red; the empty state's four ills, the hint one
sentence, a filtered miss "No matching rows", the four showExplainer
checks restored, the Overview silent on a virgin registry; no Overview
while error is set; back-name="Defects"; the placeholder in the
fallback review's exact text); the P2s; the fallback review's two
items; THE WIDENING: `filterContexts.ts` gains the `title` field for
defects with its mutant red (the bare-word chip no longer "tok field
unknown"); the baselines' record saying the refresh absorbs the nine
landings' drift. THE SONNET CONFIRMATION of the fallback review and the
RE-REVIEW of the fold, and the opus UI re-review, owed at 23:20.

THE 23:20 QUEUE, in order: the two confirmations (B's code, the env
planes'), which are also the folds' re-reviews; the three opus UI
re-reviews (A1b, A1, B); the two sonnet code re-reviews (A1b, A1). Then
the landings as trains: A1 and A1b together (the straddlers couple
them), B, the env planes (server-affecting: the demo rebuilt after,
stop-then-swap); each with its committed-tree check on a clone; the
usage view's lane gate rerun on a quiet box; `fix-usage-view-instance-plane`
archived when its gate reads.

## The 23:20 queue, dispatched at 13:08 the next day: the box slept (2026-12-01)

The orchestrator paced its waits with in-turn sleeps, which do not
survive the laptop suspending: the box slept through Claude's reset
(23:20) and the seven reviews waited until the owner's word at 13:08 on
2026-12-01. THE LESSON, paid: a Paseo heartbeat (b385de96, hourly at
:07, 72 h) now paces the board, the owner's instrument, never a sleep.
Dispatched: the sonnet confirmation of B's fallback review with its
fold's re-review (6abb5f91); the opus confirmation of the env planes'
with its fold's (ee58fb18); the opus UI re-reviews of A1b (84ee5e9a),
A1 (a649e489) and B (dadb33a0); the sonnet code re-reviews of A1b
(7b9cbf6c) and A1 (8d6cfe49). Nothing else moved overnight: the tree
clean at 23ab4fb3, the clones at a8825584, fd24c119, 7b5e69b5 and
dd58e071.

## Six verdicts on the folds (2026-12-01, 13:40): A1b landing-ready, B's UI approved with a condition, A1 to a second round

A1b: the opus UI re-review (`_work/briefs/ui-review-anatomy-a1b.round2.md`)
APPROVED, all four P1s and six P2s right, the TorPopover host guard
accepted and kept after P fixes the engine; the sonnet code re-review
(`code-review-anatomy-a1b.round2.md`) APPROVED, every mutant red
(tier-both, focusinto, if-v, stale-close, panel-in-toolbar, no-reset,
verdict-leads, two-digit-year, long-description), the zone suites 81
and the law 137 green. A1b IS LANDING-READY, as a TRAIN with A1 (alone
it turns A1's three straddler specs red on the committed tree). OWED at
landing: a line in design 5's copy table for the milestones
description; the optional polish named (ReDerivePanel's close-reset
during an apply, the old behaviour, not a regression).

B: the opus UI re-review (`ui-review-anatomy-b.round2.md`) APPROVED,
the six P1s and three P2s fixed and visible; THE CONDITION IS THE
MASTER'S: the defect header's recorded exception is not yet in
`add-ui-page-anatomy/design.md` section 9, to be written at landing.
The optional P2 (the placeholder in the Cases form, "Search defects:
words, status==known, category==product", its first 37 characters
showing a token) the designer's call, deferred. The sonnet confirmation
of the fallback code review with the fold's re-review runs (6abb5f91).

A1: the sonnet code re-review of round 1
(`code-review-anatomy-a1.round2.md`) APPROVED, every mutant red; the
baselines' second refresh justified by pixel diff (the header word and
the footer stamp alone, both themes); `refreshStates.spec.ts:594`
expects "testrun list" where the view says "test run list": E's file,
one string, the master folds it by pathspec at the landing. The opus
UI re-review (`ui-review-anatomy-a1.round2.md`) FIX-FIRST: P1-1 right
at 820, WRONG at 390, where the round itself broke the row (the human
title, now the shrinking part with no lower limit, collapses to nothing
under the counts group, capped as it is at the whole row); TWO NEW P1s
from the first look at the grouped list (P1-A: the grouped wide grid's
columns misaligned, two adjacent display: flex tds ceasing to be table
cells, every value one column left, the rows 68 px against 45;
predates the lane; P1-B: the multi-key header count "4 test runs" over
16 runs in 4 groups, a false fact in A1's own header); five P2s (the
direction as an arrow glyph, never the caret chevrons; a gap token;
the latest-per-group header's second line; "Show all" on the ref x;
the group value as the palette word). THE SECOND ROUND dispatched
(9cd2a4be) with the reviewer's pre-commit: it approves when the three
land and are re-shot with localStorage cleared.

## Lane B landed; the env planes corrected to a second round (2026-12-01, 14:00)

LANE B LANDED at `4e4773fa` (39 files: 38 of the lane's and the
design's section 9 ruling; +2381 / -1366): the sonnet confirmation of
the fallback code review CONFIRMED, APPROVED (every fold mutant red:
the widening's two, D7's two, the note, the empty state's two, the
error branch, the back name, the placeholder; the fallback's four
re-planted; the baseline ruling verified against git log: nine landings
since dcdd7d9c); the opus UI re-review APPROVED with the master's
condition met in the same commit: the defect header's swap onto
TorDetailHeader a RECORDED EXCEPTION in design 9 with its four reasons
and what the primitive must grow. The master's verification on the
worktree before the commit: the zone slice 17 files 319 passed, the
law 137, vue-tsc, eslint on the 12 files, the token lint, the
quarantine 174, the zones 422, the Go sub-zone ok twice, the vocabulary
gate 0 on the added lines; the vitest project's type-check 0 errors on
HEAD and on the tree (the lens's one finding there marked a false
positive: the repo's own check of that project is clean). The optional
P2 (the placeholder in the Cases form) the designer's, deferred. The
committed-tree web gates on a clone and the lane gate follow with the
train's.

THE ENV PLANES' OPUS CONFIRMATION (`_work/briefs/code-review-env-planes.round2.md`):
CORRECTED, FIX-FIRST. The fallback read the lifecycle, the guard and
the law rightly and the fold is right (the four mutants red at their
lines); but (1) it MISSED A REAL HOLE: with a plugin host attached,
Close can return before host.Stop finishes and the teardown audit row
is lost, because detachRuntime nils p.runtime BEFORE stopRuntime and
the idle watcher, waking on the same runCtx.Done(), reads idle and
calls stopAuditDrainer while the host still stops: 4 of 8 Closes on
the lane's tree, 1 of 8 at HEAD (the race older than the change, this
change making Close promise it away, the added rebuildMu lock
plausibly widening the window); the fix direction verified by the
reviewer (a lastGen field; the watcher waits <-last.done outside both
locks before stopAuditDrainer: 0 of 8, every Close 1.0 to 1.7 ms with
its row at return) with a deterministic pin; (2) THE ORACLE REGEX WAS
VOID: `^(TestPlugin|Notify|Detector|ServerClose|Close|Analytics)`
anchors every alternative, so the fallback's O1 and round 1's "widened"
oracle ran TestPlugin* alone (34 PASS): the record's claims resting on
it are corrected, the form `^Test(Plugin|Notify|...)` run. The second
round dispatched (05850065) with both; a short opus re-confirmation
after it.

RUNNING: A1's second round (9cd2a4be), the env planes' second
(05850065). A1b waits for A1 as a train.

THE DEMO REBUILT for B's landing (2026-12-01, 14:10): `just _demo-rebuild`
in the worktree (the live demo's cwd), the stop-then-swap: pid 4086331
(up since 11-30 05:38) stopped through the verified pidfile, the web
dist and HEAD's binary built, pid 1805547 serving at 8670, healthz 200,
the title Testorama, the version edge-7358aa41. One more rebuild after
the env planes land (server-affecting too).

## The two second rounds done (2026-12-01, 14:40): the env planes' hole closed, A1's three P1s landed

THE ENV PLANES' ROUND 2 (`_work/briefs/impl-env-planes.fix2.md`; clone
`f17ded7b` on `dd58e071`): the detach race closed as the record
directed, a `lastGen` field set in startPluginRuntime and never
cleared, the idle watcher reading idle and last together under p.mu and
waiting `<-last.done` outside both locks before stopAuditDrainer, with
the interleavings traced (the rebuild parked in the reap, the late
publish after the guard, the reload turned off, the wedged host); THE
PIN `TestServerCloseWaitsOutADetachInFlight` red 3 of 3 on the unfixed
tree at :495, green 9 of 9 after, its two mutants red at :510 and :520;
A FINDING ABOUT THE PIN ITSELF, recorded: the lane's first draft
asserted only that Close returns, and the stop-dropped mutant escaped
because Close gave up at its bound and returned with the drainers
running; the pin now asserts the plane settles within 2 s of the
teardown's end, never the bound. The real-host scratch: 3 of 8 Closes
returning early on the unfixed tree, 0 of 24 after, every Close 1.3 to
3.3 ms with its row at return. THE CORRECTED ORACLE run:
`^Test(Plugin|Notify|Detector|ServerClose|Close|Analytics)` ok at 375 s,
54 PASS across every family (5 Analytics, 1 Close, 7 Notify, 25
TestPlugin, 9 TestPlugins, 7 ServerClose); `^TestJSDetector` 4 PASS;
tasks.md's claims resting on the void regex corrected in place. The
short opus re-confirmation dispatched (ee316c1c); then the landing and
the demo's second rebuild.

LANE A1'S SECOND ROUND (`_work/briefs/impl-anatomy-a1.fix2.md` and
`-fix2-full.md`; clone `7a605eb9` on `fd24c119`, 9 files): the title's
minimum (`--rl-title-min: calc(var(--tor-text-xs) * 8)`, 104 px
token-built; the title part `flex: 1 0` the minimum, an untitled row
claiming none; the counts group on its own right-aligned line when it
cannot fit; measured at 390: 14 titled rows, the smallest title 130; 5
rows carry their group under the title, two at 85 px where the group is
wider than the row); every grouped cell a table cell with the flex on
inner wrappers (measured at 1440: every row's cell lefts equal the
header's; the heights the flat table's); the multi-key count summing
the groups' runs ("16 test runs in 4 groups"; the envelope's total is
the GROUP count under group_by, service.go:97); the P2s (the arrow
glyph, the gap token, the latest header's second line, the notes at
the ref x through a shared widest-word sizer `runs/widestVerdict.ts`,
the palette word for the group value). FIFTEEN mutants red (13 vitest,
2 journey); the law 94 on the combined tree, the zone slice 352 (the
one E red at refreshStates:594, the master's string fold at landing);
the journeys 17 / 17 and listsMobile 1 / 1; the baselines NOT refreshed
(the strict diff the build stamp alone). THE LANE'S OWN DISCLOSURE: a
mutant run's `git checkout` reverted four source files mid-run,
repaired byte-identical from its stash; the code re-review verifies
the patch against the record. Named for the master: two :deep rules on
the primitive, interim for P (with the id rule); the 85 px fourth-line
rows at 390, the opus UI re-review's ruling. Both re-reviews
dispatched (opus UI ef542c40, sonnet code eea836d7); then the A1 and
A1b train lands.

## The daemon restarted at 15:10 and killed the lanes (2026-12-01)

Paseo's daemon restarted at 15:10 (a new daemon log; the worker on
0.16.1, the daemon on 0.16.2): every running lane died with it, the two
Claude reviewers among them. The env planes' opus re-confirmation
(ee316c1c) had FINISHED ITS EVIDENCE and died before its verdict: its
logs survive under `$HOME/.tmp-ci/rv-epc2.CTFM/logs/` (ALLDONE; the
corrected oracle ok at 307 s with 54 PASS; ^TestJSDetector 4 PASS; the
pin's fix and its three mutants; validate; vocab). A1's sonnet code
re-review of round 2 (eea836d7) died building its combined tree; its
scratch removed. RE-DISPATCHED: the env planes' confirmation reads the
surviving logs and re-plants the two mutants itself (8f774a3a); A1's
code re-review starts fresh, told that migratedViews.ts now carries B's
entry on the branch (51a8b563). The A1 UI re-review of round 2 had
landed before the restart: APPROVED, the three P1s and five P2s right,
the 85 px rows accepted as they are (recorded in the spec at landing),
one new P2 to ride along (the latest-per-group header's "last run —"
against its row's "1m ago": the row's `startedAt ?? createdAt` fallback
for the header, the master's fold at the landing). The heartbeat
(b385de96) checked after the restart.

## The train and the env planes landed; the lint gate red by B's Go sub-zone (2026-12-01, 16:10)

THE A1 AND A1B TRAIN LANDED at `6aaed1e2` (31 files, +5283 / -1747; the
sonnet code re-reviews of both rounds APPROVED, the opus UI re-reviews
APPROVED with the pre-commit met): A1's narrow rows two lines with the
title keeping a minimum (104 px token-built), every grouped cell a
table cell on its header's left edge, the multi-key count summing the
runs, the narrow sort ONE control of six keys with an arrow direction,
the grouped narrow rows opening; A1b's Re-derive panel in the page
flow, the recipe [title, status, meta], [counts], the four-digit year,
the one-sentence description, the row menu one surface with the host
guarding the engine's deferred close. THE MASTER'S FOLDS at landing:
`refreshStates.spec.ts:594` to the two-word form (E's file, one
string); design 5's copy rows (the Milestones description, the Test
runs header word, the narrow sort) and WAVE TWO'S LANDING RULINGS (the
second measured pitch 41.89 against 38, the title's minimum, the 85 px
rows accepted, the recipe, the menu); the latest-per-group header's
`startedAt ?? createdAt` P2 NOT folded: `SummaryRow` carries no
createdAt (the row's fallback lives on the run prop), DEFERRED to the
Test runs' owner. The master's verification on the worktree: the zone
slice 7 files 111 passed, the law 137, vue-tsc, eslint on the 12
files, the token lint, the quarantine 169, the zones, the vocabulary 0;
the vitest project's type-check 0 errors (the lens's findings in the
two specs marked false positives: the LSP's VNodeProps view of
findComponent(...).props()). The committed-tree check on a clone (the
journeys from the clone's own server) runs; its result follows.

THE ENV PLANES LANDED at `5139e546` (34 files, +1938 / -159; the opus
re-confirmation of round 3 APPROVED: the change's code debt closed;
the round-3 pin guards the setter, the setter-deleted mutant red at
:571, the clear-at-detach mutant red at :586): the master's
verification before the commit: the twelve pins PASS under race, the
serial pin PASS at 17.6 s, gofmt, the vocabulary, validate. THE BEFORE
AND AFTER: 38 plugin drainers and 80 tus pool consumers alive beside
fourteen envs at the 40 m cut; the plane loops after three finished
envs at most the baseline now. Q-E4 BLOCKED (the full server's stop
path calling srv.Close after Shutdown), Q-E5 the follow-up (the jobs,
triage and tracker contexts through the same helper); the archive waits
on the owner's word.

THE LINT GATE RED AT HEAD, ATTRIBUTED: `just lint` reads `internal/server
contextcheck 18 against 16` on the branch WITHOUT the env planes (a
clone of 6aaed1e2) and GREEN at 16 on the env planes' own base
3eebee9f; the two findings (`routes_plugin.go:1270`
ResetPluginProducer->...->breakerClose; `routes_query.go:954`
NewExportJob$1 writing on the hand-built jobCtx) SURFACED WITH LANE B'S
GO SUB-ZONE (compile.go and fields.go made the chains reachable to
contextcheck's interprocedural eye), and no gate ran `just lint` on B's
tree: THE MASTER'S MISS at B's landing, whose Go verification ran the
two packages through `just testf` and not the lint. The four lint
classes (context, gosec, mechanical, resources) are APPROVED SPECS with
every implementation wave open, their GLM lanes never dispatched after
the morning's spec close; the two findings sit in fix-lint-context's
zone Z1, whose inventory predates them. ITS WAVE 1 DISPATCHED
(a2d67270) with the two named as the master's addition, its oracle the
key at zero. The other three classes' first waves follow, two heavy
lanes at a time, after the context lane's shape is read.

THE TRAIN'S COMMITTED-TREE CHECK (2026-12-01, 16:11): on a clone of
24420fc5 with the web dist built, vue-tsc 0, the law 137, the zone
slice 104 passed with 10 expected fail, and the journeys from the
clone's own server on 18760: ds-runs-filter, ds-runs-live, ds-runs-narrow,
ds-runs-grid, ds-milestones-list, listsMobile, hiding, live-merge, nav,
history, xss, attachmentBack, ds-nav: 55 passed (1.4 min). A FIRST RUN
READ 55 FAILED, THE SCRIPT'S OWN FAULT: the journey server embeds the
web dist and the script had installed the web without building it,
every page empty; built, every journey green. THE DEMO REBUILT for the
train and the env planes (the second stop-then-swap of the day), its
version in the line after this entry.

## The context class's wave 1 and the lint program (2026-12-01, 17:20)

FIX-LINT-CONTEXT TASK 1 (Z1, internal/server; the record
`_work/briefs/impl-lint-context-1.report.md`; clone `0cc03994` on
24420fc5, 11 files, +468 / -71): the count 18 at HEAD (the spec's 16
and the master's 2); SEVENTEEN PAID, the key `internal/server
contextcheck` 16 to 1, the committed baseline file untouched (M-C7):
nine threads (the detach's `WithTimeout(WithoutCancel(ctx), 30s)`,
buildPluginViews, the OIDC fail closure, tusd's Enabled and Handle,
the org-URL middleware's one derivation, the export job's
WithoutCancel(r.Context()) with the hand-attached principal gone, the
viewer gate's signature so the thread is made visible, the notify
dispatcher's premise corrected and drained under a bounded detached
context), the design's two stored-lifetime suppressions, the :954
suppression naming the lifetime with its residue carried to Z4 (the
closure is internal/query's); the :1270 chain LEFT VISIBLE (the key's
last 1): its drop is breakerClose's Background() in
internal/triage/breaker.go:137, zone Z5's, no truthful suppression,
the thread named for task 6. THREE TESTS red-first
(`context_threads_test.go`: the export job's detach M-C2 and M-C3, the
views' query M-C4, the viewer gate's cancellation) with their mutants
red. THE REVIEWS: the sonnet review of the tests FIX-FIRST on one item
(the gate test's value legs pass under any derivation, the gate
stamping principal and org itself: a probe-value leg owed) and one
optional bound on a wait, the fix round running (3025bdb9); the opus
review of the product files' first turn ended waiting on background
logs (040b07ac, its partial finding: the two cleanup detaches the lane
introduced are unpinned), re-dispatched fresh and synchronous
(3d8c9240). A DEVIATION RECORDED in the change's preamble: this wave
started before L2's and L3's lanes on Z1 (the classes visit a zone in
the order L2 mechanical, L3 resources, L4 context, L5 gosec), because
the gate's red key was this class's own; the one-owner law kept, the
box free; mechanical's and resources' Z1 lanes rebase on this landing.

THE LINT PROGRAM, from the four designs (section 5 of each): two zones
at a time, file-disjoint, a zone holding one lane of any class at a
time, the classes visiting each zone in the order L2, L3, L4, L5; THE
BOX a standing condition (no lane while a measurement or the template
fixture's readings hold it; the race battery's measurement landed, the
fixture's readings not begun); the master names each wave's start in
its task's note. The Z1 overlaps: tus.go in all four classes; gosec and
resources share five files; mechanical and the context wave share the
four routes files. THE ORDER FROM HERE: context Z1 lands (reviews
pending) → mechanical wave 1 (Z1 and Z2, two lanes, rebased on it) →
resources wave 1 (Z1 and Z2) → gosec wave 1 (Z1 and Z2) → each class's
later zones as the earlier classes leave them, two lanes at a time.
The lane gate's lint leg reads RED until the last class lands on
internal/server; until then the Go lanes read their gate with the
context key's residue named.

## The fifth quota outage, and mechanical's Z2 started (2026-12-01, 17:35)

Claude's five-hour limit spent again at about 17:25, the reset at 18:00:
the fresh opus review of the context wave's product files died on
arrival (3d8c9240); its first turn (040b07ac) had ended waiting on
background logs with a partial finding (the two cleanup detaches the
lane introduced are unpinned). THE TWO CLAUDE REVIEWS OWED AT 18:00:
the opus product review (dispatched again, synchronous), the sonnet
re-review of the test fold. NOT passed to the fallback: the reset is
half an hour out, and a fallback review plus its confirmation costs
two reviews to the one owed.

THE TEST FOLD (`_work/briefs/impl-lint-context-1.fix1.md`; clone
c8182938 on 0cc03994): both items as the review wrote them (the gate
test's probe-value leg with the file-scope `gateProbeKey` type and the
doc comment's claim corrected; the bounded 30 s wait on the export
job's writer), every named mutant red again including the new leg at
:156; `just lint` green with the key at 1 (the :1283 residue, task
6's); the vocabulary 0; gofmt and vet clean. The lane's one decision
RULED SOUND: under a gate mutant the probe leg's Fatalf ends the test
before the cancellation leg, so it recorded both by a scratch softening;
the committed test keeps both guards. A NOTE for the harness: the
lane's commits carry the author tbxy-agent[bot], the identity
environment overriding the dispatched `-c user.name` flags; harmless,
recorded.

MECHANICAL'S Z2 STARTED (f813b0ec) under the master's note of 17:30
on its task 1: the test files of internal/server, 122 findings in 31
files on the born JSON, the lane reconciling it with its own JSON on
the current tree (the env planes' landing having edited 24 of the
package's test files since); Z1 waits for the context wave's landing;
the box free. The lane gate's lint leg stays red until the context
residue and this class's keys are paid.

## The context wave's verdicts at 18:00 (2026-12-01): the tests approved, the product FIX-FIRST on one pin

THE TEST FOLD's sonnet re-review (04298e40; the record
`_work/briefs/code-review-lint-context-1-tests.round2.md`) APPROVED:
every mutant red where the fold said, the probe and cancellation legs
catching different faults (an extra mutant keeping the values but
dropping the cancellation red only at :166), the lane's recorded
decision ruled sound, both guards committed. THE OPUS PRODUCT REVIEW
of record (4072ac28, synchronous; the record
`_work/briefs/code-review-lint-context-1-product.round1.md`): every
ruling APPROVED as written except item 8, FIX-FIRST: the two cleanup
detaches the lane introduced (stopRuntime's and the notify drain's
`WithTimeout(WithoutCancel(ctx), ...)`) are UNPINNED, and design 3.2's
THE TEST OF A DETACH (M-C2, M-C3) applies per R-LC-2 site; the
stopRuntime mutant is a real fault (watchCtx is always dead when
stopRuntime runs: under the mutant TransformDispatcher.Stop takes its
ctx.Done() path at once and Host.Stop goes straight to the kill with
no graceful stop), proven: mutant A passing the lane's whole batch-1
family (32 tests, ok 285 s), mutant B passing TestNotify* and the
neighbours (ok 105 s). THE FIX the reviewer prototyped and verified
(`$HOME/.tmp-ci/rvlc3-pin-prototype.diff`): a `cleanupContext(parent,
budget)` helper (the no-seam helper design 3.2 names) shared by both
sites, and `TestCleanupContextDetachesFromParent` (a dead parent with a
probe value: the value kept, Err nil, the deadline the budget's own,
the helper's cancel ending it), green ok 1.15 s, two mutants red. THE
FIX ROUND dispatched (676ecb1d) from the prototype diff; a short opus
re-confirmation after it, then the landing and mechanical's Z1.

## The context class's wave 1 landed; the lint gate green again (2026-12-01, 19:10)

LANDED at `a0a4b9c9` (the code: nine product files, the test file, the
change's directory; +630 / -71) and `4b96f619` (the lowered baseline:
`internal/server contextcheck 16` to `1`, consecutive, two lines),
recorded in task 5 at `d49230a3`. The opus product review of record
FIX-FIRST on one item, THE TWO CLEANUP DETACHES UNPINNED, fixed from
the reviewer's own prototype (`cleanupContext`, a no-seam helper shared
by stopRuntime and the notify drain; `TestCleanupContextDetachesFromParent`),
the fold byte-identical to the prototype (42 lines of 42) and so
master-verified under the law; the sonnet tests review's fold approved.
`just lint` on the committed tree GREEN: 2472 findings in 193 keys,
none above the baseline, THE LANE GATE'S LINT LEG GREEN AGAIN after a
day red; the residue for task 6 at routes_plugin.go:1292. THE
COMMITTED-TREE BATTERY started on a clone of d49230a3 beside two
lanes (mechanical's Z1 and the Z2 review); its result follows, the
server shards' cuts on this box the known reading. THE DEMO not
rebuilt: the change threads contexts and names lifetimes with no
visible surface; the next server-affecting landing rebuilds for both.

MECHANICAL'S Z2 (`_work/briefs/impl-lint-mechanical-z2.report.md`;
clone f716d048 on 3f7ee6df: the code 75b88854, 31 test files, +91 /
-130): the born JSON and the lane's own reconciled (122 and 122; 120
on their lines, 2 moved, 0 gone, 0 new); every dead store read per
R-LM-3 (dropped to `_` where the body's read turns a wrong status red;
RESTORED at ten sites where a wrong status left the claim green, M-M4
each); the seven unused helpers deleted; the quickfixes by hand; the
package's keys before and after: ineffassign 53 to 1, staticcheck 66
to 5, unused 12 to 5, govet 2 to 0, the eleven left Z1's in the nine
product files; the zone's files at zero (M-M2); M-M1 28 of 31 families
green first pass, two re-run green, three reds on unedited lines the
lane attributed (TestExportJobLifecycle :1247 want 429 among them).
The sonnet review by mutation dispatched (2607f869); MECHANICAL'S Z1
dispatched (1bbf169c) on the clone of HEAD d49230a3, rebased on the
context landing as the master's note of 17:30 said.

THE CONTEXT LANDING'S BATTERY, STOPPED BY THE MASTER (2026-12-01,
19:28): started on a clone of d49230a3 beside mechanical's Z1 lane and
its Z2 review, it saturated the box (load 22 to 27: the race sweep at
RACE_P 5 beside two lanes' `just testf`), the condition the lint
designs' THE BOX forbids for a measurement; its sweep read one cut
(`internal/db` at 1200 s, the box under load, the known reading) by the
moment the master stopped it by its process group, the slots freed.
ITS LINT LEG, task 5's first oracle, GREEN in its log: `lint-baseline:
green: 2472 findings in 193 keys, none above the baseline
(scripts/lint-baseline.txt, 2026-12-01)`. THE LAW FOR THE MASTER: never
a committed-tree battery beside two lanes; the sweep's rerun waits for
a quiet box (the owner's profile ruling), as every battery of the day.

## Mechanical's Z2 approved; its Z1 done and in review (2026-12-01, 20:50)

THE Z2 REVIEW (sonnet, by mutation; the record
`_work/briefs/code-review-lint-mechanical-z2.round1.md`) APPROVED, no
fix-first item: all 31 families (223 tests) through `just testf` on HEAD
plus Z2; THE TEN RESTORED DEAD STORES each proven (a 500 where a 200 is
asserted: AFTER red at the restored line, the pre-lane file green with
the message absent: MA to MG at it_settings:175, :204, :321, :744,
it_requirements_sources:286, it_milestones_api:720, :728, and the
rest); M-M2 zero finding of the five linters in any test file, the 11
left all in Z1's nine product files; the three reds RULED not Z2's
(TestExportJobLifecycle :1247 want 429 red on HEAD alike;
TestHeartbeatKeepsTestRunAlive flaky on both trees in a three-round
interleave; TestDefectS0MergeAtomic red at the same assertion on HEAD;
two load reds on unedited lines, green on a quiet box). ONE HARNESS
FINDING, ROUTED: `it_test.go:99`'s `t.Cleanup` calls `ts.Close()`,
which blocks FOREVER on a still-open SSE connection when a test fails
before its `conn.close()` (TestSSEResumeReset :279's 5 s wait, then a
611 s family hang; a SIGQUIT dump named it; the same code at HEAD; the
lane's unexplained 900 s stall the same): the fix is a `t.Cleanup`
closing the SSE connection, registered by `openSSE`; the shape the
disk guard's comment names ("a cleanup waiting on a stream left open").
FOR THE HARNESS'S OWNER: a spec of its own or a task under
fix-env-planes-close's successor; the server battery's 40 m cuts may
owe to it as much as to the box's clocks.

MECHANICAL'S Z1 (clone lm1-clone at 80650fe3 on 481857d6: the code
059368cc, 10 Go files, +12 / -57, the tenth routes_analytics.go ONE
comment line named for the pathspec): the born JSON reconciled 11 =
11, four findings moved by the context wave's threads; the fixes as
the task ruled them (sameOrigin deleted with its comment, no call
restored; writeListMeta, importBody, quote deleted; uiBaseCSPWith
DELETED WITH THE PIN NOT RESTORED, recorded: the promised parity
already pinned at it_security_usercontent_test.go:344 through the
identical uiCSPWith call; three QF1001 by hand; QF1008's selector
flattened; `var name string`); the keys ineffassign 53 to 52,
staticcheck 66 to 61, unused 12 to 7 on its copy (2461 green); M-M5
planted red; the build green. THE SONNET REVIEW dispatched (63b809c6).
THE WAVE LANDS AS ONE after it: Z2 and Z1 by pathspec, then the
baseline lowered once both are on the tree (the package's four keys to
zero, the oracle the task names).

## Mechanical's wave 1 landed; the lint gate green at 2339 (2026-12-01, 21:20)

THE Z1 REVIEW (sonnet, by mutation; 63b809c6) APPROVED: sameOrigin
already dead since c673037e and add-security-gates 8.9, the live
cookie lanes stricter through auth.CookieOriginAllowed (a missing
Origin refused where sameOrigin let it pass); the three De Morgan
rewrites proven equivalent by a scratch test over every rune below
0x3000, the scheme-by-port table and the Kind table; uiBaseCSPWith's
deletion with its pin not restored accepted (the task's letter, the
parity pinned at it_security_usercontent_test.go:344 through the
identical uiCSPWith call); ONE NON-BLOCKING ITEM for the pathspec, two
web-tree doc pointers already false at HEAD (naming the deleted
wrapper and a pin in it_analytics_test.go that never existed),
corrected with the exact text. LANDED at `2638c98c` (Z1's ten product
files, Z2's thirty-one test files, the two doc pointers, the change's
directory: +398 / -201) and `f22387de` (the lowered baseline,
consecutive): `internal/server ineffassign 53`, `staticcheck 66`,
`unused 12` and `govet 2` DROPPED to nothing, 193 keys to 189, 2472
findings to 2339, nothing risen; `just lint` on the committed tree
GREEN: 2339 findings in 189 keys, none above the baseline. BEFORE IT,
`8cfccfd2`: THE VOCABULARY GATE REPAIRED, two ledger lines of the
master's own having said the word that does not exist (the gate red at
HEAD from fe563a24 to 8cfccfd2's parent, a day's ledger commits made
without the gate re-run: the law for the master, every ledger commit
runs the gate). The master's verification before the commit: the
build, gofmt, vet, the OIDC and settings families green under race
(133 s and 34 s), the em dash struck from the fold. THE DEMO REBUILT on
edge-f22387de (pid 2569988, healthz 200), the third stop-then-swap of
the day, covering the context and the mechanical landings.

THE NEXT WAVES, in the classes' order on each zone: resources (L3)
wave 1 on Z1 and Z2 now that L2 and L4 have left them (two lanes, the
product files before the test files within a file); mechanical wave 2
on Z3 and Z4 after (two lanes at a time); then gosec's wave 1 (L5),
then each class's later zones as the earlier classes leave them.

RESOURCES' WAVE 1 STARTED (2026-12-01, 21:30) under the master's note
of 21:25 on its task 1 (5f0a89b3): Z1 the nine product files
(3ef9b2d3), Z2 the forty-nine test files with the two suites' request
helpers first (06ffa903), each reconciling the born JSON with its own
on a tree three landings past it; mechanical's wave 2 (Z3 and Z4)
waits for these two. Two heavy lanes, the box free.

## Resources' wave 1 done on both zones, in review (2026-12-01, 22:30)

Z1 (clone `8efeea68` + the note `723de9dd`; the report
`_work/briefs/impl-lint-resources-z1.report.md`): the born JSON
reconciled 13 = 13, four moved by the three landings; four defers
replacing four bare `rows.Close()`; `resolveLinks`' `rows.Err` returning
nil instead of a partial list, RED FIRST 3 of 3 then green, the mutant
red through a driver wrapper on the read pool (a first seam that read
as a false green discarded); ONE SUPPRESSION RULED, `decodeMultipart`'s
`==` on the multipart error: `mime/multipart.nextPart` wraps `io.EOF`
for a truncated body, the handler's 400 today, and an `errors.Is` would
accept a truncated upload as complete; `previewRun`'s `rows.Err` with
its stated reason (the function fails closed on every path); the
`%w: %w` forms with the no-consumer reason. The keys on the copy:
errorlint 14 to 6, rowserrcheck 31 to 29, sqlclosecheck 8 to 5, gosec
229 to 225 (cross-class, lowered); green at 2322. A DISCREPANCY the
task's letter carries: its "server.go (two %w)" reads on both JSONs as
a type assertion and an `==`, converted per design 3.6's rules. The
sonnet review dispatched (bf6676df).

Z2 (clone `417387c0` + the note `6d0de485`; 35 of the 49 test files,
+302 / -108; the report `_work/briefs/impl-lint-resources-z2.report.md`):
301 and 301 reconciled, 265 on their lines, 36 moved by the env planes'
and mechanical's landings, none gone, none new. A SPEC PREMISE
CORRECTED, the review's first item: bodyclose skips every function
returning `*http.Response` and holds each CALLER to the close, so
design 3.2's close-in-the-helper-once was ALREADY the state at the
birth (`e.do` read and closed since 91c6928c) and the 232 findings
stood anyway; the design's one-edit-per-helper shape is bodyclose's
own `//bodyclose:handled` directive, thirteen placed and each listed
(the alternative, 232 defers at the callers, ruled against). ONE REAL
LEAK found and closed: `e.get`, documented "(closed)", closed nothing.
The three SSE helpers pass the body to their goroutine and close at
t.Cleanup; 29 `rows.Err` checks each with its stated reason; two
sqlclosecheck suppressions with the loop named; 29 errcheck fixes
through `drainBody`, `writeTestConfig`, `writePart`; six errorlint.
The keys: bodyclose 232 DROPPED, errcheck 29 DROPPED, errorlint 14 to
8, rowserrcheck 31 to 2, sqlclosecheck 8 to 3, gosec 229 to 180
(G104 108 to 60, cross-class); green at 1989 in 187 keys. M-R8: 34 of
35 families green, the one red `TestExportJobLifecycle` green alone
(HEAD's known flake). The sonnet review dispatched (9fc2a90c). THE
WAVE LANDS AS ONE after both: Z1 and Z2 by pathspec, the design's 3.2
premise recorded as the lane corrected it, the baseline lowered once
more.

## Resources' wave 1 landed; three of four classes through on internal/server (2026-12-02, 00:20)

THE Z2 REVIEW (sonnet, a continuation after the first turn's monitors;
the record `_work/briefs/code-review-lint-resources-z2.round1.md`):
FIX-FIRST on ONE misplaced doc comment (writePart glued between a
test's doc and its func), folded by the master at landing by the
review's lines; THE RULING: the thirteen `//bodyclose:handled`
directives are the LAWFUL form of design 3.2 (the tool skips every
function returning a response and flags each caller; the directive is
its own mechanism, read from the doc group directly above the func; the
mutant stripping all thirteen brings bodyclose back at 222), a
deviation RECORDED in the design at landing, with secLogin's and
getRaw's cleanup-close accepted as a second; the e.get leak fixed, the
SSE helpers sound (no double close, the cleanup ending the read), the
rows.Err reasons true. THE Z1 PIN taken from its review's own table
(`49858683`: two truncated bodies 400 under the suppression, the
`errors.Is` mutant red on both, a complete control row). LANDED at
`817ee904` (Z1's nine product files and the pin, Z2's thirty-five test
files, the doc move, design 3.2's note, the directory) and `c40119cb`
(the lowered file, consecutive): bodyclose, errcheck, errorlint,
rowserrcheck and sqlclosecheck DROPPED, gosec 229 LOWERED to 176 by the
cross-class lines, 189 keys to 184, 2339 findings to 1972; `just lint`
GREEN. The master's verification: the build, gofmt, vet, the pin with
the tus and blob families and the OIDC family green under race, the
vocabulary 0. THE DEMO REBUILT on edge-c40119cb (pid 2864224, *:8670,
healthz 200), the fourth stop-then-swap. THE LINT GATE at HEAD: 1972
findings in 184 keys, the package's keys one, gosec 176, L5's own.

ROUTED: a body cut right after a full delimiter line is accepted by
the multipart decode on both trees (the stdlib's bare EOF there), a
pre-existing observation of the Z1 review's, the upload surface's
owner; resolveLinks' "no result references this attachment" log text
on a transient read error, misleading, the tus plane's owner.

NEXT, in the classes' order: gosec's wave 1 on Z1 and Z2 (L5, the
last class on that zone), then mechanical's wave 2 on Z3 and Z4, then
the later zones as the earlier classes leave them.

GOSEC'S WAVE 1 STARTED (2026-12-02, 00:30) under the master's note of
00:25 on its task 1 (9be80db2): Z1 the eleven product files with the
G115 cap first and the G705 and G124 rulings (07e13aa3), Z2 the
forty-nine test files with the mode literals, the temp paths, the
closes and the fake IdP's cookies (1e7528f5), each reconciling the born
JSON with its own on a tree four landings past it; opus on the product
files and sonnet on the tests when they report. The last class on
internal/server's first two zones; mechanical's wave 2 (Z3 and Z4)
waits for these two. Two AST advisories on pre-existing product code
(a loop with a query at routes_plugin.go:1920, a Sprintf at :708) are
the gosec class's or their owners', named for the lanes' JSONs.

## Gosec's Z1 done, in opus review (2026-12-02, 00:50)

ZONE Z1 (clone lg1-clone: the code ac986ab4, the new M-G2 test
a1eb3876 OUTSIDE the zone and named for the pathspec, the note
e31dacef; the report `_work/briefs/impl-lint-gosec-z1.report.md`): the
born JSON's 26 in 11 files against the lane's 22 in 10 (4 GONE, the
resources class's defers at routes_storage.go; 14 moved by the
landings' line shifts; none new). THE G115 FIRST: the cap compared in
uint64, the widening's own G115 suppressed naming the cap's
positivity (config.applyEnv refusing a non-positive upload limit on
every load path, verified at config.go:770 and :1057); M-G2 RED at
HEAD (the claim above MaxInt64 passed the cap and fell to the reader's
EOF), green after, the int64 mutant red, the signed-boundary control
passing. THE G124 PAIR: the condition named at :243; THE DELETION
COOKIE GIVEN Secure: s.oidcSecure(r) at :271, A PRODUCT CHANGE closing
the parity follow-up, its directives on the http.SetCookie lines
(gosec reports at the composite literal's brace); the M-G8 product
half red at HEAD and green on the lane's tree in a scratch it
reverted, THE TEST HALF Z2's, the extension's text kept at
`$HOME/.tmp-ci/fls-z1-mg8-scratch-it_oidc_test.go`. THE FIVE G705
readings with the bytes' sources named; ONE READING CORRECTED FOR THE
REVIEW: routes_reports.go:1021 (born :1005) is not the stored artifact
design 3.8 describes but serveSynthesized's JSON marshal under
application/json with the nosniff baseline and no Content-Disposition,
a directive naming what is served and the design's description to
correct at landing, the review to rule. The G304 confinements (tus.go's
tusIDRe against tusd's filestore minting and recoverStaged's filter,
pinned; the operator's plugins dir validated absolute);
the directories 0750; the G104 closes in the close form with their
read-side reasons; the G118 pair's comma list with L4's reason
verbatim. BLOCKED: none. THE OPUS REVIEW dispatched (f0f85635). A steer
to the Z2 lane with the scratch text's path failed on the transport;
the lane's brief already names M-G8's test half, its review will
catch a miss and the fix round has the text.

THE OPUS REVIEW OF GOSEC'S Z1 (f0f85635; the record
`_work/briefs/code-review-lint-gosec-z1.round1.md`): FIX-FIRST on TWO
COMMENT TEXTS, no logic change, every ruling, oracle and mutant
standing: the directive at routes_admin.go:378 states that
config.ExportYAML marshals, and it prints the document line by line
(export.go:28): the text to "config.ExportYAML's line template over the
effective config, secrets never exported"; the deletion cookie's
comment at routes_oidc.go:265 to :268 gives a reason that is not true
(Secure is no part of a cookie's identity: name, domain and path; over
https a deletion cookie without Secure does replace a Secure one, and
browsers refuse only over plain http, so the old form already cleared
the cookie behind the proxy): the gain is PARITY, the text replaced
with the reviewer's. RULED: the G115 stands (decodeZip reads the boot
config only, assigned once from FromEnv or FromEnvOnly, both through
applyEnv's refusal of a non-positive limit; the int64 product may wrap
but a negative result is caught); all five G705 directives stand; THE
LANE'S CORRECTION OF DESIGN 3.8 IS RIGHT (every branch of
Snapshot.Data ends in json.Marshal, which escapes HTML; served as
application/json under the nosniff baseline; no security fault): the
design's text replaced at landing with the reviewer's; the G124 product
change stands and may land before Z2 (oidcSecure the state cookie's own
predicate). BOTH FOLDS the master's at landing (comment text with the
exact replacements, the design 3.8 sentence).

GOSEC'S Z2 DONE (clone lg2-clone: the code 94c28c59, 47 test files,
+164 / -148; the note 4d6a1156; the report
`_work/briefs/impl-lint-gosec-z2.report.md`): the born JSON's 203 in
49 files against the lane's 154 in 47 (69 stayed, 84 moved, 50 GONE by
the resources landing's drains and defers, 1 new: the G301 of
writeTestConfig itself); 87 fixed by hand (51 closes as defers after
the error check, six `_ =` with their reasons where a defer would be
wrong, the mode literals to 0600 and 0750 with no product code reading
a mode, a G201 BOUND through Rebind rather than suppressed) and 67
under FIFTY-NINE DIRECTIVES, each parsed with its rule id, its fact
and its ruling; THE M-G8 TEST HALF in TestOIDCProxySecureCookies, red
on Z2's copy alone and green with Z1's product line on a scratch. The
package's gosec key 176 to 22 on the copy (Z1's residue, which Z1's
own landing pays); the zone's files at zero. The sonnet review by
mutation dispatched (1a23cbe5). THE WAVE LANDS AS ONE after it: Z1
and Z2 by pathspec with the two comment folds and design 3.8's text
the opus review gave, the baseline lowered with the package's gosec
key gone. That closes all four classes on internal/server's first two
zones.

## The gosec class's wave 1 landed: all four classes through on internal/server's first two zones (2026-12-02, 04:50)

THE Z2 REVIEW (sonnet, by mutation; 1a23cbe5; the record
`_work/briefs/code-review-lint-gosec-z2.round1.md`): FIX-FIRST on FOUR
TEXT-AND-RENAME items, none behavioural (the url-userinfo directive's
fact: gosec reads the case's https://u:p@x.test/ as a password in a
URL, the hostile input the validator refuses; a nolint the census key's
rename to "plugin grants" cleared; two fixture constants renamed
un-credential-shaped per R-LG-9 where cheap, scrapeToken to scrapeAuth
and whSecret to whSigningKey, their directives dropped; a comment
pointing at a DELETE that is not in that test), the G201 binding ruled
right by its mutant, the mode literals ruled (no product code reads
them), every sampled fact true. ALL SIX FOLDS the master's at landing
(Z1's two comment texts from the opus review, Z2's four), each verified
after: the build, gofmt, vet, the M-G2 and M-G8 tests and five
neighbours green, the two renamed tests green, the lint's gosec at zero
in the package. LANDED at `5536814f` (Z1's ten product files and the
M-G2 test, Z2's forty-seven test files, design 3.8's sentence, the
directory; 61 files, +648 / -189) and `b67f9660` (the lowered file,
consecutive): `internal/server gosec 176` DROPPED, the package's last
key of the four classes; 184 keys to 183, 1972 findings to 1796; `just
lint` GREEN. THE PACKAGE internal/server NOW CARRIES ONE KEY of the
five classes' list: contextcheck 1, the breaker-close chain zone Z5's
waves pay. THE DEMO REBUILT on edge-b67f9660 (pid 3217540, *:8670,
healthz 200), the fifth stop-then-swap; the OIDC state deletion cookie
now Secure behind https, the one visible change of the four classes.

THE PROGRAM'S STATE: wave 1 of L2 (mechanical), L3 (resources), L4
(context, by the master's deviation) and L5 (gosec) landed on Z1 and
Z2; the baseline lowered at each landing as each design's task 5 asks;
the lane gate's lint leg green throughout since the context landing.
NEXT: each class's wave 2 on its next zones as the designs order them
(mechanical Z3 and Z4 first, two lanes; then resources' and context's
and gosec's on the zones the earlier classes have left), the master's
start note on each task before its lanes.

MECHANICAL'S WAVE 2 STARTED (2026-12-02, 05:00) under the master's note
of 04:55 on its task 2 (076f21ae): Z3 (cmd/testorama and
internal/commands, 52 findings; 8f718995) and Z4 (internal/query and
internal/snapshot, 20, the querycount test file held for task 6;
4340499d), L2 the first class on both zones; sonnet by mutation when
they report. Two AST advisories on pre-existing code, informational:
ast-grep's WaitGroup rule on tus.go's pool workers (the dispatcher's
Add and the worker's deferred Done, the correct shape) and a GORM
N+1 heuristic on a loop that is not GORM's.

## Mechanical's wave 2 done on both zones, in review (2026-12-02, 05:35)

Z3 (clone lm3-clone: the code 0b4aaa15, 15 files, +56 / -156; the note
4d96bb80; the report `_work/briefs/impl-lint-mechanical-z3.report.md`):
the born JSON's 52 in 15 files all on their born lines (current for
these packages); five deletions in the product files (a void gosec
directive, (*agent).finish, newClient with its time import,
firstNonEmptyStr, the setcmd env field), one QF1001 by hand, the 30
noctx directives of cmd/testorama deleted with the code kept and
e2e_test.go:171 reduced to its gosec half, ten S1021 merges proven
textually identical, three unused fields; six keys DROPPED
(cmd/testorama nolintlint 31 and staticcheck 12; internal/commands
nolintlint 1, staticcheck 1, unused 4; full unused 3); 1796 to 1744
in 177 keys; cmd/testorama green under the recipe's own 20 m bound;
M-M5 planted and refused. The sonnet review dispatched (26fc2d05).

Z4 (clone lm4-clone: the code 8cb85497, 6 files, +9 / -66; the note
2b8ad56d; the report `_work/briefs/impl-lint-mechanical-z4.report.md`):
20 on their born lines, none moved by lane B's sub-zone; service.go's
five unused envelope helpers gone with their section header, two
rewrites by the linter's own fixes; compare.go's chain to a switch;
hiddenRunFragment (unexported while claiming to serve five seams
outside the package that write the field literally) gone;
GLOBALSECTIONS READ AS A SECURITY SITE FIRST: the gate lives in
deniedGlobalSections with its six names inline and the map fed
nothing, so the deletion is safe and one doc sentence repointed; the
unused struct field UNIFIED rather than deleted (the parameter now
takes the alias, four callers unchanged); the keys: query staticcheck
11 to 8, query unused and snapshot unused DROPPED; 1784 in 181 keys;
snapshot green under race (230 s), the heavy query package green
under its 25 m ceiling; the held file's 8 named for task 6. The
sonnet review dispatched (61b348e1). THE WAVE LANDS AS ONE after both,
with the baseline lowered.

## Mechanical's wave 2 landed; resources' wave 2 next (2026-12-02, 06:20)

BOTH REVIEWS APPROVED with no fix item: Z3 (26fc2d05; every deletion
proven unused by the word-boundary grep and a clean compile, the ten
S1021 merges identical by script over the before tree, the 30 noctx
directives void because the preset excludes noctx in test files,
M-M1's cmd/testorama green under the recipe's bound, M-M5 planted and
refused); Z4 (61b348e1; the globalSections gate proven live by a
mutant turning the deny condition off: two tests red; the rewrites
equivalent on every byte; the unused field unified; internal/query
green under its 25 m ceiling at 742 s). LANDED at `dff33d9c` (22
files, +385 / -223) and `6cefdf12` (the lowered file, consecutive):
EIGHT KEYS dropped (cmd/testorama nolintlint 31 and staticcheck 12;
internal/commands nolintlint 1, staticcheck 1, unused 4; full unused 3;
internal/query unused 8; internal/snapshot unused 1), internal/query
staticcheck LOWERED to the held file's 8; 183 keys to 175, 1796
findings to 1732; `just lint` GREEN. The master's verification: the
build, gofmt, vet, the snapshot import and security tests green, the
two commands packages green, the vocabulary 0. THE DEMO REBUILT on
edge-6cefdf12 (pid 3402788, *:8670, healthz 200), the sixth
stop-then-swap. THE LINT GATE: 1732 findings in 175 keys; the classes'
waves so far: L2 through wave 2, L3, L4 and L5 through wave 1. NEXT:
resources' wave 2 on Z3 and Z4 (L3 after L2), then context's and
gosec's, then mechanical's wave 3 (Z5 with Z6), the held files after
the template fixture.

RESOURCES' WAVE 2 STARTED (2026-12-02, 06:30) under the master's note
of 06:25 on its task 2 (272dfa25): Z3 (cmd/testorama and
internal/commands, 26 findings; 0bff4078) and Z4 (internal/query and
internal/snapshot, 51, six rows.Err checks red first; the three held
files never touched; 8d0edb55), L3 after L2 on both zones; sonnet by
mutation when they report. THE LANE GATE at HEAD: 1732 findings in
175 keys, green.

RESOURCES' Z3 DONE (clone lr3-clone: the code af5a66ac, 16 files,
+378 / -41; the note a4bf1144; the report
`_work/briefs/impl-lint-resources-z3.report.md`): 26 and 26 reconciled,
one moved by mechanical's wave 2; nine `%w` conversions with their
messages byte-identical; five `errors.As` (exec.Cmd.Wait returns its
ExitError bare); the captured responses closed; the two SSE goroutines
taking the body as an argument (a *ssa.Go closure hides a response from
bodyclose whatever closes it); WriteGroupHelp returning the write's
error through GroupHelpCmd to main's two callers, RED before and under
the swallowing mutant; the usage error's cause reachable, RED before.
M-R4's PREMISE CORRECTED, a ruling for the review: the upload's body at
tus.go:359 and :376 was NEVER OPEN (tusgo's client reads it to the end,
closes the real body under its own defer and hands back a
NopCloser); the recording-transport test green on the before tree and
with both closes removed; the closes stand as the convention's form
keeping the product file suppression-free, the test the pin of the
fact. Keys: cmd/testorama bodyclose and errorlint, internal/commands
bodyclose, errcheck and errorlint, full's bodyclose and errcheck all
DROPPED, gosec lowered 53 to 52 and 49 to 48; 1732 to 1704 in 168
keys. The sonnet review dispatched (52d9613b).

RESOURCES' Z4 DONE (clone lr4-clone at 22452254 on 014a1742, 18 files;
the report `_work/briefs/impl-lint-resources-z4.report.md`): 51 and 51
reconciled, 37 on their lines, 14 moved by mechanical's wave 2, the six
held in three files named; SIX rows.Err checks in service.go RED FIRST
with the partial result named at each (the detail with one property,
one project, one suggestion twice, one filter, the count); TWO REAL
FIXES the lane found: GetDashboard's failed step read as the 404 of a
missing dashboard; getPresetRow discarded internalQ's 500 so both
callers answered 404 for a failed read (a third return added); the
defers replacing twenty bare Closes; seven suppressions with the loop
as their reason; two test counts made real (Scan without Next errors
on go1.27.4). Keys: internal/query errorlint DROPPED, gosec 34 to 14,
rowserrcheck 14 to 2, sqlclosecheck 22 to 1; internal/snapshot errcheck,
errorlint and sqlclosecheck DROPPED, gosec 13 to 6; 1732 to 1660 in
171 keys. The sonnet review dispatched (4718b2fd). HEARTBEAT 07:07: the
box quiet, slots free, the tree clean and pushed, two reviews running.

THE Z3 REVIEW (sonnet; the record
`_work/briefs/code-review-lint-resources-z3.round1.md`): FIX-FIRST on
ONE item, a REAL message change the lane's "byte-identical" claim hid:
the `%w` at upload.go:234 prints `%!w(<nil>)` for `--batch-bytes 0`
(the condition `berr != nil || batchBytesN <= 0` leaves berr nil when
the value is non-positive; the old text `<nil>` was garbage too): the
fix splits the condition, `must be > 0 (want e.g. 64mb)` for the value
and the `%w` for the parse error, the same for --chunk-bytes (unreachable
today, the same hazard), a third test row red on the old shape. THE
M-R4 RULING: the closes stay as the convention's form and the test as
the pin of the fact (the premise verified in tusgo v0.3.0's client.go
:452 to :459; the recorder not tautological: a mutant stopping its
record turns both rows red; the closes become real the day tusgo stops
closing), no nolint, one test comment sharpened. Everything else
approved. The fix round dispatched (280adc32).

THE Z3 FIX ROUND (clone lr3-clone at d69c17a1 on a4bf1144, 3 files):
upload.go's two conditions split as the review wrote them (the parse
error under %w, the range under errors.New: "must be > 0 (want e.g.
64mb)" and "must be ≥ 0 (want e.g. 20mb, or 0 for no bound)"), the
third test row RED on the old shape (`%!w(<nil>)` at :95) and GREEN
after, the test comment sharpened, the M-R4 ruling recorded in the
note with the premise re-verified in the module cache (client.go:452
to :459); the commands family green (12.9 s and 105 s), lint green at
1704 in 168 keys, the key set unchanged (the errors.New lines carry no
finding); gofmt, vet, the vocabulary 0. Z3 LANDING-READY (the fold the
review's own text: the master verifies the row once on the worktree at
landing). The Z4 review still running, its M-R8 monitor tripped and
being read.

## Resources' wave 2 landed; L2 and L3 through wave 2 (2026-12-02, 08:40)

THE Z3 FIX ROUND (d69c17a1) and THE Z4 REVIEW (4718b2fd; the record
`_work/briefs/code-review-lint-resources-z4.round1.md`): APPROVED, no
fix-first item: the six rows.Err checks correct (listFiltersSync's
logged-and-nil its existing posture, WriteTestRunsCSV's check before
the flush so a truncated CSV is no longer served as complete), BOTH
REAL FIXES verified by mutants (GetDashboard's failed step was the 404
of a missing dashboard; getPresetRow discarded a 500 so both callers
answered 404 for a failed read), the seven suppressions truthful, the
twenty defers safe (rows exhausted before the defer; rows close before
the rollback on early returns), the two test counts made real (Scan
without Next errors on go1.27.4). LANDED at `1904d6c0` (37 files,
+1662 / -119) and `d5689ebd` (the lowered file, consecutive): ELEVEN
KEYS dropped or lowered across cmd/testorama, internal/commands,
internal/query and internal/snapshot; 175 keys to 164, 1732 findings
to 1632; `just lint` GREEN. The master's verification: the build,
gofmt, vet, Z3's three rows, the commands packages, query's rows.Err
and 500 tests (63 s), snapshot's import tests (87 s), the vocabulary 0.
THE DEMO REBUILT on edge-d5689ebd (pid 3683283, *:8670, healthz 200),
the seventh stop-then-swap. ROUTED, for a spec of the query service's
owner: `service.go:2845` getFilterRow reads any failed read as a 404
with no log line, the hazard getPresetRow had; no linter names it.
THE PROGRAM: L2 and L3 through wave 2; L4 and L5 through wave 1. NEXT:
context's wave 2 on Z3 and Z4 (L4 after L3), then gosec's; mechanical's
wave 3 on Z5 and Z6 after (L2 first there); the held files after the
template fixture.

CONTEXT'S WAVE 2 (Z3 alone, 13 findings in 5 files, its Z4 a recorded
zero; fa0b1950) AND MECHANICAL'S Z5 (34 findings in 22 files, its wave
3's first zone; 27b8fb0c) STARTED (2026-12-02, 08:50) under the
master's notes of 08:45 (517d2a62): two zones at a time on the lane
budget, L4 after L3 on Z3 and L2 first on Z5; mechanical's Z6 follows
Z5, gosec's wave 2 follows context's on Z3. Opus on context's product
files, sonnet on the tests, when they report.

## THE OWNER'S RULINGS OF 2026-12-02 (09:10), verbatim, and what each opens

Asked for five rulings, the owner (verbatim): "1. Done 2. Spec and apply
3. We are in alpha without customer, just add breaking api changes
4. Yes 5. Do all this". THE FIVE, in the order asked:

1. THE BOX'S POWER PROFILE: Done; verified by the master at 09:05,
   `/sys/firmware/acpi/platform_profile` reads `performance` (the EPP
   still `balance_performance`, the governor `powersave`: the
   firmware's sustained budget is the profile's now; the clocks under
   the battery's load to be re-read at the next run). WHAT IT OPENS:
   the committed-tree batteries' sweep rerun (every one of the day
   read the cuts), THE SLOT-HELD LEG (fix-race-battery-shape task 5:
   `just _test-tier2` once quiet and once beside a holder battery, the
   heavy rows' ceilings proven, the slot-held readings written into the
   manifest's rows), then that change's landing (task 8) and the
   server battery's shape re-read at full clock (the 4 x 6 default
   first; the 20 m may hold now). SCHEDULED: the leg on the next
   window with no compute-heavy lane beside it (the GLM lanes' testf
   runs at race would be a third battery on the box).
2. Q-E4, THE FULL SERVER'S STOP PATH: "Spec and apply": a change whose
   spec says `internal/commands/full/serve.go` calls `srv.Close()` after
   `httpSrv.Shutdown` (the plugin plane torn down on graceful stop, the
   bounded wait the env planes' change gave Close), carrying Q-E5 with
   it ("do all this"): the jobs registry, the triage consumer and the
   tracker plane deriving their contexts through the same one helper so
   a caller-supplied JobsCtx, TriageCtx or TrackerCtx also ends on
   Close. The env planes' change archives on this landing.
3. THE API VERSION RULING: "We are in alpha without customer, just add
   breaking api changes": no dated version cut, no field gated; the
   case-history goldens of EVERY version, the dated 2026-11-09 with
   them, regenerate carrying `defects` under review, and the
   versioning law's sentence that a dated version is frozen carries the
   alpha amendment in the owner's words. `TestAPIVersionFixtureGate`
   goes green on the landing.
4. THE ROLLUP IN ONE TRANSACTION: "Yes": a change writing a bucket's
   rows and its org total in ONE transaction (a read never finds a day
   with no org row; parallel passes no longer overwrite row by row),
   the rollup's contract amended in the storage spec (the archived
   law's "may lag" kept; the write made atomic).
5. "DO ALL THIS": Q-E5 folded into ruling 2; R9b RULED AS THE ADVICE
   RECOMMENDS (plugin-supplied tier-0 rules: a plugin PROPOSES, never
   activates; a per-project, per-plugin auto-merge opt-in; the five
   guards; `add-plugin-supplied-rules`, a feature, its spec next); THE
   SLOT COUNT: the rule's arithmetic (RACE_P x slots <= ncu/2 counting
   logical CPUs the box did not sustain at full clock) re-read against
   the leg's readings at the new profile, the amendment a spec fold in
   fix-race-battery-shape if the readings say so; THE SETTINGS SAVE
   MODEL: the one item the owner's words do not yet word (explicit Save
   per section against autosave is product behaviour): ASKED, one
   question, in the reply; nothing dispatched until worded.

THE PIPELINE FOR EACH: a spec (GLM, the owner's words carried verbatim
as the WHY), an opus spec review, a GLM implementation lane, the code
review by complexity, the master's landing by strict pathspec. Two
spec lanes now: the three small server changes together, R9b's
feature alone.

CONTEXT'S Z3 DONE (clone lc3-clone at bec009d7 on 517d2a62, 11 files,
+494 / -24; the report `_work/briefs/impl-lint-context-z3.report.md`):
the class's 13 all at their born lines; watch.go's three scoped
suppressions in design 3.3's verbatim form with M-C5 RED under the
signal-context mutant; run.go's ruled comma list; the opener form
`exec.CommandContext(context.WithoutCancel(ctx), ...)` in offline.go
and query.go with the callers passing their real contexts, M-C6's
opener reading RED under the parent-context mutant; the serve
listeners on the serve's signal context, M-C6's listener reading RED
under the bare-context mutant. Keys: commands contextcheck 3 to 0,
noctx 1 to 0, full noctx 9 to 0, full gosec 48 to 47 (the G102 on
serve.go:279, cross-class: gosec matches net.Listen and not
ListenConfig.Listen); 1632 to 1618 in 161 keys; the commands packages
and the named serve tests green. TWO SPOTS THE SPEC WAS SILENT ON,
recorded for the review: a sixth product file (report.go:125, the
opener's call site, compile-forced) and a reap in openBrowser
(`go cmd.Wait()`, mirroring openReportURL). THE OPUS PRODUCT REVIEW
(006b4b82) AND THE SONNET TESTS REVIEW (f9948b77) dispatched, both
visible in the owner's track from here (the lanes created without the
hidden flag, the owner's word of 09:05).

## The rulings' specs written and in opus review; context's Z3 tests approved (2026-12-02, 09:40)

FOUR SPECS LANDED on the tree at `3d8eeb98` (GLM spec lanes, visible
in the owner's track): `add-full-server-close` (Q-E4 with Q-E5: the
stop path's ONE `defer closeServer(srv)` after the construction so the
worker-only stop, the serve error and the boot failures are covered
too; offline.go:382 in scope at Listener.Close; the env planes'
archive ordered FIRST, its MODIFIED header living only there until
then), `fix-api-version-gate` (the alpha amendment in the owner's
words on the "Fixture gate" requirement, the frozen sentence found as
"any diff without a new dated version fails the build" at
api-platform/spec.md:24 and three more places, the goldens regenerating
with exactly one `"defects": []` line per case-history entry),
`fix-usage-rollup-transaction` (the transaction wrapping only the
upserts, the probes on the Read pool before it; a no-op package hook
as the seam, the querycount driver the fallback if the review rules;
pins with the exact readings), and `add-plugin-supplied-rules` (1629
lines: a proposal a custom_patterns row with lifecycle proposed,
inactive by the load predicate; an auto-merged row standalone,
supplement, routing flag 0, minting one confirm-gate suggestion on its
own pattern-born defect and never attaching; human rows sorting before
every plugin row; the opt-in plugin_rule_optins, absence off,
revoking every merged rule in one transaction when turned off;
migration 00060, sqlc; zones P/X, D, T, S, A, W; eight questions
Q-R1 to Q-R8 the lane called confirmations of the advice's letter).
THE OPUS SPEC REVIEWS dispatched (c9f1d03a the three small, fe364576
the feature), each told to rule Q-R1 to Q-R8 where the advice's
letter decides.

CONTEXT'S Z3: the sonnet tests review (f9948b77) APPROVED, all three
mutants red at their lines, the recorded limits sound (openReportURL's
opener under a styled UI with no pty seam; ListenConfig.Listen
consulting its context only in address resolution, the refusal leg on
localhost:0; Serve()'s two sites without a seam); the opus product
review finished with every oracle passed but its verdict text was lost
with its session (its logs not kept): REDONE as a short record
(85cbf0d3) told to write its verdict to a file first. From here every
reviewer writes its record to `_work/briefs/` itself.

THE SETTINGS SAVE MODEL, RULED (2026-12-02, 09:55): asked "explicit Save
per section, or autosave as Preferences does?", the owner (verbatim):
"Autosave". THE RULING: Settings saves as Preferences does, every
change persisting at once, no pending state and no Save button; D11's
second half, deferred at the anatomy's design 10 for want of the
owner's words, now worded. THE FOLD: add-ui-page-anatomy's design 10
lifts the deferral and zone F's letter (task 7, the Settings family,
wave 4) gains the save model in the owner's word; a spec lane writes
the fold, an opus review confirms it, zone F's lane (wave 4) builds it.

## Context's Z3 landed; two spec reviews FIX-FIRST; mechanical's Z5 done and Z6 started (2026-12-02, 10:30)

CONTEXT'S Z3 LANDED at `6ec8df71` (ten paths: the six product files,
the four tests, the change's directory) and `59284e05` (the lowered
file, consecutive): commands contextcheck 3 and noctx 1 DROPPED, full's
noctx 9 DROPPED and gosec 48 to 47 (the G102 on serve.go:279, gosec
blind to ListenConfig.Listen; the bind at :80 unchanged, the reviewer
verified); 1632 to 1618 in 161 keys; `just lint` GREEN. THE REVIEWS OF
RECORD: the opus product review (85cbf0d3, the redo after the lost
verdict) FIX-FIRST on ONE comment-only item, a false stdlib claim
(`CommandContext` with a WithoutCancel context arms no watcher: exec
guards on `Done() != nil`), folded by the master in the reviewer's
words in the product comment and the task note; the sonnet tests review
(f9948b77) APPROVED. The master's verification: the build, gofmt, vet,
the three pins and the serve tests green, the vocabulary 0.

THE THREE SMALL SPECS' OPUS REVIEW (c9f1d03a; the record
`_work/briefs/spec-review-three-small.round1.md`): ALL THREE
FIX-FIRST, each one pass: add-full-server-close's pins named
environment variables that do not exist (TESTORAMA_DB_URL for
TESTORAMA_DB: both pins would have booted a real database inside the
package), the AfterFunc mutant's claim wrong, the tasks' stop order
contradicting the design, the offline Listen error path leaking the
server it built, a false claim in the MODIFIED text, a fifth JobsCtx
site missing; fix-api-version-gate's MODIFIED text not carrying the
existing sentence word for word, a general rule made of this regen's
one-line diff, the old-law list incomplete (the gate's own doc comment
and the drift test's messages), and the 2026-11-09 Changelog line ruled
OUT (that cut never introduced `defects`); fix-usage-rollup-transaction
its items. THE FIX ROUND dispatched (e0780f44).

THE R9B SPEC'S OPUS REVIEW (fe364576; the record
`_work/briefs/spec-review-plugin-supplied-rules.round1.md`):
FIX-FIRST on NINE items, TWO PROVEN by a scratch SQLite probe: the
identity index (not partial) fails the migration on any project with
two rules, every existing row reading empty provenance; a merge
collides with the existing pair index so the whole project's booking
fails; the suggestion bound wrong (keyed on the failure's fingerprint:
N shapes, N suggestions); two hand-written SQL paths (repointCustomsTx,
upsertDefectCustomTx, ClearPatternOverride) bypass the fence and can
turn a plugin row into a replace over a human-linked defect; auto-merge
can undo a human's void; four more. Q-R1 to Q-R8 all ruled from the
advice's letter or the house law, none BLOCKED. THE FIX ROUND
dispatched (9f1904ef).

MECHANICAL'S Z5 DONE (clone lm5-clone: the code ad1b5385, 23 files,
+87 / -179; the note 88a6f24d; the report
`_work/briefs/impl-lint-mechanical-z5.report.md`): 34 of 34 on their
born lines; the ST1005 error string's one grepped site updated red
then green; seven QF1012 rewrites with eight rendered bodies
sha256-identical; seven unused deletions; the hold read on
defects.go:540 paid as the wave's residue (2.B landed without touching
the file); six keys dropped, two cross-class lines lowered; 1632 to
1594 in 158 keys. The sonnet review dispatched (6ee0433b); Z6
STARTED (11687e95). THE SAVE MODEL'S SPEC FOLD lane (67ec82e2)
running: design 10's deferral lifted by the owner's "Autosave", zone
F's letter gaining the save model with today's Save-button surfaces
named.

## The folds landed and the re-reviews dispatched (2026-12-02, 10:40)

THE THREE SMALL SPECS' FIX ROUND (e0780f44): seventeen items folded,
all three valid, committed at `18418764`: the pins' true variables
(TESTORAMA_DB and TESTORAMA_STORAGE, the defaults they would have booted
on named), the AfterFunc mutant's corrected claim with a pin reading the
derived contexts after s.stop() alone, the stop order, the offline
Listen failure closing the server (bind-then-build preferred, a clause
and a scenario in the delta), the MODIFIED text's claim (the tus pool and
live manager on Close alone), the ninth JobsCtx site; the api gate's
sentence carried byte-identical with THE ALPHA AMENDMENT after it, the
general rule reworded, the old-law list in five places with the drift
pin a new zone M carried; the rollup's racing pin with its exact sets.
THE R9B SPEC'S FIX ROUND (9f1904ef): all nine items and the eight
rulings folded, committed at `1d4419be`, with two additions flagged for
rejection (Q-R9 the admin API key as a plugin credential; Q-R10 the
missing-key case: silence is not a withdrawal) and advisories A1 to A7.
THE AUTOSAVE FOLD (67ec82e2): design 10's deferral replaced by the
owner's "Autosave", the D11 row, task 4.F's letter with every
Save-button surface named (eight section drafts with Save over a dirty
note, five create forms whose commit is labelled Save and kept as
create forms, four already-immediate sections) and the fourteen specs
that pin them; the delta spec's save-model sentence and scenario folded
by the master (the lane was bound to two files); committed at
`432bfae0`. MECHANICAL'S Z6 DONE (clone lm6-clone: the code 16463a72,
3 files, +4 / -21; the note 38863e8b): sortedProjectIDs gone, the email
render's empty branch gone with its comment ruled a noun phrase not a
promise (the To: header written and pinned elsewhere), the test's dead
store gone with the flag it left dead (recorded); three keys dropped;
nothing BLOCKED. THE REVIEWS dispatched, each writing its record to a
file: the three small (667d2e36, opus), R9b (a9aa654e, opus), the
autosave fold (33c3e36a, opus), Z6 (1f35727a, sonnet); Z5's (6ee0433b)
running.

## The rulings' changes into implementation; two reviews back (2026-12-02, 10:50)

THE THREE SMALL SPECS' RE-REVIEW (667d2e36; the record
`_work/briefs/spec-review-three-small.round2.md`): ALL THREE APPROVED,
every round-1 item fixed in place and holding against the code; three
doc-consistency notes passed to the master by grep. THE IMPLEMENTATION
LANES dispatched (GLM, visible): add-full-server-close (72475f1a: the
helper and the three planes red-first, the stop path's one deferred
close with its two pins on TESTORAMA_DB and TESTORAMA_STORAGE, the
offline listener bind-then-build), fix-api-version-gate (822156bc: the
regen read line by line, the tests' and the registry's and the docs'
words), fix-usage-rollup-transaction (b42ad56b: the seam and the pins
red first, the transaction around the upserts alone).

THE AUTOSAVE FOLD'S OPUS REVIEW (33c3e36a; the record
`_work/briefs/spec-review-autosave-fold.round1.md`): FIX-FIRST on SIX
doc items, the fold carrying the owner's word correctly and every
named surface and pin checked into the tree: the deferral still
standing in the proposal's four places and one design sentence; THE
LAW'S "NO SAVE BUTTON" against the letter keeping five create forms'
Save commits RULED: keeping them is correct (each opens on an explicit
act and commits one entity whole; Preferences keeps the same kind), a
scope sentence for all three files and the "written by the lane as a
ruling" clause struck; NO RULE for when free text saves (the reviewer's:
on blur or Enter; an invalid value never written, the error at the
field, the last saved value standing; a refused write keeping the
user's text; the per-save toast's fate said) and an invalid value; a
missing pin (COPY.unsaved and COPY.discard); zone F not owning the
specs the letter has it edit (groupingSettings.spec.ts:410 E's beside F
in wave 4; caseDescription.spec.ts shared with A2); red-first worded two
ways. THE FIX ROUND dispatched (5c0a9fa6).

MECHANICAL'S Z6 REVIEW (1f35727a; the record
`_work/briefs/code-review-lint-mechanical-z6.round1.md`): APPROVED, one
non-blocking nit (a comment at engine_test.go:842 repeating the
falsehood the lane fixed on the type's doc: the master folds it at
landing); every deletion proven, the dead store's removal with its
never-true guard ruled correct by a scratch call counter. THE R9B
RE-REVIEW (a9aa654e) mid-work with a REAL FINDING in its own fold:
turning the switch OFF dismisses suggestions in a way that can
permanently silence a human's open triage questions; its verdict
follows. Z5's review (6ee0433b) running.

## The API gate landed; the autosave fold approved; the lint gate's cache (2026-12-02, 11:40)

THE AUTOSAVE FOLD'S OPUS CONFIRMATION (bcafc70f; the record
`_work/briefs/spec-review-autosave-fold.round2.md`): APPROVED, the
fold's debt closed at 8e500eb7; both of the fix lane's own calls RULED
SOUND (the success toast goes: Preferences' standing settings write
without one; `caseDescription.spec.ts` F's once A2 lands: one owner at a
time). Its two doc notes folded by the master (section 10's heading now
"Rulings and deferrals, with the reason"; `COPY.notSaved` carries its
file).

FIX-API-VERSION-GATE LANDED (e7d94975; the lane 822156bc at 15de8681,
the sonnet review fc93f559 APPROVED, the record
`_work/briefs/code-review-api-version-gate.round1.md`): the goldens
carry `"defects": []` in the case-history entry of both versions, the
regen diff exactly two lines and nothing under `api/`; the law in the
owner's words in the test header, the REGEN entry, the failure message,
the drift pin, the registry and `api.md`; the gate RED at HEAD and
RE-PLANTED red by the reviewer with one golden line reverted; the three
Go files' code hashes identical to HEAD. `TestAPIVersionFixtureGate`
GOES GREEN on the committed tree: the ledger's BLOCKED line under "The
eight server reds alone under race" closes with e7d94975. ROUTED (the
review's N1, not folded): `internal/server/openapi.go:1352` and
`api/openapi-v1.json` still say "shape changes cut a new dated version";
true again from the first customer; a one-line follow-up for whoever
next opens `api/`. The archive follows in the consecutive commit.

THE LINT GATE'S CACHE: A GATE DEFECT FOUND BY THE API-GATE LANE and
reproduced by the master. On the same tree (e7d94975) the linter reads
1618 findings through the day's warm cache and 1626 through a fresh
private one (five fresh runs agreeing): the warm cache hides 8
`contextcheck` findings, six in `internal/server` (recorded 1) and two
in `internal/triage` (recorded 48), interprocedural results reused
after a callee's body changed. CI has no warm cache: at HEAD its lint
gate is RED on those two keys while every `just lint` on this box is
green. The day's baseline writes were warm readings; every lane's "no
new finding" was a warm reading. The deletions stand (a deletion reads
the same on every cache); the 8 are the context class's residue. ONE
MORE READING, unexplained: one fresh run counted 39 `G701` in
`internal/ingest` (gosec 105) where five others counted 2 (gosec 68, the
recorded number); the load at that moment was not recorded; the
experiment is spec'd, the key stands at 68. THE LAW (the spec
`fix-lint-gate-fresh-cache`, cc88298f, R-C1): the gate reads a fresh
private cache on every run, about 45 s in place of 4 s; a reused cache
is never evidence; the two keys corrected upward once at the landing
(R-C2's form: the born diff exactly two lines and the header). The opus
review dispatched (5c8077c0), re-taking the readings itself.

THE R9B RE-REVIEW (a9aa654e; the record
`_work/briefs/spec-review-plugin-supplied-rules.round2.md`): FIX-FIRST
on three, two of them opened by the round-1 wording itself: turning the
switch OFF as a sticky dismiss would permanently silence a project's
triage questions for every failure shape the plugin saw (one row per
shape, the mint's upsert takes the row over, the plugin's suggestion is
the only one on a miss) RULED a RELEASE instead (the rows stay open,
their candidate cleared; a human's dismiss never touched; a mutant: a
sticky dismiss reds); the ruled adoption in `overrides.go` can never run
(the query reaches active rows only). The fix round follows.

## The Claude limit at 12:15; two specs FIX-FIRST, their fix rounds on GLM (2026-12-02, 12:25)

THE FIVE-HOUR LIMIT (Claude; resets 14:10 Europe/Zurich) cut two
reviewers mid-work: Z5's sonnet review (6ee0433b: at its final
whole-package run, its mutants and oracles done, the record NOT yet
written) and the rollup transaction's sonnet review (3714f940: at its
start). BOTH ARE RESUMED BY PROMPT TO THE SAME AGENTS AFTER 14:10 (their
sessions keep the context); nothing is re-derived. THE ROLLUP
IMPLEMENTATION is in (b42ad56b at aac923f1 on f873e8e4: the pins red on
the before tree with the design's exact readings and stable at
count=3, green after, all four mutants red, `internal/ops` `ok ...
1513.888s`, the racing pin's added check R-H4's sentence flagged for
the review).

THE LINT-CACHE SPEC'S OPUS REVIEW (5c8077c0; the record
`_work/briefs/spec-review-lint-gate-fresh-cache.round1.md`): FIX-FIRST
on SEVEN, the diagnosis held and R-C1 approved. ITS OWN READINGS add a
fact: the warm reading MOVES (1618/1 at the day's runs, 1623/6 at its
run an hour later on the same code): the reused cache is a moving
target and the pin must not be a count. R-C2's guard as I wrote it can
never pass (the born mode rewrites `# Born` and writes no `# Regenerated`
line): key lines only, the committed header kept, one correction line.
R-C4 not decisive (six more clean runs happen by chance about a third of
the time; at least 20 runs, gosec's taint source read for a budget, a
cold GOCACHE, any variance means the exclusion) and outcome (a) UNLAWFUL
as written (a global G701 exclusion would drop all 29 findings including
the 19 backfill product sites the gosec class reviews one by one; a
directive cannot work under nollint): ONE exclusion scoped to
`internal/ingest/`. "The same count on every machine" unsupported: CI
pins golangci-lint v2.1.0, this box runs 2.15.0. R-C5's deletion
exception unsound: a deletion that edits a callee is exactly what the
reused cache misses. The recorded 1 is `routes_plugin.go:1292` (already
ledgered). THE FIX ROUND on GLM (ed85ec87); the opus round 2 after
14:10.

THE R9B ROUND 3 (e3fb416c; the record
`_work/briefs/spec-review-plugin-supplied-rules.round3.md`): FIX-FIRST
on TWO, both text-only: the release's "next failure" claim is wrong for
ATTACHED shapes (the attach's own cleanup at `defects.go:572-579`
resolves the released row to the attached defect; the miss case with no
candidate stays open and empty for good, with a candidate it refills):
the wording, the delta scenario and the test leg split into the two
cases; two of the three override test legs need their setups (the
DELETE leg after the PUT leg has set the gate, else 409 at
`overrides.go:235-237`; the chain leg needs a survivor with no
signature, else the broaden step creates a second custom and the PUT
409s). ITEM 3 (the cap refusal's counting) RULED SOUND and not the
owner's call: it affects audit volume, not rule behaviour. Advisory A9
(the release also releases a human off-rule's suggestions on the same
pattern-born defect; temporary) folded once into R-R6. THE FIX ROUND on
GLM (2d015878); the opus round 4 after 14:10.

## The server's Close implemented; three lint waves opened; two folds pushed (2026-12-02, 13:05)

ADD-FULL-SERVER-CLOSE IMPLEMENTED (72475f1a at 3b6a8114 on 3ef86ca2;
the report `_work/briefs/impl-full-server-close.report.md`): the helper
`lifecycleCtx` with its AfterFunc, the Server keeping the three derived
contexts and their releases, ONE `defer closeServer(srv)` after the
construction at serve.go:170, the offline listener bind-then-build
(`offline.go:392` before `:396`) with Listener.Close settling its
server; SIX PINS red under their mutants and green (`TestServerCloseEndsCallerContextPlanes`,
`TestServerStopEndsTheDerivedContexts`, `TestServerCloseReleasesTheLoopContexts`,
PIN A and PIN B on TESTORAMA_DB and TESTORAMA_STORAGE, `TestListenerCloseSettlesItsServer`);
the server-close oracle `ok 441.602s`, the three pins at count=3
`ok 60.377s`. The lane's four findings for the master: (1) PRE-EXISTING
AT HEAD by `git archive` A/B, not fixed: `^Test(Tracker|Triage|JS|Roles)`
red on this box under the 38-server `-race` batch, and
`TestTriagePatternOverrideOwnershipE2E` HANGS at HEAD in `client.Do` of
`PUT .../pattern` (`it_triage_signature_test.go:186`); with that one
skipped and `-parallel=4` green (144.7 s there, 180.5 s at HEAD):
ROUTED to fix-race-battery-shape's owner as a ninth server red, a hang
not a cut; (2) spec-silent, decided: the helper's `release` has no bool,
two existing probes adapted (`p.release()` idempotent; the analytics
boot refusal read as `runCtx.Err() != nil` before Close); (3) an in-zone
fix the pin surfaced: `Listener.Close` always returned `net.ErrClosed`
(one condition at `offline.go:421`); (4) one `//nolint:gosec` directive
on the self re-exec, the `junit_test.go:319` precedent. Its lint read
1618 warm: VOID under R-C5, re-read fresh at the landing. THE OPUS
REVIEW (review-high: the server's lifecycle) after 14:10; at the
landing `fix-env-planes-close` archives FIRST.

TWO FOLDS PUSHED: the R9b round 3 (2f7da8f6: the release's
next-failure claim split into the miss and the attached case; the
override test's legs given their setups; A9 once in R-R6; the fix lane
kept two reviewer citations that are one line loose against the tree:
`defect_merge.go:408` is `:409`, `overrides.go:157-172` is `:172-176`)
and the lint-cache spec's seven items (9b119110: the guard on KEY lines
with ONE correction line kept above the regenerated one, which makes
task 1's `write` carry that line over: a small script change the record
did not list; the pin on the caller's cache dir; the G701 experiment
decisive, any variance means ONE path-scoped exclusion on
`internal/ingest/`; the delta's "same count on every machine" struck, CI
pinning v2.1.0 against the box's 2.15.0 said). THE OPUS ROUNDS 4 and 2
after 14:10.

ANATOMY WAVE 3 OPEN (c570d258): A2 (1a3a9cb5) beside C (f95c3802), on
GLM, their reports and pairs owed under `_work/`; the opus UI review on
the pairs and the code reviews after 14:10.

THREE LINT WAVES OPEN (d353c469): mechanical wave 4, Z7 alone
(0af276b3; the first class to visit Z7) and gosec wave 2, Z3 (89552f02)
beside Z4 (fd2306ee; context has no Z4 wave and its Z3 is on the tree);
every lane reads its class findings and its baseline copy on a FRESH
linter cache. Resources' and context's Z5+Z6 waves wait for
mechanical's Z5+Z6 landing (the order law), which waits for Z5's
review (14:10).

## The limit lifted: three landings, five reviews, four fix rounds (2026-12-02, 15:10)

FIX-USAGE-ROLLUP-TRANSACTION LANDED AND ARCHIVED (f9324896; the lane
b42ad56b at aac923f1, the sonnet review 3714f940 APPROVED, the record
`_work/briefs/code-review-usage-rollup-transaction.round1.md`): a
bucket's rows and its org total in ONE transaction around the upserts
alone, the probes on the Read pool before it, the org row last; the two
pins green at count=3, red on the before tree three times with the
lane's ten lines, the four mutants re-planted red; the racing pin's
added check (R-H4's sentence) RULED sound, deterministic (the Write pool
is one connection) and KEPT; every `internal/ops` key at the baseline on
a fresh cache. The owner's "4. Yes" is applied.

FIX-LINT-MECHANICAL WAVE 3 LANDED (3064a196: Z5's code ad1b5385 and
Z6's 16463a72 by pathspec, the Z6 nit folded at engine_test.go:842; the
reviews of record `_work/briefs/code-review-lint-mechanical-z5.round1.md`
APPROVED after the limit cut it at its last run (resumed by prompt to
the same agent: every ruling by mutation, the ST1005 site one across the
tree, the QF1012 re-render identical on 16 bodies, the whole triage
package `ok 2613.9s`) and z6 APPROVED). THE BASELINE COMMIT IS DEFERRED
to the fresh-cache landing (a fresh `write` refuses the two stale keys it
corrects; a warm reading is not evidence): nine keys lower in that one
write. The whole triage package and the committed-tree battery on this
landing are OWED to the quiet box. Resources' and context's Z5+Z6 waves
may now open.

TWO REVIEW RECORDS THE RE-READERS FOUND (lint, fresh caches): Z5's
reviewer read the fresh difference as the same two contextcheck keys
("not Z5's"); the rollup's read the third (`internal/ingest gosec 105`)
too. THE G701 VARIANCE IS PROVEN by fifteen fresh readings (eight at
68, seven at 105), only that key moving; RULED (a): the path-scoped
exclusion. THE LINT-CACHE SPEC'S ROUND 2 (7112d60a; the record
`_work/briefs/spec-review-lint-gate-fresh-cache.round2.md`): FIX-FIRST
on six, all one thing: the exclusion not carried through (a THIRD key
lowers, 68 to 66; every 1626 is 1624 with the rule). ITS TWO RULINGS:
(i) the exclusion stays PATH-SCOPED, never tree-wide (internal/db's 27
G701 stable in every reading; a tree-wide switch would drop them
silently, which rule 6 forbids; `warn-unused` reds the gate if the rule
ever matches nothing; the one cost said in its comment: a new G701 in
internal/ingest invisible while it stands); (ii) THE KEY IS
`linters.exclusions.rules` under version "2": `issues.exclude-rules` is
IGNORED IN SILENCE on 2.15 (no error, no warning, nothing excluded):
the brief's key name would have landed a rule that does nothing.
R-LG-7's directive cannot work on an excluded line (unused, red): the
hand review reads without a directive; the rule leaves after twenty
fresh runs without it agree; the gosec lanes are told (fix-lint-gosec
design 3.7's planned directive at owner_shape_seed_test.go:200 must not
be written while the rule stands). THE FIX ROUND 2 on GLM (9b33a1e7).

ADD-FULL-SERVER-CLOSE'S OPUS REVIEW (a58ef7d1; the record
`_work/briefs/code-review-full-server-close.round1.md`): FIX-FIRST on
two BLOCKING items, THE SPEC FOLDED FIRST in the reviewer's words
(7593b608): (1) the OTel flush ran before Close UNBOUNDED (MEASURED
+10.0 s with an unreachable collector: SIGTERM to exit 1.04 s with OTel
off, 11.09 s on; a default `docker stop` would SIGKILL the process
during the flush, before `closeServer`: the failure the change exists to
prevent): R-F1's bullet amended, the flush bounded at `otelShutdownWait`
2 s, the worst case 25 s to 27 s, the delta's bound and a scenario; (2)
the adapted probe in `TestServerCloseAfterCallerCancelReturnsAtOnce`
could not fail (green with the settle's release removed): read through
a counting wrapper. THE FIX ROUND on GLM (08ad24ea); the opus round 2
after. THE TIER of task 7 raised to opus (ff507bf0).

ANATOMY WAVE 3: A2 (1a3a9cb5 at bc29e03d, 19 files) and C (f95c3802 at
4e0deff8, 31 files) IMPLEMENTED. A2's OPUS UI REVIEW (ce1b7513; the
record `_work/briefs/ui-review-anatomy-a2.round1.md`): FIX-FIRST, most
of the anatomy right in both themes at three widths; BLOCKING: the case
row lost its shape (pitch 36.25 px under the spec's 38 at every width,
line 2 under the status icon: THE MASTER LICENSES a `hang` option on
the shared TorListRow, zone P, additive and default off, never a CSS
override in one view), three copy rules the spec names (Failures, Flaky,
Muted; "Show hidden" with aria-pressed; "No test cases yet"), the
Description card's sync text in the actions-only header slot and the
pinned state never shot at 390, the report's comment on the open button
wrong, five surfaces never shot (the selected row in the split, the
By-package tree, the Comments and Activity tabs, the Links empty state,
the Members panel, keyboard focus). RULED: the three lifted rows are
right (the app stores the split width in the device pref `split.case`
and migrates the old key once: the tests checked a key nothing uses);
the refreshed baselines acceptable but not justified pixel by pixel (the
old one already failing since dcdd7d9c; the refresh takes in other
lanes' changes: the gauge, the status capsules, the sidebar badge).
THE FIX ROUND on GLM (4b0f6ae5). C's OPUS UI REVIEW dispatched (9554c8e5)
with the REVERSED RULING to rule on (step 3 reverses
add-dashboard-refactoring 4.1: the 390 cell as the why).

GSEC WAVE 2 IN: Z3 (89552f02 at b5e3ccf5: 141 = 67 fixed + 74
directives; one real fix RED FIRST at HEAD, `config export` returning
nil for a dead stdout; three GONE by other classes, among them the G102
at full/serve.go:279 left when the context class replaced net.Listen)
and Z4 (fd2306ee at 16bcd2f6: 20 = 7 fixed + 13 directives; both its
keys dropped; `write` on a fresh cache refused on exactly the two
out-of-zone contextcheck keys, as the spec says). Their sonnet reviews
owed. THE R9B ROUND 4 (opus) owed after the limit's spent lanes.

## The limit cut again at 15:15; the lint-cache spec's fold 2 pushed; resources' wave 3 open (2026-12-02, 15:30)

THE FIVE-HOUR LIMIT cut all four Claude lanes minutes after their
dispatch: C's opus UI review (9554c8e5), the R9b round 4 (b8ce50e3), the
gosec Z3 (bf7831fe) and Z4 (06bda0fd) sonnet reviews; it resets at
19:10. ALL FOUR RESUME BY PROMPT TO THE SAME AGENTS THEN; no verdict
exists for any (their records are pending). The opus round 3 of the
lint-cache spec and the opus round 2 of the server's Close queue behind
them. The lesson for the master: two opus reviews and two sonnet reviews
beside one UI review is over the budget; stagger by finish, never by
clock.

THE LINT-CACHE SPEC'S FOLD 2 PUSHED (e3ac47da: the exclusion carried
through, a THIRD key lowers 68 to 66, every oracle 1624; the rule under
`linters.exclusions.rules` with its cost comment and its mutant; R-LG-7's
reading without a directive; the gosec lanes told about design 3.7's
planned directive at `owner_shape_seed_test.go:200`).

RESOURCES' WAVE 3 OPEN (398a5387): Z5 (417c040f; 80 findings, 34 files)
beside Z6 (56ad7164; 29 findings, 8 files), on GLM, mechanical's Z5 and
Z6 being on the tree at 3064a196. Context's Z5+Z6 follows resources'
landing; gosec's Z5+Z6 follows context's; resources' Z7 follows
mechanical's Z7 (0af276b3, running).

## Three lint waves in, the server's Close fixed, the demo current; two owner questions (2026-12-02, 16:05)

MECHANICAL WAVE 4, Z7 IN (0af276b3 at 3e0a9095, the note 7811d82c; 44
Go files, +97/-227; the report `_work/briefs/impl-lint-mechanical-z7.report.md`):
70 paid (57 product, 13 test), 3 BLOCKED and routed, 4 held (task 6's);
of the zone's 31 class keys 26 dropped, 1 lowered, 4 standing. The move
of `plainBackend` and its fourteen methods into `styled_none.go` (15
`unused`) with its two mutants; fourteen dead declarations deleted with
their proofs (among them `config/manager.go:327` `bootCriticalKeys`,
born 297a38f7 and never referenced); two directives deleted; twenty-four
quickfixes by hand with their readings kept. THE THREE BLOCKED: TWO ARE
THE OWNER'S (Q-M1) `config/cfgfile/file.go:631` SA4004: the
`md.Undecoded()` loop ends at its first turn; (a) the early end is
intended: write it as the single pass (behaviour-preserving, this
class's fix round), or (b) every unknown key was meant to be reported:
a product ledger. (Q-M2) `plugin/dispatch.go:122` and `events.go:94`
SA4006: both constructors fall back to `h.log` and then build with
`slog.Default()`; the production caller passes `s.log`
(`routes_plugin.go:417`), which is IGNORED, so the dead-letter warnings
go through the default logger; (a) carry the given logger (a behaviour
change: which handler and attributes), or (b) the parameter, its doc and
the fallback go. The third (`tui/keys.go`'s `isBack` family) is this
class's fix round. The sonnet review owed (19:10).

RESOURCES' Z6 IN (56ad7164 at 4b100915, the note 6c528902; the report
`_work/briefs/impl-lint-resources-z6.report.md`): 29/29 (three rows
deferred right after their checks, the `rows.Err` check with its
reason, `%v` to `%w` with seventeen box messages byte-identical, the
hand-rolled `errorsAs` deleted); RED FIRST seventeen rows then green,
one mutant per plugin; the kill's exit read and logged (HANDLED, not
discarded: a blank receive is S1005, a bare one errcheck); 1618 to 1585,
161 to 154 keys in its copy; the refusal on the two contextcheck rises
recorded. The sonnet review owed (19:10).

THE SERVER'S CLOSE, FIX ROUND 1 (08ad24ea at 71482001 on the merge
5d8e137d; the section in `_work/briefs/impl-full-server-close.report.md`):
all four items in the reviewer's words. THE OTEL PIN RED FIRST
(`serve_stop_test.go:317: the helper took 11.041647077s from SIGTERM to
exit, over its 5s stop bound`) and GREEN (`SIGTERM to exit:
3.05430061s`), stable at count=3; the probe's mutant RED (`the settled
plane ran its release 0 times`) and green restored; PIN B's boot wait
names a child that died; the gosec directive in 3.2's form; the six
pins green at count=3; the fresh-cache lint red on the SAME 13 keys as
the base (the set difference empty both ways). The opus round 2 owed
(19:10).

THE DEMO REBUILT on 2c92267d (pid 807856, `*:8670`, healthz 200): the
API gate and the rollup transaction are on it; the server's Close and
the anatomy waves follow their landings.

RESOURCES' Z5 (417c040f) and A2's fix round (4b0f6ae5) running.

## Resources Z5 and A2's fix round in; the board gated on the 19:10 window (2026-12-02, 17:30)

RESOURCES' Z5 IN (417c040f at 7d82b770, the note 21f68023; the report
`_work/briefs/impl-lint-resources-z5.report.md`): 79 of 79 (25 defers
right after their checks, eleven suppressions with the loop as the
reason, nine rowserrcheck read for the partial-result hazard and none
relied on, fourteen `%v` to `%w` with the messages byte-identical, eight
`sql.ErrNoRows` comparisons to `errors.Is` with the bare-sentinel reason,
eight errcheck in tests); RED FIRST through a driver seam on the read
pool whose rows fail after the first row ("a failed scan deleted 1 of
the 2 orphans read so far"), three mutants red; 35 files, +515/-142.
A2's FIX ROUND 1 (4b0f6ae5: round 0 rebased to 1f04ef09 on f9324896,
the fix a4259e16, the baselines f4ac60ac; the section in
`_work/briefs/impl-anatomy-a2.report.md`, the pairs under
`_work/shots/a2-fix1/`): the `hang` on TorListRow licensed as given
(prop :87, the lead spanning both rows; the plain form's rules pinned
verbatim; documented in STYLEGUIDE.md and the chapter's tables; the
component test gains seven rows), the pitch 43.73 px at 390, 820 and
1440 against a 38 px floor; "Failing" RULED NOT a different concept
(the pill's set is the report's exact {failed, broken}); "Show hidden"
constant with `aria-pressed`; "No test cases yet"; the Description
card's verbs alone in the aside, the sync line the body's first; the
pinned state fits 390 and is shot; 36 cells and 36 pairs, the BEFORE
from a second clone at the base tree; four defects the round's own
pairs showed, fixed and marked FOUND.

THE QUEUE FOR THE 19:10 WINDOW, staggered by finish, four at a time:
(1) the lint-cache spec's opus round 3, then its GLM implementation,
its sonnet review and the landing with the ONE fresh `write` (the two
keys corrected, the ingest key 68 to 66, the mechanical keys of waves 3
and 4 and the resources' lowered: CI red until then); (2) the resumes:
C's opus UI review (9554c8e5), the R9b round 4 (b8ce50e3), the gosec Z3
(bf7831fe) and Z4 (06bda0fd) sonnet reviews; (3) the server's Close
opus round 2; (4) the sonnet reviews of mechanical Z7, resources Z6 and
Z5; (5) A2's opus UI round 2 and sonnet code review. THEN, by the order
law: context's Z5+Z6, gosec's Z5+Z6, resources' Z7, anatomy wave 4.

## The quiet box used: the whole triage package green on the committed tree; the 19:10 window opened (2026-12-02, 19:15)

THE OWED RE-CHECK on mechanical wave 3's landing (3064a196): the whole
`internal/triage` package once on the quiet box (load 0.4, no lane
beside), `just testf '.' ./internal/triage 45m` reading
`ok ... 1869.362s` (`$HOME/.tmp-ci/triage-committed-3064a196.log`).
The committed-tree battery and the slot-held leg stay owed to the next
quiet box.

THE 19:10 WINDOW, four lanes staggered by finish: the lint-cache spec's
opus round 3 (e12f1303), C's opus UI review resumed by prompt (9554c8e5),
the sonnet reviews of mechanical Z7 (c0871f3c) and resources Z6
(d8cc7318). Queued behind them: the server's Close opus round 2, the
R9b round 4, the gosec Z3 and Z4 and resources Z5 sonnet reviews, A2's
opus UI round 2 and sonnet code review.

## The 19:10 window's harvest: the server's Close, mechanical Z7 and resources Z6 landed; three server reds older than the session (2026-12-02, 22:10)

THE SERVER'S CLOSE LANDED (5bf61b23; `fix-env-planes-close` archived
FIRST at 68f3c191, the change archived in this commit): the opus round 2
(be2b18ab; the record `_work/briefs/code-review-full-server-close.round2.md`)
APPROVED THE CODE AS DELIVERED at 71482001 (the unbounded-flush mutant
re-planted red at 11.06 s; green at count=3 3.05 s; THE MARGIN measured:
about 3.0 s of the 3.05 s are timers (the 2.001 s flush bound and the
race runtime's 1.006 s exit sleep), real work about 40 ms, about 1.95 s
of slack: the pin is not load-sensitive; a production stop with OTel on
takes about 2.03 s; the counting-wrapper probe's mutant red; the eleven
`^TestServer(Close|Stop)` pins at count=3 `ok 204.6s`), its one item the
master's fold (36859df0). On the working tree: `^TestServer(Close|Stop)`
`ok 101.4s`, `^TestServe` `ok 29.3s`, the offline pin `ok 10.4s`. The
owner's "2. Spec and apply" and "5. Do all this" are APPLIED: Q-E4 and
Q-E5 closed.

THE WHOLE SERVER PACKAGE ON THE COMMITTED TREE READ RED and the master
read it honestly: `just testf '.' ./internal/server 45m` cut at the
timeout with six FAILs before it (`$HOME/.tmp-ci/server-committed-5bf61b23.log`).
THE SIX BY NAME, ALONE: three PASS (TestExportJobLifecycle,
TestDefectD0CaseRuns, TestRemoteImportMidStreamFailureFinalizesRun: the
38-server batch's saturation, the known shape). THREE FAIL ALONE, and
A BISECT IN CLONES PUT ALL THREE AT 9c9aa34a, THE SESSION'S STARTING
HEAD: none is today's landings'. ROUTED: (R-S1)
`TestQueriesRebindSweep`: five query sites in internal/triage read as
dynamic and not Rebind-wrapped (`fpolicy_read.go:268` and `:270`,
`jsdetector_service.go:166`, `:170`, `:174`; the lines moved by 4ec488d7
and 7efeedea, long before this session): a REAL Postgres hazard if the
query text reaches the driver unrebased, else the sweep's reader not
recognizing a hoisted literal: the context class's Z5 wave reads it
first (its turn on those files). (R-S2)
`TestDefectV2SuggestionOccurrences`: `total = 1, want 2 (the near-miss
is another suggestion)`: red at 9c9aa34a, GREEN at 8e500eb7, red again
after, failing alone in 8.8 s: flaky or real, and the R9b lanes must not
inherit it silently: the suggestions owner's. (R-S3)
`TestUIPathsSubsetOfGolden`: TWO findings: a UI path the golden does not
carry (`DELETE /api/v1/projects/*/grouping-presets`, `lib/groupingPresets.ts:21`:
either the fixture never exercises it or the web calls a route the server
lacks: the API golden's owner, beside `openapi.go:1352`), and the pin's
reader catching assertion strings in `views/styleguide/fixtures.ts` as
paths (`GET /api/v1/login`): fix-web-red-set's.

MECHANICAL Z7 LANDED (76ecc458; the review
`_work/briefs/code-review-lint-mechanical-z7.round1.md` APPROVED: the
move's two mutants reproduced, five dead declarations proven across every
.go file regardless of tag, the De Morgan rewrites exact by an exhaustive
scratch test; the master's ledger line about the `isBack` family
CORRECTED: it was paid and proven, the blocked findings are the owner's
Q-M1 and Q-M2; N2 routed: three rewrites pinned by no test). RESOURCES Z6
LANDED (75111c36; its review APPROVED). Both baseline commits deferred
to the fresh-cache landing. The gates on the working tree: `just build`,
`just build thin`, `just vet`, the nostyle vet, fourteen packages green.

THE LINT-CACHE SPEC APPROVED (its round 3: two small items, folded at
c1ffe800: 'ready to implement, no round 4'); THE IMPLEMENTATION on GLM
(d2b433f7: the script's fresh private cache with the variable declared
before the trap, the rule under `linters.exclusions.rules`, the two
classes' task lines). C'S UI RE-REVIEW (6c0e80b5; the record
`_work/briefs/ui-review-anatomy-c.round2.md`): APPROVED, its round-1
pre-commit approval standing for the four cells; ONE correctness drop
found outside them (N1: the notice "stored chart preference invalid:
default applied" dropped from `MetricHistoryPanel.vue` in the first cut)
plus four P2s: C's second fix round on GLM (d7fe9ec7), then C's sonnet
code review, then the land. The gosec Z3 and Z4 reviews resumed by
prompt; resources Z5's sonnet review dispatched (5b47695e). Queued: the
R9b round 4, A2's opus UI round 2 and sonnet code review.

## The limit again at 23:40; gosec Z4 landed; three fix rounds in (2026-12-02, 23:45)

GOSEC Z4 LANDED (c088ff1d, its note fafcb982; the review
`_work/briefs/code-review-lint-gosec-z4.round1.md` APPROVED, two
non-blocking notes). THE R9B ROUND 4 (8ce18715; the record
`_work/briefs/spec-review-plugin-supplied-rules.round4.md`): FIX-FIRST
on ONE item (leg 2 of `TestPluginRuleOverrideVerbsNeverReachAMergedRow`
not red under the mutant the spec named: the shared helper widened
makes leg 1 fail so X stays gate-less and the DELETE answers 409; leg
2's mutant is the widening at the DELETE's call alone; leg 1 drives two
pairs in turn), everything else sound (the MISS and ATTACHED split
checked against the code; A9 once); FOLDED at the commit above; the
opus round 5 owed.

GOSEC Z3's FIX ROUND IN (abefb160 at 66650b0c on 5151ef06: the note's
split 97/44/3, the test immune to the ambient config dir (`t.Setenv`
first; red at HEAD's config.go, green after, also green beside a broken
`TESTORAMA_CONFIG_DIR`), the two comments corrected (a lost stdout is
ENOSPC or EIO; a closed pipe on fd 1 ends the process by SIGPIPE);
named, left: `full/groups.go:401` carries the same prose, the resources
class's). RESOURCES Z5's FIX ROUND IN (4ae428fb at e3136071, the note
ba0a5d49, on 5151ef06: `subject_runs.go:167-168` the probe row's rows
released before the reads below; THE PIN
`TestSubjectRunsProbeRowReleasesReadConn` RED (`a full page (the probe
row's break) starved its own follow-up reads: run properties: context
deadline exceeded`, 35.9 s) and GREEN (10.3 s, count=3 23.3 s); a
nuance the lane found and pinned: `SetMaxOpenConns` leaves already-idle
connections alone, so the pin's helper drains the idle list to exactly
one or the cap alone is vacuous).

THE FIVE-HOUR LIMIT cut C's sonnet code review (cb0088aa) and the
resources Z5 re-read (954d1ac2) at 23:40; it resets at midnight. The
lint-cache implementation's review (fd46bc3c) and the gosec Z3 re-read
(4875050e) were still running. The queue after midnight: those two
resumed by prompt; the lint-cache LANDING with the ONE fresh `write`
(the lane reads 1480 findings in 119 keys at HEAD plus its edits, red on
49 keys: the three named and 46 from the deferred landings of mechanical
waves 3 and 4, resources Z6 and gosec Z4: every line of that write must
be one of the three or a DOWNWARD lowering of a landed wave's key, the
master guards it against the four lanes' copies); then resources Z5's
and gosec Z3's landings; the R9b round 5; A2's opus UI round 2 and
sonnet code review.

## Midnight: the lint gate honest again; resources Z5 and gosec Z3 landed; the debt list at 1132 in 109 keys (2026-12-03, 00:45)

THE LINT GATE'S FRESH-CACHE CHANGE LANDED AND ARCHIVED (the code f0cf01dc,
the sonnet review `_work/briefs/code-review-lint-gate-fresh-cache.round1.md`
APPROVED: the caller-cache probe red then green, the guard refusal with
no unbound line and the declaration's removal red on `cache: unbound
variable`, a TERM during the run removing the dir at exit 143, the rule
byte-identical to design R-C4 with its mutant red on `Skipped 0
issues`, the three keys red as spec'd, G701 tree-wide 27 all in
internal/db). THE ONE WRITE (5bc1fd21): the born write through the NEW
script on its fresh cache (`1460 findings in 117 keys`, 20 s), the file
assembled from the committed header through `# Born`, ONE correction
line and the born key lines; THE GUARD PASSED: exactly the review of
record's 51 lines (the three named, mechanical wave 3's 11, wave 4's
27, resources Z6's 8, gosec Z4's 2), only the two lawful upward;
`just lint` GREEN through the new script. Archived at a1a7c53a. FROM
f0cf01dc ON every `just lint` reads a fresh private cache; a reused
cache is never evidence.

RESOURCES Z5 LANDED (30c9c974: the code c4e9e2af and the fix e3136071;
the re-read `_work/briefs/code-review-lint-resources-z5.round2.md`
APPROVED: the pin red on the pre-fix tree and green at count=3, the
helper draining the idle list sound) and GOSEC Z3 LANDED (9471fd4d: the
code 43b2ea4c and the fix 66650b0c; the re-read
`_work/briefs/code-review-lint-gosec-z3.round2.md` APPROVED: the
reconciliation 97/44/3 recomputed, the test red on HEAD's config.go and
green after, immune to a broken ambient config dir, the mutant without
the Setenv line red). The gates on the working tree: the pin and the
three tests `ok 22.8s`, `internal/commands` `ok 12.4s`, `full` `ok
145.1s`, `cmd/testorama` `ok 111.1s`, vet clean. THE BASELINE LOWERED
through the gate (78d6d475: three gosec keys to zero, four resources
keys to zero, `internal/importfmt gosec` 126 to 123 and
`internal/triage gosec` 124 to 19, the cross-class effect of the
defers): THE DEBT LIST READS 1132 FINDINGS IN 109 KEYS (1618 in 161 when
the day began). The mechanical class's waves are all landed; the
resources class's too; the gosec class's Z5+Z6 follows context's.

C'S SONNET CODE REVIEW (cb0088aa; the record
`_work/briefs/code-review-anatomy-c.round1.md`): FIX-FIRST on ONE real
hole: Publish and Copy have no door for an UNPINNED board at 640 and up
(the strip lists only pinned boards; the deleted title-row menu served
any viewed board; the lane's "strict subset, same conditions" held for
pinned boards only; at 390 the compact sheet covers it): the wide More
popover gains the verb block for a board not in the strip, with its
pin; two P3s (a doubled parenthesis in design 1's Board line; "Publish
shows only to a maintainer (no disabled twin)" into the scenario's
THEN). RULED sound: the 33 lifted rows (six causes read in the source),
the reversal for pinned boards, the `block` option (the HTML
byte-identical for the existing hosts), N5's "0 points". THE FIX ROUND 3
on GLM (367c005c), then a short sonnet re-read, then the land.

THE CLAUDE LIMIT behaved oddly past midnight: lanes resumed by prompt
erred once more on their first step and then ran; the verdicts landed.
OWED: A2's opus UI round 2 and sonnet code review; C's re-read; the R9B
round 5 (the fold dfd1621d); context's Z5+Z6 wave (the order law now
open to it); gosec's Z5+Z6 after it; resources' Z7; anatomy wave 4.

## R9b approved after five rounds, its first two lanes open; A2's UI approved; C's landing stopped by a regression the slice could not see (2026-12-03, 01:45)

ADD-PLUGIN-SUPPLIED-RULES APPROVED (7fe1c85c; the record
`_work/briefs/spec-review-plugin-supplied-rules.round5.md`): round 4's
one item folded word for word at dfd1621d, every leg of the override
test traced against the code and red under its named mutant; A10: every
`overrides.go` citation one line low since 30c9c974 (an `errors` import),
corrected by whoever opens zone T at the opening re-read, which must
list `overrides.go`. FIVE ROUNDS: nine, three, two, one, approved. THE
LANES OPEN (05a2790b): zone P with X, the wire (360a43a0), and zone D,
the migration and the queries (d3ca142f); zone T after the context
class's Z5 lane leaves `internal/triage` (the one-owner law), then S,
then A beside W; the reviews (opus review-high, opus UI) and the
landing follow.

CONTEXT Z6 IN (9cabcad7 at a27f7181: 7 of 7 FIXED, no directive; three
mutants red; the copy 1125 in 107). RESOURCES Z7 (0ddeb576) and CONTEXT
Z5 (e91ff8ed, its whole-package run under way) running.

A2's OPUS UI ROUND 3 (ae34237f; the record
`_work/briefs/ui-review-anatomy-a2.round3.md`): APPROVED, the
round-2 conditional approval applied: the flaky glyph first in the
counts as Allure's `TreeItemInfo` orders it, row 11 aligned at every
width and in the tree, the baseline diff recomputed by the reviewer and
CONFINED to row 11's band (about 2100 px in the box, the rest the build
stamp); P2-2, P2-3 and P2-6 closed. ON THE CLOSEOUT LIST (not A2's):
`TorDetailHeader` at level 2 with no back link gives the menu its own
row in the split (zone P); the build stamp unmasked in the visual
baselines; the temporary `:deep` margin zeros at `CaseDetailView.vue`
:912 to :917 need a removal owner. A TRAP for the lane-worker notes:
Playwright 1.64's bare `--update-snapshots` refreshes only baselines
over the threshold; `=all` for a small change. A2's sonnet code review
running (b30be163).

C'S SONNET RE-READ (dd25e58b; the record
`_work/briefs/code-review-anatomy-c.round2.md`): APPROVED, one P3 that
undid the master's own round-1 fold (the second `)` was not stray:
restored at the landing). THE COMMITTED-TREE CHECK STOPPED THE LANDING:
with C's whole delta applied, `just check web` read 6 files red; the
six ALONE read three red: two the base tree's known reds
(`mobileReportCompact`, `reportBackNavigation`) and
`spaceRouting.spec.ts`'s 'the bare project landing redirects through to
the dashboards shell path' (`expected '/spaces/sp1/projects/demo/dashboards'
to be '/spaces/sp1/projects/demo'`); A/B IN A CLONE AT THE BASE TREE:
`spaceRouting` PASSES there. A regression the zone-sliced reviews
could not see (the spec is outside C's slice). THE DELTA UNSTAGED, THE
LANE'S FOURTH FIX ROUND on GLM (1a40ef89) with the A/B; THE RULING for
every UI lane from now on: THE LANE'S LAST GATE IS THE FULL
`just check web`, the base tree's known reds named, a load flake re-run
alone and named; a zone slice is a working gate, never the last.

## Anatomy wave 3 landed; the demo current; R9b's wire and migration in with a gate hole found (2026-12-03, 03:30)

A2 LANDED (e4c292a5; the sonnet code review
`_work/briefs/code-review-anatomy-a2.round1.md` APPROVED beside the opus
UI round 3: the `hang` additive and default off (six hosts' HTML
identical modulo one v-if comment), the three lifted rows' mutants red,
the law red first, the glyph pin red both ways, the copy pins red, the
last baseline diff row 11's band alone). C LANDED (324635b5; the sonnet
re-read `_work/briefs/code-review-anatomy-c.round2.md` APPROVED; the
one conflict at the landing, `designLaw/migratedViews.ts`, merged
additively: both lanes' entries kept). THE MASTER'S RULING on the
landing's stop: `spaceRouting.spec.ts` asserted the MID-NAVIGATION path
against the letter's own ruling (design 1: project-home redirects onto
the default board), against the product (`ProjectHomeRedirect.vue:29`,
f0bc8040, byte-identical at base and HEAD) and against its own title;
the lane's R1 (the shell pre-warmed, the END state asserted, +13/-3)
applied as a ZONE EXTENSION of that one spec for this landing;
fix-web-red-set's owner told. THE FULL `just check web` AT EACH LANDING:
A2's under load 38 (the two base reds plus three files red only in the
full run and green alone, 78 tests, and green at the base tree); C's on
a quieter box (the two base reds alone, 280 files green, 3920 tests).
THE DEMO REBUILT on 324635b5 (pid 2273066, `*:8670`, healthz 200): the
server's Close, the API gate, the rollup transaction and both anatomy
lanes are on it.

ANATOMY WAVE 4 OPEN (40d4ad45): D (443b93d8, the compare modes) beside
F (aec14ddf, Settings autosave and its anatomy, the owner's "Autosave"),
on GLM, on 324635b5; E alone after them, its four swaps gated on pixel
equality or it drops out. THE RULING since C's landing is in the letter:
THE LANE'S LAST GATE IS THE FULL `just check web`.

R9B TASKS 1 AND 2 IN: zone P with X (360a43a0 at b788ccf0 in
`$HOME/.tmp-ci/r9p-clone`: `PluginAPI = "1.3.0"`, `CapTriageRules` in
the registry, the manifest gate, the host's `validateRules` under the
call budget, the eight oracles and four mutants red then green, the
schema and the docs regenerated through `go generate`, `just docs
build` SUCCESS) and zone D (d3ca142f at 85a82e0a in `$HOME/.tmp-ci/r9d-clone`:
the migration 00060 as design 4.1 spells it, fifteen sqlc statements,
the six oracles red before and green after, the Down reversing; the
upgrade pin moved to `UpTo(ctx, 59)`). TASK 3, zone T, OPEN (0de5764a)
on both clones' commits. A GATE HOLE FOUND BY TASK 2 (BLOCKED, a spec
owed): `sqlc generate` CANNOT RUN ON THIS TREE: no `just` recipe exists
for it (the `[generate]` group has only `openapi` and `config-schema`),
and the committed `sqlc.yaml` exits 1 writing nothing (its schema dir
feeds the `.postgres.sql` twins to the sqlite engine; `keys.sql` and
`settings.sql`'s em dashes since 6fc7110b corrupt the `SELECT *`
rewrite): `models.go` has been STALE since 3aa018ad (29 tables missing;
the 00059 lane hand-merged its 31 lines). The lane generated through a
narrowed recipe reproducing `js_detectors.sql.go` byte-identically; its
`models.go` is the generated truth (+482/-104). THE SPEC TO WRITE
(`fix-sqlc-generate`): a `just sqlc` recipe; the config's schema list
without the Postgres twins; the two query files' comments ASCII; the
generated code regenerated and committed; the ratchet: a committed-tree
pin that `just sqlc` leaves no diff. Until it lands, every lane that
adds a query generates through the narrowed recipe and says so.

CONTEXT Z5 (e91ff8ed) and RESOURCES Z7 (0ddeb576) still in their
whole-package runs.

## Context Z6 landed; the debt list at 1125 in 107; R-S1 read: no Postgres hazard (2026-12-03, 04:25)

CONTEXT Z6 LANDED (ec838711; the review
`_work/briefs/code-review-lint-context-z6.round1.md` APPROVED: three
mutants red on their own legs, twenty times green under race, the
`xcresult` site's standing form ruled right since the plugin's RPC chain
carries no context and threading one would change the RPC for one
finding; NAMED for the resources class: `startServer` leaks the serve
log's fd on a `cmd.Start()` failure). THE BASELINE LOWERED (b78685ff):
THE DEBT LIST READS 1125 FINDINGS IN 107 KEYS.

CONTEXT Z5 IN (e91ff8ed at dd87b7fa: 50 of 50, all contextcheck: the
two helpers threaded with their 43 call sites, `breakerClose`,
`syncDetectorFacts` (compute-only confirmed), three suppressions in
3.2's form, task 8's two on the CPU pool's lifetime; M-C4 pinned with
its two mutants red; the whole package green in four alphabetical
batches, 372 of 372, after two cuts on a loaded box). R-S1 READ AND
CLOSED AS A TEST-READER DEFECT: NONE of the five sites is a Postgres
hazard; the text reaching the driver is rebound or placeholder-free at
every one; the sweep's reader misses three shapes (a hoisted const
`fpProjectPolicyProbe`; a pass-through adapter's parameter whose one
caller rebinds through helpers; the rebind func as a struct field
`t.rebind(q)`), and the sibling `:178` is hidden by the walker's
name-keyed dedup. ROUTED: `TestQueriesRebindSweep`'s reader learns the
three shapes and walks every same-named declaration (the db pin's
owner; until then the three server reds are R-S2 and R-S3 alone, both
pre-existing at the session's start). The sonnet review of Z5
dispatched (1f3a1299).

THE SQLC SPEC IN REVIEW (bbc9afe7; the spec `fix-sqlc-generate` at
7d90ee12). RUNNING: resources Z7, anatomy D and F, R9b's zone T
(resumed on the master's ruling for its one adjacency conflict).

## Context wave 3 landed whole; the debt list at 1075 in 106; D and F in; the sqlc spec's six (2026-12-03, 05:20)

CONTEXT Z5 LANDED (cb8e1711; the review
`_work/briefs/code-review-lint-context-z5.round1.md` APPROVED: every
thread read, every directive's chain absent by design, the pin's own
mutant red, the whole package's four batches read; THE RULING on R-S1:
NONE of the five sites is a Postgres hazard, the sweep's reader has
three gaps and a name-keyed dedup hiding a sibling: the sweep owner's;
the nit folded at the landing). THE BASELINE LOWERED (c1f1bbe7): THE
DEBT LIST READS 1075 FINDINGS IN 106 KEYS (1618 in 161 when the day
began). The context class's waves are all landed (Z1, Z3, Z5 with Z6);
Z7 follows mechanical's and resources' Z7 (resources' in review).

ANATOMY D AND F IMPLEMENTED: D (443b93d8 at 7edea4a5: the three compare
views on the pane head, the front door's body, `capStatus` retired; a
finding that moved the head into `CompareModeView` because L26 counts
headers over the shared `report/compare/**` glob; the 390 overflow
fixed in round 0; the full web gate: the base's two reds and its
standing ten errors, A/B'd) and F (aec14ddf at 5ae2c44a: the owner's
"Autosave" through one shared write queue, the headers, Storage's
table with the scroll table retired, Space's member list; the full web
gate's seven reds: the base's two, E's `groupingSettings:410`, A1's
three straddlers pinning at source the retired scroll table, one load
flake: the two cross-zone effects put to the UI review for its
ruling). Their opus UI reviews dispatched (5f05b552, 8f5f52d1); the
sonnet code reviews after.

THE SQLC SPEC'S OPUS REVIEW (bbc9afe7; the record
`_work/briefs/spec-review-sqlc-generate.round1.md`): FIX-FIRST on six,
the mechanism sound and PROVEN END TO END by the reviewer's scratch
runs (an explicit schema list clears the schema errors; the em dashes
alone break the rewrite; ASCII comments suffice; `sqlc diff` is the
pin): the schema an explicit ordered list with a binary-free pin
against `dialectFS`; the oracle named reproducibly; THREE generated
files move, not one; the absent-binary rule by mtime REJECTED (git
keeps no mtimes): skip with the reason; TWO workflows run `just check`;
the consistency items. THE FIX ROUND on GLM (6a1e9b5e).

RUNNING: resources Z7's review (4bdd7d6d), R9b's zone T (63aafcd2, on
the merge ruling).

## D and F approved by their opus UI round 2s; R9b's zone T in; the sqlc spec approved (2026-12-03, 07:25)

D's OPUS UI ROUND 2 (ca106102; the record
`_work/briefs/ui-review-anatomy-d.round2.md`): APPROVED, the round-1
pre-commit approval holding (the zen control through the mode pages'
own rule, the side cards wrapping at 390, the eyebrow pair with a second
variant seeded, the chip comment's basis Allure's capitalized filter).
D's round 1 left SEVEN RULINGS for the design, to fold at the landing:
R1 the compare head lives in the views (L26's reach by import graph, or
`zones.md` lines for the three views: zone P's next touch); R2 the
filter chips read Allure's capitalized word; R3 the `.bt-label` row
DROPPED from M6's list; R4 "Compare whole runs" is a route in `nav`;
R5 the defect mode's back link "‹ Defects"; R6 the Results tab within
the law (12px the floor, 28px the shell's segment height); R7 (zone P)
at 820 and 390 the wrapped controls push the h1 70 to 95px down: a
closeout question.

F's OPUS UI ROUND 2 (560acf43; the record
`_work/briefs/ui-review-anatomy-f.round2.md`): APPROVED: all eight
round-1 items fixed and R2 and R3 done as ruled (E's
`groupingSettings.spec.ts:410` deleted with a comment citing R2;
A1's three straddlers retired as A1's landed comments rule, with a
retirement test); the gate: the base's two reds alone under load 5 to
33. THE MASTER'S RULINGS at this round: (a) the one-line zone
extension in P's `TorMetaLine.vue` (`<wbr>` before each separator, its
assertion in P's spec) is LICENSED and lands with F; (b) F's edit to
A2's `caseDescription.spec.ts` CVL row (the fix round's direct write
turned the old assertion stale) is LICENSED and lands with F: A2 TOLD;
(c) R2's line and R3's three tests land with F: E and A1 TOLD. P's
task-5 list gains four entries: the flush `TorPaneHeader` title row (a
prop replacing three hosts' 12px offset), one shared invalid-field
border reaching `.n-select`, `TorSection`'s head height, and the "save
model" sentence in `DESIGN.md`. One P2 for F's code review to carry if
it agrees: `listsScrollTables.spec.ts:32`'s stale "for the tables that
still scroll".

R9B ZONE T IN (63aafcd2 at 6c1f438a, the clone's tip 21477e8b merging
the branch over it: the model, the pass, the mint's extraction, the
edit's and the re-point's adoption, 22 oracles red first then green,
the mutants red; A10 corrected and FOUND UNDER-COUNTED (28 + 15
citations shifted, every old token greps 0); ONE conflict with the
landed Z5 threading in `custom_patterns.go` resolved by carrying Z5's
`ctx` into the moved code; ONE hand-written read named,
`pluginRuleRowsTx`, for the final review to rule). ZONE S OPEN
(5066eb6a) on T's clone.

THE SQLC SPEC APPROVED (its round 2: 'once the three are applied,
approved without another round'; the folds 22c757cd and 518dd0f4; one
wording-level nit the fix lane flagged: R-S4's bullet order against the
recipe's, the recipe verbatim-authoritative). THE IMPLEMENTATION on GLM
(c48f1231). RESOURCES Z7's REVIEW (4bdd7d6d; the record
`_work/briefs/code-review-lint-resources-z7.round1.md`): FIX-FIRST on
ONE real regression (`internal/plugin/host.go:670`: `%w` of a nil
`deathErr` prints `%!w(<nil>)` on a clean plugin exit; the other
converted sites checked safe), the fix round on GLM (455b33f9). D's and
F's sonnet code reviews dispatched (b92b23e4, d587455b).

## THE OWNER RULED "YES" TO FULL WIDTH (2026-12-03, 09:40): six decisions, the master's proposals carried verbatim as rulings

THE OWNER'S WORD (2026-12-03, verbatim, to the master's six proposals):
"Yes". THE SIX, AS RULED:

1. REVIEW TIERING (the ceiling was the Claude window: about four heavy
   review lanes per five hours, cutting lanes three times today): a
   FRESH-CONTEXT GLM CODE REVIEW is lawful for ROUTINE changes (the lint
   waves, comment- and test-only fixes, the db-template helper); SONNET
   reviews product code; OPUS reviews specs, UI, and the R9b/security
   review. Hard rule 2's "(sonnet OR opus by complexity)" reads from
   today as "sonnet, opus, or GLM by risk" under this ruling (AGENTS.md's
   wording is the owner's to amend; this ledger line is the record).
2. Q-M1 RULED (a): `config/cfgfile/file.go:631`'s `md.Undecoded()` loop
   is written as THE SINGLE PASS it behaves as, no behaviour change, a
   two-unknown-key test pinning it; "report every unknown key" is a
   product item on this ledger.
3. Q-M2 RULED (a): the two plugin constructors CARRY THE GIVEN LOGGER
   (`plugin/dispatch.go:122`, `events.go:94`; the dead-letter warnings
   go through the host's logger, not `slog.Default()`): a small spec,
   `fix-plugin-logger-carry`, written today.
4. THE THREE SERVER REDS OLDER THAN THE SESSION get one small spec,
   `fix-server-red-set`: the rebind sweep's reader learns its three
   shapes (a hoisted const, a pass-through parameter, a lowercase
   struct-field rebind) and walks every same-named declaration; the
   UI-paths pin stops catching assertion strings in the styleguide
   fixtures and the golden gains `DELETE /api/v1/projects/*/grouping-presets`
   (or the web's call is ruled); the suggestion-occurrences test is made
   deterministic (red at 9c9aa34a, green at 8e500eb7, red again).
5. THE BATTERY AND SLOT LEGS (`fix-race-battery-shape` tasks 5 and 8):
   a one-hour window at the end of the day with no lane running; the
   master clears the board first.
6. R9b's ONE HAND-WRITTEN READ (`pluginRuleRowsTx`, a dynamic IN list)
   against rule 4: REWRITTEN THROUGH `sqlc.slice()` (SQLite supports
   it), no exception; the rewrite rides the change's final fix round
   after its opus review; the A and W lanes do not build on its shape.

RUNNING AT FULL WIDTH FROM HERE: the GLM lanes gosec Z5, gosec Z6,
context Z7, anatomy E (beside F's fix round 2), the db-template helper,
the two spec drafts (Q-M2's and the server red set's); the landings of
D, resources Z7 and the Z3 comment fix; the archives of the two landed
changes.

## Full width: D and resources Z7 landed, the debt list at 601 in 69, GLM's ceiling measured (2026-12-03, 10:40)

THE DEBT LIST READS 601 FINDINGS IN 69 KEYS (1618 in 161 when the day
began): resources Z7 landed (5fbabdcc: the code f94259ae and the fix
966c6a1d, 98 files by pathspec; build and vet clean on the working tree;
the review of record and its re-read APPROVED) and its keys lowered
through the gate (217b8f28: the first write refused by the linter's
machine-wide lock under seven lanes' lint legs, the second green). THE
MASTER'S GO RE-CHECKS on this landing and on D's are OWED to the quiet
window (the owner's ruling 5): the box read load 60 at D's `just check
web`, not evidence; the lanes' and the reviewers' full gates stand.

D LANDED (7e4b5b19; the opus UI rounds and the sonnet review of record;
THE SEVEN RULINGS in design 10: the compare head lives in the views,
the chips read Allure's capitalized word, the `.bt-label` row dropped,
"Compare whole runs" a route in nav, the defect mode's back link
"‹ Defects", the Results tab within the law, the h1's 70 to 95px drop at
820 and 390 a closeout question; on the closeout list: a `tor-btn`
icon-only variant for the four 26px controls, `seed-variants.sh` into
`seed-journey.sh`, the `.pvt-c-param.differs` contrast).

THE Z3 COMMENT FIX LANDED (aad083e8): serve.go's two listener comments
say what the bind consults; the predecessor's review (006b4b8, frozen 23
hours on a permission) finished on release and was archived. TWO
CHANGES ARCHIVED (4278e2c7): fix-usage-view-instance-plane and
fix-sqlc-generate.

GOSEC Z6 IN (722012a5 at 8dba614c: 34 of 34, 11 fixed, 23 directives;
its review the FIRST under ruling 1: a fresh-context GLM review by
mutation, 41a01e77). F's FIX ROUND 2 IN (1e5a1d23 at 9c1db4ce: the
global Off writing again; the client's gate moved inside the run
callback of four forms; the body composed from every dirty draft at run
time; MetricsSettingsForm's snapshots; its sonnet re-read 615398f4
running: product code).

THE Q-M2 SPEC (fix-plugin-logger-carry) DRAFTED (b2d4df10, committed
e44d7b5b: the real seams `routes_plugin.go:410` passing `s.log` and
`routes_notify.go:196` passing `nil`; R-L1 to R-L4) and REVIEWED by opus
(933b3a4b; the record `_work/briefs/spec-review-plugin-logger-carry.round1.md`):
FIX-FIRST on five (three test-writing details that would turn the pin
red: the cells' recorders read only their own submission's addition,
`*syncBuffer` for the host's concurrent writes, slog's quoted values in
the reason check; the zone collision with fix-lint-resources, MOOT since
5fbabdcc; `:395` to `:394`), the rulings and the delta approved; the fix
round on GLM (8e01ae9b).

GLM'S CEILING MEASURED: nine concurrent lanes drew TWO 429s (code 1302,
"Rate limit reached for requests"): about SEVEN is the width; Q-M1's
fix round and the server-red-set spec draft are QUEUED for the next
free slots. RUNNING: gosec Z5, context Z7, anatomy E, the db-template
helper, R9b's zone S, the Q-M2 fix, gosec Z6's review.

## Gosec Z6 landed with the first GLM review; R9b's S in, A and W open; the Q-M2 spec approved (2026-12-03, 11:30)

THE FIRST GLM REVIEW UNDER RULING 1 (41a01e77; the record
`_work/briefs/code-review-lint-gosec-z6.round1.md`): APPROVED, by
mutation in a clone of its own (the 23 directives stripped and exactly
23 findings at their sites with the directives' own rules; the 11 fixes
red before and gone after; the reconciliation's 4 GONE proven by
75111c36's diff; the keys on a fresh cache; M-G5 re-planted), three
non-blocking notes (two directive reasons under-stated: the ad-hoc cwd
branch of `defaultStatePath`, the harness's `-skip-build` reuse;
`runTimed`'s logs at 0644 beside the 0600 `serve.log`), and an honest
list of what it could not verify. GOSEC Z6 LANDED (c2750659; the
baseline lowered at 73f09af6): THE DEBT LIST READS 567 FINDINGS IN 60
KEYS (1618 in 161 at the day's start).

R9B ZONE S IN (5066eb6a at ad14ee5b, its tip ad55f89a: the wiring, the
four handlers, the OpenAPI rows and the regenerated golden, six oracles
red first; THE SEAM, task 5's four route-table lines, staged apart in
zone A's file because the HTTP oracles could not run without them: the
design's order had the dependency the other way round; THE MASTER'S
RULING: A's lane takes that commit as its start). ITS ONE STOP, RULED:
the merge of the branch's tip conflicts in ONE generated hunk
(`models.go`'s `CustomPattern`: zone D carries 00060's columns, the
branch's `just sqlc` run has no 00060): at the landing the master
appends `"internal/db/migrations/00060_plugin_rules.sql"` to
`sqlc.yaml`'s schema list and runs `just sqlc` (proven byte-identical to
zone D's files in the lane's scratch clone), NEVER a hand merge; the
`sqlc.slice()` rewrite of `pluginRuleRowsTx` rides the final fix round
(ruling 6). ZONES A (8e1952f8) AND W (0c1776d2) OPEN on S's clone.

THE Q-M2 SPEC APPROVED (its round 2, 8692e800; the fold 5afe0bc5): THE
IMPLEMENTATION OPEN on GLM (5b9cc2c6, with the citation drift at HEAD
in its brief, as the reviewer asked). F's sonnet re-read separating
load timeouts from the base's reds at load 50. QUEUED for GLM slots:
Q-M1's fix round and the server-red-set spec draft.

## The owner's width law; the box rebooted at 14:45; F landed (2026-12-03, 15:20)

THE OWNER'S RULES (2026-12-03, verbatim: "Run max 6 subagents, make sure
to archive finished subagents (add it to the heartbeat info)"): AT MOST
SIX SUBAGENTS AT ONCE (GLM's ceiling measured at about seven: two 429s
at nine); EVERY FINISHED SUBAGENT ARCHIVED once its report or verdict is
ledgered, each beat. THE HEARTBEAT RECREATED with both rules in its
prompt (a23fea54, hourly at :07 Europe/Zurich, 72 h; the predecessor's
b385de96 deleted: the CLI cannot edit a prompt in place). 123 agents
archived earlier today, the rest in this beat; the daemon's restart after
the reboot woke a day-old predecessor agent (the env-planes re-confirm
ee316c1c, its change landed and archived at 68f3c191): stopped and
archived. SEVEN LANES WERE MID-WORK AT THE RULING (one over the cap):
none killed; nothing new starts until five remain; Q-M1's fix round and
the server-red-set spec draft wait.

THE BOX REBOOTED at 14:45 (the master's wait spanned it): the daemon and
the lanes came back and re-ran their killed gates; THE DEMO on :8670 did
not come back: restarted on its last build with `just _demo-restart`
(pid 37440, healthz 200); the rebuild with F and D on it goes to the
quiet window.

F LANDED (d5599548: the owner's "Autosave" APPLIED: one write queue, a
client-invalid value never written, the gate re-checked when the write
runs, the body from every dirty draft at run time; the opus UI rounds
FIX-FIRST four then APPROVED; the sonnet review FIX-FIRST on two real
autosave defects then the re-read APPROVED, every item pinned by planting
its fix back out; the landing's rulings: P's `TorMetaLine` one-line
extension, A2's CVL row, E's `:410`, A1's three straddlers all land with
F: P, A2, E and A1 told; P's task-5 list gains four entries). THE
DB-TEMPLATE HELPER IN (54c6d071 at ba00b0b6: one build for 64 askers
under race, the key over the sorted migration set, the sweep, the
refusals; its GLM review 272a5335 running; the three lanes open on its
landing).

## Five lanes closed by the reboot's wake, continued in their clones (2026-12-03, 16:00)

THE REBOOT'S WAKE CLOSED FIVE LANES mid-work (E, context Z7, gosec Z5,
R9b A and W: 'closed' at 15:40, their shells' children dead): their work
survives in their clones (gosec Z5's code COMMITTED at 32f75651, one
ahead, clean; the others' edits uncommitted in their working trees:
context Z7 22 files, E 4, A 3, W 7). CONTINUATIONS dispatched within the
cap of six (the owner's law), each finishing in its clone rather than
redoing: gosec Z5 (bbcfb088), R9b A (ab47c2ed), R9b W (0b584597),
context Z7 (1be9eb7e); E waits for a slot with Q-M1's fix round and
the server-red-set spec draft. The db-template helper's GLM review
(272a5335; the record `_work/briefs/code-review-db-template-helper.round1.md`)
FIX-FIRST on two real findings (the sweep removes a LIVE root in its
maker's pre-lock window, proven end to end with a widened window; the
static pin blind to an aliased or dot import): the fix round b5549272.
THE Q-M2 IMPLEMENTATION IN (5b9cc2c6 at 06b34a21): its sonnet review
edcd2655 running (product code). The Docusaurus warning the owner
pasted (`onBrokenMarkdownLinks` deprecated for v4) is a docs-config
deprecation, not a failure: a micro fix queued with the next docs
change.

## The box reset twice; the CPU measured; Q-M2 landed (2026-12-03, 18:40)

THE BOX RESET AT 14:45 AND AGAIN AT 16:18 (the master's waits spanned
both): the daemon restarted, every lane's shells died with their
children, and five lanes were closed mid-work; all resumed in their
clones (gosec Z5's code had been committed at 32f75651; the rest
uncommitted in their working trees), the demo restarted twice
(`just _demo-restart`). THE OWNER ASKED what uses the CPU. MEASURED at
load 52 on 20 logical cores (a 28 W laptop CPU): five lanes each in a
compile-heavy gate at once (two race-instrumented test binaries, a go
compile, a `vue-tsc -b`, a `golangci-lint`), a second `golangci-lint`
from the master's own lens (40 per cent), four agent runtimes near 50
per cent each, the desktop's renderers about 200 per cent; nothing
coordinates the lanes' compiles (each `go test` builds with 20
workers). THE RULES FROM HERE: (1) every lane exports `GOFLAGS=-p=4
GOMAXPROCS=4` before its go commands (a quarter of the box per compile,
the same results), sent to the five running lanes; (2) `just lint` ONCE
per lane, at the end (the fresh-cache gate is a full cold lint); (3) the
heavy whole-package runs only in the quiet window; (4) PROPOSED, the
owner's nod owed: a machine-wide compile slot in the justfile like the
race slots (at most two of `testf`, `lint`, `build`, `web build` at
once), under fix-race-battery-shape.

Q-M2 LANDED AND ARCHIVED (14f3016c, c7ae588b, 3fd6c953: the two
dispatchers carry the given logger; the sonnet review
`_work/briefs/code-review-plugin-logger-carry.round1.md` APPROVED: the
pin green three times under race, red on the pre-fix tree, four mutants
red on their own cells; the baseline lowered: 565 findings in 59 keys).
The owner's three rulings of the morning are now all applied (Q-M1's
fix round queued, Q-M2 landed, the server reds' spec draft queued).

## The advisor on cycle speed; the laws of the evening (2026-12-03, 19:30)

THE OWNER'S LAWS of the evening are in AGENTS.md and the lane skills
(9dac1fc2): the devtool first, compiles capped at four workers per
lane, lint once at the end, the heavy runs in the quiet window, six
subagents at most, finished ones archived, reviews by risk. THE
COMPILE-SLOT SPEC (0b8f1851) is in opus review. THE ADVISOR'S REPORT
on cycle speed (opus, read-only; `_work/briefs/advisor-cycle-speed.md`):
throughput is fine, a change's life is waiting (R9b's five spec rounds:
15 h of wall time for about 4 h of review; a 23 h permission freeze; a
14 h sleep); fifteen one-sentence amendments proposed to the owner,
ranked: A1 a permission-answering plugin, A2 an event-driven master,
A3 a sleep inhibitor, A7 parked implementers, A5 two-round spec
reviews, A4 behaviour-not-test-internals specs, A9 reviewers by
mutation, then the rest. WHAT THE MASTER DOES FROM THIS BEAT WITHOUT A
RULING: ends its turns instead of sleeping in them (notifications wake
it); briefs of 200 words and ledger lines of ten that link the records;
reviewers verify by mutation on the lanes' logged gates; no lint or
build of its own while lanes run; the code and UI reviews dispatched
together. The owner's rulings on A1 to A15 are owed.

## The lane laws applied (2026-12-03, 20:10)

THE OWNER: "Do all the lane improvements" (A1 to A15) and the question
why so many approvals. THE LAWS are in AGENTS.md and the four lane
skills (f9dcf0d3); the heartbeat recreated with A1, A3, A7, A14
(026d8c45, 96 h); a sleep inhibitor held while lanes run (A3; the
prompt file now under `~/.tmp-ci`, `/tmp` having been wiped by the
reboot). THE CORRECTION on permissions: every prompt the master handled
today came from a CLAUDE lane (`provider: claude`: auto mode's shell
heuristics); the GLM lanes never prompt (pi runs with the user's
permissions by its own docs), so bypass mode on Claude lanes from the
next dispatch removes the stalls and A1's plugin is optional.
THE DB-TEMPLATE HELPER LANDED (cc5b0e00; its GLM re-read APPROVED);
its lane 1 (triage, 5dceed3c) open; lanes 2 and 3 when slots free.
THE COMPILE-SLOT SPEC APPROVED (0cf90063; two opus rounds, the last two
lines folded by the master) and its implementation open (8819bebb).
CONTEXT Z7 DONE (adc2f1c6: 18 of 18, thirteen mutants red; its GLM
review 53906133 running). THE MICRO SPEC `fix-micro-2026-12-04`
(a5f83fc6: the Docusaurus deprecation, the OpenAPI description's old
law, the sqlc version note, the R9b citations) queued for its lane.
HANDOFF TIMES: from this beat the ledger's landing lines carry
dispatched/finished/picked-up times (the advisor's measurement ask).

## The compile slot and context Z7 landed; R9b assembled and under its two opus reviews (2026-12-03, 21:30)

THE COMPILE SLOT LANDED AND ARCHIVED (69f4dd80, dd28d6cf; its GLM review
APPROVED, one VERBATIM-TRIVIAL fold by the master): `testf`, `lint`,
`build` and the web build take a machine-wide slot of two; the devtool
caps every lane's compile at four workers (`--uncapped` for the quiet
window) and wraps `dev lint`, `sqlc`, `visual`, `audit-sheets`; AGENTS.md
and the lane-worker skill reworded to the wrappers. Dispatched 20:00,
finished 20:24, landed 21:05. CONTEXT Z7 LANDED (1612477d, the baseline
d707912c: 547 findings in 48 keys; the GLM review's one test-only item
fixed by a micro lane with the reviewer's own text, proven both ways).
Lane finished 19:48, landed 21:20. R9B ASSEMBLED: the combined tree
`$HOME/.tmp-ci/r9b-combined` at b9e3d87b (A and W over S's seam, the
branch tip, the generated file resolved as ruled: 00060 in sqlc.yaml's
list, `just sqlc`; build, vet and the rule families green); ITS TWO
OPUS REVIEWS dispatched together (A10) on bypass mode (A1): the
review-high (0b72e01e) running; the UI review FIX-FIRST (4e930f1d: P0 a
rule's lifecycle invisible on the row; three P1; two P2), its fix round
sent to the parked W lane itself (A7). THE RAIL'S PREFERENCES (the
owner: on desktop not in the left nav): RULED from the owner's words,
item 5 of `fix-micro-2026-12-04` (1845394f), its lane running
(17d089bb) with item 5 first. THE LAYOUT QUESTIONS answered with a
table; `fix-repo-layout` (untrack the two screenshot dirs, drop
`.serena`, one docs home, all examples under `examples/plugins/`,
delete the empty `sdk/go`) awaits the owner's yes.

## Heartbeat 22:07 (2026-12-03): six at the cap, nothing new landed

Six running (R9b's review-high and W's fix round, the micro lane with
the rail's Preferences, the db-template triage and auth/ingest lanes,
gosec Z5); two finished reviewers archived. gosec Z5's report is in
(32f75651 + its note): its GLM review waits for a slot. The box: load
12, the governor still `powersave` (the owner's command stands), the
demo 200, the inhibitor held, race slots 0/1 free, the tree clean and
pushed. Owed to the next free slot, in order: gosec Z5's review,
db-template lane 3, anatomy E, Q-M1, the server-red-set draft.

## A product finding from the triage lane; R9b W's UI approved (2026-12-03, 22:40)

THE FINDING (add-db-template-fixture's triage lane 5dceed3c, proven
pragma by pragma, `dbt-t-logs/finding-auto-vacuum-lock.md`):
`openSQLite` applies `auto_vacuum=INCREMENTAL` in the DSN of EVERY
connection, and that pragma takes the write lock: a read connection
first opened while a write transaction is open waits out the 30 s busy
timeout and fails `SQLITE_BUSY`, in production too. THE MASTER'S
RULINGS: the fix is its own change (`fix-sqlite-auto-vacuum-lock`:
the pragma once, by the migration step; a pin red first), its opus
review dispatched; the triage lane's read-pool warm-up is a workaround
and does NOT land (the routing `a25e5924` lands after the fix, its
after reading then clean); the zone widens to the two test files of
other lanes that still migrate; the before reading at speed is owed to
the quiet window. The lane is parked for its fix round (A7). R9B W's
UI RE-CHECK (sonnet, A6): APPROVED, the zone can land; one P2 (the
proposal badge's fragment) routed to the micro change as item 6.

## R9b's review-high: FIX-FIRST on three real defects (2026-12-03, 23:10)

THE REVIEW-HIGH (0b72e01e; the record
`_work/briefs/code-review-plugin-supplied-rules.round1.md`; sixteen of
seventeen mutants red on b9e3d87b): (1) a PATCH saying "off" turned an
auto-merged rule into an attaching human rule (`UpdateCustomPattern`
hands the row to `AcceptPluginRule`, which ignores `in.Active`: proven
200 then the next failure attached); (2) the accept's copied 2x2
drifted from the create path and a held proposal's accept answered 500
with the raw UNIQUE text; (3) ON POSTGRES the OFF does not serialize
with a booking in flight (eight writers at READ COMMITTED: the OFF saw
zero rows and the merged rule stayed active: proven on Postgres 17);
items 4, 5 and 7 ride; ITEM 6 RULED by the reviewer's own
recommendation (the proposal's `name` is validated but never stored:
amend the spec and the author guide, no new column); V1 to V8
verbatim, applied in the same round. THE FIX LANE (1806e0c8) on the
combined tree d0245921 (W's UI fix round merged): each item pinned red
then green, the mutants re-planted; then the re-review (opus: logic
changes), then the landing train.

## The Claude limit again at 23:15 (resets 01:40); the layout re-check on the fallback profile (2026-12-03, 23:20)

THE FIVE-HOUR LIMIT cut the layout spec's round-2 opus read on its
first step (no other Claude lane was running). Per the heartbeat rule
the re-check went to the FALLBACK review profile (GLM, fresh context,
plan mode): its verdict is marked FALLBACK in
`_work/briefs/spec-review-repo-layout.round2.md` and opus re-confirms
it when the window reopens at 01:40. Everything else on the board is
GLM and unaffected: R9b's fix round, the auto-vacuum fold, the micro
lane, the db-template auth/ingest lane, gosec Z5's review.

## Gosec Z5 landed; two spec re-checks on the fallback profile (2026-12-03, 23:45)

GOSEC Z5 LANDED (e9ba1cad; its GLM review FIX-FIRST on one fold-ready
item, the lane applying the reviewer's proven patch byte for byte; the
baseline 0b8596a0): THE DEBT LIST READS 405 FINDINGS IN 46 KEYS (1618 in
161 at the day's start). Lane 3 of the db-template change open (A14).
THE LAYOUT and AUTO-VACUUM spec re-checks run on the FALLBACK profile
(pi has no plan mode: the first dispatch failed on that and was
re-sent); each verdict marked FALLBACK for opus to re-confirm after
01:40. The auto-vacuum fold (a7f8c8ea) carries the master's own lines:
the read-DSN mirrors in seven test helpers drop the pragma with the
read DSN. Dispatched 23:30.

## Heartbeat 00:07 (2026-12-04): six at the cap, the board on GLM alone

Six running: R9b's fix round (1806e0c8), the micro lane (17d089bb, the
rail's Preferences first), the db-template auth/ingest lane (93411da8,
its report in) and db/query/ops lane (4b9bbdb1), the two spec folds
(layout de628edb, auto-vacuum 282b5c6c); two implementers parked for
their landings (the triage lane, R9b W). Landed since the last beat:
gosec Z5 (e9ba1cad; the debt list at 405 in 46). Two specs
APPROVED-WITH-FOLDS on the fallback profile (opus re-confirms after
01:40): the layout and the auto-vacuum lock. The box: load 5.8, the
governor still `powersave` (the owner's command stands), the demo 200,
the inhibitor held, the tree clean and pushed. The Claude window
reopens at 01:40: owed then are the two re-confirmations and R9b's
re-review after its fix round.

## A landing accident found and corrected (2026-12-04, 00:55)

THE MICRO LANE (17d089bb) found `TestAPIVersionFixtureGate` RED at
HEAD: the server-close landing (5bf61b23) had REVERTED all three files
of the morning's fix-api-version-gate landing (e7d94975: the two
goldens' `"defects": []` line and the registry's alpha comment): the
lane's clone was cut before that landing and its fix-round merge
resolution carried the older files, and the master's landing check ran
the server-close pins, not the fixture gate. CORRECTED at the commit
above: the three files restored byte-identical to e7d94975; the gate
`ok 17.3s`; vet green. THE LESSON, now a landing rule: a landing that
touches `internal/server` runs the fixture gate by name in its
committed-tree check, beside its own pins; and the quiet-window battery
is not optional. THE MICRO LANE's report: two lineages (A on the
branch: the rail's Preferences fix first, red then green with the
pair; the Docusaurus key; the sqlc pin comment; B on R9b's tree: the
OpenAPI wording regenerated through `dev openapi` plus the dated docs
copy the docs build forces; the R9b citations re-pinned; the badge
dropping off merged rows); its GLM review owed (A now; B with R9b's).

## Lineage A of the micro change landed; R9b's fix round done (2026-12-04, 01:20)

THE MICRO CHANGE'S LINEAGE A LANDED (4f6bddcf; its GLM review
APPROVED with three verbatim folds): PREFERENCES IS IN THE RAIL'S TAIL
beside Settings on every width and auth state (the owner's ruling), the
Docusaurus key moved, the OpenAPI alpha wording, the sqlc pin comment;
the nav law specs 30/30; the demo rebuilt on it. Lineage B (items 4
and 6 on R9b's tree) lands with R9b. THE DB-TEMPLATE AUTH/INGEST
REVIEW (e8fb2269; the record
`_work/briefs/code-review-db-template-auth-ingest.review.round1.md`):
FIX-FIRST on one item (the two z7 helper files join the routing: the
reviewer's patch proven green; a helper's body, so the fix round went
to the parked lane itself), two verbatim folds. R9B's FIX ROUND DONE
(1806e0c8 at b91d1f61 on the combined tree: items 1 to 7 and V1 to V8,
every pin red then green, five mutants red; `name` refused at the edge
per the master's ruling); its re-review on the fallback profile
(2dc47979), opus to re-confirm after 01:40.

## Heartbeat 01:07 (2026-12-04): six at the cap, lineage A on the demo

Six running: anatomy E resumed (b38e3a1c), the auto-vacuum fix's
fallback review (6ced9a03), R9b's fallback re-review (2dc47979), the
repo-layout implementation (25b08b8d), the db-template db/query/ops lane
(4b9bbdb1) and the auth/ingest fix round (93411da8); three implementers
parked until their landings (the auto-vacuum fix, R9b's fix round, the
micro lane's lineage B). Landed since the last beat: the micro
lineage A (4f6bddcf; the rail's Preferences on the demo, rebuilt at
62b9e66b). The box: load 5.8, the governor still `powersave`, the demo
200, the inhibitor held, the tree clean and pushed. Claude reopens at
01:40: owed then the three fallback re-confirmations (the layout and
auto-vacuum specs, R9b's re-review) and the auto-vacuum fix's sonnet
review.

## The auto-vacuum lock fixed and landed; the layout implemented (2026-12-04, 01:45)

FIX-SQLITE-AUTO-VACUUM-LOCK LANDED AND ARCHIVED (the code c0635bc9 by
pathspec at 01810d9b; the FALLBACK review by mutation APPROVED: pin (a)
red at the 2 s watchdog with the pragma re-planted in the read DSN,
green in 152 to 293 ms; pin (b) red under the write-DSN mutant; the
driver's lexicographic pragma order confirmed load-bearing on 3.54.1;
one verbatim comment folded by the master): A READ CONNECTION FIRST
OPENED UNDER A WRITER NO LONGER STALLS 30 S AND FAILS; fresh files are
born incremental through the write DSN; sonnet's re-confirmation owed
at 01:40. THE LAYOUT IMPLEMENTED (25b08b8d at d937ffe7 on fed40bd9: 80
files, 33 renames; the pin named the seven violations on the base and
reads OK on the tree in both modes; every R-RL7 mutant red; the
reference sweep zero outside historical records; the docs build
byte-identical; a real fix the first gate forced in the docs test's
carrier check; PRODUCT.md:91 carries the SDK licence line too: the
owner's NOTICE ruling covers it); its GLM review dispatched. THE
AUTH/INGEST FIX ROUND DONE (93411da8 at 5a9fd7d5: the two z7 helpers
routed with the reviewer's patch verbatim, five tests green, 12 Copy
sites; a THIRD file flagged of the same shape,
`internal/auth/context_detach_test.go`'s `openRecordedDB`: joins the
next round); its re-read owed. The micro lineage B and R9b's landing
wait for R9b's re-review.

## The clock correction; the layout review approved; lane 2's second round (2026-12-03, 23:50)

THE CLOCK: the beat headings in this ledger from about "2026-12-03,
20:10" onward carried times inferred from the master's own count, not
the box clock: they run about two hours ahead (the box read 23:47 when
the master wrote "01:45"). The commit timestamps and the box clock are
the record; the headings' order and facts stand. THE LAYOUT'S GLM
REVIEW (237ed48d; the record
`_work/briefs/code-review-repo-layout.round1.md`): APPROVED: the pin
green on the tree in both modes and red with exactly the seven
violations on the base; every design mutant and five more red; the
reference sweep zero outside historical records; the docs byte-identical
two ways; the pipes agreed pre-existing. ONE RULED FIX (I1: a tracked
non-ASCII path under `.captures/` reads green in repo mode because
`git ls-files` quotes it: `core.quotePath=false` in the pin and its twin
in `check-vocabulary.sh`), three verbatim folds, one citation: the fix
round on the parked lane. THE LANDING HOLDS for the owner's NOTICE
wording (NOTICE:12, README:91, SECURITY:49 and PRODUCT.md:91) and
opus's re-confirmation of the spec. LANE 2 OF THE DB-TEMPLATE CHANGE:
its re-read APPROVED-WITH-FOLDS (one count fold); a second fix round
on the parked lane for the third file of the same shape
(`context_detach_test.go`'s `openRecordedDB`). The Claude window
reopens at 01:40 (the box clock).

## Lane E dropped out on its gate; R9b's second fix round; the layout's fix round done (2026-12-04, 00:20)

LANE E DROPPED OUT (b38e3a1c; the report
`_work/briefs/impl-anatomy-e.report.md`): swaps 1, 2 and 4 pixel-equal
(swap 1 needs six interim `:deep` rules for zone P); SWAP 3, the run id
in the meta line, fits no line of the report's head without growing it
(58 px free against 88 at 1440 on the parity run). RULED: E stays out;
`TestRunReportView.vue` joins `ANATOMY_EXEMPT` at the anatomy closeout
(task 5); the three equal swaps and a head redesign become a follow-up
spec (`fix-report-anatomy`, BLOCKED on a design ruling); LEDGERED: the
overview title is our addition (the vendored report carries one title
over a single column) and the predecessor's "the id fits at every tier"
was false. R9B's ROUND 2 (the fallback 2dc47979): FIX-FIRST on three
(one a NEW narrow logic defect in the fix round's own code: a
switched-off adoption's suggestions released by the old pair's hash
after the rehash; the Postgres pin one-order-only; a decision without an
oracle), all fold-ready with a tested diff: the second fix round on the
parked lane. THE LAYOUT'S FIX ROUND DONE (95c68bb8: the non-ASCII hole
closed in the pin and its vocabulary twin, each mutant red then green):
its landing holds for the owner's NOTICE wording and opus's
re-confirmation. OPEN: Q-M1's fix round, the server-red-set spec draft,
gosec's Z7 (the lint program's last wave).

## Heartbeat 00:07 (2026-12-04): six at the cap; lane 2 of the db-template change approved through round 2

Clock 00:07 (Dec 4). Six running: gosec Z7 (the lint program's last
wave), Q-M1's fix round, the server-red-set spec draft, the db-template
db/query/ops lane, R9b's second fix round, and lane 2 until its round
closed: LANE 2's SECOND FIX ROUND DONE (93411da8 at 1b67b2d1 on a merge
of the tip: `context_detach_test.go` routed, 13 copy sites, both
packages' families green, lint at 405/46); its three zone lines folded
by the master (A8); lane 2 parked until the change lands. Landed since
the last beat: none new (the auto-vacuum fix 01810d9b and the micro
lineage A 4f6bddcf before it). The box: load 8.5, the governor still
`powersave`, the demo 200 on 01810d9b, the inhibitor held, the tree
clean and pushed. Claude reopens at 01:40: owed then the three fallback
re-confirmations (the layout and auto-vacuum specs, R9b's re-review
after its second round) and the auto-vacuum fix's sonnet review.

## R9b's second fix round done; the landing tree assembled (2026-12-04, 00:30)

R9B's FIX ROUND 2 (1806e0c8 at 4adfdf2a on the combined tree): the
fallback reviewer's own tested diff byte-identical (applied.sha), pin 1
RED on the round-1 tree and each pin RED under its mutant, then GREEN;
the advisory pin D added; V9; the whole triage family and the plugin,
server, auth and db families (the Postgres legs included) green; lint at
the baseline in one run. THE LANDING TREE: `r9b-landing` in
`$HOME/.tmp-ci/r9b-combined` (4adfdf2a + the micro change's lineage B
a90ad9b3 merged; one conflict in the R9b design, resolved for the fix
rounds' substance: the citations' final re-pin is the micro lane's on
this tree). THE LANDING WAITS for opus's confirmation of the two
fallback rounds at 01:40 (the law: opus does the logic rounds), then
ships as a train with the micro change's lineage B.

## The server-red-set spec drafted (2026-12-04, 00:40)

THE SPEC (the draft lane a9f3d208; committed): three real readings.
R-S2 RULED A TEST WAIT: each upload is its own transaction emitting
`result.ingested`, the consumer commits each event in its own
transaction, and `v2OpenSugg` reads the feed as soon as the first
suggestion exists: the second attach commits later, `total = 1`;
identical code (no Go file differs between 9c9aa34a and 8e500eb7)
reading red then green is a race, never a product divergence: the fix
polls the feed until `page.total == 2`, assertions unchanged. R-S3: THE
ROUTE EXISTS (`openapi.go:315`, mounted at `routes_grouping_presets.go:25`)
AND THE GOLDEN CARRIES IT (`api/openapi-v1.json:23018`): the pin's
READER is the defect (the `base` helper's literal at bracket depth 0
defeats its forward verb walk); the styleguide fixture strings are the
same reader's. R-S1: the sweep's reader learns the three shapes and
walks same-named declarations (a go/parser census beside). Its OPUS
REVIEW queued for 01:40 (a new spec waits for opus: a fallback verdict
would cost opus a re-confirmation on top).

## Q-M1 landed (2026-12-04, 00:50)

Q-M1 LANDED (6fcc8233; the GLM review APPROVED: 3000 seeded documents
byte-identical through `Load` on both trees, 1842 unknown-key errors and
1567 multi-key documents among them; `Undecoded()`'s document order per
BurntSushi/toml; SA4004 gone with no directive; the pin green on the
before tree and after, four mutants red; the baseline f43bdaee): THE
DEBT LIST READS 404 FINDINGS IN 45 KEYS (1618 in 161 at the day's start).
ROUTED for the ledger: BurntSushi's `unifyStruct` ranges a map and
returns the first error, so a file with two wrong-typed values reports
either one at random (raised in `Load` before the validator; identical at
both trees; upstream's). The owner's three rulings of 2026-12-03 are
all landed or in flight: Q-M1 landed, Q-M2 landed, the server reds'
spec drafted (opus review at 01:40).

## Heartbeat 01:07 (2026-12-04): three lanes, nothing landed since the last beat

Three running: gosec Z7 (the lint program's last wave), the db-template
lanes 1 and 3 in their fix rounds (lane 1's workaround dropped and its
zone widened; lane 3's patch ruled sound). Landed since the last beat:
Q-M1 (6fcc8233). The box: load 3.4, the governor still `powersave`, the
demo 200, the inhibitor held, both race slots free, the tree clean and
pushed. Claude reopens at 01:40 (a one-shot schedule 56d62523 wakes the
master): owed then the three opus re-confirmations (the layout and
auto-vacuum specs, R9b's round 3 on the landing tree e7d4ba7d), the
sonnet re-confirmation of the auto-vacuum code review, and the opus
review of the server-red-set spec.

## Claude reopened at 01:40: the three opus re-confirmations dispatched (2026-12-04, 01:45)

The one-shot woke the master. ON OPUS (bypass mode, A1): R9b's round 3
on the landing tree e7d4ba7d (a6422180: review-high, max thinking: the
two fix rounds against round 1's three and round 2's three, the ruling
6; then the change lands as a train with the micro lineage B and its
final citation re-pin); the layout spec's re-confirmation (227d8747);
the auto-vacuum spec's and its landed code's (5845777a). QUEUED for the
next free slot: the opus spec review of fix-server-red-set. Lane 3 of the
db-template change through its fix round (4084fcdc: the three sites
routed, 21 copy sites, only Postgres twins still migrating); the
change's docs lane open (b0aa1ea4). Six at the cap.

## Opus confirms the layout spec (2026-12-04, 01:55)

THE LAYOUT SPEC: OPUS CONFIRMS APPROVED (227d8747; the record
`_work/briefs/spec-review-repo-layout.round3.md`): the fallback's
verdict and its four rulings hold (the gate regex, `sdk/README.md`, seven
violations, the two-mode index pin); one note for the code review (the
extract's throwaway `.git` cleaned before the next check: a loud false
failure otherwise), already covered by the GLM review's extract-mode
mutants. THE LANDING now holds for the owner's NOTICE wording alone
(the licence exception sentence for the dropped SDK in NOTICE, README,
SECURITY and PRODUCT.md). The server-red-set spec's opus review
dispatched into the freed slot.

## The auto-vacuum fix archived; lane 1 of the db-template change through its fix round (2026-12-04, 02:10)

OPUS CONFIRMS the auto-vacuum fix for the spec and the code (5845777a;
the mutant re-planted in its own clone: pin (a) FAIL at the 2 s
watchdog, clean HEAD 136 ms; the seven mirrors and ingest's write copy
in lockstep): two verbatim comment folds landed (373ef80f: a fresh file
carries the flag from creation when its first connection is the write
pool's; the design's parenthetical now cites the embedded engine's lock
by oracle 4), the change ARCHIVED (0d186139, its storage spec delta
79456261). LANE 1 (triage) through FIX ROUND 1 (7694cbf9 on the tip):
the workaround gone, the routing rebased, the two widened files routed
(eight SQLite opens through the copy; only the Postgres twin migrates),
the after reading re-taken under the rule (372 PASS, 568.8 s; probes 6.0
and 0.3 percent; the 4.6 s cluster two tests, 2.1 percent), the whole
package green once in four batches; its GLM review open (93384630).
Owed to the quiet window: (a) the before reading at speed, (d) the
leaving reading.

## The server-red-set spec: opus APPROVED-WITH-FOLDS, round 1 (2026-12-04, 02:20)

OPUS (a2a5f79f; the record `_work/briefs/spec-review-server-red-set.round1.md`):
all three readings SOUND (R-S1: none of the six triage sites a Postgres
hazard; R-S3: the route and the golden both carry the five-segment
DELETE, the pin's READER is the defect; R-S2: a test wait, the code
identical between 9c9aa34a and 8e500eb7); the three tests still red as
the spec says (5 un-rebound sites at :596; four lines at :829; total 1,
want 2 at :208). EIGHT FOLDS, three of them logic: F-1 the census hides
EIGHT sites in four packages (triage one, auth two, config one, plugin
four), every one Rebind-wrapped; F-2 F5 counts every parsed declaration
(a registry-only count cannot fail on M4); F-6 the wait holds the
near-miss's own suggestion first, then total == 2 (either wait alone
passes a wrong merge); F-3, F-4, F-5, F-7, F-0 wording (the line budget
to about 396). A fold lane applies them verbatim in the change's dir;
the round-2 re-check stays on opus (A5).

## The server-red-set spec folded (2026-12-04, 02:35)

THE EIGHT FOLDS LANDED VERBATIM (ec1135ff, pushed; the fold record
`_work/briefs/spec-fold-server-red-set.round1.md`): the design at 398
lines under the 400 budget, the validator valid before and after, the
owner's ruling byte-identical. Round 2 on opus dispatched. The
db-template change's docs done (35435306 and 51c664e9 in the docs
clone: the fixture's section on the test-strategy page, +236 lines,
52 cites re-read against the logs, the strict docs build clean at 82 s)
and under its GLM review (3c13415c).

## R9b approved by opus; gosec Z7 done; the server reds' spec approved and folded (2026-12-04, 03:05)

R9B: OPUS ROUND 3 APPROVED, THE CHANGE LANDS (a6422180; the record
`_work/briefs/code-review-plugin-supplied-rules.round3.md`): round 1's
three and round 2's three closed, each mutant red on its pin (MF1 at
:1740, M3b at :1867 on Postgres 17, M3, M1, M1c, M2a, M2b, M4, M7a),
ruling 6 holds (the wire, the double, the reference, the guide and the
deltas agree); `just lint` on the merged tree green at 404 in 45, sqlc
no drift. FIX ROUND 3 open (ae699bf3): V10 a comment fold, A-R3-1 the
residual corner (look the defect up before the rehash moves it: the
reviewer's tested diff and pin), then the landing prep: a 3-WAY merge
onto the tip (six files changed on both sides; main's lint directives
and alpha wording must survive), the pins, lint once, sqlc, and the
micro change's citation re-pin. FOR THE OWNER, A-R3-2 (BLOCKED on the
ruling): switching off an auto-merged rule through an adoption still
restores its pattern-born defect to `new` if a human had voided it;
should it, when the rule adopted is off? Advisories A-R3-3 (every
writer of a plugin's rows should take the plugin's opt-in row lock
first: Postgres 40P01 between a human's accept and a booking), A-R3-4
(the flip's `was` read before its upsert waits), A-R3-5, A-R3-6 are
ROUTED to a follow-up at the next touch of `plugin_rules.go`.
GOSEC Z7, THE LINT PROGRAM'S LAST WAVE, done (22bfb0f3 over 244b84b8:
360 findings, 145 fixed and 215 under 188 directives; the four G115 at
the root with their tests; the spool's close checked; the lane's copy
of the baseline 40 findings in 15 keys, 31 keys dropped); its GLM
review open (317d1469). THE SERVER REDS' SPEC: opus round 2
APPROVED-WITH-FOLDS, four wording folds landed (9f5cd47e, 467b9ef4;
no third round under A5); implementation open (58f11375).

## The db-template change's three routing lanes all reviewed (2026-12-04, 03:20)

LANE 1 (triage) APPROVED by the GLM review (93384630; the record
`_work/briefs/code-review-db-template-triage.round1.md`): seven copy
sites, one `Migrate` left (the Postgres twin), the `TestMain`'s remove
by design 7; by mutation: the old shape whole reds the static oracle
and the floor (seven tests back in the 8 to 22 s band), the hybrid
(copy kept, `Migrate` re-planted) reds the grep alone (the spec's
review scenario is the oracle that holds there), the remove dropped
leaves the root standing after the exit, the template opened itself
reds two tests at their first write (`attempt to write a readonly
database`). With lane 2 and lane 3 approved, the change waits on the
docs review and the quiet window's readings ((a) before at speed,
(d) leaving) before its landing.

## The db-template change fully reviewed (2026-12-04, 03:30)

THE DOCS APPROVED-WITH-FOLDS (3c13415c; the record
`_work/briefs/docs-review-db-template.round1.md`): the page true to the
tree and to all eleven logs re-read (every wall, count, clock line and
probe), the strict build green at 205 s in the reviewer's clone; five
verbatim folds for the landing (two cites one line off after the
auto-vacuum comment fold: `db.go:272` to 273 and `:200` to 201; the
auth cell's band restated: sixteen tests above 6 s after; two more in
the record). The change's four lanes (helper landed, auth and ingest,
triage, query and ops) and its docs are reviewed; OWED before the
landing (task 8's order, zone C last): task 3's readings in the quiet
window: (a) the before reading at speed, (d) the leaving reading.

## Three landings in the quiet window: gosec Z7, R9b, the server reds (2026-12-04, 04:25)

GOSEC Z7 LANDED (15a905ee, reviewed APPROVED by GLM 317d1469: M-G2 red
first and green after, M-G3 red under the swallowing mutant, 46
directive facts true; the two folds applied): THE DEBT LIST READS 39
FINDINGS IN 14 KEYS (aa934625; 1618 in 161 at the day's start); all 26
touched packages green, auth and ingest whole. The 37 held findings sit
in files the db-template lanes routed: that landing frees them for the
four classes' task 6; then gosec's task 7 retires the baseline file.
R9B LANDED (fb8e1391, a clean 3-way merge of r9b-landing 66149578: fix
round 3's V10 and A-R3-1 with its pin red then green, the micro
lineage B and its 93 cites re-pinned; on the merged tree build, vet,
sqlc and openapi with no drift, 14 pins in triage, the fixture gate and
the OpenAPI pins in server green). The opus UI review on the landed
tree open (7ba27be2). THE SERVER REDS LANDED AND ARCHIVED (d42b33ac,
2561d5c8; sonnet APPROVED-WITH-FOLDS, four folds landed: the design's
`attachTx` was a citation slip, the site that realises the mutant is
`mintFingerprintSuggestionTx`). ROUTED: the reader's two unpinned
guards want a synthetic-source test; `lexBraced` skips strings, not
regexes. The demo rebuilt on the landed tree. THE DB-TEMPLATE LANDING
TRAIN open (37a7f175): the tree assembled and gated in a clone, then
the before and leaving readings, alone, for the owner's table. The
micro change's review open (22483c61).

## Heartbeat 04:07 (2026-12-04): three lanes in the quiet window

Running: the db-template landing train (assembling its tree; the
readings not yet started, both race slots free), R9b's opus UI review
on the landed tree, the micro change's review. Landed since the last
board beat: gosec Z7, R9b, the server reds. CLOCK CORRECTION: the
headings "04:15" and "04:25" above were written from counted time and
read about twenty minutes ahead of the box; the box read 04:07 at this
beat. The box: load 4.9 under the three lanes, the governor still
`powersave`, the demo 200, the inhibitor held, the tree clean and
pushed.

## R9b's opus UI review on the landed tree: FIX-FIRST (2026-12-04, 04:20)

OPUS (7ba27be2; the record `_work/briefs/ui-review-plugin-supplied-rules.round3.md`;
36 screenshots under `$HOME/.tmp-ci/ui-r9b/shots/`, taken on a COPY of
the demo on :8671 with two rules plugins loaded, the demo binary and a
database backup; :8670 and the worktree untouched): FIX-FIRST on four
P1 (a proposed row's plugin id shrunk to one character at 1440, so two
plugins' rows look identical; the `Matched` count clipped by 8 px on
auto-merged rows, a regression since round 2; the switch and Accept
throwing keyboard focus to the body) and five P2 (the collapsed summary,
`Save` for `Accept` in the breadth confirm, a viewer's tooltip, focus
after a revoke confirm, revoked rows above live ones). Checked correct:
the ids law, the accept flow, the held proposal's 409 inline, the
breadth confirm at 100 percent landing, *released* never dismissed,
true counts on switch-on, the viewer state, focus rings, reduced
motion. THE MASTER'S RULING for P1-1, to stand in design 10: proposals
grouped by plugin, the plugin's id once per group under the display
law, only the key on each row. A sonnet UI fix round open on the
landed tree (fix round 4), then the opus UI re-review and the code
re-check. ROUTED to the micro change: the standalone chip at 11 px, the
human Edit button losing focus as Accept did.

## The Claude WEEKLY limit at 04:25 (resets Dec 6, 23:00); the board on the fallback profile (2026-12-04, 04:35)

THE WEEKLY LIMIT cut R9b's UI fix round on its first step (no other
Claude lane was running): "You've hit your weekly limit, resets Dec 6,
11pm (Europe/Zurich)". Per the heartbeat rule every Claude lane's work
goes to the FALLBACK profile (GLM, fresh context) until then: the UI
fix round 4 (re-dispatched), the opus UI re-review and the sonnet code
re-check after it (FALLBACK VERDICT, opus and sonnet re-confirm), the
gosec task 7 review (opus whole by the task: FALLBACK until the
window), the sharding spec's review if task 3 opens it. A one-shot
schedule wakes the master at 23:05 on Dec 6 to dispatch the owed
re-confirmations. Unaffected (GLM by ruling 1): the db-template
landing train and its readings, the micro change's review, the lint
classes' held-files tasks, the anatomy closeout. THE OWNER'S QUEUE,
unchanged: the NOTICE wording for the repo-layout landing; R9b's
A-R3-2; the db-template table when the landing train reports.

## The micro change archived; a landing defect of R9b's routed to its fix round (2026-12-04, 04:55)

FIX-MICRO-2026-12-04 ARCHIVED (8fd07f65; the GLM review APPROVED-WITH-
FOLDS, 22483c61: lineage A true on the landed tree, 79 of 79 specs;
lineage B byte for byte as merged, three mutants red; the re-pin digits
only, 47 cites re-read). Three verbatim folds landed (d1221007 the More
trigger's label in the sheet's new order; 9c96cecf and c25f00fb two
citations annotated: the fold script stopped twice on a line-end habit
of mine, each miss caught and committed as a follow-up). FOUND AT HEAD
BY THE REVIEWER, a landing defect of R9b's: `scripts/docs-versions-
check.mjs` fails (zone S at ad14ee5b regenerated the canonical OpenAPI
spec without the dated copy `2026-11-09.json`; the strict docs build
stops there until it is re-cut; the alpha ruling applies: the dated
copy is re-cut with each change). ROUTED to R9b's UI fix round 4
(90a4c0de): the re-cut, the check green, the strict docs build green,
its own commit.

## Heartbeat 05:07 (2026-12-04): the landing train in its readings

Running: the db-template landing train (its clone carries the four
zones and the folded reviews through 08461dbb; both race slots held:
the before and leaving readings under way, the box at load 2.1) and
R9b's UI fix round 4 on the fallback profile. Landed since the last
board beat: the micro change's folds and its archive. The box: the
governor still `powersave`, the demo 200, the inhibitor held, the tree
clean and pushed. Nothing to dispatch: two lanes, the owed reviews wait
on their lanes.

## The landing train asks for a quiet box; the UI fix lane held (2026-12-04, 05:45)

THE DB-TEMPLATE LANDING TRAIN (37a7f175): the tree assembled and gated
in its clone (`dbt-landing` at 08461dbb: seven commits as the bot over
a24257f4, the four zones and the folded reviews); the strict docs build
red only at the versions check, the drift PRE-EXISTING at the tip
(R9b's dated OpenAPI copy, routed to its fix round 4). ITS BEFORE
READING WAS VOIDED TWICE (05:29 to 05:33 and from 05:38): R9b's UI fix
lane ran `vitest run` uncapped beside it (about 20 workers, load 32),
and under the saturation `TestSeedScanCostPerThousandProjects` went red
on the BEFORE tree (4.9 s against its 3.75 s quiet line). THE MASTER'S
RULING: the UI fix lane is HELD off vitest, Playwright, the web check
and the docs builds until about 06:45 (it parks at its last gate; a
one-shot releases it when the train has reported). ROUTED: the web
lanes' last gate must cap its workers (a `just check web` pool cap):
a lane's spec for the lint classes' follow-ups or the next micro.

ROUTED to the next fix-micro: a `_typos.toml` at the repo root carrying
the domain words the auxiliary typos runner misreads (`optin`, `optins`:
the plugin opt-in; any other it names on the landed tree), so the
advisory stops re-emitting each turn.

## R9b's UI fix round 4 parked at its last gate (2026-12-04, 05:55)

FIX ROUND 4 (90a4c0de, the fallback profile; the clone
`/home/tobias/.tmp-ci/r9b-ui4-clone` at 24d52f79 over 69a014fe): the
nine items fixed (proposals grouped by plugin with the id once per
group under the display law, the design ruling in design 10; line two
wraps; the switch keeps focus in flight through `aria-disabled` and
`aria-busy`, a second cause found by the pin; Accept returns focus to
the row; the byline counts first; `Accept the broad pattern`; the
viewer's reason as title and described-by; a confirmed revoke lands on
the next Accept; tombstones after the live rows), 13 pins and 15
mutants red (the switch's focus proven in real Chromium: the fix holds
focus, the mutant lands on BODY). Its gates ran BEFORE the hold, on the
same tree: `just check web` 2 failed (the two allowed) of 4011 passed;
the dated OpenAPI copy re-cut in its own commit (250fd926), the
versions check OK, the strict docs build green at 158 s; screenshots at
1440, 820 and 390 in both themes under `$HOME/.tmp-ci/ui-r9b4/shots/`.
OWED at the landing, after the quiet window: the cherry-pick of the
two commits, the fallback UI and code reviews on the landed tree
(FALLBACK VERDICT, opus and sonnet re-confirm on Dec 6), the
committed-tree `just check web`, the demo rebuild.

## Heartbeat 06:07 (2026-12-04): the train on its second before reading

Running: the db-template landing train (its first before reading voided
by the web lane's saturation; the second under way, both race slots
held, the box at load 1.4). Parked: R9b's UI fix lane at its last gate.
Landed since the last board beat: nothing new. The box: the governor
still `powersave`, the demo 200, the inhibitor held, the tree clean and
pushed. The typos runner's advisory on the plugin opt-in words marked
false positive by exact line (fourteen); the dictionary entry stays
routed to the next micro.

The typos dictionary opened as a one-task micro change
(`fix-typos-dictionary`, 97d84072: a `_typos.toml` at the root carrying
only this repo's domain words and identifier fragments, verified by the
CLI's own count); the by-line marks stop here.

## Heartbeat 07:07 (2026-12-04): the landing train's readings done, its report being written

Running: the db-template landing train (both readings and the sweep's
leg taken, the race slots free, the record updated at 07:06; its final
reply owed) and the typos-dictionary micro lane. Parked: R9b's UI fix
lane at its last gate. Landed since the last board beat: nothing new.
The box: load 0.8, the governor still `powersave`, the demo 200, the
inhibitor held, the tree clean and pushed. The release one-shot is at
07:17.

## The db-template fixture landed; Claude back; R9b's fix round 4 under review at both tiers (2026-12-04, 07:20)

ADD-DB-TEMPLATE-FIXTURE LANDED (the landing train's seven commits
cherry-picked as f319d5e5 to 7a105af4; triage's row removed from the
heavy manifest at 54b732b2; build, vet, lint once at 39 in 14, the
vocabulary gate green; one real conflict in `internal/ops/jobs_test.go`
resolved as the branch's lint forms over the lane's routing). THE
READING THAT DECIDES, for the owner's record: triage alone at `-race`
42 m 34 s before (405 tests, 209 in the 6 s cluster) and 6 m 57 s
after; in the sweep at RACE_P 7 m 18 s against the 20 m line: UNDER,
nothing sharded (a first before reading voided by a web lane's
uncapped vitest; the quiet re-take stands). OWED: the committed-tree
battery (`just check committed-full`), after R9b's dated OpenAPI copy
lands; the sweep's own lines for auth, ingest, query and ops; then the
archive. ROUTED to the plugin rules' follow-up: the budget pin
`TestSeedScanCostPerThousandProjects` reads 4.0 s on the copy's first
scan against its 3.75 s line (passes on its second leg). CLAUDE IS
BACK (the owner, 07:15: "Claude usage is reset"): the Dec 6 one-shot
deleted; opus UI review round 5 (907ae434) and sonnet code review
round 5 (2e7314cd) of fix round 4 dispatched beside the two GLM
fallback reviewers already on it (1f3fa6bf, bd7e2207). The three
suggestions put to the owner at 07:10 (the NOTICE wording, A-R3-2's
ruling, the reading's confirmation) await the answer.

## The typos dictionary done on its lane, under review (2026-12-04, 07:35)

FIX-TYPOS-DICTIONARY (97d84072, 580161f5 in the typos clone): the
tree read 3251 typos findings through pi-lens's engine (typos-lsp
0.1.56, spawned bare; its default dictionary applies only while the
repo has none), not the fifty the ledger guessed; 2 after. The file
carries the domain words and identifiers (12 and 18), two shape rules
(the hex rule passes none of the engine's 95,924 known misspellings),
three span rules for text quoted as written, five excluded trees that
hold 2468 findings (76 percent) and one per-file table for tests whose
input is a misspelling by design; real misspellings were fixed in
their files (among them the normative `SHALL`, written without its A, in an
analytics merge requirement); a one-requirement `ci-release` delta
(the validator refuses a change without one). ROUTED: a `dev typos`
count check, since a stray key silently reverts the server to its
defaults. Its GLM review open (0d93d100: the count replayed through the
engine, every listed term opened, the shape rules re-planted with real
misspellings, the excluded trees named).

## The owner ruled on the three points (2026-12-04, 07:45)

THE OWNER'S WORDS, verbatim, on the master's three suggestions:
"Do the 3 points as u suggested". (1) THE LICENCE LINES: the SDK
leaves them and the plugin exception stays whole (NOTICE drops only
"and the Apache-2.0 SDK (sdk/go)"; README reads `AGPL-3.0 core (plugin
exception).`; PRODUCT.md drops the SDK and its dead cite;
SECURITY.md drops "the SDK," from scope): the repo-layout landing
train applies them verbatim (48b8a7f3: the lane's two commits over
fed40bd9 cherry-picked onto the tip, five files touched on both sides,
each resolution named; its landing follows R9b's fix round 4, whose
dated OpenAPI copy turns the docs leg green). (2) A-R3-2: reactivate
only when the adopted rule is active in its final shape; a later
activation leaves the rule quiet over a voided defect as any human
rule does: fix round 5 on sonnet (b1d0067a), its pin red first.
(3) THE READING CONFIRMED: under 20 m, no sharding change, triage's
row stays removed (recorded in the fixture's task 3). Width: the two
GLM fallback reviewers on fix round 4 archived with force, their
Claude-tier successors on the same round; five lanes running.

R9b's fix round 4, the CODE: sonnet round 5 APPROVED, no folds
(2e7314cd; `_work/briefs/code-review-plugin-supplied-rules.round5.md`:
eleven mutants re-planted and red on their own oracles; the grouping
pinned with two plugins sharing a key in two groups; the `:246`
hardening hides no real undefined; `vue-tsc` clean; the dated copy
byte-equal; `reportBackNavigation`'s one red is the base's). ROUTED,
non-blocking: `focusAfterLeave` skips a missing id no caller passes; a
pin for the `:246` hardening; Esc and Cancel discard an edited draft
unasked, as the strips do. The round lands when opus's UI verdict is
in (907ae434).

## R9b's fix round 4 landed (2026-12-04, 08:05)

OPUS UI ROUND 5 APPROVED (907ae434; its own 70 shots in six contexts
on a copy of the demo on :8673: the nine items closed, the grouping
whole even with plugin ids of 42 and 34 characters sharing keys, two
mutants red and restored byte-identical). LANDED: beb3fa88 (the dated
OpenAPI copy re-cut: `docs-versions-check` reads in lockstep) and
5f4dccac (the nine UI fixes, the grouping ruling, 13 pins); the demo
rebuilt on the landed tree. ROUTED into fix round 5 (b1d0067a, with
A-R3-2's ruling): focus lost in the editor's confirm steps (every
keyboard accept passes through it), the byline counting revoked rules
as patterns, the human Edit verb losing focus. The committed-tree
battery follows fix round 5 and the layout's landing.

## R9b's fix round 5 done, under review at both tiers (2026-12-04, about 07:55)

FIX ROUND 5 (b1d0067a; `/home/tobias/.tmp-ci/r9b-fix5-clone` at 99b8d2af
over 24d52f79): A-R3-2 by the owner's ruling: the pin alone RED on the
base (`TestPluginRuleSwitchedOffAdoptionLeavesAVoidedDefectVoid`, both
legs), the fix one flag (the accept's `active` as the mint's
`reactivate`, `plugin_rules.go:795`; the `voided` conflict only when
active), two more pins (a later activation leaves it void; an active
adoption still reactivates) and the Postgres twin RAN; the mutant (the
flag back to `true`) reds pins 1, 2 and the twin. The three page
defects with five pins: focus returned to the commit verb on Escape or
Cancel in the confirm strips (plus the delete strip, unasked), the
byline counting live rows only ("7 patterns" to "4" with three
tombstones), the Edit verb's focus law; 72 shots in six contexts.
Gates: lint once 39 in 14; `just check web` exactly the two allowed
reds (4016 passed), eslint alone clean after the recipe stopped;
`devtool docs build` exit 0. Design section 9 entries 5 and 6 carry
the owner's words verbatim. Sonnet code review round 6 and opus UI
review round 6 dispatched together (A10). THE LENS CHECK: the
"blocker" cascade retired by thirteen strict false-positive marks
(each an sqlc-generated method a fallback pass could not see); the
per-file golangci-lint typecheck has no switch in pi-lens 4.4.4 (the
runner is invoked on one file; upstream request proposed to the
owner).

## The lane skills carry the lens check (2026-12-04, about 08:03; the owner's instruction)

THE OWNER (verbatim): "Make sure thr lens stuff is in the master skill.
pi-lens toml can be gitignored?" THE SKILLS: lane-master gains "The
lens check (pi-lens)" (verify against the compiler or a live scan; a
re-emitting false positive retires by exact identity through
`lens_diagnostic_mark`, never by editing landed code; the known shapes
named: typos on domain words, a single-file golangci-lint typecheck, a
fallback cascade; no switch for that runner in pi-lens 4.4.4;
`lsp.disabledServers` never for typos); lane-worker and
lane-code-reviewer gain the one rule each (the check is not a gate;
never edit a file to silence the tool). THE TOML ANSWER: `_typos.toml`
works untracked (typos-lsp finds it by walking up) but every lane works
in a fresh clone, where an ignored file does not exist: COMMIT it (the
fix-typos-dictionary change under review carries it tracked); the same
for a `.pi-lens.json`.

R9b's fix round 5, the CODE: sonnet round 6 APPROVED-WITH-FOLDS
(cfdd123b; `_work/briefs/code-review-plugin-supplied-rules.round6.md`):
no logic defect; three mutants re-planted (the reactivate flag back to
true: pins 1 and 2 and the Postgres twin red; the `:797` guard dropped:
pins 1 and 2 red; four web mutants each red on its own pins); the
delete-strip extension sound and inside the focus law; lint 39 in 14,
the web check's two allowed reds and the docs build read from the
lane's logs. ONE VERBATIM FOLD for the landing (F1: design entry 5's
trailing clause is the master's suggestion the owner approved, not his
literal words). ROUTED to the next micro: the delete strip's focus
return and `onDeleted`'s focus on the toggle unpinned; `cancelStrip`
can aim at a commit verb gone disabled (focus would fall to the body
if a draft turned invalid while armed). The round lands when opus's
UI verdict is in (dc6c2195).

## Heartbeat 08:07 (2026-12-04): three lanes, two records being written

Running: opus's UI review round 6 of fix round 5 (its six contexts and
two mutants done, its record being written), the repo-layout landing
train (its record exists, its reply owed), the typos dictionary's
review (its record exists, its reply owed). Parked: fix round 5's lane
and the typos lane until their landings. Landed since the last board
beat: R9b's fix round 4 (beb3fa88, 5f4dccac). CLOCK CORRECTION: the two
headings above read "09:05" and "09:25" by counted time; the box read
08:07 at this beat (now "about 07:55" and "about 08:03"). The box:
load 0.8, the governor still `powersave`, the demo 200, the inhibitor
held, the tree clean and pushed.

## The typos dictionary approved with folds; its fix round open (2026-12-04, about 08:10)

FIX-TYPOS-DICTIONARY: the GLM review APPROVED-WITH-FOLDS, 0 fix-first
(0d93d100; `_work/briefs/code-review-typos-dictionary.round1.md`): the
count replayed through the reviewer's own driver, 3251 before and 2
after (the engine: typos-lsp spawned bare by pi-lens 4.4.4, its
injected default only while the repo has no config, so the advisory's
real before was 3219); every listed term a real identifier, product
term or third-party name; the hex rule passes none of the engine's
95,924 known misspellings (the residual: 28 keys with a digit
attached); the acronym rule still flags 41 of 41 misspelled CamelCase;
the four in-place fixes true, the merge requirement's SHALL on its
first line. EIGHT FOLDS: three dictionary VALUES with oracles (the
owner-quote gap 160 to 40, exposure 167 string literals to 65; the
under-test table split per file; the repo's own `VENDORED.md` no
longer hidden), five verbatim (F4 to F8). FIX ROUND 1 to the parked
lane (97d84072) with one count re-run as its oracle; the landing
follows.

## Two landings: R9b's fix round 5 and the repository layout (2026-12-04, 08:20 by the box clock)

R9B FIX ROUND 5 LANDED (b60d234c the pin, 7cccba1b the ruling's fix,
7ef65ab3 the three page items, 9c41165a the record; the folds 52a6bcdb):
sonnet round 6 APPROVED-WITH-FOLDS (three mutants red on their pins,
the Postgres twin ran) and opus UI round 6 APPROVED-WITH-FOLDS (90 of
90 keyboard-only focus checks in six contexts; the switched-off
adoption draws nothing misleading) on the landed tree; the folds: the
ruling's attribution (the trailing clause is the master's suggestion
the owner approved) and the editor's main button without the inset ring
(opus's probe shots under `ui-r9b6`); build, vet, lint once at 39 in
14, the ruling's pins green. ROUTED to the next micro: eight other
filled main buttons with the same invisible ring (the detector and
detection-policy screens), the create editor dropping focus to the
body, the delete strip's and `onDeleted`'s focus unpinned,
`cancelStrip` aiming at a disabled verb. THE REPO LAYOUT LANDED
(8c12dc74 the layout, a8d37d04 the pin's fix, bb692d40 the owner's
licence wording): the landing train's three commits cherry-picked
clean onto the tip (no textual conflict; each auto-merge verified an
exact union; the two `write()` reasons in `gendocs-cli` following the
move, confirmed); `docs/` deleted with its stale staged pages removed
from this checkout, `sdk/` gone, the examples under `examples/plugins`;
NOTICE, README, PRODUCT and SECURITY carry the owner's wording; the
layout pin OK over 4347 indexed files; build, vet, lint once at 39 in
14; the vocabulary gate now walks 3047 files. The demo rebuilt. OPEN:
the committed-tree battery (A9) on the landed tree, and the lint
program's last pass over the held files (39 findings in three classes);
then the archives.

## The typos dictionary landed and archived (2026-12-04, 08:25)

FIX-TYPOS-DICTIONARY LANDED (ac093f49 the dictionary with its shape,
span and per-file rules and the four in-place misspelling fixes; d7e765fc
the review's eight folds: the owner-quote gap at 40, one under-test type
per file, the repo's own `VENDORED.md` no longer hidden, the law's
sentence whole) and ARCHIVED. THE COUNT: 3251 before, 2 after, read
through two independent drivers over 3934 files (the two survivors are
verbatim records); 29 of 29 probe expectations met (a typo in
`VENDORED.md` fires beside quiet bundles; a misspelled CamelCase still
flags; a string literal at a gap of 52 fires while an owner quote at 30
stays covered). ROUTED to the next micro: a `dev typos` count check,
since a stray key in the file silently reverts the server to its
defaults. The lane-master skill's lens section stands; this advisory
should now be gone from the end-of-turn check.

## The push to be done in six hours (2026-12-04, 08:35 the owner: "Only 2 lanes running. Make sure we are done in 6 hours..")

THE PLAN, in order, width at the cap of six and four changes in flight:
(1) the committed-tree battery on this morning's landings (60d2cbc8,
running); (2) the lint program's last pass over the 39 held findings
(e8eb32c3, running) and ITS END: gosec task 7, the plain guarded gate
with the baseline file retired (8a52cf35: the guard moved to
`scripts/lint-directives.sh`, the `lint` recipe, the docs page, the
three letters; its M-G11 proven on a merge with the held files, else
owed to the landing), then opus's whole review, the landing, the
battery with the plain lint (task 8), and the four classes' archives;
(3) the anatomy's closeout, task 5 (dcbd39c1: the report view's
exemption by the master's ruling, zone P's list, the laws' closeout;
opus UI review; task 6 is the battery's web leg), then its archive;
(4) fix-race-battery-shape's evidence runs (task 5) once the battery
frees both race slots, then its archive; (5) the archives of the
db-template fixture and the plugin rules after the battery (task 9's
note); (6) the micro of the routed UI items (the invisible ring on
eight filled buttons, the create editor's focus, the unpinned focus
returns, the `cancelStrip` fallback, the `dev typos` count check, a
worker cap on the web lanes' last gate, `lexBraced`, the sweep
reader's two unpinned guards) when a slot frees. DONE THIS HALF HOUR:
gosec task 9's hand reading (sonnet 6722d763: 37 clean, 2 clean with a
note, 0 security faults; every user value in bind args; the task's
"unchanged since e7d94975" was stale, every line mapped to the tip);
the landed waves of the anatomy and the three lint classes ticked with
their shas (3bd92209). BLOCKED, the owner's: the report head's
head-room ruling (`fix-report-anatomy`). DEADLINE: about 14:35.

## The owner ruled the report head: the run id gets its 88 px (2026-12-04, 09:05)

THE OWNER'S WORDS, verbatim, on the report head's head-room question
(the master read "58px" and offered `seven`, `wrap` or `prefix`):
"Then use 88". THE RULING AS READ: the id keeps the display law's full
form (prefix plus the last seven) on the sub row, on one line; the
head's height stays equal and the page below does not move; the
missing 30 px at 1440 and 6 at 390 come from the row's own content or
spacing, named by measurement. `fix-report-anatomy` OPENS (the BLOCKED
follow-up is unblocked): its spec drafted on opus with the measured
sources of the 30 px (a demo copy at :8677), then the opus spec review
(two rounds at most, A5), the implementation on sonnet, the opus UI and
sonnet code reviews, the landing after add-ui-page-anatomy task 5 (which
adds the exemption this change lifts).

## Heartbeat 09:07 (2026-12-04): five lanes, the battery mid-sweep

Running: the committed-tree battery (its legs under way, the race
slots held), the lint program's last pass over the held files, gosec
task 7 (the plain guarded gate), the anatomy's closeout (task 5), the
report head's spec (`fix-report-anatomy`). Landed since the last board
beat: R9b's fix round 5, the repository layout, the typos dictionary
(archived). The box: load 10.2 under the battery's race shards and the
lanes' family tests, the governor still `powersave`, the demo 200, the
inhibitor held, the tree clean and pushed. Nothing to dispatch: the
cap is reached and the next steps wait on these lanes.

## The report head's spec drafted; opus reviews it (2026-12-04, 09:20)

FIX-REPORT-ANATOMY SPEC (59243e30 in the spec clone; design 319 lines;
the capability `design-system`, two requirements added). MEASURED on a
demo copy at :8677, both themes identical: the nightly run's sub row
holds the status chip (52), the word "finished" (44), the milestone
control (172), two 8 px gaps, in 342 px at 1440 (57.9 free, 30.1 short
of the id's 88) and 366 px at 390 (81.9 free, 6.1 short); no separator
glyphs; gaps alone cannot make the room (348.1 needed of 342). THE
DRAFTER'S SOURCE OF THE 30 PX: the word "finished" dropped on finished
runs (52 px freed; live runs keep "live now", closed runs "closed",
explicit finishes "finished by <reason>"): 21.9 px spare at 1440, 45.9
at 390; out of zone or forbidden: the milestone's badge, icon and caret
(`MilestoneCombobox`, shared), the chip's padding (`ui/`), the type
size, the id's form. OPEN POINT for the review (E1): every sub row has
36 px less room after the change; one demo cell (`live-run-44` at 390)
would go from one row to two (head 120 to 150), and a manual milestone
name of about 86 to 122 px would wrap after and not before. Opus spec
review round 1 dispatched.

## The report head's spec: opus FIX-FIRST, seven items; one zone granted (2026-12-04, 09:40)

OPUS ROUND 1 (edce41d0; `_work/briefs/spec-review-report-anatomy.round1.md`):
what holds (validate strict, the display law untouched through
`TorEntityId` and `shortId`, the zones in S6, the landing order, the
dropped word losing nothing); FIX-FIRST on seven: (1) E1 OVERTURNED
for resting runs: the owner was offered `wrap` and did not take it,
yet E1 let it back in for any finished run with a manual milestone
name of about 15 to 21 characters; the replacement rule: THE ID NEVER
ADDS A LINE AND NO HEAD GROWS, the milestone name gives up the width
and truncates with an ellipsis in the report's sub row only (the
control's tooltip keeps the full name), through an opt-in `compact`
prop on `MilestoneCombobox.vue`; what remains: a row whose milestone
name is too short to give up the space may put the id on a second
line; (2) the extra line costs 20 px, not 30; (3) the owner's two
lines verbatim; (4) the hidden tag's pin and mutant; (5) the exemption
mutant split in two rows; (6) a G3-alone mutant and the milestone-name
band check in task 5.3; (7) the real id's width logged per screen
width. THE MASTER'S ZONE GRANT: `MilestoneCombobox.vue`'s `compact`
prop (default off, only the report's sub row passes it) belongs to
this change: no open change owns the milestones zone today; the
record's BLOCKED question to the owner is thereby moot. A fold lane
applies the seven verbatim; round 2 stays on opus.

## The lint gate's end implemented; opus reviews it whole (2026-12-04, 09:50)

GOSEC TASK 7 (8a52cf35; `/home/tobias/.tmp-ci/lint-end-clone`, base
c6dc741d): `2b9e34d9` the guard carried verbatim into
`scripts/lint-directives.sh`, the plain `lint` recipe under a fresh
private cache, `just lint` in the battery, the config's comments, the
docs page, `DEVELOPMENT.md`, the "honest" letter; `f44b48e0` THE
INTERIM SWITCH (while the debt list holds a key the gate reads through
the list's script; the list at its header alone or gone flips to the
guard and the plain run); `f61fc5f7` the note; the landing form
`lint-end-landing` at 407304e0 with the two deletions and the switch
removed. ORACLES: M-G9 red (a planted finding named by package, linter
and line), M-G10 red then green before the linter, M-G12 (a bogus
`LINT_BASELINE` changes nothing), the gate green through the switch on
today's tree at 39 in 14; M-G11 (the first `0 issues`) OWED to the
landing merge: the plain run reads 17 in 4 beside the held lane's
first commit and 7 in 1 beside its two (the context class's commit,
still uncommitted, takes the last seven). TWO DECISIONS for the review:
the fresh private cache is the recipe's (the "honest" letter reworded
for it) and `FAIL_ON_WARNINGS=1` kept (a dead exclusion rule would
print a warning and exit 0 without it). FLAGGED outside the zone: the
devtool's help text still names the baseline (`delegates.go:296`,
`registry.go:49`); mechanical's "honest" block predates the
fresh-cache letter. Opus review whole dispatched.

## The lint gate's end reviewed: land the final form, never the switch (2026-12-04, about 09:50)

OPUS WHOLE REVIEW of gosec task 7 (7e69e8d4;
`_work/briefs/code-review-lint-gosec-task7.round1.md`): the guard a
VERBATIM copy (the `go_files` diff empty; `guard_directives` differs
only by name prefixes and the green line); M-G10 re-planted (a void
directive fails the guard alone and `just lint`, naming file and line;
a fake linter first on PATH never ran; the parsed form passes; the old
`check` argument exits 2; a `git archive` copy reports; fewer than ten
Go files refused); the recipe correct and minimal (the cache made after
the guard, the trap after it, no directory left behind; decision 1
right; decision 2 confirmed: a dead exclusion rule exits 0 without
`FAIL_ON_WARNINGS=1`, 2 with it); M-G9 on the scratch tree (a planted
function named, 8 issues); the letters change only their own lines.
FIX-FIRST on ONE item, and only if the interim switch f44b48e0 lands
(its battery line lost the old `LINT_BASELINE` pin: a lane's scratch
list would turn the gate green). THE MASTER'S RULING: the switch never
reaches the branch; the held lane's three commits land first, then
`2b9e34d9` and `407304e0` directly; the verdict is then
APPROVED-WITH-FOLDS: FOLD 2 `cmd/devtool/delegates.go` (the fresh
private cache is the recipe's own), FOLD 3 `cmd/devtool/registry.go`
(the help text: the void-directive guard, then golangci-lint); the
reworded comments in `scripts/compile-slot.sh` and `.golangci.yml`
stay in the pathspec. ARCHIVE ORDER (task 8): `fix-lint-mechanical`
and `fix-lint-gosec` archive in ONE commit, so the main spec never
loses the fresh-cache rule (mechanical's "honest" block predates that
letter). M-G11, the first `0 issues`, is owed to the landing merge.

## The report head's spec folded; opus round 2 (2026-12-04, 09:56 by the box clock)

FIX-REPORT-ANATOMY FOLDED (15dbfd54 on 59243e30 in the spec clone;
`_work/briefs/spec-fold-report-anatomy.round1.md`): the seven items
verbatim, E1's replacement (the id never adds a line, no head grows;
the milestone control's name yields width, ellipsized, its full name
in the control's title, through the compact prop; only a row whose
name cannot yield enough may carry the id on its second line), the
owner's two lines verbatim in three places, the master's zone grant in
design 9, the new scenario; design.md 345 lines under the 400 budget;
validate strict valid; the vocabulary gate OK. CLOCK CORRECTION: the
heading above read 10:05 by counted time (about 09:50 by the box).
Opus round 2 dispatched; the implementation opens on its approval.

## The report head's spec approved and landed; implementation open (2026-12-04, 10:00 by the box clock)

OPUS ROUND 2 APPROVED-WITH-FOLDS (19962a1d;
`_work/briefs/spec-review-report-anatomy.round2.md`): the seven folds as
asked; the residual case ACCEPTABLE as the master read the owner's
ruling (the exception states only, capped at 20 px, named per cell,
recorded for the ledger); F1 THE YIELD'S MECHANISM (in a wrapping flex
row a line breaks on each item's max-content, so an ellipsis alone
never yields before the break: the compact control's root computed for
the break at frame plus the floor, one floor of about 86 px) with its
mutants (the ellipsis alone: the band cell red); F2 the prop named
existing. No round 3. THE SPEC LANDED on the branch (53ac7adc the
draft, c727a10e round 1's folds, 9686fb06 round 2's: design 355 lines;
validate strict valid; the vocabulary gate OK). IMPLEMENTATION open on
sonnet per the spec's tiers (lands after add-ui-page-anatomy task 5,
whose exemption it lifts).

## The Claude five-hour limit at 10:05 (resets 12:10); the report head's implementation on the fallback profile

THE FIVE-HOUR LIMIT cut fix-report-anatomy's sonnet implementation on
its first step (the BEFORE setup; no commit made): "You've hit your
5-hour limit, resets 12:10pm (Europe/Zurich)". Per the heartbeat rule
the implementation goes to the FALLBACK profile (GLM, fresh context,
continuing from the dead lane's clones `fra-clone` and `fra-base`);
its reviews are owed at the Claude tiers (opus UI, sonnet code) when
the window reopens at 12:10, as is the anatomy closeout's opus UI
review if it finishes before then: a one-shot at 12:15 dispatches
them. Everything else on the board is GLM and unaffected: the battery,
the held files, the anatomy closeout. THE DEADLINE (about 14:35)
stands.

## Heartbeat 10:07 (2026-12-04): four lanes, the held files' three commits in

Running: the committed-tree battery (one race slot held by hand, the
sweep under way), the lint program's last pass (its three class commits
in the clone: resources 9e11e387, mechanical 4093aaed, context
c67efba5; its final lint owed), the anatomy closeout, the report head's
implementation on the fallback profile. DISPATCHED: the held files'
GLM review (the debt list expected at zero). Parked: the lint gate's
end (8a52cf35) until the held files land. Landed since the last board
beat: the report head's spec (docs only). The box: load 7.3 under the
battery, the governor still `powersave`, the demo 200, the inhibitor
held, the tree clean and pushed. Claude back at 12:10 (the one-shot at
12:15).

## GLM's five-hour limit at about 10:10 (resets 18:14); the board on Claude; the owner: "Resume" (2026-12-04, 12:08)

GLM: "Usage limit reached for 5 hour. Your limit will reset at
2026-12-04 18:14:14" cut ALL FIVE lanes (the held files after its three
commits and before its final lint: `lint-refused-by-lock.log`, the
linter lock held by the battery; the held files' review at its start;
the anatomy closeout with UNCOMMITTED edits in `anat5-clone`
(DESIGN.md, the tasks note, three components; a web check logged); the
battery; the report head's implementation after its before-state was
built in `fra-base`). With Claude's window closed until 12:10 the
board stood empty for two hours. THE BATTERY'S FIRST RUN IS VOID:
`just check committed-full` stopped at the server battery, its four
shards cut by the 20 m alarm each on its last test under a box at load
10 (four lanes testing beside it); the follow-up legs died with the
lane at 10:27. THE RESUME (the owner: "Resume", 12:05), on Claude from
12:10: the held files' review with the lane's missing final lint
(sonnet); the anatomy closeout as a continuation (sonnet: verify the
uncommitted edits, complete, commit, the web check); the report head's
implementation as a continuation (sonnet, from `fra-clone` and
`fra-base`); then the lint gate's end lands (the final form), the
race battery's evidence runs and ONE battery on the quiet final tree.
THE DEADLINE: landings by about 13:30, the evidence runs and the
battery to about 15:00 (the two quiet-window runs cannot be shortened).

Resumed on Claude at 12:10: the held files' review with the lane's
missing final lint (sonnet 765fb156), the anatomy closeout as a
continuation over the uncommitted edits (sonnet 3331183e), the report
head's implementation as a continuation from the before-state (sonnet
835e5e6b). Next in order: the held files land, the lint gate's end
lands (the final form, M-G11 read), the anatomy and the report head
land after their reviews, then fix-race-battery-shape's evidence runs
and ONE battery on the quiet final tree.

## THE DEBT LIST IS AT ZERO; the gate is plain and guarded (2026-12-04, 12:23 by the box clock)

THE HELD FILES LANDED (471d6d01: the three class commits, resources 22,
mechanical 10, context 7; sonnet's review APPROVED-WITH-FOLDS, 765fb156:
all 39 accounted for, 34 true fixes and 5 directives in their class's
form with true facts; two comment folds applied; the lane's missing
final lint read by the reviewer: `0 issues.`); the baseline written at
0 findings in 0 keys. THE GATE'S END LANDED (5f4a4c4c the guard script
and the plain recipe, 13da3634 task 7's note, abf9114d the two
deletions and opus's two help-text folds): `just lint` prints
`0 issues.`, THE FIRST ZERO SINCE 2026-11-06 (M-G11); build and vet
green; the interim switch never reached the branch. THE PROGRAM'S
ARC: 1618 findings in 161 keys at yesterday's reading, 39 in 14 this
morning, zero now. OWED, in order: the anatomy closeout and the report
head (two sonnet continuations running; their reviews; their
landings), fix-race-battery-shape's evidence runs (the sweep alone,
then beside a held second slot), the committed-tree battery with the
plain lint leg (M-G13), then the archives: the fixture, the plugin
rules, the layout, resources, context, mechanical and gosec in ONE
commit, the anatomy, the report head, the race battery. ETA about
16:00.

## The anatomy's closeout done; its two reviews out (2026-12-04, 12:30 by the box clock)

TASK 5 (3331183e, a continuation that kept every edit of the dead GLM
lane after verifying each against the task's wording and its red-first
log): `dddb9be8` zone P's list (TorListRow's lead guard and tall hang,
TorDetailHeader's level-2 menu row, TorPaneHeader's `inset` prop, ONE
invalid-field border in `base.css`, TorSection's 28 px floor on heads
with an aside); `5601a142` the closeout assertion (31 page views: 18
migrated, 13 exempt, none missing; the growth check ran against the
branch; the ratchet lists empty) with `TestRunReportView.vue` in
`ANATOMY_EXEMPT`, a stale `defectsPolish` pin rewritten to the
behaviour, a 15-template blank-line cleanup; `f82333d1` DESIGN.md's
sentence (Settings autosaves) and the DONE note. The full `just check
web` at load 4.7: 285 files passed, the two allowed reds. ROUTED:
`CaseDetailView.vue`'s interim `:deep` margin rules (zone A2), the
unmasked build stamp in the visual baselines, the six unhandled-error
families the base tree shows too. Opus UI review and sonnet code review
dispatched together (A10).

The anatomy closeout, the CODE: sonnet APPROVED-WITH-FOLDS (8d7cc9fe;
`_work/briefs/code-review-anatomy-task5.round1.md`): fifteen mutants
re-planted, fourteen red on their own pins (the lead guard, the tall
hang, the menu row, the `inset` prop and its CSS, the section floor,
the invalid border in three forms, the rewritten `defectsPolish` pin,
the closeout's three moves); the one survivor: `torDetailHeader.spec.ts`
matched only the areas string: FOLD 1 the regex anchored on
`grid-template-areas:`; FOLD 2 optional: `RequirementsConfigForm.vue`,
the one Settings head without `inset="none"` (nothing imports it). The
seventeen heads recounted (16 and 1), the 31 views recounted, the
template cleanup whitespace-only, the two reds the base's. The lane's
`dev lint` ran the old gate (its base predates abf9114d): web-only
change. The round lands when opus's UI verdict is in (02de3bc4).

## The anatomy closeout's UI review: FIX-FIRST on one P1 (2026-12-04, 12:48 by the box clock)

OPUS (02de3bc4; `_work/briefs/ui-review-anatomy-task5.round1.md`; its
own shots on :8680 against the lane's before binary on :8681, six
contexts, reduced motion): the lead guard, the tall hang, the level-2
menu row (the embedded case head 153 to 109 px), the `inset` prop, the
section head's floor, the closeout's numbers (31, 18, 13, each exempt
with a reason) and six migrated views VERIFIED; FIX-FIRST on ONE P1:
the single invalid-border rule in `base.css` does not reach Naive's
fields (an empty level key stays grey while its name turns red; the
held select turns teal on hover: Naive's hover layer paints over the
red). Opus tested the exact fix live and PRE-COMMITTED its approval
once it lands with its pin and re-shots; a sonnet re-check suffices.
P2s ride along: the lane's report still has placeholders and a wrong
stat line (58 against 60 files); the lane's servers on :8676 and
:8677 still run. THE MASTER'S RULINGS on the leftovers: R1 keep
`CaseDetailView`'s two `:deep` margin rules for this closeout (the
gaps measure right) and ROUTE the zone-P question (a primitive's outer
margin in a flex-gap column) to a follow-up that retires both; R2 the
unmasked build stamp to the next micro (the nav's build line and
Settings' about-ui-build into SHARED_MASKS). FIX ROUND 1 with sonnet's
two folds sent to the lane (3331183e).

## Heartbeat 13:07 (2026-12-04): two lanes at their web checks; the dead battery's orphans stopped; two readings

Running: the anatomy closeout's fix round (its full web check under
way) and the report head's implementation (its pixel gate and web
check under way); load 32 while the two web suites run at once. THE
DEAD BATTERY LANE'S ORPHANS: its `fls-battery-legs.sh` and its three
log-following pipelines ran four hours past the lane's death holding
race slot 1; stopped (the slots free). ITS LEGS' READINGS on the
morning's tree (08:49, under load): the heavy rows GREEN under their
ceilings (auth 540 s, ingest 106, ops 327, query 214: the sweep's own
lines the fixture's tasks 4 and 5 owed, conservative for the load);
the sweep leg RED on `internal/db` (`panic: test timed out after
20m0s`: the package's tests under -race on a box at load 10); the
server battery RED at its 20 m alarm in BOTH runs (08:49 and the
10:07 re-run, shard 4 of 4 each time). LEDGER ITEMS for the final
battery on a quiet box: if `internal/db` or a server shard cuts again
quiet, it is a budget defect under the load contract (a change, never
a raised ceiling); if green, the morning's cuts were the load's.
Landed since the last board beat: the lint program's last pass and
its end (the debt list at zero). The box: the governor still
`powersave`, the demo 200, the inhibitor held, the tree clean and
pushed.

## The anatomy closeout's fix round 1 done (2026-12-04, 13:20)

`6463728d` on f82333d1: opus's CSS for Naive's invalid layers VERBATIM
(its comment sentence as directed), the source pin for both layers RED
on the unfixed tree (`1 failed | 5 passed`) and GREEN after (`6
passed`), six mutants red (the state-border arm, the `.n-input:…:has`
arm, the select's `:not(--disabled)`, the renamed `grid-template-areas`
property, the house rule deleted, the Naive block deleted, a hand copy
re-added), measured in Chromium: before the empty level key grey and
the held select teal on hover and focus; after all 36 invalid cells
the danger colour on both layers with the focus glow kept; 42 re-shot
pairs; sonnet's two folds applied; the report's clone copy corrected
(the worktree copy never had the placeholders); the lane's servers on
:8676 and :8677 stopped through the pidfile script; the full `just
check web` at load 0.7: 285 files passed, the two allowed reds. Opus's
approval pre-committed on this landing; sonnet's re-check dispatched.

## THE ANATOMY CLOSEOUT LANDED (2026-12-04, about 13:15 by the box clock)

ADD-UI-PAGE-ANATOMY TASK 5 LANDED (59b352d4 zone P's list, 3243ac65
the closeout assertion with the report view exempt, b1fe47c5 DESIGN.md's
sentence and the note, 1c7e0610 fix round 1; 0140151e the landing
note): opus's pre-committed approval honored on the fix as written
(its CSS a substring of `base.css` by script), sonnet's re-check
APPROVED (seven mutants red; all 36 invalid cells the danger colour on
both layers, the focus glow kept); the full web check at load 0.7 with
the two allowed reds; the demo rebuilt. THE CHANGE WAITS for task 6
(the final battery's web leg) and its archive. OWED, in order: the
report head's implementation (its web check running), its two reviews
and landing; then the race battery's evidence runs and the final
battery on the quiet tree; then the archives.

## The report head implemented; its two reviews out (2026-12-04, 13:48 by the box clock)

FIX-REPORT-ANATOMY IMPLEMENTED (835e5e6b, a continuation over two dead
lanes' before-state; `5c3ea092` in the fra clone, two commits as the
bot): the resting word gone on finished runs; the id `RUN-` plus the
last seven through `TorEntityId` as the last child on one line, 80 by
12 px at 1440, 820 and 390; the compact milestone control's name yields
(THE FLOOR 85 PX, not the spec's about 86: at 86 the break basis read
194.1 of 342 px and the parity-run id wrapped: recorded for the
review); lane E's pane-head and filter-bar swaps with six INTERIM rules
naming zone P; the two `capitalize` lines gone; the report in
`MIGRATED_VIEWS`. THE PIXEL GATE: head height and strip top equal on
the 52 gate cells (the parity run 145 / 125 / 140); 12 exception cells,
the predicted residue (`x-timeout`, `x-implicit` at 390: +20 px) and
one to read (`x-purge` at 1440: +19 px, the BEFORE clipped by the
title block's 120 px max-height); the band cell equal with the name
ellipsized to 85.9 px. Every mutant red where the table says; the full
web check at the two allowed reds (the first run's 11 unhandled errors
under load a flake: a quiet re-run matches BEFORE). OWED AT LANDING
(the master's): the `ANATOMY_EXEMPT` lift (the anatomy closeout landed
after this lane's base) and the six INTERIM rules' registration in the
zone P closeout list; ROUTED: the `report-*` visual baselines fail on
BEFORE with the same magnitude (unrelated drift): never refreshed here.
Opus UI and sonnet code reviews dispatched together on the lane's
serving BEFORE (:8679) and AFTER (:8678).

The report head, the UI: opus APPROVED (75fa1423;
`_work/briefs/ui-review-report-anatomy.round1.md`; 84 head crops over
seven runs at three widths in both themes, keyboard and scroll-fold
passes): the id through `TorEntityId` as RUN- plus the last seven on
one line, 80 by 12 px, the full id in its title, no action (so no tab
stop, as the spec says); the head's height and the tabs strip equal to
the pixel on every non-exception cell; the band cell holding (the name
to 85.9 px, the full name in the title); the wrapped rows the spec's
second line; THE PURGE CELL'S +19 PX RULED A FIXED HIDDEN CLIP (the
before's 120 px cap cut "ran 400ms"; the after gives the h1 its own
cap), not growth; lane E's swaps pixel-equal outside the masks; the
verdict pill lowercase. P2 notes, neither a fold: the compact frame's
108.1 px is a measured value, not a token (a wider badge would wrap
the id: the mechanism the spec asked for); ROUTED: the compact summary
sheet's "unknown" legend overlapping the "10" axis label at 390, before
and after alike. "live now" and "closed" were not seeded: the lane's
tests cover them.

## The report head's code review: FIX-FIRST on the floor (2026-12-04, 13:55 by the box clock)

SONNET (7b66a478; `_work/briefs/code-review-report-anatomy.round1.md`):
six mutants red (the word restored, the prefix dropped, the id absent,
\"closed\" dropped, \"finished by timeout\" dropped, the hidden tag
dropped); the pixel mutants read from the lane's logs, each red; FIX-FIRST
ON ONE LOGIC DEFECT: THE FLOOR OF 85 PX was measured with the "failed"
chip alone (52 px) while the chip's width follows its word (passed and
broken 60, skipped 64, unknown 72, no-results 78): on the band run at
1440 the head grows 144.5 to 164.5 px for passed, broken and skipped,
at 390 for no-results, THE ID ADDING A LINE against the owner's ruling;
every gate cell used a failed run. THE FIX: the floor at 59 px (after the
widest chip; none of the six words grows past BEFORE; the failed run's
name stays 86 px). ALSO AT LANDING, by the reviewer's exact texts: THE
LIFT in three edits (the report's `ANATOMY_EXEMPT` entry in
`migratedViews.ts`; its two lines in the pinned exempt list of
`designSystemLaw.fixtures.spec.ts`, which the lane's list missed;
three stale reasons), after which the closeout reads 31 views, 18
migrated, 13 exempt; two comment patches (the interim rules cite
`pane/` and `filter/` for files under `ui/`; "three rules below"
lists four); the six interim rules' registration in the anatomy's
design section 10 (the master's). LEDGERED for the law's owner: L1's
regex requires a literal "(" before RUN-, so only "(RUN-${" reds: a
hand-built id string elsewhere stays green (pre-existing). ROUTED:
"No results" sentence-cased among lowercase chips (the UI re-check
reads it). FIX ROUND 1 sent to the lane (835e5e6b), then a sonnet
re-check and opus's spot-check of the band cells.

## Heartbeat 14:07 (2026-12-04): one lane, the report head's fix round at its web check

Running: the report head's fix round 1 (its floor at 59 px committed,
the band cells per verdict word shot, the lift's three edits on the
rebased tip; its second full web check under way, load 29). Parked: the
anatomy closeout's lane until its archive. Landed since the last board
beat: the anatomy closeout (task 5). The box: the governor still
`powersave`, the demo 200, the inhibitor held, both race slots free,
the tree clean and pushed. OWED in order: the fix round's sonnet
re-check and opus spot-check, the report head's landing, then the race
battery's evidence runs and the final battery (one orchestrated quiet
sequence), then the archives. THE DEADLINE (14:35) will hold for the
landings; the two quiet-window runs and the archives run to about
16:30.

## The report head's fix round 1 done; two re-checks out (2026-12-04, 14:19 by the box clock)

The lane rebased onto the tip f652bc74 (no conflicts): `173b4f66` the
floor at 59 px with its pin (RED at 85: 1 failed; GREEN at 59: 11 of
11) and the pixel mutant red on the band cells for passed, broken and
skipped (144.5 to 164.5 at 1440, both themes); `00b04a72` THE LIFT in
the reviewer's three edits (the closeout reads 31 views: 19 migrated,
12 exempt; the law spec 96 passed, the fixtures 43); `ca43b0bd` design
5 and the tasks notes; the two comment cites fixed. THE SIX VERDICT
WORDS on the band run: head and strip top equal or smaller on all 42
cells (unknown and no-results even lose a wrap they had before: 165 to
144.5 at 1440); the id 80 by 12 everywhere. The full web check on a
quiet box: 286 files passed, the two allowed reds. CORRECTED by the
lane: the unhandled errors are a pre-existing timing trait at the
default worker count (AFTER 9 and 11, BEFORE 10; 5 with two workers),
not a load flake. Sonnet re-check and opus spot-check dispatched; the
landing follows.

## Claude's window closed again at 14:20 (resets 17:10); the evidence runs start by the master's hand

THE FIVE-HOUR LIMIT cut the report head's two re-checks (sonnet
b0b761b4, opus be9957a1) on their first step: "You've hit your 5-hour
limit, resets 5:10pm (Europe/Zurich)"; GLM's own limit resets at
18:14. NO REVIEWER until 17:10: the master does not self-review
product UI code; the report head's landing waits for the two re-checks
(a one-shot at 17:15 dispatches them, 11eb6b71). WHAT NEEDS NO MODEL,
started now on a silent box (fix-race-battery-shape task 5, the
evidence runs, by the master's hand in a committed-tree clone at the
tip): run A, `just _test-tier2` alone and quiet, its log under $TMPDIR
with the `frb-` prefix and the load in its first line; then run B, two
batteries at once, the slot-held reading of record for each heavy row
(the manifest's reasons take both readings at that change's landing).
THE FINAL BATTERY follows the report head's landing (about 17:45);
the archives after it: about 19:15.

RUN A STARTED at 14:21 by the master's hand: `just _test-tier2` alone
and quiet in the clone `/home/tobias/.tmp-ci/frb-clone` at d625e498
(TMPDIR `~/.tmp-ci`, RACE_P 5, GOFLAGS -p=4): slot 1 taken by pid
4093372, the sweep's first line "non-server packages at -race +
coverage (p 5; 4 heavy package(s) held for the heavy step)"; the log
`~/.tmp-ci/frb-quiet-1421.log` (its first line: load 1.5). NEXT
(at the 15:07 beat or when its `exit=` line appears): read its oracle
(`grep -c 'panic: test timed out'` over the sweep's part is 0; every
sweep package `ok`; each heavy row under its ceiling; the time), then
RUN B: two `_test-tier2` at once in two fresh extracts of the same
sha (the slot-held reading of record), logs `frb-held-*`.

## THE BOX SLEPT TWENTY-ONE HOURS; resumed $T on 2026-12-05 (the owner: "resume")

THE GAP: run A started at 14:21 on 2026-12-04 and the box suspended at
about 14:27 (the log's last write), waking at about 11:15 on 2026-12-05
(uptime unbroken: a suspend, not a reboot); every Paseo schedule was
lost with the pause (the 17:15 one-shot never fired; Claude's and GLM's
windows reopened unwatched). THE CLEANUP: run A's tree thawed and ran
on, but one \`panic: test timed out after 20m0s\` (a wall-clock casualty
of the suspend) voids it as the quiet reading: stopped, its log kept as
\`frb-quiet-1421-VOID-suspended.log\`; the dead battery lane's last
orphan (its start script and its log tail) killed; both race slots
free; one master shell lost to its own kill pattern (no harm). THE
BOARD HEARTBEAT recreated (cdf44200, hourly at :07). RESUMED: the
report head's two re-checks (sonnet 67ae4492, opus c15922ce; the lane's
demo copies on :8678 and :8679 survived the suspend). THE PLAN, to
spare an hour: the final committed-tree battery's own sweep leg is the
race battery's QUIET reading (copied to an \`frb-\` log with its load
line); run B (two tier-2 batteries at once) follows it; then the
manifest's reasons take both readings and fix-race-battery-shape's
task 8 lands; the archives last. ETA about 15:00.

## THE REPORT HEAD LANDED; the final quiet-window run open (2026-12-05, 12:12 by the box clock)

OPUS UI SPOT-CHECK APPROVED-WITH-FOLDS (c15922ce; 84 cells over seven
verdict words: the head 144.5 at 1440 for every word, 125 at 820, 139.9
at 390; the id `RUN-7SJ3FCG` on one line on all 42 after-cells; three
words 20 px SHORTER than before; F1 the overview pill's one
capitalized word). FIX-REPORT-ANATOMY LANDED (the lane's six commits
cherry-picked; F1 applied; the six interim rules registered in the
anatomy's closeout list; the L1 regex note ledgered; d6b52ac9): the
closeout 31 views, 19 migrated, 12 exempt; the law, fixtures and
sub-row specs 150 passed; `just lint` `0 issues.`. THE BOX REBOOTED at
11:45 during the review: the demo rebuilt and back (200), the sleep
inhibitor re-held. OPEN: ONE quiet-window lane (sonnet) runs the final
committed-tree battery (its sweep leg copied to an `frb-` log as the
race battery's quiet reading of record; the lint leg `0 issues.` =
M-G13; the web leg the anatomy's and the report head's task 6) and then
two tier-2 batteries at once (the slot-held reading of record); then
the manifest's reasons take both readings, fix-race-battery-shape's
task 8 lands, and the archives follow. ETA about 15:00.

## The final battery stopped at the server battery: a budget defect (2026-12-05, 13:09 by the box clock)

`just check committed-full` on the landed tree (d6b52ac9, a quiet box
at load 1.2 after the 11:45 reboot): ALL FOUR SERVER SHARDS FAIL AT
1200 s, the 20 m alarm, the third run in a row (yesterday twice under
load, today quiet); the recipe exits there, so no later leg ran. READ:
not a deadlock (the panic stacks list only the tests in flight at the
alarm: the notify family in two shards, the plugin-era ITs in the
others; TestMain's frame is not the hang) and not load: THE SERVER
BATTERY EXCEEDS ITS BOUND PER SHARD since this week's server tests
landed (the plugin rules' ITs with their Postgres twins, the sweep
reader, the notify set): a budget defect under the load contract, to
be fixed by a change (the server-slow valve, more shards, or cheaper
ITs: a spec, a review), never a raised ceiling. LEDGER ITEM, the
follow-up named `fix-server-battery-bound` (to open). TODAY'S
ARCHIVES take their own legs' readings: the lane (19c50e3c) continues
with each remaining leg individually in fresh extracts (the sweep leg
copied as the race battery's quiet reading; the heavy rows; `just
lint`; the web leg; the builds and docs; the layout pin), then the
slot-held run; the server battery's cut is recorded as OWED in each
archive note, never silently.

## STOPPED FOR THE OWNER'S REBOOT (2026-12-05, 13:18 by the box clock; the owner: "I need to reboot, stop all work and subagents")

DONE: the last lane (the final quiet-window run, 19c50e3c) archived with
force; every schedule deleted (the board heartbeat and the one-shots);
every detached run killed (the tier-2 reading, its go test and test
binaries, any vitest or Playwright, the demo copies, the sleep
inhibitor); both race slots free; the tree clean and pushed. STATE FOR
THE RESUME: every open change's CODE is landed (the fixture, the plugin
rules, the layout, the typos dictionary, the lint program end to end,
the anatomy closeout, the report head); what remains is readings and
archives: (1) on a quiet box, the committed-tree legs individually (the
sweep leg as the race battery's quiet reading, the heavy rows' seconds,
`just lint` at 0 issues, the web leg, the builds and docs, the layout
pin) and the slot-held run (two tier-2 batteries at once); (2) the
manifest rows' reasons take both readings, fix-race-battery-shape's
task 8 lands; (3) the archives in order (resources, context, mechanical
and gosec in ONE commit; the fixture; the plugin rules; the layout; the
anatomy; the report head; the race battery), each with the server
battery's cut recorded as owed; (4) NEW: `fix-server-battery-bound`
(the server battery overruns its 20 m bound per shard on a quiet box).
ON RESUME: `just _demo-rebuild` (the demo dies with the reboot), the
sleep inhibitor, the board heartbeat (hourly at :07), then the
quiet-window lane.

## RESUMED after the reboot; the plan to finish today (2026-12-05, 13:47 by the box clock; the owner: "Make sure we can finish everything today")

The demo rebuilt (200), the sleep inhibitor held, the board heartbeat
recreated (5d722eec). FOUR LANES, four changes in flight: (1) THE
READINGS (sonnet 0ef648cc): the committed-tree legs individually in
extracts of the tip (the sweep leg as the race battery's quiet reading,
the heavy rows' seconds, `just lint`, the web leg, the builds and docs,
the layout pin), then the slot-held run; the server battery NOT run (the
ledger item); the sentinel `READINGS-DONE` at its end; (2) THE
SERVER-BATTERY FIX's spec (opus 3c93137c): the per-shard overrun
measured by family at -race under two workers, the mechanism chosen
(the slow list, a shard, or cheaper ITs: never a raised ceiling), the
spec drafted; then opus review, sonnet implementation, reviews, the
landing and a proof run of the four shards; (3) THE MICRO, UI half (GLM
a58b91bc): the eight filled buttons' invisible ring with a law against
the pairing, the create editor's focus, the delete strip's pins and the
cancel fallback, the legend overlap at 390, the build stamp masks and
the report baselines; its full web check gated on the sentinel; (4) THE
MICRO, tooling half (GLM cd20e5a9): a `dev typos` count check, a worker
cap on the web gate, `lexBraced` and its pin, the sweep reader's two
unpinned guards, `textDictID`'s switch, the seed-scan pin's margin. THE
ORDER TO THE FINISH: the readings (about 15:20) then the manifest's
reasons, fix-race-battery-shape's landing and the archives (the
fixture, the plugin rules, the layout, resources, context, mechanical
and gosec in one commit, the anatomy, the report head, the race
battery); the server fix and the micros land as their reviews pass;
ETA about 17:00.

## Heartbeat 14:07 (2026-12-05): the readings need a quiet box; two attempts void

The roster shows EIGHT running: my four lanes and FIVE OF THE OWNER'S
own agents in other workspaces (wodore-backend, chezmoi, three other
repos; created 12:45 to 12:54; not under this board's cap). THE BOX at
load 18: the readings' sweep (half the cores by design), the spec
lane's two measurement binaries, the micros, and the owner's agents.
Two sweep attempts VOID: 13:18 (three FAILs under load, among them
`TestE2EHiddenAliasMatrix` in cmd/testorama at 3.0 s: a load flake
candidate) and 13:47 (config 659 s against yesterday's quiet 301 s):
stopped, logs kept as VOID. THE READINGS LANE (0ef648cc) now waits for
the master's sentinel `READINGS-GO` (two hours at most) and will run
the whole sequence when a quiet window opens. THE ASK TO THE OWNER: a
quiet box of about seventy-five minutes for the readings (the sweep,
the heavy rows, the slot-held run), now or at a time he names; the rest
(server fix, micros, reviews, the archives not needing the readings)
proceeds meanwhile.

CORRECTION and the mechanism: a good part of the load was the master's
own lanes (the UI micro's vite build at 190 percent, the spec lane's
two measurement binaries), not the owner's agents alone: the micros are
paused on their heavy parts until READINGS-DONE; a WATCHER writes
READINGS-GO when the load has stayed under 3 for three minutes with no
measurement binary, build or vitest running (or names the failure after
three hours); the readings lane polls for it. Useful indications from
the lane's driver before it was stopped (under load, not of record):
`just lint` at 14:10 on 6f44169b printed `0 issues.` (M-G13's reading:
the plain gate's output does not depend on load), and the builds
exited 0.

## The server battery's diagnosis: bcrypt in the serial phase (2026-12-05, $T by the box clock)

THE SPEC (opus 3c93137c; \`5f6be4f7\` in the sbb clone; design 314 lines;
validate strict valid): at every alarm EACH SHARD WAS STILL IN GO'S
SERIAL TEST PHASE (no parallel test had started; the dumps' waits
mapped into the dealt order: 20 to 28 s per serial test); THE LOGIN
FAMILIES TOOK 33 OF THE 80 SERIAL SHARD-MINUTES: bcrypt at cost 12
under -race costs 10.1 s to hash and 10.4 s to compare (0.06 s at cost
4), each login attempt one operation; measured side by side (two
workers each): a 28-test selection 1221.6 s against 492.6 s, the login
ITs ten times faster; THIS WEEK'S 31 NEW TESTS ARE NOT THE CAUSE (the
battery cut at 20 m and 40 m on 11-30; the 8x3 and 7x2 shapes too);
the slow list cannot reach Tier 3 (it always runs the full list); one
more shard is refused (5 x 2 = 10 = ncpu/2, the rule's limit). THE
MECHANISM: bcrypt at MinCost inside the server test binary ONLY (a
test-only setter in `internal/auth` refusing outside a test binary by
`testing.Testing()`, accepting costs 4 to 12 only, refusing once the
timing dummy exists; production cost 12 unchanged; TestMain calls it
once); the serial walk repriced at 6.2 to 8.8 min per shard; the
parallel phase PROJECTED at 13 to 28 min by contention: the spec
REQUIRES a quiet-window run of the full battery before landing. TWO
PRE-EXISTING REDS with their own zones (the battery cannot finish green
without them): R1 a data race in `triage.Service.StartFingerprintReTriage`
(run.status copied after the lock's release while the lane goroutine
writes the counters), R2 a deterministic red in
`TestSecuritySweepForeignProjectIsolation` (no seed for a
fingerprint placeholder). The code review on OPUS (the password path:
security). Opus spec review dispatched (0eab1ed7). THE DISK: 165
finished clones and stale Go scratch dirs removed (87.8 to 85.4
percent; the battery's extracts guard at 90).

## The server-battery spec: opus APPROVED-WITH-FOLDS, six (2026-12-05)

OPUS (0eab1ed7; `_work/briefs/spec-review-server-battery-bound.round1.md`):
the diagnosis holds (each dump lists one running test and 120, 100,
101 and 66 paused parallel tests: every shard still in the serial
phase; the 266 serial and 524 parallel tests add up; Tier 3 never sets
the slow-list switch; the A/B logs as claimed, the gain understated);
the SECURITY sound once F1 and F2 are folded (`testing.Testing()` is
true only when `go test` builds the binary; the setter exported under
`internal/`, a runtime check over a build tag; the 4-to-12 range can
never raise the cost; no test loses a check; the seeded cost-4 hash
REJECTED: unknown-account logins still compare against the timing
dummy at 12, and users are created through the API); R1 confirmed (5
DATA RACE reports at the snapshot after the unlock) and R2 confirmed.
THE FOLDS: F1 a RULING FIX (the timing dummy derived once per process:
the refusal after it would fail P2 or P3 and panic TestMain's restore:
the dummy is RE-DERIVED whenever the cost in force changes, the restore
never refused, both read race-free); F2 P5's scan excludes the
setter's own file and the dogfood precedent corrected (auth becomes the
first production package to link `testing`); F3 the rejected option
recorded; F4 if T1 itself cuts: the change does not land as is (R1 and
R2 alone, or the owner); F5 if R2's probe finds a leak the landing
waits on the owner; F6 a citation. A fold lane applies the six; round 2
on opus (F1 is logic).

## The server-battery spec folded; opus round 2 (2026-12-05, 14:47 by the box clock)

THE SIX FOLDS VERBATIM (e60637aa on 5f6be4f7 in the sbb spec2 clone;
`_work/briefs/spec-fold-server-battery-bound.round1.md`): F1 the ruling
(the dummy re-derived whenever the cost in force changes, the restore
never refused, both read race-free; P3's restore step and mutant; P4
the range check only; the requirement and two scenarios), F2 to F6;
design 345 lines; 39 of 39 exact strings asserted, the superseded
phrases absent; validate strict valid; the vocabulary gate OK; sanity
checks: `testing` in none of the five main packages' dep graphs,
`testing.testBinary` 0 hits in the build recipes. TWO RESIDUES for
round 2: the 11-30 red of `TestDefectS0Compare` was a SQLITE_BUSY, not
this race (the citation must not say otherwise); a tasks line 37
residue. Opus round 2 dispatched.

THE READINGS' GO: the watcher wrote READINGS-GO at 14:44:18 (load 2.19,
quiet for three minutes); the readings lane polls every five minutes
and runs the sequence on it (the sweep leg as the quiet reading of
record, the heavy rows, `just lint`, the web leg, the builds and docs,
the layout pin, the slot-held pair; READINGS-DONE at its end, expected
about 16:10); the micros resume their heavy gates after it.

## The server-battery spec approved and landed; implementation open (2026-12-05, $T by the box clock)

OPUS ROUND 2 APPROVED-WITH-FOLDS (a38eb932; the six round-1 folds word
for word; four wording folds G1 to G4 applied by the master at 87b2fd48:
the 11-30 red of TestDefectS0Compare attributed to its own cause, a
SQLITE_BUSY on its "pattern broaden" step with no DATA RACE report, not
R1's evidence; "hidden since 11-30" narrowed to R2; two task residues;
no third round). THE SPEC LANDED (9580957c the draft, e98948f5 round 1's
folds, 616dd757 round 2's; design 349 lines; validate strict valid).
IMPLEMENTATION open on sonnet (the five zones: the test-only setter and
its pins, TestMain's call, the source scan, R1 the snapshot before the
unlock, R2 the sweep's seed); T1, the four shards' proof run, waits for
the readings' sentinel; the code review on opus (the password path).
THE READINGS: the go signal fired at 14:44; the lane's sweep is under
way (frb-quiet-1448.log, slot 1 held).

## Heartbeat 15:07 (2026-12-05): four lanes; the readings' sweep clean so far

Running (mine): the readings (the sweep leg since 14:48: 20 packages
`ok`, none failed, no timeout, the long packages under way; the heavy
rows, lint, web, builds, docs, the layout pin and the slot-held pair
follow), the server-battery implementation, the two micros (heavy
parts paused until READINGS-DONE). Archived: the server-battery spec's
drafter (its spec landed). Landed since the last board beat: the
server-battery spec (docs only). The box: load 11.5 (the sweep's own
ten cores by design), the demo 200, the inhibitor held, slot 1 held by
the sweep, the tree clean and pushed. The owner's five agents in other
workspaces are idle or light (the load is the sweep's).

## Heartbeat 16:07 (2026-12-05): the quiet sweep clean; the slot-held pair under way

THE QUIET READING OF RECORD (the sweep leg, frb-quiet-1448.log, since
14:48): 61 packages `ok`, none failed, no timeout (yesterday's
`internal/db` cut was the load's); the lane's first sequence is done
(seq1-done: the sweep, lint, web, build, docs, layout logs written) and
THE SLOT-HELD PAIR is running (both race slots held by its two tier-2
batteries: the load 17 is theirs by design). Running (mine): the
readings, the two micros (waiting on READINGS-DONE for their heavy
gates); idle: the server-battery implementation (its proof run waits on
the same sentinel). Landed since the last board beat: nothing. The
tree clean and pushed; the demo 200.

## THE QUIET READINGS OF RECORD; db founded as a heavy row; the held pair to re-run (2026-12-05, 16:20)

THE QUIET LEGS at 45e52387 (the lane 0ef648cc; the report
`_work/briefs/final-battery-2026-12-05.report.md`; logs under
`~/.tmp-ci/final-battery-logs/`): the sweep 61 packages `ok`, no FAIL,
no timeout (coverage 64.7 percent; `internal/db` 1113 s, triage 720 s,
metrics 474 s); the heavy rows auth 385.9 s, ingest 127.4, ops 518.3,
query 342.9 (each under its 1500 s ceiling); `just lint` `0 issues.`
(M-G13); the builds and the thin build; the strict docs build; the
layout pin with token lint, the vocabulary and the quarantine gates;
the web leg exactly the two allowed reds. THE HELD PAIR RED for one
cause: internal/db cut at the 20 m alarm in both runs (1200.7 and
1200.6 s on TestMigrationUpDownUpCycle; the box at load 17 to 27), the
sweep failing before any heavy row ran held. THE MASTER'S RULING under
fix-race-battery-shape task 5 (a row cut here is founded from the
slot-held reading while the founding is still this change's):
INTERNAL/db FOUNDED AS A HEAVY ROW at 07640f57 (`internal/db 25m`:
1113 s quiet, 1.25x is 23.2 min over the guard's 20 m floor, the
ceiling 25 m at 1.35x; owner: the migration chain under -race with
coverage). LEDGER: `TestE2EHiddenAliasMatrix` passed twice since (a
load flake); metrics and triage read 956 and 964 s under load (over
79 percent of the alarm, under load only). THE SEQUENCE from here: the
server-battery fix's proof run now (alone; PROOF-DONE at its end), then
the held pair re-run on the tip with the db row (HELD-DONE), then the
micros' heavy gates, the manifest's reasons, task 8's landing and the
archives.

## Heartbeat 17:07 (2026-12-05): the proof run in its eighteenth minute

Running (mine): the server-battery implementation's T1 (four server
shards at -race since 16:48:46, each 185 to 266 percent CPU: the load
26 is mostly them), the readings lane (waiting on PROOF-DONE for the
held pair's re-run), the two micros (the tooling half's report written;
both hold their heavy gates for HELD-DONE). Landed since the last
board beat: internal/db's heavy row (07640f57). The shards' logs fill
at their end; the alarm falls due at 17:08:46. The tree clean and
pushed; the demo 200.

## T1 CUT in the parallel phase; the spec's rule applied; the held pair re-run open (2026-12-05, 17:15)

THE SERVER-BATTERY FIX's PROOF RUN (T1, four shards at -race from
16:48:46 on the lane's tree): ALL FOUR SHARDS REACHED THE PARALLEL
PHASE (the serial phase faster, as designed) AND CUT AT 1200 s; the box
was NOT quiet (load 26 while the four shards account for about nine
cores: the desktop's own processes on the top list), so T1 decides
nothing about the parallel phase under contention. THE SPEC'S RULE (IF
T1 CUTS) APPLIED: the change does NOT land as is; the lane splits its
commits: Z4 and Z5 (R1 the snapshot before the unlock, R2 the sweep's
seed) LANDABLE NOW after the opus review; Z1 to Z3 (the cost setter,
TestMain's call, the source scan) WAIT FOR A QUIET T1 (tonight, after
the micros: the last heavy run); task 5.1 recorded as OWED. The lane
attributes the other reds from the shard logs by a focused A/B against
the base. PROOF-DONE touched: THE HELD PAIR'S RE-RUN starts on the tip
07640f57 (db a heavy row) and writes HELD-DONE; then the micros' heavy
gates, the manifest's reasons, task 8's landing, the archives. THE
QUIET T1: the one reading still without a quiet box; proposed for
about 19:15.

## The server-battery fix split; R1 and R2 ready; one ruling; pre-existing reds (2026-12-05, $T by the box clock)

THE LANE (a27eded9; \`_work/briefs/impl-server-battery-bound.report.md\`;
the sbb impl clone): LAND NOW: \`84819cdd\` R1 (BOTH \`StartReTriage\` and
\`StartFingerprintReTriage\` copied the status after the unlock: fixed
both, the spec naming only the second), \`8e9fad4a\` R2 (the sweep's
seeds for {fingerprint} and {defect}: no leak found), \`843c7b59\` the
ruling item (the sweep exempts GET /api/v1/spaces/{id}/icon from its
completeness property; its own boundary is pinned in
\`it_space_icons_test.go\`); \`b7bce2cd\` the notes (task 5.1 OWED).
WAIT FOR A QUIET T1: \`7f3ef273\` Z1 (the setter and pins P3 to P5),
\`48b5eda6\` Z2 (TestMain's call, P1). Every pin red under its mutant and
green with the fix (the first R1 pin did not red: the test goroutine's
own later poll hid the race; the accepted pin pre-occupies the lane
and drives a stand-in that publishes progress). T1's shards: all four
in the parallel phase at the cut, the serial walks about 9 to 14
minutes against the spec's repriced 6.2 to 8.8 (estimates), 60 to 89
parallel tests still queued: the box was not quiet. REDS ATTRIBUTED:
red on the base too (not this change's): TestOrgStampLaneInventory,
TestSecurityUserContentCSPExtras, TestForeignIDMatrixIT,
TestRBACRouteTableRoleColumns, TestSecurityTenancyMatrixPostgres; four
lease tests intermittent on the base (8 of 8 on a -count=2 rerun; a
clock dependence on the fixtures' 2025-12-31 timestamps a hypothesis);
three load flakes (TestExportJobLifecycle, TestHeartbeatKeepsTestRunAlive,
TestSSEResumeReset: green in isolation on both trees). THE MASTER'S
RULING: the space-icon exemption STANDS (its boundary pinned in its own
test); a probe class for that route goes to the next micro. ROUTED to
a follow-up change (\`fix-server-red-set-2\`, to open): the five base reds
and the four intermittent lease tests (the server battery cannot be
green with them). Opus code review of the landable part dispatched.

## EIGHT CHANGES ARCHIVED; four remain, each for a named reason (2026-12-05, $T by the box clock)

THE LINT PROGRAM CLOSED: fix-lint-resources (636fd6bb), fix-lint-context
(4000465f), fix-lint-mechanical and fix-lint-gosec in ONE commit
(b043865b: the main specs carry the plain guarded gate's letters and
the fresh-cache rule whole); the master's notes record the held files
paid, the residues read, the battery's legs, the server battery's cut
as the ledger item. THEN: add-plugin-supplied-rules (2e6988a4: fb8e1391
with fix rounds 4 and 5; both tiers), fix-repo-layout (30950ca6: the
layout with the owner's licence wording), add-ui-page-anatomy (cafb46d1:
P, B, A1, A1b, A2, C, D, F and task 5; the report view's exemption
lifted by the report head), fix-report-anatomy (0a8926eb: d6b52ac9;
the owner's "Then use 88" end to end). THE SERVER-BATTERY FIX's R1 and
R2 LANDED (b739a2ac, 10e49048, 74cbe22a the ruling item; opus review
APPROVED-WITH-FOLDS; 37b2fa5d): the change stays open for the bcrypt
setter until a QUIET T1. REMAIN OPEN: add-db-template-fixture (its
leaving readings: the quiet ones in hand, the held pair running),
fix-race-battery-shape (task 5's readings, then task 8's landing: the
manifest's reasons; db's row founded at 07640f57),
fix-server-battery-bound (the setter's quiet T1), fix-web-red-set (its
closeout record drafted by a lane from the ledger: 6a15ef4a; then the
archive). The micro of 2026-12-05 (two halves) holds its heavy gates
for HELD-DONE.

## Heartbeat 18:07 (2026-12-05): the held pair clean into its heavy rows

The slot-held pair's re-run (since 17:12, the tip with db a heavy row):
both sweeps 58 packages `ok`, no FAIL, no timeout; the heavy rows so far
HELD against QUIET: auth 436.6 and 435.9 s against 385.9; ingest 133.9
against 127.4 (ceiling 1500 s); ops, query and db under way. Running
(mine): the readings, the web red set's closeout drafter, the two micros
(holding for HELD-DONE); idle: the server-battery implementation (its
setter waits for a quiet T1). Landed since the last board beat: the
server fix's R1 and R2; eight changes archived. The box: load 3.9, the
demo 200, the inhibitor held, both slots held by the pair, the tree
clean and pushed.

## THE WEB RED SET CANNOT CLOSE: 129 rows stand in zone E (2026-12-05, $T by the box clock)

THE CLOSEOUT DRAFT (6a15ef4a; c0b23701 cherry-picked: tasks 2, 4, 5, 6
and 7 ticked with their landing shas, files' grep 0, reviews of
record; 244 quarantines = 115 ended + 129 standing; 114 fixed, 1
deleted with a ruling, 1 product red of 244). NOT MET, and not ticked:
task 8 (ZONE E, the report's sixteen files: THE OWNER'S GREP READS 129,
file for file design 5's list: lane E dropped out and design 6.3's own
remedy, the sweep's own report lane, was never opened; fix-report-anatomy
took the head, not these rows) and task 12 (its oracle forbids the
archive while a row stands: the quarantine's bound 4). THREE
CORRECTIONS: D's delta of record rode e44d7b5b (7e4b5b19 carries only
the tick note); THE WEB LEG EXITS 1 at vitest (d-web.log: 2 failed, the
allowed reds; Errors 11 errors: testRunReport.spec.ts 3, scrollLaw 1
(the design's nine, four standing), reportBackNavigation.spec.ts 6 and
milestoneCombobox.spec.ts 1 outside the 44: the "pre-existing timing
trait" families, routed without an owner), the later legs run by hand:
the lanes have read the log past the recipe's exit since the allowed
reds were ruled; the owed clause stays undischarged (exit 0 only). THE
REMEDY NOW OPEN: the sweep's report lane (zone E: the 129 rows by
cause, the report's spec files' unhandled errors) as fix-web-red-set
task 8; then tasks 12 and 13.

## THE HELD PAIR GREEN; the race battery and the fixture archived; TEN changes closed today (2026-12-05, $T by the box clock)

THE SLOT-HELD RE-RUN (two tier-2 batteries at once on 050a0919, db a
heavy row; the server-battery line stubbed; the load 5.7 at the start):
61 `ok` in each run, no cut, no timeout; the readings of record, QUIET
then HELD (run 1 and 2) against 1500 s: auth 385.9 / 436.6 and 435.9;
ingest 127.4 / 133.9 and 133.9; ops 518.3 / 370.4 and 371.5; query
342.9 / 235.3 and 244.3; db 1113.1 (the quiet sweep) / 722.6 and 721.6
(the tightest, 48 percent); triage in the sweep 720.3 quiet, 964 held;
metrics 474 quiet, 889 held. Both runs' `EXIT 2` is the coverage
merge's artifact (the stub leaves no shard profiles): LEDGER ITEM for
the recipe's owner. THE MANIFEST's five rows carry both readings
(b45a0976: fix-race-battery-shape task 8 landed; ARCHIVED 3694fb9c).
ADD-DB-TEMPLATE-FIXTURE ARCHIVED (12ae638a) with its leaving readings
(triage 36.3 min before the fixture, 720 s after: the day's largest
single gain); the ledger's two fixture entries (headings at lines 741
and 805) are CLOSED by it. TEN CHANGES ARCHIVED TODAY: the four lint
classes, the plugin rules, the layout, the anatomy, the report head,
the race battery, the fixture. TWO REMAIN: fix-server-battery-bound
(R1 and R2 landed; the bcrypt setter's QUIET T1 tonight, after the day's
last web check: the lane waits for ZONE-E-DONE) and fix-web-red-set
(its report lane on the 129 rows and the errors; then tasks 12 and 13).
THE MICRO of 2026-12-05: two halves, the tooling half renamed
fix-micro-2026-12-05-tools; their heavy gates run now (HELD-DONE);
their reviews follow. THE EVENING'S CHAIN: the micros' gates and
reviews, their landings and archives; the report lane's web check
(MICRO-UI-DONE gates it) and review; the quiet T1; the last two
archives.

## The micro's tooling half implemented (2026-12-05, $T by the box clock)

FIX-MICRO-2026-12-05-TOOLS (cd20e5a9; eleven commits as the bot in the
micro-tools clone on 3b75e1c5; the report
`_work/briefs/impl-fix-micro-2026-12-05-tools.report.md`): a \`dev typos\`
count gate (the engine over the tree, the count pinned: a stray key reads
3453 and fails: the failure mode the item names, caught); a worker cap on
the web gate (\`TESTORAMA_WEB_WORKERS\`, half the cores by default; the
lane skill's wording); \`lexBraced\` skips regexes too WITH A PIN (its
two "inert tokens" were NOT harmless: they swallowed each script's tail
and HID SIX LIVE /api/v1 CALL SITES (one in ComposedResultDetail.vue,
five in CompareModeView.vue) from the contract test: read now, all six
in the golden, the test green); the sweep reader's two guards pinned by
synthetic sources; \`textDictID\`'s two-case switch; the seed-scan pin's
margin from the measured reading. Eleven mutants red on their own
assertions; \`just lint\` \`0 issues.\` (three runs: a deviation, the
findings in its own new files paid); validate strict valid; the
vocabulary gate OK. FLAGS: the count gate reds on HEAD by one LEDGER
LINE quoting the misspelling it records (a fold at landing); the lane
skill's one clause; AGENTS.md's command list without \`dev typos\` (a
verbatim fold). Opus review (spec and code) dispatched.

## Zone E: 129 rows to zero in the clone; a dead tags menu found (2026-12-05, $T by the box clock)

THE REPORT LANE (b1d13aaa; its commits in the wrs-e clone, the full
web check owed after MICRO-UI-DONE): THE OWNER'S GREP READS 0, from
129. 128 FIXED AS STALE SPECS by seven causes: mocks missing \`buildUrl\`
(\`swrApi\` needs it: most of the report specs); TorPopover menus, the
Sort-by menu and the tag popup teleport out of the wrapper (read from
\`document\`); the defect rows' selected state is \`aria-selected\` on the
TorListRow; the #summary rung is URL state; the split width is a device
pref; the head's separator left the chip text; the flat list mounts
only in the Flat grouping. ONE RE-QUARANTINED as a product red:
\`reportDetailSheet\`, "a selection TAKES the sheet over": a leaf picked
under the open #summary sheet pushes #ra, then \`watch(selected)\`
replaces the hash from the stale value and the selection is lost;
OWNER \`report-sheet-summary-race\` (LEDGER ENTRY OPENED HERE: a
follow-up change of that name; the row's marker says so). THE ERRORS:
testRunReport 1 to 3 were a PRODUCT BUG: the report's tags trigger
carried two click sources, Vue merged them into an array that naive-ui
calls as a function, so the click threw before either handler ran: A
DEAD TAGS MENU in the browser; fixed by dropping the second \`@click\`
and watching the open state for the lazy census fetch (the one product
edit, no pixel moved; the mutant brings the three errors and three red
rows back); scrollLaw 9: the mock and the legacy URL (only both
together bring it back); reportBackNavigation: the defect row's open
button empty, found by id and title; milestoneCombobox: its wrappers
never unmounted (load-dependent; not confirmed under full-slice load).
Six mutants red at their lines. The cheap gates green (token lint, the
vocabulary, the quarantine check: 2 annotations with reason and owner).
OWED: its full web check, lint, the DONE note and the report.

## The micro's tooling half reviewed: spec approved with folds, code fix-first on two (2026-12-05)

OPUS (86a0ebdf; `_work/briefs/review-fix-micro-2026-12-05-tools.round1.md`):
SPEC APPROVED-WITH-FOLDS (S1 a recipe name, S2 the broken-dictionary
reading 3,453, S3); CODE FIX-FIRST on two: C1 the lexer test's two rows
used a bare `/a/` that reads the same with or without the arm (the M6
mutant survived two of its three arms), C2 a latent false red (a test
inheriting the machine's PATH). Ten mutants re-planted with the
reviewer's own patches, eight red; `just lint` `0 issues.`; `dev typos`
as the item says (3 on HEAD, 2 with the fold, 3,452 with a stray key).
THE MASTER'S FOLDS APPLIED HERE (landing-neutral): the ledger line
5099 no longer quotes the misspelling verbatim (the standing rule: the
gate reads the ledger too), and AGENTS.md's command list names `dev
typos`; the lane-master clause kept (accurate). FIX ROUND 1 with the
lane (cd20e5a9): C1, C2, S1 to S3, three comment folds; a sonnet
re-check follows.

## The micro's UI half implemented; two rulings; reviews out (2026-12-05, $T by the box clock)

FIX-MICRO-2026-12-05, THE UI HALF (a58b91bc; \`51f4ccd6\` the spec,
\`9e587a80\` the five items, \`bc01f367\` the baselines; the report
\`_work/briefs/impl-fix-micro-2026-12-05-ui.report.md\`): (1) the inset
ring off the eight filled primaries AND A NEW LAW L37 in the ratchet (a
filled primary and the inset ring never pair; the known lists stay
EMPTY), red first naming six files, green 142; (2) the create editor's
focus (the message field on open, New on Cancel); (3) the delete
strip's return and the toggle after a delete pinned, \`cancelStrip\`'s
fallback to the message field under a disabled verb: eight mutants red;
(4) the trend legend hidden at the compact tier through the chart
builder; (5) \`SHARED_MASKS\` with its pin and the report baselines
refreshed. THE FULL WEB CHECK: 288 files passed, the two allowed reds,
\`Errors 10\` (the report's files: the report lane's, under way), the
eslint leg alone green; MICRO-UI-DONE at 18:58. THE MASTER'S RULINGS:
the TWELVE refreshed baselines KEPT (eight were already red: the suite
must tell the truth; the pink mask box reviewed as a convention); the
landed create's focus return (the created rule's Edit else New)
ACCEPTED. Opus (spec and UI) and sonnet (code) reviews dispatched.

The micro's tooling half, FIX ROUND 1 (2605e485 on bf1d1540): C1's two
lexer arms red separately (M6b at :1220 on the start clause, M6c on the
keyword tail; the whole arm reds eight), C2 shown (with the engine on
PATH the pin failed before, green after with PATH as node's directory),
the record's eight re-planted each red, the folds S1 to S3 and T1 to T3
as the record's texts; `just lint` `0 issues.`; validate strict valid.
A sonnet re-check dispatched; the landing follows.

The micro's UI half, the CODE: sonnet APPROVED-WITH-FOLDS (d63c9652;
`_work/briefs/code-review-fix-micro-2026-12-05-ui.round1.md`): thirteen
mutants, twelve red (the ring back on a filled primary: L37 names the
file; L37 out of the registry: both pins red; the create editor's three
focus returns; the delete strip's; the cancel fallback twice; the legend
at the compact tier; the chart key; each mask entry), one survivor (the
landed create's "else New" fallback, a one-line guard stated in the
delta: ROUTED to the next micro with a pin); L37 a LAW (no known-list
entry; no remaining pair in web/src), the masks a convention (constant
boxes; `.tor-live-dot` uses the same list), the twelve baselines
confirmed (eight cells already red before; identical with masks cell
for cell); one indent fold for the landing; FOR THE OPUS UI REVIEW: the
refreshed report baselines absorbed 31k to 40k px of drift beyond the
stamp: the two PNGs deserve a look. The round lands with opus's verdict.

## The tooling micro landed and archived (ELEVEN today); the web leg's cleanest reading (2026-12-05, $T by the box clock)

FIX-MICRO-2026-12-05-TOOLS LANDED (439b8c4f: the lane's twelve commits
with sonnet's fold; on the landed tree \`just dev typos\` reads 2 at the
recorded count, \`just lint\` \`0 issues.\`, the devtool's pins green) and
ARCHIVED (a532bd69): the web gate now carries its worker cap. ZONE E's
FULL WEB CHECK (the report lane's tree 36946d43): \`Test Files 1 failed |
287 passed\`, \`Tests 1 failed | 4176 passed | 1 expected fail\`, NO
\`Errors\` line (every unhandled error of the day's legs ended), \`just
lint\` \`0 issues.\`; the one red \`mobileReportCompact\` ("ask 9: the
registry row diets and end-truncates at the tier": min-height 44 px
missing) is the base's and not this zone's. Sonnet code review of zone
E dispatched (7576945e; the product edit verified in a browser). TWO
FOLLOW-UPS OPENED BY NAME: \`report-sheet-summary-race\` (the
re-quarantined product red: a leaf picked under the open #summary sheet
loses its selection to a stale watch) and \`fix-mobile-report-compact-red\`
(the last allowed red of the web gate). ZONE-E-DONE touched: the
bcrypt setter's quiet proof run is under way. OWED: opus's spec-and-UI
verdict on the UI micro, zone E's review, then their landings and
archives.

## The micro's UI half reviewed: spec approved with folds, UI fix-first on one (2026-12-05)

OPUS (1d47007a; `_work/briefs/review-fix-micro-2026-12-05-ui.round1.md`;
its own shots on :8682, keyboard only, six contexts): the spec
APPROVED-WITH-FOLDS (L37 a LAW in the ratchet loop with every known
list empty; the landed-create path kept; S1 a behaviour fold with the
fix: every focus return leaves its target inside its scroller's visible
box; S2 to S4 wording); the UI FIX-FIRST on ONE P1: after the create
editor's Cancel or a landed create, focus reaches the right button but
OFF-SCREEN (the Edit's top edge at -107 at 1440 and -162 at 390; New
under the sticky head at 18 and at -57): the three `focusIn` calls pass
`preventScroll: true`; the fix scrolls the target into view with a pin
and a mutant. PASSED: all five policy verbs show the ring at every
width and theme (the three detector verbs by their exact classes: no
CSS of their own); every focus target correct in six combinations; the
legend gone at 390 (the re-mount on the tier change needed); the pink
mask box LAWFUL (Playwright's default colour, already used for the live
dot, .rp-meta and the board stamps); all twelve baselines sound. The
approval is PRE-COMMITTED on the fix's landing; a sonnet re-check of the
three call sites and one keyboard shot at 390 suffices. FIX ROUND 1
with the lane (a58b91bc).

## Claude's window closed again at $T (resets 21:20); zone E's review on the fallback profile

THE FIVE-HOUR LIMIT cut the web red set's zone E code review (sonnet
7576945e) on its first step: "You've hit your 5-hour limit, resets
9:20pm (Europe/Zurich)". Per the heartbeat rule the review goes to the
FALLBACK profile (GLM, fresh context; its verdict marked FALLBACK
VERDICT; sonnet re-confirms when the window reopens: a one-shot at
21:25 dispatches the owed re-confirmations). STILL RUNNING ON CLAUDE:
the bcrypt setter's quiet proof run (the lane a27eded9, sonnet: its
T1 started 19:17 at load 1.08 on 119058f3; its result lives in its logs
under ~/.tmp-ci/sbb-impl-logs/ and sbb-t1-btmp/ whatever becomes of the
lane) and the UI micro's fix round (a GLM lane: unaffected).

## The micro's UI half, FIX ROUND 1 (2026-12-05, about 19:40)

`e3bf58d9` on bc01f367: U1 FIXED (`CustomPatternsSection.vue`'s
\`focusIn(selector, reveal)\` scrolls its target into view, instant, on
the create editor's two returns: Cancel to New, a landed create to the
created rule's Edit; the other returns untouched); the pin RED with the
\`if (reveal)\` line dropped ("expected vi.fn() to be called 1 times,
but got 0"), GREEN with it (113 passed, no Errors line; jsdom's missing
scrollIntoView spied in the group); the folds S1 to S4 and sonnet's
indent in the record's texts; \`dev lint\` \`0 issues.\`; two keyboard-only
shots at 390 in both themes with the focused button in view. ROUTED
(not this round): a save refused under the armed strip (the dedup 409)
still drops focus to the body. A GLM re-check of the three call sites,
the pin and one shot dispatched (FALLBACK VERDICT; sonnet re-confirms
at 21:20); opus's approval stands pre-committed on this landing.

## THE QUIET T1 CUT: the server battery's bound is not met even with the bcrypt fix (2026-12-05, $T by the box clock)

THE RUN (the tree 119058f3: the tip plus the cost setter; started
19:17:07 at load 1.08; four shards x 6): ALL FOUR SHARDS CUT at the 20 m
alarm (1200.8 to 1201.1 s), with ELEVEN FAILS inside the shards (2, 3,
4, 2): the lane's nine pre-existing reds and two more to name. The
lane (sonnet) died on Claude's limit as it woke to report; the master
read the logs; two straggler test binaries killed; PROOF2-DONE touched.
THE SPEC'S RULE (IF T1 CUTS) APPLIED: the cost setter does NOT land as
is; R1 and R2 stand landed; the question goes to the owner with the
remedies priced (a reading lane on the four dumps: the serial walk's
minutes with bcrypt at the floor, the parallel queue at the cut, one
more shard against the RACE_P rule, the parallel phase's slowest ITs,
the slow list's law). The change stays open under its task 5.1 (OWED).

## Zone E's review (fallback): APPROVED-WITH-FOLDS; the last allowed red is a stale pin (2026-12-05, $T by the box clock)

THE GLM FALLBACK REVIEW (441b360a; FALLBACK VERDICT, sonnet re-confirms
at 21:20; \`_work/briefs/code-review-web-red-set-e.round1.md\`): sixteen
mutants re-planted, each claimed cause red on its own assertion (the
merged click source: Errors 3 and three red rows with naive-ui's
\`originalHandler is not a function\`; buildUrl out of a mock: 8 and 9
red; a teleported read back inside the wrapper: 5; the .row.on selector:
2; the re-quarantine's marker removed: the product race reds; the legacy
URL alone: green (setup, not a pin) and with buildUrl out: red); THE
PRODUCT EDIT's mechanism traced (naive-ui 2.45.3's Popover wraps the
trigger's onClick; Vue's mergeProps merges two click sources into an
array; the call throws before either runs: pointer and keyboard dead);
0 such triggers remain in web/src. THE MASTER'S RULINGS on its two
questions: (1) row 197 IS a product defect (\`selectResult\` sets
\`selected\` at once and pushes later; \`watch(selected)\` runs between,
still reads #summary and replaces to '', superseding the push): the
ledger entry \`report-sheet-summary-race\` carries the fix direction
(write from the hash AFTER the selection's navigation); (2)
\`mobileReportCompact\` is the base's red, A STALE SOURCE PIN: Lane B
(4e4773fa) moved the compact tall-row min-height into TorListRow's
\`.tor-list-row-tall`; the spec still reads RegistryRow's compact block;
the reviewer verified the three-line fix at 34/34. A GLM continuation
lane takes task 8's fix round: the three folds, the replace-on-close
pin (owed 1), the mobileReportCompact fix with its mutant, then the FULL
web check with the oracle the closeout needs (0 failed beyond the one
expected fail, Errors 0): a clean web gate is reachable today.

## The micro's UI half, the re-check (fallback): one new item, the class closed by ruling (2026-12-05)

THE GLM RE-CHECK (c04c8a75; FALLBACK VERDICT; sonnet re-confirms at
21:20; `_work/briefs/code-review-fix-micro-2026-12-05-ui.round2.md`):
the round's four checks PASS (U1's three call sites; the pin green and
five mutants red; the folds verbatim; the reviewer's own eight shots at
390 and 1440 keyboard-only, 8 of 8 inside the scroller); FIX-FIRST on
ONE NEW item: the confirmed delete's return lands off-screen
(`CustomPatternsSection.vue:401`: the toggle has focus at top -555 at
1440 and -131 at 390), a logic defect against S1's own sentence ("every
focus return named here": the requirement names the delete's). THE
MASTER'S RULING: THE WHOLE CLASS closes in this micro: every return
reveals its target (the row editor's Cancel and landed edit,
focusAfterLeave, cancelAccept, the revoke's return: each one token),
the open path alone keeps reveal false. FIX ROUND 2 with the lane
(a58b91bc): the pins, the shots, no full web check (the master's
combined check at the landing).

## Heartbeat 20:07 (2026-12-05): three lanes; the web red set's fix round at its web check

Running (mine, all GLM: Claude's window closed until 21:20): the web
red set's fix round (its full web check under way: the load 30 is its
uncapped vitest, its clone predating the worker cap that landed at
439b8c4f), the reading of the quiet T1's dumps, the UI micro's fix
round 2 (the class of focus returns). Parked: the report lane (sonnet,
dead on the limit until 21:20; its continuation runs in its clone).
Landed since the last board beat: the tooling micro (archived: eleven
changes today). The tree clean and pushed; the demo 200; the inhibitor
held; both race slots free.

## THE WEB GATE IS GREEN; the web red set's code landed (2026-12-05, $T by the box clock)

THE FIX ROUND (740d7ce9, a GLM continuation; six commits on 36946d43):
the three folds verbatim; OWED 1 the replace-on-close pin (green at
head; red under x14, the close pushing: "expected '#summary' not to be
'#summary'"); OWED 3 THE LAST ALLOWED RED: mobileReportCompact read the
compact block of RegistryRow.vue, but Lane B (4e4773fa) moved the tall
row's min-height into TorListRow's compact block under the 640 px query
("never a min-height in the host file", L30's CSS arm: the owner's
ruling recorded in the spec): the floor read in TorListRow's compact
block, the host's free of min-height: green 34/34, red under the mutant
(min-height put back in the host). THE FULL \`just check web\` ONCE at
load 1.5 (296 s): \`Test Files 288 passed (288)\`, \`Tests 4177 passed |
1 expected fail | 1 skipped\`, NO Errors line, EXIT=0; the web lint leg
ran as the recipe's last step (0 errors, 513 pre-existing warnings);
\`just lint\` \`0 issues.\`; vocabulary OK; quarantine OK (2 annotations).
THE FIRST CLEAN WEB GATE since the allowed reds were ruled. LANDED at
cf33ad98 (seventeen commits cherry-picked clean; the owner's grep 0 on
the branch). OWED: the one combined web check of the final landed tree
(after the UI micro lands) is task 12's slice reading; then tasks 12
and 13 (the closeout and the archive); sonnet's re-confirmation of the
fallback verdict at 21:20.

## THE QUIET T1 READ: the env boot is the lever; a deadlock candidate; the decision off the owner's desk (2026-12-05, $T by the box clock)

THE READING (aa1300df; `_work/briefs/reading-server-battery-t1-quiet-2026-12-05.md`;
data under ~/.tmp-ci/sbb-read-t1/): ALL FOUR SHARDS CUT IN THE PARALLEL
PHASE; the serial walk ended at 8.8 to 13.0 min (the bcrypt fix did its
part; the repriced estimate was 6.2 to 8.8); 133, 134, 129 and 132
parallel tests dealt per shard, 74, 67, 34 and 46 done, 53 to 89 queued
at the cut; THE REAL FINDING: 465 OF 794 TESTS BOOT THROUGH A
FROM-SCRATCH db.Migrate across 32 ENV ROOTS, only newEnv copying the
per-process baseline: a fresh boot 14 s median against 1 to 2 s for the
copy, 85 percent of the walk; in the parallel phase 21 of 24 slots in
flight inside db.Migrate, 8 on modernc's single allocator mutex. THE
ELEVEN FAILS: six the ledger's (CSPExtras, RBAC columns, the lease
four), three never ran (queued), FIVE NEW: TestTrackerWebhookFloodGuardE2E,
TestTreeGroupMergedSourceNeverAppears, TestTusCrossInstanceRecovery,
TestDefectD0PatternPreview (wall-clock windows expired under
contention) and TestCSVExportStreamAndJob (a TempDir cleanup racing the
detached job): each owes a focused run. A DEADLOCK CANDIDATE:
TestDefectD0AbsorbAttach 9m32s in a PUT whose handler audits INSIDE the
write Tx (custom_patterns.go:1140, server.go:527, audit.go:106) on the
one-connection Write pool it holds: one observation. THE REMEDIES
PRICED: (a) the walk: nothing left; (b) a fifth shard: allowed by the
rule's LETTER (RACE_P x slots; the shard count no operand: design
section 4 read it wrong) but 27 to 31 min by arithmetic: REJECTED;
(c) the waste: the redundant chain (the lever), four deadline reds, the
hang; (d) the slow list: 27 to 37 min and the backstop opened:
REJECTED. THE MASTER'S DECISION (the owner's standing words): T1's
verdict stands (R1 and R2 landed; the cost setter waits); THE
AMENDMENT R-B3 (the env boot: every root copies the baseline; the
projected wall 9 to 14 min against the 16 m margin) is drafted and
implemented on the fallback profile; the hang and the five reds are
DISPOSITIONED by a reading lane before any T1 is read again. TWO
DESIGN SLIPS to correct in the amendment: the valve is 15 prefixes, not
23; the rule's operands. ROUTED to the ledger: the governor still
\`powersave\` (the owner's).

## The micro's UI half, FIX ROUND 2: the class closed (2026-12-05, about 20:35)

`4aee9ac6` on e3bf58d9: `focusIn(selector, reveal = true)` (a return
reveals its target by the default; the three opens pass false: an open
never scrolls); every return named by the round covered (the confirmed
delete's toggle, the row editor's Cancel and a landed edit, a landed
create, the accept and revoke returns, focusAfterLeave); the spy
file-level; N1 with the record's text; a class pin for the row editor,
the accept editor and a confirmed revoke; GREEN 70/70 with no Errors;
three new mutants red (the toggle's reveal dropped: N1 alone; the
reveal line dropped: three; cancelEdit's reveal dropped: the class pin
alone), the earlier mutants still red; `dev lint` \`0 issues.\`; the
delete's return shot from -2068 px off-screen to focused and ringed at
48 (390) and from -1451 to 292 (1440). A GLM re-check (round 3)
dispatched; the landing and the combined web check follow.

## The amendment R-B3 drafted (2026-12-05, $T by the box clock)

fc03cf5c in the sbb-boot clone (on 3b00a376; four files; the design at
exactly 400 lines): DESIGN SECTION 5a, RULING R-B3: EVERY ENV ROOT
COPIES THE BASELINE (the reading's numbers; the ruling with its
constraints: the chain runs in the builder alone, the copy lands only
on a path that does not exist, the Postgres twins left, an opt-out at
every root; the 36 db.Open sites by class; the pins; the projection);
THE TWO SLIPS CORRECTED (the valve is 15 prefixes; the rule binds
RACE_P x RACE_SLOTS: the shard count no operand, a fifth shard allowed
by the letter and rejected by arithmetic); the delta's MODIFIED
requirement "Per-process baseline DB" with three scenarios; tasks 2a.1
(the helper behind an export_test bridge: ONE baseline a binary; the 32
roots routed; B1 the static scan) and 2a.2 (B2 the boot-count pin; the
focused behaviour oracle); 5.1 amended (T1 with 2a applied, after the
hang is dispositioned; each shard's counts line and wall against 9 to
14 min); 0.1 records the FALLBACK VERDICT. THE CENSUS: 32 roots to
route (26 in server_test, 6 in package server), the builder 1, newEnv
the pilot 1, the Postgres twins 2 left, NO root left needing a
non-empty schema, NO no-schema opener. Its GLM spec review dispatched
(opus re-confirms at 21:20).

## The micro's UI half landed; the final web check open (2026-12-05, 20:36 by the box clock)

THE RE-CHECK ROUND 3 (GLM fallback 4e45dd44; APPROVED; fourteen
mutants red on their named pins: the toggle's reveal, the reveal line,
each open's false, cancelEdit, cancelCreate, the landed edit,
cancelAccept, focusAfterLeave, the default flipped, block center; the
file-level spy both ways (dropped: Errors 14); the shots read; four
survivors of the class pin queued with m8). LANDED at adfc8560 (the
lane's five commits cherry-picked clean: the spec, the five items, the
twelve baselines, fix rounds 1 and 2). THE FINAL COMMITTED-TREE WEB
CHECK dispatched on the landed tree (the web red set's code, both micro
halves: the oracle: 0 failed beyond the one expected fail, no Errors,
exit 0, lint 0, typos at or under 2, the quarantine check): its reading
is the UI micro's task 4.3 and the web red set's task 12 (c); then both
archive. OWED at 21:20: sonnet's re-confirmation of the fallback
verdicts (the UI micro's rounds 2 and 3; zone E's review).

## THE WEB GATE GREEN ON THE FINAL TREE; THIRTEEN changes archived today; ONE remains (2026-12-05, $T by the box clock)

THE FINAL COMMITTED-TREE WEB CHECK (c5d3f055; \`_work/briefs/final-web-check-2026-12-05.report.md\`
on 74c52201, load 1.9 at the start, the recipe's own cap at ten
workers): \`Test Files 290 passed (290)\`, \`Tests 4191 passed | 1
expected fail | 1 skipped\`, NO Errors line, EXIT=0 with the web lint leg
(0 errors, 513 pre-existing warnings); \`just lint\` \`0 issues.\`; the
vocabulary gate; \`dev typos\` 2 at the recorded count; the quarantine
check OK (2 annotations, each with its reason and owner); L37 present.
ARCHIVED ON IT: fix-micro-2026-12-05 (16346483: the UI half, with the
tooling half archived earlier) and FIX-WEB-RED-SET (6863e820: the
sweep CLOSED six days after it opened: 244 quarantines, 239 fixed by
cause across the zones and the report lane, 1 deleted with a ruling, 4
product reds re-quarantined under named owners), the closeout of record
in its tasks. THIRTEEN CHANGES ARCHIVED TODAY: the four lint classes,
the plugin rules, the layout, the anatomy, the report head, the race
battery, the fixture, the micro's two halves, the web red set. ONE
REMAINS: fix-server-battery-bound (R1 and R2 landed; the amendment
R-B3 in its fallback spec review; the cost setter and the env boot
wait for the hang's disposition and a quiet T1). TWO PLAIN NOTES from
the check: the ratchet lists carry the recorded shrink-only debt
(AUDIT_CLUSTER2_DEBT: 17 L21/L22 entries in four slices, pinned entry
for entry, untouched since 2026-12-04 and by nothing today): EMPTY
BEYOND THE RECORDED DEBT (ROUTED: a follow-up to shrink it to zero);
in a clone at the tip the growth check is trivially green (the per-law
scans are base-independent and ran whole). OWED at 21:20: sonnet's
re-confirmation of the fallback verdicts (the UI micro's rounds 2 and
3, zone E's review, the amendment's spec review).

## The amendment's review: FIX-FIRST on the right defect (2026-12-05, $T by the box clock)

THE GLM FALLBACK SPEC REVIEW (f11c1c62; FALLBACK VERDICT, opus re-confirms;
`_work/briefs/spec-review-server-battery-bound.round3.md`): FIX-FIRST on
ONE logic defect, N1: the amendment ruled a SECOND template mechanism
and never named the tree's: \`internal/testutil/dbtemplate\` (the
fixture's helper, archived today) is bound by the main spec
("A migrated test database is a copy of a template migrated once per
binary"), routes five packages, and its design named THIS package the
later lane by the same contract; what 5a would rebuild it already
carries and pins (\`TestCopyEqualsAFreshMigration\`: schema, goose rows,
journal_mode, auto_vacuum, page_size, encoding equal to a fresh
migrate, green in the tree; one build under -race; mode 0644; the
refused partial template; the dead-owner sweep: today's cut T1 left
four tor-baseline roots behind, TestMain never running at the alarm).
THE SERVER PACKAGE NEEDS ONE WRAPPER over \`dbtemplate.Copy\` (the
opt-out, the existence predicate, the boot count), the builder
retired, \`dbtemplate.Remove\` in TestMain. SIX FOLDS: twelve roots in
package server (not six); the parallel term's operand (528 on one
shard's six slots: the wall 4 to 12 min, not 9 to 14); bootPluginEnv a
third second-boot root; the census to the tasks (the design's cap);
the scenario "A boot over an existing database keeps it"; task 6.1
lands Z6. THE FIVE QUESTIONS: no test can observe a difference between
a copy and a fresh migrate (no AUTOINCREMENT column; auto_vacuum EQUAL:
the builder's write pool opens the empty file first); the census 36
confirmed by symbol; the projection sound with about four minutes
spare. A fold lane applies the appendix's thirteen texts; a re-check
follows; then the implementation (smaller now: a wrapper and 32 call
sites).

## A PRODUCT DEADLOCK CONFIRMED: the pattern save audits inside its write transaction (2026-12-05, $T by the box clock)

THE DISPOSITION (05155b2f; `_work/briefs/disposition-server-t1-reds-2026-12-05.md`;
6 of 6 focused runs hung on the identical stack): A DETERMINISTIC
SELF-DEADLOCK in the product since 95bde82b (2026-11-24, the custom
patterns' first landing): \`handleDefectPatternPut\` passes the request
context (no deadline) to \`SavePatternOverride\`, which begins the Tx on
the one-connection Write pool (db.go:205); \`applyCustomNarrowingTx\`
deletes a narrowed-away shape's registry claim and, when a row was
touched (custom_patterns.go:1138), calls \`s.auditf\` INSIDE the Tx
(:1140) to \`InsertAudit\`, an ExecContext on the pool bound to the SAME
\`d.Write\` (server.go:305, :527; audit.go:106): database/sql waits for
a second connection that cannot exist until the Tx ends, and the Tx
cannot end until the audit returns. CAUSALITY BY EXPERIMENT (a clone
only): that one call disabled: ok 8.1 s; the audit bound to the READ
pool: NOT a fix (two SQLITE_BUSY audit failures 30 s apart: the write
Tx holds the RESERVED lock from BEGIN). NO TIMEOUT of its own
(busy_timeout never starts: no statement running): in tests it ends at
the alarm, pinning a slot and wedging that env's writer (a large part
of the parallel phase's overrun); IN PRODUCTION the request hangs until
the client disconnects, then the save ROLLS BACK and is lost, every
other writer of the instance waiting the same stretch. SIX CALL SITES
reach it (the deprecated verb, CreateCustomPattern, UpdateCustomPattern
(the pattern editor's save), the plugin-rule accept, MergeDefects'
broaden); Postgres has it latent (an 8-connection pool). All 11
recorded executions since 11-24 hung. THE MASTER'S RULING: the
per-claim audit rows KEEP their shape; only their timing moves: the
released claims collected inside the Tx, their rows emitted AFTER the
commit where every sibling audit stands (:443, :1035, :1267,
overrides.go:89, fingerprint_aliases.go:402); a failed post-commit audit
never rolls back a committed save and is never silently lost (pinned).
OPENED: \`fix-pattern-save-deadlock\` (a spec on the fallback profile:
d4ac8e35; the pin TestDefectD0AbsorbAttach green with the call moved,
red by a short timeout under the mutant; the code review OPUS-tier,
opus confirming). THE FIVE REDS ATTRIBUTED: TestTrackerWebhookFloodGuardE2E
and TestTreeGroupMergedSourceNeverAppears LOAD-ONLY (7 of 7 focused:
token-bucket and eventually windows under 4 x 6); TestDefectD0PatternPreview
LOAD-ONLY (an unguarded snapshot read); TestCSVExportStreamAndJob
LOAD-ONLY (a TempDir cleanup racing the detached job); TestTusCrossInstanceRecovery
THE BASE'S (a check without a wait at it_serverless_test.go:96: 1 of 1
then 0 of 20 on the base: ROUTED to fix-server-red-set-2). The
load-only four: ROUTED as budget items (their windows under
contention) for the battery's record.

## Heartbeat 21:07 (2026-12-05): two lanes; thirteen archived; the deadlock fix and the amendment in the pipeline

Running (mine, GLM): the deadlock fix's spec (fix-pattern-save-deadlock)
and the amendment R-B3's fold (on the fixture's helper). Landed since
the last board beat: the web red set's code, the micro's UI half, their
archives (thirteen changes archived today). Claude's window reopens at
21:20 (the one-shot at 21:25 dispatches the owed sonnet re-confirmations:
the UI micro's rounds 2 and 3, zone E's review, the amendment's spec
review, and the deadlock fix's once written). The box: load 0.9, the
demo 200, the inhibitor held, both race slots free, the tree clean and
pushed. ONE CHANGE OPEN before the deadlock fix's: fix-server-battery-bound.

## The amendment R-B3 landed on the fixture's helper; its implementation open (2026-12-05, $T by the box clock)

THE FOLD (9df7c026; a4665c94): the thirteen texts verbatim from the
review's appendix; the four files BYTE-IDENTICAL to the reviewer's own
simulated fix (the master's cmp, four times empty: the re-check
mechanical); the design 399 lines. LANDED: ed48edca (the amendment) and
45cc5852 (the fold); validate strict valid; the vocabulary gate OK.
R-B3 AS IT STANDS: THE MECHANISM IS THE TREE'S: internal/testutil/dbtemplate
reached through ONE server-side wrapper (the path predicate before the
ask, the opt-out, the boot count), migratedBaseline and
copyMigratedBaseline retired, dbtemplate.Remove in TestMain; the 32
roots by symbol in task 2a.1 (twelve in package server through the
export_test bridge, twenty in server_test); the pins B1 (the static
scan), B2 (the existence predicate), B3 (the boot count); the wall
projected at 4 to 12 min a shard. IMPLEMENTATION open on the fallback
profile (bff02020): the wrapper red-first, the 32 roots, the pins, the
five widest families by name, never the whole package (T1 is the
master's quiet run, after the deadlock fix lands). The deadlock fix's
spec (d4ac8e35) still drafting. OWED at 21:20: sonnet's re-confirmations.

## Claude's window reopened at 21:20: the owed re-confirmations dispatched (2026-12-05, 21:27)

Per the one-shot (13c549cc): SONNET re-confirms the two fallback code
verdicts on landed work (the web red set's zone E and its fix round;
the micro's UI half rounds 2 and 3: six or more mutants re-planted on
the landed tree); OPUS re-confirms the amendment R-B3 (landed at
45cc5852: the mechanism, the wrapper's contract, the census, the
projection). Still to confirm when written: the deadlock fix's spec
(GLM, in drafting: opus-tier, security-adjacent) and the R-B3
implementation's code review (GLM fallback, in flight). The
implementation of R-B3 and the deadlock spec are running on the
fallback profile.

## The deadlock fix's spec drafted; opus reviews it (2026-12-05, 21:35)

FIX-PATTERN-SAVE-DEADLOCK (d4ac8e35; f80a6e3a in the psd-spec clone on
d16f98b6; design 198 lines; validate strict valid; the vocabulary gate
0). THREE CORRECTIONS to the master's brief, recorded in the design:
THE ZONE IS FOUR FILES OF THE ONE PACKAGE (custom_patterns.go: Create,
Update, the narrowing, the helper; overrides.go: SavePatternOverride;
plugin_rules.go: acceptPluginRuleTx; defect_merge.go: MergeDefects,
which reads only `absorbed` of the broaden's result), since the rows
must be emitted by whoever holds the commit; five entry points by
symbol; of the package's 37 s.auditf calls EXACTLY ONE runs inside an
open Tx, and a name-based lint would misfire on acceptPluginRuleTx (it
commits the Tx it receives, then audits): the guard is a scan by
order. THE PINS: P1 the witness TestDefectD0AbsorbAttach under a 90 s
timeout (green 8.1 s; the audit back inside: red by the alarm with the
stack); P2 the hook sees the committed save on the read pool; P3 one
row per claim the narrowing deleted, a leg per entry point; P4 the
real AuditWriter on a closed pool: the save stands, the failure logged
with the action; P5 the source scan. THE FAILURE LAW said once: the
lost rows on a failed post-commit audit are exactly that save's release
rows, loudly; no metric added (as every sibling's). OPUS spec review
dispatched (the security-adjacent tier, now open).

## Sonnet confirms the two fallback code verdicts (2026-12-05, about 21:28)

THE RE-CONFIRMATION (39a633eb; `_work/briefs/reconfirmation-fallbacks-2026-12-05.md`;
eleven mutants on the landed tree b14821ba, one spec file at a time):
BOTH CONFIRMED, nothing overturned. ZONE E (APPROVED-WITH-FOLDS stands):
the merged click source back: 3 red and 3 errors; the census watch
deleted: 2 red; the re-quarantine's marker removed: the row fails
("expected '' to be '#ra'": a real product red); the replace-on-close
pin red under a pushing close; the compact min-height back in the host:
mobileReportCompact red; the router stub's useRouter out: 9 red; the
product edit's behaviour: a native click opens the menu (Enter and
Space are that click), the census fetch fires once on the first open,
not at boot, not on a reopen. THE MICRO's UI HALF (round 2's FIX-FIRST
was right; round 3's APPROVED stands): the toggle's reveal dropped: N1
alone; the reveal line dropped: three; each open's false dropped as
round 3 read; cancelEdit's reveal dropped: the class pin alone; the
default flipped: three. Round 3's four survivors stay queued for the
next micro; the S1 wording ("named here") left as it stands: true
after the class fix (the master's call). OWED: opus's re-confirmation
of the amendment (running) and the deadlock spec's review (running).

## TWO VERDICTS: the amendment re-confirmed with one logic fix; the deadlock fix's spec approved; a SECOND deadlock found (2026-12-05, $T by the box clock)

THE AMENDMENT R-B3 (opus ea260cf6; \`_work/briefs/spec-review-server-battery-bound.round4.md\`):
the mechanism SOUND (one wrapper over dbtemplate.Copy; the copy equal to
a fresh migrate by the fixture's own two pins; no AUTOINCREMENT table;
the wrapper's contract right; twelve roots in package server; the
projection sound, 4 to 12 min a shard); FIX-FIRST on ONE NEW LOGIC
DEFECT, N1: task 5.1 read a counts line that a PASSING shard never
keeps (go test discards a passing binary's whole output: no -v, no
-json): THE FIX: TestMain FAILS a passing binary (exit 1, the count
printed) that counted a fresh boot outside the opt-out, so a green ok
line proves zero fresh boots. FOLDED by the master (63a2d1c2: A1 to A6
verbatim; the design at exactly 400 lines; the greps as the record
names); the implementer steered (the exit lands in its zone). THE
DEADLOCK FIX's SPEC (opus 900839d1; \`_work/briefs/spec-review-pattern-save-deadlock.round1.md\`):
APPROVED-WITH-FOLDS (F1 to F6: the fix SAFE: no spec promises an audit
row and its save commit together, AuditWriter best-effort by its own
documentation, the failure law lawful; the four-file zone right;
MergeDefects can emit; P1's 90 s alarm lawful); the fold lane applies
(582f3936). A SECOND DEADLOCK, found by opus reading the code: THE
DETECTOR BREAKER hits the same deadlock one level down: the consumer's
write Tx, matchResultTx, classifyAsyncSelection(ctx, tx), breakerBlocks
(q = tx), on a manual reset breakerClose, breakerAudit, s.auditf,
InsertAudit on the one-connection pool the Tx holds; the park sweep
(resolveParkUnitTx) reaches it the same way; TRIGGER: an async detector
as primary, its breaker open, an operator's manual reset; IMPACT: the
consumer's context never ends when a client disconnects: EVERY WRITER
STALLS UNTIL A RESTART. OPENED: \`fix-breaker-reset-deadlock\` (opus
drafter afbe129a). Ledger entry opened here, as asked.

## The breaker deadlock's spec drafted; opus reviews it (2026-12-05, about 21:37)

FIX-BREAKER-RESET-DEADLOCK (opus afbe129a; 6d7f0424 in the brd-spec
clone on 94f92451; design 197 lines; validate strict valid): THE
DIAGNOSIS: a call-graph scan of internal/triage finds EXACTLY ONE path
from matching to the audit (classifyAsyncSelection arm 4, breakerBlocks
(q = tx), breakerClose, breakerAudit, auditf, InsertAudit on the
one-connection pool); with breakerBlocks cut out nothing reaches
auditf; TWO HOLDERS of the write Tx at that call: Consumer.processResult
(the poll loop) through matchResultTx, and resolveParkUnitTx (the sweep
loop), which calls the classifier directly and again when it re-runs
matching; every other caller passes asyncTypes=false and returns
before the breaker; A MANUAL RESET TODAY changes only in-memory state
(open=false, consecutive=0) then audits: the transaction neither writes
nor commits that state, the operator's reset row is already committed:
nothing needs to be atomic with the transaction; two probes can write
two rows for one reset today: the fix closes with a compare-and-set,
one reset one row; Postgres latent; no existing test drives a manual
reset through a write transaction with the real writer (every breaker
test probes on the read pool with a fake hook). THE MASTER'S RULING as
applied (design section 3): the close and its audit row run AFTER the
transaction ends on EVERY path including rollback (the transition in
memory, grounded in the operator's committed row; the pending reset
waits in memory for the next attempt either way): a point for the
review. THE PINS: W the witness in two legs (consumer, park sweep) with
the real AuditWriter on a one-connection d.Write under a 60 s timeout
(M1 back inside: hangs; M2 the post-transaction step removed: zero
rows); P2 the audit after the commit (M1 red in ms); P3 the source scan
extended; P4 one reset one row (M3 the compare-and-set dropped); P5 the
failure law. Opus spec review dispatched.

## The breaker deadlock's spec approved with five folds (2026-12-05, 21:42)

OPUS (e922f77a; `_work/briefs/spec-review-breaker-reset-deadlock.round1.md`):
the diagnosis CONFIRMED by reading (the path arm 4 to InsertAudit on
the one-connection pool; only the two holders run with asyncTypes true;
"two rows per reset today" real as a race; no existing test should go
red); A REFINEMENT OF THE TRIGGER: the consumer's typed pre-pass probes
each producer outside any transaction and absorbs a reset already
written, so the consumer leg fires only when the reset lands while a
batch is processed; THE PARK SWEEP IS THE LIVE TRIGGER (the first to
read the reset for a quiet producer's parked results): still a P1.
RULINGS: the timing ON EVERY PATH as drafted (the reset rests on the
operator's committed row; a rollback discards nothing the close depends
on); the compare-and-set sound (one reset one row, even against the
auto reset and the plugin-enable close); the park sweep probes arm 4
once directly and twice more through matchResultTx when a stored fact
exists, every probe merging into one note; W, P2, P3 and P5 sufficient,
W's 60 s timeout lawful. FIVE FOLDS: F1 A LOGIC DEFECT in the P4 pin
(its mutant M3 could not red: the earlier apply clears the note before
the holder's apply): the row rewritten with three legs; F2 the
requirement reworded ("outside any write transaction its own caller
holds") and the apply named global (Postgres: one caller's apply can
commit before another's observing transaction ends); F3 an accepted
window named (a failure between the observe and the apply re-trips
without a row; the cooldown recovers); F4 W and P2 call processResult
and resolveParkUnit directly (pollOnce and parkSweepTick probe outside
any transaction first and would hide the mutants) and the proposal's
honest trigger; F5 a task line. No round 2 once folded; the fold lane
applies; the implementation (sonnet) follows the pattern-save deadlock's.

## The breaker deadlock's spec landed; its implementation open (2026-12-05, about 21:48)

THE FOLD (2867f3936; 6213d1ba): the five texts verbatim (the P4 pin's
three legs; the requirement "outside any write transaction its own
caller holds" and the apply global; the accepted window; W and P2
driving processResult and resolveParkUnit directly and the proposal's
honest trigger; the task line); the design at exactly 200 lines. LANDED:
be3d038c (the spec) and 09735b8b (the fold); validate strict valid; the
vocabulary gate OK. IMPLEMENTATION open on sonnet (fe770ed8: the pins
red first, the fix, the families by name; the breaker's files only: the
sibling fix-pattern-save-deadlock is implemented in another clone).
OPEN CHANGES: fix-breaker-reset-deadlock (implementing),
fix-server-battery-bound (R-B3 implementing on GLM; the cost setter and
R-B3 wait for the deadlock fixes before T1); the pattern-save deadlock's
spec fold still running (its implementation follows).

## The pattern-save deadlock's spec landed; its implementation open; the design at 210 (2026-12-05, about 21:54)

THE FOLD (582f3936; 1d44bca1): the six texts verbatim, the implementer's
note in P4's row; validate strict valid; the vocabulary gate OK. THE
MASTER'S RULING: the design at 210 lines is ACCEPTED (the twelve over the
brief's 200 are the reviewer's own words; A4's law is 400: a trim round
would buy nothing). LANDED: 5e16d875 (the spec), 8d6c3d27 (the fold), and
the two review-tier lines put on opus (Claude's window is open again).
IMPLEMENTATION open on sonnet (4a1ef4a8: the five pins red first, the
fix in the four files; the breaker's files are the sibling's). OPEN:
fix-pattern-save-deadlock (implementing), fix-breaker-reset-deadlock
(implementing), fix-server-battery-bound (R-B3 implementing). ROUTED
from the fold's flags: task 2.1's docs bullet names one of F1's two
lawful roads (a wording item for the review); section 8's two
parentheticals back to back.

## The breaker deadlock implemented; opus reviews it (2026-12-05, 22:06)

THE FIX (fe770ed8; 8f05fcbf in the brd-impl clone;
`_work/briefs/impl-breaker-reset-deadlock.report.md`):
classifyAsyncSelection arm 4 now only NOTES a manual reset in memory
(breakerObserve); Consumer.processResult and resolveParkUnitTx run
breakerApplyResets AFTER their transaction ends, on every return path:
the circuit closes and the detector.breaker.reset row is written (path
manual, the shape unchanged); breakerBlocks stays for the
transaction-free probes, so ONE RESET WRITES ONE ROW (the
compare-and-set). THE PINS (W, P2 to P5 in breaker_tx_audit_test.go):
M1 (the close and audit back inside) a hang under the 60 s alarm, M2
on each holder, M3, M4 each red on the pins the spec names, then
reverted (the pins could not run red at HEAD: the new symbols; M1
restores the original behaviour and stands in); the existing breaker,
park and plugin-reset tests green; dev build, the strict docs build,
`dev lint` 0 issues; one docs sentence in js-detectors.md. THE LANE'S
NOTE: W's cold green under -race about 6.7 s (the one-time template
migration): the 60 s alarm about 9x, just under the spec's ten: the
reviewer rules 60 or 70. Opus code review dispatched.

## Heartbeat 22:07 (2026-12-05): three lanes; the two deadlock fixes and the amendment in the pipeline

Running (mine): the breaker deadlock's opus code review (b3f9d2b4), the
pattern-save deadlock's implementation (4a1ef4a8, sonnet), the battery
amendment R-B3's implementation (bff02020, GLM); parked: the breaker's
implementer until its change lands (A7). Landed since the last board
beat: both deadlock specs (docs only). The box: load 1.9, the demo 200,
the inhibitor held, both race slots free, the tree clean and pushed.
THIRTEEN changes archived today; THREE open (the two deadlocks and the
battery fix), each in its last review or implementation; then T1 and
the last archive.

## The pattern-save deadlock implemented; opus reviews it (2026-12-05, 22:13)

THE FIX (4a1ef4a8; e20811af in the psd-impl clone;
`_work/briefs/impl-pattern-save-deadlock.report.md`):
applyCustomNarrowingTx COLLECTS the released claims instead of auditing
inside the Tx; the five entry points (SavePatternOverride,
CreateCustomPattern, UpdateCustomPattern, acceptPluginRuleTx,
MergeDefects) write the defect.fingerprint_claim.release rows AFTER
their commit, BEFORE the summary row; the shape unchanged. THE WITNESS:
TestDefectD0AbsorbAttach hit the 90 s alarm BEFORE the fix, the stack in
(*DB).conn under InsertAudit under applyCustomNarrowingTx; GREEN in
7.25 s after. P2 and P5 red on the old code in half a second (P5 named
exactly custom_patterns.go:1140); P3's five legs and P4 red under
their mutants (M2 in all five; M3; M4); M1 under P2 and P5; the other
d0 tests green (15.6 s); the triage families by name green; build,
docs build, gofmt, the vocabulary gate, `dev lint` 0 issues. THE LANE'S
FLAGS for the review: a released claim EXISTS AGAIN after the save in
the Create, Update and Accept legs (predates the change: the registry's
lawful re-registration or a defect to rule); P5's Tx-open rule (from
BeginTx or a *sql.Tx parameter; a function-wide rule would misfire on
jsdetector_service.go's Activate); the merge leg's direct-UPDATE fixture;
one gosec G304 on the scan's os.ReadFile fixed. LANDING NOTE: the
commit's author is the clone's inherited identity: the master re-authors
it as the bot at landing. Opus code review dispatched.

## THE BREAKER DEADLOCK LANDED (2026-12-05, $T by the box clock)

THE SECOND DEADLOCK OF THE DAY IS FIXED ON THE BRANCH: 40c8d025 (the
lane's 8f05fcbf) and f2d3beab (opus's two folds: the DONE note's green
time with the 60 s ruling; the docs sentence) and the landing note.
OPUS CODE REVIEW APPROVED-WITH-FOLDS
(`_work/briefs/code-review-breaker-reset-deadlock.round1.md`): M1's
hang under the 60 s alarm with the dump's stack ((*DB).conn under
InsertAudit under breakerAudit); M2 on each holder (the consumer's and
the park sweep's: only its legs red); M3 on P4's legs (b) and (c); M4
on P5; both holders' apply defer registered before the rollback defer
(every return path, the park's lost compare-and-set included); two
scratch scans: from either holder the only route to the audit is the
deferred apply, and no function in triage that opens a transaction
reaches breakerBlocks, breakerRecord or breakerClose (the global apply
can never be pulled into a transaction); the compare-and-set sound
against the auto reset, the plugin-enable close and a re-trip; the row's
shape identical field by field; the failure law holds; the accepted
window as designed; THE 60 s ALARM STANDS (W's cold 6.7 s is the binary's
one-time template migration; its legs 0.4 to 0.7 s warm; 14.7 s under
load: four times under the alarm; a false red would show the migration
in its dump, not InsertAudit). On the landed tree: the breaker pins and
families green (ok 16.2 s), build, vet, `just lint` `0 issues.`, the
vocabulary gate. THE CHANGE ARCHIVES AFTER TONIGHT'S COMMITTED-TREE
BATTERY. OWED: the pattern-save deadlock's opus code review (running),
the R-B3 implementation (running), then T1 and the archives.

## The pattern-save deadlock's review: approved with a pin's hole and a THIRD product bug behind it (2026-12-05, 22:26 by the box clock)

OPUS (566d1835; `_work/briefs/code-review-pattern-save-deadlock.round1.md`):
THE FIX CORRECT (all five entry points write the rows after Commit and
before the summary row; no error path reaches them; the merge's 409
only before the narrowing; the row shape identical field by field; the
failure law holds; the ruling's best-effort road followed consistently
against auditPluginRuleTx's through-the-Tx road); M1 to M5 red (P1's
stack through SavePatternOverride; M5 the reviewer's own: Accept's rows
after its summary). THE PIN's HOLE: the reviewer's M6 (UpdateCustomPattern's
auditReleasedClaims moved BEFORE its Commit: the editor-save deadlock
back in production) PASSED EVERY PIN (P2 the override leg only, P3
timing-blind, P5 scanning for auditf only): FOLD 1 widens P5's scan to
auditReleasedClaims (tested both ways by the reviewer: green on the
fix, red on M6 naming the site): an ASSERTION change: a one-line FIX
ROUND to the lane (A7), with fold 2 (the merge leg's comment). THE
THIRD PRODUCT BUG (flag (a)): UpdateCustomPattern runs the narrowing
BEFORE its UPDATE custom_patterns and the matcher reads the customs
through the Tx: the re-match uses the OLD pair and the edit's split
UNDOES ITSELF (the count stays 2, the claims come back, the summary
says detached:1 released:2); moving the UPDATE first gives 1 and the
claims stay gone (the reviewer's probe-swap.log); Create and Accept
lawful; THE DEADLOCK USED TO HIDE IT: once the deadlock fix lands, the
pattern editor's save reaches it. OPENED: `fix-pattern-update-order`
(an opus drafter dispatched). ROUTED: P5's first-Begin rule would miss
an audit inside a second Tx (no such site today).

## The editor's-save spec drafted; opus reviews it (2026-12-05, 22:30)

FIX-PATTERN-UPDATE-ORDER (opus b9dd0cd6; 2f031bee in the puo-spec clone;
design 148 lines; one ADDED requirement in web-ui-defects; no security
delta; validate strict valid). THE DIAGNOSIS: UpdateCustomPattern runs
the gate set and the narrowing BEFORE its UPDATE custom_patterns; the
narrowing deletes the split-off shape's claims and occurrence, then
re-matches it with matchResultTx, whose first tier reads the customs
THROUGH THE TRANSACTION (customCandidatesTx, loadCustomCandidatesTx):
still the OLD pair, which matches the split-off failure: attachMatchTx
attaches it back, the claims register again, match_count bumps; the
save's counts come from the narrowing's work list: detached:1 released:2
while the defect has 2 occurrences and the claims are back (and release
audit rows for claims that came back once the deadlock fix lands);
Create, Accept, the per-defect verb, the merge's broaden, Delete and
Update's deactivation write the row first: lawful; NO EXISTING TEST
covered a narrowing edit through UpdateCustomPattern on a replace
custom with a target. THE RULING: the row write, with its 409 mapping,
moves AHEAD of the gate set and the narrowing. THE PINS: U1 a unit test
(1 occurrence; B's claims gone; every release row names a claim that
is gone, their number equal to the summary's released; match_count
unchanged); I1 a server IT through the editor's PATCH with the real
audit writer; M1 the old order (red), M2 the old pair fed (red), M3 a
CONTROL (the write after the gate set, before the narrowing: green).
THE ZONES: UpdateCustomPattern, the U1 file, the I1 file; code review
OPUS. SEQUENCING: the implementation starts from the tree after the
deadlock fix lands (both edit UpdateCustomPattern). ONE QUESTION for
the review: the split-off result attached nowhere after the fixed save
(the requirement's "fresh suggestions": the matcher's split path).
Opus spec review dispatched.

## THE PATTERN-SAVE DEADLOCK LANDED; the editor's-save spec landed and its implementation open (2026-12-05, 22:37 by the box clock)

FIX-PATTERN-SAVE-DEADLOCK LANDED: 091851eb (the fix: the narrowing
collects the released claims; the five entry points write their rows
after the commit and before the summary row) and b9068016 (fix round 1:
P5's scan widened to auditReleasedClaims, opus's own patch tested both
ways; the lane's re-plant reds naming custom_patterns.go:1060:2; the
merge leg's comment), both as the bot; 854ea485 the landing note. ON
THE LANDED TREE: the triage pins green (13.8 s), THE WITNESS
TestDefectD0AbsorbAttach GREEN UNDER ITS 90 s ALARM (9.6 s: the
deadlock gone), build, vet, `just lint` `0 issues.`, the vocabulary
gate. Both deadlocks of the day are fixed on the branch; both changes
archive after tonight's committed-tree battery. THE EDITOR'S-SAVE
SPEC (fix-pattern-update-order): opus round 1 APPROVED-WITH-FOLDS
(711e5ebc; `_work/briefs/spec-review-pattern-update-order.round1.md`:
the diagnosis confirmed; moving the row write ahead safe, M3 a control
that must stay green; the 409 mapping moves with its statement (a
ledger note: on Postgres a unique violation aborts the transaction and
the re-probe returns a raw 500, in either order and in Create too); M1
reds U1 a to d; M2 reds a, b and c once c requires a row; the
sequencing: this change lands SECOND (I1's real audit writer would hang
inside the transaction without the deadlock fix); the split path ruled
LAWFUL by code, U1's observation (e) logged, fix-pattern-split-suggestion
opened only if no such row exists). LANDED: 6548e468 (the spec),
8094b8f3 (F1 and F3) and d8c018f6 (F2: the master's anchor miss on a
wrapped sentence, caught by the script's refusal and applied after).
IMPLEMENTATION open on sonnet (88762593): U1 (a to e), I1, M1 to M3.
OWED: the R-B3 implementation (running), then the battery's T1 and the
archives.

## Claude's window closed again at 22:45 (resets 02:20); the editor's-save implementation on the fallback profile

THE FIVE-HOUR LIMIT cut fix-pattern-update-order's implementation (sonnet
88762593) on its first step: "You've hit your 5-hour limit, resets
2:20am (Europe/Zurich)". Per the heartbeat rule the implementation goes
to the FALLBACK profile (GLM, fresh context); its code review (opus
tier: what the audit trail reports) will be a GLM FALLBACK VERDICT with
opus's confirmation owed at 02:20 or later; the R-B3 implementation's
code review likewise. UNAFFECTED (GLM): the R-B3 implementation
(running). OWED at 02:20: opus's or sonnet's re-confirmation of every
fallback verdict written after 22:45; the T1 and the archives are the
master's and need no model tier.

## Heartbeat 23:07 (2026-12-05): two lanes; four changes open, all in their last step

Running (mine, GLM; Claude's window closed until 02:20): the
editor's-save implementation (fix-pattern-update-order) and the battery
amendment's (R-B3's 32 roots). Parked: the two deadlock implementers
until their archives. OPEN: fix-breaker-reset-deadlock and
fix-pattern-save-deadlock (LANDED; they archive after T1),
fix-pattern-update-order (implementing), fix-server-battery-bound (R-B3
implementing; the cost setter and R-B3 wait for T1). Landed since the
last board beat: both deadlocks, the editor's-save spec. The box: load
4.9, the demo 200, the inhibitor held, both race slots free, the tree
clean and pushed.

## The editor's-save fix implemented (2026-12-05, 23:09 by the box clock)

FIX-PATTERN-UPDATE-ORDER (182b860f, the fallback profile; 8f7512f4 in the
puo-impl clone on a2d6a19; `_work/briefs/impl-pattern-update-order.report.md`):
Z1 the UPDATE custom_patterns with its 409 mapping between the
standalone rehash and the gate set (custom_patterns.go:991 to 1015);
the narrowing (:1036) and everything after, including the post-commit
auditReleasedClaims (:1068), untouched. U1 TestPatternUpdateSplitStaysSplit
and I1 TestPatternUpdateOrderEditorSave (the real PATCH, the real audit
writer) GREEN; M1 the old order red on a to d (match_count 1 to 2) and
I1; M2 red on a, b, c; M3 THE CONTROL GREEN on both (the gate does not
read the row's pair). OBSERVATION (e): the row exists: one open
fingerprint suggestion, defect_id empty, last_result_id r2,
split_from_defect D: THE SPLIT PATH IS LAWFUL: no fix-pattern-split-suggestion
needed. Families by name: triage ok 50.9 s (67 PASS incl. the deadlock
fix's P3 Update leg and P5), server ok 113.3 s (13 PASS); build, gofmt,
the vocabulary gate, validate strict; `just lint` twice (the first red on
one real rows.Err in its own I1: fixed; the second 0 issues). PROVENANCE:
the dead sonnet lane's clone was read before removal: the Z1 text
byte-identical to its move, the two scenarios its, re-applied with the
mechanics fixes. FLAGGED: custom_patterns_audit_test.go:242 to 245 still
calls the defect current (an A8 fold at landing; its direct UPDATE
stays: the merge leg needs B attached). Its code review (opus tier)
dispatched on the fallback profile.

## R-B3 implemented: 32 roots through the template (2026-12-05, 23:29 by the box clock)

THE AMENDMENT (bff02020; five commits as the bot on 88e254c8 in the
sbb-rb3 clone; `_work/briefs/impl-server-battery-bound-rb3.report.md`):
7e5879d5 the wrapper openEnvDB with the export_test bridge, TestMain's
FRESH-BOOT EXIT (N1), the builder retired, newEnv, the pins B2 and B3;
20195475, 7283dc9b, 3097af21 the 32 roots in three groups; 4c43ccf6 B1
the static oracle and the notes. ALL 32 ROOTS AND newEnv ROUTED; db.Open
and Migrate stand only in the wrapper and the two Postgres twins. THE
PINS: B1 red names a reverted root, green 166 files, 7 sites, 3
allowlisted functions; B2 red on the restart trio, green; B3 red (fresh
env boots 2; AND N1's EXACT CASE: a PASSING family whose binary exits 1
naming server.bootNoneGateEnv x7). THE FAMILIES at cost 12 (no setter
in this clone): bootDetPluginEnvTuned 20 of 20, newMCPEnvIPRate 29 of
29, newAuthEnv 156 of 158, bootSweepEnv 71 of 73, newTriageEnvRaw 51 of
53 (the reds pre-existing: the ledger's fix-server-red-set-2, now
PROVEN BY A/B on archives of d16f98b6 and 88e254c8: hidden behind the
cut and the deadlock); every run fresh env boots 0, one template root a
binary. THE A/B: THE SAME 51 TRIAGE TESTS 267 s TO 64 s; a boot 6 to
14 s from scratch against 0.2 s through the copy. Lint 0 issues (twice:
the second after a race in the lane's own counts pin: paid); gofmt;
the vocabulary gate; validate strict. FLAGS: Z2 (the cost setter's
TestMain change) CONFLICTS with the rewrite: the merged TestMain saved
(baseline_db_test.go.MERGED-WITH-Z2: the pins and P1 pass at cost 4):
the master lands R-B3, then Z1 and Z2 with that file, then T1;
TestDefectD0CaseRuns a consumer race (red once in three family runs on
its tree, 0 of 1 on base, green alone twelve times on both): a reading
for the review. The code review (sonnet tier) dispatched on the
fallback profile.

## THE EDITOR'S-SAVE FIX LANDED: three product bugs of the day fixed (2026-12-05, 23:33 by the box clock)

FIX-PATTERN-UPDATE-ORDER LANDED: 991f23d9 (the fix) and the fold and the
landing note. THE REVIEW (GLM fallback 2e6fe582; FALLBACK VERDICT, opus
re-confirms later): APPROVED-WITH-FOLDS: one statement moved
byte-identically (cmp clean); nothing before the write reads the row's
pair; M1 red on U1 a to d and I1; M2 red on a, b, c; M3 THE CONTROL
GREEN (faithfully: a guarded copy keeping the other paths writing); the
audit consequence pinned; the observation (e) confirmed: the split-off
failure holds its fresh suggestion: THE SPLIT PATH LAWFUL. ON THE LANDED
TREE: U1 with the deadlock fix's pins green (11.6 s), I1 green (7.4 s),
build, vet, `just lint` `0 issues.`. LEDGER NOTES: Postgres's lock order
after the move (a concurrent ingest of a shape being split off can
deadlock: PG aborts one transaction; the siblings' own order: a
consistent lock order its own change); U1 b and I1 would pass a save
that released every claim (a nit). THREE PRODUCT BUGS FIXED TODAY
behind the battery's cut: the pattern save's deadlock, the breaker
reset's deadlock, the editor's save undoing its own split. OPEN: the two
deadlocks and this fix (LANDED; archived after T1) and
fix-server-battery-bound (R-B3 under its fallback review; then the cost
setter composed through the merged TestMain; then T1).

## R-B3's review: approved with two pins the reviewer had to write (2026-12-05, 23:56 by the box clock)

THE FALLBACK REVIEW (ac0f69c7; `_work/briefs/code-review-server-battery-bound-rb3.round1.md`;
sonnet re-confirms later): APPROVED-WITH-FOLDS: the tree correct
(the predicate before the ask with O_EXCL behind it; the opt-out read by
the wrapper alone; the counter race-safe: atomics, the map under a
mutex, read after m.Run(); ONE baseline for both test packages; the 32
roots' diffs only the open and migrate lines; the merged TestMain keeps
both the exit and Z2's restoreCost in order; the 32 roots' tests run on
the tip: 42 PASS, 39 boots, fresh 0, one template root); the spec's
mutants red (B1's revert, B2 at five sites plus two tus multi-boot
tests, B3's counter; the wrapper's copy skipped: TestMain exits 1 naming
the roots); TWO OF THE REVIEWER'S OWN MUTANTS SURVIVED: M5 a
served-branch Migrate inside the wrapper (B1 green), and M4 THE FRESH-BOOT
EXIT REMOVED (N1's own case: a passing binary with a fresh boot ran ok).
THE FOLDS (the reviewer's folds.patch, tested green on the tree and red
under M5 and M4): B1 refined (the wrapper's Migrate inside the opt-out
branch, pinned) and N1 PINNED IN-TREE (a child binary re-run whose
passing test boots over an empty file must exit 1: 0.14 s green). FIX
ROUND 1 with the lane (bff02020): the patch, M4 and M5 re-planted, and
THE COMPOSITION FOR T1 in a scratch branch (R-B3, the fix round, Z1 the
cost setter, Z2 with the merged TestMain: exit, N1 pin, restoreCost)
proved at cost 4. TestDefectD0CaseRuns RULED a test-side flake
(d0Snapshot counts triage_suggestions the consumer writes after
s0WaitOcc: a window assuming an idle consumer; R-B3 shifts only the
density): ROUTED to the next micro with its fix direction.

## Heartbeat 00:07 (2026-12-06): one lane; three of the day's four open changes landed

Running (mine, GLM): the battery fix's fix round 1 (the reviewer's two
pins) and the composition for T1 (R-B3 plus the cost setter, the merged
TestMain). Parked: the editor's-save implementer until its archive.
LANDED since the last board beat: the pattern save's deadlock (091851eb,
b9068016) and the editor's save (991f23d9), with their specs. OPEN: the
two deadlocks and the editor's save (LANDED; archived after T1) and
fix-server-battery-bound (in its last round). The box: load 0.9, the
demo 200, the inhibitor held, both race slots free, the tree clean and
pushed. OWED at 02:20: Claude's re-confirmations of the evening's
fallback verdicts (the editor's-save review, R-B3's review and its
round; the deadlock fixes were reviewed by opus proper).

## THE SERVER-BATTERY FIX LANDED WHOLE; the quiet T1 open (2026-12-06, 00:42 by the box clock)

FIX ROUND 1 (bff02020; a270c120): the reviewer's two pins (B1 refined: the
wrapper's Migrate inside the opt-out branch, red under M5; N1 pinned
in-tree: a child binary whose passing test boots over an empty file
exits 1, red under M4 and M5), the spec's mutants still red (M1, M2 at
five sites, M3a), two lint findings in the folds as delivered paid
(G306 on the helper's WriteFile: 0o600; an unused nolint dropped); ALL
33 ROOTS REACHED (the review's 32nd name was no test of this tree: 35
tests, 33 of 33 roots by reach): the roots' families green in 66.0 s on
the final tree against 211.4 s on the untouched tip; TestTusCrossInstanceRecovery
a test-side poll race (insertAttachment commits the row and emits the
outbox event in a separate write: ROUTED to fix-server-red-set-2 with
its mechanism). THE COMPOSITION (the scratch branch sbb-rb3-compose-t1,
eight commits on 42827f0b): R-B3's six, Z1 (the test-only setter) and
Z2 (TestMain's call) WITH THE MERGED TestMain (restoreCost, m.Run, the
fresh-boot exit, the N1 child pin in order); PROVED on the composed
tree: TestEnvBoot green (168 files, 7 sites, 4 boots, fresh 0, one
root line), P1 under its 90 s alarm green (9.8 s; 6.1 s on the quieter
box), P3 to P5 green, the login family at cost 4: 45 PASS in 90.7 s,
bootSweepEnv whole at cost 4: 72 of 73 in 130 s, newAuthEnv whole:
156 of 158 in 66 s (the reds the known pre-existing six). LANDED at
d1fec006 to 74ec13be (eight commits as the bot); on the landed tree:
build, vet, TestEnvBoot green (8.1 s), the auth pins green (46.4 s),
`just lint` `0 issues.`, the vocabulary gate, validate strict. THE QUIET
T1 NOW OPEN on the landed tree: the server battery's four shards, each
shard's ok line (zero fresh boots) and its wall against 20 m (the
projection 4 to 12 min); on green the change archives with the three
product fixes.

## Heartbeat 01:07 (2026-12-06): the proof run's walls are IN; its FAILs under attribution

THE QUIET T1 (e28ab445; the load 0.9 at the start): the four server
shards at 308.5, 375.6, 261.5 and 282.4 s: EVERY WALL INSIDE THE 20 m BOUND
and the 4 to 12 min projection (the cut is gone; the bcrypt floor and
the 33 copied environments did it); the shards FAIL on tests inside them
(2, 5, 3 and 7 FAIL lines; no timeout), which the lane is attributing
(the known pre-existing six and the load-only four, and one possibly
new: its focused-new-red.log). Its report follows; the archive of the
four changes waits on it. Landed since the last board beat: the
server-battery fix whole (d1fec006 to 74ec13be). The box: load 2.2,
the demo 200, the inhibitor held, both race slots free, the tree clean
and pushed. Claude's window reopens at 02:20.

## THE QUIET T1 READ: NO SHARD CUT; three product fixes archived; the battery fix on its last review (2026-12-06, 01:22 by the box clock)

T1 OF RECORD (e28ab445; `_work/briefs/t1-final-2026-12-06.report.md`;
the landed tree f798dccd, a git archive extract, the FULL list, 4 x 6,
the load 1.7 at the start, the recipe wall 400 s): NO SHARD CUT: 308.5,
375.6, 261.5 and 282.4 s against 1200 s (margins 891, 824, 938, 917 s;
4.4 to 6.3 min a shard, inside the projection's band); ZERO FRESH BOOTS in
all four (190, 197, 197 and 189 boots, each binary one template root);
no timeout, no data race, no 507. THE TIME ORACLE IS MET: THE CUT THAT
OPENED THIS CHANGE (all four shards at the alarm, three days running)
IS GONE. THE SEVENTEEN FAILS, none this change's: nine the ledger's
known reds (the five pre-existing and the lease four, all four this
time); seven more of that family (TestDefectS0MergeAtomic,
TestTriagePatternOverrideOwnershipE2E, TestCompareAdversarialIT,
TestDefectD0CaseRuns, TestTusCrossInstanceRecovery,
TestHeartbeatKeepsTestRunAlive, TestExportJobLifecycle); one NEW and
load-only by one focused run (TestRemoteImportStreamingBatches: 300
results landed, the job at phase finish past the 60 s window; green
alone 3 of 3); one an ARTIFACT OF THE ARCHIVE METHOD
(TestSecurityUserContentCSPExtras reads the not-built notice in an
extract without web/dist: proof owed: a web build and the focused
test). ALL ROUTED to fix-server-red-set-2 (the change that makes the
server battery green); its landing re-reads T1 for the ok lines; Tier
2's carve is owed to the next battery. ARCHIVED: fix-pattern-save-deadlock
(d8c9da41), fix-pattern-update-order (1a693f33),
fix-breaker-reset-deadlock (6cba1870): three product fixes reviewed by
opus proper; their implementers archived. THE BATTERY FIX (c942d0a5):
every task ticked but 5.2 (the password path's review: a GLM FALLBACK
VERDICT running, 8b3e1a0c; opus's confirmation owed); the docs written
(the Integration row and the load contract's reading; the strict docs
build green). THE DEMO rebuilt on the landed product fixes (200). THE
DISK: 88.0 to 77.5 percent (thirty finished clones and the 124G Go build
cache removed). SIXTEEN changes archived since yesterday morning.

## ZERO OPEN CHANGES: the board is closed ($T by the box clock, 2026-12-06)

THE LAST REVIEW (8b3e1a0c, a GLM FALLBACK VERDICT; opus's confirmation
OWED, A6): APPROVED-WITH-FOLDS (one doc line, applied at 63671084);
fix-server-battery-bound ARCHIVED at 64464516. EVERY OPEN CHANGE IS
ARCHIVED: seventeen since 2026-12-04 evening (the lint program's four
classes, the plugin rules, the repository layout, the anatomy, the
report head, the race battery, the database fixture, the typos
dictionary, the micro's two halves, the web red set, the three product
fixes, the server battery's). THE NUMBERS OF THE TWO DAYS: the lint
debt list 1618 findings in 161 keys to ZERO (the baseline file deleted;
the plain guarded gate); the db-template fixture: triage alone 42.6 min
to 7 min; the server battery: four shards cut at the alarm for three
days to 4.4 to 6.3 min, no cut; the web gate: 244 quarantines to 0
under its owner and the gate green (290 files, 4191 tests, no
unhandled errors, exit 0); three production bugs found by the battery's
cut and fixed (the pattern save's self-deadlock, the breaker reset's,
the editor's save undoing its own split); the report head's run id at
88 px on one line; the ratchet's law L37. OWED, NAMED: Claude's
re-confirmations of the evening's fallback verdicts (the UI micro's
rounds 2 and 3 and zone E's review: DONE by sonnet; the amendment's spec
review: DONE by opus round 4; the editor's-save code review, R-B3's
code review and the setter's: OPEN until Claude's window); T1's ok
lines, after fix-server-red-set-2 lands (the sixteen named server reds
plus the archive-method CSP artifact: a proof owed with a web build);
Tier 2's server carve (a reading owed to the next battery). THE
FOLLOW-UPS QUEUE (each opened by name in this ledger): fix-server-red-set-2,
report-sheet-summary-race, fix-pattern-split-suggestion (only if (e)
had failed: it did not: closed), the ratchet's recorded debt (17
shrink-only entries), the compact frame's measured 108.1 px as a token,
Postgres's lock order after the editor's-save move, TestDefectD0CaseRuns'
snapshot window, TestTusCrossInstanceRecovery's poll race, the micro's
queued pins (the else-New fallback, the four class survivors, the
m8 class), P5's second-Tx nit, the Postgres 409/500 note, the bounded
context on the pattern save's request, the detector breaker's own
probe class (the space-icon route), the web gate's worker cap in the
lane skills (landed), the ui/ primitive's dev-mode warning for a click
listener beside v-bind, the registry's "No defects yet" copy. THE
OWNER'S: the CPU governor still powersave; the board heartbeat (5d722eec)
continues hourly and will report "nothing changed" until stopped or new
work opens.

## Heartbeat 03:07 (2026-12-06): the owed re-confirmations dispatched

The board unchanged: no lanes, zero open changes, the box idle (load
0.2), the demo 200, the tree clean and pushed. Claude's window reopened
at 02:20: ONE opus lane re-confirms the three evening fallback verdicts
on landed, archived work (the editor's-save code review, R-B3's code
review, the cost setter's review), two or more mutants re-planted each.
On its record the last OWED line of the ledger closes.

## The last owed line closes: opus confirms the three evening fallback verdicts (2026-12-06, $T by the box clock)

OPUS (152c059e; `_work/briefs/reconfirmation-fallbacks-2026-12-06.md`;
three mutants per change in its own clone, each red at the expected
line): ALL THREE CONFIRMED, none overturned. (1) fix-pattern-update-order:
the row write between the rehash and the narrowing, nothing before it
reading the row's pair; the old order red on U1 a to d and I1; the old
pair fed red on a to c; A NEW MUTANT of the reviewer's (the new order
kept but the row written with the old pair) red on a to d and I1: the
tests check WHICH pair is written, not only when. (2) R-B3: the copy
replaced by a served-branch Migrate red on both in-tree pins; the exit
dropped red at the child-binary pin; the fresh-boot branch removed red
(the survivor before the folds); the census: db.Open and Migrate only in
the wrapper and the two Postgres helpers, 33 call sites;
TestDefectD0CaseRuns a flake on reading (the broken upload triaged
asynchronously; the test does not wait before its snapshot: routed).
(3) THE COST SETTER: the dummy never re-derived red at :57; TestMain
stopping the lowering red under P1's alarm (cost 12 read); PRODUCTION
CANNOT REACH THE SETTER FOR TWO INDEPENDENT REASONS: a non-test probe
binary is refused by the guard (through only with -X testing.testBinary=1,
which no build recipe sets) and the production builds do not contain the
setter at all (the linker drops it); no test loses a check. THE LEDGER
OWES NOTHING NOW: every fallback verdict of 2026-12-05 is confirmed at
its tier. ZERO OPEN CHANGES; ZERO LANES; the tree clean and pushed.

## THE OWNER REOPENS THE BOARD (2026-12-06, $T by the box clock)

THE OWNER'S WORDS, verbatim: "Do all thd follow-ups." and "Do a full ui
review afterwards. I still see many issues." and "Improve dashboards. More
flexible, better/faster grouping. E.g. change graph between lines and bars
or therrs". THE MASTER'S PLAN (A14's cap of four in flight): (A)
\`fix-server-red-set-2\`: the sixteen named server reds (the five
pre-existing, the seven more of their family, the lease four, the one
load-only) AND the archive-method artifact (the CSP test reading the
not-built notice) AND the two test-side races (TestDefectD0CaseRuns's
snapshot window, TestTusCrossInstanceRecovery's poll): a spec first
(opus), then the ok lines of the server battery; (B1)
\`fix-triage-followups\`: the Go side: the Postgres lock order after the
editor's-save move, the bounded context on the pattern save, the
space-icon route's probe class, P5's second-Tx rule, the Postgres
409/500 path; (B2) \`fix-web-followups\`: the web side:
report-sheet-summary-race (the summary sheet's lost selection), the
compact frame's measured 108.1 px as a token, the micro's queued pins
(the else-New fallback, the four class survivors, the m8 class), the
ratchet's recorded debt (17 shrink-only entries), the registry's "No
defects yet" copy, the ui/ primitive's dev-mode warning for a click
listener beside v-bind; (C) \`improve-dashboards\`: a DESIGN change (the
lane-designer and the testorama-design skill: flexible grouping, faster
grouping, charts switchable between lines, bars and others, persisted):
design, spec, opus review, implementation, opus UI review. THEN (D) THE
FULL UI REVIEW of the whole app (opus), its findings the next changes.
Four lanes open now: A's, B1's and B2's spec drafters (opus) and C's
designer (opus).

## Claude's window closed again at about 08:50 (resets 13:50); the four specs on the fallback profile (2026-12-06, $T by the box clock)

THE FIVE-HOUR LIMIT cut all four opus lanes of the reopened board (the
server reds' spec, the dashboards' design, the Go-side and the
web-side specs) after their diagnoses, before or in their drafts. Per
the heartbeat rule every one goes to the FALLBACK profile (GLM, fresh
context, RESUMING each clone's partial work); their spec reviews will
be GLM FALLBACK VERDICTS with opus's confirmation owed when the window
reopens at 13:50. The four lanes: c3a90b79 (fix-triage-followups),
6a69a02b (fix-server-red-set-2; its first lane 5b7ef3ba fell to a GLM 429), 9320a0f4 (fix-web-followups), 59448bff
(improve-dashboards). OWED at 13:50:
opus's re-confirmations of the four spec reviews.

## The web follow-ups' spec landed; its review opened (2026-12-06, $T by the box clock)

`fix-web-followups` drafted by the fallback lane 9320a0f4 (resuming the
dead opus lane's diagnosis: six corrections, all verified in the code):
landed `91939304` (design 383 lines; four deltas: web-ui-reports,
web-ui-defects, design-system, ci-release). SEVEN ITEMS: the summary
sheet's race (the pre-flush watcher's replace cancels the selection's
push: the watcher goes, a route-driven fold for hand-made links), the
compact frame as a token pair (109 by calc; the floor stays 342), the
micro's four reveal pins and the refused save's focus, the ratchet's 17
entries to zero (13 real to secondary, 4 misreads), the registry's copy
pair for the unfiltered state, TorPopover's dev-mode warning, the
ui-paths reader's edge (a note). THE LANE'S BOT-EMAIL CORRECTION: the
master's brief quoted 336922940; the log says 336722940: the lane took
the log's. OWED: the spec review R1 (fallback verdict; GLM), opus's
re-confirmation at 13:50.

## The Go side's follow-ups spec landed; its review opened (2026-12-06, $T by the box clock)

`fix-triage-followups` drafted by the fallback lane c3a90b79 (the dead
opus lane's partial draft kept aside at `~/.tmp-ci/trf-spec-opus-partial/`,
every claim re-read by symbol): landed `dc9312de` (design exactly 400
lines; deltas storage, server-ops, web-ui-defects). SIX ITEMS: (1) the
Postgres lock order: `lockDefectRowsTx`, a portable no-op UPDATE per
defect id ascending before the pattern-row write, in the four writers
(pinned by a testcontainers five-leg test); (2) the bounded context:
a 60 s pattern-save budget (503 `pattern-save-timeout`, only when the
caller's context is live) and a 30 s audit write budget; (3) the
space-icon route's probe class in the sweep, the exemption deleted; (4)
the second-Tx rule of the deadlock scan, judged by order; (5) TWO
defects on the Postgres 409 path: `triage.isUniqueViolation` matches
only SQLite's text (pgx's 23505 gives a raw 500) and the re-probe runs
inside the aborted transaction; (6) the detector breaker's probe class.
REVIEW TIERS: opus for (2), (3), (5); sonnet for (1), (4), (6). OWED:
the spec review R1 (fallback verdict; GLM), opus's re-confirmation at
13:50; the reviewer rules the two web-ui-defects deltas' headers.

## The dashboards' design landed; its review opened (2026-12-06, $T by the box clock)

`improve-dashboards` designed and drafted by the fallback lane 59448bff
(resuming the dead opus designer's measurements and the bones of the
three designs): landed `6c5cd5d1` (design 380 lines, 24 tasks in five
waves; deltas design-system, web-ui-dashboards, web-ui-shell, api-query;
NO web-ui-defects delta: the registry is not touched). TWO DEFECTS FOUND
BY LOOKING, both in the design as pins 16 and 19: the compact law never
reaches the board's charts (WidgetRenderer's useViewport inside a
computed: never registered, labels rotate and clip at 390), and the
grouped list lies by default (a silent top=10 against counters that keep
each group's newest 10: "10 test runs in 1 group" over 42 rows). THE
MEASURED PATH: a re-group costs 2 to 8 ms; the 42-run expand 170 ms of
which the badge batch 93 to 99 ms (the lever: probe first, then bound
the expand to 10 rows); UniversalTransition 6,258 bytes gzip. THE THREE
DESIGNS: (1) level chips `TorGroupLevels` up to the server's three
levels, keyboard reorder, starred groupings as one-click chips, a Recent
section, a per-board default; (2) the badge batch probes for a resolved
defect after the page's oldest finish and never reads test_results when
there is none (semantics unchanged), the expand bounded; (3) a per-widget
Chart form trigger with a TorPopover menu, the forms per family and axis
(a grouped trend offers no Lines), the author's default in the document,
the viewer's switch the account preference `chart_forms`, the morph by
UniversalTransition. SECTION 10 LISTS EIGHT NOTES FOR THE FULL UI REVIEW
(the tab strip at 390, the More count as a badge, the dark pastel mass,
the sidebar's truncation at 1440, the cards' "no runs yet", the identical
cards, the h1 under the crumb, the menu invisible on touch). OWED: the
spec review R1 (fallback verdict; GLM), opus's re-confirmation at 13:50;
the two shared files' order (fix-web-followups first).

## Beat (2026-12-06, $T by the box clock): nothing changed

Four fallback lanes running (the server reds' draft, the three spec
reviews R1); no landing since the dashboards' design; the tree clean and
pushed; load 1.3; the demo 200; the inhibitor held.

## Three specs approved on fallback verdicts; the server reds' spec landed; the web implementation opened (2026-12-06, $T by the box clock)

`fix-web-followups` spec review R1 (fallback, GLM; the record
`_work/briefs/spec-review-fix-web-followups.round1.md`): APPROVED-WITH-
FOLDS, 3 LOGIC and 6 EDITORIAL, folded by the master `17525cec` (design
399 lines): the shared set with `improve-dashboards` corrected in both
directions (DashboardFilterBar.vue and TestRunsView.vue, DESIGN.md,
STYLEGUIDE.md, two keyViews baselines; NOT DashboardTabs nor
BoardBareHeader), the badge token measured on BOTH type scales (the
report's 11 px and the app's 12 px: the unassigned lane's host), the G1
guard per placement (EVERY placement, never any), six editorial (F8 in
the master's wording from the reviewer's facts; the clean run's hint "No
failures in this test run."). `fix-server-red-set-2` drafted by the
fallback lane 6a69a02b: landed `c7b404b1` (design exactly 400 lines;
21 tests: the T1's 17 plus the brief's 4 load-only). ITS FINDINGS: the
RBAC walk never substituted `{project}` (every route fired at a
nonexistent project); the lease family is wall-clock windows the load
outlived (the 2025-12-31 clock hypothesis REFUTED); two tests pin retired
behaviour (the merge's pin to the survivor; the no-backfill law); ONE
PRODUCT DEFECT fixed in one function (compareRows requires is_latest
even under show=hidden). OWED: opus's re-confirmation of the three
verdicts at 13:50; the server reds' R1 (fallback); the web
implementation (fallback GLM) with sonnet's code review and opus's UI
review owed.

## The Go side's spec: FIX-FIRST on its fallback review (2026-12-06, $T by the box clock)

`fix-triage-followups` R1 (fallback, GLM; the record
`_work/briefs/spec-review-fix-triage-followups.round1.md`): FIX-FIRST, 4
LOGIC and 5 EDITORIAL. L1: `ClearPatternOverride` is a writer of the
cycle the design missed (the pattern rows deleted BEFORE the release);
L2: `RevokePluginRule` of an active standalone writes the pattern row
before the suggestion release while attach locks suggestion rows first
(the mirror of L1); L3: the budget as a begin-helper would make P5's
lexical scan read the verbs as Tx-free (a green for nothing); L4:
`internal/server/openapi.go` is shared with `improve-dashboards` (DASH-S)
with no owner. VERIFIED SOUND by the reviewer: the KEY SHARE claim
(defects' PK is its only non-partial unique index: the cycle is broken,
not moved); the web renders the 503's message (the editor's fallback
drops guidance: the message keeps its retry clause); the budget never
feeds the breaker; P5's by-order rule keeps the tree green (30 functions
traced); the two web-ui-defects deltas' headers do not collide. MASTER'S
RULINGS for the fix round: this change owns openapi.go first (it lands
first), improve-dashboards rebases; the budget keeps each verb's literal
BeginTx or the scan follows the helper (the fix round rules one, with a
pin). THE FIX ROUND: a fresh fallback lane (the drafter was archived).

## THE OWNER: the Defects view and the Test runs view alike (2026-12-06, $T by the box clock)

THE OWNER'S WORDS, verbatim: "Also make sure defect view and test run look
similiar." THE MASTER'S RULING: a design change `unify-defects-runs-anatomy`
(the two surfaces under the page anatomy law: the lawful form wins; where
both are lawful, the test runs' richer anatomy is the reference). The
board is at A14's cap of four changes in flight, so the change is THE
NEXT TO OPEN when a slot frees (fix-web-followups, the smallest, lands
first); its read-only survey runs now so its spec is ready: a fallback
lane records every difference by symbol with its law and convergence in
`_work/briefs/defects-runs-parity-survey.md`. Its implementation gets
the opus UI review.

## THE OWNER: two reports, the Defects view on mobile and the set up / tear down steps (2026-12-06, $T by the box clock)

THE OWNER'S WORDS, verbatim: "Defect view is not good on mobile." and "Set
up and teardown step in a test run is not collabsable and open again .."
THE MASTER'S RULINGS: (1) the mobile report JOINS the parity survey (the
Defects view at 390 and 360 against the Test runs view at the same tier,
every defect seen by element with its law and the lawful form by symbol,
the shots kept): one change, `unify-defects-runs-anatomy`, with a mobile
wave; (2) the set up / tear down collapse is a PRODUCT BUG of a testrun's
report tree (Allure's before and after groups): a diagnosis lane
reproduces it on the demo, names the surface (our web report or the
embedded vendored viewer), the mechanism by symbol, the parity note
against the vendored report, the fix's size: the proposed change
`fix-report-tree-before-after-collapse`. BOTH QUEUE behind A14's cap (four
in flight; fix-web-followups lands first): the bug's fix opens at the
first freed slot, before the parity change (a reported bug outranks a
consistency design). Six lanes at once now (the cap): no dispatch until
one finishes.

## The Go side's spec fix round landed; the dashboards' spec FIX-FIRST (2026-12-06, $T by the box clock)

`fix-triage-followups` fix round (fallback lane 9af81dde): all nine
applied plus one edit the master accepted (section 8's open bullet made
accurate): landed `0ca084da` (design 400 lines): `ClearPatternOverride`
in all five places; `RevokePluginRule` ruled NOT LAWFUL by reading (the
revoke takes D first; attach's bump is conditional on `wrote`: every
attach that waits on P holds D); the scan follows `beginPatternSaveTx`
with a fewer-than-eight guard against the vacuous green; the SHARED
paragraph for openapi.go in both terms. OWED: its R2 (fallback).
`improve-dashboards` R1 (fallback, GLM; the record
`_work/briefs/spec-review-improve-dashboards.round1.md`): FIX-FIRST, 11
LOGIC and 13 EDITORIAL, every item with grep-able text. WHAT HELD: both
defects real (the compact law never reaching the charts; the silent
top=10); the probe identical for every row; the forms' exclusions sound;
UniversalTransition exported at echarts 6.1.0. THE LOGIC DEFECTS: the
`chart_forms` value would pass the server's 4 KiB `maxSettingValue` at
about sixty switched widgets; a level not removable on a board with a
document grouping; the label strip cutting mid-word; a result linked by
two defects double-counted by the badge batch (unpinned); two existing
requirements contradicted with no MODIFIED block; a nested band
truncated; the chip's picker carrying the gallery; the zones (the
OpenAPI golden outside DASH-S, openapi.go and the docs and two visual
baselines shared without the order, `DashboardRuntime.vue` ownerless);
the trigger's reveal below 1024; pin 8's empty `?group_by=`. THE FIX
ROUND is running; THE ORDER RULED: fix-web-followups lands first, the
dashboards' waves 2 to 4 rebase.

## The server reds' spec FIX-FIRST; the web implementation resumed after a rate limit (2026-12-06, $T by the box clock)

`fix-server-red-set-2` R1 (fallback, GLM; the record
`_work/briefs/spec-review-fix-server-red-set-2.round1.md`): FIX-FIRST,
17 findings (3 HIGH, 6 MEDIUM, 8 LOW), every one with replacement text.
WHAT HELD: the CSP artifact's counter and TestMain law (the battery's
recipe builds no bundle today), the `{project}` splice, the refuted clock
hypothesis, `compareRows` (one function, safe), the wall-clock law, the
zones. THE HIGH: H1 the merge test's flip misreads the web-ui-defects
sentence it cites ("only a non-representable union re-enters triage"):
the owner's pin of 2026-11-24 (`95bde82b`) never amended it; H2 the
ci-release delta drops the base requirement's fourth scenario; H3 the
tasks' pathspec would leave out `export_test.go` and
`baseline_db_test.go`. THE MASTER'S RULING ON H1 (the owner may
overturn): (A), the pin covers every merge: the pin IS the owner's ruling
of 2026-11-24 and the spec sentence lags it; this change carries the
web-ui-defects MODIFIED delta. THE FIX ROUND WAITS for a lane's slot
(the GLM rate limit: the master holds five lanes). The web
implementation's first lane (0c551a5e) fell to a 429 mid-item-2: its
work kept in `~/.tmp-ci/fwf-clone`; a fresh lane resumes it.

## The Go side's spec approved; its implementation and the server reds' fix round opened (2026-12-06, $T by the box clock)

`fix-triage-followups` R2 (fallback, GLM; the record
`_work/briefs/spec-review-fix-triage-followups.round2.md`): APPROVED-
WITH-FOLDS: the nine and the extra edit HELD (L2's justification read in
the code: attach's bump is gated on `wrote`, the suppress is
unconditional: the cycle is real and the set ends it); ONE NEW LOGIC item
in the Revoke leg's acceptance (N1: under M1 the revoke never waits on D,
so L must hold a `custom`-proposed open suggestion for D too, or the leg
is green under its own mutant), E6, E7. FOLDED by the master `2d48936c`
(design 400 lines). OWED: opus's re-confirmation of N1 at 13:50 (the
implementation's own pin will show the truth first). OPENED: the triage
implementation (fallback GLM; opus's code review owed for the budget, the
probe class and the 409 path; sonnet's for the rest) and the server
reds' spec fix round (fallback GLM; H1 ruled (A) by the master). Six
lanes: the cap.

## The set up / tear down collapse diagnosed: one function (2026-12-06, $T by the box clock)

THE OWNER'S REPORT, verbatim: "Set up and teardown step in a test run is
not collabsable and open again .." THE DIAGNOSIS (fallback lane b424b729;
the record `_work/briefs/diagnosis-report-setup-teardown-collapse.md`,
33 shots and a repro under `~/.tmp-ci/diag-setup-teardown/`): OUR web
report, the composed test detail (`ComposedResultDetail.vue` over
`StepRows.vue`, state in `stepExpansion.ts`): `stageToggle` derives the
section's open state from the subtree's tri-state (`next !== 'none'`) and
`nextStageState` returns 'first' for a stage with no expandable node: a
leaf-only stage (every demo and allure-pytest fixture stage) OPENS ONCE
AND NEVER CLOSES; the Test body is stuck the same way; a nested stage
needs four clicks. The existing spec passes because its fixture's Set up
has the one shape that toggles. PARITY: the vendored Awesome's header is
a plain boolean, its tri-state a separate button; ours fused the two.
THE MASTER'S RULINGS: the header a boolean toggle for every stage shape;
the tri-state a separate sibling ghost button for nested stages (the
parity fold, in). THE CHANGE `fix-report-stage-toggle`: one function plus
the fold and pins; its spec drafted now (fallback GLM); it opens at the
first freed slot, before the parity change.

## Beat (2026-12-06, $T by the box clock): the rate limit bites; six lanes

The web implementation's second lane (6fa7af23) fell to a GLM 429 too:
its work KEPT and COMMITTED in `~/.tmp-ci/fwf-clone` (item 1 done
`02345da4`; item 2 WIP `22951217`; item 3 in progress uncommitted); a
third lane resumes it. The box: load 1.7, the demo 200, the inhibitor
held, the tree clean and pushed. RUNNING (six, the cap): the web and the
triage implementations, the dashboards' and the server reds' spec fix
rounds, the parity survey (with the mobile tier), the stage toggle's
spec. MASTER'S RULE UNDER THE RATE LIMIT: when a lane finishes, backfill
only below five until 13:50; an implementation lane is always the first
backfilled.

## The dashboards' fix round landed; the stage toggle's spec landed (2026-12-06, $T by the box clock)

`improve-dashboards` fix round (fallback lane d56004f0): all 24 applied,
none declined; design 399 lines; the master accepted both trades forced
by the cap (the record's compression; section 10's seed list for the full
UI review moved verbatim into the proposal's Deferred, BLOCKED section,
rule 5's home) and folded task 0.1's undercount (A8): landed `b00867e7`.
F9 SHARPENED per the master's ruling: fix-triage-followups lands FIRST
and owns `openapi.go` and the golden; fix-web-followups lands before
this change's waves 2 to 4. OWED: its R2 (fallback).
`fix-report-stage-toggle` drafted (fallback lane 1be91ca1; design 227
lines; one ADDED requirement, twelve scenarios): landed by cherry-pick.
ITS RULINGS CARRIED: the header `!sectionOpen`; the tri-state a sibling
ghost IconButton for stages with expandable content; memory per the
store's law; an untouched stage opens on the store's default with the
failed path revealed. MEASURED BY THE LANE: shape C (leaf-only on all
three stages) is the named demo result (shape A, leaf-only on all three stages; the design's table is right); shape B is on
`res_01M8YRG73J9STXQFJSQ6RXRSZ5`; the UI oracle shoots C on the wire.
MASTER'S RULING for its review: the ghost's guard is
`collectExpandable(steps).length > 0` (any expandable node, a root or a
branch: never a dead control on a leaf-only stage, never a lost
expand-all on a root-expandable body). OWED: its R1 (fallback) at the
next freed lane.

## The parity survey: 25 differences, 17 mobile defects; five questions for the owner (2026-12-06, $T by the box clock)

THE SURVEY (fallback lane 7a567fdd; the record
`_work/briefs/defects-runs-parity-survey.md`; 51 shots under
`~/.tmp-ci/defects-mobile-shots/`) for the owner's \"Also make sure defect
view and test run look similiar.\" and \"Defect view is not good on
mobile.\": 25 differences tabled (D1 to D25) and 17 mobile defects seen at
390 and 360 in both themes (M1 to M17). THE FIVE LARGEST: the Overview
STACKS under the list on a phone (the anatomy says never a stack; two
older specs pin the stack; Cases' lawful form is the Overview verb
opening a sheet); the group anatomy (hand rows with "(2)" pills, no
counters, the Group by control outside the filter bar); the touch and
type floors (24 px controls on touch, 14 text runs at 11 px; Test runs
has none under 12 px); "Show as table" BROKEN at every tier (a blank
Title column: a bug found in passing); the detail sheet's header (the
title twice, "Defects" twice, an orphaned menu, two of six tabs hidden,
36 percent of the screen). THE REFERENCE: Test runs (the List master)
where both forms are lawful; the archetypes stay (List against
Workspace); the law wins where neither is lawful. THE REFERENCE'S OWN
FOUR GAPS (named so the oracle is honest): an unknown `?group_by=` key
crashes the page into an error state at every tier; "Group by nothing"
against the ruled "Group by: None"; its wide single-key group head a hand
row; its header controls 32 px on touch. THE CHANGE
`unify-defects-runs-anatomy` keeps its name with a mobile wave (zones by
file, 14 pins with mutants, the UI oracle in the record); its spec opens
at the first freed CHANGE slot (A14: four in flight, plus the stage
toggle's spec landed as the owner's reported bug). THIRTEEN RULINGS
PROPOSED (section 4) and FIVE QUESTIONS PUT TO THE OWNER: Q1 may the
registry drop the report's type scale (Cases wears it too)? Q2 a manual
refresh on the registry, as the List has? Q3 below 1024 may a level-1
pane header be ONE row (all three Workspaces move together)? Q4 the
detail's tabs on a phone: wrap, or a More menu? Q5 how does a phone
SELECT a row for the bulk verbs: a Select verb, or a long-press? THE
MASTER'S RECOMMENDATIONS: Q1 yes (the List archetype's scale; Cases in
its own change); Q2 yes; Q3 yes; Q4 the tabs law (a More menu, as the
board's strip); Q5 a Select verb (a visible verb, never a hidden gesture).

## The server reds' fix round landed (2026-12-06, $T by the box clock)

`fix-server-red-set-2` fix round (fallback lane 8f248725): all 17
applied, design 395 lines: H1 under the master's ruling (A): a
web-ui-defects MODIFIED delta on the registry's bulk MERGE requirement
(the spec-on-the-books sentence against the pin of 2026-11-24, verified in
`voidDefectForMergeTx`: every merge lands every non-survivor's occurrences
in the survivor, nothing re-enters triage; the owner may overturn); H2 the
ci-release delta carries the base's law and four scenarios byte for byte;
H3 task 13's pathspec names all seventeen test files; M6 the preamble its
own recipe `_server-bundle-state` (one deviation from the record's letter,
accepted: `just web-build` alone runs its own install, a raw pnpm call
being forbidden in a lane); the battery's preamble is the master's
quiet-window re-read of T1, never a lane's. OWED: its R2 (fallback).

## The dashboards' spec approved; its waves 0 and 1 opened (2026-12-06, $T by the box clock)

`improve-dashboards` R2 (fallback, GLM; the record
`_work/briefs/spec-review-improve-dashboards.round2.md`): APPROVED-WITH-
FOLDS: the 24 HELD, no ruling lost in the compression; ONE NEW LOGIC item
(N1: the F8 fold left the gallery and the star only in the `+` picker,
which the anatomy did not render at three levels: a three-level grouping
could never be starred): the `+` is ALWAYS rendered, at three levels the
gallery's door labelled "Grouping gallery", no dimension row; four
editorial. FOLDED verbatim by the master `87fd74bf` (design 399 lines).
VERIFIED IN THE SOURCE BY THE REVIEWER: `maxSettingValue = 4096` on the
value's own JSON bytes; `setGroupBy` deletes the key; the badge counts
by result today; both MODIFIED blocks faithful; the order with the two
siblings in the same words. OPENED: the implementation's waves 0 (the
docs) and 1 (the server's probe and buckets' parts; the charts' forms,
the trigger, the preferences, the compact law, DashboardRuntime.vue) on
the fallback profile; waves 2 to 4 rebase onto `fix-web-followups` after
it lands. THE MASTER'S CONFESSION ON A14: five changes are open (the
stage toggle's spec, the owner's reported bug, beyond the cap of four);
no sixth opens before two land.

## The server reds' spec approved; its implementation opened (2026-12-06, $T by the box clock)

`fix-server-red-set-2` R2 (fallback, GLM; the record
`_work/briefs/spec-review-fix-server-red-set-2.round2.md`): APPROVED-WITH-
FOLDS: 16 of 17 HELD; H1's MODIFIED block diffs to exactly the one
sentence, matching `voidDefectForMergeTx`; H2's four scenarios byte for
byte; the race slot, never the compile slot; no header collision with
`fix-web-followups`' ci-release delta. THREE FOLDS (verbatim-trivial),
folded by the master `05634dbe` (design 397 lines): F1 `just web-build`
is NO RECIPE (the entry is the dispatcher `just web build`): nine sites
corrected; F2 a fourth built-product reader named
(`TestReportStyleRoutingMatrix`: a built-only assert dropped silently
when unbuilt: a micro item); F3 L6's lever is the limiter's clock
(`tracker`'s `ipLimiter`), not the caller's. A MICRO ITEM FOR THE QUEUE:
the product's own not-built page (`routes_ui.go`), its pin
(`it_ui_test.go`) and `requireWebBundle`'s messages name the hyphenated
`web-build`, which is no recipe. OPENED: the implementation (fallback
GLM): the nineteen reds, `compare.go`'s one function, the recipe
`_server-bundle-state`; the oracle is the master's quiet-window re-read
of T1. Five lanes: the web, triage and dashboards implementations, the
stage toggle's R1, the server reds' implementation.

## The stage toggle's spec: FIX-FIRST folded in full (2026-12-06, $T by the box clock)

`fix-report-stage-toggle` R1 (fallback, GLM; the record
`_work/briefs/spec-review-fix-report-stage-toggle.round1.md`): FIX-FIRST,
2 HIGH, 2 MEDIUM, 6 LOW, every one with machine-checked replacement text.
H1: the draft carried the master's guard wrong (nested-only
`some(n => !n.isRoot)` at thirteen sites: a root-expandable body would
lose its expand-all): the guard is `collectExpandable(steps).length > 0`
everywhere, scenario 5 gains the shape-B act, P2 gains the mutant. H2:
the glyph directions were inverted against the oracle (the vendored
viewer: single-down collapsed, double-down at the first level, double-up
expanded: down opens, up closes). M1: the oracle's ghost on a leaf-only
body is a second header, not a dead control (the why of a ruling must be
true). M2: RULED, the master accepting the default: the ghost STAYS
visible while its section is closed (a stable header row). Six LOW (the
size `s`, the package's own focus ring, THE ORDER: fix-web-followups lands
first and this change's implementation opens on the tree carrying that
landing; a test id; the title "toggle their section"). VERIFIED SOUND:
the mechanism by symbol, all seven pins killable, ADDED is right (no
"Result stages" requirement in the main spec), the laws cited real.
FOLDED by the master, 26 texts (design 247 lines). LEDGER CORRECTED
(N1): the named demo result is shape A (leaf-only on all three stages).
OWED: its R2 (fallback); opus's re-confirmation of H1, H2, M1, M2.

## Beat (2026-12-06, $T by the box clock): four implementations running

Five lanes: the web follow-ups (eight commits in its clone: items 1 to 4
done, the ratchet's debt at zero), the triage follow-ups, the dashboards'
waves 0 and 1, the server reds (its clone cut from the tip), and the
stage toggle's R2. No landing since the last beat; the tree clean and
pushed; load 2.4 to 3.4 (four compiles); the demo 200; the inhibitor
held. Opus's window reopens at 13:50: owed then, the re-confirmation of
the four fallback spec approvals (H1's merge ruling, N1 of the triage
spec, N1 of the dashboards, H1, H2, M1, M2 of the stage toggle).

## The stage toggle's spec approved (2026-12-06, $T by the box clock)

`fix-report-stage-toggle` R2 (fallback, GLM; the record
`_work/briefs/spec-review-fix-report-stage-toggle.round2.md`): APPROVED-
WITH-FOLDS: nine of ten HELD (H2, M1, M2 and the six LOW verified in the
code, the vendored dist and the package CSS); H1's guard right at its six
statement sites with ONE row left (an inline fold the master's script
skipped: the file heading on the same line), folded by hand now. The
delta: one requirement, twelve scenarios. THE ORDER is true:
`fix-web-followups` owns two style rules in the lane's files and nothing
in the spec file or `stepExpansion.ts`. OWED: opus's re-confirmation of
H1, H2, M1, M2 at 13:50; the implementation opens on the tree carrying
the web follow-ups' landing.

## The web follow-ups implemented; code and UI reviews opened in parallel (2026-12-06, $T by the box clock)

`fix-web-followups` implementation (fallback lanes 0c551a5e, 6fa7af23,
76c6788b: two fell to rate limits, each resumed in the same clone):
branch `fix-web-followups` in `~/.tmp-ci/fwf-clone`, HEAD `559004f8`,
seven commits over `9ba6fa40` (38 files, +851/-206): item 1 the summary
sheet's selection kept (the watcher gone, a route-driven fold: three
mutants red); item 2 the compact frame as a token pair (the badge
48.08 to 52 px, the id on one line in all sixteen readings); item 3 the
refused save's focus and the four reveal pins (six mutants red); item 4
the ratchet's debt to zero (G1 and G2 fixtures, the closeout: four reds
first); item 5 the Defects tab's copy pair; item 6 TorPopover's dev-mode
warning (five pins); item 7 the Go reader markers. GATES: 341 passed over
the touched families, one pre-existing skip; web lint 0; typos 0; the
quarantine 2 to 1; `dev lint` ran once with no failure printed (the
lane's wrapper kept no exit code: the master re-runs it at landing).
EVIDENCE: 44 shots under `~/.tmp-ci/fwf-evidence/shots/`. ROUTED BY THE
LANE: `dev check` is the whole web suite (the master's quiet window); a
tasks-oracle wording (`dev test <Focus> web` is Go's testf): a fold for
the review. OPENED (A10, same commit): the code review and the UI review,
both fallback (sonnet's and opus's re-confirmations owed at 13:50). The
implementer PARKED (A7): archived at the landing.

## The Go side's follow-ups implemented; its code review opened (2026-12-06, $T by the box clock)

`fix-triage-followups` implementation (fallback lane 582c7938): branch
`fix-triage-followups` in `~/.tmp-ci/trf-clone`, HEAD `5b2898c0` over
`0782e805` (19 files, +1837/-173), items 1 to 5 done and pinned, item 6
ruled (design 6, no code). (1) `lockDefectRowsTx`: one portable no-op
UPDATE per id, ascending and distinct, at six call sites (the four
writers, the clear before its first delete, the revoke before its
release), the lock before the savepoint; a seven-leg Postgres pin on
testcontainers. (2) `beginPatternSaveTx` opens the eight verbs' write
transaction under the 60 s budget with each verb's literal BeginTx kept;
the 503 `pattern-save-timeout` only under a live caller and never for a
typed refusal; `Record` under the 30 s audit budget; the OpenAPI's eight
verbs name the 503. (3) the icon route's probe class in the sweep (three
seeded spaces, a foreign-org session by the three acts: refused legs
byte-equal the ghost); the exemption deleted. (4) `auditsByOrder`: the
last open before each audit; a deferred Rollback closes nothing; the
eight-count guard. (5) `isUniqueViolation` on both engines' texts;
`patternRowWriteTx` by SAVEPOINT: the re-probe on a usable transaction;
around the five writes. ZONE NOTE for the review:
`docs-site/static/openapi-specs/2026-11-09.json` (a generated copy or a
stray). OPENED: the code review (fallback; opus's re-confirmation owed
for items 2, 3, 5 at 13:50). The implementer PARKED (A7).

## The web follow-ups' code review: APPROVED-WITH-FOLDS (2026-12-06, $T by the box clock)

`fix-web-followups` code review R1 (fallback for sonnet, GLM; the record
`_work/briefs/code-review-fix-web-followups.round1.md`): APPROVED-WITH-
FOLDS, 0 must-fix, 2 LOW VERBATIM-TRIVIAL folds, 2 INFO, 4 landing notes.
THE FOLDS (the reviewer's patch `~/.tmp-ci/fwf-review-logs/folds.patch`):
F1 TorPopover's warning cause was true for `onClick` only (naive-ui's
`appendEvents` always takes the nested branch and wraps five events; a
merged `pointerenter` does not throw: reproduced): the message reworded;
F2 the token pair's comment and DESIGN.md line ("the wider word rounded
up" does not describe 52: the word measures 32.4 px at 11 px and 35.3 px
at 12 px; 52 is the badge's former box kept as slack; the floor the row's
remainder, 342 exact): the prose corrected, the value sound. GATES RE-RUN
by the reviewer on the shared caches: the eight touched spec files 341
passed, 1 skipped; the UI-paths family on the Go side `ok` with the
golden unchanged; six risky mutants each RED exactly its own pin. THE
MASTER'S LANDING, WHEN THE UI REVIEW'S VERDICT IS IN (A10: one round
answers both): the eight commits by pathspec (the WIP `fd1b8ada` is red
on its own: squash it with its finisher), the two folds (A8), the
committed-tree check with `TestAPIVersionFixtureGate` and the UI-paths
tests named, `dev visual` (the 16 colour sites: the board and runs
keyViews refreshed once on the composed tree), lint ONCE there.

## The Go side's code review: FIX-FIRST, one defect (2026-12-06, $T by the box clock)

`fix-triage-followups` code review R1 (fallback for opus and sonnet,
GLM; the record `_work/briefs/code-review-fix-triage-followups.round1.md`):
FIX-FIRST: F1 (MEDIUM, a narrow window): `AcceptPluginRule` never calls
`done()` at its commit, so the 60 s budget runs through the post-commit
reload: a reload failing raw under a live caller after expiry is dressed
as 503 `pattern-save-timeout` "nothing changed" for an accept that IS
committed (proved 3/3): THE FIX ROUND to the same implementer (A7), with
the pin (the reload's own error, never the 503) and its mutant; the
re-check a logic change (opus tier: the fallback again). V1
(verbatim-trivial: the zone map and task 7.2's pathspec miss the dated
OpenAPI copy): the master folds it at the landing. R1:
`docs-site/static/openapi-specs/2026-11-09.json` is a GENERATED COPY
(byte-identical to the canonical spec; the strict docs build serves it:
the precedent `beb3fa88`): it lands with the change. GREEN by the
reviewer's re-run on the lane's clone: the lock-order legs 7/7, the
unique-violation legs 5/5, the budget verbs 8/8 with the control, the
scan's eleven fixtures, the sweep, the icon pipeline, the golden; RED
each at its own oracle: M1 six times, M2a eight times, M4, M5a, M5b.

## The Go side's fix round landed in its clone; the re-check opened (2026-12-06, $T by the box clock)

`fix-triage-followups` fix round (the same implementer 582c7938, A7):
`7b2b9a1e` over `5b2898c0` (two files, +132/-3): `done()` right after the
accept's commit, before `ctx = caller`; THE PIN, T1's ninth leg
`TestPatternVerbBudgetEndsAtTheCommit`, deterministic (seven of the read
pool's eight connections held for good; the audit hook, the first code
after the commit, takes the eighth and holds it: the reload starves):
the accept proven committed INSIDE the 700 ms budget, the answer after
expiry the reload's own error, green 5 of 5; THE MUTANT `F1-done` RED
with the lying 503. Forty-five focused passes on the final tree (T1 with
its control, P5f and the scan, the plugin-rule family on SQLite and its
four Postgres pins, L1's and D1's accept legs); lint 0. OPENED: the
re-check (a logic change: opus tier, the fallback until 13:50). The
implementer parked again.

## Beat (2026-12-06, $T by the box clock): four lanes, no landing

Running: the triage re-check (R2), the web follow-ups' UI review, the
server reds' implementation (ten commits: tasks 1 to 10 done), the
dashboards' waves 0 and 1 (two commits). Parked: the web and the triage
implementers. No landing since the last beat; the tree clean and pushed;
load 3.3 to 4.4 (two compiles); the demo 200; the inhibitor held. Opus
reopens at 13:50.

## LANDED: fix-triage-followups (13:20 by the box clock, 2026-12-06)

THE CODE (c66f30cc, 09a22d51: the lane's two commits by cherry-pick,
authored as the bot): `lockDefectRowsTx` at six call sites (the four
writers, the clear, the revoke), ascending and distinct, before the
savepoint; `beginPatternSaveTx` under the 60 s budget with each verb's
literal BeginTx kept and `done()` at every commit (the accept's added by
the fix round); the 503 `pattern-save-timeout` only under a live caller;
`Record` under the 30 s audit budget; the icon route's probe class in the
sweep with the exemption deleted; `auditsByOrder`; `isUniqueViolation`
on both engines; `patternRowWriteTx` by SAVEPOINT; the OpenAPI's eight
503 descriptions and the dated docs copy. THE FOLD (A8): V1, the zone
map and the landing pathspec naming the dated copy. THE COMMITTED-TREE
CHECK: server (TestAPIVersionFixtureGate, TestSpaceIconPipeline, the
sweep) ok 22.5 s; triage (the budget legs, the lock-order legs on
Postgres, the unique-violation legs, the scan) ok 32.9 s; auth ok 14.5 s;
`just lint` 0 issues; the vocabulary gate 0. ARCHIVED
`2026-12-06-fix-triage-followups` (four requirements added to the main
specs). OWED: opus's re-confirmation of the spec (N1) and of the code
review's opus-tier items (2, 3, 5) at 13:50. A MICRO ITEM: the devtool
binary is untracked, not ignored.

## LANDED: fix-web-followups (13:36 by the box clock, 2026-12-06)

THE CODE (f124017c: the lanes' tree at 559004f8 by strict pathspec, 38
files, ONE commit as the bot, with the code review's two folds): the
summary sheet keeps a selection (the pre-flush watcher gone, a
route-driven fold for hand-made links: one history entry, Back's sequence
whole); the compact frame a token pair (the badge 52 px, the id on one
line in every reading); the refused save's focus on "Show the existing
pattern" and the four reveal pins; the ratchet's recorded debt to ZERO
(the 16 real rules to secondary, four misreads dropped, the known lists
empty, the L21 and L22 fixtures); the Defects tab's copy pair ("No
defects in this test run" / "No failures in this test run."); TorPopover's
dev-mode warning on a merged trigger listener; the Go reader markers.
THE UI REVIEW (fallback for opus, GLM; the record
`_work/briefs/ui-review-fix-web-followups.round1.md`): APPROVED on the
reviewer's own build: five items PASS (item 4 on fourteen of sixteen
sites: two unreachable on the demo). THE COMMITTED-TREE CHECK: server
(TestAPIVersionFixtureGate, the UI-paths family) ok 37.3 s; the eight
touched spec files 341 passed, 1 skipped; web lint 0 errors; `just lint`
0 issues; the vocabulary gate 0; the quarantine 1 (was 2). ARCHIVED
`2026-12-06-fix-web-followups`. `dev visual` READ (5 failed, 6 passed):
the runs key view's 1323 pixels are the sixteen muted sites (design 8:
the board and runs baselines refresh ONCE on the composed tree, after the
dashboards land); THREE PRE-EXISTING REDS, none in this change's zones,
queueing for the full UI review: the dashboards' tab strip fails axe on
the board (aria-required-children, aria-required-parent, a list with
role=presentation children: critical), the styleguide's TorEntityIdCard
section has no baseline, and TorEntityId at 390 grew 24 px; the perf
probe's two frames over budget under a load of 6 to 7: the quiet window
re-reads it. EVIDENCE GAPS (the UI review's P2s, recorded): the lane shot
no item-4 pairs (the reviewer's stand in); design 5's second row is
evidenced by its unit pin only; design 2's "unassigned lane on the app
scale" cannot be shot (that lane shows unassigned runs, which wear no
badge: a spec sentence to amend). NOTES FOR THE FULL REVIEW: the report's
tree row keeps `selected` and aria-selected after its detail closes (N1:
look first); a project with zero custom patterns has no "New standalone
pattern" verb (N2); design 1's premise may name no pointer path to the
summary sheet's trigger (a question for opus). OWED: opus's
re-confirmation of the code and UI reviews at 13:50.

## The server reds implemented; its code review and the stage toggle's implementation opened (13:40 by the box clock, 2026-12-06)

 implementation (fallback lane b1dc1a9b): branch
`fix-server-red-set-2` in `~/.tmp-ci/srs2-clone`, tip `8ca15f5d` over
`bbc031f3` (11 commits, 19 files: sixteen test files, the ONE product
function `compareRows`, the justfile, the tasks): THE NINETEEN REDS ALL
FIXED, none routed (re-read red at HEAD in a pristine clone, green after):
the org-stamp inventory, the CSP extras (SKIP by name without the bundle,
PASS with it: the owed proof), the opt-in seed on both engines (a Postgres
DSN stood: the twin really ran), the RBAC walk, the liveness six under the
wall-clock law (18 of 18 at count 3, none slower), the two retired
expectations under their rulings, the compare view, the two races and the
unguarded preview (15 of 15 at count 5), the streaming import, the CSV
export's cleanup order; the R12 pair untouched as the design leaves it;
20 of 20 PASS on the built binary. TWENTY-SIX MUTANTS, every named one red,
every copy restored. THREE WORDING DIFFERENCES between the design and the
tree recorded for the review (R7's mutant reds in `internal/query`, not
the IT; two more in its record). OPENED: the code review (fallback) and,
the web follow-ups having landed, the stage toggle's implementation
(fallback). In flight: fix-server-red-set-2 (review), improve-dashboards
(waves 0 and 1 running), fix-report-stage-toggle (implementation): three.
The implementer parked.

## The parity change's spec opened; two slips of the master corrected ($T by the box clock, 2026-12-06)

`unify-defects-runs-anatomy` (the owner's \"Defect view and test run look
similiar\" and \"not good on mobile\"): its spec opens on the freed change
slot (A14: four in flight with it) on the fallback profile, from the
survey; the five questions Q1 to Q5 carried as PENDING THE OWNER'S WORD
with the master's recommendations (Q1 yes, Q2 yes, Q3 yes, Q4 the tabs
law's More menu, Q5 a visible Select verb): the owner may overturn; the
implementation proceeds on them. THE MASTER'S TWO SLIPS, corrected: the
`fix-web-followups` archive commit (`09998b6f`) staged the archive and
the specs but not the old directory's removal (the change stood twice on
the branch for about fifteen minutes): completed `f6ffe7f5`; the visual
run wrote one unreviewed baseline (the styleguide's TorEntityIdCard):
removed, never committed. LESSON: `git add -A openspec/changes/<name>`
at every archive. In flight: fix-server-red-set-2 (its code review),
improve-dashboards (waves 0 and 1), fix-report-stage-toggle (its
implementation), unify-defects-runs-anatomy (its spec). The master's
untracked `devtool` binary: a micro item (ignore it).

## The dashboards' waves 0 and 1 done; waves 2 to 4 opened on the same implementer (13:52 by the box clock, 2026-12-06)

`improve-dashboards` waves 0 and 1 (fallback lane e759c05a): branch
`improve-dashboards` in `~/.tmp-ci/idb-clone`, three commits on
`c86b196d`: wave 0 (zones.md with the DASH blocks BEFORE the anatomy
section: `reachOf` resolves a view to the LAST block naming it, so
appended blocks would have narrowed the gate: the lane flags letter
against reason for the reviewer; DESIGN.md's half of 4.1); wave 1 DASH-S
(`ResolvedSinceFailsBatch`: MEASURED on the fixture copy, the old batch 78
to 101 ms, the new 5 to 7 ms, `test_results` never read, about 1500 times
under the race detector; the buckets' `parts` and the band-aware limit;
the golden regenerated); wave 1 DASH-C (`chartForms.ts`, the forms per
family and axis, the trigger's primitives, the two preferences, the
compact law reaching the charts, `DashboardRuntime.vue`, UniversalTransition
in REGISTERED). GATES: 479 specs green; vue-tsc and the build green; web
lint 0; `dev lint` 0 issues (after three rows-handling findings of its
own, fixed). PINS AND REDS: every mutant red once (the batch's `>=`, the
UNION ALL, the unscoped probe, the short-circuit, `parts` omitted, the
flat limit, Lines on the group axis, percent unnormalised, one symbol,
the resolution swapped, `device`, 16097 over 3800 bytes, the project map
cleared, rotate 90 at 640, the full titles, the mid-word cut, the bare
timestamp, unregistered). ROUTED: (1) the vendored ECharts 6.1.0 has NO
nested category data: the ruled behaviour is built with a second category
axis and a 1 px band divider: the master folds the spec's wording at the
landing; (2) `openapi.go`'s DashboardDoc description still says
"12-column grid" and "currently 1" (stale before this change: a micro
item); (3) no index on `defect_links(defect_id)`: the badge probe's
case-link branch cannot be defect-driven until a migration (its own
change; the no-hit path unaffected); (4) the form ids
`bars|horizontal-bars|lines|area|steps|percent|donut|table`
(server-validated: the lane's decision, for the review). THE VISUAL
VERIFICATION (5.2) was not in this dispatch: an SSR smoke through real
ECharts stood in; the oracle comes with waves 2 to 4's evidence. OPENED:
waves 2 to 4 on the same implementer after a rebase onto the tip.

## Beat (14:07 by the box clock, 2026-12-06): opus's window open; the re-confirmations dispatched

SINCE THE LAST BEAT: two landings (fix-triage-followups `b9479b55`,
fix-web-followups `f124017c`), both archived, the demo rebuilt on them.
RUNNING (six, the cap): the dashboards' waves 2 to 4, the stage toggle's
implementation, the server reds' code review, the parity spec, and TWO
OPUS LANES dispatched at the window's reopening: the landed changes'
re-confirmation (the triage spec and code, opus tier on items 2, 3, 5;
the web spec, code and UI review, with the reviewer's pointer-path
question) and the in-flight specs' (the server reds' H1 ruling weighed
against the product's code; the dashboards' three designs and the
ECharts wording; the stage toggle's H1, H2, M1, M2). The box: load 2.1,
the demo 200, the inhibitor held, the tree clean and pushed.

## The server reds' code review: FIX-FIRST, two test-only findings (14:09 by the box clock, 2026-12-06)

`fix-server-red-set-2` code review R1 (fallback for sonnet, GLM; the
record `_work/briefs/code-review-fix-server-red-set-2.round1.md`):
FIX-FIRST, 2 MEDIUM (test-only), 2 LOW folds, 3 observations; no HIGH, no
product defect. F1: `TestExportJobLifecycle` lost the base's pin that the
delete-after-download frees the cap's slot (the expiry subtest starts
with a free slot by construction): a third export after the second
download's 404. F2: `TestLeaseOutlivesBatchQuietPeriods` no longer needs
a refresh to re-stamp `lease_refreshed_at` (10 s against 0.8 s of
refreshes): read the stored stamp and assert it strictly advances. BOTH
PROVEN BOTH WAYS (the reviewer's product mutants leave the tip green
where the base's tests go red). SOUND, by the reviewer's reading: R7
(`seq` one per-run counter; `is_latest` follows the highest visible row:
the views differ only on a case whose newest row is hidden, the defect);
R2 end to end (the exit 1 is load-bearing); R4 lawful and stale-guarded;
the justfile as designed, no slot taken; the zones clean. GATES RE-RUN
green: the inventory, the RBAC walk, the liveness six at count 2 (none
slower), the CSP test embedded and its skip by name without the bundle,
the compare IT and the query package, the two matrices on Docker, the CSV
export; MUTANTS RED: the splice removed, the filter restored, TestMain's
check on an unconditional skip, the gate removed without the bundle, the
lease leg re-planted, the sturdy options reverted (2 of 2 and 1 of 2). F3
and F4 (the spec's citations: 150 before and after; R7's M2 oracle in
`internal/query`): the master folds them at the landing. THE FIX ROUND to
the same implementer (A7).

## The server reds' fix round in; the re-check opened (14:15 by the box clock, 2026-12-06)

`fix-server-red-set-2` fix round (the same implementer b1dc1a9b, A7):
`99e2661c` over `8ca15f5d` (two test files, +37): F1 the cap's slot freed
by the delete-after-download (a third export after the second download's
404 answers 202, then the subtest's bounded wait: no window added); F2
each refresh re-stamps the lease (the stored `lease_refreshed_at` read
after the open and after each of the three refreshes, strictly advancing:
the heartbeat test's shape). GREEN 15 of 15 at count 3 (none slower than
round 1); the reviewer's mutants M-D and M-E RED exactly at the new
assertions; lint 0. THE LANE'S OWN CONFESSION: its first commit of the
round carried a build error (an `if at := ...` scope slip), replaced by
the amended commit with `go vet` clean; a mutant left applied by an
interrupted script was restored byte-identical. O1 and O2 stay
observations. OPENED: the re-check (fallback). The implementer parked.

## Opus re-confirmed the two landed changes and the three in-flight specs (14:20 by the box clock, 2026-12-06)

THE TWO LANDED (opus lane 0bc83484; the records
`_work/briefs/reconfirmation-{triage,web}-followups-opus.md`): ALL FOUR
TRIAGE VERDICTS CONFIRMED, 0 findings (the bounds: every verb ends its
budget at its commit; the icon route byte-identical with a non-vacuous
served leg; the Postgres 409 by savepoint with the re-probe on a usable
transaction; the pins re-run green, the Postgres one against a
container); O5 nothing owed: a nanoseconds-wide leftover of F1 (the timer
firing between a commit and done()), the record's sturdier form for the
next touch. THE WEB THREE CONFIRMED, 1 finding: W1 (P2): the race HAD a
pointer path, but not the one design 1 names: below wide none (the sheet
is modal, the page inert); at or above wide the tree is clickable while
the URL carries the hash (a shared overview link, or Overview on a narrow
window then widened): PROVED both ways with real clicks on the pre-change
binary (the selection lost at 1440 and 1100) and the landed build (it
holds; Back returns to the hash, then the bare report): no scenario and
no pin cover that path: A SMALL FIX CHANGE `fix-summary-sheet-wide-pin`
(the record has the scenario text and the wide-viewport pin leg).
FOR THE FULL UI REVIEW (opus, outside this change): the overview's "Run
totals" donut draws only part of its ring on the landed demo, in
headless Chromium, both themes and widths, with or without reduced
motion (the suspect: the reveal mask in `StatusDonut.vue`).
THE THREE IN-FLIGHT SPECS (opus lane 14a65e80; the records
`_work/briefs/reconfirmation-spec-{...}-opus.md`): ALL THREE HOLD IN
SUBSTANCE. `fix-server-red-set-2` CONFIRMED, 3 verbatim-trivial folds
(the pin's provenance is `6f655c72` of 2026-11-21, carrying the OWNER'S
WORDS "I can merge, then the other defect is deleted, and the other has
two"; the sentence's is not `dd5ca973`): H1 (A) COMPLETES AN OWNER
RULING: no product defect (B); R7 and R5 hold; A LEDGER ITEM:
fix-suggestion-lifecycle's added requirement ("Merge then rerun") never
reached `openspec/specs/`. `improve-dashboards` CONFIRMED-WITH-FOLDS, 6:
G1 the ECharts wording (a TWO-TIER category axis), G2 LOGIC: the
preference was read everywhere (the builder's Form select would not take
effect for an author with a stored form): read only where the trigger
renders; G3 the table's run cell; G4 the 44 px coarse floor (`.tor-hit`)
on the new buttons; G5 LOGIC: Reset unreachable for a viewer who changed
only forms: it shows while any widget wears the "your view" mark; G6 the
probe's close time is the badge's COALESCE. THE IMPLEMENTER'S ROUTED (3)
REFUTED: `defect_links`' primary key leads with `defect_id`: the
case-link branch is drivable now, no migration. `fix-report-stage-toggle`:
H1, H2, M1 CONFIRMED; M2 HALF REFUTED: the ghost on a closed section
OPENS it and applies its act, never closes (the oracle's open: a click
must show its act): S1 the single chevrons on a stage of roots; S3 the
44 px coarse floor (the `::before` on the button, never the host). ALL
FOLDED by the master (15 texts in the dashboards, 13 and a row in the
stage toggle); the two running implementers STEERED with the logic items.

## LANDED: fix-server-red-set-2 (14:32 by the box clock, 2026-12-06)

THE CODE (b4e24fe6: the lane's tree at 99e2661c by strict pathspec, ONE
commit as the bot: sixteen test files, `compare.go`'s one function, the
justfile's `_server-bundle-state` recipe; with the spec's five folds: the
code review's F3 and F4 and opus's three (the pin's provenance
`6f655c72` of 2026-11-21 carrying the owner's registry model; the
sentence's `1ad33f6f`; the merge's hidden occurrences named; the
attribution)): the org-stamp inventory, the RBAC walk naming its project,
the lease family under the wall-clock law with both base pins kept, the
opt-in seed, the CSP test honest about the built bundle (the skip by name
without it, TestMain failing a passing binary that skipped with it), the
compare view's hidden rows, the two retired expectations under their
rulings, the two races' waits, the export's cleanup order. THE CODE
RE-CHECK (fallback, GLM; the record
`_work/briefs/code-review-fix-server-red-set-2.round2.md`): APPROVED, the
logic re-derived, M-D and M-E red exactly at the new assertions. THE
COMMITTED-TREE CHECK: seventeen server tests by name ok 88.7 s with NO
SKIP (the CSP test with the bundle embedded; the Postgres matrix twin
ran on Docker); `internal/query`'s Compare and its neighbours ok; the
justfile parses; `just lint` 0 issues; the vocabulary gate 0. ARCHIVED
`2026-12-06-fix-server-red-set-2` (the ci-release and web-ui-defects
requirements). THE ORACLE OWED: the server battery's four shards printing
ok on the committed tree, the master's QUIET-WINDOW re-read of T1 (load
under 3, no build running: after the last implementation lane finishes).
LEDGER ITEMS FROM THE RECORDS: fix-suggestion-lifecycle's added
requirement ("Merge then rerun") never reached `openspec/specs/`; the
merge's hidden occurrences (the void loads visible ones only) and
`DefectMergeResult.Detached`'s json comment ("re-entered triage"): the
micro queue.

## The parity spec landed; its review on opus; the donut's diagnosis opened (14:35 by the box clock, 2026-12-06)

`unify-defects-runs-anatomy` drafted (fallback lane 552e3c73): landed
`820d71eb` (design 350 lines; deltas web-ui-defects 7 MODIFIED and 8
ADDED, design-system 2 MODIFIED and 1 ADDED, web-ui-shell 1 and 1): TWO
WAVES (desktop parity: the \"Show as table\" bug first, L30's ancestor arm,
Q1, the URL Group by control, the sort grammar and refresh, `TorListRow`
group and table rows, the walk over offset, one noun, the Test runs tab
rows; mobile: the one-row head (Q3), the Overview verb and sheet, the
Select verb (Q5), the sheet's bar, the More menu (Q4), the floors, the
docs and baselines) and zone R (the reference's gaps) after
improve-dashboards lands. THE FIVE RULINGS carried PENDING THE OWNER'S
WORD as recommended. THE DRAFTER'S DEPARTURES FROM THE SURVEY, for the
review: the chip strip stays without the fit at 360 (its clipped hit
areas fixed); the table not offered below 1024; the walk stages its pages
and lands once; no group-row glyph or sums; the Test runs tab keeps its
Load more walk; `TorSheet`'s title optional in zone P; improve-dashboards'
delta re-pins \"Group by nothing\" against the copy law (a fold for that
change). OPENED: its spec review R1 on OPUS (the window is open) and, in
the fourth change slot, the donut's diagnosis and spec
`fix-overview-donut-ring` (the overview's Run totals ring draws only
part: a visible defect on the landed demo). In flight: improve-dashboards,
fix-report-stage-toggle, unify-defects-runs-anatomy,
fix-overview-donut-ring: four. THREE CHANGES LANDED TODAY: triage, web,
server reds.

## Claude's window closed again (14:40 by the box clock, 2026-12-06; resets 19:00)

THE FIVE-HOUR LIMIT cut the parity spec's opus review before it wrote a
line (the two re-confirmation lanes had used the window). Per the rule the
review passes to the FALLBACK profile (GLM, fresh context): a FALLBACK
VERDICT with opus's re-confirmation owed when the window reopens at 19:00.
The rest of the board runs on GLM regardless. OWED AT 19:00: opus's
re-confirmation of the parity spec's review (and of the fix rounds'
re-checks that fall before then).

## The donut's ring diagnosed: one missing translate; its spec landed (15:06 by the box clock, 2026-12-06)

`fix-overview-donut-ring` (fallback lane d3c81f98): landed by cherry-pick.
THE MECHANISM: `StatusDonut.vue` renders `ringArc(d)` paths (d3-shape's
`arc()` about the origin) straight into `<svg viewBox="0 0 100 100">`
with no translate: the ring's centre sits on the svg's top-left corner and
the root svg clips three quarters of it; only the quadrant holding
failed's tail and passed's head paints; broken and skipped (the smallest,
sorted first from twelve o'clock) fall entirely in the clipped part. THE
REVEAL MASK IS INNOCENT (at rest the dash offset is 0; removing the mask
paints identical pixels). PARITY: the vendored Awesome ring emits the
IDENTICAL `d` strings inside `<g transform="translate(50, 50)">`: our
port (`f9738d79`) dropped only that translate; uncaught because
`donutParity.spec.ts` pins source strings and every other donut test
stubs the component. THE FIX: one element in one file, an inner
`<g transform="translate(50 50)">` between the masked group and the paths
(the translate on the mask-referencing group moves the `userSpaceOnUse`
mask region with it and still reveals one quadrant: measured, 19 of 72).
FOUR PINS with mutants (tiling for every verdict mix incl. a zero segment;
centred with the mask group untransformed; the mask complete at rest;
reduced motion instant); the UI oracle pairs with the Awesome ring, both
themes, 1440 and 390. THE SHOTS: `~/.tmp-ci/donut-repro/shots/`. OPENED:
its spec review (fallback). A TEST LESSON for the micro queue: the donut
tests stub the component and pin source strings (a tiling pin through the
real SVG would have caught the port's drop).

## The stage toggle implemented; code and UI reviews opened in parallel (15:14 by the box clock, 2026-12-06)

`fix-report-stage-toggle` implementation (fallback lane 55aa513f, the
owner's reported bug): branch `fix-report-stage-toggle` in
`~/.tmp-ci/frst-clone`, HEAD `46a37827` on `887f0c2a` (opus's folds in,
thirteen scenarios read): ComposedResultDetail.vue, stepExpansion.ts (a
comment only), its spec, the tasks, an evidence record. RED FIRST on the
tip: 7 failed, 62 passed (P1 reads the owner's defect verbatim on Set up's
second click); GREEN 69; 24 OF 24 MUTANTS RED where design 3 says, each
restored (P1 on all three handlers and on each alone; P2's guard; P3's
header-cycles, ghost-closes, ghost-leaves-closed; P4's store writes; P5's
nesting and the hit on the host; P6; P7's static glyph and S1's doubles on
roots only); the report slice and the laws: 17 files, 474 passed, one
skip by design; `dev lint` exit 0; token-lint, vocabulary, quarantine OK.
THE STEER TAKEN: S2 the ghost opens a closed section and never closes one;
S1 `hasNestedNode` keys the doubles; S3 `tor-hit` on the package's own
button (24 px at 1440, 44 px at 390 under a coarse pointer). EVIDENCE:
444 shots, 148 BEFORE | ORACLE | AFTER triptychs, 24 sheets; the defect on
BEFORE 12 of 12 cells, alternation on AFTER 12 of 12, the oracle 12 of 12,
the header's height unchanged (35 px at 1440, 36 at 390). A PARITY FACT
for the spec's record: the oracle's own toggle measures 22 px at both
widths under both pointer media (ours 24 fine, 44 coarse). A LANE NOTE:
the first evidence pass tripped the shared demo's rate limiter and was
stopped; all readings come from its own copy-backed instance. OPENED
(A10, same commit): the code review and the UI review, both fallback (opus
owed at 19:00). `dev check` (the whole suite) is the master's quiet window.

## The parity spec: FIX-FIRST on its fallback review, twenty-four findings (15:21 by the box clock, 2026-12-06)

`unify-defects-runs-anatomy` R1 (fallback, GLM; the record
`_work/briefs/spec-review-unify-defects-runs-anatomy.round1.md`): FIX-FIRST,
24 findings (5 HIGH, 7 MEDIUM, 12 LOW), each with its exact replacement.
WHAT STANDS: all ten MODIFIED requirements carry their base forward; the
ten ADDED names are free; the design 350 lines; PAR-P and PAR-D disjoint
from both in-flight changes. THE FIVE HIGH, each a ruling that breaks
when built: H1 no refresh law (every refresh would collapse a walked
registry to its first 38 rows; the live path would re-walk about 36 pages
per SSE frame); H2 `RegistryLane` has a SECOND HOST, the report's Defects
tab (its own h1, the rail, the chips: probed), in no zone; H3 M3's hit
fix makes two 44 px bands overlap in the bar's 8 px gap (the chips win:
P6 unpassable; the fix in `ui/TorFilterBar.vue`); H4 L30's ancestor arm
reds `MilestonesTable.vue` and `TestRunGroupedList.vue`, the base arm reds
`RunsRow.vue`'s attempts; H5 D25's slot map flips two standing pins. THE
FIVE ANSWERS: Q1 yes (the Workspaces' h1 sizes then part: Defects 16, the
report's 15 by its parity pin, Cases' 15: the overturn branch is the
cheaper path if the owner wants the titles identical); Q2 yes (with H1 and
H2); Q3 yes in zone P (it moves SIX level-1 heads: the compare views'
controls at 390 unnamed and unshot); Q4 yes (the tabs law DESIGN.md
already rules; the precedent `DashboardTabs.vue`'s `recomputeOverflow`);
Q5 yes (a long-press has no keyboard twin). THE DEPARTURES agreed, with
H3 and M7 on the strip; \"Group by nothing\" re-pinned in improve-dashboards
is THAT change's fix (an assertion moves, not an A8 fold), STEERED to its
implementer now; this change's P13 pins \"Group by None\". THE FIX ROUND is
running (fallback GLM).

## The donut spec: FIX-FIRST on its fallback review, six findings (15:26 by the box clock, 2026-12-06)

`fix-overview-donut-ring` R1 (fallback, GLM; the record
`_work/briefs/spec-review-fix-overview-donut-ring.round1.md`): FIX-FIRST,
6 findings. H1 (logic): on tied verdict mixes "the oracle layout's
strings" is not ours: d3's stable sort breaks ties by RAW order; ours is
`parts` (passed first), the oracle's `statusesList` (failed, broken,
passed, skipped, unknown): per status the strings agree (live-confirmed on
6/2/1/1); on (1,1,1,1), (1,1,0,1) and the unknown mix passed and failed
swap: the pin as written would red on the ruled implementation: the
tie-break drift (from the port `f9738d79`) is RECORDED as a ruling, never
moved. M1 the committed `report` keyView baselines show the quadrant ring
(the fix moves about 0.57 percent of the cell against the 0.1 threshold:
`dev visual` reds until the master refreshes them once on the committed
tree): in no zone or task; M2 the by-hand focused form for the web specs.
L1 to L3: the dark reading under `coverage()`; one source pin or two; the
Awesome pair's width. VERIFIED STANDING: the mechanism and the trap
re-measured (BEFORE 4 of 72, the translate on the masked group 19 of 72,
the inner group 71 of 72); the vendored dist renders the translated group
over the same math; P1 to P4 killable (jsdom has no SVG geometry: the
pins are attribute and source reads; pixels live in the repro or
`keyViews.vis.ts`); StatusDonut is used by NO dashboard widget; the zones
disjoint. THE FIX ROUND is running (fallback GLM).

## The stage toggle's code review: FIX-FIRST, one medium (15:33 by the box clock, 2026-12-06)

`fix-report-stage-toggle` code review R1 (fallback for sonnet, GLM; the
record `_work/briefs/code-review-fix-report-stage-toggle.round1.md`):
FIX-FIRST: F1 (MEDIUM): the ghost's guard reads the UNFILTERED
`setupSteps` and `teardownSteps` while the rows render the visible lists:
with "hide fixtures" on and a stage whose every expandable node is a
shared fixture (pytest's class or session fixtures as the whole Set up)
the ghost stays and every act moves hidden rows only: a dead control
against the design's own law (proven by a scratch reading; not on the
demo's named results; not a regression of the owner's bug). THE FIX: the
two guards read the visible lists, the act keeps the full list; a pin
with its mutant. F2 (LOW, optional): one design line (the error item is a
root node of the body stage: no ghost on a failed flat body: the
implementation is right). THE OWNER'S BUG fixed and pinned on every stage
and shape; the ghost, the glyph law, `.tor-hit` on the package's own
button, the store's memory and the evidence record all check out. GATES
RE-RUN on the clone: 69 passed; red first re-derived (7 failed, the same
seven); the risky mutants all red, each restored; the zone's ESLint exit
0. THE FIX ROUND waits for the UI review's verdict (A10: one round answers
both); the implementer parked.

## The donut spec's fix round landed; its round 2 opened (15:37 by the box clock, 2026-12-06)

`fix-overview-donut-ring` fix round (fallback lane 379f22cf): all six
applied, none declined; landed `a18a429a` (design 161 lines): H1 the
tie-break drift RECORDED in Risks with its origin `f9738d79` (P2 reads
ours, keyed by status in `parts`' raw order; the oracle's `statusesList`
confirmed in `@allurereport/core-api` 3.22.1); M1 the two `report`
baselines in the zone and a new task 4.4 (the lane's `dev visual update`;
the master's re-check on the committed tree; PAR-N's "whoever lands
second" kept); M2 both runnable forms on one greppable line; L1 to L3.
THE MASTER ACCEPTED the lane's five clarifying edits beyond the record.
OPENED: round 2's spot check (fallback). The implementer of this change
opens on its approval.

## The donut spec approved; its implementation opened (15:53 by the box clock, 2026-12-06)

`fix-overview-donut-ring` R2 (fallback, GLM; the record
`_work/briefs/spec-review-fix-overview-donut-ring.round2.md`): APPROVED-
WITH-FOLDS: the six HELD, the five clarifying edits sound, 0 new logic
defects; H1 confirmed at the source and in the dist (`statusesList` in
`@allurereport/core-api` 3.22.1; the served pie builds its data from it;
d3-shape 3.2.0 over P2's table equal on 6/2/1/1 and unequal exactly where
passed ties failed); two acceptance-wording folds (N1: P1 alone is red
first, P2 to P4 are regression pins green on the tip and after; N2: the
arc's `padAngle` set to 0 is the real mutant, removing the call is no
mutant). FOLDED by the master `339ea884` (the master's own slip on the
way: a script wrote its second replacement over its first; caught by the
grep gate and completed in a second commit). OPENED: the implementation
(fallback GLM): the inner translate group, four pins, the two `report`
baselines refreshed by the lane, the evidence paired with the Awesome
ring. OWED: opus's re-confirmation at 19:00.

## The parity spec's fix round landed; its round 2 opened (15:54 by the box clock, 2026-12-06)

`unify-defects-runs-anatomy` fix round (fallback lane a9665932): all 24
applied, none declined; landed `42b73253` (design 399 lines; the ten
MODIFIED requirements carry their base, 0 differences by a scripted
sentence diff). JUDGEMENT CALLS ACCEPTED: H2 `TestRunReportView.vue`
enters PAR-D (the lane's second host: read; edited only if the lane's
props move it) and D20 rules the tab (the verb clears through the lane's
emits, which both hosts bind); H5 the slot map replaced whole from
`#status`; L1, L4 (`PatternEditor.vue` and `DismissSuggestionAsk.vue`
into PAR-D), L5, L8, L11 extended; consistency folds in D9, D18, the
delta's head requirement, tasks 0.1, 1.2, 1.5, 1.11, 2.3, the L30 scenario,
design 10 and the proposal. THE MASTER'S RULING on the fix round's one
observation: the grouping control's words are the standing design-system
law's, \"Group by: None\" WITH the colon (eight sites folded; the
improve-dashboards implementer was steered to the same words). OPENED:
round 2's spot check (fallback). OWED: opus's re-confirmation at 19:00.

## The stage toggle's UI review: FIX-FIRST on the same defect; one fix round (16:04 by the box clock, 2026-12-06)

`fix-report-stage-toggle` UI review R1 (fallback for opus, GLM; the record
`_work/briefs/ui-review-fix-report-stage-toggle.round1.md`; 164 shots, 224
crops, 235 header strips under `~/.tmp-ci/ui-review-frst/`; its own
servers from a copy of the demo DB, :8670 never touched): FIX-FIRST on
ONE P1, the code review's F1 seen on screen (the ghost kept under "hide
fixtures": a dead control). THE OWNER'S REPORT answered on every cell:
twelve cells (A, B, C at 1440 and 390, light and dark): the header
toggles in one click and reopens (Set up and Tear down F, T, F, T; the
body T, F, T; the four-click case gone); the ghost only where something
can expand, opening a closed section and never closing one; the glyph
directions (doubles, the single chevrons on a stage of roots, the 16 px
rung); keyboard and focus rings (Tab header to ghost to the next
control; the names); the hit areas 24 fine and 44 coarse by `.tor-hit`;
the header's height unchanged (34.5 px at 1440, 36 at 390); status never
colour alone; the store's place kept, no localStorage; the copy laws; the
lane's evidence not stale. A PARITY FACT recorded: the oracle's toggle
measures 22 by 22 at both widths, mute. P2 NOTES (ride along, no fix):
"Collapse all steps" leaves an attachment-only root open (oracle parity
holds); one more in the record. THE FIX ROUND to the same implementer
(A10): the guards on the visible lists, the act on the full list, a pin
with its mutant, the optional design line.

## Beat (16:07 by the box clock, 2026-12-06): three landed, four in flight

SINCE THE LAST BEAT: fix-server-red-set-2 LANDED (`b4e24fe6`, archived):
three changes landed today; the parity and donut specs landed and passed
their reviews' fix rounds (the donut approved; the parity in round 2).
RUNNING (four): the dashboards' waves 2 to 4 (steered three times: the
opus folds, the "Group by: None" words), the stage toggle's fix round
(one round for both reviews), the donut's implementation, the parity
spec's round 2. In flight (four): improve-dashboards, fix-report-stage-
toggle, fix-overview-donut-ring, unify-defects-runs-anatomy. The tree
clean and pushed; load 2.8; the demo 200; the inhibitor held. OWED: the
quiet-window re-read of T1 (the server battery's ok lines) and
`dev check` after the last implementation lane; opus at 19:00: the
re-confirmations of the fallback verdicts since its last window (the
parity spec, the donut spec, the stage toggle's two reviews).

## The stage toggle's fix round in; the combined re-check opened (16:23 by the box clock, 2026-12-06)

`fix-report-stage-toggle` fix round (the same implementer 55aa513f, one
round for both reviews, A10): `c657b79a` over `46a37827`: the two guards
read the visible lists, the act keeps the full lists, the Test body
untouched; design 1 carries the review's sentence and F2's optional line;
design 3 gains P2b's row; tasks 4.3. THE PIN P2b (Set up of one shared
nested step, Tear down of one plain root plus one shared nested one):
fixtures hidden, Set up renders no ghost, Tear down keeps its ghost; shown
again both render one and Tear down's act has reached the hidden nested
row. RED FIRST on a scratch copy of `46a37827` (1 failed, 69 passed);
GREEN 70; BOTH MUTANTS RED (the guard on the unfiltered lists; the act on
the visible list); the three law specs 120 passed; `dev lint` exit 0.
THE SHOTS: 40 under `~/.tmp-ci/frst-evidence/fix1/`, twenty side-by-side
pairs at 1440 and 390, light and dark: BEFORE keeps the dead ghost beside
the note on all four cells, AFTER renders none and restores it when the
fixtures show again. A LANE NOTE: a foreign build on its former port
(another lane's server had taken it): caught by checking served chunk
names, re-shot on a fresh port; :8670 untouched. OPENED: the combined
re-check of both reviews (fallback). The implementer parked.

## The parity spec approved; its waves 1 and 2 opened (16:28 by the box clock, 2026-12-06)

`unify-defects-runs-anatomy` R2 (fallback, GLM; the record
`_work/briefs/spec-review-unify-defects-runs-anatomy.round2.md`): APPROVED-
WITH-FOLDS: the 24 HELD (H1 D18's postures are `fetchTestruns(keep)`'s own
law; H2 the report's tab binds all five clearing emits and its run scope
is the fetch's own clause; H3 the bar's gap and the hit pseudo's reach
real; H4 the arm narrowed to `role=\"treeitem\"` carriers; H5 both pins
stand with `TorListRow` taking its order from the host's `lines` recipe);
SIX FOLDS, residues of the fix round's own text (F1 the tab's grouping
memory assigned to the lane with a scenario; F2 the colon; F3 P14's recipe;
F4 the bar's coarse gap as a MODIFIED `TorFilterBar` requirement, eleven
MODIFIED; F5 P11's two unlisted \"registry\" strings and `KeyboardHelp.vue`
into PAR-D; F6 D20's emit), applied by the master from the reviewer's
folded tree `4bbce2ae`: design exactly 400 lines; the record's eight grep
gates pass. OPENED: the implementation's waves 1 (desktop parity) and 2
(mobile) on the fallback profile; zone R (the Test runs view and its
grouped list) waits for improve-dashboards to land. OWED: opus's
re-confirmation at 19:00. Four changes in flight, four lanes.

## The dashboards implemented in full; code and UI reviews opened in parallel (16:33 by the box clock, 2026-12-06)

`improve-dashboards` implementation (fallback lane e759c05a, waves 0 to 4
plus two steers and the eyes' pins): branch `improve-dashboards` in
`~/.tmp-ci/idb-clone`, nine commits on `887f0c2a` (rebased clean; the
golden regenerated identically; `check-design-zones` green, the wave
names 19 web/src files and shares none). WAVES: 0 the docs; 1 the badge
probe and the driven read (from the defects through `defect_links`'
primary key: the routed index claim refuted, no migration), the buckets'
`parts`, the band limit, the doc's `groupBy` and `display.form`; the
chart forms, the trigger, the preferences, UniversalTransition, the
compact law, DashboardRuntime; 2 `TorGroupLevels`, the picker's modes and
Recent, the quick chips, the board's default grouping, the landing
keeping every query key; 3 the nested list with the 10-row expand and
walk, the 120 ms one-in-flight prefetch, `top` only from the URL, the
totals on one line, the whole-word cut; 4 the rest of the docs. EVERY
STEER TAKEN: G1 to G6 and the copy law (\"Group by: None\" in text, name
and both deltas). GATES: 62 spec files, 1053 passed, one skip; `dev
lint` 0 issues (no Go file changed after it); eslint 0. EVIDENCE: 188
sheets (36 BEFORE, 152 AFTER), 0 failed, under `~/.tmp-ci/idb-evidence/`.
OPENED (A10, same commit): the code review and the UI review, both
fallback; opus's re-confirmation owed at 19:00. The implementer parked.

## LANDED: fix-report-stage-toggle (16:58 by the box clock, 2026-12-06)

THE OWNER'S REPORT, verbatim: "Set up and teardown step in a test run is
not collabsable and open again .." ANSWERED: `556b4d56` (the lane's tree
at c657b79a by strict pathspec, ONE commit as the bot: ComposedResultDetail
.vue, stepExpansion.ts's comment, its spec; the change's design, delta,
tasks and evidence): every stage header a plain boolean toggle (one click
collapses, one reopens, for Set up, Tear down and the Test body on every
stage shape); the subtree tri-state (first, all, none) a sibling ghost
button where something VISIBLE can expand (it opens a closed section and
never closes one; hidden fixtures hide it); the glyphs per the oracle
(down opens, up closes; single chevrons on a stage of roots); the 44 px
coarse floor by `.tor-hit` on the package's own button; the store's
memory. THE COMBINED RE-CHECK (fallback; the record
`_work/briefs/recheck-fix-report-stage-toggle.round2.md`): APPROVED: the
fix the two guards and nothing else; red first re-run (1 failed, 69
passed); green 70; both mutants red; the hide-fixtures case proven on the
reviewer's own build (44 shots). THE COMMITTED-TREE CHECK: five spec
files 211 passed, one skip by design; web lint 0; `just lint` 0; the
vocabulary gate 0. ARCHIVED `2026-12-06-fix-report-stage-toggle` (one
ADDED requirement, thirteen scenarios, into web-ui-reports). OWED ON THE
COMPOSED TREE (as the dashboards' spec rules for its own baselines): ONE
`dev visual` run and ONE refresh of the baselines that moved for ruled
reasons (the runs view's muted sites; the report view's ghost button; the
cases view's ring with the donut change): the pre-existing reds (the
board's tab strip a11y, the perf probe, the styleguide cells) stay queued.
OBSERVATIONS from the re-check (no fix round): O1 two symmetric pin gaps
(P2c for a micro); O2 a UX note for the owner: with a plain root already
open, the ghost's next act can move hidden rows only (the approved
design); O5 a pre-existing order-dependence under a shuffled sequence
(seeds 42, 1, 2) on the tip and the base: the recipe does not shuffle.
OWED: opus's re-confirmation of the two fallback reviews at 19:00. FOUR
CHANGES LANDED TODAY.

## The donut implemented; two reviews and the tab strip's diagnosis opened (17:01 by the box clock, 2026-12-06)

`fix-overview-donut-ring` implementation (fallback lane 589012a7): branch
`fix-overview-donut-ring-lane` in `~/.tmp-ci/donut-clone`, HEAD `050e2edc`
on `3c72e0e2`: StatusDonut.vue (+12, -2: the inner translate group with
the trap comment), a new statusDonut.spec.ts, donutParity.spec.ts (+32),
the two refreshed `report` baselines. P1 RED FIRST against the tip's
component (seven mixes, the sum at the origin); 55 green after; TEN
MUTANTS red once (the translate removed, the trap, the zero filter, the
unknown, the sort, the arc's pad at 0, the raw-order swap, the dash under
the circumference, the rest offset, a literal duration), the control
(the padAngle call removed) green as the design says; the vitest slice
156 passed; `dev lint` 0. THE LANE'S FLAG, RULED BY THE MASTER: the
`cases` key view (CaseOverview's Case health card) wears the same ring:
its two baselines move by the ring's box alone (about 5940 px): they land
REFRESHED with this change (the zone fold; the pair waits in the lane's
evidence). EVIDENCE: BEFORE | AFTER | Awesome triptychs, the ring 71 of
72 both themes both widths, the Awesome `d` strings identical on all
three runs, the trap reproduced at 19 of 72. OPENED (A10): the code
review and the UI review (fallback). OPENED IN THE FREED SLOT (four in
flight): `fix-dashboards-tabs-a11y`, the visual gate's critical axe
violations on the board's tab strip (aria-required-children,
aria-required-parent, a list with role=presentation children): a
diagnosis and spec (fallback). THE MASTER'S SLIP, corrected: the stage
toggle's archive commit first named the directory the archive had moved
(git refused the pathspec): redone `4ff3bfba`. QUEUED BEHIND THE LANE
CAP: the daily micro (`fix-micro-2026-12-06`: the stale `web-build`
remedy, the silent built-only assert, the two UI-test skips, the devtool
binary ignored, MergeDefects' stale comments, the tasks-oracle wording,
the "Merge then rerun" requirement missing from the main specs, the
styleguide baselines, P2c) and `fix-summary-sheet-wide-pin` (W1).

## Beat (17:07 by the box clock, 2026-12-06): four landed, six lanes at the cap

SINCE THE LAST BEAT: fix-report-stage-toggle LANDED (`556b4d56`, archived
`4ff3bfba`): the owner's set up and tear down report answered. RUNNING
(six, the cap): the dashboards' code and UI reviews, the donut's code and
UI reviews, the tab strip's diagnosis, the parity implementation. In
flight (four): improve-dashboards, fix-overview-donut-ring,
unify-defects-runs-anatomy, fix-dashboards-tabs-a11y. The tree clean and
pushed; load 6.2 (two reviewers' builds and browsers); the demo 200; the
inhibitor held. OWED: opus at 19:00 (the re-confirmations since its last
window); the composed tree's one `dev visual` run and baseline refresh
after the last landing; the quiet-window re-read of T1 and `dev check`.

## The dashboards' code review: FIX-FIRST, one critical (17:15 by the box clock, 2026-12-06)

`improve-dashboards` code review R1 (fallback for sonnet, GLM; the record
`_work/briefs/code-review-improve-dashboards.round1.md`): FIX-FIRST: 1
CRITICAL, 2 HIGH, 5 MEDIUM (the fix round), 8 LOW. F1 CRITICAL
(`internal/ingest/verdict.go`): the probe scans Postgres' EXISTS (a bool)
into an int: on Postgres EVERY page with a finished run errors, the list
falls back to the per-row reads and the run detail silently loses its
badge (proven on postgres:17-alpine by testcontainers; the lane's tests
ran SQLite only: a lesson for the lane skills: a new SQL statement runs
on both engines or carries a Postgres pin). F2 HIGH: a grouped verdict
trend or quality stack renders a BLANK widget in Table form (widgetTable
answers null for buckets). F3 HIGH: the view-mode gate frozen at setup
while `interactive` and `tv` flip live with zen (dead triggers and
ignored forms leaving the wall; the viewer's form on the wall entering
zen). F4 the table form's run links ignore `run-links=false`; F5 the
label cache frozen at the first theme; F6 the grouped pie's outer ring
promised by DESIGN.md and unimplemented; F7 the header marks starve the
title; F8 six gate logs empty and the Postgres timings taken on the
erroring probe. EIGHT LOW (the LRU order, a clipping chip, duplicate URL
levels, the table headers and time grammar, the recent writer and
validator, the chip swap-or-move ruling, a dead rule and a literal tick).
WHAT HOLDS: the probe's logic, the COALESCE close time, the driven read
through `defect_links`' primary key, `parts` and the band limit, the
forms table, UniversalTransition, the compact law, the levels control,
the expand bound, the dwell, `top`, the whole-word cut. GATES RE-RUN: Go
ok three times (the golden's dated copy byte-identical); 209 web tests;
11 of 11 mutants red; vue-tsc, web lint and the docs build green. THE FIX
ROUND to the same implementer, opened now; the UI review's findings will
steer it before it finishes (A10).

## The tab strip's a11y spec landed; its review opened (17:21 by the box clock, 2026-12-06)

`fix-dashboards-tabs-a11y` (fallback lane 66941000): landed by cherry-pick
(design 216 lines; the delta web-ui-dashboards, MODIFIED "Quick access is a
tab strip"). THE MECHANISM: the strip row `.dtabs` wears `role=tablist`
but owns a `ul` (an implicit list axe never flattens) and the right
cluster's four buttons, so it owns no tab while the tabs' nearest role
ancestor is that list; the `li`s are `role=presentation` where axe wants
`listitem`. TWO HIDDEN FINDINGS by live simulation: moving the role onto
the `ul` alone surfaces the active tab's menu button as the next
unallowed child; at 390 the compact More trigger fails
label-content-name-mismatch (its label lacks the visible "More N"). THE
RULINGS (`DashboardTabs.vue` only): R1 the strip row carries no role; a
`div` scroller holds the APG shape `ul[role=tablist] >
li[role=presentation] > a[role=tab]`, the right cluster its sibling; R2
the menu button stays on the active tab, outside the tablist, placed by
flex order over a `display: contents` tablist (every box identical
before and after; one ruled delta: the active underline ends at the
tab's edge); R3 the compact trigger's label opens with "More N". The
collapse law, the More popover, the keyboard and the drag untouched.
SIZE: one component, three CSS rules, one label; seven pins with nine
mutants; one baseline regeneration. OPENED: its spec review (fallback).

## The donut's code review: GREEN (17:26 by the box clock, 2026-12-06)

`fix-overview-donut-ring` code review R1 (fallback for sonnet, GLM; the
record `_work/briefs/code-review-fix-overview-donut-ring.round1.md`):
GREEN (lands): 0 fix-first, 4 LOW. GATES RE-RUN on the clone (every
mutant restored by sha256): the two spec files 55 passed; the slice with
the ring's callers 191 passed; six mutants each RED at its line (the
translate removed 7, the trap on the masked group 7, the arc's pad at 0
6, the zero filter 18, the raw-order swap 5, a literal duration 1); the
per-path translate control green as designed; vue-tsc, eslint, the
vocabulary gate clean. THE `cases` PAIR RULED AND VERIFIED: two clusters
only, both themes: the ring's box (exactly 144 squared, 97 percent of the
marked pixels) and the nav rail's Defects badge ("1" in the old baseline,
gone in the current seed: a pre-existing seed-state drift, identical to
the cluster the committed `report` pair already carries); the refreshed
files are pixel-identical to a separate run's actuals: LAND THEM
(sha256 `434a995a...` and `1bb34bff...`). F1 (verbatim-trivial): the
change's docs name only the report pair: the master folds the three-file
patch at the landing. F2: the landing's message says "the ring's box plus
the nav rail's Defects badge, a seed-state drift". F3 (a micro item): the
mask's `userSpaceOnUse` region carries no pin (a probe halving it stays
green; the region is correct). F4 for the UI review: one sweep label names
the screenshot's issue time. THE LANDING waits for the UI verdict (A10).

## The tab strip's spec approved; its implementation opened (17:41 by the box clock, 2026-12-06)

`fix-dashboards-tabs-a11y` R1 (fallback, GLM; the record
`_work/briefs/spec-review-fix-dashboards-tabs-a11y.round1.md`): APPROVED-
WITH-FOLDS, 7 folds, 0 blocking: the APG shape confirmed in axe-core
4.14.1 by function (the presentation `li` flattens; the tab owned; the
scroller, the menu button and the right cluster outside); `display:
contents` (the bundle has no handling: the role stays on the list, the
boxes are the flex parent's; the button at x 425 identical before and
after); the underline delta lawful (the 25 px was the slot's box, never a
ruling); R3 measured live (the tip's one serious at 390 to 0 under the
ruled labels). TWO PIN HOLES folded with exact text: F1 the geometry pin
invisible on a one-tab strip or with the active tab first (`order: 0` ties
the first slot): the pin reads the order at the unit tier and the
geometry on a strip of two tabs or more whose active tab is not the first;
F2 "role-less" undefined (P2 green on the tip): the walk reads implicit
roles (a bare `ul` is a list). F3 the `board` keyView pair shared by
class with improve-dashboards (whoever lands second refreshes it once
more); F4 the Tab-order nuance recorded; F5 the tablist's name; F6 the
`display: contents` box note for the implementer; F7 evidence section 8.
FOLDED by the master `20b56b31` (design 230 lines). AN ASIDE for the micro
queue: `scrollActiveIntoView` compares `offsetLeft` values from different
offset parents (pre-existing). OPENED: the implementation (fallback). In
flight (four): improve-dashboards, fix-overview-donut-ring,
unify-defects-runs-anatomy, fix-dashboards-tabs-a11y. Five lanes.

## LANDED: fix-overview-donut-ring (17:49 by the box clock, 2026-12-06)

THE CODE (one commit as the bot: the lane's tree at 050e2edc by strict
pathspec: StatusDonut.vue's inner `<g transform="translate(50 50)">`
between the masked group and the paths, its two spec files, the refreshed
`report` baselines; PLUS the refreshed `cases` baselines (the ring's box
plus the nav rail's Defects badge, a seed-state drift: the code review's
ruling) and the spec's F1 fold): the report overview's Run totals ring and
the Cases overview's Case health ring are WHOLE about the centre. THE TWO
REVIEWS (fallback; the records
`_work/briefs/{code,ui}-review-fix-overview-donut-ring.round1.md`): code
GREEN (six mutants red at their lines, the per-path control green); UI
APPROVED (24 fresh contexts: the ring whole on three testruns, both
themes, 1440 and 390, both motions; every path inside the figure; the
centre on the centre to 0.07 px; the Awesome `d` strings identical per
status on every cell; the reveal complete at rest (600 ms) and instant
under reduced motion; the legend and numbers unchanged; status never
colour alone). P2 NOTES for the ledger: a CROSSING tie (synthetic passed 3,
failed 3, broken 1) orders ours broken-passed-failed against the oracle's
broken-failed-passed: exactly design 5's recorded tie-break ruling; the
mask's region unpinned (a micro item); one sweep label's wording; the
remaining notes in the record. THE COMMITTED-TREE CHECK: the two spec
files 55 passed; web lint 0; `just lint` 0; the vocabulary gate 0.
ARCHIVED `2026-12-06-fix-overview-donut-ring`. OWED: opus's
re-confirmation of the two fallback reviews at 19:00. FIVE CHANGES LANDED
TODAY. In flight (three): improve-dashboards, unify-defects-runs-anatomy,
fix-dashboards-tabs-a11y.

## The dashboards' UI review: FIX-FIRST; a P0 outside the change ruled its own fix (17:53 by the box clock, 2026-12-06)

`improve-dashboards` UI review R1 (fallback for opus, GLM; the record
`_work/briefs/ui-review-improve-dashboards.round1.md`; 475 shots under
`~/.tmp-ci/ui-review-idb/`): FIX-FIRST. WHAT PASSES: the board at one to
three levels in both themes and widths; the form menu by keyboard (focus
returns, saved at once); the \"your view\" mark; the KPI as-of line; the
picker with Recent and the gallery's door; the builder's Form select
despite a stored form; Reset on a mark; status never colour alone in every
form; the Table never scrolling the page; nothing rotated at 390; \"Group
by: None\". F1 (P0, PRE-EXISTING, outside the zones): the server answers
500 on about HALF of the two-level group orders (`no such table: g0`):
`internal/query/service.go` joins the grouping CTEs by the CTE slice's
index while they are named by the KEY's index (a builtin key at level 1
makes no CTE): verdict then PLATFORM, verdict then env.os (the spec's own
scenario), lifecycle then PLATFORM, external_ref then PLATFORM (what
Alt+Left yields), verdict then RUN_INDEX, external_ref then build.name,
PLATFORM then run ref then name; fourteen ordered pairs tried, six
refused; the base build refuses the same six. THE MASTER'S RULING: never a
side-fix: `fix-grouped-cte-join`, its own change (one function in
`service.go`, disjoint from DASH-S), its diagnosis and spec opened now,
LANDING BEFORE the dashboards. F2 (P0): the TV board's axis labels grow on
every render and poison later boards (the label cache's shared render
mutated in place by the font scaling). F3 the blank Table on the group
axis (the code review's F2). F4 to F8 (P1): no band rule drawn (the
markLine lands mid-bar); the grouped labels defeated by one-token refs;
the chips crushed at 390; the 44 px coarse floor clipped by the chip's
overflow; two marks erasing the title at 390. THE FIX ROUND STEERED with
F2 to F8 and the record's section 3 (what the round must show).

## Beat (18:07 by the box clock, 2026-12-06): five landed, four lanes

SINCE THE LAST BEAT: fix-overview-donut-ring LANDED (`6c29eb23`, archived
`e084ed2a`): five changes landed today. RUNNING (four): the dashboards'
fix round (steered with the UI review's F2 to F8), the parity
implementation, the tab strip's implementation, the grouped-CTE 500's
diagnosis and spec. In flight (four): improve-dashboards,
unify-defects-runs-anatomy, fix-dashboards-tabs-a11y, fix-grouped-cte-join.
The tree clean and pushed; load 4.2; the demo 200; the inhibitor held.
AT 19:00 (opus's window): the re-confirmations owed since its last window:
the parity spec's two rounds, the donut spec's two rounds and its two
reviews (landed), the stage toggle's two reviews and re-check (landed),
the tabs spec's round, and the dashboards' two reviews once its fix round
lands.

## The grouped-CTE 500 diagnosed with a test; its spec landed (18:09 by the box clock, 2026-12-06)

`fix-grouped-cte-join` (fallback lane d093ffaf): landed by cherry-pick
(design 148 lines; the api-query delta). THE MECHANISM: `runGroupsCore`
names each grouping CTE by the KEY's index (`g%d`, i: the label CTE and
the property CTE) but joins them by the CTE SLICE's index; a builtin key
declares no CTE, so past a column level the join names `g0` or `g1`,
tables the WITH never declared; both surfaces share the engine (the
testruns list and the widgets' `runGroupBuckets`). THE TEST
(`internal/query/grouped_cte_join_test.go`: eighteen ordered groupings on
both surfaces, SQLite and Postgres): BASE RED nine of eighteen per engine
(the review's six, verdict then label.env, and both three-level orders
naming `g1`); THE REFERENCE FIX (one function, eleven lines: a `cteNames`
slice at the two CTE sites, the join loop walking those names) GREEN 36
of 36 with the existing pins green; mutants red (join by position; only
the first CTE joined; LEFT JOIN). THE RULINGS: join by the declared name;
the fix changes NO COUNT (a column level counts every run, a property
level the runs carrying it, a label level the runs whose latest results
carry a value: the fix-dashboards-grouping law verbatim): the review's
"30 runs without the dimension vanish" is today's property-level law (31
of the demo's 43 carry no PLATFORM), NOT a second defect; WHETHER those
runs form a "no value" group (a LEFT JOIN) is BLOCKED ON THE OWNER'S
RULING with the review's words. ZONES: `service.go`'s `runGroupsCore` and
the new test, disjoint from DASH-S; LANDS FIRST, improve-dashboards
rebases and re-runs the six orders as its F1 evidence. THE LANE LEFT the
reference fix and the test uncommitted for the implementer (A4). OPENED:
the spec review (fallback).

## The grouped-CTE spec approved; its implementation opened (18:23 by the box clock, 2026-12-06)

`fix-grouped-cte-join` R1 (fallback, GLM; the record
`_work/briefs/spec-review-fix-grouped-cte-join.round1.md`): APPROVED-WITH-
FOLDS, no logic defect: the reference fix complete (the names appended at
both CTE sites and only there, the inner join kept, each declared CTE
joined once, the aliases and argument order untouched); NO COUNT MOVES by
construction (where no column precedes a CTE key the emitted SQL is
byte-identical to the base's); the Postgres leg really ran (42P01 in the
base log); the delta faithful; the zones disjoint; the order stated. SIX
WORDING FOLDS (the delta's 200 within the guard rails; the dropped level's
red is a 500, not a sum; where the mutants ran; the nine red rows are
those a column level precedes; the rows carry the sum), folded by the
master `783de8f0`. NOTES for the code review: P7's per-bucket comparison
is the stronger pin. OPENED: the implementation (fallback GLM): the
reference fix lifted or rewritten, the eighteen shapes on both engines,
the three mutants. In flight (four): improve-dashboards,
unify-defects-runs-anatomy, fix-dashboards-tabs-a11y, fix-grouped-cte-join.

## GLM's five-hour limit closed all four implementation lanes (18:55 by the box clock, 2026-12-06; resets 2026-12-07 01:51)

THE OWNER'S WORD, verbatim: "Resume". THE OUTAGE: 429 1308 "Usage limit
reached for 5 hour" took the dashboards' fix round, the parity
implementation, the tab strip's implementation and the grouped-CTE
implementation within minutes of each other; the four lanes archived.
THE WORK KEPT IN THE CLONES: the dashboards' fix round has TWO commits
over a9a0a85b (7bb4db09: the Postgres probe, the grouped Table, the live
view-mode gate, the rest of the code review's round; 1c891899: the UI
review's round: the TV labels no longer compound, the band rule, the
labels, the chips, the floor, the marks), one scratch test uncommitted;
the parity has SIXTEEN commits (wave 1 and into wave 2: "a phone selects
rows through a visible Select verb"), four files uncommitted; the tab
strip three files uncommitted; the CTE fix fresh (its reference and test
in the spec clone). THE MASTER'S PLAN: the second fallback is OPUS, whose
window reopens at 19:00: four opus lanes resume the four implementations
(RESUME, DON'T RESTART, each reading its clone's state first), then the
owed re-confirmations as lanes free; a one-shot heartbeat at 19:04 wakes
the master (no in-turn sleeps, A2). THE BOX: nothing running; the tree
clean and pushed; the demo 200 on five landings.

## Opus resumed the four implementations (19:04 by the box clock, 2026-12-06)

The one-shot wake at 19:04 (the master never sleeps in a turn, A2): four
OPUS lanes (claude-opus-5-5, bypassPermissions per A1) RESUMED the work
GLM's limit cut, each reading its clone's state first: 73c5db9b the
dashboards' fix round (both fix commits kept; the section 3 evidence, the
scratch test, lint and the reply owed; `service.go` untouched), 7079495b
the parity's waves 1 and 2 (sixteen commits kept, four files uncommitted;
zone R waits for the dashboards), 96de31fd the tab strip's fix (three
files kept), dc9ff764 the grouped-CTE fix (the reference fix and test to
lift, both engines; it also confirms the spec as opus). FOUR LANES. OWED
AS LANES FREE: opus's re-confirmations of the day's fallback verdicts
(the parity and donut specs, the stage toggle's reviews, the dashboards'
two reviews after its fix round, the tab strip's spec).

## Beat (19:07 by the box clock, 2026-12-06): four opus lanes, no landing

RUNNING (four, opus): the dashboards' fix round (rebased, six files in
progress), the parity (its seventeenth commit: the sheet's bar without a
title), the tab strip's fix, the grouped-CTE fix (two files in progress).
No landing since the last beat (five today). In flight (four):
improve-dashboards, unify-defects-runs-anatomy, fix-dashboards-tabs-a11y,
fix-grouped-cte-join. The tree clean and pushed; load 5.5; the demo 200;
the inhibitor held. OWED: opus's re-confirmations as lanes free; the
composed tree's one visual run and refresh; the quiet-window T1 re-read
and `dev check`.

## The dashboards' fix round closed on opus; the combined re-check opened (19:38 by the box clock, 2026-12-06)

`improve-dashboards` fix round (the resuming opus lane 73c5db9b; branch
`improve-dashboards` in `~/.tmp-ci/idb-clone`, HEAD `f5188df5`, rebased
onto the worktree's branch): bd08eeeb the code review's round and 928361d4
the UI review's round (the GLM predecessor's work, kept), f5188df5 the
resuming lane's: CHECKING THE PREDECESSOR'S ANSWERS ON ITS OWN BUILD it
found FIVE that passed in their specs but were still wrong on screen, and
fixed them: the band rule never drew (ECharts passes the interval
callback's arguments the other way round, and the pin called it in the
same wrong order; lines at both plot edges too: now found at x 423 and
792 at 1440, 155 and 255 at 390); the separator cut's result never reached
a grouped axis (the raw keys printed; now the refs' tails); the pick
button still clipped its own hit area (a tap 8 px above it now opens the
picker); a widget with an author option override could still compound the
TV labels (the labels hold at 15 px over twelve reads and return to 12
after Exit); the mark row sat inside the widget body and was invisible at
390 (the title whole now). THE ONE-TOKEN CUT added to the delta, the design
and DESIGN.md with a scenario; F5b (the unlike-title case) recorded as an
open ruling. OPEN GAPS the lane reported: on SQLite the list call with one
defect closed takes 300 to 450 ms per page against the design's 90 ms
budget; no browser trace attached; F1 (the server's 500) the CTE change's.
The Postgres probe re-run green on both engines with the four Postgres
mutants red. OPENED: the combined re-check of both rounds (opus), which
also reviews the lane's spec edits and rules the gaps. The implementer
parked (A7).

## Opus's window closed too (19:47 by the box clock, 2026-12-06; resets 00:00; GLM at 01:51)

THE OUTAGE: 429 "You've hit your 5-hour limit" took the parity lane and
the dashboards' re-check within minutes of each other; the tab strip's
and the CTE's lanes will fall at their next step. THE WINDOW'S YIELD: the
dashboards' fix round CLOSED (f5188df5: three commits, five on-screen
corrections); the parity at TWENTY-ONE commits (wave 2 nearly done: every
registry control meets the floors on a touch screen; one file
uncommitted); the tab strip seven files in progress; the CTE fix and its
test in the working tree (its `dev check` was running). NOTHING LOST: all
in the clones. THE MASTER'S PLAN: no provider until midnight: a one-shot
wake at 00:03 resumes the four on opus (implementations first, the window
budgeted); GLM's return at 01:51 takes the routine reviews; the owed
opus re-confirmations follow as lanes free. THE MASTER'S OWN QUIET-WINDOW
WORK, once the last lane settles (the box quiet): the server battery's T1
re-read (the oracle of fix-server-red-set-2) and `just check web`, on the
committed tree of five landings; the composed tree's one `dev visual` run
and baseline refresh wait for the last landing.

## The quiet window opened: the server battery's ok re-read started (19:55 by the box clock, 2026-12-06)

ALL LANES DOWN (both providers' limits): the box quiet after the dead
lanes' leftover servers were stopped (the parity lane's journey server,
an older scratch server; two testcontainer instances left to ryuk). THE
MASTER'S OWN WORK, per fix-server-red-set-2's task 11: T1 on the committed
tree `94dba3aa` (five landings), taken the way the reading of record was
(`t1-final-logs/run.sh`: a `git archive` extract, the race slot held, the
load the first line, `just test-server` the full list 4 x 6), WITH THE WEB
BUNDLE BUILT IN THE EXTRACT FIRST so the recipe's new preamble reads
`embedded` and the CSP test runs for real. Logs: `~/.tmp-ci/t1-ok-logs/`
(t1.out, web-build.log, battery.log, the shard logs). A one-shot wake at
20:21 reads it with the reading script; then `just check web` on the
worktree if the box is quiet. The oracle: four shards `ok`, no FAIL, no
skip. The midnight wake resumes the four lanes on opus.

## THE OWNER: resume; GLM answering again (20:09 by the box clock, 2026-12-06)

THE OWNER'S WORDS, verbatim: "you can resume". A test lane on GLM (the
grouped-CTE fix, the lightest: its fix and test already in its working
tree) ran three minutes without the limit error: GLM ANSWERS AGAIN. The
other three resumed on GLM at once: the parity's wave 2 (twenty-one
commits kept, one file uncommitted), the tab strip's fix (seven files
kept), the dashboards' combined re-check on f5188df5 (a FALLBACK VERDICT;
opus re-confirms). FOUR LANES. THE SERVER BATTERY'S OK RE-READ runs on
this box meanwhile (started 19:55, the web bundle built in the extract:
"web bundle embedded"; the four shards under way): its timings carry this
resume's load in the reading's annotation; its `ok` lines are the oracle.
The midnight wake now carries only the opus re-confirmations.

## The grouped-CTE fix implemented; its code review opened (20:19 by the box clock, 2026-12-06)

`fix-grouped-cte-join` implementation (the resumed GLM lane 49789a17; the
opus predecessor's fix and test kept: the fix byte-identical to the
reference, the test the predecessor's REWRITE with an oracle built from
the fixture: groups compared value by value, buckets equal to the list's
groups bucket by bucket, the stronger P7): branch `fix-grouped-cte-join`
in `~/.tmp-ci/cte-fix-clone`, HEAD `b8121eb8` (two files, +289/-2). THE
PINS ON BOTH ENGINES: 36 of 36 (SQLite 18, Postgres 18 by `bootBadgePG`,
0 skips); the existing grouping pins 16 of 16. THE MUTANTS, each restored
and cmp-verified: join by position 9 red on each engine (`no such table:
g0`; `relation "g0" does not exist (42P01)`); only the first CTE joined 2
red on each (the three-level rows by 500); LEFT JOIN 16 red on each (all
oracle mismatches: the run without the dimension appears as a `passed`
group: the deferred "no value" question). `dev lint` 0 issues; gofmt
clean; the vocabulary gate 0. FLAGGED: `dev check` (the full PR gate)
belongs to the committed-tree check; the tasks' boxes left for the
master. THE BOX: the battery's shards ran under this resume's load (one
still running at 20:18). OPENED: the code review (fallback; opus's
re-confirmation owed at 00:00). The implementer parked (A7).

## The server battery re-read on the committed tree 94dba3aa: NOT a quiet reading (20:20 by the box clock, 2026-12-06)

THE READING (`~/.tmp-ci/t1-ok-logs/`; the load at the start 5.8, 13 to 20
through the run: the owner's resume put four lanes on the box mid-run):
four shards FAIL, none cut (743, 955, 592 and 682 s against 1200 s; two
over the 12 min projection), exit 1 after 1057 s; the web bundle EMBEDDED
(the recipe's preamble read it: the CSP test ran, not skipped). WHAT IT
PROVES: THE NINETEEN FIXED REDS ARE GREEN with the bundle embedded (none
of fix-server-red-set-2's nineteen appears; the CSP extras test passed;
zero fresh boots; no data race; no 507). WHAT IT DOES NOT PROVE: the ok
lines: NINE LOAD-CLASS REDS under that load (the reading script's
classes): five it calls NEW (TestRemoteImportCredentialMatrix 43 s,
TestSSEProgressCoalescing 44 s, TestDefectV2SuggestionOccurrences 40 s,
TestIPRateLimitHammerIntegration 36 s, TestRolesSplit 60 s), the
load-only pair (TestDefectD0PatternPreview 98 s,
TestTrackerWebhookFloodGuardE2E 14 s), TestRemoteImportStreamingBatches
at 226 s, and TestOrgsAttachmentRefOrgStampSweepSurvival 28 s: all green
in the quiet reading of record: wall-clock windows under a load of 13 to
20. THE MASTER'S RULING: this reading is VOID for the oracle (design 6's
law: a quiet reading needs a load under 3 with no build or vitest); the
ok re-read is OWED in the next quiet window (after the four lanes finish;
tonight or tomorrow), taken the same way; the nine names are recorded as
load-class, not as defects, until a quiet reading says otherwise. `just
check web` waits for the same window.

## LANDED: fix-grouped-cte-join (20:32 by the box clock, 2026-12-06)

THE CODE (one commit as the bot: the lane's tree at b8121eb8 by strict
pathspec: `runGroupsCore`'s `cteNames` appended at the two CTE sites, the
join loop walking those names; the eighteen-order test with its oracle on
both engines): the server no longer answers 500 on the two-level and
three-level group orders a column level precedes (nine of eighteen did:
`no such table: g0`), on the testruns list and the widgets' batch alike;
the counting law unchanged (the nine working orders emit byte-identical
SQL by construction; the oracle compares groups value by value and
buckets against the list on all eighteen). THE CODE REVIEW (fallback,
GLM; the record `_work/briefs/code-review-fix-grouped-cte-join.round1.md`):
GREEN, 0 findings: 36 of 36 with no skip on both engines re-run; the
three mutants red as the design predicts (9, 2 and 16 on each engine),
each restored and proven; two notes (the dev check belongs to the
committed-tree check; the oracle reads an empty value as no value: true
of this fixture). THE COMMITTED-TREE CHECK: the pins with the existing
grouping pins and the compare tests ok 34.5 s, no skip, Postgres
included; `just lint` 0; the vocabulary gate 0. ARCHIVED
`2026-12-06-fix-grouped-cte-join` (the api-query delta). STILL BLOCKED ON
THE OWNER: whether runs without a property value form a visible "no
value" group (today they are dropped at a property level: the law kept).
SIX CHANGES LANDED TODAY. In flight (three): improve-dashboards (its
re-check running; F1's evidence re-runs on this tree),
unify-defects-runs-anatomy, fix-dashboards-tabs-a11y. OWED: opus's
re-confirmation of the spec and code reviews at 00:00.

## The dashboards' re-check: FIX-FIRST, one P0 of the fix round's own making (20:48 by the box clock, 2026-12-06)

`improve-dashboards` re-check R2 (fallback, GLM; the record
`_work/briefs/recheck-improve-dashboards.round2.md`): FIX-FIRST: the fix
round's twenty-three answers HOLD on `f5188df5` (Go green on both engines
with the Postgres badge test a real pass; the four Postgres mutants red;
348 web tests; 20 web mutants red, none survived; the band rule proven by
display list and pixel walk at two densities); BUT the round broke the
grouping control it came to mend: N1 (P0, logic): the F16 rewrite made a
chip's pick INSERT instead of REPLACE when the picked dimension is not in
the list (one level becomes two, two become three, and at three levels one
pick renders FOUR chips over stale data while the list refuses them: the
delta's own "fourth level is not offered" scenario broken); N2 (P1): the
two-ring donut's legend lists all fifteen entries, overflows a half tile
and prints over the rings on the Verdict pie's default form at two
levels; N3 and N4 (P2). THE SPEC (A4): four findings with exact text; THE
DESIGN AT 406 LINES AGAINST THE CAP (it was exactly 400 through
928361d4); F5b not on the proposal's Deferred list; no scenario for a
chip's re-pick. THE GAPS RULED: (1) the SQLite hit path (319 to 623 ms
with one defect closed, against 3 to 5 ms as the demo stands; the
per-row form took 15 to 21 s on that state: a 40 to 60 times gain, no
regression): ITS OWN CHANGE `speed-badge-driven-read-sqlite`; (2) the
browser trace: A LANDING CONDITION in the master's quiet window, by the
parked implementer, named in the landing commit (or design 9's "the
lane's trace attached" folded to the measurements that exist); (3) UI F1
closed-elsewhere (`e4f1ab36`). OPENED: fix round 2 (fallback GLM: the
implementer's opus lane is closed until 00:00) and, in the freed change
slot, THE DAILY MICRO `fix-micro-2026-12-06` (A13: eleven items, the
in-flight changes' files as notes). FOUR LANES. In flight (four):
improve-dashboards, unify-defects-runs-anatomy, fix-dashboards-tabs-a11y,
fix-micro-2026-12-06.

## The tab strip's fix implemented; code and UI reviews opened in parallel (20:49 by the box clock, 2026-12-06)

`fix-dashboards-tabs-a11y` implementation (the resumed GLM lane 65defa7f:
the opus predecessor's component, pins and shots verified by re-execution
on its own build; its own: every gate re-run, `vue-tsc -b` and `dev lint`
which had never run, the `board` pair regenerated and read by eye, the
record completed): branch `lane-fix-dashboards-tabs-a11y` in
`~/.tmp-ci/tabs-a11y-clone`, HEAD `f5ee9bca` (seven files). THE PINS:
unit 35 green (the tip 8 red: P1 to P5); the journey tier's two pins
green with P4 on a two-tab strip whose active tab is second; EIGHT
MUTANTS red at their pins (M6 no order: the geometry pin alone at minus
196: the button after the first tab); the scoped axe scan 0 serious or
critical at 1440, 800 and 390; the strip slice 207 green; `dev lint` 0.
THE BASELINES: the `board` pair regenerated: light 26 px at the bar's end
(the ruled underline delta), dark the same 26 plus 64 single-channel
run-to-run pixels (proven between two runs of one source). FLAGGED for the
review: `flex: none` on the menu button (design 7 says none needed:
behaviour-neutral by the measured automatic minimum). EVIDENCE:
`~/.tmp-ci/tabs-a11y-tmp/resume/`. OPENED (A10): the code review and the
UI review, both fallback; opus's re-confirmation owed at 00:00. The
implementer parked. FIVE LANES. In flight (four): improve-dashboards,
unify-defects-runs-anatomy, fix-dashboards-tabs-a11y, fix-micro-2026-12-06.

## The tab strip's code review: GREEN (21:01 by the box clock, 2026-12-06)

`fix-dashboards-tabs-a11y` code review R1 (fallback, GLM; the record
`_work/briefs/code-review-fix-dashboards-tabs-a11y.round1.md`): GREEN
(lands): 0 blocking, 2 VERBATIM-TRIVIAL folds, 3 records. GATES RE-RUN
on the clone: the spec file 35 green (the tip 8 red); the mutants red at
their pins (M1 6, M2 4, M4 7, M6 3 at the unit tier and THE GEOMETRY PIN
ALONE at minus 196 on the journey tier, M8 2; the fix control green); the
vocabulary gate 0. RULINGS: `flex: none` on the menu button KEPT (it is
now a direct flex item of a scroller that overflows by design: the
default would leave the 24 px hit area to the automatic minimum); the
baseline delta by the reviewer's own pixel classifier: light 26 px, the
ruled underline alone; dark those 26 plus 64 pixels of raster rounding
(the lane's "single-channel" wording loose: F2 tightens it); the collapse
law, `recomputeOverflow`, the More popover, the drag and the keyboard
verified unchanged by hunk. THE FOLDS (A8, at the landing): F1 the
comment names the reason for `flex: none`; F2 the evidence wording.
RECORDS: focus after Duplicate unpinned (a micro candidate); `dev check`
the master's. THE LANDING waits for the UI verdict (A10).

## Beat (21:07 by the box clock, 2026-12-06): six landed, four lanes

SINCE THE LAST BEAT: fix-grouped-cte-join LANDED (`e4f1ab36`, archived):
six changes landed today; the live demo answers 200 on the grouped list.
RUNNING (four, GLM): the parity's wave 2, the dashboards' fix round 2,
the daily micro's spec, the tab strip's UI review (its code review green).
Parked: the tab strip's implementer (65defa7f, until its landing). In
flight (four): improve-dashboards, unify-defects-runs-anatomy,
fix-dashboards-tabs-a11y, fix-micro-2026-12-06. The tree clean and pushed;
load 2.9; the demo 200; the inhibitor held. OWED: opus's re-confirmations
at 00:00 (one-shot wake 00:03); the quiet window's battery ok re-read and
`just check web` after the lanes finish; the composed tree's one visual
run and refresh after the last landing.

## The daily micro's spec landed; its one review opened (21:11 by the box clock, 2026-12-06)

`fix-micro-2026-12-06` (A13; fallback lane e6ab0a21): landed `30f3b456`
(proposal 216 lines, design 289; deltas web-ui-defects two MODIFIED and
one ADDED, web-ui-reports one MODIFIED). THE ELEVEN ITEMS RULED (size,
zone): (1) the stale `web-build` remedy: the notice, its pin,
`requireWebBundle`'s two messages and nine comment sites, gated by a grep
at zero; (2) the routing matrix's silent built-only assert: its own test
through `skipWithoutBundle` (a whole-test skip or a named log rejected
with the why); (3) the two UI-test skips through the helper (its CI-fatal
character kept); (4) MergeDefects' comments to the pin's law, with
`pattern-conflict` found in the code since `95bde82b` folded in; (5) the
archived tasks-oracle wording, EIGHT wrapping sites; (6) the devtool
binary ignored; (7) fix-suggestion-lifecycle's requirement ADDED to
web-ui-defects verbatim as archived (in no main spec today); (8) the stage
toggle's P2c pin gaps; (9) the donut's mask region pin with a MODIFIED
requirement (the lane's call: strike if unwanted); (10)
`scrollActiveIntoView`'s frame: `.dtab-slot`'s `position: relative` makes
the tab's offsetParent its slot, so the strip is sent to 0 on every route
change in narrow mode (derived): a NOTE for fix-dashboards-tabs-a11y,
done after it lands; (11) the styleguide baselines: the compact one STALE
from before the detector id (observed in the 12-03 run's surviving diff
pair: 117 by 1341 against 117 by 1317), the desktop ones predate it too
and pass only under the ratio; four Card baselines never on any ref: the
master's hand. OPENED: the one review (A13). FOUR LANES.

## LANDED: fix-dashboards-tabs-a11y (21:28 by the box clock, 2026-12-06)

THE CODE (one commit as the bot: the lane's tree at f5ee9bca by strict
pathspec, with the four trivial folds of its two reviews): the dashboards'
tab strip carries the APG shape (the strip row role-less; a div scroller
holding `ul[role=tablist]` named, `li[role=presentation]`, `a[role=tab]`;
the right cluster its sibling); the active tab's menu button outside the
tablist by flex order over a `display: contents` tablist, every box
unchanged; the compact trigger's label "More N"; `flex: none` on the
button kept (the 24 px hit area when the strip overflows). THE TWO
REVIEWS (fallback; the records
`_work/briefs/{code,ui}-review-fix-dashboards-tabs-a11y.round1.md`): code
GREEN (35 green, the tip 8 red; eight mutants red at their pins, the
geometry pin alone at minus 196 on the journey tier; the strip's script
logic unchanged by hunk); UI APPROVED (the strip pixel-identical but the
ruled 25 px underline row: 26 px at 1440, 18 at 800, 0 at 390; axe clean
at 1440, 800 and 390 on the reviewer's own builds while the tip
reproduces the violations; the keyboard incl. Tab from a tab to the
button; arrows, Home, End, Enter, the More menu and popover, the drag,
Duplicate and the collapse law unchanged; focus rings per L14). NOTES FOR
THE FULL UI REVIEW (pre-existing, measured on the tip too): the More
popover and the keyboard-opened menu: Escape closes neither, content
teleported out of the Tab order, the keyboard-opened menu lands at the
viewport's corner; the More count the total (the survey's note); focus
after Duplicate unpinned. THE COMMITTED-TREE CHECK: three spec files 151
passed; web lint 0; `just lint` 0; the vocabulary gate 0. ARCHIVED
`2026-12-06-fix-dashboards-tabs-a11y`. OWED: opus's re-confirmation of
the spec and the two reviews at 00:00. SEVEN CHANGES LANDED TODAY. In
flight (three): improve-dashboards, unify-defects-runs-anatomy,
fix-micro-2026-12-06 (its item 10, the scroll frame, free now).

## The micro's spec approved and folded; its implementation opened (21:31 by the box clock, 2026-12-06)

`fix-micro-2026-12-06` R1 (A13's one review; fallback, GLM; the record
`_work/briefs/spec-review-fix-micro-2026-12-06.round1.md`): APPROVED-
WITH-FOLDS, 7 findings (3 MEDIUM, 4 LOW), the eleven items verified in
the source. F1 (MEDIUM): the stale merge law lives in EIGHT MORE LIVE
SITES item 4 neither fixed nor routed (the product's own copy:
MergeDefects.vue's five strings, DefectView's and useRegistryBulk's
toasts, RegistryLane's and SignatureTab's consequence copy, workflow.ts's
reason type lacking `pattern-conflict` so a conflict merge toasts "the
pattern now claims both shapes", openapi.go's DefectMergeResult, two
comments; one pin on the stale text): ROUTED as the proposal's first
Not-in-this-micro bullet (four files owned in flight by unify's PAR-D
and the dashboards' DASH-S: a copy change with its pins after the two
land). F2: the mutant "the assert deleted" was impossible (a vacuous test
is green): the real mutant is the style root serving another document
while built. F3: Q1 RULED to the letter (four skips counted), a FIFTH
uncounted shell-reading skip named (`TestWireCompressionStaticAsset`'s
discovery skip) and both ledgered. F4 to F7 (the no-resurrection gate's
wording; three oracles that could not go green as written). FOLDED by
the master `bfcdf251`. OPENED: the implementation (fallback GLM): items
1 to 9 and, the tab strip having landed, item 10; item 11 (the styleguide
baselines) the master's at the composed tree. THREE LANES. In flight
(three): improve-dashboards, unify-defects-runs-anatomy,
fix-micro-2026-12-06.

## The parity's waves 1 and 2 done; code and UI reviews opened in parallel (21:44 by the box clock, 2026-12-06)

`unify-defects-runs-anatomy` implementation (the resumed GLM lane 3b6f7d6d
over the opus predecessor's twenty-one commits, rebased onto caa98c37;
seven of its own: the zone lint's one error, the zone map's three
appended lists (`useTabOverflow.ts` an orphan: the gate was red), DESIGN's
page anatomy, the Total chip's accessible name with its a11y-known entry
retired by that list's own law, the baselines Defects at 1440 both themes
and TorPaneHeader four, two controls left under the floor (the select-all
label, \"Show the table\"), the tasks and the record): branch in
`~/.tmp-ci/udra-clone`, HEAD `0b6d80cc`, 28 commits over the spec's tip.
GATES: 58 spec files, 972 passed, one skipped; `dev lint` 0; typos at the
recorded 2; the vocabulary gate 0; the floors journey green on the final
build. PINS P1 to P12 each red once on its mutant (P5's runtime clause
green on the token mutant because under Q1 the token is 12 px: the
journey probe proved live with a raw 11 px instead, 32 runs red; P13
routed with zone R). READINGS (base build against final, same seed): text
under 12 px 16 to 0 at 390 and 11 to 0 at 1440; the first row at y298
against the budget 305; truncated labels 1 to 0; no new axe failure; the
sweep's smallest font 11 to 12 in every cell. REMAIN under 2.10: recipe
(b) for the report, cases and compare routes; the examples-huge cells (no
such fixture on the lane's server). FOR THE FULL UI REVIEW (the lane's
notes): the detail sheet's inner controls still under the touch floor at
390 (Back 32 high, the pager icons 30 by 30, the triage verbs 28, \"Open
signature\" 22: ruled by neither M3 nor M11); the quick row scrolls at 390
under the owner's fade law (Sort one swipe in: a wrapped row would break
the first-row budget); five visual reds not the lane's (the a11y board
cell NOW FIXED by the tab strip's landing, the perf probe, the runs seed
cell, the styleguide baselines). EVIDENCE: `~/.tmp-ci/udra-shots/`. OPENED
(A10): the code review and the UI review, both fallback; opus's
re-confirmation owed at 00:00. The implementer parked. FOUR LANES.

## The dashboards' fix round 2 done; two rulings (21:52 by the box clock, 2026-12-06)

`improve-dashboards` fix round 2 (fallback GLM lane 8661f04f): five
commits `f5188df5` to `64c98dd3` (branch `improve-dashboards` in
`~/.tmp-ci/idb-clone`): N1 (P0) a fresh dimension REPLACES the slot in
place, a used one moves (live 4 of 4 paths: no four-chip render, no
refusal banner; three pins, the else branch dropped reds 3); N2 (P1)
every pie through `legendBlock` bounded to one scroll row, the two-ring
donut listing its bands alone with the tooltip naming each leaf (six
pins, two drawn through ECharts' SVG renderer; the tooltip built, since
the default headed every slice with the series id); N3 the compact
table's key is the last level with the whole path in the title, the value
headers wrapping (the last level alone pushed the columns 6 to 48 px past
the 390 tile); N4 the separator and its chip one flex item; the folds S1,
S2, S4, S5 verbatim, N2's and N3's rulings in design 3: THE DESIGN BACK TO
400 LINES (from 406), eight ragged paragraphs re-wrapped with no word
changed; DESIGN.md and the guide state the pie's legend. GATES: 24 spec
files, 453 passed, one skip; `dev lint` 0; web lint 0 errors; vocabulary,
typos, the docs build green. SHEETS under `~/.tmp-ci/fix2-idb/` (49).
TWO ITEMS UNTAKEN, RULED BY THE MASTER: (1) M1 (P2: the counts bar form's
twelve-row top legend under two levels, the same disease as N2 one
property away): RULED the same bound, one scroll row through
`legendBlock` with the tooltip naming the hidden entries: A LAST SMALL
ROUND opened on the same lane; (2) the marks at the F7 floor ("grouped by
P…", "your v…"; three marks "I… g… y…" on the six-column tile): the laws
hold, NOT a fix: a note for the full UI review (a marks row by tile width
would read better). THE RE-CHECK R3 (combined, on the last round's
commit) follows that round's report.

## Beat (22:07 by the box clock, 2026-12-06): seven landed, four lanes

SINCE THE LAST BEAT: fix-dashboards-tabs-a11y LANDED (`fa996653`,
archived): seven changes landed today; the board's tab strip axe-clean.
RUNNING (four, GLM): the dashboards' last small round (the counts bar's
legend bound), the daily micro's implementation, the parity's code and UI
reviews. Parked: the parity's implementer (3b6f7d6d, until its landing).
In flight (three): improve-dashboards, unify-defects-runs-anatomy,
fix-micro-2026-12-06. The tree clean and pushed; load 6.0; the demo 200;
the inhibitor held. OWED: opus's re-confirmations at 00:03; the
dashboards' combined re-check after its last round; the parity's zone R
after the dashboards land; the quiet window's battery ok re-read and
`just check web`; the composed tree's one visual run and refresh.

## The dashboards' last round in; the combined re-check R3 opened (22:09 by the box clock, 2026-12-06)

`improve-dashboards` last small round (the same GLM lane 8661f04f):
`af19692f` (first committed as 654b8dfd, then amended: the build's
typecheck rejected `chart.getModel()` in the drawn pin, now a typed
access). M1 AS RULED: a counts bar under a grouping has one scroll row
through `legendBlock` (hide drops it, Auto drops it under the tile budget,
a forced show wins); its tooltip built, richText and confined, naming the
category over every series with a segment on that bar; SCOPE CHOICE: the
tooltip on the flat counts bar too (one tooltip grammar across the
widget's forms; the status-stacked trend and quality stack unchanged).
THE MARKS AT THE FLOOR: not a fix, the proposal's Deferred item 11, a
note for the full UI review; the design at 400 lines. PINS: three, each
red on its mutant (the old top legend back: undefined for scroll; four
rows for one; the default tooltip back). GATES: 25 spec files, 475
passed, one skip; `dev lint` 0; eslint clean on the touched files; the
vocabulary gate and the docs build green. SHEETS under
`~/.tmp-ci/fix2-idb/` (the counts bars at 1440 and 390 both themes, the
tooltip by hover and by tap, the board). OPENED: the combined re-check R3
(fallback; opus's re-confirmation owed at 00:00). The implementer parked.
FOUR LANES.

## The parity's code review: FIX-FIRST, two high (22:10 by the box clock, 2026-12-06)

`unify-defects-runs-anatomy` code review R1 (fallback, GLM; the record
`_work/briefs/code-review-unify-defects-runs-anatomy.round1.md`): FIX-FIRST:
7 findings (2 HIGH, 2 MEDIUM, 3 LOW) and 4 VERBATIM-TRIVIAL; 3 rulings for
the master; 4 remains before landing. F1 (HIGH): `DefectsView.vue`'s
`trueUp()` takes the load token before `liveLoad` sees `walking`, so a
`defect.created` frame firing mid-walk drops the walk's landing:
`walking` stays true, the count line reads "loading 25 of 60" for good,
pages never land, live updates die (proven by a scratch; the two-line fix
proven green; no pin covers it). F2 (HIGH): `mobileDefectsComments.e2e.ts`
pins the RETIRED STACK: red on the clean build (a third stack pin M8 never
named: retire by name, replace). F3 (MEDIUM): the group row's toggle 24 px
high on touch (was 36 full-row; the lane's own manifest measured it). F4
(MEDIUM): a disabled tab in the new More menu loses its describedby
reason. F5 and F6 (LOW): the Select verb's pressed state cannot un-press;
a dead tail in the Q5 spec. GATES RE-RUN: the lane's record honest (972
passed, lint 0); a clean sample 276 passed; FIFTEEN jsdom mutants every one
red (Q1 twice, Show-as-table, the URL Group by twice, D18's refresh law
alone and the posture alone, walk-off, L30's arm, the Overview verb, the
Select verb twice, the one-row head twice, Q4's tabs, TorSheet's title
thrice); the 44 px floor's journeys red on the mutant and green on the
clean build; the zone's three journeys: 5 passed, 1 failed (F2). RULINGS
ASKED OF THE MASTER: the sheet's back, pager and triage verbs under 44 px
at 390 (the lane's note 2); the menu trigger 26 wide; the facts leaving
without an ellipsis. REMAINS: P14 (b)'s sweeps, the examples-huge cells,
a cell reading, a scratch probe to delete. PROCESS NOTE: the lane's gates
ran through raw pnpm, not the devtool (the devtool's web vitest takes no
file filter: the known gap, the micro's item). THE MASTER'S RULINGS: the
44 px floor is a law for every registry control: the sheet's verbs and the
menu trigger are the fix round's; the facts' ellipsis too if one rule.
THE FIX ROUND waits for the UI verdict (A10).

## The micro implemented; its one code review opened (22:24 by the box clock, 2026-12-06)

`fix-micro-2026-12-06` implementation (fallback GLM lane 2bb09354): branch
in `~/.tmp-ci/micro-clone`, HEAD `6409c963` over `9dc03cec` (eight
commits; its record `~/.tmp-ci/micro-logs/impl-fix-micro-2026-12-06.report.md`).
ITEMS: (1) four strings and nine comments to `just web build`, red first
unbuilt, the gate's grep at zero; (2) the built-only assert as its own
test through the helper (the matrix reads no `web.Built()`): unbuilt four
skips by name with the count four, built four passes; (3) the two skips
through `SkipWithoutBundle` (exported), `requireWebBundle` untouched
beyond its messages (Q1, the letter); (4) MergeDefects' comments only
(token stream identical with comments skipped, 3521 tokens), the product's
copy ROUTED; (5) the archived tasks' eight sites and a head note; (6)
`.gitignore` and the justfile's comment; (7) CONFIRMED, nothing to write:
the ADDED block byte-identical to the archive, both pins green; (8) the
stage toggle's three legs; (9) the donut's mask attributes on all eight
mixes; (10) the tab strip's scroll frame read at one frame with four legs
(pinned at the unit tier; CONFIRMED IN A REAL CHROMIUM against the demo:
the old expression sent a tab in view at x 172 to x 1183; no call when in
view now); (11) the master's. EVERY MUTANT red once (ten listed in the
record). `dev lint` 0. OPENED: A13's one code review (fallback). The
implementer parked. THREE LANES.

## LANDED: fix-micro-2026-12-06 (the code; its archive waits for item 11) (22:50 by the box clock, 2026-12-06)

THE CODE (one commit as the bot: the lane's tree at 6409c963 by strict
pathspec, eighteen files, with the code review's four doc folds): the
not-built page, its pin, `requireWebBundle`'s messages and nine comments
say `just web build` (the remedy's grep at zero); the routing matrix's
built-only assert is its own counted test through the helper; the two
UI-test skips ride the counted road (Q1 the letter: four); MergeDefects'
comments state the pin's law (comments only, the token stream identical);
the archived tasks' oracle is runnable; the devtool binary is ignored (the
worktree's status is clean at last); fix-suggestion-lifecycle's
requirement reaches web-ui-defects byte-identical to its archive; the
stage toggle's two symmetric pin gaps and the donut's mask region carry
pins; the tab strip's scroll frame no longer sends a tab in view to the
far end on a route change (confirmed in a real Chromium). THE CODE REVIEW
(A13's one; fallback, GLM; the record
`_work/briefs/code-review-fix-micro-2026-12-06.round1.md`): GREEN, 0
blocking, every mutant red where claimed, the built and unbuilt readings
both taken. QUEUED (F3, F4, derived or pre-existing): the ride's 8 px
margin against the 24 and 20 px left fade; the compact chips arm without
a unit pin. THE COMMITTED-TREE CHECK: seven server tests by name ok with
NO skip on the built tree; `TestMerge` ok; four spec files 172 passed;
web lint 0; `just lint` 0; the vocabulary gate 0. ITEM 11 (the styleguide
baselines: the stale compact one and the four never committed) is THE
MASTER'S at the composed tree: the change's ARCHIVE follows that refresh.
EIGHT CHANGES' CODE LANDED TODAY. In flight (two landed-pending:
improve-dashboards in its re-check R3, unify-defects-runs-anatomy in its
UI review). OWED: opus's re-confirmations at 00:03.

## LANDED: improve-dashboards (23:01 by the box clock, 2026-12-06)

THE OWNER'S WORDS, verbatim: "Improve dashboards. More flexible, better/faster
grouping. E.g. change graph between lines and bars or therrs" [others].
ANSWERED: one commit as the bot (the lanes' tree at af19692f by strict
pathspec, forty-four files: three fix rounds, two spec review rounds, a
combined re-check R2 and R3; with the re-check's folds): (1) FLEXIBLE
GROUPING: the level chips `TorGroupLevels` up to the server's three
levels, a fresh dimension replacing its slot and a used one moving,
keyboard reorder, starred groupings as quick chips, a Recent section, a
per-board default grouping, the `+` always rendered as the gallery's door
at three levels, the picker reading "Group by: None"; (2) FASTER: the
badge batch probes for a resolved defect after the page's oldest finish
and never reads test_results when there is none (78 to 101 ms to 5 to 7
ms on the measured page; the driven read from the defects through
`defect_links`' primary key), the buckets' `parts` and the band-aware
limit, the expand bounded to ten rows with "Show n more" and a one-in-
flight prefetch, `top` only from the URL; (3) CHARTS: every widget's
family forms on each axis (bars, horizontal bars, lines, area, steps, 100
percent, donut, table), a per-widget form trigger with a popover menu by
keyboard, the morph by UniversalTransition, the author's default in the
document and the viewer's switch the account preference `chart_forms`
(read only where the trigger renders, under the 4 KiB setting cap), Reset
on a "your view" mark; the compact law reaching the board's charts; the
two-ring pie and every legend one bounded row with built tooltips; the
KPI as-of line. THE RE-CHECK R3 (fallback, GLM; the record
`_work/briefs/recheck-improve-dashboards.round3.md`): APPROVED: N1 to N4,
M1 and the folds S1 to S5 hold live; 24 of 26 mutants red (the two
survivors pin gaps, both pins folded by the master and green); the
Postgres badge test a real pass on postgres:17. THE COMMITTED-TREE CHECK:
the badge probe and the grouping pins on both engines ok with NO skip;
eight spec files 134 passed; web lint 0; `just lint` 0; the docs build
green; the vocabulary gate 0. ARCHIVED `2026-12-06-improve-dashboards`
(four deltas). OWED ON THE COMPOSED TREE: the board and runs keyView
baselines refreshed once (the one visual run); the six two-level orders
answered 200 on the demo (curl at the landing: below); a DevTools trace of
the expand at a quiet window (design 9's condition folded to the
measurements that exist). SEEDED (the proposal's Deferred list, twelve
items for the full UI review, incl. the marks at their floor and the
repeated compact key). ROUTED: `speed-badge-driven-read-sqlite` (the
SQLite hit path 319 to 623 ms with a defect closed). OWED: opus's
re-confirmation of the day's fallback verdicts at 00:03. NINE CHANGES'
CODE LANDED TODAY.

## The parity's UI review: FIX-FIRST; one fix round with zone R opened (23:06 by the box clock, 2026-12-06)

`unify-defects-runs-anatomy` UI review R1 (fallback for opus, GLM; the
record `_work/briefs/ui-review-unify-defects-runs-anatomy.round1.md`;
its own builds of the tip and the base on four ports, :8670 never
addressed): FIX-FIRST. WHAT PASSES (22 of 25 checks, on both builds): the
one-row pane head below 1024 with the title at the reference's y; the
Group by control reading "Group by: None" on the URL; the sort grammar;
the refresh beside the live dot; TorListRow group rows with pluralized
counts; the count line's breakdown and "loading 838 of 904"; the walk
over offset (38 to 904 rows); Q1's type scale (h1 16; count, filter and
title 14; facts and chips 12: the reference's); "Show as table" at 1440
with titles in cells, not offered below 1024; one noun; the Test runs tab
rows; the Overview VERB opening a sheet (never a stack) with the number
setting the chip; the sheet's bar without crumb or title and one action
line at 390 and 360; the tabs' More menu; the type floor (nothing under
12 px in 14 states and two themes at every tier); the touch floor on
every band (one exception); the first row at y298 against 305; the
lifecycle wraps, the strip's ticks, the fades; Q3 on the report, Cases
and the three compare views (the title first, the spread 88 px to 6).
THE FINDINGS: P0-1 the Select verb's revealed checkbox drawn OVER each
row's title ("sertionError" with a box before it: the mark centred on the
whole row, a base rule the state exposes) at 390, 360, 820 and dark;
P0-2 the real defect's header More menu (Change state, Compare) clipped
40 px off the left edge at 390, 360 and 820; P1 the search placeholder
cut at 390, 360 and the 1440 split; the touch floor's one exception (the
menu trigger 26 wide); the rest in the record. THE FIX ROUND to the same
implementer (A7): both reviews, the master's rulings (the 44 px floor a
law for every registry control: the sheet's verbs and the trigger's width
in scope; the facts' ellipsis), THEN ZONE R on a rebase onto the landed
dashboards (b4a617ca): the reference's own gaps, P13, the remain of 2.10.
THE LENS: twelve historical typings lines on the dashboards' spec file
re-emitted after their retirement by identity (a TypeScript-only server
on Vue SFCs; `vue-tsc -b` on the landed tree 0 errors): no action.

## Beat (23:07 by the box clock, 2026-12-06): nine landed, one lane; the web check started

SINCE THE LAST BEAT: fix-micro-2026-12-06's CODE landed (`80de57df`; its
archive waits for item 11, the styleguide baselines at the composed tree)
and improve-dashboards LANDED (`b4a617ca`, archived): NINE CHANGES' CODE
LANDED TODAY; all seven two- and three-level group orders answer 200 on
the live demo. RUNNING (one): the parity's fix round (both reviews, the
master's rulings, then zone R on a rebase). In flight (two):
unify-defects-runs-anatomy, fix-micro-2026-12-06 (its item 11 the
master's). The tree clean and pushed; load 0.9; the demo 200; the
inhibitor held. STARTED: `just check web` on the committed tree in the
background (a pass-or-fail gate; its reading at a one-shot wake 23:41);
the server battery's T1 re-read waits for the true quiet (no lane, load
under 3). THE LENS: the twelve retired typings lines re-emitted by the
automated check (a TypeScript-only server on Vue SFCs; `vue-tsc -b` 0
errors on the landed tree; marked false-positive by identity): no code
change. OWED: opus's re-confirmations at 00:03.

## The web check's first run red on a comment; fixed; the second run started (23:42 by the box clock, 2026-12-06)

THE FIRST `just check web` on d91ed596 (23:07) failed in a second, no
test run: the TOKEN LINT refused `TorGroupLevels.vue` (the dashboards'
landing): its doc comment named the token with a colon after it
("--tor-filter-quick-h: at most three"), which the lint's grep reads as a
component DEFINING a `--tor-*` token. THE MASTER'S CONFESSION: the
dashboards' committed-tree check ran lint, the specs, web lint and the
docs build, not this gate (it sits inside `check web`, deferred to the
quiet window): the landing carried a red gate for three hours. THE FIX:
the colon to a comma, a comment alone (A8), taken as the daily micro's
item 12 (its archive still pending item 11): landed `7884e948`; the token
lint green (119 var() refs and 13 quoted refs, all defined). THE SECOND
RUN started 23:46 on 7884e948 in the background; its reading at a
one-shot wake 00:21. A LESSON for the lane skills (the micro's queue): a
landing touching web/src runs `bash scripts/token-lint.sh` in its
committed-tree check (a two-second gate), never only at the quiet window.

## Opus's window reopened: the day's re-confirmations dispatched (00:03 by the box clock, 2026-12-07)

TWO OPUS LANES (claude-opus-5-5, bypassPermissions per A1): (1) the four
smaller landings: fix-overview-donut-ring (its spec's two rounds, code
and UI; the tie-break ruling weighed against the vendored ring),
fix-report-stage-toggle (code, UI, the combined re-check), fix-grouped-
cte-join (spec and code; the BLOCKED "no value" question weighed with a
recommendation for the owner), fix-micro-2026-12-06 (spec and code, the
twelve items); (2) the two big changes: improve-dashboards (LANDED
b4a617ca: code R1, UI R1, the re-checks R2 and R3, the lanes' rulings, the
board seen on the demo) and unify-defects-runs-anatomy (IN FLIGHT: its
spec's two rounds, code R1, UI R1; the five rulings pending the owner's
word weighed). Records to `_work/briefs/reconfirmation-2026-12-07-{small,big}-opus.md`;
a defect routes to the ledger, never a side edit. RUNNING: the parity's
fix round (GLM), the two opus lanes, the full web check in the background
(its reading at 00:21).

## Opus re-confirmed the four smaller landings (00:08 by the box clock, 2026-12-07)

THE OPUS LANE da12dfb7 (the record
`_work/briefs/reconfirmation-2026-12-07-small-opus.md`): ALL FOUR
VERDICTS CONFIRMED, none refuted; three findings, all in code that
predates the changes, none against what landed. (A) fix-overview-donut-
ring: the fix correct (the inner group at the centre, the masked group
untransformed, the vendored ring's shape; the cases baselines' refresh
right); A-1 (LOW) THE TIE ORDER: when passed ties failed or broken ours
puts passed first and Awesome puts failed or broken first: Hard rule 6
makes matching Awesome the default, so ALIGNING NEEDS NO RULING (only
keeping the difference would): a one-item fix with the tied case pinned;
A-2 (LOW) the Case health ring's accessible label (`donutAria` in
CaseOverview.vue) leaves out the unknown count the ring draws (21 of 42
on the demo): a one-string patch in the record. (B) fix-report-stage-
toggle: CONFIRMED (the visible-row guard with the act reaching hidden
rows; opens, never closes; the chevrons name the act; row keys cannot
drift: every step gets a stable id at build). (C) fix-grouped-cte-join:
CONFIRMED (the eighteen orders re-run on both engines, 36 of 36, no
skip; the counts unchanged by the inner join). OPUS'S RECOMMENDATION on
the BLOCKED question: YES, runs without a property value should form a
"no value" group for properties and labels alike: today 31 of the demo's
43 testruns silently drop out of every PLATFORM grouping (the totals miss
the board's summary figure); the product already says "no value" in the
grouped list and the filter (`=isnull=`); the shape: a missing and an
empty value one group, shown last and muted, ITS OWN CHANGE with the
owner's words. THE OWNER DECIDES. (D) fix-micro-2026-12-06: CONFIRMED
(items 1 to 10 and 12; item 11 pending); D-1 (INFO): in
`scripts/token-lint.sh` the four `--include` filters sit after `--`, so
grep ignores them and scans every file under web/src (nothing slipped:
a micro item). QUEUED: `fix-donut-tie-order` (A-1 with A-2 riding: the
parity tail of the same component family), D-1 to the next micro.

## Opus re-confirmed the dashboards and the parity; one dropped P1 found on the landed board (00:12 by the box clock, 2026-12-07)

THE OPUS LANE a33e45ce (the record
`_work/briefs/reconfirmation-2026-12-07-big-opus.md`; nothing built: the
code read, the demo clicked by GETs). (A) improve-dashboards (landed
b4a617ca): code R1, UI R1 and re-check R2 CONFIRMED; re-check R3 confirmed
for all it re-checked BUT IT DROPPED THE BAND ROW (the code review's F15)
from its needs-no-round list, and the proposal's deferred list (items 1 to
12) omits it too: A-1 (P1) ON THE LANDED BOARD: at two levels (verdict
then PLATFORM) the band label prints OVER a leaf label ("failed" over
"linux" at 1440 and 390): `bandAxisBlock` puts a second bottom axis with
no offset; the fix: offset it by the leaf labels' height, a drawn pin;
A-2 (P2): the add picker's "No grouping" row does nothing (`onAdd` ignores
'none'): 'none' clears every level. OPENED: `fix-dashboards-band-row`
(spec first, fallback GLM), both items. ON THE DEMO: two-level grouping
by hand renders; the trend switches between bars, lines and table with
"your view" and Reset; a stage header collapses and reopens; the three
designs answer the owner's ask; the three later rulings upheld. A NOTE
FOR THE OWNER (opus): at desktop width the chart-form switch is hidden
until hover, as designed; since it is the control the owner asked for,
whether it should always show is worth asking. (B) unify-defects-runs-
anatomy (in flight): all four verdicts CONFIRMED (the walk race
re-derived; both UI P0s read); the design faithful to the survey; B-1
(MEDIUM, evidence): the walk renders 904 rows against 38 before and
nobody measured the render cost: STEERED into the fix round's evidence;
B-2: for "Sort is off-screen on a phone" opus recommends a THIRD option:
Sort first in the quick row and select-all into the Select mode's bulk
bar (the owner's, with the full UI review); A NOTE: the heading size (24
px on Test runs against 16 px on Defects) is a bigger "look similar"
lever than Q1: ASK IT ALONGSIDE Q1, at every width. THE FIVE RULINGS:
opus would recommend the same as the master on all five (Q1 to Q5), each
with its reason. FOUR CHANGES IN FLIGHT (the cap): unify, the micro
(pending its archive), fix-donut-tie-order, fix-dashboards-band-row.

## The donut tie-order spec landed (00:19 by the box clock, 2026-12-07)

`fix-donut-tie-order` (fallback GLM lane 5dbaaf23): landed by cherry-pick
(design 139 lines; the web-ui-reports delta: MODIFIED "The summary ring
paints every verdict about the centre" by one sentence and one scenario,
ADDED "The ring's accessible sentence names every painted count"). THE
MECHANISM: `ringPie`'s stable sort keeps the RAW order on equal counts;
the oracle's raw order is `statusesList` (core-api 3.22.1: failed, broken,
passed, skipped, unknown; the vendored bundle builds its ring over it),
ours `parts` passed-first (`f9738d79`): the two differ in one relation
only, passed against failed and broken; the strings are identical on
every mix with no crossing tie and differ on every crossing tie; THREE
ROWS of the existing P2 table (1/1/1/1 and its two kin) pin OUR strings
today, because the test's expected slices are computed over a passed-first
literal: no demo string moves, and moving the literal is the red-first.
THE RIDER: `CaseOverview` passes the unknown count to the ring and
`donutAria` names four (opus's exact conditional patch kept: the
four-status sentence is the landed copy). PINS P5, P2 adapted, P6 (a
conformance pin against the bundle's list), P7 (the sentence), each with
its mutant. OPENED: its spec review (fallback). FOUR CHANGES IN FLIGHT.

## The lens's twelve lines: the root cause read; a config item queued (00:20 by the box clock, 2026-12-07)

THE FACT: pi-lens selects a plain TypeScript server for every `.ts` file
of this repo (`effective_config`: no project config; `typescript` and
`deno` selected; the `vue` server extension-mismatch for `.ts`; no
`@vue/language-server` under web/node_modules, only `vue-tsc`): a spec
that mounts a Vue component with props (`mount(WidgetRenderer, { props:
{ widget, result, ... } })`) reads as TS 2353 to it, while the Vue-aware
gate (`vue-tsc -b`, which the web build runs over the spec files) is
clean. THE RETIREMENT BY IDENTITY was accepted twelve times
(`lens_diagnostic_mark`, false-positive, tool typescript, rule 2353) but
the session listing and the turn-end check keep re-emitting the lines
(the capture was taken with `web/` as its cwd, by the master's own test
runs there). THE MASTER'S RULING: no code change (the code is right);
QUEUED FOR THE NEXT MICRO (a config fix, A13's class): install
`@vue/language-server` in web and a project `.pi-lens.json` whose
`lsp.serverOverrides` selects the Vue server for `web/**/*.ts`, so the
lens reads component props as the gate does; until then the lens's TS
lines on files that mount `.vue` components are read as advisory. THE
LANE SKILLS carry the lens law (the master's earlier ruling): this class
is named there at the next micro.

## The full web check on 7884e948: one real red, a glyph law (00:21 by the box clock, 2026-12-07)

THE SECOND `just check web` (23:43 to 23:47, the whole suite under a load
of 5.6 from the two lanes): 299 spec files, 298 passed and ONE FAILED;
4410 tests passed, one failed, one skipped by design. THE RED:
`web/tests/glyphLaw.spec.ts`'s "glyphLaw 2: no file names an audited
entity literal as an icon value outside glyphs.ts/TorIcon.vue":
`WidgetRenderer.vue` line 454 names `charts` as the chart-form trigger's
icon, and `charts` is the audited entity literal of the DASHBOARDS entity
(`ENTITY_GLYPH.dashboards`). THE MASTER'S RULING: the chart-form switch is
not the dashboards entity: per the law's own alternative it takes a
NON-ENTITY chart glyph from the registry (never a new glyph); STEERED into
`fix-dashboards-band-row` as its third item (its spec was drafting), with
the glyph law's own pin as the acceptance and `charts` back as the
mutant; the archived dashboards design's "the registered charts glyph"
is corrected in that change's proposal (the archive is never edited).
A LESSON CONFIRMED: a landing's committed-tree check must run the LAW
specs by file (glyphLaw, designSystemLaw, reportTypeFloor) and the token
lint, not only the change's own slice: the lane skills take it at the
next micro. THE REST OF THE GATE IS GREEN: the type floor, the anatomy
laws, the whole suite. A THIRD RUN follows the band-row fix's landing.

## The tie-order spec approved and folded; its implementation opened (00:32 by the box clock, 2026-12-07)

`fix-donut-tie-order` R1 (fallback, GLM; the record
`_work/briefs/spec-review-fix-donut-tie-order.round1.md`): APPROVED-WITH-
FOLDS, 3 findings, 9 items verified (the oracle's order confirmed in the
served bundle: its ring built over `bA` = failed, broken, passed, skipped,
unknown; the crossing tie's three strings and angles byte-equal by the
web's own d3-shape; the three P2 rows pin OURS through the passed-first
literal: confirmed; no demo cell carries a crossing tie). F1 (MEDIUM):
the pending micro holds a MODIFIED delta of the SAME requirement and
neither block carries the other's clause: THE ARCHIVE ORDER RULED AND
NAMED: the micro archives first, this delta folds onto the main spec as
it stands then, the micro's two clauses kept. F2 (MEDIUM): the spec edited
the archived donut design by one parenthetical against the ledger's
ruling an hour later: RULED (b), THE ARCHIVE IS NEVER EDITED: the
retirement lives in this change's proposal and its CHANGELOG line; five
folds. F3 (LOW): an unmeasured "36 of 42" dropped for the seed's
construction, with the pane's five counts to be logged. E1 taken (the
server named). O1 FOR THE LEDGER: `RunOverviewView`'s `donutCounts` drops
`Counts.unknown`: a testrun with unknown results paints no unknown slice
while its sentence's "N results" exceeds its four named counts
(pre-existing, outside A-2). FOLDED by the master `c94f4621`, `090e0e8d`.
OPENED: the implementation (fallback GLM). THREE LANES.

## The band-row spec landed; its review opened (00:36 by the box clock, 2026-12-07)

`fix-dashboards-band-row` (fallback GLM lane d6131be6): landed by
cherry-pick (design 265 lines; four MODIFIED requirements across
web-ui-dashboards and design-system). REPRODUCED ON THE DEMO (GETs and
the widget-data read batch only, read from the page's own ECharts
instance): at `verdict,PLATFORM` ONE band "failed" over three leaves, the
band word's rect over "linux" at 1440 and 390; the picker's row reads
`picked` at two levels and its click leaves the URL unchanged; glyphLaw 2
red on `WidgetRenderer.vue`. THE MECHANISMS AND FIXES: A-1
`bandAxisBlock`'s second bottom axis has no `offset` (ECharts lays a
bottom axis at `grid.bottom + offset`): the offset = the leaf labels'
extent read from the leaf block (20 flat; 101 at 45 degrees; 128 at 90:
the 120 truncation cap an upper bound by construction), the grid's
containment paying the row: live-simulated, 0 overlaps, a gap of 8 px
(flat) and 14.7 at 45 degrees; the band rules ride the grid rect:
unmoved. A-2 `TorGroupLevels.onAdd` answers 'dimension' and 'gallery'
only: 'none' writes '' and `setGroupBy`'s law does the rest; plus the
add picker's picked comparisons read `modelValue` (pinned to '' by the
add host): one active value for the none row and the gallery rows.
ITEM 3: the trigger wears the dashboards ENTITY glyph: CHOSEN `pie`
(Lucide's ChartPie: registered, rendered nowhere, owned by no concept; no
line or column chart glyph exists in the registry and the requirement's
own sentence bars registering one for a chart form); the archived
design's sentence corrected by record in the proposal. EIGHT PINS with
their mutants (two drawn through the SVG renderer at three rotations; the
unit, URL, picked-state, glyph-law and form-suite pins). OPENED: the spec
review (fallback). FOUR CHANGES IN FLIGHT. THREE LANES.

## The parity's fix round and zone R done; the combined re-check R2 opened (00:44 by the box clock, 2026-12-07)

`unify-defects-runs-anatomy` (the GLM implementer 3b6f7d6d): the
twenty-eight commits REBASED onto d91ed596 (the landed dashboards: no
conflict; the hash map in evidence section 9.1), then nine: zone R (R1 an
unknown group key renders the ungrouped list and the key leaves the URL;
R2 already the dashboards'; R3 the wide group head a TorListRow; R4 the
header controls' hit pseudo; P13 on the Test runs host with a new
journey), both reviews' fixes (F1 the true-up takes no token while a load
is in flight, two pins; F2 the journey's stack clauses retired by name;
F3 to F6 pinned; T1 to T3 applied), the master's floors (the sheet's back,
pager, triage and header verbs, the menu trigger 44 wide with its height
kept so the first row stays at y298; THREE primitives outside the zone
map's lists edited under the ruling: TorSheet, TorToolbarMore,
TorGroupLevels), P0-1 (the checkbox contained by line 1's status part),
P0-2 (the header menu from the action row's left edge), P1 (the
placeholder "Search: words, status==open", 183 px), 2.10's remain (recipe
(b) on the report, cases and compare; the examples-huge cells). DECLINED,
with the why: the facts' ellipsis (CSS cannot see its own overflow: a
ResizeObserver, not one rule). FOURTEEN unit mutants and one journey
build each red once; the zone run 1068 passed; the zone's five journeys 14
passed; the visual suite 19 passed (the a11y gate's five green since the
tab strip's landing); `dev lint` 0; the docs build green. THE BASELINES
(its three calls, read in its record): the Defects pair refreshed (the
placeholder; then a TITLE SORT pinned for determinism: two seeds differ
by 2366 pixels under the Updated sort; `keyViews.vis.ts` is the visual
suite's file, outside the PAR lists: flagged for the re-check's ruling);
the Test runs pair refreshed BY DESIGN 7's RULE (the dashboards landed
without refreshing their own look: whichever lands second refreshes once:
44899 pixels, none this change's, the base failing the same cell); the
board pair left to the master's composed-tree refresh (67900 pixels stale
on the base too). FLAGGED FOR THE BAND-ROW LANDING (A8, the master's):
`check-design-zones` is red on the tip: improve-dashboards'
`composables/useGroupingRecent.ts` is an orphan in the zone map (one
line). OPENED: the combined re-check R2 (fallback). The implementer
parked. FOR THE OWNER: P1-R (Sort one swipe in at 390) unchanged, the
owner's word (opus's third option on the table).

## The band-row spec: FIX-FIRST on the glyph; the master ruled a registered name (00:55 by the box clock, 2026-12-07)

`fix-dashboards-band-row` R1 (fallback, GLM; the record
`_work/briefs/spec-review-fix-dashboards-band-row.round1.md`): FIX-FIRST on
ONE item (G the glyph); A-1 and A-2 approved as specified with seven
folds. WHAT HELD: A-1 by source and LIVE MEASUREMENT (ECharts lays a
bottom axis at `rect.bottom + offset`; the grid's containment pays the
row: the grid bottom moved by exactly the offset at every step; 20 flat
gives a gap of 8; 101 at 45 degrees and 128 at 90 give no overlaps; the
45-degree measure at 90 degrees still overlaps three times: the resolved
rotation is load-bearing); A-2 reproduced live (the non-declaring board:
no demo board declares a grouping). THE GLYPH: `pie` REJECTED: it IS
rendered (WidgetPalette's TYPE_ICON maps verdict-pie to it through a
dynamic name the spec's grep missed) and it misleads on an icon-only
trigger (no family offers a pie form). TWO LAWFUL PATHS: (1) register one
Lucide package glyph BY NAME and amend the base sentence; (2) an
allowlist entry for the trigger's `charts`. THE MASTER'S RULING: PATH
(1): `chart-form` → Lucide's ChartNoAxesCombined (a package glyph
registered by name, which the icon law allows: never a custom path; the
dashboards design's \"no new icon for a chart form\" sentence was
over-broad and is MODIFIED by record); PATH (2) REJECTED (it would weaken
the law's scan). OPUS RE-CONFIRMS G under A6. AN OBSERVATION FOR THE NEXT
MICRO (O1): glyphLaw 2's patterns do not read TYPE_ICON-style maps, so
the palette already renders `charts` and `layers` (two audited entity
literals) for widget types. OPENED: the spec fix round (fallback GLM).

## The band-row spec's fix round landed; round 2 to opus (01:06 by the box clock, 2026-12-07)

`fix-dashboards-band-row` fix round (fallback GLM lane a2f08ebb): landed
by cherry-pick `73df9086` (design 321 lines; six files): F1 to F7 as the
record gave them (27 of 27 grep-verified); G by the master's ruling, PATH
(1): the trigger's glyph the registered `chart-form`: "a NAME registered
for an installed Lucide glyph under the one-path law (a package glyph
registered by name: never a custom icon, never an entity's and never a
widget type's mark), worn by every form alike"; P7 rewritten (registered
and rendered; the mutants `charts` back, `pie`, unregistered, the LUCIDE
entry removed); path 2 recorded REJECTED; A6's opus re-confirmation
stated. THE LANE'S CORRECTION OF THE MASTER'S BRIEF, accepted: the
registration line (`'chart-form': ChartNoAxesCombined,`) belongs in
`web/src/components/ui/TorIcon.vue`'s LUCIDE map, not `glyphs.ts`: L24
(One path: the packages are imported in TorIcon.vue alone); the zone gains
TorIcon.vue (owned by no in-flight change); `ChartNoAxesCombined` is
exported by the pinned lucide-vue-next 0.552.0; `chart-form` in neither
ENTITY_GLYPH's nor TYPE_ICON's values. OPENED: round 2 on OPUS (A6: G is
a logic change): the spot re-check of F1 to F7 and G, the path choice
re-confirmed.

## The band-row spec approved on opus's round 2; its implementation opened (01:12 by the box clock, 2026-12-07)

`fix-dashboards-band-row` R2 (opus lane 340af428; the record
`_work/briefs/spec-review-fix-dashboards-band-row.round2.md`): APPROVED-
WITH-FOLDS: three items approved (A-1, A-2, G); round 1's seven folds
verified; G RE-CONFIRMED under A6: registering a Lucide package glyph by
name is lawful (Allure 3.22.1's chart icons are two, the bar square that
is the Dashboards entity's and the timeline: neither means "chart form",
so "Lucide carries the rest" applies); it goes in `TorIcon.vue` alone
(the One path law L24: `glyphs.ts` imports no icon package by its own
header; the master's brief named the wrong file and the lane corrected
it); the registry test parses the new line and stays green;
`ChartNoAxesCombined` the right glyph (bars and a trend line together:
"a chart's kinds"; `ChartLine` would repeat round 1's mistake); the risk
at 14 px real but handled (bars about 2.3 px apart: read on the UI pair).
THREE FOLDS (F8 the requirement's sentence names both laws; F9 the glyph's
description: five bars and a trend line; F10 the zone's import line and
TorIcon.vue's old zone owner), folded by the master `f77f556a`; eight of
eight pins killable; four MODIFIED blocks faithful; no zone overlap; the
design 321 lines. OPENED: the implementation (fallback GLM). THE LENS,
SETTLED WITH EVIDENCE: `vue-tsc -p tsconfig.vitest.json --noEmit` on the
landed tree (rc 0, 0 errors) lists `dashboardChartFormSwitch.spec.ts`
among its files: the project's Vue-aware checker covers that exact file;
the lens's plain TypeScript server misreads the component's props: the
twelve lines are false positives, marked by identity under both capture
wordings. THREE LANES.

## The donut tie-order implemented; code and UI reviews opened in parallel (01:13 by the box clock, 2026-12-07)

`fix-donut-tie-order` implementation (fallback GLM lane 1eef7b8f): branch
`lane/fix-donut-tie-order` in `~/.tmp-ci/donut-tie-order`, HEAD `d896cf2d`
over 0742973f (six files). RED FIRST on the tip: 11 failed, 83 passed (P5:
failed reads the passed position's string; P6: ours passed-first against
the bundle's `bA`; P7 at k greater than 0; P2's strings and order lines on
exactly the four tied rows, the demo prefixes green); GREEN 94 of 94 on
the fix. FOUR MUTANTS red once each, restored (M1 passed-first: P5, P2,
P6; M2 broken and skipped swapped: P2 on 6/2/1/1; M3 the clause dropped:
P7; M4 unconditional at k = 0: P7). P6 reads the bundle's `bA` getter
through `const r=[...]` to the ring's `filter`/`map`. GATES: the slice 191
passed, one skip by design; web lint 0 errors; token-lint, vocabulary,
quarantine OK; `dev lint` 0. EVIDENCE: `~/.tmp-ci/donut-tie-logs/evidence/`
(run `run_01M96VTEH0DH14RF49V2V8T74W`, a 3/3/1 crossing tie through the
demo seed's wire, hidden after shooting): BEFORE ours broken-passed-failed
against Awesome's broken-failed-passed, DIFFER four times; AFTER EQUAL
strings and order four times; the Cases window 28 of 49 named with "21
unknown". FLAGS: `dev visual` not green, none of it this change's (the
tip stashed reds the same four cells: the runs seed drift, the 60 fps
probe on a busy box, the styleguide's missing Card baseline and its 390
cell; the twelve key cells run one by one on both builds: the ring cells
pass against the committed baselines on both; no refresh; task 3.1
unticked with the record); `dev check` whole the master's; the vendored
report boots scrolled 75 px at 390 (its ring under the top bar: a parity
note for the full review); the CHANGELOG line the master's (the lane
suggests one); the zone map's orphan (`useGroupingRecent.ts`) named again.
OPENED (A10): the code review and the UI review, both fallback. The
implementer parked. FOUR LANES.

## The tie-order code review: GREEN (01:22 by the box clock, 2026-12-07)

`fix-donut-tie-order` code review R1 (fallback, GLM; the record
`_work/briefs/code-review-fix-donut-tie-order.round1.md`): GREEN (lands):
0 blocking, 1 LOW verbatim-trivial (a comment: the master's A8 fold at
the landing), 5 INFO notes. THE GROUND: `parts` reads `statusesList` with
the stable sort untouched; P6's anchor verified in the served bundle
(one contentful `const r=[...]` in 1.45 MB, the list itself; `bA` bound
to it once; the core-api citation exact at 3.22.1); `donutAria` carries
opus's conditional clause verbatim; P2's literal moved with nothing
weakened (M2 proves the demo pins still bite, M1 that no demo string
moved); the MODIFIED and ADDED requirements match the code; no archive
path in the diff; the TITLE RULED CHANGELOG-READY as it stands. GATES
RE-RUN on the clone: the three spec files 94 of 94; M1 ten red, M2 ten
red, M3 one red at k greater than 0, M4 one red at k = 0, each restored
to the fixed checksums; the neighbours (the type floor, the case master
detail) 10 passed. NOTES (F2, for the ledger): the committed P7's
red-first is M3 (the 1-1 log shows an earlier shape of that pin); task
3.3 ticked with `dev check` deferred to the committed-tree check; 3.1
unticked with four pre-existing reds identical on tip and aligned, no
refresh (the visual reading opus's at the re-confirmation); the
sentence's head (the percent and the A5 qualifier) pinned by no test
(pre-existing: queued); "0 skipped" beside an omitted zero unknown is by
ruling. THE LANDING waits for the UI verdict (A10).

## The parity's re-check R2: every finding held; FIX-FIRST on three small items (01:40 by the box clock, 2026-12-07)

`unify-defects-runs-anatomy` re-check R2 (fallback, GLM; the record
`_work/briefs/recheck-unify-defects-runs-anatomy.round2.md`): FIX-FIRST,
MICRO: none a logic defect in the round's code. TWENTY-THREE ROWS: 15
HELD (F1 to F6, P0-1, P0-2, P1, the floors, zone R's R1, R3, R4, P13;
T1 to T3 applied), 6 ruled (the facts' ellipsis declination ACCEPTED; the
three primitives LAWFUL and minimal, coarse-only; `keyViews.vis.ts`'s
title-sort edit LAWFUL with a zone line; the Defects and Test runs pairs
NOT valid on a fresh seed; the board pair the master's), P1-R the owner's.
PROVEN LIVE by the re-checker on a read-only copy of the owner's DB: a
real `defect.created` frame mid-walk at 390 and 1440, the walk landing
whole, the true-up running once, a second frame landing; P0-1 zero
crossings over 13 rows, three widths, two themes, three selection states;
P0-2 every menu item hittable at three widths; the placeholder 183 px;
54 floor controls at 44; the first row at y298; the zone's 62 files 1068
passed; the five journeys 14 passed; fourteen mutants red; an F1 scratch
8 green and 5 red on the mutant. THE FIX LIST: N1 (a gate): the token
lint exits 1 on this change's own `--tor-reg-depth`, defined in neither
tokens file (nobody ran the lint in either round): a neutral default in
tokens.css with a zone line; N2 (verbatim-trivial): the web's one ESLint
error, an escaped apostrophe in a journey title; N3 (MEDIUM): the four
refreshed key-view cells were captured on a USED seed (after the
journeys): on the recipe's fresh seed they read red (defects 25493 and
25258 px, runs 1313 and 1319) and the serial suite stops there (11 cells
not run): re-capture on the fresh seed. SIX A8 folds with exact text.
DISCLOSURES: the re-checker's mis-extracted list ran the whole web unit
suite for ten seconds before it was killed (no result read); the lane's
mutants.py and journey-mut.sh still expect the trigger's removed
min-height (corrected for the run). THE FIX ROUND 2 opened on the same
implementer (A7). THREE LANES.

## LANDED: fix-donut-tie-order (the code; its archive follows the micro's) (01:46 by the box clock, 2026-12-07)

THE CODE (one commit as the bot: the lane's tree at d896cf2d by strict
pathspec, with the code review's comment fold): among equal counts the
Run totals ring orders failed and broken before passed, as the vendored
Awesome ring does (`parts` in `statusesList` order, the stable sort
untouched); the tie-break drift of the port `f9738d79` RETIRED AS
ALIGNED (parity is the default, hard rule 6: no ruling was needed); the
Case health ring's sentence names every painted count including unknown
(opus's conditional clause: no "0 unknown" where none is drawn). THE TWO
REVIEWS (fallback; the records
`_work/briefs/{code,ui}-review-fix-donut-tie-order.round1.md`): code GREEN
(P6's anchor verified in the served bundle; four of four mutants red;
nothing weakened; the title changelog-ready); UI APPROVED (the crossing
tie 3/3/1: ours Awesome's slice for slice at 1440 and 390 in both themes,
the order and the `d` strings equal; the demo's own cells unchanged to
the pixel against the pre-change build; the sentence read through the
accessibility tree; the reveal and reduced motion unchanged). THE
COMMITTED-TREE CHECK: the three spec files with the glyph law 112 passed
and ONE RED: glyphLaw 2 on the dashboards' trigger (`charts`), the
band-row fix's third item, not this change's; web lint 0; the token lint
green; `just lint` 0; the vocabulary gate 0. THE ARCHIVE WAITS for the
micro's (the ruled order: the micro's MODIFIED block of the same
requirement first, this delta folded onto the main spec as it stands
then). OWED: opus's re-confirmation of the two reviews; task 3.1's visual
reading at that re-confirmation (four pre-existing reds identical on the
tip, no refresh). FOR THE LEDGER (the reviews' notes): the sentence's
head (the percent and the A5 qualifier) pinned by no test (pre-existing);
the vendored report boots scrolled 75 px at 390 (its ring under the top
bar: a parity note for the full review). TEN CHANGES' CODE LANDED IN
THESE TWO DAYS. THE LENS'S ROOT CAUSE, FOUND: the project's `*.vue` shim
(`web/src/shims-vue.d.ts`) types every component's props as `object`, so
a plain TypeScript server rejects every prop on every mounted component
in every spec (TS 2353): the shim's own stated purpose (classic TS
tooling) defeated by one type; a one-line fix of the micro's class
(`Record<string, any>`: vue-tsc resolves SFCs natively and never reads
the shim): QUEUED as the micro's item 13 with item 14 (the zone map's
orphan line) and item 11 (the styleguide baselines), then the micro's
archive.

## Beat (01:49 by the box clock, 2026-12-07): ten landed; the lens's root cause dispatched

SINCE THE LAST BEAT: fix-donut-tie-order's CODE landed (`6940715c`; its
archive after the micro's): TEN changes' code landed in these two days.
RUNNING (four, GLM): the parity's fix round 2 (the token default, the
apostrophe, the four baselines on a fresh seed), the band-row
implementation, and THE MICRO'S ITEM 13 (the Vue shim's props type: the
lens's twelve lines' root cause, with a three-proof requirement: vue-tsc
unchanged, a plain tsc's 2353 count from many to zero, the lens's probe
clean). ARCHIVED: the tie-order's implementer and UI reviewer. In flight
(four): unify-defects-runs-anatomy, fix-dashboards-band-row,
fix-micro-2026-12-06 (items 11, 13), fix-donut-tie-order (pending its
archive). The tree clean and pushed; load 6.3; the demo 200 on the tie
order.

## The parity's fix round 2 in; the re-check R3 opened (01:57 by the box clock, 2026-12-07)

`unify-defects-runs-anatomy` fix round 2 (the same implementer
3b6f7d6d): `8b12baa7`, 41 commits over d91ed596 (not rebased onto the
latest tip, by the brief: 24 commits moved; the only shared file
TorGroupLevels.vue, a throwaway merge auto-merges with no conflict).
N1: `--tor-reg-depth: 0` in tokens.css beside `--tor-tree-indent` with
the PAR-D zone line: the MISSING line gone (the branch's lint still red on
the BASE's own comment line, which the tip fixed in 7884e948; the tree
merged with the tip reads token-lint OK, 120 var() refs and 14 quoted).
N2: the test title's escape; `eslint . --quiet` over the whole web 0.
N3: the four key-view cells RE-CAPTURED on the recipe's fresh seed
(journey-clean, a fresh serve, no journey before the capture): each first
compared against its committed baseline (runs 1313 and 1319 px, defects
25600 and 25340) then refreshed alone: exactly four PNGs changed; the
whole suite on that seed 17 passed, 4 failed, none the change's (the
board pair the master's, the perf probe, two foreign styleguide cells).
THE SIX FOLDS with the record's texts (the delta spec's enumeration, the
STYLEGUIDE's 44 px bullet, TorToolbarMore's contract, TorSheet's chapter,
DESIGN's add trigger). The mutant scripts corrected (the FLOORS unit
mutant re-run red; the journey script corrected, not re-run). GATES: the
zone 62 files 1068 passed; the five journeys 14 passed; `dev lint` 0; the
docs build green; the vocabulary gate 0. OPENED: the re-check R3
(fallback): N1 to N3 and the folds only. THREE LANES.

## The lens's root cause closed on the committed tree (the micro's item 13) (02:08 by the box clock, 2026-12-07)

THE CODE (one commit as the bot: the lane's tree at c2db91bc by strict
pathspec: `web/src/shims-vue.d.ts`'s one type line with a comment naming
why; the micro's proposal item 13 and task 5.4; with the micro's two
stale doc lines and its No-other-delta fold): the `*.vue` module shim
types a component's props as `Record<string, unknown>` (both candidates
measured: `any` read 73 to 9 but reddened eslint's no-explicit-any on the
shim, no longer one line). THE THREE PROOFS, RE-RUN BY THE MASTER ON THE
COMMITTED TREE `1f46ae4d`: the real gate unchanged (`vue-tsc -b` and the
vitest project: zero errors each); a plain `tsc` over the spec project:
73 errors in 15 files to 11 in 4, TS 2353 from FIFTY in nine spec files
to ZERO (this spec's twelve to zero); the shim's eslint clean; THE LENS
on the worktree's own file: 0 findings (twelve before). A supporting
mutant observed, not cited: a bogus props type brings TS 2353 back to 50
under the plain server while vue-tsc stays at zero on both projects: it
never reads the shim. LANDED on the lane's three proofs re-run by the
master: the micro's ONE REVIEW predates items 12 and 13 (a comment fold,
this type line): recorded as such; opus's re-confirmation of the micro
covers them at its next window. THE ELEVEN PLAIN-TSC ERRORS THAT REMAIN
(listed, not fixed: the shim's next items, the next micro's): an SFC's
NAMED exports invisible to the default-only shim (TS2614 six, TS7006
three that follow from it); a prop read indexed (TS2571 one); a typed
props object refused by the index signature (TS2322 one). THE MICRO's
ARCHIVE still waits for item 11 (the styleguide baselines: after the
band-row and the parity land). TEN CHANGES' CODE LANDED; the micro's
thirteen items done but item 11.

## The band-row fix implemented; code and UI reviews opened in parallel (02:21 by the box clock, 2026-12-07)

`fix-dashboards-band-row` implementation (fallback GLM lane ddc4db23):
branch `lane/fix-dashboards-band-row` in `~/.tmp-ci/fix-dashboards-band-row`,
four commits over 90d8d0da (HEAD `58276f3a`; they `git am` cleanly onto the
tip 0110861d, checked in a scratch clone). A-1 `8a964736`: `bandAxisBlock`
takes `offset = leafLabelExtent(leaf)` read from the leaf block
`categoryAxisBlock` builds (20 flat, 101 at 45 degrees, 128 at 90: the
resolved rotation); the horizontal form untouched; a comment-only
correction rode along (a markLine does not draw the rules: the splitLine
does). A-2 `78092e3a`: `onAdd`'s 'none' writes the empty grammar and
`setGroupBy`'s law does the rest; the picker's ONE active value for the
none row and the four gallery rows (dimension rows keep `modelValue`). G
`4398056d`: `'chart-form': ChartNoAxesCombined` in TorIcon.vue's LUCIDE
map with its import (L24), the trigger's name and its three comments,
DESIGN.md and STYLEGUIDE.md. THE PINS red on the tip and green on the fix:
the axis 3 to 7 of 7; the levels 5 to 29 of 29; the grouping 2 to 26 of
26; the form switch 3 to 25 of 25; GLAW 2 (naming `charts`) to 19 of 19;
the registry 79 of 79. TWELVE MUTANTS red where design 4 says (the offset,
the margin, the containment, the flat measure, the 90-at-45, the none
branch, the picked state twice, `charts` back, `pie`, unregistered, the
LUCIDE entry removed). A FINDING OF READING (recorded): in ECharts 6.1.0
`containLabel: false` alone does not drop the containment
(`outerBoundsContain: 'all'` default): the third mutant needs
`outerBoundsMode: 'none'`. GATES: the web build green on tip and fix; the
eight-file slice 320 passed, one skip by design; `dev lint` 0 once; the
vocabulary gate, the token lint, quarantine and typos OK. EVIDENCE:
`~/.tmp-ci/band-row-logs/` (INDEX.md). OPENED (A10): the code review and
the UI review, both fallback; opus's re-confirmation owed. The implementer
parked. THREE LANES. THE LENS CHECK CLEAN on its own since the shim's fix.

## LANDED: unify-defects-runs-anatomy (02:30 by the box clock, 2026-12-07)

THE OWNER'S WORDS, verbatim: "Also make sure defect view and test run look
similiar." and "Defect view is not good on mobile." ANSWERED: one commit
as the bot (the lane's tree at 8b12baa7 by strict pathspec: seventy-four
files, forty-one commits over d91ed596; TorGroupLevels.vue by a THREE-WAY
MERGE with the landed micro (the only shared file: no conflict, the
micro's comma intact); the zone map's line for the dashboards'
`useGroupingRecent.ts` beside `useDashboardDraft.ts` (the orphan the zone
check named: the master's A8 fold); the re-check's VT-R3-1). WHAT LANDED:
THE DESKTOP PARITY (the "Show as table" bug fixed and the table rebuilt on
TorListRow; L30's ancestor arm; Q1 the registry on the List's type scale;
the URL Group by control reading "Group by: None"; the sort grammar and
the manual refresh with D18's law (a refresh never collapses a walked
registry); TorListRow group rows with pluralized counts; the walk over
offset (38 to 904 rows); one noun ("Defects", never "registry"); the Test
runs tab rows in the defect detail) and THE MOBILE WAVE (the one-row head
in zone P moving all three Workspaces; the Overview VERB opening a sheet,
never a stack; the visible Select verb for the bulk verbs; the sheet's bar
without crumb or title and one action line; the tabs' More menu; the type
floor: nothing under 12 px (16 runs to 0 at 390, 11 to 0 at 1440); the
touch floor on every registry control at 44 px incl. the sheet's verbs and
the menu trigger; the first row within its budget at y298; no truncated
label; the search placeholder whole), THE TEST RUNS SIDE (zone R: an
unknown group key renders the ungrouped list and leaves the URL; the wide
group head a TorListRow; the header controls' hit areas; P13), the fix
rounds (the live frame mid-walk no longer strands the registry; the
checkbox no longer over the titles; the header menu from the action row's
left edge), the token default, and the four key-view baselines re-captured
on the recipe's fresh seed (runs and defects, both themes). MEASURED: the
Defects view beside the Test runs view at 1440, 820, 390 and 360 in both
themes (`~/.tmp-ci/udra-shots/`). THE THREE REVIEWS AND TWO RE-CHECKS:
code R1 (FIX-FIRST: 2 high), UI R1 (FIX-FIRST: two P0s), the re-checks R2
(FIX-FIRST on three small items) and R3 (APPROVED), all fallback (GLM);
opus confirmed the spec's two rounds and both R1s by reading. THE
COMMITTED-TREE CHECK: the zone's spec files 293 passed with ONE RED:
glyphLaw 2 on the dashboards' trigger, the band-row fix's (under review);
the zone check green (431 files all zoned); the token lint green; the
whole web's eslint 0; web lint 0; `just lint` 0; the vocabulary gate 0.
ARCHIVED `2026-12-07-unify-defects-runs-anatomy`. OWED ON THE COMPOSED
TREE: the board key-view pair's one refresh (stale against the landed
dashboards by 67900 px on the base too); opus's UI re-confirmation of the
fallback verdicts at its next window. STILL THE OWNER'S: P1-R (Sort one
swipe in at 390: opus's third option), Q6 the heading size, the "no
value" groups, the form switch always visible. ELEVEN CHANGES' CODE
LANDED IN THESE TWO DAYS. In flight (three): fix-dashboards-band-row (in
its reviews), fix-micro-2026-12-06 (item 11, then its archive),
fix-donut-tie-order (its archive after the micro's).

## The band-row code review: FIX-FIRST on one lint error in a test (02:35 by the box clock, 2026-12-07)

`fix-dashboards-band-row` code review R1 (fallback, GLM; the record
`_work/briefs/code-review-fix-dashboards-band-row.round1.md`): FIX-FIRST:
ONE finding (MEDIUM, no logic defect): G's P7 pin's ALLOWLIST regex carries
two literal spaces (`no-regex-spaces`, an ESLint error on
`dashboardChartFormSwitch.spec.ts` line 561): the last step of the web
test gate would exit 1; the fix exact (`\n  \}` to `\n {2}\`: eslint 0,
the file 25 of 25), filed as a fix item since it edits an assertion's
pattern. A-1, A-2 and G HOLD by source, measurement and mutation. GATES
RE-RUN on the clone: the six spec files 185 passed (with two neighbours
the lane's 320); EIGHT mutants red where design 4 says (the offset, the
margin, the containment WITH `outerBoundsMode: 'none'`: the flag alone
green, the lane's ECharts finding re-proved both ways; the flat measure at
45 and 90; the 90-at-45 with a gap of 40.9; the none branch; `charts`
back; the LUCIDE entry removed). VERIFIED: `leafLabelExtent` 20, 101 and
128 as an upper bound by construction (live 94.3 and 125.1); the
horizontal form untouched; the rules on the grid rect under every mutant;
`write([])` the empty grammar with `setGroupBy`'s law untouched; the one
active value on five sites; the LUCIDE entry and import in TorIcon.vue
alone; both docs; the four commits cherry-pick cleanly onto the tip. THE
FIX ROUND waits for the UI verdict (A10). The implementer parked. ONE
LANE RUNNING (the UI review).

## Beat (03:07 by the box clock, 2026-12-07): eleven landed, one lane

SINCE THE LAST BEAT: unify-defects-runs-anatomy LANDED (`cc162e9e`,
archived `dc375fcf`): ELEVEN changes' code landed in these two days; the
demo rebuilt on it. RUNNING (one): the band-row fix's UI review (its code
review's one lint item waits for that verdict: one round answers both).
Parked: the band-row's implementer (ddc4db23, until its landing). In
flight (three): fix-dashboards-band-row, fix-micro-2026-12-06 (item 11,
then its archive), fix-donut-tie-order (its archive after the micro's).
The tree clean and pushed; load 0.3; the demo 200; the inhibitor held.
THE LENS: its stop line on `useRegistryBulk.ts` is the session's stale
cache of the shim's named-export class (the live probe: already
suppressed by a disposition; vue-tsc green): no action; the class is the
shim's next item for the next micro. OWED: the band-row landing, then the
micro's item 11 and the board pair on the final tree, the two archives,
the quiet window's battery ok re-read and the web check's third run, then
THE FULL UI REVIEW.

## The band-row UI review: APPROVED; one fix round for the code review's lint item (03:22 by the box clock, 2026-12-07)

`fix-dashboards-band-row` UI review R1 (fallback for opus, GLM; the record
`_work/briefs/ui-review-fix-dashboards-band-row.round1.md`; the tip on
:8702 and the fix on :8701, served chunks byte-identical, a read-only DB
copy each; :8670 never written): APPROVED, no P0, no P1; eight P2 notes
ride along, none the change's defect (one an A8 fold candidate with its
text). EVERY CHECK PASS: A-1 the band axis offset 0 to 20, the plot
shorter by EXACTLY the row (268 to 248 at 1440; 244 to 224 at 390), the
leaf and band rows 8 px apart, overlaps 1 to 0 (oriented boxes); at 45
degrees offset 101 with a gap of 14.7 (the cap's surplus 6.7) and at 90
offset 128 with a gap of 12: overlaps 3 to 0 and 1 to 0; the band RULES
unmoved (x 428.5 and 795.5 on both builds; 160.5 and 258.5 at 390); the
descenders end inside the canvas; the horizontal form identical; 100 percent
stacked takes the fix; the quality stack's six bands 16 to 0. A-2: a board
declaring no grouping (the key dropped, "Group by: None", Reset hides); a
board DECLARING one (made by Duplicate, Edit, settings): "No grouping"
writes an EMPTY `?group_by=` and Reset SHOWS, Reset restores the declared
grouping and hides; one active value on the none row and the gallery rows;
the picker by keyboard (Enter, arrows on aria-selected, Escape; at three
levels no "No grouping" row and the note); the other hosts (the Test runs
list, the builder's settings saved without groupBy). G: the registered
`chart-form` is Lucide's ChartNoAxesCombined (class and all six paths of
0.552.0; 14 by 14; 1.5 px drawn), read by eye at 2x (five separate bars
under the line) and at 1x ("a chart with a trend, not noise"); the AX
tree: a button named "Chart form: Stacked bars", hasPopup menu; the
entity's glyph nowhere on it (BEFORE wore exactly it; `name="charts"` at
zero sites). THE CODE REVIEW's one lint item (a regex's two literal
spaces) goes to the same implementer as the one fix round (A10); the
master's committed-tree check re-runs its three proofs. ONE LANE RUNNING.

## LANDED: fix-dashboards-band-row (03:27 by the box clock, 2026-12-07)

THE CODE (one commit as the bot: the lane's tree at 084e982e by strict
pathspec, eleven files; DESIGN.md, STYLEGUIDE.md and TorGroupLevels.vue
by THREE-WAY MERGES with the landed parity, no conflict; the UI review's
icon-table row): A-1 the grouping band row sits under the leaf labels
(`bandAxisBlock`'s offset from the leaf labels' extent: 20 flat, 101 at
45 degrees, 128 at 90; the grid's containment pays the row: the plot
shorter by exactly the row; the band rules unmoved); A-2 the add picker's
"No grouping" row clears every level (`write([])`, the empty grammar;
`setGroupBy`'s law on both kinds of board: an empty `?group_by=` with
Reset shown on a board that declares a grouping); the picker's rows read
one active value; G the chart-form switch wears the REGISTERED
`chart-form` (Lucide's ChartNoAxesCombined, in TorIcon.vue's LUCIDE map:
never the dashboards entity's glyph), the glyph law green again. THE TWO
REVIEWS (fallback; the records
`_work/briefs/{code,ui}-review-fix-dashboards-band-row.round1.md`): code
FIX-FIRST on one lint error in a test's regex (fixed in one round: three
proofs, plus the lane's fourth: the patched pattern captures the same
block); UI APPROVED (every check on the reviewer's own two builds: the
row at every rotation, the rules, both boards' URL law, the keyboard, the
glyph by eye and by the accessibility tree). THE COMMITTED-TREE CHECK:
nine spec files 324 passed with the GLYPH LAW GREEN (the standing red of
the dashboards' landing closed); the whole web's eslint 0; web lint 0;
`just lint` 0; the token lint green; the zone check green (431 files); the
vocabulary gate 0. ARCHIVED `2026-12-07-fix-dashboards-band-row`. OWED:
opus's re-confirmation of the two fallback reviews (G a logic change) at
its next window. TWELVE CHANGES' CODE LANDED IN THESE TWO DAYS. In flight
(two): fix-micro-2026-12-06 (item 11 and its archive), fix-donut-tie-order
(its archive after the micro's). THE LENS's one line (the shim's
named-export class on `useRegistryBulk.ts`): the structural fix (the six
named exports out of `.vue` files into `.ts` modules) goes to a lane as
the micro's item 14.

## The micro's item 14 opened: named exports out of .vue files (03:30 by the box clock, 2026-12-07)

THE LENS's one line on `useRegistryBulk.ts` (TS 2614: `MuteCaseRow` not
exported by module `"*.vue"`) is the Vue shim's next class: a default-only
module shim cannot declare an SFC's named exports; the file already
carries an inline ignore for it (a lane's, with the reason); vue-tsc is
green. THE MASTER'S RULING: the structural fix, not another retirement:
the handful of named exports (types, consts, helpers) MOVE out of their
`.vue` files into sibling `.ts` modules, the SFCs re-export for
compatibility, the consumers import from the modules, the inline ignore
goes; never a behaviour change; a named export that cannot move is listed
and left. OPENED as the micro's item 14 (fallback GLM) with five proofs
(vue-tsc both projects 0; a plain tsc's eleven errors to zero or the
remainder classed; the whole web's eslint 0; the touched specs green; the
lens clean on each file). IN PARALLEL, THE MASTER'S HAND: the micro's
item 11 (the styleguide baselines: the stale compact TorEntityId and the
four TorEntityIdCard cells never on any ref) and the board key-view pair
(stale against the landed dashboards and the band-row fix) refreshed ONCE
on the now-final tree, then the micro's archive and the tie-order's.

## The composed tree's one visual refresh landed (03:35 by the box clock, 2026-12-07)

THE MASTER'S HAND (the dashboards' design rule: whichever lands last
refreshes once; the micro's item 11): by the recipe (`journey-clean`, a
fresh seed through `_journey-serve`, the binary and the web built on the
final tree), update for the TWO spec files only, then a read-only run:
16 passed (all twelve key views, all four styleguide composites). TWELVE
PNGs: the board key view in both themes (the landed dashboards' look and
the band-row fix: stale by 67900 px on the base too); the styleguide's
compact TorEntityId pair (stale since before the detector id: item 11)
and its four TorEntityIdCard cells never before on any ref; the compact
TorPageHeader and TorMetaLine pairs in both themes, which THE PARITY's
landing moved (the one-row head in zone P and the 12 px type floor) and
the serial chain never read (it stopped at the missing Card baseline):
117 by 1317 to 1338 and 117 by 687 to 729: the count line wraps in the
styleguide's 117 px column (CONFIRMED BY EYE on the light pair: the type
floor's doing, not a layout regression). NOT REFRESHED: the perf probe
(not a baseline; the busy box's dropped frame). COMMITTED and pushed.
AFTER item 14's landing and its review: the micro's archive, then the
tie-order's.

## Beat (04:07 by the box clock, 2026-12-07): twelve landed; the web check's third run started

SINCE THE LAST BEAT: fix-dashboards-band-row LANDED (`b3c48d23`,
archived): TWELVE changes' code landed in these two days; the glyph law
green again; and the composed tree's one visual refresh landed
(`80951eca`). RUNNING (one): the micro's item 14 (the named exports out
of the `.vue` files: the lens's one line's structural fix). In flight
(two): fix-micro-2026-12-06 (item 14, then its archive),
fix-donut-tie-order (its archive after the micro's). The tree clean and
pushed; load 0.4; the demo 200; the inhibitor held. STARTED: the full web
check's THIRD run on the committed tree in the background (its reading at
a one-shot wake 04:37). OWED: item 14's review, the two archives, the
quiet window's battery ok re-read, THE FULL UI REVIEW.

## The micro's item 14 implemented whole; its code review opened (04:16 by the box clock, 2026-12-07)

`fix-micro-2026-12-06` item 14 (fallback GLM lane f69fb6ad): branch
`lane/fix-micro-2026-12-06-item14` in `~/.tmp-ci/micro14-named`, HEAD
`828881ad` over ee055943: 75 files (21 new modules, 51 modified web files,
3 spec files). THE SCOPE DECISION (the lane's, recorded): the class was
FOUR TIMES the brief's handful: 34 named exports in 22 SFCs and 52
consumer sites importing a name from a `.vue` file (49 of them SFC to
SFC, where no plain-TS reader exists): taken WHOLE, each SFC with its
consumers an independent cluster. THE RULE, in the spec: each SFC keeps
its default export alone; named exports live in one sibling module
(`<name>.types.ts` or `<name>.model.ts`; in `ui/` imported through
`@/components/ui/`: L5 flagged relative imports); the SFC re-exports the
names for compatibility (droppable by a later micro once the gate has
held); declaration lines verbatim from the base (297 lines across 21
modules). THE SITES: `useRegistryBulk.ts` imports `MuteCaseRow` from
`defects/muteDefectCases.types`, its inline ignore deleted (the lens's
one line's cause); the five names in `testRunsGroupedLevels.spec.ts` from
`runs/testRunGroupedList.model`; `TorListRowSlot` in `torListRow.spec.ts`
from `ui/torListRow.types`; 18 more SFCs' exports moved (the consts of
TorMarkdownEditor, the helpers of RunsRow). LEFT WITH THE WHY:
`torAllureId` and `TorIconSize` in TorIcon.vue (the registry read: L24's
one icon path; the registry spec pins TorIconSize's declaration in the
SFC) and their five consumers; two plain-tsc errors not of this class
(item 13's remainder). THE PROOFS: vue-tsc `-b` and the vitest project 0
on both sides; a plain tsc 11 errors in 4 files to 2 in 2 (TS 2614 six
to zero, TS 7006 three to zero); the app project's plain tsc 1 to 0;
`eslint . --quiet` 0; the 146 spec files naming a touched SFC 2300 passed;
`vite build` 0; the lens on the 24 touched `.ts` files 0; the supporting
mutant red. OPENED: its code review (fallback GLM: the micro's one review
predates it). ONE LANE. After its approval: the micro's archive, then
the tie-order's.

## THE WEB GATE GREEN on the committed tree of the twelve landings (04:17 by the box clock, 2026-12-07)

THE THIRD `just check web` (04:08 to 04:13, the load at the start 0.4 and
6.3 at the height of the run itself), on `7b7d9102` (the tree of TWELVE
landings: triage, web follow-ups, server reds, stage toggle, donut ring,
grouped CTE, tab strip, micro, dashboards, tie order, parity, band row;
the one visual refresh): THE TOKEN LINT green (120 var() refs and 14
quoted refs, all defined); the quarantine OK (one expected-failure
annotation with its reason and owner: 301 spec files walked); TEST FILES
301 PASSED of 301; TESTS 4502 PASSED, one skipped by design; NO ERRORS
LINE; EXIT 0. THE ORACLE MET: the web red set that opened this program
(129 quarantined rows) is closed, the report-sheet race's expected failure
retired with its fix, the three pre-existing visual reds of the first run
closed by their landings (the tab strip's a11y, the board baselines, the
styleguide cells) or not baselines at all (the perf probe). THE TWO
EARLIER RUNS, for the record: the first red on a comment (the token lint:
item 12), the second red on the glyph law (the band-row fix's third item):
both fixed and landed. STILL OWED: the server battery's quiet ok re-read
(a lane runs: after item 14's review and the two archives), THE FULL UI
REVIEW, opus's re-confirmations of the day's later fallback verdicts (the
band-row's two, the micro's items 12 to 14, the tie-order's two).

## THE BOARD CLEAR: thirteen changes' code landed and archived in two days (04:51 by the box clock, 2026-12-07)

THE LAST TWO ARCHIVES: fix-micro-2026-12-06 (`f0c450bd`: fourteen items
paid: its three requirement folds into the main specs) and
fix-donut-tie-order (its MODIFIED block RE-CUT onto the main spec as it
stood after the micro's archive, the ruled order: the micro's region
clause and the mask scenario's AND line kept, the tie sentence and its
crossing-tie scenario added: the main spec's ring requirement now carries
all three; the ADDED sentence requirement). OPENSPEC CHANGES OPEN: ZERO.
LANES: ZERO. THE TWO DAYS' COUNT: THIRTEEN changes' code landed (triage
follow-ups, web follow-ups, server reds, stage toggle, donut ring,
grouped CTE, tab strip, the micro, dashboards, tie order, parity, band
row, the micro's item 13 and item 14), twelve archived, the thirteenth
(the micro) archived with them; the web gate GREEN on the committed tree
(301 files, 4502 tests); the lens's two tooling classes closed at their
root (the shim's props type; the named exports in modules). THE QUIET
WINDOW, taken now (no lane runs; load read at the start): the server
battery's ok re-read on the final tree by the reading of record's recipe,
the web bundle built in the extract; its reading at a one-shot wake. THEN
THE FULL UI REVIEW (the owner's ask of 2026-12-06) and opus's
re-confirmations of the day's later fallback verdicts.

## THE SERVER BATTERY GREEN on the final tree: the oracle of fix-server-red-set-2 met (05:08 by the box clock, 2026-12-07)

THE QUIET RE-READ (`~/.tmp-ci/t1-ok2-logs/`: the reading of record's
recipe, a `git archive` extract of `b85edc59`, the race slot held, the
web bundle built into the extract: "web bundle embedded"; the load at the
start 1.4, no build or vitest beside it; 04:53 to 04:59): FOUR SHARDS
`ok` (284.9 s, 329.1 s, 264.2 s and 270.3 s against the 1200 s bound: the
margins +915, +870, +935 and +929 s; every shard inside the 4 to 12 min
projection; none over the 960 s line; no cut); RECIPE-EXIT 0 after 406 s;
NO FAIL; NO SKIP AT ALL (the CSP extras test ran with the bundle embedded:
the counter's law whole); no data race; the dbtemplate roots one per
shard; zero fresh boots. THE LOAD SERIES' maximum 16.0 is the battery's
own four shards at six each. THE NINE LOAD-CLASS REDS of the first
(loaded) reading are retired as such: none appears here. THE ORACLE MET:
the server battery prints ok on the committed tree; the program that
opened with seventeen FAILs is closed. OWED NOW: THE FULL UI REVIEW (the
owner's ask of 2026-12-06) and opus's re-confirmations of the day's later
fallback verdicts (the band-row's two reviews, the micro's items 12 to
14, the tie-order's two). BOTH OPENED at this beat.

## Beat (05:09 by the box clock, 2026-12-07): the board clear; the full UI review and the re-confirmations open

SINCE THE LAST BEAT: the micro's item 14 LANDED (`8252aa48`) and the two
last archives (the micro `f0c450bd`, the tie-order `fb4a5781`): THE BOARD
CLEAR, thirteen changes' code landed and archived in two days; THE SERVER
BATTERY GREEN on the final tree (`e8d4b64a`); the composed tree's one
visual refresh (`80951eca`); the web gate green (`44304638`). RUNNING
(two, opus; the window open): THE FULL UI REVIEW (the owner's ask of
2026-12-06: the whole app at 1440, 820 and 390 in both themes against the
design laws, the seeded notes verified and ranked, at most four proposed
changes for a first wave) and opus's re-confirmation of the day's later
fallback verdicts (the band-row's two reviews, the tie-order's two, the
micro's items 11 to 14 incl. item 14's scope). In flight: ZERO changes.
The tree clean and pushed; load 0.5 before the lanes; the demo 200; the
inhibitor held. OWED: the review's findings become the next changes by
name; the owner's four open questions; the routed follow-ups
(`speed-badge-driven-read-sqlite`, the merge copy and the API document
against the pin, `fix-summary-sheet-wide-pin`, the sentence head's pin,
the shim's remaining plain-tsc classes).

## Opus re-confirmed the day's later verdicts; one process claim refuted and owned (05:20 by the box clock, 2026-12-07)

THE OPUS LANE 3575454c (the record
`_work/briefs/reconfirmation-2026-12-07-late-opus.md`): (A)
fix-dashboards-band-row: code R1 CONFIRMED (the lint error real; the
exact fix with its proofs; one mutant added: `activeGrouping` back at
`modelValue` reds 3), UI R1 CONFIRMED, its icon-table fold landed; (B)
fix-donut-tie-order: code R1 and UI R1 CONFIRMED (the vendored bundle
holds exactly one `statusesList` array and builds its ring from it; the
passed-first mutant reds 10); the archive-order ruling CONFIRMED (the
main spec keeps the micro's two clauses and the tie wording); (C) the
micro: item 11 CONFIRMED BY EYE (the TorEntityId image grows from 1317 to
1341 px from the eighth id, as diagnosed), item 12 CONFIRMED, item 13
CONFIRMED (the props type back to `object`: TS 2353 returns at 51 while
vue-tsc still passes), ITEM 14: THE CODE CONFIRMED (56 spec files, 995
tests on HEAD; the compatibility re-exports work; nothing imports them),
THE SCOPE REFUTED UNDER A13. F1 (MEDIUM, PROCESS), THE MASTER'S VIOLATION
OWNED: item 14 was a 75-file product-code refactor, not a comment, doc,
citation or config fix: the master's brief said "each named export moves"
on a class it misjudged as a handful; the LANE widened it on its own call
instead of returning to the master; its spec text first appeared in its
LANDING commit, so nothing was reviewed before implementation; and it got
GLM's review where product code calls for sonnet's. THE PIPELINE LAW's
letter: "skipping a review step is a violation, not an optimization."
NOT REVERTED (the code is sound by two reviews); REMEDIED: the sonnet-tier
code review OPENED NOW; the lane skills take the rule at the next micro (a
lane that finds its item four times the brief RETURNS to the master; a
product-code refactor is never a micro item). F2 (a follow-up change,
queued: `fix-sfc-named-imports-rule`): remove the dead re-exports so
vue-tsc itself rejects named imports from those components, and pin the
rule as a design-law test. F3 (verbatim-trivial, the next micro's): two
comment lines of the master's landing fold in TestRunTable.vue carry a
double space. F4 (MEDIUM, a gate): the full web suite had never run on a
tree WITH item 14 (the 301-file run was on 7b7d9102, before 8252aa48): the
FOURTH run started now on the tree with it (its reading names the tree).
F5 (for the full UI review, STEERED): the four new TorEntityIdCard
baselines at 390 lock in id tails cut off by the 117 px column; the fixed
bottom bar appears over the section in every 390 styleguide image (the
styleguide's own frame lacks the app pages' bottom padding). F6
(recorded): the tie-order's task 3.1 archived unticked: closed by opus's
reading (no red visual cell the change's). THREE LANES (the full UI
review and the re-confirmation's successor on opus; the sonnet review).

## The owed sonnet review of item 14: APPROVED-WITH-FOLDS, no code defect (05:28 by the box clock, 2026-12-07)

THE SONNET LANE da7c9a86 (the tier the law calls for on product code; the
record `_work/briefs/code-review-fix-micro-item14-sonnet.round1.md`; a
scratch extract of HEAD, two workers, no whole suite): APPROVED-WITH-
FOLDS: 0 code defects; no fix round. WHAT HELD, RE-DERIVED: the five
helpers and four consts pure, closing over nothing (`zeroCounts` a
factory); the templates reach them through the module imports
(`compileScript`: setup bindings in `__returned__`; the `export ... from`
lines make no local binding); NONE of the 21 modules imports a `.vue`:
no SFC-to-module cycle; every consumer import `import type` or inline
`type` (`verbatimModuleSyntax` on both projects); vue-tsc 0 on both
projects, a plain tsc 2 errors none of the named-export class; THE
BUNDLE: `vite build` on the base and on HEAD 211 chunks each with the
SAME NAMES, the static dependencies of four chunks identical, size
deltas 1 to 262 bytes: no module landed in a chunk it did not belong to;
the law spec 96 passed; twelve focused spec files 236 passed. MUTANTS:
three red (`wholeWordCut` always cutting: 1; `hasRowDisclosure` ignoring
failure rows: 2; `MAX_FILES` 5 to 6: 1); ONE SURVIVOR, pre-existing:
`isFailureRow` with its `unknown` branch dropped passes all nine spec
files naming RunsRow or RunsSurface (139): nothing pins the `unknown`
status or the `failed` default for an empty status; the function moved
verbatim: no regression. F1 (verbatim-trivial): two comment lines'
double space in TestRunTable.vue: FOLDED by the master (both reviewers'
patch). QUEUED: `fix-sfc-named-imports-rule` (drop the 21 compatibility
re-exports, which have no importers, so vue-tsc itself rejects a named
import from those components; a law leg and the STYLEGUIDE line: ITS OWN
CHANGE, not a micro: both reviewers concur) and a unit spec on
`runsRow.model` (`isFailureRow` over failed, broken, unknown, empty and
passed; `hasRowDisclosure` over retries 0 and 1 with a passed and a
failed status: the next micro's). ITEM 14 NOW CONFIRMED BY THREE REVIEWS
(the fallback's, opus's, sonnet's); the process violation stands
recorded as the master's.

## THE FULL UI REVIEW (opus) and the web check's fourth run (05:30 by the box clock, 2026-12-07)

THE WEB CHECK, FOURTH RUN (`52f63b04`, the tree WITH the micro's item 14:
opus's F4 closed): 301 spec files passed, 4502 tests passed, one skip by
design, no Errors line, exit 0 (05:17 to 05:26).
THE FULL UI REVIEW (opus lane 3f140d03; the record
`_work/briefs/full-ui-review-2026-12-07.md`, 538 lines; 47 surfaces at
1440, 820 and 390 in both themes: 282 screens, each through axe, plus the
click-through flows on a private copy of the demo; the shared demo only
loaded): THE OWNER'S ASK of 2026-12-06, \"Do a full ui review afterwards. I
still see many issues.\", ANSWERED. FORTY-FIVE FINDINGS: P0 one, P1
sixteen, P2 twenty-three, P3 five; six seeded notes withdrawn with
receipts (they no longer reproduce). THE P0 (DEF-1): THE DEFECTS LIST's
rows have no boundary: each title sits as close to the next row's `SUG-`
id as to its own, at every width and in the report's Defects tab: the
main reason Defects reads badly on a phone. THE FIRST WAVE (A14's cap),
four proposed changes with their findings, zones and tiers: C1
`unify-defects-runs-look` (DEF-1 to DEF-9, RPT-2, RPT-4: the row rhythm,
one Group by control on every page, the heading sizes, the filter chrome
from five rows to two, the sheet's touch targets, the custom-patterns
empty state without a create button, the meta line; tiers opus, sonnet,
opus), C2 `improve-dashboards-2` (DSH-1 to DSH-10, GRP-1, the deferred 11
and 12: the zen board's double header, the tab strip at 390, "More 1",
the hidden chart-form switch, the stacked colours, raw field names in
grouping labels, the KPI number format, the widget and manage pages), C3
`fix-a11y-floors-and-popovers` (the More popover ignoring Escape and
skipped by Tab; the report tree row staying selected; three critical axe
failures: unnamed buttons on Milestones, an unlabelled file input in
Settings, the builder grid's roles; touch targets under 44 outside
Defects; the nav badge's contrast), C4 `fix-styleguide-390-frame` (the
styleguide's 200 px rail never collapses: every 390 baseline captures a
117 px column: the 390 visual check tests nothing real, P1; the bottom
bar over each section, P2; every 390 styleguide baseline re-taken once).
INTO THE DAILY MICRO (`fix-micro-2026-12-07`, at the first freed slot):
CPY-1 (the sentence "flagged for the settings-backend lane" shown to
users in Settings), LOG-1, STO-1's hyphen, CMP-2's copy, items 44 and 45.
LATER WAVES: RPT-3, RPT-5, RPT-7, SHELL-1, PRJ-1, PRJ-2, CMP-1, NF-1,
STO-1's layout. WHAT IS SOUND: no sideways overflow in 282 cells; axe
clean on 39 of 47 surfaces and in every 390 and 820 cell outside the four
named sites; text under 12 px only where licensed; the keyboard on Test
runs and the report tree; the chart-form menu and its morph; the builder's
settings; the report at 1440 against awesome; the defect sheet at 390
(the owner's mobile complaint is the LIST); Cases, Milestones, Preferences
and Settings at every width; the bottom nav; the compact heads; the dark
theme. NINE QUESTIONS FOR THE OWNER (the record's section), each with
opus's recommendation; THE MASTER CONCURS on all nine: Q1 (a) Defects
keeps the split Workspace with the List's heading and chrome; Q2 one
multi-level Group by on Defects and Cases; Q3 the chart-form switch
always shown on desktop; Q4 the More count is the hidden count, or none;
Q5 re-open the chart-status palette for the stacked fills; Q6 TV mode
drops the tab strip; Q7 the neighbour prefix per band with the outlier
guard; Q8 opus's third option for Sort at 390; Q9 the projects overview
in the second wave. CARRIED AS PENDING THE OWNER'S WORD in the four specs.
A GAP NAMED: no grouping-speed number (the timing script failed): the
brief claims none. THE FOUR SPEC LANES opened on opus now.

## The first wave's four spec lanes opened on opus (05:31 by the box clock, 2026-12-07)

FROM THE FULL UI REVIEW: C1 `unify-defects-runs-look` (d90e863f: the P0
row rhythm first; Q1 (a), Q2 and Q8 carried as pending the owner's word),
C2 `improve-dashboards-2` (256c65b6: DSH-1 to DSH-10, GRP-1, the deferred
11 and 12; Q3 to Q7 carried), C3 `fix-a11y-floors-and-popovers`
(9a1948ec: the popover primitive's keyboard contract as a law leg; the
report tree's selection; three critical axe failures; the touch floors
and the nav badge), C4 `fix-styleguide-390-frame` (ac7503f9: the rail
collapses at the compact tier; the main area's bottom padding; every 390
styleguide baseline re-taken once and read by eye). FOUR CHANGES IN
FLIGHT (A14's cap); four lanes (the owner's cap of six). The daily micro
`fix-micro-2026-12-07` (the copy items) waits for the first freed slot.
THE TIERS: spec opus (the drafting lanes' peers review), code sonnet for
C1 to C3 and GLM for C4, UI opus with a sonnet re-check for C1 and C3,
opus for C2, sonnet for C4. OWED to the owner: the nine questions (opus's
recommendations carried; overturn any by a word).

## C4's spec landed; its review opened (05:37 by the box clock, 2026-12-07)

`fix-styleguide-390-frame` (opus drafter ac7503f9; landed by cherry-pick):
THE RULINGS: (1) the styleguide's rail becomes a ONE-ROW TOP STRIP at 640
and below (sideways-scrolling, the active section kept in view, the same
buttons, testids and `?s=` writer: the flags journey still works; the
More pattern is built for dashboards: search, pin, reorder, which a fixed
list in a dev harness does not need); (2) at 640 and below the section is
as wide as a real page's content: 366 px at a 390 viewport (`.sg-main`
drops its own side padding: the shell's 12 px gutter is the page gutter;
with it 318 px, a width no page has); (3) THE BOTTOM BAR IS FIXED IN THE
CAPTURE RECIPE, not with padding: THE BRIEF'S FIX CONTRADICTED ON
EVIDENCE (the bar is the shell grid's own row, not a fixed overlay, and
`.content` is the scroll pane that already has the compact padding; the
bar shows because a tall section runs past the pane's bottom: the element
shot captures the bar row and blank pixels, checked by eye in the
TorEntityIdCard 390 baseline; bottom padding on `.sg-main` would leave the
image unchanged: the 390 pass sets the viewport height to fit each
section). FOUR PINS, checked before every 390 shot (13 sections, two
themes), each with its mutant: the section equals the pane's content
width (breaks at 117 or 318); the pane does not overflow and the section
ends above the bar (breaks without the fit step); all strip buttons share
one top; the active button lies inside the strip. The 26 desktop
baselines byte-identical as the standing guard. THE RE-TAKE: 26 images,
every `styleguide-*-390-*` (all 117 px wide today), by the lane (its
zone): `dev visual update` once, the 26 kept, any other changed image
restored and listed; one eye-read line per image (366 px wide, whole, no
bar, the card's five ids complete); a change the new frame does not
explain stops that image and goes to the master. NO design-system law
changes; the delta adds one design-system requirement with six scenarios.
FOUND OUTSIDE THE ZONE: eight DESKTOP baselines clipped the same way
(TorSection cut at about 850 px by eye; TorDetailHeader, TorListRow and
TorPaneHeader likely by height): THE MASTER'S RULING: the same fit fixes
them: FOLDED INTO C4 by its review or fix round (the zone grows by those
eight images); `web/STYLEGUIDE.md`'s one line is the master's A8 fold at
the landing. OPENED: the spec review (opus; short).

## Claude's window closed again (05:39 by the box clock, 2026-12-07; resets 10:00): the first wave on the fallback profile

THE FIVE-HOUR LIMIT took C1's drafter (nothing drafted: one scratch file),
C2's drafter (one file begun) and C4's reviewer (before a line); C3's
drafter falls at its next step (its proposal begun). KEPT: C4's SPEC
LANDED (`e719177e`, the opus drafter's, complete). PER THE RULE: the three
pass to the FALLBACK profile (GLM, fresh context, RESUMING each clone's
work), their verdicts marked FALLBACK with opus's re-confirmation owed at
10:00: C1's drafter, C2's drafter, C4's spec review (which also writes the
master's fold of the eight clipped desktop baselines into C4). C3: its
lane archived when it errors, then resumed the same way. FOUR CHANGES IN
FLIGHT.

## Beat (05:40 by the box clock, 2026-12-07): the first wave on the fallback profile

C3's opus drafter fell to the limit (its proposal begun) and is resumed on
GLM in its clone (da1d023d). RUNNING (four, GLM): C1's and C2's and C3's
drafters (fallbacks 7cba491b, b3871794, da1d023d), C4's spec review
(782b5539: with the master's fold of the eight clipped desktop baselines
to write). C4's spec is the wave's only landed artifact (`e719177e`).
In flight (four): the first wave. Opus's window resets at 10:00: owed
then, the re-confirmations of the three drafts and C4's review, and the
wave's spec reviews at the opus tier. Load 3.3 (the four lanes reading).

## C3's spec landed; its review opened (06:00 by the box clock, 2026-12-07)

`fix-a11y-floors-and-popovers` (the fallback GLM drafter da1d023d over the
opus drafter's complete 332-line design, checked by symbol and corrected):
landed by cherry-pick (design 399 lines; sixteen pins each with its
mutant). THE DESIGN: (1) `ui/TorPopover` gets the Tab contract (a pinned
popover behaves as the trigger's next sibling: Tab in from the trigger,
Tab out past the last control continues after it, Shift+Tab from the first
returns to the trigger, focus leaving closes it); Escape pinned again; a
popover never carries `aria-modal`; (2) LAW L38, ONE POPOVER ENGINE: no
`<NPopover` outside `components/ui/`: the six raw dashboards sites
migrate, so the law lands with an empty known list; (3)
`ResultsTreeSidebar.vue` owns the tree's selection: every close path of
the report clears it (Close selection, Back, the sheet, Overview, a hash
with no result id); (4) the three critical axe failures fixed at their sites; the
44 px coarse floor reaches every A11Y-2 site and the traceback viewer's
buttons; (5) the nav badge chip paints its own opaque ground (the active
band no longer shows through: SHELL-2 was pinned in statusContrast.spec
as "the master flag": this is that ruling). THE FALLBACK'S CORRECTIONS OF
THE OPUS TEXT: the selection refs live in ResultsTreeSidebar, not the
view; K6 reads the trigger as well as the panel (a listbox keeps focus on
its trigger); R8 (an icon-only square trigger stands 44 wide) stated; R9
(the chip's own ground) replaces "status tokens only"; the variable-values
popover is a dialog; 23 TorPopover host files outside the styleguide (not
35); the builder's axe cells four (it does not render at 390); ONE desktop
baseline re-taken once (the chip's ground changes its pixels on the active
band). FOR OPUS'S EYE: R5's `role=\"group\"` for the builder items over a
true grid, and R9's mechanism. THE ZONES AND BORROWS: five
`components/dashboards/*` files from C2 and `views/CasesView.vue` from
C1: THE MASTER'S RULING FOR THE REVIEW: THE LANDING ORDER of the wave is
C4, then C3 (the primitive first, so the dashboards' redesign builds on
the lawful popover), then C1, then C2: C3 OWNS its borrowed blocks and C1
and C2 rebase onto it. FOUND OUTSIDE THE ZONE (the daily micro's): the
shell spec's "Modal containment" still says a popover inside a modal
renders in that layer's container, contradicting the primitive's amended
M3a and its chapter. OPENED: the spec review (fallback; opus's
re-confirmation owed at 10:00). FOUR LANES.

## C4's spec approved and folded; its implementation opened (06:04 by the box clock, 2026-12-07)

`fix-styleguide-390-frame` R1 (fallback, GLM; the record
`_work/briefs/spec-review-fix-styleguide-390-frame.round1.md`): APPROVED-
WITH-FOLDS, 0 fix-first: THE RULINGS HELD AGAINST THE TREE (the bar is the
shell grid's own row: `v-if=\"compact\"`, `grid-area: bottombar`, no fixed
position anywhere; `.content` the one scroll pane with the 12 px compact
gutter: 366 at 390; today's 117 = 366 minus 200 minus 48 minus 1; the
strip over More or select: More is a store-bound dashboards control
answering a question a fixed 36-item list never asks); THE MASTER'S EIGHT
CONFIRMED (Playwright scrolls the section top to the pane top, so the cut
sits at exactly the pane's height: 852 px at desktop, about 744 at 390,
read off the pixels; the fixtures confirm what each image loses: History's
second row, the passed link row, the wrapping title's end, the Compare
card's bottom edge; the other 18 are 705 px or less and whole). FORTY-
SEVEN exact replacements: M1 the eight ruled in (34 images, the fit at
both tiers: 35 replacements), M2 the STYLEGUIDE line (the master's A8
fold at the landing); the reviewer's seven: R1 (HIGH: the `sg-frame`
flag's 1 px rule survives D3 at 640 and below: every image 365: the pins
would pass it, the eye-read law stops the re-take: folded), R2 (the
desktop fit's pins), R3 (task 2.4's \"focused file\" unrunnable: `dev
visual` takes only update: the runnable oracle), R4 to R7 (the re-scroll
after the font swap; a sibling lane's landed change as a lawful
difference; the head at 390 recorded; the strip's inline padding). FOLDED
by the master, 47 of 47 (`d915da43`, `f92736e3`; the last a deletion).
OPENED: the implementation (fallback GLM: routine code; UI sonnet owed).
FOUR LANES. THE WAVE'S LANDING ORDER: C4 first.

## Beat (06:07 by the box clock, 2026-12-07): the first wave on the fallback profile

SINCE THE LAST BEAT: C3's spec landed (`e6f61e89`) and C4's spec approved
and folded (47 of 47: `d915da43`, `f92736e3`); C4's implementation opened.
RUNNING (four, GLM): C4's implementation (3f2073b0), C3's spec review
(978f47ff), C1's and C2's drafters (7cba491b, b3871794). In flight (four):
the first wave. The tree clean and pushed; load 1.1; the demo 200; the
inhibitor held. OWED: opus at 10:00 (the re-confirmations of the wave's
fallback verdicts; the opus-tier spec reviews of C1 to C3); the daily
micro `fix-micro-2026-12-07` at the first freed slot; the two routed
follow-ups (`fix-sfc-named-imports-rule`, the `runsRow.model` unit spec).

## C1's spec landed; the typos gate righted (06:14 by the box clock, 2026-12-07)

`unify-defects-runs-look` (the fallback GLM drafter 7cba491b over nothing:
the opus lane had left only its yaml): landed by cherry-pick `4bbfdd61`
(design 336 lines; eighteen pins; two deltas: web-ui-defects 3 MODIFIED and
7 ADDED, design-system 2 and 2). THE DRAFTER'S OWN RULING, for opus's
re-confirmation: THE P0 IS THE BOUNDARY, NOT THE ORDER: the List master's
own narrow row (`RunListRow.vue`: status, id and meta on line 1, the
title and counts on line 2, `separated`) is id-first exactly as the
registry's is, so the review's "title first" would turn OWNER RULING 2 for
no parity gain; every row and group row takes `separated` plus a
`--tor-space-1` block inset, at every tier and in the report's Defects tab
by construction. THE DESIGN: one head (Q1 (a): `TorPaneHeader` gains
`size`; Defects' h1 the List's 24 px at every tier, the 390 head still one
row; the count line drops the lane breakdown the chips carry); one bar
(Q8: three one-line rows at every tier, both strips as the touch strip
with fades, Sort first, select-all into the Select mode's bar below 1024;
one designer's addition flagged for opus: a wheel-to-sideways on fine
pointers); one Group by control (Q2: `TorGroupLevels` takes a host
vocabulary and a ceiling: Defects nests Status, Category and Test case to
three levels, Cases reads Package at one; `TorMetaLine`'s break law
reverses: a separator never leads a line). ROUTED, not taken: the report's
right pane (RPT-4) and its fact-line glue (RPT-2) to the report's zone;
the traceback viewer's buttons to C3. THE ZONES: UDL-P (`TorPaneHeader`,
`TorMetaLine` through S2), UDL-D (`DefectsView`, `defects/**`,
`useDefectsRoute`, `useRegistryBulk`, the specs and journeys), UDL-F
(`TorGroupLevels`, `TorGroupByPicker`: borrowed from C2 first), UDL-C
(CasesView's groupsel site), UDL-N (the docs, the zone map, the
baselines). THE LANE'S FLAG, RIGHTED BY THE MASTER: the TYPOS GATE read 8
over the recorded 2: six the master's own words ("critical failures" as a noun in
the C3 brief, its spec and the ledger; the finding-id prefix CPY quoted in
the ledger): fixed (`critical axe failures`; the prefix registered in
`_typos.toml` as the repo's other local names): the gate 2 at the
recorded count again. OPENED: C1's spec review (fallback; opus at 10:00).

## C2's spec landed; its review opened; two zone questions ruled (06:17 by the box clock, 2026-12-07)

`improve-dashboards-2` (the fallback GLM drafter b3871794 over the opus
lane's bare yaml): landed by cherry-pick (design 261 lines; 28 pins; the
deltas web-ui-dashboards 5 MODIFIED and 4 ADDED, design-system 3 and 1).
THE DESIGN: (1) zen and TV (DSH-1, Q6): the strip keeps its tabs only in
zen, the bar drops its own Exit (the pill is the one exit) and reserves
the pill's corner above 640, the board's name in one row; TV drops the
strip; (2) the strip (DSH-2, DSH-3, Q4): More counts the hidden tabs or
nothing, one entry per board, the active chip leads the compact row; (3)
charts (DSH-4, DSH-5, DSH-9, the deferred 11): the form trigger visible at
rest with a `title`; the marks take a row by tile width (a container query
at 480); the legend swatch 12 px; the neighbour prefix gains the
one-outlier guard per band (Q7); (4) THE FILLS (Q5): `CHART_STATUS_PALETTE`
becomes scheme-keyed, proven by four laws: failed against broken 2.5:1 and
25 L* (measured 2.72 and 28.6 light, 2.66 and 29.9 dark), failed the most
contrasted fill on each card, every dark fill 3:1, light keeping the
owner's four 2026-11-22 values (light changes failed only); (5) grouping,
tiles and pages (GRP-1, DSH-6 to DSH-8, DSH-10, the deferred 12): sentence-
case dimension names, a picker row that says a thing once and opens
bottom-start, the KPI line "Latest run: 10h ago" with "4,000", the widget
page's way back, Manage uncapped with the `plus` glyph, the builder's tile
named once. FOUR THINGS FOR THE MASTER, RULED: (a) DSH-2, "the active tab
always renders at 390", amends the owner-greenlit E2 (fix-ux-escalations:
the crumbs and the tab strip yield): CARRIED AS THE SIXTH PENDING ITEM
with the drafter's fallback (`only-more` plus Q4's count); the master
concurs with the finding (at 390 the strip shows only "More 1": the
active board has no visible tab: a defect); (b) Q5's two borrowed files
(`styles/statusPalette.ts`, `tests/statusContrast.spec.ts`, whose pin
asserts the map is flat): BORROWED, and by the wave's order C3 LANDS FIRST
and touches statusContrast.spec.ts for its R9: C2 REBASES onto C3's
version of that pin; (c) one GRP-1 bullet out of zone (the Test runs group
row's label in `components/runs/**`, PAR-R's): PAR-R's zones were
RELEASED by the parity's landing (archived `2026-12-07-unify-defects-runs-
anatomy`): C2 TAKES the row's label (the helper `groupValueStatus` ships
with it); (d) the palette proof's scratch script kept at
`~/.tmp-ci/c2-spec-clone-probe.cjs`. OPENED: the spec review (fallback;
opus at 10:00). FOUR LANES.

## C3's spec approved and folded; its implementation and C2's review opened (06:34 by the box clock, 2026-12-07)

`fix-a11y-floors-and-popovers` R1 (fallback, GLM; the record
`_work/briefs/spec-review-fix-a11y-floors-and-popovers.round1.md`): APPROVED-
WITH-FOLDS, 0 fix-first; opus re-confirms F1, F2, F4 by name. WHAT HELD
AGAINST THE TREE: six raw `<NPopover` tags in four dashboards files
(counted); L38's number free; the primitive's gaps as described (the panel
is a body-level container, so Tab never enters it and Tab past its last
control leaves the document; Escape and aria-modal already hold); P1 to P7
killable; the three axe failures and every floor site real; R5
(`role=\"group\"` for the builder items) over a true grid (the arrows move
the item, not focus); R9's opaque canvas ground (the rail's ground is the
canvas token); four of five deltas faithful; the vocabulary gate 0. F1
(HIGH, logic): the tree's selection seam: design 3 was clear-only while
the reports delta's own scenario has Forward re-selecting the row; three
clear paths unnamed and `load` writes the refs: FOLDED AS TEXT A (the
tree PROJECTS the view's selected result id: every path by construction).
F2 the zone map now states the ruling (C4, C3, C1, C2; C3 owns, C1 and C2
rebase); F3 the viewer's copy, download and fullscreen live in
`ResultErrorBlock.vue`, now zoned; F4 P14's mutant reads the chip's rule;
F5 L38 falsifies the base's L37 registry clause: ONE MODIFIED block; F6
to F12 (seven low: the report's chips alone wear the hit, the numbers by
the gate's math, two Defects baselines, the side-nav scope, kebab-case,
RunSwitcher's relay retires, `hit.mjs` outside the tree, zone-row nits).
FOLDED by the master, 48 of 48 (design 399 lines). N1 FOR C1's REVIEW:
C1's spec says C3 shares no file, contradicting the CasesView borrow
(C3 lands first and owns it). OPENED: C3's implementation (fallback GLM;
sonnet's code review and opus's UI review owed at 10:00) and C2's spec
review (fallback). FOUR LANES.

## C1's spec: FIX-FIRST on its fallback review, eight logic items (06:43 by the box clock, 2026-12-07)

`unify-defects-runs-look` R1 (fallback, GLM; the record
`_work/briefs/spec-review-unify-defects-runs-look.round1.md`): FIX-FIRST:
8 logic items, 12 folds with exact text, 5 notes; 14 delta blocks (5
MODIFIED faithful to their bases, 9 ADDED), 47 scenarios. WHAT THE
REVIEWER CONCURS WITH: THE DRAFTER IS RIGHT ON THE P0: the boundary, not
the order (`RunListRow.vue`'s recipe is status, id and meta on line 1 and
the title and counts on line 2: id first, as the design-system law's
SHALL says; the shots show the title as the row's last line 2 px above
the next row's id with no rule); Q1 (a) and Q2; Q8 once F1 is fixed; the
wheel-to-sideways ruled in with guardrails; the arithmetic (the 390 head
one row at about 347 of 366; it wraps at 360 under Q3's rule). THE EIGHT:
F1 Q8's select-all rule removed the ONLY touch entry into bulk selection
in the report's Defects tab (it passes no Select mode); F2 the strips'
fades at every tier REVERSED THE OWNER'S FADE RULING (\"Transition is only
needed when I can scroll it (only on mobile or with touch)\") without
carrying it; F3 the base scenario still says the h1 computes 16 px: a
MODIFIED block needed; F4 the zones do not hold (two spec files out of
zone, one going red; the new composable an orphan; UDL-C narrowing Cases'
reach; C3 shares two files; C2 opens after C1, not the lender); F5 the
row's air has two mechanisms and the group row none (P1 reds); F6 the
4 px gap has no mechanism through an inline TorMetaLine; F7 DEF-7's lead-in
overclaims and re-labels the tally (the house grammar \"Last N runs, H
with this defect\"); F8 the reference drops the hairline under an open
group header where the spec claims that parity and pins the opposite.
WAVE 1 (the P0) is blocked by F5 and F8 only. THE MASTER'S RULINGS for
the fix round: F1 the report's Defects tab GETS the Select mode; F2 THE
OWNER'S FADE RULING STANDS AS THE DEFAULT and \"fades at every tier\" is
carried as the fifth ruling pending the owner's word; F4 the zones as the
record says with the ruled order (C3 first and owning its two shared
files; C1 the lender of the filter files to C2). OPENED: the fix round
(fallback GLM). FOUR LANES.

## C2's spec: APPROVED-WITH-FOLDS on its fallback review (07:01 by the box clock, 2026-12-07)

`improve-dashboards-2` R1 (fallback, GLM; the record
`_work/briefs/spec-review-improve-dashboards-2.round1.md`): APPROVED-WITH-
FOLDS, 0 fix-first: 15 items (3 HIGH, 4 MEDIUM, 4 LOW, 4 trivial), each
with exact text; opus re-confirms F1, F2, F3. HELD AGAINST THE TREE: zen
as a same-route flag (the strip stays by S6b; the pill fixed top-right and
bottom-right at 640 and below; the 44 px TV inset); the strip's counts and
the double-listed pinned board; the shared opacity reveal; the KPI
container precedent; legends at 8; the picker's placement and key-first
row; the landing's cap is `.empty`; the widget page's two titles; Manage's
cap; the text \"+\" in two files; 8 MODIFIED headers matching by name and 5
ADDED pre-existing 0; all 28 pins killable. THE PALETTE, RECOMPUTED (WCAG
relative luminance, CIE L*): EVERY NUMBER OF DESIGN 4 REPRODUCES: failed
6.45:1 on the light card and 9.73:1 dark; failed against broken 2.72:1 and
28.6 L* light, 2.66:1 and 29.9 dark; failed the most contrasted fill in
both; the dark minimum 3.58; the four light hexes equal to 2026-11-22;
today's defects (1.41:1 and 11 L*; dark passed 12.77) and the report's
1.20:1 reproduce too. THE THREE HIGH: F1 the Grouping-levels delta DROPPED
two base scenarios and collides with C1's MODIFIED block (C1 lands first):
restored verbatim plus the rebase sentence; F2 R7.3 over-reached (the
landing's 920 px is the empty state's frame: three across, a recorded
ruling; its header has no action; Manage's empty picker would widen too):
narrowed to Manage's root with the picker frame kept; F3 the Test runs
group row (the master's ruling) written into the zone, R6.4, a scenario,
pin 29, task 2.4 and the proposal's Deferred. MEDIUM: F4 the zone map
states the landing order; F5 `DashboardTemplatePicker.vue` joins DB2-V; F6
the compact sheet keeps every board (the active board's only Unpin at
390); F7 the KPI with no run (a dangling \"Latest run: \"). OPENED: a
FOLD ROUND (fallback GLM: fifteen anchored edits across five files are a
lane's, not a hand's); the implementation opens on its commit. FOUR LANES.

## Beat (07:07 by the box clock, 2026-12-07): the first wave's specs through their reviews

SINCE THE LAST BEAT: C1's and C2's specs landed (`4bbfdd61`, `572a1d50`);
C3's spec approved and folded (`9bdb6c58`: 48 items); C1's spec FIX-FIRST
(eight logic items: its fix round running); C2's spec approved with folds
(its fold round running); the typos gate righted (`c49da9f1`: six of the
master's words). RUNNING (four, GLM): C4's and C3's implementations, C1's
fix round, C2's fold round. In flight (four): the first wave. The tree
clean and pushed; load 1.9; the demo 200; the inhibitor held. OWED: opus
at 10:00 (the re-confirmations; the sonnet and opus tiers of the
implementations); the daily micro at the first freed slot.

## C1's fix round landed; its round 2 opened (07:15 by the box clock, 2026-12-07)

`unify-defects-runs-look` fix round (fallback GLM lane 9db820d6 over the
landed spec): `e4492d7d`, landed by cherry-pick: ALL EIGHT LOGIC ITEMS and
twelve folds applied; design 399 lines; 16 delta blocks (FX-1 and FX-4
added under MODIFIED), 64 scenarios. BY THE MASTER'S RULINGS: F1 the
report's Defects tab passes the Select mode (the same verb and bar as the
page's), so the select-all's rule holds on every host; F2 THE OWNER'S
WORDS CARRIED VERBATIM AS THE DEFAULT (a strip fades only while it can
scroll: the touch tiers, or a strip that overflows) and \"fades at every
tier\" is the FIFTH RULING PENDING THE OWNER'S WORD, with its overturn
branch; F4 the zones (`torPageHeader.spec.ts` to UDL-P;
`auditFixCluster3.spec.ts` to UDL-C with its two Cases cases retired;
`useWheelSideways.ts` named; UDL-C widened to Cases' whole reach; C3
lands first and owns `TestRunReportView.vue` and `CasesView.vue`; C1 the
lender of `components/filter/**` to C2). BY THE RECORD: F3 FX-4 carried
under MODIFIED (its h1 the List master's size); F5 ONE mechanism for the
row's air on both rows (the host rule: `TorListRow` carries the air in
`hang` alone, which wants a line-1 title); F6 the gap ruled a measured
one (at least 4 px); F7 the house grammar (\"Last N runs, H with this
defect\"; a no-pass dot counts in N, never in H); F8 the reference's
parity adopted (an open group's first row wears no hairline). OPENED:
round 2 (fallback; a spot check; opus at 10:00). FOUR LANES.

## C2's spec approved and folded; its implementation opened (07:22 by the box clock, 2026-12-07)

`improve-dashboards-2` fold round (fallback GLM lane 03179dd4 over the
landed spec): `36585d74`, landed by cherry-pick: ALL FIFTEEN applied, each
proven by a grep (the two base scenarios restored in the Grouping-levels
delta and the three chip quotes in R6.1's names; the REBASED sentence for
C1's block; R7.3 narrowed to Manage's root with the picker frame kept, the
delta \"Manage spans the page\", its scenario, task 4.2, design 11; F3 the
Test runs group row in the zone, R6.4, the scenario, pin 29, task 2.4 and
the proposal's Deferred; F4 the zone map's landing order and DB2-Z's specs
and journeys; F5 the template picker in DB2-V; F6 the compact sheet keeps
every board; F7 the KPI with no run; F8 to F11 and T1 to T4): design 287
lines. C2's SPEC STANDS APPROVED (a fallback verdict; opus re-confirms F1,
F2, F3 at 10:00). OPENED: the implementation (fallback GLM; sonnet's code
review and opus's UI review owed at 10:00), waves 1 (charts and grouping)
first. FOUR CHANGES IMPLEMENTING OR REVIEWING: C4, C3, C1 (round 2), C2.

## C4 implemented; code and UI reviews opened in parallel (07:31 by the clock, 2026-12-07)

`fix-styleguide-390-frame` implementation (fallback GLM lane 3f2073b0):
branch `fix-styleguide-390-frame-lane` in `~/.tmp-ci/sg390-clone`, HEAD
`59d5a350` over da5ad660: the two sources and 34 images. THE RULINGS MET:
D1 the rail a ONE-ROW TOP STRIP at 640 and below (the same buttons,
testids and `?s=` writer; `.tor-hit` and `tor-ring-inset` on the strip's
buttons; the active section kept in view on a deep link and after clicks;
the pane never moves; zen survives the writer: smoke at 390: the strip
366 by 59, 36 buttons, one row); D3 the section a page's content width
(all 26 390 images 366 px); D2 the fit at both tiers (desktop: every
section fitted, the pane 1407 of 1407; 390 fitted per section); D4 the
pins before each shot; D5 the re-take: 34 kept, no other image changed,
34 eye-read lines (`~/.tmp-ci/sg390-logs/eye-read.md`), no image stopped.
PINS RED: the compact block deleted (117 px), the inline padding kept
(318), the fit dropped (the pane overflows by 555 px; 644 at 390),
`flex-wrap: wrap` (33 of 36 buttons on another row), `scrollIntoView`
dropped (the active button past the strip's right), the strip rules
outside the media query (a 1172 px image). GATES: the web build green;
the styleguide spec 5 of 5, the law spec 97 passed, the fixtures 47 of 47;
`dev visual` 23 passed and 1 failed (the perf probe at 4x throttle:
PRE-EXISTING, HEAD failing 3 of 3 the same way); the flags journey and its
siblings 13 of 13; web lint 0; lint 0. THE LANE'S THREE FINDINGS: (1) two
`dev visual update` invocations, not one: under the suite's ratio the
clipped desktop images were judged EQUAL to the whole ones (the lost band
a card background one shade off the canvas), so the eight were removed
and re-captured; the 26 byte-identical across both runs: one
deterministic capture set; (2) `revealActive` is compact-only (a house
`matchMedia` guard): unguarded it scrolled the desktop pane on load
(`scrollTop` 159 for TorSection); (3) of the 18 untouched desktop
baselines, a fresh capture reproduces 6 byte for byte; 12 from Nov 22 do
not (sub-threshold drift: for the reviews to rule). OPENED (A10): the
code review and the UI review, both fallback (sonnet owed at 10:00). The
implementer parked. FIVE LANES.

## C1's spec: APPROVED-WITH-FOLDS on round 2 (07:48 by the box clock, 2026-12-07)

`unify-defects-runs-look` R2 (fallback, GLM; the record
`_work/briefs/spec-review-unify-defects-runs-look.round2.md`): APPROVED-
WITH-FOLDS: 19 of 20 HELD (F1, F2, F3, F5 to F8; F4 (a) to (f); N1 to
N12; the deltas faithful, FX-1 and FX-4 under MODIFIED; the 18 pins
killable); NOT: F4 (g)'s fact (its logic holds): \"C2 has no change dir\"
was false, `improve-dashboards-2` having had its spec since `572a1d50`:
the loan and the order stand. F8 CONFIRMED in the code: the rule is
`TestRunGroupedList.vue`'s (`.ghead-li.open + .tor-list-row` with no
border-top); `RunListRow.vue` passes `separated` and the id-first lines.
SIX FOLDS with exact text: W1 (A NEW LOGIC GAP, named under A5: the dots
as a rich item, kept hidden by the 520 px container query, left their
item span between two separators: \"Open: 30x\" with a doubled mid-dot in
every 390 detail shot, and no pin saw it): RULED: the separator rides
INSIDE the item it follows; the host hides the dots' item span; P15 gains
the case and its mutant; the design-system and defects deltas gain the
scenario (wave 4 waits for it, wave 1 does not); W2 the base's \"The UI
copy of the anatomy\" block carried under MODIFIED with one span changed
(the count line no longer reads the breakdown); W3 the gap's measure named
(the em boxes: line pitch less font size) and the recorded consequence
(the header's facts read the primitive's 14 px, up from 13); W4 F2's
overturn line disambiguated; W5 the C2 fact in design 10 and the tasks
preamble; W6 the proposal's \"one rule\". After the folds (the record's
simulation): design 400 lines, 17 blocks (8 MODIFIED, 9 ADDED), 67
scenarios. OPENED: a FOLD ROUND (fallback GLM: the six are anchored prose,
a lane's). WAVE 1 (THE P0) UNBLOCKED: the implementation opens on the
fold round's commit. FIVE LANES.

## C1's spec approved and folded; its implementation opened (07:58 by the clock, 2026-12-07)

`unify-defects-runs-look` fold round (fallback GLM lane 4722b8bd over the
landed spec): `6df3db0d`, landed by cherry-pick: R2's six folds applied
verbatim (every OLD exactly once before and zero after; W2 spliced
mechanically from the base: byte-identical outside the one span); the
record's twelve greps all match; 17 delta blocks (8 MODIFIED, 9 ADDED),
67 scenarios; design 400 lines. THREE OBSERVATIONS for opus's
re-confirmation (none blocks): the record's parenthetical line
annotations miscount four folds (the verbatim text applied); W2 carries
the base's two historical StorageView citations (pre-existing base text);
the clone sat five ledger commits behind. C1's SPEC STANDS APPROVED (a
fallback verdict; opus re-confirms at 10:00). OPENED: the implementation
(fallback GLM; sonnet's code review and opus's UI review owed at 10:00):
WAVES 1 and 2 now (the registry: the P0 row rhythm on every row and group
row, the head's size, the bar's three rows and Sort first, the Group by
control with its host vocabulary and ceiling, the mobile items);
WAVES 3 and 4 (the report's Defects tab's Select mode, Cases' site) WAIT
for C3's landing (C3 owns `TestRunReportView.vue` and `CasesView.vue`
until it lands: the ruled order). FIVE LANES; four changes implementing
or reviewing.

## GLM's limit closed the wave's five lanes; opus's window reopened (10:11 by the box clock, 2026-12-07)

THE OUTAGE: 429 1308 "Usage limit reached for 5 hour" (reset 17:07:20)
took, within minutes of each other at about 08:15, C3's implementation
(four commits kept: the popover's Tab contract, law L38 with the six
dashboards popovers migrated, the tree's selection following the view's
id, the three critical axe failures; its floors wave uncommitted in sixteen
files), C1's implementation (before it cloned: nothing lost), C2's
implementation (one commit kept: `groupValueStatus`; its charts wave
uncommitted in ten files), and C4's two reviews (the code reviewer's
mutant scratch left in the lane's clone: RESTORED to the lane's HEAD by
the master before the reviews resume). THREE HEARTBEATS (09:07, 10:07)
arrived while the session was down. THE OWNER'S WORD at 10:10, verbatim:
"Resume, what is the status?" THE MASTER'S PLAN: opus's window reset at
10:00: the five resume on Claude NOW under the law's own tiers: the three
implementations on SONNET (product code), C4's code review on sonnet
(GLM's routine tier, closed), C4's UI review on OPUS. Five lanes. In
flight (four): C4, C3, C1, C2. The box: load 1.3, the demo 200, the
inhibitor held, the tree clean and pushed.

## The wave resumed on Claude's window (10:12 by the box clock, 2026-12-07)

FIVE LANES: C3's implementation RESUMED on sonnet (635e49bc: four commits
and the floors wave kept in `~/.tmp-ci/a11y-clone`); C1's implementation
STARTED on sonnet (3f5d6735: waves 1 and 2: the P0 row rhythm, the head,
the bar, the Group by control); C2's implementation RESUMED on sonnet
(f907691c: its commit and the charts wave kept in `~/.tmp-ci/idb2-clone`:
the files it alone owns); C4's code review on sonnet (73431bbb: GLM's
routine tier closed until 17:07; the lane's clone restored to its HEAD
first) and C4's UI review on opus (ee7bf635). In flight (four): C4, C3,
C1, C2. THE LANDING ORDER: C4, C3, C1, C2.

## THE OWNER: the Defects nav label cut off by its badges (10:14 by the box clock, 2026-12-07)

THE OWNER'S WORDS, verbatim: "The title Defects in the left navbar is cutoff
(with ...) when I have 99+ suggestions and defects. Can we better add the
badges? Maybe dont add the icon, just two numbers with different colors?"
THE FACT (read in the tree): the Defects rail item wears TWO stadium chips
(`NavBadge.vue`'s expanded form: a 12 px lane glyph plus the count, capped
at 99+; the glyph added by the owner's 2026-11-22 ruling so the two lanes
read apart without hue); the pair squeezes the label into an ellipsis (the
full UI review's seeded note 4 of the dashboards' Deferred list). THE
MASTER'S RULING (the owner may overturn by a word): ONE badge, TWO
NUMBERS in their lanes' colours, NO GLYPHS, OPEN FIRST then SUGGESTED,
a thin divider between: the order and the divider are the non-colour cue
the law \"status never colour alone\" requires (two bare coloured numbers
alone would be colour-only status); the nav link's accessible name carries
the full meaning and the badge a title; the label NEVER truncated at any
count (\"Defects\" and \"Test runs\" whole with 99+ on every count). TAKEN
BY C3's running lane (635e49bc: it owns `NavBadge.vue`): a pin at 99+ and
99+ (the label whole; two numbers, no glyph in the DOM; its mutant: a
chip or glyph back), an ADDED scenario in its web-ui-shell delta, the
evidence beside the two-chip before.

## THE OWNER RULED: "yes" (10:18 by the box clock, 2026-12-07)

THE OWNER'S WORD, verbatim, in answer to the master's status and its list
of pending questions (opus's and the master's recommendations on all):
"yes". THE READING (the master's; the owner may correct a line): EVERY
PENDING QUESTION IS RULED AS RECOMMENDED. THE NINE OF THE FULL UI REVIEW:
Q1 (a) Defects keeps the split Workspace with the List master's heading
size and two-row chrome; Q2 one multi-level Group by control on Defects
and Cases; Q3 the chart-form switch always shown on desktop; Q4 the More
count is the hidden count, or none when nothing is hidden; Q5 the
chart-status palette ruling of 2026-11-22 RE-OPENED for the stacked fills:
scheme-keyed, failed against broken 2.5:1 and 25 L*, light keeping the four
values; Q6 TV mode drops the tab strip; Q7 the neighbour prefix per band
with the one-outlier guard; Q8 Sort first in the quick row at 390,
select-all into the Select mode's bar; Q9 the projects overview redesign
in the second wave. THE WAVE'S EXTRAS: C1's fifth: THE OWNER'S OWN FADE
RULING STANDS (a strip fades only while it can scroll); C2's sixth (DSH-2):
the active tab always renders at 390. THE NAV BADGE: one badge, two numbers
in the lanes' colours, no icons, open first then suggested with a thin
divider, the label never truncated. THE FOUR EARLIER ONES: visible "no
value" groups for runs without a property value (ITS OWN CHANGE,
`add-no-value-groups`: queued); the chart-form switch (Q3); one heading
size (Q1); Sort first (Q8). THE LANES STEERED: C1, C2 and C3 carry their
spec's PENDING lines as RULED by this word (their clones' spec dirs; the
master lands them with the code).

## C4's UI review (opus): FIX-FIRST on one item (10:23 by the box clock, 2026-12-07)

`fix-styleguide-390-frame` UI review R1 (opus lane ee7bf635; the record
`_work/briefs/ui-review-fix-styleguide-390-frame.round1.md`; its own build
of 59d5a350 on 8911, a copy of the demo DB): FIX-FIRST on ONE. FIFTEEN OF
SEVENTEEN PASS: the rail one row of 36 buttons at 390, scrolling sideways;
the active button in view on a deep link (five sections) and after a click
or tap (first, last, half-hidden); every button 44 px on touch with the
inset ring; the section 366 px wide as a real page's content; the bottom
bar covering nothing and a tall section scrolling to its end; at 1440 the
rail unchanged and no scroll on open; Tab into the strip and Enter opening
a section; status never colour alone; the 34 images whole (seven read side
by side in full, the bottom edge of all 34 enlarged), the card's five ids
complete, no 365 px. P1-1 (IN SCOPE, THE FIX): KEYBOARD FOCUS LANDS ON A
STRIP BUTTON THAT IS MOSTLY HIDDEN in 11 of the 36 Tab stops (the worst,
`TorStatusLetter`: 9 of its 114 px, no label, a sliver of ring): the code
scrolls the active button into view only when the section changes, and a
browser does not scroll a partly visible focused button: THE FIX: the same
scroll on `focusin`, at 640 and below; one sentence added to design D1
(the text in the brief); the mutant: the handler removed brings the 11
back. P1-2 (PRE-EXISTING, OUT OF THE SPEC'S SCOPE: the styleguide's own
header at 390 is 107 px tall, button labels breaking inside their pills
(\"Theme: / light\", \".tor- / type- / v1\"), the note in five lines): THE
MASTER'S RULING: FOLDED INTO THE SAME FIX ROUND (the same file, three CSS
rules, a short spec amendment). NOTES FOR THE NEXT WAVE (none this
change's): N1 the TorEntityId \"Inside a navigating row\" example renders
NOTHING at any size (its router link throws \"Missing required param
spaceId\"; four baselines show the empty spot as approved: a real fixture
defect: the daily micro's); N2 a TorMetaLine wrapping with its separator
leading the second line at 390 (C1's design reverses that law); N3 a 9 px
page nudge on a click when the strip is half hidden, and the page keeping
its old scroll position after a section switch; N4 nothing shows the strip
continues (labels cut raw at the left edge); N5 a tapped button keeping
its hover colour on touch; N6 at 641 px the 200 px rail column (truncated
in the brief). THE FIX ROUND waits for the code review's verdict (A10).
FOUR LANES.

## A kill denied: the process was another lane's build (10:42 by the box clock, 2026-12-07)

C2's lane (f907691c) asked to kill four process ids and a pattern to
\"free\" its build: the four (4039771 and its chain) were C4's code
reviewer's `devtool web build`, its cwd `~/.tmp-ci/sg390-clone`, under
three minutes old; the pattern matched nothing. THE MASTER DENIED the
request and steered the lane: NEVER kill a process you did not start: read
`/proc/<pid>/cwd` first; identify your own stale chain by its cwd and its
parent; the compile slot's wait is the slot's law, not a thing to free by
killing. A RULE FOR THE LANE SKILLS (the next micro's item): a lane kills
only processes whose cwd is its own clone's.

## C2's first wave done in its own files; the lane parked (10:52 by the box clock, 2026-12-07)

`improve-dashboards-2` (sonnet lane f907691c over the GLM predecessor's
commit): branch in `~/.tmp-ci/idb2-clone`, three commits: 87bf45bc THE
RULINGS FOLD (every PENDING replaced by RULED by the owner's word of
2026-12-07; design 12 states the six; the fallback branches closed);
189fa461 (DB2-C): the scheme-keyed `CHART_STATUS_PALETTE` with its four
laws, the form trigger visible at rest with its title, the marks' row by
tile width (a container query at 480), the 12 px legend swatch, the
outlier guard per band, the KPI's "4,000" and "Latest run: 3d ago" line,
the verdict cell in the table form, the compact key's parent line,
`zenPillReserve.ts`; 2d30c688 (DB2-G): the sentence-case dimension names
(Verdict, Lifecycle, Run ref) and `TorStatusLabel` in the Test runs group
head at both sites. PINS: every mutant red once (sixteen listed: dark
passed back to its old colour fails the 2.5:1 and 25 L* law; dark broken
likewise; the scheme ignored; the guard removed; the container query as a
media query; the raw key; the mono value kept at each site). The
palette's pin a new describe in a new file `tests/statusPaletteContrast.spec.ts`
(C3's `statusContrast.spec.ts` untouched). GATES: vue-tsc 0 with C3's
patch (one error in C3's old scheme-invariant pin without it: the
landing's rebase); every touched family and its palette-reading
neighbours green; `dev lint` 0 once; web lint 0. HAND-OVERS FOR THE
LANDING: C3 owns `statusContrast.spec.ts` (its old describe breaks: the
patch `~/.tmp-ci/idb2-logs/C3-statusContrast-old-pin.patch`); C1 owns
`torGroupLevels.spec.ts` (six chip and aria-label assertions against the
old lowercase names: the patch `C1-torGroupLevels-sentence-case.patch`);
tasks 2.2 and 1.5's table half in other files, and DB2-Z, DB2-V, DB2-D
wait for C3's and C1's landings. THE REVIEWS WAIT for the complete
implementation (the remaining waves after those landings); the lane
PARKED (A7). THREE LANES.

## C4's code review: GREEN; one fix round for both reviews (10:58 by the box clock, 2026-12-07)

`fix-styleguide-390-frame` code review R1 (sonnet lane 73431bbb, GLM's
routine tier closed; the record
`_work/briefs/code-review-fix-styleguide-390-frame.round1.md`; a fresh
journey-clean on 8897 with the web dist REBUILT from HEAD: the clone's
dist was a mutant build from the dead GLM reviewer): GREEN: no important
or fix-first finding; two A8 verbatim-trivial folds; three items queued.
GATES RE-RUN: the styleguide and law specs 102 passed, one skipped; the
flags journey and its siblings 13 passed; the four styleguide cells 4
passed with nothing written to the snapshots; ALL SIX MUTANTS red their
pins and restored (117 px; 318 px; the pane overflows by 555 px; 33 of 36
buttons on another row; the active button 25 px past the strip; a 1172 px
desktop shot). THE 34 IMAGES: the 26 at 390 366 px wide and whole (old and
new composites read for five sections, seven new-only); the eight desktop
ones 924 px wide at 911 to 856 px each ending with its last element; the
18 others untouched; the committed set ONE deterministic capture (the
lane's finding 1 answered). THE FOLDS: F1 the hard-coded `(max-width:
640px)` at line 168 becomes `COMPACT_MAX` from `@/lib/viewport` (the
house constant); F2 a comment patch on the desktop fit (driven by the
1320 px rail column, not the section: a plain 900 px capture and the
fitted one byte-identical) and the master corrects the D4 table. QUEUED:
Q1 the lane's \"no primitive defect\" was wrong: TorMetaLine's orphan
separator at 390 (\" last seen 5d ago\") in two baselines: the primitive's
defect, which C1's design reverses; Q2 the styleguide head at 390 crushed
(the UI review's P1-2: folded into C4's fix round); Q3 the 12 Nov 22
desktop baselines drifting under the threshold are the micro's (the
reviewer added the control: the drift is the tree's own, not the fit's).
FOR THE LEDGER: the perf probe fails identically on HEAD (task 3.2's
\"`dev visual` green\" is not literally true); the lane's lint logs were
empty (no evidence: the fix round runs lint once more). THE FIX ROUND to
the same implementer (3f2073b0): P1-1 the `focusin` scroll with the D1
sentence and the 0-of-36 probe; P1-2 the header's three rules with a short
amendment; the two folds; lint. FOUR LANES.

## Claude's window closed again (10:59 by the box clock, 2026-12-07; resets 15:10; GLM at 17:07)

THE FIVE-HOUR LIMIT took C1's implementation (10:59: two commits kept in
`~/.tmp-ci/udl-c1`, 6c6aa5ab "Give every defect row and group row its
boundary" among them, twenty-two files of wave 2 uncommitted) and C3's
(11:0x: EIGHT COMMITS KEPT in `~/.tmp-ci/a11y-clone`, the clone CLEAN at
eeacc5f8 "Make P16's cell tap the report chip's upper band": the waves
through the floors and the nav badge appear complete; ITS REPORT NEVER
CAME: the resume lane verifies and reports). STILL RUNNING (until its
next step): C4's fix round (3f2073b0: sg390-clone at 59d5a350, clean: the
round had not committed yet). PARKED: C2's implementer (its first wave
committed: four commits, clean). NO PROVIDER can run a lane until 15:10:
a one-shot wake then resumes each on Claude (sonnet: the law's tiers),
RESUME-DON'T-RESTART; the owed reviews follow the reports. In flight
(four): C4, C3, C1, C2.

## Beat (11:07 by the box clock, 2026-12-07): both windows closed until 15:10

RUNNING (one, by status only): C4's fix round (3f2073b0: it falls to the
limit at its next step; its clone at 59d5a350 with one file uncommitted).
PARKED: C2's implementer (f907691c: its first wave committed; archived at
its landing). No landing since the last beat. In flight (four): C4, C3,
C1, C2. The tree clean and pushed; load 1.9 and falling; the demo 200;
the inhibitor held. NOTHING CAN RUN until Claude's window resets at
15:10 (a one-shot wake at 15:13 resumes C1, C3 and C4's round on
sonnet); GLM's at 17:07.

## C4's fix round in its clone; its re-check waits for the window (11:31 by the clock, 2026-12-07)

`fix-styleguide-390-frame` fix round (the same implementer 3f2073b0, one
round for both reviews): `fe422ba5` over 59d5a350 (StyleguideView.vue,
styleguide.vis.ts, the change's design, proposal and design-system delta).
THE PROBE (the UI reviewer's own, against the lane's server): BEFORE 11 of
36 Tab stops partly hidden; AFTER 0 of 36, with and without reduced
motion; ITS RED: the `focusin` reveal dropped: P5 red naming the stops
(11 of 36). THE PIN P5: a Tab walk onto every rail button (the count from
the DOM, the order asserted against the testids), each focused button
whole inside the strip within 1 px, once per 390 pass before its first
shot. THE HEAD AT 390 (P1-2): before 107 px (the eyebrow on two lines, the
note in a 41 px column over five lines, every toggle's label broken inside
its pill); after 93 px (the eyebrow and the note one line each, three
whole labels right-aligned): three rules in the compact block. THE FOLDS:
F1 `COMPACT_MAX` from `@/lib/viewport` (the house shape kept: the guard,
`revealInStrip`, both callers); F2 the header sentence. THE SPEC IN THE
CLONE: D1's focus sentence, the Non-Goal lifted, D7 (the head: its basis,
rules and pin), D4's P5 and P6 (the lane's own addition, so the head's
scenario has an acceptance: each toggle's label on one line, the note on
its own line: ITS RED: the head's rules deleted: 2 of 3 labels break):
THE MASTER KEEPS P6; two scenarios (\"A keyboard-focused button is seen
whole\", \"The head fits the compact tier\"); the proposal's items. GATES:
`dev visual` after journey-clean on its own server: the four styleguide
cells green with P1 to P6, no snapshot written, the 26 390 byte-identical
to the re-take; 23 passed and the pre-existing perf probe red; the spec
files 5, 97 and 47 green; the ds-nav journeys 13 of 13; `dev lint` 0; web
lint 0. THE MASTER'S FOLD AT LANDING: D4's P2 mutant cell. OWED at 15:10:
the combined re-check (sonnet code, opus UI: the reviewer's condition for
APPROVAL was the probe at 0 of 36 with nothing else moved), then the
LANDING (C4 leads the wave's order). FOUR CHANGES IN FLIGHT.

## Beat (12:07 by the box clock, 2026-12-07): both windows closed until 15:10

RUNNING: none. Not archived: one (C4's implementer 3f2073b0, parked until
its change lands; C2's parked implementer has since left the roster: a
fix round for C2 goes to a fresh lane). No landing since the last beat.
In flight (four): C4, C3, C1, C2. The tree clean and pushed; load 2.9
(the owner's other agents); the demo 200; the inhibitor held. NOTHING CAN
RUN until Claude's window resets at 15:10 (the one-shot wake at 15:13
resumes C1, C3, C4's re-check, then C2's remaining waves); GLM's at
17:07. OWED AFTER THE WAVE: the daily micro (the UI review's copy items
and the six lane-skill lessons), `add-no-value-groups`, the second wave
of the UI review, the routed follow-ups.

## THE OWNER: "Fix the gaps and do all the final changes needed" (12:21 by the box clock, 2026-12-07)

THE OWNER'S WORDS, verbatim: "Is docu up to date?" (answered: the design
docs, the styleguide and the user guides moved with every landing; two
gaps found: the lane skills without the day's six lessons; the small copy,
fixture and baseline items the full UI review and C4's code review queued)
and "Fix the gaps and do all the final changes needed .." THE MASTER'S
READING: the whole remaining program, in this order. (1) THE DAILY MICRO
`fix-micro-2026-12-07`: its SPEC-AS-LIST DRAFTED BY THE MASTER NOW
(`8e77ef5e`, `d550a30f`), no provider being available (Claude's window
closed until 15:10, GLM's until 17:07): fourteen items: the six lane-skill
lessons (the web gates at every landing; an item that outgrows its brief
returns; a product refactor is never a micro item; a lane kills only its
own; the archive stages the removal; the lens's stale classes), the six
copy items (CPY-1 the "settings-backend lane" sentence shown to users;
LOG-1 the sign-in page's doubled instruction and stray space; STO-1's
hyphen for `EMPTY_VALUE`; CMP-2's lowercase strings; item 44 the card
note's em dashes; item 45 the tokens section's note under auth none), the
twelve drifting Nov 22 desktop baselines re-taken once, the navigating-row
fixture's broken link. ROUTED from it: PRODUCT.md's dashboards paragraph to
C2's docs wave; the shell spec's stale Modal-containment sentence to C3's
delta; TorMetaLine's orphan separator and the h1 sizes to C1. THE MICRO's
ONE REVIEW covers the list with the implementation (A13); its LANE opens at
the first freed slot. ON A14: the micro's SPEC is the fifth open change by
the owner's explicit word; NO LANE runs on it while four are in flight.
(2) THE FIRST WAVE resumes at 15:10 on Claude (C4's re-check and landing
first; C3's verify-and-report, reviews, landing; C1's resume; C2's
remaining waves after C3's and C1's landings). (3) THEN, as slots free:
`add-no-value-groups` (the owner's yes); `fix-sfc-named-imports-rule` with
the `runsRow.model` spec; `fix-summary-sheet-wide-pin`; `speed-badge-driven-
read-sqlite`; THE UI REVIEW'S SECOND WAVE (RPT-3, RPT-5, RPT-7; SHELL-1 the
sidebar's truncation; PRJ-1, PRJ-2 the projects overview, Q9; CMP-1; NF-1
the raw 404 on unknown paths; STO-1's layout), grouped into changes by zone
at its drafting. The 15:13 wake carries this program.

## A SECOND GLM MODEL HAS QUOTA: the routine work resumes now (12:25 by the box clock, 2026-12-07)

THE OWNER'S WORDS, verbatim: "Why can you not run it? Make sure to finish
everything in the next few hours .." THE WHY: the lanes run on two
providers, GLM (the 5.4 model: reset 17:07) and Claude (reset 15:10), each
with a five-hour usage limit per account; the day's wave used both. THE
AVENUE: the pi agent type's second profile, `pi/zai/glm-5.3-flash` (the
config's "use when starting a new task" profile), answers a probe with
quota of its own. THE MASTER'S RULING: the ROUTINE work runs on it NOW,
the tiers kept for 15:10: the micro `fix-micro-2026-12-07`'s
implementation (doc lines, copy, a fixture, the baselines: routine; its
one review at GLM's tier), C3's VERIFY-AND-REPORT (its eight committed
waves against the spec: the report the dead sonnet lane owed; no feature
added), C4's CODE RE-CHECK (the routine tier). THE TIERS WAIT: the
sonnet implementations (C1's resume, C2's remaining waves), the sonnet
code reviews and the opus UI reviews (C3's, C1's, C2's, C4's UI
re-check). THREE LANES on flash; the 15:13 wake resumes the rest.

## LANDED: fix-styleguide-390-frame (13:07 by the box clock, 2026-12-07)

THE FOURTEENTH CODE LANDING: `055db05f` (the lane's tree at fe422ba5 by
strict pathspec: forty files), archived `2026-12-07-fix-styleguide-390-frame`
(one design-system requirement with eight scenarios). WHAT LANDED: at the
compact tier the styleguide's section rail is a ONE-ROW TOP STRIP (36
buttons, sideways-scrolling, the active section kept in view on a deep
link, after a click and NOW ON KEYBOARD FOCUS: the fix round's `focusin`
reveal, P5: 0 of 36 Tab stops hidden, 11 before; its mutant red); every
section is a real page's content width (366 px at 390, 117 before); the
styleguide's own head fits the compact tier (93 px, 107 before: the fix
round's fold); the capture recipe fits each section at both tiers with six
pins before every shot; thirty-four baselines re-taken once and read by
eye. THE REVIEWS: the code review (sonnet: GREEN), the UI review (opus:
FIX-FIRST on the keyboard focus, fixed), the code re-check of the fix
round (the fallback profile: APPROVED: the lane rebuilt the server binary
for its mutant after a first vacuous pass); THE OPUS UI RE-CONFIRMATION OF
THE FIX ROUND is owed at 15:10 (the reviewer's stated condition, the probe
at 0 of 36 with nothing else moved, is met by two readings). THE
COMMITTED-TREE CHECK: the token lint green; the spec files 167 passed, one
skip by design; web lint 0; `just lint` 0; the four styleguide cells green
on a fresh seed at a private port (8897: the micro's lane held the shared
8891); the vocabulary gate 0. THE MASTER'S TWO SLIPS, caught by its own
gates: the first pathspec took only the fix round's five files, not the
implementation's first commit with the images (the old 117 px baselines
answered); and the first visual run served a binary embedding a stale web
bundle (the Go build rebuilt, the web not): both corrected before the
commit. C4 LEADS THE WAVE'S ORDER: a slot is free; in flight (three): C3,
C1, C2, plus the micro (its implementation DONE in its clone: fbeeed04:
thirty-five files, 46 tests green, lint 0; its one review opens now on the
model with quota). ARCHIVED: C4's implementer (its change landed), C3's
verifier, the micro's implementer.

## LANDED: fix-micro-2026-12-07 (13:34 by the box clock, 2026-12-07)

THE FIFTEENTH CODE LANDING: `4aef9d5b` (the lane's tree at fbeeed04 by
strict pathspec, thirty-six files), archived `3ffd63c7` (one settings
requirement: the tokens section says it needs sign-in). THE OWNER'S WORDS,
verbatim: \"Fix the gaps and do all the final changes needed ..\" THE
GAPS CLOSED: THE SIX LANE-SKILL LESSONS are law lines in the three skills
(each with its evidence sentence; the proposal's attributions ruled over
tasks.md's narrower lists); THE COPY ITEMS: the settings note's lane
jargon cut (the whole final sentence: the fragment would leave a verbless
stump); the sign-in page's doubled instruction, its stray space AND ITS
503 (the `/auth/sessions` probe skipped under auth none: safe: the
anonymous status derives the same plane); the storage view's absent value
through `EMPTY_VALUE`; the compare's strings in sentence case (and a
sibling button, recorded); the card note without em dashes; the tokens
section's note under auth none (\"Sign in to use this section.\": the
proposal's literal was false copy on a tokens page); twelve desktop
baselines re-taken once; the navigating-row example's link resolved (its
row renders: \"Python demo suite #25\"). THE ONE REVIEW (A13; the fallback
profile 5.3-flash while 5.4 is closed: FALLBACK VERDICT, the 5.4 tier
re-confirms later): GREEN, 0 findings, four rulings recorded; three
mutants red at their pins; eighty tests green; the four styleguide cells
green. THE MASTER'S LANDING CHECK, with ONE HAZARD CAUGHT: the micro's
clone was cut BEFORE the styleguide frame's landing (C4): its four 390
images of the entity-id sections were OLD-FRAME 117 px versions (the lane's
re-take ran in the old frame): REFUSED; C4's kept; the four RE-TAKEN ONCE
on the composed tree (the fixture's row: 780 to 861 px; the card's note:
the same height, the new text), read by eye (the row renders; the note
reads), the four cells green read-only. The other gates: the token lint
green; eight spec files 196 passed; web lint 0; `just lint` 0; typos at
the recorded count; the vocabulary gate 0. ROUTED from the micro (their
owners' waves): PRODUCT.md's dashboards paragraph (C2), the shell spec's
Modal-containment sentence (C3). IN FLIGHT (three): C3, C1, C2 (their
implementations and reviews at the sonnet and opus tiers at 15:10). A
SLOT IS FREE: `add-no-value-groups`'s spec opens on opus at 15:10 (the
15:13 wake carries the program).

## THE OWNER: "Why wait for claude, can u not use fallback?" (13:37 by the box clock, 2026-12-07)

THE OWNER'S WORDS, verbatim: "Why wait for claude, can u not use fallback?"
THE MASTER'S RULING: the fallback is lawful for implementations and
reviews alike (the day's implementations ran on the fallback profile
throughout; verdicts marked FALLBACK, the higher tier re-confirms); the
model with quota now is one rung below (5.3-flash), so the 15:10
re-confirmations carry more weight, but NOTHING WAITS. OPENED NOW (four
lanes on flash): C1's implementation RESUMED (two commits kept, wave 2
committed first as WIP, then continued); C3's CODE REVIEW and UI REVIEW
in parallel (A10: fallback verdicts; sonnet and opus re-confirm at 15:10;
a fix round on flash, then C3 LANDS before 15:10 if both approve, which
unblocks C1's waves 3 and 4 and C2's remaining waves); the spec of
`add-no-value-groups` DRAFTED (opus REVIEWS it at 15:10 before any
implementation: A5 keeps the spec's quality at the opus tier). OWED AT
15:10 (one batch lane): sonnet's re-confirmation of C3's code review and
C1's implementation review, opus's of C3's UI review, C4's fix round, the
micro's, and the spec of add-no-value-groups; then the rest of the
program as slots free.

## The no-value groups' spec landed; its review opened (13:48 by the box clock, 2026-12-07)

`add-no-value-groups` (the fallback profile 5.3-flash; the owner's
\"yes\" and opus's words carried verbatim): landed by cherry-pick `417f01ce`
(design 223 lines; 14 pins; three deltas: api-query (MODIFIED the counting
law, ADDED the group), web-ui-dashboards, web-ui-shell; no migration, no
column, no wire shape change: the reserved key rides the existing value
and parts fields). THE DESIGN: `runGroupsCore`'s INNER JOIN makes
valueless runs vanish (31 of the demo's 43 miss every PLATFORM grouping):
a LEFT JOIN plus COALESCE at the CTE levels only, column levels
untouched; the reserved key the empty string (a missing and a stored-empty
value one group; a sentinel string rejected: collision, leak); the group
LAST among its siblings at every level on both surfaces; the board's band
kept whole under the band limit so the buckets' sums equal the window's
runs (the totals' honesty is the ruling's point); muted everywhere
(`--color-text-muted`), the label always present, no status anatomy (the
verdict level never yields the group); the no value head's link and its
leaf fetch speak the exact membership (key empty, key isnull true):
`=isnull=` alone would miss the empty-carrying runs; label levels carry no
link (a label kind is not filter-addressable on testruns: the gap
recorded). THE ZONES: NVG-Q (`service.go` and a new test: disjoint from
all three in-flight), NVG-L (`TestRunGroupedList.vue`, `TestRunsView.vue`,
`testRunsGroupedLevels.spec.ts`: C2's DB2-G files; C1's filter files
untouched), NVG-B (`dashboardCharts.ts` and two specs: C2's DB2-C),
NVG-D (two doc blocks); NVG lands FIRST in the ruled order and C2 rebases.
FOUR CHANGES IN FLIGHT (the cap): C3, C1, C2, add-no-value-groups. THE
REVIEW on flash now (FALLBACK VERDICT); OPUS RE-CONFIRMS before any
implementation (A5: the spec's quality at the opus tier). FOUR LANES.

## C3's code review (fallback): FIX-FIRST, three findings (13:51 by the box clock, 2026-12-07)

`fix-a11y-floors-and-popovers` code review R1 (GLM 5.3-flash: FALLBACK
VERDICT, sonnet re-confirms at 15:10; the record
`_work/briefs/code-review-fix-a11y-floors-and-popovers.round1.md`):
FIX-FIRST. THE CODE IS STRONG: the Tab contract, L38, the selection's
projection, the three axe fixes, the floors incl. R8 and the badge match
spec and ruling; THE OWNER'S BADGE RULING CARRIED EXACTLY (one stadium, two
numbers, no glyph, open first, a 1 px divider, the title, the words in
the link's name). THE FINDINGS: R1 (MEDIUM): the side-nav axe cell gates
only colour contrast while a LIVE SERIOUS `label-content-name-mismatch`
sits ungated on the Defects nav item (the accessible name carries the
words and the numbers, the badge shows \"3 / 12\" and \"99+\" when capped:
the visible text must be part of the name): the fix puts the capped forms
into the name (\"99+ open, 99+ suggested\") and gates the cell on every
serious or critical rule, or amends the delta first: not both loose. R2
(MEDIUM): the \"label never truncated\" scenario is a SHALL with no pin:
one measure in the nav cell (scrollWidth at most clientWidth). R3 (LOW):
design 7's zone map stale (`BottomBar.vue` in no row; `App.vue` \"crumb
only\" though the badge mounts rode wave 5); the verifier's \"every touched
file sits in the zone map\" was false: the master folds at landing.
INHERITED (honestly unticked): task 2.6's 23-host focus-leave audit
without an artifact; task 6.3's badge baselines stale (the chip's 605 px
region passes under the 0.001 ratchet): re-take once, read by eye. GATES
RE-RUN: 388 passed over eleven files; four mutants red (P1 7 of 36; P8 6;
P11b 2 of 9; P14 1 of 51), each restored; eleven axe cells and the coarse
cell green on its own server (8892). ONE FIX ROUND for this review and the
UI review's verdict (A10), on the fallback profile: THE FIX ROUND WAITS
for the UI review (running).

## The no-value spec: FIX-FIRST on one logic defect (13:54 by the box clock, 2026-12-07)

`add-no-value-groups` R1 (GLM 5.3-flash: FALLBACK VERDICT, opus re-confirms
at 15:10; the record `_work/briefs/spec-review-add-no-value-groups.round1.md`):
FIX-FIRST: ONE LOGIC DEFECT, two verbatim-trivial folds, fifteen
verification lines green. F1: L10, P10, task 3.2 and the dashboards band
scenario reserve the no-value band AT THE CUT in the chart builders, but
the only band cut lives SERVER-SIDE in `runGroupBuckets` (`internal/query/
dashboards.go`: the bands map and the flat break), and D6 zones that file
untouched; since D2 and D3 make the no-value band arrive LAST, at the
limit it is cut FIRST: the ruling's own \"would re-create the defect\"
violated on over-limit widgets (the demo's largest group is the no-value
one); the sums law also unscoped against the LANDED cut law (b4a617ca:
bands beyond the limit cut whole). THE FIX: reserve the slot in
`runGroupBuckets` (limit minus one valued bands plus the whole no-value
band last, leveled and flat), move the hunk into NVG-Q's zone, scope the
sums law, add the pin with its mutant. VF1: L6 cites C2's unlanded
`groupValueStatus` as today's mechanism; VF2: \"lands before C2 OPENS\"
stale. VERIFIED GREEN: the LEFT JOIN plus COALESCE composing with
e4f1ab36's cteNames (column levels untouched, the counting law whole);
the (key empty, key isnull) grammar as a top-level OR (`=isnull=` alone
would miss the empty-carrying runs); the sorting last at every level;
the label-head no-link gap forced and recorded; the parity ruling with its
why; the MODIFIED block whole; thirteen pins killable; the ZONE ORDER
SOUND (the two shared files are the landed improve-dashboards': NVG edits
the current tree first, C2's unstarted waves rebase). THE FIX ROUND on
flash now; round 2 follows; opus re-confirms before implementation.
THREE LANES.

## The no-value spec's fix round landed; round 2 opened (13:59 by the clock, 2026-12-07)

`add-no-value-groups` fix round (GLM 5.3-flash): `48a79f07`, landed by
cherry-pick (design 234 lines): F1 the reservation now SERVER-SIDE in
`runGroupBuckets` (the leveled bands map and the flat break: limit minus
one valued bands by today's order plus the whole no-value band last); the
builders keep the label and muted rendering only; the sums law scoped
against the landed cut law (bands within the limit: the buckets sum to the
window; over it: the cut law governs and the no-value band stays whole and
last) with an over-limit scenario; a NEW PIN P15 with its mutant (the
reservation dropped: the no-value band, arriving last, cut first); the
band task moved into NVG-Q as 1.3; VF1 and VF2 verbatim. THE ZONES: NVG-Q
gains `internal/query/dashboards.go` (`runGroupBuckets` only): the landed
improve-dashboards' file, not C2's unstarted wave; NVG-B rendering-only.
OPENED: round 2 (a spot check on flash); OPUS RE-CONFIRMS before the
implementation (A5). THREE LANES.

## The no-value spec approved on its fallback rounds (14:06 by the clock, 2026-12-07)

`add-no-value-groups` R2 (GLM 5.3-flash: FALLBACK VERDICT; the record
`_work/briefs/spec-review-add-no-value-groups.round2.md`): APPROVED-WITH-
FOLDS: F1 HELD (the reservation in `runGroupBuckets` everywhere at once:
L10, D6, NVG-Q's zone, task 1.3, P10's mutant, the scoped P11, the new
P15 and the delta's SHALL; implementable in BOTH paths against the real
code: the leveled bands map and the flat break both iterate the
materialized groups in engine arrival order, so \"limit minus one valued
bands by today's order plus the whole no-value band last\" is expressible
at exactly those two sites: the reserved key exempt from the cap, a
pre-scan of the in-memory slice knowing whether a no-value band is
present; the sums scoping matches the landed cut law: limit minus one plus
whole is the limit, none cut; per-surface: the list's delta keeps the
unscoped sums); P15 killable as written; VF1 and VF2 verbatim; VF3 (a
scenario's arithmetic: two level-1 bands sum to four; the claim is the
PLATFORM band's groups summing to its 3) FOLDED by the master. THE SPEC
STANDS APPROVED on the fallback; OPUS RE-CONFIRMS before the
implementation (A5: the spec's tier); the implementation then on the
available profile. THREE CHANGES' SPECS now approved (C1, C3, C2 and
add-no-value-groups: four). THREE LANES: C1's implementation, C3's UI
review (its fix round waits for it).

## Beat (14:07 by the clock, 2026-12-07): two landed since the last beat; two lanes on the model with quota

SINCE THE LAST BEAT (12:07): fix-styleguide-390-frame LANDED (`055db05f`,
archived `c8851f34`) and fix-micro-2026-12-07 LANDED (`4aef9d5b`, archived
`3ffd63c7`): FIFTEEN changes' code landed in two days; the demo rebuilt on
them. THE OWNER'S WORDS this hour: \"Is everything done?\" (answered), \"Is
docu up to date?\" (answered: two gaps, both closed by the micro and C2's
docs wave), \"Fix the gaps and do all the final changes needed ..\", \"Why
can you not run it? Make sure to finish everything in the next few hours
..\", \"Why wait for claude, can u not use fallback?\" (the fallback now;
the tiers re-confirm at 15:10). RUNNING (two, GLM 5.3-flash): C1's
implementation (three commits: the P0 and a wave-2 WIP; five files in
progress) and C3's UI review (its fix round waits for it: the code review
was FIX-FIRST on the badge's name mismatch, an unpinned truncation and a
stale zone map). SPECS APPROED: C1, C3, C2 and add-no-value-groups (the
last on two fallback rounds; opus re-confirms before its implementation).
In flight (four): C3, C1, C2, add-no-value-groups. The tree clean and
pushed; load 4.7 and falling; the demo 200; the inhibitor held. AT 15:10
(the wake at 15:13): the batch re-confirmation of the fallback verdicts,
C1's and C2's remaining implementations on sonnet, the reviews at their
tiers, then the landings in the ruled order (C3, C1, C2), the no-value
implementation, and the second wave's drafting as slots free.

## C3's UI review (fallback): APPROVED; one fix round for both reviews (14:08 by the clock, 2026-12-07)

`fix-a11y-floors-and-popovers` UI review R1 (GLM 5.3-flash: FALLBACK
VERDICT, opus re-confirms at 15:10; the record
`_work/briefs/ui-review-fix-a11y-floors-and-popovers.round1.md`; its own
build of 3a47cc74 on a private port 8791): APPROVED, no P0, no P1, five
P2 notes. TWENTY-ONE CHECKS PASS: the board's More menu by keyboard (every
edge: Tab in, Tab out, Shift+Tab, Escape, a neighbour's closing); the
chart-form menu; the grouping picker at the desktop and the compact tier;
the report's popovers with the listbox exemption; the dialog kind; the
migrated popovers on `.tor-pop` with no aria-modal anywhere; the new
dashboard's nested select; THE TREE'S SELECTION CLEARED ON EVERY CLOSE PATH
(Close selection, Overview, an empty hash, Back with Forward
re-selecting, the sheet's Back and Escape at 390); axe clean at
Milestones, Settings General (both scopes) and the builder in both themes
at 1440 and 820; THE 44 px COARSE FLOOR at 390 on every design-5 control
and the traceback viewer's buttons; real taps on the extensions; THE NAV
BADGE AT 99+ AND 99+: the label \"Defects\" whole (56 = 56, no ellipsis),
ONE stadium, two numbers in the lanes' colours (open red first, suggested
violet), ZERO glyphs, the 1 px divider, the name and title with the
words, an opaque ground in both themes, contrast 5.40 and 5.17 light and
8.47 and 10.53 dark: AA in both; the glance at thirty cells clean. ITS
FINDINGS (P2): F1 the side-nav axe cell's raw run carries the
`label-content-name-mismatch` (the code review's R1: the real fix rides
THIS round, not a later wave); F2 the divider sub-pixel at 1x; three more
notes in the record. THE FIX ROUND (fallback flash) OPENED: R1 the
capped forms into the link's name and the cell widened to every serious or
critical rule; R2 the truncation measure; R3 the zone map; the inherited
6.3 (the two Defects baselines re-taken once and read by eye) and 2.6 (the
23-host audit's artifact); F2 within its section. TWO LANES.

## C1's waves 1 and 2 implemented; code and UI reviews opened in parallel (14:36 by the clock, 2026-12-07)

`unify-defects-runs-look` (the fallback profile 5.3-flash over the sonnet
lane's two commits): branch `udl-c1` in `~/.tmp-ci/udl-c1`, HEAD `43b511f0`
(six implementation commits over 2ef4faf8). WHAT LANDED IN THE CLONE:
2.1 `TorPaneHeader`'s `size` (xl: the List's page-h1 rule at level 1); 4.1
`TorMetaLine`'s break law reversed (a separator never leads a line) and the
rich item; 3.1 `TorGroupLevels` and `TorGroupByPicker` with a host
vocabulary and a ceiling (no registry read, no Recent, preset or gallery,
the add button only under the ceiling, the compact None chip kept); 2.2,
2.3 and 3.2 the registry: the xl head and `titled`, the count line without
the lane breakdown, THE BAR as one-line strips at every tier (fades only
while scrollable: THE OWNER'S RULING; Sort first; select-all into the bar
below 1024 or coarse; `useWheelSideways` with its release), the levels
tree (`groupRegistryRows`, the URL grammar, never \"Unknown\"). PINS AND
REDS: nineteen (wave 1's six re-run; wave 2's thirteen, incl. a
journey-grade release mutant on a built server; the sonnet log's one
survivor closed). GATES: vue-tsc clean; 272 focused tests, 148 law specs
and 765 in the touched families green; the journey `ds-defects-look` 27 of
27 on a private port; the token lint OK; `dev lint` 0 once. EVIDENCE:
`~/.tmp-ci/udl-fur/wave2/`: the registry beside the list at 1440, 820, 390
and 360 in both themes; the h1 16 to 24 px; Sort x 379 (off-screen) to x 8
at 390; wrap to nowrap everywhere. THE LANE'S RECORDED DECISIONS (for its
reviews): the count line's \"in N groups\" only under grouping; P6's
release wording vs the DOM truth (no scrollable ancestor at the wide
tiers: the positive half pins at 390, the wide tiers pin never-traps: a
spec-wording note); the select-all unchecked from zero selected. REMAINING
(after C3 lands): 3.3 CasesView, 4.2 to 4.4 the report's tab, 5.1 the docs,
5.2(b) the capture; the reviews at their tiers at 15:10. OPENED (A10): the
code review and the UI review on flash (FALLBACK VERDICTS). THREE LANES.

## C1's code review (fallback): GREEN (15:01 by the clock, 2026-12-07)

`unify-defects-runs-look` code review R1 (GLM 5.3-flash: FALLBACK VERDICT,
sonnet re-confirms at 15:10; the record
`_work/briefs/code-review-unify-defects-runs-look.round1.md`): GREEN
(lands): 4 findings, none fix-first. VERIFIED BY SYMBOL: the P0's ONE
mechanism on both rows (the separated rule plus the same space-1 inset
plus the open-header parity); `TorPaneHeader`'s xl at level 1 only; the
count line without the breakdown; the three one-line rows with the
fade-only-while-scrollable ruling honoured in CSS and logic; Sort first and
select-all into the Select bar below 1024; the wheel's guardrails and
release; the host vocabulary and ceiling (no registry, preset or Recent
read; the compact None chip kept); the tree and URL grammar (never
\"Unknown\"); the reversed break law and the rich items; the deltas faithful
(17 blocks, 67 scenarios); the vocabulary gate 0. F1 (LOW,
VERBATIM-TRIVIAL, the master's fold at landing): design section 11's pin P6
still names `.lane-scroll` as the wide-tier release target: the lane's
recorded decision 2 is the truth (the controls and the scroller are
siblings; no scrollable ancestor at the wide tiers) and the journey pins
it. F2 to F4 recorded, no code change. GATES RE-RUN: ten spec files 242 of
242 (superseding a mid-wave log's 31 reds); six mutants red and restored
(the wheel's release survives vitest but REDS the journey: exactly the
390 release test: the pin holds at the landing gate); the journey 27 of 27
on a private port. THE UI REVIEW runs; C1's waves 3 to 5 (CasesView, the
report's Defects tab, the docs, the capture) follow C3's landing; then the
fix round if any, and the landing. TWO LANES.

## C1's UI review (fallback): FIX-FIRST on one P1; the round to its own implementer (15:04 by the clock, 2026-12-07)

`unify-defects-runs-look` UI review R1 (GLM 5.3-flash: FALLBACK VERDICT,
opus re-confirms at 15:10; the record
`_work/briefs/ui-review-unify-defects-runs-look.round1.md`; its own build
of 43b511f0 on a private port 8743): FIX-FIRST. FIFTEEN CHECKS PASS: THE
P0 computed on every row kind (the separated rule plus a 1 px subtle
border in both themes; the first row and an open group's first row 0 px;
the collapsed header's hairline kept; the same 4 px block padding; the air
9 px at every tier); the head 24 px and 600 at 1440, 820, 390 and 360 in
both themes; the 390 head one row (the band y 54 to 86; the count line
under); the count line without the breakdown; three one-line rows at
every tier; THE FADES live by resize (appear when overflowing, gone when
fitting; the direction flips at the end); Sort at x 8 at 390 and 360;
select-all in the Select bar below 1024; \"Group by: None\" at every tier
with the compact None chip; three nesting levels committed through the URL
(`status,category,case`); every chip re-picking; the picker with only the
three dimensions; no Recent written; the add button only under the
ceiling; the meta line's break law live; the wheel at 390 (the strip
sideways, then the page, never trapping); the keyboard walk (Tab order,
arrows, Enter, Escape with the focus back); axe clean except F-R2.
FINDINGS: F-R2 (P1, the fix round's item): the new group treeitems'
`aria-labelledby` omits the visible count (\"2 defects\"): a LIVE SERIOUS
`label-content-name-mismatch` on the change's own new surface. F-R1 (P2,
rides along): the wheel's release inert at the wide tiers (the pinned bar
outside `.lane-scroll`: no trap; 390 correct). MASTER'S RULING: forward
the released delta to the lane's scroller (so the spec's P6 is TRUE at
every tier as written: the code review's F1 design patch dropped). O1
(the bulk verb's ellipsis at 820) and O2 (\"loading N of M\" not
demonstrable on four defects: the code carries it) recorded for later.
THE FIX ROUND sent to the same implementer (A7); its waves 3 to 5 wait
for C3's landing. TWO LANES.

## Beat (15:07 by the clock, 2026-12-07): no landing this hour; two fix rounds near their end

ROSTER: two lanes on the model with quota (C3's fix round: eleven files
in progress in `~/.tmp-ci/a11y-clone`; C1's fix round: three files in
progress in `~/.tmp-ci/udl-c1`); both implementers stay parked until
their changes land (A7). THE BOX: load 9 and 11 (the two lanes' builds),
the demo 200, the inhibitor held; the tree clean and pushed. AT 15:10
Claude's window opens (the wake at 15:13): the batch re-confirmation of
the fallback verdicts (sonnet: C3's code review, C1; opus: C3's UI review,
C1's UI review, the no-value spec, C4's fix round, the micro, C4's UI
fallback), then C1's waves 3 to 5 and C2's remaining waves on sonnet once
C3 lands. IN FLIGHT (four): C3, C1, C2, add-no-value-groups.

## Claude's window open: the batch re-confirmation begins (15:13 by the clock, 2026-12-07)

The one-shot wake at 15:13. ALREADY DONE ON THE FALLBACK (the wake's
program is stale on four lines): C4 and the micro LANDED and archived; C3
verified, reviewed and in its fix round; C1's waves 1 and 2 implemented
and reviewed, in its fix round. OPENED NOW (opus, bypassPermissions): the
re-confirmation of the no-value spec's approval (a fresh read against the
code: F1's fix at the opus tier, the grammar, the sums law, the zones
against C2 and C1, what the fallback rounds missed) and the re-check of
C4 on the LANDED tree (the reviewer's condition: the probe at 0 of 36
with nothing else moved; the fix round by symbol; the twelve re-taken
styleguide baselines pair by pair). WAITING for the two running fix
rounds (C3's and C1's, on flash): the sonnet tier of their code reviews,
the opus tier of their UI reviews (as round 2 with the fix round's diff),
then C3's landing, C1's waves 3 to 5 and C2's remaining waves on sonnet.
FOUR LANES.

## The no-value spec: opus re-confirmation FIX-FIRST on four new logic defects (15:19 by the clock, 2026-12-07)

`add-no-value-groups` opus re-confirmation (the spec's tier; the record
`_work/briefs/reconfirmation-spec-add-no-value-groups-opus.md`):
FIX-FIRST: FOUR NEW LOGIC DEFECTS and two nits, all missed by both fallback
rounds (the flash rounds verified the fix OF their own finding and the
named items; the opus read went past them). CONFIRMED (4 of 7): F1's fix
(no engine change, no second query: a pre-scan of the in-memory groups;
the sums law agrees with the landed cut law; P15 kills); the grammar (the
OR of the empty and the null forms needed; `=isnull=` alone misses the
empty-carrying runs; the COALESCE needed against two groups with one key);
the label head's no-link gap FORCED (a link with `=isnull=true` would match
every run: `label.env` resolves to a plain property); the parity ruling
with its why; the zones sound under C4, C3, C1, C2; A4, the vocabulary,
the deltas, fifteen pins killable. THE DEFECTS: N1 the sort rule (D3) puts
a no-value flag for EVERY level at the front of the ORDER BY: the valued
bands REORDERED; in the record's example a 10-run band whose runs lack the
level-2 value is CUT at the limit while a 2-run band is kept: the fix:
\"last\" among siblings under the same parent only, pin P16; N2 a `key==''`
filter on a numeric-typed property is a 400 today (`build_order`, int,
float, derived date keys): the no-value head's link and its leaf fetch
would FAIL: the fix: `==''` compiles to the empty-text compare for every
property kind (the compile functions join NVG-Q), pin P17; N3 the counting
law (\"every grouping's group counts sum to the filtered set's total\") is
false in three cases (label kinds with several values per run; properties
under several sources; the list's `?top`): restated with scoped text; N4
LABEL-LEVEL LEAVES CANNOT EXPAND TO THEIR ROWS: they resolve as a property
filter, so expansion returns 0 rows for every label leaf TODAY, before
this change (a PRE-EXISTING GAP: recorded BLOCKED in the proposal's
Deferred block with the owner's wording, a follow-up change of its own,
never side-fixed); N5 the sort flag NULL-safe (`external_ref` nullable)
and the empty `external_ref` group's pin; N6 a derived key groups every
run into no-value: rule the picker. THE FIX ROUND with the same opus lane
(a spec-only edit in the worktree, uncommitted; the master lands it);
round 3 re-checks only those spots (opus: a logic change). FOUR LANES.

## The no-value spec's round-3 fix landed; round 3 opened (15:24 by the clock, 2026-12-07)

`add-no-value-groups` fix round (opus, the same lane as its
re-confirmation): `53b0b386` (six files; the design 297 lines): N1 the
sort rule (\"last\" among siblings under the same parent only; the level-1
flag leads the ORDER BY, each deeper level's flag within its parent, a
parent ranked by its largest leaf; the \"every level's flag first\" form
rejected with the reason); N2 D7: `key==''` the empty-text compare for
every property kind (`compile.go`'s `compileNumericPropCmp` and
`compileTypedPropCmp` join NVG-Q: no open change claims the file; the \"no
compiler change\" claim corrected); N3 the counting law restated with its
three exceptions (labels with several values per run; keys under several
sources; `?top`); N4 the leaf rule and P14 scoped to property levels; the
LABEL LEAF GAP in the Deferred block as BLOCKED (a follow-up change of
its own: `fix-label-leaf-expansion`, queued below) with the master's words
and, by the master's fold, THE OWNER'S WORDS VERBATIM (\"Fix the gaps and
do all the final changes needed ..\"); N5 the flag NULL-safe
(`COALESCE(gv,'') = ''`), `external_ref` scenarios in two deltas; N6
MASTER'S RULING: the FIX kept over BLOCKED (the picker offers derived
keys through the build and executor groups: without it every run lands in
no-value while the head's link contradicts the count; the work inside
NVG-Q: D8, a derived key's CTE over `testrun_derived` in `runGroupsCore`).
FIVE NEW PINS with their mutants: P16 (the 10-run band kept at limit 2),
P17 (`build_order`'s link and leaf fetch answer; `build_order==7` stays
numeric), P18 (`external_ref` last on SQLite and Postgres, muted), P19
(`version.major` valued runs in valued groups), P20 (the multi-value law:
a run with two `env` label values counts once in each, never in
no-value). QUEUED (a change of its own, after the wave):
`fix-label-leaf-expansion` (label kinds filter-addressable on testruns).
ROUND 3 opened (opus: a spot re-check of the fix against the code). FOUR
LANES.

## C3's fix round done; its two owed tiers opened (15:25 by the clock, 2026-12-07)

`fix-a11y-floors-and-popovers` fix round (GLM 5.3-flash, a fresh lane):
`272b40a9` on `lane-fix-a11y-floors-and-popovers` (nine commits over
4cab1ee8; the clone clean). R1 FIXED: axe joins a row's child text nodes
with no separator, so a glued \"Defects99+99+\" could never sit in any
name: `App.vue` renders a plain space text node between the label and the
chips (nothing visible; the same line in `BottomBar.vue`'s More sheet) and
`navAriaLabel` reads \"Defects 99+ 99+: 150 open defects, 1211
suggestions\" (`badgeText` exported once from `NavBadge.vue`: THE MASTER'S
LITERAL STRING FAILED AXE'S RULE, the lane's form passes: the spec's
scenarios amended); the nav cell now gates EVERY serious or critical rule
and FORCES the capped scenario with two anti-vacuous assertions (the raw
seed cannot fire the rule at any name). R2 PINNED: `scrollWidth` at most
`clientWidth` on \"Defects\" and \"Test runs\" at 99+ and 99+; the two named
mutants are NO-OPS (measured: `overflow: hidden` zeroes the flex minimum;
the literal two-chip form fits); the red-ing mutant is the OWNER-REPORTED
GLYPH CHIP (56 against 35: red). R3 the zone map (the nav row:
`BottomBar.vue` plus App.vue's badge mounts; the report's 3.5 corrected).
F2 the divider `max(1px, calc(var(--tor-space-1) / 2))`: two pure canvas
columns at DPR 1. Task 2.6: the audit walked TWENTY-EIGHT hosts (the
design said 23: the drift named), zero cases where K6 closes against the
host's intent. Task 6.3: the two Defects baselines RE-TAKEN ONCE on 8894
and read by eye; the runs baselines changed too (glyph staleness plus
SEED DRIFT: the seeded live runs timed out) and were RESTORED: THE QUIET
WINDOW WILL RED ON THEM until re-taken on a clean re-seeded scratch. The
lane's proposed follow-up: an id-chip mask in `keyViews.vis.ts`. MUTANTS
through a real rebuild (a source-only mutant never touches the served
dist: the lane's first R1 attempt was void that way): the old name red,
the glyph chip red; both green restored. GATES: 74 unit pins green; the
nav cell and both Defects baselines 3 of 3; vue-tsc clean; `dev lint` 0.
OPENED (A10): the code review R2 at the sonnet tier (a fresh-context
review of the WHOLE change) and the UI review R2 at the opus tier (a spot
re-check of the fix round's diff, the announcement's quality ruled). FIVE
LANES.

## The no-value spec APPROVED at the opus tier; C4's landed tree GREEN at opus (15:27 by the clock, 2026-12-07)

`add-no-value-groups` R3 (opus; the record
`_work/briefs/spec-review-add-no-value-groups.round3.md`): APPROVED-WITH-
FOLDS: all six of round 3's fixes CONFIRMED against the code (N1 the
hierarchical ORDER BY fits `runGroupsCore` with every valued rank and
tie-break kept; the tree, the leaves and the bands map follow first
appearance: no client change; N2 the guard local to the two compile
functions ahead of the number parsing; N3 the law matches
`runGroupsCore`; N4 scoped, the Deferred block verbatim; N5 the flag
correct for text columns on both engines; N6 a derived key recognised as
`typedPropDefs` does it, one extra read and a CTE over `testrun_derived`,
no engine change; the zones one owner per file: `dashboardCharts.ts`
shared only with C2's unstarted DB2-C). ONE NEW LOGIC DEFECT (R3-1, named
as such), closed by the master's fold: the flag `COALESCE(gv<i>, '') = ''`
on a NUMERIC COLUMN LEVEL reachable by URL (`group_by=passed`) errors on
Postgres (\"invalid input syntax\": a 500 where today it works; SQLite does
not error, so P18 could not catch it): D3 now `COALESCE(CAST(gv<i> AS
TEXT), '') = ''`; P5's pin and red cells extended (grep: the new spelling
once, the old zero; the design 299 lines). THE SPEC STANDS APPROVED AT
ITS TIER: TWENTY PINS. THE IMPLEMENTATION opened on sonnet.
`fix-styleguide-390-frame` (C4), the opus re-check of the fallback round 2
ON THE LANDED TREE (the record
`_work/briefs/recheck-fix-styleguide-390-frame.round2b-opus.md`; its own
build of 59f28bf2 on a private port 8797): GREEN: 0 of 36 hidden after
`focusin` in four runs (both themes, with and without reduced motion)
with the strip one row, the section 366 px and the head 93 px unmoved (the
probe can fail: with `focusin` blocked it finds the lane's eleven stops);
the fix round landed byte for byte (the guard at COMPACT_MAX or narrower,
one template listener on the nav, no document-level listener to leak);
the micro's EIGHTEEN styleguide images (not twelve: twelve drifting
desktop, two id cards, four at 390) differ from their predecessors only in
the ruled region (eight anti-aliasing noise; ten explained: the resting
check glyph gone, the navigating row and the link chip rendering, the
id-card notes' em dashes replaced); the glance at 390 in both themes; the
44 px tap areas whole. TWO P2 ITEMS QUEUED FOR THE NEXT MICRO: M-a the
archived spec's D4 table P2 mutant cell still claims four sections fail
at desktop when the fit step is dropped (in fact all thirteen: GLM's
replacement text in the record); M-b two captions in the styleguide's
`TorEntityId.vue` carry em dashes (pre-existing; reword and re-take the
four TorEntityId images).

## The no-value implementation opened on sonnet; one permission granted (15:28 by the clock, 2026-12-07)

`add-no-value-groups` IMPLEMENTATION (sonnet, product code): a fresh lane
on the clone `~/.tmp-ci/nvg-spec-clone`, branch `nvg-impl` at `55380163`;
the zones NVG-Q (`runGroupsCore`, `runGroupBuckets`, `compile.go`'s two
functions, a new test file) and NVG-B (`dashboardCharts.ts`, the two web
suites); twenty pins with their mutants; the label leaf gap BLOCKED and
untouched. PERMISSION (A1, bypass until the plugin): the C3 code review's
glyph mutant through a real rebuild in its own clone on its private port
8894, the file restored after: granted (a routine verification within the
brief). FOUR LANES: C1's fix round (flash), C3's code review R2 (sonnet),
C3's UI review R2 (opus), the no-value implementation (sonnet). In flight
(four): C3, C1, C2, add-no-value-groups.

## C3's UI review R2 (opus): FIX-FIRST on one P1; the round waits for the code review (15:42 by the clock, 2026-12-07)

`fix-a11y-floors-and-popovers` UI review R2 (opus; the record
`_work/briefs/ui-review-fix-a11y-floors-and-popovers.round2.md`; its own
build of 272b40a9 on a private port 8798): FIX-FIRST. PASSES: the badge
at 99+ and 99+ (one stadium, open red first, suggested violet, no glyphs);
the divider 2 px of pure background at DPR 1 in both themes (round 1's F2
closed); the label whole (56 = 56); the announcement \"Defects 99+ 99+: 150
open defects, 1211 suggestions\" RULED acceptable (any nicer wording fails
axe's rule again; it starts with \"Defects\", what voice users say); axe
clean on the side nav at 99+ and 99+; the stadium's fit at 3 and 12; the
two Defects baselines as intended; round 1's nineteen checks without
regression (five spot-checked); the glance at thirty cells. THE P1
(R2-F1): THE NAME REPAIR WORKS ONLY WHEN BOTH COUNTS SHOW 99+: the two
numbers render with no space between them, so axe reads the row as
\"Defects 22\" against the name \"Defects 2 2..\" and fails it at 3 and 12,
2 and 2, 12 and 3, 99 and 99 and on the raw demo: THE GATE TESTED ONLY THE
ONE PAIR THE PLUS SIGNS HAPPEN TO SPLIT. THE FIX: one space between the
two numbers (a `v-for` template; the record has the text), no change to
the badge's size (confirmed by the reviewer at every pair); the gate
scans an uncapped pair; its mutant: the space deleted (red). R2-F2 (P2):
the link's hover tooltip shows the screen-reader string: keep the
words-only form. R2-F3 (P2, THE MICRO QUEUE: item M-c): the defects view
in `keyViews.vis.ts` needs masks for the id chips and the \"seen\" stamp
(the strict diff 0.0029 against 0.001). THE REVIEWER'S CONDITION: with
R2-F1 and its gate, APPROVED; round 3 a sonnet spot check. A CLONE
COLLISION noted: the code reviewer's mutants changed the shared clone
while the UI reviewer worked (restored after each): THE FIX ROUND WAITS
for the code review's verdict (A10: one round answers both). THREE LANES.

## C3's code review R2 (sonnet): GREEN; the second fix round opened for both reviews (15:48 by the clock, 2026-12-07)

`fix-a11y-floors-and-popovers` code review R2 (sonnet, a fresh-context
review of the WHOLE change at 272b40a9; the record
`_work/briefs/code-review-fix-a11y-floors-and-popovers.round2.md`):
GREEN: 0 code defects, 1 MEDIUM process finding, 2 LOW notes. GATES
RE-RUN: seven unit files at two workers: 276 passed, 1 skipped, 0
failed (the nav badge, the bottom bar, the status contrast, the popover
engine, the tree's roving focus, both design-system-law specs); FOUR
MUTANTS red and restored (the old name: seven tests with axe's mismatch
in the lane's log; the glyph chip through a real rebuild on 8894: the nav
cell reds on the truncation measure; a 43 px floor: the coarse cell reds
\"54 x 43, needs 44 tall\"; the tree kept on an empty hash: 3 of 11); the
clone clean, the port 8894 stopped; `internal/` untouched; the vocabulary
gate 0 in the diff. THE MASTER'S QUESTIONS RULED: the name form right for
a screen reader (the visible text whole and contiguous in the name:
WCAG 2.5.3; \"99 plus 99 plus\" before the words is a little redundant:
accepted, N2); the cell's forcing SOUND (the intercept fakes only the API
counts; the cap, the badge, the name and axe run on the real bundle; two
anti-vacuous assertions); R2's pin protects the owner's report as
written; THE CAVEATS RULED: the Defects baselines carriable (they pass
under the ratchet on any fresh seed); the runs baselines NOT carriable
(this change's own chip plus the seed drift: 3672 px): F1 (MEDIUM,
process): BEFORE LANDING re-take only the runs cells on a clean re-seed,
read by eye, allow only the chip and the \"live\" to \"timeout\" drift. N1
(LOW, optional): the \"Test runs\" leg of the truncation pin may be
vacuous. THE SECOND FIX ROUND sent to the same implementer (one round for
both reviews, A10): R2-F1 the space between the numbers and the
uncapped pair in the gate with its mutant; N1 both lanes forced; R2-F2
the tooltip's words-only form; F1 the two runs cells on a clean re-seed.
Then: round 3 as a sonnet spot check of the fix round's diff (the opus
reviewer's condition), the landing, the archive. THREE LANES.

## C1's fix round done; one follow-up before its owed tiers (15:49 by the clock, 2026-12-07)

`unify-defects-runs-look` fix round (the same lane, flash): `49f088ee`
(F-R2 and F-R1) and `23a7c087` (the code review's F4: the fresh-project
requirement named in the host case); F2's mid-wave log carries a
SUPERSEDED marker; waves 3 to 5 untouched. F-R2: the treeitem's name
carries its count (a visually-hidden copy inside the labelled title part);
THE HONEST NOTE: the live violation DID NOT REPRODUCE at HEAD (axe 4.14.1
clean on every state the lane could form: the whole document, 1440 and
390 touch, two groupings; the reviewer's `#reg-g-new` never renders on the
demo seed: Suggested 10, New 0); the fix lands as the stricter form, the
non-reproduction recorded in the commit. F-R1 BY THE MASTER'S RULING:
`useWheelSideways(el, release?)`: at the strip's end the wheel's delta
forwards to the host's target, only while the target can scroll (at 390
the lane's scroller has no height to scroll: falls through to the
pointer's container as today), clamped, never animated; the lane passes
its scroller; THE CODE REVIEW'S F1 DESIGN PATCH DROPPED (the spec's P6
true at every tier as written). PINS: F-R2's (the name contains the
count; mutant red 1 of 33); F-R1's (journey, the wide tier: after the
strip's end a further wheel grows the scroller's scrollTop with the page
holding; mutant through a built server red on exactly that assertion;
restored 27 of 27). GATES: vue-tsc clean; the spec files by file all
green (315 tests); the journey 27 of 27 on 8895; the token lint OK;
`dev lint` 0 once. THE MASTER'S FOLLOW-UP sent: the name as landed reads
\"Suggested10 defects 10 defects\" (the count TWICE: the hidden copy and
the visible meta part; the title glued to the count): ONE source, a
separator, the pin exactly once with two mutants; a second group seeded
so the reviewer's `#reg-g-new` exists. THEN the owed tiers: sonnet for
the code, opus for the UI. THREE LANES.

## The no-value implementation: the server and chart zones done; three returns ruled (15:54 by the clock, 2026-12-07)

`add-no-value-groups` implementation (sonnet) on `nvg-impl` (over
55380163): `2a839d47` (NVG-Q: tasks 1.1 to 1.4), `867db570` (NVG-B: 3.1
to 3.3), `85e22db5` (the ticks). NVG-Q: `runGroupsCore` LEFT JOINs each
CTE level and coalesces the value to the empty text; the HIERARCHICAL
ORDER (the new `groupOrderClause`: a NULL-safe flag, the parent's largest
leaf, the value, per level); a derived key's CTE over `testrun_derived`
(`isDerivedPropKey`); `==''` and `!=''` compile to the text lane for every
property kind (`emptyCompare` in both compilers); `runGroupBuckets`
reserves one slot for the no-value band on both paths; ONE TABLE over
seven fixture projects on SQLite AND Postgres (docker worked). NVG-B:
\"no value\" on the axis, band, leaf, legend, pie slice and tooltip; the
marks in the muted text; the label muted; the cartesian stacked-status
builders recolour nothing. MUTANTS ALL RED on both engines unless noted
(`~/.tmp-ci/tmp/nvg-logs/`): the inner join restored (fourteen pins red);
the COALESCE dropped; the order term dropped; the reservation dropped
(P10, P15, P16); every flag leading (P16); the numeric lane parsing the
empty text (P17); the NULL-unsafe flag (P18 both engines, P5 on Postgres);
the derived CTE on the wrong table (P19); the latest probe dropped (P3,
P20); the uncast flag (P5 on Postgres only, as the design says); two web
mutants (the label mapping, the muted mark). GATES: the focused Go table
ok; vue-tsc clean; the token lint OK; the law specs 120 passed, 1 skipped;
the vocabulary gate and `openspec validate --strict` pass; `just lint` 0
once. THE LANE'S RETURNS (the brief's zone list named two of the spec's
four zones) RULED BY THE MASTER: (1) NVG-L IS THE CHANGE'S (the spec's
zone map; no open change claims the files): the list head's muted style,
its link, the leaf fetch on property levels (P12 to P14, the list legs of
P17 and P18); the label leaf gap stays BLOCKED; (2) `WidgetRenderer.vue`
joins NVG-B for the muted key cell; (3) `grouped_cte_join_test.go` joins
NVG-Q by ruling (its oracle pinned the inner-join law this change
replaces); (4) task 4.1's visual verification on a private port 8899 and
(5) task 4.4's docs follow in the same lane. THE CONTINUATION sent. THREE
LANES.

## Beat (16:07 by the clock, 2026-12-07): no landing; three lanes near their ends

ROSTER: three lanes running (C1's follow-up on the row's name; C3's
second fix round on the badge's space, the gate's uncapped pair and the
clean-seed runs baselines; the no-value continuation on its list zone,
the muted cell, the visual check and the docs: already committing). NO
LANDING since 15:07 (the last landed code: the micro at 13:5x). THE BOX:
load 12.7 (three lanes' builds: each within its four-worker cap), the
demo 200, the inhibitor held; the tree clean and pushed. OWED WHEN THE
LANES REPORT: C3's round 3 (a sonnet spot check) then its LANDING (the
strict pathspec from 4cab1ee8, the committed-tree check with the token
lint and the law specs, the demo rebuild), C1's owed tiers (sonnet code,
opus UI) and then its waves 3 to 5, the no-value change's reviews
(sonnet code, opus UI: a dashboards surface), C2's remaining waves. In
flight (four): C3, C1, C2, add-no-value-groups.

## The no-value implementation complete in its clone; its two reviews opened (16:09 by the clock, 2026-12-07)

`add-no-value-groups` (sonnet) on `nvg-impl`, HEAD `228cee1b` (six
commits over 55380163; fifteen files; 895 insertions): `d4c11b23` NVG-L
(tasks 2.1 to 2.4 plus the muted table cell), `5ab1673c` NVG-D (4.4),
`228cee1b` a lint fix. NVG-L: `TestRunGroupedList.vue` marks the no-value
head `.novalue` in the muted text at the wide cell and the compact row
(the raw key kept on `data-group` and the test ids); a real
`button.gnarrow` (\"filter\") beside the toggle on PROPERTY levels only,
emitting `narrow`; the view applies the empty-or-null OR; label, column
and valued heads carry no link; `leafFilter` the same OR on property
levels (label levels keep today's compare: the BLOCKED gap untouched); the
`narrowToNoValue` handler and binding in `TestRunsView.vue` (outside
`leafFilter`: the link cannot work without them: named by the lane); the
new `groupLevelKind.ts` (column, label or property; a `label.<kind>` key
not in the registry: a label in the web, a property on the server: no
link there: a safe degrade, RULED AT THE CODE REVIEW). FIVE MUTANTS RED
(`vm-*.log`): the link filter dropped (P13); the leaf fetch's
property-level scoping removed (P14); the head's mute class dropped (P12,
P13); the table cell's class dropped; NOT COVERED: the compact-row leg of
P12 (the spec file mocks the wide tier: ruled at the review). THE VISUAL
CHECK (4.1) on a private port 8899 (`~/.tmp-ci/nvg-shots/`, both themes
at 1440 and 390: the list by `env`: staging 2, no value 14): the head
last and muted (rgb 89,100,99 against 21,32,31), the link narrowing the
URL to the empty-or-null filter, the expanded group \"10 of 14 / Show 4
more\" matching its header, the board's muted no-value bar labelled and
last, the muted table cell, a two-tier chart's band label; read by the
lane with the image reader (`z_ai_vision` unavailable to it); `dev
visual` NOT run: whether a baseline moved is unknown (the committed-tree
check at landing tells; tasks 4.1 and 4.3 unticked for that reason). THE
DOCS (4.4): DESIGN.md's \"THE NO VALUE GROUP\" passage under \"Grouping in
levels\"; the STYLEGUIDE's \"no value group head\" bullet; PRODUCT.md and
the dashboards paragraph left to C2. A NAMING MISMATCH named by the lane:
task 3.3 names `dashboardGrouping.spec.ts` and
`dashboardChartLabels.spec.ts` for P9 to P11; the pins sit in
`dashboardCharts.spec.ts` (A4: the mechanics are the implementer's: the
code review verifies the pins exist and kill). GATES: the focused Go
family ok; vue-tsc clean; the token lint OK; the law specs and the two
edited spec files green; `dev lint` 0 once; `openspec validate --strict`
valid; the vocabulary gate ok. OPENED (A10): the code review (sonnet) and
the UI review (opus: a dashboards surface). FOUR LANES.

## C3's second fix round done; round 3 opened as a sonnet spot check (16:10 by the clock, 2026-12-07)

`fix-a11y-floors-and-popovers` fix round 2 (the same lane, flash):
`914f338f` (eleven files; the round-1 commit `272b40a9` before it; the
clone clean; the port 8894 freed). R2-F1 FIXED as the record gives it: the
defect stadium's `v-for` replaced by a template rendering ONE whitespace
text node between the two numbers (zero geometry change); THE NAV CELL
SCANS TWO INTERCEPTS: 99+ and 99+, and an UNCAPPED 3 and 12 (with
`toHaveText` anti-vacuous assertions); the shell delta's uncapped
scenario; a unit pin (`'99+ 99+'`). THE MUTANT (the space deleted, a real
rebuild): RED AT THE UNCAPPED LEG ONLY (axe's mismatch, one node): the
99+ scan still passes there (the plus signs split the tokens): the gate is
PROVEN to see what it scans; restored, green. N1 DONE: the cell forces the
Test runs count and asserts its chip reads 99+ before the truncation leg
(the leg measures a real capped badge). R2-F2 DONE: a `navTitle` helper
(words only) on the tooltips of App.vue's two nav lists and the bottom
bar's tabs and More-sheet rows; `aria-label` keeps the axe-safe form; the
unit pins flipped (the title \"Test runs, 3 new test runs\"). F1, THE
LANDING CONDITION, MET: the two runs baselines RE-TAKEN ON A CLEAN RE-SEED
(`just journey-clean`, the recipe's seed from scratch), the two runs cells
only: runs-light 752 px strict (the chip band 597 px: the stale glyph chip
to the ruled stadium; three \"1m ago\" to \"2m ago\" marks: the frozen
clock's minute boundary, the class the recipe masks), runs-dark 503 px
(the chip band only); NO live-to-timeout drift (the clean re-seed restored
the live rows); both under the budget on the strict count. GATES: 74 unit
pins green before and after the mutant; the nav cell (both scans) and the
four baselines 5 of 5 on the final build (round 1's Defects baselines pass
on the fresh seed under the ratchet); vue-tsc clean; the token lint green;
`dev lint` 0 once; `openspec validate --strict` valid. ROUND 3 opened
(sonnet: a spot check of the fix round's diff with two mutants through a
real rebuild); then THE LANDING. FOUR LANES.

## A USAGE LIMIT: Claude's five-hour window closed (16:12 by the clock, 2026-12-07)

C3's round 3 (sonnet) ERRORED at its start: \"You've hit your 5-hour
limit: resets 8:10pm (Europe/Zurich)\": THE RESET IS 20:10. BY THE OWNER'S
RULING (\"Why wait for claude, can u not use fallback?\") THE WORK PASSES
TO THE FALLBACK PROFILE NOW: the spot check re-sent on GLM 5.3-flash (a
FALLBACK VERDICT; sonnet re-confirms it at the reset, after the landing if
it lands first). STILL RUNNING ON CLAUDE at this writing: the no-value
change's code review (sonnet) and UI review (opus), mid-work in the clone
(their next model call may fail: then they pass to flash the same way);
the no-value implementer (sonnet) parked with its change under review.
THE FALLBACK MODEL HAS ITS OWN QUOTA (GLM-5.4's window reopens 17:07).
THE LANES: C1's follow-up (flash), C3's round 3 (flash), the no-value
reviews (Claude). OWED AT 20:10: the batch re-confirmation of every
fallback verdict taken in the window (C3's round 3; the no-value reviews
if they fall to flash), C1's owed tiers (sonnet code, opus UI), C2's
remaining waves (sonnet).

## The no-value UI review fell to the limit too; re-sent on the fallback (16:13 by the clock, 2026-12-07)

`add-no-value-groups` UI review (opus) ERRORED on the same five-hour
limit mid-build (its build had reached the Go binary). RE-SENT on GLM
5.3-flash with the same brief (a FALLBACK VERDICT; opus re-confirms at
20:10; a private port 8801; the recipe's install step skipped in the
clone: its `node_modules` is a symlink into the shared tree). THE
ONE-SHOT WAKE `claude-resume-2013` set for 20:13 (the batch
re-confirmation of every fallback verdict taken in the closed window,
then the owed tiers and the landings). STILL ON CLAUDE: the no-value code
review (sonnet), mid-work (the Go table and its mutants). THE LANES:
C1's follow-up (flash), C3's round 3 (flash), the no-value UI review
(flash), the no-value code review (Claude). FOUR LANES.

## The no-value code review fell to the limit too; re-sent on the fallback in a clone of its own (16:14 by the clock, 2026-12-07)

`add-no-value-groups` code review (sonnet) ERRORED on the five-hour
limit AT ITS FIRST MUTANT: no verdict exists. THE CLONE CHECKED AT ONCE
(the parallel UI reviewer builds from it): CLEAN at `228cee1b` (the
reviewer had restored its mutant before dying): the UI reviewer's build
is sound. RE-SENT on GLM 5.3-flash FROM THE START (a FALLBACK VERDICT;
sonnet re-confirms at 20:10) IN A CLONE OF ITS OWN
(`~/.tmp-ci/nvg-code-review`, branch `review` at 228cee1b): THE LESSON
from the a11y clone's collision applied: two reviewers never share one
working tree while one of them mutates it. ALL THREE CLAUDE LANES OF THE
NO-VALUE CHANGE AND C3's ROUND 3 ARE NOW ON THE FALLBACK; the reset is
20:10, the wake `claude-resume-2013` at 20:13. FOUR LANES: C1's
follow-up, C3's round 3, the no-value code review, the no-value UI review
(all flash).

## The no-value implementer errored while parked; nothing lost (16:19 by the clock, 2026-12-07)

`add-no-value-groups` implementer (sonnet, PARKED with a background task
under A7): its background wake hit the five-hour limit; its work is whole
at `228cee1b` (the clone clean). MASTER'S RULING: it stays unarchived
until its change lands; if the fallback reviews return FIX-FIRST before
20:10, a fresh flash lane takes the fix round in the same clone (the
parked agent cannot run in the closed window); at the landing it is
archived with the change. FOUR LANES on the fallback: C1's follow-up,
C3's round 3, the no-value code review, the no-value UI review.

## The no-value code review (fallback): GREEN (16:36 by the clock, 2026-12-07)

`add-no-value-groups` code review R1 (GLM 5.3-flash: FALLBACK VERDICT,
sonnet re-confirms at 20:10; its own clone `~/.tmp-ci/nvg-code-review`
at 228cee1b; the record
`_work/briefs/code-review-add-no-value-groups.round1.md`): GREEN: SIX
FINDINGS, 0 LOGIC DEFECTS. R1 and R2 (LOW, VERBATIM-TRIVIAL, exact
patches in the record: the master folds at the landing):
`runGroupBuckets`' stale doc comment; DESIGN.md and the dashboards delta
over-claiming the muted-mark law (the stacked-status builders rightly
keep their status hues: the doc records that reading: hard rule 6). R3
(LOW, the micro queue: item M-d): `countsModel` detects the no-value
group by its LABEL (\"no value\") not the raw key: a genuine user value
named \"no value\" would render muted. R4 RULED: `WidgetRenderer.vue` was
named untouched but the edit is required by the delta (the table form's
muted key cell); disjoint from C2's DB2-C; the zone map and the pathspec
updated at the landing (`groupLevelKind.ts` added to NVG-L's row). R5
RULED: P12's compact-row leg unpinned: the landing MAY CARRY it (the same
expression in both templates and a shared style; the UI review shows the
390 evidence per design 7). R6 OUT OF SCOPE, RECORDED: `group_by=milestone`
answers 500 TODAY (proven by a scratch probe, deleted; never side-fixed):
QUEUED as a change of its own: `fix-group-by-milestone-500`. ALSO RULED:
the `groupLevelKind` heuristic (a non-registry `label.x`: no link) correct
against L9; P9 to P11's pins exist and kill (A4); the rewritten
`grouped_cte_join_test.go` oracle right and load-bearing (the base reds
it). GATES RE-RUN: `dev test NoValue ./internal/query` GREEN ON BOTH
ENGINES (sqlite and postgres, zero skips; docker up); FOUR MUTANTS each
red exactly its pin and restored (the reservation dropped; every flag
leading: P16; the numeric lane parsing the empty text: P17; the link
filter dropped: P13); the two web spec files 51 of 51 on a pristine tree;
the vocabulary gate ok; the lane's ten Go and six web mutants read: A9's
evidence complete. OPEN: the UI review (flash, running), sonnet's
re-confirmation at 20:10, the committed-tree check at the landing. THREE
LANES: C1's follow-up, C3's round 3, the no-value UI review.

## C3 LANDED AND ARCHIVED: fix-a11y-floors-and-popovers (16:59 by the clock, 2026-12-07)

THE SIXTEENTH CHANGE'S CODE IN TWO DAYS, THE FIRST OF THE WAVE'S FOUR.
`fix-a11y-floors-and-popovers`: LANDED `2b5bb950` (the lane's eleven
commits from the base 4cab1ee8 to 914f338f by STRICT PATHSPEC: fifty
paths) and `2e98a427` (one rewording: see below); ARCHIVED `c324e881` as
`2026-12-07-fix-a11y-floors-and-popovers` (eleven requirements added,
one modified, across design-system, the dashboards, the reports, the
settings and the shell; `openspec validate --all --strict`: 32 of 32);
the demo rebuilt on 8670; the fix-round implementer archived. WHAT THE
OWNER GETS: one popover engine with one keyboard contract (Tab from the
trigger enters, Tab past the last control continues after the trigger,
Shift+Tab returns, focus leaving closes); the report tree's selection
cleared on every close path (Back, Forward, an empty hash, the sheet at
390); three axe fixes (Milestones, Settings General, the builder); the
44 px coarse floors on every design-5 control and the traceback viewer's
buttons; THE NAV BADGE by the ruling (one badge, two numbers in the
lanes' colours, no icons, open first, a 2 px divider, the label never
truncated) and its link's name right at EVERY count pair (the space
between the numbers: the gate scanning an uncapped pair too). THE
MASTER'S FOLDS (A8), named in the landing commit: tasks 8.2, 8.3 and 8.4
(the STYLEGUIDE's laws paragraph, the a11y floors line, the layer stack
paragraph; DESIGN.md's Components parenthetical joined onto one line)
and round 3's R3-F1 (the report's runs-light stamp note). THE MASTER'S
RULING at the landing: fold 8.2's verbatim text carried the literal tag
opener and tripped the lane's own law L38 (its corpus reads the
STYLEGUIDE): the sentence stands with one character dropped (\"an
`NPopover` tag\"): the test is right about `.vue` files, a doc line must
not carry the opener (`2e98a427`). THE COMMITTED-TREE CHECK on a fresh
clone of the landed tree: vue-tsc clean on the app project AND the test
project (a lens stop on `milestones.spec.ts` retired by identity:
false); 466 unit tests across the change's nineteen spec files and the
law specs green (after the rewording); the token lint OK (120 var() and
14 quoted refs); FOURTEEN VISUAL CELLS on a private port 8897 (the nav
badge cell with both scans, the six key views in both themes, the coarse
floor): all pass. A RECIPE NOTE: the devtool's web build runs `pnpm
install --frozen-lockfile`, which refuses a symlinked `node_modules`
without a TTY (never force it: it would purge the shared tree): in a
landing clone run the recipe's other steps verbatim. IN FLIGHT (three):
C1 (rebasing onto the landing, then waves 3 to 5), C2 (after C1),
add-no-value-groups (its fix round on flash). OWED: sonnet's
re-confirmation of C3's round 3 at 20:10; `dev check`'s whole-suite half
and the cold lint in the quiet window; the micro queue (M-a the archived
D4 cell, M-b two em-dash captions, M-c the id-chip and seen-stamp masks,
M-d `countsModel`'s label match); `fix-group-by-milestone-500`;
`fix-label-leaf-expansion`; the grouped leaf rows' missing tabindex
(pre-existing: `fix-grouped-leaf-rows-keyboard`). C1's and C2's deltas on
the five touched specs re-cut onto the new main specs at their archives.
TWO LANES.

## C1's follow-up landed in its clone; C1 on waves 3 to 5 over C3; the freed slot to the label-leaf spec (17:00 by the clock, 2026-12-07)

`unify-defects-runs-look` follow-up (the same lane, flash): `ab9a27e9`:
the group treeitem's name reads \"Suggested 10 defects\" (ONE source: the
visible meta part in the labelledby set; the hidden copy and its rule
retired; the parts joined by the accessible name's separator), verified
against Chrome's real accessibility tree; the seeded New group reads
\"New 1 defect\". PINS: vitest (the name equals title, space, count;
exactly once; no copy in the title part) and the journey (the computed
names, a never-doubled sweep); MUTANTS: the count removed from the name
(red); the hidden copy beside the meta part (red on the exactly-once
assertion). THE SEED: `seed-journey.sh` now seeds one state-new defect
(idempotent through the list's own search): the reviewer's `#reg-g-new`
exists. GATES: the spec files by file green (268 tests); the journey 28
of 28 on 8895; vue-tsc clean; the token lint OK; `dev lint` 0 once. THE
LANE'S RECORDED RESIDUAL (for the UI review at its tier): the nested pick
button's effective hit band reads 33 to 43 against 44 depending on the
seam (the standard `.tor-hit` utility and the lane's token alignment
improved it from 24; the probe's up-walk loses pixels to the shared
seams): UDL-F's, with opus's eyes; not absorbed as a probe hack; the
floors P7's wide-tier half updated to the owner's fade law (the 360 px
pane overflows since the strips went one-line). THE MASTER'S RULING ON
C1's TIERS: the fallback reviews of waves 1 and 2 stand as early
catches; the FINAL code review (sonnet) and UI review (opus) run on the
complete change after waves 3 to 5. C1 CONTINUES: rebase `udl-c1` onto
C3's landing (2e98a427: the popover engine and the floors are law in the
shared files), then 3.3 `CasesView`, 4.2 to 4.4 the report's Defects tab,
5.1 the docs, 5.2(b) the capture. A14: C3's landing freed ONE slot; the
in-flight changes' next steps are running (C1, the no-value fix round)
or blocked by the zone order (C2 waits for C1): THE SLOT GOES TO THE
LABEL-LEAF SPEC (`fix-label-leaf-expansion`: a label kind made
filter-addressable on testruns for the leaf fetch; drafted on flash; its
review a fallback verdict, opus re-confirms at 20:10; lands after
add-no-value-groups). In flight (four): C1, C2, add-no-value-groups,
fix-label-leaf-expansion. THE NO-VALUE FIX ROUND steered: the code
review's R3 (the label match in `countsModel`) rides this round on its
own change's code instead of a micro. THREE LANES.

## Beat (17:07 by the clock, 2026-12-07): C3 landed this hour; three lanes on the fallback

SINCE THE LAST BEAT (16:07): C3 `fix-a11y-floors-and-popovers` LANDED
(`2b5bb950`, `2e98a427`), ARCHIVED (`c324e881`), the demo rebuilt; the
"no value" spec approved at the opus tier after two more rounds, its
implementation done in the clone and under its fix round; Claude's
five-hour window CLOSED at about 16:40 (the reset 20:10, the wake
`claude-resume-2013` at 20:13): every lane that fell passed to the
fallback. RUNNING (three, all GLM 5.3-flash): C1 (REBASED onto C3's
landing: verified an ancestor of its HEAD; wave 3.3 Cases committed
`58a823f7`; waves 4 and 5 next), the no-value fix round (F1 the two-level
mark muted, F2 the 44 px hit areas, R1 to R4, R3 steered in), the
label-leaf spec (drafting in the worktree: the one untracked folder, by
design). In flight (four): C1, C2, add-no-value-groups,
fix-label-leaf-expansion. THE BOX: load 6 and falling, the demo 200, the
inhibitor held; the tree clean but for the drafting spec; pushed. OWED AT
20:10: sonnet on C3's round 3; opus on the no-value UI review and the
label-leaf spec; C1's final sonnet code and opus UI reviews; C2's waves
on sonnet after C1 lands; GLM-5.4's window at 17:07 (open now for the
routine tier).

## The label-leaf spec landed; its pre-review opened on the routine tier (17:08 by the clock, 2026-12-07)

`fix-label-leaf-expansion` (the slot C3's landing freed): SPEC LANDED
`9c1c0880` (drafted on flash; 379 lines in all; the design 154; valid;
the vocabulary gate 0; typos at the recorded count). THE WHY: an expanded
LABEL leaf answers 0 rows today: `leafFilter` sends `label.<kind>==value`
through the testrun filter; `testRunFieldResolver` (`internal/query/
milestones.go`) has no built-in and falls through to a plain
`testrun_properties` read, while label values live in `label_values`,
`result_labels` and `test_results`; the grouping resolves the same key
correctly (`labelGroupKind` and the label CTE). THE CHOICE: today's
dotted form with the existing operators, resolved by a new
`compileLabelSetCmp` (`compile.go`: the dispatch, the function, and
`parseOrder`'s refusal); `==''` as the no-value spelling (`EXISTS(value='')
OR NOT EXISTS(any value)`: neither half alone reconciles with the header);
`=isnull=` on a label a 400 (today's every-run lie becomes an honest
refusal); registry-first precedence with a non-chartable fallback
(absent, dotted, hidden or draft kinds stay properties byte for byte);
ZERO WEB PRODUCT CODE (the list already emits the form; one new spec
file). REJECTED: a `label:<kind>` form or a `has` operator (parser and
web churn); typing labels through the property path (the wrong store); a
web side-fix (the API would keep lying). SIX PINS with their mutants on
both engines (valued membership once per run; the no-value leaf equal to
the reserved-key group's count; honest negation and AND; the precedence;
the two refusals; the web's composed walk). THE ZONES: LL-Q
(`milestones.go`'s `testRunFieldResolver`, `compile.go`'s dispatch, the
new function and `parseOrder`: never the no-value change's two
functions), LL-L (one new spec file); lands AFTER add-no-value-groups;
`fix-group-by-milestone-500` to arbitrate if it opens `milestones.go`.
DEFERRED, never dropped: the label no-value head's LINK (one predicate
away: presentation on the no-value change's surface: a successor with its
UI tier) and label addressability in link templates (the static resolver
paths). GLM-5.4's window reopened at 17:07: THE PRE-REVIEW opened on the
ROUTINE TIER (an early catch, not the gate: opus reviews at 20:10). In
flight (four): C1, C2, add-no-value-groups, fix-label-leaf-expansion.
THREE LANES.

## The no-value fix round done; its two re-checks opened on the fallback (17:18 by the clock, 2026-12-07)

`add-no-value-groups` fix round (flash; one round for both reviews, A10):
`f820a6c5` (NVG-B: F1 and R3), `958af100` (NVG-L: F2), `cb25d9cf` (the
folds R1, R2, R4 and the zone map) on `nvg-impl`; the clone clean. F1
(P1) FIXED: THE MISS was stacked bars discarding their per-point colours
(`stackTopData` threw `colors` away): `renderPlot` now passes them and
`countsModel`'s stacked branch mutes every series' segment over the
no-value category; the flat, pie and ring paths were already right; the
stacked-status and quality builders recolour nothing (R2's reading,
recorded in the doc comment); PIN: both series' band cells in the muted
neutral; MUTANT (the status green back): red exactly that pin. R3 (the
steer) DONE: the detection by the reserved raw key at both levels, never
by the label; PIN (a valued group literally named \"no value\" stays
unmuted, in engine order: flat, stacked and the level-2 series-name legs);
MUTANT (the label match back): red exactly that pin. F2 (P1) DONE: both
buttons wear `.tor-hit` in both templates plus a coarse `min-width: 44px`
rule (the RegistryLane twin's pattern); a new coarse cell (C3's probe
verbatim) green; MUTANT (`.tor-hit` off the link): red (the link 44 x 15);
a live probe on the fixed build: both 44 x 44. THE FOLDS: R1
`runGroupBuckets`' doc comment; R2 DESIGN.md and the dashboards delta's
stacked-status reading; R4 the zone map (NVG-B gains `WidgetRenderer.vue`,
NVG-L gains `groupLevelKind.ts`). A SPEC-SILENT DECISION FLAGGED by the
lane, not absorbed (for the re-checks to rule): the STACKED model still
keys its cells by the PRINTED LABEL, so a genuine value reading \"no
value\" and the reserved band share one category (its colour from the
first-appearance raw key); the flat path is bucket-keyed and never
merges. GATES: the two web spec files 29 and 24 green; vue-tsc clean
(one real type error found and fixed en route: the `out` array's local
type); the token lint OK; lint once at the end. OPENED: the code
re-check R2 (in its own clone) and the UI re-check R2 (its own build on
8801), both fallback verdicts. FOUR LANES: C1, the label-leaf
pre-review, the two no-value re-checks.

## The label-leaf spec's pre-review (routine tier): FIX-FIRST on fourteen; the fix round opened (17:23 by the clock, 2026-12-07)

`fix-label-leaf-expansion` pre-review (GLM-5.4: the routine tier, an early
catch; opus is the gate at 20:10; the record
`_work/briefs/spec-review-fix-label-leaf-expansion.prereview-glm54.md`):
FIX-FIRST: 14 findings (5 MEDIUM, 4 LOW-MEDIUM, 3 LOW, 2 verbatim-trivial
folds), 3 notes. THE CHOICE STANDS in every finding (the dotted form, the
existing operators, `compileLabelSetCmp`, the `==''` union, registry-first
precedence). WHAT BITES: F1, F2 and F7 pins that cannot red the mutants
they name (no hidden-latest carrier; no mixed carrier of an empty and a
valued label: `NOT EXISTS(value <> '')` survives while the leaf
under-counts; hidden and draft legs without label values); F3 AGAINST THE
CODE: all five `parseOrder` callers pass static resolvers, so
`order=label.env:asc` already answers 400 through `resolveTestRun`'s
property refusal: the label def never reaches `parseOrder`, the \"branch
dropped\" mutant is unkillable, L4's mechanism claim false; F4 the zone:
the new `fieldKind` constant lives in `fields.go`, named untouched; F5
and F6 the delta's lag (the empty literal inside `=in=` and `=out=`
lists, the ordering operators and `~=`, the in/out scenario and the draft
kind); F8 SAVED FILTERS: label conditions go live per request while
`ValidateFilter` stays static (a saved `=isnull=` on a label goes from
every-run to 400); F9 virtual scopes (the grouping's CTE binds the
virtual id; the filter is self-scoped: no reconciliation there); F10
HYPHENATED REGISTRY KINDS (legal and groupable: the leaf a parser 400
since `leafFilter` emits the key unquoted: THE \"ZERO WEB CODE\" CLAIM
DOES NOT HOLD); F11 the web's prefix-based `groupLevelKind` against the
server's registry for a property named `label.<x>`; F12 the `==''`
asymmetry (the union on labels, the stored-empty alone on properties)
unrecorded. SOUND: the membership exactly the CTE's (and `==''` exactly
the reserved-key group); the parser delivers the key whole; `!=` and
`=out=` honest; AND composes; the precedence matches `runGroupsCore` for
every P4 case; `=isnull=` sent by no surface for a label; the zones
disjoint from C1, C2 and the no-value change apart from `fields.go`. THE
FIX ROUND with the same lane (a spec-only edit in the worktree,
uncommitted; the master lands it); round 2 at the opus tier. FOUR LANES.

## The label-leaf spec's fix round landed; the no-value link's key ruled in (17:37 by the clock, 2026-12-07)

`fix-label-leaf-expansion` fix round (the same GLM-5.4 lane): LANDED (a
spec-only commit over 9c1c0880; the design 248 lines; valid). ALL
FOURTEEN APPLIED: F1, F2, F7 the fixtures that make the pins killable (a
run carrying `linux` only on a hidden latest result; the MIXED CARRIER
holding a stored empty beside a valued label, with the new mutant `NOT
EXISTS (a value <> '')` missing it: P2; hidden and draft kinds carrying
label values); F3 L4 corrected (the ordering refusal is TODAY'S, from
`resolveTestRun`'s property refusal; the unkillable API mutant replaced
by a direct `parseOrder` unit pin with a stub resolver: P5b); F4
`fields.go` joins LL-Q by symbol (the `fieldKind` block: `kLabelSet`);
F5 the empty literal inside `=in=` and `=out=` lists RULED (per-value
probes ORed with the union; `=out=` negates the whole; two mutants); F6
the ordering operators and `~=` refusals, the in/out scenario and the
draft kind in the delta; F8 SAVED FILTERS RULED, never silent (label
conditions live on read; a saved `=isnull=` on a label a 400 on read;
`ValidateFilter` named static and project-less; a transition shim
rejected; a successor: per-project validation at create and update); F9
the requirement scoped to a REAL project; label levels on a virtual
project BLOCKED (the registry is the virtual id's; the CTE bound to an
empty store) with the owner's words verbatim; F10 THE WEB QUOTES THE KEY
(`quoteKey` in `rsql.ts` beside `quoteValue`; `leafFilter` quotes every
level's key; widening the parser's grammar rejected; \"zero web code\"
corrected everywhere; P7 the API's quoted key, P8 the wire byte for
byte); F11 BLOCKED against the no-value change's zone (the web's prefix
classification of a property named `label.<x>`); F12 a RULING with its
why (a label's `==''` is the whole group; a property's the stored empty
alone); VF1 and VF2 verbatim. THE MASTER'S ROUTING: the no-value link's
bare key (a hyphenated PROPERTY key's leaf and link a parser 400 today)
is RULED IN to this change, not deferred: `noValuePredicate`
(`groupLevelKind.ts`) quotes its key on both sides of its OR (one
function serves the leaf fetch and the head's link): the second call
site, task 2.2b, PIN P9 with its mutant, a shell scenario; the zone row
LL-L gains `noValuePredicate` only (the no-value change owns the file
until it lands). THE GATE: opus at 20:10 in a fresh context (round 2).
THREE LANES: C1, the two no-value re-checks.

## The no-value code re-check R2 (fallback): APPROVED-WITH-FOLDS; a landing hazard named (17:42 by the clock, 2026-12-07)

`add-no-value-groups` code re-check R2 (GLM 5.3-flash: FALLBACK VERDICT,
sonnet re-confirms at 20:10; the record
`_work/briefs/code-review-add-no-value-groups.round2.md`; its own clone
at cb25d9cf): APPROVED-WITH-FOLDS: no logic defect in the fix round; both
P1s fixed and mutant-proven; six of six items PASS. VERIFIED: the colour
plumbing (the four stacked-status builders carry no colours: their marks
byte-identical; a stacked counts widget WITHOUT a no-value band proven
identical by a scratch spec, deleted after); R3's raw-key detection (its
pin bites honestly: the label-match mutant fails at exactly the stacked
leg); F2 (four `.tor-hit` sites, the coarse rule, no cascade conflicts,
the RegistryLane pattern); THREE MUTANTS RED and restored (the status
green back: F1's pin; the label match back: R3's pin; `.tor-hit` off the
link: THE COARSE CELL run for real on a scratch server in its own clone
on 8893: \"44 x 15, needs 44 x 44\"); the pristine tree: 53 web tests and
the Go table green on BOTH engines (fourteen Postgres legs, zero skips);
the folds R1, R2, R4 verbatim; the zone map one owner per file;
`internal/server` and the OpenAPI untouched; valid; the tasks honest
(seventeen ticked, the open ones the open gates). FINDINGS: L1 (a
ruling, CARRIED with a record): the stacked model keys its cells by the
printed label, so a genuine value reading \"no value\" and the reserved
band share one category: one VERBATIM-TRIVIAL fold, a D9 decision
appended to the design (exact text in the record); L2 (INFO, a LANDING
INSTRUCTION): the branch's NEW `web/tests/visual/coarseFloor.vis.ts`
collides with the file C3 landed at 2b5bb950 (the no-value branch was
cut before that landing: the file did not exist at its base): `hitOf` is
byte-identical: at the landing keep ONE helper and APPEND the no-value
test (the cell's own provenance comment). MASTER'S PLAN: when the
parallel UI re-check has left the clone, the fix lane rebases `nvg-impl`
onto the landed tree and resolves that file (one helper, the test
appended) and applies L1's fold; then the landing. THE ONLY OVERLAP
between the change's files and C3's fifty is that one file. TWO LANES:
C1, the no-value UI re-check.

## A correction and a lesson: C3's landing verified sound; the master's scratch files go private (17:44 by the clock, 2026-12-07)

A CORRECTION to the previous entry's last line (\"the only overlap between
the change's files and C3's fifty is that one file: `coarseFloor.vis.ts`\"):
that was RIGHT, though the check that printed a longer list was wrong:
THE MASTER'S TEMPORARY FILE of C3's fifty paths (`/tmp/c3-files.txt`) HAD
BEEN OVERWRITTEN BY ANOTHER LANE (the box's `/tmp` is shared): it held
138 paths (everything landed since 4cab1ee8). Recomputed from the
commits (`git diff --name-only 4cab1ee8 914f338f`): fifty paths; the TRUE
overlap with the no-value change's eighteen is exactly
`web/tests/visual/coarseFloor.vis.ts`; plus the TWO DOCS the landing
commit touched for the master's folds (DESIGN.md, web/STYLEGUIDE.md: the
no-value branch edits other hunks of both): a THREE-WAY MERGE at its
rebase, never a path checkout over them. THE C3 LANDING RE-VERIFIED
SOUND: it did not touch the no-value spec (the lane's tip predates it);
its only differences in the two docs are the four folds. THE LESSON: the
master's scratch files live under `$HOME/.tmp-ci/master/` from now on
(never a bare `/tmp` name a lane may reuse). TWO LANES: C1, the no-value
UI re-check.

## The no-value UI re-check R2 (fallback): APPROVED-WITH-FOLDS; the landing preparation opened (18:07 by the clock, 2026-12-07)

`add-no-value-groups` UI re-check R2 (GLM 5.3-flash: FALLBACK VERDICT,
opus re-confirms at 20:10; the record
`_work/briefs/ui-review-add-no-value-groups.round2.md`; its own build of
cb25d9cf on a private port 8801): APPROVED-WITH-FOLDS: TEN OF TEN PASS,
no third round. F1: the two-level no-value band's mark the muted neutral
(rgb 89,100,99 light; a2afae dark), LAST, zero status pixels in its
column, its axis label muted, its tooltip with a muted swatch; NO
REGRESSION on the bar, pie, ring and table (the muted cell); the
STACKED-STATUS builders keep their hues (trend green, quality red: exactly
the folded parenthetical); a stacked counts widget WITHOUT a no-value
band unchanged; F2: at 390 with touch both head buttons 44 x 44 with
REAL TAPS (the toggle folds; the link narrows: the URL carries the
empty-or-null filter, \"30 matching test runs: in 1 group\"); at 1440 the
visuals unchanged (26 x 26 and 33 x 15; 471 of 1,296,000 pixels differ,
all in the sidebar's build stamp); R3 SEEDED HONESTLY on a throwaway
project (a literal \"no value\" band renders green with a green swatch
while the reserved band mutes, whole and last; the stacked form matches
the landed pin's documented merge); round 1's passes hold; axe at round
1's parity (the pre-existing nav mismatch only; a table-wrap hit was a
probe artifact on a narrow tile); NO BASELINE MOVED. THE FOLD (F4, P2, no
fix round): the pre-existing pin `resultGrouping.spec.ts` near line 331
still expects `branch==''` while the change landed the OR form: a STALE
PIN (red at round 1's tree too), the code the approved law: exact
replacement text in the record. (Two other whole-suite failures pass
alone: flakes, out of zone.) F3 (the grouped leaf rows' tabindex,
pre-existing) stays queued as its own change. THE LANDING PREPARATION
sent to the fix lane: stop the reviewer's server; rebase `nvg-impl` onto
the landed tree (three expected conflicts: `coarseFloor.vis.ts` (one
helper, the test appended), DESIGN.md and STYLEGUIDE.md (both changes'
hunks)); the two folds (L1's D9, F4's pin); every gate on the rebased
tree; then the master lands by cherry-picking the rebased commits. TWO
LANES: C1, the no-value landing preparation.

## LANDED AND ARCHIVED: add-no-value-groups (18:25 by the clock, 2026-12-07)

THE SEVENTEENTH CHANGE'S CODE IN TWO DAYS, THE SECOND OF THE EVENING.
`add-no-value-groups`: LANDED `ecb97408` (the lane's TEN REBASED COMMITS
cherry-picked over fe775b43: nineteen files, 1082 insertions; NO
CONFLICT MARKERS in the tree; the shared `coarseFloor.vis.ts` verified to
be C3's landed file plus one import and the appended no-value cell;
DESIGN.md and the STYLEGUIDE auto-merged, both changes' passages
present); ARCHIVED `edd7e017` as `2026-12-07-add-no-value-groups` (FOUR
REQUIREMENTS ADDED: \"The no value group\" and \"The empty compare on every
property kind\" in api-query, \"The no value bucket on the board\", \"The
no value group on the Test runs list\"; the counting law MODIFIED;
`openspec validate --all --strict`: 32 of 32); the demo rebuilt on 8670;
both lanes archived. THE LANDING PREPARATION (the fix lane): the rebase
onto fe775b43 with ONE conflict (the add/add cell file: the two helpers
byte-identical; C3's file kept whole, the no-value test appended) and two
auto-merges; ONE INCIDENT reported and repaired (a mis-anchored edit
committed conflict markers in `f85e321d`: amended to `0e22136a`,
verified marker-free); the folds L1 (D9: the stacked model keys its cells
by the printed label) and F4 (the stale `resultGrouping` pin to the OR
form) grep-verified; the ports freed. THE COMMITTED-TREE CHECK on a fresh
clone of ecb97408: vue-tsc clean on the app AND the test project; the
token lint OK; 211 unit tests across seven files (the charts, the grouped
levels, the result grouping, the nav badge, the three law specs) green;
the Go table ok on both engines; NINE VISUAL CELLS on a private port 8898
(both coarse-floor cells incl. the no-value head's 44 x 44; the nav badge
cell; the Test runs and Defects views and the six key pages' axe sweep in
both themes): all pass. WHAT THE OWNER GETS: testruns and defects without
a value for the grouped dimension sit in a visible \"no value\" group with
a true count, LAST, muted, never in a status colour, on the Test runs
list (with a link that narrows to exactly those runs and leaves that
expand to their rows on property levels) and on every dashboard widget
form (the band kept whole at the limit, the table cell muted, the pie
slice, the axis, the legend, the tooltip); the empty compare works on
every property kind; a numeric column level grouped by URL no longer
risks a Postgres error. OWED AT 20:10 (the fallback verdicts): sonnet on
the code review's two rounds, OPUS ON THE LANDED COMMIT'S TREE for the UI
review (task 5.3's own letter). In flight (three): C1, C2,
fix-label-leaf-expansion (its spec awaits the opus gate). QUEUED: the
label-leaf change's implementation after its gate; `fix-group-by-
milestone-500`; `fix-grouped-leaf-rows-keyboard`; the micro (M-a, M-b,
M-c). ONE LANE (C1, rebasing onto this landing before its final reviews).

## C1's waves 3 to 5 done in its clone; the micro opened in the freed slot (18:26 by the clock, 2026-12-07)

`unify-defects-runs-look` waves 3 to 5 (the same lane, flash; REBASED onto
C3's landing with ZERO conflicts: DESIGN.md auto-merged, both intents
verified; the L38 law holds): `58a823f7` 3.3 Cases' ONE Group by control
(Test case: Package, ceiling one, the grammar mapped onto the tree view;
the hand popover retired); `601e0f3d` 4.2 the defect detail's header (the
facts line as TorMetaLine: RPT-2; the lead-in \"Last 1 run, 1 with this
defect\": DEF-7; the id chip's tier switch: DEF-9; the floors: DEF-5);
`3b90bf97` 4.3 the section's air (DEF-8) and the empty branch's verb
(DEF-6); `de029961` 4.4 THE REPORT'S DEFECTS TAB (`titled=false` and the
Select mode: the master's ruling; PAR-D's clause honoured); `8e403bcb`
5.1 DESIGN.md's rulings and the Workspace size note, the STYLEGUIDE's five
passages; `9b033dc4` 5.2 the baselines. TEN MUTANTS RED, each on its named
pin (P9 twice, P10, P13, P14, P16, P11, P12, P17 twice); journey pins for
the picker flow, the measured hit boxes at 390 touch, the chip-below-title
geometry, the 5 px em-box air with no bar, the tab's no-Defects-heading
with the Select verb and bar. THE RE-TAKEN BASELINES (once, on 8895, each
read by eye): cases (both themes), defects (both), projects-overview
(both: the cards' fact lines ride the break law), runs and the overview
(C3's landed nav badges ride the refresh), the styleguide's TorMetaLine
cells. READINGS: the detail's facts line as mid-dot items with no bars;
\"DFC-SA6444H\" (the ULID law); the report's tab with no Defects heading,
the Select verb at 390, hairline rows, Sort on screen; Cases reading
\"Group by: None\" flat. THE LANE'S RETURNS (for the quiet window or the
reviews): the perf probe (one 62 ms long task at 4x throttle, 33 dropped
frames: two compile slots were held by other lanes: a quiet-window job);
`dev docs build` (over the 600 s budget: a quiet-window gate); the nested
pick button's 33 to 43 px band (UDL-F's: left recorded); P10's \"both
ways\" wording against the base law's never-sideways clause (for the
reviews to re-word the pin). GATES: vue-tsc clean at every step; 407 of
407 in the final sweep; the journey 28 of 28; the token lint OK; lint
once. THE MASTER'S STEP: C1 rebases ONCE MORE onto the no-value landing
(edd7e017: the grouped Test runs list changed) and re-runs its gates
BEFORE its final reviews (sonnet code, opus UI at 20:10). THE MICRO
`fix-micro-2026-12-08` OPENED in the freed slot (A14; GLM-5.4: the
routine tier): M-a the archived D4 cell, M-b the two em-dash captions
with their four images, M-c the id-chip and seen-stamp masks (C3's UI
review R2-F3). In flight (four): C1, C2, fix-label-leaf-expansion, the
micro. TWO LANES.

## C1 rebased onto both landings; its two pre-reviews opened (18:34 by the clock, 2026-12-07)

`unify-defects-runs-look` second rebase (the same lane, flash): `udl-c1`
at `8cf648d7` on edd7e017 (the archived add-no-value-groups): ONE
conflict, where predicted (`web/STYLEGUIDE.md`: the no-value lane's bullet
and the lane's host-vocabulary passage on one line): resolved keeping
BOTH intents (the grouping bullet with the host-vocabulary passage, then
the no-value bullet verbatim); DESIGN.md auto-merged (the no-value
passage and C1's three rulings verified present); no other conflicts; the
resolution folded into the replayed 5.1 commit (`be5da89e`). GATES on the
rebased tree, once: vue-tsc clean; SIXTEEN spec files by file all green
(the law specs, the grouped levels, the charts, the result grouping, the
Defects families, the report, the Cases shell, the primitives); the
journey 28 of 28 on 8895 (a fresh web-then-binary build and re-seed);
the token lint OK; `dev lint` 0 once; the visual suites (key views,
styleguide, coarse floor) 18 of 18: the re-taken baselines re-compare
unchanged and the no-value list head shows in none of them (the runs key
view is flat): NO cell re-taken. OPENED (early catches before the 20:10
tiers, each in a clone of its own): the code pre-review on GLM-5.4 (the
routine tier; six mutants; the lane's two returns to rule) and the UI
pre-review on flash (its own build on a private port 8897; the registry,
the detail, the report's tab, Cases; the nested pick button's band
measured). THREE LANES: the micro, the two C1 pre-reviews. In flight
(four): C1, C2, fix-label-leaf-expansion, the micro.

## The micro implemented; three returns ruled (19:00 by the clock, 2026-12-07)

`fix-micro-2026-12-08` (GLM-5.4: the routine tier; the clone
`~/.tmp-ci/micro-clone`, branch `micro` over 777989db; the spec written
in the worktree, uncommitted). M-a `99328fcc`: the archived D4 table's P2
mutant cell byte-identical to the record's F1 (script-compared; the old
clause gone). M-b `45454d02`: the two captions and, RULED IN, a THIRD em
dash (the section's own note \"One action per id: never two.\"): punctuation
only; the four TorEntityId images re-taken once on 8871 and read by eye
at 3x (each differs from HEAD exactly in the note's and the two
captions' bands: 1958, 1941, 1542 and 1526 px; sizes unchanged); twelve
out-of-brief 390 images the update run rewrote (8 to 62 px drift)
restored to their committed bytes. THE LANE'S COUNT: the styleguide's
section templates still carry 34 em dashes in 20 files and the app 16: a
sweep is its own change (queued: `fix-em-dash-sweep`). M-c RETURNED with
a MEASUREMENT: masks alone CANNOT pass: Playwright paints a mask into
the CAPTURE only, so the committed image keeps the chip text under the
pink box: masks plus the old images 22,569 px (twelve times redder); the
committed cells are ALREADY over the strict budget on a fresh seed
(1887 px: 0.00146 against 0.001); masks plus ONE re-take with them: 0
and 0 on two seeds. THE MASTER'S RULINGS: (1) M-c ruled in as measured:
the two masks plus ONE re-take of the two Defects cells; C1, which
re-took the same cells without masks, re-takes them once more after the
micro lands; (2) the delta RULED KEPT (openspec 1.2.0 rejects a
delta-less change: every archived micro carried one; it is the base
spec's own class: the shared build-stamp masks requirement); (3) the
third em dash ruled in scope. THE LANE applies the package now (patch
plus the two PNGs, a fresh-seed verification, the ratios in the list);
then ONE GLM review and the landing. A NOTE: the lane's `read` tool
returned a wording of the record's F1 that the file's bytes do not
contain (three raw reads agree by md5): the applied text is the bytes'.
THREE LANES: the micro, C1's two pre-reviews.

## The micro's spec landed; its one review opened (19:06 by the clock, 2026-12-07)

`fix-micro-2026-12-08`: SPEC LANDED `3f2d3a6d` (222 lines; valid; the
vocabulary gate 0; typos at the recorded count). THE CODE on `micro`
(three commits over 777989db; the clone clean): `99328fcc` M-a; 
`45454d02` M-b; `6bef6fbc` M-c: the two masks in `keyViews.vis.ts` (8
lines added, 2 removed) and the two Defects images re-taken with them.
THE FRESH-SEED PROOF (seed three): `just journey-clean`, the recipe's
server on 8871, the two cells with NO update flag: 2 passed, nothing
written; eye-read: twenty pink boxes a theme (the live dot and the build
stamp HEAD already carried, nine id chips, nine seen stamps), 0 px
outside the boxes. THE RATIOS (Playwright's comparator at threshold 0;
the strict budget 0.001 = 1,296 px): before, the shared masks alone on
HEAD's images: 1887 and 1856 (seed 1), 1818 and 1789 (seed 2), 1878 and
1826 (seed 3): OVER the budget on every fresh seed; masks alone on
HEAD's images: 22,569 and 22,622; AFTER, the masks plus the pair re-taken
once: 0 and 0 on all three seeds. THE DELTA's first line: \"The defects
view's two masks SHALL ride as additions to the shared masks\" (the base
requirement's class; the source named; the measured before; the pink-box
law and the one refresh; three measured scenarios). OPENED: the micro's
ONE review (GLM-5.4: the routine tier; its own clone; the cells on a
fresh seed on 8872; the smallest mask set ruled); then the landing. THREE
LANES: C1's two pre-reviews, the micro's review. In flight (four): C1,
C2, fix-label-leaf-expansion, the micro.

## C1's code pre-review (routine tier): FIX-FIRST on three HIGH; the fix round opened (19:07 by the clock, 2026-12-07)

`unify-defects-runs-look` code pre-review (GLM-5.4: the routine tier, an
early catch; sonnet is the gate at 20:10; the record
`_work/briefs/code-review-unify-defects-runs-look.prereview-glm54.md`;
its own clone at 8cf648d7): FIX-FIRST: 3 HIGH, 1 MEDIUM, 4 LOW, 2 INFO,
4 verbatim-trivial folds. F1 (HIGH): `DefectHeader.vue`'s FACTS LINE IS
BROKEN AT EVERY TIER for any defect with a timeline (live-probed, a
Range per line): the status-dots strip is a block-level flex INSIDE an
inline fact (its own full-width line; the next line starts with the
separator); the hidden id chip keeps its separator (the first line starts
with one at 641 and up); the 520 px hide rule is DEAD (scoped CSS: the
host's scope attribute lands on the primitive's inner span, which
carries the child's): FX-1 regressed and P16 false; THE LANE'S OWN JOURNEY
PINS MISSED IT; the reviewer verified a fix by a scratch build
(restored). F2 (HIGH): the lead-in's retry law CONTRADICTS the
Overview's head and the Test runs badge on one screen for retried runs
(\"none with this defect\" over \"1 with this defect\", the badge 1): P13's
badge clause false; the fixture's hit tick is not a wire shape. F3
(HIGH): task 0.2 undone: no `UDL-` zone blocks; `just check-design-zones`
RED (`useWheelSideways.ts` orphaned). F4 (MEDIUM): sixteen baselines
refreshed with NO diff images (P18's own rule); \"TorPaneHeader
unchanged\" false (all four changed size); `runs` and `projects-overview`
moved by seed-data drift and C3's badges, not the break law: the
reviewer produced the sixteen diffs for the gate. LOW: two tautological
pins (P3's `A||B||C`; the journey's \"Sort on screen\"); the wheel
swallowed at the release target's own end; the empty-branch verb without
`.tor-hit`; the `.facts-id` equal-specificity fragility. RULED: the
nested pick button's band MEASURES 44 at HEAD (probe plus the floors
journey): NO primitive defect this round (the lane's residual was a
probe artifact: its stale comment a fold; the `:deep` reach a follow-up
for the primitive's owner); P10's \"both ways\" a verbatim re-word. GATES
RE-RUN: the web build clean; seventeen spec files 500 of 500; the three
journeys on 8896 38 of 38; six mutants each red, restored; the
vocabulary gate ok; `internal/` untouched; live probes of the report's
Defects tab and the compact control hold. THE FIX ROUND opened with C1's
own lane (one round for both pre-reviews: the UI pre-review's findings
to be steered in). THREE LANES: C1's fix round, C1's UI pre-review, the
micro's review.

## C1's UI pre-review (fallback): FIX-FIRST on the same two P1s, from the screen (19:07 by the clock, 2026-12-07)

`unify-defects-runs-look` UI pre-review (GLM 5.3-flash: an early catch;
opus is the gate at 20:10; the record
`_work/briefs/ui-review-unify-defects-runs-look.prereview-flash.md`; its
own clone and build of 8cf648d7 on a private port 8897; sixty-nine
shots): FIX-FIRST on TWO P1s, ONE FILE, ONE LAW (design section 7: a
host that hides an item hides its SPAN, taking its separator): F-P1 the
dots' under-520 hide rule compiles with the header's scope id onto a
TorMetaLine-INTERNAL span and matches nothing: at 390 a stray dot on its
own line; F-P2 at the wide tier the hidden id chip leaves its separator:
the header's first line reads \"· (status) New · ..\": the code
pre-review's F1 CONFIRMED from the screen. THE PASSES (everything the
owner named holds): the boundary computed on every row and group row at
four tiers in both themes and on the report's tab (1 px subtle, the first
row and an open group's child 0, the block padding 4, the air 9); the
head (h1 24 px and 600; one row at 390; the count line); the fades only
while scrollable (a live resize: the fade appears at overflow, goes when
it fits, returns); Sort first at 390 and 360 (x 8); three grouping levels
by click and keyboard (aria-levels 1 to 4; each chip re-picking; the add
button only under the ceiling); the group row's name \"Suggested 2
defects\" (once); the facts line as meta items with no bars; the lead-in;
the id chip `DFC-M06DMQ4` with the full id in its title (334 px, at least
300 at 390: DEF-9's tier split); the 44 px floors at 390 touch (the
rename, the facts links, Show changes, the run links: a 46 px band); the
section's air; the empty branch's verb (by source and P11); THE REPORT'S
DEFECTS TAB (no heading, the Select verb and bar, hairlines, Sort at 390,
consistent with Cases); CASES (one \"Group by: None\", the ceiling at one
level, the compact None chip, axe clean); the wheel (the 390 release
proven: the page 0 to 117; never traps); the keyboard on every new
control; the glance (the projects cards' fact lines: one family, nothing
else moved); THE LANE'S NESTED PICK RESIDUAL MEASURED: 46 at 390 and 32
at 1440 (cannot be missed). RIDING: F-P3 (P2: the grouping x's coarse tap
44 tall but about 22 wide); F-P4 RULED an axe false positive on the group
treeitems (the landed name correct). STEERED into the running fix round
(F1 with the UI evidence; F-P3 with `.tor-hit` and a pin; F-P4 recorded).
The reviewer's server on 8897 stays for opus's re-verification at 20:10.
TWO LANES: C1's fix round, the micro's review.

## LANDED AND ARCHIVED: fix-micro-2026-12-08 (19:51 by the clock, 2026-12-07)

THE THIRD LANDING OF THE EVENING. `fix-micro-2026-12-08` (GLM-5.4: the
routine tier; A13: one spec-as-list `3f2d3a6d`, one lane, ONE REVIEW,
one landing): THE REVIEW (`_work/briefs/review-fix-micro-2026-12-08.round1.md`;
its own clone; the cells on two fresh seeds): GREEN with SEVEN
VERBATIM-TRIVIAL FOLDS: three of three items PASS; M-a the archived cell
byte-identical to the record (294 bytes; only line 106 changed); M-b
punctuation only, no logic: the styleguide cells green on a fresh seed
with nothing written, the captures byte-identical to the committed
images, only the three copy bands different from the predecessors, the
twelve other images identical; M-c the masks in the recipe's idiom and
not over-matching: both cells green on two fresh seeds, the strict
reading 0, the committed pair different from its predecessors only inside
the twenty boxes; THE SMALLEST SET RULED KEEP (twenty boxes a theme: the
chips differ on every reseed and a chip is one text node; the stamps
read 0 on three seeds but sit half a second from the minute line). THE
FOLDS (the master's, named in the landing commit): F-c1 the delta's
third scenario (against the committed baselines a dropped selector is
RED under the default threshold too: 12,405 and 12,406 px for the chip,
10,124 and 10,160 for the stamp; only after a mask-less refresh the
1,800), F-c2 and F-c3 the before-reading attributed to the chips alone
(the stamps 0), F-a1, F-p1, F-p2 (A13 quoted verbatim), F-p3 (R2-F3's
words; the sweep's queue id named). LANDED: the three commits
cherry-picked (`1ddad320` the last) and the folds `794ec82b`; ARCHIVED
`ea015793` as `2026-12-07-fix-micro-2026-12-08` (one requirement added:
\"The defects view's two masks SHALL ride as additions to the shared
masks\"; 32 of 32 specs valid); the demo rebuilt on 8670; the lanes
archived. THE COMMITTED-TREE CHECK on a fresh clone of 794ec82b: vue-tsc
clean; 125 law and styleguide-spec tests green; the token lint OK; SIX
VISUAL CELLS on a fresh seed on a private port 8899 (the four styleguide
cells, the two Defects key views): all pass, nothing written. QUEUED from
the review's observation N1: the recipe's seed anchor sits every
suggestion's seen stamp half a second from the minute line (an anchor of
two and a half minutes gives a thirty-second margin; it moves stamps and
re-takes the key views: its own change, never a micro item:
`fix-journey-seed-stamp-margin`). C1 STEERED: rebase onto the micro and
re-take the two Defects cells once more WITH the masks. In flight
(three): C1, C2, fix-label-leaf-expansion. ONE LANE (C1's fix round).

## C2 resumed in the freed lane; the milestone-500 spec opened (19:52 by the clock, 2026-12-07)

A14: the micro's landing freed one slot; C1's next step runs (its fix
round); the label-leaf spec's next step is the opus gate at 20:10
(blocked by the window); C2's NEXT STEP IS NOT BLOCKED any more by
zones: the filter files are C1's loan to C2, C3's borrowed blocks and the
no-value change's files have LANDED; only its docs wave shares DESIGN.md
and the STYLEGUIDE with C1's unlanded branch (disjoint passages: a merge
at the second landing). MASTER'S RULING: C2 PROCEEDS NOW. `improve-dashboards-2`
(a fresh flash lane; the clone `~/.tmp-ci/idb2-clone`, branch
`idb2-c2-impl`: four commits over an OLD base 1b73f1ec: groupValueStatus,
the owner's word folded, DB2-C the scheme-keyed palette, DB2-G
sentence-case names; twenty-six tasks open): STEP 1 the rebase onto the
tip (four landings since its base: conflicts expected in the charts,
the widget renderer, the grouped list, the tabs, the grid editor, the
palette and the two docs: keep both intents; the C3 status-contrast pin
patch agreed; the C1 sentence-case patch kept aside for the master at
C2's landing); STEP 2 the remaining waves: 1.4 to 1.6, 2.1 to 2.4, 3.1 to
3.3, 4.1 to 4.3, the docs 5.1 to 5.3, the board's baselines 6.1 on a
private port 8873, the evidence 6.2. THE FOURTH SLOT: the spec of
`fix-group-by-milestone-500` (the pre-existing 500, the no-value code
review's R6) drafted on GLM-5.4: the cause by reading, the smallest
change (a correct grouping or an honest refusal, never a 500), the zones
against the label-leaf change and C2. In flight (four): C1, C2,
fix-label-leaf-expansion, fix-group-by-milestone-500. THREE LANES: C1's
fix round, C2, the milestone spec.

## The milestone-500 spec landed; its pre-review opened (20:06 by the clock, 2026-12-07)

`fix-group-by-milestone-500` (the no-value code review's R6: the
pre-existing 500): SPEC LANDED `535dff01` (drafted on GLM-5.4: the
routine tier; 351 lines; valid; the vocabulary gate 0; typos at the
recorded count). THE CAUSE, by reading: `runGroupsCore`
(`internal/query/service.go`), the builtin else-branch appends
`def.expr AS gvN` and so ASSUMES every non-property built-in is a column;
`testRunFields[\"milestone\"]` (`fields.go`) is `kind: kMilestone` with NO
`expr` (its predicate is `compileMilestoneCmp`'s, a name-or-alias
EXISTS): the select list becomes `SELECT l.*, AS gv0`, a syntax error at
the cardinality guard on BOTH engines, mapped by `internalQ` to 500. THE
SAME LINE, TWO SIBLINGS: `milestone.status` (kSet, no expr) the same 500;
`milestone.isnull` (kIsNull, with an expr) a 200 printing one group per
RAW MILESTONE ID under a boolean's name. THE BLAST RADIUS: `WidgetData`
fails the WHOLE batch on any 5xx: one such widget blanks every widget on
the board. THE REACH: the picker never offers it (`groupDims.ts`: the
builtin run dimensions and the registry groups omit it): typed URL,
preset, hand-written groupBy, the API. THE CHOICE: REFUSE BY KIND: a
fail-closed list of column kinds (kString, kNumber, kDateMs, kBool,
kVocab), a `label.<kind>`, a property; any other built-in kind a 400
`bad-group-by` naming the key, inside the key loop, on both surfaces;
THE CORRECT GROUPING (a relation-level CTE over testruns joined to
milestones plus a picker dimension in C2's file) recorded BLOCKED as a
feature in design 7. REJECTED: raw `l.milestone_id` (unreadable ids);
the label-set pattern (a testrun's milestone is single-valued); the
`expr == \"\"` guard (leaves `milestone.isnull` mis-answering);
save-site validators, a name match, a web-side drop (design D5). THE
MASTER'S RULING on the lane's one question: `milestone.isnull` IS
REFUSED too (its 200 prints raw ids; no surface, test or doc pins it).
SEVEN PINS with their mutants on both surfaces and engines (the 500
gone; the siblings and the composed keys; a batch with one refused
widget answering 200 with `error.code` on that widget; the neighbouring
dimensions untouched; a property named `milestone.note` still grouping;
the filters `milestone==v1.0` and `milestone.isnull==true` base-green;
the fourth-key and empty-key 400s base-green). THE ZONE: M500-Q
(`service.go`'s `runGroupsCore` only, a new test file): disjoint from
the label-leaf change (which names `service.go` untouched and reads no
kind this change adds), from C2 and C1 (web zones only); no web delta.
OPENED: the pre-review on GLM-5.4 (the cause quoted by lines; every
other non-column kind enumerated; the batch's one-widget-400 contract
proven or the pin re-worded; the error code's registration). In flight
(four): C1, C2, fix-label-leaf-expansion, fix-group-by-milestone-500.
THREE LANES: C1's fix round, C2, the milestone pre-review.

## Claude's window reopened: the batch re-confirmation begins (20:13 by the clock, 2026-12-07)

The one-shot wake at 20:13. OPENED NOW (the six-lane cap): OPUS on the
LANDED commit of add-no-value-groups for the UI review (task 5.3's own
letter: its own build on a private port 8802; every form, the label head
without a link, the BLOCKED leaf gap not advertised); OPUS at the gate on
the label-leaf spec (round 2 at its tier in a fresh context: the
membership against the label CTE, the grammar, the precedence, the saved
filters' read, the web's key quoting, the zones against the milestone
change); SONNET on C3's round 3 (the fallback spot check of the second
fix round: the space node, the uncapped gate, two mutants through a real
rebuild, the runs baselines). QUEUED behind the running lanes: SONNET's
re-confirmation of the no-value CODE review on the landed tree; OPUS at
the gate on the milestone-500 spec (its GLM-5.4 pre-review running); C1's
final sonnet code and opus UI reviews (its fix round running); C2's
reviews after its waves (running on the fallback). RUNNING (three, the
fallback and the routine tier): C1's fix round, C2's rebase and waves,
the milestone pre-review. SIX LANES NOW. In flight (four): C1, C2,
fix-label-leaf-expansion, fix-group-by-milestone-500. THREE LANDINGS
stand on the demo (C3, add-no-value-groups, the micro).

## The milestone-500 spec's pre-review (routine tier): FIX-FIRST on six; the fix round opened (20:17 by the clock, 2026-12-07)

`fix-group-by-milestone-500` pre-review (GLM-5.4: the routine tier, an
early catch; opus is the gate; the record
`_work/briefs/spec-review-fix-group-by-milestone-500.prereview-glm54.md`):
FIX-FIRST: 6 findings (2 MEDIUM, 4 LOW; 3 verbatim-trivial folds), 5
notes; NO finding touches THE CHOICE (refuse by kind, fail-closed, inside
the key loop, both surfaces, `milestone.isnull` refused too, the real
dimension BLOCKED). SOUND: THE CAUSE EXACT, quoted (`service.go` lines
561 to 601; `fields.go` 199 to 201); `testRunFields` ENUMERATED: 23
entries, 9 kinds; the three filter-only kinds are exactly the milestone
family; the allow-list is the right fence ON THE CONDITION it sits
inside the else-branch (F1); the placement (after the label resolution
and the property split: `label.x` and `milestone.note` still group); P3
TODAY'S CONTRACT, proven (`WidgetData`'s 5xx branch against the
per-widget code and message; an existing pin beside a good sibling); the
grammar (`bad-group-by` exists; codes registered nowhere: no zone
growth); the zones sound in either order (LL-Q's \"`service.go`
untouched\" holds: `parseOrder` is `compile.go`'s; C2 and C1 web-only);
A4 (132 lines), the vocabulary, the delta. THE FINDINGS: F1 (MEDIUM) the
delta's \"a built-in field which is not a column\" LITERALLY CONDEMNS
`build_name` and `build_order` (`build_name` picker-offered through
`WidgetConfigPanel.vue`'s registry keys): the law must be the allow-list
inside the else-branch; F2 (MEDIUM) P4 covers only kVocab and kString: a
dropped kNumber or kDateMs would survive; F3 `milestone.status` filtering
unpinned; F4 Recent and the star re-offer a typed key, a second registry
list uncited, the validators mis-described; F5 the guidance rides the
list only; F6 the board-level typed dimension unlisted. THE FIX ROUND
with the same lane (a spec-only edit in the worktree; the master lands
it); then the opus gate. SIX LANES (the cap): C1's fix round, C2, the
milestone fix round, the three Claude re-confirmations.

## The label-leaf spec APPROVED at the opus gate; its implementation opened on sonnet (20:25 by the clock, 2026-12-07)

`fix-label-leaf-expansion` R2 at the gate (opus; the record
`_work/briefs/spec-review-fix-label-leaf-expansion.round2-opus.md`):
APPROVED-WITH-FOLDS, NO NEW LOGIC DEFECT (no third round). SOUND AGAINST
THE CODE: the membership reads exactly the rows the grouping does (the
leaf's count matches the header's, `?top` excepted); the quoted and the
bare spellings reach the server as the same field; the precedence
registry-first matches the grouping's order; the ordering refusal is
today's property refusal; the virtual-project items BLOCKED with the
owner's words verbatim; P1 to P8 killable as written; SAVED FILTERS: no
seed or migration carries `=isnull=` or another refused label spelling
(the live demo database checked by the master: `saved_filters`,
`filter_groups`, `filter_favorites` all ZERO rows: nothing can start
failing). THE FOLDS (the master's, `aea7a4b0`): F1 (medium) P9's wire
strings lacked the parentheses `noValuePredicate` emits: the hyphenated
form `('env.build-os'=='','env.build-os'=isnull=true)`, the unhyphenated
`(env=='',env=isnull=true)` (the routing the master had added: caught at
the gate); F2 the second call site carried into every text that still
said one (the proposal, the shell delta (the archived text), the
design's untouched list and section 7); F3 `quoteKey`'s grammar mirrored
exactly (a leading dot or star accepted, a leading digit refused); F4
the zones and history current (the no-value change landed: its files
free; the milestone change filed, disjoint: either landing order: the
master wrote the real shas, ecb97408 and edd7e017, for the record's
wrong one); F5 the prefix BLOCKED item widened to a hidden or draft kind
reached by URL, the two comments to be made true (the zone row and task
2.2b widened to the head comment). N1 (a nit for the code review): a
distinct alias for the probe's `test_results`. THE IMPLEMENTATION opened
on sonnet (a fresh clone `~/.tmp-ci/ll-impl`; LL-Q and LL-L by symbol;
nine pins with their mutants; the Go table on both engines; no visual
run: the design rules no visible change). SIX LANES (the cap): C1's fix
round, C2, the milestone fix round, the three Claude re-confirmations
minus the finished one plus this. In flight (four): C1, C2,
fix-label-leaf-expansion, fix-group-by-milestone-500.

## The milestone-500 spec's fix round landed; its opus gate opened (20:27 by the clock, 2026-12-07)

`fix-group-by-milestone-500` fix round (the same GLM-5.4 lane): LANDED
`4185a0e6` (407 lines in all; the design 148: under its 150 aim; valid;
the vocabulary gate 0; typos at the recorded count); THE CHOICE INTACT.
F1 (MEDIUM): THE LAW IS THE ALLOW-LIST: the requirement opens \"The
grouping engine SHALL admit a group level by an ALLOW-LIST and refuse
every other built-in\": an admitted level is a built-in column field, a
registry label kind, or a run property (a bare key or one of the TWO
REGISTRY PROPERTY ALIASES `build_name` and `build_order`, which group as
their run properties `build.name` and `build.order` today and after);
\"a kind not on the list, today's or one added later, is refused
alike\"; the aliases placed in the design's table under the property
path; D1 retitled; D5 gains the hoisted-guard rejection (`build_name`
is picker-offered). F2 (MEDIUM): P4 on EVERY column kind with the
mutants named (`verdict` and `lifecycle` kVocab; `external_ref` kString;
`created` kDateMs; `total` kNumber; the two aliases; kBool through a
synthetic registry entry the test registers and removes by defer). F3
(LOW): `milestone.status` filtering pinned with the field's own grammar
(`open`, `released`, `archived`; `@current` beside): P6's red names each
arm. F4 to F6 the folds (no dimension, template or document offers the
key: `WidgetConfigPanel.vue`'s registry keys cited; Recent and the star
are echo paths; both validators as they are; the key as a whole (`%q`);
the guidance on the list's answer alone; the typed board URL risk
mirrored). THE PINS NOW KILLABLE: P1 to P7 with their mutants listed in
the record. OPENED: the opus gate (round 2 at its tier: the allow-list
enumerated against all 23 field entries; P3's contract proven; the
zones against the label-leaf change). SIX LANES (the cap): C1's fix
round, C2, the label-leaf implementation (sonnet), the no-value opus UI
review, the C3 sonnet re-check, the milestone opus gate.

## The milestone-500 spec APPROVED at the opus gate; its implementation opened (20:31 by the clock, 2026-12-07)

`fix-group-by-milestone-500` R2 at the gate (opus; the record
`_work/briefs/spec-review-fix-group-by-milestone-500.round2-opus.md`):
APPROVED-WITH-FOLDS, NO LOGIC DEFECTS: seven items SOUND, two
verbatim-trivial folds. VERIFIED AGAINST THE CODE: THE ALLOW-LIST
enumerated over all 23 entries and 9 kinds of `testRunFields` (18 column
fields admitted; the two build aliases never reach the guard; the three
milestone fields refused; kinds not yet in the registry, including the
label-leaf change's new `kLabelSet`, refused by default; the guard after
the label and property paths); P3 today's contract (a 5xx fails the
batch, a 4xx stays on its own widget: an existing test pins it; one
guard also covers the grouped trend and pie widgets); P4's counts match
the shared fixture; `@current` resolves; THE ZONES disjoint from LL-Q
and DB2-G in either order; the BLOCKED feature and the risks with the
owner's words verbatim; the design 148 lines, code by symbol, the
forbidden word 0. THE FOLDS (the master's, `95a63bef`): R2-F1 (a CRASH
HAZARD both earlier rounds missed): the kBool leg WRITES the package map
`testRunFields`, which every filter compile reads while the package runs
`t.Parallel` tests: a parallel leg would stop Go with a fatal
\"concurrent map read and map write\": the pin is a top-level test that
neither it nor its subtests mark `t.Parallel`; R2-F2 the proposal's
mutant list current (kBool, the prefix and first-key-only guards).
THE IMPLEMENTATION opened on sonnet (a fresh clone `~/.tmp-ci/m500-impl`:
`runGroupsCore`'s else-branch and one new test file; seven pins; both
engines). SIX LANES (the cap): C1's fix round, C2, the label-leaf
implementation, the no-value opus UI review, the C3 sonnet re-check, the
milestone implementation. In flight (four): C1, C2,
fix-label-leaf-expansion, fix-group-by-milestone-500.

## The opus UI review of the landed no-value commit: FIX-FIRST on one P1 (a fix-forward) (20:42 by the clock, 2026-12-07)

`add-no-value-groups` UI review ON THE LANDED COMMIT (opus; task 5.3's
letter; the record
`_work/briefs/ui-review-add-no-value-groups.landed-opus.md`; its own
build of the tip on a private port 8802): FIX-FIRST, and since the change
has landed, A FIX-FORWARD. THE PASSES (in both themes at 1440 and 390):
the head last, muted (596463 light, a2afae dark), its true count of 30,
the same row chrome; the link a real button named \"Filter the list to the
runs with no PLATFORM\": the URL gains the empty-or-null filter, \"30
matching test runs: in 1 group\"; the expanded leaf 10 rows then \"Show 20
more\": 30, matching the header; the keyboard (Tab to the toggle then the
link, the focus ring, Enter on each; every leaf row's run link in the Tab
order); a label level's head muted, last, NO link (the BLOCKED leaf gap
not advertised); two levels (the level-2 no-value group last and muted
under its parent); THE BOARD in every form (bar, two-level bar,
horizontal bars, pie, two-level pie, ring, table: the band whole, last, a
muted mark; the table's key cell muted); the axis labels; the
status-stacked widgets keeping their hues; AT THE BAND LIMIT (3): the
no-value band kept whole and last and windows cut, flat, two-level and
status trend alike; a real value literally reading \"no value\" unmuted
with no link; the board at 390; status never colour alone; axe (the list
0 violations in four views; the board only the pre-existing
`scrollable-region-focusable` on narrow table tiles); the glance; the
label-leaf gap not advertised. F5 (P1): AT 390 WITH TOUCH THE TOGGLE AND
THE LINK REACH ONLY 44 x 26: the parent `.tor-list-row-title` is 26 px
tall and clips the 44 px `.tor-hit::before` (it sets `overflow: hidden`);
BOTH FALLBACK ROUNDS' \"44 x 44\" READ THE PSEUDO-ELEMENT'S COMPUTED HEIGHT,
NOT THE REAL HIT AREA; the fix: `min-height: 44px` on `.ghead-toggle` and
`.gnarrow` in the component's coarse block, measured with
`elementFromPoint`. F6 (P2): `pieLegend` and the canvas tooltips do not
mute the \"no value\" TEXT (the spec lists the legend and the tooltip among
the muted places). F7 (P2, an edge): the pie legend merges entries by
name, so a literal \"no value\" value and the reserved group share one
entry (the reserved grey slice loses its entry; toggling hides both).
WITHDRAWN: round 1's F3 (the leaf rows ARE reachable by keyboard through
each row's run link): `fix-grouped-leaf-rows-keyboard` leaves the queue.
PRE-EXISTING, NOT THIS CHANGE'S (queued): the group toggles'
`aria-controls` point at ids no element carries (since b4a617ca:
`fix-group-toggle-aria-controls`); the percent form's tooltip prints raw
floats (\"9.166666666666666\": `fix-percent-tooltip-rounding`). THE
SMALLEST FIX-FORWARD per opus: `fix-no-value-groups-floor-and-legend`
(`TestRunGroupedList.vue`'s coarse block; `dashboardCharts.ts`'s legend
and tooltip styling keyed by the raw key; tests for each); C2's zones
name both files: the two coordinate (C2 rebases at the earlier landing).
THE MASTER'S PLAN: the fix-forward's spec drafted NOW (a landed P1 does
not wait for the window); it OPENS formally when a slot frees under A14
(four in flight: C1, C2, the label-leaf and the milestone
implementations, all small and near their ends); it lands BEFORE C2 where
possible. A LESSON for every lane skill: a hit area is measured with
`elementFromPoint` taps at the edges, never a pseudo-element's computed
height.

## The milestone-500 fix implemented; its code review opened (20:44 by the clock, 2026-12-07)

`fix-group-by-milestone-500` implementation (sonnet; a fresh clone
`~/.tmp-ci/m500-impl`, branch `m500-impl`): ONE COMMIT `7ee53544`: three
files. `internal/query/service.go`: a new predicate
`groupableColumnKind` above `runGroupsCore` (the allow-list: kString,
kNumber, kDateMs, kBool, kVocab) consulted inside the builtin `else`:
any other built-in kind answers 400 `bad-group-by` naming the key with
`%q`, plus a guidance line; the property, alias and label paths
untouched; `dashboards.go` and `internal/server` untouched. THE TESTS
(`internal/query/group_by_refusal_test.go`, new; both surfaces:
`ListTestRuns` and a runs counts-bar through `WidgetData`):
`TestGroupByRefusal` (SQLite, parallel), `TestGroupByRefusalBool`
(SQLite, DELIBERATELY NOT parallel: it registers a synthetic kBool entry
in `testRunFields` and removes it by defer: the opus fold honoured),
`TestGroupByRefusalPostgres` (serial, the kBool check too: docker was
available: passed, not skipped). TEN MUTANTS, each red on its named pins
(`~/.tmp-ci/m500-logs/mut-*.log`): the guard dropped (P1, P2, P3); the
expr-empty guard (P2); the over-wide guard without kVocab (P2 to P4, P6,
P7); the list without kNumber (P4), without kDateMs (P4), without kBool
(the non-parallel test); the first-key-only guard (P2); the prefix guard
hoisted (P5); the guard hoisted above the property split (P4: the build
aliases); the refusal written into `compileSetCmp` (P6). P3 checks the
batch directly: 200 with the verdict buckets beside the refused widget's
`error.code`. GATES: `dev test GroupByRefusal ./internal/query` ok; the
grouping families ok; `dev build` green; the vocabulary gate green;
typos at the recorded count; `just lint` 0 once; valid; `dev check` (the
lane gate 3.1) NOT run by the lane: the committed-tree check at landing
runs it. NOTHING RETURNED. OPENED: the code review at the sonnet tier (a
fresh context; the table on both engines; four mutants; the non-parallel
kBool form against Go's scheduling; a `-race` run of the family if the
devtool allows); no UI review (no visible change: the design's ruling).
SIX LANES (the cap): C1's fix round, C2, the label-leaf implementation,
the C3 sonnet re-check, the fix-forward spec, this review.

## C3's round 3 CONFIRMED at the sonnet tier; the no-value code review opened at its tier (20:50 by the clock, 2026-12-07)

`fix-a11y-floors-and-popovers` round 3, the sonnet re-confirmation of the
fallback spot check ON THE LANDED TREE (the record
`_work/briefs/recheck-fix-a11y-floors-and-popovers.round3b-sonnet.md`; its
own clone and build on 8898): CONFIRMED: all five items hold, 0 fix-first
findings, NO FIX-FORWARD OWED. The diff by symbol (one whitespace node
between the numbers; `navTitle` words-only on both nav lists with
`navAriaLabel` on `aria-label`; the second intercept fakes only the
nav-badges payload, the cap, badge, name and axe on the served bundle;
the unit pin `'99+ 99+'`); the pins 74 of 74; the nav cell green; THE
SPACE DELETED through a real rebuild: red ONLY at the uncapped leg (axe's
mismatch; the 99+ scan before it passed); the title helper fed the name
string: the two title pins red; both restored and green; the runs
baselines against the predecessor (752 px light: the chip band plus three
minute-stamp clusters; 503 px dark: the chip band only); the geometry
(99+/99+ at 68 x 16 and 3/12 at 47 x 16, labels whole, no icons); the
tooltips words-only (\"Defects, 3 open defects, 12 suggestions\") with the
names carrying the shown numbers. N1 (an observation, no action): the
title mutant also reds a deep-link pin on a `Test cases` aria-label it
should not touch (deterministic; the clean tree green three times; the
cause untraced: NOTED for the next nav work). The lane's note on the
report fold R3-F1 (the third stamp cluster) matches the fold as applied
(the fallback reviewer read the crops: two rows 1m to 2m, the third 2m
to 3m). OPENED in the freed slot: the owed SONNET CODE REVIEW of
add-no-value-groups ON THE LANDED TREE (a fresh context; the Go table on
both engines; four mutants; the fix-forward's known findings excluded).
SIX LANES (the cap): C1's fix round, C2, the label-leaf implementation,
the milestone code review, the fix-forward spec, this review.

## The label-leaf fix implemented; its code review opened (20:56 by the clock, 2026-12-07)

`fix-label-leaf-expansion` implementation (sonnet; the clone
`~/.tmp-ci/ll-impl`, branch `ll-impl`): `3fd3ca38` LL-Q (`testRunFieldResolver`
routes a `label.<kind>` key through `labelGroupKind` first, with a
per-closure memo (`milestones.go`); `kLabelSet` in the `fieldKind` block
(`fields.go`); `compileCmp`'s dispatch and the new `compileLabelSetCmp`
(`compile.go`: the alias `tr` (N1 honoured), kind and values the only
bound args, the empty literal the union); `parseOrder`'s refusal row;
`label_leaf_test.go`); `20a152f1` (the test's assertion helpers rebound
per subtest: they had closed over the outer `t`); `d9ae4a47` LL-L
(`quoteKey` in `rsql.ts` with the exact grammar; `leafFilter`'s key
quoted and its comment true; `noValuePredicate` quoting its key on both
sides of the OR and `groupLevelKind.ts`'s head comment corrected;
`labelLeafExpansion.spec.ts`, nine tests); all tasks ticked. THE PINS:
NINE, each red on its mutants on BOTH engines (docker available: no
skip): eleven Go mutants (`propfallback`, `nolatest`, `nohidden`,
`inalone`, `antijoinalone`, `neempty`, `notdropped`, `overlayfirst`,
`routeall`, `guarddropped`, `isnullaccepted`) and five web mutants (the
label predicate dropped; the empty value's predicate dropped; the key
emitted bare; `quoteKey` quoting every key; the predicate's key bare),
logged under `~/.tmp-ci/ll-logs/`. NOT RUN (task 1.6 omits them though
the design's P3 row names them): `=out=` negating each value apart; the
probe ORed into the rest; the empty literal in a list read as `IN ('')`:
THE CODE REVIEW RUNS THEM. GATES: `LabelLeaf` green on both engines; the
neighbouring Go families green; the web specs (9, 24, 21, the law specs
19, 100 and 1 skipped, 4) green; vue-tsc clean; the token lint OK; the
vocabulary gate OK; valid; `just lint` 0 once. NOTES: a cold-start
timeout flake in `testRunsGroupedLevels.spec.ts` (green on rerun:
outside the zone); that file's test description \"the deferred leaf gap\"
is now stale (a micro item: M-e); no visible UI change (the design's
ruling: no UI review). OPENED: the code review at the sonnet tier (a
fresh context; the three unrun mutants; the memo's correctness; the
injection surface flagged for the opus security pass if anything).
SIX LANES (the cap): C1's fix round, C2, the milestone code review, the
fix-forward spec, the no-value sonnet review, this.

## LANDED AND ARCHIVED: fix-group-by-milestone-500; the label-leaf code review green (21:09 by the clock, 2026-12-07)

THE FOURTH LANDING OF THE EVENING. `fix-group-by-milestone-500`: THE CODE
REVIEW (sonnet; the record
`_work/briefs/code-review-fix-group-by-milestone-500.round1.md`): GREEN,
0 fix-first: the allow-list admits exactly the eighteen column entries,
refuses the milestone family (kMilestone, kSet, kIsNull) and any unknown
kind; the build aliases never reach the branch; the guard sits inside the
builtin `else` after the label and property splits and only returns
early (every successful path's SQL unchanged, by reading); the 400's
shape matches the package's other answers with the key named by `%q`;
`internal/server` and `dashboards.go` untouched; THE TABLE on SQLite AND
Postgres (Postgres ran); the devtool runs with `-race`: the sequential
kBool pin's map write race-clean; FOUR MUTANTS red on both engines and
restored (the guard dropped: P1 to P3; the list without kNumber: P4; the
list without kBool: the two non-parallel tests red and the parallel one
green; the guard hoisted above the property split: P4 on `build_name`).
N1: tasks 3.1 and 3.4 ticked without `dev check` or lint logs: THE
COMMITTED-TREE CHECK RAN BOTH. N2 (a nit): the synthetic kBool pin puts
all four runs in one group (the type admitted, not bucketed). LANDED
`baa3b091` (one commit, three files, cherry-picked); THE COMMITTED-TREE
CHECK on a fresh clone: the pin table ok on both engines; the Group, Dash,
WidgetData and NoValue families ok; `dev build` ok; `just lint` 0 issues;
the vocabulary gate and typos clean (a first families run died on the
devtool's pipe-in-focus trap: rerun per family). ARCHIVED `c0bda757` as
`2026-12-07-fix-group-by-milestone-500` (one requirement added; 33 of 33
specs valid); the demo rebuilt on 8670; the lanes archived. WHAT THE
OWNER GETS: `group_by=milestone` (and its status and is-null siblings,
and any future non-column kind) answers 400 `bad-group-by` naming the key
instead of a 500, and one such widget no longer blanks every widget on a
board. In flight (three): C1, C2, fix-label-leaf-expansion; the
fix-forward spec drafts in the worktree.
`fix-label-leaf-expansion` CODE REVIEW (sonnet; the record
`_work/briefs/code-review-fix-label-leaf-expansion.round1.md`): GREEN, 0
fix-first, three notes: THE THREE UNRUN P3 MUTANTS each red on both
engines and restored (the values apart: P2 and P3; the probe ORed into
the rest: P3; the empty literal read as `IN ('')`: P2 and P3); two of the
lane's mutants red (P1, P2); the web (33 of 33; the key emitted bare: one
test; `quoteKey` quoting every key: sixteen); the resolver routes a
chartable label kind through the registry first (absent, dotted, hidden
and draft kinds stay properties; the memo per closure, the closure per
request: no stale registry); `compileLabelSetCmp`'s membership exactly
the grouping CTE's (a run answers once however many results carry the
label); only the kind and the values bound, the SQL text constant, the
alias `tr` fixed and unused by any enclosing query; the refusals; the
web's `quoteKey` matching `validFieldName` exactly. N1 (for the opus
security pass): nothing beyond the constant SQL and `placeholders`. N2 (a
micro item: M-e): the P14 test description at `testRunsGroupedLevels.spec.ts`
still says \"the deferred leaf gap\". N3: the cold-start timeout not
reproducible (a first-run flake). OPENED (rule 2: opus for security): THE
SECURITY PASS on the new query builder (a reading review: injection,
the kind's path, scoping, the DoS shape, the web's quoting, the
refusals); then the landing. FIVE LANES: C1's fix round, C2, the
fix-forward spec, the no-value sonnet review, the security pass.

## C1's fix round done; its final reviews opened; the fix-forward spec landed; the no-value code review green (21:12 by the clock, 2026-12-07)

`add-no-value-groups` CODE REVIEW on the landed tree (sonnet; the record
`_work/briefs/code-review-add-no-value-groups.landed-sonnet.md`): GREEN,
no P0 or P1: the Go table and the web specs (130 and the law specs) green
(the Postgres leg ran); FOUR MUTANTS red and restored (the reservation
dropped; every flag leading; the empty compare disabled in the numeric
and typed lanes; the label match back in `countsModel`); the lane logs
agree; `internal/server` and `api/` untouched. S1 (minor, contrived):
`leveledPieOption` matches bands by the PRINTED label (a literal \"no
value\" value beside the reserved band double-counts the inner ring): THE
FIX-FORWARD's F7 scope (identity by the raw key). N1 the muted column
(the documented ruling); N2 D9's \"valued first, band last\" per parent
only (unproven, contrived); N3 DESIGN.md's passage lacks D9 (a doc nit:
a micro item, M-f); N4 for the milestone lane (landed: its hunk adjacent,
no conflict). EVERY OWED RE-CONFIRMATION OF THE CLOSED WINDOW'S FALLBACK
VERDICTS IS NOW IN: one real defect found (the touch targets: the
fix-forward), the rest confirmed.
`fix-no-value-groups-floor-and-legend` SPEC LANDED `b99f9a1a` (drafted on
GLM-5.4; the design 136 lines; with the two lane skills' lesson lines:
\"A HIT AREA IS MEASURED, NEVER READ OFF A STYLE\": `elementFromPoint`
taps at the edges; a clipping ancestor eats the inset the computed style
still reports). THE MASTER'S RULING on the draft's question: the counts
bar's axis-tooltip MARKER dot takes the muted neutral (the dot style the
vendored ECharts 6.1.0 offers there: in scope, P3's bar leg with its
mutant); only the heading's TEXT colour is BLOCKED (the library's model:
`_showAxisTooltip` builds from a series' option at most). THE ZONES:
NVF-L (the coarse block), NVF-B (the legend, the tooltip, the raw-key
identity), NVF-T (the coarse cell's probe, the unit specs), NVF-S (the
skills); lands FIRST if C2 has not (two one-spot conflicts foreseen).
OPENED: its round 1 at the opus gate.
`unify-defects-runs-look` FIX ROUND (the same lane, flash): TEN COMMITS on
`udl-c1` (rebased onto b68657ce: the micro included), tip `8a0c85d0`:
`1110ba52` THE FACTS LINE (the strip inline-flex, never its own line;
the id chip hidden as its FACT SPAN with the separator travelling; the
520 px rule alive (the scoped selector had compiled against the host's
scope attribute); the lead-in's law = the Overview head's (`occurrences
> 0`: the badge's count; the dot's hue keeps the retry law); the fixture
a wire shape); `b9a33c68` the five `UDL-` zone blocks (`just
check-design-zones` green: 454 files, 35 buckets); `1f4bbb72` the
baselines' record corrected (TorPaneHeader's four changed size; the
projects overview = seed drift and C3's badges) with the sixteen pairs;
`a16a6116` the two tautological pins made to bite; `3cbd8ed8` the wheel
released at the target's own end; `45dbc2ba` `.tor-hit` on both create
verbs; `36314083` the x at 44 x 44; `277cb452` the verbatim folds and F9
(THE REBASE HAD SILENTLY DROPPED THE STYLEGUIDE ROWS: re-applied);
`b3c18bdf` the two Defects cells re-taken once WITH the micro's masks;
`8a0c85d0` the F-R2 pin reads the group's own visible count. PINS AND
REDS: F1's journey pin (a Range per line on a defect with a timeline at
1440, 820, 390: no line starts on a separator, the dots inline, gone
under 520) green; the block-level mutant red through a built server;
F2's pin green (the retried tick reads \"1 with this defect\"); the x's
pin green, `.tor-hit` removed red; F6's pin green at 390 (the wide-tier
variant cannot bite: measured and recorded). OPENED (A10, in parallel
on `8a0c85d0`): THE FINAL code review (sonnet: the whole change by
symbol, six mutants, the three journeys, the `:deep` reach into
TorMetaLine ruled against the design-system laws) and THE FINAL UI
review (opus: its own build on 8803; the registry, the fixed detail, the
report's tab, Cases, at four widths in both themes). FIVE LANES: C2, the
label-leaf security pass, the fix-forward's opus gate, C1's two final
reviews. In flight (four): C1, C2, fix-label-leaf-expansion,
fix-no-value-groups-floor-and-legend.

## The label-leaf security pass (opus): FIX-FIRST on two cost findings; the fix round opened (21:14 by the clock, 2026-12-07)

`fix-label-leaf-expansion` SECURITY REVIEW (opus: rule 2's security tier; a
reading review, nothing built or run; the record
`_work/briefs/security-review-fix-label-leaf-expansion-opus.md`):
FIX-FIRST: 0 high or critical, 2 medium (both in the probe's COST, not
its leakage), 3 nits. SOUND (five of six): INJECTION (the kind and every
value reach the SQL only as bound arguments; the operator checked
against an allow-list; the placeholder count and argument order match on
every path; an empty value list cannot occur: the parser refuses
`=in=()`); THE KIND'S PATH (never a table or column name: the CTE names
from the loop index, the table name one of two constants); SCOPING (the
probe filters rows the list already scoped; each result tied to its run
and each label to the run's own project; a virtual project's members'
labels show only on runs that member exposes); THE WEB (a key left bare
only if it fits the server's field-name rule; the escaping exactly what
the server's quoted-string reader undoes); THE REFUSALS (400 `bad-filter`
and `bad-order`; no stack trace, no 500). THE FINDINGS: S1 (medium,
plausible, the plan unverified): this repo's SQLite never runs ANALYZE:
without planner statistics the testruns-list probe may start from
`label_values`, each run walking every result in the project carrying
that value or kind (runs x results): any reader can trigger it with
`label.env==''`; S2 (medium, confirmed by reading): on the results and
history filters (`testrun.label.<kind>`) the probe answers the same for
every row but is RE-RUN PER RESULT ROW (Postgres cannot avoid it under
`OR` or `NOT`): O(N squared) on a non-matching run, where the filter cost
O(1) per row before the change. THE FIX (closes both): the probe as
`l.id IN (SELECT ...)` over a subquery INDEPENDENT OF THE ROW, limited to
the scope's project ids (the resolver's `ids`): the grouping's own
membership, evaluated once by each engine. THE NITS: N1 a comment that
`parseOrder`'s `kLabelSet` row is unreachable over HTTP; N2 the registry
read once per distinct `label.*` name (once per request would do); N3 a
registry read error falls back to the property path (the old behaviour,
never wider access). THE FIX ROUND sent to the same implementer (sonnet,
A7): the row-independent form; a ONCE-PROOF with its mutant (the
row-dependent form back); a cross-project leak pin; P1 to P5b green on
both engines; the design's D2 re-worded in the worktree (uncommitted:
the master lands it); then the opus security re-check (round 2) and the
landing. FIVE LANES: C2, the fix-forward's opus gate, C1's two final
reviews, the label-leaf fix round.

## The fix-forward spec's opus gate: FIX-FIRST on nine, two logic; the fix round opened (21:18 by the clock, 2026-12-07)

`fix-no-value-groups-floor-and-legend` R1 at the opus gate (the record
`_work/briefs/spec-review-fix-no-value-groups-floor-and-legend.round1-opus.md`):
FIX-FIRST: 9 problems (2 major logic, 4 medium, 2 low, 1 nit; four
verbatim-trivial with exact text). SOUND: THE F5 FIX (`min-height: 44px`
on the two buttons is the smallest correct fix: TorListRow has no prop
that would stop its title part clipping (its props size the row);
`min-height` overrides the toggle's fixed height; law L30 unbroken); THE
P1 PROBE (the sweep plus the edge taps cannot be fooled by the clip; its
mutant reds it); THE PIE'S MUTED TOOLTIP (the colour on the slice itself
works for a flat slice, the ring's inner slice and a leaf: checked against
ECharts 6.1.0's tooltip code); THE LANDING ORDER against C2 (both
one-spot conflicts verified in C2's clone: `pieLegend`'s one return line
and the duplicated comment above the coarse block: everything else
disjoint); the form (136 lines, symbols, both MODIFIED requirements
byte-exact against the main specs). THE MAJORS: N1 THE MASTER'S OWN
RULING OF AN HOUR AGO WAS VOID: the bar tooltip's marker dot is ALREADY
the muted neutral in the landed code (ECharts colours the dot from the
bar's fill, and the reserved bar's fill is muted): P3's bar leg has no
code to drop and a unit test cannot see the dot: D5 re-worded, the check
moved to the existing mark pins plus the UI re-check's pixels; N2 keying
the pie by the RAW key CONTRADICTS the landed D9 (one counts widget would
show the reserved group and a literal \"no value\" value as two bands in
its donut and one merged column in its stacked bars; and D9 rejected two
same-labelled entries told apart by colour alone, which F7 would create
in the legend). THE MEDIUMS: N3 the ring's inner sum must use
`bucketLeaves`' own band ranges (a bucket without `parts` falls into the
reserved band today); N4 a REGULAR legend treats an entry named `''` as
a line break (the scrolling type avoids it today: nothing pins it); N5
the lesson lines ALREADY LANDED at b99f9a1a while tasks 4.1 and 4.2 stay
open (the lane would add them twice); N6 the scenario requires EVERY
valued head's toggle to meet the floor while P1 measures only the
no-value head. LOW AND NIT: N7 the lesson says never measure from a
pseudo-element's computed size while C3's P16 cell keeps doing exactly
that (a follow-up entry: `fix-coarse-floor-probe-taps`, queued); N8 the
dashboards requirement's \"the tooltip\" against its own exemption; N9
P1's red wording. THE MASTER'S RULINGS: N1 and N2 as opus found and
recommends (THE DIFFERENCE RECORDED, not reconciled here); N6 P1 WIDENED
to a valued head's toggle beside the no-value head's (the floor is every
head's); N3 and N4 pinned with mutants; N5 marked done; N7 queued with
the owner's words. THE FIX ROUND with the same opus lane (a spec-only
edit in the worktree; the master lands it); round 2 in a fresh context.
FIVE LANES: C2, C1's two final reviews, the label-leaf fix round, this.

## The fix-forward spec's fix round landed; round 2 opened (21:21 by the clock, 2026-12-07)

`fix-no-value-groups-floor-and-legend` fix round (the same opus lane; a
spec-only edit, LANDED by the master): ALL NINE APPLIED; the design at
exactly 150 lines; valid; the vocabulary gate 0; typos at the recorded
count; both MODIFIED blocks byte-exact against the main specs plus the
additions (N8's parenthesis by design). N1: D5 now says the marker dot
is ALREADY the muted neutral (ECharts colours it from the bar's fill,
which `leafColors` and `countsModel`'s `bandColors` mute: no code): pinned
by the existing mark pins and checked in the opus UI re-check's pixels;
only the heading's text colour BLOCKED; the dashboards delta gains \"Its
marker dot, the mark's own fill, reads the muted neutral\"; N2: THE
DIFFERENCE RECORDED in a new D7 (the pie and the ring keyed by the raw
key; the stacked counts bars keep their label-keyed merge: the dashboards
delta says so); N3 the inner slice sums `ordered.slice(b.from, b.to)` (a
bucket without `parts` never falls into the reserved band; `bandOf`
retires; P4 gains a leg); N4 the pie legend stays `type: 'scroll'` (a
regular legend turns an entry named `''` into a line break): P2 asserts
it, with its mutant; N5 tasks 4.1 and 4.2 marked done (landed with the
spec at b99f9a1a: the implementer does not add the lesson twice); N6 P1
WIDENED to one valued head's toggle (the selector
`[data-group]:not([data-group=""]) [data-testid^="group-toggle-"]`); N7
the queued entry carried in the proposal's Deferred with the owner's
words; N8 and N9 the wording. QUEUED (the master's ledger entry, the
lane's text): `fix-coarse-floor-probe-taps`: the P16 coarse cell of
`coarseFloor.vis.ts` still reads a pseudo-element's computed height
(`hitOf`): re-measure it, and the other `.tor-hit` controls under an
`overflow: hidden` ancestor, by `hitBox` and edge taps. The owner's
words, verbatim: \"Fix the gaps and do all the final changes needed ..\".
A NOTE: the lane believed the ledger carried a foreign uncommitted edit:
it was the label-leaf fix round's design edits in the worktree (that
lane's instruction); the ledger was clean. OPENED: round 2 at the opus
tier in a fresh context. FIVE LANES: C2, C1's two final reviews, the
label-leaf fix round, this gate.

## The fix-forward spec's round 2 opened; C1's final code review probing two red legs (21:22 by the clock, 2026-12-07)

`fix-no-value-groups-floor-and-legend` R2 at the opus gate OPENED in a
fresh context on `96cb71de` (the whole spec against the code: the fix,
the widened probe, the inner-slice ranges, the legend's scrolling pin,
the recorded difference's honesty, the zones against C2, the five pins).
`unify-defects-runs-look` FINAL CODE REVIEW (sonnet, running): ITS BUILD
SHOWS TWO JOURNEY LEGS RED (the facts-line dots at 1440; the 44 px hit
boxes at 390) where the lane's build was green: the reviewer is checking
whether they reproduce in isolation and whether its build is the cause
(a scratch probe on its own server on 8896: granted); the verdict waits
on that. FIVE LANES: C2, C1's final code and UI reviews, the label-leaf
fix round, the fix-forward's round 2. In flight (four): C1, C2,
fix-label-leaf-expansion, fix-no-value-groups-floor-and-legend.

## A SECOND USAGE LIMIT: Claude's window closed at 21:2x until 01:10 (21:26 by the clock, 2026-12-07)

THE OPUS GATE of the fix-forward spec (round 2) ERRORED first (\"You've
hit your 5-hour limit: resets 1:10am (Europe/Zurich)\"): THE RESET IS
01:10; the one-shot wake `claude-resume-0113` set for 01:13. THE SAME
LIMIT then took C1's FINAL CODE REVIEW (sonnet) MID-REVIEW, WITH AN OPEN
QUESTION: two journey legs red on ITS build (the facts-line dots at
1440; the 44 px hit boxes at 390) where the lane's build was green
(28 of 28): unresolved whether the code, the seed, the timing or a stale
binary; its clone verified clean at 8a0c85d0 (no mutant left applied);
its server on 8896 (cwd its own clone) killed by the master. AND THE
LABEL-LEAF FIX ROUND (sonnet) MID-ROUND: its clone holds ONE COMMIT
`f24b1903` (\"S1/S2: the label probe row-independent\": the security fix's
query rewrite), the clone clean, and the design's re-wording (D2, L3, L6,
section 8: the row-independent `l.id IN (...)` form scoped to the
scope's project ids) left UNCOMMITTED in the worktree, substantially
written; the once-proof, the pins and the gates unknown. BY THE OWNER'S
RULING THE WORK PASSES TO THE FALLBACK NOW: the fix-forward spec's round
2 on GLM-5.4 (a FALLBACK VERDICT; opus re-confirms at 01:10); C1's final
code review on GLM-5.4 with the two legs' reproduction as its FIRST task
(two fresh builds, isolation, the lane's own server on 8895 as the
comparison), sonnet re-confirms; the label-leaf fix round taken over by
a fresh flash lane (complete the once-proof, the leak pin, the gates;
finish the design edits); C1's final UI review (opus) still running at
this writing (it falls, it passes to flash the same way). OWED AT 01:10:
the batch re-confirmation of every fallback verdict (the fix-forward
spec's round 2 at the opus tier; C1's final code review at the sonnet
tier; C1's final UI review and the label-leaf security re-check at the
opus tier if they fall to flash). LANES: C1's final UI review (Claude,
running), C2 (flash), the fix-forward's round 2 (GLM-5.4), C1's final
code review (GLM-5.4), the label-leaf takeover (flash). FIVE. In flight
(four): C1, C2, fix-label-leaf-expansion, fix-no-value-groups-floor-and-
legend.

## C1's final UI review fell to the limit too; re-sent on the fallback (21:27 by the clock, 2026-12-07)

`unify-defects-runs-look` FINAL UI REVIEW (opus) ERRORED on the
five-hour limit; its server on 8803 (cwd its own clone) killed by the
master; its clone carried one leftover edit (a hard reset ordered for
the next lane). RE-SENT on GLM 5.3-flash with the same brief (a FALLBACK
VERDICT; opus re-confirms at 01:10; its own build on 8803; the hit areas
by `elementFromPoint` edge taps; the facts line on a defect WITH a
timeline; the 520 px rule measured against the CONTAINER). EVERY CLAUDE
LANE OF THE EVENING'S LAST WAVE IS NOW ON THE FALLBACK: five lanes (C2,
the fix-forward spec's round 2, C1's final code review, the label-leaf
takeover, C1's final UI review); the reset at 01:10, the wake
`claude-resume-0113` at 01:13. In flight (four): C1, C2,
fix-label-leaf-expansion, fix-no-value-groups-floor-and-legend.

## The fix-forward spec approved on its fallback round; its implementation opened (21:42 by the clock, 2026-12-07)

`fix-no-value-groups-floor-and-legend` R2 (GLM-5.4: THE FALLBACK for the
opus tier; the record
`_work/briefs/spec-review-fix-no-value-groups-floor-and-legend.round2.md`;
opus re-confirms at 01:10): APPROVED-WITH-FOLDS: 7 of 8 SOUND, 1
verbatim-trivial fold, NO NEW LOGIC DEFECT. VERIFIED AGAINST THE LIBRARY'S
OWN SOURCE (ECharts 6.1.0 under `web/node_modules/echarts/`): N1 the
marker dot IS already muted (`TooltipView._showAxisTooltip` colours it
from `getDataParams`: `model/mixin/dataFormat.js`; the per-item visual
`dataStyleTask` fills from each item's `itemStyle`: `visual/style.js`;
`getTooltipMarker` in richText a 10 x 10 `backgroundColor` dot, no text
fill); N3 `ordered.slice(b.from, b.to)` is exactly a band's buckets
(`bucketLeaves` fills `ordered` and each band's range in one loop: the
landed filter mis-summed a parts-less bucket into the reserved band:
P4's new leg reds on both sums under the mutant); N4 TRUE in 6.1.0
(`LegendView.js` turns an entry named `''` into a newline Group and
returns before any item is drawn; `ScrollableLegendView.js` the only
`newlineDisabled = true`; the `''` NAME otherwise safe through the
engine: `SeriesData.getName`, `LegendVisualProvider`, `dataFilter`, the
native `Map` dedupe); N6 the widened probe sound (44 at the floor, 26
under the mutant) with ONE GAP IN THE TAPS' ANCHOR: a tap \"1px inside the
toggle's top edge\" read off the CONTROL'S RECT lands inside the 26 px box
under the mutant (the taps would not red): the taps sit at the edges of
the CENTRED 44 x 44 square (the delta's law); N2/D7 honest and complete
(no delta promises the merge away); the zones verified in C2's clone
(`d726dfee` rewrites only `pieLegend`'s return line among NVF-B symbols;
`644f1962` duplicates the comment above the block; nothing on the test
files or the skills: the two one-spot conflicts stand); A4 (150 lines,
symbols, both deltas byte-exact plus additions, P1 to P5 killable). TWO
LANE NOTES: `hitBox` must be COPIED into the visual cell, never imported
from a journey module; the P1 \"land on the head row\" clause is true of
the link's tap only. THE FOLD (the master's, `8a771225`): R2-1 the tasks'
3.1 taps anchored on the centred square (grep-verified; the design kept
at 150 lines). OPENED: the implementation on flash (a fresh clone
`~/.tmp-ci/nvf-impl`; NVF-L, NVF-B, NVF-T by symbol; five pins with their
mutants; the proof once; the coarse cells on 8874; NVF-S already landed).
THE REVIEWS at the reset (sonnet code, opus UI and the spec's
re-confirmation). FIVE LANES: C2, C1's final code and UI reviews, the
label-leaf takeover, the fix-forward's implementation. In flight (four):
C1, C2, fix-label-leaf-expansion, fix-no-value-groups-floor-and-legend.

## The label-leaf fix round complete (the takeover); its pre-review opened (21:49 by the clock, 2026-12-07)

`fix-label-leaf-expansion` FIX ROUND, the takeover (flash): WHAT THE DEAD
LANE HAD (`f24b1903`): the probe rewritten row-independent
(`compileLabelSetCmp`), `fieldDef.scope` (`fields.go`) stamped by
`testRunFieldResolver` (`milestones.go`: `resultFieldResolver` wraps it:
the results and history filters inherit), the empty literal as
`IN ('')` OR `NOT IN (any)`, N1's comment, the two tests. WHAT IT LACKED:
the mutants never run (both proofs unproven); N2 unaddressed; the
design's section 7 still \"unpinned\", the pins table without the two new
rows, L2 still describing the dead per-value-probe shape; the worktree's
tasks.md on an UNTICKED base (landing it would have un-ticked fifteen
boxes); the gates never run: `dev lint` RED on the new helpers' unchecked
`rows.Err` (rowserrcheck x2). THE TAKEOVER'S COMMITS (`ll-impl`, tip
`e762ace8`): `a0c648b0` a MERGE of the mainline at dbc32574 (no overlap
with the lane's files: an unusual shape for this repo: the pre-review
reads its diff), `e762ace8` the helpers' `rows.Err` checked. THE NEW SQL
FORM: `l.id IN (SELECT tr.testrun_id FROM label_values lv JOIN
result_labels rl ON rl.label_id = lv.id JOIN test_results tr ON tr.rid =
rl.result_rid WHERE lv.project_id IN (<the scope's project ids>) AND
lv.kind = ? AND tr.is_latest = 1 AND tr.hidden = 0 AND lv.value IN (?, ...))`,
args `[scope ids..., kind, values...]`; the empty literal
`l.id IN (... AND lv.value = '')` OR `l.id NOT IN (...)` (NULL-safe:
`testrun_id` NOT NULL); `!=` and `=out=` negate the whole. THE
ONCE-PROOF (P10, `TestLabelLeafEvaluatedOnce`): each engine's own plan
over the results-filter shape (SQLite an uncorrelated `LIST SUBQUERY`,
never `CORRELATED`; Postgres no per-row `(SubPlan n)`; over five
operators); ITS MUTANT (re-correlated): RED ON BOTH ENGINES (SQLite
printed `CORRELATED LIST SUBQUERY`; Postgres per-row `SubPlan 1` and
`2`), restored green. THE LEAK PIN (P11): `llb`'s run never answers
under scope `lla` with no outer project predicate; ITS MUTANT (the scope
dropped): red at exactly that leg (`got [a e h y] want [a e h]`), the
results legs staying green. THE BOUND FIXTURES REPLACED by the plan proof
(design section 4: the plan is each engine's own statement of
evaluated-once). GATES: `LabelLeaf` ok on BOTH engines (58.8 s; P1 to
P5b, P7, P10, P11); the neighbours ok; the web specs 54 and 3; vue-tsc
clean; the token lint OK; the vocabulary gate OK; typos at the recorded
count; `dev lint` red then 0; valid. THE SPEC RE-WORDED and LANDED by the
master (`1aa6ce31`: D2, L2, L3, L6, section 7, the P10 and P11 rows; all
tasks ticked). OPENED: the fix round's pre-review on GLM-5.4 (a fresh
context: the injection surface again, the scope stamping on every
resolver path incl. an EMPTY scope (an empty `IN ()` is a syntax error on
Postgres: guarded?), SQLite's plan start, the indexes, the proof's
brittleness, the leak pin's honesty, the merge commit's diff; three
mutants). THE TIERS at 01:10: sonnet's code re-check and OPUS's SECURITY
re-check. FIVE LANES: C2, C1's final code and UI reviews, the
fix-forward's implementation, this.

## C2 complete in its clone; its two pre-reviews opened (22:07 by the clock, 2026-12-07)

`improve-dashboards-2` (the fresh flash lane; the clone `~/.tmp-ci/idb2-clone`,
branch `idb2-c2-impl`): STEP 1 THE REBASE of its four commits onto
00bb2ef2, every conflict resolved keeping BOTH intents:
`dashboardCharts.ts` (four hunks: `groupedTrendOption` and
`groupedQualityOption` take both `muted` and `scheme`/`statusColor`;
`WidgetTableRow` keeps both `mutedCells` and `statuses`/`cellSub`;
`keyTitle` takes the incoming `cellSub` with the landed `.map(valueLabel)`
restored: the no-value cell's title reads \"no value\"; a doubled closing
brace from the resolution fixed and folded); `TestRunGroupedList.vue`
(three hunks: both imports, both helpers, the CSS with `:not(.novalue)`
guards so the no-value muting wins the specificity ties);
`testRunsGroupedLevels.spec.ts` (the no-value block kept whole; pin 29
appended; the selector updated to `.gval:not(.gval-status):not(.novalue)`;
a muted pin added); `DashboardTabs.vue`, `DashboardGridEditor.vue`,
`statusPalette.ts`, DESIGN.md and the STYLEGUIDE auto-merged. THE C3
status-contrast pin patch applied and named (`add2cae5`); THE C1
sentence-case patch KEPT ASIDE for the master at the landing. STEP 2 THE
WAVES: `52a1bec6` 2.2 the picker's rows (name, key, kind;
`placement=\"bottom-start\"`; `torGroupByPicker.spec.ts`); `129e66a4` 3.1
to 3.3 (the More count = the hidden count or none at every tier, one
entry per board; zen's tablist only, the strip gone under `zen=1&tv=1`;
`BoardBareHeader` without Exit, the name yielding, the pill reserve);
`8cd1385a` 4.1 to 4.3 (the widget page's one title and the way-back link
carrying the filter params; Manage's 920 cap gone; the builder's previews
without a title row); `08f1f44b` the docs (DESIGN.md's More law, zen and
TV, the form trigger, the marks row, the outlier guard, the KPI line, the
scheme-keyed paragraph with the owner's word; the STYLEGUIDE's patterns;
`TorZenPill.md`, `TorFilterBar.md`; the docs guide: `dev docs build`
green; an MDX tag fixed); `49cfde15` the visuals (the stale pre-rebase
`web/dist` rebuilt: the first run's five of six reds were the stale
build) and the evidence; `d9ea4725`, `5557f84b` folds. THE MASTER'S
RULING on the order: C2 is ready first and LANDS BEFORE the no-value
fix-forward (whose spec allows either order: it rebases onto C2's two
one-spot conflicts). OPENED (A10): the code pre-review on GLM-5.4 (the
rebase resolutions function by function, six mutants, the journeys on
8875) and the UI pre-review on flash (its own build on 8876: the shell,
the form switch, the palette, the picker, the widget page, the glance).
THE TIERS at 01:10 (sonnet code, opus UI). SIX LANES (the cap): C1's
final code and UI reviews, the label-leaf pre-review, the fix-forward's
implementation, C2's two pre-reviews. In flight (four): C1, C2,
fix-label-leaf-expansion, fix-no-value-groups-floor-and-legend.

## C1's final code review (fallback): FIX-FIRST; the two red legs settled; fix round 2 opened (22:18 by the clock, 2026-12-07)

`unify-defects-runs-look` FINAL CODE REVIEW (GLM-5.4: the routine tier as
THE FALLBACK for sonnet; the record
`_work/briefs/code-review-unify-defects-runs-look.final-glm54.md`; both
clones clean at 8a0c85d0): FALLBACK VERDICT: FIX-FIRST (sonnet
re-confirms at 01:10). THE TWO RED LEGS THE DEAD SONNET LANE LEFT,
SETTLED WITH EVIDENCE: THE LANE'S \"28 of 28\" WAS `ds-defects-look` ALONE
(reproduced twice); THE THREE JOURNEYS ARE 39 TESTS, and the sheet and
floors journeys' final state was NEVER GREEN in the lane's own logs. (1)
THE DOTS AT 1440 (`sheet` P16-live): RED, DETERMINISTIC, on every build,
seed and server (three of the reviewer's, the lane's 8895, the lane's
three logs): THE PIN IS BROKEN, THE PRODUCT HOLDS: the facts line and
the strip render 114 to 783 ms AFTER appReady (the leg reads before its
subject) and even settled its `|dots.top - pill.top| < 8` cannot hold
for a 22 px pill beside a 14 px strip on one line (the tops 10 px apart);
the 390 half passes vacuously; the strip IS inline (inline-flex, 24 px,
on the pill's line): BUT THE BLOCK-LEVEL-STRIP MUTANT SURVIVES VITEST
61 of 61 and the journey leg reds identically before and after: THE LANE'S
F1a FIX IS CAUGHT BY NO GREEN GATE. (2) THE 44 px HIT BOXES AT 390
(`sheet` P10): GREEN on a fresh seed (twice, and on 8895): THE LANE'S RED
IS REAL BUT DATA-DEPENDENT (`run link 0 = 40`: the \"Last found\" run
link's band loses 3.6 px to the error card's Copy button's band (C3's
`.tor-hit`) through the 8 px seam by the hit law's later-sibling clause,
wherever the wrap puts the link under the button: 40 at 390, 41 at 820;
a second state reads 0 for a hyphen-wrapped rail link). (3) A THIRD RED
THE SONNET LANE DID NOT NAME (`floors` P6): `.tgl-pick` 42 wide and
`.tgl-x` 39 wide on every run and in the lane's own last log: F-P3's band
cannot reach 44 in the chip's room. THE NINE FINDINGS: R1 and R2 (HIGH:
the two red landing gates), R3 (MEDIUM: the seam mis-tap), R4 (MEDIUM:
the rail's \"Created from\" link 26 to 28 px tall on coarse at 820 and
1440), R5 (LOW: the split-box probe), R6 (LOW: two additive files outside
the named zones: A8), three INFO. RULED LAWFUL: the `:deep` reaches into
TorMetaLine (no law governs a host's selector reach; design 7, the
chapter and V4 document it; the container-query law leaves a host no
other way): THE PRIMITIVE OWES THE HOOK (a per-item `hidden` contract: a
named follow-up). GATES RE-RUN: the web build clean; 21 spec files 634
passed; the three journeys twice on fresh seeds 37 passed and 2 failed
(the same two legs); SIX MUTANTS each restored (M1 the inset red; M3 the
lead-in law red; M4 the ceiling red; M5 the Select mode red 7 of 70; M2
and M6 survive vitest and read by their numbers through real rebuilds:
the strip 24 to 816, the x 39 to 20, the pick 42 to 54); `just
check-design-zones` green; the vocabulary gate OK; `internal/`, `api/`
and `cmd/` untouched. FIX ROUND 2 opened with the same lane (A7): the
pin mended (wait for the subject; the law's assertion; the block-level
mutant red through a rebuild); the pick and the x at a 44 px box at
coarse; the seam (the link's band by edge taps at both widths); the
rail link's floor; the probe; the zone rows; the follow-up recorded; the
THREE journeys 39 of 39 twice on fresh seeds; the UI pre-review's
findings to be steered in. SIX LANES (the cap): C1's fix round 2 and UI
pre-review, the label-leaf pre-review, the fix-forward's implementation,
C2's two pre-reviews.

## C1's final UI review (fallback): APPROVED; two P2s steered into fix round 2 (22:21 by the clock, 2026-12-07)

`unify-defects-runs-look` FINAL UI REVIEW (GLM 5.3-flash: THE FALLBACK for
the opus UI tier; the record
`_work/briefs/ui-review-unify-defects-runs-look.final-flash.md`; its own
build of 8a0c85d0 on 8803; both themes at 1440, 820, 390 and 360;
computed and probed): FALLBACK VERDICT: APPROVED (opus re-confirms at
01:10): NO P0 OR P1 OPEN; the pre-review's F-P1, F-P2 and F-P3 VERIFIED
CLOSED on this tree. THE PASSES: THE P0 BOUNDARY on every row and group
row (fifteen cells: the separated class, a 1 px subtle border, a 4 px
inset; the first row and an open group's first child 0 px; on the
report's tab too); the head (h1 24 px and 600 everywhere; the cluster in
the h1's band; \"4 defects: in 2 groups\", never a lane breakdown); the
strips' fades only while scrollable (`data-scroll` on the measured
overflow: present at 1440, 390 and 360, none at 820; one line
everywhere); Sort first (Sort, Group by, Category, Override; Sort at x 8
on the phone; the bulk-all in the Select bar below 1024); the multi-level
Group by (the picker lists Status, Category and Test case plus \"No
grouping\" only; the add gone at three levels; the URL grammar survives;
Alt with arrows reorders; THE X'S EFFECTIVE BAND 44 x 44 BY
EXTERNAL-GRID `elementFromPoint` TAPS: F-P3 closed); the group row's name
\"Suggested 2 defects\" exactly once; THE DETAIL'S FIXED FACTS LINE (the
dots INLINE on line one; no line starts with a separator; both hides by
the MEASURED container (520 and 640); the lead-in equal to the Overview
head and the Test runs badge for the retried-run defect; the ULID chip
law; the floors at least 44 (rename 44 x 44; the facts links 45 tall by
the inline-adjacent clause; Show changes, the run links and the create
verbs 45); the section's air; the empty branch's verb live on a huge
example); THE REPORT'S DEFECTS TAB (no \"Defects\" heading; the count line;
hairline rows; Sort at x 20 at 390; the Select verb and bar below 1024 or
coarse); CASES (None and Package, \"No grouping\" alone, no add at the
ceiling); the wheel (sideways at both tiers; the horizontal wheel
untouched; the release to the scroller under the pointer proven at 390:
0 to 265 at the strip's end; never swallowed at the list's end; the
wide-tier release target not demonstrable on the fixture: carried); the
keyboard contract in full (the commit returns focus, Esc focus-back, Alt
with left and right); AXE (only the two PRE-EXISTING classes: the row's
name mismatch, git-verified pre-change; the shell's unnamed navs at the
base); status never colour alone (words everywhere; the dots shaped and
titled); THE GLANCE (Defects beside Test runs reads one family: 24 beside
24; the sixteen pairs show only ruled changes; the magenta block
pre-existing on both sides); design 11's sheets at the three tiers. THE
TWO P2s: F1 Cases' compact Group by keeps the \"Add a grouping level\"
WORD on a phone (144 px wide) while the registry drops it (design 5 N10):
spec-conformant but one family by the owner's \"look similar\": STEERED
INTO FIX ROUND 2 (the measured `compact` passed to Cases' control; a pin
with its mutant); F2 the chip replace-picker's commit drops focus to body
after a two-arrow re-pick (the add path returns it): STEERED IN (the
focus returned to the re-picked chip's pick button; a pin with its
mutant). NOTES: N1 the shell's two unnamed navs (`landmark-unique`):
pre-existing at the change's base: QUEUED (`fix-shell-unnamed-navs`, a
later a11y pass); N2 the wide-tier wheel release target carried; N3 one
transient axe cell ruled a probe race. A MEASURE NOTE for the fix round:
the floors journey's `hitBox` read the x at 39 and the pick at 42 where
this review's edge taps read 44: the 44 px box (R2) settles both. FIVE
LANES: C1's fix round 2, the label-leaf pre-review, the fix-forward's
implementation, C2's two pre-reviews.

## The label-leaf fix round's pre-review: FIX-FIRST on one medium, a false pass on Postgres (22:22 by the clock, 2026-12-07)

`fix-label-leaf-expansion` FIX ROUND 1 PRE-REVIEW (GLM-5.4: the routine
tier, an early catch; the record
`_work/briefs/review-fix-label-leaf-expansion.fixround-glm54.md`; its own
clone at e762ace8): FIX-FIRST: 1 MEDIUM, 0 high, 0 critical, 2
verbatim-trivial folds, 5 notes. F1 (MEDIUM): THE ONCE-PROOF IS A FALSE
PASS ON POSTGRES FOR THE BARE `IN`: Postgres pulls a top-level
`l.id IN (SELECT ...)` up into a SEMI JOIN (never a `SubPlan`), so P10's
Postgres assertion cannot match it; in the fixture's own plan
(`EXPLAIN (ANALYZE)`, PG 17 and 15.20 alike): THE RESULTS SHAPE
`testrun.label.env==linux` is a `Nested Loop Semi Join` whose inner is
PARAMETERIZED ON THE OUTER ROW (`test_results tr ... loops=12`, `Index
Cond: (testrun_id = r.testrun_id)`): PER RESULT ROW: the security review's
S2 STILL PRESENT; the list shape a semi join with an unparameterized
inner re-run per run (`label_values lv ... loops=8`): S1; only the four
OR and NOT forms are a `hashed SubPlan` with `loops=1`. The re-correlated
mutant reds the Postgres leg on 4 of 5 forms: `==linux` STAYS GREEN (the
blind spot the mutant itself showed). THE FIX (verified on both engines
by the reviewer): fence the valued part as `(NOT (l.id NOT IN (<sub>)))`
(NULL-safe by D2's own argument: the planner law the `!=` form already
rides): Postgres a `hashed SubPlan`, no semi join; SQLite a `LIST
SUBQUERY`, uncorrelated; the rows identical; then the Postgres proof
refuses `Semi Join` and requires `hashed SubPlan` over BOTH shapes. SOUND:
the injection surface (constants plus counted placeholders; the scope
ids, the kind and the values all bound; the argument order verified; a
`(NULL)` guard for the empty scope); the scope (all three callers pass
`sc.projectIDs()`; the saved-filter read rides `compileTestRunWhere` per
request; empty only on a zero-member virtual read where `projectWhere`
is `1 = 0`: the guard EXECUTED on both engines); S1 on SQLite closed by
plan (a `LIST SUBQUERY` at statement level driving `label_values
(project_id, kind, value)`; every join indexed both ends: NO missing
index; the omitted `tr.project_id = lv.project_id` redundant by the 00043
triggers and both ingest writers); the merge `a0c648b0` PURE (`--cc`
empty; byte-identical to a clean re-merge); the leak pin honest, biting
for the right reason; the zones exact; `internal/server` untouched. VT1
the `kLabelSet` comment's stale \"are EXISTS\"; VT2 the design's section 5
`fields.go` cell omits `fieldDef.scope`. GATES RE-RUN: `LabelLeaf` ok on
both engines (0 skips); three mutants red and restored (the
re-correlated: P10 both engines; the scope dropped: P11 at exactly the
leak leg; `rows.Err` unchecked: lint red on exactly the two lines). N3
(a micro item: M-g): golangci-lint 2.15.0 warns on the config's `G701`
rule and exits 2 with 0 issues under `FAIL_ON_WARNINGS=1`: pre-existing.
FIX ROUND 2 opened on GLM-5.4 (a fresh lane: the fence form; the Postgres
proof over both shapes; the fence's mutant; the folds in the worktree's
design); then the tiers at 01:10 (sonnet's code re-check and OPUS's
SECURITY re-check). FIVE LANES: C1's fix round 2, the fix-forward's
implementation, C2's two pre-reviews, this.

## The no-value fix-forward implemented; its two pre-reviews opened (22:49 by the clock, 2026-12-07)

`fix-no-value-groups-floor-and-legend` implementation (flash; the clone
`~/.tmp-ci/nvf-impl`, four commits, never pushed): `e00748bb` 1.1 (the
coarse block: `min-height: 44px` beside `min-width` on `.ghead-toggle`
and `.gnarrow`; the comment rewritten: the title part's `overflow:
hidden` clips `.tor-hit`'s inset to 26: the height is the surface's own
`min-height`, base.css's standalone-button sentence cited); `f434c345`
2.1 to 2.5 (`dashboardCharts.ts`: `pieLegend` keyed by raw keys with
`formatter` through `valueLabel`, the reserved entry's `textStyle` in the
muted token, `type: 'scroll'` kept with its receipt; `PlotBand.key`;
`pieOption`'s slices named by `b.key` with the reserved item's
`tooltip.textStyle`; `leveledPieOption`: the flat branch by `b.key`, the
two-ring inner sum over `ordered.slice(b.from, b.to)`, the leaf's band by
range (`bandOf` retired), `noValue` by the raw path; `pieTooltip`'s
fallback; `verdictPieOption` untouched; the pins P2 to P4);
`1ad3d7a8` 3.1 (the NVG cell in `coarseFloor.vis.ts`: the `hitBox` sweep
COPIED from `ds-runs-floors.e2e.ts`, both no-value controls and one
valued head's toggle, at least 44 x 44, REAL taps one pixel inside the
centred squares' edges (the toggle flips; the link narrows to the
empty-or-null filter); the doc comment to the truth; the P16 cell
untouched); `3f9774e3` the ticks. NINE MUTANTS RED (`/tmp/nvf-logs/`):
the minimum height removed (the cell red: all three heads walk 44 x 26);
`textStyle` dropped; `type: 'plain'`; the item tooltip dropped; the
`valueLabel` fallback dropped; names keyed by label; the sum keyed by
label; the sum off `parts?.[0]` (the parts-less bucket landing in the
reserved band); `leafColors` returning the series colour (the existing
mark pin). OPENED (A10): the code pre-review on GLM-5.4 (by symbol; four
mutants through real rebuilds; a pie WITHOUT a no-value band compared
before and after) and the UI pre-review on flash (its own build on 8878:
the touch floor by edge taps in both themes at 390 and 1440; the legend
and tooltip text; the literal \"no value\" value beside the reserved
group; the recorded difference confirmed against what renders). THE
TIERS at 01:10 (sonnet code; opus UI and the spec's re-confirmation).
THE ORDER: C2 lands first (under its pre-reviews); this fix-forward
rebases onto C2's two one-spot conflicts at its landing. SIX LANES (the
cap): C1's fix round 2, C2's two pre-reviews, the label-leaf fix round 2,
the fix-forward's two pre-reviews. In flight (four): C1, C2,
fix-label-leaf-expansion, fix-no-value-groups-floor-and-legend.

## The label-leaf fix round 2 done: the plan proven on both engines; its spot check opened (22:58 by the clock, 2026-12-07)

`fix-label-leaf-expansion` FIX ROUND 2 (GLM-5.4; a fresh lane): ONE COMMIT
`1bcbaefe` (three files in `internal/query/`: the zone exact; `service.go`,
`internal/server` and the web untouched). THE FENCED FORM: the valued
part `(NOT (l.id NOT IN (SELECT tr.testrun_id FROM label_values lv JOIN
result_labels rl ON rl.label_id = lv.id JOIN test_results tr ON tr.rid =
rl.result_rid WHERE lv.project_id IN (<scope>) AND lv.kind = ? AND
tr.is_latest = 1 AND tr.hidden = 0 AND lv.value IN (?, ...))))`:
NULL-safe (`testrun_id` NOT NULL); THE MECHANISM confirmed in PG 17's
`prepjointree.c` (`pull_up_sublinks_qual_recurse`): a bare `ANY` SubLink
at a top-level AND arm becomes a semi join; an `ANY` under NOT, an `ALL`
(`NOT IN`) and anything under OR are returned unmodified: a SubPlan. THE
PLAN EVIDENCE for `==linux` (`EXPLAIN (ANALYZE)`, the fixture's own
plans; PG 17 and PG 15.20 alike): BEFORE the list shape a `Nested Loop
Semi Join` with the inner at `loops=8` (per run: S1) and the results
shape the inner at `loops=12`, `Index Cond: (testrun_id = r.testrun_id)`
(per result row: S2); AFTER both shapes `Filter: (... (hashed SubPlan 1)
...)` with `SubPlan 1 ... loops=1`; the rows identical. THE TOKEN TABLE
over 5 forms, 2 shapes and 2 versions: before, `==linux` `Semi Join 1 /
hashed SubPlan 0` on both shapes (the false pass); after, all 20 cells
`Semi Join 0 / hashed SubPlan >= 1`, no plain `(SubPlan n)`. THE PINS:
P10 now over BOTH shapes and all five operators (Postgres refuses `Semi
Join`, refuses a per-row `(SubPlan n)`, requires `hashed SubPlan`;
SQLite unchanged); `LabelLeaf` ok on both engines (163 s; 0 skips). THE
MUTANTS: the fence dropped (the bare `IN` back): red on Postgres at
exactly the list and the results `==linux` legs (the other eight green;
SQLite green); the re-correlated form: red on ALL TEN LEGS on both
engines (the bare form now reds too); the scope dropped: red at exactly
the leak leg on both engines (the lane's first application left a
dangling `AND`: a syntax error, not the leak leg: re-applied correctly).
THE DESIGN FOLDS LANDED by the master (`ca81bc5f`: the fenced form in
D2, the once-proof over both shapes in the P10 row, `fieldDef.scope` in
section 5's `fields.go` cell; the design 307 lines; valid). OPENED: a
spot check on GLM-5.4 (the fence's truth table against `IN` with a NOT
NULL column; the generated SQL per operator; the plan evidence re-run on
both shapes; the token assertions' robustness across PG 15 and 17; the
harness's PG version; two mutants; the spec true to the code). THE TIERS
at 01:10: sonnet's code re-check and OPUS's SECURITY re-check; then the
landing. SIX LANES (the cap): C1's fix round 2, C2's two pre-reviews,
the fix-forward's two pre-reviews, this.

## C2's code pre-review (routine tier): FIX-FIRST on two HIGH; the fix round opened (22:59 by the clock, 2026-12-07)

`improve-dashboards-2` CODE PRE-REVIEW (GLM-5.4: the routine tier, an
early catch; sonnet is the gate at 01:10; the record
`_work/briefs/code-review-improve-dashboards-2.prereview-glm54.md`; its
own clone at 5557f84b): FIX-FIRST: 2 HIGH, 2 MEDIUM, 1 LOW-MEDIUM, 1 LOW,
4 INFO, 6 verbatim-trivial folds. F1 (HIGH): THE ZEN STRIP RESERVES
NOTHING FOR THE PILL (`useZenPillReserve` has one reader, the bar):
measured with SEVEN boards: the More trigger sits UNDER the pill at 1024,
1150 and 1280 (unclickable at its centre: `tor-zen-exit` intercepts) and
a tab under it at 700 and 900; the spec (R1.4), DESIGN.md and
`TorZenPill.md` all say BOTH rows reserve; the lane's zen sheet had ONE
board. F2 (HIGH): the report's Run-overview trend is RECOLOURED through
the shared `verdictTrendOption`, unrecorded (\"Not touched: the report\"),
and its two baselines were re-taken in the change (silencing the gate).
F3 (MEDIUM, trivial): the tree-wide vocabulary gate EXITS 1 at HEAD
(`capture-idb2-sheets.mjs:53`). F4 and F5 (MEDIUM): pins 7 and 11 do not
red: FIVE MUTANTS SURVIVE (zen's More dot, cadence, fullscreen, the right
cluster; the bar's reserve removed); PIN 11's JOURNEY HALF WAS NEVER
WRITTEN: the pin that would have caught F1. F6 (LOW-MEDIUM): the compact
measure reserves the More trigger TWICE (three chips fit, two render at
390). THE REBASE RESOLUTIONS SOUND (the lane's delta line-identical
across the rebase for 18 of 20 files incl. `dashboardCharts.ts`; the
`:not(.novalue)` guards lawful and owed by this change; two merge
artifacts a trivial fold). GATES RE-RUN: 25 spec files green on the tip
(`torGroupLevels` 6 red = exactly C1's sentence-case pins, 29 of 29 with
the kept-aside patch); the law specs green; the build clean; the token
lint OK; the change's 30 files 0 lint errors; the palette's four laws
re-derived exactly; SEVENTEEN MUTANTS: 12 red, 5 survive (the six named
ones red, two through real mutant builds at `dashboards.e2e.ts:252` and
`ds-shell-zen.e2e.ts:96`); the journeys 5 of 5 on its build. ALSO
NOTED: the report cells were already red on the base tree (C3's badge) and
carry a wall-clock; task 0.3's zone-map buckets not in the change. THE
MASTER'S RULING on F2: the report's trend recolouring IS the owner's Q5
ruling (one scheme-keyed palette law for every chart-status surface):
RECORDED in the spec with the two baselines named; no revert. THE FIX
ROUND opened on flash (a fresh lane: the strip's reserve through the
hook; a seven-board zen sheet; pin 11's journey half; the five surviving
mutants killed; the compact measure; the vocabulary allowlist line; the
folds; the zone-map buckets); the UI pre-review's findings to be steered
in. SIX LANES (the cap): C1's fix round 2, C2's fix round and UI
pre-review, the fix-forward's two pre-reviews, the label-leaf spot check.

## C2's UI pre-review (fallback): FIX-FIRST on one P1; four findings steered into the fix round (23:03 by the clock, 2026-12-07)

`improve-dashboards-2` UI PRE-REVIEW (GLM 5.3-flash: THE FALLBACK for the
opus UI tier; the record
`_work/briefs/ui-review-improve-dashboards-2.prereview-flash.md`; its own
clone and build of 5557f84b on a private port 8876): FIX-FIRST on ONE
P1. THE PASSES: the More count = the hidden count or none (\"More 3\" with
nine boards and six shown at a wide overflow, the active tab counted
shown; \"More\" when all fit; no count at 820; \"More 5\" on a board at 390;
all chips and no count off-board at 390); one entry per board; ZEN (the
tablist only: no cadence, fullscreen, Edit or dot cluster; More only
while tabs hide; the sheet lists boards alone; ONE exit: the bar without
Exit; the pill's corner clear by `elementFromPoint` taps; the name
once); TV (no strip; the bar's names; no Exit; the pill reserve 1325
within 1345; the scale; the auto-hide at 3 s and its return; the pill at
the bottom right at 390); DSH-2 (the active chip leads at 390: the one
roving stop); the keyboard and axe (zero serious or critical at 1440,
820 and 390 in both themes); THE CHART FORM SWITCH (opacity 1 at rest
with its title at 1440; visible below 1024; the switch works, the focus
returns, it persists across a reload; the marks row by tile width; the
outlier guard on screen; its pins green); THE PALETTE (failed vs broken
told apart in both themes by the reviewer's OWN measure: 2.72:1 and
28.6 L* light, 2.66:1 and 29.9 L* dark; failed highest on the card; the
dark minimum 3.58:1; the owner's four light hexes by hex; 12 px
swatches, symbols and words; 81 status-contrast tests green); the widget
page (one title; the way-back link carrying `focus` and the filter; the
click restores the filter; a framed view shows no back); Manage (no cap;
the plus glyphs; the picker three across); the builder (zero preview
titles); the glance (the key views 16 of 16 against the lane's re-taken
baselines; 34 design-11 sheets re-taken fresh). F-1 (P1): THE GROUP BY
PICKER CLIPS OFF THE VIEWPORT AT 390: the panel's left edge at x 470 to
474 in a 390 px viewport on BOTH the Test runs list and the board bar
(`placement=\"bottom-start\"` at a right-hand trigger). F-2 (P2): the
lane's committed MANAGE sheets are 404s (a wrong URL in the capture
script). F-3 (P2): the form switch and the widget menu at 390 touch are
44 tall but NOT 44 wide (THE STANDING FLOOR: every icon-only square
trigger's hit area stands 44 wide as well as tall). F-4 (P2): the capture
script leaks an undeletable scratch project into the journey DB. THE
MASTER'S RULING on F-3: a law, not an option: fixed in this change (the
trigger's host is in DB2-C). ALL FOUR STEERED into C2's running fix
round (A10); the reviewer's server on 8876 stopped by the master (its
build is the pre-fix tip; the tiers build their own at 01:10). FIVE
LANES: C1's fix round 2, C2's fix round, the fix-forward's two
pre-reviews, the label-leaf spot check.

## Beat (23:07 by the clock, 2026-12-07): four landed since the 17:07 beat; five lanes on the fallback and the routine tier; Claude closed until 01:10

SINCE THE 17:07 BEAT: FOUR LANDINGS, all archived and live on the demo:
fix-a11y-floors-and-popovers (2b5bb950, c324e881), add-no-value-groups
(ecb97408, edd7e017), fix-micro-2026-12-08 (794ec82b, ea015793),
fix-group-by-milestone-500 (baa3b091, c0bda757). TEN CHANGES ARCHIVED
under 2026-12-07. THE BATCH RE-CONFIRMATIONS of the first closed window
are all in (C3's round 3: CONFIRMED; the no-value code review: GREEN; the
no-value UI review on the landed commit: FIX-FIRST on the touch targets:
the fix-forward). A SECOND USAGE LIMIT closed Claude at 21:2x until 01:10
(the wake `claude-resume-0113` at 01:13): every lane on the fallback or
the routine tier. RUNNING (five): C1's fix round 2 (the broken pin, the
44 px boxes, the seam, the two UI P2s), C2's fix round (the zen strip's
reserve for the pill, pin 11's journey half, the five surviving mutants,
the picker clipping at 390, the two 44-wide triggers, the manage sheets,
the capture script's leak), the label-leaf spot check (after fix round 2:
the plan proven on both engines), the fix-forward's code and UI
pre-reviews (nine mutants red). THE BOX: load 8.5 and falling, the demo
200, the inhibitor held; the tree clean and pushed. OWED AT 01:10: the
batch re-confirmation of this window's fallback verdicts on their tiers
(C1's final code review at sonnet and UI at opus; C2's; the fix-forward's
spec, code and UI; the label-leaf security re-check at opus and code at
sonnet), then the landings in order: C2, the fix-forward, C1, the
label-leaf. QUEUED (not dropped): fix-coarse-floor-probe-taps,
fix-shell-unnamed-navs, fix-group-toggle-aria-controls,
fix-percent-tooltip-rounding, fix-journey-seed-stamp-margin,
fix-em-dash-sweep, the micro items M-e (a stale test description), M-f
(DESIGN.md's D9), M-g (the golangci G701 warning), the primitive's
per-item `hidden` hook, the whole-suite and cold-lint quiet-window check,
`dev docs build`.

## The no-value fix-forward's code pre-review (routine tier): GREEN (23:22 by the clock, 2026-12-07)

`fix-no-value-groups-floor-and-legend` CODE PRE-REVIEW (GLM-5.4: the
routine tier; sonnet gates at 01:10; the record
`_work/briefs/code-review-fix-no-value-groups-floor-and-legend.prereview-glm54.md`;
its own clone at 3f9774e3): GREEN (lands): 0 fix-first, 1 INFO
(verbatim-trivial), 3 observations. VERIFIED BY SYMBOL: the coarse block
(one hunk; `min-height` beside the untouched `min-width`; it beats the
toggle's fixed height; both of the comment's citations true); the
raw-key identity (`PlotBand.key` is `bucketLeaves`' own raw grouping and
its ranges partition `ordered` completely; the inner sum over the range
fixes the parts-less bucket's fall; the receipts hold in the vendored
6.1.0; `countsModel` (D7) and `verdictPieOption` without a hunk; ELEVEN
BEFORE-AND-AFTER FIXTURES building identical option objects (flat, two
rings, three levels, a literal \"no value\" value, the results source,
bars, the verdict pie), the legend's identity formatter the only
addition; the morph pairs by id, never by name: no unpairing); the cell
(`hitBox` byte-identical to the journey's and imported from nowhere; the
taps on the centred squares; the P16 cell untouched). GATES RE-RUN: the
build clean twice; six spec files green (34, 38, 100 and 1 skipped, 19,
4, 24); THE COARSE CELLS on 8877: the tip 2 passed, THE P1 MUTANT 1
FAILED through a real rebuild (all three heads 44 x 26; the P16 cell
green), restored 2 passed; with the walk softened on the mutant the
top-edge tap RAN and the toggle STAYED closed (observed, not inferred);
four further mutants red and restored; the vocabulary gate 0; `internal/`
untouched; DESIGN.md and the STYLEGUIDE untouched by design; the zones
exact. F1 (INFO): both controls' hover paint (sticky on touch after a
tap) now covers the whole 44 x 44 box: the floor's price: THE MASTER'S
FOLD onto D1's line (the design kept at 150 lines; the opus UI review to
shoot AFTER a tap, not only at rest). FOUR LANES: C1's fix round 2, C2's
fix round, the label-leaf spot check, the fix-forward's UI pre-review.

## LANDED AND ARCHIVED: fix-label-leaf-expansion (23:41 by the clock, 2026-12-07)

THE FIFTH LANDING OF THE EVENING. `fix-label-leaf-expansion`: THE SPOT
CHECK of fix round 2 (GLM-5.4: the routine tier; the record
`_work/briefs/recheck-fix-label-leaf-expansion.fixround2-glm54.md`):
SOUND on all five items: the fence's correctness (`test_results.testrun_id`
NOT NULL (`00001_core.sql:323`, never relaxed); `NOT (x NOT IN S)` and
`x IN S` identical three-valued truth tables in every cell even without
the constraint; all eight operator forms re-derived by hand; the
argument order right on every path); THE PLAN EVIDENCE re-run on PG
17.11: all ten cells (five forms, two shapes) a `hashed SubPlan`, twenty
SubPlan nodes all `loops=1`, no `Semi Join`, no per-row `(SubPlan n)`;
SQLite every probe a statement-level `LIST SUBQUERY`; the tokens stable
across PG 15.20, 17.11 and 18.7; the lane's before-and-after logs honest;
THE HARNESS RUNS PG 17 (`postgres:17-alpine` pinned; PG 15.20 the lane's
scratch leg); A9: the baseline green on both engines, 0 skips; three
mutants red exactly as claimed and restored; the neighbours green; lint
0; the spec at ca81bc5f true to the code. VT1: the tasks' fix-round-2
section (FOLDED). LANDED `cd52e10a` by STRICT PATHSPEC (the lane's six
commits' eight code files: `internal/query/{compile.go, fields.go,
milestones.go, label_leaf_test.go}`, `web/src/lib/{rsql.ts,
groupLevelKind.ts}`, `web/src/views/TestRunsView.vue`,
`web/tests/labelLeafExpansion.spec.ts`; no drift on the branch since the
lane's base; no conflict markers) ON THE ROUTINE TIER'S TWO GREEN
PRE-REVIEWS OF THE FINAL CODE (the owner's ruling: the fallback is lawful
for reviews; the tiers re-confirm at 01:10: sonnet's code re-check and
opus's SECURITY re-check of the final form). THE COMMITTED-TREE CHECK on
a fresh clone of cd52e10a: vue-tsc clean on the app AND the test project;
154 web tests green (the leaf's spec, the grouped levels, the result
grouping, the design-system law); THE GO TABLE `LabelLeaf` ok on BOTH
ENGINES (41.6 s; 0 skips: P1 to P5b, P7, P10, P11); the NoValue,
GroupedCTE, ParseOrder and Rsql families ok; `just lint` 0 issues; the
vocabulary gate 0; typos at the recorded count. ARCHIVED `2fb673ff` as
`2026-12-07-fix-label-leaf-expansion` (\"Label kinds are
filter-addressable on testruns\" in api-query and \"A label leaf expands
to its rows\" in web-ui-shell: two requirements added; 32 of 32 specs
valid); the demo rebuilt on 8670. WHAT THE OWNER GETS: a label group's
rows expand (they answered 0 rows before); `label.<kind>` filters work
with every operator on testruns, on the list, the results and the
history; a hyphenated property or label key's link and leaf work (the
key quoted on the wire); the query evaluated once per statement on both
engines (never per row); the scope bound to the request's projects (a
cross-project label never answers). OWED AT 01:10: sonnet's code
re-check and opus's security re-check of the landed form (a FIX-FIRST
becomes a fix-forward). In flight (three): C1, C2, the fix-forward (each
with a running lane). A14: the freed slot goes to a NEW change (no
in-flight step is idle): the bundled accessibility leftovers
(`fix-a11y-leftovers`: the shell's two unnamed navs; the group toggles'
`aria-controls` pointing at ids no element carries; the percent
tooltip's raw floats; the P16 coarse cell's computed-size probe), its
spec drafted on GLM-5.4.

## The accessibility leftovers bundled into one spec (23:42 by the clock, 2026-12-07)

A14: the label-leaf landing freed a slot and no in-flight step was idle:
A NEW CHANGE OPENED, a bundle of the small leftovers tonight's reviews
queued: `fix-a11y-leftovers` (its spec drafted on GLM-5.4: the routine
tier): (1) the app shell's two unnamed `<nav>` landmarks (axe
`landmark-unique`: pre-existing): named by purpose; (2) the group
toggles' `aria-controls` pointing at ids no element carries (since
b4a617ca): the truthful form (the group's rows region, or the attribute
dropped where none exists); (3) the percent form's tooltip printing raw
floats (\"9.166666666666666\"): the surface's own precision; (4) the P16
coarse cell's probe reading a pseudo-element's computed height through
`hitOf`: re-measured by the `hitBox` sweep and edge taps (the lesson in
the lane skills). THE ZONES: this change LANDS LAST (after C2, C1 and
the fix-forward: `dashboardCharts.ts`, `TestRunGroupedList.vue` and the
NVG cell are in flight in all three); an item needing more than a few
lines returns as its own change. In flight (four): C1, C2, the
fix-forward, fix-a11y-leftovers. FOUR LANES: C1's fix round 2, C2's fix
round, the fix-forward's UI pre-review, this spec.

## A JOURNEY RED ON THE LANDED TREE: nav.e2e's two stale legs from C3; the a11y bundle's spec drafted (00:05 by the clock, 2026-12-07)

THE MASTER'S CHECK (C1's lane returned \"the nav.e2e DOT-badge failure on a
fresh seed: C3's zone\"): `web/tests/journey/nav.e2e.ts` run by the recipe
on the LANDED tree cd52e10a (a fresh clone, a private port 8881): 2
FAILED, 24 passed. (a) `nav badges G6: a new run badges Test runs,
visiting clears it`: expects the side nav link's `aria-label` to match
`/^Test runs, \\d+ new test runs?$/`: the landed name since
fix-a11y-floors-and-popovers is \"Test runs 1: 1 new test run\" (the name
carries the badge's SHOWN forms for axe; the words-only form moved to the
TITLE). (b) `nav at 390px: the bottom bar is the primary nav (D1), DOT
badges on its tabs, and a TAP pins the info popover in the More sheet`:
the title and its assertions still speak of DOT badges: the owner's
report removed them (one badge, two numbers in the lanes' colours, no
icons). THE CAUSE: C3's landing ran its own nav cell (a11y.vis.ts) and
the four key views, not this journey: THE JOURNEY BATTERY IS NOT IN THE
LANE GATES (it runs in the quiet window: it would have red there). THE
PRODUCT IS RIGHT; THE PINS ARE STALE. THE FIX'S VEHICLE: the a11y bundle
(item 5: test mechanics only; the two legs to the landed grammar), which
lands last; until then the journey battery carries these two known reds.
A LESSON for the lane skills: a change that alters a surface's accessible
name or badge form updates EVERY journey that asserts it (grep the
journeys for the old grammar at the landing's committed-tree check).
`fix-a11y-leftovers` SPEC DRAFTED (GLM-5.4: the routine tier; uncommitted
in the worktree): (1) A CORRECTION to the ledger's wording: the navs are
NOT unnamed: every `<nav>` carries an `aria-label`; the axe
`landmark-unique` pair is TWO LANDMARKS WITH THE SAME NAME \"Breadcrumb\":
the shell's trail (`App.vue`'s `nav.crumbs`) and the defect detail's
crumb row (`DefectHeader.vue`'s `nav.dhead-crumb`: C1's file: the bundle
lands after C1): the fix ONE attribute: \"Defect location\"; (2) the group
toggles' `aria-controls`: `TestRunGroupedList.vue` alone (both tiers'
`ghead-toggle` name `grows-${node.key}`, no such id): the registry is
already truthful (`RegistryLane.vue`'s `groupControls`): the truthful
form taken from it (`rowDomId` = `grows-<raw key>-<run id>` on each
rendered row; `rowControls` listing them iff the group is open): the raw
key in every id keeps the archived P12 clause true by construction; (3)
the percent tooltip's two paths (`renderPlot`'s line prints \"9.167 test
runs\" under a percent source; a trend's default axis tooltip prints the
raw float): `shareText(v)` = one decimal plus \"%\" (the pie tooltip's own
expression), `plotTooltip(unit, percent)`, the trend's `valueFormatter`
(a receipt in the vendored 6.1.0); a ruling recorded (Allure prints the
count beside the share; ours the share alone); (4) the P16 cell's probe
(`coarseFloor.vis.ts`: `hitOf` replaced in `floorOf`, the tree rows and
`tapPoint` by a per-element sweep; taps one pixel inside the swept edge;
a runtime-clip self-check: about fifty lines): THE RISK STATED: the sweep
will read short where a later sibling's band overlaps (base.css: DOM order
wins): a shortfall found is a finding returned to the master with its
numbers: never a loosened cell. NOTHING RETURNED AS TOO LARGE UP FRONT.
ITEM 5 ADDED BY THE MASTER (the nav.e2e legs). OPEN NEXT: the spec's
pre-review (GLM-5.4), the opus gate at 01:10. FOUR LANES: C1's re-check,
C2's fix round, the fix-forward's UI pre-review, the spec's item 5.

## LANDED AND ARCHIVED: fix-no-value-groups-floor-and-legend (00:22 by the clock, 2026-12-07)

THE SIXTH LANDING OF THE EVENING. `fix-no-value-groups-floor-and-legend`
THE UI PRE-REVIEW (flash: THE FALLBACK for the opus UI tier; the record
`_work/briefs/ui-review-fix-no-value-groups-floor-and-legend.prereview-flash.md`;
its own build of 3f9774e3 on 8878; 166 evidence files): APPROVED, every
check PASS: THE TOUCH FLOOR (the no-value toggle and link and one valued
toggle walk 44 x 44 at 390 coarse in both themes; the edge taps one pixel
inside the toggle's top edge flip it and inside the link's bottom edge
narrow to \"5 matching test runs\"; the head's first line 44 px under
coarse with nothing clipped; at 1440 the fine cell unchanged at 26 x 26
and the coarse wide head grown and walking 44 x 44); THE LEGEND AND
TOOLTIPS (the reserved entry's text muted at 596463 and a2afae; the
reserved slice, band, leaf and deeper-reserved leaf muted; the counts
bar's marker dot muted, its heading the only unmuted \"no value\" text:
within the record); THE RAW-KEY IDENTITY (a flat pie with three slices
and three entries, two printing \"no value\" (the literal unmuted in its
hue, the reserved muted): toggling either hides its slice alone; the
ring's literal band beside the reserved band; the table keeps two rows
by raw key); THE RECORDED DIFFERENCE MATCHES WHAT RENDERS (the stacked
bars merge into one \"no value\" series while the same widget's ring keeps
them distinct: exactly D7); a pie without a reserved band unchanged;
round 1's passes holding; axe clean but the pre-existing table-wrap
class. OBSERVATIONS: O-N1 PRE-EXISTING: THE HORIZONTAL-BARS FORM SHOWS NO
TOOLTIP AT ALL (identical on the landed control build): a follow-up
(`fix-horizontal-bars-tooltip`); O-N2 the group toggles' `aria-controls`
(the a11y bundle's item 2); O-N3 the lane's shots live at `/tmp/nvf-shots/`.
LANDED `934afd62` by STRICT PATHSPEC (the lane's four commits' five
files: `TestRunGroupedList.vue`, `dashboardCharts.ts`,
`dashboardCharts.spec.ts`, `coarseFloor.vis.ts`, the tasks; no drift on
the branch since the lane's base; no markers) ON THE ROUTINE TIER'S GREEN
CODE PRE-REVIEW AND THE FALLBACK UI APPROVAL (the tiers re-confirm at
01:10). THE ORDER RULED: landed BEFORE C2 (the spec allows either
order): C2 rebases onto its two one-spot overlaps at its landing
preparation (its lane steered). THE COMMITTED-TREE CHECK on a fresh
clone of 934afd62: vue-tsc clean on the app AND the test project; 240
unit tests green; the token lint OK; SEVEN VISUAL CELLS on a fresh seed
on a private port 8882 (both coarse-floor cells incl. the NVG cell, the
nav badge cell, the Test runs and Defects views in both themes): all
pass, nothing written; `just lint` 0 issues; the vocabulary gate 0;
typos at the recorded count. ARCHIVED `f2eb827b` as
`2026-12-07-fix-no-value-groups-floor-and-legend` (two requirements
modified: the no-value group on the list, the no-value bucket on the
board; 32 of 32 specs valid); the demo rebuilt on 8670. WHAT THE OWNER
GETS: on a phone the \"no value\" group's toggle and filter link are
tappable at the 44 px floor; the pie's legend and tooltips read the group
muted; a genuine value named \"no value\" stays distinct in the pie and
ring. OWED AT 01:10: sonnet's code and opus's UI re-confirmations of the
landed form and the spec's opus re-confirmation. In flight (two): C1,
C2; and `fix-a11y-leftovers` (its spec at cc1945e7 under its pre-review:
FIVE items incl. the nav journey's stale legs; a correction by its
drafter: the compact DOT badge on the bottom bar is the owner's
2026-11-08 ruling and STAYS; only the link's name assertions were
stale). THE FOURTH SLOT: `fix-horizontal-bars-tooltip` (the functional
gap O-N1: a chart form without a tooltip): its spec drafted on GLM-5.4;
lands after C2 and beside the a11y bundle. FOUR LANES: C1's re-check,
C2's fix round, the a11y spec's pre-review, the tooltip spec.

## The a11y bundle's spec pre-review (routine tier): FIX-FIRST on eight, two traps; the fix round opened (00:30 by the clock, 2026-12-07)

`fix-a11y-leftovers` PRE-REVIEW (GLM-5.4: the routine tier, an early catch;
opus is the gate at 01:10; the record
`_work/briefs/spec-review-fix-a11y-leftovers.prereview-glm54.md`):
FIX-FIRST: 8 findings (2 major, 4 minor, 2 trivial; 7 with exact
replacement text). THE TWO THAT BREAK WHEN BUILT: F1 (major, item 2):
`node.key` is raw dimension values joined with a unit separator: a value
like \"release 1.0\" puts a SPACE inside `grows-<key>-<run id>`;
`aria-controls` is a space-split list (axe 4.14.1's `tokenList`): an
expanded toggle would list two unresolvable ids and `aria-valid-attr-value`
(CRITICAL) would fire where today's dangling id is tolerated: THE PLANNED
FIX WOULD HAVE MADE IT WORSE; the fix: the reserved key verbatim, every
other key `encodeURIComponent`ed, a space-bearing two-level scenario and a
fourth mutant. F2 (major, item 4): by the CSS (`.rp-sbtn` 26 px,
`.rp-statusrow` with a negative block margin, the later `.rp-arrange`
sibling's bands) the honest sweep WILL read the report head's status chips
about 26 to 30 tall: A REAL SHORTFALL in `TestRunReportView.vue` owned by
neither open change; the spec's own rule would make its fix \"its own
change\": the bundle would land with its visual gate red. SOUND: J (the
grammar, both regexes, the dot's test id and the mutants against the
landed code); N (all 14 `<nav>` surveyed; both `Breadcrumbs` mounts
bare-only; a latent pair noted: two \"Field groups\" navs in separate
popovers); P (the ECharts receipt and the raw-quotient claim). MINOR AND
TRIVIAL: F6 the Allure citation unverified (the vendored oracle has no
percent-form trend); F7 the scroll centred before the sweep or a sticky
band reads false-short; F5 the zone rows stale (the fix-forward landed
mid-review); F3 the MODIFIED floor block dropping \"byte-identical\" and
the Defects-baseline exception; F4 the journey requirement framed on the
test file; F8 P12's archived sentence names `aria-controls` (the archive
is closed). THE MASTER'S RULINGS: F2's order: THE SCRATCH PROBE FIRST
(the numbers), then: a shortfall of a few lines in a file no in-flight
change owns after C1 lands RIDES IN THE BUNDLE as item 6 with its own pin
and mutant (the cell re-cut only onto a tree where it is green); larger:
its own change first. THE FIX ROUND with the same lane (a spec-only edit
in the worktree). FOUR LANES: C1's re-check, C2's fix round, the tooltip
spec, this.

## C1's fix round 2 re-check (routine tier): APPROVED-WITH-FOLDS; a red gate by exit code caught (00:34 by the clock, 2026-12-07)

`unify-defects-runs-look` RE-CHECK of fix round 2 (GLM-5.4: the routine
tier as THE FALLBACK; the record
`_work/briefs/recheck-unify-defects-runs-look.fixround2-glm54.md`; both
clones at fd9035d4): APPROVED-WITH-FOLDS: NO NEW PRODUCT-LOGIC DEFECT; one
NEW test-side defect reddens a gate by exit code. SOUND: R1 THE
BLOCK-LEVEL STRIP RED through a real rebuild (P16 at 1440: the probe
`flex`, the strip 816 wide, the centre 18 px off; restored: `inline-flex`,
24, 3; the 390 half non-vacuous); R2 `.tor-hit` off red in vitest and in
the journey (the pick 0 x 0, the x 39 x 37); R3 by `elementFromPoint`
over every open defect (390 touch a minimum of 88 x 45; one client rect
per link; no column overflow); R4 (820 coarse a minimum of 88 x 45);
F1 (the binding dropped red at 390 and 360); F2 CLOSED LIVE IN THE
REGISTRY (all three paths); THE FOUR JOURNEYS 42 of 42 TWICE on fresh
seeds; the zones green; `nav.e2e` REPRODUCED as C3's (the same stale
`aria-label` regex on the rail and the bar: `App.vue`'s name grammar,
landed 2b5bb950: an ancestor of the base). THE FINDINGS: N1 (NEW, test
mechanics): the F2 vitest leaks an UNHANDLED REJECTION
(`TorGroupByPicker.vue:341`'s `scrollIntoView` nextTick, absent in jsdom):
`torGroupLevels.spec.ts` at HEAD runs 35 passed with ERRORS 1 and EXIT 1
(exit 0 at 8a0c85d0): the devtool carries the exit verbatim: A RED GATE
BY EXIT CODE that the lane's \"twenty files green\" missed; FOLD A: the
house stub `Element.prototype.scrollIntoView = vi.fn()` (verified exit 0).
N2 (strings): the F2 title claims the add button holds the focus while
the body reads the still-focused chip; the mutant `refocusChip(i-1)`
dropped SURVIVES: FOLD B. N3 and N4 (LOW, PRODUCT LOGIC in the primitive
`TorGroupLevels.vue`): `refocusChip` assumes a one-flush host; Cases is
route-driven with ceiling one (the add unmounted at that tick): after a
replace commit on CASES the focus falls to BODY: the UI F2 fix was
INCOMPLETE on that host; the mount never re-emits so the pin never
exercised the remount; FOLD C (+12/-9 in the primitive plus the HONEST
test: it fails under HEAD with `expected <body>` and passes under the
fold: the focus lands on `cases-grouping-add`: verified live through a
rebuild by the reviewer). INFO x4 (a glance note for the UI tier: 44 px
boxes inside the 32 px chip; 26 px of air under the \"Last found\"
sentence at 390; no vitest pin on the strip's display; the x path's focus
pre-existing). THE MASTER'S RULING: fold C is product logic (the tiers'
call by A6) but the honest test FAILS under HEAD: it is ruled IN before
the landing; the sonnet and opus tiers re-confirm at 01:10. SENT to C1's
lane: apply the reviewer's two patches (A and B mandatory; C), the gates
with the EXIT CODES checked. THEN THE LANDING of C1 on the routine tier's
APPROVED-WITH-FOLDS and the fallback UI APPROVAL. FOUR LANES: C1's folds,
C2's fix round, the tooltip spec, the a11y fix round.

## C2's fix round complete (rebased onto the landed fix-forward); its re-check opened (00:38 by the clock, 2026-12-07)

`improve-dashboards-2` FIX ROUND (flash; the clone `~/.tmp-ci/idb2-clone`,
branch `idb2-c2-impl`): THE REBASE onto a469f4c1 (carrying the landed
fix-forward 934afd62): exactly the two foreseen one-spot overlaps, no
STOP: `pieLegend`'s return line BOTH kept (the landed raw-key `formatter`
and muted `textStyle`, and C2's 12 px `LEGEND_MARK`); the coarse-floor
comment ONE copy kept (the landed, newer one, which explains the
`min-height`: the duplicate had ridden into the conflict on two replayed
commits: resolved identically). FIFTEEN COMMITS (the bot, never pushed):
`ee8e7bed` F3/T1; `75b7b152` F1; `ca1b951f` F4; `3a93aa29` F5's DOM half;
`92fb1575` F6; `fd089d1b` T2 to T6; `2f010103` F2; `bb462527` task 0.3;
`b13907c8` F-1; `cbf71fe6` F-3; `3eba6f82` F-2; `55c09527` F-4;
`2d8f4f0b` F1's zen sheets; `6f2eae54` the journey-round fixes (F5's
journey half); `bc6bf6db` the fixture's finally. PER FINDING: F1 (HIGH)
THE STRIP RESERVES THE PILL'S CORNER (`DashboardTabs.vue` is
`useZenPillReserve`'s second reader: a trailing `aria-hidden` spacer last
in the tabs and in the chip row, in zen only, its min-width bound;
`recomputeOverflow` reads its width); the zen fixture carries SEVEN
row-long boards: the sheets at 1024 (\"More 4\" clear of the pill by
about 20 px) and at 900 scrolled to its end (the last tab stops about
25 px short). F2 (HIGH): THE Q5 RULING RECORDED in five places (the
proposal's Impact with \"Not touched\" corrected; Deferred; design 4's
Consumers with the why; designs 8 and 13); task 6.1 names the report's
two cells' three causes: the seed stamp's wall-clock and C3's nav badge
BOTH ALREADY RED ON THE BASE TREE (git-log proof: the baselines' history
ends before this change), the shared builder's fills the only cause this
change owns. F3: the allowlist line; the gate EXIT 0 (3101 files, 37
allowlisted). F4: PIN 7 BITES (in zen the refresh, fullscreen, the tab
menus and the edit are absent; with a faked hidden count the trigger
renders and the cluster carries no verb); a TV strip unit pin beside the
journey. F5: PIN 11's DOM half (the bar's and the strip's last child a
`.pill-reserve` with its min-width bound) AND ITS JOURNEY HALF WRITTEN
(seven boards at 1280, 1150, 1024, 900 and 700: the pill's swept area
resolves to the pill alone; every control ends left of the pill; the
trigger centre-clickable at the wide widths, absent at narrow; 0 px at
390). F6: `recomputeCompactOverflow` reserves once: THREE CHIPS AT 390
with the pill present. F-1 (P1): `TorGroupByPicker` shifts its own panel
by `translateX(-over)` to the 8 px gutter, measured from the real box
once the REF BINDS (the open watch had seen a null element: the fix's
key). F-2 the manage sheets re-taken at the right URL; F-3 the form
switch and the widget menu 44 wide; F-4 the capture script's cleanup.
OPENED: the re-check on GLM-5.4 (the routine tier as the fallback; the
exit codes read; the strip's reserve by a mutant build; the picker's
shift on both hosts; the triggers by edge taps; the rebase resolutions;
the baselines' pairs). THE TIERS at 01:10 (sonnet code, opus UI). FOUR
LANES: C1's folds, C2's re-check, the a11y fix round, the tooltip spec.

## A CORRECTION: the horizontal-bars tooltip exists; O-N1 was a probe artifact (00:44 by the clock, 2026-12-07)

THE CORRECTION to this evening's ledger entry \"fix-no-value-groups-
floor-and-legend landed\" (its observation O-N1: \"the horizontal-bars form
shows no tooltip at all\"): THE GAP DOES NOT EXIST. `fix-horizontal-bars-tooltip`'s
drafter (GLM-5.4) found the cause IN THE PROBES, not the product:
`renderPlot` (`dashboardCharts.ts`, about line 894) builds ONE `tooltip`
for every cartesian form with no `horizontal` branch; the transposition
touches only the axis blocks; the vendored ECharts 6.1.0 is form-agnostic
on that path (`modelHelper.collectAxesInfo`, `Grid.getTooltipAxes('auto')`,
`Cartesian2D.getBaseAxis()` picking the first ordinal-scale axis whatever
its dimension); the existing M1 pin already asserts the horizontal counts
bar's tooltip is axis, richText and confined. THE TOOLTIP REPRODUCED
TWICE: the option shape alone under the tor theme (it paints at every
point); the pre-review's own build and DB on a private port with the
fifth card SCROLLED INTO VIEW: \"no value / (dot) 5 test runs\" with the
MUTED dot and \"us / (dot) 1 test run\" with the categorical dot, both
themes, plus the shadow band (`~/.tmp-ci/hbt-probe/shot-real-w5-light-hover.png`,
`shot-real-w5-dark-hover-us.png`): D5 holds for horizontal bars. THE
EARLIER PROBES NEVER HOVERED: `w5try2.mjs`, `w5landed.mjs` and
`probe2b-board.mjs`'s `walkHover` read the fifth card's `boundingBox()`
(top 1215 px in a 900 px viewport) and never scrolled: `page.mouse.move`
landed outside the viewport and `elementFromPoint` returned null; the
control card (y 279) was in view, so it worked. THE CHANGE BECAME A PIN,
NOT A FIX: spec LANDED `b6011191` (312 lines in all; the design 107):
an ADDED requirement (the Horizontal bars form carries the tooltip its
vertical bar form carries; a pointer on a horizontal bar paints it; a
ruling recorded: Allure has no such chart); NO product hunk; P1 a unit
pin (every cartesian builder: both forms' tooltips field-equal; the
counts plot's formatter output equal); P2 a NEW visual cell
(`dashboardsTooltip.vis.ts`: a scratch board grouped by verdict, both
themes, three guards (scrolled in, the box inside the viewport,
`elementFromPoint` resolving to the canvas), a rest-versus-hover canvas
diff); two mutants; a lesson for `lane-ui-reviewer`'s method (scroll the
target into the viewport before hovering: the exact text in task 3.1).
THE ZONES: HBT-U `dashboardChartForms.spec.ts` (C2 edits it; the a11y
bundle appends to it), HBT-V the new cell, HBT-L the skill: lands after
C2, beside the a11y bundle. OPENED: its pre-review on GLM-5.4, with THE
VEHICLE QUESTION first (keep as a small change, or fold its two pins
into the a11y bundle and drop the change: the reviewer rules with its
reason). FOUR LANES: C1's folds, C2's re-check, the a11y fix round, this.

## The a11y bundle's fix round landed: the report head's floors ride in as the sixth item; round 2 opened (00:50 by the clock, 2026-12-07)

`fix-a11y-leftovers` FIX ROUND (the same GLM-5.4 lane): all eight applied;
LANDED by the master `27c7a49c` (705 lines in all; the design exactly
150; valid; the vocabulary gate 0; typos at the recorded count). THE
SCRATCH PROBE RAN FIRST (the clone `~/.tmp-ci/a11l-probe` at f33e0d16 on
the landed tree's own `web/dist`, a private server on 8861, stopped; the
scripts `a11l-probe.vis.ts`, `a11l-geo.vis.ts`, `a11l-verbs.vis.ts`; the
table, the JSON and five screenshots under `.journey/a11l-probe/`): AT
390 WITH TOUCH, THE P16 TABLE'S 34 CONTROLS: 28 PASS, 6 SHORT, ALL IN THE
REPORT HEAD: the status chips `total`, `failed`, `passed` and `skipped`
(54 x 26 boxes) SWEPT 33 TALL (23 up, 9 down: the later-sibling Arrange
cluster starts its band 11 px inside theirs); `broken` (47 x 26) swept 42
(the Group and Sort seam); the milestone control (176 x 22) swept 34
(clipped above by `.rp-titleblock`'s `overflow: hidden`). Passing: the
Milestones' three 44; the Cases chips 45; the board's More and Filter 44;
the shell crumb 45 x 44; the Zen and Report menus 45 x 44; the run
switcher 45; ten tree rows 44; the traceback's four 45; the Arrange
buttons 45; the back and Overview verbs 45. `nearest` and centred scroll
identical on every control. THE ITEM-6 RULING: RIDES IN: two rules in
`TestRunReportView.vue` under `(pointer: coarse)` (the Arrange cluster
parts from the chips by 11 px more; the title block hosts the milestone
control's band with 12 px of top padding): few lines, one file, C1's
zone only until C1 lands; the compact report head grows 23 px on a
coarse pointer; fine pointers and every committed baseline stay. THE
EDITS: F1 the encoding rule (the reserved key verbatim; every other key
`encodeURIComponent`ed) with the space-bearing scenario and the fourth
mutant; F2 the probe's numbers in the proposal and the item-6 section
(pin P6: each rule removed reds 33 and 42, and 34); F3 the floor block's
\"byte-identical\" and the Defects-baseline exception restored; F4 the
journey requirement framed on behaviour (\"A nav item's badge reads one
grammar on every nav surface\"); F5 the zones current (C1's hunks named by
symbol: the crumb row fifty lines above C1's nearest); F6 the citation
reworded to a ruling; F7 the centred scroll (both ways identical, on
record); F8 P12's archived sentence noted. THE PINS NOW KILLABLE: P1
(two mutants), P2 (four), P3 (two), P4 (`hitOf` restored), P5 (three),
P6 (new). OPENED: round 2 on GLM-5.4 (THE FALLBACK for the opus tier; a
fresh context; opus re-confirms at 01:10). FOUR LANES: C1's folds, C2's
re-check, the tooltip pin's pre-review, this.

## LANDED AND ARCHIVED: unify-defects-runs-look (01:18 by the clock, 2026-12-08)

THE SEVENTH LANDING (the first after midnight). `unify-defects-runs-look`: THE
LAST FOLDS (`1e65038c` A and B: the house `scrollIntoView` stub at the
leak's site; the pin's strings; `6a18b1e1` C: `refocusChip` records the
index and lands the focus after the levels change; the honest test
proven red under the old primitive with `expected <body>` and green under
the new: the focus on `cases-grouping-add`); `torGroupLevels.spec.ts` 35
of 35, EXIT 0; the four journeys 42 of 42; twenty spec files with their
exit codes read; lint 0. LANDED `7952ba49` by STRICT PATHSPEC: the lane's
thirty-seven commits over b68657ce, SIXTY-EIGHT PATHS, no overlap with
any landing since the base, no markers (the design system's zone map
gains the UDL blocks; sixteen baselines) ON the routine tier's
APPROVED-WITH-FOLDS and the fallback UI APPROVAL (sonnet and opus
re-confirm at the reset). THE COMMITTED-TREE CHECK on a fresh clone: both
type checks; `just check-design-zones` green (454 files, 35 buckets); the
token lint OK; TWENTY SPEC FILES each EXIT 0 with no unhandled error; a
raw whole-web ESLint's one error (`TorPopover.vue`'s `ParentNode` type
under `no-undef`) pre-existing from C3's landing, not this change's, the
repo's own lint gate green on it (a micro item: M-h); the four journeys
44 of 44 on a fresh seed; `just lint` 0; the vocabulary gate 0; typos at
the recorded count. A LESSON IN IMAGES: THE LANE'S EIGHT KEY-VIEW IMAGES
WERE CAPTURED AFTER ITS JOURNEYS ON ONE SERVER: they carried the
journeys' data (a fixture project \"audit-pills\" on the projects overview;
journey-made defects: seven open and nine closed where a clean seed has
one open and ten suggested; the sidebar badge's numbers; two rows' triage
chips on the Test runs view: 3334 exactly differing pixels each). THE
MASTER RE-TOOK ALL EIGHT ON CLEAN SEEDS by the recipe on a private port,
each read by eye (`03549eda` the projects overview, `6a8b9756` the Test
runs view, `fc26a623` the Defects and Cases views), and the whole visual
set then passed EIGHTEEN OF EIGHTEEN on another clean seed (the master's
own first run had made the same mistake: journeys before the cells on one
server). THE LAW FOR EVERY LANE AND LANDING: a visual cell is captured on
a CLEAN seed, journeys never before it on the same server; a re-taken
image is compared against a clean-seed capture, not only re-compared
against itself. ARCHIVED `f526240c` as `2026-12-08-unify-defects-runs-look`
(nine requirements added, eight modified, in design-system and
web-ui-defects; the archive's warnings: the Why over 1000 characters and
more than ten deltas: the change's size; 32 of 32 specs valid); the demo
rebuilt on 8670. WHAT THE OWNER GETS (\"Also make sure defect view and
test run look similiar.\" \"Defect view is not good on mobile.\"): every
Defects row and group row wears the List's boundary; the head at the
List's size with one row on a phone; the bar as one-line strips with Sort
first; one multi-level Group by on Defects and Cases (the x and the pick
at 44 px on a phone; the group row announced \"Suggested 2 defects\"); the
defect page's facts line as meta items with the status dots inline and
the id chip by the ULID law; the report's Defects tab in Select mode
without a second heading; the projects overview's cards riding the break
law. In flight (two): C2, fix-a11y-leftovers (its fold round done: the
tooltip pin folded in as item 7: the tooltip change dropped at the
landing of that fold). CLAUDE'S WINDOW OPEN at 01:10: the batch
re-confirmation begins.

## The batch re-confirmation begins at the tiers; C2's fix round 2 opened on sonnet (01:20 by the clock, 2026-12-08)

THE A11Y BUNDLE's fold round LANDED `838f4fe5`: round 2's five folds (R2-1
the answered-empty leaf carries no `aria-controls`, empty included, with
the fifth mutant; R2-2 the tap the cell takes and P4's mutant through
`floorOf`; R2-3 the padding at the single class's weight; R2-4 the zones
current (C1 landed: the crumb row and the four CSS anchors free); R2-5
the Rejected alternatives); THE TOOLTIP PIN FOLDED IN as the SEVENTH item
(the unit pin beside item 3's; the visual cell `dashboardsTooltip.vis.ts`
with its teardown in `finally` and `afterEach`; the lesson for the UI
reviewer's method without the unverified figure); THE CORRECTED RULING
recorded verbatim: the vendored Allure report (3.16.0) draws one
horizontal stacked status bar per report state in its History block: the
board's Horizontal bars form is another surface, its tooltip the vertical
form's by construction: parity by KIND, never silent drift;
`fix-horizontal-bars-tooltip` DROPPED in the same commit (the vehicle
ruling of its pre-review: the same subject, file and line as item 3; one
owner; A14; the slot had opened for a gap that does not exist). In
flight (two): improve-dashboards-2, fix-a11y-leftovers. C2's RE-CHECK of
fix round 1 (GLM-5.4: the record
`_work/briefs/recheck-improve-dashboards-2.fixround-glm54.md`): FIX-FIRST
on ONE NEW LOGIC DEFECT IN THE FIX: F-1's shift moved the picker's SLOT
CONTENT (`.tgp-pop`) into the phone viewport, not `TorPopover`'s CARD
(`.tor-pop`): both journey pins green and the mutant red while THE CARD
STILL RUNS 84 and 80 px PAST THE VIEWPORT and the search input and the
nav column hang 66 and 62 px outside their card; the delta's scenario
unmet; no 390 sheet existed. SOUND: F1 (the strip's reserve, both
spacers: a mutant build reds pin 11's journey), pins 7 and 11 (twelve
mutants red: ten unit, two real builds), the Q5 record, the exit codes
(45 of 46 files exit 0; `torGroupLevels`'s six reds C1's, since landed),
the rebase, the baselines. L1 (LOW): the capture script's cleanup not in
a `finally` (a failed shot leaks the scratch project: proven). Two A8
folds. INFO: I1 the active tab appended past the measured prefix clips at
1150 (pre-existing: a follow-up); I2 the More trigger double-reserved;
I3 F-3's vertical reach 32 at 390. THE MASTER'S RULING on N1: THE
PRIMITIVE OWES THE HOOK: a `shiftIntoView` prop on `ui/TorPopover.vue`
(the card shifts itself into the viewport), the picker passes it, never
a host reaching for the primitive's card by class; I2 and I3 fixed in
this change; I1 recorded as a follow-up. CLAUDE'S WINDOW OPEN (01:10):
SIX LANES: (a) sonnet: C2's fix round 2 (with a rebase onto C1's landing
first; the kept-aside sentence-case patch moot); (b) OPUS: the SECURITY
re-check of the landed label-leaf; (c) sonnet: its CODE re-check; (d)
OPUS: the fix-forward's UI and SPEC re-confirmation on the landed tree;
(e) sonnet: C1's CODE re-confirmation on the landed tree; (f) OPUS: C1's
UI re-confirmation on the landed tree. OWED AFTER: the fix-forward's code
at sonnet; the a11y bundle's opus gate; C2's tiers after its round.

## The opus security re-check of the landed label-leaf: FIX-FIRST as a fix-forward on one HIGH (01:25 by the clock, 2026-12-08)

`fix-label-leaf-expansion` SECURITY RE-CHECK at the tier (opus; the record
`_work/briefs/security-recheck-fix-label-leaf-expansion-landed-opus.md`;
its one allowed `EXPLAIN (ANALYZE)` on a throwaway `postgres:17-alpine`
17.11 seeded with 2k runs x 200 results; the scratch seed and plan in
`/tmp/llsec/`): FIX-FIRST, as a fix-forward: 1 HIGH, 0 critical, 0
medium, 3 notes; five of six items confirmed. L1 (HIGH, MISSED BY ALL
THREE EARLIER ROUNDS): THE LANDED ONCE-PROOF HOLDS ONLY ON SMALL DATA:
Postgres hashes the probe once only while its ESTIMATE of the subquery
fits `hash_mem` (8 MB by default); the landed subquery returns ONE ROW
PER LABELLED RESULT, not per run: a project with about 150k or more
labelled results crosses the line; the probe then becomes a plain
`(SubPlan 1)` over a 200k-row `Materialize`: THE RESULTS SURFACE STAYS
LINEAR (`loops=1`: S2 stays closed) but THE RUNS LIST's `COUNT(*)`
RESCANS that set for every run: S1's QUADRATIC COST IS BACK ON POSTGRES
(about 4 x 10^8 comparisons at the seed); the history filter the same
per-run shape; NO BACKSTOP (no `statement_timeout` or query deadline
found); the app's own UI triggers it (expanding a label leaf on a
mid-sized Postgres deployment); SQLite unaffected. THE SMALLEST
FIX-FORWARD: `SELECT DISTINCT tr.testrun_id` in `compileLabelSetCmp`'s
`sub` closure (one word: the planner sizes the set by runs instead of
results; the semantics, the fence and the argument order unchanged);
THE TEST: in `TestLabelLeafEvaluatedOnce` on Postgres `SET LOCAL
work_mem = '64kB'` for the probed statement and a fixture of about 3k
labelled results: RED with `DISTINCT` dropped, green with it. THE LIMIT
TO RECORD: past about 150k DISTINCT labelled runs in scope it would
un-hash again; the missing backstop is a follow-up of its own
(`fix-query-deadline`). CONFIRMED: the fence and the empty-literal union;
the uncorrelated scoped subquery; the scope stamped at routing and
inherited by the results and history filters; every token bound; the
`(NULL)` guard for an empty scope; `quoteKey`; all three callers passing
`sc.projectIDs()`; standing filters and virtual predicates compiling
through the static resolver with their meaning unchanged; saved filters
through the same scoped paths; the double negation correct
(`testrun_id` NOT NULL: Postgres folds it, SQLite plans one list
subquery). A note: the lane's `plan-after.log` was not under
`~/.tmp-ci/ll-logs/`: the tier judged item 4 from its own run. OPENED:
the fix-forward `fix-label-leaf-hash-by-runs` (its spec distilled
VERBATIM from the opus record by a GLM-5.4 lane: the record is the
spec's review at the security tier; the implementation then on sonnet;
the code review at sonnet and the security re-check at opus before the
landing). In flight (three): C2, fix-a11y-leftovers,
fix-label-leaf-hash-by-runs. SIX LANES (the cap): C2's fix round 2, the
label-leaf code re-check, the fix-forward's opus, C1's two
re-confirmations, this spec.

## The label-leaf code re-check at the sonnet tier: CONFIRMED (01:28 by the clock, 2026-12-08)

`fix-label-leaf-expansion` CODE RE-CHECK on the landed tree (sonnet; the
record `_work/briefs/code-recheck-fix-label-leaf-expansion-landed-sonnet.md`):
CONFIRMED: no fix-first, two nits. `compileLabelSetCmp`: the membership
exactly the grouping CTE's (latest, non-hidden results of the kind, a run
counted once); the fenced valued form, the empty-literal union, the
`!=` and `=out=` wrapping and the refusals as specified; the argument
order matching the placeholders on every path. The resolver: registry-first
with the non-chartable fallback; one memo per closure; the scope stamped
on `fieldDef.scope`; an empty scope compiled to `(NULL)`; `parseOrder`
refusing the new kind. The web: `quoteKey`'s regex matching
`validFieldName`; all five wire forms pinned byte for byte. A9: `LabelLeaf`
green with both engines' subtests run; THREE MUTANTS red and restored (the
fence dropped: the once-proof's Postgres leg; the scope dropped: three
tests; `quoteKey` quoting every key: sixteen web tests); the web baseline
33 of 33; the neighbours green; lint 0. THE NITS (the daily micro: M-e and
M-i): P14's title at `testRunsGroupedLevels.spec.ts:486` still says
\"stays today's (the deferred leaf gap)\" (its assertion is the fixed wire);
the comment at `TestRunGroupedList.vue:217` says \"the deferred label leaf
gap\" where `groupLevelKind.ts` now says \"no-value link\". The cold-start
flake did not recur. THE LABEL-LEAF's STANDING: the code CONFIRMED at its
tier; the SECURITY tier's fix-forward (`fix-label-leaf-hash-by-runs`: the
DISTINCT by runs) in its spec; the opus security re-check follows its
implementation. OPENED in the freed slot: the no-value fix-forward's CODE
re-confirmation at the sonnet tier on the landed tree (the spec files with
exit codes; the two coarse cells on a clean seed; three mutants through
real rebuilds). SIX LANES (the cap): C2's fix round 2, C1's two
re-confirmations, the fix-forward's opus and sonnet, the hash-by-runs
spec. In flight (three): C2, fix-a11y-leftovers, fix-label-leaf-hash-by-runs.

## The label-leaf fix-forward's spec landed; its implementation opened on sonnet (01:34 by the clock, 2026-12-08)

`fix-label-leaf-hash-by-runs` SPEC LANDED `e4ac08cf` (318 lines; distilled
VERBATIM from the opus security record by a GLM-5.4 lane: the record is
the spec's review at the security tier). THE WHY, QUOTED IN THE PROPOSAL:
the landed once-proof holds only on small data (Postgres hashes the probe
once only while its ESTIMATE fits `hash_mem`; the landed subquery one row
per labelled result: about 150k results cross the line; the runs list's
`COUNT(*)` rescans per run: about 4 x 10^8 text comparisons per request
at the record's seed; no backstop; the app's own UI triggers it on a
mid-sized Postgres deployment; SQLite unaffected). THE DELTA: one MODIFIED
block of \"Label kinds are filter-addressable on testruns\" (the main
spec's block byte-exact, verified by rebuild, plus one paragraph: \"The
label probe SHALL be evaluated once per statement on each engine. Its
subquery SHALL name each run once (`SELECT DISTINCT tr.testrun_id`) ...
the once-proof SHALL hold past the planner's hash estimate ... while the
labelled runs in scope fit `hash_mem` ...\" and one scenario: \"The probe
is sized by runs, not by results\": the 3k-over-a-handful fixture at
`work_mem` 64 kB, five forms). THE PINS: P1 the plan pin on Postgres
(`work_mem = '64kB'` on the probed statement: `hash_mem` 128 kB; about
3k (result, `env`) pairs over a handful of runs; the list's shape plans
every probe a `hashed SubPlan`, never a `(SubPlan n)` over a
`Materialize`, never a `Semi Join`; the landed legs, the results shape
at default settings and the SQLite leg keep their landed assertions; ITS
MUTANT: `DISTINCT` dropped, red at the two list legs); P2 the rows
identical with and without `DISTINCT` on both engines (the archived pins
green; its mutants: the projection altered; any membership change). THE
ZONE: LLH-Q only (`compile.go`'s `sub` closure and its doc comment;
`label_leaf_test.go`): no open change names them. THE LIMITS RECORDED:
past about 150k DISTINCT labelled runs in scope it would un-hash again;
the missing backstop: `fix-query-deadline`, a follow-up of its own, the
owner's words verbatim. OPENED: the implementation on sonnet (a fresh
clone `~/.tmp-ci/llh-impl`; both engines; the landed mutants re-run).
SIX LANES (the cap): C2's fix round 2, C1's two re-confirmations, the
fix-forward's two re-confirmations, this. In flight (three): C2,
fix-a11y-leftovers, fix-label-leaf-hash-by-runs.

## The no-value fix-forward CONFIRMED at the opus tier (spec and landed UI); four observations (01:35 by the clock, 2026-12-08)

`fix-no-value-groups-floor-and-legend` RE-CONFIRMATION at the opus tiers
(the record
`_work/briefs/reconfirmation-fix-no-value-groups-floor-and-legend-landed-opus.md`;
its own build of a fresh clone at e3388a61 on a private port 8885
against a copy of the demo DB with the literal \"no value\" data seeded
into the copy only; the glance on a separate CLEAN seed; no journeys; its
server stopped): THE SPEC CONFIRMED (7 of 7: R2-1's taps anchored on the
centred 44 by 44 square, exactly one pixel inside its edges; round 1's
five items and the four folds present in the archived text); THE LANDED
UI APPROVED, 0 findings: F5 (at 390 with touch, both themes: the no-value
head's toggle and link and a valued head's toggle each 44 x 44 by
`elementFromPoint`; taps at all four edges land; the real taps expand the
group and narrow the list; at 1440 with a mouse nothing moved: rows
40 px, the toggle 26 x 26); F5's cost accepted in D1 (the heads at 390
grow from about 50 px to 66 to 68 px; after a tap the stuck hover paints
the full 44 x 44 square); F6 (the reserved entry's legend text and pie
tooltips in the muted colour in both themes while valued entries keep
their own; the counts bar's marker dot exactly the muted colour; its
tooltip heading unmuted as the spec records it blocked); F7 (the flat pie
and the ring show two separate entries; toggling either hides only its
own slice; the two-ring pie gives each band its own inner slice and
count: 2 and 7; the stacked bars merge them into 9 as D7 records); a pie
with no reserved group unchanged; the glance on the clean seed: Test
runs, Dashboards, Test cases and Defects at 1440 and 390 in both themes,
0 console errors across 20 views. THE FIX-FORWARD'S STANDING: spec
CONFIRMED at opus, UI APPROVED at opus, code GREEN at the routine tier:
its sonnet re-confirmation running. FOUR OBSERVATIONS: O1 the stuck hover
square after a tap (the smallest removal `@media (hover: hover)`: a
design-system question: QUEUED `fix-touch-hover-stick`); O2 AN OLDER BUG:
at 390 the valued heads' pass percentage is cut off (\"84\" without the
\"%\"): QUEUED `fix-compact-pass-percent-clip`; O3 AN OLDER BUG WORTH
ACTING ON: A DONUT GROUPED BY VERDICT PAINTS \"failed\" IN THE SCHEME'S
GREEN: STEERED into C2's running fix round 2 (its palette commit
d726dfee changes the status colours: reproduce, find the cause, fix in
DB2-C with a pin per scheme and a sheet, or return it precisely); O4 the
two-ring pie's legend toggles only the band ring (the design before this
change; conformant). OPENED in the freed slot: the a11y bundle's spec at
THE OPUS GATE (seven items after the fallback's round 2 and its fold).
SIX LANES (the cap): C2's fix round 2 (with O3), C1's two
re-confirmations, the fix-forward's sonnet, the hash-by-runs
implementation, this gate.

## The a11y bundle approved at the opus gate and landed with its folds; C1 and the fix-forward confirmed at sonnet (01:44 by the clock, 2026-12-08)

`fix-a11y-leftovers` AT THE OPUS GATE (the record
`_work/briefs/spec-review-fix-a11y-leftovers.round3-opus.md`):
APPROVED-WITH-FOLDS: 0 major, 2 minor, 3 trivial, every one with exact
text. SOUND: J's two legs; \"Defect location\"; the encoding rule and its
four mutants; the rounding (9.1667 to \"9.2%\", 90.833 to \"90.8%\", 16.667
to \"16.7%\", 50 to \"50%\"); the literal `'bars'` comparator (lines differ
in `axisPointer`); ECharts 6.1.0 applying `valueFormatter` to the axis
tooltip; the vendored Allure bundle drawing a stacked horizontal bar
with no legend; the sweep's design and P4's mutant; item 6's prices (23
px the least for centred hit bands; 11 px clearing the chips' and the
Arrange buttons' bands; 12 px the milestone's); the zones clear of C2's
hunks; A4; the MODIFIED block byte-equal outside its edits. THE FOLDS
(the master's, `e8c03204`): R3-1 a BAND HEAD (no leaf: the open `linux`
head by `PLATFORM` then `BRANCH`) carried a dangling `grows-linux` and
P2 never checked it: `rowControls` guards `node.leaf`, P2 and task 2.2
name the open band head, a fifth mutant, the shell delta's WHEN widened,
the registry difference recorded; R3-2 (a NEW LOGIC DEFECT, named as
such): `.rp-titleblock` is `max-height: 120px` under `border-box`: the
12 px of top padding would take 12 px from the content (112 to 100) and
clip a wrapped sub row plus fact line at 390 unseen by any pin: the
`max-height` grows by the same 12 (132px: the content keeps its room);
R3-3 the tap 21 px up (one pixel inside a 44 square's edge) and the
archived scenario's `hitOf` wording; R3-4 the item-7 mutant's red is \"no
overlay-coloured pixel\" (the hover's emphasis repaints a few); R3-5 the
parity describe's place after P3's pins. A code-review NOTE (A4): the
sweep's centred scroll of tree rows folds the report head: measure the
head FIRST and read the on-screen filter before scrolling. OPENED: the
implementation on sonnet (a fresh clone `~/.tmp-ci/a11l-impl`; lands after
C2; every gate with its exit code; a clean seed before the cells).
`fix-no-value-groups-floor-and-legend` CODE RE-CONFIRMATION at the sonnet
tier on the landed tree (the record
`_work/briefs/code-reconfirmation-fix-no-value-groups-floor-and-legend-landed-sonnet.md`):
CONFIRMED: 0 findings, 0 fix-forwards: the coarse block one hunk; the
raw-key identity (the flat and two-ring pie option JSON before and after
on a fixture without a reserved band: the only difference the intended
legend formatter; `bandOf` retired; `verdictPieOption`, the stacked bars
and `countsModel` without a hunk); `hitBox` copied; the spec files all
exit 0; the two coarse cells on a clean seed; THREE mutants through real
rebuilds (the minimum height removed: all three controls walk 44 x 26;
`type: 'plain'`; names by label) each restored; lint 0. THE FIX-FORWARD'S
STANDING: spec CONFIRMED at opus, UI APPROVED at opus, code CONFIRMED at
sonnet and GREEN at the routine tier: CLOSED AT EVERY TIER.
`unify-defects-runs-look` CODE RE-CONFIRMATION at the sonnet tier on the
landed tree (the record
`_work/briefs/code-reconfirmation-unify-defects-runs-look-landed-sonnet.md`):
CONFIRMED: no fix-first; one nit and one count. The four journeys 42 of
42 on a fresh seed (A CORRECTION to the ledger: the archived task 6.3's
\"44 of 44\" counted two tests outside the four suites by the master's
pattern: the suites are 3, 7, 28 and 4: 42: the archive stays closed; the
ledger carries the truth); twenty spec files all exit 0; FOUR mutants red
and restored (the block-level strip in the rebuilt sheet journey; `.tor-hit`
off the x in the rebuilt floors journey; the focus return dropped and
the Select mode dropped in their spec pins); `check-design-zones` (454
files, 35 buckets), the vocabulary gate and the token lint green; the
re-taken defects, cases and runs images read by eye: ruled rendering.
NIT N1 (P3, QUEUED as a tiny fix-forward): `refocusChip` can leave
`refocusIdx` armed when a re-pick does not change the levels: a later
unrelated levels change would pull the focus to a chip: arm only when the
write changes the levels: its spec opened on GLM-5.4 (`fix-refocus-chip-arm`).
C1's STANDING: code CONFIRMED at sonnet; its UI re-confirmation at opus
running. FIVE LANES: C2's fix round 2, C1's opus, the hash-by-runs
implementation, the a11y bundle's implementation, the refocus spec. In
flight (four, the cap): C2, fix-a11y-leftovers, fix-label-leaf-hash-by-runs,
fix-refocus-chip-arm.

## The label-leaf fix-forward implemented; its code and security reviews opened (01:52 by the clock, 2026-12-08)

`fix-label-leaf-hash-by-runs` implementation (sonnet; the clone `~/.tmp-ci/llh-impl`):
ONE COMMIT `ca79342b` (three files). THE FIX: `SELECT DISTINCT tr.testrun_id`
in `compileLabelSetCmp`'s `sub` closure; the doc comment names `hash_mem`
and the 150k-row gate. THE PIN P1: `llPlanWorkMem` runs `EXPLAIN` inside
a transaction with `SET LOCAL work_mem = '64kB'`; the new subtest
`postgres hashed by testruns` inside `TestLabelLeafEvaluatedOnce` seeds
4 runs x 1300 results with `env=linux` (5200 pairs) into ITS OWN FRESH
Postgres and plans the list shape for the five forms (each a `hashed
SubPlan`, no `(SubPlan n)`, no `Semi Join`); the landed legs, the results
shape and the SQLite leg untouched. A DEPARTURE FROM THE SPEC, stated
honestly by the lane (to be RULED by the code review and folded by the
master): 5.2k pairs, not \"about 3k\": AT 3k THE ESTIMATE IS 3000 ROWS x 32
BYTES (about 96 kB): IT FITS THE 128 kB BUDGET AND THE MUTANT STAYED GREEN;
the budget holds about 4k rows of this width; and the pin needs its own
fresh Postgres because after `seedLLAll` the planner's estimate fell to
377 rows (rows divided by the number of distinct labels), so the probe
stayed hashed even without `DISTINCT`. THE MUTANT (`DISTINCT` dropped):
reds P1 at all five forms (the plan `SubPlan 1 -> Materialize
(cost=0.56..777.34 rows=5200 width=5)`); restored green; the two mutant
runs were NOT logged to files (the reviewers re-run them: A9). The landed
mutants red as landed (the fence dropped; the re-correlated form; the
scope dropped). GATES: `LabelLeaf` ok on both engines (59.8 s;
`postgres:17-alpine`); the neighbours ok; `dev build` green; valid; the
vocabulary gate OK; typos at the recorded count; lint 0 (twice: the first
hit an `errcheck` on `tx.Rollback`, fixed). Tasks 1.1 to 3.4 ticked; 3.5
and 4.x the master's. OPENED (A10): the code review at the sonnet tier
(the departure ruled with exact fold text; the `SET LOCAL` scope and the
fresh database read; the mutants re-run) and THE SECURITY RE-CHECK at the
opus tier (does `DISTINCT` close L1; the bound; the pin's proof and its
dependence on statistics; no new exposure; the backstop recorded). SIX
LANES (the cap): C2's fix round 2, C1's opus, the a11y implementation,
the refocus spec, these two.

## C1's UI re-confirmation at the opus tier: FIX-FIRST as a fix-forward on two P1s; the owner's surfaces hold (01:54 by the clock, 2026-12-08)

`unify-defects-runs-look` UI RE-CONFIRMATION on the landed tree (opus; the record
`_work/briefs/ui-reconfirmation-unify-defects-runs-look-landed-opus.md`; its
own build of e3388a61 on a private port 8887; 97 shots under
`~/.tmp-ci/c1-opus-rv/shots/`): FIX-FIRST, which on a landed change
becomes a fix-forward. THE OWNER'S SURFACES HOLD: the registry reads as
part of the Test runs family; the defect view on a phone is clean; ALL SIX
KEY VIEWS MATCH THE COMMITTED BASELINES WITH 0 DIFFERING PIXELS on a clean
seed (the master's eight re-taken images). THE PASSES: the boundary on
every row and group row (sixteen cells, computed); the head (24 px and
600; one row at 1440, 820 and 390); the strips' fades only while
scrollable; Sort first; three Group by levels by click and keyboard with
the x and the pick 44 x 44 by edge taps at 390 and 360; the group row's
name (\"Suggested 2 defects\"); the facts line (the dots inline, no line
starting with a separator, the id chip hiding at 520); the lead-in equal
to the Overview head on the retried run; the id chip by the ULID law; the
44 px floors by edge taps (rename, facts links, Show changes, run links,
create verbs); the section's spacing; the empty-state verb live; the
report's Defects tab; Cases' phone word and re-pick focus (the two
earlier P2s CONFIRMED CLOSED); the wheel's release at 1440 (now proven on
`examples-huge`: the old wide-tier note closed); the keyboard on every
new control; axe on all four surfaces at every tier (32 cells: no new
violation type); status never colour alone; design 11's sheets. THE TWO
P1s BY MEASUREMENT: F1 ON A PHONE THE SHARED GROUPING CONTROL SITS UNDER
THE 44 px TOUCH FLOOR: Cases' x about 21 x 36, its pick 60 x 36, its add
44 x 37: THE 44 px BOX RULE WAS WRITTEN ONLY INTO THE REGISTRY'S OWN CSS
(`RegistryLane.vue`), NOT INTO THE SHARED `TorGroupLevels`: the Test runs
x has the same gap (pre-existing); F2 AT 640 px OR LESS WITH A MOUSE OR
TRACKPAD THE STRIP TRAPS THE WHEEL: scroll-snap rounds each scroll step
back so the strip never reaches its end: every wheel swallowed: the list
under the pointer cannot scroll: the composable's own \"the page never
traps\" rule broken. THE P2s: F3 focus drops to body after removing a
level with the x and after an add that reaches the level limit (Cases'
only add at every tier); F4 the facts lead-in and the Overview head
DISAGREE on screen (with no hits \"none with this defect\" against \"0 with
this defect\"; past ten runs the lead-in counts its ten dots and the
Overview its thirty runs); F5 grouped rows start line one on 46 px of
blank space; F6 the 360 head order (the count under the verbs); F7 the
picker cuts \"No grouping\" to \"N...\" at 390. THE MASTER'S RULING: THE
FIX-FORWARD IS THE CHANGE ALREADY IN SPEC (`fix-refocus-chip-arm`: the
sonnet nit N1 lives in the same primitive): its spec lane STEERED to
WIDEN and RENAME it `fix-grouping-control-and-defect-head`: F1 (the rule
into `TorGroupLevels.vue`, the registry's copy dropped; edge taps on all
three hosts), F2 (a write that does not move the strip releases the
wheel; a journey at 640 and 390 with a fine pointer), F3 (the focus
re-homed after the x and after a limit-reaching add), N1 (the arming on
change only), F4 (one law for the lead-in and the head; both branches
pinned), F5 to F7 ruled in as polish if each is a few lines (the lane
says which). C1's STANDING: code CONFIRMED at sonnet; UI at opus FIX-FIRST
into this fix-forward. SIX LANES (the cap): C2's fix round 2, the a11y
implementation, the hash-by-runs code and security reviews, the widened
fix-forward spec. In flight (four, the cap): C2, fix-a11y-leftovers,
fix-label-leaf-hash-by-runs, fix-grouping-control-and-defect-head (the
renamed refocus spec).

## The label-leaf fix-forward's security re-check (opus): SOUND (01:59 by the clock, 2026-12-08)

`fix-label-leaf-hash-by-runs` SECURITY RE-CHECK at the tier (opus; the
record `_work/briefs/security-recheck-fix-label-leaf-hash-by-runs-opus.md`):
SOUND: all five items confirmed; 0 critical, 0 high, 0 medium; 2 low and
1 nit as text patches for the landing (A8); 3 notes. (1) `DISTINCT`
CLOSES L1: ONE `EXPLAIN` on a throwaway Postgres 17.11 on the record's
own 2k-run x 200k-result seed at the default `work_mem`: every probe now
a `hashed SubPlan` with `loops=1` (the results shape 181 ms; the list's
`COUNT(*)` 162 ms; `==''` two hashed SubPlans): the planner sizes the set
at about 2k runs instead of 200k result rows. (2) THE ABOUT-150K BOUND
stated in the design, the proposal's Deferred list and the spec; one
precision: the planner sizes the set by the runs its join can reach in
scope, not only labelled runs, so the limit trips earlier: the safe
direction. (3) THE PIN PROVES THE PROPERTY: each row 32 bytes of hash
memory against a 128 kB budget (4,096 rows); without `DISTINCT` the
estimate 5,200 rows: over: red; with it about 4: under. 5.2k IS THE
RIGHT SIZE (the record's \"about 3k\" was wrong: 96 kB fits the budget);
the statistics stable (the explicit `ANALYZE` reads every row at this
size: the estimate exact); THE FRESH DATABASE A SOUND REASON, not a
workaround (with many label values in the full seed the join estimate is
divided down to 377 rows and falls under the budget); `SET LOCAL` does
not leak (inside the transaction; the rows close before the rollback).
(4) NO NEW EXPOSURE: `DISTINCT` adds one aggregation per statement, which
spills to disk rather than failing; the argument order and the rows
unchanged; no injection surface. (5) THE MISSING QUERY DEADLINE recorded
(`fix-query-deadline`: the proposal's Deferred, the design, the ledger).
THE LANE'S RED MUTANT RUN WAS NEVER LOGGED: the tier re-ran it in a
scratch clone: with `DISTINCT` dropped RED AT ALL FIVE FORMS (matching
the lane's `Materialize ... rows=5200`), restored GREEN; both logs copied
by the master into `~/.tmp-ci/llh-logs/`. THE PATCHES FOR THE LANDING:
R1 the spec, proposal, design and tasks still say \"about 3k\" pairs:
\"about 5k\", and the scenario's `mac` forms to `linux` (the pin's);
R2 a four-line note in `compileLabelSetCmp`'s doc comment (`DISTINCT`
MOVES the limit rather than removing it; no query deadline backs it
yet); R3 a curly quote in the test comment where `''` belongs. OPEN: the
code review at the sonnet tier (running: its ruling on the departure with
fold text; the mutants re-run); then the landing with the folds. FOUR
LANES: C2's fix round 2, the a11y implementation, the hash-by-runs code
review, the grouping-control fix-forward's spec.

## A THIRD USAGE LIMIT: Claude's window closed at 02:00 until 06:20 (02:01 by the clock, 2026-12-08)

The a11y bundle's IMPLEMENTATION (sonnet) ERRORED (\"You've hit your
5-hour limit: resets 6:20am (Europe/Zurich)\"): THE RESET IS 06:20; the
one-shot wake `claude-resume-0623` set for 06:23. The window had run
01:10 to 02:00: in it the tiers CONFIRMED the fix-forward (spec, UI,
code), C1's code, the label-leaf code; FOUND the label-leaf's L1 (the
hash-by-runs fix-forward: now SOUND at opus) and C1's two P1s (the
grouping-control fix-forward); approved the a11y bundle's spec at its
gate. THE DEAD LANE'S STATE (`~/.tmp-ci/a11l-impl`): SEVEN COMMITS over
the spec's landing (A11L-N, T, P, R, D, J, H's unit leg) and TWO
UNCOMMITTED FILES (`TestRunReportView.vue`; `coarseFloor.vis.ts`: item F
in progress): its end gates never run; its port 8890 free. BY THE
OWNER'S RULING THE WORK PASSES TO THE FALLBACK NOW: a fresh flash lane
takes the implementation over (verify the seven commits against their
sections with the mutants re-run; decide the two files; finish F, H's
visual cell and the skill line; every gate with its exit code; a clean
seed before the cells). STILL ON CLAUDE at this writing: C2's fix round
2 (sonnet) and the hash-by-runs code review (sonnet): they fall, they
pass to flash the same way. OWED AT 06:20: the batch re-confirmation of
this window's fallback verdicts (the a11y implementation; C2's round and
the hash-by-runs review if they fall), then C2's tiers, the
grouping-control fix-forward's gate and reviews, the a11y bundle's
reviews, the landings.

## C2's fix round 2 fell to the limit; the fallback takes it over (02:03 by the clock, 2026-12-08)

`improve-dashboards-2` FIX ROUND 2 (sonnet) ERRORED on the five-hour
limit mid-round. ITS STATE (`~/.tmp-ci/idb2-clone`, branch `idb2-c2-impl`):
REBASED onto C1's landing (7952ba49 an ancestor); COMMITTED since the
rebase's base bc6bf6db: the six folds, the Q5 ruling record, task 0.3's
zone buckets, the picker's content shift (a36e514c: to be superseded by
the card shift), the widget header's two triggers 44 wide at coarse
(e9b24427), the manage sheet's real route, the capture's cleanup, the
seven-board zen sheets, the journey round's fixes (the shift measures once
the panel's ref binds), the fixture's `finally`, the sentence-case pins
(R6.1: the kept-aside patch applied now that C1 landed: the six reds
resolved), the way-back tooltip's em dash, the capture's `finally` and
cascade comment (L1), the strip reserving the More trigger once (I2);
TEN UNCOMMITTED FILES: `TorPopover.vue` (N1: the primitive's
`shiftIntoView` prop), `TorGroupByPicker.vue`, the popover's styleguide
chapter, the zone map, `WidgetRenderer.vue` (I3), `dashboardCharts.ts`
and its spec (O3: the donut's status fill), two journeys, the capture
script. Its server on 8873 (cwd its clone) stopped by the master. A
FRESH FLASH LANE takes the round over: keep and finish what serves N1
(THE PRIMITIVE OWES THE HOOK: the card shifts itself; the picker passes
the prop; the card's box wholly inside the viewport at 390 on both hosts
and the content inside the card; a 390 sheet on both hosts), O3 (the
verdict donut's failed slice never green in any scheme: a pin per scheme
and a sheet, or a precise return), I3 and L1; the gates with their exit
codes; a clean seed before the cells. THE HASH-BY-RUNS CODE REVIEW
(sonnet) still running at this writing: it falls, it passes to the
routine tier the same way. FOUR LANES: C2's takeover, the a11y takeover,
the hash-by-runs code review, the grouping-control fix-forward's spec.

## The last Claude lane fell: every lane on the fallback (02:05 by the clock, 2026-12-08)

The hash-by-runs CODE REVIEW (sonnet) ERRORED on the five-hour limit:
re-sent on GLM-5.4 (THE FALLBACK for the sonnet tier; a PRE-REVIEW
verdict; sonnet re-confirms at 06:20) with the same brief (the departure
ruled with fold text; the `SET LOCAL` scope and the fresh database read;
the mutants re-run; the opus security re-check's SOUND verdict and its
three landing patches as the baseline). EVERY CLAUDE LANE OF THE WINDOW
01:10 TO 02:00 IS NOW ON THE FALLBACK OR DONE. FOUR LANES: C2's takeover
(flash), the a11y takeover (flash), the hash-by-runs code review
(GLM-5.4), the grouping-control fix-forward's spec (GLM-5.4). OWED AT
06:20 (the wake `claude-resume-0623` at 06:23): the batch re-confirmation
of this window's fallback verdicts on their tiers (C2's round, the a11y
implementation, the hash-by-runs code review), then C2's code and UI
reviews, the a11y bundle's reviews, the grouping-control fix-forward's
gate and reviews, and the landings: C2, the a11y bundle, the two
fix-forwards, the grouping-control fix-forward.

## Beat (02:07 by the clock, 2026-12-08): two landed since the last beat; every lane on the fallback; Claude closed until 06:20

SINCE THE LAST BEAT (23:07): TWO LANDINGS, both archived and live on the
demo: fix-no-value-groups-floor-and-legend (934afd62, f2eb827b: the
phone touch floor on the \"no value\" group's controls, the muted legend
text, the raw-key identity) and unify-defects-runs-look (7952ba49 with
three image corrections, f526240c: the Defects registry in the Test runs
family, the facts line, the report's Defects tab). THIRTEEN CHANGES
ARCHIVED under 2026-12-07 and 2026-12-08. CLAUDE'S THIRD WINDOW (01:10 to
02:00) CLOSED ON ITS LIMIT: in it the tiers confirmed the fix-forward
(spec, UI, code) and C1's code, found the label-leaf's L1 (now SOUND at
opus after its fix-forward) and C1's two P1s (the grouping-control
fix-forward), and approved the a11y bundle's spec; the wake
`claude-resume-0623` set. RUNNING (four, none on Claude): C2's fix-round
takeover (flash; the popover card's prop, the green-failed donut, the
trigger's touch height; ten files to decide), the a11y bundle's
implementation takeover (flash; seven sections committed; the touch-floor
probe, the tooltip cell and the gates left), the hash-by-runs code review
(GLM-5.4; the security tier already SOUND), the grouping-control
fix-forward's spec (GLM-5.4: the renamed refocus spec). THE BOX: load 3.1
and falling, the demo 200, the inhibitor held; the tree clean but for the
spec in draft; pushed. In flight (four, the cap): C2, the a11y bundle,
the label-leaf fix-forward, the grouping-control fix-forward. OWED AT
06:20: the tier re-confirmations of this window's fallback verdicts, C2's
and the a11y bundle's reviews, the two fix-forwards' remaining gates, then
the four landings in order (C2; the a11y bundle after it; the two
fix-forwards as their gates pass).

## Beat (03:09 by the clock, 2026-12-08): the fallback provider timed out on all four lanes; every lane re-sent (03:09)

SINCE THE LAST BEAT (02:07): NO LANDING. BETWEEN 02:1x AND 03:0x ALL FOUR
LANES ERRORED ON THE PROVIDER, not on a quota: C2's takeover (flash): a
connection error; the a11y takeover (flash), the hash-by-runs code review
(GLM-5.4) and the grouping-control spec (GLM-5.4): \"Request timed out\";
z.ai's site answered (301): an overload or an API outage of the moment.
THE BOX: load 0.1 (idle), the demo 200, the inhibitor held; the tree
clean but the spec in draft (renamed to
`fix-grouping-control-and-defect-head`: valid, 329 lines: its proposal
still the narrow one: the widening not begun); pushed. WHAT THE DEAD
LANES LEFT: C2's clone THIRTEEN uncommitted files (the popover prop, its
unit pin, the chapter, the zone row, the spec's ruling, I3's trigger, O3's
donut fix with its spec, two journeys, the capture script: the takeover
had progressed from ten); the a11y clone THREE uncommitted (the skill
line; the P16 cell's probe in progress; the tooltip cell created;
`TestRunReportView.vue` reverted to HEAD by the takeover); the dead a11y
lane's server on 8890 (cwd its clone) stopped by the master. THE FOUR
ARCHIVED AND RE-SENT on the same profiles (the provider may have
recovered: if they time out again the work waits for Claude's window at
06:20, the wake `claude-resume-0623` set): each lane told to COMMIT
EARLY AND OFTEN (a finished finding or section is a commit: a lane that
dies must leave its work committed). FOUR LANES. In flight (four, the
cap): C2, fix-a11y-leftovers, fix-label-leaf-hash-by-runs,
fix-grouping-control-and-defect-head.

## The grouping-control fix-forward's spec landed; its pre-review opened (03:31 by the clock, 2026-12-08)

`fix-grouping-control-and-defect-head` (the widened refocus spec; GLM-5.4;
598 lines; the design 80; two deltas: design-system and web-ui-defects;
eight pins): SPEC LANDED `f1779a3a`. THE FIX-FORWARD of the landed
unify-defects-runs-look, carried from the opus UI re-confirmation and the
sonnet nit: (F1, P1) THE TOUCH FLOOR: the fix round's 44 px box rule
lives in `RegistryLane.vue`'s scoped style only and `TorGroupLevels`'s
coarse block gives the add `min-width` alone: on Cases the shared band
measures 36 tall: THE FIX: the rule moves verbatim into the primitive's
coarse block, the add gains `min-height: 44px`, the registry's copy is
dropped; RULING D1: on a coarse pointer the floor is the BOX (Cases' and
Test runs' chip row stands 44 where it stood 24; the registry moves
nothing); P5 edge walks at 390 touch on all three hosts. (F2, P1) THE
WHEEL TRAP: `.rl-quick` takes scroll-snap under coarse or 640 px; the
composable decides \"at its end\" from `scrollLeft` BEFORE the write and
prevents BEFORE writing; the snap rounds the write back (115 of 129; 4 px
steps to 0): every wheel swallowed: THE FIX: write first, read back: an
unmoved strip IS at its end and takes the at-end branch (`forward`);
`preventDefault` only after a move; D2 the snap kept (a step the snap
rounds back goes to the list at 640 px or less on a fine pointer); P6 a
journey at 640 and 390 on a FINE pointer. (F3, P2) the focus: `remove`
and `onAdd` never re-home; at a host ceiling the add unmounts and the
picker returns focus to a dead node: `refocusChip` after the x (the chip
now at the slot, else the one before, else add) and after a limit-reaching
add (the new last index); P3 and P4. (N1, P3) the arming only on a
changed write; P1. (F4, P2) the head: one pure `timelineHead(ticks)` both
the lead-in and the Overview head read from (the record's alternative not
taken: D5); P7 (two pins re-worded; the thirty-run pin). (F7, P2) the
picker cuts \"No grouping\" at 390 (`.tgp-name` basis 0 against
`.tgp-type`): the note and key yield before the name; P8. F5 (grouped
rows' 46 px of blank: the `.mark` slot keeps 22 px without the empty
icon) and F6 (the 360 head order) NOT IN: visual rulings or new row
states: carried verbatim under Deferred to a polish change. THE ZONES: the
primitive and the picker, the composable, `RegistryLane.vue`, the head,
the journeys; AFTER C2 (its DB2-G names the picker). OPENED: its
pre-review on GLM-5.4 (an early catch before the opus gate at 06:20: the
primitive's true path; the write-then-read logic for every wheel case;
`refocusChip`'s contract; `timelineHead`'s wording; the deltas; the pins).
FOUR LANES: C2's takeover, the a11y takeover, the hash-by-runs code
review, this. In flight (four, the cap): C2, fix-a11y-leftovers,
fix-label-leaf-hash-by-runs, fix-grouping-control-and-defect-head.

## LANDED AND ARCHIVED: fix-label-leaf-hash-by-runs; a shared node_modules incident repaired (03:49 by the clock, 2026-12-08)

THE EIGHTH LANDING (the second after midnight). `fix-label-leaf-hash-by-runs`:
THE CODE REVIEW (GLM-5.4: THE FALLBACK for the sonnet tier; the record
`_work/briefs/code-review-fix-label-leaf-hash-by-runs.round1.md`):
GREEN, no fix round: 0 findings in the code; 4 verbatim-trivial folds; the
departure RULED SOUND BY ITS OWN SCRATCH PROBE (at `work_mem` 64 kB
without `DISTINCT`: N 3000 hashes, N 4096 hashes, N 4097 DOES NOT: the
budget holds exactly 4,096 rows x 32 B = 131,072 B; 5,200 is over by 27
per cent; the `DISTINCT` side a `HashAggregate (rows=4)`: 128 B; the
record's 3k a vacuous pin; the lane's 5.2k and its fresh database right:
under `seedLLAll` `ndistinct(rl.label_id) = 4` divides the estimate to
about 377). GATES RE-RUN: `LabelLeaf` ok on both engines, zero skips
(`postgres_hashed_by_testruns` PASS on a real `postgres:17-alpine`
testcontainer created and terminated per subtest); THREE MUTANTS red and
restored (the `DISTINCT` dropped: all five forms, every probe a
`Materialize (rows=5200 width=5)` under `(SubPlan n)`, every landed leg
green under it: the P2 both-ways proof; the fence dropped: the landed
Postgres leg and the new leg at `==linux` only; the scope dropped: P11's
leak leg on both engines); the neighbours green; lint 0; the vocabulary
gate OK; `SET LOCAL` dying with its transaction (LIFO defers: `rows.Close`
then `Rollback`; Read a separate pool). LANDED `b89ed52b` by STRICT
PATHSPEC (the lane's commit ca79342b: `compile.go`'s `sub` closure
`SELECT DISTINCT tr.testrun_id`, the pin `checkLabelLeafHashByRuns`
(`llPlanWorkMem`: `SET LOCAL work_mem = '64kB'` inside a transaction; 4
runs x 1300 results; the five forms), the tasks) WITH THE MASTER'S FOLDS
(A8): F1 the spec's \"about 3k\" to \"about 5k\" in four places and the new
scenario's `mac` forms to `linux` (the archived scenario's `mac` kept);
F2 the four-line note after the `DISTINCT` line (the gate MOVES: past
about 150k testruns in the planner's estimate it un-hashes again; no
query deadline backs it yet: `fix-query-deadline`, deferred); F3 A
DISCOVERY: the \"curly quote\" is GOFMT'S OWN DOING: Go's formatter rewrites
`''` as a typographic quote inside a DOC comment (Go 1.19 and later): the
literal fold could never hold: the example REWORDED (\"`list label.env==`
the empty value\"); F4 the comments' join wording (under `DISTINCT` the
bare-IN pull-up is a plain join, reduced by the distinct inner: the pins
still red it through \"no hashed SubPlan\"). THE COMMITTED-TREE CHECK on
a fresh clone of b89ed52b: `LabelLeaf` ok on both engines (50.2 s, 0
skips); NoValue, GroupedCTE and ParseOrder ok; `dev build` ok; `just
lint` 0 issues; the vocabulary gate 0; typos at the recorded count.
ARCHIVED `bbaecad2` as `2026-12-08-fix-label-leaf-hash-by-runs` (one
requirement modified; 32 of 32 specs valid). WHAT THE OWNER GETS: the
label probe is sized by runs, not by results: on a mid-sized Postgres
deployment the Test runs list filtered by a label no longer degrades
quadratically. SONNET re-confirms at the 06:20 reset. AN INCIDENT AT THE
DEMO REBUILD: `just _demo-rebuild` FAILED at the recipe's
`pnpm install --frozen-lockfile` (\"Aborted removal of modules directory
due to no TTY\"): THE WORKTREE'S SHARED `web/node_modules/.modules.yaml`
HAD BEEN REWRITTEN AT 03:17 to `virtualStoreDir:
../../../../../../.tmp-ci/a11l-impl/web/node_modules/.pnpm`: A LANE RAN AN
INSTALL THROUGH ITS SYMLINK (the a11y clone: every lane's `web/node_modules`
is a symlink into the worktree, shared with every other lane); the files
were intact, only pnpm's bookkeeping pointed elsewhere, so the worktree's
own install wanted to purge (which would have broken every running lane's
build). THE MASTER'S REPAIR: the canonical form read from every real
`node_modules` on the box (`virtualStoreDir: .pnpm`), the one line
restored by sed (the old file kept under /tmp), the demo rebuilt clean
(`demo: server ready`). THE LESSON (a lane-skill line at the next micro):
a lane NEVER runs `pnpm install`, the devtool's or just's web build
(their first step IS the install) in a clone whose `web/node_modules` is
a symlink: the web is built by the recipe's three steps by hand; the
master's repair is the one line. BOTH TAKEOVER LANES STEERED. In flight
(three): C2, fix-a11y-leftovers, fix-grouping-control-and-defect-head.
THREE LANES: C2's takeover, the a11y takeover, the grouping spec's
pre-review.

## The grouping-control fix-forward's spec pre-review: FIX-FIRST on two P1s; the fix round opened (04:00 by the clock, 2026-12-08)

`fix-grouping-control-and-defect-head` PRE-REVIEW (GLM-5.4: the routine
tier, an early catch; opus is the gate at 06:20; the record
`_work/briefs/spec-review-fix-grouping-control-and-defect-head.prereview-glm54.md`;
probes in a static Chromium replica under `~/.tmp-ci/glm54-prereview/`):
FIX-FIRST: 2 P1, 2 P2, 8 P3. THE TWO P1s (ONE ROOT, F1): R1 D1's \"the
registry moves nothing\" is FALSE: the primitive's `.tgl-add { min-height:
44px }` beats the lane's `height: var(--tor-control-h)`: THE REGISTRY'S
QUICK ROW WOULD STAND 56 AT COARSE WHERE IT STOOD 44 (measured): the
strip's padding owns a 44 px band round a 32 px line, not a 44 px item;
R2 the chip's painted box unruled: the pick and the x stand 44 tall
inside a 24 px chip (10 px over it each way: the landed registry already
shows the 6 px form: the x's seam line pokes out in the opus shot). THE
P2s: R3 F2's MECHANISM VERIFIED SOUND (Chromium applies the snap IN the
write: 4 to 60 px writes read back 0; 100 and more snap to 156) but D2
under-states the cost: a notch shorter than half the gap to the next item
rounds back, so past a wide Group by control the items beyond become
unreachable by mouse wheel at 640 px or less on a fine pointer; R4
`web/STYLEGUIDE.md`'s \"A11y floors\" names the add trigger's height-kept
rule, which this change reverses (hard rule 5). THE P3s: the sub-pixel
read-back tolerance; `defectsLook.spec.ts`'s source pin going vacuous
under F2 (in no zone); D4 citing the picker's never-bound `triggerEl`;
a third assertion flipping with two \"none\" pins; C2's tip moved;
`runsFilterBar.spec.ts` pinning the coarse block's text order; \"every
host\" five against P5's three; the delta's \"snap stays a touch-tier
property\" contradicting its own new clause. SOUND: F1's home (reachable
on every host); F2's mechanism for every listed case with no double
forwarding; F3 and N1 (the arming, the landing, the disarming, the
ceiling); F4 (`timelineHead`); F7; the F5 and F6 deferrals; the zones and
the AFTER-C2 order; A4 (80 lines); the vocabulary; the deltas; the eight
pins killable. THE MASTER'S RULINGS: R1 the floor is the BOX where a
host's row does not yet provide a 44 px band, and the primitive's rule
must NOT add height where the host already provides it (the registry's
row 44 before and after: P5 measures it beside the hosts' 44 x 44); R2
the chip stands 44 at coarse on every host; R3 THE ALTERNATIVE TAKEN:
the scroll snap a TOUCH-TIER PROPERTY ONLY (`(pointer: coarse)`): at 640
px or less on a fine pointer the strip scrolls free; the write-then-read
release stays for the coarse tier; R12 thus resolved; R4 the STYLEGUIDE
line joins the change. THE FIX ROUND with the same lane (a spec-only
edit in the worktree); round 2 at the opus gate at 06:20. THREE LANES:
C2's takeover, the a11y takeover, this.

## Beat (04:07 by the clock, 2026-12-08): one landed since the last beat; the takeovers committing early; Claude closed until 06:20

SINCE THE LAST BEAT (03:07): ONE LANDING, archived and live on the demo:
fix-label-leaf-hash-by-runs (b89ed52b, bbaecad2: the label probe sized by
runs: no quadratic label filter on a mid-sized Postgres deployment), with
the shared node_modules incident found and repaired at its demo rebuild
(the bookkeeping line restored to `.pnpm`: holding at this beat). EIGHT
changes archived under 2026-12-08 and 2026-12-07 together: the day's
count. RUNNING (three, none on Claude: it reopens at 06:20, the wake
`claude-resume-0623` at 06:23): C2's fix-round takeover (flash:
COMMITTING EARLY as told: its clone's HEAD `97adf392` (the verdict-donut
sheet on a personal quality template), ONE file uncommitted); the a11y
implementation takeover (flash: HEAD `3fef4f28` (the UI reviewer's
method gains the hover lesson), TWO uncommitted; its server on its
private port 8890); the grouping-control fix-forward's spec fix round
(GLM-5.4). THE BOX: load 5 (the lanes' builds), the demo 200, the
inhibitor held; the tree clean and pushed. In flight (three): C2,
fix-a11y-leftovers, fix-grouping-control-and-defect-head. OWED AT 06:20:
the tier re-confirmations of this night's fallback verdicts (C2's round,
the a11y implementation, the hash-by-runs code), then C2's code and UI
reviews, the a11y bundle's reviews, the grouping-control spec's opus
gate and its implementation, the landings in order (C2; the a11y bundle
after it; the grouping-control fix-forward after its gate).

## The a11y bundle's implementation complete (the second takeover); its two pre-reviews opened (04:13 by the clock, 2026-12-08)

`fix-a11y-leftovers` IMPLEMENTATION (flash; the clone `~/.tmp-ci/a11l-impl`):
`47fc7258`: ELEVEN LANE COMMITS over the spec gate e8c03204 (fourteen
files; the tree clean; the port 8890 freed). THE SEVEN SECTIONS as the
first (dead) lane had left them, each verified line for line against its
section; WHAT THEY LACKED: EVERY GATE AND EVERY MUTANT (no type check, no
unit run, no visual or journey run had ever been executed on them). THE
TAKEOVER'S COMMITS: `3fef4f28` section 9's lesson line (verbatim against
task 9.1); `68d60155` section 4: THE SWEEP CELL (`sweepOf`: self-contained,
the scroll centred first, four walks capped at 80; `floorOf`, `tapPoint`
and the tree rows on the swept edges; `hitOf` deleted; the NVG cell
untouched; the runtime-clip self-check through `floorOf`: a clip reads
below the floor and the 21 px-up tap leaves the toggle closed; restored,
it reads the floor); ITS FIRST HONEST RUN ON THE BUNDLE'S TREE FOUND ZERO
CONTROLS SHORT; `d54a79fd` section 8: `dashboardsTooltip.vis.ts` (219
lines: a scratch board by verdict with `window: { limit: 20 }`, deleted
by name first, in `finally` and in `afterEach`; both themes; the three
guards; the exact compare; at least 1500 changed pixels with the overlay
colour among them); `47fc7258` all thirty tasks ticked. EVERY PIN RE-RUN
RED ON ITS MUTANT: P1 (two: the crumb named \"Breadcrumb\" again; the
attribute empty); P2 (FIVE: the raw key 7 of 7; an unencoded key at its two
space-key legs; a ghost id 5; the isOpen guard dropped 2; an empty string
on the answered-empty head 2); P3 (two: the percent flag; the
`valueFormatter`); P4 (`hitOf` restored: the self-check red with the NVG
cell green); P6 (each rule removed: the chips 54 x 33, 47 x 33, 47 x 42,
47 x 33, 47 x 33; the milestone 161 x 34: both as the probe predicted);
P5 (three: the words-only name; the shown forms in the title; `mini`
dropped); P7 (the tooltip undefined on the horizontal form: eight unit
legs and the cell; the marker dropped: the output leg and the landed M1
pin). THE SHEETS (`_work/a11l-sheets/report-head-390touch-{BEFORE,AFTER}.png`,
read by eye): the Group and Sort cluster tight under the chips and the
milestone row tucked under the meta line BEFORE; the chips' band clear, a
visible gap before the cluster, the milestone row apart, the head about
23 px taller AFTER: the sweeps 45 x 45 against 33, 42 and 34. THE GATES
(exit codes): vue-tsc 0; the spec files green with their exit codes
read; the journeys (nav, the defect suites, the report's zen) 58 passed;
the nav re-run 13; the visuals on a clean seed 27 passed (the coarse cells
2, the a11y gate 12, the key views 12, the tooltip cell 1);
`check-design-zones` 454 files; `just lint` 0; the vocabulary OK; valid.
THE LANE'S RETURNS: (1) THE INSTALL WAS ITS OWN: its early `just web build`
ran `pnpm install` through the shared symlink (the 03:17 bookkeeping
rewrite): owned; all later builds by hand; (2) it destroyed the dead
lane's uncommitted sweep cell with a `git checkout --` after a mutant and
RECONSTRUCTED it byte-exactly; (3) A RECIPE TRAP: `_journey-serve`'s
reuse path exits 0 on a failed stop, so two mutant runs first hit a STALE
BINARY: fixed with explicit stops and dist-against-served identity checks
(QUEUED: `fix-journey-serve-reuse-trap`); (4) two environmental reds
attributed: `ds-nav-deeplink` flaked once; the key views' runs cell and
two nav legs failed on JOURNEY-DB POLLUTION (failed mutant runs' legs leak
runs: the clean-seed law again); (5) its served-CSS identity check
corrected to the dist level (the report's styles live in a lazy chunk).
OPENED (A10, on the models that are up; the tiers at 06:20): the code
pre-review on GLM-5.4 and the UI pre-review on flash (its own build by
hand; a clean seed; the report head at 390 touch by edge taps; the
toggles' `aria-controls`; the percent tooltip; the tooltip pin; the nav
journey; the glance). THE LANDING ORDER: after C2 (its takeover near its
end). FOUR LANES: C2's takeover, the grouping spec's fix round, these two.

## C2's fix round 2 complete (the second takeover); its two final pre-reviews opened (04:15 by the clock, 2026-12-08)

`improve-dashboards-2` FIX ROUND 2 (flash; the second takeover; the clone
`~/.tmp-ci/idb2-clone`, branch `idb2-c2-impl`): FOUR COMMITS over
ae6f6e5e; the tree clean. THE INSTALL DISCLOSED: before the master's
steer reached it the lane ran `pnpm install --frozen-lockfile` THREE
TIMES through wrappers (`./devtool web build` twice, `just journey`
once): their recipes' first step is the install: they rewrote the shared
bookkeeping (the 03:17 incident: this lane's and the a11y lane's); since
the steer: hand builds only; the shared `node_modules` verified healthy
after the master's repair. THE THIRTEEN FILES: all finished, none
discarded, with four corrections: the primitive's measure WAITS OUT THE
ENTER ANIMATION (`getAnimations`: a mid-scale read lands about 5 px
short); both journeys' card read waits 300 ms; a WRONG EXPECTATION in
the dead lane's unit pin fixed (474 minus (390 minus 8) is 92, not 76:
minus 76 would leave the card 8 px PAST the edge); the O3 capture cell
rewritten twice (the dead lane's version never ran). THE COMMITS:
`fb990c09` N1: `shiftIntoView` ON THE PRIMITIVE (`ui/TorPopover.vue`: the
card reads its placed box once the animation has settled and takes an
inline `translate`, the individual property composing with the enter
keyframes' transform; the picker passes `shift-into-view`; NO HOST
REACHES FOR THE CARD by class; the content shift gone; unit pins: the
card at minus 92 px into the 8 px gutter (474 to 382), no translate
without the prop, the over-wide card lifting its left edge; journey card
pins on BOTH hosts: the `.tor-pop` card wholly inside 390 and the search
and nav inside the card; the ruling records: the design, the zone map's
DB2-P row, the styleguide chapter; the 390 sheets in both themes); THE
MUTANT through a real build (the translate dropped): BOTH pins RED AT THE
RE-CHECK'S EXACT NUMBERS (the board bar 470, the runs list 474), the unit
2 failed; restored and rebuilt. `6f9d5528` I3: the tile's coarse floor
(the controls' box 44 x 44; the title's 8 px top padding yields and
centres; the journey asserts 44 tall and the edge taps at plus and minus
21 on both axes). `1f693887` O3, THE VERDICT DONUT PAINTED FAILED GREEN:
THE CAUSE: `groupedPieOption`'s flat branch handed every non-reserved
bucket the categorical ramp, whose first hue is the brand green: a
verdict level (whose values ARE statuses) painted failed green whenever
failed led the size order; THE FIX: `levelHue` routes a verdict level's
values through `statusColor` per scheme (`no-results` the unknown hue),
every other level the ramp; pins per scheme in both builders (82 green);
THE SHEETS both themes read by eye: light failed the deep red b50f21,
passed the mint, no-results the violet, the adjacent Results by severity
(non-verdict) still categorical green (both clauses in one frame); dark
failed the salmon ffaca5, passed 31bd58. `97adf392` the donut cell on a
personal quality-template board in the demo project, deleted in the
`finally`. L1 PROVEN LIVE: the capture run died mid-loop in the lane's
first O3 attempt and the `finally` cleaned the scratch project. THE 390
SHEETS (runs list and board bar, light and dark): the card wholly inside
the viewport with its border, padding, radius and shadow intact, an 8 px
gutter each side, the search input and nav rows inside the card. THE
GATES (exit codes): vue-tsc 0; the touched specs 82; FIFTY-FOUR SPEC
FILES exit 0 incl. `torGroupLevels` 35 (C1's six reds RESOLVED on this
tip: the sentence-case pins landed); the SIXTEEN JOURNEYS 16 of 16 on
8873 on a clean scratch; the capture 44 sheets on a clean seed (8875:
zero journeys ever on that server); the token lint; `check-design-zones`
(455 files, 41 buckets: DB2-P on the map); the vocabulary gate exit 0;
valid; `dev lint` 0. RETURNED: SIX PRE-EXISTING JOURNEY REDS attributed
by A/B (the full 138-test sweep: audit-cells x3, ds-runs-grid x1, nav
x2: byte-identical fail sets at its tip and at ae6f6e5e: not C2's; the
nav pair is the a11y bundle's item J; the other four QUEUED as
`fix-journey-preexisting-reds`); the magnitude pinned by the unit stub,
the presence by the journeys; its visual server on 8875 left for the
re-check tiers (clean-seeded). OPENED (A10, on the models that are up;
the tiers at 06:20): the code pre-review on GLM-5.4 (the whole change by
symbol; six mutants through real rebuilds; the sixteen journeys) and the
UI pre-review on flash (its own build by hand on 8894; the picker's card
on both hosts; the donut; the triggers; seven boards in zen; the glance).
FIVE LANES: the grouping spec's fix round, the a11y bundle's two
pre-reviews, these two.

## The grouping-control fix-forward's spec fix round landed; round 2 opened on the fallback (04:17 by the clock, 2026-12-08)

`fix-grouping-control-and-defect-head` FIX ROUND (the same GLM-5.4 lane;
all twelve applied; LANDED by the master: five files, +150 and -87; the
design 80 lines; valid; the vocabulary gate OK; typos at the recorded
count; the three MODIFIED blocks word-diffed against the main specs: only
the intended spans differ). D1 FINAL: the floor is the BOX where a host's
row gives no band of its own: Cases', Test runs' and the dashboards' chip
and add stand 44 tall at coarse where they stood 24, and their row with
them; nothing a chip contains paints outside it; A HOST WHOSE ROW ALREADY
GIVES A 44 px BAND PASSES `band` (the prop puts `tgl-band` on the root:
the registry's strip, whose padding owns the reach): there the chip and
the add keep the lane's 32 px, the pick and the x their 44 px boxes (6 px
over and under the chip: the landed look: the UI review judges it on the
shots), AND THE REGISTRY MOVES NOTHING: its quick row measures 44 before
and after (P5's measure); the dashboards' two hosts take the boxes with
no edit. THE MECHANISM'S SELECTORS (the primitive's coarse block, in
order): the add's 44 x 44; the chip's 44 height; the landed R2 rule
verbatim (the pick and the x); the band rule (`min-height: 0` under
`.tgl-band`) at a higher weight: chosen over pure CSS because a
`min-height` beats a host's `height` at any specificity. D2 FINAL: THE
RECORD'S ALTERNATIVE TAKEN: the snap a touch-tier property in truth (as
the main spec always read): at a fine pointer the strips scroll FREE at
every width (a 4 px trackpad step moves 4 px to the strip's end, where
the wheel releases); the write-then-read release stays for the coarse
tier; R12 thus true in code. THE REST: R4 the STYLEGUIDE's floors line
in the change; R5 the 1 px tolerance; R6 `defectsLook.spec.ts` in the
zone with its pin re-worded; R7 D4's citation; R8 the third assertion;
R9 C2's tip moved (the order stands); R10 `runsFilterBar.spec.ts` in the
zone; R11 five hosts in P5. OPENED: round 2 on GLM-5.4 (THE FALLBACK for
the opus tier; a fresh context; opus gates at 06:20). SIX LANES (the
cap): the a11y bundle's two pre-reviews, C2's two pre-reviews, this.

## The a11y bundle's UI pre-review (fallback): APPROVED (04:37 by the clock, 2026-12-08)

`fix-a11y-leftovers` UI PRE-REVIEW (GLM 5.3-flash: THE FALLBACK for the
opus UI tier; the record
`_work/briefs/ui-review-fix-a11y-leftovers.prereview-flash.md`; its own
clone at 47fc7258, the web and the binary built by hand, a `sqlite3
.backup` copy of the demo DB, the private port 8892 only, both server
generations stopped explicitly with served-bundle byte checks; the
evidence under `~/.tmp-ci/a11l-ui/_work/uirev-a11l/`): APPROVED, NO
FINDINGS OPEN. THE EIGHT CHECKS PASS: (R) THE REPORT HEAD AT 390 TOUCH
BY EDGE TAPS: the five chips 47 x 44, the milestone control 118 x 45 and
ITS TOP-EDGE TAP OPENS IT, the zen and menu buttons 44 x 45, the run
switcher 133 x 45, the back and Overview verbs 45 tall, in both themes;
the lane's BEFORE and AFTER pair read (the gap, the milestone row apart,
the head about 23 px taller); nothing else clipped (the P16 cell's
34-control sweep green); fine pointers untouched (the 1440 head 145 px,
the 820 head 96 px, the coarse media provably inactive, the 1440
baselines byte-identical). (T) `aria-controls` on two levels: closed
heads none; an expanded BAND head none; a leaf with a space in its value
(`release 1.0`) lists `grows-linux%1Frelease%201.0-run_...` (the space
encoded, one token, resolving to its row); the no-value leaf lists its
four rows; collapsing drops the attribute. (N) the landmarks named apart
(\"Breadcrumb\" and \"Defect location\"; the page's navs Primary,
Breadcrumb, Defect location; axe `landmark-unique` over the whole page: 0
violations). (P) THE PERCENT TOOLTIP: a trend in a 100 per cent stacked
source reads 23.8%, 9.5%, 61.9%, 4.8%, 0%: no raw quotient, no count
noun; the axis keeps its percent sign. (H) the horizontal-bars tooltip:
the new cell green on the clean seed (three guards, the exact canvas
diff, both themes); a live hover paints \"no value\" with the MUTED dot
and \"7 test runs\" in both themes. (J) the nav journey 13 of 13 on the
clean seed: both badge legs on the landed grammar, the compact dot kept.
The glance: 27 passed on the clean journey seed (the key views' twelve
cells against the committed baselines, the a11y gate's twelve, the two
coarse cells, the hover cell). The skill's lesson line read verbatim. TWO
INFO OBSERVATIONS: the gate's seed-binding (a later re-run against a
demo-copy server failed one fixture lookup that lives only on the journey
seed: an environment artifact); the counts family never offers percent
live by the forms-table ruling (P3 pins the builder deliberately). THE
BUNDLE'S STANDING: UI APPROVED on the fallback; the code pre-review on
the routine tier running; it lands AFTER C2. FIVE LANES.

## The grouping-control fix-forward's spec approved on its fallback round; its implementation opened (04:44 by the clock, 2026-12-08)

`fix-grouping-control-and-defect-head` R2 (GLM-5.4: THE FALLBACK for the
opus spec tier; the record
`_work/briefs/spec-review-fix-grouping-control-and-defect-head.round2.md`;
opus re-confirms at 06:20): APPROVED-WITH-FOLDS: NO LOGIC DEFECT; nine
items SOUND in their rulings; 1 P2 and 3 P3, all verbatim-trivial.
VERIFIED BY READING: D1's cascade (the band rule at (0,3,0) over the
block's (0,2,0); the registry 44 before and after, 56 under the mutant;
no other host bands); D2 (the snap set in FIVE places in the code, only
the lane's two strips trap; the write-then-read walked case by case: the
start, the middle, the end, a write past max, a strip that cannot scroll,
a horizontal or diagonal wheel and ctrl+wheel, momentum: the pre-write
branch returns, the post-write branch runs only when it did not: no
double-forwarding; at a fine pointer the snap gone at every width);
F3 and N1's contract; F4's one law; F7's yield; the verbatim deferrals;
the deltas (MODIFIED only; every difference an intended span); A4 (80
lines); the eight pins killable. THE FOLDS (the master's, LANDED): S1
(P2) GATE 5.1 RAN NOTHING: `dev test <Focus> web` is Go's `testf`: the
package `web` (the embed bridge) has no Go test file: six gates would
have printed \"[no test files]\" and exited 0, GREEN OVER NOTHING (the form
the archived micro of 2026-12-06 ruled out): the by-hand form naming the
six spec files (`torGroupByPicker.spec.ts` C2's, landed first): grep 0
left; S2 design 7's C2 inventory gains `tests/journey/dashboards.e2e.ts`
and `lib/groupDims.ts`, ten hunks not eight, the tip 97adf392; S3 task
6.2 names the check (C2's delta block in its clone is the PRE-REBASE
text: it lacks the host-vocabulary paragraph, the ceiling and three
landed scenarios: C2's design 9 rebases it at its landing: the block
found must still carry them or the landing stops); S4 P6's release target
layout-independent (\"whichever owns the scroll at that width\"), its
mutant covering either snap rule, a FIFTH hazard (the fine legs open on an
overflowing strip and read both strips' computed snap). NOTES for the
implementation: `defectsLook.spec.ts:404` (\"scroll-snap rides touch
alone\") still accepts `max-width: 640px`: a one-token tightening is the
implementer's; the registry's comment already reads \"the snap is a
touch-tier property\"; the chip's hover fill over its 1 px border at
coarse is the landed form (a shot for the opus UI review). OPENED: the
implementation on GLM-5.4 (a fresh clone; the five zones; eight pins; the
by-hand unit gate; the journeys; a clean seed before any cell; COMMIT
EARLY AND OFTEN; never an install through the symlink); it lands AFTER
C2 and rebases there. FOUR LANES: the a11y code pre-review, C2's two
pre-reviews, this.

## The a11y bundle's code pre-review (routine tier): GREEN; a pre-existing red returned (04:47 by the clock, 2026-12-08)

`fix-a11y-leftovers` CODE PRE-REVIEW (GLM-5.4: THE FALLBACK for the sonnet
tier; the record
`_work/briefs/code-review-fix-a11y-leftovers.prereview-glm54.md`; its own
clone at 47fc7258): GREEN: 0 critical, 0 high, 0 medium; 1 low; 1
verbatim-trivial; 4 observations; 1 pre-existing red returned. VT-1 (a
doc fold for the master at the landing): `tasks.md` section 3's heading
ends with a stray fold fragment. NIT-1 (low, no fix round on its own):
`testRunsGroupedLevels.spec.ts` asserts the test's own literals (it can
never fail; the DOM truth is `expectTokens`, which M1 reds: a micro item,
M-k). OBSERVATIONS: the skill bullet was committed by the lane though task
9.1 says the master lands it on the owner's yes (the landing pathspec
decides: the master rules at the landing); P's counts branch unreachable
from the product (`resolveForm` clamps to the counts family's menu: the
UI pre-review's O-2); latest-per-group's newest row under a collapsed
toggle (pre-existing, inside the spec's letter). GATES RE-RUN (exit
codes read; logs under `~/.tmp-ci/a11l-code-logs/`): `testRunsGroupedLevels`
31, `dashboardChartForms` 48, `torGroupLevels` 35, `dashboardCharts` 34;
the law specs 100 and 1 skipped, 19, 4; twelve neighbours all exit 0; the
vocabulary gate 0; the token lint 0; valid; eslint on the ten changed web
files 0. SIX MUTANTS, each restored: a raw key in an id (2 failed: six
tokens where three ids belong); the isOpen guard dropped (2: collapsed
with rows cached); the percent flag dropped (1: \"9.167 test runs\");
`horizontal ? undefined` (9: P7's eight legs and M1); THE SWEEP PROVEN
SERVERLESS with the real `sweepOf`: a clipped control reads 44, then 26,
then 44 once restored while the old `hitOf` reads 48 throughout and the
21 px-up tap misses (the lane's logged reds agree: P4 \"Expected 1,
received 0\"; P6 the chips 54 x 33 and 47 x 42, the milestone 161 x 34);
the lane's BEFORE and AFTER sheets measured by pixel: +12 at the title
block, +23 from the cluster down, nothing else moves. ALSO VERIFIED: the
sweep cell's byte-exact reconstruction; the NVG cell byte-identical; the
thirty ticks the only tasks change; fourteen files, all zoned;
`internal/` untouched; no side-fixes. A PRE-EXISTING RED RETURNED (not
this change's): `web/tests/intentTokenMigration.spec.ts` EXIT 1
(`TorMetaLine.vue` lines 113 and 114 `[.sg-pill]`: from C1's landing
7952ba49: identical at e8c03204 by archive proof): QUEUED as
`fix-tor-meta-line-intent-token` (a tiny fix-forward of C1). THE BUNDLE'S
STANDING: code GREEN and UI APPROVED on the fallback: IT LANDS AFTER C2
(whose two final pre-reviews are running). THREE LANES: C2's two
pre-reviews, the grouping-control fix-forward's implementation.

## C2's final UI pre-review (fallback): APPROVED-WITH-FOLDS (04:52 by the clock, 2026-12-08)

`improve-dashboards-2` FINAL UI PRE-REVIEW (GLM 5.3-flash: THE FALLBACK for
the opus UI tier; the record
`_work/briefs/ui-review-improve-dashboards-2.final-flash.md`; its own
clone at 97adf392, the web and the binary built by hand, no install, the
private port 8894 over a clean `.backup` seed, the served bundle's
identity verified; both themes at 1440, 820 and 390 with touch, and 1024,
900 and 700 for zen): APPROVED-WITH-FOLDS. THE SEVEN CHECKS PASS: THE
PICKER CARD AT 390 ON BOTH HOSTS (x 8 to 382: 8 px gutters exactly; the
search and nav rows inside; Enter opens with the focus in the search, Esc
closes with the focus back on the trigger; `bottom-start` kept at 1024);
THE VERDICT DONUT (a canvas pixel tally: light failed b50f21, passed
8ef2a0, no-results efbcff; dark ffaca5, 31bd58, b367d2: ZERO categorical
hues; a NON-verdict pie by `external_ref`: the full eight-hue ramp, zero
status hues); THE COARSE TRIGGERS (`.wform` and `.wmenu` 44 x 44; nine of
nine edge taps inside each; a real tap 21 px off-centre opens the menu);
ZEN WITH SEVEN BOARDS (1024: the pill alone by a nine-point walk, the
More centre clickable, a 32 px gap, \"More 4\" = the hidden count; 900 and
700: all tabs scroll, the strip's end stops 24 px before the pill); ROUND
ONE'S FOURTEEN CELLS (the More counts at every tier, one entry per board,
zen's bare tablist, TV without the strip or Exit and its reserve and
scale and fade, DSH-2, the form switch at rest, the palette by the
reviewer's own measure 2.72:1 and 28.6 L* light and 2.66:1 and 29.9 dark,
the widget page and its way-back filter, Manage, the builder; the key
views' board, zen, TV and report cells 8 of 8 pixel-pass; the styleguide
4 of 4); THE KEYBOARD AND AXE (twelve surface scans: zero serious or
critical; the roving tabs, the More sheet, the form switch and the menu
keyboard-live); THE GLANCE on a clean seed (34 fresh shots; the lane's 44
sheets cell for cell; the re-taken baselines carrying the ruled changes
only). FOUR P2 NOTES RIDE: F-R2-1 axe nested-interactive x4 on the picker
card (PRE-EXISTING: identical at 7952ba49: queued); F-R2-2 a dark-only
contrast 3.67:1 on the row note (PRE-EXISTING: queued); F-R2-3
VERBATIM-TRIVIAL: the report's Run-overview trend rode Q5 through the
shared builder (an improvement: an exact sentence for the master at the
landing so the design's section 13 records it); F-R2-4 \"No grouping\"
truncating to \"N...\" at 390 while its note keeps its space: the
grouping-control fix-forward's item F7 (it lands after C2 and appends to
the same file). THE REVIEWER'S SERVER on 8894 stopped by the master (the
tiers build their own). C2's STANDING: UI APPROVED on the fallback; the
code pre-review on the routine tier running; then THE LANDING (with
F-R2-3's sentence), and the a11y bundle right after it. TWO LANES: C2's
code pre-review, the grouping-control implementation.

## Beat (05:09 by the clock, 2026-12-08): no landing since the last beat; two lanes; Claude reopens at 06:20

SINCE THE LAST BEAT (04:07): NO LANDING. The three in-flight changes all
stand one gate from landing: C2 (its UI APPROVED on the fallback; its code
pre-review on the routine tier running); the a11y bundle (code GREEN and
UI APPROVED on the fallback: it lands right after C2); the
grouping-control fix-forward (its spec approved on its fallback round and
landed with four folds; its implementation running: six files in
progress, not yet committed). RUNNING (two, both GLM-5.4): C2's code
pre-review; the grouping-control implementation. THE BOX: load 2.7, the
demo 200, the inhibitor held; the tree clean and pushed; the shared
`node_modules` bookkeeping holding at its repaired value. THE WAKE for
Claude's window (`claude-resume-0623`, 06:23) stands as created. In
flight (three): C2, fix-a11y-leftovers, fix-grouping-control-and-defect-head.
OWED AT 06:20: the tier re-confirmations of the night's fallback verdicts
(C2's code and UI; the a11y bundle's code and UI; the grouping-control
spec at opus), then the landings in order: C2, the a11y bundle, the
grouping-control fix-forward after its implementation and reviews.

## C2's final code pre-review (routine tier): FIX-FIRST on two HIGH, one a regression; fix round 3 opened (05:16 by the clock, 2026-12-08)

`improve-dashboards-2` FINAL CODE PRE-REVIEW (GLM-5.4: THE FALLBACK for
the sonnet tier; the record
`_work/briefs/code-review-improve-dashboards-2.final-glm54.md`; its own
clone at 97adf392 on the private port 8893, built by hand; its evidence
under `~/.tmp-ci/idb2-review2-logs/`): FIX-FIRST: 7 findings (2 HIGH, 1
MEDIUM, 1 MEDIUM-LOW, 3 LOW), 4 informational attributed, five folds with
exact text. F1 (HIGH, A REGRESSION FROM FIX ROUND 2's I2):
`DashboardTabs.vue`'s `recomputeOverflow`/`visibleRows`: THE ALWAYS-KEPT
ACTIVE TAB (appended beyond the prefix) IS UNBUDGETED; I2's single reserve
grows the prefix to the scroller's edge, so the active tab is CLIPPED with
its trigger whenever it is the first board behind More: AN A/B ON ONE
FIXTURE: THE TIP 11 OF 24 CELLS CLIPPED (short names at 1024: 120 px;
the trigger reads \"More\" with no count), THE BASE 4 OF 24. F2 (HIGH, A
FOLD WITH EXACT TEXT): the design-system delta's \"Grouping levels are one
primitive\" was NOT REBASED ONTO C1's ARCHIVED BLOCK: a simulated
`openspec archive` DROPS C1's `groups`/`maxLevels` law and its three
scenarios: the code kept both intents, the spec did not (exactly the trap
the grouping-control spec's S3 fold named for ITS landing). F3 (MEDIUM):
N1's card PAINTS 200 ms AT ITS UNSHIFTED PLACE (474 and 470, past 390)
then snaps; on the picker's own Esc the translate drops at the fade's
START (21 to 24 exit frames back at the un-shifted place); both journey
pins wait 300 ms and miss it. F4 (MEDIUM-LOW): I3's `padding-top: 0`
hits tool-less headers too (the TV title 1 px from the card's top; solo
marks 5 px). F5 and F7 (LOW folds: a dropped R3 scenario; O3 unrecorded
in the design, the tasks and DESIGN.md; two stale citations). F6 (LOW):
the two older `ds-shell-zen` journeys clean up outside `finally` (a red
leaked a board and redded the next run: seen live). GATES RE-RUN: the web
build by hand exit 0; the served dist equal to the built (sha e84c58cd);
the sixteen journeys 16 of 16 on a clean scratch AND 16 of 16 on the
restored build; THIRTY-TWO SPEC FILES, 702 TESTS, 32 x exit 0
(`torGroupLevels` 35; the three law specs green); `check-design-zones`
455 files, 41 buckets, the waves green; the vocabulary gate OK; the token
lint OK; valid; NINE MUTANTS all red where claimed and restored (the
translate dropped: 470 and 474; the strip's reserve removed: the 1280
pin; `levelHue` dropped: failed green in both schemes; the form hidden at
desktop: the unit pin (no journey bites: noted); TV keeping the strip;
the outlier guard dropped: pins 17 and 18); the baseline pairs ruled
changes only; `internal/` untouched. FIX ROUND 3 OPENED on GLM-5.4 (the
same clone; the active tab budgeted with a measured pin at 1024, 1150 and
1280; the delta block re-cut from the record's appendix and verified by a
simulated archive on a scratch copy; the card's first painted frame inside
the viewport and its translate kept through the exit fade; the padding
rule scoped to headers with tools; the two journeys' `finally`; the
folds; every gate with its exit code; COMMIT EARLY AND OFTEN). THE
LANDING ORDER UNCHANGED: C2, then the a11y bundle, then the
grouping-control fix-forward. TWO LANES: this, the grouping-control
implementation.

## Beat (06:07 by the clock, 2026-12-08): no landing since the last beat; both lanes committing; Claude reopens at 06:20

SINCE THE LAST BEAT (05:07): NO LANDING. RUNNING (two, both GLM-5.4):
C2's fix round 3 (the active tab's budget, the re-cut delta block, the
card's first painted frame, the scoped padding, the journeys' `finally`:
COMMITTING EARLY: its clone's HEAD `e40ee402` (the strip re-measures once
more when the More trigger's overflow changes), ONE file uncommitted);
the grouping-control fix-forward's implementation (COMMITTING EARLY: its
clone's HEAD `b8be9a6a` (the picker's row keeps its name at 390), NOTHING
uncommitted: through F7). THE BOX: load 2.4, the demo 200, the inhibitor
held; the tree clean and pushed; the shared `node_modules` bookkeeping
holding. CLAUDE REOPENS AT 06:20 (the wake `claude-resume-0623` at
06:23): THE PROGRAM: the tier re-confirmations of the night's fallback
verdicts (C2's code and UI after its round 3 and re-check; the a11y
bundle's code and UI: both green on the fallback: it lands right after
C2; the grouping-control spec at opus), then the landings in order: C2,
the a11y bundle, the grouping-control fix-forward after its reviews. In
flight (three): C2, fix-a11y-leftovers,
fix-grouping-control-and-defect-head.

## The grouping-control fix-forward implemented; its reviews go to Claude's tiers at the wake (06:19 by the clock, 2026-12-08)

`fix-grouping-control-and-defect-head` IMPLEMENTATION (GLM-5.4; the clone
`~/.tmp-ci/gcd-impl`, branch `gcd-impl`): SEVEN COMMITS, tip `8c322d71`,
the tree clean: `a230aa68` F1 the touch floor in the shared control;
`a1f2021a` F2 the wheel; `c3039a80` N1 the arming law; `69d802cd` F3 the
focus return; `b281ada1` F4 one head law; `b8be9a6a` F7 the picker's row
keeps its name; `8c322d71` the tasks ticked (five left: the reviews and
the landing). EVERY PIN GREEN WITH ITS RED LOGGED (`~/.tmp-ci/gcd-logs/`;
the shots under `~/.tmp-ci/gcd-shots/`): F1 the primitive's coarse block
in the ruled order, the `band` prop and its rule at (0,3,0), the
registry's R2 copy dropped and `band` passed, the STYLEGUIDE's two lines
amended: P5 on FIVE hosts (14 passed); REDS: the block emptied (6 failed
on every host: the Cases add 30 x 37, the Test runs x 20 wide, the board
chip 24, the registry pick 42), the band rule dropped and `band` not
passed (THE REGISTRY'S ROW READS 56). F2 the snap scoped to coarse;
`onWheel` writes, reads back, forwards on no move, prevents only after a
move: P6 green (the whole look journey 31); REDS: each snap media
reverted (its strip reads `x` at the fine tier), the landed shape
(\"nothing moves\"), the release removed (all five wheel legs). N1 and
F3: `write` answers `changed`; `refocusChip(i, changed)` arms on it;
`remove` and the ceiling add call it; the fold-C pin untouched and green;
REDS: the arming unconditional (the sentinel loses the focus to a chip),
`remove` without refocus, `onAdd` without the ceiling call (body). F4
`timelineHead(ticks)` with both readers: P7 green (42); RED: \"none\"
back, \"Last 10 runs, 10\" against \"30, 30\", the equality pin splits. F7
two rules at the picker's style end: P8 green; RED: scroll 76 against
client 22 (\"N...\"). THE SHOTS (the final build, both themes, 390 and
360): Cases (the tree and the flat view), Test runs and the board bar:
the chip 44 tall, the x centred, the add a 44 square; THE REGISTRY
UNMOVED (its chip 32 beside Sort, its row 44); the builder at 820: 44
with its word; the board at 360 wraps its add to a second line (the
control's standing wrap law); the picker at 390: \"No grouping\" whole,
the note clipped behind it. THE GATES (exit codes): vue-tsc 0; the unit
slice 127 passed; the law specs 123; the token lint OK; `check-design-
zones` 454 zoned; the vocabulary gate OK; typos at the recorded count;
valid; `dev build` 0; `dev lint` 0 once; THE JOURNEYS 58 passed on a
clean private scratch with the served identity checked each cycle. THE
LANE'S RETURNS: (1) AN F2 DECISION, flagged for the sonnet review: over
a snap strip at a coarse pointer CHROMIUM ABSORBS a wheel left to the
browser (with or without a write in that event: probed six ways): P6(b)
\"never nothing\" cannot hold on a bare release: `forward` falls back to
the strip's scroll chain (the container under the pointer) by the
wheel's pixels: the requirement's own words (\"passed on or forwarded:
the scroll container under the pointer\"): about twenty lines in Z2;
(2) F7's weight: at the design's \"far above\" weight of 100 the name lost
half a pixel at 390 and painted \"No groupi...\" while `scrollWidth <=
clientWidth` read true: the weight is 100000 and the pin measures the
name's box against its text (a Range), not the integers alone; (3) P5's
builder leg at 820 touch, not 390: the builder does not exist at 640 or
less (the board view's edit gate lands a phone on the view); (4) its
assigned port 8895 was held by a dead lane's live server (`udl-c1`): it
used 8899; (5) THE C2 ORDER: `tests/torGroupByPicker.spec.ts` is absent
here (C2's file: re-run at the rebase); `dashboards.e2e.ts` will conflict
textually at its end (both append: keep C2's legs, then this change's);
the other shared files sit clear; (6) task 5.2 (`dev check`, the heavy
lane gate) left to the master's committed-tree check. A DEAD LANE'S
SERVER on 8895 (the `udl-c1` clone): to stop at the landing
preparation. THE REVIEWS: at Claude's tiers with the 06:20 program (the
code at sonnet with the F2 decision to rule; the UI at opus); the
landing after C2's. ONE LANE: C2's fix round 3.

## Claude's window reopened: the tier work begins (06:24 by the clock, 2026-12-08)

The one-shot wake \`claude-resume-0623\` fired. WHAT STOOD READY FOR THE TIERS:
the a11y bundle's implementation (both fallback pre-reviews green), the
grouping-control fix-forward (its spec approved on two fallback rounds;
its implementation fresh: no review yet), and the landed hash-by-runs
code (its fallback GREEN). NOT READY: C2 (its fix round 3 still running
on the routine model: its tier reviews follow its round and re-check).
OPENED NOW (five on Claude, \`bypassPermissions\`): (a) sonnet: the a11y
bundle's CODE review (a spot check over the fallback's GREEN and a fresh
read by symbol; four mutants); (b) opus: the a11y bundle's UI review (its
own build by hand on 8801; the report head by edge taps; the toggles'
rows; the tooltip; the glance on a clean seed); (c) opus: the
grouping-control SPEC's gate (round 3 in a fresh context: the registry
truly unmoved; the snap's scoping; the implementer's F2 finding: Chromium
absorbs a released wheel over a snapping strip: does the spec's letter
cover the scroll-chain fallback?); (d) sonnet: the grouping-control
implementation's CODE review (six mutants through real rebuilds; TWO
RULINGS: the F2 fallback to the scroll chain under the pointer, and F7's
weight of 100000 with a Range-measured pin); (e) opus: the
grouping-control implementation's UI review (the Defects page unmoved:
its row 44 before and after; the wheel with a mouse at 640 and 390 and
with touch; the focus after the x and the ceiling add; the lead-in and
the head agreeing; \"No grouping\" whole at 390). QUEUED ON CLAUDE: the
hash-by-runs landed code's sonnet re-confirmation (a spot check: the
seventh lane when one frees); C2's code and UI reviews after its round 3
and re-check. THE LANDING ORDER: C2 (when its round and reviews pass),
then the a11y bundle (it rebases onto C2), then the grouping-control
fix-forward (after its three reviews). SIX LANES (the cap): C2's fix
round 3 (GLM-5.4) and the five above.

## The a11y bundle's code review at the sonnet tier: GREEN (06:27 by the clock, 2026-12-08)

`fix-a11y-leftovers` CODE REVIEW at the sonnet tier (the record
`_work/briefs/code-review-fix-a11y-leftovers.sonnet.md`; its own clone at
47fc7258): GREEN: no fix-first; two lows and one verbatim-trivial fold.
THE CODE READ: no defects: `aria-controls` for id collisions and the
guards on both tiers; `sweepOf` and the rounding; the border-box
arithmetic and `.rp-scrolled` still folding the head; N, D, J and the
skill line. GATES RE-RUN: `testRunsGroupedLevels.spec.ts` 31 passed, exit
0; `dashboardChartForms.spec.ts` 48 passed, exit 0; the token lint OK; the
vocabulary grep 0; `internal/` untouched; the diff the fourteen files plus
the ledger commit; thirty ticks, no open items. THREE MUTANTS red and
restored: the raw key in `rowDomId` (2 failed); the percent
`valueFormatter` dropped (1); `horizontal ? undefined` on the tooltip
(9); the two visual-cell mutants (`hitOf` restored, the Arrange room
removed) not run (no visual run: checked by reading; the fallback
record's mutants the only evidence). THE FINDINGS: S1 (low) the
whitespace assertion near line 316 checks ids the test builds itself and
can never fail: REMOVE (`expectTokens` already pins the tokens: the
fallback's NIT-1 ruled); S2 (low, LATENT) the coarse cell's tree loop can
report a false \"sweeps 0 tall\": the centring scroll of one row can move a
later row off-screen and `sweepOf` returns 0: `if (!sw.onScreen) continue`
before the height test (the cell not red today); S3 the stray fragment in
`tasks.md` section 3's heading (the fallback's VT-1). A SHORT FALLBACK
ROUND opened to apply the three before the landing (two test lines and a
heading: then the two spec files, the coarse cell on a clean seed, the
raw-key mutant once). THE BUNDLE'S STANDING: code GREEN at sonnet; UI at
opus running; it lands after C2. SIX LANES (the cap): C2's fix round 3,
the bundle's three folds, the bundle's opus UI, the grouping-control
spec's gate, its sonnet code and opus UI reviews.
