# Design: fix-lint-gate-fresh-cache

## 1. The readings (2026-12-02, tree `e7d94975`)

| Cache | Runs | Total | `internal/server contextcheck` | `internal/triage contextcheck` | `internal/ingest gosec` |
|---|---|---|---|---|---|
| the day's warm cache (`~/.cache/golangci-lint`) | 3 | 1618 | 1 | 48 | 68 (G701: 2) |
| fresh, box loaded (load 18 to 22) | 4 | 1626 | 7 | 50 | 68 (G701: 2) |
| fresh, one reading between the day's runs (load not recorded) | 1 | 1663 | 7 | 50 | 105 (G701: 39) |

Warm-only findings: none. The fresh reading is a superset of the warm
one every time. The one 1663 reading is the outlier: two fresh runs of
the script minutes before and after it read 1626, and the box's load
at that moment was not recorded. R-C4 is the experiment that decides
whether it is the truth under a condition the other runs lacked.

The spec review of record (opus, fresh context, 2026-12-02; HEAD
`cc88298f`, its Go tree byte-identical to `e7d94975`; golangci-lint
2.15.0 on go1.27.3, gosec v2.29.0, contextcheck v1.1.6, 20 CPUs)
re-took the readings read-only, on scratch under `$HOME/.tmp-ci/`
removed after:

| Run | Cache | Load before (1/5/15) | Load after | Wall | Total | `internal/server contextcheck` | `internal/triage contextcheck` | `internal/ingest gosec` (G701) | Keys |
|---|---|---|---|---|---|---|---|---|---|
| A | the shared warm `~/.cache/golangci-lint` (231 MB) | 3.84 10.98 9.80 | n/a | 9 s | **1623** | **6** | 48 | 68 (2) | 161 |
| B1 | fresh private (empty dir) | 4.81 10.94 9.81 | 13.00 12.31 10.32 | 39 s | 1626 | 7 | 50 | 68 (2) | 161 |
| B2 | fresh private (empty dir) | 13.00 12.31 10.32 | 18.04 13.66 10.85 | 41 s | 1626 | 7 | 50 | 68 (2) | 161 |
| C | the script, `GOLANGCI_LINT_CACHE=<empty>` | 7.81 11.46 10.29 | 11.25 11.91 10.49 | 41 s | RED, exit 1, exactly 2 keys: `internal/server contextcheck: counted 7, recorded 1`; `internal/triage contextcheck: counted 50, recorded 48` | | | | |

- B1 and B2 match line for line (file, line and text). The fresh
  reading includes everything the warm one has. Fresh minus warm
  today: `routes_plugin.go:1278`, `jsdetector_service.go:992`,
  `jsrun.go:136` (3, not 8).
- The warm cache's reading is not fixed. The table above reads
  1618 / 1 / 48 for the warm cache; run A, the same cache on the same
  Go tree, reads 1623 / 6 / 48. Runs in between have refreshed five of
  the six server entries. A warm reading depends on what ran before
  it, so it cannot serve as an oracle (section 3 and the spec's
  sentence).
- G701 tree-wide in the fresh reading: 29 (internal/db 27: the 19
  backfill product sites plus 8 test sites; internal/ingest 2:
  `owner_shape_seed_test.go:140`, `:200`). That matches fix-lint-gosec
  design 3.7's "29". In 3 fresh readings the reviewer did not see the
  39-G701 outlier.
- Fresh cache size: 42 MB per run.
- The round-2 review's reading (opus, fresh context, tree `158fa203`,
  the proposed rule in a scratch copy of the config, an empty cache
  dir; load 35.16 before, 33.94 after; wall 81 s): 1624 findings in
  161 keys, no linter warning; `contextcheck` 65 over all keys;
  `internal/server contextcheck` 7; `internal/triage contextcheck` 50;
  `internal/ingest gosec` 66; G701 tree-wide 27, all in `internal/db`
  (backfill 6+7+6 = 19, `specimen_message_evidence_test.go` 5,
  `specimen_v2_evidence_test.go` 3). Its key-line diff against the
  committed file is exactly THREE lines: `internal/ingest gosec` 68 to
  66, `internal/server contextcheck` 1 to 7, `internal/triage
  contextcheck` 48 to 50. That is the landing's reading (R-C2) and
  task 1's oracle.

## 2. Rulings

