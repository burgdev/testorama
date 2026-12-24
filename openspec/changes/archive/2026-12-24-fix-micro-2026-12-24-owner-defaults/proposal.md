# Proposal: fix-micro-2026-12-24-owner-defaults

<change type="fix_micro" scope="AGENTS.md, internal/config, docs-site/docs/self-hosting, openspec/specs">Three
open decisions of Dec 22, taken by THE MASTER's RECOMMENDED DEFAULTS
under the owner's standing order "first finish all open tasks"; A13's
form: one spec-as-list, one lane that also implements, one review, one
landing. The owner reverses any item by word. Zero `web/`, zero
`web/src`, zero migrations, zero justfile, no pixel moves, no UI review
owed (A18: an empty diff under `web/src`; the loader's message and the
storage page's sentence move no cell).

## Why

THE RULING (the record `/home/tobias/.tmp-ci/defaults-logs/
ruling-1224-three-defaults.md`, whole, Dec 24, 13:20 CET): the three
questions were put to the owner on Dec 22 and repeated in the beats of
Dec 23 and 24 without an answer; under the owner's order of Dec 24
("first finish all open tasks") the master takes its own recommended
default for each, recorded there; the owner reverses any by word. The
three defaults, carried from the record:

1. THE UI COPY LAW: the design-system requirement "The UI copy of the
   anatomy" (two words in sentence case in UI copy: "No test runs yet";
   law since Dec 5) STAYS; hard rule 1's wording in AGENTS.md gains its
   exact scope: `testrun`/`testcase` in code, identifiers, URLs and the
   specs; UI copy follows the design-system law's sentence case (the
   two words).
2. THE `projects.yaml` HALF-PAIR REFUSAL: the file gets its own tail:
   the message names the two keys and says the file never removes a
   link (the Links settings or the API do): no "use DELETE" in the
   file's mouth.
3. THE PACK RETENTION ON A MANUAL DELETE: as implemented by
   `add-ingest-batch-packs`: a pack with a live attachment member is
   kept, the response's `retained` field tells how many; the storage
   page states the keep rule and the field in one sentence.

THE FACTS, read from the tree at `main` `f1873dd8` (the dispatch's
base; every count by the lane's own greps, the logs under
`~/.tmp-ci/defaults-logs/`):

- Hard rule 1 (AGENTS.md) reads `**Vocabulary**: `testrun`/`testcase` everywhere; "the banned synonym" does not exist (gate: grep = 0).` — "everywhere"
  contradicts the design-system law `openspec/specs/design-system/
  spec.md` ("The UI copy of the anatomy": UI copy SHALL write "test
  run(s)" and "test case(s)" in two words in sentence case; `testrun`
  and `testcase` SHALL stay the code and URL vocabulary), which
  `web/STYLEGUIDE.md`'s copy laws repeat. The page anatomy's own count
  line reads "test runs"/"test cases" (two words) under that law; the
  gate `scripts/check-vocabulary.sh` walks only the tracked tree for
  the banned word and passes either way (the AGENTS.md law-line
  allowlist entries keep matching: the reworded line keeps the
  banned-synonym clause verbatim, the class the gate itself exempts —
  the law statement names what it bans).
