"""Shared fixtures for the Testorama demo suite.

The session fixture writes ``environment.properties`` into the Allure
results dir — Testorama picks it up during ingest and surfaces the entries
as test run properties. ``DEMO_SEED`` (optional) seeds the RNG used by the
flaky test so a whole run becomes deterministic; see docs/how-to/demo.md.

``allure_metrics`` attaches scalar measurements in Testorama's long-CSV
metric carrier — see docs/how-to/metrics.md.
"""

from __future__ import annotations

import contextlib
import csv
import hashlib
import io
import json
import os
import platform
import random
import re
from pathlib import Path

import allure
import pytest

# Matches --alluredir in pyproject.toml [tool.pytest.ini_options]; pytest
# resolves it relative to the invocation dir (examples/demo/tests/python).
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


# --- metric carriers (add-metric-history) ---------------------------------

# Unit is guessed from a metric name suffix; anything else is unit-less.
_UNIT_SUFFIXES = {
    "ms": "ms",
    "s": "s",
    "mb": "MB",
    "gb": "GB",
    "v": "V",
    "dbm": "dBm",
}


def _unit_for(name: str) -> str:
    lowered = name.lower()
    for suffix, unit in sorted(_UNIT_SUFFIXES.items(), key=lambda kv: -len(kv[0])):
        if lowered.endswith("_" + suffix):
            return unit
    return ""


# --8<-- [start:metrics-helper]
def allure_metrics(
    values: dict[str, float | int | str],
    dims: dict[str, str | float | int] | None = None,
) -> None:
    """Attach scalar metrics as Testorama's long-CSV metric carrier.

    The reserved header (``metric,value`` first two cells) is what
    Testorama auto-detects at ingest — no special MIME needed. ``dims`` ride
    along as extra columns; they only become identity/breakdown dims when
    the project's dim allowlist names them (docs/how-to/metrics.md).
    Units are guessed from ``_ms``/``_s``/``_mb``/… name suffixes.
    """
    body = io.StringIO()
    header = ["metric", "value", "unit"]
    if dims:
        header += list(dims)
    writer = csv.writer(body)
    writer.writerow(header)
    for name, value in values.items():
        row = [name, str(value), _unit_for(name)]
        if dims:
            row += [str(v) for v in dims.values()]
        writer.writerow(row)
    allure.attach(
        body.getvalue(), name="metrics", attachment_type=allure.attachment_type.CSV
    )
# --8<-- [end:metrics-helper]


def _stage_has_content(stage: dict) -> bool:
    """Content-bearing stage: steps or attachments (lambda-only teardowns
    from allure-pytest carry neither and stay invisible, like a generated
    Allure report's hasContent:false entries)."""
    return bool(stage.get("steps") or stage.get("attachments"))


def _collect_attachment_refs(node: dict, out: list, seen: set) -> None:
    """Every attachment ref in a stage tree (stage-level AND step-level —
    allure-pytest nests fixture attaches inside their steps)."""
    for att in node.get("attachments") or []:
        source = att.get("source")
        if source and source not in seen:
            seen.add(source)
            out.append(att)
    for step in node.get("steps") or []:
        _collect_attachment_refs(step, out, seen)


def _merge_stage_containers() -> None:
    """Fold container befores/afters into each child result's ``steps``.

    allure-pytest writes fixture setup/teardown as *containers*
    (uuid + children + befores/afters); Testorama ingests result files, not
    containers. Each result whose uuid appears in a container's children
    carries that container's stages as the STAGED CARRIER object
    ``{"testStage": [...], "beforeStages": [...], "afterStages": [...]}``
    (docs/how-to/report-styles.md — the one shape that rides the existing
    ingest verbatim, no schema change). Stage attachment refs append to the
    result-level ``attachments`` array so the ingest links their bytes
    (stage-internal refs never reach the result file otherwise).
    """
    containers: dict[str, dict] = {}
    for path in RESULTS_DIR.glob("*-container.json"):
        try:
            data = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            continue
        if data.get("uuid"):
            containers[data["uuid"]] = data
    if not containers:
        return
    for path in RESULTS_DIR.glob("*-result.json"):
        try:
            data = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            continue
        uuid = data.get("uuid")
        if not uuid:
            continue
        befores: list[dict] = []
        afters: list[dict] = []
        for container in containers.values():
            if uuid not in (container.get("children") or []):
                continue
            befores += [s for s in container.get("befores") or [] if _stage_has_content(s)]
            afters += [s for s in container.get("afters") or [] if _stage_has_content(s)]
        if not befores and not afters:
            continue
        attachments = data.setdefault("attachments", [])
        known_sources = {a.get("source") for a in attachments}
        for stage in befores + afters:
            for att in _collect_refs(stage):
                source = att.get("source")
                if source and source not in known_sources:
                    known_sources.add(source)
                    attachments.append(
                        {
                            "name": att.get("name", ""),
                            "source": source,
                            "type": att.get("type", ""),
                        }
                    )
        data["steps"] = {
            "testStage": data.get("steps") or [],
            "beforeStages": befores,
            "afterStages": afters,
        }
        path.write_text(json.dumps(data), encoding="utf-8")


def _collect_refs(stage: dict) -> list:
    refs: list = []
    _collect_attachment_refs(stage, refs, set())
    return refs


@pytest.fixture(scope="session", autouse=True)
def environment_properties():
    """Write environment.properties into the results dir (test run properties)."""
    RESULTS_DIR.mkdir(parents=True, exist_ok=True)
    lines = [
        "demo.suite=python-pytest",
        f"demo.seed={demo_seed() or 'random'}",
        f"python.version={platform.python_version()}",
        f"python.impl={platform.python_implementation()}",
        f"platform={platform.platform()}",
        "allure.adapter=allure-pytest",
        "serial_number=SN-DEMO-42",
    ]
    (RESULTS_DIR / "environment.properties").write_text(
        "\n".join(lines) + "\n", encoding="utf-8"
    )
    yield


@pytest.hookimpl(wrapper=True)
def pytest_sessionfinish(session, exitstatus):
    """Post-process the results dir so Testorama's test run counters match the
    pytest summary for parameterized and retried tests (spec 01: adapters
    send IDs).

    Three allure-pytest quirks need compensating for:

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

    3. Fixture setup/teardown lands in *container* files, which Testorama
       does not ingest — the demo folds each result's container stages into
       its result file as the staged ``steps`` carrier (report-styles
       how-to), so before/after stages render in the report styles.
    """
    yield  # run after allure-pytest has flushed all result files
    _merge_stage_containers()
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
    retry_prefixes = re.compile(r"^(?:-retry-\d{4}-)+")
    for attempts in by_history.values():
        if len(attempts) < 2:
            continue
        attempts.sort(key=lambda pd: pd[1])  # chronological
        for i, (path, _) in enumerate(attempts):
            # "-" sorts before every uuid hex prefix, so earlier attempts
            # upload before the final one (see docstring, quirk 2). Strip any
            # prefix a PREVIOUS session prepended first — the results dir
            # deliberately stays uncleaned (cross-run hash-dedup test bed),
            # and without stripping, one infix accumulates per session until
            # the fs 255-byte name limit kills the whole hook (user hit it at
            # ~18 sessions). The FINAL attempt is restored to its clean
            # adapter name — a stale prefix would sort it before newer
            # attempts and break the ordering contract.
            base = retry_prefixes.sub("", path.name)
            target = base if i == len(attempts) - 1 else f"-retry-{i:04d}-{base}"
            if target == path.name:
                continue
            # One unruly file must never break the session-finish hook.
            with contextlib.suppress(OSError):
                path.rename(path.with_name(target))
