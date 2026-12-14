
## 4. Batch 2.8 (user round 2 — verbatim law, mid-work update)

- [x] 4.1 INLINE ATTACHMENT VIEWER: text + syntax highlighting (json/yaml at minimum; chroma or a lightweight lexer), EDIT → $EDITOR (round-trip save as a NEW attachment version), HTML = plain text + open-in-browser (never native render)
- [x] 4.2 IMAGES inline IF the terminal supports it (sixel/kitty protocol probe; graceful 'not supported → open in browser'), always a direct web link for every attachment
- [x] 4.3 WEB-OPEN for most views: a key (e.g. [O]) opening the current context's deep link in $BROWSER — runs list/run detail/result detail (the #hash URL law), defects, dashboards when they land, settings (defects sub-item BLOCKED: the TUI has no defects view — see proposal.md ## Blocked)
- [x] 4.4 DASHBOARDS in TUI (read-only first): list boards, render KPI tiles + the table/sparkline-friendly widgets (ECharts-only widgets show their data summary + web-open); the builder stays web-only
- [x] 4.5 TRACEBACKS with syntax highlighting in the detail pane (the same lexer as 4.1)
- [x] 4.6 The 'other improvements' sweep (orchestrator's list + the audit P2/P3 leftovers): prev/next result n/N in the split detail; the runs-list live SSE settle flash; :palette entries for the new viewers
