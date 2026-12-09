# Design: fix-micro-2026-12-09

Basis: the proposal's list, every line re-read on `da3aa384`; every fix
applied in the spec lane's working tree, measured, restored. The gates
are the tasks' (their section 2): the lane installs nothing and runs no
whole suite, no journey and no visual cell (no baseline can move: no
rule, token or template changes); the landing reads the same gates on
the committed tree, `just check web` first.

## 1. The one delta (CIT-1), and why no other

openspec 1.2.0 refuses a change without a delta ("Change must have at
least one delta", strict and plain alike: exit 1 on this tree with a
proposal and tasks alone). The brief's exception is a wrong citation
inside a spec, and three stand in one sentence of `web-ui-defects`' "The
defects registry filters structurally": line numbers that rotted under
later landings while the requirement's facts held. A4's law gives the
shape, the symbol: the MODIFIED block is the main block with two spans
changed; three citations lose their numbers, two joining tokens (`to`,
`:287`) go, and no word is added.

NOT folded: `TorListRow`'s `RegistryRow.vue:577`, `:880` (`design-system`),
in a requirement whose facts `unify-defects-runs-look` may have moved
with the lines (the defect row's 52px survives in comments alone): a
reading, not a micro's (F-3); `routes.ts:92`, the second line of the
comment it cites (the block opens at 91): true within its block. The
held H-5 (the touch-floor aside) would be a second delta, of a
requirement's wording and no citation: the brief bars it; the master
folds it directly (the B-N1 precedent) or rules it in.

RULED AT THE SPEC REVIEW (2026-12-09): F-1 JOINS as CIT-3 (the same
excerpt, the same comparison with `brand.css`: two values); F-2 is NOT a
mechanical re-citation (nine numbers would go, but the demo seed's reset
mode is no caller of the script since `c02d500f`: a sentence and a count
change), so it stays its owner's; F-3 waits for its reading. DOC-6, the
sixth lane lesson (a lane reads the worktree with `--no-optional-locks`),
rides in as a task.

## 2. CFG-1: why `no-undef` leaves the `.vue` scope, and nothing wider

Core `no-undef` asks the global scope for a name. `ParentNode` is a
type: `lib.dom.d.ts` (TypeScript 5.9.3) declares the interface alone,
Chromium throws ReferenceError on `typeof ParentNode`, and the
`globals` package (17.14.0) rightly omits it from its browser set. The
`.vue` block already parses every script with typescript-eslint's
parser, and `vue-tsc -b` (strict: the leg before the lint in the same
gate) reports a truly unknown identifier in a script or a template.
typescript-eslint's own
`eslint-recommended` override turns `no-undef` off for `.ts` for that
reason; in 8.72.1 its `files` lists four TypeScript globs and no
`.vue`. The fix gives the `.vue` block the same off, for the same
reason: nothing is checked less than the compiler checks. REJECTED: a
`ParentNode` global for `.vue` files (a runtime global that does not
exist, and the next type-only name would trip again); an inline
`eslint-disable-line no-undef` in `TorPopover.vue` (the brief says the
config; `ui/` is S2's zone; the security spec's suppression law governs
its security linters, and `no-undef` is not one). Measured: the tip's
lint 1 error, exit 1; 0 errors, exit 0 with the fix (the 102 warnings
the tip's own); the three spec files importing the config 34 passed.

## 3. CFG-2: the shebang moves, not the guard

The Deferred offers "moves the guard below `set -euo pipefail`, or
rules it deliberate". MEASURED on this box's bash: below `set -u` the
guard's `[ -z "$DEMO_FORCE" ]` dies with "DEMO_FORCE: unbound variable"
whenever the guard directory exists and the variable is unset, the
common case: the seed would refuse to start on every box with a
`.demo`. That option is logic and a trap. "Deliberate" is false: the
guard was prepended (`cb63b51d`). The shebang to line 1 is the fix with
no behaviour in it: to `bash file` a `#!` line is a comment wherever it
stands, and executed directly the file (mode 100755) now runs under
bash, as its mode promises. Lines from the old 23 on keep their numbers
(the docs-site's stale `:58` citation, F-2, is stale on its own). The
seed pin reads green through it.

## 4. DOC-1: the landed law, not D9's letter

M-f was queued as "DESIGN.md's passage lacks D9". D9's letter (the
stacked model keyed by the printed label; valued first, band last) was
superseded the night before by `fix-counts-bar-raw-key`: every widget
keys by the raw key. The sentence added states what the main spec rules
today, naming the landed change, never an archived letter the product
left.

## 5. MSG-1's class, and the skill lines

MSG-1 is a test's title: A8's "message string" (no logic, no
assertion), though the brief names four classes only: kept in the list
and said so, for the master to strike or keep. The five skill lessons
ride A13's doc class as the six of 2026-12-07 did (`4aef9d5b`); AGENTS.md
asks the owner's approval for skills ADDED, and the a11y bundle's one
bullet waited for the owner's yes (2026-12-08): if the master wants that
yes per line, DOC-3 to DOC-6 wait at the landing and the rest lands.

## 6. Held and found: the rule the lane keeps

HELD (H-1 to H-5): the ledger queued them under "the micro items", and
each edits test mechanics, script plumbing or product markup: A13 takes
none (two reviewers wrote "NOT A8's class" of their own). The 2026-12-08
micro's precedent is the master's explicit ruling (M-c: RULED IN). They
are written out with their exact fixes so a ruling costs one word; none
is a task. FOUND ON THE WAY (F-2, F-3): named, not absorbed (the
lane-worker's law: return, never widen; F-1 was absorbed by the
master's ruling alone, as CIT-3).
