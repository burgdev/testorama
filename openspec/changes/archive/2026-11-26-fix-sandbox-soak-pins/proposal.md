# fix-sandbox-soak-pins: the soaks hold under load, and the oracle tests a landing missed

## Why

**A landing missed two deliverables.** The archived change
`add-js-detector-runtime` lists `cmd/testorama-srv/sandbox_worker_adversarial_test.go`
first on its sweep's pathspec (`oracle-sweep.md` §9). The sweep landed
(`531c5dc1`) and the change was archived (`8d9dad85`) without that file,
and without the modified `cmd/testorama/sandbox_worker_e2e_test.go` the
sweep left as "the master's call". The cause was the master's own status
filter: it excluded every path containing `_work` (meant for the
evidence directory), which also matches `sandbox_worker`. So an archived
change claimed an oracle the repository did not hold.

**Under host load the warm-child soaks fail for reasons that are not
defects.** The pool retires a child at 1 s of CPU. A 200-result job
costs about 60 ms of CPU on a quiet host, 180 to 260 ms at load 20, 390
to 976 ms at load 24 to 27, and a second or more at load 49 to 64. On a
busy host the child is lawfully retired every one to five jobs, so a
floor of "at least 8 of 11 reused" is a quiet-host count, not a
statement about the warm path. The committed sibling
`TestSrvSandboxWorkerWarmSoak` fails the same way (`Reused: 2,
Retired: 38` of 40, every key golden, no deaths): a pre-existing flake
in the lane gate. Separately, at load 50 and above a lawful pattern in
the reference detector was refused by regexp2's 20 ms wall-clock
`MatchTimeout`.

## The reviews

An opus review of the two missed files found the adversarial list sound
(each item ended by its own budget on the provably shipped binary) and
the e2e soak's pool on default clocks, which the sweep's own §7 had
already recorded red under gate load. A fix round applied its six
findings with proof; this record is written after that round and before
the rulings below are implemented.

## The rulings (the master's)

1. **A soak's reuse pin is an accounting invariant, not a count.** Every
   spawn is explained by a lawful retirement; there are no deaths and no
   kills; every key is golden. A warm path that exits after one job
   shows a spawn nothing explains and goes red. On a quiet host the
   invariant yields the old floor or better. The counts are logged.
2. **The soak's `MatchTimeout` is widened**, with the reason beside it.
   The soaks prove no regex oracle; the regex oracle stays pinned at its
   default in the adversarial list.
3. **The sibling gets rulings 1 and 2.** Its free-headroom assertion is
   not touched: that is the headroom fix's pin.
4. **The soaks' jobs are sized for inflation** (round 2). A job's
   quiet-host CPU times sixteen must stay below half the retire line,
   so that no job a gate can see is killed by the hard CPU limit
   mid-job. The job counts and the headroom assertion stay, and every
   golden key is still covered. A host that inflates a job past the
   hard CPU limit is outside what a soak can pin: that is the sandbox's
   own limit, ledgered for the owner. (The finding: under fourteen
   burners the sibling lost job 2 to `RLIMIT_CPU` before it could
   retire.)

## For the owner (ledgered in `FOLLOWUPS.md`, not this change)

A 6 to 16 times CPU inflation per job under oversubscription means a
child retired after every job on a busy host, and a wall-clock regex
budget means a lawful pattern can be refused there. Both are production
questions: the retire policy and the regex budget.

## Scope

Tests only, in two packages. The delta records the guarantee the
soaks now pin, under the `plugins` capability the runtime lives in.
