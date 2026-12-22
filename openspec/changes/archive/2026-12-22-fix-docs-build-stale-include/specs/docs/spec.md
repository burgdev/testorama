## ADDED Requirements

### Requirement: A docs build tells the truth of the files its pages include

The strict docs build (`just docs build`, `_docs-build`) SHALL embed
every snippet include as the tree has it when the build starts: when
only a file a page embeds through the snippet seam changed since the
previous docs build in the same tree, the next build's page and its
search index entry SHALL carry the changed content. The recipe SHALL
make the site's bundler reuse no earlier build's cache: it SHALL run
the site's production build with the docs framework's persistent-cache
switch (`DOCUSAURUS_NO_PERSISTENT_CACHE`) set, whatever directory an
earlier build left under `docs-site/node_modules/.cache`, and SHALL
remove no cache directory itself. The preview server (`just docs
serve`) keeps its own configuration and its own cache. The cold
compile is the price of every run, and nothing else is taken from the
lanes: the result line of `./devtool docs build --quiet --json` keeps
its shape, the docs lock keeps its law, and CI's build, cold by
construction on a fresh runner, is unchanged. No opt-in warm build
SHALL be offered: a build that may reuse a cache may lie, and a gate
that reads a lie is the defect this requirement closes.

#### Scenario: Only an included file changed
- **WHEN** a lane changes a file a handbook page embeds through the
  snippet seam (an example's image tag, for instance) and runs
  `just docs build` in a tree whose previous docs build left its
  bundler cache on disk
- **THEN** the built page and `search-index.json` carry the changed
  content, and the build's result line reads `ok` as before

#### Scenario: An earlier build's cache is on disk
- **WHEN** `docs-site/node_modules/.cache` holds a bundler cache an
  earlier build wrote
- **THEN** the recipe's build neither reads it nor rewrites it, the
  recipe removes no directory, and a developer frees the disk by hand

#### Scenario: The switch is removed from the recipe
- **WHEN** the build line of `_docs-build` loses the persistent-cache
  switch
- **THEN** the unit-tier pin of the recipe reds naming the recipe and
  the line, and the docs leg of the committed-tree battery reds naming
  the page and the included file (this requirement's mutant)

#### Scenario: The docs framework stops honouring the switch
- **WHEN** an upgrade of the docs framework no longer turns the
  persistent cache off for a build that carries the switch
- **THEN** the docs leg of the committed-tree battery reds naming the
  page and the included file, so the upgrade cannot land green on a
  build that lies
