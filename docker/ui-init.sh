#!/bin/sh
# Testorama UI image init (openspec: add-static-ui).
#
# Runs from nginx's stock docker-entrypoint.d BEFORE nginx starts:
#   1. picks the nginx variant (static | proxy) and installs it as the
#      default server;
#   2. rewrites the served /env.js from the bundle's @@PLACEHOLDER@@
#      template with container env values — unset variables rewrite to ''
#      which the SPA reads as same-origin (the embedded-binary behavior),
#      so every mode degrades safely;
#   3. fails fast on URL values the SPA would silently ignore (typos),
#      and validates the installed conf with nginx -t.
#
# Runs as uid 101 (nginx), like everything else in this image — no root
# phase (openspec: fix-image-hardening-2026-12-16). Writes go only where the
# image arranged them for that user: the installed variant
# (/etc/nginx/conf.d/default.conf, owned by uid 101) and the runtime
# env.js under nginx's own /tmp. The shipped templates under /etc/testorama
# and the bundle under /usr/share/nginx/html are read-only and stay
# pristine, so a restart re-derives both from them.
set -eu

html_dir=/usr/share/nginx/html   # the read-only bundle; its env.js is the template
conf_dir=/etc/testorama
env_js=/tmp/testorama/env.js     # rewritten at EVERY start; served by `location = /env.js`
installed_conf=/etc/nginx/conf.d/default.conf

mode="${TESTORAMA_UI_MODE:-static}"
case "$mode" in
    static | proxy) ;;
    *)
        echo "testorama-ui: TESTORAMA_UI_MODE must be 'static' or 'proxy', got '$mode'" >&2
        exit 1
        ;;
esac

api_url="${TESTORAMA_API_URL:-}"
report_url="${TESTORAMA_REPORT_URL:-}"

# Mirrors normalizeBase (web/src/lib/runtimeEnv.ts): a value counts only
# when it is an absolute http:// or https:// URL — anything else would be
# silently treated as same-origin by the SPA. An empty value is valid
# (= same-origin); an obvious typo must stop the container instead of
# shipping a silently-same-origin UI.
check_base() {
    _name="$1"
    _val=$(printf '%s' "$2" | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//')
    if [ -n "$_val" ] && ! printf '%s' "$_val" | grep -Eqi '^https?://'; then
        echo "testorama-ui: $_name must be an absolute http(s) URL (or empty = same-origin), got '$2'" >&2
        exit 1
    fi
}

if [ "$mode" = "proxy" ]; then
    # Same-origin bundle: relative URLs in the SPA hit THIS nginx, which
    # proxies the server planes — runtime env values stay empty.
    if [ -n "$api_url" ] || [ -n "$report_url" ]; then
        echo "testorama-ui: TESTORAMA_UI_MODE=proxy is same-origin; ignoring TESTORAMA_API_URL/TESTORAMA_REPORT_URL" >&2
    fi
    api_url=""
    report_url=""
    upstream="${TESTORAMA_UI_UPSTREAM:-http://testorama:8080}"
    esc=$(printf '%s' "$upstream" | sed -e 's/[\\&]/\\&/g' -e 's/|/\\|/g')
    # Substituted straight into the installed slot; the template keeps its
    # placeholder for the next start.
    sed "s|@@TESTORAMA_UI_UPSTREAM@@|$esc|g" "$conf_dir/nginx-proxy.conf" > "$installed_conf"
else
    # Static mode: these values get baked into env.js — validate them
    # (proxy mode ignores them, warned above, so no check there).
    check_base TESTORAMA_API_URL "$api_url"
    check_base TESTORAMA_REPORT_URL "$report_url"
    cp "$conf_dir/nginx-default.conf" "$installed_conf"
fi

# Validate the installed, substituted conf before nginx starts on it —
# a bad value or a drifted conf fails HERE with nginx's own message.
# (The image build also nginx -t's both shipped variants — see
# docker/Dockerfile.ui; the entrypoint re-checks the substituted one.)
nginx -t

# Rewrite the runtime env from the bundle's pristine template into the
# served copy (regenerated at every start from the pristine template, so
# no mount of the bundle can freeze the first values). Escaping: sed
# replacement metacharacters (& and the '|' delimiter) must not appear
# literally.
template="$html_dir/env.js"
if [ ! -f "$template" ]; then
    echo "testorama-ui: $template missing — mount a dist that ships the template" >&2
    exit 1
fi
mkdir -p "$(dirname "$env_js")"
esc_api=$(printf '%s' "$api_url" | sed -e 's/[\\&]/\\&/g' -e 's/|/\\|/g')
esc_report=$(printf '%s' "$report_url" | sed -e 's/[\\&]/\\&/g' -e 's/|/\\|/g')
sed \
    -e "s|@@TESTORAMA_API_URL@@|$esc_api|g" \
    -e "s|@@TESTORAMA_REPORT_URL@@|$esc_report|g" \
    "$template" > "$env_js"

if grep -q '@@TESTORAMA_' "$env_js"; then
    echo "testorama-ui: unrewritten placeholders left in $env_js — template drift?" >&2
    exit 1
fi

echo "testorama-ui: mode=$mode api_url='${api_url}' report_url='${report_url}'"
