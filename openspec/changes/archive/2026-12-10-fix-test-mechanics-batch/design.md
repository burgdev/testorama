# Design — fix-test-mechanics-batch

The batch law (the master's statement, verbatim): "LIKE ITEMS BATCH
INTO ONE CHANGE: one proposal, one spec with a section per item, one
implementation lane, one code review; NO UI REVIEW because the batch
moves no pixel under web/src (its proof at the landing: an empty diff
under web/src unless an item names a product file, which then RETURNS
to the queue instead)."

One lane, one code review (GLM, the routine tier, by mutation), one
landing by strict pathspec over `web/tests/**`; the proof is an EMPTY
`git diff` under `web/src`. Each section: the finding (the ledger's
words), the measure (the cell on the tip), the ruling, the pins and
mutants, the zones.

## 0. The red unit spec on the tip (absorbs `fix-tor-meta-line-intent-token`)

**Finding** (the ledger, 2026-12-08 and 2026-12-10): the spec is red
on the tip — "a styleguide section's selector, .sg-pill, reads a
status hue without a ledger entry" — red since C1's landing
`7952ba49` (unify-defects-runs-look, which added the section's
rich-item demo), outside every landing check's 48-file list; "RAISED
to the front (a red unit spec on the tip)". The gate's law (the
spec's header): "ANY selector that reads a
--color-status-(failed|broken|passed)-* hue fails the build unless it
is EXPLICITLY named in one of three ledgers".

**Measure** (this lane, vitest by hand, on the tip): 4 passed,
1 failed; the offenders exactly
`src/views/styleguide/sections/TorMetaLine.vue:113 [.sg-pill]` and
`:114 [.sg-pill]` — the demo pill's `background:
var(--color-status-failed-bg-subtle)` and `color:
var(--color-status-failed-text)`.

**Ruling — THE LEDGER ENTRY (STATUS_TRUE), no product edit.** The
demo pill is the styleguide twin of the facts-line state pill: the
product renders that pill through TorMetaLine's item slot as
`DefectStatusGlyph` variant `pill` (DefectHeader.vue), whose
`.statepill.tone-failed` paints THE SAME TWO TOKENS and IS ledgered:
"V3 state pill: the tinted fill names the defect state (New and Open
ride the failed tone)". The section's pill shows "Open" — its twin's
exact reason. The entry:

```
'src/views/styleguide/sections/TorMetaLine.vue': {
  '.sg-pill': "the styleguide's demo of the facts-line state pill (DefectStatusGlyph's .statepill.tone-failed twin, the same tokens): the hue names the shown defect state (Open rides the failed tone)",
},
```

Alternatives ruled OUT: (a) the selector change (the queue's old name
"intent token"): the pill is not UI intent — painting it intent
would misrepresent the product it demos; (b) the spec's stale list:
the gate works as designed ("silence is impossible"); the entry is
missing, not the spec stale.

**Pins and mutants.** The pin IS the entry: test 1 (the ledger gate)
goes green; test 2 (no dead entries) holds it honest. m1 — the entry
deleted → test 1 reds naming the two offenders (the before-red,
replayed); m2 — the section's `.sg-pill` loses its status hues (a
product mutation, the review's own build) → test 2 reds the
dead-entry message.

**Zones**: `web/tests/intentTokenMigration.spec.ts` alone; the
section file is read, never edited.

## 1. fix-character-window-pins (P3) — the sweep

**Finding** (the ledger, 2026-12-09): "26 UNIT SPECS across the tree
carry a slice(0, N) window … THE SWEEP's BRIEF: every slice-window
pin read, its slack measured, each re-cut to a rule parse where a
rule is what it means". The defect class, proven on the quick rail's
own cell (fix-rl-quick-snap-spec): a window pins the length of
whatever stands between its anchor and its content — green at
character 839, red at 1377 with the law unmoved (a comment alone
flips it).

**The standing law** (test-strategy, "The tiers and what each may
depend on"): a web unit pin that reads a style block "SHALL bind
what it asserts to the rule that holds it (the selector, the media
prelude when the rule stands under one, and the declaration in that
rule's body, read by a parse of the rules), never to a window of
characters measured from another rule". The wording already binds
every web unit pin; the sweep is its enforcement, not a new law.

**Measure.** The sweep's first task enumerates the footprint: every
unit spec that reads a product source file's text and asserts a
substring through a character window. The spec lane's greps on the
tip: 30 spec files carry a literal numeric `slice(0, N)`, 21 of those
also read source files; the ledger's count at its tip was 26. Array
and fixture slices are not the class; the enumeration (recorded with
its counts, at the lane's base) is the authoritative measure.

**Ruling.** Each window pin: read (what it means), its slack measured
(the window's end minus the pinned content's end), and re-cut to a
rule parse where a rule is what it means — the quick rail's shape: a
local cssRules reader, the pin naming the selector, the media prelude
and the declaration. Where the window means something else, the
record rules it KEPT with its reason. The product is never moved back
to satisfy a window; no pin's MEANING moves — only its read.

**Pins and mutants.** Each re-cut states its before-red (a comment
grown between anchor and content reds the OLD window; the re-cut
stays green) and its named mutant (the rule's media moved, its
declaration deleted, its selector renamed — red at the cell's
message).

**Zones**: the enumerated spec files under web/tests (the record
names each).

## 2. fix-journey-fixed-waits (P3)

**Finding** (the ledger, the J1 close): "two predecessor journeys
carry fixed waits with no exception recorded: the row semantics'
four, THE TAB TRAP's SIX … QUEUED as fix-journey-fixed-waits (P3:
each converted to a fact wait)". On the tip (grep): the row
semantics' four `waitForTimeout` (300, 300, 400 "the entrance
settles before the scan", 300); the tab trap's six mentions (the
`settle` helper's 450, "Vue's flush and the exit fade (350 ms)",
its four call sites, one direct 450).

**The standing law** (journey-battery, "A journey waits on a stable
fact"): "A journey SHALL wait for a fact (an attribute, a URL, a
scroll position, a count) and SHALL NOT sleep for a fixed time and
then read." The J1 ruling binds the shape: "THE DESIGN IS WHAT IS
WRONG; THE LAW BINDS" — its fix round: "test mechanics alone, each
read waiting one auto-retrying fact … no pin moved".

**Ruling.** Each of the ten sites converts to one auto-retrying fact
wait: the reopen and scan waits read the rows' count or the
entrance's attribute; the settle waits read the exit fade's end (the
panel's count, the element's removal — the fact the 350 ms reached
for); no assertion message moves; no timeout widened (the clock
bounds the fact only); the journeys stay green; `settle` retires or
becomes a fact-waiting helper.

**Boundary, recorded.** The tree's other `waitForTimeout` mentions
(about 120 across 27 journey files, grep on the tip) stand
grandfathered or on their recorded exceptions (the milestone picker's
design 6: "Every read settles past Vue's flush and the exit fade");
the sweep does not touch them; unrecorded debt beyond the ledger's
list is QUEUED, never absorbed.

**Pins and mutants.** The cells are green on the tip (debt, not
reds); each conversion's proof is the mutant that removes the fact's
publication — the converted cell reds where the sleep-masked cell did
not (the J1 shape). The suite's wall-clock does not grow (the J1 fix
ran 16.9 s against the tip's 26.0 s).

**Zones**: `web/tests/journey/run-switcher-row-semantics.e2e.ts`,
`web/tests/journey/switcher-overflow-tab.e2e.ts`.

## 3. fix-ds-runs-narrow-two-line-flake (P3)

**Finding** (the ledger, N2): "the two-line-rows cell as the first on
a freshly restarted server: a seeded testrun's empty title makes its
count null by construction"; "the seed's live-run-44 has an empty
title; the transient height's trigger unmeasured". The cell is
`expectTwoLineRows` in `ds-runs-narrow.e2e.ts`: `evaluateAll` maps
every row with non-null assertions (`.counters`!, `.rl-rate`!,
`.rl-counts`!) and pins the two-line pitch (min height < 44), the
title minimum (flex-basis, 96) and the one-title-x.

**Measure.** The lane reproduces (a freshly restarted scratch server,
a private port, a clean seed, the cell FIRST — the trigger), reads
the failing line, and identifies the row and part (the live run with
the empty title the prime suspect).

**Ruling — pin the fact.** The cell waits for the rows' settled fact
before the shape read (the row set stable across two reads, every
seeded row's counts present); the untitled live run's row is handled
by construction (guarded reads or a named exclusion rule — never a
crash, never a weakened pin). The pins do not move: the pitch, the
title minimum, the one-title-x, the taller-row class.

**Pins and mutants.** Before-red: the flake on the trigger. Mutants:
the settled-fact wait deleted → the cell reds on the trigger; the
exclusion widened to a titled row → the title-minimum pin reds.

**Zones**: `web/tests/journey/ds-runs-narrow.e2e.ts`.

## 4. The defectsPattern flake and the seed's settling

### 4a. defectsPattern (the pattern matcher's flake)

**Finding** (the ledger): "a flake in defectsPattern (once in three
family runs, not attributed)". **Measure**: the spec lane ran the
file twice in isolation on the tip — 20 passed, 20 passed; the flake
needs the family slice's load. The lane reproduces under the family's
conditions (repeat until red), records the failing cell and the
transient (the `settleDebounce` fixed 320 ms the prime suspect).

**Ruling.** The flaky read converts to a stable-fact wait through the
shared helper (`web/tests/helpers/stableFact.ts`) — the
test-strategy law's own shape ("A flake lifts itself": converted to
wait on a stable fact through the shared helper, proven by the mutant
that removes the fact's publication). No assertion moves.

**Mutants**: publication removed → reds; wait removed (the early read
restored) → reds. **Zones**: `web/tests/defectsPattern.spec.ts`.

### 4b. The journey seed's settling

**Finding** (the ledger): "the journey seed's registry settling after
the seeds return (6 to 10 suggestions; the serve script does not
wait)". `seed-journey.sh` exits with `say "done"`; the pattern matcher
settles the queue asynchronously, so the first journeys walk an
unsettled registry.

**Ruling.** The script's tail waits on the settled fact: poll the
triage queue's total until it holds the settled count, stable across
two reads — a bounded clock whose comment states its margin and what
it proves (the timing-bound law). The justfile is NOT touched (the
zone law: the wait rides the script the recipe calls last).

**Mutant**: the wait's fact held back (the script returns at the
unsettled count) → the poll reds the script's exit. **Zones**:
`web/tests/journey/seed-journey.sh`.

## 5. The registry row-name journey's settle poll under load

**Finding** (the ledger, the 10:05 beat): the battery under six
servers, "ONE FAILED: the registry row-name journey … one cell
(grouped by status, dark, 1440): its scroll-settle predicate … polled
for eight seconds and read a gap of 35 … RE-RUN IN ISOLATION … EIGHT
OF EIGHT GREEN TWICE … RULED: a LOAD-SENSITIVE FLAKE of that
journey's settle (a viewport that grows with the page, an
eight-second poll)".

**Mechanism** (read on the tip): `everyRowInView` — an 8-iteration
loop growing the viewport by the measured gap (+ 80), then
`expect.poll(gap)` at the config's `expect: { timeout: 8_000 }`. Under
load the page grows with the viewport (more rows render), the gap
regrows, and the loop plus the poll end with the gap still 35.

**Ruling — WIDEN THE FACT, NOT THE CLOCK.** The settle's fact becomes
"the gap closed AND stable": the poll reads the gap ≤ 2 across two
consecutive reads (the page stopped growing); the growth loop stays
the tip's (a late batch landing between growths is absorbed by the
next; a guard on one no-progress reading threw on that batch — the
code review's probe — and is not landed). The clock stays at 8
seconds; the assertion is unchanged.

**Pins and mutants.** The master's today measures stand (red once in
the battery; green 8/8 twice in isolation). Mutants: a world no growth
closes → the four desktop cells red at the poll, naming the fact; the
stability read dropped → the flake's shape: one transient read passes.

**Zones**: `web/tests/journey/registry-row-name.e2e.ts`.

## 6. The mobileDefectsComments journey's own gate

**Finding** (the ledger, the 09:52 beat): "THE TEST's OWN GATE
confirms a suggestion only when NO open defect exists, and the
journey seed leaves an open defect with zero occurrences, which
defeats the gate … RETURNED to the test's owner (queued): the gate
should confirm when no open defect WITH OCCURRENCES exists."
**Mechanism** (read on the tip, lines 94-107): the gate reads
`/defects?limit=1&state=open` and confirms only when the open total
is 0; the seed's open defect with zero occurrences skips the confirm,
and the plot has no defect with occurrences to label.

**Ruling** (the master's words): the gate confirms when no open
defect WITH OCCURRENCES exists — it reads the open defects'
occurrence counts and confirms when none carries occurrences. The
created defect stays legitimate seed state; the gate stays
idempotent.

**Pins and mutants.** The cell's assertion is unchanged (the plot's
value labels > 0). Before-red: red in isolation on a clean seed (the
ledger's measure). Mutant: the occurrences condition dropped → reds.

**Zones**: `web/tests/journey/mobileDefectsComments.e2e.ts`.

## 7. The entity id spec's one-word typing fix

**Finding** (the ledger, 98ebbd6f's message): "the type server
without the Vue language plugin reads the .vue import through the
shim, so the test's local props interface lacks the index signature
that view demands and reports TS2322 on the mount line … THE ONE-WORD
FIX (the interface as a type alias) QUEUED for a lane." The shim
(`web/src/shims-vue.d.ts`) declares `*.vue` as
`DefineComponent<Record<string, unknown>, object, unknown>` ("The
props type is an index signature on purpose").

**Ruling.** `interface EidProps { … }` becomes the type alias
`type EidProps = { … }`: an object-literal type carries the implicit
index signature that makes it assignable to the shim's `Record`
view; a closed interface does not. The `// pi-lens-ignore: 2322`
comment is removed with it (its cause is gone).

**Measure.** On the tip (this lane): the file's 19 cells green. After:
19 green, `vue-tsc` green, and the lens's live probe (source=lsp,
path-scoped) emits no TS 2322 on the mount line.

