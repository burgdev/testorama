# Design: what may be reused, and who decides

## One judge

Caches reach a clone three ways: its own last check, the seed, and now another
clone. All three end in `web/scripts/type-check.mjs`, so the rule lives there
and nowhere else. The seed script only moves files; it compares two records
for one reason (below) and never computes one. A seed's archive name (the
path, the TypeScript and vue-tsc versions) only finds a seed; what it finds is
judged by its record like any other cache.

## The record

`web/type-check.identity.tsbuildinfo` (git-ignored like every cache) holds:

- the path from `web/` to the real `node_modules`, and the TypeScript and
  vue-tsc versions;
- one hash of the installed lockfile's entries for `typescript`, `vue-tsc`,
  `@vue/language-core` and `@volar/*`: the checker can change under an
  unchanged vue-tsc version, and each entry names its dependencies' versions;
- one hash per TypeScript configuration: every `web/tsconfig*.json`, every
  referenced project and everything one extends.

It is written before the check runs, not after a green one, so the caches of a
red or killed check stay reusable. That is sound because caches under another
record are removed first: every cache present was written under the record
present.

The record is read at the run's start. Vue's compiler options live in the
configurations, so they are covered.

## Refused, or compared

A refused cache is removed and the check is full. Everything else keeps the
existing rule: the caches' times go to the epoch and vue-tsc compares
contents. A source file, a type package or a lockfile entry outside the
checker is therefore never a full check. A configuration change was compared
by contents before this change and is now refused: simpler to trust, and rare.

Accepted: a package deeper than the checker's own entries name (`@babel/parser`
under `@vue/compiler-core`) is not in the hash. Its change is compared by
contents, not refused; what contents cannot show (the checker behaving
differently on the same files) is left to the train's forced check.

## Moving a cache between clones

`apply <clone> <from>` copies `<from>`'s caches and record, at the epoch, so
nothing is trusted by its time: a tree that equals the tested tip re-checks no
file, and a merged tree re-checks what differs and what imports it. So the
result never depends on what `<from>` holds: a train takes one
implementer's caches, and the other lots' files are differences like any
other. Comparing contents still reads every file (about 21 s on the box,
against 76 s for a full check). The one
thing the script must not do is put a cache under a record that is not its
own: where the clone already holds caches under a different record, it adds
nothing.

## The safety that stays

- The seed's `make` runs `--force` on the landed commit, once per train.
- `just check committed-full` keeps `--force` (the quiet window).
- CI has no cache, so its check is full. No workflow changes.
- The 2.6 GB bar for taking a checker version is unchanged; the verdict line
  makes each run's peak visible and enforces nothing.

## The verdict line

vue-tsc runs in one process, which reports its own peak resident set as it
exits, so no `/usr/bin/time` is needed (some images have none). The line says
`reused the cache` when every cache was there to read, `reused N of M caches`,
or `full check` with why (`--force`, no cache, refused).

## The pins and the mutants

P6 and P7 are in `web/tests/typeCheckCache.spec.ts`, the Go cells in
`cmd/devtool/web_types_seed_test.go`.

| Behaviour | Cell | Reds under |
| --- | --- | --- |
| another checker, layout or configuration is refused by name, then checked in full | P6: the vue-tsc version, the forged records, another build of the checker, the configuration and the one it extends | nothing refused; refused caches kept; any one part left out of the record |
| caches with no record are refused | P6: caches that do not say what made them | no record trusted |
| `--force` replaces a refused cache | P6: `--force` replaces a refused cache | `--force` refuses nothing |
| a dependency outside the checker is compared | P6: a lockfile entry outside the checker | the whole lockfile hashed |
| a red check's caches are reused | P6: a red first check | the record written on green only |
| a landing reuses another clone's caches, and still finds an error of its own | P7: the same sources; a source that differs | the record never written; reuse read as full |
| `apply <clone> <from>` brings the caches and their record at the epoch, or the seed; no such clone is an error | `TestWebTypesSeedApplyFromAClone` | `<from>` ignored; the times kept; the record left behind; no fallback; a missing clone accepted |
| caches are never mixed under one record | `TestWebTypesSeedApplyNeverMixesRecords`, `TestWebTypesSeedApply` | the records not compared; a record written beside a kept cache |
| the seed carries the record | `TestWebTypesSeedApply` | the seed made without it |
| the verdict line | P7: a full check says why; P6: a red first check | a part counted as all; a verdict on `--dry`; a verdict on green only |

The memory bar and the seed's `make` keep the pins they had.
