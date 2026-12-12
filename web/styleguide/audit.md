# The audit: the standing suite and its tiers

The frontend audit (openspec `add-frontend-audit`) is the standing
look-and-feel regression hunt: a full-matrix sweep (every route ×
390/820/1440 × both themes × both roles × every dropdown, dialog and
sheet open — `just audit-frontend`, ON DEMAND, never a gate), a review
loop over its measurements and screenshots, and this suite that pins
what the fixes landed. The recipe, the run-directory layout, the
manifest schema and the FINDINGS/RULINGS grammar are documented on the
docs site (developers/frontend-audit) and in the
`scripts/screenshot-sweep.mjs` header; this chapter is the suite's
law.

## The three tiers

| Tier | What pins | Where it runs |
| --- | --- | --- |
| Unit (vitest) | the SOURCE side: the landed laws as source scans (the house `designSystemLaw` pattern) — `auditFixCluster1.spec.ts`, `auditFixCluster2.spec.ts` + the extended named specs (badgesAndNav, dashboardCrumb, mobileReportCompact, statusCountsRung, statusContrast…) | `just check` (the lane gate, `_web-vitest`) |
| Journey (Playwright) | the MEASURED side: a real browser at the widths where the class was found — `journey/audit-cells.e2e.ts` (the switcher's width floor, the pills never drop at the compact rung, the dark contrast pair, the overflow-uniformity cells, the panels' width grammars) | `just journey` (the journey tier) |
| Axe (visual tier) | the sweep's worst contrast surfaces, standing scans — the audit cells in `visual/a11y.vis.ts` (the vendored viewer, the matrix durations, the settings badges) | `just visual` |

