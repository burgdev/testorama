# Design: steps and attachments

THE OWNER'S ORDER (2026-12-25, verbatim): "Also compare report with allure
report, especially steps and attachments. Move meta data (tags, descriptions,
..) into its own tab. First test results, then meta .."

The judge of every ruling below is its last sentence: "First test results, then
meta", with its first: "especially steps and attachments". The comparison is the
table in `parity.md`. Code is cited by symbol.

## 0. The surface, and the defects

One component shows a test's result everywhere: `ComposedResultDetail.vue`. The
report's right pane, the full-size dialog, the external page, the report's
compare view and the side-by-side comparison all mount it, so they all change.
`CaseDetailView.vue` is another page: the test case across runs (R13).

Eight defects were found on the way, each reproduced on the running page.
These six are this change's; F3 and F6 are cured in A:

| # | defect | cured by |
|---|---|---|
| F1 | the first click on an open passed root step does nothing | R7 |
| F2 | opening a step's attachment fullscreen moves the reader to the Attachments tab; Escape leaves them there | R9 |
| F4 | the bare attachment page answers 404 for every attachment: it asks for a report style that does not exist | R11 |
| F5 | a failed attachment read never asks again, also after the storage is back | R10 |
| F7 | the Test body counter reads 19 where Allure reads 9: it counts nested rows | R7 |
| F8 | a step attachment is shown twice: in its step and at the end of the body | R3 |

## 1 and 2. What A leaves for this change

`improve-test-view-results-first` (A) lands first. Its design holds the reasons;
this is what the rulings below stand on. Results holds the error, the stages and
the parameters, in that order. The tabs:

**R1. Eight tabs, results first.** Results, Metadata, Defects, History, Matrix,
Retries, Metrics, Attachments. Keys: `results`, `metadata`, the others as today.

- `?tab=` belongs to its test (F6). The writers that select another test drop
  it; a URL that carries both is honoured, so shared links and Back work.
- In the side-by-side comparison two details share one URL, and today a tab
  opened in one opens in the other. There the tab is each detail's own; the
  host (`DualReport.vue`) says so by one prop, which part B reads for the step
  link too. The URL's `tab` stays the way back's.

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
- A link to a hidden shared fixture shows the shared fixtures again: a hidden
  row cannot be pointed at.

## 4. The attachments

**R3. An attachment has one place on Results.** Its step, or the end of the body
when it is the result's own. The document repeats every step attachment at the
end of the body (F8); the client drops the repeats, matched by id AND name. By
id alone would be wrong: the id names the bytes, and two attachments may share
them.

- What the client cannot tell: an attachment both a step and the result own,
  under one name and one content. It shows at the step. And two attachments of
  one name with different contents: the document gives every step of that name the
  first content, so the second shows with the result's own, never lost. The server knows; the
  distinction is owed there (section 9).
- The tab lists all in run order, headed by origin when there is more than one.
  Allure keeps fixtures out; ours keeps them in, because the landed requirement
  on fixtures says so, and this gives its "origin of their stage" a place.

**R9. Opening an attachment never moves the reader** (F2). The fullscreen lies
over the tab it was opened from. Only a cold link, which has no such tab,
opens the Attachments tab beneath, with the row in view.

- The rung switches the tab when the detail arrives with it (a cold link, also
  when an open failed step mounts the same row), and later only when no mounted
  row claims it (a Forward after the step was closed).
- The other two rungs follow the same thought: a cold link to the trace opens
  over Results, a cold link to the description over Metadata.

**R10. Kinds, bytes and failures.**

- The image comparison is added through the package's `ImageDiff`; writing our
  own is forbidden by the parity law.
- The comparison's pictures are taken from inline image data alone: an address
  in an uploaded file would be fetched by the reader's browser.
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

## 5 and 6. The Metadata tab and the test case page

In A. Nothing here touches them.

## 7. The phone (390)

- Step names keep their one line with the end in view, as today. Only the two house breakpoints are used.
- Targets are 44px on coarse pointers, measured where a tap lands.

## 8. Size, and the split

By the file lists in the two changes' `tasks.md`, 46 files outside `openspec/`, over the brief's
thirty. TWO CHANGES, each landing alone, A first:

| | A: `improve-test-view-results-first` | B: `improve-test-view-steps-attachments` |
|---|---|---|
| holds | R1, R2, R4, R5, R6, R12, R13 | R3, R7, R8, R9, R10, R11 |
| cures | F3, F6 | F1, F2, F4, F5, F7, F8 |
| files | 30 | 22 (6 of them also in A) |
| requirements | 3 MODIFIED, 3 ADDED | 2 MODIFIED, 5 ADDED |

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

The journey file A made, `web/tests/journey/test-view-results-first.e2e.ts`,
gains these cells, on A's seeded fixture `journey-testview`.
The before is built at this change's base on `main`, the after at the tip. The
shots are taken before the assertions, each named with the commit and its
sha256 in a manifest; each cell asserts the tab it reached.

| Cell | Shows | Sizes and themes |
|---|---|---|
| `steps-default` (B) | a passed test with nested steps; the failed one | 1440 and 390, light and dark |
| `step-link` (B) | the linked row, marked | 1440 and 390, light |
| `attachment-in-place` (B) | the fullscreen and the page after its close | 1440 and 390, light |
| `attachment-kinds` (B) | the image comparison, a failed read with Retry | 1440 and 390, light and dark |
| `bare-attachment` (B) | an image, a text, the error | 1440, light |

A pair with Allure on the same run goes beside `steps-default` and
`attachment-kinds`, through `parity-capture.mjs`.
