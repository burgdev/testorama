# Design: results first, then metadata

THE OWNER'S ORDER (2026-12-25, verbatim): "Also compare report with allure
report, especially steps and attachments. Move meta data (tags, descriptions,
..) into its own tab. First test results, then meta .."

The judge of every ruling below is its last sentence: "First test results, then
meta". The comparison is the table in `parity.md`. Code is cited by symbol.

## 0. The surface, and what was measured

One component shows a test's result everywhere: `ComposedResultDetail.vue`. The
report's right pane, the full-size dialog, the external page, the report's
compare view and the side-by-side comparison all mount it, so they all change.
`CaseDetailView.vue` is another page: the test case across runs (R13).

Measured on the seeded failed test (`parity.md` says what it holds), the
distance in pixels from the top of the window to the top of the element:

| | today, 1440x1000 | after, simulated | today, 390x844 | after, simulated |
|---|---|---|---|---|
| Test body | 1128 | 474 | 1262 | 433 |
| the failing step | 1487 | 689 | 1599 | 634 |

"After, simulated" is the live page with the moved blocks hidden and the passed
root closed; it is an estimate, and the evidence pair replaces it. Today both
rows are below the first screen at both widths. After, both are on it.

Eight defects were found on the way, each reproduced on the running page:

| # | defect | cured by |
|---|---|---|
| F1 | the first click on an open passed root step does nothing | R7 |
| F2 | opening a step's attachment fullscreen moves the reader to the Attachments tab; Escape leaves them there | R9 |
| F3 | the tab strip claims the tab role and answers no arrow key; every tab is a tab stop | R12 |
| F4 | the bare attachment page answers 404 for every attachment: it asks for a report style that does not exist | R11 |
| F5 | a failed attachment read never asks again, also after the storage is back | R10 |
| F6 | `?tab=` follows the reader to the next test, against the ruling recorded in the code | R1 |
| F7 | the Test body counter reads 19 where Allure reads 9: it counts nested rows | R7 |
| F8 | a step attachment is shown twice: in its step and at the end of the body | R3 |

## 1. The tabs

**R1. Eight tabs, results first.** Results, Metadata, Defects, History, Matrix,
Retries, Metrics, Attachments. Keys: `results`, `metadata`, the others as today.

- Why "Results" and not "Summary" or "Overview": the owner's own word, and the
  tab now holds the outcome alone.
- Why "Metadata" and not "Meta": the report's left pane already has a tab named
  Meta, about the run. Two tabs of one name on one screen would be a riddle.
- Why Metadata is second: "First test results, then meta". At 390 the strip is
  wider than the pane (790 in 358, measured), and a tab at the end would be out
  of sight. The cost: Defects moves from second to third. THE MASTER'S TO
  CONFIRM.
- `?tab=summary` in an old link reads as the default, because an unknown key
  does. No alias is needed.
- `?tab=` belongs to its test (F6). The writers that select another test drop
  it; a URL that carries both is honoured, so shared links and Back work.

**R12. The strip is the shared one.** `PaneTabStrip.vue` replaces the hand-made
strip. It already has the arrow keys, Home, End and the scroll fades. It gains
three things: a disabled tab that the keys skip, ids per instance (two details
stand on the compare page), and the link between a tab and its panel. The test
ids `detail-tab-<key>` and `detail-panel-<key>` stay.

- Selection follows focus, as in the strip's two other hosts. The cost is a
  read when the focus crosses a tab that loads on its first visit.
- The report steps tests with the same arrows. Its handler already ignores keys
  pressed inside a tab list, so nothing changes there.

THE INVENTORY. Nothing is lost:

| Today | After |
|---|---|
| "Last N runs" strip, above the header | History, top |
| full name row with its copy control, header | Metadata, Identity |
| name, status, previous statuses, severity, flaky, duration, header | stay |
| pager of the compare host, in the full name row | stays in the header, alone in its row |
| error block | Results, first |
| tags (5, then more) | Metadata, first, whole |
| Parameters | Results, after the stages |
| Labels (8, then more) | Metadata, whole |
| Links (8, then more) | Metadata, whole |
| Environment | Metadata, last |
| Set up, Test body, Tear down | Results, after the error |
| description, where the document has one | Metadata, second |
| Defects, History, Matrix, Retries, Metrics | their tabs, unchanged inside |
| Attachments | its tab; new order and headings (R3) |

## 2. The Results tab

**R2. Error, stages, parameters.** The header gives the verdict; then why (the
message and the trace); then where (the steps); then with which inputs.

- Why parameters come after the steps, although Allure has them first: they are
  inputs, not outcome, and three rows of them would push the first step down.
  They are still results, not metadata: they say which variant this result
  is. THE MASTER'S TO CONFIRM.
