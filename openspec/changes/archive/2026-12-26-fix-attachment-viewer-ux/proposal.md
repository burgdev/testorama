# Proposal: fix-attachment-viewer-ux

## Why

The owner's report of 2026-12-25, verbatim, on the demo at `a84338f8`:

1. The owner on closing: "When I open an attachment fullscreen and close it again I am in the
   attachemnts tab, I dont want that, do not change tab view ..!"
2. The owner on the first click: "When I click a step the first time it does not clsoe or open, it needs a
   2nd click. After this initial "wait" it works as expected on the first
   click .."
3. The owner on the switch: "Prevoew/raw toggle does not work for the markdown file in fullscreen
   (maybe others as well?)"
4. The owner on the form: "Full screen should be dialog (if window is large enaugh). Similir to allure
   report. IT should then still have a direct link to the raw file (external
   link, like the download, but in the browser)."
5. The owner on a JSON file: "json should be pretty?"

Each was reproduced on two builds: the demo's code and the tip of
`improve-test-view-steps-attachments` ("part B"). `design.md` section 0 holds
the measurements.

| # | part B already | what remains here |
|---|---|---|
| 1 | cures it from a step at 1440, 1024, 820 and 390 | the result's full-size view: closing by Escape or the close control drops the reader out of it |
| 2 | cures it | nothing in the code; a journey cell pins it |
| 3 | nothing: both sides of the Markdown switch show the source | the Markdown preview; TSV, XML and empty files that show wrongly; the syntax switch on YAML that does nothing |
| 4 | the row has "Open in a new tab"; the fullscreen does not | the dialog, with the link in its header |
| 5 | nothing | formatted JSON, with the file's own text one switch away |

Found on the way, in the same fullscreen: THE TOP OF A LONG FILE CANNOT BE
REACHED. Of a log 3650 px tall, the first 1445 px lie above the scroller. A
smaller dialog would hide more, so it is cured here.

## The order

THIS CHANGE LANDS AFTER `improve-test-view-steps-attachments` and is built on
its branch. The MODIFIED requirement below carries the text part B adds; it is
not on `main` before part B is archived.

## What changes

- **THE DIALOG**: from 1024 up an attachment opens in a dialog over the report,
  sized as Allure's, with "Open in a new tab" beside Download, and Maximize.
  Below 1024 it stays the whole screen.
- **ONE VIEW OF A FILE**: the row and the dialog show the same view of every
  kind. Markdown renders in both. TSV splits on tabs, XML shows as code, an
  empty file says so, a long file starts at its top.
- **JSON READS FORMATTED**, with its source one switch away.
- **CLOSING RETURNS TO THE FULL-SIZE VIEW** when the attachment was opened there.

## What does NOT change

- Part B's rulings: one place per attachment, the step default, the step link,
  Retry, the image comparison, the bare page, what a cold link opens over.
- The URL's grammar: `?fs=att:<hash>`. Old links work.
- The other fullscreens (traceback, description, full-size result, run files'
  full text, the test case) keep the whole screen at every width.
- Any server byte, the API, the database, the HTML sandbox, the chart guard,
  the 512 KiB inline cap, the vendored viewer.

## The acceptance (A4: behaviour, never mechanics)

| # | the pin | reds under |
|---|---|---|
| P1 | opening from a step adds `fs` alone to the URL; Escape, the close control, Back and a click outside each restore the URL, the tab, the open rows and the scroll | M1 |
| P2 | opened inside the full-size result, each close returns to the full-size result at its place; a traceback and a description opened there do too; an attachment of a section that is closed in the pane beneath writes no `tab`, and the pane opens no second dialog | M2, M3, M19 |
| P3 | the first click on an untouched step changes it, in a browser | M4 |
| P4 | at 1440 and 1024 the attachment is a dialog with the report visible around it; at 1023, 820 and 390 it fills the window | M5 |
| P5 | the header's "Open in a new tab" opens the bare page and leaves the dialog open; a run file's dialog has no such link | M6 |
| P6 | Maximize and Restore, no trace in the URL, forgotten on close | M7 |
| P7 | a click outside closes; a text selection dragged from inside to outside does not | M8 |
| P8 | Markdown renders in the dialog, and the switch shows its source and back | M9 |
| P9 | for every kind of the table in `design.md` section 3, the row and the dialog show the same view on both sides of the switch | M9, M10 |
| P10 | TSV shows two columns for two; XML shows as code; an empty file says so in both places | M10, M11, M12 |
| P11 | the first line of a 200-line log is visible on opening, and the last can be reached | M13 |
| P12 | formatted JSON changes white space alone: a 20-digit number, `1.0` and a repeated key stand as written | M14 |
| P13 | JSON that does not parse, is formatted already (a newline at its end or Windows line ends included), or would grow past the bound shows its own text and offers no switch | M15, M16, M21 |
| P14 | a YAML file and the source of a CSV offer no syntax switch, a Python file does | M18 |
| P15 | a coarse pointer gets 44 px on every header control, the close control included | M17 |
| P16 | a link to a ZIP says there is no preview and offers the download; a link to a removed file says so and offers neither download nor new tab; neither shows a loading note | M20 |

THE MUTANTS:

| # | the mutant |
|---|---|
| M1 | opening writes `tab` |
| M2 | closing drops `fs` although the entry before it is this page with another artifact |
| M3 | the full-size view unmounts while an attachment lies over it |
| M4 | the toggle reads a different default from the row |
| M5 | the dialog's breakpoint moved to 640 |
| M6 | the link offered without looking whether the file has a page |
| M7 | the maximized state kept after a close |
| M8 | the close reads the release alone, not where the press began |
| M9 | the dialog without the Markdown view |
| M10 | the table splits on commas alone |
| M11 | XML back to a download |
| M12 | the empty file falls through to "loading" |
| M13 | the scroller centres its content |
| M14 | the formatting through `JSON.parse` and `JSON.stringify` |
| M15 | the switch always offered for JSON |
| M16 | the size bound removed |
| M17 | the close control left out of the coarse floor |
| M18 | the syntax switch offered for a language the highlighter does not have, or does not colour |
| M19 | the detail beneath the full-size view reads `fs` too |
| M20 | the kind without a preview, or the removed file, falls through to "loading" |
| M21 | "formatted already" compared byte for byte |

## Rulings (the whys in full in `design.md`)

- **R1 Opening sets `fs`, closing puts it back, nothing else moves.**
- **R2 The dialog is the fullscreen rung in a window**, from 1024 up.
- **R3 One view of a file, in the row and in the dialog.**
- **R4 A switch that changes nothing is not offered.**
- **R5 JSON is formatted by white space alone.** A deliberate difference from
  Allure, by the owner's word.

## Impact

- Specs: `web-ui-reports`, 1 requirement MODIFIED, 3 ADDED; `web-ui-shell`, 1
  MODIFIED (the ladder: the fullscreen rung in a window).
- Code: the attachment chip, the fullscreen primitive, its URL composable, the
  report view, the result's detail and its pane. No server file.
- Docs: the guide on test runs, two styleguide chapters.
