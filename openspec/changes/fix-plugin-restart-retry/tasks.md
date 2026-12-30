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
