# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". The spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review (sonnet,
`review-medium`: two golden lines, comment and message edits in three
Go files and one docs paragraph, with one reading that matters, the
diff's shape) follows
the last implementation task; fix-first verdicts get a fix round.
Implementers never commit; the master lands by strict pathspec and
re-checks the committed tree. Commands go through `just` (`just testf
<Focus> <pkg>` for a focused run, `just check` for the lane gate); raw
`go test` is forbidden in a lane (the flag travels in the package
argument: `just testf '<focus>' './internal/server -update-golden'`).
Every task names its ZONE (design section 3) and its ORACLE (design
section 2, R-G5). THE OWNER'S WORDS ARE THE WHY, carried verbatim in
`proposal.md` (ruling 3 of 2026-12-02: "We are in alpha without
customer, just add breaking api changes"): no further ruling is
needed, and a deferred item comes back BLOCKED with its wording. THE
ORDER: G (task 2) first so the review reads the diff fresh, then T, M, A
and D (tasks 3 to 5). SECURITY-CRITICAL SURFACES: none; the change
touches test data, comments, failure messages and one docs
paragraph. The one invariant to keep: the regen is FOCUSED and its
diff is two golden files, one line each. Vocabulary law:
`testrun`/`testcase` (the gate's grep stays 0); the word that means
"to start" spelled l-a-u-n-c-h exists nowhere in this change's text or
code.

- [x] 0. THE OPUS SPEC REVIEW OF RECORD. The review rules on design
      section 2 (R-G1: the comparison unchanged, the remedy changed;
      R-G2: the focused regen and the diff's shape as the proof;
      R-G3: the five places whose words change; R-G4: no switch for
      "from the first customer"; R-G5: the oracle and its one mutant)
      and section 5 (whether `2026-11-09`'s Changelog gains a line for
      `defects`: RULED OUT by the review of record), and on
      the MODIFIED requirement ("Fixture gate"). It re-reads the cited
      lines against the tree and the archived `add-api-versioning`
      change. ZONE: none, a reading. ORACLE: the review record; `npx
      --no-install openspec validate fix-api-version-gate --strict`
      ends `Change 'fix-api-version-gate' is valid`.
- [x] 1. THE RE-READ (zone: none, a reading; design 1). Every line
      reference of design 1 against the tree at the lane's head: the
      gate's loop and its two codes (`it_version_test.go:685` to
      `:687`, `apiversion.go:132` to `:142`), the flag's three readers
      (`:693`, `openapi_test.go:29`, `it_documents_test.go:244`), the
      goldens' 27 steps and their zero `defects`, the writer
      (`service.go:1741`, `:1740` to `:1743`, `:1409`), the OpenAPI
      artifact's `defects` count, the five places whose words change
      (`it_version_test.go:9` to `:11`, `:661` to `:662`, `:719` to
      `:720`; `it_milestone_field_drift_test.go:23`, `:80`, `:102`;
      `apiversion.go:128` to `:131`; `api.md:49` to `:53`).
      A drift is recorded in the DONE note with the new line; a drift
      that changes a RULING comes back as a question, never an edit of
      the spec. ORACLE: the note carries the readings; `just` runs
      nothing in this task. (DONE 2026-12-02, the worker lane, at the
      clone's head `9c9aa34a`: every citation TRUE at that head — the
      gate `it_version_test.go:685`, its loop over `apiversion.Default()`
      at `:687` (`apiversion.go:132` to `:142`: `2026-11-09`, `latest`),
      the flag's three readers (`:693`, `openapi_test.go:29`,
      `it_documents_test.go:244`) and its own declaration `:42` to
      `:45`, the goldens 27 steps each with `"defects"` 0 (both last
      written `3ad0cc0c`, 2026-11-12; the `case-history` step 200, one
      entry, the only step whose body carries a `labels` key), the
      writer (`service.go:1741`, `:1740` to `:1743`, the tag `:1409`
      without `omitempty`; its one caller `CaseHistory` at `:1624`;
      `git log -S fillHistoryDefects` names `67f66bd7`, 2026-11-19), the
      OpenAPI artifact's `"defects"` count 6, the five places
      (`it_version_test.go:9` to `:11`, `:661` to `:662`, `:719` to
      `:720`; `it_milestone_field_drift_test.go:22` to `:24` with the
      `:23` line, `:80`, `:102`; `apiversion.go:128` to `:131`;
      `api.md:49` to `:53`), the red-probe `:731`, the two ledgered
      regens `:665` to `:684`, the main spec `api-platform/spec.md:24`
      to `:29`, the archived design's goal and non-goal (`:8` to `:9`).
      ONE drift, a reading's off-by-one, not the tree's: `gateGoldenPath`
      sits at `:590` (the design's `:591` is its return line); the cited
      files are byte-identical between the design's head `96080b22` and
      this head (`git diff --stat` over them: empty). No drift touches a
      RULING. The gate RED at this head before the regen, both versions
      (`2026-11-09`, `latest`), the drift `case-history` alone with
      `"defects": []` on the got side, the tree clean after the run:
      `$HOME/.tmp-ci/av-logs/01-gate-red-at-head.log`.)
- [x] 2. THE REGEN (zone G: `internal/server/testdata/apiversion/
      golden-2026-11-09.json`, `golden-latest.json`). R-G2: `just
      testf '^TestAPIVersionFixtureGate$' './internal/server
      -update-golden'` (the anchor: the gate's two subtests alone; the
      red-probe and the two other readers of the flag do not run);
      then `git diff --stat` and the two hunks READ: exactly the two
      golden files, one line added each (`"defects": [],` inside the
      `case-history` step's entry, where the canonical encoder sorts
      it), nothing removed, nothing under `api/` or the documents
      golden. A diff of any other shape is NOT this change's regen: the
      task comes back with the diff as a question. Then the gate
      green WITHOUT the flag: `just testf '^TestAPIVersionFixtureGate'
      ./internal/server` (both subtests and the red-probe PASS). The
      goldens are never edited by hand. ORACLE: the two runs' logs
      under `$HOME/.tmp-ci/av-logs/`, the stat and the hunks in the
      DONE note. (DONE 2026-12-02, the worker lane: the regen `just
      testf '^TestAPIVersionFixtureGate$' './internal/server -update-golden`
      exit 0 (`$HOME/.tmp-ci/av-logs/02a-regen.log`); `git status
      --short` names exactly the two goldens, nothing under `api/` or
      the documents golden; `git diff --stat`:
      `golden-2026-11-09.json | 1 +`, `golden-latest.json | 1 +`, "2
      files changed, 2 insertions(+)"; numstat `1 0` each; the one hunk
      per file at `@@ -73,12 +73,13 @@`, the line `"defects": [],` added
      at `:79` of each, between `"createdAt"` and `"duration"` inside
      `data[0]` of the `case-history` step's body, nothing removed; 27
      steps each before and after. Then the gate WITHOUT the flag, `just
      testf '^TestAPIVersionFixtureGate' './internal/server'`:
      `ok github.com/burgdev/testorama/internal/server 6.713s`
      (`02b-gate-green.log`); the same run with `-v` riding the package
      argument (`02c-gate-green-verbose.log`): `--- PASS:
      TestAPIVersionFixtureGate/2026-11-09 (5.18s)`, `--- PASS:
      TestAPIVersionFixtureGate/latest (0.70s)`, `--- PASS:
      TestAPIVersionFixtureGateRedsOnShapeChange (5.19s)`.)
- [x] 3. THE TESTS' WORDS (zone T: `internal/server/it_version_test.go`;
      zone M: `internal/server/it_milestone_field_drift_test.go`;
      comments and failure messages). R-G3 item 3: the header's
      sentence (`:9` to `:11`), the gate's own doc comment (`:661` to
      `:662`), the failure message (`:719` to `:720`:
      "if the change is intentional, regenerate with -update-golden
      under review (in alpha a breaking change lands in every version;
      from the first customer, cut a dated version)"), and the THIRD
      GOLDEN REGEN entry above the function (`:685`, the two
      precedents' shape) carrying the owner's words verbatim; the dead
      doc path in the file's first comment may be repointed in the
      same edit (optional). R-G3 item 5: the drift pin's header
      sentence (`:22` to `:24`, the `:23` line) and its two failure
      messages (`:80`, `:102`) say the amended remedy in the failure
      message's words; its three assertions are untouched. No assertion
      changes in either file. ORACLE: `just testf
      '^TestAPIVersionFixtureGate' ./internal/server` green (the
      message compiles); `just testf '^TestMilestoneFieldCutPinned'
      ./internal/server` green; the diff of each file is comments and
      message strings. (DONE 2026-12-02, the worker lane. Zone T,
      `it_version_test.go`: the header `:9` to `:14` ("Any diff reds the
      build; the remedy for an intentional one is the reviewed regen (in
      alpha a breaking change lands in every version; from the first
      customer, cut a dated version — the owner's ruling of 2026-12-02:
      "We are in alpha without customer, just add breaking api changes").
      The red-probe test proves the gate actually reds."), the gate's doc
      comment `:662` to `:669` ("Any response drift reds here; an
      intentional one regenerates the goldens with -update-golden under
      review (in alpha a breaking change lands in every version; from the
      first customer, cut a dated version)"), the THIRD GOLDEN REGEN entry
      `:692` to `:697` above the function, the design's text verbatim with
      the owner's words verbatim, and the failure message `:732` to
      `:733`: the remedy clause is the design's wording byte for byte; the
      reporting clause was reworded in the same edit from "response drift
      at version %q without a new dated version (spec 10)" to "response
      drift at version %q (spec 10: the gate compares exact shapes at
      every version)" — the spec was silent on the first clause, and its
      old phrase was the old law's framing (the amendment's own sentence
      in the spec stays word for word, untouched). Zone M,
      `it_milestone_field_drift_test.go`: the header `:22` to `:26` (the
      `:23` line: "regenerate the goldens with -update-golden under review
      (in alpha a breaking change lands in every version; from the first
      customer, cut a dated version)"), `:80` → `:82` ("the field may only
      leave the wire under review: in alpha a breaking change lands in
      every version and the goldens regenerate; from the first customer,
      via a new dated version"), `:102` → `:104` ("shape drift inside the
      block is a breaking change: in alpha it lands in every version with
      the goldens regenerated under review; from the first customer, it
      needs a new dated version"). The optional dead-path repoint: the
      test file's first comment carries no path ("(spec 10)" alone); the
      dead path `docs/explanation/specs/10-api-versioning.md` sits at
      `apiversion.go:2`, outside task 4's named comment — NOT repointed,
      named to the master. NO assertion changes: each file with its
      comments stripped and string literals blanked hashes IDENTICAL to
      HEAD (`95eb4157fe43`, `1189c9e3f5f6`). ORACLE: `just testf
      '^TestAPIVersionFixtureGate' './internal/server -v'`:
      `--- PASS: TestAPIVersionFixtureGate/2026-11-09`, `--- PASS:
      TestAPIVersionFixtureGate/latest`, `--- PASS:
      TestAPIVersionFixtureGateRedsOnShapeChange`, `ok ... 10.951s`
      (`$HOME/.tmp-ci/av-logs/03a-gate-after-words.log`); `just testf
      '^TestMilestoneFieldCutPinned' './internal/server -v'`: `--- PASS:
      TestMilestoneFieldCutPinned`, `ok ... 1.180s`
      (`03b-drift-pin.log`); `gofmt -l` on both files: empty.)
- [x] 4. THE REGISTRY'S WORDS (zone A: `internal/apiversion/apiversion.go`,
      `Default`'s comment at `:128` to `:131`). R-G3 item 4: one
      sentence (in alpha this dated version is not frozen; it serves
      the canonical view and carries every change until the first
      customer, the fixture gate's amendment), and NO Changelog line
      for `defects` (task 0 ruled it out: the Changelog records the
      2026-11-09 cut; `defects` came in on 2026-11-19, in every
      version). ORACLE: `just testf '^Test'
      ./internal/apiversion` green; the diff is the comment alone.
      (DONE 2026-12-02, the worker lane: `apiversion.go` `Default`'s comment,
      `:128` to `:133` after the edit — one sentence appended after "rolling
      latest edge.": "In alpha this dated version is not frozen: it serves
      the canonical view and carries every change until the first customer
      (the fixture gate's alpha amendment)."; `git diff` is that comment
      alone (the file with its comments stripped hashes IDENTICAL to HEAD,
      `c5c63128e472`); NO Changelog line — `grep -i defects
      apiversion.go`: nothing. ORACLE: the brief's command `just testf '.'
      './internal/apiversion/...'`: `ok
      github.com/burgdev/testorama/internal/apiversion 1.015s`, exit 0
      (`$HOME/.tmp-ci/av-logs/04-registry-tests.log`); the same with `-v`
      riding the package argument (`04b-registry-tests-verbose.log`): 14
      `--- PASS`, 0 FAIL; `gofmt -l`: empty.)
- [x] 5. THE DOCS PARAGRAPH (zone D: `docs-site/docs/developers/api.md`,
      the Versioning paragraph at `:49` to `:53`). R-G3 item 2: the
      alpha sentence in the owner's words (in alpha a breaking change
      lands in every version and the goldens regenerate under review;
      from the first customer a breaking change cuts a dated version
      and the earlier versions stay frozen); "Additive changes never
      bump" stays. ORACLE: the diff is the paragraph; the vocabulary
      gate 0 (`just check` is the master's). (DONE 2026-12-02, the worker
      lane: `api.md` `:49` to `:58` after the edit — ONE sentence appended
      to the Versioning paragraph after "(new fields, new endpoints) never
      bump.": "The dated-version cut waits for the first customer: in
      alpha (no customer yet) a breaking change lands in every version
      and the per-version golden fixtures regenerate under review — "We
      are in alpha without customer, just add breaking api changes";
      from the first customer on, a breaking change cuts a dated version
      and the earlier versions stay frozen."; the paragraph's four
      existing sentences untouched, "Additive changes never bump" kept
      (`:53`); "golden" is the page's own word (`:104`, the OpenAPI
      golden test). The 2026-11-09 Changelog gains NO line (ruled out;
      `apiversion.go` carries no `defects`). ORACLE: `git diff` is that
      paragraph alone (`@@ -52,3 +52,8 @@`); the vocabulary gate,
      `bash scripts/check-vocabulary.sh`: "vocab: OK — 3034 files walked,
      no stray L-word outside the 36 allowlisted legitimate uses",
      exit 0 (`$HOME/.tmp-ci/av-logs/05-vocab.log`); no legacy noun on
      any added line of the whole diff.)

      (THE GATES on the final tree, the worker lane, 2026-12-02, logs
      under `$HOME/.tmp-ci/av-logs/`: the gate `just testf
      '^TestAPIVersionFixtureGate$' './internal/server'`:
      `ok github.com/burgdev/testorama/internal/server 11.805s`, exit 0
      (`06c-gate-final.log`); `just testf '.' './internal/apiversion/...'`:
      `ok github.com/burgdev/testorama/internal/apiversion 1.015s`,
      exit 0 (`04-registry-tests.log`); the drift pin `just testf
      '^TestMilestoneFieldCutPinned' './internal/server'`:
      `ok ... 1.240s` (`06d-drift-pin-final.log`); `just vet` exit 0
      (`06b-vet.log`); `gofmt -l` on the three Go files: empty
      (`06-gofmt.log`); the vocabulary gate, `bash
      scripts/check-vocabulary.sh`: "vocab: OK — 3034 files walked",
      exit 0 (`05-vocab.log`); `npx --no-install openspec validate
      fix-api-version-gate --strict`: "Change 'fix-api-version-gate' is
      valid", exit 0 (`07-openspec-validate.log`). `just lint` with
      `LINT_BASELINE` on a copy of the committed file: RED at the final
      tree AND at pristine HEAD, IDENTICALLY, under identical cold
      private caches (`GOLANGCI_LINT_CACHE`, one per side): 1626 finding
      lines each, the sorted finding sets' diff EMPTY
      (`08d-lint-mine-cold.log`, `08e-lint-head-cold.log`,
      `08f-lint-cold-ab-diff.log`), the RED keys `internal/server
      contextcheck: counted 7, recorded 1` and `internal/triage
      contextcheck: counted 50, recorded 48` — PRE-EXISTING at
      `9c9aa34a` (`routes_admin.go:421`, `routes_oidc.go:437`,
      `routes_plugin.go:1278`, `:1292`, `routes_reports.go:231`,
      `routes_users.go:439`, `:588`; none a file of this change). The
      shared warm cache reads the same content differently (`08-lint.log`,
      this tree: counted 6; `08b-lint-at-head.log`, HEAD: counted 1,
      green) — a contextcheck cache-state sensitivity NAMED to the
      master, not fixed here; the scratch baseline copies were not
      lowered.)
- [x] 6. THE CODE REVIEW (sonnet, `review-medium`, fresh context,
      against the diff of tasks 2 to 5 and this spec). It reads: the
      diff's shape (two golden files, one line each, the right entry,
      the value `[]`; nothing under `api/` or the documents golden),
      the regen's anchor, that no assertion changed in either test file,
      that the five places say the same law (the owner's words
      verbatim in each that quotes them), that the docs paragraph keeps
      "Additive changes never bump", the zones (no file outside G, T, M,
      A, D), and the ONE MUTANT (R-G5): one golden's added line
      reverted on a scratch checkout, the gate red naming the key,
      restored, green. Fix-first verdicts get a fix round, then a
      DONE (2026-12-02, sonnet review-medium, fresh context; the record
      `_work/briefs/code-review-api-version-gate.round1.md`): APPROVED, no
      fix-first item. Every oracle PASS in a clone of the reviewer's own at
      the worktree head plus the lane's diff: the numstat `1 0` per golden,
      `defects` in the `case-history` step alone (27 steps each), nothing
      under `api/`; the gate red at HEAD in the lane's `01-gate-red-at-head.log`
      and RED RE-PLANTED with one golden's line reverted, naming
      `TestAPIVersionFixtureGate/latest` and `case-history: body drift`, the
      remedy in the design's words, restored and clean; green without the
      flag (`ok ... 13.899s`); the drift pin `ok ... 1.241s`; the three Go
      files' code hashes identical to HEAD under the reviewer's own
      strip-and-hash tool (a one-token mutation changes the hash); the
      owner's words exact in the header, the REGEN entry and `api.md`; one
      sentence in the registry, no Changelog entry; the vocabulary law and
      the zones clean. RULED: the failure message's reporting clause
      reworded to "(spec 10: the gate compares exact shapes at every
      version)", the old-law framing gone, no reader of the string; the
      dead doc path at `apiversion.go:2` left (outside task 4). ROUTED to
      the ledger, not folded: `internal/server/openapi.go:1352` still says
      "shape changes cut a new dated version", mirrored in
      `api/openapi-v1.json` (editing it rewrites `api/`, which this
      change's regen scenario requires untouched).
            short re-read. ORACLE: the review record and, if fixes, the
      re-read's note.- [x] 7. THE MASTER LANDS (zone: strict pathspec, the files of tasks 2
      to 5 and this change's directory, nothing else). `just check` on
      the working tree; commit; the committed tree re-checked (the
      pipeline's check, commit, review, check, commit);
      `TestAPIVersionFixtureGate` green on the committed tree at both
      versions (the ledger's "goes green on the landing"); the change
      archived, its MODIFIED requirement folded into `api-platform`;
      the ledger's BLOCKED line under "The eight server reds alone
      DONE (2026-12-02): the lane's six files applied by pathspec from
      `$HOME/.tmp-ci/avg-clone` at 15de8681 onto 8e500eb7 (37 insertions,
      13 deletions; the change's directory in the second commit), the
      working tree green (`TestAPIVersionFixtureGate` `ok ... 18.482s`,
      `TestMilestoneFieldCutPinned` `ok ... 1.474s`, apiversion `ok ...
      1.023s`, gofmt empty), committed as e7d94975 and pushed; task 0
      ticked with its record (`_work/briefs/spec-review-three-small.round2.md`).
      ROUTED to the ledger: `internal/server/openapi.go:1352` and
      `api/openapi-v1.json` still say "shape changes cut a new dated
      version" (outside this change's zones; true again from the first
      customer). The archive follows in the consecutive commit.
            under race" closed with the commit. ORACLE: the committed tree
      green, the DONE note with the two hunks, `npx --no-install
      openspec validate fix-api-version-gate --strict` valid until the
      archive, `openspec archive` clean.
