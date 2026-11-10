# Run identity labels: suffix short ids + chart label modes

## Why

User report (2026-11-08): the current run-id truncation shows the ULID's
TIMESTAMP prefix (`run_01M6VZ`), which is identical for concurrent runs —
"there are many run_01M6VZ when I run many tests at the same/similar
time". The user proposes `RUN-STV7QT7` (the random suffix). Trend plots
show long titles ("Python demo suite #25") where only "#25" matters, and
there is no way to choose what the x-axis labels carry.

## What changes

1. **Suffix short-id helper (one place, web/src/lib/):**
   `shortRunId('run_01M6VZA2NM02VB4BP69STV7QT7')` → `RUN-STV7QT7`
   (user's format: uppercase RUN- + last 7 chars of the ULID body).
   Every site that today truncates run ids by prefix switches to it
   (defect page occurrences/detail, run lists, compare pickers — sweep
   for the slice patterns). The element's title attribute carries the
   full id; display-only, no lookup-by-short-id (not asked).
2. **Trend/chart label modes (dashboard widgets):** a label-composition
   option with checkboxes — name (full title), short id (RUN-…), date,
   and combinations (e.g. "#25 · Nov 8" or "RUN-STV7QT7 · 14:02").
   Includes a "short name" mode that extracts the distinguishing tail
   (a trailing `#N` → just `#25`; else falls back to short id). The
   existing rotation escalation (§6.4) applies after the label choice.
3. **buildOrder surface:** where a run carries the executor's
   `buildOrder` property (GITHUB_RUN_NUMBER etc., already captured by
   `testo watch`), the label modes can use it (a "sequence" label:
   `#25`); the run detail shows it as a property row (no new ingest).
4. **Docs:** the run-label modes get a how-to note; DESIGN.md gains the
   short-id form law (RUN- prefix + 7 suffix chars, mono).

## Non-goals

No schema change, no lookup-by-short-id endpoint, no changes to id
generation (ids stay full ULIDs everywhere server-side).

## Tasks

- [x] 1. shortRunId helper + unit tests (format law, non-run ids pass
      through unchanged) + the prefix-truncation sweep
- [x] 2. Chart label-mode options (name | short name | short id | date |
      sequence/buildOrder + checkbox combos) in the widget config +
      dashboardCharts label pipeline + tests
- [x] 3. Defect surfaces use shortRunId (occurrences, detail,
      compare pickers); full id on hover
- [x] 4. Run detail: buildOrder visible as a property row when present
- [x] 5. DESIGN.md short-id form law + how-to note
- [ ] 6. Review (sonnet-5-5), fix round, commit
