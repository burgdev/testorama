# Tasks: fix-web-followups

THE PIPELINE LAW (AGENTS.md rule 2): this spec is reviewed BEFORE any
implementation is reviewed (a GLM FALLBACK VERDICT, opus confirms at
its window); the code review (sonnet, by mutation) and the UI review
(opus, on the pairs) run in parallel on one commit (A10). The lane
works in its clone, commits AS THE BOT on the branch copy and never
pushes; the master lands by pathspec. Commands go through the devtool;
one spec file at a time at two workers; `dev lint` ONCE at the end;
the full web check only in the quiet window the master names; the
vocabulary gate; the quarantine check. Each item is RED FIRST (its pin
fails on the tree, passes after) and names its mutant (A9: the
reviewer re-plants it).

## 1. The spec

- [x] 1.1 The five artifacts: proposal, design (at or under 400
      lines), this list, the four deltas (web-ui-reports: the summary
      sheet and the Defects tab's copy; web-ui-defects: the customs
      section's focus returns and the refused save, the registry's
      host copy; design-system: the frame token, the debt closed, the
      TorPopover warning; ci-release: the verb walk's markers).
      ORACLE: `openspec validate fix-web-followups --strict`;
      `bash scripts/check-vocabulary.sh` clean with the change
      committed. Record 0.1 in the ledger: the FALLBACK VERDICT.

## 2. Item 1: the summary sheet keeps a selection (design 1)

- [x] 2.1 In `views/TestRunReportView.vue`: delete the
      `watch(selected)` summary watcher; add the route-driven fold (a
      route hash carrying a rid AND the summary flag replaces, once,
      with the same hash minus the segment); leave `selectResult`,
      `onSheetClose` and `onOverviewButton` as they are. PINS in
      `web/tests/reportDetailSheet.spec.ts`: the quarantined row "a
      selection TAKES the sheet over" becomes a plain `it` (its
      `it.fails` and its QUARANTINE annotation go); the Back sequence
      (detail, then `#summary` with the sheet labelled "Run overview",
      then `''` with the sheet closed); the hand-made `#<rid>&summary`
      link settling on `#<rid>` by a replace (the history's length
      unchanged). MUTANTS: the old watcher restored (reds the first
      two); the fold removed (reds the third); the fold as a push
      (reds the third's length). ORACLE: `dev test reportDetailSheet
      web` green; the quarantine check reads ONE annotation.
      Reviews: code sonnet; UI opus (the Back sequence at 390).

## 3. Item 2: the compact frame as a token (design 2)

- [x] 3.1 In `styles/tokens.css`: declare `--tor-milestone-badge-w`
      (the badge's measured width in both themes and on both type
      scales, the report's and the app's, rounded UP to a whole pixel)
      and `--tor-milestone-compact-frame` (the `calc()`
      of the ladders and the badge token). In
      `components/milestones/MilestoneCombobox.vue`: the basis reads
      the frame token, the local `--mst-compact-frame` declaration
      goes, `.mst-src` takes the badge token (border-box, centred),
      the trigger's gap and inline padding read the tokens; the floor
      stays. PINS in `web/tests/reportHeadSubRow.spec.ts`: the row-fit
      inequality reads the frame by RESOLVING the token from
      `tokens.css`; a second assertion reads no px literal for the
      frame in the component and the badge token in `.mst-src`.
      MUTANTS: the badge token widened (reds the inequality); a px
      literal put back (reds the second assertion). ORACLE: `dev test
      reportHeadSubRow web` green; the report head at 1440 and 390,
      both themes, the id on one line for every verdict word (E1).
      Reviews: code sonnet; UI opus.

## 4. Item 3: the micro's queued pins and the refused save (design 3)

- [x] 4.1 In `components/defects/CustomPatternsSection.vue`: no edit
      (the four returns are correct today). PINS in
      `web/tests/defectsCustomPatterns.spec.ts`, each asserting the
      reveal (`scrollIntoView` once, `{ block: 'nearest' }`, on the
      focused element): the landed create's else-New fallback (the
      re-read list renders no Edit for the created rule); the group's
      only proposal accepted (the accepted rule's Edit); a lone
      proposal's confirmed revoke (the section's toggle); the revoke
      strip's Cancel (the row's Revoke). MUTANTS: `, false` on each of
      the four return lines reds its own pin and no other; the
      else-New branch dropped reds the first (focus on the body).
- [x] 4.2 In `components/defects/CustomPatternEditor.vue`, `save`'s
      dedup branch: after the re-render, focus the error's own verb
      ("Show the existing pattern") when `dedupId` is set, else the
      message field. PINS in the same spec: a save confirmed under
      the armed strip answering the dedup 409 with a row id lands
      focus on that verb; the same 409 without a row id lands focus on
      the message field; never the body. MUTANT: the focus call
      removed (reds both: the active element is the body). ORACLE:
      `dev test defectsCustomPatterns web` green; the refused save
      with the focused verb, shot at 390 and 1440 in both themes.
      Reviews: code sonnet; UI opus.

## 5. Item 4: the ratchet's recorded debt to zero (design 4)

- [x] 5.1 The sixteen real rules of the thirteen real entries (design 4's
      table): the muted colour
      steps to `--color-text-secondary` at each named rule.
- [x] 5.2 The four misreads: `CustomRuleControls.vue`'s selector
      spelled `.crc-segbtn.na:disabled`; the dead `font: inherit`
      dropped from the two `.tok-xbtn` rules; the grammar's two lines
      in `web/tests/designLaw/scan.ts` (G1 with its same-compound
      guard, G2 over any script's letters and digits), each with its
      fixture pair in `web/tests/designSystemLaw.fixtures.spec.ts`.
- [x] 5.3 The close: `AUDIT_CLUSTER2_DEBT` and its exactness test
      deleted from `web/tests/designSystemLaw.spec.ts`; the first
      closeout test reads "every known list is empty" with no
      allowance; the four known files' `L21`/`L22` lists emptied; the
      waiver test unchanged (S6b L4 alone). MUTANTS: G1 removed (reds
      the gate on CaseDescriptionCard and its fixture); G2 removed
      (reds the gate on torMarkdown.css and its fixture); any one
      real site put back to muted (reds the gate naming its file); a
      known list re-grown (reds the closeout). ORACLE: `dev test
      designSystemLaw web` and `dev test designSystemLaw.fixtures web`
      green with every list empty. Reviews: code sonnet; UI opus
      (before and after pairs of each real site; the keyViews
      baselines refreshed only where the diff is exactly these sites).

## 6. Item 5: the Defects tab's empty copy (design 5)

- [x] 6.1 In `components/defects/RegistryLane.vue`: an optional host
      pair (title, hint) for the UNFILTERED empty state alone; the
      filtered-miss branches untouched. In
      `views/TestRunReportView.vue`: the Defects tab passes the pair
      from `hasFailures` (design 5's table). PINS: `dev test
      reportV3List web` (the two clean-run rows read the new pair; a
      new row reads the failures pair on a run with failures and an
      empty answer; a search with no hit still reads "No matching
      rows"); `dev test defectsFrameV3 web` ("No defects yet" stays on
      the Defects page). MUTANTS: the report not passing the pair
      (reds the report rows); the host pair applied to the filtered
      branches (reds the search row). The tab's two states shot at
      390 and 1440 in both themes. Reviews: code sonnet; UI opus.

## 7. Item 6: TorPopover's dev-mode warning (design 6)

- [x] 7.1 In `components/ui/TorPopover.vue`: the dev-only check (the
      flag read when the check runs) over the trigger slot's rendered
      trigger, one `console.warn` per instance naming the event, the
      cause and the fix; no repair. `web/styleguide/TorPopover.md`'s
      Do line gains the warning. PINS in `web/tests/ui/TorPopover.spec.ts`:
      the doubled click trigger warns once and not again on
      re-renders; the bound props alone stay silent; the dev flag
      stubbed off (`vi.stubEnv`) stays silent; the hover-click trigger
      with its own `@pointerenter` warns once; a disabled popover
      stays silent. MUTANTS: the check removed (reds the first and
      the fourth); the check firing on any handler (reds the second);
      the dev guard dropped (reds the third). ORACLE: `dev test
      TorPopover web` green. Reviews: code sonnet; no UI review (no
      surface).

## 8. Item 7: the UI-paths reader's markers (design 7)

- [x] 8.1 In `internal/server/it_ui_paths_golden_test.go`: the two
      markers (`usesFromTokens`' forward walk and
      `siblingMethodBefore`'s backward scan) stop only at a literal
      `pathLiteral` accepts. PINS in
      `TestExtractFromFileSyntheticSources`: (d) a positional call
      whose options carry a prose string quoting `/api/v1/...` before
      `method: 'POST'` reads POST; (e) a request object with
      `method: 'POST'`, a prose field quoting a URL, then `path:`
      reads POST. MUTANTS: either marker reverted to
      `strings.Contains` reds its own case and not the other. ORACLE:
      `dev test TestExtractFromFileSyntheticSources ./internal/server`
      green; the contract pin reads zero drift; the golden unchanged.
      Reviews: code sonnet; no UI review.

## 9. The docs, the evidence, the gates

- [x] 9.1 Docs with the change: `DESIGN.md`'s layer-3 chapter gains
      the milestone geometry line (the frame's parts named);
      `web/STYLEGUIDE.md`'s law paragraph and
      `web/styleguide/audit.md`'s debt paragraph say the debt is
      closed and every list is empty; `web/styleguide/TorPopover.md`
      names the warning.
- [x] 9.2 The evidence (testorama-design's process): items 1 to 5 shot
      at 1440 and 390 in both themes, localStorage cleared (design
      8's list); the before and after pairs for each of item 4's sixteen
      real rules.
- [x] 9.3 The gates, once each, at the end: `dev lint` once; `dev
      typos` at or under the recorded count; the vocabulary gate; the
      quarantine check (ONE annotation); `dev check` (the lane gate);
      the full web check in the quiet window the master names (0
      failed beyond the expected fails, no Errors line); the Go
      server package's focused test for item 7 under the four-worker
      cap.

## 10. The reviews

- [x] 10.1 The spec: the GLM FALLBACK VERDICT recorded; opus confirms
      at its window (a new logic defect, or APPROVED).
- [x] 10.2 The code: sonnet, by mutation, over all seven items on one
      commit.
- [x] 10.3 The UI: opus, in parallel with 10.2 on the same commit,
      over items 1, 2, 3, 4 and 5.
- [x] 10.4 One fix round answers both reviews; the master lands by
      pathspec and re-checks the committed tree.
