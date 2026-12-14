## 1. Implementation

- [x] 1.1 trusted_proxies config (file + env + validation); SourceIP chain
      resolution (first untrusted hop) in auth + admin audit paths; tests:
      trusted split buckets, untrusted spoof ignored
- [x] 1.2 server.tls cert/key listener + redirect; boot banner shows https URL;
      tests: TLS serve round-trip, redirect
- [x] 1.3 docs/how-to/tls-reverse-proxy.md (Caddy, nginx SSE snippet,
      base_url/trusted_proxies guidance) + nav
- [x] 1.4 Review, fix, commit — FIX round 1 applied (review findings 1–7:  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
      doc snippet boots ([auth] mode, verified by serve smoke + fixture
      test); port-attached/bracketed XFF entries resolve; trusted_proxies
      hot-reloads into the live limiter (dir overlay + reload hook);
      redirect_http-without-certs fails boot on every layer; export
      round-trips; TLS1.2 floor + IPv6 redirect tests; ALPN note). Commit
      pending — coordinator owns the land.
