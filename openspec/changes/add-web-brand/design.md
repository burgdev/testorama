# Testorama — Brand v2 + Web Redesign Direction

**Scene sentence (drives both themes):** an SRE scanning a failing CI run on a 27" monitor at 2am in a dim room; the same engineer triaging flaky tests at 10am in a bright open office. Both ship — dark is the default-feeling home, light is first-class.

**Diagnosis of the current UI (from the defect shots):** it is *loud and flat*. Status is painted with solid-filled pills, full-bleed red duration bars, and a floating circular `0` counter; the three panes have almost no elevation separation and faint dividers. The TestOps bar we must beat is the inverse — small status dots, thin segmented bars, generous air, and clear surface layering. The whole move: **drain saturation out of chrome, put elevation and one coherent radius back in, let teal carry identity at the interaction points.**

---

## 1. Brand token set v2

Bind at the semantic seam (layer 2), same as `brand.css`. `--palette-*` stays untouched; statuses stay Allure-true except **broken** (decided override). Neutrals are teal-tinted (hue ~195, chroma ~0.006), never `#000`/`#fff`.

```css
/* ---- brand ramp (teal from logo gradient) + spring --------------------- */
:root {
  --tor-teal-50:  #e9f6f6;  --tor-teal-100: #cdeaea;  --tor-teal-200: #a3d6d7;
  --tor-teal-300: #6cbcbe;  --tor-teal-400: #2f989c;  --tor-teal-500: #0a7f86;
  --tor-teal-600: #046c73;  --tor-teal-700: #03565c;  --tor-teal-800: #063a3e;
  --tor-spring-400: #43d99d; --tor-spring-500: #27ca85; --tor-spring-600: #1fa96c;

  /* motion (confirm current — keep) */
  --tor-motion-fast: 120ms; --tor-motion-base: 200ms; --tor-motion-slow: 320ms;
  --tor-ease-out: cubic-bezier(0.25, 1, 0.5, 1);

  /* spacing: 4/8 grid confirmed */
  --tor-space-1:4px; --tor-space-2:8px; --tor-space-3:12px;
  --tor-space-4:16px; --tor-space-6:24px; --tor-space-8:32px; --tor-space-12:48px;

  /* ONE radius scale (fixes the chip=999 / card=8 / control=4 drift) */
  --tor-radius-control: 6px;   /* inputs, buttons, chips, badges */
  --tor-radius-card:    10px;  /* cards, metadata blocks */
  --tor-radius-pane:    12px;  /* the three panes, report surface */
  --tor-radius-popover: 8px;   /* menus, dropdowns, dialogs */
  --tor-radius-pill:    999px; /* dots + toggles ONLY (never chips) */
}

/* ---- LIGHT (selector must match Allure's light block specificity) ------ */
:root:not([data-theme='dark']) {
  /* elevation: recessed gutter → pane → raised card → overlay */
  --color-bg-canvas:  #e8edee;  --color-bg-primary: #f6f8f8;
  --color-bg-raised:  #fcfdfd;  --color-bg-overlay: #ffffff;
  --color-border-subtle: #e3e8e8; --color-border-default: #cdd5d5; --color-border-strong: #aab5b5;
  --color-text-primary: #15201f; --color-text-secondary: #46514f; --color-text-muted: #6b7675;

  /* teal accent roles */
  --color-intent-primary-bg: var(--tor-teal-600);
  --color-intent-primary-bg-hover: #035b62; --color-intent-primary-bg-active: var(--tor-teal-700);
  --color-intent-primary-on-bg: #f4fbfa; --color-intent-primary-text: var(--tor-teal-700);
  --color-accent-bg-subtle: color-mix(in oklab, var(--tor-teal-600) 10%, transparent);
  --color-accent-border:    color-mix(in oklab, var(--tor-teal-600) 32%, transparent);
  --color-link-text: var(--tor-teal-600); --color-focus-ring: var(--tor-teal-600);
  --color-nav-item-bg-active: color-mix(in oklab, var(--tor-teal-500) 16%, transparent);
  --color-nav-item-text-active: var(--tor-teal-700);

  /* broken → reddish salmon, lightness-distinct from failed (NOT amber) */
  --color-status-broken-text: #a23b38; --color-status-broken-bg: #c25450;
  --color-status-broken-bg-subtle: #fbeceb; --color-status-broken-border: #e8c4c0;
  --color-status-broken-on-bg: #fef4f3;

  --tor-shadow-sm: 0 1px 2px rgba(16,32,31,.06);
  --tor-shadow-md: 0 4px 12px rgba(16,32,31,.10);
  --tor-shadow-overlay: 0 12px 32px rgba(16,32,31,.18);
}

/* ---- DARK (selector matches Allure's dark block) ----------------------- */
:root[data-theme='dark'] {
  --color-bg-canvas:  #0e1414;  --color-bg-primary: #141b1b;
  --color-bg-raised:  #1b2424;  --color-bg-overlay: #212c2c;
  --color-border-subtle: #253030; --color-border-default: #324040; --color-border-strong: #475858;
  --color-text-primary: #e8eeed; --color-text-secondary: #aab4b3; --color-text-muted: #7c8887;

  --color-intent-primary-bg: var(--tor-spring-600);
  --color-intent-primary-bg-hover: #23b679; --color-intent-primary-bg-active: #1a9665;
  --color-intent-primary-on-bg: #06251a; --color-intent-primary-text: var(--tor-spring-500);
  --color-accent-bg-subtle: color-mix(in oklab, var(--tor-spring-500) 12%, transparent);
  --color-accent-border:    color-mix(in oklab, var(--tor-spring-500) 34%, transparent);
  --color-link-text: var(--tor-spring-500); --color-focus-ring: var(--tor-spring-500);
  --color-nav-item-bg-active: color-mix(in oklab, var(--tor-spring-500) 14%, transparent);
  --color-nav-item-text-active: var(--tor-spring-500);

  --color-status-broken-text: #e68a80; --color-status-broken-bg: #8f4a44;
  --color-status-broken-bg-subtle: #33211f; --color-status-broken-border: #5c332f;
  --color-status-broken-on-bg: #2a1917;

  --tor-shadow-sm: 0 1px 2px rgba(0,0,0,.40);
  --tor-shadow-md: 0 6px 16px rgba(0,0,0,.50);
  --tor-shadow-overlay: 0 16px 40px rgba(0,0,0,.60);
}
```

