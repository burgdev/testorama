# web-ui-reports Specification (delta)

## MODIFIED Requirements

### Requirement: The Meta tab is the two-plane metadata surface

The Meta tab's left plane SHALL render the run's properties full
height in the MetadataSection anatomy, sectioned **Environments**
(env.*/environment.*, prefix-stripped), **Executor**
(executor.*/build.*), **Other** (the rest), plus the run's rendered
report links; the right plane shows the run overview (a #rid deep
link still wins — the URL's selection law).

#### Scenario: Environments and Executor, full height

- **WHEN** the Meta tab renders for a run carrying env.*, executor.*
  and other properties
- **THEN** the left plane lists the sections in order with their
  counters, scrolling its own height, and the right plane shows the
  overview

#### Scenario: The Links section prints the server's label
- **WHEN** the report status carries `links` whose entries read `{label, url}` (declared `report.links` entries, rendered templates and the repository links)
- **THEN** each safe entry renders an anchor whose text is its label beside the icon, an entry whose URL fails the safe-href helper renders its label as inert text, and the client reads `label`, the key the server sends (never `name`)

## ADDED Requirements

### Requirement: The report head's repository chip

The report's left-pane head SHALL show the run's commit as a chip in
the fact line when, and only when, the test run detail's `links` carry
the `commit` link the project's repository built WITH its `value` (a
deployment template of that name wins the link and carries none: then
no chip, its link stays in the Links section): the value's first
seven characters in mono, an external link bound through the safe-href
helper under the build chip's rule, its accessible name `Commit
<value>` (a bare hash is no accessible name), its `title` naming the
whole value and the repository's host.
A detail without a `commit` link SHALL show no chip (a sha without a
destination is a property row on the Meta tab, never a head fact), and
a link whose URL fails the helper SHALL render no anchor. The chip and
the build chip SHALL ride the ONE fact line as rich items of
`TorMetaLine`, ahead of the string facts and in the order build, commit,
so the primitive's separator law stands between them and the facts.

#### Scenario: The chip is the commit link
- **WHEN** the detail carries `links: [{name: "commit", url: "https://git.example.com/team/tool/-/commit/7edf5920", value: "7edf5920", ...}]`
- **THEN** the fact line renders one anchor whose text is `7edf5920`'s first seven characters, whose `href` is the URL, whose accessible name is `Commit 7edf5920`, and whose `title` names the whole value

#### Scenario: No link, no chip
- **WHEN** the detail carries no `commit` link, a `commit` link without a `value` (a deployment template's), or one whose URL fails the safe-href helper
- **THEN** no chip renders, whatever the run's properties carry

#### Scenario: One fact line, one separator law
- **WHEN** a run carries `build.order` with a safe `build.url` and a `commit` link
- **THEN** both chips render inside the ONE `TorMetaLine`, build before commit, each followed by the primitive's own separator before the next fact
