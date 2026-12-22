## MODIFIED Requirements

### Requirement: The committed tree is the last gate

After every landing the committed tree at the landed sha SHALL be
checked on a pristine copy of the commit (`just check committed-full`,
the master's battery), and that battery SHALL include a docs leg,
`just battery-docs`: a local clone with its history checked out at
that sha, the web and docs-site dependencies installed from the
machine's shared store without the network, the whole docs build with
its generators, and then a failure on any tracked file the build
changed.
That battery SHALL build the web bundle in its copy BEFORE any Go step
compiles (the Go binaries embed `web/dist` at compile time through the
bridge file `just web build` generates, so the committed-tree server
battery tests the built product), and the server battery's recipe
(`just test-server`) SHALL print, before its first shard compiles,
whether the bundle is embedded in the tree it runs from — read from
that bridge file, never from `web/dist` alone — naming, when it is
not, the skip's reason and the recipe that builds it. The recipe SHALL
NOT build the bundle itself (`_test-tier2` calls it nested inside its
held race slot, and the bundle is the caller's to build).

That docs leg SHALL then prove that its build tells the truth of the
files its pages include: in its clone, after the drift check, it SHALL
change one file a handbook page embeds through the snippet seam, build
a second time under the same lock, and fail naming the page, the
included file and the marker it planted when the second build's
page or search index carries the first build's content of that file. A
leg whose first build does not embed that file SHALL fail naming the
pair, never pass as a proof of what it could not read. The leg's cost
is two docs builds.

#### Scenario: A landing leaves a page that does not build
- **WHEN** a committed page carries a broken link
- **THEN** the battery's docs leg fails naming the page

#### Scenario: A landing omits a regenerated file
- **WHEN** a commit changes a generator's input and does not include
  the regenerated reference page
- **THEN** the docs leg's build rewrites the page in its clone, and
  the leg fails naming the file

#### Scenario: The install cannot be done offline
- **WHEN** the shared store lacks a package of the lockfile
- **THEN** the leg fails naming the install and does not use the
  network

#### Scenario: The leg leaves nothing behind
- **WHEN** the docs leg ends by any exit path
- **THEN** its clone is removed, or the directory it left is named

#### Scenario: The committed-tree battery tests the built product
- **WHEN** `just check committed-full` runs on a landing whose server
  tests read the built SPA or viewer shell
- **THEN** the bundle is built in the copy before the first Go step,
  the server battery's output says the bundle is embedded, and no test
  skips for want of the bundle

#### Scenario: A tree without the bundle says so
- **WHEN** `just test-server` runs from a tree whose web bridge
  (`web/distembed_gen.go`) is absent
- **THEN** the recipe prints the absent notice, naming the skip and
  `just web build`, before its first shard compiles, and builds nothing

#### Scenario: The second build keeps the first's include
- **WHEN** the docs leg changes an embedded file in its clone after
  its first build and builds again on a tree whose docs build reuses
  an earlier build's cache
- **THEN** the leg fails naming the page, the included file and the
  marker the second build's page or index lacks, and on a tree whose
  docs build reuses no cache the leg is green with both builds timed in
  its last line
