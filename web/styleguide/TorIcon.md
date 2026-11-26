# TorIcon

The one icon path — every glyph in the app renders through this
component: two sources behind one registry (Allure's icon set and
Lucide).

> One path (TorIcon), one stroke (1.5px non-scaling, full opacity;
> muted is a color token), one ladder (12/14/16/20/24), one glyph per
> concept; Allure wins where it has the concept and the surface is
> report-shaped or the concept is Allure's; Lucide carries the rest; a
> pair is one source unless measured equal (chevron-left, recorded).

The laws, the rulings and the per-concept source table live in
`DESIGN.md` §Iconography; the full registry is rendered — at every
rung, source-tagged, in both themes — by this component's `/_styleguide`
section (it reads the registry from `TorIcon.vue`'s own source, so it
cannot drift).

## When to use it

Anywhere an icon renders. There is no other spelling: never a direct
`allureIcons.*` id, never a `lucide-vue-next` import, never a raw
`SvgIcon` island, never a raw icon-id string — design-system law **L24**
fails the file that carries one.

## When NOT to use it

- An Allure COMPONENT that takes an icon id (`IconButton`, `ArrowButton`)
  keeps its own `icon` prop — but the id comes from the registry:
  `torAllureId('download')`, never a literal id (L24), and only for a
  name on the Allure side (L25 fails a Lucide-side name at the site).
- Status glyphs that ARE data (the status chips' square icon boxes ride
  their own fixed-size slots inside `TorStatusCount`); a pure CSS shape
  (a caret, a rule) is CSS, not a glyph.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `name` | `string` | required | the registry name (`play`, `alert`, `trash`…). An unresolved name renders the missing-glyph sentinel `•`; L25 fails an unresolved literal at the gate — that sentinel is how `maximize` drew a dot in two compare headers while every gate was green |
| `size` | `12 \| 14 \| 16 \| 20 \| 24` | `16` | the ladder rung. Typed to the union: an off-ladder size does not compile. The glyph is sized through its token, so one rung moves every glyph on it |

| Export | Meaning |
|---|---|
| `torAllureId(name)` | the Allure icon id behind an Allure-side registry name — for Allure's own components that take an icon id. `''` for a Lucide-side or unknown name |
| `TorIconSize` | the ladder union |

## The ladder

| Rung | Token | Size | For |
|---|---|---|---|
| xs | `--tor-icon-xs` | 12px | inline beside 12px text · chips · tab strips · tree markers · expand carets |
| s | `--tor-icon-s` | 14px | table rows · sort headers · toolbar buttons · menu items |
| m | `--tor-icon-m` | 16px | controls · section headers — the default |
| l | `--tor-icon-l` | 20px | the rail · prominent actions |
| xl | `--tor-icon-xl` | 24px | empty states only |

## The contract

- One registry, two sources, one path — icons come from `TorIcon.vue`
  and nowhere else (L24); every literal name resolves (L25).
- One stroke — every line glyph draws 1.5px non-scaling at full
  opacity. Allure's set is not uniform by birth; the component's scoped
  rule normalizes it (the five filled marks — `grip`, `defect-closed`,
  `defect-invalid`, `github`, `gitlab` — are exempt by name). A muted
  look is a color token (`--color-icon-muted`), never an SVG property.
- One glyph per concept — `download` is Allure's cloud; `eye`/`eye-off`
  is one Lucide pair (report surfaces keep Allure's eye as
  `report-eye`); a case revision is `history`, not `refresh`.
- One ladder — icons never scale by font; the rung is a token.
- Decorative by default (`aria-hidden`); the accessible name is the
  surrounding control's job.
