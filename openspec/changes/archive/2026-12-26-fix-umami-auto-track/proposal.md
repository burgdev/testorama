# Stop Umami's own tracking, and send route names through the shim

## Why

The analytics spec says: "No user identifiers, no test data content, no
project/run/test names." With Umami configured, the web UI breaks that today.

- The injected tag carries `data-auto-pageview="false"`. Umami's tracker reads
  that attribute only from v3.2.0 on; its switch in every version is
  `data-auto-track`. So with any tracker before v3.2.0 the tracker's own
  tracking is on, and from v2 on it reports each history change with the
  resolved path, which holds the project's name and the run's id.
- The shim has never delivered a page view. The server's tag runs after the
  bundle's script (both deferred, in document order), and the shim looked for
  `window.umami` once, at import. Correcting the attribute alone would
  therefore leave Umami with no data at all.
- The shim's named events would carry the path and the title once the shim
  reaches the tracker: `umami.track(name, props)` sends the tracker's whole
  payload. No code calls them today.

Seen in Chromium at the base, with the v2.9.0 tracker served by a local stub:
every send carried a resolved path under `/projects/<name>/`, and none carried
a route name.

Tracker sources read: v1.40.0, v2.0.0, v2.0.1, v2.1.0 to v2.10.0, v2.13.2,
v2.17.0, v2.19.0, v2.20.0, v3.0.0, v3.1.0, v3.2.0, v3.3.1, v3.4.1 and v3.5.1.
The server's `/api/send` was read at v2.1.0, v2.9.0, v2.20.0 and v3.5.1.

The owner's words: none quote this defect. It was found while specifying
`add-page-titles`, which must not land before this change: a page title would
put the names of projects, runs and tests into the tracker's payload.

## What Changes

1. **Umami's tag says `data-auto-track="false"`.**
2. **The shim sends through the tracker's function form** and builds the
   payload from an allowlist: no title, no path, no referrer.
3. **The shim finds the tracker when it sends**, and holds what was sent before
   the page's `load` event.
4. **The docs** name the oldest supported tracker (v2.1.0) and say that data
   recorded by earlier builds holds resolved paths.
5. **A settings page view names only a known section**: any other `?section=`
   value stays in the browser.

Item 3 goes past the defect's first description, which did not know the shim
never reached the tracker. It is in this change because items 1 and 2 without
it turn Umami analytics off.

## What does not change

- The Plausible adapter, its tag and when it is looked up. Its defects are
  below.
- The server-side forward for the terminal UI.
- The CSP, the config keys, and the default of zero telemetry.

## Capabilities

- `analytics`: the requirement "Auto-pageview disabled, route names only
  (data-content ban)" is MODIFIED, carried whole, with the attribute named, the
  Umami send stated and five scenarios added.

## The small class's entry list (A20)

- Ten files at most, tests and this folder counted: eleven, listed in
  `tasks.md`. The eleventh is `web/tests/spaceRouting.spec.ts`, whose page-view
  cell stubs Umami and must take the function form. The change stays in the
  class by ruling: its spec and code have had their full review.
- No migration, route, response field, permission or storage format.
- No new screen or control. No pixel moves: the code review alone (A18).
- The security line does not clearly hold: nothing in auth, CSP or input
  handling changes, but the change decides what leaves the reader's browser.
  The review is at the security tier for that reason.

## Not in this change

Each is a queue line.

- **Plausible (S).** The shim never reaches Plausible either (the same order of
  scripts), and with a manual script nothing else sends, so nothing leaks today
  and nothing is recorded. Making it reach the script needs more than the
  lookup: Plausible's script sends `document.referrer` with every event, which
  is a resolved path after a new tab or a reload from inside the app, and a
  named event without `u` sends `location.href`. Read at Plausible's v2.1.0 and
  current tracker sources.
- **Plausible's combined variants (S).** `script.manual.outbound-links.js` and
  `script.manual.file-downloads.js` pass the boot check and send clicked link
  URLs on their own.
- **The settings section in Umami (XS).** From v2.20.0 on the server parses the
  route name `settings:labels` as a URL and records `labels`.
- **A same-origin Umami (XS).** A tracker proxied under the app's own origin
  receives the full page URL in the `Referer` request header, which no payload
  rule can remove.
