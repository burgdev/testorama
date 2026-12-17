# Design: fix-popup-guard-hardening

All numbers below were measured for this spec in Node 24.13.0 and in
headless Chromium 160.0.8195.19 (Playwright 1.66.0) on the vendored Awesome
mount (3.34.1) served by a build of `main` `c9f19c48`, the guard replayed
verbatim from that commit's `internal/reports/shell.go` (`openGuardBody`,
md5 `a4676aca…`) and the candidate swapped into the SAME boot slot by
response rewriting, the document's order untouched. Evidence:
`/home/tobias/.tmp-ci/popup-hardening-spec-logs/` (`10-url-probe.out`,
`30-browser-probe.out`, `31-own-prop-probe.out`, `40-mutants-probe.out`).
Nothing left the box: every request was routed, the host stubbed.

## 1. The guard as it stands, and the three roads

The shipped rule (`openGuardBody`): `undefined`, `null` and a raw `""` are
refused; anything else is parsed as `new URL(String(url), location.href)`
inside a try (a throw or a parse failure refuses); `about:` by protocol and
`hostname === "trace.playwright.dev"` refuse; `window.open` alone is
wrapped.

| on the mount's document | the shipped guard | the native (control) | the candidate |
|---|---|---|---|
| `window.open("https://trace.playwright.dev./", "_blank")` | a window; a popup; a request to the host | the same | null; nothing |
| `…dev%2e/`, `…DEV./`, the ideographic stop, `…dev../` | the same | the same | null |
| `window.open(new String(""), "_blank")`, `window.open([], "_blank")` | a window; an `about:blank` popup | the same | null |
| `window.open({ toString() { throw } }, "_blank")` | null (swallowed) | throws | throws |
| `document.open("https://trace.playwright.dev/", "_blank", "")` | a window; a popup; a request to the host | the same | null |
| `document.open("", "_blank", "")` | a window; an `about:blank` popup | the same | null |
| `document.open()` — no argument | the document (not wrapped) | the document | the document |

