# add-pin-to-cli-and-ui tasks

The order is the design's sections. Each cell is written FIRST (red on
the mutant), then the code, then the cell green. Focused cells run
through the devtool (`dev test <Focus> <pkg>`); `dev lint` ONCE at
the end. NEVER commit. All rulings live in `design.md`; this list is
the implementer's steps, not the work itself.

## 1. The row state (the seam every consumer reads)

- [x] 1.1 THE CELL FIRST (red on M7): a query-plane cell pinning that
      a pinned run's list and detail rows answer `pinned: true`, an
      unpinned run answers `false` (never omitted), and a hidden
      pinned run answers `true` under the show-hidden read.
      (evidence: internal/query/pinned_test.go; red at the base (1-1-cell-red-at-base.log: the seam answers no pinned), green under the devtool (1-2-cell-green.log))
- [x] 1.2 THE SEAM: the run column list, its scan and the
      `TestRunItem` wire type gain `pinned` (always populated, the
      hidden block's own law); the grouped rows carry no field.
      (evidence: the seam in internal/query/service.go; M7 red (m7-mutant-red.log), restored byte-identical)
- [x] 1.3 THE WEB TYPE: the web run type gains `pinned`.
      (evidence: web/src/api/types.ts)

## 2. The screen control (the report)

- [x] 2.1 THE CELL FIRST (red on M3, M4, M6, M8): the report view's
      component cell — the item's two states, the pin flow (the POST
      with the reason, the toast, the refetch, the tag, the label
      flip), the unpin flow (the dialog, Cancel leaves it pinned, the
      confirm), the permission's two states (present for a writer
      profile, absent for a viewer; the tag present for both), the
      live event refresh.
      (evidence: web/tests/testRunReportPin.spec.ts; 5 red at the base (2-1-cell-red-at-base.log), 5 green (2-6-cell-green.log); M3/M4/M6/M8 each red, each restored byte-identical)
- [x] 2.2 THE MIRROR: `canPinRun(profile, project)` in the principal
      mirror home (the `canMaintainProject` family's shape;
      `testruns:write` on the project, admins and the anonymous-admin
      inherit; hidden, never disabled).
      (evidence: web/src/lib/collab.ts canPinRun)
- [x] 2.3 THE ITEM: the ⋮ menu's item immediately before the Hide
      item, the label grammar ("Keep forever" / "Stop keeping
      forever…"), the gate through the mirror, the POST with the
      reason naming the surface.
      (evidence: the menuItems pin entry in TestRunReportView.vue)
- [x] 2.4 THE DIALOG: the unpin confirmation (the hide family's
      `TorDialog` shape; the title question, the body naming the
      resumed ladder and the re-pin escape, Cancel and Stop keeping;
      the testids `pin-confirm-dialog`, `pin-cancel`, `pin-confirm`).
      (evidence: the pin-confirm TorDialog in TestRunReportView.vue)
- [x] 2.5 THE TAG: the sub row's pinned tag (the pin glyph at xs, the
      word "pinned", the title sentence naming the exemption and the
      quota law), the hidden tag's own form, ungated.
      (evidence: the rp-pinned-tag in TestRunReportView.vue)
