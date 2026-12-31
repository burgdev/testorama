## ADDED Requirements

### Requirement: The filter syntax help is asked for when it is first opened

The filter field SHALL NOT ask for the syntax help's text until the
reader first opens the help, from the picker's "Filter syntax" or the
expanded dialog's Help. The dialog itself SHALL open at once, with its
title and its close, and SHALL hold the text's place until it lands. Focus
SHALL be in the dialog, and SHALL return to its opener on close, whatever
became of the fetch. A fetch that fails SHALL say so in the dialog's body
and offer Retry there.

#### Scenario: A first visit

- **WHEN** a view with the filter field is opened and the help never is
- **THEN** no script of the help's text is asked for; with the static
  import restored the Test cases view asks for more script than its budget

#### Scenario: The help's fetch fails

- **WHEN** the help is opened, from the picker or from the expanded
  dialog, and its script is refused
- **THEN** the help dialog stands on top with "The filter syntax help did
  not load" and Retry, both in reach, and Retry, the script answered, draws
  the text; with the whole dialog loaded late the error stands behind the
  expanded dialog and the cell fails

#### Scenario: The help is closed

- **WHEN** the reader closes the help, after a first open or after a Retry
- **THEN** focus returns to the filter's input, or to the expanded dialog's
  Help when that opened it
