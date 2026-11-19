# Organizations

Testorama is multi-tenant: every row belongs to an org. This page is
the operator's map of how a request names its org (the routing modes)
and the URL grammar the web app's addresses follow.

Routing is an instance-level, boot-time property, infrastructure
(DNS, TLS, cookie scope), never a per-org preference. One instance
runs exactly one mode:

| Mode | Knob | Who runs it |
| --- | --- | --- |
| Subdomain | `TESTORAMA_ORG_HOST_SUFFIX=testorama.io` | SaaS control planes |
| Path | `TESTORAMA_ORG_PATH_PREFIX=/o` | self-host behind one host, no-wildcard-DNS installs |
| Single-org (default) | neither knob | self-hosting; the org is invisible in URLs |

Both knobs validate at boot and refuse a typo (the suffix must be a
lowercase DNS host, the prefix a `/`-rooted single segment, `/o`
canonical). The modes can coexist; the host wins.

## Subdomain

`{org-slug}.testorama.io` resolves the org from the Host header.
Reserved infra labels (`www`, `api`, `mcp`, `status`, …) and the bare
suffix are platform surfaces an org can never claim. What it honestly
means to run it:

- **Wildcard DNS + wildcard TLS.** Wildcard certificates require
  DNS-01 ACME challenges, HTTP-01 cannot prove `*.testorama.io`.
  Real ops work; if you cannot do it, run path mode.
- **Cookies are scoped to the resolving host.** The session cookie is
  a `__Host-` cookie: `Secure`, `HttpOnly`, `SameSite=Lax`, no
  `Domain` attribute, host-only by construction. Each org host keeps
  its own session; a replayed session value on a foreign org host
  answers the same 404 an unknown org would.
- **Org renames change every emitted link host.** The redirect table
  absorbs them: a pre-rename host answers 301 to the current owner's
  canonical host, forever best-effort. Org switching between hosts
  re-authenticates. Deliberate: it keeps the isolation structural.

## Path

`/o/{org-slug}/…` prefixes address the org; the prefix is stripped
before auth and routing, so every internal route stays org-free.
Stale slugs 301 to the current slug, unknown slugs answer
`org-not-found`, and cookies work as usual on the shared host (org
isolation here is the credential cross-check, not cookie scope). The
mode for proxies that mishandle wildcard DNS and for LAN installs
that want multiple orgs on one name.

## Single-org

Neither knob set: no org appears in any URL. The org stamp still
resolves on every request (tenancy is never optional internally);
the instance just has one org, created on boot.

## The project and space URL grammar

Below the org, addresses follow one grammar:

```text
/projects/{segment}/…                flat shape
/spaces/{space}/projects/{segment}/… spaced shape
```

- **The segment accepts id or slug, interchangeably.** Id-style URLs
  (`/projects/pro_…`) work everywhere and never redirect; slugs are
  the readable default.
- **Org-level uniformity.** An org with no spaces serves the flat
  shape only; an org using spaces serves the spaced shape only
  (ungrouped projects live under the reserved segment `general`).
- **Deep links are id-stable.** Below the landing
  (`/projects/{segment}/testruns/{run_id}/…`) the project segment is
  decorative; the leaf ids resolve live.
- **Stale slugs heal.** A renamed project or space leaves its old
  label in the slug history: the old URL answers 301 to the
  id-stable URL (immutable forever). A freed name is claimable
  immediately; after a reclaim, stale links land on the new owner,
  the GitHub trade-off.

All redirects preserve the request's query and the exact `%XX` bytes
of the path. Groups are never URL-navigable (they are permission
containers, admin UI only).

## Proxy notes

- Set `server.trusted_proxies` when a proxy fronts the server, see
  [Reverse proxies](reverse-proxy.md). Redirect targets honor the
  forwarded proto from trusted peers.
- **Cookies need TLS.** The `__Host-` session cookie is `Secure`
  unconditionally; plain-http origins (other than localhost) will
  not store it.
- Unclean paths requested with stale labels answer a 301 to the
  normalized remainder, worth knowing when debugging redirect loops
  at a proxy edge that re-dirties paths.
