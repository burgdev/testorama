## ADDED Requirements

### Requirement: A refused session shows the state, never a second redirect
The SPA SHALL perform at most ONE automatic single sign-on redirect per
page load. The guard's state is a module-level flag set by the single
sign-on return landing itself (`?sso=ok`, the login view's callback
handler) and read by the shell's 401 bounce: the provider's round trip
is a full-page load that RESETS the module (the flag is unset at boot
and set only when the return lands in that new document), which is
exactly what bounds one automatic redirect per reader cycle: the
pre-return page spent it, the post-return page never spends another. A
history-state flag cannot carry this (the full-page replace wipes
history state) and a persistent store would survive the reader's own
fresh load and wedge the second visit, so neither is used.

When the flag is set and a 401 fires, the shell SHALL probe
`/api/v1/me` once before anything else. When the probe says the session
is valid, the 401 is its own failure kind — a session the server says
is live but the page refuses — and the report view renders the refused-session state
instead of any redirect (other pages keep their own error states, never a
second redirect); when the probe says the session is dead,
the honest door applies as before (the guard never blocks
re-authentication, only the loop). A fresh page load allows its own one
automatic redirect; the login door's own law (the auth-tenancy
capability) is untouched: a plain visit still redirects, the local hatch
still renders, and the door sentence stays true.

THE STATE'S COPY follows the error-copy law (the design-system
capability: by failure kind, never a literal hint): the title reads
"Signed in, but this page refused your session"; the correlation id is
the id the 401's body carries, shown whole as sent on the state's id
line (no id, no line); the guidance reads "This looks like a server
fault. Retry re-checks your session once; sign out and back in if it
persists. Quote the correlation id when reporting this." The state
carries exactly two actions: Retry, which re-checks the session once
(probe, then the page's failed loads; a further 401 with a live session
re-shows the state, never a redirect) and Sign out, which clears the
session through the logout route and hands the reader to the login door
explicitly. The state never names the API key hint: the session is
valid.

#### Scenario: The second refusal shows the state, not a redirect
- **WHEN** the page load arrived through the single sign-on return
  (`?sso=ok`) and the page's report fetch answers 401 while
  `/api/v1/me` answers 200
- **THEN** the refused-session state renders with the 401's correlation
  id, and no navigation to the login door happens; with the guard
  removed, a second full-page redirect fires and the pin fails

#### Scenario: A fresh page load allows one
- **WHEN** the reader loads the report URL fresh (a new document, no
  `?sso=ok` landing in it) and the report fetch answers 401 while
  `/api/v1/me` answers 200
- **THEN** exactly one automatic redirect to the login door fires, and
  the state appears only after its return

#### Scenario: A dead session still reaches the door
- **WHEN** the flag is set, a 401 fires, and the `/api/v1/me` probe also
  answers 401
- **THEN** the shell routes to the login door as before (the honest
  re-authentication), never the refused-session state

#### Scenario: Retry re-checks once, never redirects
- **WHEN** the state is shown and Retry is pressed
- **THEN** the probe runs once, the page's failed loads re-run, and a
  further 401 with a live session re-shows the state; no automatic
  redirect ever fires from the state
