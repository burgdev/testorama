# JS actions + UI mounts: sandboxed goja scripting, iframe mounts with a postMessage bridge

## Why

The scripting + UI extension lanes split out (change-set review): Zitadel-style JS Actions
(goja, hard guards, RSQL conditions) and iframe UI mounts with a postMessage bridge.

## What Changes

Embedded JS engine on the shared hook dispatcher (guards: timeout interrupt, size caps,
no I/O; actions/*.js in the config dir, content-hashed into the transform chain; audit +
OTel per run; repeated-failure auto-disable policy), iframe mount slots + bridge (scoped
token exchange, theming, event relay), admin editor writing the same files.

## Capabilities

### New Capabilities
- `js-actions`: sandboxed scripting lane
- `plugin-ui`: iframe mounts + bridge
