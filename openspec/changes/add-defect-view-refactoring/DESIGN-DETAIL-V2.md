# DESIGN-DETAIL-V2: one defect view, report anatomy, a real Signature surface

Register: product. Laws: DESIGN.md, PRODUCT.md, impeccable, allure-parity (report surfaces). Ratified grammar kept: DESIGN-REDESIGN.md A1 to A9 (report anatomy, two-line rows, the chip row, Closes when, the read-only stepper plus action bar), OWNER RULING 2 (U1 to U3).

## 0. The honest answer to ask 1: what exists today

| Promised | State in code | Gap the owner sees |
|---|---|---|
| Tabbed defect detail (R3/D2) | `DefectDetail.vue:166-173` has the tabs Overview · Runs · Cases · Pattern · Activity. `tasks.md` R3 is **unticked**, so the work is unreviewed | Shown only for **defect** rows. Queue rows render `QueueDetail.vue` and mute rows render `MuteDetail.vue`: two flat, untabbed anatomies (ask 2) |
| Full view like tests | The detail lives only in the registry's right pane (`DefectsView.vue:1042-1152`, about 45% wide). The run report offers **Full size** and **Open external** (`TestRunReportView.vue:2767-2790`); the defect pane has neither | No way to give one defect the screen (ask 1) |
| Tabs the owner names | Runs / Cases / Pattern exist. **Issues has no UI** (`add-defect-issues` task 3 is open; the API is live at `GET/POST/DELETE /defects/{id}/issues` and `GET /defects/{id}/issue-draft`). **Signature** is a 480px `NPopover` (`SignaturePopover.vue:56-62`) | Issues missing; Signature not first-class |
| Signature readable | The popover is capped at `max-width: 480px` and holds `<pre>` blocks. The Overview fingerprint is a `<code>` chip whose full value lives only in `title=` (`OverviewTab.vue:589-593`) | Clipped tooltip and clipped popover (ask 3) |
| Root-cause signature | Specced in `add-triage-fingerprint-scope` §3 (all tasks unticked). No `rootCause` exists in `web/` | Nothing to show yet |

**Verdict: not done.** The tabbed detail exists for one row kind, in one width, without Issues or a Signature surface.

## 1. The law: ONE view, two widths

**The defect view** (working name `DefectView`, grown from `DefectDetail.vue`) is the only detail surface for every registry row kind and every entry point. It renders a **subject**, which is one of:

- a **defect**
- a **suggestion** (a defect not born yet)
- a **mute**

Each kind gets the same header grammar, the same strip slot, the same tab bar and the same tab bodies. Kinds differ only in the primary verb, the stepper's lit step, and which tabs are disabled (§4).

It renders in **two widths of the same component**, never two components:

| Width | When | What the screen holds |
|---|---|---|
| **Pane** | Default for every open | The registry's split: list on the left, the view on the right (A1, unchanged) |
| **Full** | `Full size` button, `Shift+F`, or `?full=1` | The list pane hides. The view takes the whole content area; the app shell stays. The pager (`n / total`, ←/→, ↑/↓ buttons) still walks the **filtered registry**, so full width is a triage mode, not a dead end |
| Standalone | `Open standalone` button | `?nav=0&full=1`: bare, chrome-free, shareable. This mirrors `report-external` and needs App.vue's embed rule extended to `defect-detail` |

### Why this mirrors the test view

- **Handoff.** In the test-run report, a test opens in the right pane of a list|detail split (`#rid`). Its right bar then offers Full size and Open external. The defect registry plays the role of the report and a defect plays the role of a test. So the open lands in the pane, and the right bar carries the same buttons with the same icons (`fullscreen`, `external`), titles and order: pager · sep · Full size · Open standalone · Close.
- **One deliberate deviation.** The report's Full size is an `NModal`. The defect's is an in-place expand, carried as route state `?full=1` written with replace. Reasons:
  1. The detail holds T2 consequence strips, the always-on pattern editor, a 6 s T1 undo toast and the issue composer, which is itself a dialog. A modal would stack a dialog over a modal and trap the undo toast's focus.
  2. "Modal as first thought" is a DESIGN.md ban.
  3. `?full=1` deep-links, survives a reload and works with Back.

  Owner decision Q1.

