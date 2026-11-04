# User requirements ledger

Durable carrier for every explicit user instruction. Status: spoken →
speced → queued → shipped. Nothing the user says in chat stays only in
chat. Each board-keeper check reconciles this file.

| Requirement (verbatim essence) | Status |
|---|---|
| Retry parity: results dir = the run boundary; uncleaned re-upload lands as retries | shipped + pinned |
| Deletion = Option A (hide re-derives counters, snapshot-law exception) | shipped (d67e3ec) |
| Spaces: single-level, name "space", explicit-beats-inherited | queued (lane running) |
| ECharts attachments: "just save a JSON definition" | shipped |
| Bolder UI language, many screenshots, UX-designer rounds | standing method |
| **Grouping defined in settings, default Suites only** | **speced — add-grouping-settings** |
| **Unknown levels dropped (as Allure does; check their source)** | **speced — add-grouping-settings** |
| Allure's own icons for flaky/new/retry everywhere | shipped (609221a); keep pinned |
| Demo at home:8670, tailnet-reachable | standing ops |
| Max 3–5 parallel lanes when independent | standing ops |
| envBool typos must not silently re-enable migration races | ledgered (FOLLOWUPS) |
| KPI "latest run" must not target empty runs blindly | ledgered (FOLLOWUPS) |
| Hierarchy parity: "still much better in Allure" — tree anatomy, collapse, spacing | open — pair with add-grouping-settings lane |
