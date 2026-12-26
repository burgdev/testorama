## MODIFIED Requirements

### Requirement: Every registry control meets the floors on a touch screen

Every registry control SHALL read the control height and SHALL meet
the 44px hit area on a coarse pointer: the status chips, the sort and
Group by triggers, Category, Override, zen, help, the refresh, the
select-all box, the bulk bar's buttons, the Overview's fact buttons,
the Custom patterns toggle and the group rows' toggle; the one menu's
trigger SHALL stand 44 wide with its height kept (the head's row and the
first row's budget hold); and below 1024 the detail sheet's own
controls SHALL meet the same floor: the bar's back and pager verbs, the
header's primary verb with its menu trigger and items, and a
suggestion's triage verbs (the fix round, the master's ruling). A touch
strip SHALL NOT clip its
chips' hit areas. The registry row's facts SHALL keep a minimum of its
first two facts and SHALL move whole to their own right-aligned line
when they cannot fit beside the id and kind chips, never truncating; the
suggestion's kind chip, where one renders, SHALL keep its word. At the compact tier Custom
patterns' disclosure SHALL read the chevron, its name and a count badge
at the control height reading the proposals' count when any wait and
else the patterns' count, its byline moving inside the opened body.

#### Scenario: the floors at 390

- **WHEN** the registry renders at 390 with a coarse pointer, flat on
  `examples-huge`

- **THEN** every listed control's effective hit box measures at least
  44px in both directions, no text run inside the list renders under
  12px, and no row's facts are truncated (a suggestion row's facts take
  their own line when the chips leave no room)

- **AND** no closing popover lies over a control when its box is measured:
  a popover that closed over the controls is gone from the page (`.tor-pop`
  has a count of zero) before they are read
