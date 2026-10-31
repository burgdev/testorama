## 1. Shell & views

- [ ] 1.0 Vite + Vue 3 + TS scaffold in web/ (Naive UI, Pinia, vue-router history mode,
      vue-echarts, typed API client); `just web-dev` (HMR proxy) + `just web-build` →
      go:embed into the binary; Node only needed for UI work, never at runtime
- [ ] 1.1 SPA shell: layout, theme tokens (impeccable pass), fetch wrapper with key auth, router
- [ ] 1.2 Launches view: table, chip filter + suggest, group-by/top-N, columns, CSV button
- [ ] 1.3 Launch detail: properties, executor, results table with report deep links
- [ ] 1.4 Live grid: SSE client + fallback, counters, arrivals feed, pause/resume
- [ ] 1.5 Saved filters + favorites; URL state sync

## 2. Design & verification

- [ ] 2.1 Design pass (impeccable principles): spacing/type/color/status palette, dark mode,
      a11y basics (focus, contrast, semantic table markup)
- [ ] 2.2 Visual QA: screenshot review by vision-capable reviewer (launch list, detail, live)

## 3. Tests & commit

- [ ] 3.1 Integration: UI served by binary; E2E smoke against real server with seeded data
      (list → filter → detail → live update); a11y spot checks
- [ ] 3.2 Dual review, fix, commit
