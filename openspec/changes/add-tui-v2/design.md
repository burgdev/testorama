## Context

The Opus designer's audit (task 1.1, complete): 11 tmux frames at
140x40 against the demo, all of internal/tui read, web parity mapped.

## The P0 (reproduced): no test results visible

The TUI fetches /testruns/{id}/report/data/... — commit 5c5fe63 moved
report data under a style segment, so 'data' reads as a style name →
404 'unknown report style data' on EVERY result open (runs list, suites
tree, case history). Tests never caught it: they mock the old path.
Compounding: the results list DEFAULTS TO FAILURES-ONLY (a green run
opens empty) and a failed fetch is SILENT (looks like an empty run);
the error pane advertises 'r retry' but no r binding exists.

## P1 (the audit's design)

1. SPLIT VIEW (the user's law): run view = results list/tree left
   (~40%) + detail right, detail follows the cursor (debounced,
   cached by id), Tab/[w] focus switch, [e] list toggle, [g] flat↔tree,
   [G] grouping picker; <100 cols → one pane at a time; select-a-test
   empty state (web parity).
2. The :suites screen folds into the grouped mode; its bugs fixed:
   depth:0 indentation, per-level count overwrite, Esc-too-far, r-loses-
   place, hardcoded 'suite' grouping (use /results/groupings + the
   project default like the web).
3. KEY HINTS (the user's law): ONE helper renders 'label [k]'
   everywhere — chips (all [1] failed [2]), pane titles (results [e]),
   actions (retry [r]); keyPairs() the single source; a context legend
   line on every view.
4. Help becomes a real centered overlay (lipgloss.Place), grouped by
   context, fixed key-column width.
5. SETTINGS basic + web grouping (the user's law): Project (General:
   default grouping via /report/settings), User (theme [t], page size),
   Global (Runtime: server/version/auth), Client (TUI facts); writable:
   theme + default-grouping only; the keybindings copy → help [?].
6. Unknown-suite/story placeholders must go (server skips empty levels
   — re-verify on a fresh server).

## P2/P3 sweep

Name not FullName in rows; the st-column ellipsis; runs duration
column; paging past 500; '23 of 23' vs 24 (visible label); 5-line run
header → 2 + counter bar; hide the dashboards dead-end; the empty
error footer border.

## Parity vs terminal-native (the audit's mapping)

Follow the web: split view, flat/grouped + picker, status filters,
n/N prev/next in detail, settings grouping, empty state. Keep native:
: palette, / search, vim keys, $EDITOR attachments, SSE live, wizard.
Skip: collapsible sections, 3-dot menu, hide-with-confirm, full-size
dialog.

## Batch order (the audit's 2.x)

2.1+2.2 = the P0s (path fix + real-route test + all-default + visible
errors + the r binding). 2.3 split view. 2.4 grouping + :suites fold +
Name. 2.5 key hints + help overlay + settings. 2.6 the P2/P3 sweep.
