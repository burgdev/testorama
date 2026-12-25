# TorErrorState

The page state ladder's ERROR rung — a failed surface, `role="alert"`,
the reason and the retry verb.

## When to use it

A page-level fetch failure.

## When NOT to use it

Row-level or field-level errors (inline marks); absent resources are
`TorResourceState`.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `message` | `string` | required | what failed ("Test runs did not load") |
| `guidance` | `string` | — | the next step |
| `correlationId` | `string` | — | a server correlation id to cite back: one line between the message and the guidance, "Correlation id" and the id in the id type, the same string in `title` |

| Slot | Meaning |
|---|---|
| `actions` | the host's own verbs, in Retry's place. Without it the state renders exactly as before |

Emits `retry` (from the default verb only).

Fill `actions` only for a failure that asking again cannot cure (the two
lists' refused filter: Edit filter and Clear filter, `tor-btn ghost
tor-hit`). Every other failure keeps Retry.

## The contract

- Errors are never swallowed: the reason renders, and the way out is a
  verb (Retry, or the host's `actions`).
- The copy of a failed load is BY FAILURE KIND (`loadFailureCopy` in
  `lib/errorText.ts`), and EVERY host derives it by ONE shape
  (`useErrorCopy(what)` in `composables/`; the projects store's `errorCopy`
  getter is the same shape in a store): the host keeps the thrown
  value, the copy is derived from it, and the operation is named once as
  the `what` ("<Thing> unavailable") — never a message flattened at the
  catch, never a literal hint handed to the state. A network failure and
  a 401/403 keep the reachability hint; a 5xx reads "server error
  (<status>)", shows the correlation id and never wears the API key hint;
  any other 4xx keeps its own message and guidance. The one standing
  exception is a surface's own credential sentence the shell spec names
  as truer than the reachability hint (the storage view's admin-plane
  pair on a 401 and a 403).
- A correlation id is the server's LOG KEY, not an entity id: it renders
  whole exactly as the server sent it (twelve lowercase hex today), in
  `.tor-mono.tor-nums` on one line, never below `--tor-text-min`, its
  `title` the same string — never shortened, never re-cast into a
  `XXX-<last 7>` form (a re-cut id cannot be grepped against the log),
  and never a copy affordance.
