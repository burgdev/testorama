#!/bin/sh
# sso-setup.sh — the one-shot Zitadel auto-setup for the Testorama
# compose stack (openspec add-sso-onboarding). The one-time Console
# work — org, project, OIDC application, redirect URIs, the first
# human user — happens through Zitadel's APIs with FIXED DEFAULTS, no
# prompts: org `testorama`, project `testorama`, OIDC app
# `testorama-web` (public client, PKCE S256, development mode for the
# plain-http localhost redirect), user `dev` with a generated password
# printed ONCE.
#
# Two modes, one file:
#
#   sh sso-setup.sh             host side (run it from this directory):
#                               wraps `docker compose run --rm
#                               sso-setup`, writes/updates .env with
#                               the single sign-on knobs, prints the
#                               restart step and the follow-up curl.
#   sh sso-setup.sh --container inside the one-shot sso-setup service:
#                               does the API work, emits KEY=VALUE
#                               lines for the host side to parse.
#
# Authentication: Zitadel's FIRST start (with this compose file)
# provisions the service user `testorama-setup` (IAM_OWNER) and writes
# its personal access token to the shared zitadel-setup volume
# (ZITADEL_FIRSTINSTANCE_PATPATH). No admin password ever crosses the
# wire. Stacks first started BEFORE this helper existed have no such
# token: recreate the stack (README "if your stack predates the
# helper").
#
# Zitadel API facts this script encodes (live-verified against
# ghcr.io/zitadel/zitadel:v3.4.15):
#   - authMethodType for a public (PKCE) client is the NUMERIC 2 —
#     OIDC_AUTH_METHOD_TYPE_NONE; the string enum silently no-ops into
#     a confidential client that then fails on the empty client secret.
#   - v1 AddHumanUser ignores the password field; user creation runs
#     on the v2 API (POST /v2/users/human) which takes the password
#     inline — one call, no separate SetPassword needed.
#
# Demo values throughout — the README's "before anything real" section
# lists what to change.

set -eu

# --- fixed defaults (no prompts; the owner ask) ------------------------
ORG_NAME=testorama
PROJECT_NAME=testorama
APP_NAME=testorama-web
HUMAN_USER=dev
HUMAN_EMAIL=dev@example.test
# the issuer the browser AND the host-network testorama process use
# (loopback law: plain http only on loopback hosts)
ISSUER_URL=http://localhost:8080
# the browser-visible Testorama origin
TESTORAMA_ORIGIN=http://localhost:8081
REDIRECT_URI="$TESTORAMA_ORIGIN/api/v1/auth/oidc/callback"
POST_LOGOUT_URI="$TESTORAMA_ORIGIN"

die() {
    echo "sso-setup: $*" >&2
    exit 1
}

