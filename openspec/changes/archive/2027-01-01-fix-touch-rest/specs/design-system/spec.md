## MODIFIED Requirements

### Requirement: Every control answers a finger over 44 px

Every live control of the views below SHALL answer a tap over at least 44 px of
height under `(pointer: coarse)` at 390 and at 820 px wide, and one without visible text over at
least 44 px of width too, measured where the tap lands: from its centre, 1 px at a
time, while `document.elementFromPoint` answers with the control. Its painted box
SHALL NOT change: the hit area grows, not the control; a row that is itself the control
and an icon that stands 44 px wide among neighbours are the two exceptions, and in Settings
four places where controls stand in a grid or in a row of small fields: the icon picker's
icons, a report tab's chip, Link types' order pair, and its open or closed label and remove verb;
and under openspec fix-touch-floors-rest a tile's bar in the board's editor, which stands taller
under a finger, the wide tables' rows and heads (45 and 46 under a finger), a project card's trend
link and the test's links in a defect's Provenance (Created from, Last found; 44 tall), and the Test runs tab's rows and
heads in a pane of 767 px or less, with a mouse as with a finger. In Settings and Preferences a text field MAY give or take width where its line is laid out anew, and a switch's segment MAY widen, or below 360 give up side padding, to keep its label on one line. Three things are exempt: a
disabled control, a link inside a sentence, and a link whose whole row opens the same
page and stands 44 px tall or more. A row that is itself the control SHALL stand at least 44 px tall by its own box,
its stretched link's share included where the row wears a hairline.

THE MEASURE READS FOUR THINGS MORE (openspec fix-touch-floors-rest, K2): the row of a
dropdown menu is a control; a row wholly covered by its own controls is left to them; a
card's or a row's link is walked from a point no other control holds; and a link is exempt
by its row only where a tap on the row opens the same page and the row is 44 px tall or
more.

The shared controls SHALL carry the floor themselves, so a new use needs nothing: the
button family (`.tor-btn`, `.tor-verb`), the copy button, the failed states' Retry, the
dialog's close, the page head's description button, the zen pill, a toast's close,
`TorListRow`.

| Lot | Views |
|---|---|
| 1 | the shared controls wherever they stand; the shell; the sign-in form; the Projects, space, boards, Test runs, Test cases, Milestones' narrow and storage rows; Detach; History's run toggle; both sort menus |
| 2 | the report, the result view, the external result, the compare views |
| 3 | Milestones, the test case page, the defect page and sheet (its Test runs tab, the split strip's cross, the confidence link and the driving defect's link are `fix-touch-floors-rest`'s), the list heads, the section strips of Settings and Preferences |
| `fix-touch-floors-settings` | every section of Settings, at both scopes, and of Preferences |
| `fix-touch-floors-rest` | the boards, Manage and the editor, at 390, 820 and 1024; the defect's Test runs tab and its page's three controls, at 390 and 820; the filter bar's conditions wherever it renders, at 390 and 820; every wide page at 1024, 1180 and 1440 with touch on, the rail expanded and collapsed |
| `fix-touch-rest` | from 1024 up with touch on, the rail expanded and collapsed: the compare heads' back links, History's run toggle under defect chips, the comment editor's tools, a suggestion draft's Save, a twin's Copy fingerprint, and the wide census's status chips, case names and run links; at 390 and up, the pattern editor's Regex helper while the split strip is open |

A control still owed by a later lot or a named change SHALL stand on the cell's own
list with its owner, and a listed control that meets the floor SHALL red the cell, so
the list only shrinks. After openspec fix-touch-rest it SHALL hold nothing.

#### Scenario: The sweep of a view
- **WHEN** a view of a landed lot renders at 390 and at 820 with touch on, at rest and
  with its menus and dialogs open
- **THEN** every live control meets the floor or stands on the list with its owner; the
  family's selector removed from the band's rule reds the cell naming the dialogs' verbs

#### Scenario: The look is kept
- **WHEN** the same controls are read on a coarse pointer before and after
- **THEN** each painted box is equal, but for the exceptions named above; Detach given a
  44 px box reds the cell

#### Scenario: A row under a hairline
- **WHEN** the Projects list renders on a coarse pointer
- **THEN** each row's link answers over 44 px; a row 44 px tall with the hairline counted
  in it leaves the link 43 and reds the cell

#### Scenario: A tap in the band
- **WHEN** a finger lands 1 px inside the band's edge, outside the paint, of Detach, the
  theme switch, Retry, History's run toggle, Sign in and a dialog's Cancel
- **THEN** each does what a tap at its centre does

#### Scenario: A mouse sees no difference
- **WHEN** the same views render at 1440 with a fine pointer
- **THEN** no control's box differs, no band is drawn, and the visual baselines pass
  unchanged; the Test runs tab in a pane of 767 px or less is the one exception, its layout
  following the pane with a mouse as with a finger (openspec fix-touch-floors-rest)

#### Scenario: The measure's four readings

- **WHEN** the sweep reads a page with a dropdown open, a list row and a table row that
  carry their own controls, and a card whose link covers it, at 390 and at 820 with touch on
- **THEN** each menu row is read as a control and answers 44 px tall; the row covered by
  its controls is left to them and is no finding; the card's link is walked from a point
  no other control holds; and a link whose row opens the same page is exempt only while
  that row stands 44 px tall or more

#### Scenario: The controls the lists still owed
- **WHEN** the nine controls of the `fix-touch-rest` line render at 1024, 1180 and 1440 with touch on, the
  rail expanded and collapsed, the Regex helper at 390 and 820 too
- **THEN** each answers over 44 px, the comment editor's tools over 44 px of width too, and no point of a
  neighbour's paint answers to it; the room or the band of any one taken away reds its view, but for the census chips' room, which the seed's one line of chips does not need for a tap: the cell that reads the filter's box reds instead

#### Scenario: The owed list is empty
- **WHEN** the sweep runs on every view with no control on the owed list
- **THEN** it is green; a control below the floor reds its view and names itself
