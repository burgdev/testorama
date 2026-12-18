#!/usr/bin/env bash
# verify-release.sh — the release check, in two steps (openspec
# add-prerelease-client-assets, design §2). release.yml's publish job runs
# both with the job's own token, before and after `goreleaser release`.
#
#   before-publish   lists EVERY page of the repository's releases and
#                    deletes every DRAFT carrying the tag, each named.
#                    goreleaser creates a release as a draft and undrafts
#                    it only after every upload, and its lookup for an
#                    existing release (by tag) never answers a draft: a
#                    first publish that failed midway, or a tag deleted
#                    and pushed again, would otherwise leave a stale draft
#                    beside a second release. A PUBLISHED release carrying
#                    the tag is left to the publish's replace mode
#                    (`.goreleaser.yml`: mode: replace,
#                    replace_existing_artifacts: true). A draft carrying
#                    ANOTHER tag is never touched. A listing that cannot be
#                    read in full fails closed (exit 1) before any publish.
#
#   after-publish    fails the job, one ::error:: line per cause, unless:
#                    (1) every release carrying the tag, drafts included,
#                        counts exactly one and is not a draft;
#                    (2) its assets are exactly the eleven goreleaser builds
#                        for the tag — the five testo-client_<version>_
#                        archives, the five testorama_<version>_ archives,
#                        checksums.txt — and (3) none is empty;
#                    (4) checksums.txt names exactly the ten archives;
#                    (5) `prerelease` is true for vX.Y.Z-<pre>.N and false
#                        for vX.Y.Z (the tag-guard's two shapes);
#                    (6) the body's first line is the folded section's
#                        header `## [<version>]`;
#                    (7) for a prerelease, releases/latest answers another
#                        tag or nothing (a prerelease is never latest);
#                    (8) the documented download works with NO token: the
#                        public URL of the Linux amd64 client archive
#                        unpacks a testo-client that prints the tag.
#
# Inputs (env): GITHUB_REPOSITORY (owner/repo), GITHUB_REF_NAME (the tag),
# GH_TOKEN (the job's `contents: write` token — both steps read it, the
# first also deletes with it), GITHUB_API_URL (Actions sets it; the
# default is the public API) and GITHUB_SERVER_URL (the download leg's
# base; the default is github.com). The API is read with curl and the JSON
# with python3 (stdlib only): the scripts/ci-fast-path.sh precedent.
set -euo pipefail

fail() {
    echo "verify-release: $*" >&2
    echo "::error::verify-release: $*"
    exit 1
}

STEP="${1:-}"
if { [ -z "$STEP" ] || [ -n "${2:-}" ]; } || { [ "$STEP" != before-publish ] && [ "$STEP" != after-publish ]; }; then
    echo "usage: GITHUB_REPOSITORY=owner/repo GITHUB_REF_NAME=<tag> GH_TOKEN=<token> bash scripts/verify-release.sh before-publish|after-publish" >&2
    exit 2
fi

REPO="${GITHUB_REPOSITORY:-${REPO:-}}"
TAG="${GITHUB_REF_NAME:-${TAG:-}}"
TOKEN="${GH_TOKEN:-}"
API_BASE="${GITHUB_API_URL:-https://api.github.com}"
API_BASE="${API_BASE%/}"
SERVER_URL="${GITHUB_SERVER_URL:-https://github.com}"
SERVER_URL="${SERVER_URL%/}"

[ -n "$REPO" ] || fail "GITHUB_REPOSITORY is unset"
[ -n "$TAG" ] || fail "GITHUB_REF_NAME is unset"
# Both steps need the token: the listing and the asset read are
# authenticated, the delete needs `contents: write`. A missing token reds
# the job HERE, before any publish (round 2's note 1).
[ -n "$TOKEN" ] || fail "GH_TOKEN is unset ($STEP needs the job's token)"

if printf '%s' "$TAG" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$'; then
    shape=stable
elif printf '%s' "$TAG" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+-(rc|beta|alpha)\.[0-9]+$'; then
    shape=prerelease
else
    fail "'$TAG' is neither vX.Y.Z nor vX.Y.Z-(rc|beta|alpha).N"
fi
VERSION="${TAG#v}"

# api METHOD PATH OUT [ACCEPT] -> the HTTP code on stdout, the body in OUT.
# Every request carries the token; the download leg below never calls this.
api() {
    local method="$1" path="$2" out="$3" accept="${4:-application/vnd.github+json}"
    curl -sS -L --max-time 60 -o "$out" -w '%{http_code}' \
        -X "$method" \
        -H "Authorization: Bearer $TOKEN" \
        -H "Accept: $accept" \
        -H "X-GitHub-Api-Version: 2022-11-28" \
        "${API_BASE}${path}" 2>/dev/null || echo "000"
}

work="$(mktemp -d "${TMPDIR:-/tmp}/verify-release.XXXXXX")"
trap 'rm -rf "$work"' EXIT

