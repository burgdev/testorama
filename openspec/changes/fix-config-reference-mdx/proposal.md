# Fix: the generated config reference is not MDX

## Why

The compile oracle that the test strategy adds for the generated
reference pages (its task 7.2) is red at HEAD on one real defect, and
the defect is the user's to see. The generated config reference carries
bare placeholders on six lines: `<head>`, `{KEY}`, `<key>`,
`'<job>#<order>@<8hex>'` and `<= 0` in descriptions of the committed
config schema (`schemas/config.latest.json`), and a `defaults < ... <
DB overrides` clause in the generator's own intro
(`cmd/gendocs-cli/main.go`). The docs build stays green because the
page is included as a snippet and re-parsed as plain CommonMark, which
turns raw markup into text: measured against the site's own compiler,
`<key>` becomes an empty element and `{KEY}` a bare identifier. The
published reference shows blanks where a placeholder should be, and
nothing says so.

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

- The editor's post-edit Go hook runs a package's tests after an edit
  and then kills them, without the temp root set, leaving a build
  directory under `/tmp` each time (three of 93 MB in one lane). The
  hook belongs to the agent's tooling, not to this repository.
