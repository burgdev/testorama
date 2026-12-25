# test-harness Specification (delta)

## MODIFIED Requirements

### Requirement: A vitest spec waits on a fact the component publishes

A vitest spec SHALL wait for a fact the mounted component itself
publishes (a toast in the store the mount installed, a mock's call
count after the component's settle, an element's attribute, a route's
query) and SHALL NOT read at an instant after a fixed number of
flushes, nor sleep for a fixed time and then read. The wait SHALL go
through the shared helper (`web/tests/helpers/stableFact.ts`), a poll
with ONE stated bound whose comment names the quiet-host measurement
it is a multiple of and the fact it proves; the clock SHALL bound only
how long the fact is awaited and SHALL never be the oracle, and a
widened bound SHALL NOT be the fix of a red. A fact behind the
component's own timer (a debounce, a cadence) SHALL be reached with
fake timers advanced by that timer's duration once, the product's
constant cited by its source line, and then read once. A store the
mounted component reads SHALL be read back, and written, through the
mount's own Pinia instance, never through a store resolved against
whatever Pinia is active at the moment. This binds positive reads, store actions, and absence assertions
(such as asserting zero toasts after inert key presses) alike across
new and converted mounted-view specs (the nineteen pre-existing
sibling mounted-view specs carrying bare `useToastStore()` calls are
ledgered as returned candidates in `fix-defects-inert-keys-toast`,
not swept here): a bare `useToastStore()` in a mounted-view spec is
the defect class because an orphaned auto-dismissal timer from an
earlier real-timer cell invoking Pinia's wrapped action calls
`setActivePinia` with the earlier cell's Pinia, hijacking the global
active Pinia so bare `useToastStore()` reads another cell's live
toast (or empty store) instead of the mount's own
(`fix-defects-inert-keys-toast`, `web/tests/defectsWorkflows.spec.ts`
and `web/tests/helpers/stableFact.ts`'s `toastsOf` / `piniaOf` /
`drainToasts`). `fix-test-mechanics-batch-5` retires that nineteen-spec grandfathering
whole: EVERY mounted-view spec under `web/tests/` SHALL bind its mount's
own Pinia (`global.plugins`) and resolve toast reads, absence assertions,
and store actions through `toastsOf` / `piniaOf` (zero bare
`useToastStore()` calls), enforced by a static TypeScript AST guard
(`web/tests/toastStoreLaw.spec.ts`) with an EMPTY ratchet list (only the
hijack pin itself, `web/tests/helpers/stableFact.spec.ts`, allowlisted
and floored). Every converted spec SHALL be
proven by a mutant: the product's publication removed in a scratch
copy turns the spec red naming the fact it awaited, and by a second
mutant that proves the WAIT: in a scratch copy the publication is held
back (the push or the resolve moved behind one macrotask, or behind
the component's own timer); the converted spec passes on that copy,
and the same copy with the wait removed (the early read restored) fails
naming the fact; both reds recorded. A green under load after the
conversion is evidence, never the oracle.

#### Scenario: A toast is read at an instant
- **WHEN** a spec asserts a toast after a click whose push sits behind
  a request the component resolves
- **THEN** it awaits the helper on the toast store's text, read
  through the mount's own Pinia, and the assertion follows the wait;
  no fixed number of flushes precedes the read

#### Scenario: A count sits behind a debounce
- **WHEN** a spec asserts a call count that the component's own
  debounce produces
- **THEN** it uses fake timers, advances by the debounce's duration
  (the product's constant, its source line cited), flushes, and reads
  the count once; it never sleeps on the real clock and then reads

#### Scenario: The fact is never published
- **WHEN** the mutant removes the product's publication (the toast's
  push, the settle's refetch) in a scratch copy
- **THEN** the helper times out, the spec fails naming the fact it
  awaited and the last value it read, and the copy is discarded

#### Scenario: The wait is removed
- **WHEN** the publication is held back in a scratch copy (the push or
  the resolve moved behind one macrotask, or behind the component's
  own timer) and the converted spec runs
- **THEN** it passes on that copy (the wait reaches the fact), and the
  same copy with the wait removed (the early read restored) fails
  naming the fact; both reds are recorded before the copy is discarded,
  and the first mutant alone proves nothing about the wait, since it
  reddens the old instant read just the same

#### Scenario: The store is another instance
- **WHEN** a spec writes a store the mounted component reads, or
  reads one back
- **THEN** both go through the mount's own Pinia instance (the
  helper's reader), and a write to another instance, which no wait can
  ever see, is a review finding

#### Scenario: The clock is read as the oracle
- **WHEN** a converted spec is the only bound the helper's timeout
  covers
- **THEN** the bound's comment states the quiet measurement, the
  multiple and the fact proved, and the review refuses a bound widened
  to make a red green

#### Scenario: A global Pinia is proposed for the setup file
- **WHEN** a lane would install a Pinia for every spec file to clear a
  cluster of "no active Pinia" reds
- **THEN** the review refuses it: the shape is a mount helper or the
  spec's own `beforeEach`, because a global instance would mask a
  store read before the app installs one

#### Scenario: A mounted-view toast read or absence assertion uses the mount's own Pinia
- **WHEN** a cell in a new or converted mounted-view spec asserts
  that inert actions emit zero toasts, or reads or invokes any toast
  store action, in a file whose earlier cells pushed toasts on real
  timers
- **THEN** the cell reads and invokes the toast store through the
  mount's own Pinia (`toastsOf` / `piniaOf`), never through bare
  `useToastStore()`, so an active-Pinia switch from another instance
  can neither inject a foreign toast nor hide a real one, while a
  mutant that alters the mounted view's toast publication (such as
  making an inert key push a toast or dropping a positive toast)
  reds immediately

#### Scenario: A bare useToastStore call in any mounted-view spec fails the static guard
- **WHEN** any mounted-view spec under `web/tests/` (any spec importing
  `mount`, `shallowMount`, or `createTrackedMount`, other than the
  allowlisted hijack pin `web/tests/helpers/stableFact.spec.ts`) invokes
  `useToastStore()` with zero arguments (directly or via a static or
  dynamic import alias)
- **THEN** `web/tests/toastStoreLaw.spec.ts` fails naming the file and
  offending call with zero grandfathered ratchet entries, and passes only
  once every mounted-view spec uses the mount's own Pinia

#### Scenario: A mounted-view spec reads toasts through the law's helper
- **WHEN** the dashboards landing's refused-save cell
  (`web/tests/dashboardShellRoutes.spec.ts`, "a refused save says so and
  the read-only board stays") reads the toast it asserts
- **THEN** it reads it through `toastsOf(wrapper)`, the mount's own
  Pinia, and `web/tests/toastStoreLaw.spec.ts` passes with its ratchet
  empty; a bare `useToastStore()` in that cell reds the law naming the
  file, and a landing that publishes no toast on a refused save reds the
  cell
