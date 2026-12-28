# fix-micro-2026-12-27-plugin-detector-wait

## Why

`TestPluginDetectorEnableResetsTheProducerRecords` failed in the server
race leg of `9321af34` (31.11 s), on a landing that moved no Go file.
The CI tail names no wait. The time fits one 30 s count wait running
out in a shard whose database template and test plugin are already
built. Two ordering faults red this test, each reproduced here:

1. **The test's wait.** A crashed plugin still reads `running` until
   the host publishes the death. The test took that read for the
   respawn, ingested the next failure into the respawn's gap, and that
   failure parked for its retry interval (5 minutes or more). The count
   the test waited for never came.
2. **The seed job's drain.** A respawn's describe gap makes a seeded
   unit read pending. One tick discovers and then drains; when the
   plugin returns between the two, the drain ran the completed pass
   again and called the plugin with the factless results. On a crashing
   plugin that is one crash and one breaker count nobody asked for.

## What Changes

- The test waits for the respawned process (`running` with the expected
  restart count) after each crash.
- `seedUnit` drops a plugin unit whose completion marker is current
  under the identity the pass pins, with no plugin call.

No tick, deadline, backoff or retry interval moves.

## Impact

`internal/triage` (the seed job), its trigger oracles, and one server
integration test. No API, schema or web change.

## Acceptance

`TestPluginSeedTriggerReturnBeforeTheDrainMakesNoCall` reds with the
drain's marker check removed. The check's config leg is held by
`TestPluginConfigChangeNeverBumpsAGeneration`, its generation leg by
`TestPluginSeedTriggerGenerationBumpIsDiscoveredByTheNextTick`.
