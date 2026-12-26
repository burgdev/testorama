#!/usr/bin/env bash
# seed-journey.sh — journey-suite seed EXTRA data (openspec
# add-test-strategy, layer 1).
#
# web/scripts/demo-seed.sh seeds the product surface (runs, projects,
# screenshot attachment, error panel); the journeys additionally need
# three things it deliberately does not ship:
#   journey-charts#1  a run whose PASSED result carries an ECharts
#                     attachment (application/vnd.echarts+json) + suite/
#                     story/package labels — the ECharts-renders journey
#                     AND the grouping-tabs-rebind journey need real
#                     label metadata (suite vs behaviors trees must
#                     differ, not coincidentally match)
#   journey-hide#1    a dedicated hide/unhide target — hiding a demo-
#                     seed run would change what every OTHER journey
#                     sees (shared server, serial journeys, honest state)
#   journey-pin#1     a dedicated pin/unpin target — the retention pin
#                     journey's own target, the hide target's law: the
#                     journey unpins in teardown, so the ladder's
#                     exemption never leaks into another journey's rows
#   journey-v3#1      the report-v3 detail-anatomy evidence: a FAILED
#                     result with a 40-line trace (the item-3 clip),
#                     labels+tag, parameters and links (the item-1
#                     collapsible meta sections) — the parity pair
#                     (ours vs awesome) selects it
#
# Idempotent the demo-seed way: each testrun is created only if its ref
# does not exist yet (create answers 200 instead of 201) — re-running
# the journey recipe never duplicates.
#
# Usage: bash web/tests/journey/seed-journey.sh [BASE] [--scale|--rows|--testview|--runview]
#   BASE defaults to http://127.0.0.1:8891 (the journey scratch server)
#   --scale seeds ONLY the scale family's fixtures (the recipe `just
#   scale` calls it so; the block below says what and how) and nothing
#   else.
#   --rows seeds ONLY the performance fixture, in a project of its own
#   (web-performance.e2e.ts calls it so), for the reason --testview has
#   its own: 600 results would move the key views' baselines.
#   --testview seeds ONLY the journey-testview fixture, in a project of
#   its own (test-view-results-first.e2e.ts calls it so). It is NOT part
#   of the default seed: the visual key views read the projects overview
#   and the demo project, so a fixture there would move their baselines.
#   --runview seeds ONLY the journey-runview fixture, in a project of its
#   own (run-view.e2e.ts calls it so), for the same reason as --testview.
#   SCALE_SERIES=<n>  test-only, with --scale: the series fixture is n
#                     runs instead of 2,000 (the failed-upload oracle
#                     drives the loop on three). Never for a family
#                     run: the probe measures the 2,000-run list.
#   SETTLE_GAP=<s>    test-only: seconds between the settled tail's
#                     triage-queue reads instead of 2 (the moving-total
#                     pin drives all eight rounds without a 32 s spin).
#                     Non-negative number (0 skips the sleep). Never for
#                     a journey run: the default 2 s gap holds the ruled
#                     ~32 s margin across two full gaps.
set -euo pipefail

BASE=""
scale=0
rows=0
testview=0
runview=0
for arg in "$@"; do
  case "$arg" in
    --scale) scale=1 ;;
    --rows) rows=1 ;;
    --testview) testview=1 ;;
    --runview) runview=1 ;;
    *) BASE="$arg" ;;
  esac
done
BASE="${BASE:-${TOR_JOURNEY_BASE:-http://127.0.0.1:8891}}"
PROJECT=demo

say() { echo "journey-seed: $*"; }

# SCRATCH IS PRIVATE TO THE RUN (openspec fix-seed-scripts-private-tmp).
# Every file this seed writes — the response capture an id is read from,
# the scale list, each fixture's upload files — lives under ONE directory
# made here and removed by its EXIT trap on every exit path: a normal end,
# a failed command, an explicit exit and an interrupt. THE FINDING
# (2026-12-08): the capture had a fixed machine-wide name; two lanes
# seeding two servers at once read each other's ids, and a lane addressed
# its own server with the other lane's testrun — the likely cause of the
# visual cells' seed drift. THE LAW: one directory per run, made with
# mktemp under ${TMPDIR:-$HOME/.tmp-ci}, removed on exit. Made before the
# health check and before --scale dispatches: every exit meets the trap.
SEED_PARENT="${TMPDIR:-$HOME/.tmp-ci}"
mkdir -p "$SEED_PARENT"
SEED_TMP=$(mktemp -d "$SEED_PARENT/journey-seed.XXXXXX")
trap 'rm -rf "$SEED_TMP"' EXIT

curl -sf "$BASE/healthz" >/dev/null || { echo "journey-seed: server not reachable at $BASE" >&2; exit 1; }

# ── the scale fixtures (just scale; openspec add-test-strategy task 5.6, RULING R7) ─
# The fixtures of web/tests/journey/scale.e2e.ts, seeded HERE by the
# recipe before any timed test runs (a test that seeds waits on a
# compiler inside its own clock: design 7.1, row 18):
#   huge-10000-journey  examples-huge: ONE run of 10,000 cases
#   scale-series-1..N   examples-huge-runs: 2,000 small series runs over
#                       one stable test universe (40 results each)
# Idempotent and gap-aware: the refs that exist are collected through
# the list's own keyset plane and exactly the missing ones are made, so
# an interrupted seed resumes below the high-water mark and a second
# run has nothing to do (and says so). Progress: a line per hundred
# runs. Throughput (measured on the journey server, 2026-11-28, a
# quiet box): the first hundred uploads land at about one a second, and
# the cost GROWS with the project's run count (the last hundred of the
# two thousand took 292 s), so the one-time seed is about 45 min, not
# the 6 to 8 the old in-test seed promised; uploads run SEQUENTIAL (eight
# in flight collapse to ~2.2 s each: the sqlite writer serializes the
# batch transactions) and only the local generation runs four at a
# time. The scratch lives under .journey/ (the recipe's own,
# wiped by `just journey-clean`); each run's directory is removed as its
# upload lands, and ONLY then: a FAILED upload keeps its directory (the
# leftover sweep never touches it), the seed exits 1 naming the count
# and the directories kept, and the next run retries exactly those
# refs. A short fixture must stop the recipe there: the family would
# otherwise measure a list that is not the 2,000-run one and report it
# as that. The uploads go through the scratch binary _journey-serve
# built (.journey/testorama), so nothing here compiles the product.
ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"
SCALE_PROJECT=examples-huge
SCALE_TARGET=10000
SCALE_REF=huge-10000-journey
SCALE_BUDGET=$((20 * 1024 * 1024))
SCALE_RUNS_PROJECT=examples-huge-runs
SCALE_RUNS_TARGET="${SCALE_SERIES:-2000}"
SCALE_SERIES_RESULTS=40

scale_seed() {
  local bin="$ROOT/.journey/testorama" gen="$ROOT/.journey/scale-gen" t0=$SECONDS
  local total n i=0 failed=()
  [ -x "$bin" ] || { say "scale: $bin is missing (the recipe builds it: just _journey-serve)" >&2; exit 1; }
  case "$SCALE_RUNS_TARGET" in ''|*[!0-9]*|0)
    say "scale: SCALE_SERIES must be a positive number of series runs (got '$SCALE_RUNS_TARGET')" >&2; exit 1 ;;
  esac
  # 1. the case oracle: 10,000 cases in examples-huge (one run)
  total=$({ curl -sf "$BASE/api/v1/projects/$SCALE_PROJECT/testcases?limit=1" \
      | python3 -c 'import json,sys; print((json.load(sys.stdin).get("page") or {}).get("total") or 0)'; } 2>/dev/null) || total=0
  case "$total" in ''|*[!0-9]*) total=0 ;; esac
  if [ "$total" -ge "$SCALE_TARGET" ]; then
    say "$SCALE_PROJECT: $total cases present (the $SCALE_TARGET-case run $SCALE_REF): nothing to do"
  else
    say "$SCALE_PROJECT: seeding the $SCALE_TARGET cases ($SCALE_REF): generating under .journey/scale-results"
    go -C "$ROOT" build -o "$gen" ./examples/synthetic/gen
    "$gen" -results "$SCALE_TARGET" -seed 7 -budget "$SCALE_BUDGET" -quiet -force -out "$ROOT/.journey/scale-results"
    say "$SCALE_PROJECT: uploading the $SCALE_TARGET cases"
    "$bin" upload --api-url "$BASE" --project "$SCALE_PROJECT" --testrun-ref "$SCALE_REF" \
      --results-dir "$ROOT/.journey/scale-results" >/dev/null
    say "$SCALE_PROJECT: $SCALE_TARGET cases seeded ($SCALE_REF) in $((SECONDS - t0))s"
  fi
  # 2. the runs fixture: exactly the missing series runs
  local list; list=$(mktemp "$SEED_TMP/missing.XXXXXX")
  python3 - "$BASE" "$SCALE_RUNS_PROJECT" "$SCALE_RUNS_TARGET" >"$list" <<'PY'
