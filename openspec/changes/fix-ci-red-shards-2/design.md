# Design

## R1: the help's script, asked three times

The build asks for `FilterHelpBody` through Vite's preload helper: a
`modulepreload` link for the script, a stylesheet link, and `import()` once the
stylesheet is in. Where the script's preload is refused before the stylesheet
lands, `import()` asks the script again: two requests, one `latePart` load.
With the stylesheet first it shares the preload's request: one.

Ruling: no product change. `latePart` loads once per open and once per Retry;
the second request happens only on a load that is already failing, and
removing it means changing the build's preload for every late part. The cell
pins: at the open one or two requests, by Retry exactly one. The picker's cell
holds the stylesheet until the refusal, so the two-request order runs always.
Mutant: a load that asks again by itself after a failure reds that cell.

## R2: "no such route" in the pair pane

The walk pages by test name; the default base is the defect's oldest
occurrence, so its row may be on a later page, older than its test's run
window (30), or an earlier attempt of a retried test. The view then had no run
for it and asked `/testruns//results/…`, and never asked again.

In CI one run held all 52 failures: their occurrences share `created_at`, the
result id's random bits pick the oldest, and in 2 draws of 52 it is on page 2.

- The default base on no read row: one read of the existing
  `GET /defects/{id}/occurrences?order=asc&limit=1`, the walk's own order.
- A named base on a later page is read when its page lands.
- No document is asked under no run. A named base on no page at all says
  "a side could not be loaded" (before: "no such route").
- Not done: `base.testrunId` in the walk's answer would cover every base in one
  read; it is a new response field, outside the small class.

The fixture now puts the default base on page 2 in every world (J3, J4), J3
opens its address afresh for the named base, and J5 holds page 2, so the base
is on no page read. Mutants: a base's run never asked for reds J5; a document
asked under no run reds J3 and J4; no re-read when the row lands reds J3's last
leg.

## R3: a run title that answers one line

An inline link's hit band (`.tor-hit::before`) takes its width from the link's
last line fragment. At 1024 the title column is what the date leaves (about
120 px): a 1 px change of the date's width moves the breaks, and "run" alone on
the last line leaves the middle unanswered. The cell passed on 31 December and
reds from 1 January; the title reads the same on CI and locally.

Ruling: `a.row-link` is `inline-block` with `line-height: normal` under a
coarse pointer from 641 px, as the measured link families are. The normal line
height keeps a one-line title's box at its inline paint (the History pins at
820 hold); compact clips the title and never wraps it. A new cell stages the
short last line, so no date decides it.
