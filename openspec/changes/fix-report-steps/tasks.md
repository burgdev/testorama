# Tasks

- [x] 1. The stages: collapsible + durations + the default (setup/teardown
      collapsed) + the documented expansion rule (Allure-verified)
- [x] 2. Per-step durations + the collapsed-subtree totals
- [x] 3. The fixture fade: the timestamp-window detection (verified on
      real allure2 output), the fade + note + the toggle
- [x] 4. The header duration row (icon, the three values, fades,
      mobile) + Severity text hidden on mobile
- [x] 5. The subtitle parity: the full-name copy chip (Allure's pattern)
- [x] 6. The generator: 10-level hierarchies, large stages, first-only
      shared fixtures
- [x] 7. The Preferences link in the user menu (above Settings)
- [x] 8. Gates: the parity pairs (ours vs the vendored Allure, same
      run), the fade demo, the mobile pairs, the suites

## Fix round (the sonnet review — 5 must-fixes + perf + lint)

- [x] F1. The span inflation: stage spans exclude SHARED stages
      always (the eye toggle never flips a span — a visibility
      choice, not a cost redefinition; ruling recorded in the
      proposal §4 and the spec scenario)
- [x] F2. The owner fade: earliest-start witness owns a before
      window, latest-stop owns an after window — the owner never
      fades (TestSharedStageMarking pins it)
- [x] F3. The nested time gap: the window index + the fade read
      time:{start,stop} with stepTimes' precedence; the witness count
      is per-DISTINCT-result (TestSharedStageMarkingNestedTime /
      …DistinctResults)
- [x] F4. The nested button: the shared toggle is a SIBLING of the
      head button in a steps-head-row flex wrapper (both stages)
- [x] F5. The formatter port: the day unit + the %24 hour wrap
      (web/tests/formatDuration.spec.ts pins the oracle)
- [x] F6. The perf: the typed stagedCarrier decode replaces the
      full map[string]any tree (bench numbers in the proposal §5)
- [x] F7. The token-lint red: --tor-space-10 (40px) defined in
      tokens.css (S1b zone, additive — flagged for the master)
