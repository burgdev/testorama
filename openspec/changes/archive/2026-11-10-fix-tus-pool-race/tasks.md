# Tasks: fix-tus-pool-race review round

- [x] 1. MUST 1 — boot-time recovery: `recoverStaged` + `recoverableUpload`
  in initTus's consumer goroutine, before the pool consumes (tus.go)
- [x] 2. MUST 1 — e2e pin: `TestTusPoolShutdownMidDrain` asserts every
  burst row EVENTUALLY appears after restart-mid-drain (was: staged bytes
  merely exist — vacuous)
- [x] 3. MUST 1 — unit pin: `TestTusRecoverableUploadScan` (complete /
  partial / deferred / concat / dataless / corrupt / vanished shapes)
- [x] 4. MUST 2 — `tusPlane.done` + `Server.tusPoolDone`; `Server.Close`
  waits bounded (`tusCloseWait`, log-and-proceed) — surgical server.go
  edit, flagged shared wiring
- [x] 5. MUST 2 — pin: `TestTusCloseWaitsForPoolDone` (drain wait, wedge
  bound, idempotence, no-plane path)
- [x] 6. Minor a — `promoted` flag in `finish`: successful promote removes
  staged bytes even under canceled ctx (no double-processing on reboot)
- [x] 7. Minor b — blocked-sender caveat documented on `poolConsume`
- [x] 8. Minor c — false restart/salvage comments rewritten to name the
  real mechanism (package header, initTus, poolConsume, finish, sweep)
