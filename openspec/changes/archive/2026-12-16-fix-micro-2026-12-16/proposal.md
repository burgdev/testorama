# Proposal: fix-micro-2026-12-16

<change type="fix_micro" scope="journey-battery">The micro of Dec 16: the train confirmation's text corrections and two of its named risks — the third-party notice's preamble made true (the install tree, not the artifact; ONE admitted package, never every dual licence), the development doc and the licence gate's reason stating that elkjs reaches no built asset, seven call-site comments and one history clause brought back to what was measured, the CodeQL paragraph's dismissal dated, and the fetch guard's positive control with its exactness line</change>

## Why

THE OWNER'S RULING A13 (2026-12-03): a daily micro-change (`fix-micro-<date>`,
one spec-as-list, no design, one lane that also implements, one review, one
landing) for the comment, doc, citation and config fixes of the day. Zero
`web/src`; zero product code; the one test added is a journey cell (A4: this
spec states what it pins and which mutants red).

THE OWNER'S WORDS (Dec 16), the ruling the notice rests on, carried as typed.
Asked about the new `elkjs` in the production tree, the owner ruled (Dec 16):

> "Updare allure componets, add lic Notice .."

The reading (the spelling is the owner's): update the Allure packages and add
the licence notice — done by `fix-deps-npm-web-2026-12-16`. The same ruling
admitted `elkjs` alone under the EPL-2.0 arm (the batched confirmation's §2:
"the owner made that election for elkjs alone"). This micro narrows the
notice to that election and makes its other statements true.

THE SOURCE — the A19 batched confirmation of the train of Dec 16, read first
and in full by this lane:

- Opus, fresh context: `_work/briefs/train-confirmation-1216-opus.md` —
  CONFIRMED, "with three record corrections owed (minor, no fix round, no
  code)". This micro carries **D3** (the notice's preamble, the development
  doc and the gate reason imply elkjs ships; the converse gap, Vite's runtime
  helpers), the two VERBATIM-TRIVIAL nits in its scope (the call-site
  comments; the history clause), and **risks 3** (the guard's positive
  control) and **4** (phantom page views — NOT this micro's: see "Returned").
- Sonnet: `_work/briefs/train-confirmation-1216-sonnet.md` — CONFIRMED, "no
  defect"; its §3 names the optional positive control this micro commits.
- The master's dispatch (Dec 16): the six items, the gates, and the fact of
  item 5 (the owner dismissed the six alerts).

## Spec deltas (the ruling)

ONE `MODIFIED` delta, `journey-battery` :: `The fetch guard judges a failure
by its kind`, through the rooted assembler
(`micro-1216-logs/build-deltas.py`, not committed; adapted from the deps
lane's). Three spans, each on an anchor asserted to occur exactly once in the
main spec's own bytes:

1. **REPLACE** the history sentence (62 words, printed verbatim by the
   assembler's gate line) with the law alone: a cancelled request
   (`net::ERR_ABORTED`) does not count, any method, any URL, by Chromium's
   construction (a navigation's cancel, an `AbortController`, a teardown). The
   history stands where A4 keeps it (the review's fold): the archived change
   `2026-12-16-fix-deps-npm-web-2026-12-16` (its proposal and tasks: 0 on the
   probe's `goto` under Chromium 1248, 5 under Chromium 160; the events
   stream's designed close, the old harness's one reported cancel), the
   ledger's Dec 16 beats, and `isDesignedAbort`'s own comment.
2. **ADD** after the controls sentence: the positive control and its
   exactness line (item 6).
3. **ADD** one scenario: `A cancelled API request is exempt, and only by its
   exact text`.

Lost words are measured AFTER the declared replacement (a pure-addition
property), so nothing undeclared can drop; the replaced span is counted and
printed, never silent. No other requirement changes; the main spec is
re-derived at the archive, as every change's is.

## What Changes

### 1. The notice's preamble (`renderNotices` in `web/scripts/third-party-notices.ts`)

It said "This product bundles the third-party packages listed below" and
published the owner's election for every dual-licensed package. Both were
more than true. It now says:

- the list is **the production install tree this web application is built
  from** (the `dependencies` closure of `web/package.json`, as installed:
  282 package versions, as the build reports);
- **not every one reaches a built asset** — `elkjs`, installed through
  `mermaid`, reaches none (as measured on 2026-12-16: zero `elkjs`, `ELK`,
  `MermaidPreview` hits under `web/dist/assets`; the one `mermaid` token is
  the library's CSS class name; 8.25 MB of elkjs sit in `node_modules`);
- **the bundler's own runtime helpers (Vite, MIT) are bundled without being
  listed** (measured: the modulepreload polyfill in `index-D2HI7XE_.js`,
  `__vite__mapDeps` in five chunks; `vite` is a devDependency, so
  `pnpm licenses list --prod` never lists it);
- **`elkjs`, the one package the owner admitted under a dual licence, is used
  unmodified under the Eclipse Public License 2.0** (the ruling of
  2026-12-16) — THAT package, never every dual-licensed one (the tree's other
  choice-id, `dompurify` under `(MPL-2.0 OR Apache-2.0)`, has no GPL arm and
  no ruling).

Nine rendered lines of 80 columns or fewer. The pins the brief names stay
true without moving: `elkjs`, `Eclipse Public License` (the preamble) and
`EPL-2.0 OR GPL-3.0-or-later` (the package's own entry) for the Go pin
`TestUIThirdPartyNotices`; `never hand-written` (the generated-by line,
untouched) for both. ONE pin moves with its string in this same commit, and
is named: `web/tests/thirdPartyNotices.spec.ts` pinned the old sentence
(`uses it under its non-GPL arm: elkjs under the Eclipse Public License 2.0`);
it now pins the four new statements and refuses both old ones.

### 2. `DEVELOPMENT.md`'s notice paragraph and the licence gate's reason (`PKG_EXCEPTIONS` in `just _sec-licenses`)

Both implied elkjs ships in the bundle. Both now say: installed through
`mermaid`, reaching no built asset as measured (the grep, the CSS-class
token, the bytes in `node_modules`), the notice naming it regardless — so the
day a library build emits the mermaid chunk, the obligation is already met.
The doc adds the converse gap (Vite's helpers) and "re-measure both facts at
a dependency change". The reason still carries what the security spec's
letter requires of it: the ruling, the arm, the unmodified use, the shipped
notice.

### 3. Seven call-site comments in `web/tests/journey/` (the brief says five)

The brief: "FIVE CALL SITES … grep the usages of `isDesignedAbort` and the
comments near them". That grep finds **seven**: the confirmation's five
(`nav`, `listsMobile`, `audit-cells`, `mobileDefectsComments` ×2 — "the
events stream's designed client-close exempt") and two more of the same class
beside their own `isDesignedAbort` call, which the confirmation did not
count: `attachmentBack` ("the events stream's designed client-close abort")
and `settings-filter-group-membership` ("except the events stream's designed
client-close"). Leaving two would fail the lane law a surface's new grammar
reaches every journey. All seven now read true to the law by failure kind —
every cancellation (`isDesignedAbort`) exempt, the rest counted.

### 4. The history clause — see "Spec deltas", span 1

### 5. `DEVELOPMENT.md`'s CodeQL paragraph

"are recorded for owner UI dismissal as **False positive** after merge to
`main`" is past tense now: "were dismissed by the owner in the Code scanning
UI as **False positive** on 2026-12-16 (alerts 48–53)". Read from GitHub by
this lane (`gh api …/code-scanning/alerts?state=dismissed`): six
`go/request-forgery` alerts, #48–#53, dismissed by `TBxy`, reason "false
positive", 2026-12-16 02:35Z, all six lines inside the six functions the
paragraph names; zero open.

### 6. One positive control for the guard (`web/tests/journey/fetchGuard.e2e.ts`)

Risk 3: the guard is blind to an app-side wrongful abort, and nothing pinned
the exemption itself — the two existing controls stage `ERR_CONNECTION_REFUSED`
and `ERR_FAILED`, so a guard that exempted nothing stayed green. A third
cell, beside them:

- stages `net::ERR_ABORTED` on an API URL (`route.abort('aborted')` on
  `**/api/v1/me/nav-badges*`, the request the `ERR_FAILED` control uses);
- **the witness**: a second `requestfailed` listener proves the staged request
  really failed and the harness really reported it, as exactly
  `net::ERR_ABORTED` — an empty list proves nothing on its own;
- **THE POSITIVE LINE**: the guard's live list does not name it;
- **THE NEGATIVE LINE**: the exemption is exact — the same text with a
  suffix, or behind one, given to the collector (`collectFetchFailures`
  through a captured listener; no route can stage a custom error text, the
  error text being Chromium's), is counted.

## The pins and the mutants (each red, then restored)

| Pin | Red by |
| --- | --- |
| the preamble's install-tree sentence (`thirdPartyNotices.spec.ts`) | N1: "bundles the third-party packages" restored |
| the one-admitted-package sentence, both old sentences refused | N2: the every-dual-licence election restored |
| "elkjs, installed through mermaid, reaches none" | N3: the clause dropped |
| "the bundler's own runtime helpers (Vite, MIT) are bundled without being listed" | N4: the clause dropped |
| the Go pin's four strings (`TestUIThirdPartyNotices`) | unchanged; green on the built notice (the gate, not a mutant) |
| the gate's reason (`just _sec-licenses`) | unchanged keying; rc 0 with the new reason (the gate) |
| the positive line (the guard's list free of the cancelled request) | M-A: `isDesignedAbort` returns `false` (the exemption removed) — the two older controls stay GREEN under M-A: the gap, shown |
| the negative line (a suffixed text counted) | M-B: the exemption widened to a prefix (`startsWith('net::ERR_ABORTED')`) — the two older controls stay green under M-B |

## What the brief was silent on, and this lane's decision (for the review)

- **Seven comments, not five** (item 3): fixed and named here, the same class
  and the same replacement; the master's pathspec carries the two files.
- **The assembler's accounting** (item 4): a replacement cannot be a pure
  addition; "0 lost words" is therefore measured after the one declared
  replacement, which the gate line counts and prints verbatim.
- **The exactness line through a captured listener**: Playwright's
  `route.abort` takes a fixed error code and Chromium owns the text, so no
  live stage can produce `net::ERR_ABORTED` plus a suffix; the collector is
  read through its own `requestfailed` listener instead, in the same cell.
- **The preamble's "as measured on 2026-12-16" is a dated static sentence**,
  not a build-time measurement: making the generator measure reachability is
  build code, its own change (A13's class is text). The doc names the
  re-measure.

## Returned to the queue (named, never dropped)

- Risk 4 (phantom page views and duplicate listing GETs on the cured
  sequence; `router.afterEach`): product code, not a micro item — the
  master's queue, as the confirmation filed it.
- Risk 1 (the gate's exception keyed on the name only) and risk 2 (the banner
  added after hashing, `closeBundle`): queued by the confirmation already;
  untouched here.
- D1 and D2 (the PR bodies of #14 and #15): GitHub text, no tree file — the
  master's edit.