- The error stands twice, on top and as the body's last row, as in Allure and
  as the landed requirement says. The top answers "why", the row "after what".

**R4. The strip of the last runs moves into History.** Why: it says how earlier
runs went, and it stood above this run's verdict. The header keeps its six
status dots, so the short form of the same fact stays on every tab. History and
Retries stay tabs of their own: they are other results, not this one's.

## 3. The steps

**R7. A step starts closed unless it leads to a failure.** This is Allure's
default at the vendored version. Ours opened every root, a reading of an older
version, and it is what produced F1: the row read one default and its toggle
another. One default now serves the row, the toggle and the stage's subtree
control.

- WHAT OPENS: a child step, an attachment, or the step's own error. Today an
  attachment alone does not count, so its row stands loose under a leaf.
- PARAMETERS ALONE do not open: they read inline on the row. Allure opens them.
  Why ours differs: one click less, and no control that reveals what is already
  shown.
- A STEP'S OWN ERROR is readable at the step. Today a fixture without steps
  hides its message.
- COUNTS: the row adds how many steps below did not pass, per status, with the
  glyph. A closed passed parent cannot hide a skipped child then.
- NUMBERS: a section counts and numbers its own rows, attachments included.
  Shared fixtures that are hidden leave the count as they do today.
- THE SUBTREE CONTROL keeps its cycle. The stage counts as closed when no root
  is open, instead of when the first root is closed: with a passed first root
  and an open failed second one the old test would answer wrongly.
- KEPT, the owner's standing rulings: Set up and Tear down start closed unless
  the first failure is there; the stage durations; the shared-fixture fade; the
  memory per result, never in local storage.

**R8. A step has a link.** `?step=<stepId>` beside the selected test. The id is
the document's own and does not change between two reads of one result.

- Why the query and not the hash: the hash is the selection's grammar, and the
  detail's tab is in the query already.
- Why Allure has none and we do: "look at this step" is what a reader sends to
  a colleague. The brief asks for it.
- The copy control shows on hover and focus, on fine pointers only. On a phone
  a third control on a 28px row would break the hit floor; the link still opens
  there. It is not offered in a comparison, where two results share one URL.
- If two rows ever carried one id, the first in run order wins.

## 4. The attachments

**R3. An attachment has one place on Results.** Its step, or the end of the body
when it is the result's own. The document repeats every step attachment at the
end of the body (F8); the client drops the repeats, matched by id AND name. By
id alone would be wrong: the id names the bytes, and two attachments may share
them.

- What the client cannot tell: an attachment both a step and the result own,
  under one name and one content. It shows at the step. The server knows; the
  distinction is owed there (section 9).
- The tab lists all in run order, headed by origin when there is more than one.
  Allure keeps fixtures out; ours keeps them in, because the landed requirement
  on fixtures says so, and this gives its "origin of their stage" a place.

**R9. Opening an attachment never moves the reader** (F2). The fullscreen lies
over the tab it was opened from. Only a cold link, which has no such tab,
opens the Attachments tab beneath, with the row in view.

- The other two rungs follow the same thought: a cold link to the trace opens
  over Results, a cold link to the description over Metadata.

**R10. Kinds, bytes and failures.**

- The image comparison is added through the package's `ImageDiff`; writing our
  own is forbidden by the parity law.
- WHAT EXISTS about bandwidth: nothing is fetched before a row is opened; text
  kinds render at most 512 KiB inline and offer the rest as a download; images
  and videos are fetched whole, because the read needs the session and goes
  through the API client; the answers are cached as immutable. There is no
  thumbnail and no ranged read on the server. This change keeps that and pins
  the first part. Thumbnails are owed by the server.
- A failed read gets Retry (F5), and reopening the row asks again. The
  placeholder for bytes that are gone gets none: asking again cannot help.
- The words of both stay the server's, by the landed requirement "Missing
  attachments follow the registry". The embedded report's own notices belong to
  `fix-notice-state-keyboard-shield`; its law and requirements are untouched.

**R11. "Open in a new tab" is the bare page, repaired** (F4). It reads the bytes
from the mount that answers, shows text as text, keeps the sandboxed frame for
HTML with every script blocked, and gets the shared error state. Why a page and
not the raw URL: the raw answer is inert by policy (text for HTML), and the
page is the one place that renders it safely.

## 5. The Metadata tab

**R6. Everything that describes the test, whole, in a fixed order.** Tags,
Description, Labels, Links, Identity, Environment.