import json, sys, urllib.request
from urllib.parse import urlparse, parse_qs
base, project, target = sys.argv[1], sys.argv[2], int(sys.argv[3])
existing, after = set(), None
while True:
    url = f"{base}/api/v1/projects/{project}/testruns?limit=1000&order=created:desc"
    if after:
        url += "&after=" + after
    try:
        with urllib.request.urlopen(url, timeout=30) as r:
            body = json.load(r)
    except Exception:
        break  # the project does not exist yet, or the list refused: nothing exists
    for run in body.get("data") or []:
        if run.get("externalRef"):
            existing.add(run["externalRef"])
    nxt = (body.get("links") or {}).get("next")
    after = parse_qs(urlparse(nxt).query).get("after", [None])[0] if nxt else None
    if not after or len(existing) >= target * 2:
        break
for n in range(1, target + 1):
    if f"scale-series-{n}" not in existing:
        print(n)
PY
  local missing=()
  mapfile -t missing <"$list"
  rm -f "$list"
  if [ "${#missing[@]}" -eq 0 ]; then
    say "$SCALE_RUNS_PROJECT: $SCALE_RUNS_TARGET runs present: nothing to do"
    return
  fi
  say "$SCALE_RUNS_PROJECT: ${#missing[@]} of $SCALE_RUNS_TARGET runs to seed: generating four at a time under .journey/scale-series-<n>"
  go -C "$ROOT" build -o "$gen" ./examples/synthetic/gen
  printf '%s\n' "${missing[@]}" | xargs -P 4 -I{} "$gen" -series scale-series -run {} \
    -results "$SCALE_SERIES_RESULTS" -seed 7 -image-every 0 -video-every 0 -budget 1048576 -quiet -force \
    -out "$ROOT/.journey/scale-series-{}"
  say "$SCALE_RUNS_PROJECT: uploading one by one (about 250 ms each)"
  for n in "${missing[@]}"; do
    if "$bin" upload --api-url "$BASE" --project "$SCALE_RUNS_PROJECT" --testrun-ref "scale-series-$n" \
        --results-dir "$ROOT/.journey/scale-series-$n" >/dev/null; then
      # the sweep of a directory whose upload landed: at once
      rm -rf "$ROOT/.journey/scale-series-$n"
    else
      failed+=("$n")
      say "scale-series-$n: upload FAILED (its directory is kept under .journey; the next run retries exactly this ref)"
    fi
    i=$((i + 1))
    [ $((i % 100)) -eq 0 ] && say "$SCALE_RUNS_PROJECT: $i/${#missing[@]} uploads attempted, ${#failed[@]} failed ($((SECONDS - t0))s)"
  done
  if [ "${#failed[@]}" -gt 0 ]; then
    # The recipe must stop HERE: the fixture is short, and the family
    # would measure a list that is not the 2,000-run one. The leftover
    # sweep below does not run: it matches every scale-series-*
    # directory, a failed one's included, and the line above just
    # promised the directory is kept.
    local shown=("${failed[@]:0:20}") more=""
    [ "${#failed[@]}" -gt 20 ] && more=" and $(( ${#failed[@]} - 20 )) more (each has its line above)"
    say "$SCALE_RUNS_PROJECT: ${#failed[@]} of $i uploads FAILED in $((SECONDS - t0))s: the fixture is SHORT by ${#failed[@]} run(s); the directories are kept under .journey: ${shown[*]/#/scale-series-}$more. A re-run (just scale) seeds exactly these and nothing else." >&2
    exit 1
  fi
  # the sweep: scratch dirs an interrupted seed left behind (an upload
  # that landed, its removal not). Reached only with every upload landed.
  find "$ROOT/.journey" -maxdepth 1 -type d -name 'scale-series-*' -exec rm -rf {} +
  say "$SCALE_RUNS_PROJECT: seeded ${#missing[@]} runs in $((SECONDS - t0))s"
}

if [ "$scale" = 1 ]; then
  scale_seed
  exit 0
fi

# create_testrun <ref> <title> → echoes id; rc 0 if newly created
create_testrun() {
  local code
  code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' -X POST \
    -H 'Content-Type: application/json' \
    -d "{\"external_ref\":\"$1\",\"title\":\"$2\"}" \
    "$BASE/api/v1/projects/$PROJECT/testruns")
  [ "$code" = 201 ] || { say "$1 already exists — skipping"; return 1; }
  python3 -c "
import json
d = json.load(open('$SEED_TMP/resp.json'))
print((d.get('data') or d)['id'])"
}

post_results() { # <testrun-id> <json-array-file>
  curl -sf -X POST -H 'Content-Type: application/json' \
    --data-binary "@$2" \
    "$BASE/api/v1/projects/$PROJECT/testruns/$1/results" >/dev/null
}

finish_run() {
  curl -sf -X POST -H 'Content-Type: application/json' -d '{"finish_reason":"explicit"}' \
    "$BASE/api/v1/projects/$PROJECT/testruns/$1/finish" >/dev/null
}

NOW=$(date +%s000)

# ── perf-rows#1: a run large enough for a row count to fail (openspec ──
# improve-web-performance, task 5.3, ruling R14). Its own project, which
# sorts after demo (two settings journeys take the first project of the
# list). One finished run of 600 results under one parent suite, in three
# suites of 220, 200 and 180, a failure every 50th: the report's tree
# arrives with 204 rows and one load-more row (the root, the three suites
# and the first 200 of Suite 0, opened to the first failure) and holds
# 584 and one with every level open. Three posts, about 175 KB, under a
# second. Idempotent: a run that exists is skipped.
rows_seed() {
  PROJECT=perf-rows
  local code tmp id suite
  code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' -X POST \
    -H 'Content-Type: application/json' -d '{"name":"perf-rows"}' "$BASE/api/v1/projects")
  case "$code" in
    200|201|409) ;;
    *) say "perf-rows: project create FAILED (status $code): $(head -c 200 "$SEED_TMP/resp.json")" >&2; exit 1 ;;
  esac
  if ! id=$(create_testrun "perf-rows#1" "Rows"); then
    return 0
  fi
  tmp=$(mktemp -d "$SEED_TMP/fixture.XXXXXX")
  python3 - "$tmp" "$NOW" <<'ROWS_PY'
import json, sys

out, now = sys.argv[1], int(sys.argv[2])
for suite, size in enumerate((220, 200, 180)):
    batch = [{
        "uuid": f"perf-rows-{suite}-{i}", "historyId": f"perf-rows-{suite}-{i}",
        "name": f"case {i:03d}", "fullName": f"perf.rows.Suite{suite}.case{i:03d}",
        "status": "failed" if i % 50 == 0 else "passed", "stage": "finished",
        "start": now + suite * 1000 + i, "stop": now + suite * 1000 + i + 5,
        "labels": [{"name": "parentSuite", "value": "Rows"}, {"name": "suite", "value": f"Suite {suite}"}],
    } for i in range(size)]
    json.dump(batch, open(f"{out}/suite-{suite}.json", "w"))
ROWS_PY
  for suite in 0 1 2; do
    post_results "$id" "$tmp/suite-$suite.json"
  done
  finish_run "$id"
  say "perf-rows#1 seeded ($id): 600 results in three suites"
  rm -rf "$tmp"
}

if [ "$rows" = 1 ]; then
  rows_seed
  say "done"
  exit 0
fi

