# The upload progress bar (TTY only)

## Why (the owner, 2026-11-22, verbatim)

"Can the upload command not show a progress bar in tty? (not in ci or
so)"

## What Changes

1. TTY detection (the landed per-OS termios infra): stdout is a
   terminal AND not CI AND not --quiet → the progress UI; pipes,
   redirects (the examples jsonl), and CI keep today's line output
   byte-identical.
2. The bar (hand-rolled ANSI, zero deps): files discovered → bytes
   scanned → upload (X/Y MiB, Z/N files, elapsed, rate) on one
   redrawing line; the clean summary + report link on finish; ^J-safe
   redraw (no scroll spam); degrades to a spinner when totals are
   unknown (streaming).
3. --progress=auto|on|off (default auto).

## The oracle

A TTY run shows the bar (screenshot); `| cat` / CI / the recipe
redirect show identical output to today (pinned by a test).
