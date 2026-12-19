# Proposal: fix-micro-2026-12-19-release-pins

<change type="fix_micro" scope="docs, examples, README">A docs micro of ONE item (A13's form: one spec-as-list, one lane that also implements, one GLM review, one landing): every server image reference under `README.md`, `docs-site/docs/` and `examples/` names `v0.1.0-alpha.3`, the release this pin lands ahead of, and the upgrade page's illustration moves from `v0.1.0-alpha.2` to `v0.1.0-alpha.3` — so the docs name ONE tag value, the client recipes' own, and the new Kubernetes page never sends the reporting user back to the image whose project list fails and whose uploads crash. Ten lines in seven files; no pixel moves; no Go; the lane decides nothing about the cut.</change>

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change (`fix-micro-<date>`,
one spec-as-list, no design, one lane that also implements, one review, one
landing) for the comment, doc, citation and config fixes of the day. A4: this
spec states what each page must say and which grep holds it; the mechanics
are the implementer's.

THE SOURCE, read first by this lane: the alpha.3 train's batched
confirmation (Opus, `_work/briefs/train-confirmation-1218e-opus.md` in the
shared worktree, read-only), D1, "must fix before tagging", its words:

> "the docs still tell people to run the alpha.2 server image. Six lines pin
> `v0.1.0-alpha.2` ... Meanwhile the client recipes already pin alpha.3. After
> the cut, the new Kubernetes page, written for the reporting user's Postgres
> + S3 setup, would send them back to the image whose project list fails and
> whose uploads crash. The cure is to set those six lines to `v0.1.0-alpha.3`."

and, on the upgrade page: "The upgrade page's illustration (from alpha.1 to
alpha.2) may stay, or move to alpha.2 to alpha.3" — naming the migrate Job's
name line among the illustration's four.

THE MASTER's BRIEF (Dec 19), the item, verbatim:

> EVERY reference to a server image under `README.md`, `docs-site/docs/**` and
> `examples/**` names `v0.1.0-alpha.3`, the release this pin lands ahead of
> (the tag will exist at the cut that follows this micro; the lane decides
> nothing about the cut). On the upgrade page the example moves FROM alpha.2
> TO alpha.3 (read the page: its "from" and "to" must stay two
> existing-or-imminent tags, honestly worded). The client recipes
> (`examples/ci/*`, `send-results/ci.md`, `cli.md`) already name alpha.3: they
> must agree with the server images afterwards (one tag value everywhere).
> Nothing else on any page changes.

