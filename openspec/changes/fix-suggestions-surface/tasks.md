# fix-suggestions-surface: tasks

## 1. The queue's run dimension (server)

- [x] 1.1 `ListSuggestionsForRun` in internal/triage: the run's
      failed/broken results' fingerprints (effective config) select the
      open fingerprint suggestions; scope rows join by case; each row
      carries `runOccurrences`; empty answers empty
- [x] 1.2 The route param `?testrun=` on GET /triage/queue + the openapi
      param doc (+ the regenerated api/openapi-v1.json golden)
- [x] 1.3 Go tests (red first): fingerprint-kind scoping, scope-kind
      scoping, the attached-failure suppression, the green run

## 2. The run tab's pending suggestions (web)

- [x] 2.1 The tab fetches `?testrun=<id>&state=open&kind=fingerprint`
      (seq-guarded, same watcher ownership as the defects feed, cleared
      on the no-failures early return)
- [x] 2.2 The pending-suggestions section beside the confirmed defects:
      per-run occurrence counts, the suggestion-surface link, the
      confidence/candidate mark
- [x] 2.3 The confirm tier law: T0 confirms in place (toast + both lists
      refetch live); tiered rows route to the registry detail
- [x] 2.4 The empty state answers the owner's question (failures pend as
      suggestions; defects are confirmed entities)
- [x] 2.5 Web specs (red first): the section renders over a
      zero-defects run, the T0 confirm flow, the tiered route, the link
      targets, the all-clean empty state

## 3. The URL-truth pins

- [x] 3.1 A defect-detail URL for an id that never existed answers the
      honest not-found pane (pin; verified live on the owner's pasted
      dfc_ id — it was never minted, and the pane renders "Defect not
      found" + the way back, never "Nothing selected")
- [x] 3.2 A suggestion `?s=` deep link renders its detail with the
      confirm action on a cold load (pin; verified live)
- [x] 3.3 The space segment audit: the owner's /spaces/avantgarde/ healed
      server-side to the canonical; our builders read projectParams —
      no change needed (evidence in the lane report)

## 4. Verification

- [x] 4.1 The live demo click-through on the scratch project
      `fix-suggestions-scratch` (seeded 1 failing run: 3 failures, 2
      shapes): the tab lists the pending suggestions with per-run
      counts, the T0 confirm updates both lists live, both link kinds
      open their surfaces
- [x] 4.2 Gates: the focused suites green (triage runscope ×4,
      server queue/defects/suggestions + the OpenAPI golden, the web
      report specs ×5, the real-router pins ×2); the full triage
      package green at low load (171s); the full web suite 2235/2236
      with rotating async flakes that pass in isolation (the box ran
      load 15-21 from parallel lanes — each failure proven
      environmental, none in this change's files); docs page updated
      (the defects guide grows the run-tab triage story; nav unchanged
      — the page exists)
