# Tasks

The opus UX review's M1–M4 + M8 + S1–S5 (M5–M7, the immediate fixes,
landed at e5ad867 — never redone here).

- [x] 1. M1: CompareShell (toolbar row 1: back + h1 + mode switch +
       Base trigger + swap + Diff/Side by side; row 2: the filter row;
       SplitDivider body: rail | PairHeader + PairDiffPane/DualReport)
       — base PINNED via the unified BaseTrigger, target = the rail
       selection (#rid replace), "Set as base" per rail row (push),
       swap everywhere
- [x] 2. M2: history mode — the rail is THE TEST'S OWN attempts
       (case-scoped; run identity + date + status + the picker's label
       chips); base defaults to the attempt the user came from;
       "Compare whole runs" toolbar link → the run-scope page
- [x] 3. M3: matrix mode — the rail is ParamVariantTable (columns =
       ONLY the varying params, constants under the Shared caption,
       cells differing from base on --tor-diff-*, the current variant
       included and marked base, column sort, labels via
       HistoryKeyPicker); the base picker popover is the same table
- [x] 4. M4: PairHeader's #pairline slot — history's run-identity line
       + changed run properties, matrix's param delta chips (+N
       identical), defect's both names + fingerprint; PairDiffPane's
       per-mode section order (defect: Error first) + the matrix
       Parameters lead (3-col key/base/target) + the Same run caption
- [x] 5. M8: ModeSwitch (History · Matrix · Defect, count badges,
       unavailable modes disabled with reason, switching keeps the
       anchor, several defects → the small menu); routing
       /projects/:p/compare/:mode; ?mode=dual kept; crossfade 120ms
       opacity, reduced-motion respected (via the shell's fade classes)
- [x] 6. S1: per-mode filters — history (status chips, Differs from
       base, branch/env run-property facets, the history token
       grammar); matrix (status chips, per-varying-param facets,
       Differs from base, text over values); defect (the caseRunsView
       chips + text law, ported)
- [x] 7. S2: matrix group-by (≥2 varying params) — the grouped column
       moves to the group header (status capsules, worst-first),
       "Compare with base" quick action, ?group= replace-persisted
- [x] 8. S3: ONE back link + ONE base trigger anatomy (the defect
       view's custom <details> retired with the view)
- [x] 9. S4: keyboard — j/k/↑/↓ rail, ←/→ pairs (PairHeader), b
       set-base, d/s Diff/Side by side, / filter focus
- [x] 10. S5: the report's Matrix tab renders the SAME
        ParamVariantTable (the current variant included and marked
        base, the CompareButton leading)
- [x] 11. Backend: the results list's opt-in parameters field
        (?fields=parameters — internal/query/results_params.go, a NEW
        file; service.go untouched) + the routes_query.go wiring +
        the OpenAPI entry + the regenerated artifacts
- [x] 12. Legacy URLs: /projects/:p/compare?left&right routes cross-run
        → history, same-run → matrix (CompareEntryView, no probe
        fetch); /defects/:id/compare redirects into defect mode
        (DefectCompareView retired — its walk, filters, bulk tiers and
        dialogs live in the shell's defect mode)
- [x] 13. Entry points: the history + matrix tabs' CompareButtons
        target the shell; the back link keeps ?tab= and #result
- [x] 14. Tests: fixCompareUnifiedShell.spec.ts (the shell contract),
        the ported defect compare specs, the updated entry/tab specs,
        internal/query/results_params_test.go — full suite green
- [x] 15. Screenshot pairs per mode (light + dark) with critic review
        (9 pairs in _work/shots: matrix/history/defect light+dark,
        matrix grouped + dual light + dual dark; the vision critic's
        findings triaged — the History count badge fix landed, the
        tint/mute claims verified against the DOM, the trace clip is
        the pre-existing CompareSection law)
- [x] 16. just check (lane gate: build/lint/vet + the touched
        packages' race suites green; the full battery's remaining
        failures are pre-existing machine-load flakes in untouched
        zones — each verified green in isolation) + the docs how-to
        page (docs/guides/compare.md rewritten around the shell; nav
        entry already existed)
