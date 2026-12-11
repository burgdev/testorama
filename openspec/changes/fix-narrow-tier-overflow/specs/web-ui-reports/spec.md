# web-ui-reports Specification (delta)

## MODIFIED Requirements

### Requirement: The Attachments tab is the globals master-detail

The Attachments tab's left plane SHALL list ONLY the run's global
attachments (the detail envelope's globals section: blob attachments
plus stdout/stderr captures) and the Global errors fold, full height;
clicking an attachment SHALL show it in the report's ONE detail
location (the shared AttachmentChip in the expanded pane posture): the
right plane preview from 1024, the detail sheet below (the primitive the
test details and the Defects tab's pick use: a dialog labelled "Attachment
preview" whose Back row reads "Attachments", no title, the list mounted
under the overlay). Per-result attachment fan-outs SHALL NOT run for this
tab. The tab SHALL open with no row picked at any tier (no auto-pick). THE
PICK IS URL STATE AT EVERY TIER, of one kind: the hash's `pick` segment
carrying the artifact's wire id (a bare id: the kind is the id's own
grammar, "The report's tab rides the URL hash"). Every reader of the pick
SHALL judge its kind, and a tab SHALL read its own kind's pick alone: the
Defects tab's hand-off, auto-pick and close never act on an attachments
pick, and the Attachments tab never bands or shows a `dfc_`/`sug_` id. A
pick of this kind whose row the landed globals do not name (a re-land with
the section
absent, a retention tombstone) SHALL clear by a replace, the hash's other
segments kept, judged only once the run's detail envelope has landed for
this run.

#### Scenario: Clicking a global attachment previews it right

- **WHEN** a global attachment is clicked on the Attachments tab
- **THEN** the right plane renders that attachment's preview (the
  same classification and viewers the detail's chips use), the
  left row carries its selected state and the hash reads
  `#tab=attachments&pick=<id>`

#### Scenario: A picked row opens the sheet below the wide tier

- **WHEN** a global attachment row is tapped at 390 with touch, or
  opened by Enter, below 1024
- **THEN** the detail sheet opens over the mounted list, labelled
  "Attachment preview" with no title, its Back row reading
  "Attachments", carrying the expanded preview; Back, Escape and the
  backdrop close it through the URL and focus returns to the row

#### Scenario: The tab opens unbanded

- **WHEN** the report opens on `#tab=attachments` at any tier
- **THEN** no row is banded, no sheet opens and the plane shows the
  tab's own unpicked payload at wide

#### Scenario: A shareable attachments pick

- **WHEN** the report is opened at `#tab=attachments&pick=<id>` naming
  a listed row, at any tier
- **THEN** the row is banded and its preview is open (the plane from
  1024, the sheet below); an attachments pick naming no row of the landed
  globals clears by a replace and the report renders beneath it

#### Scenario: The pick composes and is kept

- **WHEN** an attachments pick stands and another tab is clicked, or
  the picked row is clicked again, or the Overview verb fires below
  the wide tier from another tab
- **THEN** the tab click keeps the pick unshown (its preview returns
  with the tab), the second click drops it by a replace, and the
  Overview push drops it with the summary segment; the Defects tab's
  entry under such a pick still auto-picks its first row at wide and
  closing that auto-pick leaves the hash untouched

#### Scenario: The chip's island verbs are named and take the floor by the pointer

- **WHEN** a global attachment's preview is open in the detail sheet at 390 or 820 with touch on, or on the wide plane at 1024 with touch on, in either theme
- **THEN** every island verb of the chip (the rendered or source switch, the syntax toggle, fullscreen, download) carries an accessible name (its `aria-label` and `title` through the island's props, the text its wrapper used to carry) and hits at least 44 by 44, and axe over the sheet or the chip reports no `button-name` failure; at 1440 with a mouse the verbs stay 24 by 24; on the tip no verb carried a name (axe `button-name` critical: two for a text attachment, three for a CSV or HTML one) and at 820 and 1024 with touch on they hit 24 by 24
