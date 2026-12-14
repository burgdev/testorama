# keys — the key registry

`ui/keys.ts` is the ONE keyboard layer: surfaces register bindings
with a scope (global, surface, layer), the registry suppresses single
keys while focus is in a text field, routes through the layer stack
(the top modal layer's scope wins), detects conflicts in dev, and
generates the `?` help sheet.

## The grammar (§8.3)

| Keys | Action |
|---|---|
| `?` | keyboard help (generated from the registry) |
| `/` | focus the surface filter |
| `f` | zen (hide/show the app chrome) — suppressed in text fields |
| `g` `r` | go to test runs |
| `g` `d` | go to defects |
| `g` `c` | go to test cases |
| `g` `b` | go to dashboards |
| `g` `m` | go to milestones |
| `Ctrl/Cmd+K` | the command palette — RESERVED (its own change) |

Existing surface keys stay (`defects/keymap.ts` registers into this
when its zone adopts it). The proposed single-letter tab keys were
rejected: `c` and `d` already mean something on surfaces.

## The API

```ts
const off = registerKey({
  id: 'defects:undo',      // stable id (conflicts, help dedup)
  key: 'z',                // as e.key spells it; letters case-sensitive
  scope: 'surface',        // 'global' | 'surface' | 'layer'
  label: 'Undo',           // the help line's action text
  when: () => canUndo(),   // optional runtime gate (hides from help too)
  run: (ev) => undo(),
})
// layer scope: pass the layer handle — it wins only while it is the
// top modal layer
```

`installKeyRegistry()` (App.vue, once) installs the one bubble-phase
window listener; `installGlobalKeys(actions)` registers the §8.3
grammar with App-injected actions (zen, help, filter, the go places —
the registry itself is router-free, L5); `keyHelp()` returns the
generated help groups.

## The contract

- **After the stack, before nobody**: the stack's capture-phase Esc
  owner consumes first (`e.defaultPrevented` short-circuits dispatch);
  when a binding consumes it calls `preventDefault()` too — the
  legacy bubbling handlers (the board's own Esc) read the same flag,
  so one Esc never does two things.
- **Field suppression**: single keys (no modifier) never fire while
  focus is in a text entry — typing `f` types an `f`. Modifier combos
  pass. **The filter law**: a text entry WITH a value consumes the
  first Esc to clear itself; the registry skips that Esc like the
  stack does.
- **Scope order**: the top modal layer's bindings, then surface, then
  global — first match wins.
- **Sequences**: the `g` prefix arms an 800ms window; a miss (or Esc)
  cancels it and never falls through to a single binding.
- **Conflicts** are detected at registration in dev (same key/seq,
  overlapping scope) and logged — never silent.
- **The help sheet is generated** (`keyHelp()`), so it can never drift
  from the live bindings. It is the licensed dialog exception: a brief
  read about the app itself, opened by `?`.
