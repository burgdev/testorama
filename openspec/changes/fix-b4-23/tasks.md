# Tasks

- [ ] 1. Red: TestTrackerTokenNeverLeavesDeclaredHost — first create at a
      foreign host; delete; FRESH server on the same DB; recreate; the
      stub never receives the token (the round-2 doc's named test)
- [ ] 2. Red: the refusal message leaks no host; the https-to-http
      same-host downgrade is refused without allow_private_hosts
- [ ] 3. Fix: the declared-host authority (env TESTORAMA_TRACKER_<NAME>_
      HOST / file-layer host beside the token); undeclared = the type's
      public default host ONLY; other hosts resolve no token; https
      required unless allow_private_hosts; the uniform no-host refusal
      message; the PUT guard + tombstone stay as the friendly front
- [ ] 4. Green: all seven existing tracker tests stay green; the new
      reds go green; gates (build/vet/gofmt + the tracker + server
      tracker suites)