**Zones**: `web/tests/ui/TorEntityId.spec.ts`.

## 8. audit-quick-strip-snap-parity (P3) — the audit

**Finding** (the ledger, F-2): "the report's quick strip carries NO
snap at any tier while the registry's snaps at touch (both landed;
the load-flip hazard on the registry unmeasured)".

**The landed rulings, cited.** The report strip (`.rp-quick-scroll`)
carries NO SNAP by fix-mobile-report-regressions task 1 — the file's
own comment: "a snap container that flips from fitting to overflowing
during load … gets Chromium's INITIAL snap — measured live, it lands
on the END of the strip … With snap off the strip rests at 0". The
registry rail (`.rl-quick`) snaps at touch by
fix-grouping-control-and-defect-head's D2, pinned by the quick
rail's re-cut cell (one snap rule under `(pointer: coarse)` alone).
Both asymmetries are deliberate landed rulings with measured bases:
the parity reading closes — lawful asymmetry, not drift.

**The measurement (the audit's remaining leg).** The registry rail's
load-flip, unmeasured: the same live measurement the report's ruling
used — a cold load of the defects registry at a touch tier (a private
port, a clean seed, the first paint), the rail's resting
`scrollLeft` and the first chip's visibility recorded.

**The branches.** (A) Not real (the rail rests at 0): the audit
closes with the ruling and ONE fact pin — a journey cell in
`ds-defects-look.e2e.ts` (the rail's home): a cold reload at a coarse
tier, the rail's resting scrollLeft 0, the first chip fully visible;
mutant: a cold-load scroll of the rail → the cell reds. (B) Real
(the rail lands past its start): the product fix (the report's ruling
shape, web/src) RETURNS to the queue carrying this batch's
measurements; nothing lands.

**Zones**: branch A — `web/tests/journey/ds-defects-look.e2e.ts` (one
cell); branch B — nothing.

## 9. fix-named-card-group-scope (P3) — RETURNS

**Finding** (the ledger): "the card's GROUP scope answers 400 at the
wire without a group chosen (the right id, a server-owned rejection)".
The wire is right; the defect is the save path's UX; the fix is
product code under web/src. **Ruling**: the item RETURNS to the queue
by the batch law (the evidence rides the ledger line at the landing).
**Zones**: none — nothing lands.

## 10. fix-query-deadline and fix-touch-hover-stick — BOTH RETURN

**Findings** (the ledger). fix-query-deadline: "the missing backstop …
a follow-up of its own, the owner's words verbatim" — the query
deadline backstop in Go (past about 150k DISTINCT labelled runs the
set un-hashes again). fix-touch-hover-stick: "the stuck hover square
after a tap (the smallest removal `@media (hover: hover)`)" — product
CSS under web/src. **Ruling**: both fixes are product code; BOTH
RETURN to the queue by the batch law. **Zones**: none — nothing
lands.

## 11. The batch's own proofs and gates

- **The no-pixel proof**: `git diff <base>..<landing> -- web/src` is
  EMPTY (no item names a product file; item 0's exception was ruled
  out; 8-B, 9 and 10 return instead).
- **The zone total**: `web/tests/**` — the sweep's enumerated files,
  the six journey files (ds-runs-narrow, row-semantics, tab-trap,
  registry-row-name, mobileDefectsComments, ds-defects-look), the
  seed script, defectsPattern, intentTokenMigration, TorEntityId.
- **The lane's gates**: the focused cells green (vitest by hand with
  `--maxWorkers`); the named mutants red; `openspec validate
  fix-test-mechanics-batch --strict`; the vocabulary; `dev typos` at
  the recorded count 2; `dev lint` once, at the end.
- **The code review** (GLM, the routine tier, by mutation): the whole
  diff, the mutants replayed on its own clone, the sweep's record,
  the boundary (no file outside the zones), the no-pixel proof.

## 12. The delta's basis (one law's wording moves)

The journey-battery requirement "A journey waits on a stable fact"
carries: "The law binds new journey code and the rows this change
names; the existing fixed waits elsewhere are ledgered in the change's
follow-ups list, not fixed by it." This batch converts the two
journeys the ledger caught landing after the law with no exception
recorded — the LEDGERED debt closes; 22 further post-law sites queue.
The clause is re-cut to state the closed debt and the recorded-reason
rule, with one scenario added ("A fixed wait lands with no recorded
reason"); the pre-law waits stand; the scroll-position scenario is unchanged.
The test-strategy requirements do NOT move: the window law and the
transient-state law bind items 1-6 as they stand; their journey
sub-clause is its own change's history sentence, its class untouched
— the deliberate asymmetry recorded here for the review.

## 13. Hazards

- **The sweep's size** (item 1): the enumeration may find more than
  the ledger's 26 (the tree grew); if the footprint outgrows the
  brief, the item RETURNS at that point (the lane-worker law).
- **The flakes' reproduction** (items 3, 4a, 5): flakes need their
  conditions (a fresh restart, a family's load, six servers); the
  lane reproduces what it can and records the procedure honestly.
- **The boundary** (item 2): the tree's other fixed waits are not
  this batch's; the record names the boundary (a `waitForTimeout`
  grep under web/tests/journey beside the diff).
- **The seed wait's clock** (item 4b): a new bound states its margin
  and proof (the timing-bound law), wide enough for a saturated box.
- **The audit's branch** (item 8): the measurement chooses the branch;
  branch B's return is a ledger line with the numbers, never a silent
  drop.
