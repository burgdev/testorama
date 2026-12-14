# Parity record — UX overhaul lane E: tokens + icons (2026-11-09)

The durable critic verdict for lane E's parity round, filed with the
change per the allure-parity skill's law ("`.parity/` is GITIGNORED —
pairs are review-time evidence only, regenerable via
`just parity-capture`; the durable record is the critic verdict, filed
under the change"). The E review found this record missing (its minor
#6: "No critic verdict or P2 ledger is filed under
openspec/changes/add-ux-overhaul/ … `tasks.md` E5 only says 'see lane
report'"); this file is the fix. Filed by the E fix round, 2026-11-09.

## Round

- Subject: ux-overhaul lane E — the token migration (57
  status-hue-as-intent declarations → `--color-intent-*`), the TorIcon
  registry reorientation to `allureIcons` (36 concepts package-rendered,
  33 Lucide fallbacks), the 11px/12px ruling classification
  (`--tor-text-min`), on commits `a824039` + review round `cb2872c`.
- Oracle: the vendored AWESOME report on the same seeded run
  (allure-parity skill: parity is measured against awesome's behavior
  and anatomy, wearing our tokens, built from Allure's own components).
- Evidence: `.parity/pairs/2026-11-09T13-05-21/` — 40 PNGs,
  ours-vs-awesome, both themes × 3 viewports, captured through a Vite
  dev server proxying the journey server (transient by design;
  regenerate rather than trust a copy). Unknown-node scans clean both
  sides.

## Coverage (scoped honestly by the review)

Pairs cover the FIVE views: **tree, detail, flat, history, pane-tabs**.
There are NO pairs for the overview, compare, nav or settings icons —
the lane report's "all canonical views" was overbroad (review minor
#6); this record is the correction. Those surfaces' parity claims rest
on construction (the registry renders the package's own icons), not on
captured evidence.

## Critic verdict (vision critic on the pairs)

**No P1.** Lane-E surfaces pass. Verbatim from the critic:

> "Chevrons, close, check, retry render in consistent Allure-style
> line weight, correctly sized, vertically centered"
>
> "no content-level text reads below 12px"

Dark-theme pass also clean — no dark-on-dark icons.

## The six P2 anatomy notes (all PRE-EXISTING report anatomy)

Pre-existing in the report components, untouched by lane E, ledgered
here for the report owner (names verbatim from the critic):

1. **section-header count-pill placement** — the count pill's
   placement in section headers differs from awesome's.
2. **attachment ordinal** — the attachment ordinal treatment differs.
3. **severity chip** — the severity chip's anatomy differs.
4. **3/11-vs-3/10 pagination** — a pagination count display differs
   between ours and awesome.
5. **tab-strip clip** — the detail's tab strip clips its last tabs at
   narrow widths; the same surface is filed as F2 ("the detail's tab
   strip clips its last tabs below ~460px · PRE-EXISTING · FILED") by
   the report-v3 parity critic
   (`archive/2026-11-06-add-report-v3/parity-critic-2026-11-06T04-47-00-c5c6.md`).
6. **test-body glyph** — a glyph in the test body differs.

## Gates that carry this record forward

- `web/tests/torIconRegistry.spec.ts` — registry pinned exactly
  (36 allure + 33 Lucide); every `<TorIcon name=…>`, ternary-result
  `:name` literal, and `icon: '…'` literal in src/ must resolve.
- `web/tests/intentTokenMigration.spec.ts` — explicit-allowlist gate:
  every `--color-status-*` reader must be ledgered (status-TRUE,
  pending-migration, or zone-conflict).
- `web/tests/reportTypeFloor.spec.ts` — the 12px content floor ledger
  (ruling 2, 33 of 59+9 uses).
