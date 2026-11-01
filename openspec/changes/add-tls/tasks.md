## 1. Implementation

- [ ] 1.1 trusted_proxies config (file + env + validation); SourceIP chain
      resolution (first untrusted hop) in auth + admin audit paths; tests:
      trusted split buckets, untrusted spoof ignored
- [ ] 1.2 server.tls cert/key listener + redirect; boot banner shows https URL;
      tests: TLS serve round-trip, redirect
- [ ] 1.3 docs/how-to/tls-reverse-proxy.md (Caddy, nginx SSE snippet,
      base_url/trusted_proxies guidance) + nav
- [ ] 1.4 Review, fix, commit
