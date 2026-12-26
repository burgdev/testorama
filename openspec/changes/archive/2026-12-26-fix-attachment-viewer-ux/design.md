# Design: the attachment viewer

Built on part B (`improve-test-view-steps-attachments`). Code is cited by symbol.

## 0. What was measured

Two builds, one fixture (a result with 25 steps and 15 attachments, one per
kind): the demo's code (the report components at `a84338f8` are those of the
build used) and part B's working tree. Allure is the vendored report, 3.34.1,
on the same test run.

| Item | The demo | Part B |
|---|---|---|
| 1 | after Escape or the close control the reader is on Attachments, the scroll gone | tab, open rows and scroll as before, at 1440, 1024, 820 and 390 |
| 1, in the full-size result | not measured | Back returns to it; Escape lands on the pane instead |
| 2 | open, open, closed, open over three clicks | closed, open, closed, open |
| 3 | Markdown: the same source on both sides of the switch | the same |
| 4 | the whole window at every width | the same |
| 5 | one line | one line |
| a long file | the first 1445 of 3650 px out of reach | the same |

THE CAUSES:

- Item 1: the demo's detail opened the Attachments tab for every `fs=att`. Part B
  does so only on an arrival or when no row holds the attachment.
- Item 1, full-size: `fs` holds ONE artifact. Opening an attachment replaces
  `fs=result:<id>`, so the full-size view leaves; and `closeOverlay` goes back
  only when the entry before had NO `fs`, so it drops the key instead.
- Item 2: `isOpen` took a root step as open, `toggle` took it as closed. The
  first click wrote "open" on an open row. Part B has one default. It was
  never a wait.
- Item 3: `AttachmentChip` holds two lists of views, the row's and the
  fullscreen's. The second has no Markdown branch and falls through to the
  source. The switch does flip; both sides look alike.
- The long file: `.att-modal-body` centres its content on the scroll axis. What
  overflows upwards cannot be scrolled to.

## 1. Opening and closing (R1)

**R1. Opening an attachment sets `fs` in the URL and changes nothing else.
Closing puts `fs` back as it was: gone, or the full-size result's.** The tab, the open rows, the scroll and
the focus are the reader's.

- Part B holds this from a step and from the Attachments tab. Here it is written
  as a rule on the URL, so the next change cannot break it quietly.
- THE FULL-SIZE RESULT: it stays open beneath the attachment, at its place, and
  every way of closing returns to it. Its URL key comes back with Back. Closing
  goes back whenever the entry before is this page apart from `fs`, whatever
  its `fs` was.
- The composable serves the traceback and the description too, and both have the
  same defect in the full-size view. The same line closes them rightly, so each
  is pinned once (P2). Nothing else about them moves.
- THE DETAIL BENEATH the full-size view takes no part in `fs`. The pane shows
  the same result, so two details now stand on one URL. Left alone, the pane's
  one looks for the attachment's row in itself, finds none where its section is
  closed (Set up, by default) and writes `tab=attachments`; and its traceback
  and description, which share the key, open a second dialog under the first.
- A cold link is not an opening: it keeps part B's rule and opens over
  Attachments, because no tab was left. So does a reload.

## 2. The dialog (R2)

**R2. From 1024 up an attachment opens in a dialog; below it fills the window.**

- WHY 1024: the house has two breakpoints (L8), and 1024 is where the report
  shows tree and detail side by side. Below it a dialog would cover a pane that
  is already a sheet, and gain nothing.
- WHICH RUNG: this is the ladder's fullscreen rung drawn in a window, not the
  act dialog. `TorDialog` is never in the URL and never shows reading matter; an
  attachment is both. `TorFullscreen` keeps its contract (the modal layer, the
  `fs` key, Escape through the stack, Back, the focus on its panel and back to
  the opener, the growth from the opener) and gains a windowed form that its
  host asks for. Only the attachment asks. The ladder's requirement in
  `web-ui-shell` gains the sentence that says so: its two rules on dialogs would
  otherwise forbid this one.
- A resize over the breakpoint changes the form and nothing else.

ALLURE'S DIALOG, element by element:

| Element | Allure | Ours |
|---|---|---|
| Size | 90 % by 80 % of the window: 1296 by 720 at 1440 by 900 | SAME; never under 320 px tall, or the window's height if that is less |
| On a phone | the same window, 351 by 675 at 390 | OURS: the whole screen; the frame would cost a phone a tenth of its width |
| Behind it | a flat cover | OURS: the sheet's dimming, 30 % light and 55 % dark, so the reader sees where they stand |
| Header | the file's name | SAME, with its size |
| Preview and source, syntax colours | one button each | SAME |
| Open in new tab | images only | OURS, the owner's order: every attachment that has a page |
| Download | yes | SAME |
| Maximize | to 8 px from each edge | SAME act, to the whole window: the form a phone has |
| Close | the control, Escape, a click outside | SAME, and Back |
| Role and name | none | OURS: a named modal dialog |
| Long text | starts at the top | SAME after this change |

- THE ORDER of the header's controls is the row's: the view switch, the syntax
  switch, "Open in a new tab", Download, then Maximize and Close.
- THE LINK is part B's verb with part B's page (R11 there). The page shows the
  file's own text, never the formatted one. A file of the test run has no page,
  so its dialog has no link, as its row has none.
- MAXIMIZE is not in the URL and not remembered: it is a glance, not a place.
  "Maximize" becomes "Restore". Not offered below 1024.
- A CLICK OUTSIDE closes when the press began outside too. Selecting text and
  letting go beyond the edge is not a wish to close.
- THE DIMMING becomes a token with the sheet's two values. The sheet itself is
  not touched.
- THE GROWTH ends at the dialog's own box, not the window's. Reduced motion
  keeps its fade.