# expected_names: the eleven goreleaser builds for the tag, by the
# templates of .goreleaser.yml ({{ .Version }} is the tag without its v;
# {{ title .Os }}; x86_64 for amd64; zip on windows).
expected_names() {
    local os arch ext name
    for os in Linux Darwin Windows; do
        for arch in x86_64 arm64; do
            if [ "$os" = Windows ] && [ "$arch" = arm64 ]; then continue; fi
            ext=tar.gz
            [ "$os" = Windows ] && ext=zip
            for name in testo-client testorama; do
                printf '%s_%s_%s_%s.%s\n' "$name" "$VERSION" "$os" "$arch" "$ext"
            done
        done
    done
    echo checksums.txt
}

# list_releases DIR: every page of the release listing into DIR/pages.json
# (one JSON array concatenated) and DIR/releases.tsv (id, tag_name, draft,
# prerelease, name — one line per release, every page). Fails closed on a
# non-200 page, a non-array body, or a listing longer than 50 pages.
list_releases() {
    local dir="$1" page=1 code count
    : > "$dir/pages.json"
    : > "$dir/releases.tsv"
    while :; do
        code=$(api GET "/repos/${REPO}/releases?per_page=100&page=${page}" "$dir/page.json") || \
            fail "the release listing (page $page) could not be read"
        [ "$code" = 200 ] || fail "the release listing (page $page) answered HTTP $code"
        if ! count=$(python3 - "$dir/page.json" "$dir/releases.tsv" <<'PY'
import json, sys
with open(sys.argv[1], encoding="utf-8") as fh:
    data = json.load(fh)
if not isinstance(data, list):
    sys.exit(3)
rows = []
for r in data:
    if not isinstance(r, dict):
        sys.exit(3)
    cells = []
    for key in ("id", "tag_name", "draft", "prerelease", "name"):
        val = r.get(key)
        cells.append("" if val is None else str(val))
    rows.append("\t".join(cells))
with open(sys.argv[2], "a", encoding="utf-8") as out:
    for row in rows:
        out.write(row + "\n")
print(len(data))
PY
        ); then
            fail "the release listing (page $page) is not a JSON array of releases"
        fi
        [ -n "$count" ] || fail "the release listing (page $page) is not a JSON array of releases"
        cat "$dir/page.json" >> "$dir/pages.json"
        [ "$count" -lt 100 ] && return 0
        page=$((page + 1))
        [ "$page" -le 50 ] || fail "the release listing runs past 50 pages — refusing to guess at its end"
    done
}

case "$STEP" in
before-publish)
    list_releases "$work"
    deleted=0
    while IFS=$'\t' read -r id rtag draft _pre rname; do
        [ "$id" -gt 0 ] 2>/dev/null || fail "a listed release carries no id (tag '$rtag')"
        # A release carrying ANOTHER tag is never this job's to touch,
        # draft or not; a published one carrying OUR tag is the publish's
        # replace mode's. Only a draft carrying our tag is deleted.
        [ "$rtag" = "$TAG" ] || continue
        [ "$draft" = "True" ] || continue
        code=$(api DELETE "/repos/${REPO}/releases/${id}" "$work/delete.json") || \
            fail "deleting draft release $id ('${rname}') failed"
        [ "$code" = 204 ] || fail "deleting draft release $id ('${rname}') answered HTTP $code"
        echo "verify-release: deleted the draft release $id ('${rname}') carrying ${TAG}"
        deleted=$((deleted + 1))
    done < "$work/releases.tsv"
    echo "verify-release: before-publish: ${deleted} draft(s) carrying ${TAG} deleted; a published release, if any, is left to the publish's replace mode"
    ;;

after-publish)
    list_releases "$work"
    carrying="$(awk -F'\t' -v t="$TAG" '$2 == t' "$work/releases.tsv")"
    count="$(printf '%s\n' "$carrying" | grep -c . || true)"
    [ "$count" -eq 1 ] || fail "$count release(s) carry ${TAG} (drafts included) — want exactly one"
    rid="$(printf '%s\n' "$carrying" | cut -f1)"
    rdraft="$(printf '%s\n' "$carrying" | cut -f3)"
    [ "$rdraft" != "True" ] || fail "the release carrying ${TAG} (id $rid) is still a draft"

    code=$(api GET "/repos/${REPO}/releases/${rid}" "$work/release.json") || fail "reading release $rid failed"
    [ "$code" = 200 ] || fail "reading release $rid answered HTTP $code"

    # (2) the eleven names as a set; (3) no empty asset.
    python3 - "$work/release.json" > "$work/assets.tsv" <<'PY' || fail "release $rid is not a release object"
import json, sys
with open(sys.argv[1], encoding="utf-8") as fh:
    rel = json.load(fh)
if not isinstance(rel, dict) or not isinstance(rel.get("assets"), list):
    sys.exit(3)
for a in rel["assets"]:
    print(f"{a.get('name', '')}\t{a.get('size', 0)}\t{a.get('id', 0)}")
