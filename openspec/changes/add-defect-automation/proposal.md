# Defect automation: auto-resolve (N successful runs, issue-closed sync) — plugin-first

## Why

User ask 2026-11: defects should auto-resolve — (a) after N successful
runs of the linked tests, (b) when the linked tracker issue closes
(e.g. by the MR that fixes it). Per the user's plugin-first principle
this is AUTOMATION, not core semantics — built on the plugin event hook
(add-notifications) as a first-party plugin.

## What changes

- Plugin event hook (the enabler): defect.created/linked/resolved,
  testrun.finished events delivered to subscribed plugins; plugin acts
  via the existing API (defect resolve, tracker reads).
- First-party plugin `defect-automation` (config per project):
  - `auto_resolve_after_runs: N` — a defect whose linked cases pass in
    N consecutive finished runs → resolved (with evidence: which runs);
    flaky-pass handling (flaky counts as pass? config, default: flaky
    does NOT count — honest).
  - `resolve_on_issue_closed: true` — tracker issue transitions to
    closed/done → defect resolved (poll/webhook, both exist on the
    tracker plane); the resolution note names the issue + actor.
  - Manual override always wins: a defect re-opened by a human is
    exempt from auto-resolve for its current lifetime (flag on reopen).
- Audit: every auto-action is an audit row naming the rule.

## Impact

- Zones: plugin system (event hook — shared with add-notifications),
  the plugin example, docs. Core defect semantics UNCHANGED (resolution
  states already exist; the plugin only calls them).

## Plugin audit (user question: what in core SHOULD be a plugin?)

Honest answer: nothing landed is wrong-shaped to force out — trackers
are the closest candidate (event-reactor-shaped) but migrating stable,
reviewed code costs more than it buys; TUI/MCP/reports are core UX.
The PRINCIPLE going forward: new integrations + automations (Slack/
Teams channels, CI posters if timing allows, defect automation, future
Sentry/LaunchDarkly/whatever) land as PLUGINS; core grows hooks, not
integrations. The plugin system needs the event hook to make that real
— it rides add-notifications.