`statusPalette.ts` (Naive, no `var()`): change **broken only** → light `#a23b38`, dark `#e68a80`. Leave failed/passed/skipped/unknown Allure-true.

---

## 2. Component direction (top-5 highest-impact)

1. **Sidebar nav.** Dark rail in *both* themes (`--color-bg-canvas`), color logo mark at top (the single brand moment). Active item = full-width tint pill (`--color-nav-item-bg-active`, radius-control) spanning the row, teal/spring text + icon. **No left side-stripe** (banned). 240px expanded, collapses to a 56px icon rail. Hover = `--color-accent-bg-subtle`.
2. **Results table.** Drain the fill: replace solid status pills with an **8px status dot + plain status-colored label** (dot = `--color-status-*-text`). Row 32px, no zebra; hover `--color-row-bg-hover`; selected row `--color-accent-bg-subtle` with teal text. Duration right-aligned JetBrains Mono, `--color-text-muted`, tabular-nums. Full-bleed red duration bars → a **3px segmented bar** on a `--color-border-subtle` track.
3. **Unified status presentation** — one primitive, three sizes: **dot** (tables/trees), **badge** (radius-control, `*-bg-subtle` + `*-border` + `*-text`, no solid fill — used in pane headers), **counter-bar** (one segmented horizontal bar with inline `label·count` runs, replacing the row of loud pills). Kill the floating circular `0`: show totals as inline count badges in the metadata row. broken is now reddish, lightness-distinct from failed.
4. **Report pane.** Header on `--color-bg-raised`: status badge + mono test name, one `--color-border-strong` bottom divider. Tabs become **underline tabs** (2px teal/spring underline on active, muted inactive) — not filled chips. Error block: tone the maroon down to `--color-status-failed-bg-subtle` + 1px `*-border` + mono body; it should read as a quoted panel, not a saturated slab. Pane lifts off the gutter with `--tor-shadow-sm` + 1px border, radius-pane.
5. **Empty / loading (illustration-free, branded).** Empty = centered, `--color-text-muted` copy + mono logo mark at ~8% opacity + a teal verb link ("Select a test to view its report"). Loading = skeleton rows in `--color-bg-raised`/`-subtle`; shimmer uses `--tor-motion-slow`, static under reduced-motion.

---

## 3. Page-level layout

- **App shell:** dark sidebar (240/56px) · topbar 48px (breadcrumb + global filter input + theme toggle + user) · content region fills remaining. Adopt the PoC **in-box filter chips** pattern (`FilterInput.vue`: key/op/value chips live inside the input) for the global filter.
- **Per-pane scroll law (no global scroll):** `body { overflow: hidden }`; the shell is a flex/grid of panes, each `overflow: auto`. Panes separated by 1px `--color-border-strong` on a `--color-bg-canvas` gutter. Scrollbars: thin (8px), transparent track, `--color-border-default` thumb, inside panes only.
- **Project landing:** *not* an identical card grid (banned). A projects **list/table** — name, last-run verdict counter-bar, pass-rate, updated time, teal hover row. The recent/active project gets a distinct raised treatment; no hero-metric block.

---

## 4. What NOT to change (keep-list)

- Allure-true **pass / fail / skipped / unknown** status hues (only **broken** moves to salmon).
- **IBM Plex Sans + JetBrains Mono**; `font-variant-numeric: tabular-nums` on every table.
- 3-layer token architecture + brand-at-the-semantic-seam; **never touch `--palette-*`**.
- Charts categorical ramp + heatmap + syntax/ANSI (Allure-true).
- **spring** = live/brand moment only, never a status hue.
- Status never by color alone (dot/badge always paired with label); visible focus rings; reduced-motion honored.
- allureIcons primary / Lucide fallback; one icon per concept.
- Logo system (color mark = single brand moment per surface); `assets/brand/` as source of truth.
- 4/8 spacing grid; motion durations/easings (120/200/320, ease-out-quart).

---

*Analysis-only direction document. No files were edited. CSS blocks are copy-pasteable into `web/src/styles/brand.css` (+ `tokens.css` for radius/shadow/motion); `statusPalette.ts` gets the broken-only change. An implementer applies these next.*
