## ADDED Requirements

### Requirement: The spelling advisory reads the repo's dictionary

The repository SHALL carry its typos dictionary at the root,
`_typos.toml`, as the config of the coding agent's spelling advisory
(crate-ci `typos`, which pi-lens runs as `typos-lsp` over the repo
root); with the file present the runner SHALL inject no default of its
own, so the file is read alone. The dictionary's word tables SHALL
carry only a term that names a product concept of Testorama, an
identifier the repository declares or a third party spells as written
(a fragment included), or a valid English formation the tokenizer
misreads; a real misspelling SHALL be fixed in its file, never listed.
A shape rule
SHALL name a construct (a numeral, an inflected acronym, a quoted
span), never a word. An exclusion SHALL name a tree that is not the
repository's prose. A word that is a test's input or a third-party
oracle's text SHALL be accepted in the file that tests or reproduces
it alone. Every entry SHALL carry its reason in the file and SHALL be
removed when its reason goes (the word retires, the identifier is
renamed).

The dictionary SHALL be verified by the engine's own count whenever it
changes: a count over the tracked tree before and after, through the
runner the advisory uses, because the runner reports a broken file in
silence (one unknown key or table name makes it discard the whole file
and serve its defaults) and a file that parses is no proof that it
is live.

#### Scenario: A domain word the engine misreads
- **WHEN** a lane opens a file that declares the plugin rule opt-in
  (the `plugin_rule_optins` table, the `GetPluginRuleOptin` query)
- **THEN** the advisory reports nothing for those words, where before
  this change it reported each one

#### Scenario: A real misspelling stays visible
- **WHEN** a tracked file outside an excluded tree carries a real
  misspelling whose spelling the dictionary does not name, in prose or
  inside an identifier
- **THEN** the advisory reports it

#### Scenario: A misspelling that is a test's input
- **WHEN** the engine reads a file whose input is a misspelling by
  design (the devtool's did-you-mean table)
- **THEN** the advisory reports nothing in that file, and reports the
  same word in any other file

#### Scenario: A broken dictionary
- **WHEN** the dictionary carries an unknown key or an unknown table name
- **THEN** the runner discards the whole file and serves its defaults
  without an error, and
  the before-and-after count shows that the file is not live
