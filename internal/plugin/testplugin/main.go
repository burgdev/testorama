// Command testplugin is the test double for internal/plugin's host tests
// (openspec: add-plugin-system, slice 1). It speaks the documented wire
// protocol (docs/explanation/plugins.md) and deliberately misbehaves on
// demand so the host's failure paths are exercisable end-to-end:
//
//	TESTPLUGIN_MODE=ok       correct protocol (default)
//	TESTPLUGIN_MODE=wrongapi initialize result claims api 2.0.0 (refused)
//	TESTPLUGIN_MODE=crash    handshake ok; exits 1 after each successful
//	                         transform.apply (post-success crash)
//	TESTPLUGIN_MODE=hang     handshake ok, never answers calls (timeouts)
//	TESTPLUGIN_MODE=stallreads handshake + registration ok, then NEVER reads
//	                         stdin again — alive but deaf; the OS pipe fills and
//	                         host writes must respect their call budgets
//	TESTPLUGIN_MODE=spawnchild spawns a long-lived child of itself at
//	                         initialize and exits 0 on shutdown WITHOUT
//	                         killing it (process-group kill test); the
//	                         child pid lands on stderr as
//	                         "TESTPLUGIN-CHILD-PID <n>"
//	TESTPLUGIN_MODE=childsleep internal: the spawned child; sleeps forever,
//	                         reachable only by a group kill
//	TESTPLUGIN_MODE=log      emits a plugin→host "log" notification
//	                         (level warn) right after initialize
//	TESTPLUGIN_MODE=garbage  handshake ok, then writes non-JSON to stdout
//	TESTPLUGIN_MODE=exit     exits 3 before any handshake
//	TESTPLUGIN_MODE=envdump  like ok; health.check detail dumps its env
//	TESTPLUGIN_LABEL=v       the label transform.apply adds
//
// See examples/plugins/hello for the human-facing reference plugin.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"
)

