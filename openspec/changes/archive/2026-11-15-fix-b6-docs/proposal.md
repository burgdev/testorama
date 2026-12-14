# Fix the Block 6 musts: the testo alias and the RSQL reference

## Why

The Block 6 digest (block-6-evidence.md, 6 probes) found two musts:

- **PF-1**: the testo alias is documented everywhere (quick-start.md:60,
  the first hands-on command) but provisioned NOWHERE — the release
  archive ships no alias (verified). The first command a new user runs
  fails.
- **PF-4**: the RSQL reference page is a TODO stub (reference/
  query-language.md:5) while 4 pages + the nav + the B3-to-B6
  filter-semantics handoff all link to it.

Plus the shoulds: the stale quick-start transcript (PF-2: claims 13
items / 9 passed vs the current 16-item suite), the TUI docs calling
dashboards a placeholder while the code ships a full read-only boards
screen and the :storage view is undocumented (PF-3). The nices ride
along: the stale DEVELOPMENT.md path (PF-5), the binary-size claim
(PF-6), the thin-binary upload prefix (PF-7).

## What Changes

The alias ships (the honest place: the release archive or the documented
one-line provision), the RSQL reference written from the grammar (the
operator table, the field registry, the literal laws B3 established),
the transcripts regenerated, the TUI docs match the code.

## Capabilities

### documentation

- The quick-start's first command works on a fresh install; the query
  language reference exists and covers the grammar.
