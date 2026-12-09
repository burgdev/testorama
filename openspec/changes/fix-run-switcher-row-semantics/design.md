# Design: fix-run-switcher-row-semantics

Basis: the master's brief of 2026-12-09 and the ledger at `0a42b5f9` ("the
three findings are a NEW CHANGE, not a fix round on an approved one"),
against HEAD `0a42b5f9`. THE RECORD: the opus UI review of
`fix-run-switcher-popover-390`
(`_work/briefs/ui-review-fix-run-switcher-popover-390.opus.md`: checks 2a
and 3b, findings U1 to U3, notes N1 and N2) and its log
(`~/.tmp-ci/rsp-uitmp/probe.log`: the axe lines, `nRows: 1`,
`afterScroll`). THE CODE: `RunSwitcher.vue` (the `TorPopover` mount, the
option `li`, `.rs-when`, `.rs-opt.active`, the marks); `TorPopover.vue`
(`kind`'s three uses); the L21 scanner (`web/tests/designLaw/scan.ts`:
`L21`, `CONDITIONAL`, `templateClassesUnderFill`); `App.vue` (the
per-pane scroll law; the trail's switcher); `brand.css` (every number
below recomputed with the gate's own math). THE LAWS: design-system ("The
popover keyboard contract"; L21, in "The ratchet's known lists are empty
and the audit-cluster-2 debt is closed"; "Grouping levels are one
primitive"); `web-ui-shell`'s nav badge requirement (the other WCAG 2.5.3
fix); the journey-battery's "A journey waits on a stable fact". THE
PINS: `statusContrast.spec.ts` (`LIVE_WORD_SITES`, `measureLiveWord`,
`compositeControlHover`, the P1 count and the P2 laws);
`reportV3RunSwitcher.spec.ts` (`mountSwitcher`, its `aria-haspopup`
assertion); `torGroupByPicker.spec.ts` (the P4 unit shape);
`ds-runs-narrow.e2e.ts` (`scanPanel`, `AXE_GATED`); `helpers.ts`
(`assertPanelInsideGutter`); `run-switcher-popover-390.e2e.ts`
(`ensureRun`). The archived sibling READ FIRST: `fix-group-by-picker-a11y`
(design 3, the roles; the muted-on-fill and row-buttons scenarios).

THE MASTER'S WORDS, verbatim: "U1 (P1): on the switcher's ACTIVE row in
the dark theme the TIME text ("6m ago", `.rs-when`) reads 3.67:1, under
4.5: the row is still not fully AA in dark after the live word's fix;
THE FIX (the reviewer's): ONE RULE switching it to the secondary text
token: 4.57 dark and 6.37 light; a contrast pin per theme in the
contrast gate's walk (the live-word walk's shape: red before at 3.67 in
dark; green after; red with the rule dropped). U2 (P2): axe flags the
popover itself: it carries the LISTBOX role but contains the filter
field, the inner list and the scope button: the role belongs on the
INNER LIST". "U3 (P2): axe flags the ACTIVE OPTION: its accessible name
leaves out text the row shows: the option's name must equal its content
(the picker change's space-joined name law)." On the scroll step: "RULE
whether this change strengthens it (a seeded run with content at
390x520, as the reviewer did) or leaves it (queued)."

THE CUT. The predecessor `fix-run-switcher-popover-390` landed its code
at `3ba676a6` and is NOT archived at HEAD (its tasks 7.3 and 7.5 are
open): the main spec's "Run context in nav" still reads its five lines.
This change's ONE MODIFIED block is the requirement AS THE PREDECESSOR'S
OPEN DELTA LEAVES IT (its `specs/web-ui-reports/spec.md`: the block from
its header to its last scenario, copied byte for byte and diffed against
it) plus this change's two paragraphs and five scenarios. The
predecessor's archive lands first, or the block is re-cut at this
change's landing (tasks 7.2). No other block is touched: "A live word
reads the accent text pair" stays as that delta writes it (the time
text's home is ruled in 1); design-system is untouched (2).

## 1. U1: the first-seen row's other word, its home, and why the law never saw it

THE WORD. `.rs-when` paints `--color-text-muted` on every row (the
relative time, `relTime`, at `--tor-text-xs`: 13 px, 12 at the phone
tier, normal text). The row under the pointer or the keyboard cursor
(`.rs-opt.active`) paints `--color-control-bg-hover` over the panel's
`--color-bg-overlay`: the composite `#dfe3e3` light and `#465050` dark
(the predecessor's design 3; the review's `actComposite`). On it, by
the gate's own math on the bound hexes: muted reads 3.67 dark (3.674 on
the unrounded composite; 3.68 on the page's rounded one: the review's
two readings) and 4.74 light; the secondary tier reads 4.56 dark (4.57
on the page's composite, `#b8c2c1` on `#465050`) and 6.37 light
(`#46514f` on `#dfe3e3`). It is the pair the grouping picker already
closed: its scenario "A filled row's quiet text reads the secondary
tier" records "the dark active fill measured 3.68:1 under the muted
tier and 4.57:1 under the secondary one".

WHY L21 NEVER SAW IT. The muted-on-fill law is the design system's (L21;
the audit cluster 2 stepped thirteen such sites, the switcher's own
`.rs-search` among them). Its scanner treats `.rs-opt.active` as a fill
at rest (its `CONDITIONAL` line exempts the pseudo-classes `:hover` and
`:active`; `.active` is a class) but reaches a muted CHILD of that fill
through its template arm alone, and that arm maps an element to a fill
rule only when EVERY token of the rule's last compound sits on the
element's STATIC class attribute: the row's `active` arrives through
`:class="{ active: i === active, current: ... }"`, invisible to the arm
(its documented limit). So `rs-when` is never placed under the fill,
and no known list may hold it: the ratchet's lists are empty by law.
The measure is the contrast gate's instead (design 4).

