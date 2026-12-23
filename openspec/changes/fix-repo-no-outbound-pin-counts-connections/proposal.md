# Proposal: fix-repo-no-outbound-pin-counts-connections

<change type="fix" scope="internal/server/it_repo_test.go, internal/server/it_remoteimport_test.go">A TEST-MECHANICS change of TWO items of one shape, the second absorbed by the master's ruling (A16: the same hole by the same construction, the same package). Item one, from the code review of `add-projects-config-repo-key` (its finding D1): the standing no-outbound pin of the repository route, `TestRepoNoOutboundE2E`, counts HTTP requests inside the probe's handler, so a server that DIALS the repository host and sends nothing passes it. Item two, from this spec's round 1 review (its F1): the SSRF guard's default-deny pin, `TestRemoteImportSSRFDefaultDeny`, counts hits inside its fixture's handler while its doc says no connection is ever made. Both laws count CONNECTIONS (the `security` capability's "Safe URLs in links": "makes no request to the repository host"; the `auth-tenancy` capability's "No outbound request": "a local listener that counts connections"; the `ingest` capability's "Private destination refused": "no connection is made"): each fixture's listener now counts at its Accept, after each successful accept, through the package's landed `countingListener`, and each pin's assertion reads that count, its message naming the connection count and the mutant. No product code; two test files; two deltas (`security`, MODIFIED "Safe URLs in links": the standing scenario gains the connection clause, one scenario appended with the acceptance; `ingest`, MODIFIED "SSRF guard on server-side fetches": carried whole, one scenario appended). No design.md: two test items of one validated shape carry their why here.</change>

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

THE MASTER's RULINGS at the spec's fix round (the round 1 record's Q1
to Q3; hard rule 5: the instructions ARE spec content), verbatim:

