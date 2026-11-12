# Tasks - fix-light-row-tint

- [x] 1. `.trow.selected` background → `var(--color-row-bg-selected)`
      (awesome's own selected-row token; light 1.009 → 1.181, dark stays
      in family at 1.298) + `.trow.selected:hover` →
      `var(--color-row-bg-selected-hover)` so hover feedback survives on
      the selected row. 2px `--tor-row-accent` left edge unchanged.
- [x] 2. Component docblock + CSS comments carry the measurement record
      (the badge review's 1.009 finding and the new numbers).
- [x] 3. Gates: `pnpm vue-tsc -b` + `pnpm vitest run` (reportV3/badge
      specs + the full suite) green; sweep contrast law unaffected
      (translucent band, walked past; honest composite 13.3:1/11.5:1).

## Critic round (parity pairs, 2026-11-12 `.parity/pairs/2026-11-12T03-17-12/`)

- LIGHT (tree-selected vs awesome-selected): our selected row now
  "clearly distinguishable — full-row tint subtly darker than the page
  background" + the 2px status left edge; the old 1.009 invisibility
  is gone. Oracle-side caveat: the awesome capture's tree pane was
  COLLAPSED (a pre-existing gap in `parity-capture.mjs` — it never
  expands awesome's layout toggle), so the oracle half of the
  `*-selected` pairs is invalid; reported to the harness owner, not
  fixed here (outside this lane's zone).
- DARK: "a neutral, achromatic lift of the base background… not a
  saturated or colored highlight", findable at a glance — the
  owner-approved subtle-lighter-fill anatomy unchanged.
- Noted, out of scope (owner-approved in fix-status-styles): the status
  hue of the 2px left accent; a critic unfamiliar with that ruling
  reads it as "failure-ish". Verdict/hue stay as the owner decided.
- The light critic's "semibold label" aside was a misread — the dark
  pass confirms text weight unchanged, and the CSS pins it.