THE RULE. `.rs-opt.active .rs-when { color: var(--color-text-secondary);
}` after `.rs-when`, with its comment: the higher specificity wins
whatever the order. ONE RULE, both themes: the law's step is not the
theme's to choose, and the light margin on the muted token (0.24) is
the thin one. UNLIKE THE LIVE WORD's, the light computed colour MOVES
(`rgb(89, 100, 99)` to `rgb(70, 81, 79)`): the light active row's time
text darkens a step, a visible change the UI review looks at (design
7). The plain rows keep the muted token (6.04 light, 6.35 dark on the
panel's overlay: AA at rest); the fill, the title, the chips and the
"this run" mark (already the secondary tier) and every token sheet are
untouched.

THE HOME, RULED: its own sentence in "Run context in nav". (1) The time
text is on every row, a live testrun's or a finished one's: it is not a
live word, and "A live word reads the accent text pair" is about the
live word's accent pair and the pulse token. (2) That requirement's
scenarios and source law enumerate "the three rules"; a time-text site
inside it would need carve-outs in its law and its count for no gain.
(3) The muted-on-fill law is applied at a site, and a site's home is
its component's own requirement, where the predecessor put the panel's
room. The PIN still sits in the contrast gate beside the live words,
through the same measurer: the gate's shape is shared; the behaviour's
home is not.

THE REST OF THE ROW: with the active row present in both themes the
review's axe flagged `.rs-when` alone for contrast (the title, the
status label, the chips and the marks the page could show pass); two
words of the same class that page could not show are in design 5.

## 2. U2: the panel's role is one prop's, and the prop moves three things

THE SHAPE ON THE TIP. `RunSwitcher` mounts `TorPopover` with
`kind="listbox"` and a `label` ("Test runs of this project", or
"Compare base candidates" on the compare page). The primitive puts
`kind` on the panel as its `role` and `label` as its `aria-label`
(`TorPopover.vue`: `:role="kind"`, `:aria-label="label"`). So
`.tor-pop[role=listbox]` owns, as its children: the search row (an
`input[role=combobox]` and a clear button), the state paragraphs
(`aria-busy`, one `role="alert"` holding a Retry button), the inner
`ul[role=listbox]` and the footer (the scope `button[aria-pressed]`,
the count, `TorLoadMore`). A listbox owns options and their groups
alone; everything else is an unallowed child: axe's
`aria-required-children`, critical, on `#tor-pop-v-2` and
`#tor-pop-v-1`, both themes (the review's 3b).

WHAT `kind` MOVES, read over the primitive: three things and no more.
(1) The panel's `role` (its `aria-label` is `label`'s at every kind).
(2) The trigger's `aria-haspopup` (`triggerProps`). (3) The keyboard
contract's K5 arm: `onTriggerKeydown` returns early for a `listbox`
("a picker's field keeps focus while its list is open") and intercepts
a Tab on the trigger of a `dialog` or a `menu` into the panel.

