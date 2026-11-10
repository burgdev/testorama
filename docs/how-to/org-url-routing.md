# Org routing and the URL grammar

Testorama is multi-tenant: every row belongs to an org. This page is
the operator's map of **how a request names its org** — the routing
modes — and the **URL grammar** the web app's project/space addresses
follow: which URLs are canonical, which redirect, and why a deep link
never breaks.

## The three routing modes

Routing is an **instance-level, boot-time** property — it is
infrastructure (DNS, TLS, cookie scope), never a per-org preference.
One instance runs exactly one mode; the knobs are environment
variables:

| Mode | Knob | Who runs it |
| --- | --- | --- |
| **Subdomain** (canonical for SaaS) | `TESTORAMA_ORG_HOST_SUFFIX=testorama.io` | the SaaS control plane |
| **Path** | `TESTORAMA_ORG_PATH_PREFIX=/o` | self-host behind one host, dev, no-wildcard-DNS installs |
| **Single-org** (the default) | neither knob | self-host — the org is invisible in URLs |

Both knobs validate at boot and refuse to start on a typo — the
suffix must be a lowercase DNS host (`testorama.io`), the prefix a
`/`-rooted single lowercase segment (`/o` is the canonical value).
The modes can coexist (host wins — one request names one org).

### Subdomain mode

`{org-slug}.testorama.io` resolves the org from the **Host** header:
`acme.testorama.io` serves Acme's whole surface. Reserved infra labels
(`www`, `api`, `mcp`, `status`, …), the bare suffix and deeper hosts
are platform surfaces and pass through untouched — an org can never
claim them (creation refuses the labels, so the two lists cannot
drift).

What running subdomain mode honestly means:

- **Wildcard DNS + wildcard TLS.** Every org host must resolve and
  terminate TLS. Wildcard certificates require **DNS-01** ACME
  challenges — HTTP-01 cannot prove `*.testorama.io`. That is real
  ops work; if you cannot do it, run path mode.
- **Cookies are scoped to the resolving host.** The session cookie is
  a `__Host-` cookie: `Path=/`, `Secure`, `HttpOnly`, `SameSite=Lax`
  and **no `Domain` attribute** — host-only by construction. Each org
  host therefore keeps its own session; a credential never crosses
  sibling orgs structurally, and even a replayed session value on a
  foreign org host answers the same 404 an unknown org would (the
  credential cross-check). This is the "hard separation, made
  structural" of the design.
- **Org renames change every emitted link host.** The redirect table
  absorbs them: a pre-rename host answers **301** to the current
  owner's canonical host, forever best-effort (`acme.testorama.io` →
  `newname.testorama.io`). The current owner of a name always wins;
  aliases yield and are pruned when the name is reclaimed.
- **Per-host sessions mean org switching re-authenticates** unless a
  parent-domain cookie is added — a deliberate non-goal for now
  (it would weaken the isolation win above).

### Path mode

`/o/{org-slug}/…` prefixes address the org: the prefix is resolved
and **stripped before auth and routing** — every internal route stays
org-free. `/o/acme/projects/x` serves Acme's surface behind one host;
stale slugs 301 (`/o/old/projects/x` → `/o/new/projects/x`), unknown
slugs 404 (`org-not-found`), and cookies work as usual on the shared
host — org isolation here is the credential cross-check, not cookie
scope. This is the mode for proxies that mishandle wildcard DNS, and
for LAN/self-host installs that simply want multiple orgs on one name.

### Single-org

Neither knob set: no org appears in any URL. The org stamp still
resolves on every request (tenancy is never optional internally) —
the instance just has one org, created on boot.

## The project/space URL grammar

Below the org, the web app's addresses follow one grammar:

```
/projects/{segment}/…                          flat shape
/spaces/{space}/projects/{segment}/…           spaced shape
```

- **The segment accepts id or slug, interchangeably.** The resolver
  tries the project's id first, then the slug in scope. Id-style URLs
  (`/projects/pro_…`) work everywhere and never redirect; slugs are
  the readable default.
- **Org-level uniformity.** An org with **no spaces** serves the flat
  shape only. An org **using spaces** serves the spaced shape only —
  NULL-space (ungrouped) projects live under the reserved segment
  `general` (`/spaces/general/projects/{segment}`). A URL never
  changes shape because a duplicate slug appeared elsewhere; the
  one-time adoption of spaces flips every URL once, deliberately,
  behind the same 301 seam (and flips back if the last space goes).
- **Deep links are id-stable.** Below the landing
  (`/projects/{segment}/testruns/{run_id}/…`) the project segment is
  decorative — the leaf ids resolve live. A segment that resolves to
  nothing one level deep still serves the page; only a **bare
  landing** that nothing resolves answers an honest 404
  (`project-not-found`).
- **Stale slugs heal.** A renamed project/space leaves its old label
  in the slug history: the old URL answers **301 to the id-stable
  URL** (immutable forever). Resolution is computed per request, so a
  freed name is claimable immediately — the GitHub trade-off: after a
  reclaim, stale links to the old name land on the new owner. A
  **wrong space** in a URL heals the same way (redirect to the
  canonical space). An **ambiguous** flat slug (the same slug in two
  spaces — legal, slugs are unique per space) serves the page and the
  picker decides; never a guess-redirect.
- **Groups are never URL-navigable** (they are permission containers,
  admin UI only).

All redirects preserve the request's query and the exact `%XX` bytes
of the path.

## Reverse-proxy notes (read before production)

- **`X-Forwarded-Proto` is trusted from any direct peer.** The 301
  target scheme for renamed org hosts honors the forwarded proto
  header *when the peer speaks it*. Today Testorama has no
  trusted-proxy seam, so make sure the server is only reachable
  through your proxy (bind to localhost/firewall): any direct peer
  could otherwise flip the redirect's scheme. A trusted-proxy
  configuration seam is a planned follow-up.
- **Unclean paths redirect normalized.** A stale label requested on
  an unclean path (`/o/old/../x`) is answered by a 301 to the
  **normalized** remainder — acceptable per the URL grammar, but
  worth knowing when debugging redirect loops at a proxy edge that
  re-dirties paths.
- **Cookies need TLS.** The `__Host-` session cookie is `Secure`
  unconditionally; plain-http origins (other than localhost) will not
  store it. Terminate TLS at the server or at a proxy that forwards
  it.
