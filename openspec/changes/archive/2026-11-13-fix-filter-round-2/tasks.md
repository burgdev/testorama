# Tasks: fix-filter-round-2

- [x] 1. The topbar alignment: the bar vertically centered with the
      breadcrumbs (no sag); verify both rest and editing states
      — the .torf root rendered the 32px overlay slot UNDER the
      in-flow bar at rest (a 64px box, the visible bar ~16px low);
      the slot now exists only while editing (TorFilter.vue, gated by
      `layout === 'bar' && editing`); regression-pinned in
      torFilterHeights.spec.ts ("the rest bar carries NO overlay slot")
- [x] 2. The focus law: in-bar interactions keep the editing overlay
      open (+N click, token click, input focus); only blur-outside or
      Esc collapses — editing is now focus-within-the-ROOT (focusin/
      focusout with relatedTarget checks) plus a 400ms pointer guard
      for browsers that do not focus buttons on click; tested in
      torFilter.spec.ts ("THE FOCUS LAW")
- [x] 3. The dialog: RSQL lane hidden behind an expert-mode switch;
      syntax highlighting (key/op/value) when on — the labeled switch
      (off per open), highlightRsql tokenizer in lib/rsql.ts, the
      textarea-over-pre overlay (12px floor, tokens.css colors only),
      two-way sync kept; tested (the expert lane + the dialog DRAFT
      test + highlightRsql unit test)
- [x] 4. The dialog picker: contained in the dialog body (no overlap
      with the RSQL lane or the footer; scroll instead of clip) — the
      nested TorFilter instances (dialog + named card) get
      pickers-inline: popovers render static in-flow; tested
      ("the DIALOG picker is contained")
- [x] 5. Templates: combine (never replace); render ONLY the named
      chip (no raw tokens alongside); hover tooltip with the RSQL —
      three roots fixed: (a) TestRunsView's ?saved= resolver REPLACED
      a combined filter (now guarded by filterContains), (b) the named
      segment rendered its raw terms beside the chip (image 3 — the
      terms loop now skips named segments), (c) applying an
      already-active template duplicated it (annotation-only now);
      tooltip carries the RSQL; quick chips pressed/removal ride the
      same cover check
- [x] 6. Defects surface: the unified filter present (text-mode shell
      minimum) — RegistryLane's search is TorFilter mode="text" (the
      32px shell, ?q= behavior unchanged, defect-search testids kept)
- [x] 7. run-results: TestRunReportView's search cluster adopts
      TorFilter (context run-results; words/tags/messages →
      name/label/message~=; the parity surface of the tree search
      kept) — the bar IS TorFilter (rawGrammar maps the typed
      grammar), chips are removable value chips, the wire half
      (message FTS + picker predicates) rides both the tree filter and
      the flat fetch, the tags menu / status counts / transitions /
      retry / flaky row untouched
- [x] 8. Gates: vue-tsc + vitest full (150 files; 1942 green, the 2
      known defectsDetailV2 toast-TTL flakes pass isolated); the height
      gate green (extended with the rest-slot law); token lint +
      vocabulary OK; eslint 0 errors; journey 31/31. Visual verification
      (screenshots, vision-reviewed) done live on the seeded journey
      server (chrome-devtools + vision): the aligned topbar, the
      staying-open overlay + value step, the dialog expert off/on
      (key/op/value colors), the contained inline picker, the combined
      named template (name-only + RSQL tooltip), the defects text shell
      (?q= live), the report run-results bar + tags menu + status
      counts. THE LIVE PASS CAUGHT TWO MORE REAL BUGS, both fixed:
      (a) App.vue's coalescer dropped ?filter= on a saved-only patch
      (the URL emptied mid-combine) + coverOf missed the bare-chip
      cover so the annotation died beside other conditions;
      (b) the +N button stole focus then unmounted mid-click (the
      overlay popped and collapsed — pointerdown.prevent + immediate
      input focus)
