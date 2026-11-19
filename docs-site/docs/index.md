import Shot from '@site/src/components/Shot'

# Testorama

Self-hosted, Allure-native test results platform. One small Go binary
keeps every test run from every CI job: the results, the history, and the
workflow around them (triage, defects, mutes, issue links), on
infrastructure you own.

Built for teams whose test results die inside per-job report artifacts.
Testorama ingests the Allure results format (plus JUnit and friends),
stores the raw files immutably, and gives you the query, compare and
triage surface a CI job never had.

<Shot name="landing" alt="The projects overview: every project with its latest verdict">
  The projects overview: every project with its latest verdict.
</Shot>

## Three doors

Pick the one that matches what you are here for:

<div className="door-grid">

  <div className="door-card">

**Use it**

    You upload test runs and read them: the web UI, the reports, the
    terminal dashboard, triage and defects.

    [Quick start](quick-start.md) · [Concepts](concepts.md) ·
    [Guides](guides/index.md) · [Send results](send-results/index.md)

  </div>
  <div className="door-card">

**Host it**

    You run the server: install, configure, back up, upgrade, put it
    behind your identity provider.

    [Install](self-hosting/install.md) ·
    [Set up for your team](self-hosting/set-up-for-your-team.md) ·
    [Configuration](self-hosting/configuration.md) ·
    [Authentication](self-hosting/auth.md) ·
    [How it works](self-hosting/how-it-works.md)

  </div>
  <div className="door-card">

**Build on it**

    You extend it: API clients, plugins, LLM agents.

    [Use the API](developers/api.md) ·
    [Write a plugin](developers/write-a-plugin.md) ·
    [Connect LLM agents](developers/mcp.md)

  </div>

</div>

## What you can do

- **Ingest anything**: Allure results (v2 and v3 share the format), JUnit,
  and more through format plugins, from any CI: one CLI command, a curl
  script, a URL import, or a shared volume.
- **Ask anything**: filter test runs by branch, environment, device, or
  any custom property with RSQL queries; group, facet, and export to CSV.
- **Watch live**: test runs stream results over SSE while tests run, with
  finish detection that tolerates dying agents.
- **Read reports inline**: the Allure viewer embedded per test run, fed by
  synthesized data including cross-run history. No report build step
  anywhere.
- **Triage that sticks**: fingerprint matching stops re-triage of known
  failures, mutes carry a reason and an expiry, defects verify themselves
  when tests go green.
- **Own your data**: raw results immutable in S3 or local storage, the
  database a rebuildable index, configuration in git.
