# Task list — add-tui-dashboard

## 1. Shell & views

- [x] 1.1 Bubble Tea app shell: server connection (key auth), navigation model, palette
      (internal/tui: model.go + theme.go — shared status tokens with the CLI palette,
      auto/light/dark; run.go wires the SSE reader goroutine + alt screen)
- [x] 1.2 Test run list → result drill-down → case history (flaky, muted badges)
      — DONE for the list (verdict-colored incl. `unstable`, known/new fail columns,
      live rows ticking via SSE progress) and the drill-down (run detail: chips,
      counters, duration, executor provenance; failing-results table; failure
      message viewport). DEFERRED: case history/flaky view (needs its own pane
      design; recorded as the fast-follow item below).
- [x] 1.3 Live mode: SSE subscription, arrival feed, reconnect handling
      (sse.go: topic subscribe, Last-Event-ID resume, resume:reset ⇒ refetch,
      backoff capped 4s; feed pane in render.go)
- [ ] 1.4 Triage queue view (read-only v1) + keyboard action fast-follow  <!-- deferred: TUI fast-follow panes -->
      — DEFERRED with the case history view (see decisions): the mission brief
      scoped this lane to list/detail/live/nav/theme; both land as one follow-up
      pane under the same navigation model.

## 2. Fit & finish

- [x] 2.1 Width/height degradation, tmux/NO_COLOR/dumb-terminal behavior, help overlay
      (tiered column drops < 76/64/52/40; feed pane hides < 100; header/status bars
      degrade; Ascii color profile ⇒ zero ANSI escapes — pinned by view tests)

## 3. Tests & commit

- [x] 3.1 Integration against a real server (golden screens via charmtmpl/teatest)
      — ADAPTED (decision D3): httptest-backed integration tests for the API layer
      and the SSE client (real HTTP, real frames incl. multi-line data, ids,
      resume, resume:reset, 401 stop) + synthetic-key Update tests + structural
      view assertions incl. the plain-parity law. No teatest/golden-screen module
      added — see decisions.
- [x] 3.2 Dual review, fix, commit (orchestrator)  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->

## Decisions recorded during implementation (flagged for review)

- **D1 — command surface.** `testorama tui` (top-level case in cmd/testorama/main.go,
  one wiring line per the zone). A `testo tui` alias would need an edit to
  internal/commands/full/testo.go (shared wiring file, outside this lane's zone) —
  left out; the top-level overview text in main.go's usage() was also left untouched
  (zone: ONE wiring line). Orchestrator may want both one-liners.
- **D2 — scope of v1 views.** Dispatch mission = list + run detail + live tail +
  keyboard nav + theme. Case-history/flaky view and the read-only triage queue
  (tasks 1.2 tail, 1.4) are deferred as one fast-follow; design.md already gates
  triage ACTIONS to a follow-up. The spec scenario (live test run streaming,
  reconnect recovery, shared status colors) is fully covered.
- **D3 — test strategy.** teatest/charmtmpl would add a new charm/x/exp module dep
  (go.mod has one owner at a time); the same behaviors are pinned with httptest
  integration + model/view unit tests, PLUS one in-process drive of the real
  tea.Program (os.Pipe input, discarded output — pipe_test.go) that exercises
  the actual input/Update/render loop, and the binary was smoke-driven through a
  query-answering pty against the live demo server (list → detail → message →
  esc → help → filter). Golden full-screen snapshots stay brittle under palette
  iteration; structural assertions + the plain-parity law were chosen.
- **D4 — go.mod.** bubbletea v1.3.10 promoted indirect → direct (internal/tui
  imports it; version unchanged, no new modules). Thin gate re-measured:
  7.83 MB / 0 charm hits.
- **D5 — quick filters are client-side** over the loaded page (keys 1-4:
  all/failed/unstable/live) — instant, no round-trip. Server-side RSQL-driven
  saved views remain future work (the API already speaks the filter grammar).
- **D6 — SSE transport.** The reader carries its own http.Client (no per-request
  timeout — the server pings every 15s; ctx owns the lifecycle) because the
  shared apiclient.Client's timeout would kill idle-but-healthy streams. Auth
  (Bearer), topics and Last-Event-ID mirror the web live store exactly.
- **D7 — result drill-down depth.** Failures table + full-message viewport; steps
  and attachment refs are NOT rendered (the results list endpoint does not carry
  them; the tree endpoint is a separate view). Deferred with D2's follow-up.
- **D8 — theme tokens.** Dark mirrors internal/cli/styled.go's hex tokens; light
  is the same hues stepped darker. theme auto resolves via the renderer's
  background detection (OSC 11 where supported).

## Known-later (review round 1 — accepted as-is, no fix now)

- **Stale runsMsg ordering.** An in-flight slow list fetch can land after a
  newer SSE-triggered one and momentarily roll the table back (self-heals
  ≤30s via the re-true ticker). Fix when it bites: generation token on
  runsMsg, drop out-of-order deliveries.
- **Live-detail freeze.** SSE progress patches the LIST row; an open run
  detail pane only refetches on that run's `testrun.finished` — mid-run
  counters in an open detail pane are not live (cosmetic; the pane is
  usually opened after finish or from a finished row).
- **sseReadCap checked post-read.** The 1 MiB line cap is enforced after
  `bufio.ReadString` has already buffered the line (trusted server, no
  untrusted input path); move to a capped reader if the threat model
  changes.
- **Review-1 fixes landed:** refetch-listener goroutine leak (armed once in
  Init, re-armed by refetchMsg — leak test with goroutine settle), backoff
  ladder resets to base after a live connection, finished-feed label
  resolves from the loaded row (wire carries reason/verdict/counters only),
  help overlay says what `q` does per pane.
