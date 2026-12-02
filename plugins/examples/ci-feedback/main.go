// Command ci-feedback is Testorama's first-party CI FEEDBACK plugin
// (openspec: add-ci-feedback). Where the email channel renders
// notifications for PEOPLE and defect-automation acts on the triage
// plane, this one closes the block-the-merge loop: it subscribes to
// finished testruns, maps the run's verdict (+ the quality-gate
// outcome) onto CI check surfaces, and posts them back to the VCS —
// GitHub check runs (violated gate rules become annotations) and
// GitLab commit statuses. It NEVER writes to Testorama: a CI post is
// report-only, always; the plugin's key carries exactly `testruns:read`
// so the API structurally cannot mutate a run.
//
// The law (the proposal's mapping, implemented literally):
//
//	verdict  github check-run conclusion   gitlab status
//	passed   success                       success
//	unstable neutral (per-project          success, description
//	         configurable: neutral|         discloses (per-project
//	         success|failure)              configurable: failure
//	                                      maps to failed)
//	failed   failure                       failed
//	""       queued (reserved — no         pending (reserved — no
//	         start event rides this        start event rides this
//	         change)                       change)
//
// Violated gate rules become check-run annotations (one per rule,
// "failure" level when the conclusion failed, "warning" when the gate
// was report-only), the summary carries the counters + the gate
// outcome + a deep link to the run view. A downgraded run (core's
// opt-in downgrade) presents `failed` in the finish payload and maps
// to failure like any failed run — the block-the-merge decision stays
// core's; this plugin only renders it.
//
// The commit association is CONVENTIONAL: the plugin reads git_sha /
// git_branch / git_repo (plus the big-three CI aliases GITHUB_SHA,
// GITHUB_REPOSITORY, CI_COMMIT_SHA, CI_PROJECT_PATH) from the run's
// PROPERTIES (environment.properties in the uploaded results dir —
// today's surface). A per-project repo override
// (project.<pid>.github_repo / gitlab_project) pins the target and
// wins over properties. Promoting these to first-class run fields is
// core-plane work, deliberately not done here.
//
// Configuration rides a NAMED CREDENTIAL (the defect-automation
// pattern): plugins.yaml declares `credential: ci-feedback` and the
// values arrive over the private stdio wire (config.deliver) right
// after initialize — never through the manifest, never through the
// subprocess environment:
//
//	plugins:
//	  - id: testorama.ci-feedback
//	    credential: ci-feedback
//	credentials:
//	  ci-feedback:
//	    api_url: http://127.0.0.1:8080   # the Testorama API to read
//	    api_key: tor_…                   # dedicated key: testruns:read ONLY
//	    github_token: ghs_…              # absent = GitHub poster off
//	    github_api_url: https://api.github.com   # GHES override
//	    gitlab_token: glpat-…            # absent = GitLab poster off
//	    gitlab_api_url: https://gitlab.com/api/v4
//	    unstable: "neutral"              # neutral|success|failure
//	    max_transport_attempts: "5"      # per run+target, then give-up
//	    enabled: "true"
//	    state_path: ""                   # default: <plugin dir>/state.json
//	    project.payroll.github_repo: "acme/payroll"   # pin the target
//	    project.payroll.unstable: "failure"           # unstable blocks
//	    project.staging.enabled: "false"              # per-project kill
//
// Delivery contract (the event dispatcher's): deliveries are
// at-least-once. Idempotency is structural: per (run, target) evidence
// in the state file AND an existence probe against the CI API (check
// runs carry external_id = testorama:<run>; GitLab statuses are listed
// by the run-unique name <status_name>/<run> the engine composes) — a
// replay, even across a crash between post and state
// save, never double-posts. A transport-class CI failure (network,
// 5xx, 429) answers as a protocol ERROR so the router holds its
// cursor and redelivers (each redelivery is one more attempt); after
// max_transport_attempts the plugin gives up HONESTLY: the delivery
// is answered as a terminal refusal (audited by the router) naming
// the last error, and the give-up is recorded so replays stay no-ops.
// A terminal CI refusal (401/403 bad token, 404 unknown repo or sha)
// never retries — refused at once, audited, recorded.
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
	id      = "testorama.ci-feedback"
	name    = "CI feedback"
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

