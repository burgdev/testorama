# web-ui-shell Specification

## MODIFIED Requirements

### Requirement: Modal containment

Modal layers SHALL be contained by `inert` alone. Naive's focus trap
and auto-focus SHALL be off in every wrapper. While a modal layer is
open, every child of `body` except the top modal layer's container,
the non-modal layer containers above it, the toast outlet and the live
region SHALL be inert, including the containers of lower modal
layers. A popover opened from inside a modal layer SHALL render inside
that layer's container. Toasts and the live region SHALL stay outside
the inert set.

THE LANDING ON OPEN IS TWO STEPS. A modal push SHALL move focus onto
the layer's container in the push itself, before the owner's content
exists in it (the push makes `#app` inert, and a focus left on an
inert element would fall to the body, outside every layer); an owner
whose keys ride an element below the container SHALL land its own focus
on its first tick after its content mounts, as TorDialog and
TorFullscreen do on their panels, TorSheet on its frame and the popover
engine on its panel. A layer whose focus stays on its container is a
finding of its owner, never of the stack.

#### Scenario: A picker inside a dialog

- **WHEN** a user opens a select popover inside a TorDialog
- **THEN** the popover renders inside the dialog's layer container, its options are focusable and clickable, and Esc closes only the popover

#### Scenario: Nested dialogs

- **WHEN** a dialog opens a second dialog
- **THEN** the first dialog is inert while the second is open, and it becomes interactive again with focus back on its opener when the second closes

#### Scenario: A toast while a dialog is open

- **WHEN** an action inside an open dialog fires a "Saved" toast
- **THEN** the toast is visible and announced, and Tab stays inside the dialog

#### Scenario: The stack lands the container, the owner its own

- **WHEN** a modal layer is pushed with focus on open and its content
  mounts a tick later
- **THEN** focus rests on the layer's container from the push (never on
  an inert element of `#app` and never on the body), an owner's landing
  on its own tick moves it inside, and on the pop focus returns to the
  opener from wherever inside the layer it rested

#### Scenario: A sheet's keys answer from its own landing

- **WHEN** a sheet whose frame carries key handlers opens by a pointer
  press and by the keyboard, and a payload focuses one of its own
  fields on its mount
- **THEN** focus rests on the frame one tick after the push, never on
  the layer's container, the keys answer from the open with no tap
  into the body and the document's scroll is unmoved (before this
  change the focus rested on the container one level above the frame
  and the arrows were dead until a tap into the body: measured on the
  report's Defects sheet and the registry's sheet), and the payload's
  own landing stands
