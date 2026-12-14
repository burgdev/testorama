# The oracle sweep's landing, corrected (2026-11-26)

The sweep's own record (`oracle-sweep.md` §9) lists
`cmd/testorama-srv/sandbox_worker_adversarial_test.go` first on its
pathspec, and leaves the modified `cmd/testorama/sandbox_worker_e2e_test.go`
as "the master's call". Neither landed with the sweep (`531c5dc1`) nor
with the archive (`8d9dad85`). The cause was the master's status filter:
it excluded every path containing `_work` (meant for the evidence
directory), which also matched `sandbox_worker`. An archived change
claimed an oracle the repository did not hold.

Both files landed on 2026-11-26 through the change `fix-sandbox-soak-pins`,
after an opus review (the adversarial list sound; the soak's pool on
default clocks) and two fix rounds:

- The adversarial list as written, with its codegen items now three
  (`eval`, `Function`, a function's own constructor; §3 above says one),
  its `run` helper taking the subtest's own `t`, and its header naming
  what stays in-process.
- The e2e soak with its pool's clocks widened, its reuse pin an accounting
  invariant that holds under host load (every spawn explained by a lawful
  retirement; no deaths; no kills; every key golden), its jobs rotating
  20-key slices that together cover every golden key, and its temp dirs
  removed at exit.

What §7 recorded as a load-induced red ("170 of 200 … slot budget is
spent") was those default clocks ending jobs under gate load. The same
change fixes it.
