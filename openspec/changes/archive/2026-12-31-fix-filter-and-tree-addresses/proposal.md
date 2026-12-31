# fix-filter-and-tree-addresses

SMALL (A20). One class: a reader asks for one address and another is
asked on their behalf. No route, response, storage, permission or control
changes. Base: `main` `a83726d4` (the brief named `05ae312c`, which is its
ancestor; `TorFilter.vue` moved in between, neither cured symbol did).

## 1. The filter field rewrites `name=="x"` so that it finds nothing

**Why.** The server reads `'x'` and `"x"` alike (`tokenize` in
`internal/query/rsql.go`: either quote, a backslash escapes the next
character). The field reads only `'x'` (`findOp` through `unquoteValue`,
`web/src/lib/rsql.ts`), so `"x"` stays in the chip as part of the value and
`toRsqlChains` writes it back as `name=='"x"'`: a search for the quote
marks. The list form is the same defect: `=in=` and `=out=` items keep
either quote and `chipToRsql` quotes them again.

**Cure.** `findOp` reads a value as the server does.

- **R1.** Quotes are syntax, never part of the value. A value that is
  exactly one quoted string (either quote) loses the quotes, and each
  backslash pair becomes its second character. Any other text is the value
  as typed (unchanged).
- **R2.** The field writes a value back in its one canonical form
  (`quoteValue`): bare when it can be, else single-quoted. So `name=="x"`
  is written `name==x`, as `name=='x'` already is, and `name=="a b"` is
  written `name=='a b'`. Keeping the typed quote form is rejected: the chip
  holds a value, not its spelling.
- **R3.** `=in=`/`=out=` items are split quote-aware and each read by R1.
  The chip holds a list as one comma-joined string, so an item with a
  comma, with edge spaces, or empty cannot be held: that term stays a raw
  token, written back verbatim. A bar with a word grammar (the report's `searchGrammar`, the registry's `defectsSearchGrammar`) keeps such a list term as typed too: it is explicit RSQL, never a word.

`unquoteValue` is left as it is: its callers outside the parser read
already-parsed values.

**Cells and mutants.**

| Cell | Red at base | Mutant that reds it |
|---|---|---|
| `rsql.spec.ts`: a double-quoted value is read and rewritten canonically | `name=='"x"'` | M1: `findOp` reads single values through `unquoteValue` again |
| `rsql.spec.ts`: quoted list items are read, not quoted twice | items quoted twice | M2: list items are not read |
| `rsql.spec.ts`: a list the chip cannot hold is kept verbatim | rewritten | M3: the comma, edge-space and empty guard is removed |
| `torFilter.spec.ts`: typing `name=="x"` and Enter emits `name==x` | emits `name=='"x"'` | M1 |
| journey `filter-and-tree-addresses`: the typed form lists the test case | zero rows | M1 |

The fix round's cells (the reading review's F1 and F2; red at `cb5d6381`,
the reviewed tip, green at the fix round's):

| Cell | Red at `cb5d6381` | Mutant that reds it |
|---|---|---|
| `reportFilterGroups.spec.ts`: a list the chip cannot hold is committed unchanged in the report's bar | the wire carries `name~='label.tag=in=("a,b",c)'` | M6: the report's `parsesAsRsql` drops `!isListTerm(t.raw)` |
| `defectsTitlePass.spec.ts`: the same in the registry's bar | `title~='label.tag=in=("a,b",c)'` | M7: the registry's `parsesAsRsql` drops `!isListTerm(t.raw)` |
| `rsql.spec.ts`: the cell above gains the bare empty item, the trailing comma and the empty list | `status=in=(failed,,broken)` is the chip `failed,broken` | M8: `readList` reads its items without `blanks` |

## 2. An open tree node asks for a node the filter dropped and gets a 404

**The standing contract** (the server's; no standing spec states it):
`ResultsTree` answers 404 `tree-node-not-found` for a node with no result
under the current filter, with the guidance to refetch the root. It stays.

**Why.** The refill in `load` (`ResultsTreeSidebar.vue`) asks for every
open and every loaded level at once, without looking at what the fresh
root still lists. Under Failures or Retry the dropped ones answer 404.

**Cure.**

- **R4.** The refill walks top-down from the fresh root: it asks for a
  level only when that group is open or loaded AND its parent's fresh
  answer lists it. Levels of one depth go in parallel.

Accepted cost: one round of requests per tree depth, where there was one
round in all. What the reader is left with is unchanged: the same groups
stay open and the same are forgotten (`retainLoadedState` already drops an
unlisted path).

**Cells and mutants.**

| Cell | Red at base | Mutant that reds it |
|---|---|---|
| `liveTreeMerge.spec.ts`: a filter move asks no dropped node, at either depth | asks `g:Api` and `g:Web/g:Auth` | M4: every wanted path is asked at once |
| `liveTreeMerge.spec.ts`: a nested level the filter keeps is still refilled | green (the control) | M5: the walk stops after the root's children |
| journey `filter-and-tree-addresses`: Failures on an open tree asks no 404 | 404 on `results/tree?node=` | M4 |

## Evidence

Item 1 changes what a reader sees (A18): the journey cell shoots the list
on arrival, before it asserts, on the base and on the tip. Item 2 removes
failed requests and leaves the settled screen as it was (A18's transient
exemption); its cell asserts them gone.

## Not in this change

A value holding a comma inside a list the picker builds, an unterminated
quote typed into the field, and the hidden run's tree read.