**The axe cells gate LIGHT-theme cells** — the theme their findings
were measured on; the dark pairs ride the key-pages scans and the unit
contrast pins. One theme per audit cell keeps the visual tier's wall
clock in budget (the spec's ruling).

## The budgets

- **The +30s law**: the audit's unit specs add at most **+30 seconds**
  to the lane gate (`just check`) over the pre-audit gate. The tier
  stays honest by pinning source scans and small fixtures, never
  browser work — measured layout belongs to the journey tier.
- The journey cells' one-time fixture seed costs ~30s once
  (idempotent afterwards); the axe cells are light-only (above).
- The sweep itself has NO budget duty — it is not a gate; its cost is
  the auditor's choice (`--quick` for the dev loop).

## THE PIN-ONLY-LANDED-FIXES LAW

The standing suite pins **only what a fix change has landed** — never
a known-failing class. A spec that reds the gate on seed day is a bug
in the suite, not coverage. A found-but-unfixed class rides the
fix-candidates worklist (the change's `fix-candidates.md`, one S-C id
per cluster) and the visual tier's known lists; when its fix change
lands, that change extends the pinning specs and deletes the matching
known entries. Nothing is ever side-fixed from the audit lane.

## The audit's laws (L21–L23)

The audit's second cluster added three laws to the design-system
ratchet (`web/tests/designLaw/laws.ts`):

- **L21 — the muted-on-fill law (R0-a)**: `--color-text-muted` is
  licensed only on the four-step surface ramp (canvas, primary,
  raised, overlay). Text on any fill — `--color-control-bg*`,
  `-accent-bg-subtle`, `-nav-item-bg-active`, status `-bg-subtle` —
  steps up to `--color-text-secondary`. Quietness on a fill comes
  from weight and size, never from muted.
- **L22 — the text-opacity ban (R0-b)**: no `opacity < 1` on text to
  make it quieter — a lower token is the move. Opacity stays legal for
  disabled states (WCAG-exempt) and motion.
- **L23 — the var() hex-fallback ban**: no `var(--token, #hex)`
  outside `styles/` — a fallback hex hides an unbound token (the
  S-C3 #7 class: a raw `#c0392b` rendering in both themes because the
  token never existed).

**The L21 waiver is the custom-surface licence**: a new scoped style
block or scoped class outside `ui/` and the tokens, or a new `.vue`
file outside `ui/` shadowing a primitive, fails the ratchet unless
the file carries a recorded `design-law-ok L21: <why>`. A waiver is a
ruling: it also updates the closeout test's pinned waiver list, and
the count is exact in both directions (a waiver that stops matching
fails, a match without a waiver fails). The law files stay owned by
ONE lane at a time.

**The cluster-2 debt is closed** (fix-web-followups): L21/L22 run
corpus-wide (the law is the law), and every known list is empty, with
no allowance and no new waiver. The record that once listed the
out-of-zone debt on the slices' known files is gone with its exactness
test: its sixteen real rules (thirteen entries) were fixed where they
stand (muted text on a fill steps to `--color-text-secondary`), and its
four misreads resolved by the true spelling (`.crc-segbtn.na:disabled`,
a disabled state) or by one narrow grammar line (G1: a state fill on
the muted rule's own element that paints its own colour; G2: a
pseudo-element whose content has no letter and no digit draws a glyph)
— each with its fixture pair in `designSystemLaw.fixtures.spec.ts`.

**The template arm reads what a binding states**
(fix-l21-scanner-class-fills): L21's template arm takes an element's
classes as its static `class` tokens UNION the tokens its `:class` /
`v-bind:class` binding states literally — an object literal's keys
(bare, quoted or shorthand) and the plain string literals standing as a
value (an array's elements, a conditional's branches, a
concatenation's operands). A fill is a fill at rest per comma part of
its rule (`.row:hover, .row.on` keeps `.row.on`). A muted word under an
ANCESTOR's fill is exempt when the file steps it up on that fill:
the muted rule is classes alone, and for every part of it the file holds
a rule at rest, painting a colour of its own, on exactly two class-only
compounds — the fill's, then the word's — counting more classes, with no
contender (another muted rule at least as specific on the filled site)
and no muted rule carrying an id; the exemption needs every placement.
The reader names a violation at the file's own line (a style comment is
blanked, never cut; a `.vue`'s `<style>` sections are read alone) and
reads the waiver there. **The limit that stays**: a binding whose tokens
are computed in script (a name, a member or call chain, a computed key,
an interpolating template literal) states nothing, and so does a
literal inside an object's value. A site the arm cannot read is
remedied in the file (respell) or by a new grammar line (a spec
change) — never a list, never a waiver.

**The cross-file arm (G7) and the muted rule's per-part key**
(fix-contrast-gate-mechanics): L21's template arm matches a class-only
muted rule PER COMMA PART — the words-bearing elements carrying every
class of that part's last compound, with ancestors carrying its earlier
compounds in order — and checks G1 (as it stands: the part's last
compound's first class plus one more, painting its own colour) or G5
against the part that found each placement alone (never the last part's
first class alone, never every part at once); a rule with a non-class-only
part keeps the landed first-class key. Beside the per-file arm, **G7**
reads a mounted component's own muted root rule under its host's fills
at rest: the mount resolves by the parent's own import (default or named;
PascalCase and kebab-case share one key), the child's root classes are
the static classes shared by every root branch (first top-level element
plus its `v-else-if`/`v-else` chain; a branch's root traverses only
built-in wrappers or component mounts, never a plain element), and a
muted root rule (class-only compounds of root classes, not waived, not
disabled, declaring no `background` of its own, borne by a root branch
with words) is read under the mount's at-rest placements and withdrawn by
G1 on the mount or G5 per comma part in the parent's file (with no parent
contender, no parent muted id, and no other muted rule on the child's
root or branch classes carrying at least as many classes as the step-up's
two compounds). Violations name the parent's file and the mount's line.
**The limits that stay** (pinned as choices): G7 reads one hop (never a
grandparent's fill), fills at rest alone (never hover-only fills), and
does not read branch-class-only rules, descendant rules, icon-only roots,
rules declaring their own `background`, root branches sharing no class,
or a classless plain root's descendant; G1 keeps its standing first-class
reading on a two-class muted part.

**The narrowed own-background exemption (7a)**
(fix-compare-shell-contrast): in L21's per-file arms (arm 2
compound-descendant and arm 3 template), a muted block's own `background`
or `background-color` (the last such declaration in the block, ending on
`;` or the block's close) withdraws an ancestor fill placement ONLY when
its value paints a surface (`var(--color-bg-…)` or an opaque 3-/6-digit
hex or non-keyword named CSS colour). `none`, `transparent`, CSS keywords
(`inherit`, `initial`, `unset`, `revert`, `revert-layer`, `currentcolor`),
4-/8-digit alpha hexes, functions (`linear-gradient()`, `color-mix()`,
`rgb()`, `oklch()`), multi-token shorthands and non-surface tokens keep
the ancestor placement (withdrawn only by G5). Any own `background` or
`background-color` keeps withdrawing same-element placements in arm 3
without hiding a companion ancestor placement (same-element specificity
order and G7's child-root own-background check stay pinned limits).

## Reading a run

The artifacts are evidence, committed policy for review rounds:
`.review/screens/<run>/` holds `manifest.json` (per-cell DOM
measurements — `axeSkipped` is data, never a clean result),
`inventory.json`, and `FINDINGS.md` (structured findings; law ids cite
the canonical registry, `-adjacent` = a DESIGN.md prose rule with its
nearest law). Rulings land in the run's `RULINGS.md` — finding id,
keep/change/defer, the why, the DESIGN.md/PRODUCT.md basis; rulings
that move product truth (behavior, information architecture,
vocabulary) escalate to the owner.
