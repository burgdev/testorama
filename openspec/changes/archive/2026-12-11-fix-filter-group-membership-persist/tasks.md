# Tasks — fix-filter-group-membership-persist

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed (opus; round 1 written on
GLM-5.4) BEFORE any implementation; the code review (sonnet: a Go write
path; by mutation, A9) and the UI review (A18: the member chips render for
the first time and widen at 390) run in parallel on one commit (A10); a
fix-first verdict gets one fix round to the same implementer (A7);
implementers never commit: the master lands by strict pathspec, then the
committed tree is re-checked. Commands through the devtool (`just dev ...`),
never raw `pnpm`; the web unit slice by hand with `--maxWorkers`; `dev lint`
ONCE, at the end; never two compile-heavy gates at once in the lane.
Symbols, not line numbers (A4); the test mechanics are the implementer's.
ONE LANE over ONE zone map (design 6). THE WORLD every cell reads: the
lane's own server on its private port and a clean seed, through the public
API (design 0). THE BRIEF's PREMISE IS CORRECTED BY THE MEASURE (the
proposal): the scope-group roads stand as the tip has them; the discarded
write is a `groupId` outside the group scope; the wrong wire is the Settings
editor's; the chooser is NOT this change's.

## 0. The before, on the tip

- [x] 0.1 The Go pins (design 4: P1 to P7 in
      `internal/query/filter_scope_group_test.go`, P8 and P9 in
      `internal/server/it_filter_scope_group_test.go`), written first and
      run on the tip by `dev test
      'TestSavedFilterScopeGroupWrites|TestSavedFilterOpenAPIDeclaresTheScopeGroup' <pkg>`.
      ORACLE: RED at P1 (200, not 400), P2 (403, not 400), P4 (201, not
      400; its editor leg 403, not 400), P5's last leg (200, not 400), P8
      (403, not 400) and P9 (neither field declared); GREEN at
      P3, P6 and P7.
- [x] 0.2 The unit pins (design 4: W1 to W5 and W2b in
      `web/tests/filterGroupsEditor.spec.ts`), written first and run on the
      tip. ORACLE: RED at W1 (the body carries `groupId`, no `group`), W1b
      (no chip after a fresh mount), W1c (a chip and a success note over a
      write that stored nothing), W2, W2b (the chip removed and a success
      note over an unassign the server did not store), W3 (no chips, every
      filter under Ungrouped); GREEN at W4 and W5.
- [x] 0.3 The journey cell (design 4: J1 in
      `web/tests/journey/settings-filter-group-membership.e2e.ts`) and the
      floor's leg (F-journey), written and run on the tip against the
      lane's server. ORACLE: RED at the reload (the chip gone, both filters
      under Ungrouped); at 390 touch the remove hits 12 by 15 and a one-chip
      group row stands 37; a five-member group's chips, widened by the
      floor, wrap to two lines 24 px apart (ten wrap as written); at 1440
      with a mouse the remove hits 12 by 15.
- [x] 0.4 The BEFORE pairs for the UI review: the Settings' Filters section
      at 1440 (mouse, light) and 390 (touch, dark), a chip painted after a
      pick, the same page after the reload, the remove's hit box read; a
      fifth frame at 390: a five-member group, its chips wrapped, the hit
      boxes read.

## 1. The server (Z1, Z3)

- [x] 1.1 `UpdateFilter`: the refusal after `getFilterRow` and before
      `contentChange` (design 3): a non-empty `groupID` whose scope after
      the body is not the group scope answers `errScopeGroupOutsideScope()`.
      The re-scoping branch is NOT touched.
- [x] 1.2 `CreateFilter`: the same refusal after `validFilterScope`, before
      the role check. The new helper's message and guidance name the
      `group` field; no em-dash (UI copy).
- [x] 1.3 `UpdateFilter`'s doc comment states the promise; the OpenAPI's
      `FilterBody` names `scope` and `groupId`, `SavedFilter` those and
      `owner` (`groupId`: the scope group, read with `scope: group` only;
      `owner`: read back), the PUT's description states the refusal; regenerate
      `api/openapi-v1.json` by `dev openapi` (never by hand). P9 pins the
      document's content (design 4: THE DOCUMENT).
