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

Emits `retry`.

## The contract

- Errors are never swallowed: the reason renders, retry is a verb.
- The copy of a failed load is BY FAILURE KIND (`loadFailureCopy` in
  `lib/errorText.ts`): a network failure and a 401/403 keep the
  reachability hint; a 5xx reads "server error (<status>)", shows the
  correlation id and never wears the API key hint; any other 4xx keeps
  its own message and guidance. The projects list is the surface that
  derives it; the other hosts owe the kind in their own change.
- A correlation id is the server's LOG KEY, not an entity id: it renders
  whole exactly as the server sent it (twelve lowercase hex today), in
  `.tor-mono.tor-nums` on one line, never below `--tor-text-min`, its
  `title` the same string — never shortened, never re-cast into a
  `XXX-<last 7>` form (a re-cut id cannot be grepped against the log),
  and never a copy affordance.
