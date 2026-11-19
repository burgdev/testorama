# Design: fix-api-ref

## Context

Scalar 1.78 standalone (vendored `docs/assets/explorer/scalar-standalone.js`,
~5 MB, `@scalar/api-reference 1.78.0`). The owner wants the explorer as
an external full-screen page in our brand, and the generated per-tag
pages retired.

## Decisions

### D1 — Raw static page, not a chrome-less zensical page

`docs/api-reference/index.html` is a raw file the build copies
verbatim; the nav links to it as a URL item. Alternative considered:
keep `reference/api/index.md` with a template that strips ALL docs
chrome (the previous lane's mechanism, one step further). Rejected: a
raw file is truly outside the shell (no theme CSS/JS coupling, no
search/sitemap footprint for an app surface), and the empirical check
showed zensical resolves URL nav items per-page — the classic mkdocs
objection (verbatim relative hrefs breaking on nested pages) does not
apply to this engine.

### D2 — Theming via CSS custom properties, not the theme-object config

Scalar 1.78's standalone has no token-object theme config (the config
schema's `theme` is a preset enum; there is no logo option). The
supported seam is the `--scalar-*` custom properties: the presets set
them on `body.light-mode` / `body.dark-mode`, and the generated preset
stylesheet is injected inside `@layer` (`scalar-theme` + tailwind
layers). Unlayered page CSS therefore wins the cascade over every
preset declaration — the overrides are structural, not specificity
fights. Mapping (DESIGN.md semantic table, verbatim values):

| Scalar token | Light | Dark |
| --- | --- | --- |
| `background-1` (page) | `#f6f8f8` primary | `#141b1b` primary |
| `background-2` | `#e8edee` recessed | `#1b2424` raised |
| `background-3` | `#e3e8e8` | `#212c2c` overlay |
| `background-card` | `#fcfdfd` raised | `#1b2424` raised |
| `color-1/2/3` | `#15201f`/`#46514f`/`#5f6b6a` | `#e8eeed`/`#b8c2c1`/`#94a09f` |
| `border-color` | `#cdd5d5` default | `#3a4c4c` default |
| `color-accent` / `link-*` | teal-600 (teal-700 hover/visited) | spring-500 (spring-400 hover) |
| `background-accent` | teal @10% | spring @12% |
| `button-1` | teal-600 / near-white ink | spring-600 / dark ink (ink law) |

Method hues (`--scalar-color-green/red/blue/…`) deliberately keep
Scalar's per-mode dialect: they are the data vocabulary (HTTP methods),
the same way Allure status hues stay Allure-true. Brand identity rides
on the neutral surfaces + teal/spring + type, never on those hues.

### D3 — Fonts: withDefaultFonts false + var re-bind

The config's `withDefaultFonts: false` skips Scalar's Inter/JetBrains
CDN import block AND its `--scalar-font*` assignments
(`--scalar-font-bold/medium/normal` are WEIGHTS — 700/500/400 — and
keep Scalar's values). The page links the docs site's own
`assets/fonts.css` (same woff2 faces) and re-binds `--scalar-font` /
`--scalar-font-code` — one pairing everywhere (DESIGN.md Fonts).

### D4 — The brand bar IS Scalar's header hook

No logo option exists in the config, and Scalar's internals are
hash-scoped (no stable selector to hang a logo on). The
`--scalar-custom-header-height` variable is Scalar's official "content
above the app" hook (its sticky offsets, sidebar height, and mobile
drawer already subtract it). The 52px bar consumes it: mono mark
(currentColor, 1.5rem — an `<img>` cannot inherit text color, so the
SVG is inlined), wordmark, scope label, theme toggle, and a Docs exit
link. The label collapses under 640px.

### D5 — One theme writer: the brand-bar three-way toggle

Scalar's color-mode store (`Uln`) also writes body classes: it follows
the OS with its own matchMedia listener, persists its own localStorage
key, and a watcher re-asserts its state on changes — two OS followers
can fight (observed: an explicit page choice reverted by the store's
OS watcher). Resolution:

- The page boots with the resolved mode (`darkMode` in config) and
  pre-paint body classes (no FOUC).
- Explicit light/dark choices are PINNED via `forceDarkModeState`
  (the store's `overrideColorMode`): the store then never re-asserts
  the OS value over the visitor's choice.
- System mode sets no pin; both followers agree on every OS flip.
- Scalar's own toggle is hidden (`hideDarkModeToggle`); the toggle
  persists under `tor-api-theme`, cycling system → light → dark with
  the docs' lucide icons and "Switch to …" labels.
- `updateConfiguration` (the instance handle from the manual
  `window.Scalar.createApiReference` boot) keeps Scalar's reactive
  config aligned; the classes themselves flip through the page CSS
  (all `--scalar-*` are body-class scoped).

### D6 — Spec URL from the bundle's src

The page derives the spec URL from the bundle script's own (absolute)
src — the spec always sits next to the bundle, under any base path —
carrying over the previous landing page's rewrite-proof pattern
instead of hard-coding a server-relative path.

### D7 — The generated pages retire; the grammar relocates

`cmd/gendocs-api` leaves the docs build (justfile-only change; the Go
tool's deletion is the flagged Go-zone follow-up — its
`TestCommittedWrappersNotDrifted` fails by design once the wrappers
are gone). The `?dims=` filtered-datasets grammar was the generated
pages' last unique content; it moves verbatim to
`reference/query-language.md` — its third home (retired how-to page →
generated reports page → the query reference, where filter grammars
live).
