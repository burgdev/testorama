# Proposal: fix-b4-musts (fable Block 4's four security musts)

## Why (fable's Block 4 verdict, round 1 — NOT HAPPY)

Read openspec/changes/add-fable-deep-review/block-4-fable.md (the
findings doc with the adversarial test sketches) + block-4-evidence.md
(the digest). The four musts:

### B4-01 — the login limiter bounds nothing
internal/server/routes_users.go: the password check runs FIRST; the
three limiters only choose between 401 and 429 afterwards. A correct
guess always returns 200 — guessing is unbounded, every request costs
an unthrottled bcrypt. THE FIX (FABLE-DECIDED): a real bound beats
"the correct password is never refused" — the limiter counts every
attempt (correct or not); a known-good (account, IP) exemption
defuses targeted lockout of honest users.

### B4-02 — tracker egress is an SSRF lane by default
internal/tracker/client.go: the default client has no dial guard and
follows cross-host redirects; base_url accepts a query string (the
def author controls the full GET URL). THE FIX (FABLE-DECIDED): the
default flips to guarded (netguard); on-prem Jira stays reachable
through an operator allowlist; trackers.netguard is retired.

### B4-03 — blobs/{sha256} has no tenancy and survives revocation
Anyone keeping any files:read credential keeps every blob URL they
ever saw, across projects and orgs; a 200-vs-404 on a known hash is a
cross-tenant existence check. THE FIX (FABLE-DECIDED): a serve-time
reference check (the blob must still be referenced by a result the
caller's project can see); URLs stay unchanged.

### B4-04 — auth mode none is open to DNS rebinding
"Loopback only" is a bind guard, not an Origin gate — any web page
can act as admin against a local instance (including /mcp). THE FIX:
a Host/Origin gate in the none-mode insecure-bind path (write the
failing test FIRST — fable confirmed the hole by absence; the test
proves it before the gate lands).

## Method

Each must: the red test first (fable's adversarial sketch), then the
fix, then green. The FABLE-DECIDED calls above govern the semantics.

## Gates

- The four adversarial tests red-then-green
- just test + the touched packages' focused suites
- Round 2 (fable) needs: the four tests red-then-green + the ID diff