### Width behaviour

- Container queries on the view root, not viewport media.
- At **≥ 1100px** container width, the Overview goes two-column: the failure on the left, a 320px facts rail on the right.
- Below that it is one column.
- The tab bar never wraps. Overflow scrolls horizontally (today's `.tabs`), with a fade mask at the clipped edge.

### Motion (impeccable, reduced-motion respected)

- **Entering full width:** the list pane fades out (opacity 120ms, ease-out-quart). The grid column change itself is instant: layout is never animated.
- **Exiting full width:** the reverse, and the selected row scrolls into view.
- **Tab switch:** tab-body opacity 120ms.
- **Kind change** (a suggestion confirmed into a defect, §5): the header glyph crossfades 200ms and the stepper's Known chip fills over 200ms. This is the one moment that explains "the queue item became this defect".
- **Reduced motion:** all of the above are instant.

### Esc ladder

Esc closes the first open thing in this order:

1. an open strip or popover
2. full width (back to the split, the same defect still open)
3. the detail (back to the overview)

## 2. Anatomy (both widths)

```
┌ right bar ───────────────────────────────── 3 / 41  ↑ ↓ │ ⤢ ↗ ✕ ┐
│ [glyph Known] Title of the defect (inline rename, r)               │
│ 37× across 12 test runs · 4 test cases · first 6 d · last 2 h ·    │
│ product-defect · 1 of 3 green runs                                 │  facts line (A5 hint)
│ ( New )─( Known● )─( Fixed )─( Verified )   ( Invalid )            │  read-only stepper (A4)
│ [Mark fixed]  Change state ▾  Mute test cases…  Create issue ▾     │
│ Compare occurrences →  ⋯                                           │  action bar (A4)
├ strip slot: T2 ConsequenceStrips · mute strip · merge strip ───────┤
│ Overview  Test runs 12  Test cases 4  Issues 2  Signature  Activity 9 │
├────────────────────────────────────────────────────────────────────┤
│ tab body (scrolls itself; the page never scrolls)                  │
└────────────────────────────────────────────────────────────────────┘
```

- **Glyph:** the `DefectStatusGlyph` set from U1: icon, color and label together, never color alone.
- **Title:** `h1` (`--tor-text-xl`) at full width, `h2` (`--tor-text-lg`) in the pane. A wrapped title is never truncated; long titles wrap to 3 lines at most, with the full text available via rename.
- **Facts line:** `--color-text-secondary` (AA), `tor-nums`. Every number in it is a link to the tab it counts.
- **Stepper:** stays the read-only progress indicator (A4).
- **Action bar:** stays the one place to act, with the same intents into the same T1/T2 handlers. New entries:
  - **Create issue ▾** (the tracker picker; `POST /defects/{id}/issues/create`)
  - **Copy issue text…** in the ⋯ menu, which opens the composer dialog. The owner asked for a dialog there, so it is a legitimate dialog.
- **Strip slot:** one slot directly under the action bar. Every T2 strip of every kind renders here (defect transitions, suggestion confirm/merge/dismiss, root-cause merge, mute). Only one strip at a time: a second arm replaces the first. The slot is how queue rows "keep their tier strip" (§4).

## 3. The tab set (final)

**Overview · Test runs · Test cases · Issues · Signature · Activity**

| Tab | Owner's name | Feeds | Content | Rationale |
|---|---|---|---|---|
| **Overview** (default) | Overview | `GET /defects/{id}`, `/occurrences?limit=1` asc+desc, `/timeline` | §3.1 | The ratified A3 Overview, restated |
| **Test runs (n)** | Test Runs | `GET /defects/{id}/occurrences` (keyset, `runTotal`) | Today's `RunsTab` (A7): grouped by test run, "3 of 412 failed with this defect", child rows to the result, `bodyDiffers` changed tag | Renamed from "Runs" for the vocabulary law and the owner's word |
| **Test cases (k)** | Test Cases | `GET /defects/{id}/case-runs` (the D4 feed) plus `links` | `CaseRunGroups` embedded (cases × last N test runs, match tags, worst-status icon). Each group header also carries Link/Unlink and the mute badge (today's `CasesTab`). Footer: "Open full compare →" (`defect-compare`) | Cases-by-runs answers "which test cases, and how did they do around the failure". Test runs is the same data on the other axis, matching D4's planned Group by Case or Run |
| **Issues (i)** | Issues | `GET/POST/DELETE /defects/{id}/issues`, `/issue-draft` | §3.3 | Builds `add-defect-issues` task 3. It moves from "a section on Overview" to a tab, and Overview keeps a one-line summary |
| **Signature** | "Maybe Signature details" | the defect's `signature`, `matchSource`, `patternOverride`, plus the new `rootCause` and a sibling lookup | §3.2 (the answer to ask 3). Absorbs today's **Pattern** tab: the always-on editor sits below the signature it edits | What the defect matches on and how to change it belong together; the editor's fields start from these lines |
| **Activity (a)** | (not named) | `GET /defects/{id}/activity` | Today's `ActivityTab` | Kept: the triage log is the audit trail |

Rules kept from A3 / ComposedResultDetail:

- Empty tabs are disabled, but stay visible with a `title` that says why.
- Counts use the web-components `Counter`.
- `?tab=` is written with replace, and `overview` is never written.
- The tab is **kept across selection** (the triager law). It also persists across kinds: when the new subject lacks the tab, the view falls back to Overview and remembers the preferred tab, so walking back to a defect restores it.
- Keys: the existing a/f/v/i/m/e/r keep working. New: `s` opens Signature; `e` now opens Signature with the editor focused; `Shift+F` toggles full width.

### 3.1 Overview tab (the ratified overview, restated as the tab)

The two-column layout applies at ≥ 1100px container width; single column it reads top to bottom: main, then rail.

**Main column**

1. **Latest failure**
   - The newest occurrence's result document, rendered by the report's own `TracebackView` (Allure reuse, A3).
   - Header line: "Last found `test_login_fails` in `RUN-K2P9QX4` · #31 · 2 h ago". The case name links to the result (`resultReportPath`, the `#rid` hash plus `from=`); the RUN- id links to the test run (A6).
2. **Timeline strip:** the compact per-test-run strip (§2.4): red bar = this defect hit, green dot = a linked test case passed. Each tick links to its test run.

**Facts rail**

1. **Created from / Last found** (A6, the sentence form).
2. **Closes when:** the A5 sentence ("Closes after **3 green runs in a row** of its test cases. Project default.") plus the Edit popover.
3. **Signature:** the first message line in mono (wrapping, never ellipsized), then "Matching on: top anchor (project default)", then a link "Open signature →" to the Signature tab. This replaces the clipped fingerprint chip; the hash itself lives on the Signature tab, fully visible.
4. **Issues:** tracker-glyph chips (title plus ref), or "No linked issues. Link or create one →" (to the Issues tab).
5. **Mutes:** "2 test cases muted until fixed" (links to Test cases).

Copy and layout rules:

- Section labels keep today's small-caps `ov-h` style.
- No cards: sections are separated by space and one subtle rule (the "most content needs no container" law).

### 3.2 Signature tab (ask 3): tab, not dialog

**Decision: a tab.** Justification:

1. The content is long: multi-line traces, two trace windows, regexes, the fingerprint inputs and a sibling list. A dialog clips exactly the way the popover does today, just at a larger size.
2. It deep-links (`?tab=signature`). Triagers paste it into tracker issues and chats, and the composer can link to it.
3. It holds actions (fast merge, the pattern editor's save). Their T2 strips must live in place, and stacking a dialog with its own strips is the modal-first ban.
4. The pattern editor needs the signature in view while you type; a tab gives that side by side (full width) or stacked (pane).
5. It is the same for suggestions, so ask 2 holds on this surface too.

`SignaturePopover.vue` retires. Every "signature" chip (registry row, Overview rail) becomes a link to this tab.

**Anatomy, top to bottom:**

**A. Matching on** (one sentence, the precedence law in plain words)

- Computed: "Matches on its **computed fingerprint**: status, the first message line, and the **top** 3 trace frames. Anchor: top (project default)."
- Overridden: "Matches on a **pattern override** by tobias, 3 d ago. Overrides match first; the computed fingerprint below is unclaimed."
- `auto` anchor: "Anchor: auto (broken, so bottom)", with the resolution spelled out for this defect's status.

**B. The signature lines** (a mono block, line-numbered gutter, `--tor-text-sm`, wrapping with `overflow-wrap: anywhere`, never clipped)

```
status   broken
message  connectionerror: host <hex> refused after <n> retries

ENTRY WINDOW · top 3 frames                        [matching key]
  1  tests/conquest/test_sync.py:41 test_sync_eleven
  2  fixtures/conquest.py:88 conquest_client
  3  lib/sync/client.py:120 SyncClient.open
       ⋯ 6 frames between (in the raw trace below)
ROOT-CAUSE WINDOW · bottom 3 frames                [info only]
  1  lib/net/pool.py:301 Pool.acquire
  2  lib/net/conn.py:77 Conn.connect
  3  lib/net/conn.py:52 _raise_refused
```

- **Both anchors are always shown.** The window the effective anchor selects carries the **[matching key]** tag; the other carries **[info only]**. Each tag is text plus a glyph (key / info), never color alone.
- When the knob says bottom, the tags swap and the windows keep their positions, so the eye learns one layout.
- Copy for the root-cause label (replaces the in-flight proposal's line, which contains an em-dash): "Root-cause window (the raise chain, bottom-anchored): info only, not the matching key."
- **"⋯ N frames between":** shown only when computable from the raw sample. Otherwise omitted, never guessed.
- **Hover/focus link:** hovering or focusing a window line highlights its raw line in block D (opacity tint, 120ms). This is the one interaction that teaches normalization.

**C. Fingerprint inputs** (a definition list: every input of the hash, nothing hidden)

| Input | Value shown |
|---|---|
| Formula | "v2: status + message + trace window (test case not included)", or "v1: test case scoped". Plane: "global" or "project override" |
| Status | `broken` |
| Message lines | `1` (M) |
| Trace frames | `3` (N), deduped surviving frames, vendor frames excluded |
| Anchor | `top` / `bottom` / `auto (broken → bottom)`, plus the plane |
| Normalization | the token legend: `<n>` `<uuid>` `<ts>` `<hex>` `<dur>` |
| Fingerprint | the full hash in mono, wrapped, with a **Copy** button. Never ellipsized and never a tooltip |
| Generated regexes | message and trace, mono, each with Copy |

- A footer note links to the knobs: "Change the anchor or test case scoping in Project settings › Triage. A change needs `testorama admin fingerprint-recompute`."
- The link is shown to maintainers only.

**D. Raw sample:** the sample (or latest) message plus trace via `TracebackView`, collapsed to 12 lines with "Show all".

**E. Same root cause: the fast-merge surface** (defects and suggestions)

- **Heading:** "Same root cause (3)".
- **Explanation line:** "These failures share the root-cause window but differ in the entry window or message, so they matched as separate defects."
- **Rows** (two-line registry grammar):
  - line 1: glyph, title, state
  - line 2: `N× · K test cases`, then the **first differing line** as a diff mark (`--tor-diff-*`, golden amber: a data mark, not a status), e.g. "entry frame 2 differs: fixtures/orthanc.py:91". This is the planned "why didn't these merge" view in its smallest honest form.
- **Row verb:** **Merge here**, one button per row. It opens the bulk-merge survivor strip (`add-triage-fingerprint-scope` §5) in the strip slot with **this** defect preselected as survivor. It is T2, consequence first: "Merge 'X' into 'this'. X stops matching; its 14 occurrences attach here." Checkboxes allow **Merge selected here**. Suggestion rows in the list get **Attach here**.
- **When the subject is a suggestion:** the list shows defects sharing its root cause, each with **Merge into this defect** (confirm as merge into that defect).
- **Backend need**, new and listed as Q6:
  - `signature.rootCause` stored (spec §3)
  - a `root_cause_key` hash column plus index
  - `GET /defects/{id}/root-cause-siblings` (and the suggestion twin)
  - confirming a suggestion into an arbitrary defect
- **Until those land,** section E renders "Root-cause matching arrives with the fingerprint round." (honest, no fake list).

**F. Pattern override** (today's `PatternTab` + `PatternEditor`, A8/A9 unchanged)

- The always-on editor with the in-house highlighter, the browser preview plus "Check on server", the save-gated server preview, the result strip, the evaluation note and the split pin strip (R7).
- It sits below the signature it edits. "Generalize selection" also works on a selection inside block B.
- **Merge…** (the pairwise picker) stays reachable from ⋯ and from `m`, routing here.

**Section order rationale:** Read first (A to D), then compare (E), then change (F). That follows the triager's real sequence: understand the shape, see its neighbors, and only then edit.

### 3.3 Issues tab

- **List:** one row per issue:
  - the tracker glyph (allureIcons brand marks: github / gitlab, Lucide `link` for custom)
  - `issueRef` plus title
  - source (manual / created)
  - state when known
  - `addedBy · when`
  - open-in-new and Remove (T1, 6 s undo)
- **Add bar:** a "Paste an issue URL" field (GitHub/GitLab parse to a ref; anything else is custom), **Create issue ▾** (tracker picker; on 409 it shows the config guidance inline in the strip slot), and **Copy issue text…** (the composer dialog from `add-defect-issues` §3).
- **Empty state** (teaches; one teal action): "No issues linked. Paste a URL, or create one in GitHub." The tracker name comes from the configured plane.

## 4. One view, three kinds (ask 2)

| | Defect | Suggestion (queue row) | Mute |
|---|---|---|---|
| Glyph | state glyph | `clock` violet "Queue" | `bell-off` gray "Muted" |
| Title | defect title | the sample message's first line (never clipped) | the test case name |
| Facts line | A5 facts | `N× · first 3 d · last 2 h · category` plus the **confidence chip**: "Fingerprint match: new defect" or "Message match: merge candidate for 'Title' (medium)" (links to that defect) | "Manual mute" or "Driven by 'Title' (lifts when it closes)" · `by · when · expires` |
| Stepper | five states, current filled | a leading **Queue** step lit, the five states dimmed: confirming creates it as Known | none (a mute has no lifecycle); the law sentence instead |
| Primary verb | `primaryIntent` (Mark fixed…) | **Confirm** / **Merge** / **Verify** (`queueVerb`), plus **Dismiss** | **Demute** |
| Strip slot | verify-skip / reopen / invalidate / mute / merge | **confirm-as-new / merge / dismiss (+ note)**: QueueDetail's tier logic verbatim (T0 for a single occurrence, T2 otherwise) | none (T0 with optimistic rollback, as today) |
| Overview | §3.1 | sample failure (TracebackView over the sample), first/last seen, the candidate-defect card (merge tier), "Confirming creates…" consequence preview, signature summary | reason, the mute law sentence (MuteDetail copy), the test case link, the driving defect link |
| Test runs | grouped occurrences | its affected results grouped by test run (today the case's last 8 results). **Backend need:** suggestion occurrences (Q7) | the test case's recent results, muted failures tagged "muted" |
| Test cases | CaseRunGroups + link/unlink | its test case(s) as one CaseRunGroups group | disabled ("The test case is this mute's subject") |
| Issues | full | disabled: "Issues attach to defects. Confirm first." (Q5) | disabled; a driven mute shows "See 'Title'" |
| Signature | full | full (variant: no override section F; section E shows defects it could merge into) | disabled |
| Activity | full | disabled until a suggestion event feed exists (Q8) | disabled (Q8) |

The same component renders all three columns. `QueueDetail.vue` and `MuteDetail.vue` retire; their logic moves, it is not rewritten:

- QueueDetail's verbs, strips and copy become the suggestion branch of the header and strip slot.
- QueueDetail's affected-results feed becomes the suggestion Test runs body.
- MuteDetail's copy becomes the mute Overview body.

## 5. Interaction map: every entry point to the one view

| Entry | Today | New |
|---|---|---|
| Registry defect row click / Enter | `openDefect`, DefectDetail in pane | Same route, **the view** in pane (push from nothing, replace inside) |
| Registry queue row click | `?s=`, QueueDetail | `?s=`, **the view** (suggestion kind) |
| Registry mute row click | `?m=`, MuteDetail | `?m=`, **the view** (mute kind) |
| Row-level Confirm (tiered) | opens QueueDetail with the strip armed | opens the view with the strip armed in the strip slot |
| **Queue confirm (create)** | toast "Defect created. Open" | **The view transforms in place**: `?s=` is replaced by `/defects/:id` (replace), the header crossfades Queue to Known, the tab is kept. Toast: "Defect 'X' created. 14 failures attached." with Undo where the tier allows, no Open (already open). Q9 |
| Queue confirm (merge tier) | toast "Attached. Broaden pattern" | the view replaces to the **candidate defect**, Test runs tab, the new occurrence marked. The toast's "Broaden pattern" opens Signature › editor with the prefill |
| Overview pane: latest defects / stat strip | `openDefect` / table | unchanged (`openDefect`) |
| Deep link `/defects/:id[?tab][&full=1]` | DefectDetail in pane | the view, width per `?full`; without `?full` the session's last width (Q2) |
| `defect-compare` back link | defect-detail | defect-detail, `?tab=testcases` (the axis it came from) |
| Run report / result detail / case detail defect chip | defect-detail | unchanged route, so the same view |
| Composer "links to this instance" in a filed issue | (n/a) | `/defects/:id?full=1` (a reader from a tracker came for one defect) |
| Full size ⤢ / `Shift+F` | (n/a) | `?full=1` replace; Esc exits |
| Open standalone ↗ | (n/a) | `?nav=0&full=1` (bare) |

URL law (useDefectsRoute):

- `full` joins `tab`. Both are written with replace, both survive selection changes, and both drop on close.
- `?s=`, `?m=` and `/defects/:id` stay the three selection channels, so kind stays URL-addressable.

## 6. Copy laws (enforced per string)

- **No em dashes, and no `--`.** This applies to UI copy, titles, aria-labels and toasts. It also fixes the in-flight root-cause label (§3.2 B).
- **Vocabulary:**
  - test run / test case in UI prose (`testrun` / `testcase` in identifiers)
  - "Runs" becomes **Test runs**; "Cases" becomes **Test cases**; "Mute cases…" becomes **Mute test cases…**
  - the banned vocabulary gate (AGENTS.md hard rule 1) stays at 0
- **Status is never color alone:** glyph plus label on every state, kind, tag ([matching key] / [info only] / match / changed / muted) and tier chip.
- **Consequence first:** every T2 strip states what moves before its verb (the house pattern). Verbs are specific ("Merge here", "Create defect"), never "OK".
- **No value is readable only in a tooltip.** Hashes, ids, titles and messages wrap or offer Copy. `title=` duplicates; it never replaces. (This is the root cause of ask 3, made a law.)
- **Empty and disabled states say why and what to do,** in one sentence.

## 7. Component fate (for the lanes)

| Today | Fate |
|---|---|
| `DefectDetail.vue` | becomes the view root: subject union (`defect` / `suggestion` / `mute`), width prop, tab registry |
| `DefectHeader.vue` | gains the kind branches (glyph, facts, stepper lead step, verbs) and the right-bar Full size / Standalone buttons. The right bar itself moves from `DefectsView` into the view, so the standalone width has it too |
| `QueueDetail.vue`, `MuteDetail.vue` | retired (logic moved, §4) |
| `SignaturePopover.vue` | retired (becomes `tabs/SignatureTab.vue` sections A to E) |
| `tabs/PatternTab.vue` | becomes Signature section F |
| `tabs/CasesTab.vue` + `compare/CaseRunGroups.vue` | Test cases tab (CaseRunGroups embedded, link actions on group rows) |
| `tabs/RunsTab.vue` | Test runs tab (renamed) + the suggestion/mute feeds |
| new `tabs/IssuesTab.vue` + composer dialog | `add-defect-issues` task 3 |
| `DefectsView.vue` | `full` layout state (one column, list hidden), the Esc ladder, the in-place confirm transform |
| `useDefectsRoute.ts` | `full` key |
| `App.vue` | the embed rule extended to `defect-detail` with `nav=0` |

Backend asks (one zone owner):

1. `rootCause` stored plus a `root_cause_key` index
2. `GET /defects/{id}/root-cause-siblings` and the suggestion twin
3. confirming a suggestion into an arbitrary defect
4. `GET /triage/queue/{id}/occurrences`
5. optionally, a suggestion/mute activity feed

## 8. Open questions for the owner (undecided = listed, never guessed)

| # | Question | Recommendation |
|---|---|---|
| Q1 | Full size: an in-place expand (`?full=1`, list hidden, shell kept), or the report's exact centered **modal**? | In-place: strips, editor, undo toast and composer dialog all need a non-modal host; it also deep-links |
| Q2 | Where do outside entries (deep links, chips in runs/test cases) land: the pane, or always full? | The pane by default, with full width sticky for the session; tracker-issue links carry `?full=1` |
| Q3 | Merge the Pattern tab into Signature (6 tabs), or keep Pattern separate (7 tabs)? | Merge: read, compare, then change on one surface |
| Q4 | Mutes in the unified view with a reduced tab set, or a driven mute jumps to its defect's Test cases tab? | Reduced tab set, so every row opens the same view (ask 2) |
| Q5 | Can a suggestion carry issue links that transfer on confirm? | No: Issues is disabled until confirmed (defects own issues) |
| Q6 | Fast merge on root cause needs a backend lane (stored root-cause key, sibling endpoint, confirm-into-any-defect). Accept it in `add-triage-fingerprint-scope`, or defer section E? | Accept: it is the payoff of the bottom anchor; section E degrades honestly until it lands |
| Q7 | The suggestion's Test runs: a new per-suggestion occurrences endpoint, or the test case history with match marks? | The new endpoint; with `case_scoped` off a suggestion spans test cases |
| Q8 | Activity for suggestions and mutes: a new event feed, or disabled? | Disabled now; a feed later |
| Q9 | On confirm, does the open view transform into the new defect in place (no Open toast)? | Yes: it is the clearest single answer to ask 2 |
| Q10 | The tab name "Signature" vs "Matching"? | Signature (the owner's word, and the term in docs) |

## 9. Verification (for the implementing lanes, not this pass)

- Every row kind opens the same component: one `data-testid="defect-view"`, with `data-kind`.
- Tab ids are identical across kinds, and disabled tabs carry their reason.
- `?full=1` and `?tab=signature` survive a reload and Back. The Esc ladder holds. Pager ←/→ works at full width.
- The Signature tab at a 280px pane width shows no horizontal scroll and no clipped value. Both windows are tagged, and a hover line highlights its raw line.
- Queue confirm turns the open suggestion into the defect in place, the URL is replaced, and the tab is kept.
- A string lint finds no em dashes in the new copy, and the AGENTS.md rule-1 vocabulary gate stays at 0.
- Light and dark screenshots at 1280 and 1600, pane and full, for each kind, go to a vision critic. An Allure-parity pair applies only to the TracebackView reuse and the right-bar button parity with the report.

