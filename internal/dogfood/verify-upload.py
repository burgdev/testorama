#!/usr/bin/env python3
"""Dogfood upload verifier (openspec add-dogfood-tests, slice A).

Asserts the ephemeral self-hosted instance ingested the allure-results the
dogfood suite produced — the last leg of the dogfood loop:

    go test (TESTORAMA_DOGFOOD=1)  ->  testo serve  ->  testo upload  ->  THIS

Cross-checks three independent sources:
  1. the upload response (testo upload --format json),
  2. the REST view of the testrun (GET /api/v1/projects/<p>/testruns/<id>),
  3. the results dir itself (*-result.json file count on disk).

Any disagreement (counters != disk, verdict wrong, lifecycle not finished)
fails the lane — that is the whole point: the product must agree with the
real adapter output it just ingested.

Usage:
    verify-upload.py --api-url http://127.0.0.1:18086 --project dogfood \\
        --upload-json upload.json --results-dir internal/dogfood/allure-results \\
        [--expect-verdict passed]
"""

import argparse
import http.client
import json
import sys
from pathlib import Path
from urllib.parse import urlparse


def fetch_json(url: str) -> dict:
    """GET a JSON envelope from url — scheme-gated by construction:
    only http/https are ever connected, anything else is an error before
    any socket is opened."""
    parts = urlparse(url)
    host = parts.hostname
    if not host:
        raise SystemExit(f"dogfood-verify: FAIL --api-url has no host: {url!r}")
    if parts.scheme == "http":
        conn = http.client.HTTPConnection(host, parts.port or 80, timeout=30)
    elif parts.scheme == "https":
        conn = http.client.HTTPSConnection(host, parts.port or 443, timeout=30)
    else:
        raise SystemExit(f"dogfood-verify: FAIL --api-url must be http(s), got {parts.scheme!r}")
    target = parts.path + (("?" + parts.query) if parts.query else "")
    try:
        conn.request("GET", target, headers={"Accept": "application/json"})
        resp = conn.getresponse()
        body = resp.read()
        if resp.status != 200:
            raise SystemExit(
                f"dogfood-verify: FAIL GET {url} -> {resp.status}: {body[:200]!r}")
        return json.loads(body)
    finally:
        conn.close()


def main() -> int:
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--api-url", required=True, help="server base URL")
    p.add_argument("--project", required=True, help="project id")
    p.add_argument("--upload-json", required=True,
                   help="path to `testo upload --format json` output")
    p.add_argument("--results-dir", required=True,
                   help="the allure-results dir that was uploaded")
    p.add_argument("--expect-verdict", default="passed",
                   help="expected verdict (default: passed)")
    a = p.parse_args()

    up = json.loads(Path(a.upload_json).read_text())
    run_id = up["testrunId"]
    disk = sum(1 for _ in Path(a.results_dir).glob("*-result.json"))

    url = f"{a.api_url.rstrip('/')}/api/v1/projects/{a.project}/testruns/{run_id}"
    run = fetch_json(url)["data"]

    fails = []

    def check(cond: bool, msg: str) -> None:
        if not cond:
            fails.append(msg)

    c = run["counters"]
    check(run["lifecycle"] == "finished",
          f"lifecycle={run['lifecycle']!r}, want 'finished' (batch upload auto-finishes)")
    check(run.get("verdict") == a.expect_verdict,
          f"verdict={run.get('verdict')!r}, want {a.expect_verdict!r}")
    check(c["total"] == disk,
          f"counters.total={c['total']} but {disk} *-result.json files on disk")
    check(c["total"] > 0, "counters.total=0: nothing was ingested")
    if a.expect_verdict == "passed":
        check(c["passed"] == c["total"] and c["failed"] == 0
              and c["broken"] == 0 and c["unknown"] == 0,
              f"not an all-passed run: {c}")
    if up.get("externalRef"):
        check(run.get("external_ref", run.get("externalRef")) == up["externalRef"],
              f"external_ref={run.get('external_ref')!r}, "
              f"upload said {up['externalRef']!r}")

    if fails:
        print("dogfood-verify: FAIL — the product disagrees with its own evidence:")
        for f in fails:
            print(f"  - {f}")
        return 1
    print(f"dogfood-verify: OK — testrun {run_id} {run['lifecycle']}/{run.get('verdict')} "
          f"counters={c} (disk: {disk} results)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