- [x] 2.6 THE FEEDBACK: the toasts, the refetch, the house error
      path; the live consumer treats `testrun.pinned` /
      `testrun.unpinned` as a refresh of the run.
      (evidence: the toasts + the fresh refetch + the live consumer's two events)

## 3. The badge (the runs list)

- [x] 3.1 THE CELL FIRST (red on M5): the mounted-grid cell — a
      pinned run's row shows the chip (glyph, word, title) in the row
      forms the triage family serves; the card shows none; the event
      patches the row in place.
      (evidence: web/tests/runsPinnedBadge.spec.ts; red at the base (3-1-cell-red-at-base.log), green (3-2-cell-green.log); M5 red, restored byte-identical)
- [x] 3.2 THE CHIP: the pinned chip in the triage exceptions family
      (after the hidden flag, before the finish reason; no existing
      order moves).
      (evidence: the pinned-flag chip in RunTriage.vue)
- [x] 3.3 THE LIVE PATCH: the list's consumer patches the row's
      pinned state from the pin and unpin events.
      (evidence: onPinFlipped in TestRunsView.vue)

## 4. The CLI verb

- [x] 4.1 THE CELL FIRST (red on M1, M2): the fake-server cell — pin
      then unpin with the state read back through the detail route;
      the one line (the display form, the state, the consequence);
      the exit codes (2 for usage, 1 for the refusal, the unknown
      run, the transport); the display-form resolution (resolved,
      unknown, ambiguous); the full-id passthrough; `--json`
      verbatim.
      (evidence: internal/commands/full/pin_test.go; red at the base (4-1-cell-red-at-base.log), green (4-3-cell-green.log); M1/M2 red (m1/m2-mutant-red.log), restored byte-identical)
- [x] 4.2 THE WIRE VIEW: the pin outcome wire view beside
      `TestRunView` in the shared client package.
      (evidence: PinOutcome in internal/apiclient/client.go + the alias in internal/commands/client.go)
- [x] 4.3 THE VERBS: `test runs pin <run>` / `test runs unpin <run>`
      (the dispatch switch beside `list` and `detail`; the standing
      connection block; `--reason`; the display-form resolution
      through the resolve route; the one-line output; `--json`
      passthrough).
      (evidence: internal/commands/full/pin.go + the runsGroupCmd dispatch)
- [x] 4.4 THE HELP: the test group's page (usage lines, one-liners,
      real examples showing both argument forms) and the group
      title's amendment naming the run lifecycle action.
      (evidence: testGroupSpec's verbs and title; pinned by TestRunPinHelpPage)
- [x] 4.5 THE DETAIL WORD: `test runs <id>`'s first render line shows
      `pinned` when the run is pinned.
      (evidence: testRunFull.Pinned + pinWord in query.go; pinned by TestRunPinDetailWord)

## 5. The journey and the docs

- [x] 5.1 THE SEED: the `journey-pin#1` block in the journey seed
      (a finished run with a passing and a failing result, the hide
      target's own shape), idempotent, private scratch.
      (evidence: the journey-pin#1 block in seed-journey.sh; seeded on both sides of the pair)
- [x] 5.2 THE JOURNEY: `web/tests/journey/pin.e2e.ts` — the flow
      (the unbadged row → the report menu → Keep forever → the toast
      and the tag → the list's badge → Stop keeping forever… → the
      dialog → confirm → the tag and badge gone), setup and teardown
      through the public API, the evidence-pair shots taken BEFORE
      the assertions.
      (evidence: web/tests/journey/pin.e2e.ts; 4/4 green at the tip (5-2-journey-after.log), the base reds after its pictures (5-2-journey-before.log); the shots under _work/shots/add-pin-to-cli-and-ui/)
- [x] 5.3 THE DOCS: the self-hosting storage page's pin paragraph
      names the verb and the control.
      (evidence: docs-site/docs/self-hosting/database-storage.md; the docs build cold ok:true (gates-docs-build-ok.log))

## 6. The gates and the handoff

- [x] 6.1 THE GATES: the focused cells through the devtool; the
      web gates named in the handoff (the token lint and the LAW
      specs by file: the report view and the runs row moved);
      `dev lint` ONCE at the end.
      (evidence: build, the zone's whole packages, lint 0, validate --strict, the assembler 0 lost words, the token lint + LAW specs, vocab + typos, module-tidy no drift — logs under /home/tobias/.tmp-ci/pin-impl-logs/)
- [x] 6.2 THE HANDOFF: the files-touched list complete, the evidence
      pair's logs (each naming its commit and every shot's sha256),
      the mutants red, the zone check.
      (evidence: the handoff report to the master)