// feedback is the plugin's whole runtime: the delivered credential,
// the persisted post evidence, and the clients they drive. The host's
// event lane serializes deliveries per plugin (one worker), so a
// single mutex around handle is the entire concurrency story.
type feedback struct {
	mu    sync.Mutex
	out   *bufio.Writer // for log notifications (best-effort)
	cfg   *settings
	st    *state
	store stateStore
	api   apiClient
	post  poster
}

func newFeedback(out *bufio.Writer, store stateStore) *feedback {
	return &feedback{out: out, store: store, api: nil, post: nil}
}

// defaultStatePath resolves where the post evidence lives before any
// credential arrives: the host-provided plugin dir
// (TESTORAMA_PLUGIN_DIR) when set, else the process working directory.
// An UNSET dir must never concatenate into "/state.json" on the root
// filesystem — a bare separator prefix would put the plugin's state at
// the root (unwritable, or worse, writable). The credential's
// state_path overrides this once delivered.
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

	// Evidence lives next to the plugin by default (its own directory
	// is the one place a plugin may call home); the credential can name
	// a different path (a data volume).
	store := &fileStateStore{path: defaultStatePath()}
	f := newFeedback(out, store)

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
			fmt.Fprintf(os.Stderr, "ci-feedback: unreadable request: %v\n", err)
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
					fmt.Fprintf(os.Stderr, "ci-feedback: config.deliver: %v\n", err)
					continue
				}
				f.deliverConfig(p.Name, p.Values)
			}
			continue
		}
		result, err := f.handle(context.Background(), req.Method, req.Params)
		if err != nil {
			write(out, frame{ID: *req.ID, Error: &rpcError{Code: -32001, Message: err.Error()}})
		} else {
			write(out, frame{ID: *req.ID, Result: result})
		}
		_ = out.Flush()
	}
}

// deliverConfig resolves the named credential into settings + state +
// clients. A credential that fails validation is LOUD: the plugin logs
// an error (host logs) and answers health.check degraded — it still
// acknowledges event deliveries as refused-with-reason rather than
// crashing (a broken credential is an operator problem, visible in
// the refused audit rows, not a process to bounce).
func (f *feedback) deliverConfig(cName string, vals map[string]string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cfg, err := parseSettings(cName, vals)
	if err != nil {
		f.cfg = &settings{err: err}
		logf(f.out, "error", "credential %q rejected: %v", cName, err)
		return
	}
	f.cfg = cfg
	if cfg.StatePath != "" {
		f.store = &fileStateStore{path: cfg.StatePath}
	}
	st, err := f.store.Load()
	if err != nil {
		// Unreadable state starts fresh — loudly. A fresh start only
		// forgets WHICH runs already posted; the existence probe
		// re-derives that from the CI API on the next delivery, so
		// correctness never rests on this file.
		logf(f.out, "warn", "state load: %v (starting fresh)", err)
		st = newState()
	}
	f.st = st
	f.api = newAPIClient(cfg.APIURL, cfg.APIKey)
	f.post = newPoster(cfg)
	logf(f.out, "info", "credential %q applied: github=%t gitlab=%t unstable=%s max_attempts=%d",
		cName, cfg.GitHubToken != "", cfg.GitLabToken != "", cfg.Unstable, cfg.MaxTransportAttempts)
}

// handle dispatches one request. The event.deliver ack is
// load-bearing: accepted=false is a TERMINAL refusal the router audits
// as failed (and an operator must see), while a returned error is a
// transport hold the router retries.
func (f *feedback) handle(ctx context.Context, method string, params json.RawMessage) (any, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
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
		if f.cfg == nil {
			return map[string]any{"status": "degraded",
				"detail": "no credential delivered (plugins.yaml credential: <name>)"}, nil
		}
		if f.cfg.err != nil {
			return map[string]any{"status": "degraded", "detail": "credential rejected: " + f.cfg.err.Error()}, nil
		}
		if !f.cfg.anyTargetOn() {
			return map[string]any{"status": "degraded",
				"detail": "no CI target configured (set github_token and/or gitlab_token) — every delivery is a no-op"}, nil
		}
		if f.st == nil {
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
		return f.processEvent(ctx, p.Event)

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
// id — best-effort). NEVER log secrets: tokens live only in the
// client structs' headers, never in a format string.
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
