# TorLiveDot

The ONE dot that says whether live updates flow — the connection
state's mark. A surface that shows liveness shows exactly this
component; there is no shell-wide dot and no per-surface hand-rolled
dot (§8.5: "the one dot").

## The states

The prop mirrors `stores/live.ts`'s `ConnState` (the primitive is
store-free by L5 — hosts pass `:state="live.conn"`):

| State | Look | Meaning |
|---|---|---|
| `live` | spring dot pulsing (the shared `.tor-live-dot` ambient carrier) | updates flow |
| `connecting` | muted dot, static | dialing, nothing promised yet |
| `reconnecting` | muted dot | "Live updates paused, retrying" — the §8.5 copy; `RefreshStaleNote` variant `reconnecting` is the sentence when a surface wants one |
| `polling` | muted dot | the SSE-fallback polling state, same sentence |
| `idle` | nothing rendered | no connection is owned |

Spring is the accent-energy ruling's one licensed "alive" hue; muted
never pulses — the pulse IS the promise.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `state` | `LiveDotState` | — | the connection state |
| `label` | `string` | the state's fixed copy | accessible-label override |
| `testid` | `string` | `'tor-live-dot'` | testid override |

## The contract

- **Reduced motion** (§5.2/§6.4): the carrier's animation is off in
  the one reduce block in `base.css` — the dot is solid and the
  state word rides next to it ("live", "paused"), because the loop
  no longer carries the meaning.
- **Silent by design**: state changes are not announced — connection
  flapping would be chatter. The dot names itself (`role="img"` +
  label + `title`); the paired `RefreshStaleNote` carries the
  sentence when a surface wants one.
- No private keyframes, no private motion — the live state rides the
  shared ambient carrier; everything else is a static muted mark.