- Why no show-more: the caps protected the steps below them. Nothing is below.
- Why severity, owner and layer lead the labels: who cares, how much, and at
  which level; then what it covers (epic, feature, story); then where it lives
  (suites). Allure keeps the arrival order, which differs per adapter.
- Severity stays in the header too: it weighs the verdict.
- Why Identity is late although the full name is what one copies: it has a copy
  control and is short to find; tags and description are what one reads.
- Hidden label kinds stay hidden, and the tag and label popups keep their law.

**R5. The full name leaves the header.** The brief lists it as metadata, and it
stood above the verdict, where a long one wraps over several lines at 390. An earlier ruling of the
owner put the copyable full name in the header, as in Allure. This reverses the
place, not the control. THE MASTER'S TO CONFIRM with the owner.

THE DESCRIPTION. The document carries none today, so the detail has never shown
one. The test case has one, synced from its latest result. The tab reads it on
its first visit and marks it "From the test case", since it may come from a
newer run than the one on screen. When the server sends the result's own, that
wins and the read is not made.

## 6. The test case page

**R13. The same law, one page further.** The description card (with its promoted
labels) moves from the top of Test runs into a Metadata tab, second. Why it is
in this change: the owner wrote "descriptions", the brief names this view, and
two test pages with opposite orders would be worse than one. Links and
Requirements stay tabs: they are lists one works in, not description. If the
master wants the change smaller, this is the part that can leave alone.

## 7. The phone (390)

- The strip scrolls inside itself with its fades, and the open tab is scrolled
  into view on arrival. Two tabs, Results and Metadata, are visible without a
  scroll.
- Long messages wrap in the error block. Full names wrap at any character, and
  key and value stack in one column (`MetadataSection.vue` does this already).
- Step names keep their one line with the end in view, as today. Only the two house breakpoints are used.
- Targets are 44px on coarse pointers, measured where a tap lands.

## 8. Size, and the split

By the file list in `tasks.md`, 43 files outside `openspec/`, over the brief's
thirty. TWO CHANGES, each landing alone, A first:

| | A: `improve-test-view-results-first` | B: `improve-test-view-steps-and-attachments` |
|---|---|---|
| holds | R1, R2, R4, R5, R6, R12, R13 | R3, R7, R8, R9, R10, R11 |
| cures | F3, F6 | F1, F2, F4, F5, F7, F8 |
| files | 27 | 22 (6 of them also in A) |
| requirements | 2 MODIFIED, 3 ADDED | 2 MODIFIED, 5 ADDED |

A is the owner's sentence on its own. No requirement belongs to both, so the
split moves whole blocks. After A alone the app is truthful: the steps behave
as they do today, and their old requirements still describe them. Both touch
`ComposedResultDetail.vue`, so they cannot run side by side.

## 9. Returned to the queue

Not in this change; named so that nobody finds it missing by surprise.

1. SERVER, the document (`synthesize.go`): the error of a body step; the
   result's own description, precondition and expected result; expected and
   actual values of an error; which attachments are the result's own, in their
   order; the real environment.
2. SERVER, the bytes: thumbnails and ranged reads.
3. The HTTP exchange and Mermaid previews. Why not here: the package keeps both
   inside its one attachment component, and taking that whole would replace our
   chip, its sandbox and its chart guard. That is a decision of its own.

## 10. The evidence (A18, the full form)

One journey file shoots both sides: `web/tests/journey/test-view-results-first.e2e.ts`,
on a new seeded fixture, `journey-testview`, of the kind measured in section 0.
The before is built at the change's base on `main`, the after at the tip. The
shots are taken before the assertions, each named with the commit and its
sha256 in a manifest; each cell asserts the tab it reached.

| Cell | Shows | Sizes and themes |
|---|---|---|
| `results-first` | the failed test on arrival | 1440 and 390, light and dark |
| `metadata-tab` | Metadata; on the before side, the top of Summary | 1440 and 390, light and dark |
| `tab-keys` | the strip after Right, over a disabled tab | 1440, light |
| `history-strip` | History with the strip | 1440 and 390, light |
| `case-metadata` | the test case page, both tabs | 1440 and 390, light and dark |
| `steps-default` (B) | a passed test with nested steps; the failed one | 1440 and 390, light and dark |
| `step-link` (B) | the linked row, marked | 1440 and 390, light |
| `attachment-in-place` (B) | the fullscreen and the page after its close | 1440 and 390, light |
| `attachment-kinds` (B) | the image comparison, a failed read with Retry | 1440 and 390, light and dark |
| `bare-attachment` (B) | an image, a text, the error | 1440, light |

A pair with Allure on the same run goes beside `results-first`, `steps-default`
and `attachment-kinds`, through `parity-capture.mjs`.
