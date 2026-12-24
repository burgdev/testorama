# Proposal: fix-micro-2026-12-24-ci-and-docs

<change type="fix_micro" scope=".github/workflows, docs-site, openspec/specs">A
docs-and-config micro of FOUR items queued by the reviews of Dec 22 and
23 (A13's form: one spec-as-list, one lane that also implements, one
review, one landing; A16: like items batch). FOUR land: the CI's and the
release workflow's `just` download steps get a bounded retry (thirteen
steps in the two workflows the brief names); the storage page's
slow-storage subsection gets its arithmetic sentence; the
test-strategy page's sixty-two other line citations are re-cited by
the names the tree spells; the page's "Eight sites" sentence says nine
and names the ninth. ONE FINDING RETURNS: the same download step lives
in three more workflows (`docs.yml`, `docs-screenshots.yml`,
`security.yml`, one site each), outside the brief's named zone — not
touched, counted and returned with the patch one command away. Zero
`web/src`, zero `web/tests`, zero Go, zero justfile, no pixel moves, no
evidence pair, no UI review owed (A18: an empty diff under `web/src`).

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change for the
comment, doc, citation and config fixes of the day. A4: code is cited
by symbol, never by line number. A16: the like items of one class batch
into one change, and a batch names every item it absorbs and every item
it returns. The lane-worker law: an item outside the brief's zone is
flagged, never edited on the worker's own call (the Dec 22 docs micro
returned this change's own item 3 the same way).

