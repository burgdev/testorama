## 1. Metrics & health

- [ ] 1.1 /metrics series (M0 set), cardinality caps + capped-warning series, scrape auth
- [ ] 1.2 /healthz, /readyz (HEAD-only probe), reason codes; wire into CI smoke

## 2. OTel & audit

- [ ] 2.1 OTel SDK (traces+metrics, off by default): ingest spans, hook spans, SSE sessions
- [ ] 2.2 Audit rows → metric counter; admin status endpoint (version, plugins, drift)

## 3. Tests & commit

- [ ] 3.1 Integration: auth on /metrics, readyz failure injection (stop storage), series
      cardinality cap behavior
- [ ] 3.2 Dual review, fix, commit
