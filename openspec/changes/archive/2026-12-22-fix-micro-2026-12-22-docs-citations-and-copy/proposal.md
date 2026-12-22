# Proposal: fix-micro-2026-12-22-docs-citations-and-copy

<change type="fix_micro" scope="docs, DEVELOPMENT.md, openspec/FOLLOWUPS.md">A
docs micro of FOUR items found by today's reviews (A13's form: one
spec-as-list, one lane that also implements, one GLM review, one landing;
A16: like items batch). THREE land: the test-strategy page's thirty-six
`justfile:` line citations re-cited by the recipe's or the variable's
name; DEVELOPMENT.md's one two-word noun in the law's word; the ledger's
1,056 escaped backticks repaired by one substitution, proved as that
character class alone. ONE RETURNS to the master: the view's copy
(the error subject, the two empty-state titles, the composable's doc
comment, the styleguide's example) — the brief's form reverses a
standing SHALL of the design-system capability ("The UI copy of the
anatomy": UI copy writes the noun in two words; `testrun` and
`testcase` stay the code and URL vocabulary), a ruling the owner made
on purpose in `add-ui-page-anatomy`: a contested ruling, not a micro
item. Zero `web/src`, zero `web/tests`, no pixel moves, no evidence
pair, no UI review owed (A18: an empty diff under `web/src`).

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change for the
comment, doc, citation and config fixes of the day. A4: code is cited
by symbol, never by line number — a line number rots at every edit.
A16: the like items of one class batch into one change, and a batch
names every item it returns.

THE FACTS, read from the tree at `main` `89e45fd4` (the dispatch's
base; every count below by the brief's own commands, the logs under
the lane's logs dir):

- `grep -o -E 'justfile:[0-9]+' docs-site/docs/developers/test-strategy.md
  | wc -l` answers THIRTY-SIX on thirty-one lines (thirty distinct
  lines). The brief says thirty-seven: the honest count is thirty-six.
  Every one of the thirty cited lines has left the line it was cited
  for: not one sits on the recipe's header or the variable's defining
  line (the enclosing-recipe walk, `12-justfile-cited-lines.log`) —
  twenty-four sit in an unrelated recipe or assignment (the line cited
  for `testf` inside `test-server`, the line cited for `_demo-live`
  inside `_docs-screenshots`), and six sit in the comment block
  directly above the thing named (`RACE_SLOTS` once, `RACE_P` twice,
  `_test-tier2` twice, `_test-full` once).
- `grep -n -E '\btest runs?\b'` over DEVELOPMENT.md and the page
  answers four lines: DEVELOPMENT.md's demo-suite sentence (the NOUN)
  and three on the page that are VERBS. The vocabulary gate
  (`scripts/check-vocabulary.sh`) greps the L-word alone: none of the
  four is visible to it.
- `grep -c -F '\`' openspec/FOLLOWUPS.md` answers 227 lines; the
  occurrences are 1,056.
- `scripts/` carries no gate that reads a docs page's citations
  (`11-citation-gate-grep.log`): the tasks carry the grep as the pin.

THE MASTER'S BRIEF (Dec 22), the four items in substance: (1) re-cite
each `justfile:` citation by the recipe's or the variable's name the
sentence already names, reading the justfile at the cited line first;
(2) DEVELOPMENT.md's noun and the page's three hits in the law's word,
naming the gate's blindness and a queued gate item for it; (3) the
view's copy in the law's word with every cell re-pinned, an evidence
pair and a UI read, stopping on any cell that cannot be re-pinned
without widening; (4) every `\`` in the ledger a backtick by script,
the diff that one character class alone.

THE FORM: the archived micros (`openspec/changes/archive/*-fix-micro-*`),
followed in method — the greps as pins, the mutants in scratch copies,
the deltas under the nearest capabilities through the rooted assembler.

## Item 1 — the line citations on the test-strategy page

### The rule (A4 for the tree)

Three forms, each verified in the justfile as it stands at the base
(the per-citation before and after: the tasks' §3.1):

- DROP where the sentence names the recipe or the variable right
  there: the parenthetical number goes and the name stands as the
  citation (twenty-three citations — `just test-saturated`,
  `just testf`, `just check fast`, `just _test-tier2`, `RACE_P`,
  `RACE_SLOTS`, `_demo-live`, `_demo-clean`, `dogfood-clean`,
  `just scale`, `just check committed-full`, and the tier rows whose
  first cell is the recipe).
- FILL where the sentence names a thing but no recipe: the recipe or
  the variable that holds it in the tree today (eleven citations) —
  the e2e package's timeout → `just e2e`; the committed-tree battery's
  docs leg → `just battery-docs`; the journey's and the visual's
  seeded scratch server → `_journey-serve` (both); the scale family →
  `just scale`; the two slot-taking batteries → `just _test-tier2`
  and `just _test-full`; the SSE stop → `_demo-all`; the journey
  gate's filter → `just journey`; the docs build's lock and its place
  last in the lane gate → `_docs-build` (both).
- a BRANCH "at" a second number inside the same recipe → "its
  port-holder branch too" (two citations: `_demo-stop`,
  `_journey-stop` — the port-holder call is the same recipe's).

### Returned: the page's other line citations (the same class, not in the brief)

Sixty-two `path:line` citations to Go tests, scripts and configs
(thirty-four files) remain on the page
(`15-page-other-line-cites.log` lists them): the same rot (A4), a
different citation form — each is to be re-cited by
its test's, script's or key's name, a change of their own. One sits
inside the sentence item 1 edits (the demo seed's reset mode): it
stays, named here. The delta states the remainder as a queued item.

## Item 2 — the two-word noun

### The reading

Four lines answer the brief's grep. One is the noun: DEVELOPMENT.md's
demo-suite sentence, whose last three words read "a finished, queryable"
and the noun in two words — drift from AGENTS.md law 1 (`testrun`
everywhere); the noun lands as `testrun`. Three are verbs on the page: "every … in Tier 2", "where a
… and how often", "before any …" — in each, "test" is the subject and
"runs" its verb: plain English, not the noun, not drift. They stay.
The brief's instruction taken literally would write the law's word as
a verb (nonsense); rewording correct English so that a grep reads
clean is a pin driving the prose, the separation A4 draws. The pin
excludes the verb form (a singular subject — a, an, every, each, any —
right before it, read across the page's hard wraps).

### The gate is blind to it; the queued gate item

`scripts/check-vocabulary.sh` greps the L-word alone. THE QUEUED GATE
ITEM, named and not built: "vocabulary — the two-word noun in the
handbook and the root docs": an entry in the vocabulary gate (or a
sibling script) grepping the noun over `DEVELOPMENT.md`, `README.md`,
`AGENTS.md` and `openspec/specs/`, the verb form excluded, the
reader-facing docs site and the UI copy outside it by path (their
rulings: the design-system capability's "The UI copy of the anatomy"
and the docs site's own two-word glossary).

### Returned, the same class

README.md's one: the feature list's SSE bullet ("Live …" — the noun,
two words): one word, the same fix, not in the brief; the exact patch
in the handoff for an A8 fold. The docs site's prose (seventy-one
two-word, sixty-eight one-word occurrences; its glossary defines the
noun in two words) is a reader-facing convention, not this change's.

## Item 3 — RETURNED: the view's copy is a contested ruling

The brief asks for the law's word in the view's error subject, its two
empty-state titles, the composable's doc comment and the styleguide's
example title, every cell re-pinned, an evidence pair and a UI read.

THE STANDING RULING: the design-system capability's requirement "The
UI copy of the anatomy" — "UI copy SHALL write [the noun] in two words
in sentence case; `testrun` and `testcase` SHALL stay the code and URL
vocabulary" — and `web/STYLEGUIDE.md`'s copy laws carry the same line
twice (the anatomy's count-line paragraph and "The copy laws"). ITS
PROVENANCE: the `add-ui-page-anatomy` design (Dec 05) moved the
empty-state title FROM the law's word TO the two words as a recorded
copy decision, in the same table as the cases' empty title. THE CELLS PIN
THE RULING BY TITLE: twelve cells under `web/tests` carry the two-word
noun in their title, six of them naming "two words" or "the copy
ruling (design 5)" (the list in the tasks' §6.2) — among them the
brief's `listsScrollTables.spec.ts`, whose two titles say "in two
words"; 116 cell files name the noun somewhere: re-pinning them
reverses the ruling, it is not a re-pin. THE SCOPE IF REVERSED: 287 lines in 83 files under `web/src`
carry the two-word noun (the nav, the page titles, the back links,
the counts, the cases, the defects); three strings would leave the
empty state reading the law's word under a title and a back link that
read the two. ALSO UNNAMED BY THE BRIEF, the same view: the header's
count noun (singular, matching, pluralised), the refresh control's
screen-reader label, the list's subject, the empty state's hint, the
grouped list's noun props; the same class elsewhere: `CasesView`'s
error subject, `EntityCard`'s pruned note. THE TWO SHAPES a real
change takes: (a) the owner rules the noun one word in copy too — a
design-system delta MODIFYING the requirement, the full sweep (287
lines, 83 files, every cell and journey), an evidence pair on every
surface, a UI review; or (b) the owner keeps the ruling — nothing to
do. Either is the owner's (A19: a contested ruling). STOPPED at the
point of noticing; the rest lands; P3 is the empty diff under `web/`.

## Item 4 — the ledger's escaped backticks

1,056 occurrences on 227 lines, counted before the edit. One
substitution by script (`\`` → `` ` ``). THE PROOF that the diff is
that character class alone: the new file equals the old file with that
substitution and nothing else (`diff` empty against `git show
HEAD:openspec/FOLLOWUPS.md` piped through the same substitution), and
`git diff --word-diff-regex=.` shows backslash deletions alone, 1,056
of them, no other changed token. Read before the edit
(`14-followups-escape-context.log`): fourteen lines carry an odd count
because a code span crosses the page's hard wrap (the escapes pair
across the break). THE ONE SPOT THAT IS NOT AN ESCAPE
(`34-followups-the-one-spot.log`): the key validator's prefix check
carried, at the base, a slash, ONE content backslash and the escaped
closing backtick of its code span (two backslashes in all); the
substitution consumes the escape alone and yields `` `/\` ``, the
prefix the Go literal `strings.HasPrefix(raw, "/\\")` denotes in the
server's OIDC routes, and that one backslash-backtick is CONTENT. The
honest count after the
substitution is therefore ONE, not zero: the brief's zero is
unreachable without deleting a content backslash. P4 counts the escape
form alone — every backslash-backtick that is not those four
characters. The master appends at the file's END between the write and
the landing: the diff touches old lines only.

## The zone

Tracked, three files: `docs-site/docs/developers/test-strategy.md`
(thirty-six citations), `DEVELOPMENT.md` (one word), `openspec/
FOLLOWUPS.md` (one substitution). Untracked: this change folder (the
proposal, the tasks, two deltas). Zero `web/src`, zero `web/tests`,
zero Go, zero justfile, zero config, zero migrations, zero recipes.

## The pins and the mutants (`pins.sh` under the lane's logs; red at the base, then green)

- P1: `justfile:[0-9]+` on the page answers nothing (RED at the base:
  36 on 31 lines). M1: one citation put back in a copy reds P1.
- P2a: `\btest runs?\b` over DEVELOPMENT.md answers nothing (RED: one).
  P2b: the page's singular noun answers nothing, and its plural
  answers nothing outside the verb form (GREEN at the base — the three
  hits are verbs; the pin guards the future). M2: one drifted phrase
  put back in a copy reds P2a; a two-word plural noun put back in a
  copy reds P2b.
- P3 (item 3 returned): `git diff --stat HEAD -- web/src web/tests`
  is empty. No M3: no cell changes.
- P4: every `\`` in the ledger is the `/\` prefix's own (RED at the
  base: 1,056, one of them content; after: one, content). M4: one
  escaped backtick put back in a copy reds P4.
- P5: every `just <name>` and `_<name>` token the page names is a
  recipe of the justfile, and every name item 1 re-cited by is
  (GREEN at the base and after).
- P6: the change's files carry no `path:line` citation, no L-word, no
  two-word noun. P7: the zone is exactly the three tracked files and
  the change folder.
- The mutants in COPIES of the touched files under the lane's logs
  `mut/`, never the tree.

## The deltas (the rooted assembler, `--check --root` rc 0, zero lost words)

- `test-strategy`, MODIFIED "The strategy document" (the nearest: it
  names the page by path): the citation law as its own paragraph and
  one scenario, "A reader follows a citation". The brief said `docs`
  for the page; the nearer capability is this one, the page's own.
- `docs`, ADDED "`DEVELOPMENT.md` writes the law's words": one requirement
  (DEVELOPMENT.md in the law's word; the gate's blindness; the verb
  form; the docs site outside it) and one scenario.
- The ledger: no delta — no capability states the ledger's format
  (`ci-release` names the file only as a path its check excludes).

## Silent on the brief (the decisions, for the review)

1. The count is thirty-six, not thirty-seven (the brief's own command).
2. Item 1's three forms (drop, fill, branch); a fill names the recipe
   that holds the thing TODAY, each read in the justfile first.
3. Item 2's three page hits are verbs and stay; the brief's literal
   form is not writable English; P2b excludes the verb form and is
   green at the base.
4. Item 3 returns whole (above): a contested ruling; nothing under
   `web/` changes; no pair; the UI review is not owed.
5. The page's sixty-two other line citations and README.md's noun
   return with their lists and an exact patch for the latter.
6. The page's hard wraps stay where a drop shortens one line; the one
   sentence edited across six lines is re-wrapped (no formatter gate
   reads the page: the strict build is Docusaurus's).
7. The docs build runs ONCE, cold, at the end, through the devtool
   (`docs build --quiet --json`), the tree clean after it.
