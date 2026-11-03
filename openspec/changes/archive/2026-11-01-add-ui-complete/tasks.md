## 1. P0 + P1

- [ ] 1.1 Native <select> -> NSelect (grouping + any others); grep-guard  <!-- deferred: superseded by the web report wave -->
- [ ] 1.2 Per-result synthesizer variant + route + ETag/caching + golden  <!-- deferred: superseded by the web report wave -->
      contract extension; headless test (viewer bytes unchanged shape)
- [ ] 1.3 Result-row click -> right pane (dialog <1024px) + deep-link ?r=  <!-- deferred: superseded by the web report wave -->
- [ ] 1.4 External-report launches: pane shows the external link card instead  <!-- deferred: superseded by the web report wave -->

- [ ] 1.5 Live launches table: SSE-driven in-place patching (counters,  <!-- deferred: superseded by the web report wave -->
      lifecycle, verdict) + debounced refetch on arrivals/grouping; Auto pill
      (default on, Page-visibility aware); manual refresh; pause on filter
      edit focus (no table churn under the cursor)

## 2. P2-P4

- [ ] 2.1 Results API attachment list + UI chips (type icons, image/text  <!-- deferred: superseded by the web report wave -->
      preview, download); missed/puruned honest state
- [ ] 2.2 Triage actions (confirm/dismiss/mute/unmute/defect state) w/ toasts  <!-- deferred: superseded by the web report wave -->
- [ ] 2.3 Cases view: list w/ flaky%/muted badges; detail w/ history timeline  <!-- deferred: superseded by the web report wave -->
      + first vue-echarts chart (status over time)

## 3. Verify + ship

- [ ] 3.1 web-test + it_ui + live browser pass (incl. both themes on every  <!-- deferred: superseded by the web report wave -->
      new surface); visual sanity screenshots
- [x] 3.2 Review, fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