- The file's reader gets the API's wording: `internal/config/dir.go`'s
  `decodeDeclaredRepo` answers R1 (the half pair: one key absent, null
  or empty) by calling `repo.ParseRepoAddress` and carrying the
  parser's refusal verbatim — `Set the repository address and the
  provider together; to remove both, use DELETE.` — the route's
  words in the file's mouth. The pin that reads it:
  `internal/config/projectsfile_repo_test.go` (the R1 cells of
  `TestLoadProjectsFileRepoRefusals` and the spelled-out cell of
  `TestLoadProjectsFileRepoRefusalLines`). The API route's own wording
  is pinned untouched by `internal/repo/repo_test.go`
  (`TestParseRepoAddressRefusals`, R1 three cells) and
  `internal/server/it_repo_test.go` (`TestRepoRefusalFamiliesE2E`,
  "R1 half pair"): those cells stay green.
- The keep rule is implemented and pinned, stated on one page and not
  the other: `internal/ops/gc_packs.go`'s `PackHeld` reports whether a
  live attachments or run-artifacts row names a member of the pack;
  `internal/server/handlers.go`'s `handleStorageDelete` counts the kept
  packs as `retained` beside `deleted`; `internal/server/
  it_packs_test.go`'s `TestP13ManualDeleteKeepsAHeldPack` pins both
  deletes. `docs-site/docs/self-hosting/monitoring.md`'s "Disk
  hygiene" block (the manual delete's how-to, landed with
  `add-ingest-batch-packs`) states the keep rule and `retained`;
  `docs-site/docs/self-hosting/database-storage.md` (the storage page)
  does not: `retained` appears nowhere on it — its manual-delete
  mentions are the object-layout section's quarantine bullet ("a run's
  storage delete takes what is left") and the Retention section's pin
  bullet ("not against a human's delete"), and its Retention section
  states the SWEEP's pack rule ("A pack is kept by what names it"),
  never the manual delete's.

## Item 1: hard rule 1 gains its scope (AGENTS.md, one sentence)

The rule's own voice, one sentence: `**Vocabulary**:
`testrun`/`testcase` in code, identifiers, URLs and the specs; UI copy
follows the design-system law (the two words in sentence case); …` —
the rest of the sentence (the banned-synonym clause and the gate
pointer) stays verbatim, the exact scope words the ruling records. The design-system requirement, `web/STYLEGUIDE.md`
and every UI string stay untouched (the law stays; the rule stops
contradicting it). AGENTS.md is the owner's file: this edit is the
master's default recorded in the ruling record and the ledger; the
owner may reverse it by word.

## Item 2: the file's own tail (config, one message)

The loader answers R1 with its own tail, in the house voice (short,
the key names in backticks, no trailing period — the siblings
`declaredRepoShape` and `declaredSpaceLaw` have none):

    set `url` and `provider` together; the file never removes a link
    (to remove one: the project's Links settings or the API)

The two keys named, the truth that the file never removes a link, the
removal's true road (the project's Links settings or the API); no
"DELETE" in the file's mouth. The message rides the existing refusal
shape (`repo: ` + the tail, at the `repo` key's line, the ordinal and
the id unchanged); the constant `declaredRepoHalfPair` joins the
refusal wordings block with its provenance. The parser keeps its own
wording (R1 verbatim, `internal/repo/repo.go`): the API route keeps
the law's one wording for the route — one law, one wording per mouth.
The pin: the R1 cells re-cut to the file's tail (the whole refusal
each), the spelled-out cell re-cut, and the named guard
`TestLoadProjectsFileRepoHalfPairTail` (the message pinned, no "DELETE"
in the file's answer); a grep over the loader's source
(`internal/config/dir.go`) for "DELETE" counts 0 (the API route's
cells untouched and still green).

## Item 3: the storage page states the keep rule (docs, one sentence)

Read from the code first: `handleStorageDelete` drops the run's
stored objects; a pack key is judged by `PackHeld` (a live attachments
or run-artifacts row naming one of its members); a held pack stays,
counted in `retained`; the run's other stored objects go; once the
last hold is gone a later delete takes the pack. The sentence, one,
where the manual delete is described on the storage page (the
object-layout section that names "a run's storage delete"), standing
as its own paragraph after the attachments paragraph:

    A run's storage delete keeps a pack that a live attachment or
    run-artifact row still names a member of, and the response's
    `retained` count tells how many packs were kept.

The keep rule and the `retained` field stand as implemented; the
number's meaning is exact (how many packs were kept). The page's
sweep-rule bullet, the Retention ladder and `monitoring.md`'s "Disk
hygiene" block stay untouched.

## The zone

Tracked, four files: `AGENTS.md` (rule 1's one sentence),
`internal/config/dir.go` (the R1 branch, the `declaredRepoHalfPair`
constant, the L10c doc comment), `internal/config/
projectsfile_repo_test.go` (the R1 cells re-cut, the header, the named
guard), `docs-site/docs/self-hosting/database-storage.md` (the one
sentence). Untracked: this change folder (the proposal, the tasks, two
deltas). `openspec/specs/` is NOT edited (the deltas carry the
letters; the archive applies them). Zero `web/`, zero `web/src`, zero
`web/tests`, zero migrations, zero justfile, zero recipes.

## The pins and the mutants (pins.sh and the cells; red at the base, then green)

- P1: the rule's sentence carries the scope — a grep over AGENTS.md
  for `code, identifiers, URLs and the specs` (1) and `UI copy` (1),
  and the old `everywhere` wording gone (`testcase` everywhere: 0).
  RED at the base (both phrases absent, "everywhere" present). M1: the
  old wording put back in a copy of AGENTS.md: the grep reds.
- P2: the file loader's refusal cell answers the file's tail — the R1
  cells and the spelled-out cell re-cut (whole-refusal equality), the
  named guard `TestLoadProjectsFileRepoHalfPairTail` (the message
  pinned, no "DELETE" in the file's answer), and no "DELETE" in the
  loader's source: a grep over `internal/config/dir.go` counts 0 (the
  loader's projects.yaml source; `vars.go`'s SQL `DELETE FROM` is
  another surface, out of the loader's mouth). RED at the base (the
  re-cut cells read the parser's wording; the grep leg is green at the
  base and reds under the mutant). M2: the parser's wording leaking
  back in a copy of `dir.go` (the R1 branch calling the parser again):
  the cells and the guard red, and the grep reds (the "use DELETE"
  rides the copy).
- P3: the storage page's sentence — a grep over
  `docs-site/docs/self-hosting/database-storage.md` for `retained`
  (1) and the sentence's keep-rule shape (`still names a member of`:
  1). RED at the base (the page carries no `retained`). M3: the
  sentence removed in a copy of the page: the grep reds.
- P4: the change's files carry no `file:line` citation and no L-word;
  the zone is exactly the four tracked files and the change folder.
- The mutants in COPIES of the touched files under the lane's logs
  (`scratch/`, a copy of the tree; the mutant applied to the copy, the
  focused cells run there under the compile slot with the devtool's
  cap), never the tree.

## The deltas (the rooted assembler, `--check --root` rc 0, zero lost words)

- `config`, MODIFIED "The projects file" (the half-pair requirement),
  carried whole with TWO declared spans: the requirement body's
  half-pair attribution re-cut (the half pair answers the file's own
  tail — the two keys named, the file's truth that it never removes a
  link; every other refused form carries the law's message, and its
  guidance where it has one, verbatim; the API route keeps the law's
  one wording for the route) and the scenario "Each malformed line
  refuses by name" THEN re-cut the same way (the file's own tail at a
  half pair, the law's own message at every other fault; answering a
  half pair with the route's wording reds the pin — the mutant named).
- `storage`, MODIFIED "Disk hygiene floor" (its letter names the
  manual delete), carried whole with TWO declared spans: the letter
  gains the keep rule and the `retained` count's meaning, and the
  scenario "A held pack survives the manual delete" is appended (the
  existing cells `TestP13ManualDeleteKeepsAHeldPack` pin both deletes;
  the mutants named: a manual delete that drops a held pack, a
  `retained` that counts anything but the kept packs).

## Silent on the brief (the decisions, for the review)

1. The rule-1 sentence takes the ruling's exact scope words ("in code,
   identifiers, URLs and the specs; UI copy follows the design-system
   law (the two words in sentence case)") in the rule's own voice, the
   L-word clause and the gate pointer kept verbatim: the master's
   default, the owner reverses by word.
2. The tail's exact words are the lane's ("the exact words yours, in
   the house voice"): lowercase start (the loader's own wordings start
   lowercase; the parser's start capitalized — the file is not the
   route), backticked keys, a parenthetical removal road, no trailing
   period (the siblings have none).
3. The P2 grep leg scopes the loader's source to `dir.go` — the file
   that owns the projects.yaml grammar; `internal/config/vars.go`'s
   SQL `DELETE FROM` statements are the vars store's surface, not the
   loader's mouth, and stay.
4. The no-DELETE leg gets its own named guard cell
   (`TestLoadProjectsFileRepoHalfPairTail`) beside the re-cut cells:
   the brief's "the cell's assertion" made greppable, the mutant M2
   killed by name.
5. The storage page's placement: the brief names "database-storage
   .md's manual run-storage delete section"; the page has no such
   section — the manual delete is described at its object-layout
   quarantine bullet ("a run's storage delete takes what is left") and
   its Retention pin bullet ("a human's delete"). The sentence stands
   as its own one-sentence paragraph in the object-layout section (the
   section that names the run's storage delete), after the attachments
   paragraph whose subject is the attachment bytes inside packs — the
   keep rule's own subject; the Retention sweep bullet would blur two
   different hold sets (the sweep holds registry rows too; the manual
   delete does not).
6. The sentence names run-artifact rows beside the live attachment
   rows: the code (`PackHeld`) holds on either; the brief's "a live
   attachment member" is its shorthand. The number's meaning is the
   brief's own: how many packs were kept.
7. The API route's cells (`internal/repo/repo_test.go`,
   `internal/server/it_repo_test.go`) are untouched; both run green at
   the tip as evidence (the parser's R1 constant verbatim is also read
   by a source grep).
8. The storage delta carries the "Disk hygiene floor" requirement
   whole (its letter names the manual delete) rather than the
   Retention pack bullet: the manual delete's hold set is its own law,
   not the sweep's.
9. `monitoring.md`'s "Disk hygiene" block already states the keep rule
   and `retained`: untouched (the ruling names the storage page; the
   how-to page keeps its fuller story).
10. The rule-1 rewrap keeps the banned-synonym clause whole on one
   line (the clause ending "does not exist (gate: grep = 0)"): the
   vocabulary gate's AGENTS.md allowlist entries match by LINE
   content, and a wrap that split the clause across lines reds the
   gate (found at task 4.6, repaired by rewrapping; no allowlist
   change — the gate's own law is reword-the-prose).
