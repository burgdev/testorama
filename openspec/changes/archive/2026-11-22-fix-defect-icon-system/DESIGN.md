# fix-defect-icon-system: the designer's ruling

Lane: UX design (opus, impeccable + lane-designer + testorama-design).
Base: HEAD 103e32c6. Scope: the owner's words in `proposal.md`, carried
in full. This document is the ruling for the zai round. It audits every
site, rules once per item, names the files and values, and lists the pins.

Design basis (cited, per testorama-design §1):
- root `DESIGN.md` §Iconography: allureIcons first, Lucide as fallback,
  one icon per concept. Rationale given there: "the triage-state glyphs
  (`line-alerts-regressed / -fixed / -malfunctioned / -new`) map 1:1 to
  our defect/status-change kinds". This ruling finally applies that
  sentence.
- root `DESIGN.md` §Color semantics: status hues mean status only; the
  filled-capsule and tinted-pill grammars; status is never shown by
  color alone.
- The defect view's color law as shipped: `RegistryLane.vue:2273-2296`
  (chip badges: Open = failed, Closed = skipped, Suggested = unknown,
  Muted = neutral) and `DefectStatusGlyph.vue` (state tones).
- AGENTS.md rule 6 (Allure parity is the default; deviations are
  recorded as rulings) and rule 8 (design resources are law).

Evidence: `evidence/` (live app on :8670 at this HEAD, plus the probe
built from the real token CSS and the real vendored SVG paths, both
themes). The probe's builder is `evidence/probe-build.py`.

| File | What it shows |
|---|---|
| `01-nav-main-menu-light.png` | the canonical main-menu icons; Defects badge = one blue "sticky" chip |
| `02-defects-registry-light.png` | the registry today: Suggested = violet stopwatch, Closed: fixed = green shield, Overview "state-chip" = neutral outlined word |
| `03-defect-detail-closed-fixed-tabs-light.png` | the detail header pill + the tabs: Test runs = stopwatch, Test cases = code-square; lifecycle track = plain dots |
| `04-registry-detail-dark.png` | the same surfaces in dark |
| `05-mobile-390-bottombar-dark.png` | 390 bottom bar: Defects carries ONE blue dot (the "mixed dot") |
| `06-mobile-390-detail-tabs-dark.png` | 390 detail: the tab icons drift there too |
| `10/12-probe-state-table-{light,dark}.png` | today vs ruled for every state: row mark, pill, glyph at 22px |
| `11/13-probe-entities-navbadges-{light,dark}.png` | entity drift, the collisions, the ruled nav badges (expanded, mini, 390) |

---

## 1. The audit

### 1a. Every defect-state mark today

One component (`DefectStatusGlyph.vue`) owns the row and pill forms. Four
other sites render state their own way.

| State (wire) | Word | Glyph today | Tone today | Problem |
|---|---|---|---|---|
| queue (suggestion) | Suggested | `clock` = allure `line-time-clock-stopwatch` | unknown (violet) | a TIME glyph. It is the same glyph as the report's "Set up" section, History tab, setup duration and "slow" chip (see 1b) |
| new | New | `alert` = allure `line-alerts-alert-circle` | failed | the vendored path draws at `stroke-opacity .56`, so the New mark reads half-faded and weaker than Open (probe row 2). It is also the app-wide generic error glyph (9 `name="alert"` sites) |
| known | Open | `dot` = `line-shapes-dot-circle` | **broken** (salmon) | the registry's Open chip is **failed** red; the same lane shows in two reds |
| fixed | Fixed, verifying | `check` = bare `line-general-check` | unstable (amber) | a bare tick with no frame, unlike its neighbours; the pill is a SOLID amber fill with inverted ink, unlike every other pill (tinted) |
| verified | Closed: fixed | `shield` = Lucide `ShieldCheck` | passed | **identical to the main-menu Defects icon** (see 1b) |
| invalid | Closed: not a defect | `x` = `line-general-x-close` | skipped | a bare cross: the close/dismiss UI verb, unframed |
| dismissed (suggestion) | Dismissed | none (rows fall back to the queue stopwatch, violet) | unknown | a dismissed candidate looks exactly like a live one |
| muted (row kind) | Muted | `bell-off` (Lucide) | neutral | fine as a concept; its pill is an inverted solid neutral fill, unlike the others |

The other rendering sites:

