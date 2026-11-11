# testorama docs (Zensical)

Toolchain is uv-managed (dev dependency, pinned in uv.lock): `uv add --dev zensical` already
done; toolchain is uv-managed (dev dependency, pinned in uv.lock): `uv add --dev zensical` already
done; just have `uv` installed. Preview: `just docs` (runs `uv run zensical serve -f
docs/zensical.toml`). Strict build gate: `just docs build`. Structure: seven
audience tabs: Get started / Guides / Send results / Self-hosting /
Developers / Reference / Changelog. Code is embedded from
`examples/` via pymdownx snippets (section markers `--8<-- [start:id]`),
never retyped; the `?dims=` report-dataset grammar lives in the generated
`reference/api` index. Note: uv symlink install mode is not supported by
zensical yet; if your uv config uses it, set link-mode = "copy" in
pyproject [tool.uv].
