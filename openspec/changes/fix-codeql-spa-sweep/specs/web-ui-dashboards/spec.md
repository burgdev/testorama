# web-ui-dashboards Specification (delta)

## MODIFIED Requirements

### Requirement: Focus in place and the single-widget embed
The widget `⋯` menu SHALL offer **View larger** (view mode; never in TV mode or on a solo surface), pushing `?focus=<wid>`, that widget rendering across the full board area with the filter bar still active (a route state, never a modal), and Esc or Back returns (a visible exit rides the focus bar; an Esc-only exit is an a11y hole). It SHALL also offer **Copy embed code**, building the same-origin iframe snippet for the widget's standalone page. The standalone route `/projects/:p/dashboards/:id/widgets/:wid` (name `board-widget`, meta.bare) SHALL render ONE widget edge to edge (fetching ONLY that widget) and SHALL name it ONCE: the optional title bar (`?title=0` hides it) carries the title and the widget card's own title yields. When the page is the top document (`window.self === window.top`) the title bar SHALL start with a link reading "‹ <board name>" to the board carrying the page's own filter params and `focus=<wid>` (never `title` nor `theme`); the way-back link SHALL also omit the prototype-chain keys (`__proto__`, `constructor`, `prototype`), leaving both `Object.prototype` and the resolved route query's prototype intact and preventing inherited properties or `constructor` native-function text from leaking into the board link; inside a frame the link SHALL NOT render. The page SHALL inherit the board's URL filter grammar (`?v.*`, `?filter`, `?from`/`?to`, the same client-side composition; the server boundary still ANDs on top) and the refresh cadence, and `?theme=light|dark` SHALL force the scheme while the surface is open (restoring the viewer's mode on leave). The tab-strip fullscreen controls (the ⛶ button and the context-menu item) SHALL navigate to the board's zen.

#### Scenario: The widget route inherits the filters
- **WHEN** the widget URL carries ?v.label.platform=im910&filter=env==prod
- **THEN** the single widget request composes (pinned);(quick);(ad-hoc) exactly as the board would, and only that widget is fetched

#### Scenario: The widget page names its widget once and offers its way back
- **WHEN** a viewer opens the standalone widget page as a tab of its own
- **THEN** one title prints (the bar's), and the bar starts with a link to the board at `?focus=<wid>`

#### Scenario: The way back reaches the coarse floor
- **WHEN** the page renders at 390px under a coarse pointer
- **THEN** the link's hit area sweeps 44px tall from `elementFromPoint` (the title bar grows to host the band), and a tap below the link's text returns to the board; under a fine pointer the bar keeps its height

#### Scenario: An embed carries no way back
- **WHEN** the same page renders inside a same-origin iframe
- **THEN** the title bar prints no link to the board

#### Scenario: Focus returns
- **WHEN** a focused widget receives Esc (not consumed by an open menu) or the focus bar's exit, or Back
- **THEN** the full board renders again with no refetch (the data never left)

#### Scenario: The widget back link omits prototype-chain keys
- **WHEN** the standalone widget route carries `constructor`, `prototype`,
  or an own `__proto__` entry alongside valid filter params
- **THEN** the way-back link keeps `focus=<wid>` and the valid filter
  params, omits `__proto__`, `constructor`, and `prototype`, leaves both
  `Object.prototype` and the resolved query's prototype intact, and leaks
  neither inherited properties nor `constructor` native-function text into
  the board URL
