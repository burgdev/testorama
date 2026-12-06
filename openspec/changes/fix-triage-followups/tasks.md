# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec is reviewed BEFORE
implementation; a fresh-context code review follows the implementation.

THE REVIEW TIERS. Spec: the opus tier; round 1 is the FALLBACK
profile's verdict (GLM; Claude's window is closed until 13:50), which
opus confirms (A6). Code, by item: 1 sonnet; 2 opus (the audit
writer's bound decides when a row is given up); 3 opus (the security
sweep); 4 sonnet; 5 sonnet. When one lane implements the change, ONE
review at the ceiling (OPUS), each item a section. A re-check round on
sonnet unless it carries a logic change (A6).

A `security` delta: NONE. "Foreign-project isolation is swept, not
per-route" already demands what item 3 brings, and calls an exemption
a known finding "that must be dropped when its fix lands"; no
requirement text changes.

ITEM 6 (the detector breaker's probe class) is RULED, no code (design
6): task 0.2 closes it on the spec review's confirmation.

SEQUENCING: item 5's savepoint and item 1's lock both sit at the
pattern-row write; the lock precedes the savepoint. Items 1, 2 and 5
edit the same entry points: one lane, or two in parallel on disjoint
zones (design 7: A = Z1 to Z3, B = Z4 and Z5). Implementers never
commit; the master lands by strict pathspec and re-checks the committed
tree. Commands go through the devtool; runs are focused; the
whole-package runs and `dev lint` once, at the end, in the quiet window
the master names. Evidence logs live under `$HOME/.tmp-ci/` with the
prefix `trf-`.

## 0. The spec review

- [x] 0.1 THE SPEC REVIEW (opus tier; the fallback profile's verdict,
      opus confirms). It rules on: the lock order, its sets and L1
      (design 1); the two bounds and T1, T2 (design 2); S1 and its
      controls (design 3); the rule by order and P5f (design 4);
      recognise, contain, re-probe and D0, D1 (design 5); ITEM 6's
      RULING (design 6); the three deltas; the tiers; the open
      questions (design 8). ORACLE: the review record;
      `openspec validate fix-triage-followups --strict` valid; the
      vocabulary gate (a grep for the forbidden word in the change: 0).
- [x] 0.2 ITEM 6 CLOSES on 0.1's confirmation of design 6: the ledger
      line "the detector breaker's own probe class" closes at the
      landing (task 7.2), by ruling. No code, no test.

## 1. Item 1: the lock order (Z1, Z2; tier sonnet)

- [x] 1.1 `lockDefectRowsTx` and its six call sites with the sets of
      design 1.2; L1 `TestPatternSaveLockOrderOnPostgres` with its seven
      legs (design 1.3). ORACLE: `dev build`; L1 green where docker is
      (its skip named otherwise); M1 applied one writer at a time, each
      leg red at step 3 and, where the row routes live attaches, at
      step 4, then reverted, each log named in the report; the SQLite
      controls green focused (U1, I1, P3, P5 and the custom-pattern
      families).

## 2. Item 5: the honest 409 (Z1, Z2; tier sonnet)

- [x] 2.1 R1 in `verify.go`; R2's savepoint helper around the five
      pattern-row writes; the merge's skip. ORACLE: D0 green; D1's five
      legs green where docker is; M5a red on D0 and on D1's every leg;
      M5b red on D1's four legs and its merge leg; each mutant run
      once, reverted, its log named; `TestCustomPatternDedup409` and
      `TestFixReactivationDedupIs409` green.

## 3. Item 2: the bounds (Z1, Z2, Z3, Z4, Z5; tier opus)

- [x] 3.1 B1: the eight pattern verbs under `patternSaveBudget`, opened by
      `beginPatternSaveTx`; the 503 `pattern-save-timeout`; the audits
      and the reload on the caller's context. ORACLE: T1's legs green
      with its control leg; M2a applied one verb at a time, that verb's
      leg red under the watchdog, reverted, each log named.
- [x] 3.2 B2: `Record` under `auditWriteBudget`. ORACLE: T2 green; M2b
      red under the watchdog; the auth audit families green focused.
- [x] 3.3 The OpenAPI table: the pattern verbs' descriptions name the
      503; the golden regenerated with `dev openapi`. ORACLE:
      `TestOpenAPIGolden` green.

## 4. Item 4: P5 by order (Z2; tier sonnet)

- [x] 4.1 The judgment by order, shared by the package scan and P5f
      (design 4.2). ORACLE: P5f green on (a) to (g); M4 red on (a)
      alone; the package scan green on the tree (a red is a finding
      for the master, never a relaxed scan).

## 5. Item 3: the icon route's probe class (Z4; tier opus)

- [x] 5.1 S1 with the three spaces, the foreign-org session and the
      controls; the pipeline test's byte-identity; the exemption and
      its comment deleted. ORACLE: `TestSecuritySweepForeignProjectIsolation`
      green focused with the route in its log; `TestSpaceIconPipeline`
      green; M3 in both forms red, reverted, each log named; the
      control run (S1 removed, the exemption deleted) reds "has no
      probe class".

## 6. The docs (Z5)

- [x] 6.1 `docs-site/docs/guides/defects.md`: beside the dedup line,
      the 409 on every engine and the 503 `pattern-save-timeout`
      (nothing changed; retry). `docs-site/docs/developers/index.md`:
      beside the write-pool bullet, the audit writer's bound (a write
      the pool cannot serve in 30 s is given up and logged). ORACLE:
      `dev docs` strict build green.

## 7. The code review and the landing

- [x] 7.1 THE CODE REVIEW (OPUS tier; one review, each item a
      section). It checks: the lock sets complete against the writes
      (item 1); the 409 mapped with the transaction usable, the merge's
      skip on both engines (item 5); the budget bounds the transaction
      and nothing after the commit, the caller's cancel unchanged, the
      audit writer's bound and its failure law (item 2); the by-order
      rule and its fixture (item 4); the probe class's byte-identity
      and its controls, no relaxed sweep (item 3); the mutants re-run
      (A9); THE UNTOUCHED SET: `git diff` shows no change under
      `internal/db`, `web`, the breaker files or the `routes_*.go`
      handlers. ORACLE: the verdict; a fix-first verdict gets a fix
      round to the same implementer (A7).
- [x] 7.2 THE MASTER LANDS by strict pathspec (Z1 to Z5 with the dated
      OpenAPI copy, and this change's directory), then re-checks the committed tree: the
      SQLite pins focused; the Postgres pins where docker is; `dev
      lint` once, at the end; the heavy runs in the quiet window the
      master names. ORACLE: the logs; the ledger lines (A12): the five
      items closed by name, item 6 closed by its ruling; the residual
      `fix-pg-deadlock-answer` routed by name.
