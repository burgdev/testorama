# Design: fix-typos-dictionary

## The readings (the engine's source, at the versions the box runs)

- pi-lens 4.4.4 `TyposServer` spawns `typos-lsp` 0.1.56 (engine `typos`
  0.10.44, `typos-cli` 1.50.0) with NO arguments, cwd the nearest
  `.git` root; `typosInitialization` injects its default ONLY while the
  repo has none, so the repo file REPLACES it (`unparseable` carried).
  `allowBlocking` opens, but the severity stays Information: advisory.
- typos-cli `Override::correct_ident` matches a WHOLE token exactly;
  `correct_word` a segment, case-insensitively. `Config` denies an
  unknown table name and the server falls back to its defaults IN
  SILENCE (observed). A `[type]` is scoped by a file's BASE name.
- typos `SplitIdent` cuts an ALL-CAPS word before its LAST capital (an
  inflected keyword's stump then reads as a misspelling); hex is
  skipped only from 32 digits (`680772ba` splits into `ba`).

## The rulings

- R-TD1 THE TABLES. Words: `optin`, `optins` (the plugin rule opt-in:
  `optin_off`, `plugin_rule_optins`, `GetPluginRuleOptin`), `befores`
  (Allure's result JSON: the befores / afters arrays), `unparseable`,
  `mis`, `alls`, `alikes`, `froms`; fragments `inh`, `nd`, `pn`, `iz`.
  Identifiers: nine local names and a class block, `HELO`, `flate`,
  `testng`, five more a segment of which is misread. What the engine
  never flags is NOT listed (`testorama`, `allure`, `sqlc`, `ULID`).
  The cost, accepted: a listed spelling is hidden wherever it is written,
  a prose typo of that very spelling included (`befores` for "before",
  `froms` for "forms", `ths` for "this", `nd` for "and").
- R-TD2 THE SHAPES name a construct, never a word. A hex numeral mixing
  a digit and a letter: it passes 0 of the engine's 95,924 known
  misspellings (a letters-only variant: 20). An acronym with a closed
  English suffix (the plural, the past participle with its doubled
  consonant, the -able and -ing forms): 138 distinct tokens in the
  tree, each an inflected acronym; the open shape would pass 11,299
  CamelCase identifiers (`APIError`): rejected.
- R-TD3 THE SPANS are quoted as written: the owner's words (a span
  opening within 40 characters after "the owner" — the tree's nineteen
  need at most 30; the engine hides the whole match, "the owner" through
  the closing quote, so a string literal opening in that window is hidden
  with it: 65 in the tree's code, 167 under a 160-character gap); a quoted
  word an ellipsis cuts; the xcresult oracle's failure message (a test
  pins it).
- R-TD4 FIXED IN FILE, never listed (the words are in the diff and the
  report, not quoted here): an ad-hoc plural in
  `TestQuotaEnforcementOrderOldestFirst`; the non-standard past tense
  of seek in two query-plan comments (`compareMajorityBranch`, the
  dashboards count path); a misspelt normative keyword in the merge
  requirement (`openspec/specs/analytics`).
- R-TD5 THE EXCLUSIONS name trees that are not this repo's prose: two
  vendored builds, two captured outputs, the archive (the vocabulary
  gate exempts it the same way). A test whose INPUT is a misspelling
  keeps it in its own file alone.
- R-TD6 WHAT STAYS (2): a truncated label quoted without an ellipsis
  (`TestRunReportView`'s status-row comment); an owner report quoted
  in single quotes (`navRailRound3`). A by-line mark is the remedy.
- R-TD7 THE DELTA. `openspec validate --strict` refuses a change
  without one (the brief expected none): `ci-release` gains the one
  truthful requirement, the dictionary's law and its verification.

## Acceptance

The engine's count over the tracked tree: 3251 before, 2 after;
pi-lens's runner on one file: 45 before, 0 after; a probe set shows
each law (real misspellings still fire; each scope as wide as stated).