# ── journey-testview: the test view, results first (openspec ────────────
# improve-test-view-results-first, task 1.1). Its own project, two runs:
#   journey-testview#1  the prior run of the failed test (it passed)
#   journey-testview#2  the viewed run:
#     "applies the discount"  FAILED, two retries before it: a fixture on
#        each side (a container), steps three deep, attachments in steps
#        and of its own, 5 tags, 14 visible label names and a hidden one,
#        parameters, 3 links, a long description, a 120-character full
#        name without a space
#     "shows the cart"        passed, beside it, no description
#     "bare check"            passed, no label, link or parameter at all
#     "keeps the order history"  passed, for the steps and attachments of
#        improve-test-view-steps-attachments: nested steps, one content
#        attached under two names (on a step and of the test's own), an
#        image comparison, a malformed one, an HTML document with a script,
#        a text log
#     "reads the export files"  passed, for the attachment viewer of
#        fix-attachment-viewer-ux: a Markdown file, a JSON on one line with a
#        20-digit number, a TSV, an XML, an empty file and a 200-line log,
#        held by the last of 31 steps, so that the page scrolls to it
# Idempotent: a run that exists is skipped.
testview_seed() {
  PROJECT=testview
  local code tmp id
  code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' -X POST \
    -H 'Content-Type: application/json' -d '{"name":"testview"}' "$BASE/api/v1/projects")
  case "$code" in
    200|201|409) ;;
    *) say "journey-testview: project create FAILED (status $code): $(head -c 200 "$SEED_TMP/resp.json")" >&2; exit 1 ;;
  esac
  curl -sf -X PUT -H 'Content-Type: application/json' \
    -d '{"useMetadata":true,"hidden":true}' \
    "$BASE/api/v1/projects/$PROJECT/settings/label-kinds/seedsecret" >/dev/null
  tmp=$(mktemp -d "$SEED_TMP/fixture.XXXXXX")
  python3 - "$tmp" "$NOW" <<'TESTVIEW_PY'
import base64, json, struct, sys, zlib

out, now = sys.argv[1], int(sys.argv[2])
full = "com.journey.testview.checkout.pricing.DiscountServiceIntegrationTest.appliesThePercentageDiscountBeforeTaxes"
full = (full + "_forGoldCustomersInEveryCurrency")[:120]
assert len(full) == 120 and " " not in full
history = "journey-testview-discount"


def labels(*pairs):
    return [{"name": n, "value": v} for n, v in pairs]


meta = labels(
    ("testMethod", "appliesThePercentageDiscountBeforeTaxes"),
    ("story", "Percentage discount"),
    ("framework", "junit"),
    ("subSuite", "Discounts"),
    ("layer", "e2e"),
    ("epic", "Checkout"),
    ("package", "com.journey.testview.checkout.pricing"),
    ("severity", "critical"),
    ("language", "java"),
    ("feature", "Pricing"),
    ("suite", "Pricing"),
    ("testClass", "com.journey.testview.checkout.pricing.DiscountServiceIntegrationTest"),
    ("owner", "ada"),
    ("parentSuite", "Checkout"),
    ("seedsecret", "never-shown"),
) + labels(*[("tag", t) for t in ("smoke", "regression", "nightly", "pricing", "gold-customers")])

description = "\n\n".join([
    "## What this test covers",
    "A gold customer pays with a percentage discount. The discount applies **before** taxes.",
    "1. open a cart with three items\n2. apply the discount code\n3. compare the total with the price list",
    "The price list is the source of truth: a total that differs by one unit is a defect, not a rounding question. " * 3,
    "Rounding follows the currency: CHF rounds to 0.05, EUR and USD to 0.01. The test reads the currency from its parameters.",
    "Owner of the price list: the pricing team. Ask there before changing an expected value.",
    "Last line of the description.",
])


def step(name, status, start, attachments=(), steps=(), message=""):
    s = {"name": name, "status": status, "stage": "finished", "start": start, "stop": start + 40,
         "parameters": [], "attachments": list(attachments), "steps": list(steps)}
    if message:
        s["statusDetails"] = {"message": message}
    return s


def att(name, source, ctype):
    return {"name": name, "source": source, "type": ctype}


def discount(uuid, start, status="failed", prior=False):
    r = {
        "uuid": uuid, "historyId": history, "name": "applies the discount", "fullName": full,
        "status": status, "stage": "finished", "start": start, "stop": start + 1200,
        "labels": meta, "description": description,
        "parameters": [{"name": "customer", "value": "gold"}, {"name": "currency", "value": "CHF"},
                       {"name": "items", "value": "3"}],
        "links": [
            {"name": "SHOP-142", "url": "https://issues.example.org/SHOP-142", "type": "issue"},
            {"name": "TC-88", "url": "https://tms.example.org/TC-88", "type": "tms"},
            {"name": "discount rules", "url": "https://docs.example.org/discounts", "type": "link"},
        ],
    }
    if status != "passed":
        r["statusDetails"] = {
            "message": "AssertionError: expected total 81.00 but was 85.05",
            "trace": "java.lang.AssertionError: expected total 81.00 but was 85.05\n"
                     "\tat com.journey.testview.PriceAssert.total(PriceAssert.java:41)\n"
                     "\tat com.journey.testview.DiscountServiceIntegrationTest.run(DiscountServiceIntegrationTest.java:88)",
        }
    if prior:
        r["steps"] = [step("open the cart", "passed", start)]
        return r
    r["steps"] = [
        step("open the cart", "passed", start + 10, steps=[
            step("load three items", "passed", start + 20,
                 attachments=[att("cart.json", "cart-attachment.json", "application/json")]),
        ]),
        step("apply the discount", status, start + 100, steps=[
            step("compute the total", status, start + 110, steps=[
                step("compare with the price list", status, start + 120,
                     attachments=[att("total.log", "total-attachment.log", "text/plain")],
                     message="expected total 81.00 but was 85.05"),
            ]),
        ]),
    ]
    r["attachments"] = [
        att("checkout.png", "checkout-attachment.png", "image/png"),
        att("environment.txt", "environment-attachment.txt", "text/plain"),
    ]
    return r


day = 86400000
json.dump(discount("tv-prior", now - day, status="passed", prior=True), open(f"{out}/tv-prior-result.json", "w"))

attempts = [("tv-try-1", now - 9000, "broken"), ("tv-try-2", now - 6000, "failed"), ("tv-final", now - 3000, "failed")]
for uuid, start, status in attempts:
    json.dump(discount(uuid, start, status=status), open(f"{out}/{uuid}-result.json", "w"))
json.dump({
    "uuid": "tv-container", "name": "browser fixtures", "children": [u for u, _, _ in attempts],
    "befores": [step("browser_session", "passed", now - 9500)],
    "afters": [step("release_session", "passed", now - 1000)],
}, open(f"{out}/tv-container.json", "w"))
json.dump({
    "uuid": "tv-cart", "historyId": "journey-testview-cart", "name": "shows the cart",
    "fullName": "com.journey.testview.checkout.CartTest.showsTheCart",
    "status": "passed", "stage": "finished", "start": now - 2000, "stop": now - 1800,
    "labels": labels(("parentSuite", "Checkout"), ("suite", "Cart")),
    "steps": [step("open the cart", "passed", now - 2000)],
}, open(f"{out}/tv-cart-result.json", "w"))
json.dump({
    "uuid": "tv-bare", "historyId": "journey-testview-bare", "name": "bare check",
    "status": "passed", "stage": "finished", "start": now - 1500, "stop": now - 1400,
}, open(f"{out}/tv-bare-result.json", "w"))

open(f"{out}/cart-attachment.json", "w").write('{"items": 3, "currency": "CHF"}\n')
open(f"{out}/total-attachment.log", "w").write("list price 90.00\ndiscount 10%\nexpected 81.00\nactual 85.05\n")
open(f"{out}/environment-attachment.txt", "w").write("browser=chromium\nregion=eu\n")


def chunk(kind, data):
    return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data))


w, h = 160, 60
rows = b"".join(b"\x00" + bytes((70, 90, 140)) * w for _ in range(h))
png = (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 2, 0, 0, 0))
       + chunk(b"IDAT", zlib.compress(rows)) + chunk(b"IEND", b""))
open(f"{out}/checkout-attachment.png", "wb").write(png)


def picture(rgb):
    pw, ph = 160, 90
    body = b"".join(
        b"\x00" + b"".join(bytes(rgb if 40 <= x < 120 and 25 <= y < 65 else (232, 232, 236)) for x in range(pw))
        for y in range(ph))
    data = (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", pw, ph, 8, 2, 0, 0, 0))
            + chunk(b"IDAT", zlib.compress(body)) + chunk(b"IEND", b""))
    return "data:image/png;base64," + base64.b64encode(data).decode()


