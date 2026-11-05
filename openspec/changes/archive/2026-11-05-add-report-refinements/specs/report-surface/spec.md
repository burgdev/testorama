# report-surface Specification

## ADDED Requirements

### Requirement: Error body renders inside the test body

- **WHEN** a failed/broken result's detail renders and the result
  carries an error (message or trace)
- **THEN** the error renders INSIDE the Test body section as the FINAL
  numbered step row — after any steps — counted in the section counter
  (matching awesome's `__test-error__` body item), with the message's
  first line as the row title and the traceback standing open beneath
- **AND** the body section and its root rows (including the error item)
  are OPEN by default, exactly as the vendored awesome report renders
  the same data

#### Scenario: Failed test with steps

- **WHEN** a failed result has steps (incl. attachment steps)
- **THEN** the Test body counter counts steps + 1 and the error row
  carries the continuing index

#### Scenario: Stepless failure

- **WHEN** a failed result has no steps
- **THEN** the error row is the only body item, numbered 1, and the
  counter reads 1

### Requirement: Detail tabs honesty and meta tabs

- **WHEN** the test detail renders
- **THEN** the tab set is Summary (default) / Parameters / Links /
  Labels / Environment / History / Matrix / Retries / Metrics /
  Attachments, every tab carrying an icon (allureIcons, Lucide fallback
  where upstream lacks the concept)
- **AND** a tab without content is dimmed, native-disabled (skipped by
  keyboard focus) and aria-disabled, with per-tab emptiness: Parameters
  0 rows, Links 0, Labels 0 rows, Environment absent, History 0,
  Matrix 0 entries once its load lands, Retries 0, Metrics no data,
  Attachments 0; a tab that empties while active falls back to Summary

#### Scenario: Empty tabs dim and never take focus

- **WHEN** a result carries no retries, metrics, or attachments
- **THEN** those tabs render disabled + aria-disabled and receive no
  keyboard focus

#### Scenario: Default tab

- **WHEN** a result is selected
- **THEN** the detail opens on Summary with the error block first

### Requirement: Severity and tags treatment

- **WHEN** the detail header renders a severity
- **THEN** severity renders as a plain icon + bold-text row (no chip
  box), mirroring awesome's measured treatment: ONLY the icon carries a
  color, per severity, through intent tokens (blocker=danger,
  critical=warning, normal=icon-secondary, minor=primary,
  trivial=success) — never a status hue and never a dedicated severity
  ramp
- **AND** tag chips render with breathing room (8px gaps)

### Requirement: Report height fits its pane box under the shell

- **WHEN** the two-panel report renders inside the app shell (nav on,
  the default)
- **THEN** the report's height is its CONTENT box (`.content.uncapped`:
  zero padding, no scrolling of its own) — `.rp` height ≤ the content
  pane's client height at 1920px AND 2560px viewports, asserted by
  journey measurement, and the content pane never grows a scrollbar;
  the report's own columns are the scroll surfaces (per-pane law)
- **WHEN** the report renders bare (`?nav=0`)
- **THEN** the report owns the whole viewport (`100dvh`)

#### Scenario: Shell on — the report fits the content box

- **WHEN** `/projects/{p}/testruns/{id}/report` opens at 1920 or 2560px
- **THEN** `.rp`'s rendered height ≤ `main.content`'s clientHeight and
  `main.content` shows no overflow (scrollHeight ≤ clientHeight)

#### Scenario: Bare keeps the viewport

- **WHEN** the report URL carries `?nav=0`
- **THEN** `.rp` renders at `100dvh` — no shell, no content box

### Requirement: Draggable split bounds are pane-relative

- **WHEN** the divider drag or keyboard resize moves the tree pane
- **THEN** the bounds are computed against the report PANE (the `.rp`
  box, live-measured via ResizeObserver — never `window.innerWidth`):
  minimum 300px, maximum min(60% of the pane, pane − 360px detail
  floor)
- **AND** double-click reset FORGETS the stored width (the
  localStorage key is removed) so the default stays live and follows
  the pane across viewports

#### Scenario: Detail floor on a narrow pane

- **WHEN** the pane is 800px wide and the drag targets beyond the max
- **THEN** the tree clamps at 440px (60% would allow 480, the 360px
  detail floor binds)

#### Scenario: Reset forgets

- **WHEN** a stored width exists and the divider is double-clicked
- **THEN** the default split applies and the stored key is gone — a
  later pane resize moves the default with it

### Requirement: Tag/label popup toggle semantics

- **WHEN** a tag or label popup is open and its ANCHOR chip is clicked
  again
- **THEN** the popup CLOSES (toggle) — the anchor's pointerdown is
  exempt from the outside-close path, so the close-then-reopen flicker
  is impossible by mouse
- **AND** a pointerdown outside the popup and its anchor closes the
  popup; Escape closes it and returns focus to the chip

#### Scenario: Click the same chip twice

- **WHEN** a chip opens its popup and the same chip is clicked again
- **THEN** the popup is closed and stays closed (no reopen)
