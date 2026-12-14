# web-ui-shell Specification (delta)

## MODIFIED Requirements

### Requirement: Tab strips scroll with an overflow affordance

Horizontally scrolling tab strips with hidden scrollbars SHALL share one overflow-affordance composable (the report's
summary tabs, the defect detail's tabs from 1024 up) MUST share ONE composable
(`useScrollFades`) keying a `data-scroll` state (`none` / `start` /
`middle` / `end`) from the strip's live overflow position (scroll
events plus a ResizeObserver on the strip and its children), with CSS
gradient masks fading the edge(s) that hold more content. Smooth
scrolling applies only when the user's motion preference allows it.
Below 1024 the defect detail's tab strip SHALL NOT scroll: the tabs
beyond the measured strip width SHALL collapse into a More menu (a
popover listing each hidden tab with its label and count, its trigger
reading the active tab's label while the active tab is among them),
the tabs law the dashboards' strip already keeps (openspec
unify-defects-runs-anatomy, Q4, PENDING THE OWNER'S WORD).

#### Scenario: More tabs than fit

- **WHEN** the report's summary tab strip overflows at the viewport
  width
- **THEN** the overflowing edge fades (data-scroll lights it) and a
  scroll gesture reveals the hidden tabs, instead of a clipped label
  with no sign more exist

#### Scenario: The defect's tabs on a phone

- **WHEN** the defect detail renders in the sheet at 390

- **THEN** the tabs that fit render in the strip with no sideways
  scroll, the rest are items of the More menu, and picking one from the
  menu activates it with the trigger reading its label

## ADDED Requirements

### Requirement: An unknown grouping key never errors the Test runs list, and its header controls meet the touch floor

The Test runs list SHALL render its ungrouped body when `?group_by=`
names a key the server does not know (a `data: null` groups answer) and
SHALL drop the key from the URL; `TorErrorState` SHALL NOT render for
it. The list's header controls (the live pill, the manual refresh, the
Group by trigger) SHALL meet the 44px hit area on a coarse pointer at
the control height.

#### Scenario: A bad deep link

- **WHEN** Test runs opens at `?group_by=branch` at 390 or 1440

- **THEN** the ungrouped list renders with no error state and the URL
  carries no `group_by`

#### Scenario: The header controls on a phone

- **WHEN** Test runs renders at 390 with a coarse pointer

- **THEN** the live pill, the refresh verb and the Group by trigger
  each measure an effective hit of at least 44px in both directions