| Site | Today | Problem |
|---|---|---|
| `defects/overview/DefectsOverview.vue:280` `.state-chip` | neutral outlined word, radius 6, no glyph, no tone | a fourth badge grammar ("Closed: fixed" / "Open" in grey boxes, evidence 02) |
| `defects/DefectLifecycleTrack.vue:62,76` `.ltrack-dot` | plain circles; the current node is a filled teal dot | the track that teaches the lifecycle uses none of the lifecycle's marks |
| `report/DefectTooltip.vue:170,278-293` `.dtip-badge` | allure `line-dev-bug-2` tinted per state through a PRIVATE tone map (`st-new`..`st-invalid`) | a duplicate tone table that will drift from `DefectStatusGlyph` |
| `report/ResultDefectsTab.vue:355,420`, `report/TreeNodeRow.vue:292`, `defects/tabs/SignatureTab.vue:794` | `DefectStatusGlyph` | correct consumers; they inherit the ruling for free |
| `defects/tabs/LinksTab.vue:157`, `cases/CaseLinksTab.vue:80` | a local `stateLabel()` word | word only (no glyph): acceptable, out of scope |

The diagnosis: the eight states use five unrelated glyph families (a
stopwatch, an alert, a target, a bare tick, a shield, a bare cross, a
bell). Shape carries no meaning, so the reader cannot learn the system.
The owner's "there is not a good system" is accurate.

### 1b. The collisions the owner found (and one more)

1. **Suggestion = Set up.** The suggestion glyph is allure
   `line-time-clock-stopwatch`. The same glyph is the report's
   **"Set up"** section header (`report/ComposedResultDetail.vue:1689`)
   and setup-duration chip (`:1462`), the **History** tab (`:225`), the
   **slow** chip (`TestRunTable.vue:155`, `runs/TestRunGroupedList.vue:109`),
   **stale** (`case/CaseOverview.vue:153`), **time range**
   (`dashboards/DashboardFilterBar.vue:495`), and the **Test runs tabs**
   (`DefectView.vue:486`, `CaseDetailView.vue:293`). The stopwatch means
   time/duration in Allure. That is its concept, and the suggestion is
   the intruder.
2. **Closed: fixed = Defects.** `verified` renders Lucide `ShieldCheck`,
   which is also the main-menu Defects icon (`lib/nav.ts:69`). A closed
   defect wears the section's own logo (evidence 02, row DFC-47B5G2S).
3. **Test runs tab = Suggested.** Inside one defect view, the Test runs
   tab and every suggestion row share the stopwatch.

### 1c. Entity icons: the canonical set and the drift

Canonical (the main menu, `lib/nav.ts:65-77` + `App.vue:388`):

| Entity | Main menu | TorIcon name → source |
|---|---|---|
| Dashboards | bar-chart square | `charts` → allure `lineChartsBarChartSquare` |
| Test runs | play triangle | `play` → Lucide `Play` |
| Test cases | layers | `layers` → Lucide `Layers` |
| Defects | shield-check | **`bug` → Allure `lineDevBug2`** (THE OWNER'S RULING, 2026-11-22: "Bug" — the shield-with-check read "verified") |
| Milestones | signpost | `milestone` → Lucide `Milestone` |
| Storage | database | `database` → Lucide `Database` |
| Settings | settings | `settings` → allure `lineGeneralSettings1` |
| Projects (crumb root) | folder | `projects` → allure `lineFilesFolder` |

Drift sites (an entity drawn with another glyph):

| Site | Entity | Today | Ruled |
|---|---|---|---|
| `defects/DefectView.vue:486` (tab) | Test runs | allure stopwatch | `ENTITY_GLYPH.testruns` |
| `defects/DefectView.vue:487` (tab) | Test cases | allure `lineDevCodeSquare` | `ENTITY_GLYPH.testcases` |
| `views/CaseDetailView.vue:293` (tab) | Test runs | allure stopwatch | `ENTITY_GLYPH.testruns` |
| `report/DefectTooltip.vue:172` (defect badge) | Defect | allure `lineDevBug2` | the state glyph (see 2a.5) |
| `report/RunOverviewView.vue:282` ("known" chip) | Defect-linked failures | allure `lineDevBug2` | `ENTITY_GLYPH.defects` |
| `views/TestRunsView.vue:744`, `filter/TorGroupByPicker.vue:317` | `layers` used for "group by" / layering | Lucide Layers | not an entity use, but the glyph collides with Test cases. **Group by** moves to `rows` (already registered, the grouping-rows concept) |

Not drift, and staying: the report's History tab, Set up, setup
duration, slow, stale and time range keep the stopwatch (it is their
concept, and History and Set up are Allure parity). The case tabs
Metrics, Activity and Links are not entities.

### 1d. The nav badges today

- `stores/navBadges.ts:126-129`: Defects gets ONE badge, level
  `sticky`, count = `open_defects` (state new|known only;
  `internal/server/routes_badges.go:163-172`).
- `nav/NavBadge.vue`: `sticky` = the **info-blue** intent pair (chip:
  `--color-intent-info-bg-subtle` + `-text`; dot: `--color-intent-info-bg`).
- Result: the badge says "1" in blue while the defect view prints Open in
  red and Suggested in violet. The 1211 suggestions have no nav signal
  at all. On mini and 390 the defects dot is the same blue as an info
  dot, so its meaning is mixed (evidence 01, 05).
- NavBadge's header law says "NEVER status hues". The owner's ruling
  ("with the same color as in the defect view") overrides it for these
  two levels. The law text must say so (2c).

---

## 2. The ruling

### 2a. ONE lifecycle glyph system

**The grammar: three axes, each with one job.**

1. **Ring = phase** (where the item is in its life):
   - *dashed ring*: a **candidate**, not yet a defect (suggestions);
   - *outline ring*: **active**, still on someone's plate (New, Open,
     Fixed and verifying);
   - *filled disc*: **settled**, closed and sealed (Closed: fixed,
     Closed: not a defect).
   - A *broken ring* (circle-off) is the candidate's closed form
     (Dismissed).
