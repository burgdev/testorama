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

- [ ] 0. THE OPUS SPEC REVIEW OF RECORD. The review rules on design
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
- [ ] 1. THE RE-READ (zone: none, a reading; design 1). Every line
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
      nothing in this task.
- [ ] 2. THE REGEN (zone G: `internal/server/testdata/apiversion/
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
      DONE note.
- [ ] 3. THE TESTS' WORDS (zone T: `internal/server/it_version_test.go`;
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
      message strings.
- [ ] 4. THE REGISTRY'S WORDS (zone A: `internal/apiversion/apiversion.go`,
      `Default`'s comment at `:128` to `:131`). R-G3 item 4: one
      sentence (in alpha this dated version is not frozen; it serves
      the canonical view and carries every change until the first
      customer, the fixture gate's amendment), and NO Changelog line
      for `defects` (task 0 ruled it out: the Changelog records the
      2026-11-09 cut; `defects` came in on 2026-11-19, in every
      version). ORACLE: `just testf '^Test'
      ./internal/apiversion` green; the diff is the comment alone.
- [ ] 5. THE DOCS PARAGRAPH (zone D: `docs-site/docs/developers/api.md`,
      the Versioning paragraph at `:49` to `:53`). R-G3 item 2: the
      alpha sentence in the owner's words (in alpha a breaking change
      lands in every version and the goldens regenerate under review;
      from the first customer a breaking change cuts a dated version
      and the earlier versions stay frozen); "Additive changes never
      bump" stays. ORACLE: the diff is the paragraph; the vocabulary
      gate 0 (`just check` is the master's).
- [ ] 6. THE CODE REVIEW (sonnet, `review-medium`, fresh context,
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
      short re-read. ORACLE: the review record and, if fixes, the
      re-read's note.
- [ ] 7. THE MASTER LANDS (zone: strict pathspec, the files of tasks 2
      to 5 and this change's directory, nothing else). `just check` on
      the working tree; commit; the committed tree re-checked (the
      pipeline's check, commit, review, check, commit);
      `TestAPIVersionFixtureGate` green on the committed tree at both
      versions (the ledger's "goes green on the landing"); the change
      archived, its MODIFIED requirement folded into `api-platform`;
      the ledger's BLOCKED line under "The eight server reds alone
      under race" closed with the commit. ORACLE: the committed tree
      green, the DONE note with the two hunks, `npx --no-install
      openspec validate fix-api-version-gate --strict` valid until the
      archive, `openspec archive` clean.
