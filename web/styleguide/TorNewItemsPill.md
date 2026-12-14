# TorNewItemsPill

The "N new · Show" affordance — §8.5's new-items law made visible:
rows arriving from background refreshes NEVER shift the user's view.
One pill per list surface.

## When to use it

Any list that live-updates in the background (the runs list, the
defects registry, the cases list) or a list under polling refresh.
The decision machinery lives in `composables/useLiveList.ts`; the
pill is only the affordance:

- the user at the **top of a newest-first list**, pointer clear →
  arrivals insert directly, with the one-time `accent-bg-subtle`
  flash on the row (§6.2 data tier — the same flash changed counts
  get, never on first paint);
- **anywhere else** → arrivals wait in the pill; the count grows,
  each change announced politely into `#tor-live` ("3 new testruns");
- the click is the ONLY reveal: it emits `reveal`, the host merges
  the drained rows (`useLiveList().reveal()` — it also scrolls to
  the arrival anchor: top for newest-first, bottom for asc lists).
  Scrolling back to the top reveals **nothing** on its own.

A row already held keeps ONE pending slot with its freshest
snapshot — the count never double-counts an id.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `count` | `number` | — | rows waiting (0 renders nothing) |
| `noun` | `string` | — | the plural noun: "3 new testruns · Show" |
| `nounSingular` | `string` | `noun` | "1 new testrun · Show" |
| `testid` | `string` | `'tor-new-items-pill'` | testid override |

Emits `reveal`.

## The contract

- **Sticky at the list top, dead center**: mount it as the FIRST
  child of the scroll container (`position: sticky` keeps it
  reachable while scrolled). It rides the shared `tor-pop` reveal
  preset — no private keyframes, no private focus ring (the global
  ring in `base.css` covers it).
- **Never a toast**: new rows in view are the pill's job; toasts are
  §8.5's off-screen row (coalesced, zen-queued — `stores/toast.ts`).
- **Never auto-reveal**, and never cleared by anything but the click
  or a scope switch (`useLiveList().clear()` when the filter/scope
  changes and the held rows are no longer meaningful).

## The pairing

```ts
const live = useLiveList({ keyOf: (r) => r.id })
// on each background refresh:
const { updates, land } = live.classify(page, rows)
// settle updates in place (flash once), insert land now,
// render the pill with live.pendingCount.value, wire @reveal to
// rows.value = [...live.reveal(), ...rows.value]
```
