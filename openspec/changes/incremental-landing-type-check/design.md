# Design: what may be reused, and who decides

## One judge

Caches reach a clone three ways: its own last check, the seed, and now another
clone. All three end in `web/scripts/type-check.mjs`, so the rule lives there
and nowhere else. The seed script only moves files; it compares two records
for one reason (below) and never computes one.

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

## Moving a cache between clones

`apply <clone> <from>` copies `<from>`'s caches and record, at the epoch, so
nothing is trusted by its time: a tree that equals the tested tip re-checks no
file, and a merged tree re-checks what differs and what imports it. So the
result never depends on what `<from>` holds: a train takes one
implementer's caches, and the other lots' files are differences like any
other. Comparing contents still reads every file (about 25 s on the box,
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