R-C1. THE READING IS FRESH AND PRIVATE. `scripts/lint-baseline.sh`
creates an empty directory `mktemp -d "$tmp/lint-baseline-cache.XXXXXX"`
at step 2, passes it to the one run as a command prefix
(`GOLANGCI_LINT_CACHE="$cache" FAIL_ON_WARNINGS=1 golangci-lint run ...`,
no export, no subshell; a child process cannot touch its caller's
environment anyway), and the existing EXIT trap's `cleanup` removes it
(`rm -rf`; TERM, INT, HUP and every `fail` path covered, only SIGKILL
leaves the named dir behind). The variable is declared BEFORE the trap:
`cache=""` beside `json=""` and `files=""` (`lint-baseline.sh:86-87`),
so a `fail` before step 2 meets no unbound variable under `set -u`
(the script runs under it at `:49`; the trap is set at `:89`), and
`cleanup` reads `rm -f "$json" "$files"; rm -rf "$cache"` in that
order, so the json and files temp files never leak (the round-3 probe:
without the declaration a guard refusal printed `cache: unbound
variable`). The script's own environment carries no
other cache setting. Why: the warm cache reuses per-package results
after a callee's body changed, which no export-data hash records, so
the interprocedural linters read stale; the proof is section 1's tables
(run C is the script on the private cache, red on exactly the two
keys). A reused cache is never evidence, in a lane or at a landing.

