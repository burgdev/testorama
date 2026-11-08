// Command ai-verdict is the AI-verdict ingest contract's format doc in
// executable form (openspec: add-analytics-foundations, section 1).
//
// THE CONTRACT (see README.md): a result MAY carry
//
//	"aiVerdict": {"verdict": "<free text>", "nextAction": "<optional text>"}
//
// supplied by EXTERNAL AI tooling — a runner-side script, a CI job that
// triages between retries, or a plugin like this one. Testorama stores
// the payload verbatim on the result (one column, optional, bounded to
// 4 KiB); it never interprets, scores, or ACTS on it — and it never runs
// anything. This plugin demonstrates the least-invasive supplier: the CI
// wrapper cannot fork the test adapter, so it appends a PARAMETER named
// aiVerdict to each result JSON; this transform promotes that parameter
// into the aiVerdict field and drops the marker parameter (parameters
// are user data — the promoted copy must not double-count in facets).
//
// Wire protocol: the documented stdio JSON-RPC 2.0 plugin protocol
// (docs/explanation/plugins.md) — stdlib only, no Testorama imports.
// Results round-trip as generic maps so the plugin never drifts from
// the evolving result shape.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var (
	id      = "testorama.ai-verdict"
	name    = "AI verdict ingest"
	version = "1.0.0"
	apiMax  = "1.0.0"
	caps    = []string{"transform"}
)

// aiVerdictMax mirrors the host-side payload bound (model.AIVerdictMaxLen):
// a verdict is a sentence or two, not an essay.
const aiVerdictMax = 4096

func main() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 256<<10), 64<<10)
	out := bufio.NewWriter(os.Stdout)
	for in.Scan() {
		line := strings.TrimSpace(in.Text())
		if line == "" {
			continue
		}
		var req struct {
			JSONRPC string          `json:"jsonrpc"`
			ID      *int64          `json:"id"`
			Method  string          `json:"method"`
			Params  json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			fmt.Fprintf(os.Stderr, "ai-verdict: unreadable request: %v\n", err)
			continue
		}
		if req.ID == nil {
			if req.Method == "shutdown" {
				_ = out.Flush()
				return
			}
			continue
		}
		var (
			result any
			err    error
		)
		switch req.Method {
		case "initialize":
			var p struct {
				API string `json:"api"`
			}
			_ = json.Unmarshal(req.Params, &p)
			api := p.API
			if api == "" || api > apiMax {
				api = apiMax
			}
			result = map[string]any{
				"plugin":       map[string]any{"id": id, "name": name, "version": version},
				"api":          api,
				"capabilities": caps,
			}
		case "health.check":
			result = map[string]any{"ok": true}
		case "transform.apply":
			result, err = transformApply(req.Params)
		default:
			err = fmt.Errorf("unknown method %q", req.Method)
		}
		if err != nil {
			writeErr(out, *req.ID, err)
			continue
		}
		_ = writeResult(out, *req.ID, result)
	}
}

// transformApply promotes aiVerdict parameters into the contract field.
// Contract rules honored here: same result count, same order, identities
// untouched; a malformed marker is skipped (recorded to stderr), never
// fatal — an optional column must not fail the batch.
func transformApply(params json.RawMessage) (any, error) {
	var p struct {
		Results []map[string]any `json:"results"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, fmt.Errorf("transform params: %w", err)
	}
	for i, r := range p.Results {
		raw, ok := takeMarker(r)
		if !ok {
			continue
		}
		if len(raw) > aiVerdictMax {
			fmt.Fprintf(os.Stderr, "ai-verdict: result %d payload exceeds %d bytes — skipped\n", i, aiVerdictMax)
			continue
		}
		var probe map[string]any
		if err := json.Unmarshal(raw, &probe); err != nil {
			fmt.Fprintf(os.Stderr, "ai-verdict: result %d payload is not the {verdict,nextAction} object — skipped\n", i)
			continue
		}
		if v, ok := probe["verdict"].(string); !ok || strings.TrimSpace(v) == "" {
			fmt.Fprintf(os.Stderr, "ai-verdict: result %d payload lacks a non-empty \"verdict\" — skipped\n", i)
			continue
		}
		r["aiVerdict"] = json.RawMessage(raw)
	}
	return map[string]any{"results": p.Results}, nil
}

// takeMarker finds and REMOVES the aiVerdict parameter, answering its raw
// payload. Parameters look like [{"name": "...", "value": "..."}].
func takeMarker(r map[string]any) (json.RawMessage, bool) {
	params, ok := r["parameters"].([]any)
	if !ok {
		return nil, false
	}
	for i, pm := range params {
		p, ok := pm.(map[string]any)
		if !ok {
			continue
		}
		if n, _ := p["name"].(string); n != "aiVerdict" {
			continue
		}
		v, _ := p["value"].(string)
		r["parameters"] = append(params[:i:i], params[i+1:]...)
		if strings.TrimSpace(v) == "" {
			return nil, false // present but empty: nothing to promote
		}
		return json.RawMessage(v), true
	}
	return nil, false
}

func writeResult(out *bufio.Writer, id int64, result any) error {
	return write(out, map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
}

func writeErr(out *bufio.Writer, id int64, err error) {
	_ = write(out, map[string]any{
		"jsonrpc": "2.0", "id": id,
		"error": map[string]any{"code": -32001, "message": err.Error()},
	})
}

func write(out *bufio.Writer, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := out.Write(append(b, '\n')); err != nil {
		return err
	}
	return out.Flush()
}
