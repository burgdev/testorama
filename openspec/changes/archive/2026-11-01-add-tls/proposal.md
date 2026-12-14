# TLS: trusted-proxy client IPs + optional static TLS listener

## Why

Recommended deployment puts a reverse proxy in front (TLS, SSE-safe snippets
documented), but the rate limiter currently sees only the proxy IP (X-Forwarded-For
deliberately untrusted) — one abusive client 429s everyone behind the proxy. And
proxy-less deployments have no TLS story at all.

## What Changes

- server.trusted_proxies (CIDR list, default empty): when the direct peer is
  trusted, auth.SourceIP resolves the forwarded chain (first untrusted hop);
  rate limiter + audit rows get real client IPs. Untrusted peers: unchanged.
- server.tls.cert_file / key_file (optional): stdlib TLS listener; HTTP->HTTPS
  redirect on the plain listener when both configured; documented as the
  proxy-less option (ACME stays out of scope).
- docs/how-to/tls-reverse-proxy.md: Caddy 3-liner, nginx snippet (SSE:
  proxy_buffering off + read timeout), base_url + trusted_proxies guidance.

## Capabilities

### New Capabilities
- `tls`: trusted-proxy client IPs + optional built-in TLS listener