THE FACTS, read from the tree at `main` `80774641` (the dispatch's base;
every count below by the brief's own commands, the logs under the
lane's logs dir):

- The `just` download step (`run: >-` folding `curl -fsSL <url> | sudo
  tar xz -C /usr/local/bin just`; no step sets `shell:`, so seven of
  the thirteen run under the runner's default `bash -e` without
  `pipefail`, and six — `go-sweep`, `go-heavy`, `go-server` of each
  workflow — under their job's `defaults: run: shell: bash`, which is
  `bash --noprofile --norc -eo pipefail`) stands at SIXTEEN sites in
  FIVE
  workflows: `ci.yaml` eight, `release.yml` five, `docs.yml`,
  `docs-screenshots.yml` and `security.yml` one each. The brief names
  the first two (thirteen). The observed "exit 2" was `tar`'s: a failed
  `curl` leaves the pipe an empty stream and GNU `tar` exits 2 on "This
  does not look like a tar archive", so the red named the archive, not
  the download.
- The storage page's slow-storage subsection states the write bound,
  the timeouts, the 429 and the detached batch; it does not say how
  many slots a batch reserves. The tree does: `uploaderConcurrency` is
  `5`, `(*S3).BatchWidth` is `min(uploaderConcurrency, max_inflight)`
  under the gate, `storage.DefaultMaxInflight` is `8`, `Gate.Reserve`
  waits `[storage] inflight_wait` for the k slots and then refuses with
  a `BusyError`, `(*ingest.Service).admit` turns that refusal into the
  admission 429 `storage-slow`, and the CLI's `retryWait(backoff,
  retryAfterOf(err))` honours the answer's `Retry-After`. The
  measurement the confirmation's Q1 of Dec 24 asks for is queued
  elsewhere; this item states the arithmetic alone.
- `grep -o -E '[A-Za-z0-9_./-]+:[0-9]+'
  docs-site/docs/developers/test-strategy.md | wc -l` answers
  SIXTY-TWO on sixty lines, thirty-four files (the brief's count). Each
  cited line was read at the base (`10-citations-read-at-base.log`):
  SEVENTEEN sit no longer on the thing named (a `})`, `with:`, a `say`
  line, another function's comment: `13-rot-tally.txt` lists them), the
  other forty-five on the symbol's own line or the comment directly
  above it. No gate in the tree reads a docs page's
  citations (`scripts/` carries only the include-freshness reader): the
  tasks carry the grep as the pin.
- The pidfile script's callers, counted from the justfile by a
  recipe-header walk: SEVEN recipes call `scripts/stop-recorded-pid.sh`
  at twelve lines — `_docs-screenshots` (its cleanup trap), `_demo-live`
  (twice), `_demo-all` (the SSE stop), `_demo-stop` (pidfile, then the
  port holder), `_demo-clean` (serve, agent, SSE), `dogfood-clean`,
  `_journey-stop` (pidfile, then the port holder) — and the demo seed's
  reset mode reaches `_demo-stop` through `just demo stop`. The page
  says eight and omits `_docs-screenshots`. Six scripts under
  `scripts/` (the evidence pairs and the CI e2e leg) call it too.
- `bash scripts/check-quarantine.sh` at the base answers "0
  expected-failure annotation(s)": the L7 precedent the page cites as
  "the quarantined journey … carries both" was lifted — the cell's own
  comment in `web/tests/journey/audit-cells.e2e.ts` records the lift
  with its fix.

## Item 1 — the `just` download retry (config)

### The rule

At each of the thirteen sites the step's command is wrapped, unchanged
inside, in a bounded retry: the URL read into `just_url` (the pinned
version from the file), `for attempt in 1 2 3`, the same pipeline under
`set -o pipefail` in a subshell so an attempt fails whenever `curl`
fails, `sleep 5` between attempts, and after the third failure ONE
`::error::` line naming the URL and the three attempts, then `exit 1`.
An attempt that fails before the last prints one `::warning::` line
(the transient visible in the run's annotations while the job still
goes green). The step's name, its `if:`, the pinned version and the
install path stay; the scalar changes from `>-` to `|` because the
retry is more than one line; nothing else in the workflows changes.
The same sixteen-line block stands at every site, written by one
script (`apply-item1.py`) that refuses a file whose download lines and
bare blocks do not match one to one and refuses a second run.

### Returned: the same step in three more workflows (not in the brief's zone)

**THE MASTER's RULING AT LANDING (Dec 24): the stronger landing (the
review's Q1 (a)).** The three were wrapped at the landing by the lane's
own `apply-item1.py` (`docs.yml`, `docs-screenshots.yml`, `security.yml`:
one site each): the marker stands at SIXTEEN sites over FIVE workflows,
the three workflows' YAML parses (`actionlint` clean), P1 sixteen,
nothing returned. The lane's return below stands as the record of the
lane.

`docs.yml`, `docs-screenshots.yml` and `security.yml` carry the step
once each, byte-identical to the thirteen. The brief's word is EVERY
and its zone names two files; the zone law and the lane-worker's law
say the worker does not widen on her own call, so the three are
RETURNED to the master with the count, and `apply-item1.py` takes the
file names as its arguments: the fix round, if the master says so, is
one command, the same pins (the total becomes sixteen) and the delta's
count one word. P1-returned pins the gap by name: the workflows that
download `just` without the retry are exactly those three.

### The behaviour, proved

`test-step.sh` extracts each wrapped step's script from the YAML and
runs it under `bash -e` with stubbed `curl`, `sudo`, `sleep` and `tar`
on `PATH` (never the network, never `/usr/local/bin`), four modes per
site, fifty-two runs: (A) success at once — exit 0, one fetch, no
sleep, `just` installed; (B) two failures then success — exit 0, three
fetches, two sleeps, two `::warning::` lines, `just` installed; (C)
every fetch fails with `curl`'s 22 and an empty stream, so the real
`tar` reads nothing and exits 2 — the Dec 23 shape — exit 1, one
`::error::` line naming the URL, `just` absent; (D) a truncated
tarball — the same loud failure, never a silent pass. `actionlint`
v1.7.12 (the box's binary, not a devtool gate) reads both workflows
clean before and after; every workflow parses as YAML (P1-yaml).

## Item 2 — the arithmetic sentence (doc)

One sentence in the storage page's "The 429" bullet, after "the
re-send safe (ingest is idempotent)": a batch reserves
`min(5, max_inflight)` write slots, so with the default `8` one batch
is admitted at a time and a second uploader's batch waits and is
refused with a 429 the client honours; raise `max_inflight` for a store
that can take more. Every clause is the tree's (the proposal's facts);
P2-no-measurement greps the sentence for a measurement and finds none.

## Item 3 — the page's other line citations (doc)

### The rule (A4 for the tree)

Four forms, each verified in the tree at the base (the per-citation
before and after: the tasks' §3.3 and `40-apply-items234.log`):

- DROP (thirty-one citations): the sentence names the test, the
  helper, the variable or the file right there; the number goes and the
  file (or the name alone) stands as the citation.
- SYMBOL (twenty-four): the sentence names a thing but no symbol; the
  function, constant, job or cell at the cited line is named —
  `wait.Bound`, `key`, `buildTemplate`, `sweepDeadRoots`,
  `srvStartupQuietBusy`, `openSQLite`, `finish`, `forward`, `BOUND`,
  the `ci` job and its push-only leg `release-e2e`, the coarse-pointer
  cell.
- KEY (five): a config file's key the sentence already states —
  `testTimeout`, `hookTimeout`, `workers`, `retries`, `timeout`,
  `toHaveScreenshot`.
- TRUTH (two): what the tree shows is not what the sentence said. The
  L7 precedent: the quarantine is lifted, so the cell is named and the
  sentence written in the tense the tree shows. The sites sentence:
  item 4.

P3b pins every re-cited name into its file (a table of fifty-eight
file-and-symbol pairs, each read at the base); no `path:number` token
remains (P3: the page's own anchors are not of that shape, so nothing
remains to name).

## Item 4 — the "Eight sites" sentence (doc, the same page)

Nine sites, as the page counts sites: the seven calling recipes
(`_demo-live` counted twice, as before) and the demo seed's reset mode
(through `just demo stop`), `_docs-screenshots` named with its
expectation (its server under the scratch home, `$home/testorama`, added
to the server sites' binaries), and one clause saying the evidence-pair
and CI scripts under `scripts/` stop their scratch servers by it too —
so "nine" is a count of recipe sites, not a claim that nothing else
calls the script. P4-tree counts the justfile's calling recipes from
the tree (seven) so the sentence cannot drift silently again.

## The zone

Tracked, seven files: `.github/workflows/ci.yaml` (eight sites),
`.github/workflows/release.yml` (five), `.github/workflows/docs.yml`,
`.github/workflows/docs-screenshots.yml`, `.github/workflows/security.yml`
(one each: wrapped at the landing by the master's ruling),
`docs-site/docs/developers/test-strategy.md` (sixty-two citations and
the sites sentence), `docs-site/docs/self-hosting/database-storage.md`
(one sentence). Untracked: this change folder (the proposal, the
tasks, three deltas). Zero `web/src`, zero `web/tests`, zero Go, zero
justfile, zero migrations, zero recipes.

## The pins and the mutants (`pins.sh` under the lane's logs; red at the base, then green)

- P1: in the two workflows, download URL lines == retry markers ==
  loop lines == loud-failure lines per file and in total (thirteen);
  no bare `run: >-` + `curl` form left; P1-whole: the tree's
  downloading workflows are exactly five; P1-returned: those without
  the retry are exactly the three returned. RED at the base (13/0/0/0).
  M1: the retry removed at one site of a copy reds P1.
- P2: the arithmetic sentence once, inside Slow storage. RED at the
  base (0). M2: the sentence removed in a copy reds P2.
- P3: `grep -c -E '[A-Za-z0-9_./-]+:[0-9]+'` over the page answers 0.
  RED at the base (60 lines, 62 tokens). P3b: every re-cited name in
  its file; P3b-named: the page names each. M3: one line citation put
  back in a copy reds P3.
- P4: the sentence says Nine, names `_docs-screenshots`, no old count;
  P4-tree: the justfile's calling recipes are the seven; P4-named: the
  page names each. RED at the base (P4-tree green: a tree fact). M4:
  the old count put back in a copy reds P4.
- P5: the change's files carry no `path:line` citation and no L-word;
  the touched files carry no L-word. P6: the zone is exactly the four
  tracked files and the change folder.
- The mutants in COPIES of the touched files under the lane's logs
  `mut/`, never the tree.

## The deltas (the rooted assembler, `--check --root` rc 0, zero lost words)

- `ci-release`, ADDED "Every `just` download in the workflows retries":
  one requirement (three attempts, a short sleep, the loud failure with
  the URL and the attempts, `pipefail`, nothing else of the step
  changing, the grep as the pin since no gate parses the workflows, the
  three returned workflows named as the gap) and two scenarios. No
  standing letter states the install step, so the form is an addition.
- `docs`, MODIFIED "The handbook documents slow storage" (the nearest:
  it names the storage page's subsection), carried whole with two
  declared spans: the subsection's list gains the slot arithmetic; one
  scenario, "A second uploader reads why its batch waited".
- `test-strategy`, MODIFIED "The strategy document" (the nearest for
  the strategy page, as the Dec 22 micro ruled: the capability names
  the page by path; the brief said `docs`), carried whole with two
  declared spans: the citation paragraph's last sentence (the queued
  item) becomes the law for every other file and for counts of callers;
  one scenario, "A reader follows a citation to a test, a script or a
  key".

## Silent on the brief (the decisions, for the review)

1. The download step is in five workflows, not two; thirteen wrapped
   (the brief's zone), three RETURNED by name with the patch one
   command away — the Dec 22 micro's own precedent for a same-class
   finding outside the brief.
2. The retry's intermediate failures print `::warning::` (visible in
   the run's annotations while the job goes green); the brief named the
   loud failure after the last alone.
3. The status reported in the messages is the attempt's (the pipeline's
   under `pipefail`): when `curl` fails and `tar` then reads an empty
   stream it reads 2, as on Dec 23 — the line says "just: … download
   attempts failed" and names the URL, which is what the brief asked.
4. The L7 precedent's tense: present ("carries both, and fails by name
   the day it passes") to past ("carried both … lifted with its fix"),
   because the tree shows no quarantine; a re-citation that kept the
   old claim would have been false with a clean citation form.
5. The sites sentence gains one clause naming the six scripts under
   `scripts/` that call the script too, so nine reads as the recipe
   count it is (P4 allowed "the honest count: say what you counted").
6. The strategy page's delta goes under `test-strategy`, not `docs`
   (the Dec 22 ruling: the nearer capability).
7. The page's hard wraps stay where a drop shortens a line; a fill
   that lengthens a line past the page's width is wrapped (no formatter
   gate reads the page: the strict build is Docusaurus's).
8. The docs build runs ONCE, cold, at the end, through the devtool,
   the tree clean after it.