# --- container mode: the API work ---------------------------------------
container_setup() {
    command -v curl >/dev/null || apk add --no-cache curl jq >/dev/null
    command -v jq >/dev/null || apk add --no-cache jq >/dev/null

    ZITADEL_URL="${ZITADEL_URL:-http://zitadel:8080}"
    # Zitadel resolves the INSTANCE by the request's Host header, and
    # this instance's domain is `localhost` (ZITADEL_EXTERNALDOMAIN) —
    # so the API calls must carry the loopback Host even though the
    # TCP endpoint is the compose-network service name.
    ZITADEL_HOST="${ZITADEL_HOST:-localhost:8080}"
    [ -n "$ZITADEL_URL" ] || die "ZITADEL_URL not set"

    if [ ! -r /setup/pat ]; then
        die "the setup token /setup/pat was not provisioned — this stack
was first started before the auto-setup existed, or the zitadel-setup
volume is missing. Recreate the stack fresh:
  docker compose down -v && docker compose up -d postgres zitadel
(wipes the demo stack's data; the README explains)"
    fi
    PAT=$(tr -d ' \t\r\n' </setup/pat)

    # ready check (depends_on service_healthy usually covers it)
    i=0
    while ! curl -sf -o /dev/null "$ZITADEL_URL/debug/ready"; do
        i=$((i + 1))
        [ "$i" -lt 30 ] || die "zitadel at $ZITADEL_URL never became ready"
        sleep 2
    done

    # api METHOD PATH BODY_OR_DASH — sets BODY (response) and CODE
    # (http status). The org context header scopes the management API
    # to the testorama org once it exists ($ORG_ID); before that (the
    # org search/create calls) no header is sent at all.
    api() {
        api_method=$1 api_path=$2 api_body=$3
        api_headers="-H Content-Type:application/json -H Host:$ZITADEL_HOST"
        if [ -n "${ORG_ID:-}" ]; then
            api_headers="$api_headers -H x-zitadel-orgid:$ORG_ID"
        fi
        if [ "$api_body" = "-" ]; then
            set -- $(curl -sS -o /tmp/api.out -w '%{http_code}' \
                -X "$api_method" "$ZITADEL_URL$api_path" \
                -H "Authorization: Bearer $PAT" $api_headers)
        else
            set -- $(curl -sS -o /tmp/api.out -w '%{http_code}' \
                -X "$api_method" "$ZITADEL_URL$api_path" \
                -H "Authorization: Bearer $PAT" $api_headers \
                -d "$api_body")
        fi
        CODE=$1
        BODY=$(cat /tmp/api.out)
    }

    json() { printf '%s' "$BODY" | jq -r "$1"; }

    # 1. the org (search by name first: re-runs reuse, never
    #    duplicate). Create status: 200 on the v1 management gateway,
    #    201 on the v2 services — both mean created, so every check
    #    below accepts the pair.
    api POST /admin/v1/orgs/_search \
        "{\"queries\":[{\"nameQuery\":{\"name\":\"$ORG_NAME\"}}]}"
    ORG_ID=$(json '.result[0].id // empty')
    if [ -z "$ORG_ID" ]; then
        api POST /management/v1/orgs "{\"name\":\"$ORG_NAME\"}"
        [ "$CODE" = "200" ] || [ "$CODE" = "201" ] || die "create org failed ($CODE): $BODY"
        ORG_ID=$(json '.id')
        echo "sso-setup: org '$ORG_NAME' created"
    else
        echo "sso-setup: org '$ORG_NAME' exists (reusing)"
    fi

    # 2. the project (inside the org)
    api POST /management/v1/projects/_search \
        "{\"queries\":[{\"nameQuery\":{\"name\":\"$PROJECT_NAME\"}}]}"
    PROJECT_ID=$(json '.result[0].id // empty')
    if [ -z "$PROJECT_ID" ]; then
        api POST /management/v1/projects "{\"name\":\"$PROJECT_NAME\"}"
        [ "$CODE" = "200" ] || [ "$CODE" = "201" ] || die "create project failed ($CODE): $BODY"
        PROJECT_ID=$(json '.id')
        echo "sso-setup: project '$PROJECT_NAME' created"
    else
        echo "sso-setup: project '$PROJECT_NAME' exists (reusing)"
    fi

    # 3. the OIDC application — public client, PKCE S256, development
    #    mode (permits the plain-http localhost redirect), authMethodType
    #    NUMERIC 2 (see file header)
    api POST "/management/v1/projects/$PROJECT_ID/apps/_search" \
        "{\"queries\":[{\"nameQuery\":{\"name\":\"$APP_NAME\"}}]}"
    CLIENT_ID=$(json '.result[0].oidcConfig.clientId // empty')
    if [ -z "$CLIENT_ID" ]; then
        api POST "/management/v1/projects/$PROJECT_ID/apps/oidc" "$(cat <<EOF
{
  "name": "$APP_NAME",
  "redirectUris": ["$REDIRECT_URI"],
  "postLogoutRedirectUris": ["$POST_LOGOUT_URI"],
  "responseTypes": ["OIDC_RESPONSE_TYPE_CODE"],
  "grantTypes": ["OIDC_GRANT_TYPE_AUTHORIZATION_CODE"],
  "appType": "OIDC_APP_TYPE_WEB",
  "authMethodType": 2,
  "devMode": true
}
EOF
)"
        [ "$CODE" = "200" ] || [ "$CODE" = "201" ] || die "create app failed ($CODE): $BODY"
        CLIENT_ID=$(json '.clientId')
        echo "sso-setup: OIDC app '$APP_NAME' created (public client, PKCE)"
    else
        echo "sso-setup: OIDC app '$APP_NAME' exists (reusing)"
    fi

    # 4. the first human — v2 API (password honored inline), email
    #    verified (Testorama's first SSO login refuses unverified
    #    emails by design)
    GENERATED_PASSWORD=""
    api POST /v2/users "{\"queries\":[{\"userNameQuery\":{\"userName\":\"$HUMAN_USER\"}},{\"organizationIdQuery\":{\"organizationId\":\"$ORG_ID\"}}]}"
    USER_ID=$(json '.result[0].userId // empty')
    if [ -z "$USER_ID" ]; then
        # Tst1 prefix guarantees the default complexity policy passes
        # (upper, lower, digit); the random part adds length + entropy
        GENERATED_PASSWORD="Tst1-$(head -c 12 /dev/urandom | base64 | tr -d '/+=' | cut -c1-12)"
        api POST /v2/users/human "$(cat <<EOF
{
  "username": "$HUMAN_USER",
  "organization": {"orgId": "$ORG_ID"},
  "profile": {"givenName": "Dev", "familyName": "Testorama"},
  "email": {"email": "$HUMAN_EMAIL", "isVerified": true},
  "password": {"password": "$GENERATED_PASSWORD", "changeRequired": false}
}
EOF
)"
        [ "$CODE" = "200" ] || [ "$CODE" = "201" ] || die "create user failed ($CODE): $BODY"
        echo "sso-setup: user '$HUMAN_USER' created"
    else
        echo "sso-setup: user '$HUMAN_USER' exists (password left unchanged)"
    fi

    # --- report: human summary + machine lines for the host side -----
    echo ""
    echo "Zitadel is set up. Testorama's single sign-on knobs:"
    echo "  issuer    $ISSUER_URL"
    echo "  client id $CLIENT_ID"
    echo ""
    if [ -n "$GENERATED_PASSWORD" ]; then
        echo "First Zitadel login (shown ONCE — store it now):"
        echo "  username  $HUMAN_USER"
        echo "  password  $GENERATED_PASSWORD"
    else
        echo "The Zitadel user '$HUMAN_USER' already existed — its password"
        echo "was NOT changed; use the password you set before."
    fi
    echo ""
    # machine lines (parsed by the host side; keep this exact shape)
    echo "SETUP_ISSUER=$ISSUER_URL"
    echo "SETUP_CLIENT_ID=$CLIENT_ID"
    echo "SETUP_ZITADEL_USER=$HUMAN_USER"
    echo "SETUP_ZITADEL_EMAIL=$HUMAN_EMAIL"
}

