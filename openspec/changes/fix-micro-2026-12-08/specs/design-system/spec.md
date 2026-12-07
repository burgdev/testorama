# design-system

## ADDED Requirements

### Requirement: The defects cells mask the seed's stamps

The defects view's two masks SHALL ride as additions to the shared masks
(`SHARED_MASKS`, `web/tests/visual/helpers.ts`), carried by the defects
view alone (`view('defects', …)` in `web/tests/visual/keyViews.vis.ts`)
and by no other view: the registry rows' id chips (`.reg-row .idc`) and
the fact that carries the seen stamp (`.reg-row .fact` holding "seen" or
"last seen"). Both ride the seed's clock: a seed mints the `SUG-` tails,
which differ on every reseed, and a suggestion's last-seen time is the
server's clock at triage, so the stamp's minute turns on the seed's own
timing (on the tree before this change the two cells were 1,887 and
1,856 pixels red at the strict threshold, on three seeds 1,789 to 1,887,
over the suite's 1,296-pixel budget; on the review's seeds every pixel
of it was the chips' tails and the nine stamps read 0, "2m ago" by
about half a second; the suite's default pixel threshold absorbed
them). The masks SHALL name what the source renders
(`RegistryRow.vue`: the id chip span and the facts). The mask is
Playwright's pink box: it differs from the chip text a baseline
carries, so the two defects baselines SHALL be refreshed once with this
change, and no other cell.

#### Scenario: The cells go red by the masked boxes before the refresh

- **WHEN** the two defects cells run on the tree with the masks against
  the baselines from before the masks
- **THEN** both are red by the masked boxes alone (22,569 and 22,622
  pixels at the strict threshold: twelve times the before)

#### Scenario: The two baselines refresh and read green on any seed

- **WHEN** the two defects baselines are refreshed once with the masks,
  then the cells run again on the seed they were taken on and on fresh
  ones
- **THEN** both pass under the suite's budget on every seed with no
  snapshot written, they differ by 0 pixels at the strict threshold, and
  the refreshed images differ from the ones before the masks only
  inside the twenty masked boxes

#### Scenario: The masks name what the source renders

- **WHEN** either selector is dropped from the view's mask list, or
  leaves the source, and the cells run on a fresh seed against the
  baselines this change commits, then once more after a refresh made
  without it
- **THEN** against the committed baselines both are red at once by the
  dropped mask's boxes, under the suite's default threshold (on the
  review's seed 12,405 and 12,406 pixels for the id chip, 10,124 and
  10,160 for the seen stamp); after the refresh both read green while
  the strict reading rises by the seed stamps alone, about 1,800 pixels
  for the id chip (1,773 and 1,709 on the review's two seeds) and only
  when its minute turns for the seen stamp, which the suite's default
  threshold hides: the strict reading is the oracle, not a committed
  cell
