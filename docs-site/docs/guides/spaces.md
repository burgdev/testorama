import Shot from '@site/src/components/Shot'

# Spaces and virtual projects

What this is for: organizing projects once you have more than a
handful. A **space** groups real projects for navigation and shared
permissions; a **virtual project** reads several projects as one
product without moving anything.

## Spaces

A space is a single-level container for projects (no nesting): it
groups them for navigation, bulk role grants, and shared settings
defaults. A project belongs to exactly one space; the reserved
`general` space holds ungrouped projects.

<Shot name="space" alt="A space: member projects, shared navigation, aggregate health">
  A space: member projects, shared navigation, aggregate health.
</Shot>

- Creating spaces and assigning projects is admin work: Settings,
  Global scope, Spaces.
- A member project without an explicit grant for a person inherits
  the space's grant; an explicit project role always wins.
- A first push can name the space a new project lands in (`--space`
  on `run`, `watch` and `upload`); without a choice, a pushing
  identity that belongs to exactly one space defaults there. Details:
  [the CLI page](../send-results/cli.md#landing-a-new-project-in-a-space).

<Shot name="settings-spaces" alt="Space management under global settings">
  Space management under global settings.
</Shot>

## Virtual projects

Several repos, one product? A **virtual project** is a read-only view
over one or more real projects, optionally narrowed by a filter
(`label.tier==integration`): run lists, results trees, case history
and CSV exports serve the union.

- When you only need one combined report, the simpler tool is often
  one real project plus a `repo` label per upload. Keep separate
  projects (and reach for a virtual project) when they need
  independent history, permissions or lifecycle.
- Virtual projects are **space bound**: members are picked from one
  space. Create them under Settings, Global scope, Virtual projects
  (admin); the projects overview marks them `(view)`.
- Read-only by design: uploads, triage and settings on a virtual
  project refuse with guidance pointing at the member projects.
- Visibility is the union of what you may see in each member,
  narrowed by the view's filter. Rows keep their real project id; two
  people with different visibility see different totals on the same
  view.
- The visibility audit (admin) computes who is blind to which member,
  so accidental partial visibility is found before your users find it.

## Advanced

- Space-scoped role grants interact with project overrides exactly as
  org roles do: the effective role is the maximum of everything that
  applies, and overrides can only raise it. The full model:
  [Authentication](../self-hosting/auth.md).
- The standing visibility filter (a predicate bound to a group's or
  user's project assignment) applies inside every member project a
  virtual view reads; bounded viewers never see rows they could not
  see in the member itself.
