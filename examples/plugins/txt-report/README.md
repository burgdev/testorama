# txt-report — the non-Go example plugin

A complete `provider:results.format` plugin in **pure Python stdlib**
(~150 lines): the language-independence proof for Testorama's plugin
wire (openspec: add-plugin-platform). It converts directories of
trivial `.txt` reports — one result per line, `pass|fail|skip <name>` —
into the native allure-results layout in the host-created scratch dir.

- `txt-report.py` — the plugin (run by the `txt-report` wrapper; needs
  `python3` on PATH)
- `plugin.yaml` — the manifest
- `compat_py_test.go` — the compat gate's non-Go participant: drives
  the plugin with BOTH a 1.0.0-shaped initialize frame (exact-echo law)
  and the current 1.1.0 frame (apiRange negotiation + format.* methods)

See [Write a plugin](/developers/write-a-plugin/) for the authoring guide
and the [generated protocol reference](/reference/plugin-protocol) for
every method's shapes.
