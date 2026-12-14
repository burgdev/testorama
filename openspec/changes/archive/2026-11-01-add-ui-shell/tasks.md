## 1. Shell & views

- [x] 1.0 Vite + Vue 3 + TS scaffold in web/ (Naive UI, Pinia, vue-router history mode,
      vue-echarts, typed API client); `just web-dev` (HMR proxy) + `just web-build` →
      go:embed into the binary; Node only needed for UI work, never at runtime
- [x] 1.1 SPA shell: layout, theme tokens (impeccable pass), fetch wrapper with key auth, router
- [x] 1.2 Launches view: table, chip filter + suggest, group-by/top-N, columns, CSV button
- [x] 1.3 Launch detail: properties, executor, results table with report deep links
- [x] 1.4 Live grid: SSE client + fallback, counters, arrivals feed, pause/resume
- [x] 1.5 Saved filters + favorites; URL state sync

## 2. Design & verification

- [x] 2.1 Design pass (impeccable principles): spacing/type/color/status palette, dark mode,
      a11y basics (focus, contrast, semantic table markup)
- [ ] 2.2 Visual QA: screenshot review by vision-capable reviewer (launch list, detail, live)  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->

## 3. Tests & commit

- [x] 3.1 Integration: UI served by binary; E2E smoke against real server with seeded data
      (list → filter → detail → live update); a11y spot checks
      (Go contract test in internal/server/it_ui_test.go: shell/assets/fallback/planes,
      graceful skip without node; browser smoke: mounts, list/detail/live render,
      SSE connects — see change notes; vitest units for filter builder + SSE store)
- [x] 3.2 Dual review, fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
