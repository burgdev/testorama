"""Testorama demo suite — one of every result status allure-pytest can emit.

Composition (the numbers the report viewer should show after a run):

    3 stable passes ............ test_login_succeeds, test_search_returns_results,
                                 test_cart_export_csv
    1 failed (assertion) ....... test_checkout_total_is_summed
    1 broken (RuntimeError) .... test_payment_gateway_is_reachable
    1 skipped (skipif) ......... test_preview_dashboard
    1 flaky (reruns=2) ......... test_search_index_is_fresh
    6 parameterized ........... test_login_matrix[chromium|firefox x alice|bob|carol]
                                 — exactly one combo (firefox x bob) fails

    => 13 test items: 9 passed, 2 failed, 1 broken, 1 skipped
       (+ 1 flaky case in Testorama when a rerun pass follows a strike)

Attachments cover every type: text log, JSON body, CSV, and a PNG encoded
with stdlib struct+zlib (demo_png.py) — no pillow anywhere. The metric
producers also exercise all three metric carriers (long CSV via the
`allure_metrics` helper, wide CSV declared `text/csv+metrics`, JSON
envelope declared `application/json+metrics` — docs/how-to/metrics.md).
Run from this directory with `uv run pytest`; results land in
.allure-results/ (gitignored). The live-upload demo wraps this suite:
`just demo-all` (docs/how-to/demo.md).
"""

from __future__ import annotations

import csv
import io
import json
import os
import random

import allure
import pytest

import logging

from conftest import allure_metrics
from demo_png import solid_png

# --- tiny fakes: the suite is self-contained, no network, no sleeps ------


def _fake_login(user: str, credential: str) -> dict:
    # Fake auth for a self-contained demo; not a real secret (bandit S105/S106).
    return {"user": user, "ok": credential == "hunter2-demo"}


def _fake_search(query: str) -> list[dict]:
    catalog = ["coffee grinder", "coffee filters", "espresso cups"]
    return [
        {"sku": f"SKU-{i}", "title": item}
        for i, item in enumerate(catalog)
        if query in item
    ]


def _fake_cart() -> list[dict]:
    return [
        {"sku": "SKU-0", "title": "coffee grinder", "qty": 1, "price_cents": 4999},
        {"sku": "SKU-1", "title": "coffee filters", "qty": 2, "price_cents": 899},
    ]


def _fake_total_cents(cart: list[dict]) -> int:
    # Deliberately wrong (forgets qty): the checkout test asserts against
    # the correct expectation and fails — that failure is a feature.
    return sum(item["price_cents"] for item in cart)


# --- stable passes --------------------------------------------------------


@allure.severity(allure.severity_level.BLOCKER)
@allure.tag(  # MANY tags (web-lane ask): exercises the metadata value chips
    "metrics",  # kept first — existing grouping/tests key on it
    "smoke",
    "nightly",
    "beta",
    "canary",
    "prod",
    "telemetry",
)
@allure.label("env", "staging")  # per-test env label — group_by=label.env demo
@allure.label(
    "platform", random.choice(["linux", "windows", "macos"])
)  # per-test env label — group_by=label.env demo
@allure.description(
    "<h2>This is a random test </h2>"
    "screenshot attachment, and the boot_ms metric with a device dim."
)
def test_random(tmp_path, rng):
    if rng.random() > 0.8:
        pytest.skip("Too random")

    # Measured number (add-metric-history): a scalar via the long-CSV
    # helper — unit ms guessed from the _ms suffix, device dim rides along.
    # Deterministic per DEMO_SEED via the session rng.
    with allure.step("Get Metrics"):
        allure_metrics(
            {"long_run_ms": 30 + int(rng.random() * 20)},
            {"short_float_Hz": float(rng.random() + 20)},
        )
        with allure.step("Got metrics"):
            logging.info("Metrics captures")

    idx = 1
    count = 1
    for a in range(int((rng.random() + 2) * 5)):
        with allure.step(f"Iteration {idx}"):
            count += int(rng.random())
            idx += 1
            allure_metrics(
                {"counter": count},
            )
            with allure.step(f"Count: {count}"):
                logging.info(f"Count: {count}")
                assert count < 6, f"Count got too big {count}"

            if count > 9:
                raise RuntimeError("Counter too high")
