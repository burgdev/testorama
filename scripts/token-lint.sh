#!/usr/bin/env bash
# token-lint.sh — every referenced var(--tor-*) token must be defined
# (openspec add-test-strategy, layer 3), and @media width values must
# be the two viewport tier lines (openspec add-fable-deep-review,
# Block 0 R1 — §2.1 THE MOBILE LAW).
#
# The missing-token bug this guards against: a component references
# var(--tor-space-5), nothing defines it, the property silently
# resolves to nothing (or the initial value) — visually broken, green in
# every unit test because jsdom does not compute custom-property
# resolution. This lint makes it a hard gate instead.
#
# The breakpoint bug section 3 guards against: a surface hand-rolls
# `@media (max-width: 980px)` and the app grows six unrelated width
# lines, none named, none shared (Block 0 found exactly that). CSS
# cannot read custom properties inside @media, so the tier boundaries
# from web/src/lib/viewport.ts (COMPACT_MAX=640, NARROW_MAX=1023) are
# allowed ONLY as their literal px values — any other max-width/
# min-width in an @media under web/src re-invents a tier and fails.
#
# Law (spec: Design tokens resolve): every --tor-* referenced from web/
# — via var(--tor-…) in styles/templates, or as a bare quoted token name
# in TS (the viewer-theme copy list) — must be DEFINED in
# web/src/styles/tokens.css or web/src/styles/brand.css (the only two
# files allowed to define --tor-* tokens; the lint enforces that too).
#
# Usage: bash scripts/token-lint.sh   (exit 0 = clean; exit 1 = missing)
set -euo pipefail
cd "$(dirname "$0")/.."

STYLES=(web/src/styles/tokens.css web/src/styles/brand.css)

fail=0

# ── 1. definitions live ONLY in tokens.css/brand.css ────────────────────────
while IFS=: read -r file _; do
    echo "token-lint: $file defines --tor-* tokens — only web/src/styles/{tokens,brand}.css may (move them there)" >&2
    fail=1
done < <(grep -rn -- '--tor-[a-zA-Z0-9-]*[[:space:]]*:' web/src web/index.html \
    --include='*.css' --include='*.vue' --include='*.ts' --include='*.html' 2>/dev/null \
    | grep -v -F -e "${STYLES[0]}" -e "${STYLES[1]}" | cut -d: -f1-2 | sort -u | sed 's/$/:/')

# ── 2. every referenced token is defined ───────────────────────────────────
mapfile -t defined < <(grep -hoE -- '--tor-[a-zA-Z0-9-]+[[:space:]]*:' "${STYLES[@]}" \
    | sed -E 's/[[:space:]]*:$//' | sort -u)
mapfile -t referenced < <(grep -rhoE -- 'var\(--tor-[a-zA-Z0-9-]+' web/src web/index.html 2>/dev/null \
    | sed -E 's/^var\(//' | sort -u)
# bare quoted token names in TS/Vue (getComputedStyle / setProperty lists)
mapfile -t quoted < <(grep -rhoE -- "[\"']+--tor-[a-zA-Z0-9-]+" web/src --include='*.ts' --include='*.vue' 2>/dev/null \
    | sed -E "s/^[\"']+//" | sort -u)

# A here-string, never a pipe: grep -q leaves at its match, and under
# pipefail the writer's SIGPIPE read a defined token as missing.
defined_list=$(printf '%s\n' "${defined[@]}")
missing=()
for tok in "${referenced[@]}" "${quoted[@]}"; do
    if ! grep -qxF -- "$tok" <<<"$defined_list"; then
        missing+=("$tok")
    fi
done

if [ "${#missing[@]}" -gt 0 ]; then
    for tok in $(printf '%s\n' "${missing[@]}" | sort -u); do
        echo "token-lint: MISSING token ${tok} (referenced in web/ but not defined in tokens.css/brand.css):" >&2
        grep -rnF -- "--${tok}" web/src web/index.html 2>/dev/null | head -3 | sed 's/^/    /' >&2
    done
    fail=1
fi

# ── 3. @media width values = the two tier lines (Block 0 R1, §2.1) ─────────
# The named viewport tiers live in web/src/lib/viewport.ts
# (COMPACT_MAX=640, NARROW_MAX=1023). CSS may express their boundaries
# ONLY as the literal pairs below (max-width from below, min-width from
# above) — one line per tier edge, in either direction. Anything else
# under web/src is an ad-hoc breakpoint; migrate it to useViewport() or
# the nearest tier. (Convention: the @media rule and its width feature
# sit on ONE line — the codebase has no multiline @media prelude.)
media_checked=0
while IFS=: read -r file lineno content; do
    media_checked=$((media_checked + 1))
    while IFS= read -r tok; do
        [ -n "$tok" ] || continue
        kind=${tok%%:*}
        val=${tok#*:}
        val=${val//[[:space:]]/}
        case "${kind}:${val}" in
            'max-width:640px' | 'max-width:1023px' | 'min-width:641px' | 'min-width:1024px') ;;
            *)
                echo "token-lint: AD-HOC BREAKPOINT ${file}:${lineno} ${tok} — @media width values under web/src must be the two tier lines from web/src/lib/viewport.ts (max-width: 640px compact / 1023px narrow; min-width: 641px / 1024px). Migrate to useViewport() or the nearest tier." >&2
                fail=1
                ;;
        esac
    done < <(printf '%s\n' "$content" \
        | grep -oE '(max-width|min-width)[[:space:]]*:[[:space:]]*[0-9]+(\.[0-9]+)?[a-z%]*')
done < <(grep -rn '@media' web/src --include='*.vue' --include='*.css' 2>/dev/null \
    | grep -E '(max-width|min-width)')

if [ "$fail" = 0 ]; then
    echo "token-lint: OK — ${#referenced[@]} var() refs + ${#quoted[@]} quoted refs, all defined in tokens.css/brand.css; ${media_checked} @media width rule(s) on the tier lines (640/1023)"
fi
exit "$fail"
