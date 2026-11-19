// Command hello is Testorama's reference plugin. It implements the documented stdio
// JSON-RPC wire protocol (docs/developers/write-a-plugin.md) using ONLY the Go
// standard library — no Testorama imports — so it doubles as a template
// for plugins in any language: read a JSON-RPC line from stdin, dispatch
// on the method, write a JSON-RPC line to stdout.
//
// Build & install as a plugin:
//
//	cd examples/plugins/hello && go build -o hello .
//	# then point plugins.yaml `dir:` at a directory containing this one
//
// Behavior:
//   - transform.apply          adds the label plugin=testorama.hello
//   - importFormats.list       registers the "hello.fmt" import format
//   - issueTemplate.prefill    suggests a title/body
//   - requestEvent.handle      suggests a triage label
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// identity mirrors plugin.yaml — the handshake result must agree with
// the manifest or the host refuses the plugin.
var (
	id      = "testorama.hello"
	name    = "Hello plugin"
	version = "1.1.0"
	// The highest plugin API this plugin implements; initialize clamps
	// it to what the host proposed (the version rule: answer the version
	// you WILL speak, within both ranges).
	apiMax = "1.1.0"
	caps   = []string{"hook:results.transform", "provider:results.format", "provider:defects.template", "hook:requests.gate"}
)

func main() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 256<<10), 64<<20) // wire cap: 64 MiB lines
	out := bufio.NewWriter(os.Stdout)
	for in.Scan() {
		line := strings.TrimSpace(in.Text())
		if line == "" {
			continue
		}
		var req struct {
			JSONRPC string          `json:"jsonrpc"`
			ID      *int64          `json:"id"` // nil ⇒ notification
			Method  string          `json:"method"`
			Params  json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			fmt.Fprintf(os.Stderr, "hello: unreadable request: %v\n", err)
			continue
		}
		// Notifications carry no id and get no reply.
		if req.ID == nil {
			if req.Method == "shutdown" {
				_ = out.Flush()
				return // exit 0, promptly
			}
			continue
		}
		// Extract the host's proposed api for the version negotiation.
		var init struct {
			API string `json:"api"`
		}
		if req.Method == "initialize" {
			_ = json.Unmarshal(req.Params, &init)
		}
		result, err := handle(req.Method, req.Params, init.API)
		if err != nil {
			write(out, frame{
				ID:    *req.ID,
				Error: &rpcError{Code: -32001, Message: err.Error()},
			})
		} else {
			write(out, frame{ID: *req.ID, Result: result})
		}
		_ = out.Flush()
	}
}

// handle dispatches one request. Errors become JSON-RPC error responses;
// the fail policy for transform errors lives in the manifest, not here.
func handle(method string, params json.RawMessage, hostAPI string) (any, error) {
	switch method {
	case "initialize":
		// The version rule (1.1.0): answer the highest version we
		// implement within the host's proposal (a 1.0.0 host gets the
		// 1.0.0 exact echo; apiRange-aware hosts get 1.1.0).
		// --8<-- [start:version-rule]
		api := "1.0.0"
		if hostAPI != "" && hostAPI >= "1.1.0" {
			api = apiMax
		}
		return map[string]any{
			"plugin":       map[string]any{"id": id, "name": name, "version": version},
			"api":          api,
			"capabilities": caps,
		}, nil
		// --8<-- [end:version-rule]

	case "initialized": // notification in practice; tolerate as request
		return map[string]any{}, nil

	case "health.check":
		return map[string]any{"status": "ok"}, nil

	case "transform.apply":
		// --8<-- [start:transform]
		var p struct {
			Results []map[string]any `json:"results"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("transform.apply: bad params: %w", err)
		}
		for _, r := range p.Results {
			labels, _ := r["labels"].([]any)
			r["labels"] = append(labels, map[string]any{
				"name": "plugin", "value": id,
			})
		}
		// Return the FULL batch (same length) — the host enforces this.
		return map[string]any{"results": p.Results}, nil
		// --8<-- [end:transform]

	case "importFormats.list":
		// Deprecated since 1.1.0 (served for 1.0.x hosts one cycle).
		return map[string]any{
			"formats": []map[string]any{
				{"id": "hello.fmt", "name": "Hello example format"},
			},
		}, nil

	case "format.describe":
		// The 1.1.0 registration surface (replaces importFormats.list).
		return map[string]any{
			"formats": []map[string]any{
				{"id": "hello.fmt", "name": "Hello example format", "priority": 10, "hints": []string{"example"}},
			},
		}, nil

	case "issueTemplate.prefill":
		var p struct {
			Project string          `json:"project"`
			Result  json.RawMessage `json:"result"`
		}
		_ = json.Unmarshal(params, &p)
		caseName := "test-case"
		if len(p.Result) > 0 {
			var r struct {
				FullName string `json:"fullName"`
			}
			_ = json.Unmarshal(p.Result, &r)
			if r.FullName != "" {
				caseName = r.FullName
			}
		}
		return map[string]any{
			"title":  "[" + p.Project + "] " + caseName,
			"body":   "Prefilled by the hello reference plugin.",
			"labels": []string{"hello-plugin"},
		}, nil

	case "requestEvent.handle":
		return map[string]any{
			"action": "suggest",
			"mutations": []map[string]any{
				{"op": "label.add", "path": "labels", "value": "hello-plugin"},
			},
			"reason": "hello reference plugin suggestion",
		}, nil

	default:
		return nil, fmt.Errorf("method not found: %s", method)
	}
}

// --- wire plumbing -----------------------------------------------------------

type frame struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      int64     `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func write(out *bufio.Writer, f frame) {
	f.JSONRPC = "2.0"
	raw, _ := json.Marshal(f)
	_, _ = out.Write(append(raw, '\n'))
}