R-C2. THE TWO KEYS ARE CORRECTED UPWARD, ONCE. At the landing, with
task 1's script (so the reading is fresh), the master runs `write` in
born mode on a scratch route (`LINT_BASELINE=$TMPDIR/flg-born.txt`,
absent). The KEY LINES of that file (`grep -v '^#'`) are compared
with the committed file's key lines; the diff must be exactly three
lines: `internal/server contextcheck 1` to `7` and
`internal/triage contextcheck 48` to `50` (upward, this ruling) and
`internal/ingest gosec 68` to `66` (downward, R-C4's rule); any other
key line stops the landing. The committed file is then built as: the committed
header through its `# Born` line, unchanged; one line
`# Regenerated <day> at <sha>: 1624 findings in 161 keys (upward correction, fix-lint-gate-fresh-cache R-C2: the fresh private cache)`;
then the scratch file's key lines. The upward write is lawful here and
only here: the recorded numbers were stale readings, not a debt the
ratchet guards; the proof is the finding list in R-C3. The next
downward `write` replaces this line (it keeps only `# Born`). The
durable record of the correction is this design, archived, and the
commit message, which carries the proof (the 8 lines).

R-C3. THE 8 FINDINGS ARE THE CONTEXT CLASS'S RESIDUE. Listed by file
and line in the task, each is a real `contextcheck` finding at HEAD:
`routes_admin.go:421`, `routes_oidc.go:437`, `routes_plugin.go:1278`,
`routes_reports.go:231`, `routes_users.go:439` and `:588`
(`internal/server`, six); `jsdetector_service.go:992` and `jsrun.go:136`
(`internal/triage`, two). `fix-lint-context` pays them: the two in its
Z5 wave (not yet run), the six in a Z1 revisit, the same law as every
other finding of the class (a real fix or a directive under
fix-lint-context design 3.5's form). The seventh server finding,
`routes_plugin.go:1292` (`breakerClose`), is the recorded 1, ledgered
at fix-lint-context/tasks.md:420 and :742; so 7 = 1 recorded + 6
residue, and 50 = 48 + 2. Until then the baseline shelters exactly
these 8 and the lane that lowers the key reads fresh.

R-C4. THE G701 VARIANCE IS PROVEN, AND ITS RULING IS (a). By 13:40
the master held FOURTEEN fresh readings of one Go tree (its own nine,
the opus reviewer's three, the gosec Z4 lane's two, in the worktree and
in two clones, at loads from 5 to 30, back-to-back pairs included):
eight read `internal/ingest gosec` 68 (G701: 2), six read 105 (G701:
39); only that key moves (the tree-wide G701 count is 29 or 66, exactly
the 37), and `contextcheck` read 65 every time. Neither the tree, nor
its location, nor the load explains which reading a run gives (the
worktree read 68 three times at 11:10 and 105 four times at 13:35 on
one Go tree; a clone read 68 in the same minute). The mechanism is
unnamed (a budget in gosec's taint exploration over the paths from the
server's handlers into ingest is the hypothesis); the gate does not
wait for it: a reading that changes between runs on one tree cannot be
compared to a file. THE RULING, outcome (a): ONE exclusion rule in
`.golangci.yml`, scoped to the path `internal/ingest/`, the linter
gosec, the text `G701`, with the reason and its one known cost in the
comment (THE RULE'S TEXT, next paragraph); the key drops
68 to 66 at the landing (the two stable G701s leave with the 37: a
lawful lowering, the whole 39 ledgered by file and line, read by hand
by `fix-lint-gosec` under R-LG-7's READING (the statement's variable
part; a user value is a SECURITY fault), never its directive); every
other G701 (the 19 backfill product sites and 8 test sites, 27 in all,
every one in `internal/db`) stays in the gate, where the readings were
stable. The twenty-run plan below is superseded, not met: (a) is ruled
on ANY variance on one tree, which fourteen readings prove; its source
read and its matrix were never run and are not needed. It stays as the
record of the plan.

THE RULE'S TEXT (the round-2 review of record's, verbatim; path-scoped
by ruling, never tree-wide: switching G701 off tree-wide would take the
27 stable `internal/db` findings, the 19 backfill sites among them, out
of the gate with no evidence that any of them varies). The rule sits
under `linters.exclusions.rules` (version "2"); v1's `issues.exclude-rules`
is IGNORED IN SILENCE on 2.15 (no error, no warning; `warn-unused`
cannot see it, since it is not a rule), so a worker who wrote it would
land a no-op. `path` is a regexp on the finding's path relative to the
config's directory; the config sits at the repo's root, so
`^internal/ingest/` matches the package's files, and `text` scopes the
rule to the rule id (the G202 on the same ingest line stays). The rule
is the last entry of the `rules:` list (`.golangci.yml:44`), after
R-L6's comment:

```yaml
      # R-C4 (fix-lint-gate-fresh-cache, design R-C4): gosec's G701
      # (taint) is out of the gate in internal/ingest only. Its count
      # there varies run to run on one tree (68 or 105 for the key in
      # fourteen fresh readings, 2 or 39 G701), and a reading that
      # changes between runs cannot be compared to a file. The 39 are
      # read by hand under fix-lint-gosec. The known cost: a new G701
      # in internal/ingest is not seen while this rule stands. G701
      # stays in the gate everywhere else (internal/db's 27 were
      # stable in every reading).
      - path: ^internal/ingest/
        linters: [gosec]
        text: G701
```

The path scope limits itself: `warn-unused: true` (`.golangci.yml:34`)
with the script's warning check turns the rule red the day it excludes
nothing, so if the variance ever reaches another package that key
flaps red, and the same ruling form extends to that one path on that
evidence. The config's header (`.golangci.yml:11-14`) says four
rulings exclude by path; it is amended to name five, its sentence
reading: "No path-wide exclude is added except the five rulings: the
four of openspec fix-lint-gate, design 7 (R-L3 and R-L4 are the two
rules under `exclusions` below, R-L5 and R-L6 the two refusals
recorded there as comments) and R-C4 of fix-lint-gate-fresh-cache, the
third rule, under `rules` below." The rule's oracle and mutant are
task 1's.

THE RECORD OF THE PLAN. One fresh reading counted 39 `G701` in
`internal/ingest` where every other fresh reading (five) counted 2; the 37 differ by file and line (casedesc.go:275,
globals.go:413, labelkinds.go:44, :50, :78, :106, requirements.go:261,
:348, :374, :395, :421, :428, :438, :445, :534, service.go:818, :835,
:862, :1135, :2270, :2291, :2318, :2459, :2502, :2519, :2560, :2621,
:3019, :3057, :3228, :3336, :3436, :3462, :3488, :4069, space.go:71,
textdict.go:45). The experiment (task 3): first the
outlier's provenance (the tree sha and `git status --short` of the run
that read 1663, from the ledger or the lane's log; if it is not the
same Go tree, the variance is void and the experiment closes as (b)).
Then gosec v2.29.0's taint source is read for a deadline, an iteration
or path budget, or a context timeout (cited file:line). Then fresh
caches, each run's sha, load (before and after) and wall time
recorded, the `internal/ingest gosec` count and its G701 number,
across: GOMAXPROCS 2 and default; golangci `--concurrency 1` and
default; a cold Go build cache (`GOCACHE` an empty dir) and the warm
one; quiet and under a self-made load (the triage package's focused
families). AT LEAST 20 runs in total. Ruled from the result: (a) if
the count on the same tree differs in ANY run, whatever the cause
(time, load, concurrency, or none found), the gate cannot be honest
with G701 in `internal/ingest`: `.golangci.yml` gains ONE path-scoped
rule (`path: ^internal/ingest/`, `linters: [gosec]`, `text: G701`),
never a global exclusion (that would drop all 29 G701 in the tree,
among them the 19 backfill product sites that fix-lint-gosec R-LG-7
(its design 3.7) reads one by one as a possible SECURITY fault),
recorded as a ruling with this reason. The two stable ingest G701
(`owner_shape_seed_test.go:140`, `:200`, R-LG-7's) leave the key (a
lawful lowering, 68 to 66) and are ledgered to fix-lint-gosec with the
37. The 39 are read by hand by `fix-lint-gosec` under R-LG-7's READING
(the statement's variable part; a user value is a SECURITY fault),
never its directive. While the rule stands, a `//nolint:gosec` on an
excluded line is reported unused by nolintlint, since exclusion rules
run before the nolint filter (proven by the round-2 probe). Each site's
verdict is recorded in fix-lint-gosec's task line, and a fault is
fixed in code. The rule leaves only when twenty fresh readings WITHOUT
it agree on `internal/ingest gosec` (the variance gone, upstream or by
code that removes the taint). Until then it is a standing ruling, and
fix-lint-gosec's deletion of the script does not remove it. So
fix-lint-gosec design 3.7's planned directive at
`internal/ingest/owner_shape_seed_test.go:200` (and `:140`) is not
written while the rule stands; the gosec lanes in flight are told (the
ledger). While the rule stands no directive can serve, for the reason above. A
directive on a line whose finding comes and goes would be unused on
the runs where it is absent, which is why the rule leaves only with
the variance (twenty agreeing readings); only then may R-LG-7's
directive form return, on a line every reading reports. R-LG-7's
other 27 G701 are untouched. (b) if 20 runs agree, the agreed count is the
truth; if it differs from 68 the key is corrected under R-C2's form,
and anything above 68 joins the gosec class's residue. Until the
experiment the key stands at 68 (the plan's own close, overtaken by the
ruling above: the key lands at 66).

R-C5. LANES IN FLIGHT. A lane that ran `just lint` before the landing
read through a reused cache. Every reading a lane took before the
landing is void, a deletion's included (an edited callee is exactly
what the reused cache misses); the master re-reads the lane's tree
fresh at its landing. A lane on the scratch route re-copies the
corrected committed file before its next `write`; the ledger tells
each lane in flight, the gosec lanes included: no R-LG-7 directive on
an `internal/ingest` G701 line while R-C4's rule stands (R-C4).

## 3. The pin

The script has no test of its own; the gate's pin is the reading
itself: after the change, `just lint` on a warm box reads 1624 and
green against the corrected file; the oracle that the script never
consults a caller's cache: `GOLANGCI_LINT_CACHE=$S/caller` (an empty
dir; `$S` the probe's scratch dir) set by the caller, `just lint` run,
then `$S/caller` is still empty, and the script's own
`lint-baseline-cache.*` dir under `$TMPDIR` is gone. A reading of the
warm cache is history-dependent (1618 in the morning, 1623 in the
evening of the same day) and is never an oracle. THE MUTANT: the cache
variable removed from the run line, the same probe fills `$S/caller`
(red), restored, empty again.

What the gate does not promise: the same count on every machine. The
G701 variance is ruled by exclusion on its one path (R-C4), and CI pins golangci-lint v2.1.0
(`.github/workflows/ci.yaml:23`) where this box runs 2.15.0; no cache
makes two linter versions agree. The requirement promises only that
the count never depends on what an earlier run left in a cache.

## 4. Out of scope

The 8 findings' fixes (the context class's), the 39 sites' reading
(fix-lint-gosec's, under R-C4), the linter's cache behaviour
(upstream). BLOCKED,
out of scope here, for the owner (the tasks' BLOCKED line; the master
ledgers it): CI's lint step, the action's raw `golangci-lint run` with
no baseline, its v2.1.0 pin against the box's 2.15.0, its cache
restored between runs.
