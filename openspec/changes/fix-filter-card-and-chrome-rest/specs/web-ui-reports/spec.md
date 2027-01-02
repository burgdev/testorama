## ADDED Requirements

### Requirement: A lost tag load is said aloud

While the report's tag menu is open and its tags cannot be loaded, the failure the menu shows SHALL also be said
once in the page's polite live region, in the same words, and again at each Retry that fails. The live region
SHALL stand outside the menu. With the menu closed a failed load SHALL say nothing.

#### Scenario: The menu is open

- **WHEN** the reader opens the tag menu and the search index cannot be fetched, and a Retry fails too
- **THEN** the live region says "The tags did not load" at each failure, and axe finds no fault in the menu; the
  sentence drawn alone reds the cell

#### Scenario: A label filter alone

- **WHEN** a report opens with a filter on a label, the tag menu closed, and the index cannot be fetched
- **THEN** the live region says nothing; a failure said whatever the menu reds the cell
