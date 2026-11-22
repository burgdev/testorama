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

    => 13 test items here: 9 passed, 2 failed, 1 broken, 1 skipped
       (+ 1 flaky case in Testorama when a rerun pass follows a strike)

 test_step_tree.py adds the steps-view generator (5 more items: 3
 passed, 1 failed, 1 broken — deep hierarchies, large shared stages),
 so a FULL suite run reads 12 passed, 3 failed, 2 broken, 1 skipped,
 total 18 in the report viewer.

Attachments cover every type: text log, JSON body, CSV, and a PNG encoded
with stdlib struct+zlib (demo_png.py) — no pillow anywhere. The metric
producers also exercise all three metric carriers (long CSV via the
`allure_metrics` helper, wide CSV declared `text/csv+metrics`, JSON
envelope declared `application/json+metrics` — docs/guides/dashboards/).
Run from this directory with `uv run pytest`; results land in
.allure-results/ (gitignored). The live-upload demo wraps this suite:
`just demo-all` (DEVELOPMENT.md).
"""

from __future__ import annotations

import csv
import io
import json
import os

import allure
import pytest

from conftest import allure_metrics
from demo_png import solid_png

# --- tiny fakes: the suite is self-contained, no network, no sleeps ------


def _fake_login(user: str, credential: str) -> dict:
    # Fake auth for a self-contained demo; not a real secret (bandit S105/S106).
    return {"user": user, "ok": credential == "hunter2-demo"}


def _fake_search(query: str) -> list[dict]:
    catalog = ["coffee grinder", "coffee filters", "espresso cups"]
    return [{"sku": f"SKU-{i}", "title": item} for i, item in enumerate(catalog) if query in item]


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


@allure.epic("Demo")
@allure.feature("Authentication")
@allure.story("Password login")
@allure.severity(allure.severity_level.BLOCKER)
@allure.tag(  # MANY tags (web-lane ask): exercises the metadata value chips
    "metrics",  # kept first — existing grouping/tests key on it
    "smoke",
    "critical-path",
    "auth",
    "regression",
    "nightly",
    "beta",
    "canary",
    "prod",
    "telemetry",
)
@allure.label("env", "staging")  # per-test env label — group_by=label.env demo
@allure.description(
    "Verifies the password login path: fake auth for the demo, a real PNG "
    "screenshot attachment, and the boot_ms metric with a device dim."
)
def test_login_succeeds(tmp_path, rng):
    session = _fake_login("alice", "hunter2-demo")
    assert session["ok"] is True

    # Measured number (add-metric-history): a scalar via the long-CSV
    # helper — unit ms guessed from the _ms suffix, device dim rides along.
    # Deterministic per DEMO_SEED via the session rng.
    allure_metrics(
        {"boot_ms": 1180 + int(rng.random() * 120)},
        dims={"device": "SN-DEMO-42"},
    )

    # "Screenshot": a real PNG (stdlib-only encoder), attached as a file.
    screenshot = tmp_path / "login-screenshot.png"
    screenshot.write_bytes(solid_png(64, 32, (4, 108, 115)))  # brand teal
    allure.attach.file(
        str(screenshot), name="login-screenshot.png", attachment_type=allure.attachment_type.PNG
    )


@allure.epic("Demo")
@allure.feature("Catalog")
@allure.story("Search")
@allure.severity(allure.severity_level.CRITICAL)
@allure.tag("metrics", "search", "read-path", "p3")
@allure.label("env", "staging")
def test_search_returns_results(tmp_path, rng):
    hits = _fake_search("coffee")
    assert len(hits) == 2  # grinder + filters; espresso cups does not match

    # Dense series (add-metric-history): a wide CSV declared with the
    # +metrics MIME marker — first column t, one metric per column. The
    # declared marker is REQUIRED for wide CSV (never auto-detected).
    battery = io.StringIO(newline="")
    writer = csv.writer(battery)
    writer.writerow(["t", "battery_v"])
    level = 3.9
    for step in range(4):
        writer.writerow([f"{step * 0.5:g}", f"{level:.2f}"])
        level -= 0.02 + rng.random() * 0.02
    allure.attach(
        battery.getvalue(), name="battery.csv",
        attachment_type="text/csv+metrics", extension="csv",
    )

    # JSON response body attached inline.
    allure.attach(
        json.dumps({"query": "coffee", "results": hits}, indent=2),
        name="search-response.json",
        attachment_type=allure.attachment_type.JSON,
    )

    # Second demo image (web-lane ask): a search-results "screenshot" — a
    # real PNG in a different color so viewers can tell them apart.
    shot = tmp_path / "search-results.png"
    shot.write_bytes(solid_png(96, 24, (231, 111, 81)))  # salmon
    allure.attach.file(
        str(shot), name="search-results.png", attachment_type=allure.attachment_type.PNG
    )


# --- setup/teardown stages (report styles demo) --------------------------


@pytest.fixture
def dashboard_session(rng):
    """Function-scoped fixture with real stage content (report styles demo).

    allure-pytest records fixture bodies as container before/after stages;
    conftest folds them into the result's staged steps carrier, so this
    test carries SETUP and TEARDOWN sections (steps + attachments) in the
    report styles — the demo's stage-rich result for visual parity.
    """
    session_id = f"sess-{rng.randrange(0xFFFF):04x}"
    with allure.step(f"allocate dashboard session {session_id}"):
        allure.attach(
            json.dumps({"session": session_id, "region": "eu-demo", "ttl_s": 60}),
            name="session-init.json",
            attachment_type=allure.attachment_type.JSON,
        )
    with allure.step("warm cache"):
        pass
    yield session_id
    with allure.step(f"release dashboard session {session_id}"):
        allure.attach(
            f"dashboard session {session_id} released cleanly\n",
            name="teardown-log.txt",
            attachment_type=allure.attachment_type.TEXT,
        )


@allure.epic("Demo")
@allure.feature("Cart")
@allure.story("CSV export")
@allure.severity(allure.severity_level.MINOR)
@allure.tag("metrics")
@allure.label("env", "lab-rack-1")  # second env bucket for grouped charts
@allure.description_html(
    "<h3>Cart export</h3>"
    "<p>Exports the current cart as <b>CSV</b> and verifies every row "
    "against the in-memory cart.</p>"
    "<ul><li>header must match the fieldnames exactly</li>"
    "<li>one row per cart item, sku-ordered</li></ul>"
)
def test_cart_export_csv(dashboard_session):
    cart = _fake_cart()
    buf = io.StringIO()
    writer = csv.DictWriter(buf, fieldnames=["sku", "title", "qty", "price_cents"])
    writer.writeheader()
    writer.writerows(cart)

    # A real test BODY with a nested step tree (web-lane ask: many steps,
    # deep substeps) — the fixture carries setup/teardown, this is the run.
    with allure.step("open the cart export dialog"):
        with allure.step("navigate to the cart page"):  # noqa: SIM117 — step trees are intentionally nested contexts
            allure.attach("GET /cart — 200 OK (12ms)", name="nav-log.txt", attachment_type="text/plain")
        with allure.step("click 'Export CSV'"):  # noqa: SIM117 — step trees are intentionally nested contexts
            with allure.step("wait for the download to start"):  # noqa: SIM117 — step trees are intentionally nested contexts
                pass
    with allure.step("verify the export"):
        with allure.step("read the downloaded file"):  # noqa: SIM117 — step trees are intentionally nested contexts
            pass
        with allure.step("parse the rows"):  # noqa: SIM117 — step trees are intentionally nested contexts
            with allure.step("match sku column against the cart"):  # noqa: SIM117 — step trees are intentionally nested contexts
                pass
            with allure.step("check the header line"):  # noqa: SIM117 — step trees are intentionally nested contexts
                pass

    allure.attach(
        buf.getvalue(), name="cart-export.csv", attachment_type=allure.attachment_type.CSV
    )
    # HTML attachment (web-lane ask): a small self-contained report page —
    # the viewer previews it sandboxed.
    allure.attach(
        "<h3>Cart export</h3><p>Exported <b>2</b> items to "
        "<code>cart-export.csv</code>.</p><table border=1><tr><th>sku</th><th>qty</th></tr>"
        "<tr><td>SKU-0</td><td>1</td></tr><tr><td>SKU-1</td><td>2</td></tr></table>",
        name="export-report.html",
        attachment_type=allure.attachment_type.HTML,
    )
    # Third carrier (add-metric-history): a JSON envelope declared with
    # the +metrics MIME marker — typed state value with dims.
    allure.attach(
        json.dumps(
            {"metric": "app_state", "value": "on", "dims": {"device": "SN-DEMO-42"}}
        ),
        name="app-state.json",
        attachment_type="application/json+metrics", extension="json",
    )
    assert buf.getvalue().count("\n") == len(cart) + 1  # header + rows


# --- failed: assertion mismatch -------------------------------------------


# --8<-- [start:quickstart]
@allure.epic("Demo")
@allure.feature("Checkout")
@allure.story("Totals")
@allure.severity(allure.severity_level.CRITICAL)
def test_checkout_total_is_summed():
    cart = _fake_cart()
    expected = sum(item["qty"] * item["price_cents"] for item in cart)  # 6797
    actual = _fake_total_cents(cart)  # 5888: qty ignored
    allure.attach(
        f"cart={cart!r}\nexpected_total_cents={expected}\nactual_total_cents={actual}\n",
        name="checkout-debug.log",
        attachment_type=allure.attachment_type.TEXT,
    )
    assert actual == expected, f"checkout total {actual} != expected {expected} (qty ignored?)"
# --8<-- [end:quickstart]


# --- broken: unexpected exception (not an assertion) ----------------------


@allure.epic("Demo")
@allure.feature("Payments")
@allure.story("Gateway health")
@allure.severity(allure.severity_level.CRITICAL)
def test_payment_gateway_is_reachable():
    # Simulates an infrastructure error — lands as `broken` (not `failed`)
    # in Allure/Testorama status vocabularies.
    raise RuntimeError("payment-gateway: connection refused (sandbox down)")


# --- skipped: feature flag ------------------------------------------------


@pytest.mark.skipif(
    not os.environ.get("DEMO_ENABLE_PREVIEW"),
    reason="preview dashboard behind DEMO_ENABLE_PREVIEW=1 (skips otherwise — on purpose)",
)
@allure.epic("Demo")
@allure.feature("Preview")
@allure.severity(allure.severity_level.TRIVIAL)
def test_preview_dashboard():
    assert True


# --- flaky: seeded randomness + reruns ------------------------------------


@pytest.mark.flaky(reruns=2, reruns_delay=1)  # pytest-rerunfailures; retries visible in the viewer
@allure.epic("Demo")
@allure.feature("Catalog")
@allure.story("Index freshness")
@allure.severity(allure.severity_level.NORMAL)
def test_search_index_is_fresh(rng):
    """Fails ~30% of attempts, retries up to twice — demoing retry chains.

    With DEMO_SEED set the whole run is deterministic (same draws in the
    same order); without it, a natural chance the first attempt strikes.
    Testorama marks the case flaky when attempts disagree (fail then pass).
    The 1s rerun delay is deliberate: live uploads batch per quiet window,
    so the failed attempt and the passing retry land in separate batches —
    keeping the server's retry chain (and the viewer's retry view) in true
    chronological order even though a single batch uploads alphabetically.
    """
    strike = rng.random() < 0.3
    assert not strike, "search index stale (simulated flake: seeded draw < 0.3)"


# --- parameterized matrix: 2 browsers x 3 users, one failing combo --------


@pytest.mark.parametrize(
    "user",
    ["alice", "bob", "carol"],
)
@pytest.mark.parametrize(
    "browser",
    ["chromium", "firefox"],
)
@allure.epic("Demo")
@allure.feature("Authentication")
@allure.story("Cross-browser login matrix")
@allure.severity(allure.severity_level.NORMAL)
def test_login_matrix(browser, user):
    # Distinct ALLURE_ID per combo: allure-pytest writes the SAME testCaseId
    # for every parameterized variant, and Testorama's stable-key chain
    # (spec 01: ALLURE_ID/testCaseId label first) would collapse the whole
    # matrix into one case — hiding 5 passing combos from the counters.
    allure.dynamic.id(f"demo-login-matrix-{browser}-{user}")
    session = _fake_login(user, "hunter2-demo")
    assert session["ok"] is True
    # The one flaky-in-a-different-sense combo: a real, deterministic bug.
    if (browser, user) == ("firefox", "bob"):
        pytest.fail(f"firefox x bob: session cookie missing for {user} on {browser}")
