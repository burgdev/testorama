# TorResourceState

The page state ladder's TOP rung — one component for the absent
(404), errored and back-affordance states of a resource view.

## When to use it

Detail pages whose subject may be absent or failed (run, case,
defect, project), and router 404s.

## When NOT to use it

List-level states (`TorEmptyState` / `TorErrorState` / `TorSkeleton`).

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `kind` | `string` | `''` | the vocabulary-law noun ("Test run") — drives derived titles |
| `error` | `unknown` | — | the captured error object (drives the error mode) |
| `title` / `hint` | `string` | — | explicit overrides (the router 404) |
| `backLabel` / `backTo` | — | — | the optional in-content way back (a `RouteLocationRaw`) |
| `alsoLabel` / `alsoTo` | — | — | a second way out, beside the back link and in its style (the unknown-address page alone) |

## The contract

- Derived copy uses the vocabulary nouns; embedded mounts omit the
  way back (the list owns the navigation).