# --- host mode: wrap the container, write .env, print next steps -------
host_setup() {
    command -v docker >/dev/null || die "docker not found"
    cd "$(dirname "$0")"

    OUT=$(mktemp)
    trap 'rm -f "$OUT"' EXIT
    docker compose run --rm sso-setup | tee "$OUT"

    CLIENT_ID=$(sed -n 's/^SETUP_CLIENT_ID=//p' "$OUT" | tail -n 1)
    ISSUER=$(sed -n 's/^SETUP_ISSUER=//p' "$OUT" | tail -n 1)
    [ -n "$CLIENT_ID" ] && [ -n "$ISSUER" ] ||
        die "the setup service did not report its result — see the output above"

    # write/update .env preserving every other line (both-or-neither
    # law: the two knobs always land together)
    ENV_FILE=.env
    touch "$ENV_FILE"
    set_env_kv() {
        key=$1 val=$2
        if grep -q "^$key=" "$ENV_FILE" 2>/dev/null; then
            sed -i.bak "s|^$key=.*|$key=$val|" "$ENV_FILE" && rm -f "$ENV_FILE.bak"
        else
            printf '%s=%s\n' "$key" "$val" >>"$ENV_FILE"
        fi
    }
    set_env_kv TESTORAMA_OIDC_ISSUER_URL "$ISSUER"
    set_env_kv TESTORAMA_OIDC_CLIENT_ID "$CLIENT_ID"

    echo ""
    echo ".env written:"
    grep -E '^TESTORAMA_OIDC_(ISSUER_URL|CLIENT_ID)=' "$ENV_FILE"
    echo ""
    echo "Next — restart testorama with single sign-on on:"
    echo "  docker compose up -d testorama"
    echo ""
    echo "Then create the MATCHING Testorama user (same email as the"
    echo "Zitadel user, no password — SSO maps onto existing accounts):"
    echo "  curl -X POST $TESTORAMA_ORIGIN/api/v1/admin/users \\"
    echo "    -H 'Authorization: Bearer change-me-before-anything-real' \\"
    echo "    -H 'Content-Type: application/json' \\"
    echo "    -d '{\"login\":\"$HUMAN_USER\",\"email\":\"$HUMAN_EMAIL\"}'"
    echo ""
    echo "Open $TESTORAMA_ORIGIN — with single sign-on on, the login page"
    echo "redirects to Zitadel automatically; $HUMAN_USER + the generated"
    echo "password signs in. A local form stays reachable at"
    echo "/login?local=1 while local password logins exist."
}

case "${1:-}" in
--container) container_setup ;;
"") host_setup ;;
*) die "unknown argument: $1 (this script takes none; --container is internal)" ;;
esac
