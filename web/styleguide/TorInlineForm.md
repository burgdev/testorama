# TorInlineForm

The one inline-form well — the "add a rule" grammar (notification
subscribe, milestone sources, requirements sources). Born from the
audit's improvement I3: those forms carried verbatim-duplicated
`.form/.f/.in/em` styles AND the muted-on-fill + opacity-hint contrast
debt (S-C3 #11); one primitive closes it at the root.

## When to use it

Any compact create/edit form that sits inline in a section (no modal,
no card of its own): subscribe rules, source rules, small settings
rows. The form is a WELL — a container — so it takes the surface ramp,
never a control fill.

## When NOT to use it

Full-page forms and dialogs keep their own layout (the well is for
inline rows); a single lonely field needs no well at all.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `title` | `string` | — | the well's leading line ("Add a rule") |

Slots: `default` (the fields), `actions` (the submit row). Emits
`submit` (the form's own submit — Enter in a text field).

The field contract rides the `tor-iff-*` classes the consumer writes
in its slot markup:

- `label.tor-iff-field` — one field: `<span>` label (may carry an
  `<em>` hint) + the control.
- `.tor-iff-in` — a raw input/select fill: the CONTROL fill, the same
  `--color-control-bg` Naive's components paint (one grammar for every
  field of the same kind — the two-looks bug cannot return).

## The contract

- The well sits on `--color-bg-raised` with the 1px dashed
  `--color-border-default` (a container uses the surface ramp).
- Labels are secondary 500; hints secondary 400 — quieter text is a
  token step, NEVER opacity (L22) and never muted on the well (L21).
- Fields share one control fill; the border marks text entry.
- The actions row spans the grid's full width, right-aligned.

## Do / don't

- **Do**: keep your testids on your slot markup — the well is
  transparent to tests.
- **Don't**: paint the well with `--color-control-bg` or re-add a
  local `.form` block — the duplication was the bug.
