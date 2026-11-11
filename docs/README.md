# testorama docs (Zensical)

Toolchain is uv-managed (dev dependency, pinned in uv.lock): `uv add --dev zensical` already
done; just have `uv` installed. Preview: `just docs` (runs `uv run zensical serve -f
docs/zensical.toml`). Strict build gate: `just docs build`. Structure: seven
audience tabs: Get started / Guides / Send results / Self-hosting /
Developers / Reference / Changelog (placeholder pages carry a TODO marker
until their lane writes them). Code is embedded from
`examples/` via pymdownx snippets (section markers `--8<-- [start:id]`),
never retyped. The pre-redo `how-to/` and `tutorials/` pages are folded into the new tree (only `results-tree.md` remains, pending close-out)
as the fold source but are excluded from the site (exclude_docs) until the
fold lanes delete them. Note: uv symlink install mode is not supported by
zensical yet; if your uv config uses it, set link-mode = "copy" in
pyproject [tool.uv].
