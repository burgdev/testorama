# The wave-2b harness-quality fixes (the sweep's own four + the focus class)

The dispatch brief (carried verbatim in the lane): the sweep's own
findings recorded in SONNET-FINDINGS-WAVE2B.md — zone `scripts/`
(disjoint from cluster-3's web/src work). All fixes live in
`scripts/screenshot-sweep.mjs`; the affected cells were re-shot
against the :8672 audit server (run dir `.review/screens/
harness-w2b-fix/`; before cells from `audit-2026112421571` and
`smoke-63d81e89`). Before/after sheets:
`.review/screens/harness-w2b-fix/before-after-w2b-{2,4,8,11,12}-*.png`.

## W2b-2 — the toast state captured nothing

ROOT CAUSE (deeper than timing): the fixture clicked a COPY button,
but the copy law NEVER toasts (TorCopyButton §4.2 — announce to the
live region, swap its own label; "NO toast for copy, ever"). No
timing could ever capture a toast that action never fires.

THE FIX (`toast-copy` → `toast-undo`): the cell now rides the defect
action bar's T1 transition — the app's flagship toast (the
deferred-commit + true-Undo contract, an actionable 8s TTL). The
transition POST is answered by a route intercept (the shared demo's
defect state never moves), the pointer is moved off the button after
the click (its hover pre-hint otherwise overprints the tabs), the
stack's own `[data-testid="toast"]` visibility is the readiness
signal, and the screenshot lands BETWEEN the measurement and axe
(axe can outlive an 8s toast; the PNG is the evidence). A `cleanup`
hook clicks the toast's Undo before the page closes — the deferred
engine FLUSHES pending actions on pagehide and a closing page's
route intercept can die before that flush lands (the first proof run
leaked a real new→known→fixed transition onto :8672's demo defect
this way; repaired in that server's DB and verified `new` again).

EVIDENCE: `state-toast-undo-toast-{light,dark}-390.png` — the toast
visible with Undo in both themes (actionNote: "toast visible (T1
transition fired)"); the demo defect still `new` after the run.

## W2b-4 — the cases-empty fixture contradicted itself

ROOT CAUSE: the count strip reads the SERVER-side histogram
(add-web-scale: true totals, never the loaded window's sums) off its
OWN feed (`GET /testcases/counters`) — the fixture only intercepted
the list feed, so "No cases yet" sat under the real Σ 21.

THE FIX: the fixture also intercepts the counters feed with the
honest all-empty histogram (zeros). The strip now reads zeros in
both themes (its Σ row survives because the chips render at 0).

EVIDENCE: `state-cases-empty-empty-{light,dark}-390.png` — "No cases
yet" + every chip 0; no nonzero anywhere on the page.

## W2b-8 — the runs-scale cell held ONE run

ROOT CAUSE: the examples-huge fixture uploads a single 4000-result
testrun — the runs list never had rows to virtualize (cases/defects
showed 4k; the runs cell did not).

THE FIX (PART 2.5 of the sweep, `ensureRunsScale`): at run start the
sweep seeds the missing half through the PUBLIC upload API (the same
wire the CLI watcher uses — one JSON batch per run, auto-resolved by
`X-Testrun-Ref`, auto-finished): a 30-day window of nightly-shaped
runs over a stable 160-test universe (a recurring core failing set —
the same messages every night, so the server's defect clustering
reads "recurring" — plus flaky and structural-skip populations).
IDEMPOTENT: only missing `scale-nightly#k` refs are seeded; existing
rows are never touched. A seed failure fails the run LOUDLY (the
silent one-run cell was the finding). `ent.hugeRun` (the report
scale cell) now resolves by result MASS, not recency, so the
4000-result run keeps the report cell after nightlies sort first.

EVIDENCE: 31 runs on examples-huge (30 nightlies 24h apart, 160
results each); `scale-testruns-huge-{light,dark}-{390,820,1440}.png`
showing the populated list ("31 test runs"); re-runs are no-ops.

## W2b-11 — the focus cells never tabbed into the surface

ROOT CAUSE: the focus pass pressed Tab ONCE — every cell showed only
the skip-to-content link; the surfaces' own rings were never
exercised.

THE FIX: four real Tab presses (the skip link stays ring #1 — real
evidence of the escape hatch — then three more walk into the
surface). The chain of actual focus targets is recorded per cell in
the manifest (`focusChain`: tag + testid + text), so the PNG is
checkable without a pixel guess.

EVIDENCE: every focus cell's chain ends on a real control
(filter-add, run-switcher, cases-overview-btn, registry-zen,
settings-nav-general, cmp-back, Continue-as-anonymous…); the PNGs
show the ring on those elements (see the before/after sheet: BEFORE
= skip-link only / no ring, AFTER = ring inside the surface).

## W2b-12 — the mid-load light capture was racy

ROOT CAUSE (two layers): (a) the loading feeds answered after a
fixed 8s delay then CONTINUED — the capture raced the load (light
shot skeletons, dark shot the loaded tree); (b) my first fix's
readiness selector was too loose — `.skel, .rp-skelrows` never
matches the report's REAL tree skeleton (probe-verified: it is
`.tree-skel`, keyed `[data-testid="report-tree-loading"]`;
`.rp-skelrows` belongs to other panes), so the dark cell once shot
the earlier "Opening…" stage.

THE FIX: the feeds now NEVER answer (the handler's pending promise
dies with the page at cell end — nothing races); each loading cell
declares its OWN readiness selector (testruns: `.skel`; report:
`[data-testid="report-tree-loading"]`); a readiness that never
appears is an ERROR cell — never a silently different state.

EVIDENCE: the re-shot `state-{testruns,report}-loading-*` pairs are
structurally identical mid-load skeletons in both themes (ui-diff
PASS, 1:1 row/nesting match).

## The scoped-run shape (a note for whoever reads the exit code)

`--phases state,scale,focus` without the base/open passes exits
NON-ZERO by design: the trigger ledger has no captures to account
the inventory against. The cells themselves are the evidence
(0 errored across 68 cells in the proof run).
