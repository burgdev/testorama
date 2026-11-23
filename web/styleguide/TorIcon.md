# TorIcon

The one glyph source — every icon in the app renders through this
component (lucide + the Allure icon registry behind one name space).

## When to use it

Anywhere an icon renders. There is no other spelling.

## When NOT to use it

Status glyphs that ARE data (the status chips' square icon boxes ride
their own fixed-size slots inside `TorStatusCount`); a pure CSS shape
(a caret, a rule) is CSS, not a glyph.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `name` | `string` | required | the registry name (`play`, `alert`, `trash`…) |
| `size` | `number` | `16` | the square box (px) |

## The contract

- One registry, one sizing law — icons never scale by font.
- Decorative by default (`aria-hidden`); the accessible name is the
  surrounding control's job.