> - Q1: ABSORBED (A16: the same hole by the same construction, the same package): `TestRemoteImportSSRFDefaultDeny` (`internal/server/it_remoteimport_test.go`: the fixture `serveImportFixture` counts hits in its HTTP handler while its doc says no connection is ever made) rides THIS change as a SECOND SECTION: the hole on the base (the import client's fetch site), the cure (hand `serveImportFixture`'s server the same `countingListener`, counting after a successful accept), its dial mutant (red) and its request-form verdict; the delta gains the SSRF guard's requirement (under `security`: find the standing requirement by its words: carry it whole if modified, or add a scenario); the tasks gain the step; the zone grows by `it_remoteimport_test.go`; the acceptance names the new pin.
> - Q2: KEEP the delta under `security` (the reviewer's ruling: reviewed as written).
> - Q3: the implementation's base is the TRUNK's head at its opening (the master clones it there): the landed `countingListener` of the sibling (`internal/server/it_declared_test.go`, landed by `93495cd0`) is USED, never re-declared: say so in task 1.2 and in the zone (the sibling's file is read, not edited).

ONE PRECISION THE REVIEW'S REPRODUCTION OWES: the reviewer's dial
(`mut-X-dial.log`) sat in `setDeclaredRepo`, the FILE's application
path, which the standing pin's flow never walks (it PUTs through the
route), so the standing pin passed it trivially; what the run proved is
the SIBLING's hole (`TestDeclaredRepoNoOutbound`). The standing pin's
hole is the same by construction (its counter sits where a dial that
sends nothing never arrives), and its proof on the tree is the
implementer's FIRST step, before the cure (tasks 2.1): the dial in
`handleRepoSet`, the route's handler, passes `TestRepoNoOutboundE2E` on
the base (on record twice: the reviewer's run 11 at `89e45fd4`, this
lane's run 37 at the trunk `64faf10e`, the implementation's base; the
pin's file and the mutant's site are byte-identical on both).

THE REVIEWER's CURE, validated in scratch on the sibling's pin
(`own/D1-cure.patch` under `code-review-repo-key-logs`:
`09-D1-cure-green.log` green on the tree, `10-D1-cure-xdial.log` red
under the dial, `11-D1-cure-m7.log` red under the request): a listener
wrapping the probe's, whose `Accept` counts a CONNECTION after each
successful accept. A first shape of that cure counted the parked call
that WAITS for a connection and reddened on the clean tree (the probe
server's accept loop parks in `Accept`); the count belongs after a
successful accept, never on the call, never on an error.

TWO ITEMS, ONE OF THEM ABSORBED (the master's ruling on Q1, A16: the
same hole by the same construction, the same package). The first is of
its own surface and law (the repository route's no-outbound pin; the
declared file's is the sibling's, cured and landed by `93495cd0`). The
same SHAPE of hole stands in ONE other pin on `main`, under another law
(the SSRF guard): `TestRemoteImportSSRFDefaultDeny`
(`internal/server/it_remoteimport_test.go`), whose fixture
`serveImportFixture` counts hits in its HTTP handler while its doc says
"NO connection is ever made" — a dial that sends nothing passes it; it
RIDES this change (the second section below). Every other `hits`
counter under `internal/` counts SQL through a seam (`lint_resources_*`),
a request log, or pacing, not a listener's connections. A landed
precedent of the cure's shape: `countListener` in
`internal/netguard/netguard_test.go`, counting after a successful accept.

## The second item (absorbed by the master's ruling on Q1): the SSRF guard's pin

`TestRemoteImportSSRFDefaultDeny` (`internal/server/it_remoteimport_test.go`;
D3 of the archived `add-remote-import`: the default-deny posture) is
meant to prove a private destination is refused WITHOUT being contacted:
it posts a remote import of the loopback fixture's URL through the
run-scoped route, expects `400` with the `ssrf-refused` envelope, and
asserts the fixture counted nothing. Its counter, `hits`, is
incremented inside the fixture's HTTP handler (`serveImportFixture`),
while its doc says "NO connection is ever made to it" and its message
says "guard refused AFTER connecting": a handler runs only when bytes
arrive as a request; a pre-check that DIALS the destination and closes
without sending never reaches it. The same hole as item one's, by the
same construction, in the same package (A16).

THE SITE the pin walks: the run-scoped POST runs `handleRemoteImport`
(`internal/server/routes_remoteimport.go`): validation, the target
testrun's resolution, then `checkImportDestination`, whose own comment
promises "cheap guard.CheckHost — no connection", then the refusal
(`400 ssrf-refused:*`); no job is enqueued, so the worker's fetch
(`runRemoteImport`, through `guardedImportClient`) is never reached by
this pin. The ruling named "the import client's fetch site"; the site
the pin can see is the pre-check it walks: a dial there, before
`guard.CheckHost`, is the mutant (decision 9).

THE HOLE, ON THE TRUNK (this lane's run, the devtool's focused cell at
`-race`, the tree `64faf10e`, the trunk's head at this fix round): the
standing pin, untouched, PASSES with that dial in
`checkImportDestination` (`fix/31-trunk-base-hole-dial.log` and
`mutants/ssrf-dial.patch` under `~/.tmp-ci/no-outbound-pin-logs/`).
The defect, on record, before any cure.

THE CURE, validated in a scratch clone at the same tree (the fixture's
server handed the package's `countingListener`: an unstarted
`httptest.Server` whose `Listener` is the counter, started by the
fixture; its handler keeps `hits++`; the pin reads the accepted count):

| run | the edit | verdict |
|---|---|---|
| 30 | the trunk, untouched | GREEN |
| 31 | the dial, the pin untouched | PASSES: the hole |
| 33 | the cure | GREEN, the count 0 |
| 32 | the cure + the dial | RED: `guard refused AFTER connecting: 1 connection(s) (the destination was dialed)` |
| 34 | the cure + the request form (`http.Get` of the destination) | RED: the same message |
| 35 | the cure, every consumer of the fixture (`TestRemoteImport*`, `TestScheduleTickFiresImport`) | GREEN |
| 36 | both pins cured + the false cure on the ONE landed listener | RED on the CLEAN tree: both pins, each naming 1 connection |

No `DATA RACE` line in any log; `routes_remoteimport.go` sha256
`c813d15d…` before and after every restore; `it_declared_test.go`
sha256 `453109c2…` after the false cure's restore. The implementer
re-runs each cell as its own proof (the tasks): this lane's runs
validate the shape; they are not the lane's evidence.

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
  SIBLING pin's law, not the standing route's, and they were not on
  `main` at the dispatch (landed since, by `93495cd0`, under its own
  requirement); the standing `security` words are "makes no request to the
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
- Item two's law, `ingest`: "SSRF guard on server-side fetches"
  ("Server-side imports MUST deny private destinations by default
  (loopback, ...), MUST re-check the resolved IP before connecting"),
  its scenario "Private destination refused": THEN "the job fails fast
  with an SSRF-refusal envelope and no connection is made". Its letter
  already says CONNECTION; the archived `add-remote-import` task that
  wrote the pin named its assertion "refusal envelope + zero
  connections". The pin counted hits: weaker than its law, as item
  one's was. The `security` capability carries no SSRF requirement on
  the tree (the master's ruling said "under `security`": the standing
  requirement is found by its words under `ingest`; decision 1). The pin
  is cited BY NAME in the CodeQL dismissal record of
  `fix-codeql-first-sweep` ("pinned by `internal/netguard` and
  `TestRemoteImportSSRFDefaultDeny`"): its name stays.

## What Changes

- **THE LISTENER** (`TestRepoNoOutboundE2E`): the listener the probe
  server serves (`probe.Listener`) is one that counts a connection
  after each successful accept: never on the parked call that waits for
  one, never on an error; race-safe: the count is written from the
  probe's accept goroutine and read from the test's, and every run of
  this cell is at `-race` (the lane's own focused recipe, `testf`, and
  the Tier-2 battery). The shape is the reviewer's
  validated cure, now LANDED as the package's `countingListener`
  (`it_declared_test.go`: a type embedding `net.Listener`, an atomic
  counter, its `Accept` delegating and counting): this change uses it
  and declares none (the master's ruling on Q3); test mechanics are the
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
- **ITEM TWO, THE FIXTURE'S LISTENER** (`serveImportFixture`,
  `internal/server/it_remoteimport_test.go`): the server the fixture
  serves listens through the package's landed `countingListener`, with
  the same three properties (a connection counted after each
  successful accept; never the parked call; never an error; race-safe
  under the `-race` recipe). The fixture's SIGNATURE stays
  (`(*httptest.Server, *int64)`): seven tests call it, one outside the
  zone (`it_schedules_test.go`), and the count reaches the no-outbound
  pin through the fixture's own return (a second entry point over one
  body, or whatever shape leaves those seven calls unchanged: the
  implementer's, A4). The handler keeps `hits++`: the tests that prove
  a fetch HAPPENED read a request count, and the pin's neighbour
  (`TestRemoteImportURLUserinfoRefused`) reads it still (decision 13).
- **ITEM TWO, THE ASSERTION** (`TestRemoteImportSSRFDefaultDeny`): it
  reads the accepted count at the flow's end (the POST answered `400`
  with the `ssrf-refused` envelope); the message keeps its standing
  words ("guard refused AFTER connecting"), names the CONNECTION count
  and the act (a dial that sent nothing). No standing mutant id exists
  for this pin (the remote-import design's D3 carries no table): the
  implementer's words name the act.
- **ITEM TWO, THE COMMENTS**: the pin's doc and the fixture's doc say
  the listener counts connections at its Accept and the handler hits
  (today: "counts every hit so \"no connection is made\" is
  assertable").
- **Spec deltas**: `security` (MODIFIED "Safe URLs in links", carried
  whole: the git-link scenario's THEN keeps "makes no request to the
  repository host" and gains "and opens no connection to it (a dial
  that sends nothing is a contact)"; one scenario appended, "The
  repository host is never contacted, by connection as by request",
  with what the pin pins and which mutants red) and `ingest` (MODIFIED
  "SSRF guard on server-side fetches", carried whole, no span: one
  scenario appended, "A refused destination is never contacted, by
  connection as by request"). Assembled from the root's letter by
  `~/.tmp-ci/no-outbound-pin-logs/build-deltas.py` (`--check`: TOTAL
  lost words: 0, per delta).

## The mutants (the acceptance; each by the implementer, each on record)

| item | run | the edit | verdict |
|---|---|---|---|
| one | the tree | the cure on the implementation's base | GREEN: `TestRepoNoOutboundE2E` passes, the count 0 |
| one | the hole, first | on the base, BEFORE the cure: M12 as a dial (below) | the standing pin PASSES: the defect, on record |
| one | M12 as a dial | `handleRepoSet` (`internal/server/routes_repo.go`), on the accepted pair, after `ParseRepoAddress` and before `SetProjectRepo`: `net.DialTimeout` to the declared host, then `Close`; nothing sent, nothing written | RED: the pin's message naming 1 connection and `M12: a probe` |
| one | M12 as a request | the same site: `http.Get` of the declared address (the sibling lane's M7 shape) | RED: the same message |
| two | the tree | its cure on the same base | GREEN: `TestRemoteImportSSRFDefaultDeny` passes, the count 0 |
| two | the hole, first | on the base, BEFORE its cure: the SSRF dial (below) | the standing pin PASSES: the defect, on record |
| two | the SSRF dial | `checkImportDestination` (`internal/server/routes_remoteimport.go`), before `guard.CheckHost`: `net.DialTimeout` to the destination's host, then `Close`; nothing sent, nothing written | RED: the pin's message naming 1 connection |
| two | the SSRF request | the same site: `http.Get` of the destination | RED: the same message |
| two | the fixture's consumers | the cure on the tree: `TestRemoteImport|TestScheduleTickFiresImport` | GREEN: the signature kept, no consumer moved |
| both | the false cure | the count taken on the parked call, before the accept returns, in the ONE landed `countingListener` | RED on the CLEAN tree: both pins, each refused by its tree row |

Every mutant is a byte-recorded edit: the patch kept under the logs, the
sha256 of its site (`routes_repo.go`, `routes_remoteimport.go`; for the
false cure `it_declared_test.go`) taken before and verified identical
after the restore, or a scratch copy of the clone; never a commit, never
a file left changed at the handoff. The focused recipe runs at `-race`:
under each mutant the red is the PIN's message (the connection count),
never a data-race report, which would be the counter's shape wrong. A
pin that would pass a tree carrying the defect is a defect.

## What stays

The E2E's world, whole: `newEnv`; the seeded testrun (`seedTestRun`, the
project `acme`, the testrun `repo-5`); the listener on `127.0.0.1:0`;
the declared address `http://<that listener>/o/r` with provider
`gitlab`; the flow and its answers (the PUT 200, the project read, the
detail 200, the report status 200); `t.Cleanup(probe.Close)`. The test's
NAME stays (`TestRepoNoOutboundE2E`: the git-link's record and every
focused cell cite it). No product code changes.

Item two's world, whole: `newEnv(t, nil)`; `importClient`; the fixture
(`serveImportFixture`: importfmt's committed Allure 2 report fixture as
an HTTP directory tree under `/report/`, on `127.0.0.1`); the testrun
`ssrf#1` in the project `imp` (`createImportRun`); the run-scoped POST
of `{"url":"<fixture.URL>/report/"}` without the allow-private
opt-in; the answers (the `400`, the `ssrf-refused` code prefix); the
fixture's signature and its handler's `hits`. The test's NAME stays
(`TestRemoteImportSSRFDefaultDeny`: the CodeQL dismissal record cites
it).

## The zone (the implementation's files)

`internal/server/it_repo_test.go`, `internal/server/it_remoteimport_test.go`,
and this change's own
`openspec/changes/fix-repo-no-outbound-pin-counts-connections/`.
`routes_repo.go` (item one's mutants) and `routes_remoteimport.go`
(item two's) are the mutants' sites and are byte-identical at the
handoff. NOT in the zone: `internal/server/it_declared_test.go` (the
sibling change's, landed by `93495cd0`; its
`countingListener` is READ, never edited). Nor is
`internal/server/it_schedules_test.go`: the fixture's one consumer
outside the remote-import file, whose call stays as it is (the
fixture's signature stays with it).

ONE DECLARATION, THREE PINS (the master's ruling on Q3): the
implementation's base is the TRUNK's head at its opening, which carries
`countingListener` in package `server_test` (`it_declared_test.go`,
landed by `93495cd0`): this change USES it and declares none, in either
file. Two declarations of one name in one package do not compile; the
name was the two lanes' contract while the sibling was in flight (an
implementation whose base carried none would have declared it as the
cure has it, and the later landing would have dropped its own copy),
and the landing settled it: one declaration, three pins reading it (the
sibling's, the route's, the SSRF guard's). The false cure (a count on
the parked call) is therefore no edit of that file: it is a mutant of
its `Accept` in a scratch copy of the clone, or a byte-recorded edit
restored to the file's sha256, never a path in the handoff's diff; one
run reds both pins, which read the one listener.

## Decisions the brief was silent on (recorded for the review)

1. **The capability: `security`, by the brief's letter; the words,
   corrected.** The brief rules the delta under `security`
   (`specs/security/spec.md`) and names the nearest requirement by
   "never fetched". The tree: those words were the sibling's scenario,
   unlanded at the dispatch; the standing `security` requirement the
   git-link wrote is
   "Safe URLs in links" ("makes no request to the repository host"); the
   pin's own WHEN and THEN is the `auth-tenancy` scenario "No outbound
   request", which the sibling's delta carried WHOLE in the same
   breath (hard rule 3: one owner at a time; at the dispatch, a second
   MODIFIED of that requirement would have been overwritten by
   whichever landed last). So the delta sits where the brief put it, on
   the requirement no in-flight change touched, and the proposal cites
   all three so the law stays one. The master may re-rule in one step: the appended
   scenario's text is the same under either capability. RULED at the
   fix round (Q2): KEEP `security` (the reviewer's ruling: reviewed as
   written; the one-owner reason lapsed with the sibling's landing, and
   the micro takes the two-word spelling). ITEM TWO's delta sits under
   `ingest`, by the same letter: the ruling said "under `security`",
   and the `security` capability carries no SSRF requirement on the
   tree (its requirement is about the SPA's link helper and the
   repository address); the standing requirement is found by its words
   ("no connection is made") under `ingest`, "SSRF guard on
   server-side fetches", and the delta MODIFIES it there, carried
   whole with one scenario appended and no span (its letter already
   says connection). The master may re-rule; a second owner of one law
   (a `security` requirement saying what `ingest` already says) is
   what hard rule 3 refuses.
2. **No design.md.** Two items of one shape (the reviewer's, validated in
   scratch with three logs, and on the trunk for item two with six),
   no trade-off a design would weigh; the why, the shape and the
   acceptance are here.
3. **A span, not a pure append.** The standing scenario's THEN would
   otherwise keep "makes no request" as the requirement's only measure
   while the appended scenario says connections; the clause keeps the
   standing words and adds the connection. Item two needs no span: its
   standing scenario's THEN already says "no connection is made"; the
   pin was weaker than its law, and the appended scenario alone says
   what the pin pins.
4. **The helper's name: USED, never re-declared** (the master's ruling
   on Q3; the zone, above): the base is the trunk's head, which carries
   `countingListener` (landed by `93495cd0`); the two-lane contract of
   the dispatch is settled by that landing.
5. **The assertions' count and the message's bytes are the
   implementer's** (A4); the law fixes what they read (the accepted
   count), when (the flow's end at the least) and what they name (the
   connection count, `M12: a probe`).
6. **The reach's limit** (a resolve) is stated, not hidden.
7. **The lane's gates**: the focused cell, the mutants, `dev lint` once;
   `dev check` is the Tier-2 battery (`-race`, about fifteen to twenty
   minutes), THE BOX's quiet-window run and A17's committed-tree check;
   `dev build` is not owed (no non-test file changes). The master rules
   if the lane owes the battery. Item two's cells: its focused cell
   green, its dial and its request red, every consumer of the fixture
   green once (`TestRemoteImport|TestScheduleTickFiresImport`), and
   ONE false-cure run for both pins.
8. **Outside the zone, for the queue** (A13's micro, not absorbed): the
   standing `auth-tenancy` scenario "No outbound request" spells the
   testrun's detail as TWO words, the sibling spelling law 1 refuses
   (the one-word `testrun` everywhere), and the sibling's delta
   re-carries it so. One word, in the next `fix-micro-<date>` (the
   sibling has landed since: the micro alone can take it, as the
   reviewer ruled on Q2).
9. **Item two's mutant site is the pre-check the pin walks**, not the
   worker's fetch: the ruling named "the import client's fetch site",
   but the pin's POST is refused at the handler and no job is
   enqueued, so `runRemoteImport` (the client's fetch) is never
   reached; a dial in `checkImportDestination`, before
   `guard.CheckHost`, is the site its flow proves (run 31).
10. **Item two's capability is `ingest`**, by the standing
   requirement's words (decision 1): the delta MODIFIES "SSRF guard on
   server-side fetches" there, carried whole, one scenario appended.
11. **The fixture's signature stays**: `serveImportFixture` has a
   consumer outside the zone (`it_schedules_test.go`); the accepted
   count reaches the pin through the fixture's own return, in a shape
   that leaves every other call unchanged (the implementer's).
12. **The false cure is a scratch-copy mutant of the landed listener**:
   `it_declared_test.go` is read, never edited (Q3); its `Accept` is
   mutated in a scratch copy (or by a byte-recorded edit restored to
   its sha256), and ONE run reds both pins, which read the one listener
   (run 36).
13. **The fixture's second zero-pin is NOT absorbed**:
   `TestRemoteImportURLUserinfoRefused` asserts `hits == 0` with the
   message "userinfo URL was fetched": its own words name a request
   (the `ingest` scenario it pins says "no fetch happens"), and the
   ruling named one pin. Its server will count connections through the
   shared fixture; its assertion stays. RETURNED to the queue by name
   (A16), the master's to re-rule.

## Impact

- Spec deltas: `security` (MODIFIED "Safe URLs in links": one span,
  one scenario appended; 202 to 369 words, zero lost) and `ingest`
  (MODIFIED "SSRF guard on server-side fetches": carried whole, no
  span, one scenario appended; 335 to 498 words, zero lost).
- No pixel moves: the diff under `web/src` is empty. The code review
  alone is owed (A18's no-pixel class: a test).
- No product code; no migration; no API. The cells' runtimes are
  unchanged (they walked these legs before; the fixture's consumers
  serve through a wrapped listener).
- The sibling change: its landed declaration, used (the zone, above).
