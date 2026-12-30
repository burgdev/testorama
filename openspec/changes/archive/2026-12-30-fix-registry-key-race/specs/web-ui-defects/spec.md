## ADDED Requirements

### Requirement: The registry's letters are live the moment the filter bar loses the focus

The Defects keymap (`installDefectsKeys`) SHALL yield to the filter bar
only while the filter bar HAS THE KEYS: the focus sits in the bar, or one
of its panels or its expand dialog is open. The bar's editing state
(`TorFilter` `editing`: the overlay grown, the +N hidden) SHALL linger
its 160 ms after the focus leaves it (`scheduleCollapse`: the pointer gap
of a browser that does not focus a button on click, and the +N's last
fit) and SHALL NOT hold the keys: in that grace every binding the overlay
guard (`RegistryLane` `overlayOpen`) gates is live, each under its own
other gate (`j`, `k`, `x`, `X`, `c`, `/`, `z`, `F`, Enter and, with a
subject open, the detail letters). A reader's quick j/k/x after leaving
the bar (Escape in its input, a tap elsewhere with no panel of the bar
open) must not be dropped. Test runs' live rows SHALL keep pausing on the
lingering `editing`.

#### Scenario: Escape in the filter, then j at once
- **WHEN** a reader presses Escape in the Defects filter bar's input and,
  within 160 ms, `j`
- **THEN** the walk moves to the row after the cursor's row, as if the bar
  had rested, while the bar's own editing state still runs its 160 ms

#### Scenario: a panel or the dialog of the bar keeps the keys
- **WHEN** the focus sits in one of the bar's panels (the picker, the
  condition step, the save form, the named card), whose DOM lies outside
  the bar's root, or the expand dialog is open
- **THEN** the letters yield: the panel or the dialog has the keys

#### Scenario: the grace is no overlay
- **WHEN** the focus has left the bar and no panel or dialog of its own is
  open, inside the 160 ms the bar's editing state still lingers
- **THEN** the lane's overlay guard (`RegistryLane` `overlayOpen`) reads
  false, and Test runs' live rows stay paused until the grace ends
