# Tasks: fix-compare-base-row-tint-contrast

Lane law (AGENTS.md): every command through the devtool; `dev lint`
ONCE, at the end. The web unit slice runs by hand in the lane-worker's
form (`cd web && pnpm run test <spec files> --maxWorkers=2`). The
implementer never commits; the master lands by strict pathspec and
re-checks the committed tree. Code by symbol; test mechanics are the
implementer's (A4). Three zones (design 6). THE PRECONDITION: nothing
in flight shares a zone file.

## 1. The step-up

- [x] 1.1 `ParamVariantTable.vue`'s step-up rule gains the at-rest
  part `.pvt-row.base .pvt-label` naming `--color-text-secondary`
  (design 4.1); the comment beside it names the selected tint, the
  outside-the-family ruling, and the numbers (4.46/4.48/4.28 light
  muted; 5.99/6.02/5.75 light and 6.04 dark secondary). The plain
  `.pvt-label` rule keeps the muted token. No other rule of the file
  moves.

## 2. The gate

- [x] 2.1 `statusContrast.spec.ts`: `FillKind`/`FILL_SLOT` gain
  `'row-selected'` → `--tor-row-selected`; the compositor resolves the
  light shape (teal-600 at 20 percent over the site's surface) and the
  dark opaque two-token mix (raised 85 / text-primary 15), fail-closed
  as the law stands (design 4.2). The FillKind doc-comment above the
  type gains the new shape (row-selected: the light
  hue-percent-transparent mix, the dark two-token opaque mix). The
  gate's `resolveWithTokens` hands the DARK theme tokens.css's LIGHT
  literal for this slot (brand.css's dark block sits behind tokens.css's
  `:root` in its chain): the slot's dark value must resolve through
  brand.css's dark block, and C4's dark half reads the walk's own
  resolver (design 4.2, the resolver's hole).
- [x] 2.2 The two sites join `CLASS_FILL_QUIET_WORDS` (the rail's and
  the base menu's base-row labels, CLASS_FILL_RAIL /
  CLASS_FILL_POPOVER, step `['.pvt-row:hover .pvt-label',
  '.pvt-row.base .pvt-label']`).
- [x] 2.3 C4 pins the compositors (teal-600 at 20 percent light; the
  dark mix resolving both tokens); the fail-closed mutant keeps its
  shape (a drifted literal skips, counts, reds).
- [x] 2.4 The source-law pin names the new part secondary and the
  plain rule muted (design 5.1); its mutant (the part dropped) reds
  naming the file.

## 3. The axe cell

- [x] 3.1 `web/tests/journey/compare-matrix-contrast.e2e.ts` (NEW, the
  audit-cells shape): self-seeded two-result matrix through the API,
  the matrix opened with the base pinned and a target chosen, axe over
  the rail and the open base menu, both themes, gated on
  color-contrast; the cell records what it scanned (design 4.3).

## 4. The checks

- [x] 4.1 The web unit slice by hand: `statusContrast.spec.ts`,
  `designSystemLaw.spec.ts` (+ fixtures) green at `--maxWorkers=2`.
- [x] 4.2 `bash scripts/token-lint.sh` green.
- [x] 4.3 The compare journeys' grammar untouched (grep `pvt-row`,
  `pvt-base-mark` in `web/tests/journey/` — no rename to re-pin).
- [x] 4.4 `dev lint` ONCE, at the end.
- [x] 4.5 The handoff lists the files-touched (three zones), the
  walk's two dark base-row lines with the composite each prints (the
  neutral blend `#3a4242`, never a teal wash; design 4.2) and the two
  returned findings (design 7) for the master.
