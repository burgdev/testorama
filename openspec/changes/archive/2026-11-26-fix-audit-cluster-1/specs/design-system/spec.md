# design-system Specification (delta)

## ADDED Requirements

### Requirement: The audit's first fix cluster — the mechanical law violations landed

The platform's web UI SHALL carry the landed fixes for the audit's
fix-candidates S-C2, S-C4, S-C5, S-C6 and S-C8 (openspec
add-frontend-audit's worklist, cluster 1): the horizontal scrolls on
the vendored-viewer routes at 390 SHALL be dead (every 390 cell
measures documentElement.scrollWidth equal to the viewport — the
traceback message island shrinks inside its toggle so the code block
scrolls itself, and the compare head's nowrap texts shrink with
ellipsis); the panel width laws SHALL follow the ruled two grammars
(panels WITHOUT a content-sized law span >=90vw at the <=640 tier;
CONTENT-SIZED panels — the crumb switcher family — keep a 240px floor
with a 90vw ceiling clamped through max-width, tightening to an
anchor-safe 300px at the mobile tier because vueuc's select follower
takes no horizontal shift); under (pointer: coarse) every interactive
target's OWN box SHALL reach 44px (the base.css floor through :is()
groups above every single-class pin, native checkboxes/radios scaled
to 44, and the measured inline-link families lifted to inline-block);
the trigger keying debt SHALL be resolved (literal keys where absent,
bound-template keys accepted by the audit's source scan, the
filter-help opener/panel collision split, the zero-size
result-defect-links-attach made capturable through its warm-up chain,
the never-visible registry-group-by dropdown fallback removed in
favour of the always-on rail); and the run's Defects tab SHALL be
named by its visible text (the two-number badge chips are part of the
accessible name — the aria-label sentence is gone, WCAG 2.5.3).

#### Scenario: A 390 cell never scrolls sideways

- **WHEN** any swept route renders at 390px (coarse pointer) with its
  panels open, including the vendored-viewer routes and their longest
  traceback fixture
- **THEN** documentElement.scrollWidth equals the viewport width and
  no code block pushes the document wide (the pre scrolls itself)

#### Scenario: The form popover spans the mobile panel law

- **WHEN** the new-dashboard popover opens at 390px
- **THEN** the popover box spans at least 90vw (92vw landed), while
  the crumb switcher menus hold their content-sized grammar (240px
  floor, never past the viewport)

#### Scenario: The coarse-pointer floor holds

- **WHEN** a swept 390 cell renders its interactive controls at
  coarse pointer
- **THEN** the sweep's smallInteractive measurement records zero
  boxes under 44px, and fine-pointer desktops keep their density (the
  floor's media never matches there)

#### Scenario: The two-number badge names its tab by visible text

- **WHEN** the run's Defects tab renders with defects and/or
  suggestions counted
- **THEN** no aria-label diverges from the visible text (the chips
  ride in the accessible name) and axe's
  label-content-name-mismatch stays silent on #pane-tab-defects

#### Scenario: The suite pins the landed laws

- **WHEN** a landed cluster law regresses (the island loses its
  min-width, the floor block mutates, a menu grammar drops its
  ceiling, the badge regains its aria-label)
- **THEN** the unit pin (web/tests/auditFixCluster1.spec.ts) fails in
  the lane gate, the journey cells (tests/journey/audit-cells.e2e.ts
  cells 1, 4-6) fail in the journey tier, and the visual tier's
  key-report-light known entry stays deleted

## RULINGS RECORDED WITH THIS CLUSTER (the why)

1. **The switcher ceiling via max-width, not width** — a class
   `width: min(90vw, max-content)` never beats the menu's intrinsic
   sizing (measured 859px on a 390 viewport with the audit probe's
   60-char project name); `max-width: 90vw` always clamps. The
   menuProps width key is removed (S-C1's named fix shape; the
   proposal deferred S-C1 for a designer ruling, but the width-law
   ruling already ruled this grammar — the implementation bug's fix
   shape came from the fix-candidates' own note).
2. **The mobile cap tightens to 300px for the project switcher**
   (from 90vw) because vueuc's select follower takes no horizontal
   shift — Naive never passes it — so a 90vw menu anchored at the
   trail's second crumb overflows the right edge by ~31px; long names
   ellipsize per the existing row law.
3. **The pane tabs are named by visible text, not an aria sentence**
   (S-C8) — the full-sentence option cannot satisfy WCAG 2.5.3 (the
   unspaced visible concatenation "Defects2" is not contained in any
   natural sentence), so the dispatch's second option landed: the
   chips left aria-hidden and the label died.
4. **Inline (flowing-text) links are lifted per-family, not
   globally** — a blanket display change would break sentence flow;
   the seven measured families (wrunlinks, trend-runlinks, runlink,
   the settings health link, the report's build chip, MyTokens'
   agent-guide link) are nowrap labels where inline-block is
   flow-identical.
5. **The sweep's §5 generator now encodes the two-grammar width law**
   (content-sized marker classes judged by floor/ceiling) and the
   trigger scan accepts bound template-literal keys + a widened
   24-line attr window + the TorToolbarMore word boundary — the
   debt list keeps only genuinely keyless sites.
6. **DEFERRED (not dropped, the fix-candidates' own wording kept)**:
   the styleguide demo popovers at 76vw ("rule with the designer
   whether the styleguide's own fixtures adopt the 90vw law") stay
   listed; the server's own JSON 404 page (state-not-found-route,
   internal/server zone, sw 980) is a pre-existing out-of-zone
   overflow surfaced by the improved measurement — routed to the
   server zone, never side-fixed here.