Under the shipped guard the trace action itself stays refused (0 popups, 0
requests, the viewer's dialog) and under the candidate it stays so.

## 2. Cure 1 — the host after normalization

WHAT THE PARSER KEEPS in `hostname` (identical in Node and Chromium on
every row):

| written | `hostname` | after the guard's normalization |
|---|---|---|
| `https://trace.playwright.dev/` | `trace.playwright.dev` | the host |
| `https://trace.playwright.dev./` | `trace.playwright.dev.` | the host |
| `https://trace.playwright.dev%2e/` (and `%2E`, `%2e%2e`, `dev.%2e`) | `trace.playwright.dev.` (and `dev..`) | the host |
| `https://trace.playwright%2edev/`, `https://trace%2Eplaywright%2Edev/` | `trace.playwright.dev` | the host (already: an inner percent dot is decoded) |
| `https://TRACE.PLAYWRIGHT.DEV./` | `trace.playwright.dev.` | the host |
| `https://trace.playwright。dev/` (U+3002; U+FF0E and U+FF61 alike) | `trace.playwright.dev` | the host (already: mapped to a dot) |
| `https://trace.playwright.dev。/` | `trace.playwright.dev.` | the host |
| `https://trace.playwright.dev../`, `…dev.../` | `trace.playwright.dev..`, `…dev...` | the host |
| `foo://TRACE.PLAYWRIGHT.DEV./` — an opaque host | `TRACE.PLAYWRIGHT.DEV.` | the host |
| `foo://trace.playwright.dev%2e/` — an opaque host | `trace.playwright.dev%2e` | the host |
| `https://trace.playwright.dev:443./`, `…dev%252e/` (double-encoded) | does not parse | refused (as before) |
| `https://trace.playwright.dev@evil.example/`, a subdomain, a look-alike | `evil.example`, the other | not the host |
| `https://trace.playwright..dev/` (an empty label) | kept as written | not the host |
| `https://127.0.0.1./`, `https://[::1]/` | `127.0.0.1`, `[::1]` | neither |

THE RULE: `parsed.hostname`, lower-cased, then stripped of its trailing
dots and percent-encoded dots (one or more), compared with
`trace.playwright.dev`. The lower-case first, because a special scheme's
host is folded by the parser and an opaque host's is not; both dot shapes,
because the parser decodes a percent-encoded dot under every scheme that
reaches a host by the network and keeps it under an opaque one — no
non-special scheme reaches a host, but the rule says "whatever the scheme"
and stays whole. Nothing else moves: what was not the host stays not the
host.

## 3. Cure 2 — the string value, once

`new String("") === ""` is false; `String(new String(""))` and `String([])`
are `""`. The guard keeps `undefined` and `null` as the absent destination,
then converts ONCE — `String(url)` — OUTSIDE the try that guards the parse,
tests the VALUE (`=== ""`), and parses the value. So a boxed empty string,
an empty array and an empty `toString` result are the empty destination.

WHY OUTSIDE THE TRY: the shipped guard returns null for a destination whose
conversion throws, where the native throws to the caller (measured: a
`RangeError` propagates, nothing opens). The guard's law is that every
other open is the browser's own; a refused-by-exception read is the
browser's, and nothing opens either way. A symbol is unchanged by this:
`String(Symbol())` is a relative URL, the native's own TypeError follows.

## 4. Cure 3 — `document.open`, by argument count

WHAT CHROMIUM DOES (a control document, each call in a fresh document):

| arguments | the call | what happens |
|---|---|---|
| 0 | `document.open()` | the classic form: the document comes back, a write lands; no window |
| 1 | `document.open("text/html")`, `("")`, even `(host)` | the classic form; no window |
| 2 | `document.open("text/html", "replace")`, `("", "_blank")`, `(host, "_blank")` | the classic form; NO window |
| 3 | `document.open(host, "_blank", "")` | the window-open form: a `Window` comes back, a page opens, the host's request leaves |
| 3 | `document.open("", "_blank", "")`, `("#x", "_blank", "")` | the window-open form: an `about:blank` page |
| 4 | `document.open("", "_blank", "", "x")` | the window-open form |

THE RULE: the same `refused` reads `document.open` when it is called with
THREE OR MORE arguments; with fewer the call goes to the native unread.
Exactly three would leave the four-argument call open (M9c); every call
would hand null back to the classic form (M9b).

WHERE THE WRAP LIVES: an own property of the document that boots the viewer
— in Chromium `document.open` lives on `Document.prototype` — the native
kept in the closure. It survives the classic form, which keeps the same
document object (measured: after `document.open()` a three-argument call to
the host is still refused). It is carried by every document that BOOTS
THE SHELL — a same-origin window the mount opens to the mount's own
document (the `#x` shape of `31-own-prop-probe.out`) — because the guard
boots there, never because of a shared renderer: a same-origin window
opened to any other document carries neither wrap (measured in the spec
review, `popup-hardening-review1-logs/20-chromium-replay.out`, F: the wrap
absent, the host's three-argument call not refused), and so does a realm
the viewer's code makes LATER — a fresh same-origin iframe's document, with
its own `Document.prototype` — the class the first design's §3 and §7
name, bounded by P10 and the re-vendor's re-read. Hence P12 opens its
window TO the mount's own document and witnesses the wrap there first.

THE SHIPPED VIEWER never calls `document.open`: zero sites in the vendored
tree's 117 files (8.19 MB of JavaScript). The classic form is therefore a
non-goal for the viewer's OWN use; P12 pins the law's sentence ("with fewer
it is the browser's own") so a wrap mis-keyed on every call cannot hide.

## 5. The order in the boot slot — unchanged

One script, in the same slot as before: after the base-URL pinner, before
the bundle's classic `<script src>`, nonce'd on the served mount and bare
in the export's `index.html` — both outputs of the one `ShellHTML`
(`serveShell` calls it with a nonce, `export.go` without). P1's order,
nonce and presence assertions stay; its law strings move with the body
(the normalized host compare, `document.open`). The viewer's open sites
read `window.open` at the call (3.34.1's five: the trace opener, the
Environments tab's `#id`, the history bar, the image modal's `globalThis`
blob tab, mermaid's `_self` — dead under `securityLevel: "strict"`).

## 6. What stays the browser's own (measured under the candidate)

| on the mount's document | under the candidate |
|---|---|
| `window.open("#leg", "_blank")` — the Environments tab's shape | a window; a popup on the mount's origin |
| `window.open(blobURL, "_blank")` — the image modal's tab | a window; a popup |
| `window.open(loopback, "_blank", "noopener,noreferrer")` — the history bar's shape | null by noopener's own return; the popup opens and its request is counted |
| `window.open(" ", "_blank")` — the document's own URL | a window; a popup |
| `window.open("about:blank", "_blank")` | null (the letter's refusal, unchanged) |
| `window.open("https://www.trace.playwright.dev/", "_blank")`, the host in the userinfo | a window; a popup (not the host) |
| the trace action clicked | refused: the viewer's dialog, 0 popups, 0 requests |
| the result's issue link (an anchor), the attachment's download | the popup opens and is counted; the download starts |

## 7. The pins and their mutants, measured

Each cure reverted ALONE in the candidate, on the vendored mount
(`40-mutants-probe.out`; PASS = the pin holds); the M7b and M8c columns,
the live open and P12's witness in the spec review, on a control document
carrying the candidate (`popup-hardening-review1-logs/20-chromium-replay.out`,
`21-chromium-mutants-odds.out`):

| pin | candidate | M7 no normalization | M7b no lower-case | M8 raw empty test | M8b throw swallowed | M8c no absent test | M9 no wrap | M9b every call | M9c exactly three |
|---|---|---|---|---|---|---|---|---|---|
| the live open: a same-origin `window.open`, a three-argument `document.open` to a same-origin URL | pass | pass | pass | pass | pass | pass | pass | pass | pass |
| P7 the dotted host, the percent dot | pass | RED | pass | pass | pass | pass | pass | pass | pass |
| P7 the upper-case opaque host (the case folded) | pass | RED | RED | pass | pass | pass | pass | pass | pass |
| P8 the boxed string, the empty array | pass | pass | pass | RED | pass | pass | pass | pass | pass |
| P8 an absent destination, `undefined` and `null` | pass | pass | pass | pass | pass | RED | pass | pass | pass |
| P8 the throwing conversion | pass | pass | pass | RED | RED | pass | pass | pass | pass |
| P9 three arguments, the host and the empty string | pass | pass | pass | pass | pass | pass | RED | pass | pass |
| P9 four arguments | pass | pass | pass | pass | pass | pass | RED | pass | RED |
| P12 the classic form, in a window to the mount's own document, the wrap witnessed first | pass | pass | pass | pass | pass | pass | pass | RED | pass |
| the standing legs (the exact host, `about:blank?x`, the same-origin open) | pass | pass | pass | pass | pass | pass | pass | pass | pass |

M8 puts the conversion back inside the try as well as the raw test, so it
reds P8's throw leg with M8b. A pin reads the RETURN of the classic form,
never a landed write alone:
`document.write()` on a loaded document opens it natively by itself, so a
write would prove nothing (measured: M9b writes and still returns null).

## 8. The zone

`internal/reports/shell.go` (the guard's body, its comment, the D6
comment); `internal/reports/shell_open_guard_test.go`,
`internal/server/it_reports_test.go`, `internal/offline/export_test.go`
(P1's law strings); `web/tests/journey/awesome-trace-opener.e2e.ts` (the
new cell beside the two standing ones, their bodies unchanged; the header
comment's mutant list); `internal/reports/vendor/awesome/VENDORED.md` (D6's
two sentences). OUT OF THE ZONE: `internal/server/routes_reports.go` (the
header is untouched), `internal/reports/shell_mirror_test.go` (its D6
strip finds the guard by `window.open` and `"trace.playwright.dev"`, both
still in the body — it needs no move), `uiBaseCSP`/`uiCSPWith` and the
nginx confs, the vendored bytes, `web/src` (no pixel moves), `docs-site/`
(the reader's surface is unchanged), the two standing cells' bodies.
