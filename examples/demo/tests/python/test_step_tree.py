"""The steps-view generator (fix-report-steps, the owner's ask):

    "The test runs generator should have some tests which much more step
    hierarchies (e.g. up to 10 levels) and some much larger setup and
    teardowns (also with many steps and some with multiple levels)."

Composition (adds to the demo palette — see test_demo.py's header):

    test_deep_hierarchy_ten_levels .... passed, 10 nested step levels
    TestStageScale.test_alpha ......... passed, class fixture stages
    TestStageScale.test_beta .......... passed, larger multi-level body
    TestStageScale.test_gamma ......... FAILED (a mid-tree failed step —
                                       the failed-path expansion demo)
    test_setup_failure_opens_stage .... BROKEN (the gateway fixture fails
                                       INSIDE its setup steps — the
                                       first-failure-opens-setup demo)

    => 3 passed, 1 failed, 1 broken (suite total: 12 passed, 3 failed,
       2 broken, 1 skipped, total 18)

The fixture scopes ARE the feature (verified against real allure-pytest
output — see the change's spec): a session/class fixture's before/after
stages are written ONCE with their one-time window and re-listed
VERBATIM for every child test, so every result except the window's owner
sees stages that ran OUTSIDE its own window — Testorama fades them
(shared fixture) while function-scoped fixtures re-run inside each
result's window and never fade:

    fleet_session   session scope — nested one-time setup, re-listed for
                    every test in this file (and its session teardown
                    re-listed as a one-time LATER window: the shared
                    AFTER case)
    workspace       class scope — the LARGE multi-level setup + teardown
                    (many steps, three levels), shared by the class
    per_test_env    function scope — small setup + teardown per test,
                    never shared (the contrast case)

The multi-context ``with`` blocks are deliberate: contexts enter in
order and nest, so one statement builds a whole step LEVEL rung of the
tree without indent pyramids.
"""

from __future__ import annotations

import allure
import pytest


# --- shared fixtures (the fade demo) --------------------------------------


@pytest.fixture(scope="session")
def fleet_session():
    """Session-scoped fixture with content: its before stage carries the
    one-time window of the FIRST test that requested it; every later
    result re-lists that same window (ends before its own start) and
    fades as a shared fixture in the report."""
    with (
        allure.step("fleet session: allocate"),
        allure.step("acquire runner pool"),
        allure.step("runner-a join"),
    ):
        pass
    with (
        allure.step("warm shared cache"),
        allure.step("load baseline fixtures"),
    ):
        pass
    yield "fleet-01"
    with (
        allure.step("fleet session: release"),
        allure.step("drain runner pool"),
    ):
        pass


@pytest.fixture(scope="class")
def workspace():
    """Class-scoped fixture: a LARGE multi-level setup (~a dozen steps,
    three levels) + the matching multi-level teardown — shared by every
    test in TestStageScale (fades for all but the window's owner)."""
    with (
        allure.step("workspace: mount class fixture"),
        allure.step("provision volume"),
        allure.step("create lv workspace"),
    ):
        pass
    with (
        allure.step("seed catalog"),
        allure.step("load sku index"),
    ):
        pass
    with (
        allure.step("seed catalog: prices"),
        allure.step("load price table"),
    ):
        pass
    with (
        allure.step("start service stack"),
        allure.step("api listener on 127.0.0.1:0"),
    ):
        pass
    with (
        allure.step("start service stack: workers"),
        allure.step("worker heartbeat"),
    ):
        pass
    with allure.step("register teardown hooks"):
        pass
    yield "ws-class"
    with (
        allure.step("workspace: unmount class fixture"),
        allure.step("stop service stack"),
        allure.step("worker drain"),
    ):
        pass
    with (
        allure.step("archive artifacts"),
        allure.step("bundle logs"),
    ):
        pass
    with allure.step("release volume"):
        pass


@pytest.fixture
def per_test_env():
    """Function-scoped: re-runs INSIDE each result's window — the
    never-fades contrast case."""
    with allure.step("per-test env: fresh context"):
        pass
    yield "env"
    with allure.step("per-test env: drop context"):
        pass


# --- the deep hierarchy (the owner's "up to 10 levels") -------------------


def _nested_step(depth: int, remaining: int) -> None:
    """Recursively nest `allure.step` contexts — the report's step tree
    renders `depth` levels of collapsible rows."""
    with allure.step(f"level {depth}: prepare"):
        if remaining > 0:
            _nested_step(depth + 1, remaining - 1)
        else:
            with allure.step(f"level {depth}: leaf action"):
                pass


@allure.epic("Demo")
@allure.feature("Step tree")
@allure.severity(allure.severity_level.NORMAL)
def test_deep_hierarchy_ten_levels(fleet_session, per_test_env):
    """Ten nested step levels — the deep-collapse + subtree-duration
    demo (collapsing level 1 hides nine levels and shows the subtree
    total on the row)."""
    assert fleet_session == "fleet-01"
    with allure.step("deep hierarchy: descend"):
        _nested_step(1, 9)
    with allure.step("deep hierarchy: surfaced"):
        pass


# --- the class scale group (large shared stages) ---------------------------


@allure.epic("Demo")
@allure.feature("Step tree")
@allure.severity(allure.severity_level.NORMAL)
class TestStageScale:
    def test_alpha(self, workspace, fleet_session, per_test_env):
        """Small body under the LARGE class setup: the Set up section
        carries workspace (class-shared) + fleet_session (session-shared,
        faded for every test after the first) + per_test_env (fresh)."""
        with allure.step("alpha: probe workspace"):
            pass

    def test_beta(self, workspace, per_test_env):
        """Larger multi-level body — many steps, three levels (the
        body-stage duration + per-step duration demo)."""
        with allure.step("beta: sweep rows"):
            for row in range(4):
                with (
                    allure.step(f"beta: read row {row}"),
                    allure.step("beta: parse cells"),
                ):
                    pass
        with (
            allure.step("beta: verify totals"),
            allure.step("beta: compare against baseline"),
        ):
            pass

    def test_gamma(self, workspace, per_test_env):
        """A FAILED step mid-tree — the failed-path expansion (the path
        to the failure starts open) and the "stage containing the first
        failure opens" rule inside the body."""
        with allure.step("gamma: preflight"):
            pass
        with allure.step("gamma: sweep rows"):
            with allure.step("gamma: read row 0"):
                pass
            with (
                allure.step("gamma: read row 1"),
                allure.step("gamma: parse cells"),
            ):
                raise AssertionError("gamma: cell (1, price) expected 4999 got 4998")
            with allure.step("gamma: read row 2"):
                pass


# --- the setup-failure case (the expansion rule's reason) ------------------


@pytest.fixture
def gateway_boot():
    """A fixture that fails INSIDE its setup steps: the before stage
    carries the failed step (status failed), the result goes broken —
    the report must open Set up (the stage containing the first
    failed/broken step starts expanded)."""
    with (
        allure.step("gateway: boot"),
        allure.step("gateway: ping upstream"),
    ):
        raise RuntimeError("gateway: upstream unreachable (demo fixture)")


@allure.epic("Demo")
@allure.feature("Step tree")
@allure.severity(allure.severity_level.CRITICAL)
def test_setup_failure_opens_stage(gateway_boot, per_test_env):
    """Never reached — the gateway fixture fails during setup; allure
    records the result as broken with the failure inside Set up."""
    raise AssertionError("unreachable: the fixture fails first")
