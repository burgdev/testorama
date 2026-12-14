# Fix: the generated config reference is not MDX

## Why

The compile oracle that the test strategy adds for the generated
reference pages (its task 7.2) is red at HEAD on one real defect, and
the defect is the user's to see. The generated config reference carries
bare placeholders on six lines: `<head>`, `{KEY}`, `<key>`,
`'<job>#<order>@<8hex>'` and `<= 0` in descriptions of the committed
config schema (`schemas/config.latest.json`), and a `defaults < ... <
DB overrides` clause in the generator's own intro
(`cmd/gendocs-cli/main.go`). The page is not MDX, which is the law
the oracle judges. What the live site shows is milder, and still
wrong (measured through the site's own pipeline): the include
re-parses the page as plain CommonMark and turns raw markup into
text, and its sanitize nests a paragraph inside a paragraph around
each tag-shaped placeholder, so `<head>`, `<key>`, `<job>` and
`<order>` each break into a paragraph of their own, mid-sentence;
`{KEY}` and `<= 0` render as text. Compiled directly as MDX, as the
oracle does, `<key>` is an empty element and `{KEY}` a bare identifier.

This is the defect the oracle exists to find, found on its first day.
The test strategy's change cannot fix it: product files are read-only
there, and the generator is a product tool. This change fixes it, and
the oracle lands with the fix, because alone it would turn the gate
red.

## What changes

1. THE GENERATOR ESCAPES MDX MARKERS. When it renders a description, a
   type or its own prose, the generator backslash-escapes `<`, `{` and
   `}` outside code spans, so the page shows them as the text they
   are. Code spans are left alone. The schema file is not edited: its
   descriptions are prose, and the rendering is where prose becomes
   MDX.
2. THE INTRO IS REWORDED so that it reads as a sentence and carries no
   markers of its own.
3. THE COMPILE ORACLE of the test strategy's task 7.2 lands in the same
   commit: the scanner that refuses a bare marker outside a code span,
   a fence or a comment, always; and the docs site's own `@mdx-js/mdx`
   with the loader's plugins when the toolchain is installed, skipping
   with its message where it is not. Both judge what the generator
   emits now, into a directory the test owns.

No tracked page changes: the generated pages are staged under a
gitignored directory and embedded at build time.

## Capabilities

### Modified capabilities

- `docs`: one requirement is added, the page's placeholders as text.
  The requirement "A generated reference page compiles as MDX" is
  added by `add-test-strategy`; this change makes the config reference
  satisfy it.

## Impact

- `cmd/gendocs-cli/main.go` (the generator's rendering), its tests.
- No migration, no API change, no change to the server binary.

## Follow-ups to ledger

- THE PUBLISHED CONFIG REFERENCE HAS NO TABLES (the larger defect,
  the docs site's). The site's snippet include
  (`docs-site/remark/snippets.mjs`, about line 146) re-parses every
  included Markdown page with the bare parser and no tables extension,
  so each table arrives as a paragraph of literal pipe characters.
  Measured on 2026-11-28 through the site's own MDX pipeline in memory
  (the tables extension, the comment plugin, the include, on
  `docs-site/docs/reference/config.md`): zero table nodes and fourteen
  paragraphs of pipe-table text, the first beginning
  `| Key | Env var | Type | Default | Description |`. Not this
  change's zone: it needs its own change or an owner ruling, and a
  built site to confirm on (`just docs build`).
- The editor's post-edit Go hook runs a package's tests after an edit
  and then kills them, without the temp root set, leaving a build
  directory under `/tmp` each time (three of 93 MB in one lane). The
  hook belongs to the agent's tooling, not to this repository.
