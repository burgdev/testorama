import FreshnessNote from '@site/src/components/FreshnessNote'

# Guides

One page per screen of the web UI (and the TUI). Every screen has
exactly one page, so the UI can deep-link its "?" here.

<FreshnessNote />

The groups follow the reader's journey: from reading runs, through
triage, to observing, automating, and finally organizing.

<div className="door-grid">

  <div className="door-card">

**Working with test runs**

Open a run, read the report, follow one case across runs. Works from
the terminal too.

- **[Test runs](testruns.md)**: the runs list, the report, the results tree
- **[Test cases](testcases.md)**: a case's history, ownership, and comments
- **[Terminal dashboard](tui.md)**: the k9s-style terminal view of the same data

</div>

  <div className="door-card">

**Triage and defects**

Turn a stream of failures into a short list of known problems, each
with a state, an owner trail, and tracker links.

- **[Defects](defects.md)**: the triage queue and the defect registry
- **[JS detectors](js-detectors.md)**: your own grouping rule as a small script, and the sandbox it runs in

</div>

  <div className="door-card">

**Dashboards and compare**

What changed, how it trends, what the numbers say, what coverage
proves.

- **[Compare runs](compare.md)**: what changed between two runs, case by case
- **[Dashboards](dashboards.md)**: chart widgets, KPI tiles, TV boards
- **[Metrics](metrics.md)**: the numbers your tests measure, over time
- **[Requirements](requirements.md)**: coverage and the traceability matrix

</div>

  <div className="door-card">

**Automation and integrations**

React to runs and reach the outside world: gate a merge, sync a
tracker, route a notification.

- **[Quality gates](quality-gates.md)**: a run's outcome as a verdict that can block a merge in CI
- **[Issue trackers](issue-trackers.md)**: two-way defect wiring to GitHub Issues and Jira
- **[Notifications](notifications.md)**: run and defect events routed to email and other channels

</div>

  <div className="door-card">

**Organize and configure**

Projects, spaces, and the settings resolution behind every screen.

- **[Projects and settings](projects-settings.md)**: four setting levels and the effective read
- **[Spaces and virtual projects](spaces.md)**: group real projects, read several as one

</div>

</div>

New here? [Concepts](../concepts.md) explains the vocabulary every
page uses: test run, result, test case, defect, signature. To get
results into the server in the first place, start with
[Send results](../send-results/index.md).
