# Add the design system: ui/ primitives, the EntityId flagship, the style guide, the visual refresh, the motion system, and the navigation/presentation layer

## Why (the owner's words, verbatim)

2026-11-21: "I think there are many cases in the web ui where we could
share components or at least styles. I miss a clear style guide.
Should we develop and add this? Or is it there already? E.g. short
ULID should have one component, always render same, and optional show
tooltip on click or hover. Tooltip of course depends on ULID type,
each tooltip it self might come from another component and so on. Try
to reduce any code duplication and assure proper design language over
all. Use heavily ux designer (opus) for this? Review and decisions .."

2026-11-21 (extension): "If you do that you can also improve the
design as well. Make it look modern, still simple, but "cool". Also
make sure animations are properly used."

2026-11-21 (extension #2): "There needs also a proper open/back/close
(overview) system. And when and how to show dialogs/fullscreens or
"zen" modes. This is not well defined currently."

2026-11-21 (extension #3, on five follow-up areas): "This are all
good, send it to opus as well."

The audit (DESIGN.md §1) found: the ULID display law implemented six
times and rendered at ~45 sites with ten class names, seven front-cut
violations of rule 9 and several raw full ids; three popover engines
plus 18 hand-rolled click-outside implementations; 11 direct clipboard
calls, only one of which works over plain http; drifted status label
and defect tone maps; 20 pager footers with five copy variants; the
dangling-separator bug class; 68 ad-hoc inline empty states. On motion
and visuals: 11 raw motion values that bypass the reduced-motion
tokens (reduced motion is broken there), 5 layout-property
transitions, 23 local keyframes (4 separate shimmers), a faux 650
weight, five tracking values for one eyebrow style, a pure-white light
overlay. Tokens and CSS laws exist; the component layer, the
inventory and the style guide do not.

## What Changes (web only)

1. **The tier model** (DESIGN.md §2): T0 tokens · T1 `.tor-*` CSS laws
   · T2 `web/src/components/ui/Tor*` domain-free primitives · T3
   domain composites · T4 views. Imports only point down.
2. **New libs:** `lib/entityId.ts` (one formatter, kind registry),
   `lib/clipboard.ts` (secure-context fallback), `lib/stateTones.ts`,
   `EMPTY_VALUE` in `lib/format.ts`, one status label map.
3. **New primitives:** `TorEntityId` (the flagship, §3), `TorPopover`
   (wraps Naive `NPopover`), `TorCopyButton`, `TorLoadMore`,
   `TorMetaLine`, plus `.tor-empty-note` and `.tor-eyebrow`.
4. **Entity cards** (`components/entity/`): one frame plus
   per-kind cards (defect, run, case, suggestion, link) behind a lazy,
   injected registry; `DefectTooltip` generalized, then retired.
5. **The style guide:** `web/STYLEGUIDE.md` (normative) plus a living
   `/styleguide` route (pure fixtures, theme / parity-scale / 390px
   toggles), kept true by `web/tests/designSystemLaw.spec.ts` (14
   laws, ratchet allowlists that only shrink).
6. **The visual language refresh** (§5): flat hairline panes with
   shadows only on floating layers; spring = live; a 400/500/600
   weight ladder with tracking tokens; the two-tone id chip; the halo
   focus ring; the chart language; dense rows without zebra stripes.
   The status palette, the report parity scale and the embedded viewer
   are untouched.
7. **The motion system** (§6): duration, easing, distance and scale
   tokens; feedback / reveal / spatial / data / ambient tiers; an
   explicit "never animate" list; a token-enforced reduced-motion law;
   transform/opacity-only performance floors with a 60fps journey
   probe; one shared keyframe set and `<Transition>` presets.
8. **Navigation and presentation** (§7): three open verbs (navigate,
   select, layer); the overview as a URL destination; one layer stack
   owning Esc, Back, focus and `inert`; the URL law for open states;
   the presentation ladder (peek, inline, pane/sheet, dialog,
   fullscreen, zen) with a per-rung contract; zen as `?zen=1` on the
   same route; the survey of today's surfaces mapped to the ladder.
9. **Quality follow-ups** (§8): axe + visual baselines + the key
   registry + live-update patterns IN this change; scale, the full
   a11y audit and the command palette as their own changes.
10. **Migration** zone by zone (defects · runs/cases/milestones ·
   report/compare · filters/nav/dashboards/settings), then a relocation
   slice that moves the existing generics into `ui/`.

## Carried owner requirements (rule 7)

| Owner wording | Where it lands |
|---|---|
| "short ULID should have one component, always render same" | `TorEntityId` + `lib/entityId.ts`; gates L1/L2 |
| "optional show tooltip on click or hover" | `action="card"`: hover preview (fine pointers) + click/tap pin, §3.4 |
| "Tooltip of course depends on ULID type, each tooltip it self might come from another component" | `components/entity/cards/*` behind the EntityCard frame, §3.5 |
| "reduce any code duplication" | the §2.3 primitives + the zone migrations + ratchets |
| "assure proper design language over all" / "I miss a clear style guide" | `web/STYLEGUIDE.md` + `/styleguide` + `designSystemLaw.spec.ts` |
| "Use heavily ux designer (opus)" / "Review and decisions" | the design document is opus-authored; opus code + UX review on S1b/S2/S3 |
| "Make it look modern, still simple, but "cool"" | §5 visual language |
| "make sure animations are properly used" | §6 motion system, gates L10 to L12, the perf probe |
| "There needs also a proper open/back/close (overview) system." | §7.1 to §7.4: the three verbs, the overview destination, the layer stack, the URL law; gates L15 to L19; slice S-N |
| "And when and how to show dialogs/fullscreens or "zen" modes. This is not well defined currently." | §7.5 to §7.8: the ladder and its contract, zen defined, desktop/compact swaps, the survey with its migrations |
| "This are all good, send it to opus as well." (the five follow-ups) | §8: a11y gate IN + `audit-web-a11y`; `add-web-scale`; key registry IN + `add-command-palette`; visual baselines IN; live updates IN (S-L) |

## Open owner calls

DESIGN.md §11: the `RES-` result prefix; `/styleguide` in release
builds; the null mark; hover preview on card ids; relocation timing;
retiring pane shadows; who runs real screen-reader passes; scale vs
design-system priority; visual baselines in git; the zen key and name.
Each has a default that ships if unanswered.

## Follow-up changes this spawns (DESIGN.md §8)

- `add-web-scale`: measure the client on `examples-huge` at 4x
  throttle with per-view budgets, then virtualize what fails (the
  report tree is unvirtualized today). It can start now, in parallel.
- `audit-web-a11y`: keyboard-only journeys, screen-reader passes on
  the six key pages, the fix list. After S7.
- `add-command-palette`: a server name index plus the Ctrl/Cmd+K
  palette on the ladder's dialog-class contract. After S-N.

## Impact

- Web only. No API, Go or schema change. The cards use the existing
  defect, testrun, testcase, suggestion and link read endpoints.
- `web/package.json`: one devDependency, `@axe-core/playwright` (S2
  owns it). Naive and the Allure package are already dependencies.
- `justfile`: one appended `visual` recipe (S2).
- Shared wiring: `router/routes.ts` (S2 route + Back guard, S-N),
  `App.vue` (zen chrome, S-N), the `ENTITY_CARDS` provide in
  `main.ts`/`App.vue` (S3), the synced
  `internal/reports/assets/brand.css` copy (S1b, if brand.css values
  change).
- Sequencing: S4 after `fix-mobile-defects-comments`, S5 after
  `fix-case-view-parity`.
- Docs: `web/STYLEGUIDE.md` (contributors); root `DESIGN.md` gains a
  "Components" pointer and the superseded pane-lift line is updated;
  AGENTS.md gains one hard-rule line in S7. No user-facing docs page
  (no user-visible feature).
