# Fix: the owner round - nav rail orientation + the HTML attachment preview

## Why (owner reports, verbatim, 2026-11-10)

1. "Why is normal left navbar text right oriented? Should be left."
   "Use a square with small radius for the mini/normal toggle. In mini
   view you can then use a small offset from the line, so it is not as
   close to the logo ..(see 2nd image)"

   The expanded rail renders [label ... icon] with the label
   right-hugging the icon column; the owner wants left-oriented text.
   The mini/normal toggle is near-circular/bare; the owner wants a
   square with small radius, offset from the divider in mini view so
   it is not as close to the logo.

2. "HTML attachment preview does not show the page, it shows the html
   code .."

   The attachment viewer renders text/html attachments (e.g. the
   ansi2html console logs pytest runners emit) as escaped SOURCE -
   unreadable. The preview must render the page in a fully sandboxed
   iframe (no scripts, no same-origin), with the source view still
   available.

## What changes

- App.vue nav rail: the label orientation law + the square toggle.
- The attachment viewer: the sandboxed HTML render + the source
  toggle, with adversarial tests (script-carrying attachments must
  not execute; same-origin probes must not reach app state).

## Root cause found while working ask 2

The sandboxed iframe already existed; what the owner saw was REAL and
had a subtler cause: the server's attachment serving policy
(attachmentServeType) delivers text/html attachments as inert
text/plain (the correct posture for direct navigations), and the
viewer's object URL INHERITS the response's content type — an iframe
over a text/plain blob renders the SOURCE as preformatted text. Fix:
the chip re-types the blob to text/html at object-URL creation (the
sandbox, not the serving mime, is the execution boundary); the bare
attachment share view sniffs the strict HTML opener on the
downgraded-bytes plane and does the same. Bonus fix found by the
adversarial spec: oversized html no longer fetches its multi-MB blob
for a download-only preview (the wasted-fetch guard).

## Evidence

`shots/` — before/after, both rail modes, both themes, plus the html
inline preview + fullscreen dialog (the reported "shows the html
code" vs the rendered page).

## Verification

- Focused specs + the full suite; before/after screenshots of both
  rail modes and the rendered HTML attachment.
