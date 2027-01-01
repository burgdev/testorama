## MODIFIED Requirements

### Requirement: A windowed list never mounts its whole set

The house windowing helper SHALL mount a bounded number of rows in every state
a reader can reach: before it knows its scroller, while its container is
hidden, and after a list replaced its rows. Spacers SHALL stand for the rest.
Only a list whose rows all fit SHALL be mounted whole.

Where the rows of a list have one height under a coarse pointer and another under a fine one, the
spacers SHALL count each row not yet mounted at the height it has under the reader's pointer, so the
list's length does not change as its rows mount: 45 px under a coarse pointer for a row of Test runs,
in the wide and in the narrow form, and for a row of Test cases.

#### Scenario: The first render of a long list

- **WHEN** a list of 2,700 rows renders before its scroller is known
- **THEN** fewer than 100 rows are mounted; the old answer (mount everything)
  reds the cell

#### Scenario: A hidden list

- **WHEN** a long list is hidden and shown again
- **THEN** fewer than 100 rows are mounted at every moment, and the window
  stands at the former place

#### Scenario: A long list under a finger

- **WHEN** the narrow Test runs list holds 240 test runs and Test cases 300 test cases, and the reader
  scrolls from the top to the end with touch on
- **THEN** the scroll height at the end is the one on opening (it grew by 657 px and by 279); one number
  for both pointers reds the cell

#### Scenario: The same lists with a mouse

- **WHEN** the same two lists open with a fine pointer
- **THEN** their spacers count 42 px a test run and 44 px a test case, as before