PY
    cut -f1 "$work/assets.tsv" | sort > "$work/have.txt"
    expected_names | sort > "$work/want.txt"
    if ! diff -u --label want --label have "$work/want.txt" "$work/have.txt" > "$work/assets.diff"; then
        fail "the assets of ${TAG} are not the eleven goreleaser builds — want (+ is the release):$(sed 's/^/ /' "$work/assets.diff" | tr '\n' ' ')"
    fi
    empty="$(awk -F'\t' '$2 <= 0 {print $1}' "$work/assets.tsv" | tr '\n' ' ')"
    [ -z "$empty" ] || fail "empty asset(s) on ${TAG}: $empty"

    # (4) checksums.txt names exactly the ten archives (read through the
    # API with the token: a private repository's asset needs it).
    cid="$(awk -F'\t' '$1 == "checksums.txt" {print $3}' "$work/assets.tsv")"
    code=$(api GET "/repos/${REPO}/releases/assets/${cid}" "$work/checksums.txt" application/octet-stream) || \
        fail "reading checksums.txt (asset $cid) failed"
    [ "$code" = 200 ] || fail "reading checksums.txt (asset $cid) answered HTTP $code"
    awk '{print $NF}' "$work/checksums.txt" | sed 's/^\*//' | sort > "$work/checksums-names.txt"
    grep -v '^checksums.txt$' "$work/want.txt" > "$work/ten.txt"
    if ! diff -u --label want --label have "$work/ten.txt" "$work/checksums-names.txt" > "$work/checksums.diff"; then
        fail "checksums.txt does not name exactly the ten archives — want (- is checksums.txt):$(sed 's/^/ /' "$work/checksums.diff" | tr '\n' ' ')"
    fi

    # (5) the prerelease flag is the shape's verdict.
    flag="$(python3 -c 'import json,sys; print(str(json.load(open(sys.argv[1])).get("prerelease")))' "$work/release.json" 2>/dev/null || echo unreadable)"
    case "$shape" in
        prerelease) want=True ;;
        stable) want=False ;;
    esac
    [ "$flag" = "$want" ] || fail "${TAG} is a $shape but its release's prerelease flag reads $flag (want $want)"

    # (6) the body opens with the folded section's header
    # (`## [<version>]`, with its date when the changelog carries one —
    # the line scripts/changelog-prerelease.py extract prints).
    header="$(python3 -c 'import json,sys; b=(json.load(open(sys.argv[1])).get("body") or "").splitlines(); print(b[0] if b else "")' "$work/release.json" 2>/dev/null || true)"
    printf '%s\n' "$header" | grep -Eq "^## \[${VERSION//./\\.}\]( - [0-9]{4}-[0-9]{2}-[0-9]{2})?\$" || \
        fail "the release notes of ${TAG} open with '${header}' — want '## [${VERSION}]' (the folded changelog section)"

    # (7) a prerelease is never the latest release.
    if [ "$shape" = prerelease ]; then
        code=$(api GET "/repos/${REPO}/releases/latest" "$work/latest.json") || fail "reading releases/latest failed"
        case "$code" in
            200)
                latest="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1])).get("tag_name"))' "$work/latest.json" 2>/dev/null || echo unreadable)"
                [ "$latest" != "$TAG" ] || fail "releases/latest names the prerelease ${TAG}"
                ;;
            404) latest="(no latest release)" ;;
            *) fail "releases/latest answered HTTP $code" ;;
        esac
    fi

    # (8) the documented download, with NO token: the public URL, a
    # bounded retry (the asset CDN's listing lags an upload by seconds;
    # the retries and their wait are tunable for the harness alone).
    asset="testo-client_${VERSION}_Linux_x86_64.tar.gz"
    url="${SERVER_URL}/${REPO}/releases/download/${TAG}/${asset}"
    retries="${VERIFY_RELEASE_DOWNLOAD_RETRIES:-12}"
    wait="${VERIFY_RELEASE_DOWNLOAD_WAIT:-5}"
    got=""
    for ((try = 1; try <= retries; try++)); do
        code=$(curl -sS -L --max-time 120 -o "$work/client.tgz" -w '%{http_code}' "$url" 2>/dev/null || echo 000)
        if [ "$code" = 200 ]; then got=1; break; fi
        [ "$try" -lt "$retries" ] && sleep "$wait"
    done
    [ -n "$got" ] || fail "the documented download $url answered HTTP $code after $retries tries"
    tar xzf "$work/client.tgz" -C "$work" testo-client 2>/dev/null || fail "$asset does not carry testo-client at its root"
    printed="$("$work/testo-client" --version 2>/dev/null || true)"
    [ "$printed" = "$TAG" ] || fail "the downloaded testo-client prints '${printed}' — want ${TAG}"
    echo "verify-release: after-publish: ${TAG} is one $shape release with the eleven assets; checksums, flag, header and latest hold; the documented download prints ${TAG}"
    ;;
esac
