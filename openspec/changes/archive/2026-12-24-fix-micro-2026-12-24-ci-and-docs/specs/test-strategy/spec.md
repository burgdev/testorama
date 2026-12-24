# test-strategy Specification (delta)

## MODIFIED Requirements

### Requirement: The strategy document

The repository SHALL publish the test strategy as a developer page at
`docs-site/docs/developers/test-strategy.md`, listed in the Developers
sidebar and linked from `DEVELOPMENT.md`'s verification battery. The
page SHALL state the tiers, what each may depend on, and the laws of
this capability, each with its rationale and a precedent in the tree.
A law SHALL NOT be added to the page without a ledgered item, a failing
test or a recipe's behaviour behind it.

The page SHALL cite the justfile by the names `just` spells — a
recipe's own name (`just test-saturated`, `_demo-live`) or a
variable's (`RACE_P`, `RACE_SLOTS`) — never by a `justfile:` line
number: a line number rots at every edit (by the docs micro of
2026-12-22 every one of the page's thirty-six `justfile:` citations
had rotted, none still inside the recipe it named). The page SHALL cite
every other file the same way: by the name of the test, the function,
the config key, the workflow's job or the cell the sentence names, never
by a `path:line` (by the docs micro of 2026-12-24 the sixty-two that
remained were re-cited, each read at the base first: a precedent whose
quarantine the tree had lifted is written as lifted, in the tense the
tree shows). A count of callers the page states SHALL be counted from
the tree at the change: the pidfile script has nine sites (the micro
found the ninth, `_docs-screenshots`).

#### Scenario: A reader finds the strategy
- **WHEN** a reader opens the Developers section of the docs site
- **THEN** the page is listed there, builds under the strict docs
  build, and names only recipes that exist

#### Scenario: A law arrives without evidence
- **WHEN** a change proposes a new law for the page
- **THEN** the change cites the ledger item, the failing test or the
  recipe's behaviour behind it, or lists the law as an open question
  for the owner instead

#### Scenario: A reader follows a citation
- **WHEN** the page names a recipe of the justfile, a private recipe,
  or a variable the recipes read
- **THEN** it is spelled as the justfile spells it (the recipe's own
  name, the variable's own name) and never as a `justfile:` line
  number, and the name exists in the justfile

#### Scenario: A reader follows a citation to a test, a script or a key
- **WHEN** the page names a test, a helper, a script, a workflow's job
  or a config key of a file outside the justfile
- **THEN** the file is cited by the name the tree spells (the test's
  own name, the function's, the key's, the job's), never by a line
  number, the name exists in the file, and no `path:number` token
  remains on the page
