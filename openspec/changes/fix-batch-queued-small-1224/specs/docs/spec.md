## ADDED Requirements

### Requirement: The docs mobile check's shots cover a code block's scrolled width

With `--shots`, the docs mobile check SHALL, for every code block (`pre`)
that scrolls horizontally at the load's width, take clips of the block
across its whole scrolled width: one per visible width from the left edge,
the last one at the scrolled end, so that every column of every line is in
some clip. Each clip SHALL show the block unobstructed, SHALL be named by
route, theme, width, block and position, and SHALL be listed with its
sha256 in the `--json` manifest beside the page's shots. A block below the
full shot's height cap is clipped like any other. The clips SHALL change
neither the page's two shots, nor the fit judgement, nor the exit code;
without `--shots` nothing is added.

#### Scenario: A change past a block's visible window reaches the pair
- **WHEN** two builds differ only in text beyond the unscrolled window of
  a code block, and both are shot by the check
- **THEN** at least one clip of that block differs between the sides, and
  the clips of the page's unchanged blocks are byte-identical; no clips,
  or clips of the unscrolled position alone, red it with two identical
  sides
