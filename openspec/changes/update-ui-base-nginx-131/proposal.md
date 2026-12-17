# Proposal: update-ui-base-nginx-131

<change type="fix_micro" scope="ci-release">The UI image's base moves off nginx's stable line to its mainline: `docker/Dockerfile.ui`'s two `FROM` lines take `nginxinc/nginx-unprivileged:1.31-alpine@sha256:b5047b9b…` (Dependabot's PR #25, applied exactly), the `ci-release` letter's two literal places state the base by rule and by today's number, and DEVELOPMENT.md's re-pin lines are made true; the 1.31 base's own Alpine advisories are queued as their own item</change>

## Why

A13 (the owner's ruling of 2026-12-03): a daily micro-change — one spec-as-list,
no design, one lane that also implements, one review, one landing — for the
config, comment, doc and citation fixes of the day. The bump is a config fix
(two `FROM` lines) that the spec letter names literally twice, so it ships as
a change with a delta, not as a bare dependency update.

THE SOURCES, read first by this lane:

- The forced nightly of Dec 17, run `50018625620` (a `workflow_dispatch` of
  the nightly tier on `55943102`, 09:16 UTC — the first scan over all three
  images, the micro `fix-micro-2026-12-17-b`'s matrix): the eight old alerts
  of the server image closed; the UI image's opened.
- Dependabot's PR #25 (head `da44fcc3bb97`, its first `/docker` bump): two
  lines in `docker/Dockerfile.ui`, the tag AND its digest on both `FROM`
  lines — `1.30-alpine@sha256:f5116ed4…` to `1.31-alpine@sha256:b5047b9b…`.
- The master's measures (Trivy 0.77.0, `--ignore-unfixed --severity
  HIGH,CRITICAL`): `1.30-alpine` 36 (5 critical: nginx's 6 among them);
  `1.31-alpine` 30 (1 critical: the nginx ones gone; the rest Alpine's own
  packages). Both tags on Alpine 3.24.2, nginx 1.30.6 against 1.31.7, user
  101, port 8080.

THE FACTS this lane read (not assumed):

- **The nightly's alerts** (the code-scanning API, state open, Dec 17): 126,
  ALL on `library/testorama-ui` (5 critical, 31 high, 33 medium, 57 low) —
  HIGH+CRITICAL 36 — and none on the two server images. By package, from the
  alert tables' own rows: nginx 6 (4 critical, 2 high; fixed in Alpine's
  `nginx 1.30.7-r0` and later — the base tag ships 1.30.6), and Alpine's own
  30: libxml2 7, ssl_client 6, libssl3 4, libexpat 4, libxslt 3, musl-utils 2,
  libcurl 2, zlib 1, brotli-libs 1 (critical). Every row names a fixed
  version newer than the base tag carries.
- **The line.** `stable-alpine` = `1.30-alpine` = `1.30.6-alpine` =
  `sha256:f5116ed4…`; `mainline-alpine` = `1.31-alpine` = `1.31.7-alpine` =
  `sha256:b5047b9b…` (`docker buildx imagetools inspect`, Dec 17). No
  `1.30.7-alpine` tag exists: the stable tag still ships 1.30.6 with nginx's
  six open. So PR #25 moves the UI base from nginx's STABLE line to its
  MAINLINE line — the image change's letter (`fix-image-hardening-2026-12-16`),
  the Dockerfile's comment and DEVELOPMENT.md all named the stable line.
- **The digest.** `1.31-alpine`'s live multi-arch index digest is
  `sha256:b5047b9b…`, eight platforms, `linux/amd64` and `linux/arm64` among
  them — the two the UI image builds for.

The change is built on `55943102` (`main` at the dispatch), in a private
clone; the worktree is read-only.

## The items (spec-as-list — a section per item, with its source)

### 1. The bump: `docker/Dockerfile.ui`'s two `FROM` lines (PR #25, applied exactly)

**Source**: PR #25; the master's brief ("apply PR #25's exact two-line diff:
the tag AND its digest on both FROM lines").

**What changes**: the `nginx-check` stage's and the final stage's `FROM`
lines take `nginxinc/nginx-unprivileged:1.31-alpine@sha256:b5047b9b76845eac124358373c6852377c52e4b05834a47647e955dd91cb8f1e`
— the same line on both, as the re-pin procedure's step 2 demands. Applied
as the PR's own diff (`gh pr diff 25`, `git apply`); the file was verified
byte-identical to the PR head's file before this change's one comment edit
(below). Nothing else in the image moves: the final stage keeps zero `RUN`
instructions, `USER 101`, `EXPOSE 8080` and the `HEALTHCHECK`; the base keeps
uid 101 and port 8080 (the master's read; re-proven below).

**The comment**: the Dockerfile said "The NUMBERED tag of nginx's stable line
(1.30)" — false twice after the bump. It now names the line that is true:
"nginx's newest minor line (1.31 today — the mainline; Dependabot's `/docker`
entry bumps it)". A comment (A13's class), in the change's own file.

**PR #25's fate**: superseded — this change's commit carries its two lines
byte for byte. The master closes it unmerged at the landing (a comment
naming the landing commit), or merges it first and rebases this change onto
it: the two `FROM` lines read the same either way. The master's call.

### 2. The letter's two places (`openspec/specs/ci-release/spec.md` :: Container image — the delta)

**Source**: the master's brief ("state the base by RULE where the letter
allows ... and the number where a number is the letter's own"), with one
correction of fact (below).

The requirement names the tag literally twice: in its prose ("the UI image
on the multi-arch `nginxinc/nginx-unprivileged:1.30-alpine`, each pinned by
its multi-arch index digest") and in the multi-arch scenario's THEN ("the
`linux/arm64/v8` `nginxinc/nginx-unprivileged:1.30-alpine` base for the UI
image").

**What changes**, through the rooted assembler, two declared spans:

- the prose states the base by RULE with today's value: "the UI image on the
  newest numbered minor line of `nginxinc/nginx-unprivileged` (today
  `1.31-alpine`, nginx's mainline), each pinned by its multi-arch index
  digest" — "pinned by digest" is the sentence's own clause, kept whole. The
  next bump is a one-word delta ("today `1.33-alpine`"), never a re-wording;
- the scenario keeps a number, the letter's own: `1.31-alpine`.

**The correction**: the brief's rule text read "the numbered minor line of
nginx's current stable release ... today 1.31-alpine". 1.31 is nginx's
mainline, not its stable line (the fact above); the letter cannot say so. It
states the newest numbered minor line and names it the mainline — true today
and at every later bump (the mainline is always the newest minor).

**THE RULING THIS CHANGE CARRIES (the owner's to confirm at the review)**:
the UI base follows nginx's mainline, its newest numbered minor line — a move
off the image change's "stable line". Why: the stable tag still ships 1.30.6
with nginx's six HIGH/CRITICAL advisories open and no fixed build published
under it, while the 1.31 image closes them today; Dependabot's `/docker`
entry watches the tag and bumps it weekly. If the owner rules for the stable
line instead, the change is not landed: the bump waits for nginxinc to
publish `1.30.7` or later under `1.30-alpine` (the re-pin by the procedure,
digest and all).

### 3. The docs (`DEVELOPMENT.md`'s BUILD:docker)

**Source**: the brief ("`DEVELOPMENT.md`'s re-pin line (it names the 1.30
line: make it true)").

**What changes**: the UI image paragraph's base (the numbered
`nginxinc/nginx-unprivileged:1.31-alpine`) and the digest rule's line
(`1.31-alpine@sha256:b5047b9b…`); the base's history in the paragraph's own
"History, so the rule is not re-learned" voice (on `1.30-alpine`, the stable
line, until 2026-12-17; Dependabot's PR #25; why); and step 3's count line
gains the two bases' HIGH/CRITICAL-with-a-fix counts of Dec 17. The dated
facts of Dec 16 (the three names of one digest; 120 on the 1.30 base) stay
as they are — history.

### QUEUED — not this change: the 1.31 base's own Alpine advisories

**Source**: the master's brief ("the Alpine packages QUEUED as their own item
with the two cures named").

The 1.31 base still carries 30 HIGH/CRITICAL advisories with a fix (1
critical) in Alpine's own packages — libxml2, ssl_client, libssl3, libexpat,
libxslt, musl-utils, libcurl, zlib, brotli-libs by the nightly's rows —
every fix a newer `apk` package than the base tag's Alpine 3.24.2 build
carries. The two cures:

1. **A newer Alpine build of the base**: nginxinc rebuilds `1.31-alpine` on
   a fresher Alpine snapshot and the tag's digest moves; the re-pin
   procedure (DEVELOPMENT.md's step 1 to 3) re-resolves it — by Dependabot's
   digest bumps when its digest-only updates for a versioned tag are not
   suppressed (an experiment flag in its docker updater, per the
   `fix-micro-2026-12-17-b` queue note), else by hand. This keeps the letter
   whole.
2. **An `apk upgrade` layer in the final stage**: FORBIDDEN. The Container
   image letter rules the final stage to zero `RUN` instructions (the owner's
   ruling of `fix-image-hardening-2026-12-16`: base pull, `COPY` and image
   metadata only), and `apk` needs root against a stage that is uid 101 from
   start to finish. The owner's ruling, either way; this change does neither
   and queues the item.

## Spec deltas (the ruling)

ONE delta, `ci-release` :: `Container image`, through the rooted assembler
(`ui-base-131-logs/build-deltas.py`, not committed; the docs-deploy lane's
copy re-rooted, the image-hardening lane's exit rule — `1 if (lost or
status)`: a declared replaced word is the edit, a lost word is the defect).
The previous letter is cut from the root's own history
(`55943102:openspec/specs/ci-release/spec.md`, 995 words); two declared
spans, each asserted to occur once:

- the prose's clause: "the UI image on the multi-arch
  `nginxinc/nginx-unprivileged:1.30-alpine`, each pinned by its" becomes
  "the UI image on the newest numbered minor line of
  `nginxinc/nginx-unprivileged` (today `1.31-alpine`, nginx's mainline), each
  pinned by its" — three replaced words, declared, inside the span;
- the multi-arch scenario's arm64 base: `1.30-alpine` becomes `1.31-alpine`
  — the number where the number is the letter's own.

The gate line reads `== ci-release :: Container image: previous letter
@55943102 995 words -> delta 1003 words; declared spans 2, replaced words 3
(declared), lost words 0`, rc 0. The root spec is not this change's to edit;
the delta is re-derived into it at the archive. No other letter changes: the
unprivileged scenario (uid 101, port 8080) and the health scenario hold as
they are.

## The pins and the proofs (an image: built and run; the scan counts)

**The pins** live in `ui-base-131-logs/pins-check.py` (not committed), over
the four files; each mutant is an exact-text replacement on a scratch copy,
the real tree never mutated (`mutants.py`).

| Pin | Red by |
| --- | --- |
| both nginx `FROM` lines carry the same `image:tag@digest` | the `nginx-check` stage left on 1.30 |
| the same (the digest) | one hex digit of the final stage's digest altered |
| no `1.30` left in the Dockerfile (tag or comment) | the comment's number left stale |
| the final stage: zero `RUN`, `USER 101`, `EXPOSE 8080`, a `HEALTHCHECK` | an `apk upgrade` layer added (the forbidden cure) |
| the delta's prose states the rule with today's value | the prose back to the bare literal |
| the scenario carries the number | the scenario's number left at 1.30 |
| the delta is one MODIFIED requirement, Container image | a second requirement added |
| `openspec/specs/` untouched against `55943102` | the root spec edited |
| DEVELOPMENT.md's two re-pin lines name `1.31-alpine` and `b5047b9b` | each left on the old value |
| DEVELOPMENT.md names the line truly (mainline) | the line named "stable" (the brief's wording) |

**The proofs**, the image built from the tip by the image lane's build script
(`build3.sh`, under the compile slot; cached once, cold once) and RUN by the
image lane's proof pattern (`proof.sh`'s UI section): every process uid 101
(pid 1 the nginx master); `listen 8080`; `GET /healthz` 200 `ok`; `GET /` 200;
`nginx -t` green in the build as uid 101 (the `nginx-check` stage inherits
the base's `USER 101`; the build log carries both `test is successful`
lines); `/tmp/testorama/env.js` regenerated on restart; the base's facts
(nginx 1.31.7, Alpine 3.24.2, uid 101, 8080). The scan: the local Trivy
(0.77.0, the master's flags) on the built 1.31 image against the 1.30 image
built from the parent — else the two base tags, as the master did — with the
count and the packages recorded. The measures are in `tasks.md` §3, with the
log files.

## What the brief was silent on, and this lane's decision (for the review)

- **The line (the fact above).** The brief's rule text said "current stable
  release"; the letter, the Dockerfile's comment and DEVELOPMENT.md state the
  true line. The ruling is returned to the master FIRST in the handoff.
- **The Dockerfile's comment** named "(1.30) ... stable line": made true in
  the same file — a comment, A13's class, not an addition to PR #25's diff.
- **DEVELOPMENT.md's history sentence and count line**: the brief names the
  re-pin line; the paragraph keeps its history in its own voice, and step 3's
  count line is the procedure's own "read the count" — both would read false
  or stale without the two dated sentences.
- **No new scenario**: the brief names the two places; the proofs above are
  this lane's record, the procedure's steps DEVELOPMENT.md's. A scenario
  pinning the bump's proofs is not added.
- **`nginx-check` on `$BUILDPLATFORM`** stays as it is: the stage runs natively
  and parses with the nginx the image ships (1.31.7 on both arches — one
  index, one digest).

## Returned to the queue (named, never dropped)

- **The 1.31 base's Alpine advisories** (30 HIGH/CRITICAL with a fix, 1
  critical, Dec 17): their own item — a newer Alpine build of the base, the
  digest re-resolved by the procedure; never an `apk upgrade` layer (the
  zero-`RUN` letter). The owner's ruling on the road.
- **The stable-vs-mainline ruling**: carried by this change, the owner's to
  confirm; a ruling for the stable line holds the bump until nginxinc
  publishes a fixed `1.30-alpine`.
- **Dependabot's digest-only refresh** of a versioned tag sits behind an
  experiment flag (the `fix-micro-2026-12-17-b` note): whether the pin's
  digest moves by a Dependabot PR or by the hand procedure stays the owner's
  to learn at the first rebuild; DEVELOPMENT.md keeps the hand procedure as
  the certain road.
