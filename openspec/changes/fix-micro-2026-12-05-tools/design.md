# Design: fix-micro-2026-12-05-tools (the tooling half)

One lane, seven items. Each item is its proposal line (A13); the
rulings below say what a test pins and which mutant reds (A4).

## R1 The count gate (`just typos`, `dev typos`)

`scripts/typos-count.mjs` drives `typos-lsp` as pi-lens 4.4.4 drives
it (`TyposServer`): the binary found by `TYPOS_LSP`, then
`~/.pi-lens/bin/typos-lsp`, then PATH; spawned bare; cwd, `rootUri`
and the one workspace folder are the repo root (the server resolves
the dictionary from the workspace folder, and with none it serves its
defaults); no `initializationOptions` (the repo owns a dictionary).
One `didOpen` per file of `git ls-files -co --exclude-standard` that
is text and at most 8 MiB; every open is answered by exactly one
publish (`did_open` always publishes, typos-lsp 0.1.56 `lsp.rs`), so a
request round trip after the opens is the barrier and an unanswered
open is a FAILURE naming the file, never a smaller count. The line
`typos: N findings over M files (typos-lsp x.y.z)` always prints;
`--max N` fails over N, listing every finding. Binary absent: SKIPPED,
exit 0, and exit 1 under `CI` (the `_sqlc-check` precedent). The
recipe pins `typos_max := "2"` (fix-typos-dictionary's two verbatim
records) and moves only with the dictionary, in the same commit. The
delegate takes no argument. PINS: `planTypos` and the registry
(`cmd/devtool`); the script against a fake server written by the test
(`typos_count_test.go`): M1 `<` for `<=` reds the passing case; M2
the unanswered guard dropped reds the silent server; M3 a config
injected, M4 no workspace folder, red the init assertion.

## R2 The web pool cap

`scripts/web-workers.sh` prints the width: `TESTORAMA_WEB_WORKERS` when
set (a positive integer, read base ten; anything else exits 2 naming
the knob); else half the cores, at least 1; under `CI` and no knob,
the cores less one (vitest's own run-mode default: an ephemeral runner
shares nothing, so its gate keeps its time). The justfile reads it
once (`web_workers := shell(...)`) and every `pnpm run test` passes
`--maxWorkers` (four sites: Tier 1's web slice, `_web-vitest`,
`_web-test`, `_ci-full`'s web leg) — pnpm forwards the flag, and `--`
would hand it to vitest as a file filter, so none is written. No
`--uncapped` door: the knob is the door. PINS: the script's five cases
(`web_workers_test.go`); a justfile source pin: every `pnpm run test`
carries the flag and the variable reads the script (M5: one recipe
loses the flag, reds naming its line).

## R3 `lexBraced` and the regex literal

Inside `${…}` a `/` opens a regex in expression position: at the
start, or after an operator, a separator, an opening bracket or a
keyword tail (the set `regexStartsHere` already judges); elsewhere it
is division. A regex is skipped by `scanRegex` (a class swallows a
`/`; a newline aborts, and then it was division). PIN
(`it_ui_paths_golden_test.go`): a table — the escaper's own template
(`'${v.replace(/\\/g, '\\\\').replace(/'/g, "\\'")}'`) and four more
(a brace in a class, a backtick in a regex, quotes in a class, a
division that stays one); and the two real files: each yields the
escaper's template as ONE literal, `'`, the interpolation, `'`. What
the arm gives back: at HEAD the two tokens swallowed 8,063 and 35,465
bytes — each script's whole tail — so six live call sites after the
escaper (one in ComposedResultDetail, five in CompareModeView) were
never read; read now, all six are in the golden with their verbs. M6:
the regex arm removed, reds six (the escaper's row, the backtick and
the quotes rows, the path after it, the two real files); a regex with a
balanced brace pair or a bare pattern lexes the same without the arm.

## R4 The sweep's two guards

The per-package walk of `TestQueriesRebindSweep` becomes
`rebindSweepWalk(pkg) (*rebindSweepReport, error)`; the test keeps
its assertions and messages byte for byte. Two synthetic packages,
each a temp dir (`rebind_sweep_guards_test.go`): (a) F1 — a const
without a placeholder, a function whose PARAMETER of the same name is
the query: dirty (the parameter is not the const); the const used
unshadowed reads clean; M7: the `!fn.shadows` clause dropped, reds
(a). (b) F3 — the DBTX forwarder on an EXPORTED type: dirty; its
unexported twin: a pass-through, counted; M8: the receiver condition
dropped, reds (b).

## R5 `textDictID`'s switch

The statement is written per case, Rebind-wrapped, for `messages` and
for `traces`; any other name returns an error naming it before any
statement runs (the rebind sweep reads the local as a Rebind var: the
walk stays clean without an allowlist entry). PIN (`textdict_test.go`,
`internal/ingest`): `shadows` errors, inserts nothing; M9: the default
arm returns `("", nil)`, reds.

## R6 The quiet line

`scanQuietLine` = 4.44 s: the highest quiet reading of record (4.04 s,
the plugin world's first leg in the db-template landing train's copy,
2026-12-04: load 2.4, probe 396 ms, both quiet; 4.03 s on the repeat)
and a tenth over it; the named mutant's best leg read 4.66 s
(`ats-37-mut-M1-after2.log`), 5 percent past the line. The messages
print the line's share of the tick in place of "a quarter". PIN
(`plugindetector_trigger_test.go`): the line is at or above the
reading of record, under the mutant's best leg and under the tick;
M10: 3.75 s reds the first; M11: 5 s reds the second. The harness is
not touched: the first leg's cost was not this lane's to measure (a
readings lane owns the box).

## R7 The note (no file)

The sweep covers the nineteen packages of `rebindSweepPkgs`. SQL is
executed outside it by `internal/links` (11 sites, each
`s.db.Rebind`-wrapped by reading), `internal/blobledger` (10: six
through a threaded `rebind`, four through package-level `fmt.Sprintf`
vars), `internal/commands/full` (one, `d.Rebind`),
`internal/testutil/dbtemplate` (one, a checkpoint var) and the
generated `internal/db/queries`. The lane hands the master this text
for the ledger; the archived design stands.

## Acceptance

Each pin red under its mutant, green on the tree; `dev typos` on the
tree reads 2 and passes, and reads about 3,200 and fails on a scratch
copy carrying one stray key; the touched families by name through
`./devtool test`; `just lint` once; the vocabulary gate; no web suite
(a readings lane owns the box's quiet).
