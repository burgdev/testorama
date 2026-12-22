# Proposal: fix-repo-no-outbound-pin-counts-connections

<change type="fix" scope="internal/server/it_repo_test.go">A TEST-MECHANICS change of ONE item, from the code review of `add-projects-config-repo-key` (its finding D1): the standing no-outbound pin of the repository route, `TestRepoNoOutboundE2E`, counts HTTP requests inside the probe's handler, so a server that DIALS the repository host and sends nothing passes it. The pin's law counts CONNECTIONS (the `security` capability's "Safe URLs in links": "makes no request to the repository host"; the `auth-tenancy` capability's "No outbound request": "a local listener that counts connections"): the listener now counts at its Accept, after each successful accept, and the assertions read that count, their message naming the connection count and the mutant. No product code; one test file; one delta (`security`, MODIFIED "Safe URLs in links": the standing scenario gains the connection clause, one scenario appended with the acceptance). No design.md: a one-item test change carries its why here.</change>

## Why

`TestRepoNoOutboundE2E` (`internal/server/it_repo_test.go`; P12 of the
archived `add-project-git-link`) is meant to prove the route never
contacts the repository host: it points the declared address at a local
listener and walks the flow (the PUT, the project read, a detail, a
report status).
Its counter, `hits`, sits inside the listener's HTTP handler. A handler
runs only when bytes arrive as a request; a probe that DIALS the
address and closes without sending anything never reaches it. The pin
proves the weaker half of its own law, no REQUEST where the law says no
CONTACT.

THE MASTER's BRIEF (at the dispatch), "Why (the words)" and "What the
spec must state", verbatim (hard rule 5: the instructions ARE spec
content):

> ## Why (the words)
>
> The code review of `add-projects-config-repo-key` (not yet landed; its record: `/home/tobias/.paseo/worktrees/1wyrlnju/hapless-chipmunk/_work/briefs/code-review-add-projects-config-repo-key.prereview-glm54.md`, D1: read it) found the hole in the SHAPE the Git link's change named: `TestRepoNoOutboundE2E` in `internal/server/it_repo_test.go` counts `hits` inside the local listener's HTTP handler, so a probe that DIALS the declared host and sends nothing (`net.DialTimeout` then `Close`) passes the pin: reproduced by the reviewer (both the standing pin and the new one passed under the dial). The reviewer's cure, validated in scratch for the new pin (`own/D1-cure.patch` under `/home/tobias/.tmp-ci/code-review-repo-key-logs/`): a `countingListener` wrapping the listener whose `Accept` counts a CONNECTION after a successful accept (never the parked call that waits for one), both assertions on that count. The standing pin is outside that change's zone: this change cures it.
>
> ## What the spec must state
>
> 1. THE PIN's LAW (the standing `security` requirement the Git link's change wrote: find it by its words "never fetched": cite it): the probe the pin fears is a connection (a dial), not only a request; the listener counts at its Accept.
> 2. THE CURE: the shape (cite `TestRepoNoOutboundE2E`, the listener and its handler by symbol), the assertions on the accepted connections and their message naming the mutant.
> 3. THE ACCEPTANCE: the pin GREEN on the tree; RED under the dial (the mutant: `net.DialTimeout` to the declared host then `Close` in the route's handler, a byte-recorded edit restored or a copy); RED under the request form (the lane's M7). A pin that would pass a tree carrying the defect is a defect.
> 4. WHAT STAYS: the E2E's world (the listener, the declared address, the route's flow); no product code changes.

ONE PRECISION THE REVIEW'S REPRODUCTION OWES: the reviewer's dial
(`mut-X-dial.log`) sat in `setDeclaredRepo`, the FILE's application
path, which the standing pin's flow never walks (it PUTs through the
route), so the standing pin passed it trivially; what the run proved is
the SIBLING's hole (`TestDeclaredRepoNoOutbound`). The standing pin's
hole is the same by construction (its counter sits where a dial that
sends nothing never arrives), and its proof on the tree is the
implementer's FIRST step, before the cure (tasks 2.1): the dial in
`handleRepoSet`, the route's handler, passes `TestRepoNoOutboundE2E` on
the base.

