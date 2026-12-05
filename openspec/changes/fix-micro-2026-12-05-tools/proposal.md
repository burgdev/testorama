# Proposal: fix-micro-2026-12-05-tools

## Why

The owner's standing ruling A13 (2026-12-03): comment, doc, citation
and config fixes queue into one daily micro-change: one spec as a
list, one lane, one review, one landing. His words of 2026-12-05,
verbatim: "Make sure we can finish everything today". These items were
found on 2026-12-04 and 2026-12-05 and routed to this change by the
ledger (`openspec/FOLLOWUPS.md`). This is THE TOOLING HALF; the UI
half rides its own lane under the same change name and its own spec.

## What changes (the list, tooling)

1. A `dev typos` count check. The repo's `_typos.toml` is read by
   pi-lens's `typos-lsp`; one stray key or table name makes the server
   discard the WHOLE file and serve its defaults in silence (in the
   thousands: 3,453 on 2026-12-05, where the dictionary reads 2). A just
   recipe (`just typos`) and a devtool delegate (`dev typos`) run the
   SAME engine over the tree, the way pi-lens runs it (the binary
   spawned bare, the repo root its workspace, no injected config), and
   fail unless the count is at or below the dictionary's recorded count
   (2), the count pinned in the recipe and moved only with the
   dictionary.

2. A worker cap on the web gates' vitest pool. `just check web` ran
   vitest at the engine's own default (the cores less one: 19 on the
   shared box) and voided a timing reading (load 32, twice). Every
   recipe that runs vitest takes the pool's width from one script:
   `TESTORAMA_WEB_WORKERS`, half the cores by default; the lane
   skills' wording says the cap is the recipe's.
3. The UI-paths reader's `lexBraced` skips strings but not regexes:
   the rsql escaper's `/'/g` inside an interpolation opens a string
   that swallows the rest of the script (two inert tokens in `web/src`,
   `ComposedResultDetail.vue` and `CompareModeView.vue` — and under
   them SIX live call sites the contract test never read: one and
   five `/api/v1` template literals after the escaper, all six in the
   golden once read). The lexer learns the regex literal; a table pins
   it, the two real files included.
4. The rebind sweep reader's two unpinned guards (fix-server-red-set,
   F1's shadowing clause and F3's unexported-receiver condition): the
   per-package walk becomes a function a test can run over synthetic
   source; one synthetic package per guard, each red under its named
   mutant.
5. `internal/ingest/textdict.go`'s `textDictID`: the table name is a
   free string from a closed two-caller set ("messages", "traces"). A
   two-case switch that errors otherwise (the security reading's note,
   gosec task 9).
6. `TestSeedScanCostPerThousandProjects`'s budget pin reads 4.0 s on
   the copied tree's first scan against its 3.75 s quiet line (it
   passes on its second leg). The line is set from the measured quiet
   reading (4.04 s) with a stated margin (a tenth: 4.44 s), never
   weaker than the named mutant's best leg (4.66 s), and a test holds
   the line between the two.
7. The sweep's "every SQL-executing internal package is swept" in
   fix-server-red-set's archived design names the nineteen packages of
   `rebindSweepPkgs`, not all: a ledger-corrected note only (no file;
   the archive stands as written).

## Impact

Two scripts, one devtool delegate, four recipe lines, two readers in
test files, one ingest function, one test constant, the lane skills'
wording. No product behaviour beyond `textDictID` refusing a name it
never received.
