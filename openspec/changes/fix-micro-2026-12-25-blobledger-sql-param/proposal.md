# Proposal: fix-micro-2026-12-25-blobledger-sql-param

<change type="fix_micro" scope="internal/blobledger, openspec/specs/storage">The
cure of a red `main`. One statement becomes a constant. A13's form: one
lane, one review, one landing. Zero web, zero migrations, zero callers
changed, no pixel moves.</change>

## Why

`main` is red at `49e7000e` (the landing of `add-cold-storage-tier`): the
`security` workflow's semgrep gate reports one blocking finding,
`semgrep.go-sql-string-concat`, at `blobledger.AnyCold`
(`internal/blobledger/blobledger.go`), which concatenated `PlaceCold` into
its SQL twice.

## The cure

The statement is the constant `anyColdScan` with `'cold'` written out: no
concatenation, no justification marker, no allowlist. Signature and
callers are unchanged.

## A departure from the brief: the place is not bound

The brief asked for `PlaceCold` as two query parameters. That form passes
the gate, but on Postgres it loses the partial indexes
(`WHERE place = 'cold'`, migration 00070) once the server settles on a
generic plan for the prepared statement, which it may after five runs.
Measured on postgres:17-alpine with 200,001 hot blob rows, after the
driver's own repeated runs (7 generic plans counted):

| form | plan on `blobs` | buffers | time |
| --- | --- | --- | --- |
| bound | Seq Scan, `place = $1` | 2848 | 23.2 ms |
| literal | Index Only Scan, `ix_blobs_cold` | 1 | 0.06 ms |

The cold tier's design (§2.3, §5.1) has this look answer from the partial
index, and at once where there is no tier. SQLite used both partial
indexes in either form.

## The pins and the mutants

- The gate, `just _sec-semgrep`: red at the base with the one finding,
  zero findings with the cure.
- `TestAnyCold` and `TestAnyColdPostgres`: the answer over no rows, hot
  rows, a cold blob and a cold pack. No cell held `AnyCold` in the ledger
  package before.
- `TestAnyColdPlanPostgres`: the statement `AnyCold` sends uses both
  partial indexes under `force_generic_plan`.
- Mutants: either arm reading `'hot'` reds `TestAnyCold`; the bound form
  reds the plan pin alone, on a `Seq Scan`.

## The spec

The `security` capability already states the gate. The delta is under
`storage`: one added requirement saying the look stays on the cold
indexes, the fact that decides the statement's form.
