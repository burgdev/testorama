# Tasks

- [x] The cell red at the base `05ae312c`:
      `TestPluginRestartWaitIsServedByTheNextBatchAndLands` ("the returned
      plugin's fact must store for the re-joined result under its own
      identity: got []")
- [x] The wait: `pluginRetryEntry`, the window and the ladder
      (`pluginRestartWaitWindow`, `pluginRestartWaitFirst`,
      `pluginRestartWaitMax`, `pluginRestartWaitRung`),
      `pluginRestartWaitable`, `pluginRetryMembers` as the clock,
      `pluginRetryPrune(joined, held, examined)`, `pluginGroupBuilder.held`
      in `add`; `service.go`'s one line (the set's value type)
- [x] The landing: `pluginRetryLand` and `pluginRetryOpenParks`, called
      from `Consumer.typedPrePass` after the facts store
- [x] The rulings' numbers pinned:
      `TestPluginRestartWaitBacksOffAndIsBounded`
- [x] The mutants, each red and reverted: the retry removed; the landing
      removed; the window removed; the backoff removed
- [x] `dev test PluginRestartWait ./internal/triage` (`-race`, green);
      `dev test Plugin ./internal/triage` (`-race`, green);
      `dev test 'Consumer|Park|Seed|Retry' ./internal/triage` (`-race`:
      green on the re-run; one red on a first run under the box's load,
      its name lost to the json tail); `dev build` green; `dev lint` once
      at the end

## The fix round (the reading review: CODE FIX-FIRST — F1 to F4, G1)

- [x] F1: `pluginRetryPrune` asks the org's share of the UNSEATED only
      (`!seated && len(set) >= pluginRetryOrgCap`): a seated skipped id
      held becomes a waiting one in place; the leg of
      `TestPluginRestartWaitBacksOffAndIsBounded` (the share full of
      skipped seats, all of them held: the count stays, the read answers
      none, a seat reads as a first sighting); its mutant red
- [x] F2: `TestPluginRestartWaitLandingCoversASkippedMember` — the lock
      skip's member lands in the batch that serves it; red at the base
      `05ae312c` and under its mutant (the landing narrowed to waiting
      seats); named in the proposal's Acceptance
- [x] F3: the landing cell waits the seat's first rung out (`sighted`
      read after the gap's poll)
- [x] F4: `pluginRestartWaitable` refuses a type in conflict; the
      table's conflict row owned (`Owner: true`); its mutant red
- [x] G1: `dev test 'Consumer|Park|Seed|Retry' ./internal/triage`
      (`-race`) three times on the fixed tip, no `--json`, full logs
      kept — its one red named (`TestSeedScanCostPerThousandProjects`,
      a cost pin off this change's paths) and run at `05ae312c`, where
      it reads the same; the four earlier mutants red again, restores
      by sum; `dev build` after the last write of `plugindetector.go`;
      `dev lint` once, at the end
