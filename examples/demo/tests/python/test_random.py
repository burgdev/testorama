"""Chart attachments demo — a pytest CLASS with three ECharts attachments.

One attachment per test method: bar, line, pie — each an ECharts option
JSON attached as ``application/vnd.echarts+json``. The web viewer
renders them as live charts (eye preview; syntax/text source toggle —
the same contract as HTML attachments). Data is mildly random via the
session ``rng`` fixture, so every run draws a slightly different chart.

The class exercises the suite-tree class level (module → class → test),
which the flat list and the tree view both display.
"""

from __future__ import annotations

import json

import allure

from conftest import rng  # noqa: F401  (session fixture; also used implicitly)


def allure_chart(name: str, option: dict) -> None:
    """Attach an ECharts option as a chart attachment (vnd.echarts+json)."""
    allure.attach(
        json.dumps(option, indent=2),
        name=name,
        attachment_type="application/vnd.echarts+json",
        extension="echarts.json",
    )


class TestRandomCharts:
    """Three chart shapes, one class — the tree's class level in action."""

    def test_bar_chart(self, rng):  # noqa: F811
        days = ["mon", "tue", "wed", "thu", "fri"]
        allure_chart(
            "results-per-day",
            {
                "title": {"text": "Results per day"},
                "xAxis": {"type": "category", "data": days},
                "yAxis": {"type": "value"},
                "series": [
                    {
                        "name": "passed",
                        "type": "bar",
                        "data": [rng.randint(4, 9) for _ in days],
                    },
                    {
                        "name": "failed",
                        "type": "bar",
                        "data": [rng.randint(0, 2) for _ in days],
                    },
                ],
            },
        )
        assert True

    def test_line_chart(self, rng):  # noqa: F811
        points = [round(20 + rng.random() * 80, 1) for _ in range(12)]
        allure_chart(
            "coverage-trend",
            {
                "title": {"text": "Coverage trend (%)"},
                "xAxis": {"type": "category", "data": [f"w{i + 1}" for i in range(12)]},
                "yAxis": {"type": "value", "min": 0, "max": 100},
                "series": [{"name": "coverage", "type": "line", "data": points}],
            },
        )
        assert True

    def test_pie_chart(self, rng):  # noqa: F811
        passed = rng.randint(30, 40)
        failed = rng.randint(1, 5)
        allure_chart(
            "status-mix",
            {
                "title": {"text": "Status mix"},
                "series": [
                    {
                        "type": "pie",
                        "radius": ["35%", "65%"],
                        "data": [
                            {"name": "passed", "value": passed},
                            {"name": "failed", "value": failed},
                            {"name": "skipped", "value": rng.randint(0, 2)},
                        ],
                    }
                ],
            },
        )
        assert passed > failed
