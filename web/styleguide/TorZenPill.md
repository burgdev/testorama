# TorZenPill

Zen's one explicit exit — the "Exit zen" pill. Zen itself is not a
component: it is `composables/useZen.ts` (the URL law) plus the
`.shell.is-zen` class (App.vue hides the side nav, the top bar and
the bottom bar — nothing else). The pill is the visible affordance.

## When to use it

App.vue renders the pill inside the full shell whenever
`useZen().active` — never inside the embed branch ("zen inside embed
is a no-op: embed already has no chrome, and the pill is not
rendered"). Surfaces never render their own.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `label` | `string` | `'Exit zen'` | the accessible label |

Emits `exit` — the host (App.vue) wires it to `useZen().exit()`.

## The contract

- **Top right; bottom right above the safe area on compact** (§7.6).
- **The idle law**: fades to 40% opacity after 2s idle; back to full
  on pointer move or focus; ALWAYS in the tab order (opacity only —
  never `visibility`, never `display`).
- Enter zen: a toolbar button, the `f` key (the key registry,
  suppressed in text fields), a pushed `?zen=1`. Exit: the pill, `f`,
  Esc when no layer is open above, Back.
- **Exit without duplicate entries**: `router.back()` when the
  previous entry is the same route without the chrome-off state, else
  `replace` with the flag dropped (an alias exit drops only the
  chrome-off part — `nav=0` — and keeps `full=1`/`tv=1`).

## The hook a zen surface may reserve

The pill's root carries `.tor-zen-pill` (improve-dashboards-2 R1.4):
the hook a zen surface reads to keep the pill's corner free. The board's
two zen rows (the tab strip's and the bare bar's) end with a trailing
spacer whose min-width is the pill's box plus its right inset, read by
`components/dashboards/zenPillReserve.ts` — a runtime `:style` binding,
never a token; 0 at 640 and below (the pill sits bottom right there)
and while no pill renders. A second zen surface needing the reserve
moves the read INTO the pill (the extraction threshold), never copies
it.

## Where zen exists

`ZEN_ROUTES` (`lib/chromeFlags.ts`): the report, the defects surface,
a dashboard board (with `&tv=1` for the TV scale), compare — plus
`/_styleguide` (the harness surface). Settings and lists of lists do
not get zen. Toasts queue during zen (S-L).
