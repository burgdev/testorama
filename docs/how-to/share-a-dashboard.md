# Share and embed dashboards

Dashboards are URL-first: every state that matters travels in the query
string, so a link reproduces exactly the board the sender saw. This
page covers the same-origin surfaces — fullscreen boards, TV/kiosk
mode, and single-widget embeds. Cross-origin **share links** (secret in
the URL fragment, scoped read-only principals, server-evaluated data)
are a planned slice; today an embed needs the viewer to be logged in to
the Testorama origin.

## The fullscreen board

Open `⛶` in the board tab strip (or **Open fullscreen** in a tab's
context menu) — the board re-renders at `?nav=0` with no application
chrome: no sidenav, no topbar, no tabs. A slim 40px header carries:

- the board name;
- the active filters as **read-only chips** (management sees what they
  are looking at);
- a **last updated** stamp with a live dot while auto-refresh runs;
- **Exit** (back to the normal view, filters preserved) and
  **browser fullscreen** buttons.

The URL keeps every query parameter, so a filtered board opens
fullscreen exactly as shared:

```text
/projects/{project}/dashboards/{id}?nav=0&v.label.platform=im910
```

## TV / kiosk mode

Add `&tv=1` for a wall screen:

```text
/projects/{project}/dashboards/{id}?nav=0&tv=1&refresh=60
```

- the board scales up 1.25× (text, KPI values, chart fonts);
- every interactive affordance hides (no context menus);
- the header auto-hides after three seconds without pointer movement
  and returns on any movement (keyboard focus always keeps it visible);
- `refresh` (seconds, minimum 30) drives auto-refresh; a finished
  testrun in the project refreshes the board immediately through the
  live event stream.

## Auto-refresh

The ⟳ control in the board tab strip offers
**Off · 30s · 1m · 5m · On run finish**. The choice rides `?refresh=`:

- `?refresh=30` (seconds, minimum 30) — a fixed cadence;
- `?refresh=run` — refresh only when a testrun finishes;
- `?refresh=off` — never (useful to silence a board whose stored
  default is on);
- no parameter — the board's stored default applies
  (dashboard settings → Auto-refresh).

## Focus one widget in place

A widget's `⋯` menu → **View larger** renders that widget across the
full board area (`?focus=<wid>`) while the filter bar stays active — a
route state, not a modal. Esc or Back returns to the whole board.

## Embed one widget

The widget menu's **Copy embed code** builds a same-origin iframe
snippet:

```html
<iframe
  src="https://testorama.example/projects/demo/dashboards/dsh_abc/widgets/w1?nav=0"
  width="600" height="320" frameborder="0"
  title="Pass rate"></iframe>
```

The widget page:

- renders the widget edge to edge, one optional title bar
  (`?title=0` hides it);
- inherits the board's filter grammar — `?v.<key>=`, `?filter=`,
  `?from`/`?to=` — composing them exactly as the board does;
- inherits the refresh cadence (`?refresh=`) and can force its scheme
  with `?theme=light|dark` (default: follow the viewer).

### What is allowed

- **Same-origin embeds** work today: an iframe, tab, or internal page
  served by (or same-origin with) the Testorama host. The viewer's
  session cookie authenticates; every visibility rule, scope check,
  and standing filter applies exactly as if they opened the board.
- **Cross-origin embeds** (Confluence, wikis, logged-out TVs) are
  blocked — by the `frame-ancestors 'self'` content-security policy
  and by cookie rules. We do not put API keys in URLs; share links
  (a later slice) are the supported cross-origin path.
