# Proposal: fix-status-styles (badge parity with the awesome oracle)

## Why (owner, verbatim)

> "I am not happy with the status color and styles (e.g. badges)."
>
> "Compare ours (image 1) with allure awesome (image 2)"
>
> "Allure is much better visible (use the pass color as bg)."
>
> "The active test style is better .."
>
> "Light mode is not really better"

## The deltas (from the owner's two screenshots, analyzed)

OURS (image 1): status pills are solid fills with DARK digits; the tree
carries no per-row status icons; the selected row is a neutral gray band
only; statuses read muted overall. AllURE AWESOME (image 2):

1. **White text on saturated status fills** — every status chip (summary
   strip + tree-row count pills) is an opaque capsule in the status color
   with WHITE text. Total stays neutral dark. (Ours puts dark digits on
   the fills - the key visibility delta.)
2. **The active row treatment**: a subtle lighter full-width fill
   (~5-10% white overlay) PLUS a thin status-colored accent line on the
   left edge (color-coded to the row's own status), text unchanged.
3. **Leading status icons** on test rows (green check, red cross, orange
   exclamation) before the name - redundant encoding beside the pills.
4. **Severity ordering** in multi-status clusters: failed, broken, passed,
   skipped - worst first, failures never buried behind green.
5. **Light mode carries the same grammar** (filled + white text; the
   awesome light theme does this) - ours must match in both themes.

## What changes

- The status pill grammar: WHITE text on the status fills, everywhere the
  counts render (tree rows, summary strip, the runs-list compact counters,
  dashboards where applicable). Reuse the vendored @allurereport
  web-components' StatusLabel/token values wherever the seam exists (the
  parity law); the fills may need the nearest AA-passing shade if a raw
  awesome fill fails contrast with white - measure, do not guess.
- The active row: lighter fill + the thin left status accent line, both
  themes.
- Leading status icons on tree rows where the awesome carries them
  (TreeItemIcon seam).
- Severity-ordered count clusters.
- Contrast gates: the sweep harness re-run must stay lowContrast:[] - the
  white-on-fill pairs measured on the composite (the earlier tinted-pair
  work is superseded on these surfaces by the filled grammar).

## Impact

Report tree + summary surfaces + the shared StatusChip/StatusLabel/palette
tokens; both themes; screenshot pairs (ours vs the vendored awesome, same
run, light+dark) are the evidence.
