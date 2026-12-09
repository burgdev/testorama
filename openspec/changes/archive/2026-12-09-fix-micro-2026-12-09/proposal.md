# Proposal: fix-micro-2026-12-09

<change type="fix-micro" scope="web, docs, skills, specs">The daily micro of 2026-12-09</change>

## Why

THE OWNER'S STANDING RULING A13 (2026-12-03): "A daily micro-change:
comment, doc, citation and config fixes queue into one
`fix-micro-<date>` change: one spec-as-list, one lane, one GLM review,
one landing." THE MASTER'S BRIEF (2026-12-09, 18:34): every comment,
doc, citation and config fix the ledger queued today and still open,
each with its file, its line, its exact fix, its class and its gate;
no logic, no assertion, no UI copy (a visible string is not micro: it
is named for its own change). COLLECTED from `openspec/FOLLOWUPS.md`
at `da3aa384`: the ledger read whole from the 22:10 beat of 2026-12-08
(the queue's last full list before today) through the 18:43 entry of
2026-12-09. THE COUNT: FOURTEEN items in the list (TWELVE collected,
CIT-3 and DOC-6 ruled in by the master at the spec review), each re-read
on the tip (every line the ledger names was checked where it stands
today; the ones a landing closed since are named under Excluded); FIVE
the ledger routed here that are none of A13's classes (HELD, below: in
only by the master's ruling); THREE found on the way while collecting
(F-1 ruled in as CIT-3; F-2 and F-3 named, not absorbed). Every fix
below was APPLIED IN THE SPEC LANE'S
WORKING TREE, measured, and restored: the spec commits no product
file; the numbers are that dry run's.

THE LIST IS PROSE, NOT REQUIREMENTS: no assertion changes, no logic,
no visible string. THE ONE DELTA (CIT-1): openspec 1.2.0 refuses a
change without one ("Change must have at least one delta", strict and
plain alike: read on this tree when the change's directory held a
proposal and tasks alone), and the brief's own exception is "a citation
inside a spec is wrong": three line-number citations in one requirement
of `web-ui-defects` are wrong today, and CIT-1 corrects them by symbol
(A4's law: code cited by symbol, not line number). No other item states
behaviour or carries a delta.

THE GATES NAMED, ONCE. THE WEB GATE is `just check web` (`_web-test`),
whose last leg is `pnpm run lint` (the same leg rides `just check full`
and the Tier-3 battery). THE SEED PIN is `cmd/devtool`'s `SeedScratch`
tests (`./devtool test SeedScratch ./cmd/devtool`; L4 is the static leg
that reads the scripts as text). THE READ GATES every landing pays (the
token lint, the vocabulary gate, the spelling count gate, the LAW specs
by file: `designSystemLaw` among them reads `web/STYLEGUIDE.md`) read
these files: they stay as they are and pin no wording. THE SPELLING
COUNT GATE: NONE of the items touches it. Its two recorded findings
are quotations kept on purpose as the dictionary's proof of life (a
clipped word quoted in a comment of `TestRunReportView.vue`, a
misspelt one quoted in a comment of `navRailRound3.spec.ts`: not
spelled here, where the engine would count them); the count stays 2
(measured with every fix applied).

## What Changes

THE LIST. Each item names its file, the line AS IT STANDS at `da3aa384` (the
quoted text is the anchor: lines move, text does not), the exact fix,
its class, its source and its gate. An item that turns out to need
logic STOPS and RETURNS to the master, named (the lane-worker's law).

### Config

1. **CFG-1 (M-h; the web eslint's one error).** The file
   `web/eslint.config.js`: the `.vue` block at lines 218 to 223 sets
   the parser and no rule:
   ```
     {
       files: ['**/*.vue'],
       languageOptions: {
         parserOptions: { parser: tseslint.parser },
       },
     },
   ```
   THE FINDING IT PAYS: `web/src/components/ui/TorPopover.vue:180`,
   `function tabbablesIn(root: ParentNode): HTMLElement[]`, reads
   `'ParentNode' is not defined (no-undef)` on every whole-web run: the
   tip's `./devtool web lint` exits 1 on "103 problems (1 error, 102
   warnings)". THE CAUSE: core `no-undef` is a rule about runtime
   globals; `ParentNode` is a type-only DOM interface (Chromium:
   `typeof ParentNode` throws ReferenceError; `lib.dom.d.ts` declares
   the interface alone, and the `globals` package's browser set rightly
   omits it). typescript-eslint's own `eslint-recommended` override
   turns `no-undef` off for `.ts` ("TypeScript checks it already"), but
   in the installed 8.72.1 its `files` names no `.vue`. THE FIX: the
   block gains a `rules` entry, nothing else:
   ```
     {
       files: ['**/*.vue'],
       languageOptions: {
         parserOptions: { parser: tseslint.parser },
       },
       rules: {
         // Every .vue script here is TypeScript (lang="ts", strict), and the
         // compiler already reports an unknown identifier. typescript-eslint's
         // own `eslint-recommended` override turns no-undef off for .ts for
         // that reason, but its `files` names no .vue: so a DOM interface
         // used as a TYPE (ParentNode, TorPopover's tabbablesIn) read as an
         // undefined global - the web lint's one error, red on every run.
         // The same reason, the same off.
         'no-undef': 'off',
       },
     },
   ```
   Every `.vue` file in the tree carries `<script … lang="ts">` (none
   without: checked over `git ls-files`), and `vue-tsc` (the leg before
   the lint in the same gate, strict) reports an unknown identifier in a
   script or a template: no check is lost that the compiler does not do.
   THE ALTERNATIVES, REJECTED: listing `ParentNode` as a browser global
   for `.vue` files (a fiction: it is no runtime global, and the next
   type-only name would trip again); an inline `eslint-disable-line
   no-undef` in `TorPopover.vue` (the brief says the config; `ui/` is
   S2's zone). CLASS: config. SOURCE: the ledger's M-h (2026-12-08, 01:18
   and 22:10; 2026-12-09, 16:34: "it goes into today's micro change").
   GATE: THE WEB GATE, the one item a gate pins red or green: red on
   the tip, GREEN after ("102 problems (0 errors, 102 warnings)", exit
   0: measured). The three spec files that import the config
   (`eslint-safe-url-binding`, `eslintNoRawFontSize`, `radiusLint`): 34
   passed with the fix. ORACLE: `./devtool web lint` exits 0; `git grep
   -n "'no-undef': 'off'" -- web/eslint.config.js` names the one line.

2. **CFG-2 (the guard above `demo-seed.sh`'s shebang).**
   `web/scripts/demo-seed.sh`: the owner-data guard (its comment and
   the `GUARD_DIR` block, lines 1 to 21, landed `cb63b51d`) sits ABOVE
   the shebang at line 22, `#!/usr/bin/env bash`. The file is mode
   100755, yet executed directly it has no shebang on its first line;
   every caller runs it through `bash web/scripts/...` (the justfile's
   three sites), which is why nothing broke. THE FIX: the shebang line
   becomes line 1; the guard's twenty-one lines follow it byte for
   byte; nothing else moves (the old line 23 on keep their numbers).
   To a caller through `bash` the `#!` line is a comment wherever it
   stands; executed directly the file now runs under bash. THE
   ALTERNATIVE, REJECTED BY MEASUREMENT: the Deferred's first option,
   "moves the guard below `set -euo pipefail`", is logic and a trap:
   under `set -u` the guard's `[ -z "$DEMO_FORCE" ]` aborts with
   "DEMO_FORCE: unbound variable" whenever the guard directory exists
   and the variable is unset (the common case: probed on this box's
   bash); "rules it deliberate" is false (the guard was prepended).
   CLASS: config (the script's interpreter line: a declaration, not a
   statement). SOURCE: the archived `fix-seed-scripts-private-tmp`
   proposal's Deferred; the ledger's 02:03 entry. GATE: the seed pin
   reads the script (L4 names every line holding a `/tmp/` path) and
   stays green with the fix (`ok … 6.249s`, race on). ORACLE: `head -1
   web/scripts/demo-seed.sh` is `#!/usr/bin/env bash`; `bash -n` clean;
   `git diff` shows one line removed at 22 and one added at 1; `wc -l`
   unchanged; the seed pin ok.

### Citation

3. **CIT-1 (THE DELTA: three wrong line-number citations in one
   requirement).** `openspec/specs/web-ui-defects/spec.md`, the
   requirement "The defects registry filters structurally" (lines 1297
   to 1358). Lines 1315 to 1316 cite "today's `rowSearchText`,
   `registryRows.ts:302`, as `DefectsView.vue:283` to `:287` runs it":
   `registryRows.ts:302` is today a comment above `groupLevel`
   (`rowSearchText` is exported at 391), and `DefectsView.vue:283` to
   `:287` are a list's options (the pass runs at 298 and 319). Line
   1326 cites "the bar's `rawGrammar` (`TorFilter.vue:1083`)": line
   1083 is inside `commitRename` (the prop is read at 1241). THE FIX,
   by symbol (A4):
   ```
   `rowSearchText`, `registryRows.ts`, as `DefectsView.vue`
   runs it): a suggestion by its message, its trace and its case, a
   ```
   (the second line keeps its own first words) and `(`TorFilter.vue`)`
   in place of `(`TorFilter.vue:1083`)`. The MODIFIED block in
   `specs/web-ui-defects/spec.md` is the main block with those two
   spans changed and nothing else: three citations lose their numbers,
   the span's two joining tokens (`to`, `:287`) go, and no word is
   added. The requirement's facts stand (`rowSearchText` in
   `registryRows.ts`; `DefectsView.vue` runs it; `TorFilter.vue`'s
   `rawGrammar` turns the text into chips): only the line numbers
   rotted. CLASS: citation. SOURCE: found on the way while collecting
   (not in the ledger): the brief's exception, and the one delta
   openspec forces. GATE: none pins it; `openspec validate --strict`
   reads the delta. ORACLE: `git grep -n -E
   "(registryRows\.ts|DefectsView\.vue|TorFilter\.vue):[0-9]+" --
   openspec/changes/fix-micro-2026-12-09/specs/` finds nothing (the
   delta alone: this proposal's own prose names the stale numbers, and
   CM-1's `TorFilter.vue:3398` is a true citation), and after the
   archive the same grep under `openspec/specs/web-ui-defects/`; `git
   grep -n "export function rowSearchText" --
   web/src/components/defects/registryRows.ts`, `git grep -n
   "rowSearchText(r)" -- web/src/views/DefectsView.vue` and `git grep
   -n "props.rawGrammar" -- web/src/components/filter/TorFilter.vue`
   each name their symbol.

4. **CIT-2 (the DESIGN.md token excerpt).** `DESIGN.md:91`, in the dark
   block of the token excerpt (`<!-- tokens -->`), reads
   `  --color-nav-item-text-active: var(--tor-spring-500);`. The
   authoritative file, `web/src/styles/brand.css:296`, reads
   `--color-nav-item-text-active: var(--tor-spring-400);` (the audit
   cluster's R0-d, landed `32bc56bc`: the active pair measured 4.35 in
   dark on spring-500). The excerpt's own table (line 115) already says
   spring-400; the CSS excerpt does not. THE FIX: the line becomes
   `  --color-nav-item-text-active: var(--tor-spring-400);`. Nothing
   else in the excerpt moves by this item (its other values were
   checked against `brand.css`: two lines drift, CIT-3 below). CLASS:
   citation. SOURCE: the ledger's 03:03 entry
   ("DESIGN.md's dark `--color-nav-item-text-active`: spring-500
   against brand.css's spring-400: a micro"), 03:08 and 03:39. GATE:
   none (the token lint reads `var()` references, not prose). ORACLE:
   `git grep -c "nav-item-text-active: var(--tor-spring-400)" --
   DESIGN.md` is 1 and the spring-500 spelling 0 under `DESIGN.md`.

### Doc

5. **DOC-1 (M-f: the DESIGN.md passage lacks the literal "no value"
   law).** `DESIGN.md:643`, in "THE NO VALUE GROUP" passage of the
   dashboards bullet, reads `  membership is never colour alone.
   Builtin column levels never gain it`. The passage says nothing of a
   value that LITERALLY reads "no value", which the main spec rules
   (`web-ui-dashboards`: "decided by the RAW key, never by the printed
   label", two scenarios). THE FIX: one sentence after "colour
   alone.", the words after it untouched:
   ```
     membership is never colour alone. A value that LITERALLY reads
     "no value" is not that group: every widget keys its buckets, series,
     slices and legend entries by the RAW key, never by the printed label,
     so the genuine one keeps its own column, series or slice (unmuted, in
     its hue, with its own count) beside the reserved group's muted one
     (fix-counts-bar-raw-key). Builtin column levels never gain it
   ```
   The sentence states the LANDED law, not the letter of the archived
   D9 it was queued under ("keyed by the printed label, valued first,
   band last"): `fix-counts-bar-raw-key` (`7052956d`) superseded that
   letter the night before this micro. CLASS: doc. SOURCE: the ledger's
   M-f (2026-12-08, 01:25; the 22:10 list). GATE: none. ORACLE: `git
   grep -c "by the RAW key, never by the printed label" -- DESIGN.md`
   is 1 (0 today).

6. **DOC-2 (the styleguide line on the focus return).**
   `web/STYLEGUIDE.md:179` to `181`, in "The grouping levels", read
   `  the row's band, and only the add keeps the host's height` /
   `  (fix-grouping-control-and-defect-head, F1). THE` / `  HOST
   VOCABULARY (unify-defects-runs-look, design 5, Q2): a surface`. The
   change landed the focus return (its F3 and N1: the main spec's
   paragraph under the same requirement) and the styleguide's passage
   never said so. THE FIX: after "(fix-grouping-control-and-defect-head,
   F1)." and before "THE HOST VOCABULARY", one law in the passage's own
   voice; the passage reads then:
   ```
     the row's band, and only the add keeps the host's height
     (fix-grouping-control-and-defect-head, F1). THE FOCUS RETURNS WITH THE
     WRITE (the same change, F3 and N1): a re-pick lands it back on the
     re-picked chip's pick button once the levels change (after its "No
     grouping" row, on the chip before it, else the add button); the remove
     button lands it on the chip now at the removed slot, else the chip
     before it, else the add button; an add that reaches a host
     vocabulary's ceiling, on the new chip's pick button; each return is
     armed only by a write that changes the levels, and disarms once it
     fires. THE
     HOST VOCABULARY (unify-defects-runs-look, design 5, Q2): a surface
   ```
   (the first and the last two lines are the passage's own, kept: the
   insert runs from "THE FOCUS" to "fires."). Every clause is the main
   spec's sentence (`openspec/specs/design-system/spec.md`:
   "A chip's re-pick SHALL return the focus … disarm it once it fires").
   CLASS: doc. SOURCE: the archived `fix-grouping-control-and-defect-head`
   proposal's Deferred ("the styleguide line on the re-pick's focus
   queues into the micro-change"); the ledger's 14:30 entry (2026-12-08)
   and the 22:10 list. GATE: none (the LAW specs read the file and stay
   green with the fix: `designSystemLaw` 100 passed, one skip). ORACLE:
   `git grep -c "THE FOCUS RETURNS WITH THE" -- web/STYLEGUIDE.md` is 1.

7. **DOC-3 (a lane-skill lesson: the symlinked `node_modules`).**
   `.agents/skills/lane-worker/SKILL.md`: a new bullet after "A LANE
   KILLS ONLY ITS OWN" (lines 54 to 59), before "FAST checks":
   ```
   - **NEVER AN INSTALL THROUGH A SYMLINKED `web/node_modules`**: a lane's
     `web/node_modules` is the worktree's, symlinked; the web build
     recipes run `pnpm install` first (`dev web build`, the demo
     rebuild, the full check, the release battery), and an install
     through the symlink rewrites the shared `.modules.yaml` (the
     worktree's own install then wants to purge every running lane's
     modules). Build the web by the recipe's own steps by hand with the
     install left out (`scripts/gen-web-buildinfo.sh`, `pnpm run build`,
     `scripts/gen-embed.sh`, the go build, each under the compile slot);
     the master's repair is the one
     line of `.modules.yaml`. Evidence: 2026-12-08, the shared
     node_modules incident at fix-label-leaf-hash-by-runs' landing.
   ```
   CLASS: doc. SOURCE: the ledger's 03:49 entry (2026-12-08: "THE
   LESSON (a lane-skill line at the next micro)"). GATE: none (the
   skill-link guard reads the symlink only). ORACLE: `git grep -c "NEVER
   AN INSTALL THROUGH A SYMLINKED" -- .agents/skills/` is 1.

8. **DOC-4 (a lane-skill lesson: a surface's new name reaches every
   journey).** The same file, the bullet after DOC-3's:
   ```
   - **A SURFACE's NEW NAME OR BADGE FORM REACHES EVERY JOURNEY**: the
     lane's unit pins are not the whole gate (the journey battery runs at
     the landing's committed-tree check and in the quiet window); grep
     `web/tests/journey/` for the old grammar before the handoff and
     re-pin each cell that names it. Evidence: the night of 2026-12-07
     (the ledger's 00:05 entry), nav.e2e's two stale legs on the landed
     tree, closed by fix-a11y-leftovers.
   ```
   CLASS: doc. SOURCE: the ledger's entry after the label-leaf's landing
   (headed 00:05 by the clock, 2026-12-07: "A LESSON for the lane
   skills: a change that alters a surface's accessible name or badge
   form updates EVERY journey that asserts it"). GATE: none. ORACLE:
   `git grep -c "REACHES EVERY JOURNEY" -- .agents/skills/` is 1.

9. **DOC-5 (a lane-skill lesson: every server a lane started, and the
   master's sweep).** Four files.
   `lane-worker/SKILL.md`, the bullet after DOC-4's:
   ```
   - **YOUR EXE-CHECKED STOP COVERS EVERY SERVER YOU STARTED**: the
     before and after builds of an evidence pair, a second clone, each by
     its recorded pid with the cwd and the exe read; a lane that dies on
     a provider error or a usage limit leaves its server running, and the
     master's sweep finds it by its cwd OR the BINARY's path under the
     scratch root (one run with the worktree as its cwd hides from a
     cwd-only sweep). Evidence: 2026-12-09, six servers of dead lanes
     swept by the master before 05:09, five hidden from a cwd-only sweep,
     the oldest two days old, one sitting on a landing check's port.
   ```
   `lane-master/SKILL.md`, the "board rhythm" bullet: its line `  a kill
   request denied: the pids were another lane's build.` gains ` THE
   SERVER` at its end, and these lines follow it (before `- **Continuation
   pattern**`):
   ```
     SWEEP, EVERY BEAT AND BEFORE EVERY PORT IS ASSIGNED: a lane that dies
     on a provider error or a usage limit does not stop its server; list
     every `testorama serve` process by its cwd OR its exe's path under
     the lane scratch root (a dead lane's server run with the worktree as
     its cwd hides from a cwd-only sweep), read each pid's exe and cwd,
     stop it by that pid alone; the demo's processes untouched. Evidence:
     2026-12-08, eleven stale servers, some a day old (the port
     collisions' root); 2026-12-09, six more before 05:09, five that the
     cwd-only sweep had hidden, one on a landing check's assigned port.
   ```
   `lane-code-reviewer/SKILL.md` and `lane-ui-reviewer/SKILL.md`, one
   bullet each at the end of "The method" (after "delete after." and
   after "stale evidence is a finding."):
   ```
   - A private port assigned to you that is occupied is REPORTED, never
     swapped for another lane's; every server you start is stopped by its
     recorded pid after the cwd and exe read, everyone your clones ever
     started (a before and after pair, a second clone). Evidence:
     2026-12-08, eleven stale servers of dead lanes; 2026-12-09, six more.
   ```
   CLASS: doc. SOURCE: the ledger's 06:41 entry (2026-12-08: "THE LESSON
   (a lane-skill line at the next micro …)") and its 04:17 and 05:09
   entries (2026-12-09: "A RULE FOR THE LANE SKILLS (the micro queue)").
   GATE: none. ORACLE: `git grep -c "EXE-CHECKED STOP COVERS EVERY SERVER"
   -- .agents/skills/lane-worker/SKILL.md`, `git grep -c "THE SERVER" --
   .agents/skills/lane-master/SKILL.md` and `git grep -c "assigned to you
   that is occupied is REPORTED" -- .agents/skills/` (2) each name their
   line.

### Comment

10. **CM-1 (VT8: the comment above the two inline rules).**
    `web/src/components/filter/TorFilter.vue:3398` to `3400` and the
    identical copy at `3430` to `3432`:
    ```
    /* ── the inline popover variant (fix 4): nested in a dialog, the
     * picker/value-step render IN FLOW — the dialog body scrolls, the
     * footer is pushed down, never covered or clipped ── */
    ```
    The fix round of `fix-run-view-filter-card-clipped` bound `inline`
    on the save form and the named card too ("the save form and the
    named card join the picker's in-flow law (`inline` on every
    panel)": its design 4). THE FIX, both copies:
    ```
    /* ── the inline popover variant (fix 4): nested in a dialog, every
     * panel renders IN FLOW (the picker, the value step, the save form and
     * the named card) — the dialog body scrolls, the footer is pushed
     * down, never covered or clipped ── */
    ```
    The two identical rule blocks below the comments are a standing
    duplication, a refactor's: NOT here (Excluded). CLASS: comment.
    SOURCE: the ledger's 11:51 and 12:10 entries (VT8, "A13's micro
    list"); the record's VT8. GATE: none (eslint on the file: no
    finding). ORACLE: `git grep -c "picker/value-step render IN FLOW" --
    web/src/components/filter/TorFilter.vue` is 0 (2 today) and `git
    grep -c "the save form and" --
    web/src/components/filter/TorFilter.vue` is 2 (the two comments).

11. **CM-2 (M-i: the comment that says a label level is not
    filter-addressable).** `web/src/components/runs/TestRunGroupedList.vue:237`
    to `238`:
    ```
    /** the link beside the toggle: PROPERTY levels only (a label kind is not
     *  filter-addressable on testruns — the deferred label leaf gap) */
    ```
    False since `fix-label-leaf-expansion`: a label kind IS
    filter-addressable (`label.<kind>==v`, and the empty literal for its
    no value group), as `web/src/lib/groupLevelKind.ts`'s own header
    says ("a label head still carries no link (the deferred label
    no-value link)"). THE FIX, in that file's words:
    ```
    /** the link beside the toggle: PROPERTY levels only (a label kind is
     *  filter-addressable on testruns too since fix-label-leaf-expansion, but
     *  its no value head carries no link: the deferred label no-value link) */
    ```
    CLASS: comment. SOURCE: the ledger's M-i (2026-12-08, 01:28; the
    22:10 list). GATE: none (`testRunsGroupedLevels.spec.ts`, which
    pins the link's law: 34 passed with the fix). ORACLE: `git grep -n
    "deferred label leaf gap" -- web/` finds nothing (1 today) and `git
    grep -c "the deferred label no-value link" --
    web/src/components/runs/TestRunGroupedList.vue` is 1.

### Message string (A8's class: a test's title; none of the brief's four, no assertion touched)

12. **MSG-1 (M-e: the stale test title).**
    `web/tests/testRunsGroupedLevels.spec.ts:595`:
    ```
      it('P14 a label level\'s leaf fetch stays today\'s (the deferred leaf gap, never side-fixed)', async () => {
    ```
    Its assertion pins the FIXED wire (`label.env==''`): the title still
    says "the deferred leaf gap". THE FIX, the title string alone
    (parallel to the P14 property title above it, "expanding a property
    no value group fetches the OR predicate"):
    ```
      it('P14 expanding a label no value group fetches the empty literal (fix-label-leaf-expansion)', async () => {
    ```
    CLASS: message string (a test's description: A8 names the class; the
    brief names four and bars assertions, and none is touched). SOURCE:
    the ledger's M-e (2026-12-07, 21:09 and 21:12; 2026-12-08, 01:28;
    the 22:10 list). GATE: none. ORACLE: `git grep -n "the deferred leaf
    gap" -- web/` finds nothing (1 today).

### Citation and doc, ruled in at the spec review (2026-12-09)

13. **CIT-3 (F-1, RULED IN by the master: two more stale values in the
    same DESIGN.md excerpt).** `DESIGN.md:79`, the light block of the
    token excerpt, reads
    `  --color-bg-raised: #fcfdfd;  --color-bg-overlay: #ffffff;`, and
    the excerpt's table, line 108, the light cell of the
    `--color-bg-overlay` row, reads `#ffffff`: `brand.css:94` binds
    `--color-bg-overlay: #fbfefe;` (the no-`#fff` law, landed `dcdd7d9c`),
    and the excerpt's next sentence says "never `#000`/`#fff`". THE FIX:
    `#ffffff` reads `#fbfefe` on both lines; nothing else moves (every
    declaration of the excerpt and every literal cell of its table was
    compared with `brand.css`'s theme blocks at the spec review: after
    CIT-2 and this item all match; no script writes the excerpt). CLASS:
    citation. SOURCE: found on the way while collecting (not in the
    ledger); RULED IN by the master (2026-12-09). GATE: none (the token
    lint reads `web/src`, never `DESIGN.md`; no test parses the excerpt).
    ORACLE: `git grep -c "#ffffff" -- DESIGN.md` prints nothing (2 today)
    and `git grep -c "#fbfefe" -- DESIGN.md` is 2 (none today).

14. **DOC-6 (the master's sixth lane-skill lesson: a lane reads the
    worktree without the index lock).** `.agents/skills/lane-worker/SKILL.md`,
    the bullet after DOC-5's:
    ```
    - **A READ OF THE WORKTREE TAKES NO LOCK**: a lane that reads the shared
      worktree with git (`git status`, `git diff`, from inside it or through
      `-C`) passes `--no-optional-locks`, or sets `GIT_OPTIONAL_LOCKS=0` in
      its environment: both take the worktree's index lock briefly, to write
      back the refreshed stat cache, and while it is held the master's
      commit is refused (the lock gone when read). Evidence: 2026-12-09,
      the micro spec's own commit refused twelve times across two tries.
    ```
    CLASS: doc. SOURCE: the master's ruling (2026-12-09; the ledger's 19:17
    note: "refused the spec's commit twelve times across two tries"; the
    number is the ledger's). GATE: none (the skill-link guard reads the
    symlink only). ORACLE: `git grep -c "A READ OF THE WORKTREE TAKES NO
    LOCK" -- .agents/skills/lane-worker/SKILL.md` is 1 (none today).

## Held: routed here by the ledger, none of A13's classes (in only by the master's ruling)

Each is queued in the ledger under "the micro items"; each edits test
mechanics, script plumbing or product markup, which A13 does not take
(the 2026-12-08 micro's precedent: its one such item, M-c, was RULED IN
by the master in so many words). NOT TASKS: none is implemented unless
the master rules it in before the lane opens; a ruling in adds its task
line, in the master's words.

- **H-1, the spy leak (test mechanics).**
  `web/tests/reportV3RunSwitcher.spec.ts:624`: `vi.spyOn(document.documentElement,
  'clientWidth', 'get').mockReturnValue(390)` is never restored; the K5
  cell works around it (lines 653 to 659: five comment lines and a
  `mockRestore()`). THE FIX, proven by its reviewer (26 passed whole,
  K5 alone, two shuffled seeds): the cell holds the spy, `const
  clientWidth = vi.spyOn(…)`, its body in `try { … } finally {
  clientWidth.mockRestore() }`; the K5 cell's six lines go. Source: the
  ledger's 07:07 and 07:34 entries; the row semantics record's Q1.
- **H-2, the `report-live` cell's serial position (test mechanics).**
  `web/tests/visual/keyViews.vis.ts:86` to `95`: fourth of nine in a
  serial describe; on a seed older than fifteen minutes its named error
  leaves eleven cells "did not run". THE FIX, its reviewer's patch
  ready: the ten lines move after `board-tv`, the comment three lines
  longer. Its reviewer's words: "NOT A8's class". Source: the ledger's
  00:33 entry; the live label's record, C4.
- **H-3, the head's unreferenced id (dead markup).**
  `web/src/components/filter/TorGroupByPicker.vue:656` to `657`: the
  section head's `<p>` keeps its id binding, ``:id="`${testid}-sec-${si}`"``;
  its one occurrence in `web/` is the binding itself. THE FIX: the line
  goes. Source: the picker a11y record's OBS-2; the ledger's 02:03
  entry.
- **H-4, the house python interpolation (script plumbing).**
  `web/scripts/demo-seed.sh:130`, `:297`, `:306` and
  `web/tests/journey/seed-journey.sh:211`, `:348` read a shell path
  inside python source (`open('$SEED_TMP/resp.json')`): a `TMPDIR`
  holding a quote ends the seed loudly. THE FIX: the path as an argument
  (`python3 - "$SEED_TMP/resp.json"`, the repair step's form at
  `demo-seed.sh:91`). Source: the seed scripts' record, N1; the ledger's
  01:24 entry.
- **H-5, the touch-floor aside's wording (a main spec requirement's
  text).** `openspec/specs/design-system/spec.md:1585`: the
  parenthetical "(on a `band` host, one whose row already gives a 44 px
  band, the chip takes the floor too by filling that band; only the
  add-level button's box keeps the host's height and its `.tor-hit` band
  gives the 44 by 44 reach)" restates the rule the next two sentences
  give in full. THE FIX, opus's own: the parenthetical becomes "(the
  band host's rule follows)". It lives in a requirement: a MODIFIED
  delta of "Grouping levels are one primitive", or the master's direct
  fold (the B-N1 precedent, `a61af4a7`); the brief bars a delta that is
  no citation. Source: the ledger's 16:47 entry (2026-12-08); the opus
  record's note; the 22:10 list.

## Found on the way (not in the ledger; F-1 ruled in as CIT-3; F-2 and F-3 named for the master, not absorbed)

- **F-2, the docs-site's pidfile paragraph cites lines that rotted:
  NOT mechanical, held (the master's ruling at the spec review).**
  `docs-site/docs/developers/test-strategy.md:866` to `876` ("Eight
  sites call it … `justfile:1329` … `web/scripts/demo-seed.sh:58`"):
  none of its TEN line citations (nine in the justfile, the demo seed's
  one) names its site today, and `scripts/stop-recorded-pid.sh:181` at
  the section's line 882 is a further one. Nine are a re-citation by
  symbol (the recipes are named; the numbers go); the tenth is content:
  the demo seed's reset mode is no caller of the script since
  `c02d500f` (it runs `just demo stop`), so "Eight sites" and its
  sentence change. A doc fix that re-reads the sites: a later micro's,
  or its owner's.
- **F-3, two line-number citations in a design-system requirement.**
  `openspec/specs/design-system/spec.md:347` ("TorListRow"):
  `RegistryRow.vue:577`, `:880` name lines that
  `unify-defects-runs-look` moved; the requirement's own facts need a
  reading with them (the defect row's 52px survives in comments alone).
  Not folded blind; RULED held for a reading (the master, 2026-12-09).

## Excluded, with the reason

- **The Defects placeholder's `status==open` vocabulary** (the ledger's
  18:27 entry: "a micro candidate"): UI COPY, a visible string: the
  brief names it for its own change.
- **The justfile's fixed names under the shared `$TMPDIR`**: RULED NOT
  MICRO (2026-12-09, 02:38: `fix-justfile-tmpdir-fixed-names`, a spec'd
  change: recipe behaviour in a shared file).
- **`aria-selected` tracking the cursor**: logic; the switcher's law
  landed (`fix-switcher-cursor-after-filter`), the pickers' is in
  `fix-pickers-combobox-laws`.
- **M-k and M-l** (2026-12-08): ASSERTIONS (a cell that can never fail;
  a new unit pin). **N1 of the journey reds' review** ("U2 does not
  bound the rule to its media"): an assertion, its reviewer's words.
- **M-g** (the golangci `G701` rule's warning): EXAMINED, AS DESIGNED.
  The warning ("Skipped 0 issues by rules … `G701` …
  `^internal/ingest/`", exit 2 under `FAIL_ON_WARNINGS=1`) shows on a
  run scoped away from `internal/ingest/` only (reproduced on
  `./cmd/devtool`); it is `warn-unused: true` doing what
  `fix-lint-gate`'s design 3 ruled (naming a rule that excludes nothing
  rather than letting it die in silence), and the gate itself (`just
  lint`, `./...`) is green on every landing. No config edit pays it
  without reversing that ruling; the ledger's two last queue lists no
  longer name it.
- **The two identical inline style blocks in `TorFilter.vue`** (seen at
  the clipped card's fix round): a refactor, never a micro item.
- **The polish items** (the ledger's list of 2026-12-08, 22:10, and
  today's: the scroll legend's page break, the "+ Ad" placeholder, the
  "no results" contrast, the plus's first click): UI, each its own
  change.
- **The L21 scanner's `:class` blind spot**: a scanner change
  (`fix-l21-scanner-class-fills`), ruled 2026-12-09, 04:58.
- **The spelling gate's two recorded findings**: kept on purpose
  (Why).
- **CLOSED BEFORE THIS MICRO, checked on the tip**: the day's verbatim
  comment and doc items were each folded at their change's landing (the
  engine's "flips vertically alone" comment and the styleguide's
  `shiftIntoView` row at `4e3f7395`; the live label's C5 at
  `90894891`; the row semantics' T1 at `3843da9c`; the seed scripts'
  V1 to V3 at `7b61d4c0`; the cursor's VT1 at `869ec2ec`; the journey
  reds' VT1 at `6cd1462e`): none is open.

## Impact

Affected: `web/eslint.config.js` (CFG-1); `web/scripts/demo-seed.sh`
(CFG-2); `openspec/specs/web-ui-defects/spec.md` through the delta at
the archive (CIT-1); `DESIGN.md` (CIT-2, CIT-3, DOC-1); `web/STYLEGUIDE.md`
(DOC-2); `.agents/skills/lane-worker/SKILL.md` (DOC-3, DOC-4, DOC-5, DOC-6),
`lane-master/SKILL.md`, `lane-code-reviewer/SKILL.md`,
`lane-ui-reviewer/SKILL.md` (DOC-5); `web/src/components/filter/TorFilter.vue`
(CM-1); `web/src/components/runs/TestRunGroupedList.vue` (CM-2);
`web/tests/testRunsGroupedLevels.spec.ts` (MSG-1); this change's
directory. Specs: ONE delta, `web-ui-defects` (MODIFIED: "The defects
registry filters structurally", three citations by symbol: CIT-1); none
for any other item. The skill lines ride A13's doc class as the six
lessons of 2026-12-07 did (`4aef9d5b`); if the owner's yes is wanted
per line (the a11y bundle's bullet waited for it, 2026-12-08), the
master holds DOC-3 to DOC-6 at the landing. The master lands by strict
pathspec: the eleven edited files above and this change's directory;
CIT-1's block reaches `openspec/specs/web-ui-defects/spec.md` at the
archive (simulated first).
