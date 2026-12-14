// Command defect-automation is Testorama's first-party defect
// AUTOMATION plugin (openspec: add-defect-automation). Where the email
// channel plugin renders notifications for PEOPLE, this one acts back on
// the triage plane: it subscribes to the run/defect events the
// notification router routes to it, and resolves defects through the
// public API — never through core semantics of its own.
//
// The rules (the proposal's law, implemented literally):
//
//   - auto_resolve_after_runs: N — a defect whose linked cases (explicit
//     links ∪ attached occurrence cases) are green in N CONSECUTIVE
//     finished runs of its project resolves to `fixed`. Any failed/
//     broken/unknown result of a linked case resets the counter to zero
//     (consecutive, never cumulative). A run that exercises only part of
//     the linked set is not evidence: no increment, no reset. Flaky
//     passes don't count by default (flaky_counts_as_pass turns them
//     into evidence) — a retried pass is not the honest signal "fixed"
//     deserves.
//   - resolve_on_issue_closed — when a linked tracker issue reaches a
//     closed state, the defect resolves. Detection rides the tracker
//     plane's existing inbound webhook: it already updates the issue
//     link's state and (for states the tracker's state_map doesn't map)
//     emits the defect.updated event this plugin reacts to. When the
//     state_map DOES map closed→fixed, core resolves the defect itself
//     and this plugin observes a closed defect and does nothing. This
//     plugin never polls a tracker itself — the proposal defers that to
//     the tracker plane, which owns tracker credentials.
//   - MANUAL OVERRIDE ALWAYS WINS: a defect re-opened by a human (any
//     actor that is not `system` or a plugin — user:<id>, admin, a key,
//     a tracker acting for a person) is exempt from auto-resolve for its
//     current lifetime, i.e. until the defect next reaches a closed
//     state. The system's own recurrence re-open never exempts (it is
//     automation, not judgment).
//   - Every action carries evidence: the resolution note names this
//     plugin, the rule, and the runs (or the tracker issue) that
//     triggered it. The audit rows land under the identity of the API
//     key this plugin authenticates with — give it a dedicated key so
//     `key:<id>` reads as this plugin in the audit log.
//
// Configuration rides a NAMED CREDENTIAL (the email-channel pattern):
// plugins.yaml declares `credential: defect-automation` and the values
// arrive over the private stdio wire (config.deliver) right after
// initialize — never through the manifest, never through the subprocess
// environment:
//
//	plugins:
//	  - id: testorama.defect-automation
//	    credential: defect-automation
//	credentials:
//	  defect-automation:
//	    api_url: http://127.0.0.1:8080   # the Testorama API to act on
//	    api_key: tor_…                   # dedicated key: defects:read+write,
//	                                     # tracker:read, results:read, testruns:read
//	    auto_resolve_after_runs: "3"     # N; 0/absent = rule off
//	    flaky_counts_as_pass: "false"    # default: flaky is not evidence
//	    resolve_on_issue_closed: "false" # issue-closed rule off by default
//	    issue_closed_states: "closed,done,resolved"
//	    enabled: "true"                  # global kill switch
//	    state_path: ""                   # default: <plugin dir>/state.json
//	    project.payroll.auto_resolve_after_runs: "5"   # per-project override
//	    project.payroll.enabled: "false"               # per-project kill switch
//
// Delivery contract (the event dispatcher's): deliveries are at-least-once
// — this plugin is idempotent by event id AND by per-defect run evidence,
// so replays and crash-window redeliveries never double-count. A
// transport-class API failure (network, 5xx, throttle) answers as a
// protocol ERROR so the router holds its cursor and retries; a terminal
// state (gone, raced, refused) answers accepted so the cursor advances.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// identity mirrors plugin.yaml — the handshake result must agree with
// the manifest or the host refuses the plugin.
var (
	id      = "testorama.defect-automation"
	name    = "Defect automation"
	version = "1.0.0"
	api     = "1.0.0" // MUST echo the api the host sent in initialize
	caps    = []string{"observer:events"}
)

// eventMessage mirrors the event.deliver params shape (internal/plugin
// protocol.go — re-declared stdlib-only, like the email channel).
type eventMessage struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Project    string         `json:"project"`
	TestRun    string         `json:"testrun"`
	Actor      string         `json:"actor"`
	OccurredAt int64          `json:"occurred_at"`
	Payload    map[string]any `json:"payload"`
}

// automation is the plugin's whole runtime: the delivered credential,
// the persisted rule state, and the API client they drive. The host's
// event lane serializes deliveries per plugin (one worker), so a single
// mutex around handle is the entire concurrency story.
type automation struct {
	mu    sync.Mutex
	out   *bufio.Writer // for log notifications (best-effort)
	cfg   *settings
	st    *state
	store stateStore
	api   apiClient
}

func newAutomation(out *bufio.Writer, store stateStore) *automation {
	return &automation{out: out, store: store, api: nil}
}

// defaultStatePath resolves where the rule state lives before any
// credential arrives: the host-provided plugin dir (TESTORAMA_PLUGIN_DIR)
// when set, else the process working directory. An UNSET dir must never
// concatenate into "/state.json" on the root filesystem — a bare
// separator prefix would put the plugin's state at the root (unwritable,
// or worse, writable). The credential's state_path overrides this once
// delivered.
func defaultStatePath() string {
	dir := strings.TrimSpace(os.Getenv("TESTORAMA_PLUGIN_DIR"))
	if dir == "" {
		// No plugin dir (unusual hosting, ad-hoc runs): fall back to the
		// working directory — local, visible, never the filesystem root.
		if wd, err := os.Getwd(); err == nil {
			dir = wd
		} else {
			dir = "."
		}
	}
	return filepath.Join(dir, "state.json")
}