2. **Inner mark = which state**: plus = newly found; dot = acknowledged,
   held; check = fixed; minus = withdrawn, not a defect.
3. **Tone = lane**, from the defect view's color law: Suggested violet,
   Open red, Fixed-verifying amber, Closed: fixed green, Closed: not a
   defect grey, Dismissed and Muted neutral.

**Outside the circle family:**
- **triangles are alarms**, events rather than states: allure
  `regressed` (triangle + x) stays the "Reopened by a new failure" mark
  (`DefectHeader.vue:594`), and `malfunctioned` is reserved for the same
  role;
- **non-circular glyphs are modifiers** that sit on top of a state:
  Muted (bell-off).

So the fixed → closed:fixed transition is the outline check filling in.
The reader learns one rule ("filled = done") instead of eight glyphs.
The backbone is Allure's own triage set: `line-alerts-new` is a circle
plus a plus, and `line-alerts-fixed` is a circle plus a check. That makes
the root DESIGN.md's 1:1 promise true and keeps us in parity with the
report.

**The table (the zai round implements exactly this):**

| Wire | Word (unchanged, `workflow.ts stateLabel`) | Phase | TorIcon name (NEW) | Source | Tone class |
|---|---|---|---|---|---|
| queue | Suggested | candidate | `suggestion` | Lucide `CircleDashed` | `unknown` |
| dismissed | Dismissed | candidate, closed | `suggestion-dismissed` | Lucide `CircleOff` | `muted` (neutral) |
| new | New | active | `defect-new` | allure `lineAlertsNew` | `failed` |
| known | Open | active | `defect-open` | allure `lineShapesDotCircle` | **`failed`** (was broken) |
| fixed | Fixed, verifying | active | `defect-fixed` | allure `lineAlertsFixed` | `unstable` |
| verified | Closed: fixed | settled | `defect-closed` | allure `solidCheckCircle` | `passed` |
| invalid | Closed: not a defect | settled | `defect-invalid` | allure `solidMinusCircle` | `skipped` |
| muted | Muted | modifier | `bell-off` (existing) | Lucide `BellOff` | `muted` |

Why known moves from broken to failed: the Open lane is one lane with one
red (the registry chip, the nav badge, the Overview "Open" stat). New and
Open are told apart by the inner mark and the word, not by a second,
hard-to-tell-apart red (salmon next to red at 12px). Salmon `broken` keeps its single
meaning, the Allure result status.