- ONE SCROLLER: the file scrolls inside the dialog, the header stands. Text, code,
  a table and Markdown start at the top, as Allure's do; a picture, a video, a
  comparison and a message are centred while they are smaller than the space.
- The row's verb keeps its name, "Open {name} fullscreen": the rung is the same.

## 3. One view of a file (R3, R4)

**R3. A file has one view, shown in the row and in the dialog.** Two lists are
how Markdown was lost; the image comparison had to be written twice in part B.
One list serves both, and differs by the room it is given alone. The switches
keep one state for both places, as today.

| Kind | Preview | Source | Changes here |
|---|---|---|---|
| Markdown | rendered, by the package's component | the text, coloured | the dialog's preview; the source's colours |
| JSON | formatted, coloured | the file's text, coloured | section 4 |
| CSV | a table | the text | the note on cut rows also in the dialog; no syntax switch: the package draws both CSV tokens in the text's colour |
| TSV | a table | the text | splits on tabs; one column today |
| HTML | the sandboxed frame | the markup, tidied while coloured (standing) | none |
| Chart | the chart | the file's text, coloured (standing) | none |
| Text, log | the text | none | none |
| Code, CSS | the text, coloured | none | none |
| YAML | the text | none | its syntax switch goes: the package's highlighter has no YAML, so it colours nothing |
| XML (`application/xml`) | the text, coloured | none | a download today; Allure shows code |
| Image, video, image comparison | itself | none | none |
| Any other | none, a download | none | a link that names one offers the download instead of loading for ever |
| Too large, failed, gone | the message (part B) | none | none |
| Removed (`missed`) | the message, no download, no link | none | a link that names one loads for ever today and offers a download that cannot work |
| Empty | "This file is empty." | none | the dialog loads for ever today, the row shows nothing |

- The parts Allure has and we lack (the HTTP exchange, Mermaid) stay in part B's
  queue.
- XML is shown as inert text in a code block. It is never parsed or rendered.

**R4. A switch that changes nothing is not offered.** This is the owner's
complaint as a law, and it holds for both switches. It decides five cases: an
empty file, JSON that is not JSON, JSON that is formatted already, the syntax
switch of a language the highlighter does not have, and that of CSV, which it
has but draws without a colour. Allure offers the last two all the same; ours
does not.

## 4. JSON (R5)

**R5. A JSON file opens formatted; the switch shows the file's own text.** In
the row and in the dialog, two spaces a level, with the colours that exist.

- A DIFFERENCE FROM ALLURE, which shows the one line. The owner asked for it.
- WHITE SPACE ALONE: the formatting never rewrites a value. A test's evidence
  must read as it was written, and a parse and print would turn
  `12345678901234567890` into `12345678901234567000`, `1.0` into `1`, and drop
  the first of two equal keys. So the text is walked and only the space outside
  strings is set anew; parsing decides only whether it is JSON.
- NOT JSON (a cut file, a comment): the file's text, no message, no switch.
- FORMATTED ALREADY is read without line ends and without the white space after
  the last value. Most tools end a file with a newline; a switch for that byte
  would show two equal views (R4).
- A BOUND: nesting costs indentation, so a small hostile file can grow without
  end. Past 2 MiB of formatted text the file's own text stands, with no switch.
  The walk stops at the bound and does not recurse.
- WHICH FILES: those the chip already colours as JSON. A JSON that is a chart
  stays a chart, and its source stays the file's text, by the landed requirement
  on chart errors.
- Download and the bare page give the file's bytes.

## 5. The step's first click

Part B cures it and pins it in a component test (P12 there). The owner met it in
a browser, so one journey cell clicks an untouched step once and reads the
change. No code.

## 6. Returned to the queue

1. A URL with both `step` and `fs=att` opens over Attachments and drops the
   step. Part B's arrival rule; the better answer is the step, with the
   attachment over it.
2. "Allow scripts in HTML attachments": the chip reads the project from a path
   that starts with `/projects/`, and the app's own URLs start with `/spaces/`.
   By reading, the setting never takes effect there. Scripts stay blocked, so it
   fails safe. Not run; it needs its own security review.
3. The other fullscreens as dialogs. The owner named the attachment.
4. A failed result mounts its traceback twice (the error block and the body's
   last row) under one key, so `fs=trace` opens two dialogs, one on the other,
   and one close ends both. It stands on `main` and in part B.

## 7. The evidence (A18, the full form)

The before is built at this change's base (part B landed), the after at the tip,
by one recipe: new cells in part B's journey file. Shots come before the
assertions, each with its commit and sha256. The fixture is ONE NEW passed test
in `journey-testview`, so that no standing count moves: a Markdown file, a JSON
on one line with a 20-digit number, a TSV, an XML, an empty file and a 200-line
log, held by a step below enough others to scroll.

| Cell | Shows | Sizes and themes |
|---|---|---|
| `viewer-dialog` | the dialog over the report, and maximized | 1440 and 1024, light and dark |
| `viewer-sheet` | the whole screen | 1023 and 390, light and dark |
| `viewer-return` | the page after a close, from a step and from the full-size result; asserts URL, tab, rows, scroll | 1440 and 390, light |
| `viewer-kinds` | Markdown both sides, TSV, XML, empty, the log's first line | 1440, light and dark |
| `viewer-json` | formatted and source, row and dialog | 1440 and 390, light and dark |
| `step-first-click` | an untouched step after one click | 1440, light |

`step-first-click` is green on the base too, because part B cured it. Its red
proof is M4.

THE PAIR WITH ALLURE through `parity-capture.mjs`: the Markdown file and the
JSON in both dialogs, same run, 1440, both themes. axe reads the dialog in each
theme. Hit areas are measured where a tap lands, at 390 and at 1024 with touch.
