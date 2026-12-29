---
slug: /docs
title: Documentation
---

# Documentation

The Testorama handbook: everything from your first test run to running
the server for a team. New here? The [quick start](quick-start.md) has
your first test run in five minutes; the product page lives at the
[site root](/).

These pages track `main`, not a shipped image: they are built from the development branch, on a push that changes a docs page or on a maintainer's dispatch, a tagged release may lack what a page describes, and the `:edge` image is the one that follows `main`.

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
    [Kubernetes](self-hosting/kubernetes.md) ·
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