- [x] 1.4 GATES: 0.1's two runs GREEN; `dev test
      'TestOpenAPIGolden|TestOpenAPITableMatchesMountedRoutes'
      ./internal/server` GREEN; the standing neighbours GREEN
      (`TestSavedFilterScopes$|TestFilterGroupsAndSavedFilterGroups|TestLegacySavedFiltersStayProjectScoped|TestSettingsExportImportProject|TestEffectiveSettingsResolution`
      in `internal/query`;
      `TestSavedFiltersCRUD|TestSavedFiltersProjectIsolation|TestSavedFilterScopesIT`
      in `internal/server`).
- [x] 1.5 THE MUTANTS (design 4, A9): M1 to M12, one per build, each
      restored: each reds exactly its named pins (M1: P1, P2, P5, P8; M2:
      P2, P8; M3: P3; M4: P4; M5: P5, P6; M6: P7; M7: P5; M8: P6; M9: P6;
      M10: P5, P6; M11: P4, P8; M12: P9). The lane's log names each run.

## 2. The wire (Z4, Z5)

- [x] 2.1 `FilterGroupsEditor.vue`: `groupFilters(g)` reads
      `f.group === g.name`; `ungrouped()` keeps every filter whose name
      matches no filter group; `assignToGroup` PUTs `{ group: g.name }`,
      replaces the row by the answer and speaks success only when the
      answer carries the group; `unassign` PUTs `{ group: "" }` the same
      way, its success spoken only when the answer is a row carrying NO group
      (design 2, W2: the field absent on the row or empty; an answer with no
      row is another answer: an error). The template calls
      `groupFilters(g)`. No style value moves.
- [x] 2.2 GATES: 0.2's run GREEN (8 of 8); the standing cells of
      `settingsProjectPlane.spec.ts` and `designSystemLaw.spec.ts` GREEN
      beside it; `vue-tsc -b` and eslint clean on the two files.
- [x] 2.3 THE MUTANTS: w1 to w5 and w8 (design 4), each red exactly its
      named pins (w1: W1, W1b, W2; w2: W1b, W2, W2b, W3; w3: W1c, W2b; w4:
      W1c; w5: W5; w8: W2, W2b).

## 3. The floor (Z4, Z5, Z6)

- [x] 3.1 The chip's remove wears `tor-hit`; under the host's
      `(pointer: coarse)` block it takes `min-width: 44px`, `.grow` takes
      `min-height: 44px` and `.group-members` takes the row-gap that keeps
      its chip lines 44 apart (design 2, F1: `TorFilter.vue`'s D-B shape,
      the `.ung-row` precedent and the wrapped-lines measure; a comment
      cites them); under `(pointer: fine)` the remove wears a transparent
      24 by 24 inset (the STYLEGUIDE's first clause: nothing painted moves;
      never outside a media query: a bare component `::before` wins the
      cascade over `.tor-hit::before`). At 1440 nothing painted changes.
- [x] 3.2 F-unit, the source pin: the remove carries `tor-hit`; the coarse
      block names `.member-x` with `min-width: 44px`, `.grow` with
      `min-height: 44px` and `.group-members` with the row-gap (GREEN after
      3.1, RED before it and under w6, w7 and w9).
- [x] 3.3 F-journey at 390 touch, both themes: every remove hits at least
      44 by 44 (walked from its centre while the hit stays inside it),
      every group row stands at least 44 tall, a REAL tap 3 px inside the
      remove's right edge removes the chip, a five-member group's chips
      wrapping included (the second seeded group); at 1440 with a mouse the
      remove hits at least 24 by 24 and the chip's painted box is as
      written. ORACLE on the tip: 12 by 15 and 37 (design 0's measure);
      under w9 (the pitch dropped): 44 by 24 on the wrapped group's removes
      with one under them on the next line (design 2, F1's measures).
- [x] 3.4 `settings-filters-floors.e2e.ts` (the phone batch's cell: three
      ungrouped rows) read once and run: GREEN, untouched.

## 4. The journey and the handoff (Z6)

- [x] 4.1 J1 GREEN on the lane's build: the membership survives the reload
      at 1440 and 390 in both themes; the remove returns the filter under
      Ungrouped after a reload; zero failed fetches.
- [x] 4.2 THE AFTER pairs for the UI review: the same five frames as 0.4
      after the change, with the hit boxes read again; the manifest names
      each pair.
- [x] 4.3 THE HANDOFF: the files-touched list COMPLETE (the master's
      pathspec: Z1 to Z7, the two deltas among them); the mutants' runs;
      what the spec was silent on and the lane's decision.

## 5. The deltas and the gates (Z7)

- [x] 5.1 `python3 ~/.tmp-ci/fgm-spec-logs/cont/build-deltas.py --check`:
      the two deltas on disk equal
      their derivation from the main spec AT THE LANDING; the lost words 0
      and 0. THE SCRIPT READS THE LANE's CLONE (`~/.tmp-ci/fgm-spec`), not
      the landing tree: the clone stands at the landing's tip first (its
      deltas and main specs the landed bytes), or the check proves nothing;
      a fold into a delta is a fold into the script's own span too (it
      derives them).
- [x] 5.2 `openspec validate fix-filter-group-membership-persist --strict`;
      `bash scripts/check-vocabulary.sh`; `dev typos` at the recorded count
      2.
- [x] 5.3 `dev lint`, ONCE, at the very end of the lane.