func main() {
	mode := os.Getenv("TESTPLUGIN_MODE")
	id := os.Getenv("TESTORAMA_PLUGIN_ID")
	label := os.Getenv("TESTPLUGIN_LABEL")
	if label == "" {
		label = "testplugin"
	}
	eventLog := os.Getenv("TESTPLUGIN_EVENTLOG")
	refuseEvents := os.Getenv("TESTPLUGIN_REFUSE") == "1"
	if mode == "exit" {
		os.Exit(3)
	}
	if mode == "childsleep" {
		for {
			time.Sleep(time.Hour) // only a process-group kill reaches us
		}
	}
	caps := []string{"transform", "import-format", "issue-template", "request-event"}
	if os.Getenv("TESTPLUGIN_EVENTS") == "1" {
		caps = append(caps, "events")
	}
	api := "1.0.0"
	if mode == "wrongapi" {
		api = "2.0.0"
	}
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 256<<10), 64<<20)
	out := bufio.NewWriter(os.Stdout)
	handshaken := false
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
			fmt.Fprintln(os.Stderr, "testplugin: unreadable line:", err)
			continue
		}
		if req.Method == "" || req.ID == nil {
			if req.Method == "shutdown" {
				_ = out.Flush()
				os.Exit(0)
			}
			continue // other notifications ignored
		}
		switch req.Method {
		case "initialize":
			respond(out, req.ID, map[string]any{
				"plugin":       map[string]any{"id": id, "name": "Testplugin", "version": "1.0.0"},
				"api":          api,
				"capabilities": caps,
			})
			_ = out.Flush()
			handshaken = true
			switch mode {
			case "log":
				write(out, map[string]any{"jsonrpc": "2.0", "method": "log",
					"params": map[string]any{"level": "warn", "message": "hello from testplugin"}})
				_ = out.Flush()
			case "spawnchild":
				if exe, err := os.Executable(); err == nil {
					c := exec.Command(exe) // no PATH needed: absolute path
					c.Env = []string{"TESTPLUGIN_MODE=childsleep"}
					if err := c.Start(); err == nil {
						fmt.Fprintf(os.Stderr, "TESTPLUGIN-CHILD-PID %d\n", c.Process.Pid)
						go func() { _ = c.Wait() }() // reap when the group kill lands
					}
				}
			}
			if mode == "garbage" {
				_ = out.Flush()
				fmt.Fprintln(os.Stdout, "this is not json")
				for i := 0; i < 3; i++ {
					fmt.Fprintln(os.Stdout, `{"also":"not","rpc":true}`)
				}
				continue
			}
		case "initialized":
			// notification in the real protocol; harmless if sent as request
			respond(out, req.ID, map[string]any{})
		case "health.check":
			if mode == "hang" {
				continue // swallow: never answers
			}
			detail := ""
			if mode == "envdump" {
				detail = strings.Join(envdump(), ";")
			}
			respond(out, req.ID, map[string]any{"status": "ok", "detail": detail})
		case "transform.apply":
			if mode == "hang" {
				continue
			}
			var p struct {
				Results []map[string]any `json:"results"`
			}
			if err := json.Unmarshal(req.Params, &p); err != nil {
				rpcError(out, req.ID, -32001, "bad params: "+err.Error())
				break
			}
			for _, r := range p.Results {
				labels, _ := r["labels"].([]any)
				r["labels"] = append(labels, map[string]any{"name": "plugin", "value": label})
			}
			respond(out, req.ID, map[string]any{"results": p.Results})
			_ = out.Flush()
			if mode == "crash" {
				// Deterministic post-success crash: the answer is already on
				// the wire; the host sees success, then death.
				time.Sleep(50 * time.Millisecond)
				fmt.Fprintln(os.Stderr, "testplugin: simulated crash")
				os.Exit(1)
			}
		case "importFormats.list":
			respond(out, req.ID, map[string]any{
				"formats": []map[string]any{{"id": "testplugin.fmt", "name": "Testplugin format"}},
			})
			_ = out.Flush()
			if mode == "stallreads" {
				// Registration is done; NOW go deaf. The next host write
				// (transform.apply, big enough to fill the pipe) must still
				// respect its call budget instead of wedging the writer.
				for {
					time.Sleep(time.Hour) // alive but deaf: stdin is never read again
				}
			}
		case "issueTemplate.prefill":
			var p struct {
				Project string          `json:"project"`
				Result  json.RawMessage `json:"result"`
			}
			_ = json.Unmarshal(req.Params, &p)
			name := "?"
			if len(p.Result) > 0 {
				var r struct {
					Name string `json:"name"`
				}
				_ = json.Unmarshal(p.Result, &r)
				name = r.Name
			}
			respond(out, req.ID, map[string]any{
				"title":  "[" + p.Project + "] " + name,
				"body":   "prefilled by testplugin",
				"labels": []string{"plugin"},
			})
		case "requestEvent.handle":
			respond(out, req.ID, map[string]any{
				"action":    "suggest",
				"mutations": []map[string]any{{"op": "label.add", "value": "triaged-by-plugin"}},
				"reason":    "testplugin suggestion",
			})
		case "event.deliver":
			// Events lane (add-notifications): record the pushed event to the
			// sink file (test assertions read it), then ack. TESTPLUGIN_REFUSE
			// answers a terminal channel refusal instead; hang swallows the
			// call so the dispatcher's bounded-wait/drop path is exercisable.
			if mode == "hang" {
				continue
			}
			if eventLog != "" {
				if f, err := os.OpenFile(eventLog, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
					_, _ = f.Write(append(req.Params, '\n'))
					_ = f.Close()
				}
			}
			if refuseEvents {
				respond(out, req.ID, map[string]any{"accepted": false, "detail": "testplugin channel refusal"})
				break
			}
			respond(out, req.ID, map[string]any{"accepted": true})
		default:
			rpcError(out, req.ID, -32601, "method not found: "+req.Method)
		}
		_ = out.Flush()
		_ = handshaken
	}
}

func respond(out *bufio.Writer, id *int64, result any) {
	raw, _ := json.Marshal(result)
	write(out, map[string]any{"jsonrpc": "2.0", "id": *id, "result": json.RawMessage(raw)})
}

func rpcError(out *bufio.Writer, id *int64, code int, msg string) {
	write(out, map[string]any{"jsonrpc": "2.0", "id": *id,
		"error": map[string]any{"code": code, "message": msg}})
}

func write(out *bufio.Writer, frame any) {
	raw, _ := json.Marshal(frame)
	_, _ = out.Write(append(raw, '\n'))
}

func envdump() []string {
	env := os.Environ()
	sort.Strings(env)
	return env
}
