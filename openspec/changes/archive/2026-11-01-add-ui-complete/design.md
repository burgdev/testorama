## Decisions

- Native <select> is banned in web/ (lint-able grep check or eslint rule if
  cheap) — NSelect everywhere so popovers theme correctly.
- Per-result report: synthesizer branch producing a dataset with exactly one
  result (its retries too — the retry chain renders as in launch view), suite
  parent metadata preserved for breadcrumbs; ETag = inputs of the result +
  launch counters; same CSP/nonce shell. No viewer fork — data shape identical
  to a full launch dataset, just filtered at synthesis.
- Right pane on desktop (grid: list | pane), dialog under 1024px; pane keeps
  list context (no navigation away); deep-linkable /p/{p}/launches/{id}?r={rid}.
- Triage actions call the existing APIs (confirm/dismiss/mute/unmute/defect
  state) — no new backend surface needed.
- Attachments: extend the results API listing (name, mime, size, missed) — the
  only backend addition in this change.
## Live launches table (user request)

The launches view subscribes to the project SSE stream (reuses the live store's
connection/consumer infra — one connection, many consumers): in-place row
patching for launch.progress (counters tick) and launch.finished (lifecycle
flips to finished, verdict + duration settle); debounced refetch (1.5s) for
launch.started arrivals and whenever grouping is active (insert would break
group buckets). Filter interplay: arrivals refetch under the current RSQL —
non-matching launches simply don't appear (no client-side guessing). Auto pill
(default on) pauses/resumes; Page Visibility pauses when hidden; manual refresh
button always present.