func main() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 256<<10), 64<<20) // wire cap: 64 MiB lines
	out := bufio.NewWriter(os.Stdout)

	// State lives next to the plugin by default (its own directory is
	// the one place a plugin may call home); the credential can name a
	// different path (a data volume).
	store := &fileStateStore{path: defaultStatePath()}
	a := newAutomation(out, store)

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
		if err := jsonUnmarshal([]byte(line), &req); err != nil {
			fmt.Fprintf(os.Stderr, "defect-automation: unreadable request: %v\n", err)
			continue
		}
		if req.ID == nil { // notifications get no reply
			switch req.Method {
			case "shutdown":
				_ = out.Flush()
				return // exit 0, promptly
			case "config.deliver":
				var p struct {
					Name   string            `json:"name"`
					Values map[string]string `json:"values"`
				}
				if err := jsonUnmarshal(req.Params, &p); err != nil {
					fmt.Fprintf(os.Stderr, "defect-automation: config.deliver: %v\n", err)
					continue
				}
				a.deliverConfig(p.Name, p.Values)
			}
			continue
		}
		result, err := a.handle(context.Background(), req.Method, req.Params)
		if err != nil {
			write(out, frame{ID: *req.ID, Error: &rpcError{Code: -32001, Message: err.Error()}})
		} else {
			write(out, frame{ID: *req.ID, Result: result})
		}
		_ = out.Flush()
	}
}

// deliverConfig resolves the named credential into settings + state +
// client. A credential that fails validation is LOUD: the plugin logs
// an error (host logs) and answers health.check degraded — it still
// acknowledges event deliveries as refused-with-reason rather than
// crashing (a broken credential is an operator problem, visible in the
// refused audit rows, not a process to bounce).
func (a *automation) deliverConfig(cName string, vals map[string]string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg, err := parseSettings(cName, vals)
	if err != nil {
		a.cfg = &settings{err: err}
		logf(a.out, "error", "credential %q rejected: %v", cName, err)
		return
	}
	a.cfg = cfg
	if cfg.StatePath != "" {
		a.store = &fileStateStore{path: cfg.StatePath}
	}
	st, err := a.store.Load()
	if err != nil {
		// Unreadable state starts fresh — loudly. A fresh start only
		// loses PENDING evidence (streaks so far), never correctness:
		// resolved defects are closed and never re-resolved.
		logf(a.out, "warn", "state load: %v (starting fresh)", err)
		st = newState()
	}
	a.st = st
	a.api = newAPIClient(cfg.APIURL, cfg.APIKey)
	logf(a.out, "info", "credential %q applied: N=%d flaky_counts_as_pass=%t issue_closed=%t",
		cName, cfg.AutoResolveAfterRuns, cfg.FlakyCountsAsPass, cfg.ResolveOnIssueClosed)
}

// handle dispatches one request. The event.deliver ack is load-bearing:
// accepted=false is a TERMINAL refusal the router audits as failed (and
// an operator must see), while a returned error is a transport hold the
// router retries.
func (a *automation) handle(ctx context.Context, method string, params json.RawMessage) (any, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch method {
	case "initialize":
		return map[string]any{
			"plugin":       map[string]any{"id": id, "name": name, "version": version},
			"api":          api,
			"capabilities": caps,
		}, nil

	case "initialized": // notification in practice; tolerate as request
		return map[string]any{}, nil

	case "health.check":
		if a.cfg == nil {
			return map[string]any{"status": "degraded",
				"detail": "no credential delivered (plugins.yaml credential: <name>)"}, nil
		}
		if a.cfg.err != nil {
			return map[string]any{"status": "degraded", "detail": "credential rejected: " + a.cfg.err.Error()}, nil
		}
		if !a.cfg.anyRuleOn() {
			return map[string]any{"status": "degraded",
				"detail": "no rule enabled (auto_resolve_after_runs=0 and resolve_on_issue_closed=false) — every delivery will be refused"}, nil
		}
		if a.st == nil {
			return map[string]any{"status": "degraded", "detail": "state not loaded"}, nil
		}
		return map[string]any{"status": "ok"}, nil

	case "event.deliver":
		var p struct {
			Event eventMessage `json:"event"`
		}
		if err := jsonUnmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("event.deliver: bad params: %w", err)
		}
		return a.processEvent(ctx, p.Event)

	default:
		return nil, fmt.Errorf("method not found: %s", method)
	}
}

// --- wire plumbing -----------------------------------------------------------

// jsonUnmarshal / jsonMarshal are thin aliases (one place to read every
// byte that crosses the wire).
func jsonUnmarshal(raw []byte, v any) error { return json.Unmarshal(raw, v) }
func jsonMarshal(v any) ([]byte, error)     { return json.Marshal(v) }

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
	raw, _ := jsonMarshal(f)
	_, _ = out.Write(append(raw, '\n'))
}

// logf emits the plugin→host "log" notification (method + params, no
// id — best-effort).
func logf(out *bufio.Writer, level, msg string, args ...any) {
	if out == nil {
		return
	}
	raw, _ := jsonMarshal(map[string]any{
		"jsonrpc": "2.0", "method": "log",
		"params": map[string]any{"level": level, "message": fmt.Sprintf(msg, args...)}})
	_, _ = out.Write(append(raw, '\n'))
	_ = out.Flush()
}