THE FIX: `kind="dialog"`, ONE ATTRIBUTE. The precedent is the grouping
picker, which mounts `kind="dialog"` over its filter, its list and its
footer with the listbox role on `ul#tgp-list[aria-label="Grouping
fields"]` (the archived `fix-group-by-picker-a11y`, design 3: "WHAT
STAYS. The `ul#tgp-list` listbox and its name"). The switcher's inner
list ALREADY carries `role="listbox"` and the same words as its
`aria-label`: nothing moves to it and no text is written.

THE NAMES STAY. The panel keeps its `label` (the primitive's required
prop; a dialog without a name is axe's `aria-dialog-name`) and the
list keeps its own: the dialog "Test runs of this project" holds the
combobox "Quick filter runs" and the listbox "Test runs of this
project". A shared name is permitted, and the words are the tip's own.
NOT TAKEN: the trigger's label as the dialog's name ("Switch to another
test run"): a copy change under the anatomy's copy law with no finding
behind it.

K5's CONSEQUENCE, NAMED. Before: a Tab on the trigger of the open panel
was left to the browser, focus left the trigger and K6 closed the
panel. After: the Tab is intercepted and focus lands on the quick
filter, the panel's first tabbable. The state is rare by construction:
every open moves focus into the panel (K2, and `watch(open)`'s own
focus of the filter), Shift+Tab from the filter closes back to the
trigger (K4), and a focus move onto the trigger is no leave (K6).
Reached (a browser's focus restoration, a hand put there), the reader
now enters the panel instead of dropping it. PINNED DIRECTLY in the
unit tier (design 4, pin 3), beside the engine's own pins per kind
(`TorPopover.spec.ts`: "Tab from the trigger of an open dialog enters
the panel's first control ... a listbox's Tab is left to the field").

NO DESIGN-SYSTEM BLOCK. U2 moves no law's text: the keyboard contract
holds for every kind as written, and Law L38 is the engine's room. What
the finding reveals is a MISSING sentence (no law says which kind a
panel holding more than options mounts), and a law is never born with
its violators unnamed: two other hosts mount `kind="listbox"` over a
filter field today (design 5). The sentence, landed with those hosts
made compliant, is the master's next call; its exact text is in design
5. The switcher's own rule lives in its own requirement.

## 3. U3: an option is named by its row

THE SHAPE ON THE TIP. Every option is an `li[role=option]` carrying
`:aria-label="`${runTitle(r)}, ${r.verdict || r.lifecycle}`"` ("L4
suite, passed"). The row shows more: the status word (`TorStatusLabel`:
a hidden dot and the word), the live word when the testrun is live
("live" beside its hidden dot), the title, the relative time, the
counters (`TorCounterBar`: a `role="img"` named by its summary, "Run
totals: 15 total, 12 passed, 3 failed", its chips printing figures with
the status names visually hidden), the label chips (`key:value`) and
the marks ("this run", "compare base · <policy>", "hidden"). WCAG 2.5.3
(Label in Name)
makes the visible text part of the accessible name; axe's
`label-content-name-mismatch` reads the visible text as one normalized
string and requires it inside the name, contiguous. "L4 suite, passed"
holds neither the time, nor the counts, nor the chips, nor the marks:
serious, on `#rs-…-opt-0`, both themes.

EVERY OPTION, NOT THE ACTIVE ONE ALONE. The review's page held one row
(`nRows: 1`), the current testrun's, which the open makes the active
one; the `aria-label` sits in the `v-for`. The finding is every
option's; the fix and the pins read every option, the active one's
included.

THE FIX: THE ATTRIBUTE LEAVES. An `option` is named from its contents
(ARIA: name from contents, author); with neither `aria-label` nor
`aria-labelledby` the engine's name IS the row's content. The archived
picker ruled the same ("one listbox whose options ARE the row buttons
(... named by its content ...)": its unit pin, "an option is named by
its content alone"; its journey read, "space-joined in Chromium"). The
side nav kept a name CONTAINING its visible text (`web-ui-shell`: "the
label, then the shown (capped) numbers exactly as the chip renders
them, then the words") because a link has words to add; an option has
nothing its row does not show.

THE NAME, as the engine computes it: the row's words in the row's
order, space-joined; the counters contribute their summary (the `img`'s
own name). Three things stay outside it by design and stay so: the dots
(`aria-hidden`), the counters' visually hidden status names
(presentational under the `img`) and the `title` tooltips (the whole
title, the absolute time: a tooltip is not visible text). THE PRICE is
the active descendant's announcement: the combobox names the option
under its cursor, and the name grows from "L4 suite, passed" to the
whole row. That is the law's price and the row's truth.

MEASURED BEFORE THIS SPEC on a synthetic page shaped like the rendered
row (Chromium 156 and the checkout's installed axe-core 4.14.1, read
only; the probe `~/.tmp-ci/rsw-spec-probe/probe.cjs`, `probe2.cjs`; no
repo code ran): the tip reproduces the review (the option named "L4
suite, passed"; `label-content-name-mismatch` serious on it;
`aria-required-children` critical on a `listbox` panel holding a
combobox, a listbox and a button); with the two fixes the panel's scan
at every rule reads zero and the name reads "passed live L4 suite 6m ago
Run totals: 15 total, 12 passed, 3 failed branch:main this run",
Playwright's role query finding it by that exact name. THE JOIN IS THE
LAYOUT's: Chromium separates the row's flex items with a space and glues
adjacent inline spans (measured without the rows' flex: "suite6m ago",
"branch:mainthis run"); the live word joins through its own leading
space. The implementer's before-read on the real component (tasks 1.3
and 1.4) is the record.

## 4. Pins and the mutants that red them

| # | Finding | Tier | The pin | Red (the mutant) |
|---|---|---|---|---|
| 1 | U1 | gate, `statusContrast.spec.ts`, the live-word walk's measurer (`measureLiveWord`: the reaching rule, the hover fill over the panel's overlay) | the active row's time text measured per theme: dark about 4.56 and light about 6.37 on the gate's unrounded composite, both at or above 4.5, never skipped | the rule dropped: dark 3.67 |
| 2 | U1 | gate, the source law (`ruleHas`) | `.rs-opt.active .rs-when` names `--color-text-secondary` by name; `.rs-when` still names the muted token (the plain rows keep it) | the muted token or a literal in the active rule: pin 1 reds (3.67, or no token to resolve) |
| 3 | U2 | unit, `reportV3RunSwitcher.spec.ts`, under `mountSwitcher` | after open: the panel's role `dialog` and its name; the trigger's `aria-haspopup` `dialog`; exactly ONE listbox under the panel (the inner list, its name, its id the filter's `aria-controls`); focus put on the trigger, a Tab intercepted and landed on the quick filter | `kind="listbox"` back: the role and `aria-haspopup` read `listbox`, two listboxes, the Tab not intercepted |
| 4 | U2 | journey, axe over `.tor-pop`, every impact level | `aria-required-children` zero (with `aria-allowed-role`, `nested-interactive`), both themes at 390 with touch: at open, with a filter matching nothing, with the scope toggled | `kind="listbox"` back: critical on `.tor-pop` |
| 5 | U3 | unit, the same file | every option carries neither `aria-label` nor `aria-labelledby`, and its parts read in the row's order (the picker's `parts` law) | the `aria-label` restored: red on the attribute |
| 6 | U3 | journey, Chromium's name and the scan of pin 4 | each option's accessible name (the role query, exact) equals the row's words space-joined, the active option's included; `label-content-name-mismatch` zero over the panel | the `aria-label` restored: no option is found by its row's words; the scan serious |
| 7 | U1 | the UI pairs (design 7) | the active row's time text's computed colour per theme; axe `color-contrast` zero on the dark open panel | none (evidence) |

A9: the mutants run on the shared caches and are logged, each restored.
A4: the mechanics are the implementer's; ten hazards to honour. (1)
The live-word walk's site list is read by two laws that are the live
words' own: P2 (a) demands the accent token of every site's `rule`, and
the P1 count reads sites by two. The time text joins as a sibling list
through the same measurer, or those two laws learn to read the live
words alone; never a carve that loosens P2 (a) for a live word. (2) On
the tip the measurer reads `.rs-when` for the active row and reds by
MEASUREMENT at 3.67 in dark, never by a skip; light is green at 4.74 on
the tip and moves to 6.37. (3) The closeness pins read 4.56 and 6.37 at
one decimal on the gate's unrounded composite (4.57 is the page's
8-bit one). (4) jsdom computes no accessible name: the unit reads
attributes and order; Chromium's join is the journey's. (5) In the
journey the expected name is built from the row's OWN parts (the
picker's `parts().join(' ')`), never hand-typed. (6) A journey-created
testrun is live at its creation (the server's own tests pin `lifecycle`
live), so the active row carries the live word; a row with a label chip
needs a run carrying a property (the demo seed's do): each cell states it.
(7) THE SCAN's HOME: `scanPanel` is local to `ds-runs-narrow.e2e.ts`,
which the picker body inset's lane (in implementation) owns and is
itself changing ("`scanPanel` taking its panel"): this change neither
imports nor edits that file; a sibling scan in the switcher's own
journey file, gated on `aria-required-children`,
`label-content-name-mismatch`, `aria-allowed-role`, `nested-interactive`
and `color-contrast`, every impact level, the incomplete contrast nodes
measured as that scan does. (8) The scan's cells assert `data-theme`
before they scan, as the standing cells do. (9) The popover body
teleports to `document.body` (`mountSwitcher` attaches there): the unit
queries globally. (10) THE EXACT-NAME PIN doubles as the guard that
the row's words never glue (design 3): a part moved into an inline run,
or a row that stops being a flex container, reds it.

## 5. Not taken (with the why), and found on the way

- **U1, `--color-text-primary` on the active row's time text.** It
  passes; it also ends the word's reading as the row's quiet one beside
  a primary title. The law's step is the secondary tier. Rejected.
- **U1, a dark-only rule; a brand.css step of the muted token.** The
  first leans on light's 0.24 margin where the law is
  theme-independent; the second moves every muted consumer (the muted
  hexes are the ruled R0-c steps). Rejected.
- **U1, widening L21's template arm to `:class` bindings.** The
  scanner's grammar is its own change: a wider arm may find sites, and
  the ratchet's lists stay empty by law. Rejected here, named below.
- **U2, keeping `kind="listbox"` and dropping the role from the panel
  in the primitive; a fourth kind ("picker").** Both move the engine
  and every host's K5 arm to repair one host's misuse. Rejected.
- **U3, an `aria-label` holding the whole visible text;
  `aria-labelledby` over the row's parts.** A second copy of the row's
  words to keep in step with the template forever; ids on parts whose
  content already is the name. Rejected.

FOUND ON THE WAY, flagged to the master, NOT absorbed. (a) TWO MORE
MUTED WORDS on the same active row, the same pair, the same scanner
blind spot: `.rs-mark-base` ("compare base · <policy>", on the compare
page's Base selector over the policy-resolved row, the active one at
the open) and `.rs-mark-hidden`
("hidden", on a hidden testrun's row in the maintainer's view). Both
`--color-text-muted` at `--tor-text-xs`: 3.67 on the dark active
composite. The review's page (a report under the shell) could show
neither; both are read off the style block, UNMEASURED on a page. The
fold, if the master wills it, is the one declaration's selector list:
`.rs-opt.active .rs-when, .rs-opt.active .rs-mark-base, .rs-opt.active
.rs-mark-hidden`; outside the ruling ("the time text"). (b) THE OTHER
TWO `kind="listbox"` HOSTS: `ResultDefectLinks.vue` (the switcher's
exact shape: a combobox, notes and an inner `ul[role=listbox]`) and
`MilestoneCombobox.vue` (a filter input, alerts and the options in the
panel). By construction the same `aria-required-children`; UNMEASURED
on them (the probe of design 3 ran the switcher's shape alone). (c)
THE MISSING SENTENCE, its exact text for the design-system's "The
popover keyboard contract", to land with (b) made compliant: "A
popover's `kind` names what its panel is. A
`listbox` kind SHALL be mounted only by a panel that IS the listbox,
its options and nothing else; a panel that holds a field, a list or
any control SHALL mount `dialog` and carry the `listbox` role on its
inner list, under its own name." (d) L21's template arm reads static
classes alone: every host whose fill state arrives through `:class` is
outside the law's reach; a survey is the master's call. (e) The
predecessor's Law L38 carrier clause "a page scroll while the panel is
open (the follower re-places the wrapper) keeps it inside" cannot be
exercised on the report page (design 8).

## 6. Zones, docs and the landing order

FOUR ZONES. Z1 `web/src/components/report/RunSwitcher.vue` (the report
bucket: U1's rule and comment; U2's `kind`; U3's attribute removed; one
clause of the header comment on the kind). Z2
`web/tests/reportV3RunSwitcher.spec.ts` (U2's and U3's unit cells in a
describe of its own; the standing `aria-haspopup` assertion moved to
`dialog`). Z3 `web/tests/statusContrast.spec.ts` (U1's site through the
live-word measurer and its source law). Z4 `web/tests/journey/` (the
scan and the name read, in a file of the implementer's choosing). Not
touched: `TorPopover.vue`, `TorGroupByPicker.vue`,
`ds-runs-narrow.e2e.ts` (the picker body inset's Z3 while that lane
runs: read and mirrored, never edited), `assertPanelInsideGutter` (the
scroll step: design 8), `brand.css`, `tokens.css`,
`web/tests/designLaw/*` (L21's lists stay empty), the styleguide. No
zone overlaps the picker body inset's (its Z1 to Z5 are the two
pickers, `ds-runs-narrow.e2e.ts`, `torFilter.spec.ts`,
`web/STYLEGUIDE.md`). DOCS: no line is falsified; `TorPopover.md`'s
`kind` row ("the panel's role") is the truth this change applies, and
the `kind` sentence's doc row rides with design 5 (c). THE ORDER: after
the predecessor's archive, or with the re-cut of tasks 7.2.

## 7. The review tiers

The spec review: opus, round 1 (A6; re-check rounds on sonnet). The code
review: GLM-5.4, a fresh context (routine: one rule, one attribute, one
attribute removed, their pins). The UI review: opus (rule 2's tier for
UI), on a live testrun (the demo seed, the heartbeat held long), both
themes at 1440 and 390: the active row's time text's computed colour per
theme (`rgb(184, 194, 193)` dark, `rgb(70, 81, 79)` light; the light
step looked at); axe over the open panel at every impact level
(`aria-required-children`, `label-content-name-mismatch` and
`color-contrast` zero); the panel's role and name in the record, the
inner list's; each option's name as Chromium computes it, the active
one's included; the keyboard walk once (focus put on the trigger of the
open panel, Tab lands on the quick filter). Before and after beside the
review's `ui-dark-390.png`. Code and UI in parallel on one commit (A10).

## 8. The journey's scroll step: ruled

THE STEP (landed at `3ba676a6`): `assertPanelInsideGutter`'s `scroll`
option on the shell trail's 390 cells wheels 200 px at half the width,
700, waits a fixed 400 ms, then asserts the panel's box and the tab
bar's. WHAT IT CAN PROVE THERE: under the shell the page never scrolls
(`App.vue`'s per-pane scroll law: panes scroll, never the page; the
review's `scrollY` read `0,0` after its scroll) and the trigger sits in
the top bar outside the pane, so no scroll moves it and the follower
never re-places: the clause asserts that a wheel over the page leaves
the panel and the tab bar where they were. On the journey's testruns
(created empty for their titles) that wheel may scroll nothing at all
(the review: the live report's pane is 302 over 264 at 390x520 and fits
at 390x844; its N2: the assertions hold either way).

RULED: LEFT AS IT IS, QUEUED. (1) This change's findings are ink, role
and name: none moves the panel, the wrapper or the trigger, and none is
proven or disproven by a scroll. (2) An honest scroll step is the
journey battery's own law ("A journey waits on a stable fact": poll
the scroll position until it holds, and state the row count that makes
the scroll possible) and needs decisions that are not this change's: a
content-bearing testrun (the results upload `live-merge.e2e.ts` uses,
or a seeded run read by a stable fact), a viewport whose pane overflows
(the review's 390x520) and, to exercise Law L38's re-placement at all,
the bare mount (`?nav=0`), where no shell holds the page. (3) The file
and the helper are the predecessor's zones, landed this day; editing
them for a purpose U1 to U3 does not need widens a small change. The
proof of record is the review's own measure (38 px scrolled at 390x520,
the panel at [8, 382], the tab bar at its rest box).