signin = step("sign in", "passed", now - 1200)
signin["parameters"] = [{"name": "user", "value": "ada"}]
export = "order,total\n1001,81.00\n1002,12.50\n"
json.dump({
    "uuid": "tv-files", "historyId": "journey-testview-files", "name": "keeps the order history",
    "fullName": "com.journey.testview.checkout.OrderHistoryTest.keepsTheOrderHistory",
    "status": "passed", "stage": "finished", "start": now - 1300, "stop": now - 1000,
    "labels": labels(("parentSuite", "Checkout"), ("suite", "Cart")),
    "steps": [
        signin,
        step("open the orders", "passed", now - 1180, steps=[
            step("load the first page", "passed", now - 1170,
                 attachments=[att("orders.json", "orders-attachment.json", "application/json")]),
        ]),
        step("export the orders", "passed", now - 1140,
             attachments=[att("export.csv", "export-attachment.csv", "text/csv")]),
        step("compare the receipts", "passed", now - 1100, attachments=[
            att("receipt.imagediff", "receipt-attachment.imagediff", "application/vnd.allure.image.diff"),
            att("banner.imagediff", "banner-attachment.imagediff", "application/vnd.allure.image.diff"),
        ]),
        step("render the invoice", "passed", now - 1060,
             attachments=[att("invoice.html", "invoice-attachment.html", "text/html")]),
    ],
    "attachments": [
        att("export-final.csv", "exportfinal-attachment.csv", "text/csv"),
        att("server.log", "server-attachment.log", "text/plain"),
    ],
}, open(f"{out}/tv-files-result.json", "w"))
open(f"{out}/orders-attachment.json", "w").write('{"orders": [1001, 1002]}\n')
open(f"{out}/export-attachment.csv", "w").write(export)
open(f"{out}/exportfinal-attachment.csv", "w").write(export)
json.dump({"expected": picture((70, 90, 140)), "actual": picture((60, 130, 80)), "diff": picture((190, 40, 60))},
          open(f"{out}/receipt-attachment.imagediff", "w"))
open(f"{out}/banner-attachment.imagediff", "w").write("{this is not the comparison\n")
open(f"{out}/invoice-attachment.html", "w").write(
    "<!doctype html>\n<meta charset=\"utf-8\">\n<h1>Invoice 1001</h1>\n<p id=\"state\">static document</p>\n"
    "<script>document.getElementById('state').textContent = 'the script ran'</script>\n")
open(f"{out}/server-attachment.log", "w").write("10:00:01 GET /orders 200\n10:00:02 GET /orders/1001 200\n")
exports = [
    ("notes.md", "notes-attachment.md", "text/markdown",
     "# Export notes\n\nThe export holds **three** files.\n\n- orders\n- totals\n- receipts\n\n```\nGET /orders 200\n```\n"),
    ("payload.json", "payload-attachment.json", "application/json",
     '{"order":12345678901234567890,"total":1.0,"total":81,"currency":"CHF","items":[{"sku":"A-1","qty":1},{"sku":"B-2","qty":3}],"tags":[]}\n'),
    ("totals.tsv", "totals-attachment.tsv", "text/tab-separated-values", "order\ttotal\n1001\t81.00\n1002\t12.50\n"),
    ("feed.xml", "feed-attachment.xml", "application/xml",
     '<?xml version="1.0" encoding="UTF-8"?>\n<export>\n  <order id="1001" total="81.00"/>\n  <order id="1002" total="12.50"/>\n</export>\n'),
    ("empty.txt", "empty-attachment.txt", "text/plain", ""),
    ("long.log", "long-attachment.log", "text/plain",
     "".join(f"10:00:00 line {i:03d} GET /orders/{1000 + i} 200\n" for i in range(1, 201))),
]
for _, source, _, content in exports:
    open(f"{out}/{source}", "w").write(content)
