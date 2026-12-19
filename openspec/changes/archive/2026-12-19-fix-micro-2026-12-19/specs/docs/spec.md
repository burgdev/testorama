# docs Specification (delta)

## MODIFIED Requirements

### Requirement: Guides-first documentation
The site SHALL provide task-oriented how-to guides for the core flows (upload from CI,
live watching, filtering, deploy, rebuild/restore) with copy-pasteable, tested snippets.

THE MINT EXAMPLES MIRROR THE WIRE: a guide that shows a key or a
personal token being minted shows the 201 answer as the server sends it
— the record under `data` with its plaintext token beside it as
`data.token`, the same value again at the top level while that field
stays — and names `data.token` as the field to read.
THE DEPRECATION'S DATE IS STATED FOR THE CUT AND FOR THE READER: the
credential paragraph of `docs-site/docs/developers/api.md` and the
release section of `DEVELOPMENT.md` SHALL each carry, in one sentence,
both halves — the top-level `token` is removed at the first release cut
on or after 2027-02-15, and that cut's notes restate the removal. The
announcement lives in the alpha.3 prerelease's notes alone, which the
fold into the stable section drops (entries survive, notes do not) while
the changelog is re-rendered whole at every cut; the removing change's
entry is the sentence that stays.

#### Scenario: New user quickstart
- **WHEN** a reader follows the quickstart verbatim
- **THEN** they get a running server, an uploaded result set, and a viewed test run

#### Scenario: The mint example mirrors the answer
- **WHEN** the mint answer's shape changes
- **THEN** the guide's mint example and its sentence change with it in
  the same change (the key-mint guide shows `data.token` and the
  deprecated top-level `token`; the API page's credential section says
  which to read); an example still on the old shape alone is a drift
  the review reads by grep

#### Scenario: The removal's date is findable from the cut and from the reader's page
- **WHEN** a maintainer reads `DEVELOPMENT.md`'s release section, or a
  developer reads the API page's credential paragraph, looking for when
  the top-level `token` goes
- **THEN** each page's one sentence names the date (the first release cut
  on or after 2027-02-15) and that that cut's notes restate the removal;
  a page naming the date without the restatement, the restatement without
  the date, or the date in two sentences, fails the grep over the page