THE FACTS, read from the tree at `05a579e8` (`main` at the dispatch; the
lane's reads and logs under `~/.tmp-ci/release-pins-micro-logs/`):

- The image grep — `grep -rn -E "testorama[a-z-]*:v0\.1\.0-alpha\.[0-9]"
  README.md docs-site/docs examples` — answers TEN lines: nine server images
  on alpha.2 (the README's quick start, the quick-start page, the install
  page, the serverless page's `testorama-srv`, the Kubernetes Deployment's
  `image:`, the volume-watch compose example, and the upgrade page's three)
  and the GitLab client image on alpha.3 (`examples/ci/gitlab-ci.yml`,
  `testorama-client:v0.1.0-alpha.3`). Opus counts six and the master nine:
  the upgrade page's pull line carries TWO image references on one line (the
  pull and its `docker build -t`), and the master counts the upgrade page's
  three lines apart; both are the same nine server lines.
- The client recipes already name alpha.3, every one: `examples/ci/github-actions.yml`
  (`TESTORAMA_TAG`, the action `@v0.1.0-alpha.3`), `examples/ci/gitlab-ci.yml`
  and `examples/ci/Jenkinsfile` (`TESTORAMA_TAG`), the CI page ("today
  `v0.1.0-alpha.3`") and the CLI page ("today `v0.1.0-alpha.3`").
- The tag will exist at the cut: `.github/workflows/release.yml` tags the
  server image with `type=raw,value=${{ github.ref_name }}` — "prereleases get
  only their vX.Y.Z-<pre>.N tag". The docs site tracks `main`, not the shipped
  images (the Dec 18 ruling), as the client recipes already do by naming the
  not-yet-published alpha.3.
- The upgrade page's illustration is FOUR lines, not three: the pull line
  (its "to" twice; its illustrated "from" in prose, a comment), the run line,
  the migrate Job's NAME (`testorama-migrate-v0-1-0-alpha-2`, the version in
  Kubernetes' name-safe form) and the Job's `image:`. The image grep sees
  three. The docs micro of Dec 18 moved "the migrate Job's image line and
  name" together; this change does the same.
- The same page says "the commands show a move between two tags that exist,
  never the next one" (the Dec 18 ruling: the upgrade page shows real tags).
  At this micro's landing alpha.3 is imminent, not yet existing; it exists at
  the cut. The master's ruling for this page: two "existing-or-imminent tags,
  honestly worded".
- The page's UI-image note — "Upgrading the UI image (`testorama-ui`) from
  `v0.1.0-alpha.1` or earlier: its container port moves from 80 to 8080" — is
  history, not the illustration: the port moved AT alpha.2, so the note is
  true for a reader coming from alpha.1 whatever the "to" is. It stays.

## The zone (the implementation's files)

| File | What moves |
| --- | --- |
| `README.md` | the Docker quick start's image line |
| `docs-site/docs/quick-start.md` | its Docker command's image line |
| `docs-site/docs/self-hosting/install.md` | its Docker command's image line |
| `docs-site/docs/self-hosting/serverless.md` | its `# or:` line (`testorama-srv`) |
| `docs-site/docs/self-hosting/kubernetes.md` | the Deployment's `image:` |
| `examples/config/volume-watch/docker-compose.yml` | the `image:` (the volume page embeds the file through the snippet seam) |
| `docs-site/docs/self-hosting/upgrade.md` | the illustration's four lines: the pull line (its "to" twice, its illustrated "from" from alpha.1 to alpha.2), the run line, the migrate Job's name, the Job's `image:` |

Ten changed lines; the change folder beside them (`proposal.md`, `tasks.md`,
`specs/docs/spec.md`). Zero `web/src`, zero Go, zero migrations, zero config:
an empty diff under `web/src` is the A18 proof (the code review alone is
owed). The other compose examples (`ui-proxy`, `ui-split`, `zitadel-postgres`)
`build:` the server image and pin nothing.

## The item (spec-as-list — one section, with its pins)

### 1. One tag value: every server image names `v0.1.0-alpha.3`

**What changes**: the nine server-image lines' tag, `v0.1.0-alpha.2` to
`v0.1.0-alpha.3`, and nothing else on them — the flags, the `serve`
subcommand, the comments and the line breaks stay as they are. On the upgrade
page the illustration moves FROM alpha.2 TO alpha.3: the pull line's "to"
(both its references), the run line, the migrate Job's `image:`, the pull
line's illustrated "from" (`from v0.1.0-alpha.1` becomes `from v0.1.0-alpha.2`),
and the migrate Job's name (`testorama-migrate-v0-1-0-alpha-3`), so the
example a fleet operator copies names one release in its Job and its image.

**What stays**: every word of every page but those tokens; the UI image's
port note on alpha.1 (history); the sentence "two tags that exist, never the
next one" (true from the cut, the pages' reference time; the master's
"existing-or-imminent" ruling is carried by the spec's letter below, not by
new page prose — "Nothing else on any page changes").

**Pin** (a command over the tree; rc 1 on any red; `release-pins.sh` under the
lane's logs):

- P1 the image grep: its `alpha\.2` form over `README.md docs-site/docs
  examples` answers NOTHING — the illustrated "from" is prose ("from
  v0.1.0-alpha.2") and carries no image prefix, so the image grep does not see
  it; it is pinned by P2's exact line. The `alpha\.3` form answers exactly the
  ten lines: the nine server images and the GitLab client image.
- P2 one tag value: every `v0.1.0-alpha.N` under `docs-site/docs/send-results`,
  `examples/ci`, `README.md`, `quick-start.md`, `install.md`, `kubernetes.md`,
  `serverless.md` and the upgrade page is `N=3`, except exactly two named
  lines of the upgrade page, each seen once: the pull line (its "to" alpha.3
  twice, its illustrated "from" alpha.2) and the UI image's port note
  (alpha.1 or earlier).
- P3 the strict docs build (`./devtool docs build --quiet`) green, and the
  tree clean after it: the generators rewrite nothing tracked.
- P4 (the lane's) the upgrade page's migrate Job: its name and its `image:`
  name the same release, alpha.3 — the Job's name is invisible to the image
  grep.
- P5 (the lane's) the diff guard: exactly the seven files change, ten lines,
  each differing from its original by its alpha token alone.

**Mutants** (each applied by exact-text replacement to a COPY of the touched
files under the lane's logs, never the tree; each reds its pin):

- M1 a server-image line set back to alpha.2 — eight mutants, one per
  server-image line but the pull line (the README, the quick-start page, the
  install page, the serverless page, the Kubernetes page, the compose file,
  the upgrade page's run line and its Job image) → P1, P2.
- M2 the upgrade page's "to" (the pull line's both references) set back to
  alpha.2 → P1, P2.
- M3 (the lane's) the migrate Job's name set back to `alpha-2` → P4 alone.
- M4 (the lane's) the illustrated "from" left at alpha.1 → P2.
- M5 (the lane's) the UI image's port note moved to alpha.2 (a wrong edit) → P2.
- M6 (the lane's) a client recipe back to alpha.2 (`examples/ci/Jenkinsfile`)
  → P2.

## The delta (`specs/docs/spec.md`)

One MODIFIED requirement, the nearest: "Container image tags and user-facing
quick-start examples match the release workflows and binary", carried whole
with the scenario its tag moves in, plus one clause and one scenario (no
delta form fits a pin bump on its own). Its letter is NOT the one in
`openspec/specs/docs/spec.md` today: two sibling deltas on the same
requirement are pending archive, both rooted at that letter — the docs micro
of Dec 18 (`fix-micro-2026-12-18-docs`: the port law, the fetch-by-tag law,
the upgrade-tag law, a third scenario, the scenario tag alpha.1 to alpha.2)
and `add-prerelease-client-assets` (the client's install paths, two
scenarios). Archiving a delta that carried today's letter would silently
revert theirs. This delta chains on their UNION — the base letter, the Dec 18
micro's three spans, the client-assets change's two spans — and adds four of
its own: the scenario's example tag alpha.2 to alpha.3 (one word, declared);
the upgrade-tag law's "only tags that exist" gaining "or are imminent — the
release the pages ship with, cut after the pages are committed" (the master's
ruling, a pure insertion); one paragraph on the one tag value (a pure
addition); one scenario (a pure addition). The assembler under the lane's
logs (`build-deltas.py --check --root <clone>`, rc 0) proves each step: the
base letter equals the working tree's, each sibling's delta equals the base
plus its own declared spans, and no word of any of them is lost.

## Silent on the brief, decided by the lane (for the review)

1. **The migrate Job's name.** Not an image reference; the brief counts three
   lines on the page. Moved with its image: Opus names it, the Dec 18 micro
   moved name and image together, and a Job named for alpha.2 running the
   alpha.3 image is the inconsistency this change would introduce. Pin P4,
   mutant M3.
2. **The UI image's port note** stays on alpha.1: history, true from alpha.1
   to any later "to". P2's second named exception, mutant M5.
3. **"Two tags that exist, never the next one"** stays: true from the cut;
   between the landing and the cut alpha.3 is imminent, by the design the
   client recipes already follow. Flagged for the master: should the cut
   slip, the sentence is the one line to revisit.
4. **The letter's chain** (above): archiving order is the Dec 18 micro, the
   client-assets change, this one (date order); this delta carries both
   siblings' words, so either order keeps theirs, and only that order keeps
   alpha.3.
5. **The upgrade-tag law's clause** gains "or are imminent": the master's own
   words for this page, carried into the letter as an insertion that replaces
   no word.