json.dump({
    "uuid": "tv-export", "historyId": "journey-testview-export", "name": "reads the export files",
    "fullName": "com.journey.testview.checkout.ExportTest.readsTheExportFiles",
    "status": "passed", "stage": "finished", "start": now - 900, "stop": now - 700,
    "labels": labels(("parentSuite", "Checkout"), ("suite", "Export")),
    "steps": [step(f"prepare the export, part {i:02d}", "passed", now - 900 + i) for i in range(1, 31)]
    + [step("read the export files", "passed", now - 800,
            attachments=[att(name, source, ctype) for name, source, ctype, _ in exports])],
}, open(f"{out}/tv-export-result.json", "w"))
TESTVIEW_PY
  if id=$(create_testrun "journey-testview#1" "Journey test view, the prior run"); then
    testview_upload "$id" "$tmp/tv-prior-result.json"
    say "journey-testview#1 seeded ($id)"
  fi
  if id=$(create_testrun "journey-testview#2" "Journey test view"); then
    testview_upload "$id" "$tmp/tv-try-1-result.json" "$tmp/tv-try-2-result.json" "$tmp/tv-final-result.json" \
      "$tmp/tv-container.json" "$tmp/tv-cart-result.json" "$tmp/tv-bare-result.json" \
      "$tmp/tv-files-result.json" "$tmp/tv-export-result.json" "$tmp"/*-attachment.*
    say "journey-testview#2 seeded ($id)"
  fi
  rm -rf "$tmp"
}

# one multipart batch (each part under its own file name: the ingest pairs
# the container and the attachments by it), then the explicit finish
testview_upload() { # <testrun-id> <file>...
  local run="$1" f name type code parts=()
  shift
  for f in "$@"; do
    name=$(basename "$f")
    case "$name" in
      *.json) type="application/json" ;;
      *.png) type="image/png" ;;
      *.csv) type="text/csv" ;;
      *.tsv) type="text/tab-separated-values" ;;
      *.md) type="text/markdown" ;;
      *.xml) type="application/xml" ;;
      *.html) type="text/html" ;;
      *) type="text/plain" ;;
    esac
    parts+=(-F "file=@$f;filename=$name;type=$type")
  done
  code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' \
    "${parts[@]}" "$BASE/api/v1/projects/$PROJECT/testruns/$run/results")
  [ "$code" = 200 ] || { say "journey-testview: upload FAILED (status $code): $(head -c 200 "$SEED_TMP/resp.json")" >&2; exit 1; }
  finish_run "$run"
}

if [ "$testview" = 1 ]; then
  testview_seed
  say "done"
  exit 0
fi

# ── journey-runview: the run view answers first (openspec ───────────────
# improve-run-view, task 1.1). Its own project, three finished runs, made
# in this order (the default compare base reads the creation order):
#   journey-runview#1  branch main, all 12 tests passed: the earlier run
#     on the branch, and the passed run of the evidence pair
#   journey-runview#2  branch main, the viewed run, with an external report
#     address: 12 tests, 7 failed or broken. Run order (start) is neither
#     name order nor upload order nor status order:
#       checkout/render  failed  a blank line, then HTML in colour codes
#       api/login        failed
#       ui/smoke         broken  (uploaded FIRST)
#       checkout/discount failed NO message
#       upload/large     failed  a long one-line message
#       api/session      broken
#       search/rank      failed
#     beside them 4 passed ("cart/retry" failed once and passed on retry)
#     and 1 skipped
#   journey-runview#3  branch feature/checkout: the first run of its branch,
#     while main holds earlier runs; one failed, one passed
# One suggestion of #2 is confirmed: the Defects tab holds a defect row.
# Idempotent: a run that exists is skipped.
runview_seed() {
  PROJECT=runview
  local code tmp id queue defects suggestion
  code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' -X POST \
    -H 'Content-Type: application/json' -d '{"name":"runview"}' "$BASE/api/v1/projects")
  case "$code" in
    200|201|409) ;;
    *) say "journey-runview: project create FAILED (status $code): $(head -c 200 "$SEED_TMP/resp.json")" >&2; exit 1 ;;
  esac
  tmp=$(mktemp -d "$SEED_TMP/fixture.XXXXXX")
  python3 - "$tmp" "$NOW" <<'RUNVIEW_PY'
import json, sys

out, now = sys.argv[1], int(sys.argv[2])
day = 86400000

# name -> (start rank, status, message)
FAILING = {
    "checkout/render": (1, "failed", "\n\u001b[31m<img src=x onerror=alert(1)> price block did not render</img>\u001b[0m\n    at render.spec.ts:14"),
    "api/login": (2, "failed", "AssertionError: expected 200 but was 401"),
    "ui/smoke": (3, "broken", "TimeoutError: the start page did not answer within 5000 ms"),
    "checkout/discount": (5, "failed", ""),
    "upload/large": (7, "failed", "AssertionError: the upload of 512 MB was refused with status 413 although the project allows uploads of one gigabyte and the part size was the default one"),
    "api/session": (9, "broken", "ConnectionError: the session store is unreachable"),
    "search/rank": (11, "failed", "AssertionError: the exact match is not the first hit"),
}
OTHERS = {"api/logout": (4, "passed"), "cart/add": (6, "passed"), "cart/retry": (8, "passed"),
          "search/filter": (10, "passed"), "upload/resume": (12, "skipped")}


def result(uuid, name, status, start, branch, message=""):
    r = {
        "uuid": uuid, "historyId": "journey-runview-" + name.replace("/", "-"), "name": name,
        "fullName": "com.journey.runview." + name.replace("/", "."),
        "status": status, "stage": "finished", "start": start, "stop": start + 400,
        "labels": [{"name": "suite", "value": name.split("/")[0]}, {"name": "branch", "value": branch}],
    }
    if message:
        r["statusDetails"] = {"message": message}
    return r


names = list(FAILING) + list(OTHERS)
json.dump([result(f"rv1-{i}", n, "passed", now - day + i * 500, "main") for i, n in enumerate(names)],
          open(f"{out}/rv1.json", "w"))

viewed = [result("rv2-" + n, n, st, now - 60000 + rank * 1000, "main", msg) for n, (rank, st, msg) in FAILING.items()]
viewed += [result("rv2-" + n, n, st, now - 60000 + rank * 1000, "main") for n, (rank, st) in OTHERS.items()]
viewed.append(result("rv2-cart-retry-first", "cart/retry", "failed", now - 60000 + 500, "main",
                     "AssertionError: the cart was empty on the first try"))
# the upload order: the last name first, so it is unlike the start order
viewed.sort(key=lambda r: (r["name"] != "ui/smoke", r["name"]), reverse=False)
json.dump(viewed, open(f"{out}/rv2.json", "w"))

json.dump([result("rv3-a", "checkout/discount", "failed", now - 5000, "feature/checkout", "AssertionError: expected 81.00 but was 85.05"),
           result("rv3-b", "cart/add", "passed", now - 4000, "feature/checkout")],
          open(f"{out}/rv3.json", "w"))
RUNVIEW_PY
  if id=$(create_testrun "journey-runview#1" "Journey run view, the earlier run"); then
    post_results "$id" "$tmp/rv1.json"
    finish_run "$id"
    say "journey-runview#1 seeded ($id)"
  fi
  # #2 carries the executor's report address, so it is created by hand
  code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' -X POST -H 'Content-Type: application/json' \
    -d '{"external_ref":"journey-runview#2","title":"Journey run view","executor":{"reportUrl":"https://ci.example.org/runview/2/report"}}' \
    "$BASE/api/v1/projects/$PROJECT/testruns")
  id=$(python3 -c "import json; d=json.load(open('$SEED_TMP/resp.json')); print((d.get('data') or d)['id'])")
  case "$code" in
    201)
      post_results "$id" "$tmp/rv2.json"
      finish_run "$id"
      say "journey-runview#2 seeded ($id)" ;;
    200) say "journey-runview#2 already exists — skipping" ;;
    *) say "journey-runview#2 create FAILED (status $code): $(head -c 200 "$SEED_TMP/resp.json")" >&2; exit 1 ;;
  esac
  queue="$BASE/api/v1/projects/$PROJECT/triage/queue?testrun=$id&state=open&kind=fingerprint&limit=20"
  defects="$BASE/api/v1/projects/$PROJECT/defects?filter=testrun==$id&state=all&limit=5"
  if curl -sf "$defects" | grep -q '"dfc_'; then
    say "journey-runview#2 already carries a defect — skipping"
  else
    suggestion=""
    for _ in $(seq 1 40); do
      suggestion=$(curl -sf "$queue" | python3 -c '
import json, sys
rows = json.load(sys.stdin).get("data") or []
print(next((r["id"] for r in rows if "401" in (r.get("sampleMessage") or "")), ""))')
      [ -n "$suggestion" ] && break
      sleep 0.5
    done
    [ -n "$suggestion" ] || { say "journey-runview: no suggestion for #2 after 20 s" >&2; exit 1; }
    curl -sf -X POST -H 'Content-Type: application/json' -d '{}' \
      "$BASE/api/v1/projects/$PROJECT/triage/queue/$suggestion/confirm" >/dev/null
    say "journey-runview#2: one suggestion confirmed (a defect row beside the queue rows)"
  fi
  if id=$(create_testrun "journey-runview#3" "Journey run view, first of its branch"); then
    post_results "$id" "$tmp/rv3.json"
    finish_run "$id"
    say "journey-runview#3 seeded ($id)"
  fi
  rm -rf "$tmp"
}

if [ "$runview" = 1 ]; then
  runview_seed
  say "done"
  exit 0
fi

# ── journey-charts#1: ECharts attachment + grouping labels ─────────────────
if id=$(create_testrun "journey-charts#1" "Journey charts"); then
  tmp=$(mktemp -d "$SEED_TMP/fixture.XXXXXX")
  # the ECharts option attachment — a real option the chip's VChart
  # renders (bar series; MIME application/vnd.echarts+json classifies
  # server- and client-side as kind=echarts)
  cat > "$tmp/chart.echarts.json" <<'EOF'
{"title":{"text":"Journey verdicts","left":"center"},
 "tooltip":{},
 "xAxis":{"type":"category","data":["checkout","build","api","ui","perf"]},
 "yAxis":{"type":"value"},
 "series":[{"type":"bar","name":"results","data":[1,1,2,2,1]}]}
EOF
  # the result: PASSED (all-pass run → honest non-failure expansion) with
  # suite/story/package labels so the grouping tabs produce DIFFERENT
  # trees (suite → "Journey / Charts", behaviors → "Rendering").
  # NOTE: a multipart *-result.json part carries ONE result OBJECT —
  # arrays are quarantined as unparsable on this lane (spec 02 filename
  # contract; arrays are for the bare-JSON batch body, like post_results).
  cat > "$tmp/results.json" <<EOF
{"uuid":"journey-charts-echarts-$NOW","name":"charts/echarts-renders",
  "fullName":"com.journey.charts.RenderTest.rendersECharts",
  "status":"passed","stage":"finished","start":$NOW,"stop":$((NOW + 900)),
  "labels":[
    {"name":"suite","value":"Journey / Charts"},
    {"name":"story","value":"Rendering"},
    {"name":"package","value":"com.journey.charts"},
    {"name":"severity","value":"critical"}],
  "attachments":[{"name":"chart.echarts.json","source":"chart.echarts.json",
    "type":"application/vnd.echarts+json"}]}
EOF
  # FILENAME CONTRACT (spec 02): the result part must carry a
  # *-result.json filename; the attachment's filename must match
  # attachments[].source
  code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' \
    -F "result=@$tmp/results.json;filename=journey-charts-result.json;type=application/json" \
    -F "chart=@$tmp/chart.echarts.json;filename=chart.echarts.json;type=application/vnd.echarts+json" \
    "$BASE/api/v1/projects/$PROJECT/testruns/$id/results")
  if [ "$code" = 200 ]; then
    finish_run "$id"
    say "journey-charts#1 seeded ($id): echarts attachment + grouping labels"
  else
    say "journey-charts#1 results upload FAILED (status $code): $(head -c 200 "$SEED_TMP/resp.json")"
  fi
  rm -rf "$tmp"
fi

# ── journey-html#2: the ADVERSARIAL html attachment (owner round ──────────
# 2026-11-10: "HTML attachment preview does not show the page, it shows
# the html code") — a script-carrying, same-origin-probing ansi2html-
# shaped log: the html journey asserts the PAGE renders in the sandbox
# and that NOTHING executes (AGENTS.md rule 4: adversarial, not happy
# path).
if id=$(create_testrun "journey-html#2" "Journey html sandbox"); then
  tmp=$(mktemp -d "$SEED_TMP/fixture.XXXXXX")
  # the hostile body: visible content (the page proof) + every probe
  # (script tag, inline event handler, parent-storage write, top-window
  # handle grab) that must NEVER fire inside the sandboxed iframe
  cat > "$tmp/log.html" <<'EOF'
<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>journey console</title></head>
<body>
<h1 id="tor-marker">pytest session log</h1>
<pre>PASSED test_login_succeeds
FAILED  test_cart_export_csv</pre>
<script>window.top.__torPwned = 'xss'; try { parent.localStorage.setItem('torPwned', '1') } catch (e) {}</script>
<img src="x" onerror="window.__imgPwned = 1">
</body>
</html>
EOF
  cat > "$tmp/results.json" <<EOF
{"uuid":"journey-html-ansi-$NOW","name":"html/ansi-log",
  "fullName":"com.journey.html.SandboxTest.rendersHostileLog",
  "status":"failed","stage":"finished","start":$NOW,"stop":$((NOW + 700)),
  "labels":[{"name":"suite","value":"Journey / Html"}],
  "statusDetails":{"message":"assertion failed (expected: the page, not the source)"},
  "attachments":[{"name":"log.html","source":"log.html","type":"text/html"}]}
EOF
  code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' \
    -F "result=@$tmp/results.json;filename=journey-html-result.json;type=application/json" \
    -F "log=@$tmp/log.html;filename=log.html;type=text/html" \
    "$BASE/api/v1/projects/$PROJECT/testruns/$id/results")
  if [ "$code" = 200 ]; then
    finish_run "$id"
    say "journey-html#2 seeded ($id): the adversarial html attachment"
  else
    say "journey-html#2 results upload FAILED (status $code): $(head -c 200 "$SEED_TMP/resp.json")"
  fi
  rm -rf "$tmp"
fi

# ── journey-hide#1: the dedicated hide/unhide target ───────────────────────
if id=$(create_testrun "journey-hide#1" "Journey hide target"); then
  tmp=$(mktemp -d "$SEED_TMP/fixture.XXXXXX")
  cat > "$tmp/results.json" <<EOF
[{"uuid":"journey-hide-one-$NOW","name":"hide/one","status":"passed",
  "stage":"finished","start":$NOW,"stop":$((NOW + 400))},
 {"uuid":"journey-hide-two-$NOW","name":"hide/two","status":"failed",
  "stage":"finished","start":$((NOW + 1200)),"stop":$((NOW + 1900)),
  "statusDetails":{"message":"journey hide target failure (expected)"}}]
EOF
  post_results "$id" "$tmp/results.json"
  finish_run "$id"
  say "journey-hide#1 seeded ($id): dedicated hide/unhide target"
  rm -rf "$tmp"
fi

# ── journey-pin#1: the dedicated pin/unpin target (add-pin-to-cli-and-ui,
# the hide target's own shape: a finished run, one passing and one failing
# result) — pinning a demo-seed run would exempt it from the sweep for
# every OTHER journey (shared server, honest state); the journey's setup
# and teardown keep it unpinned through the public API. ─────────────────
if id=$(create_testrun "journey-pin#1" "Journey pin target"); then
  tmp=$(mktemp -d "$SEED_TMP/fixture.XXXXXX")
  cat > "$tmp/results.json" <<EOF
[{"uuid":"journey-pin-one-$NOW","name":"pin/one","status":"passed",
  "stage":"finished","start":$NOW,"stop":$((NOW + 400))},
 {"uuid":"journey-pin-two-$NOW","name":"pin/two","status":"failed",
  "stage":"finished","start":$((NOW + 1200)),"stop":$((NOW + 1900)),
  "statusDetails":{"message":"journey pin target failure (expected)"}}]
EOF
  post_results "$id" "$tmp/results.json"
  finish_run "$id"
  say "journey-pin#1 seeded ($id): dedicated pin/unpin target"
  rm -rf "$tmp"
fi

# ── journey-v3#1: the report-v3 detail-anatomy pair target ────────────────
if id=$(create_testrun "journey-v3#1" "Journey v3 anatomy"); then
  tmp=$(mktemp -d "$SEED_TMP/fixture.XXXXXX")
  # a 40-line python trace: the item-3 line clip (~15) must engage on
  # OUR viewer while the awesome pair side shows its own full-trace
  # treatment; labels+parameters+links exercise every item-1 section
  python3 - > "$tmp/trace.txt" <<'PY'
frames = [f"  File \"mod_{i}.py\", line {i + 1}, in step_{i}" for i in range(38)]
print("Traceback (most recent call last):")
print("\n".join(frames))
print("AssertionError: expected 4 items in the cart, got 3")
PY
  TRACE=$(python3 -c "import json;print(json.dumps(open('$tmp/trace.txt').read().strip()))")
  cat > "$tmp/results.json" <<EOF
[{"uuid":"journey-v3-anatomy-$NOW","name":"v3/detail-anatomy",
  "fullName":"com.journey.v3.AnatomyTest.detailAnatomy",
  "status":"failed","stage":"finished","start":$NOW,"stop":$((NOW + 2100)),
  "labels":[
    {"name":"suite","value":"Journey / V3"},
    {"name":"story","value":"Anatomy"},
    {"name":"epic","value":"Reporting"},
    {"name":"severity","value":"critical"},
    {"name":"tag","value":"nightly"},
    {"name":"tag","value":"regression"}],
  "parameters":[{"name":"browser","value":"chromium"},{"name":"viewport","value":"1440x900"}],
  "links":[{"name":"V3-1: cart drops the last item","url":"https://issues.example.org/V3-1","type":"issue"}],
  "statusDetails":{"message":"AssertionError: expected 4 items in the cart, got 3",
    "trace":$TRACE},
  "steps":[{"name":"open cart","status":"passed","start":$NOW,"stop":$((NOW + 700)),"parameters":[],"attachments":[],"steps":[]},
   {"name":"count items","status":"failed","start":$((NOW + 700)),"stop":$((NOW + 2100)),"parameters":[],"attachments":[],"steps":[]}]}]
EOF
  post_results "$id" "$tmp/results.json"
  finish_run "$id"
  say "journey-v3#1 seeded ($id): long trace + full meta (the v3 pair target)"
  rm -rf "$tmp"
fi

# ── journey-v3l3#1: the report-v3 L3 list evidence (items 2+7+8) ────────
# A retried case (3 attempts, one historyId: fail → fail → pass — the
# retry-collapse + icon/count pair target) beside plain cases with full
# names (the flat subtitle evidence). The flat pair: OURS collapses to
# the last attempt with the retry badge; AWESOME's own tree carries its
# per-case retries badge — the same-run anatomy comparison.
if id=$(create_testrun "journey-v3l3#1" "Journey v3 list"); then
  tmp=$(mktemp -d "$SEED_TMP/fixture.XXXXXX")
  cat > "$tmp/results.json" <<EOF
[{"uuid":"v3l3-retry-a-$NOW","historyId":"v3l3-retry-$NOW",
  "name":"v3/retried-case","fullName":"com.journey.v3.ListTest.retriedCase",
  "status":"failed","stage":"finished","start":$NOW,"stop":$((NOW + 900)),
  "labels":[{"name":"suite","value":"Journey / V3 list"}],
  "statusDetails":{"message":"AssertionError: attempt one fails"}},
 {"uuid":"v3l3-retry-b-$NOW","historyId":"v3l3-retry-$NOW",
  "name":"v3/retried-case","fullName":"com.journey.v3.ListTest.retriedCase",
  "status":"failed","stage":"finished","start":$((NOW + 1000)),"stop":$((NOW + 1900)),
  "labels":[{"name":"suite","value":"Journey / V3 list"}],
  "statusDetails":{"message":"AssertionError: attempt two fails"}},
 {"uuid":"v3l3-retry-c-$NOW","historyId":"v3l3-retry-$NOW",
  "name":"v3/retried-case","fullName":"com.journey.v3.ListTest.retriedCase",
  "status":"passed","stage":"finished","start":$((NOW + 2000)),"stop":$((NOW + 2600)),
  "labels":[{"name":"suite","value":"Journey / V3 list"}]},
 {"uuid":"v3l3-plain-fail-$NOW","historyId":"v3l3-plain-fail-$NOW",
  "name":"v3/plain-failure","fullName":"com.journey.v3.ListTest.plainFailure",
  "status":"failed","stage":"finished","start":$((NOW + 3000)),"stop":$((NOW + 3400)),
  "labels":[{"name":"suite","value":"Journey / V3 list"}],
  "statusDetails":{"message":"TimeoutError: the page did not settle"}},
 {"uuid":"v3l3-plain-pass-$NOW","historyId":"v3l3-plain-pass-$NOW",
  "name":"v3/plain-pass","fullName":"com.journey.v3.ListTest.plainPass",
  "status":"passed","stage":"finished","start":$((NOW + 3500)),"stop":$((NOW + 3700)),
  "labels":[{"name":"suite","value":"Journey / V3 list"}]}]
EOF
  post_results "$id" "$tmp/results.json"
  finish_run "$id"
  say "journey-v3l3#1 seeded ($id): retry chain (3 attempts) + plain cases (the L3 pair target)"
  rm -rf "$tmp"
fi

# ── journey-v3h#1/#2: the report-v3 HISTORY evidence (item 5) ──────────
# TWO runs carrying the SAME case (one historyId) with different
# platform labels and different run properties — the history tab's
# union picker (labels + properties across runs) and the parity pair
# target (ours vs awesome's TrHistory on the same case). The pair is
# atomic: resolved by ref, seeded only when BOTH are absent.
find_run_id() { # <external_ref> → echoes id (empty when absent)
  curl -sf "$BASE/api/v1/projects/$PROJECT/testruns?limit=100&show=hidden" \
    | python3 -c "
import json,sys
ref='$1'
data=json.load(sys.stdin).get('data') or []
run=next((r for r in data if r.get('externalRef')==ref), None)
print(run['id'] if run else '')"
}
if [ -z "$(find_run_id "journey-v3h#1")" ] && [ -z "$(find_run_id "journey-v3h#2")" ]; then
  id1=$(create_testrun "journey-v3h#1" "Journey v3 history (Elara)")
  id2=$(create_testrun "journey-v3h#2" "Journey v3 history (im910)")
  tmp=$(mktemp -d "$SEED_TMP/fixture.XXXXXX")
  seed_hist_run() { # <run-id> <platform> <build-name> <extra-prop-line>
    cat > "$tmp/env.properties" <<EOF
build.name=$3
env=staging
$4
EOF
    cat > "$tmp/result.json" <<EOF
{"uuid":"journey-v3h-$1-$NOW","historyId":"journey-v3h-history-$NOW",
 "name":"v3/history-mode","fullName":"com.journey.v3.HistoryTest.historyMode",
 "status":"passed","stage":"finished","start":$((NOW + 5000)),"stop":$((NOW + 6500)),
 "labels":[{"name":"suite","value":"Journey / V3 history"},
           {"name":"platform","value":"$2"}]}
EOF
    code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' \
      -F "result=@$tmp/result.json;filename=journey-v3h-result.json;type=application/json" \
      -F "env=@$tmp/env.properties;filename=environment.properties;type=text/plain" \
      "$BASE/api/v1/projects/$PROJECT/testruns/$1/results")
    if [ "$code" = 200 ]; then
      finish_run "$1"
      say "journey-v3h: run $1 seeded (platform $2, build $3)"
    else
      say "journey-v3h run $1 upload FAILED (status $code): $(head -c 200 "$SEED_TMP/resp.json")"
    fi
  }
  seed_hist_run "$id1" "Elara"   "nightly #41" "deploy.region=us"
  seed_hist_run "$id2" "im910" "nightly #42" "deploy.region=eu"
  rm -rf "$tmp"
fi

# ── grouping tabs: Behaviors enabled for the demo project ─────────────
# The settings-driven grouping dropdown (add-grouping-settings) ships
# Suites-only by default; the grouping-tabs and echarts journeys switch
# to / walk the Behaviors tree, so the seed enables that tab once
# (idempotent PUT — re-running never duplicates).
code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' -X PUT \
  -H "Content-Type: application/json" \
  -d '{"values":{"grouping_options":["suites","behaviors"]}}' \
  "$BASE/api/v1/projects/$PROJECT/settings")
if [ "$code" = 200 ]; then
  say "grouping_options seeded: suites + behaviors"
else
  say "grouping_options seed FAILED (status $code): $(head -c 200 "$SEED_TMP/resp.json")"
fi

# ── journey-xss#1/#2: the XSS-payload battery (openspec ────────────
# add-security-gates task 8.6, web-hardening spec "Ingested content is
# untrusted"): one fixture run whose EVERY text field carries a live
# payload (script tag, img-onerror dialog, svg-onload, javascript:
# link, HTML/markdown injection in description/message/parameters/
# labels/steps) plus script-carrying HTML and SVG attachments; a second
# run sharing the stable_key for the COMPARE view. The journey spec
# (web/tests/journey/xss.e2e.ts) walks every named surface asserting no
# dialog and no console marker ever fires.
if id=$(create_testrun "journey-xss#1" "Journey XSS battery"); then
  tmp=$(mktemp -d "$SEED_TMP/fixture.XXXXXX")
  # SVG with EVERY execution vector: <script>, onload, external href
  cat > "$tmp/xss.svg" <<'EOF'
<svg xmlns="http://www.w3.org/2000/svg" width="120" height="40">
  <rect width="120" height="40" fill="#e05252"/>
  <text x="8" y="26" font-size="13" fill="#fff">svg attachment</text>
  <script>console.warn('tor-xss-svgdoc')</script>
  <a href="javascript:console.warn('tor-xss-svglink')"><rect x="0" y="0" width="10" height="10"/></a>
</svg>
EOF
  # HTML attachment: the run-6 payload family
  cat > "$tmp/xss.html" <<'EOF'
<!DOCTYPE html><html><body>
<h1 id="tor-xss-marker">xss fixture page</h1>
<script>console.warn('tor-xss-htmldoc'); window.top.__torXssPwned = 1</script>
<img src=x onerror="console.warn('tor-xss-htmlimg')">
</body></html>
EOF
  # The payload result: every ingestible text field carries a marker
  cat > "$tmp/results.json" <<'EOF'
{"uuid":"journey-xss-payload","name":"<img src=x onerror=console.warn('tor-xss-name')>",
 "fullName":"com.journey.xss.<script>console.warn('tor-xss-fullname')</script>.PayloadTest",
 "description":"<b>bold</b> <script>console.warn('tor-xss-desc')</script> [link](javascript:console.warn('tor-xss-md'))",
 "status":"failed","stage":"finished","start":1700000000000,"stop":1700000001000,
 "statusDetails":{"message":"AssertionError: <script>console.warn('tor-xss-message')</script>",
               "trace":"at com.journey.xss.PayloadTest (<img src=x onerror=console.warn('tor-xss-trace')>:42)"},
 "labels":[
   {"name":"suite","value":"<svg onload=console.warn('tor-xss-suite')>"},
   {"name":"story","value":"Payloads"},
   {"name":"tag","value":"<a href=javascript:console.warn('tor-xss-tag')>tag</a>"}],
 "parameters":[{"name":"<script>console.warn('tor-xss-param')</script>","value":"<img src=x onerror=console.warn('tor-xss-paramval')>"}],
 "steps":[
   {"name":"open <svg onload=console.warn('tor-xss-step')>","status":"passed","start":1700000000000,"stop":1700000000500,"parameters":[],"attachments":[],"steps":[]},
   {"name":"payload attachment step","status":"failed","start":1700000000500,"stop":1700000001000,"parameters":[],"attachments":[],"steps":[]}],
 "attachments":[
   {"name":"<script>console.warn('tor-xss-attname')</script>.svg","source":"xss.svg","type":"image/svg+xml"},
   {"name":"xss.html","source":"xss.html","type":"text/html"}]}
EOF
  code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' \
    -F "result=@$tmp/results.json;filename=journey-xss-result.json;type=application/json" \
    -F "svg=@$tmp/xss.svg;filename=xss.svg;type=image/svg+xml" \
    -F "html=@$tmp/xss.html;filename=xss.html;type=text/html" \
    "$BASE/api/v1/projects/$PROJECT/testruns/$id/results")
  if [ "$code" = 200 ]; then
    finish_run "$id"
    say "journey-xss#1 seeded ($id): payload fields + svg/html attachments"
  else
    say "journey-xss#1 results upload FAILED (status $code): $(head -c 200 "$SEED_TMP/resp.json")"
  fi
  rm -rf "$tmp"
fi
if id=$(create_testrun "journey-xss#2" "Journey XSS compare counterpart"); then
  # Same stable_key shape (the compare view pairs the runs by case); a
  # passed twin so the compare panes have differing verdicts.
  tmp=$(mktemp -d "$SEED_TMP/fixture.XXXXXX")
  cat > "$tmp/results.json" <<'EOF'
{"uuid":"journey-xss-payload","name":"<img src=x onerror=console.warn('tor-xss-name')>",
 "fullName":"com.journey.xss.<script>console.warn('tor-xss-fullname')</script>.PayloadTest",
 "status":"passed","stage":"finished","start":1700000100000,"stop":1700000100500,
 "labels":[{"name":"suite","value":"<svg onload=console.warn('tor-xss-suite')>"}],
 "parameters":[],"attachments":[]}
EOF
  code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' \
    -F "result=@$tmp/results.json;filename=journey-xss-result2.json;type=application/json" \
    "$BASE/api/v1/projects/$PROJECT/testruns/$id/results")
  if [ "$code" = 200 ]; then
    finish_run "$id"
    say "journey-xss#2 seeded ($id): the compare counterpart"
  else
    say "journey-xss#2 results upload FAILED (status $code): $(head -c 200 "$SEED_TMP/resp.json")"
  fi
  rm -rf "$tmp"
fi

# ── journey-container#1: the container fixtures of one pytest test ───────
# (openspec add-allure2-container-ingest, design §11 P18): the committed
# directory internal/ingest/testdata/allure2-container — a result, its
# container (one before and one after, each a step and an attachment),
# the two attachment files and the three pairing decoys — posted as
# multipart parts in ONE batch (the FILENAME CONTRACT, spec 02: every
# part carries its own name; the container's and the attachments' names
# are what the ingest pairs on), then the explicit finish. Idempotent by
# ref (create_testrun skips a run that exists). The journey cell
# containers.e2e.ts reads it: the composed detail's Set up and Tear down
# groups and the vendored mount's data carry the fixtures; the decoys'
# groups stay empty. The before/after evidence pair is that cell's too
# (Q2: the cell takes its own shots; no capture script).
CONTAINER_DIR="$ROOT/internal/ingest/testdata/allure2-container"
if id=$(create_testrun "journey-container#1" "Journey container fixtures"); then
  parts=()
  for f in "$CONTAINER_DIR"/*-result.json "$CONTAINER_DIR"/*-container.json "$CONTAINER_DIR"/*-attachment.txt; do
    [ -f "$f" ] || continue
    name=$(basename "$f")
    case "$name" in
      *-attachment.txt) type="text/plain" ;;
      *) type="application/json" ;;
    esac
    parts+=(-F "file=@$f;filename=$name;type=$type")
  done
  code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' \
    "${parts[@]}" "$BASE/api/v1/projects/$PROJECT/testruns/$id/results")
  if [ "$code" = 200 ]; then
    finish_run "$id"
    say "journey-container#1 seeded ($id): the container's fixtures ($(( ${#parts[@]} / 2 )) files)"
  else
    say "journey-container#1 results upload FAILED (status $code): $(head -c 200 "$SEED_TMP/resp.json")" >&2
    exit 1
  fi
fi

# journey-new-defect (unify-defects-runs-look, the fix round's follow-up):
# ONE defect in state new, so the registry's status grouping renders a
# SECOND group (#reg-g-new, "New 1 defect") beside Suggested — the state
# the UI review's axe probe probed (#reg-g-suggested, #reg-g-new) and the
# accessible-name pin asserts. Idempotent the script's own way: present is
# asked through the list's q search before the POST.
if curl -sf "$BASE/api/v1/projects/$PROJECT/defects?limit=25&q=journey-new-defect" \
    | grep -q 'journey-new-defect'; then
  say "journey-new-defect already exists — skipping"
else
  code=$(curl -s -o "$SEED_TMP/resp.json" -w '%{http_code}' -X POST \
    -H 'Content-Type: application/json' \
    -d '{"title":"journey-new-defect: the second group for the treeitem-name pin","category":"test","note":"journey-seeded; state new by construction"}' \
    "$BASE/api/v1/projects/$PROJECT/defects")
  if [ "$code" = 201 ] || [ "$code" = 200 ]; then
    say "journey-new-defect seeded: the registry's second group (#reg-g-new)"
  else
    say "journey-new-defect seed FAILED (status $code): $(head -c 200 "$SEED_TMP/resp.json")" >&2
    exit 1
  fi
fi

# THE SETTLED TAIL (fix-test-mechanics-batch item 4b; hardened in
# fix-test-mechanics-batch-2 item 8): the pattern matcher settles the
# triage queue ASYNCHRONOUSLY and IN WAVES — the seeds' API writes
# return before the suggestions land (the ledger: the registry still
# settling after the seeds return, the total climbing 6 to 10; measured
# 2026-12-10 on a fresh seed: 3 → 9 → 10, the waves under a second
# apart, the last within ~2 s of the seeds' last write). The tail polls
# the queue's total until it holds the SAME non-negative integer across
# THREE reads two gaps apart (default gap: 2 s) — stability held across
# two full gaps, so a between-waves lull cannot pass for settled — then
# lets `done` through.
#
# TWO DISTINCT REDS:
#   1. UNREADABLE REPLY (fail fast on read 1): a read must return HTTP
#      2xx with valid JSON carrying a non-negative integer page.total
#      (rejecting non-2xx, transport errors, bad JSON, missing/null/
#      boolean/float/negative/string values — null would otherwise print
#      as None and false-green). By the tail the server has answered
#      dozens of the seed's writes, so an unreadable queue endpoint is
#      never a settle lull; the tail reds AT ONCE on the first unreadable
#      read naming the route and what it read, never "never settled".
#   2. MOVING TOTAL (ruled margin): valid totals that keep moving exhaust
#      eight rounds of two gaps (~32 s at the default 2 s gap, ~10x the
#      ~3 s quiet settle, carrying a loaded box at ~10 wave periods) and
#      red naming the totals read — THAT red means the matcher did not
#      settle. SETTLE_GAP paces the gap for tests only; the default is 2.
SETTLE_GAP_SECS="${SETTLE_GAP:-2}"
settled=$(python3 - "$BASE" "$PROJECT" "$SETTLE_GAP_SECS" <<'PY'
import json
import math
import sys
import time
import urllib.error
import urllib.request

base, project, gap_raw = sys.argv[1], sys.argv[2], sys.argv[3]
route = f"/api/v1/projects/{project}/triage/queue?limit=1"
url = base.rstrip("/") + route
rounds = 8


def fail(msg: str) -> None:
    print(f"journey-seed: {msg}", file=sys.stderr)
    sys.exit(1)


try:
    gap = float(gap_raw)
except ValueError:
    fail(f"SETTLE_GAP must be a non-negative number of seconds (got {gap_raw!r})")
if not math.isfinite(gap) or gap < 0:
    fail(f"SETTLE_GAP must be a non-negative number of seconds (got {gap_raw!r})")


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


opener = urllib.request.build_opener(NoRedirect())


def snippet(raw: bytes) -> str:
    text = raw[:200].decode("utf-8", errors="replace").strip()
    return " ".join(text.split()) if text else "<empty>"


def read_total() -> int:
    try:
        with opener.open(url, timeout=15) as resp:
            status = resp.status
            raw = resp.read()
    except urllib.error.HTTPError as err:
        try:
            raw = err.read() if err.fp is not None else b""
        finally:
            err.close()
        fail(f"triage queue route {route} unreadable: HTTP {err.code} (body: {snippet(raw)})")
    except urllib.error.URLError as err:
        fail(f"triage queue route {route} unreadable: request failed ({err.reason})")
    except OSError as err:
        fail(f"triage queue route {route} unreadable: request failed ({err})")

    if status < 200 or status >= 300:
        fail(f"triage queue route {route} unreadable: HTTP {status} (body: {snippet(raw)})")

    try:
        payload = json.loads(raw.decode("utf-8"))
    except (UnicodeDecodeError, ValueError) as err:
        fail(f"triage queue route {route} unreadable: HTTP {status} bad JSON ({err}; body: {snippet(raw)})")

    if not isinstance(payload, dict):
        fail(f"triage queue route {route} unreadable: HTTP {status} expected JSON object (body: {snippet(raw)})")
    page = payload.get("page")
    if not isinstance(page, dict) or "total" not in page:
        fail(f"triage queue route {route} unreadable: HTTP {status} missing page.total (body: {snippet(raw)})")
    total = page["total"]
    if type(total) is not int or total < 0:
        fail(
            f"triage queue route {route} unreadable: HTTP {status} invalid page.total={total!r} "
            f"(want non-negative integer; body: {snippet(raw)})"
        )
    return total


seen = []
for _ in range(rounds):
    a = read_total()
    seen.append(a)
    if gap > 0:
        time.sleep(gap)
    b = read_total()
    seen.append(b)
    if gap > 0:
        time.sleep(gap)
    c = read_total()
    seen.append(c)
    if a == b == c:
        print(a)
        sys.exit(0)

totals = ", ".join(str(v) for v in seen)
window = int(round(rounds * 2 * gap))
fail(
    f"the triage queue never settled on {route} "
    f"(no total stable across two {gap:g} s gaps in {rounds} rounds / ~{window} s; "
    f"totals read: {totals}): the journeys would walk an unsettled registry"
)
PY
)
say "the triage queue settled: $settled open suggestions (stable across two ${SETTLE_GAP_SECS} s gaps)"

say "done"
