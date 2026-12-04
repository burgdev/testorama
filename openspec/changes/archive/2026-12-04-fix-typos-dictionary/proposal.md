# Proposal: fix-typos-dictionary

## Why

The coding agent's advisory typos runner (crate-ci `typos`, an
auxiliary of pi-lens) misreads the repo's DOMAIN WORDS and IDENTIFIERS
on every turn of every lane; the master marked thirty-six by exact line
in one hour and ruled, in the ledger (2026-12-04), the routed item
verbatim: "a `_typos.toml` at the repo root carrying the domain words
the auxiliary typos runner misreads (`optin`, `optins`: the plugin
opt-in; any other it names on the landed tree), so the advisory stops
re-emitting each turn." A one-task micro change (A13).

The lane's reading: the `typos` binary is not on the box. pi-lens 4.4.4
runs `typos-lsp` 0.1.56 with no arguments over the repo root and
injects its own default dictionary only while the repo has none. The
tracked tree reads 3251 findings today; the file the lanes hit hardest
(`internal/db/plugin_rules_test.go`) reads 45 through pi-lens.

## What changes

- `_typos.toml` at the root, carrying its law in the header: a term
  enters only when it names a product concept of Testorama, an
  identifier this repo declares or a third party spells as written, or is
  valid English the tokenizer misreads; a real misspelling is FIXED IN
  ITS FILE, never listed; a shape rule names a construct, never a word;
  an exclusion names a tree that is not this repo's prose.
- Four real misspellings fixed in their files, five lines (design,
  R-TD4).
- One delta, `ci-release`: the dictionary's law and its
  verification, ADDED (design, R-TD7).

## Impact

What the advisory prints on every lane (the engine's count over the
tree: 3251 before with no dictionary, 3219 as the advisory itself
printed it through pi-lens's injected default, 2 after, the two verbatim
records the design names); one config file and five comment-or-string
lines. No product behaviour.
