# TorCopyButton

The one clipboard UI. `lib/clipboard.ts` (S1) does the copying —
including the layer-aware `execCommand` fallback for plain-http
self-hosting; this component owns the FEEDBACK contract.

## When to use it

Every "copy this" control: copy id, copy link, copy a freshly minted
token. `TorEntityId action="copy"` reuses the same contract inline.

## When NOT to use it

Never call `navigator.clipboard` yourself (L3), never build a second
copy feedback, and **no toast for copy, ever** — the polite live
region + the icon crossfade are the whole feedback.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `text` | `string` | required | what lands on the clipboard (the FULL id, never the short form) |
| `label` | `string` | `'Copy'` | the idle label (hidden in icon-only) |
| `iconOnly` | `boolean` | `false` | the dense form (card headers, rows) |
| `doneLabel` | `string` | `'Copied'` | the success announce + label |
| `failLabel` | `string` | `'Copy failed'` | the failure announce + label |
| `ariaLabel` | `string` | — | override the accessible name (e.g. "Copy test run id") |
| `disabled` | `boolean` | `false` | nothing to copy — an absent value |

## The contract

- The icon crossfades Copy → Check (120ms, tokens); the label keeps
  its width (both labels stacked in one grid cell — no layout jump).
- The polite live region (`#tor-live`) says "Copied" / "Copy failed".
- The state reverts after 1600ms.
- The button is its own clipboard `anchor`: over plain http the
  fallback textarea mounts inside the button's `[data-tor-layer]`, so
  a copy from inside a dialog works (the MyTokens case).

## Do / don't

- **Do**: pass the FULL id — the short form is a display artifact.
- **Don't**: wrap it in another button (invalid nesting); compose it
  beside the value instead.
- **Don't**: announce "Copied" anywhere else — this component (and
  `TorEntityId`'s copy action) is the only copy announcer.
