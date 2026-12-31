# Tasks: effective-version-label

Rulings (F, S, P, W), cells (C, U, J) and mutants are in `design.md`. Each cell is written first
and seen red, then the code. The lots land apart, lot 1 first; the change stays open, its deltas
unapplied, until lot 2 lands. The implementer never commits. `dev lint` once, at the end of a lot.

## 1. Lot 1: the server

Lot note (2026-12-30, the implementer): tasks 1.1 to 1.9 done in the lot 1 lane
on `main` `45b6920d` merged over the approved spec `ff7a066c` (the merge clean;
`api/openapi-v1.json` recut with `dev openapi` over the late-answers recut). The
cells C1 to C5 are `TestCaseVersionLabel*` in `casedesc_test.go` (red at the
base by build: the read did not exist); C6, C7, C3's, C4's and C5's word of
the body, C8 and C9 are `TestEffectiveSettings*` in `it_settings_test.go` (red
at the base by assertion). Twelve mutants, each red and restored by sum. C8
reaches the handler's own project check through the instance admin's ask
for an unknown project: the middleware's no-leak 404 answers a scoped reader
before the handler runs. `dev check` stopped red on `internal/auth`'s
`TestIPRateLimiterNoSweepPastThreshold` (a wall-clock bound on a loaded
box; green alone), so the whole `query`, `server`, `db`, `ingest` and
`ops` suites are the train check's.

- [x] 1.1 Cells C1 to C5 in `casedesc_test.go`, red at the base.
- [x] 1.2 The resolver gives the plane and the secret flag; both callers use it (S1, S3 to S5).
- [x] 1.3 Cells C6 to C8, and what C3 and C4 say of the body, in `it_settings_test.go`, red at the
      base.
- [x] 1.4 The handler writes `caseVersionLabel` beside `data`, after the project check (F1, S6).
- [x] 1.5 The API reference: the field (`global` named as the instance's row, F4), the list's
      source words, the route's description (F5); the two committed copies recut together (C9).
- [x] 1.6 The guide's ladder sentence (`org` is the list's fourth tier; the instance's rows
      stand outside the list) and its paragraph on the effective read: the field, its three
      sources, the `null`.
- [x] 1.7 Every mutant of C1 to C9 red, the source restored by its sum.
- [x] 1.8 The focused families: the case description, settings, route-matrix and API reference
      tests; `internal/auth` and `internal/query/settings.go` unchanged in the diff.
- [x] 1.9 The gates: `dev build`, `dev check`, `openspec validate --strict`, typos, vocabulary,
      lint.

## 2. Lot 2: the web

Lot note (2026-12-30, the implementer): tasks 2.1 to 2.7 done in the lot 2 lane
on `main` `5c9d3c89` merged over the approved spec `ff7a066c` (the merge clean;
`main` moved on to `5eeac491` while the lane ran, touching nothing under `web/`
or this zone). Lot 1 was not in the tree, so the journey cell and `stageLabels`
stage the new field on the wire, as the design provides. U1 to U8 are the cells
of `caseVersionLabelForm.spec.ts`'s last describe (U4 and U5 share the four
unknown answers); J1 is `J1 maintainer project labels` in
`settings-sections.e2e.ts` at 390 and 1440 in light and at 390 in dark. Nine
mutants, each red and restored by sum. The pair, the gates and the decisions
where the spec was silent are in the lot's handoff.

- [x] 2.1 J1 in `settings-sections.e2e.ts`, red at the base; the base side of the pair shot, before
      the assertion.
- [x] 2.2 Cells U1 to U8 in `caseVersionLabelForm.spec.ts`, red at the base where the behaviour is
      new.
- [x] 2.3 The form reads the effective answer at the project scope, and the instance row only under
      an override (W1, W2); the guard for an unknown value (W4, W5); the Global tab as it is (W6).
- [x] 2.4 The cells that move: the project-scope cells of the two unit files, `stageLabels`; each
      changed assertion named in the handoff.
- [x] 2.5 Every mutant of U1 to U8 red, the source restored by its sum.
- [x] 2.6 The after side of the pair, sums and axe in one manifest.
- [x] 2.7 The gates: `settingsShell`, the law specs, the token lint, the Labels cells of both
      journey files, the type check once, `openspec validate --strict`, typos, vocabulary, lint.
