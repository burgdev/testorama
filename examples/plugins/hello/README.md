# hello — reference plugin

A dependency-free reference implementation of the Testorama plugin wire
protocol (stdio JSON-RPC 2.0, newline-delimited). Read
[`main.go`](main.go) top-to-bottom: it is the protocol documentation in
executable form. The walkthrough is
[docs/developers/write-a-plugin.md](../../../docs/developers/write-a-plugin.md);
the full protocol reference is
[docs/reference/plugins.md](../../../docs/reference/plugins.md).

## Try it

```sh
cd examples/plugins/hello
go build -o hello .

# speak the protocol by hand:
./hello <<'EOF'
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"host":{"name":"testorama","version":"dev"},"api":"1.0.0","capabilities":["hook:results.transform"]}}
{"jsonrpc":"2.0","id":2,"method":"health.check","params":{}}
{"jsonrpc":"2.0","method":"shutdown","params":{}}
EOF
```

## Install as a plugin

Copy this directory — with the built `hello` binary next to
`plugin.yaml` — into the plugins dir configured in `plugins.yaml`
(the entrypoint itself must be a real file, not a symlink: the host
refuses symlinked entrypoints at load):

```yaml
enabled: true
dir: /var/lib/testorama/plugins
```

The host discovers every subdirectory containing a `plugin.yaml`, starts
the entrypoint as a subprocess with a clean environment, performs the
`initialize` handshake, and calls the hooks the manifest declares.
