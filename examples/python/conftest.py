"""Shared fixtures for the Testorama demo suite (openspec: add-demo-examples).

The session fixture writes ``environment.properties`` into the Allure
results dir — Testorama picks it up during ingest and surfaces the entries
as launch properties. ``DEMO_SEED`` (optional) seeds the RNG used by the
flaky test so a whole run becomes deterministic; see docs/how-to/demo.md.
"""

from __future__ import annotations

import hashlib
import json
import os
import platform
import random
from pathlib import Path

import pytest

# Matches --alluredir in pyproject.toml [tool.pytest.ini_options]; pytest
# resolves it relative to the invocation dir (examples/python).
RESULTS_DIR = Path(".allure-results")


def demo_seed() -> str:
    """DEMO_SEED env value, or "" when unset (random run)."""
    return os.environ.get("DEMO_SEED", "").strip()


@pytest.fixture(scope="session")
def rng() -> random.Random:
    """One RNG for the whole session: set DEMO_SEED for reproducible runs.

    Session scope matters for the flaky test — rerun attempts draw from the
    same stream, so a seeded run replays the exact same fail/pass sequence.
    """
    seed = demo_seed()
    if not seed:
        return random.Random()
    try:
        return random.Random(int(seed))
    except ValueError:
        pytest.fail(f"DEMO_SEED must be an integer, got {seed!r}", pytrace=False)


@pytest.fixture(scope="session", autouse=True)
def environment_properties():
    """Write environment.properties into the results dir (launch properties)."""
    RESULTS_DIR.mkdir(parents=True, exist_ok=True)
    lines = [
        "demo.suite=python-pytest",
        f"demo.seed={demo_seed() or 'random'}",
        f"python.version={platform.python_version()}",
        f"python.impl={platform.python_implementation()}",
        f"platform={platform.platform()}",
        "allure.adapter=allure-pytest",
    ]
    (RESULTS_DIR / "environment.properties").write_text(
        "\n".join(lines) + "\n", encoding="utf-8"
    )
    yield


@pytest.hookimpl(wrapper=True)
def pytest_sessionfinish(session, exitstatus):
    """Post-process the results dir so Testorama's launch counters match the
    pytest summary for parameterized and retried tests (spec 01: adapters
    send IDs).

    Two allure-pytest quirks need compensating for:

    1. Every parameterized variant of one test gets the SAME testCaseId
       (fullName and the id hash both exclude the parameters), which would
       collapse the 2x3 login matrix into a single case. We rewrite each
       parameterized result's testCaseId to hash(fullName + canonical
       parameters) — one stable id per variant.

    2. Retry attempts are all flushed when the rerun cycle ends, so a batch
       uploads them in alphabetical (uuid) order — a coin flip for which
       attempt the server's "last result wins" recount sees. We rename the
       non-final attempts with a leading dash (sorts before any uuid-prefixed
       name in the upload zip), making upload order match chronological
       order. Unparameterized, unretried results keep the adapter-written
       ids untouched.
    """
    yield  # run after allure-pytest has flushed all result files
    by_history = {}
    for path in RESULTS_DIR.glob("*-result.json"):
        try:
            data = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            continue
        params = data.get("parameters") or []
        if params and data.get("fullName"):
            material = data["fullName"] + "\u0000" + "|".join(
                f"{p.get('name', '')}={p.get('value', '')}" for p in params
            )
            digest = hashlib.sha256(material.encode("utf-8")).hexdigest()
            if data.get("testCaseId") != digest:
                data["testCaseId"] = digest
                path.write_text(json.dumps(data), encoding="utf-8")
        key = data.get("historyId") or path.name
        by_history.setdefault(key, []).append((path, data.get("stop") or 0))
    for attempts in by_history.values():
        if len(attempts) < 2:
            continue
        attempts.sort(key=lambda pd: pd[1])  # chronological
        for i, (path, _) in enumerate(attempts[:-1]):  # keep the final name
            # "-" sorts before every uuid hex prefix, so earlier attempts
            # upload before the final one (see docstring, quirk 2).
            path.rename(path.with_name(f"-retry-{i:04d}-{path.name}"))
