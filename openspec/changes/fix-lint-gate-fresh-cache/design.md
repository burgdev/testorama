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

## 2. Rulings

R-C1. THE READING IS FRESH AND PRIVATE. `scripts/lint-baseline.sh`
creates an empty directory under its scratch (`$tmp/cache.XXXXXX`),
exports `GOLANGCI_LINT_CACHE` to it before the run, and removes it with
the scratch on every exit. The script's own environment carries no
other cache setting. Why: the warm cache reuses per-package results
after a callee's body changed, which no export-data hash records, so
the interprocedural linters read stale; the proof is the table. A
reused cache is never evidence, in a lane or at a landing.

R-C2. THE TWO KEYS ARE CORRECTED UPWARD, ONCE. At the landing the
master runs `write` with the committed file set aside (the born mode)
and keeps the result only if its diff against the committed file is
exactly the two lines and the `# Regenerated` header; any other line
and the landing stops. The upward write is lawful here and only here:
the recorded numbers were stale readings, not a debt the ratchet
guards; the proof is the finding list in R-C3. The header records the
correction.

R-C3. THE 8 FINDINGS ARE THE CONTEXT CLASS'S RESIDUE. Listed by file
and line in the task, each is a real `contextcheck` finding at HEAD:
`routes_admin.go:421`, `routes_oidc.go:437`, `routes_plugin.go:1278`,
`routes_reports.go:231`, `routes_users.go:439` and `:588`
(`internal/server`, six); `jsdetector_service.go:992` and `jsrun.go:136`
(`internal/triage`, two). `fix-lint-context` pays them: the two in its
Z5 wave (not yet run), the six in a Z1 revisit, the same law as every
other finding of the class (a real fix or a directive under design
3.2's form). Until then the baseline shelters exactly these 8 and the
lane that lowers the key reads fresh.

R-C4. THE G701 VARIANCE IS INVESTIGATED, NOT GUESSED AT. One fresh
reading counted 39 `G701` in `internal/ingest` where every other fresh
reading (five) counted 2; the 37 differ by file and line (casedesc.go:275,
globals.go:413, labelkinds.go:44, :50, :78, :106, requirements.go:261,
:348, :374, :395, :421, :428, :438, :445, :534, service.go:818, :835,
:862, :1135, :2270, :2291, :2318, :2459, :2502, :2519, :2560, :2621,
:3019, :3057, :3228, :3336, :3436, :3462, :3488, :4069, space.go:71,
textdict.go:45). The experiment (task 3): on a quiet box, fresh caches,
`GOMAXPROCS` at 2 and at the default, three runs each, the count per
run, at a recorded load; then the same under a load of the box's own
making (the triage package's focused families), the load recorded. Ruled from the result: (a) if the count is
a function of time or load, gosec's taint analysis carries a budget and
the gate cannot be honest with `G701` on: `.golangci.yml` excludes the
rule with the reason, the two recorded `G701` leave the count (a lawful
lowering), and the 39 are ledgered for `fix-lint-gosec` to evaluate by
hand; (b) if the count is stable, the quiet reading is the truth, the
key is corrected to it under R-C2's form, and the 37 join the gosec
class's residue. Until the experiment the key stands at 68.

R-C5. LANES IN FLIGHT. A lane that ran `just lint` before the landing
read through a reused cache. Its verdict on its own diff stands where
it is a deletion (a deletion reads the same on every cache); its "no
new finding" claim is re-read by the master, fresh, at the landing.

## 3. The pin

The script has no test of its own; the gate's pin is the reading
itself: after the change, `just lint` on a warm box reads 1626 and
green against the corrected file; the day's warm cache, read directly
without the script, still reads 1618 (the two readings side by side
are the oracle that the script no longer consults the warm cache). A
mutant: the export removed, `just lint` reads 1618 and is red on the
two keys (lower without lowering, and the two recorded higher counts).

## 4. Out of scope

The 8 findings' fixes (the context class's), the G701 rule's fate
(task 3 rules it), the linter's cache behaviour (upstream).