THE REVIEWER's CURE, validated in scratch on the sibling's pin
(`own/D1-cure.patch` under `code-review-repo-key-logs`:
`09-D1-cure-green.log` green on the tree, `10-D1-cure-xdial.log` red
under the dial, `11-D1-cure-m7.log` red under the request): a listener
wrapping the probe's, whose `Accept` counts a CONNECTION after each
successful accept. A first shape of that cure counted the parked call
that WAITS for a connection and reddened on the clean tree (the probe
server's accept loop parks in `Accept`); the count belongs after a
successful accept, never on the call, never on an error.

ONE ITEM: on `main` this is the whole class. Every other `hits` counter
under `internal/` counts SQL through a seam (`lint_resources_*`), not a
listener; the sibling's `TestDeclaredRepoNoOutbound` is cured in its own
change's fix round, in its own zone.

## What the tree's law says (read before the delta)

- `auth-tenancy`, "A project's repository (address and provider)" (the
  git-link's): "Setting and reading the repository SHALL make no
  outbound request of any kind: the platform constructs links and never
  contacts the repository host." Its scenario "No outbound request":
  WHEN "the repository address points at a local listener that counts
  connections, and the pair is set", then the project, a testrun detail
  and a report status are read; THEN "the listener counts zero
  connections". This is the standing pin's own WHEN and THEN, and its
  words are already right: the listener COUNTS CONNECTIONS. The pin was
  weaker than its law.
- `security`, "Safe URLs in links" (the requirement the git-link's
  `security` delta MODIFIED): its scenario "The repository links bind
  through the helper" ends "…and makes no request to the repository
  host". This is the standing `security` requirement the Git link's
  change wrote; it is the one this change's delta MODIFIES, and no
  in-flight change touches it.
- The words "never fetched" are the title of the scenario "A declared
  repository is never fetched", in the `security` delta of
  `add-projects-config-repo-key` (UNLANDED at the dispatch: "WHEN the
  declared address points at a local listener that counts connections
  and the server boots, then reloads, with the file"). They are the
  SIBLING pin's law, not the standing route's, and they are not on
  `main`; the standing `security` words are "makes no request to the
  repository host". The brief's search hint named the one; this change
  cites both.
- The git-link's design, section 7: "No outbound request is ever made
  to the repository host. Link construction only; `internal/repo`
  imports no HTTP client, and P12 counts a listener's connections"; its
  table's P12 row names "M12 a probe". The design meant CONNECTIONS; the
  pin it named counted requests: the hole is the named shape's own,
  inherited.
- The law's reach, honestly: a listener sees CONNECTIONS. A bare DNS
  resolve ("a resolve", in the sibling's M7) is no listener's to see; it
  stays the code review's reading: `internal/repo` imports `net/url` and
  `internal/vcs` alone (the git-link's task 4.2 is the standing
  record), and the route, which imports `net/http` for its handler
  types, calls no client (its call sites are the review's to read each
  time). The delta says what the pin pins and no more.

## What Changes

- **THE LISTENER** (`TestRepoNoOutboundE2E`): the listener the probe
  server serves (`probe.Listener`) is one that counts a connection
  after each successful accept: never on the parked call that waits for
  one, never on an error; race-safe: the count is written from the
  probe's accept goroutine and read from the test's, and every run of
  this cell is at `-race` (the lane's own focused recipe, `testf`, and
  the Tier-2 battery). The shape is the reviewer's
  validated cure (a type embedding `net.Listener`, an atomic counter,
  its `Accept` delegating and counting): test mechanics are the
  implementer's (A4); the three properties above are the law's.
- **THE HANDLER**: the probe's HTTP handler keeps its `200` and drops
  `hits++`. A handler counts requests; the pin no longer reads one.
- **THE ASSERTIONS**: every no-outbound assertion reads the accepted
  count, at the flow's end at the least (the four legs have all run;
  a dial on any leg counts). The failure message names the CONNECTION
  count and the mutant: the standing pin's own "(M12: a probe)" kept,
  "time(s)" of requests become "connection(s)". A per-leg assertion that
  names the leg that dialed is the implementer's to add.
- **THE COMMENTS**: the test's doc comment and its file's header say the
  listener counts connections at its Accept (today: "a counting
  listener", "the no-outbound-request law").
- **Spec delta**: `security` (MODIFIED "Safe URLs in links", carried
  whole: the git-link scenario's THEN keeps "makes no request to the
  repository host" and gains "and opens no connection to it (a dial
  that sends nothing is a contact)"; one scenario appended, "The
  repository host is never contacted, by connection as by request",
  with what the pin pins and which mutants red). Assembled from the
  root's letter by `~/.tmp-ci/no-outbound-pin-logs/build-deltas.py`
  (`--check`: TOTAL lost words: 0).

## The mutants (the acceptance; each by the implementer, each on record)

| run | the edit | verdict |
|---|---|---|
| the tree | the cure on the implementation's base | GREEN: `TestRepoNoOutboundE2E` passes, the count 0 |
| the hole, first | on the base, BEFORE the cure: M12 as a dial (below) | the standing pin PASSES: the defect, on record |
| M12 as a dial | `handleRepoSet` (`internal/server/routes_repo.go`), on the accepted pair, after `ParseRepoAddress` and before `SetProjectRepo`: `net.DialTimeout` to the declared host, then `Close`; nothing sent, nothing written | RED: the pin's message naming 1 connection and `M12: a probe` |
| M12 as a request | the same site: `http.Get` of the declared address (the sibling lane's M7 shape) | RED: the same message |
| the false cure | the count taken on the parked call, before the accept returns | RED on the CLEAN tree: refused by the first row |

Every mutant is a byte-recorded edit: the patch kept under the logs, the
sha256 of `routes_repo.go` taken before and verified identical after the
restore, or a scratch copy of the clone; never a commit, never a file
left changed at the handoff. The focused recipe runs at `-race`: under
each mutant the red is the PIN's message (the connection count), never
a data-race report, which would be the counter's shape wrong. A pin
that would pass a tree carrying the defect is a defect.

## What stays

The E2E's world, whole: `newEnv`; the seeded testrun (`seedTestRun`, the
project `acme`, the testrun `repo-5`); the listener on `127.0.0.1:0`;
the declared address `http://<that listener>/o/r` with provider
`gitlab`; the flow and its answers (the PUT 200, the project read, the
detail 200, the report status 200); `t.Cleanup(probe.Close)`. The test's
NAME stays (`TestRepoNoOutboundE2E`: the git-link's record and every
focused cell cite it). No product code changes.

## The zone (the implementation's files)

`internal/server/it_repo_test.go`, and this change's own
`openspec/changes/fix-repo-no-outbound-pin-counts-connections/`.
`routes_repo.go` is the mutants' site and is byte-identical at the
handoff. NOT in the zone: `internal/server/it_declared_test.go` (the
sibling change's, in flight).

ONE DECLARATION FOR TWO PINS: the sibling's fix round declares
`countingListener` in the same package, `server_test`
(`it_declared_test.go`, its wip tip at the dispatch), the cure this
change takes too. Two declarations of one name in one package do not
compile. The name `countingListener` is therefore the two lanes'
contract: an implementation whose base already carries it (the sibling
landed first) USES it and declares none; one whose base does not,
declares it as the cure has it, and the later landing drops its own
copy. The two shapes are one (the reviewer's), so either order leaves
one declaration and two pins reading it.

## Decisions the brief was silent on (recorded for the review)

1. **The capability: `security`, by the brief's letter; the words,
   corrected.** The brief rules the delta under `security`
   (`specs/security/spec.md`) and names the nearest requirement by
   "never fetched". The tree: those words are the sibling's unlanded
   scenario; the standing `security` requirement the git-link wrote is
   "Safe URLs in links" ("makes no request to the repository host"); the
   pin's own WHEN and THEN is the `auth-tenancy` scenario "No outbound
   request", which the sibling's delta carries WHOLE in the same
   breath (hard rule 3: one owner at a time; a second MODIFIED of that
   requirement now would be overwritten by whichever landed last). So
   the delta sits where the brief put it, on the requirement no
   in-flight change touches, and the proposal cites all three so the
   law stays one. The master may re-rule in one step: the appended
   scenario's text is the same under either capability.
2. **No design.md.** One item, one shape (the reviewer's, validated in
   scratch with three logs), no trade-off a design would weigh; the
   why, the shape and the acceptance are here.
3. **A span, not a pure append.** The standing scenario's THEN would
   otherwise keep "makes no request" as the requirement's only measure
   while the appended scenario says connections; the clause keeps the
   standing words and adds the connection.
4. **The helper's name is a cross-lane contract** (the zone, above):
   `countingListener`, whichever lands first declares it.
5. **The assertions' count and the message's bytes are the
   implementer's** (A4); the law fixes what they read (the accepted
   count), when (the flow's end at the least) and what they name (the
   connection count, `M12: a probe`).
6. **The reach's limit** (a resolve) is stated, not hidden.
7. **The lane's gates**: the focused cell, the mutants, `dev lint` once;
   `dev check` is the Tier-2 battery (`-race`, about fifteen to twenty
   minutes), THE BOX's quiet-window run and A17's committed-tree check;
   `dev build` is not owed (no non-test file changes). The master rules
   if the lane owes the battery.
8. **Outside the zone, for the queue** (A13's micro, not absorbed): the
   standing `auth-tenancy` scenario "No outbound request" spells the
   testrun's detail as TWO words, the sibling spelling law 1 refuses
   (the one-word `testrun` everywhere), and the sibling's delta
   re-carries it so. One word, in the next `fix-micro-<date>`, or in
   the sibling's fix round if the master wills.

## Impact

- Spec delta: `security` (MODIFIED "Safe URLs in links": one span, one
  scenario appended; 202 to 369 words, zero lost).
- No pixel moves: the diff under `web/src` is empty. The code review
  alone is owed (A18's no-pixel class: a test).
- No product code; no migration; no API. The one cell's runtime is
  unchanged (it walked these four legs before).
- The sibling change: one shared declaration (the zone, above).