**How a future state slots in:** pick its phase (ring), give it an inner
mark not yet used, and take its lane's tone. Examples: "reopened" is the
outline ring with the regressed alarm beside it, not a new glyph;
"won't fix" is a filled disc with a new mark, skipped tone. No state may
use a non-circle glyph. No circle-family glyph may be used outside the
defect/suggestion lifecycle: the `defect-*` and `suggestion*` names are
reserved — and, **pinned by SOURCE, not name** (the fix round's opus
review P1-1), no registry name outside the lifecycle set may map to the
five lifecycle SVG sources (`lineAlertsNew`, `lineShapesDotCircle`,
`lineAlertsFixed`, `solidCheckCircle`, `solidMinusCircle`): the old
`dot` registry entry aliased `lineShapesDotCircle`, so the
comparison-base mark wore the defect-OPEN glyph under a clean name. The
pin enforces both (2b.4, glyphLaw 3 + 8).

**THE REPORT-PARITY CARVE-OUT (the written ruling, opus review P1-1):**
Allure's own status-change kinds — New, Fixed, Regressed, Malfunctioned
— **share the triage glyph shapes ON PURPOSE on report surfaces**: the
transitions quick-filters (`TestRunReportView` TRANSITIONS), the
new-fails stability tag (`TestRunTable`, `TestRunGroupedList` TAG_ICON)
and the untriaged chip (`RunOverviewView`) keep Allure's raw
`line-alerts-*` marks because they ARE Allure's status-change concepts
(the report is the parity surface; the root DESIGN's 1:1 sentence). The
reservation governs the defect lifecycle's TorIcon NAME space and the
registry's name→source table — not Allure's raw ids on report surfaces
(those ride the §2d.3 ratchet, the S3 migration).

**2a.1 The three badge grammars (and only three).**

| Grammar | Anatomy | Where |
|---|---|---|
| **Row mark** | glyph 12px + word 12px/500 in the tone's `-text` | registry rows, report tree leaves (icon-only, word in the aria twin), result defects tab, signature tab, **Overview's latest-defects list** (replaces `.state-chip`) |
| **State pill** | pill radius; tinted `-bg-subtle` + `-text`; 18px `--color-bg-primary` disc holding the glyph at 11px; word 13px/600 | the detail header only |
| **Count badge** | stadium, `-bg-subtle` + `-text`, 12px/600 tabular numerals | registry status chips, the **nav badges** (2c) |

Row glyph size moves from 11 to **12px** (`DefectStatusGlyph.vue:105,121`
for the row variant; the pill disc stays 11). The dashed ring needs the
extra pixel (probe).

**2a.2 The pill colors become one rule.** `.statepill.tone-unstable`
becomes the tinted pair: `--tor-status-unstable-bg-subtle` (it exists,
`brand.css:194/279`; the comment that says "no filled -bg role exists"
is stale) + `--tor-status-unstable-text`. `.statepill.tone-muted`
becomes `--color-control-bg` + `--color-text-secondary` (the Muted chip
badge's own pair, `RegistryLane.vue:2293-2294`). Delete the two solid,
inverted variants. Every pill is now tinted, so the pill reads as one
system in both themes (probe column 4).

**2a.3 `DefectStatusGlyph.vue` SPECS** take the table above and gain the
`dismissed` key (title: "Dismissed: not filed. The fingerprint stays
quiet until it changes"; the master may reword, but it must keep the
no-em-dash law). Add a `.glyph.unknown`/`.statepill.tone-unknown`-style
neutral `muted` mapping for dismissed. The registry's
`statusGroupOf`/`RegistryRow` must pass `dismissed` for dismissed
suggestions instead of `queue`.

**2a.4 Lifecycle track** (`DefectLifecycleTrack.vue`): each node's
`.ltrack-dot` becomes that state's glyph at 12px (`New`, `Open`,
`Fixed, verifying`, `Closed: fixed`, and the `Closed: not a defect`
branch). Past and future nodes use `--color-text-muted`; the current
node uses its tone plus the existing bold word. The track becomes the
legend of the system. Keep the current-node emphasis animation as it is
(none added).

**2a.5 Report defect badge** (`DefectTooltip.vue`): the badge glyph
becomes the defect's state glyph (`DefectStatusGlyph variant=row
:show-label=false`) followed by the `DFC-xxxxxxx` id. The `DFC-` prefix
carries the entity (ULID display law). Delete the private `st-*` tone
map (`:278-293`): one tone table, one component.

**2a.6 Overview** (`DefectsOverview.vue:280`): replace `.state-chip`
with `<DefectStatusGlyph :status="d.state" />` (row grammar) and delete
`.state-chip` CSS.

### 2b. The entity-icon registry

**2b.1 The file:** create **`web/src/lib/glyphs.ts`**, the design
system's glyph vocabulary. It is a map of domain concepts to TorIcon
names. It holds no SVGs and imports no icon packages:

```ts
/** the entity glyphs: the main menu is canonical; every surface that
 *  draws an entity reads it here (fix-defect-icon-system) */
export const ENTITY_GLYPH = {
  dashboards: 'charts',
  testruns: 'play',
  testcases: 'layers',
  defects: 'shield',      // see 2b.3
  milestones: 'milestone',
  storage: 'database',
  settings: 'settings',
  projects: 'projects',
  spaces: 'boxes',
} as const

/** the defect lifecycle glyphs + tones (DESIGN.md §2a) */
export const DEFECT_STATE_GLYPH = {
  queue:     { icon: 'suggestion',           tone: 'unknown' },
  dismissed: { icon: 'suggestion-dismissed', tone: 'muted' },
  new:       { icon: 'defect-new',           tone: 'failed' },
  known:     { icon: 'defect-open',          tone: 'failed' },
  fixed:     { icon: 'defect-fixed',         tone: 'unstable' },
  verified:  { icon: 'defect-closed',        tone: 'passed' },
  invalid:   { icon: 'defect-invalid',       tone: 'skipped' },
  muted:     { icon: 'bell-off',             tone: 'muted' },
} as const
```

`lib/nav.ts NAV_ITEMS` reads `ENTITY_GLYPH.*`, as do `App.vue:388`
(`TAIL_SETTINGS`), `RegistryLane.vue:168` (projects) and
`Breadcrumbs`/`BottomBar` (both already consume `NAV_ITEMS`; verify).
`DefectStatusGlyph.vue` SPECS read `DEFECT_STATE_GLYPH` for icon and tone
and keep the titles locally.

**2b.2 Rewire the drift sites** (the 1c table): the defect tabs and the
case tabs switch from `icon: allureIcons.*` to
`torIcon: ENTITY_GLYPH.testruns` / `.testcases` (PaneTabStrip already
supports `torIcon`). `RunOverviewView.vue:282` takes
`ENTITY_GLYPH.defects` through TorIcon. TorGroupByPicker and the
TestRunsView group-by trigger move from `layers` to `rows`.

**2b.3 The Defects glyph: a flag for the owner, not a silent change.**
The owner ruled "use the one from the main menu", so `shield` (Lucide
ShieldCheck) stays canonical and this ruling does not change it. The
collision in 1b.2 is resolved on the state side: Closed: fixed moves to
`solidCheckCircle`. **My recommendation for the owner:** a shield with a
check reads as "verified/secure". The concept-exact defect glyph is
allure `lineDevBug2`, which the report already uses for defects and
which Allure uses for "product defect". Changing the entry in
`ENTITY_GLYPH.defects` (one line, the menu stays canonical) would make
the section icon say "defect". The probe shows both (evidence 11/13,
"Ruled" column shows the bug as the proposal). **Zai implements
`shield`. The master asks the owner, and if the owner agrees, the swap
is the one-line change.**

**2b.4 The pins** (new `web/tests/glyphLaw.spec.ts`):
1. `NAV_ITEMS[i].icon === ENTITY_GLYPH[i.name]` for every item, and
   TAIL_SETTINGS likewise.
2. **No entity drift:** a source walk asserts that no `.vue`/`.ts` file
   under `src/` other than `glyphs.ts` and `TorIcon.vue` contains the
   literal entity glyph names `'play'`, `'layers'`, `'bug'`,
   `'charts'` as an icon value (`name="play"`, `icon: 'play'`,
   `torIcon: 'play'`). Entities must go through `ENTITY_GLYPH`. Known
   legitimate non-entity uses go on an explicit, commented allowlist
   (verified at this HEAD: `ReDerivePanel.vue:122` = the "run preview" verb,
   `CaseDetailView.vue:310` = the "Unmute" verb). The link palette
   (`lib/linkIcons.ts`) names registry keys as DATA, not renders — it
   rides a file-level skip (`'bug'` sits in the palette legitimately:
   `lineDevBug2` is the link-type bug concept too). `'shield'` left the
   audited set with the owner's bug ruling (AttachmentChip's security
   shield is no longer an entity collision).
3. **Reserved names:** the `defect-*`, `suggestion*` TorIcon names
   appear only in `glyphs.ts` (and TorIcon.vue). **And by source
   (glyphLaw 8, the fix round):** each of the five lifecycle SVG
   sources maps from exactly its lifecycle name — no stray alias
   (`dot` was the leak the review caught).
4. **The stopwatch stays time-only:** `lineTimeClockStopwatch` / `'clock'`
   do not appear in `components/defects/**` and do not appear in any tab
   definition whose label is an entity ("Test runs", "Test cases").
5. **DEFECT_STATE_GLYPH completeness:** every `WireState` plus `queue`,
   `dismissed` and `muted` has an entry; every icon resolves in TorIcon;
   no two states share an icon.
6. Extend `torIconRegistry.spec.ts`: the new names resolve to the stated
   source side.

### 2c. The nav badges: two counts, the defect view's colors

**Server** (`internal/server/routes_badges.go`): add
`SuggestedDefects int64 json:"suggested_defects"`, computed behind the
same `canDefects` gate with
`s.tri.ListSuggestions(ctx, project, "", "", "", 1, 0)` (state "" =
open; the visibility boundary is already inside; take the total). Update
the header comment and `openapi.go:2036` (`suggested_defects`: "pending
suggestions (state open), sticky"), plus the openapi golden test. The
gate test asserts that the count equals the registry's Suggested chip
count for the same project.

**Store** (`stores/navBadges.ts`):
- `BadgeLevel` gains `'defect-open' | 'defect-suggested'`. **Retire
  `sticky`** (verified: its only users are `navBadges.ts:26,129` and
  `NavBadge.vue:72,104`).
- Replace `badgeFor(name): NavBadge | null` with
  `badgesFor(name): NavBadge[]` (0..2 entries). Defects returns
  `[open?, suggested?]` in that order, each only when its count > 0. The
  other sections return 0 or 1 badge, unchanged.
- The link's aria-label joins every badge's aria — **ONE form at every
  count (fix round, the opus review P2-3): comma-joined always**, never
  the count-dependent paren form: "Test runs, 3 new test runs";
  "Defects, 1 open defect, 1211 suggestions" (`navAriaLabel` in App.vue;
  BottomBar likewise).

**NavBadge.vue** (anatomy unchanged for the existing levels):
- Expanded chip for the two defect levels: the **count-badge grammar**
  from 2a.1. Stadium (`--tor-radius-pill`), not the control radius of
  the new-items chips. The stadium is the defect view's own badge shape,
  and the shape difference keeps "new since your visit" (teal, rounded
  rectangle) apart from "state of the world" (status tone, stadium). The
  chip holds the **lane glyph at 12px** (`defect-open`, `suggestion`)
  + 2px gap + the count. The glyph keeps status from being color-only,
  so the two chips can be told apart without hue.
  - `defect-open`: `--color-status-failed-bg-subtle` +
    `--color-status-failed-text`
  - `defect-suggested`: `--color-status-unknown-bg-subtle` +
    `--color-status-unknown-text`
  - The cap is unchanged (99+). Gap between the two chips: 4px
    (`--tor-space-1`). Each chip carries a `title` ("1 open defect",
    "1211 suggestions") for mouse users. The chips stay `aria-hidden`
    (the link's label carries the meaning).
- **Dot (mini rail + 390 bottom bar):** two 8px dots, **Open at the
  icon's top-right** (`top:-3px; right:-5px`, today's position) and
  **Suggestions at the bottom-right** (`bottom:-3px; right:-5px`). The
  corners make the order learnable (urgent on top), and the dots do not
  stack into one blob (probe). A dot shows only when its count is > 0;
  with only suggestions, the single violet dot sits **bottom-right**
  (position stays meaningful).
  - Fill = the tone's **`-text`** token, not `-bg`: dark
    `--color-status-unknown-bg` measured **2.83:1** on the canvas, below
    the 3:1 graphical minimum. The `-text` tokens measure light
    5.82 (red) / 5.91 (violet), dark 10.36 / 11.79. As a bonus, the dot
    is the exact color the defect view prints the lane's glyph and word
    in.
  - Ring: the existing `0 0 0 2px var(--color-bg-canvas)` (and the
    active-row re-ring that App.vue already applies).
- Header-comment law amendment: "intent tokens, never status hues,
  EXCEPT the two defect levels, which carry the defect view's lane
  colors by the owner's 2026-11-22 ruling (fix-defect-icon-system)".
  Mirror the sentence in root `DESIGN.md` §Color semantics.

**App.vue / BottomBar.vue**: mount every badge from `badgesFor()`. The
expanded rail renders the chips after the label in a flex row with 4px
gap. Mini and bottom bar render the dots inside `.nav-icon` (both dots
in one slot; the second takes the `.bottom` modifier class).

Contrast (measured in the probe on the real tokens, canvas
`#e8edee` / `#0e1414`): chip text on chip fill light 5.40 (open) / 5.18
(suggested), dark 8.45 / 10.47. On the active-row band, dark 6.95 /
8.40. All AA.

### 2d. Icon source discipline

1. **One list:** `TorIcon.vue`'s registry stays the only place a glyph
   maps to an SVG source (allureIcons id or Lucide component).
   `glyphs.ts` maps domain concepts to TorIcon names. No other file
   decides an icon for an entity or a defect state.
2. **No ad-hoc SVGs:** every glyph in this ruling exists in allureIcons
   3.22.1 or lucide-vue-next 0.552 (verified by extracting the vendored
   paths for the probe). No hand-drawn path ships.
3. **Raw `allureIcons.*` outside TorIcon** (130 refs in 29 files today):
   out of scope to migrate here (it is the S3 item in
   add-design-system). This change adds a **ratchet**: `glyphLaw.spec.ts`
   counts the files that reference `allureIcons.` outside TorIcon.vue and
   fails if the count rises above the number at this change's commit
   (designLaw `known/` style). The files this change touches
   (DefectView, CaseDetailView, DefectTooltip, RunOverviewView) drop
   their entity and state uses, so the ratchet starts lower than today.
4. **One stroke weight. A browser fact found by the probe:** allure line
   icons draw `vector-effect: non-scaling-stroke`, a constant 1.5px at
   any size. TorIcon's Lucide path passes `stroke-width 1.5`, which
   **scales**: 1.5 × 11/24 = 0.69px at the row size. That is why Lucide
   glyphs look half-weight next to Allure ones at 11-12px, and why the
   dashed ring vanished (probe v2 vs v3). Ruling: TorIcon's Lucide branch
   adds **`absolute-stroke-width`** (lucide-vue-next's prop), so every
   icon renders a 1.5px stroke at every size, one visual language. Nav
   icons at 18px move from 1.13 to 1.5px, which matches the allure
   Dashboards and Settings glyphs beside them (verify in the gate shots).

---

### 2e. Fix-round rulings (the opus review of the zai round)

The review verdict was FIX-FIRST: no P0s, two P1s, three P2s. The
rulings this round added (each landed with its code):

1. **The lifecycle sources are exclusive (P1-1).** Reserved NAMES were
   not enough: `dot` aliased `lineShapesDotCircle`, so the
   comparison-base mark wore the defect-OPEN glyph under a clean name.
   Ruled: no registry name outside the lifecycle set may map to the
   five lifecycle SVG sources — pinned by SOURCE (glyphLaw 8). The
   `dot` registry entry is deleted; its two consumers move:
   - **CompareButton's base mark** wears `pin` — the anchored reference
     row; a non-circle, per the circle-family law above.
   - **RunsRow's matched mark** wears `target` — the failure HIT the
     signature (a bullseye, not a lifecycle circle; the pin caught this
     second `dot` leaker the review had not named).
2. **Report surfaces keep Allure's status-change marks (P1-1, the
   §2a parity carve-out above).** The transitions quick-filters, the
   new-fails tag and the untriaged chip are Allure's own concepts —
   deliberate parity, now written down, not silent drift.
3. **The drift list tracks the entity set (P1-2).** The audited
   literals are `'play'/'layers'/'bug'/'charts'` (the CURRENT glyphs —
   a stray `name="bug"` must not pass); the link palette rides a
   file-level skip (data, not renders); `shield` left the list with the
   owner's bug ruling.
4. **Metrics ≠ Dashboards (P1-2).** The case tab and the composed
   result's Metrics tab wore `lineChartsBarChartSquare` — the
   Dashboards ENTITY source — for a non-entity concept. Ruled: Metrics
   wears the GAUGE (`torIcon: 'gauge'`; the pinned allure set has no
   gauge — checked: only BarChartSquare + Timeline — so the concept
   rides the Lucide side).
5. **The nav aria-label has ONE form (P2-3).** Comma-joined at every
   badge count (§2c above); the count-dependent paren form is gone.
6. **The Milestones nav rationale stays** (P2-2): the fix-one-shell
   M10 comment is restored in `nav.ts`.

## 3. WCAG position

- **Passes:** every state word, row mark, pill and nav chip uses the
  tone's `-text` on its `-bg-subtle` or a surface, which the existing
  `statusContrast.spec.ts` proves AA. Add the nav-chip pairs on
  `--color-bg-canvas` and on the active rail band, and the
  `--tor-status-unstable-*` pill pair. Graphical: dots ≥ 3:1 in both
  themes (2c numbers). The states are never color-alone: glyph shape +
  word everywhere, glyph + count in the nav chips.
- **Consciously traded (owner, 2026-11-08 "in mini view add only a dot
  to the icon as info"):** the mini-rail and 390 dots carry no number and
  differ by hue and corner position only. The meaning rides the link's
  aria-label (screen readers) and the `title` (mouse). It is unchanged
  in kind from today's single dot; this ruling adds the corner position
  as a non-hue cue.
- The state pill's 200ms tone crossfade is unchanged, and it stays
  instant under reduced motion. No new motion.

## 4. What stays untouched

- The words (`workflow.ts stateLabel`). The lane and chip structure of
  the registry. The registry chip colors (they are the law this ruling
  reads from).
- The report's stopwatch uses (History, Set up, setup duration, slow),
  for Allure parity. The `regressed` alarm mark.
- New-items badges (Test runs, Test cases) and the storage
  warning/error badges: anatomy and colors unchanged.
- `DefectHeader`'s run-history circles (result statuses, not defect
  states).

## 5. For the zai round

**Zone note for the master:** `web/src/components/TorIcon.vue` is
**FROZEN** in `add-design-system/zones.md:343` (S7 only). This change
needs it: six new registry names + `absolute-stroke-width`. The master
releases it to this change or sequences it with S7. App.vue is a shared
file with one owner at a time.

Order:
1. TorIcon: register `suggestion` (CircleDashed), `suggestion-dismissed`
   (CircleOff), `defect-new` (lineAlertsNew), `defect-open`
   (lineShapesDotCircle), `defect-fixed` (lineAlertsFixed),
   `defect-closed` (solidCheckCircle), `defect-invalid`
   (solidMinusCircle); comment each with the precedent. Check the
   viewBox (the four known no-viewBox ids are unaffected; re-slice the
   new ids per the file's own rule). Add `absolute-stroke-width`.
2. `lib/glyphs.ts` (2b.1); `nav.ts`/App.vue read it.
3. `DefectStatusGlyph.vue` (2a, 2a.1-2a.3); RegistryRow passes
   `dismissed`.
4. DefectLifecycleTrack, DefectsOverview, DefectTooltip (2a.4-2a.6).
5. Tabs + RunOverviewView + group-by (2b.2).
6. Nav badges, server → store → NavBadge → App/BottomBar (2c); openapi
   golden.
7. Pins: `glyphLaw.spec.ts` (2b.4, 2d.3), `statusContrast.spec.ts`
   additions, `torIconRegistry.spec.ts` additions, the routes_badges IT
   test (suggested count).
8. Docs: root `DESIGN.md` §Iconography gets the lifecycle grammar
   (rings, marks, tones, triangles = alarms, non-circles = modifiers)
   and the `glyphs.ts` law; §Color semantics gets the nav-badge
   exception. Docs-site defects guide: the state legend.

**The gates (sonnet visual verification, screenshots required):**
- the state table: a registry with at least one row per state (seed or
  fixture) in both themes, plus the detail pill for each state;
- the lifecycle track at each state;
- nav: expanded (two chips), mini (two dots, and the suggestions-only
  case), 390 bottom bar, both themes;
- entity identity: the main menu and the defect tabs and the case tabs
  side by side, showing the same glyphs;
- the report: a result with a linked defect (the tooltip badge) and a
  Set up section, showing the stopwatch and the suggestion are now
  distinct;
- `just check` green.

## 6. Observed, out of scope (for the master's backlog)

- The Overview's **"Latest open defects"** list shows a **Closed: fixed**
  defect (evidence 02: DFC-47B5G2S under "Latest open defects"). Either
  the heading or the filter is wrong.
- The registry row's "fingerprint suggestion" kind tag and the
  "Suggested" word repeat each other on every suggestion row. That is a
  density and copy question for a later pass.
