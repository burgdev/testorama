# testorama docs (Zensical)

Toolchain is uv-managed (dev dependency, pinned in uv.lock): `uv add --dev zensical` already
done — just have `uv` installed. Preview: `just docs` (runs `uv run zensical serve -f
docs/zensical.toml`). Strict build gate: `just docs-build` (CI in the add-documentation-site
change). Structure per Diátaxis (docs/specs/13): tutorials / how-to / reference / explanation —
strictly separated. Note: uv symlink install mode is not supported by zensical yet — if your
uv config uses it, set link-mode = "copy" in pyproject [tool.uv].
