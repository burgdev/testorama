# The known-good pair outlives the idle session (B4-22)

## Why

The Block 4 round-2 review (block-4-fable.md, B4-22, graded should)
found the login known-good memory (internal/server/routes_users.go:311)
lives 30 minutes while sessions live 30 days. Someone who needs to log
in has, almost by definition, no fresh pair — the targeted-lockout
defence protects the people who do not need it. One address at 10
requests a minute keeps a named account locked. At 8,192 pairs with
nothing stale the whole map wipes.

## What Changes

The FABLE-DECIDED fix (logged verbatim in the round-2 doc): the
known-good TTL becomes 30 days (the session lifetime); eviction is
oldest-first, never a whole-map wipe. The exemption lifts only the
account block — the IP bound on that /64 keeps the same rate — so the
change costs nothing. A restart still empties the memory (the signed
device cookie is the recorded follow-up, out of scope). The named test:
TestLoginKnownGoodPairOutlivesIdleSession (success from A, clock +8h,
account drained from B, login from A returns 200).

## Capabilities

### auth-tenancy

- A known-good pair keeps its account-block exemption for the session
  lifetime; eviction is oldest-first under pressure.
