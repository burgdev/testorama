# web-ui-shell Specification (delta)

## ADDED Requirements

### Requirement: The pinned badge in the runs list
The runs list's row SHALL carry a pinned chip in the triage exceptions family
when its run answers pinned: the pin glyph and the word "pinned", a title
attribute holding the whole sentence (the exemption and the quota law), text
and glyph together so the row's accessible name carries it — the family's own
law — rendered in every row form the family serves. The card view SHALL NOT
carry the chip (the card renders neither the hidden flag nor the stability
tags; the exceptions family is the table row's), and the last-runs strip
carries no pinned mark under the same law: its cells are the case's
verdict-colored history, never a run row's exceptions. The list's live consumer
SHALL patch the row's pinned state in place on the run's pin and unpin events
(the badge appears or leaves without a refetch).

#### Scenario: A pinned run's row shows the badge
- **WHEN** the runs list renders a row whose run answers pinned true
- **THEN** the row's triage cell shows the pinned chip (glyph and word, the title sentence) in the flat table row, the grouped list's row and the narrow tier's two-line row; a missing chip reds the cell

#### Scenario: The badge follows the stream
- **WHEN** a run is pinned or unpinned while its row is on screen
- **THEN** the row's chip appears or leaves in place from the event, and no full refetch fires

#### Scenario: Cards carry no badge
- **WHEN** the list's card view renders a pinned run
- **THEN** the card shows no pinned chip (the card's own law: no exceptions family)
