// Command testplugin is the test double for internal/plugin's host tests
// (openspec: add-plugin-system, slice 1). It speaks the documented wire
// protocol (docs/explanation/plugins.md) and deliberately misbehaves on
// demand so the host's failure paths are exercisable end-to-end:
//
// TESTPLUGIN_MODE=ok       correct protocol (default)
// TESTPLUGIN_MODE=wrongapi initialize result claims api 2.0.0 (refused)
// TESTPLUGIN_MODE=crash    handshake ok; exits 1 after each successful
//
//	transform.apply (post-success crash)
//
// TESTPLUGIN_MODE=hang     handshake ok, never answers calls (timeouts)
// TESTPLUGIN_MODE=stallreads handshake + registration ok, then NEVER reads
//
//	stdin again — alive but deaf; the OS pipe fills and
//	host writes must respect their call budgets
//
// TESTPLUGIN_MODE=spawnchild spawns a long-lived child of itself at
//
//	initialize and exits 0 on shutdown WITHOUT
//	killing it (process-group kill test); the
//	child pid lands on stderr as
//	"TESTPLUGIN-CHILD-PID <n>"
//
// TESTPLUGIN_MODE=childsleep internal: the spawned child; sleeps forever,
//
//	reachable only by a group kill
//
// TESTPLUGIN_MODE=log      emits a plugin→host "log" notification
//
//	(level warn) right after initialize
//
// TESTPLUGIN_MODE=garbage  handshake ok, then writes non-JSON to stdout
// TESTPLUGIN_MODE=exit     exits 3 before any handshake
// TESTPLUGIN_MODE=envdump  like ok; health.check detail dumps its env
// TESTPLUGIN_LABEL=v       the label transform.apply adds
//
// Format-provider surface (add-plugin-platform): TESTPLUGIN_FORMATS=1
// adds the provider:results.format capability with format.describe /
// detect / convert over a synthetic format "testplugin.fmt":
//
// TESTPLUGIN_FORMATS=1        enable; caps gain provider:results.format
// TESTPLUGIN_API=1.1.0        initialize answer api (default 1.0.0)
// TESTPLUGIN_GRAMMAR=1        report grammar-named capabilities
// TESTPLUGIN_EXTRA_CAPS=cap1,cap2
//
//	report EXTRA capabilities beyond the
//	manifest's declaration (the handshake
//	tolerance path: unknown names in the
//	handshake are warned-at, never refused)
//
// TESTPLUGIN_DETECT=0.9       detect confidence when the probe matches
// TESTPLUGIN_DETECT_FILE=x    marker file name detect matches on
// TESTPLUGIN_CONVERT_HANG=1   convert never answers and never sends
//
//	progress (deadline path)
//
// TESTPLUGIN_CONVERT_SLOW=1   convert answers after N progress notes
//
//	(TESTPLUGIN_PROGRESS_EVERY, default 3)
//
// TESTPLUGIN_IGNORE_CANCEL=1  convert keeps hanging even after cancel
// TESTPLUGIN_SCRATCH=…        misbehavior for adversarial validation:
//
//	symlink | subdir | oversize | toomany |
//	garbage-result | nameless-result |
//	statusless-result | bad-checksum | wrong-count |
//	wrong-results | escape
//
// See examples/plugins/hello for the human-facing reference plugin.
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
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
	cancelled := &atomicBool{}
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
	if os.Getenv("TESTPLUGIN_FORMATS") == "1" {
		caps = append(caps, "provider:results.format")
	}
	if os.Getenv("TESTPLUGIN_GRAMMAR") == "1" {
		// canonical spellings only (grammar law)
		for i, c := range caps {
			switch c {
			case "transform":
				caps[i] = "hook:results.transform"
			case "import-format":
				caps[i] = "provider:results.format"
			case "issue-template":
				caps[i] = "provider:defects.template"
			case "request-event":
				caps[i] = "hook:requests.gate"
			case "events":
				caps[i] = "observer:events"
			}
		}
		seen := map[string]bool{}
		out := caps[:0]
		for _, c := range caps {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
		caps = out
	}
	// Extra capabilities beyond the manifest declaration: the handshake
	// tolerance path (a process reporting MORE than it declared is
	// warned-at, not refused; the manifest side stays strict).
	if extra := os.Getenv("TESTPLUGIN_EXTRA_CAPS"); extra != "" {
		for _, c := range strings.Split(extra, ",") {
			c = strings.TrimSpace(c)
			if c != "" && !containsStr(caps, c) {
				caps = append(caps, c)
			}
		}
	}
	api := "1.0.0"
	if v := os.Getenv("TESTPLUGIN_API"); v != "" {
		api = v
	}
	if mode == "wrongapi" {
		api = "2.0.0"
	}
	// hostAPI is the initialize params' api, extracted below (the
	// version law: a 1.1.0-capable double still answers a 1.0.0 host
	// with the 1.0.0 exact echo — clamp to the host's proposal).
	hostAPI := ""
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
			if req.Method == "cancel" {
				var p struct {
					ID int64 `json:"id"`
				}
				_ = json.Unmarshal(req.Params, &p)
				cancelled.Set(true)
			}
			continue // other notifications ignored
		}
		switch req.Method {
		case "initialize":
			// The version law, clamped: answer the version we will speak
			// within the host's proposal. A host proposing 1.0.0 gets the
			// 1.0.0 exact echo even from a 1.1.0-capable double (never
			// blindly echo a NEWER host's api either — we only clamp
			// down). wrongapi deliberately answers outside every range
			// (the refusal path).
			var ip struct {
				API string `json:"api"`
			}
			_ = json.Unmarshal(req.Params, &ip)
			hostAPI = ip.API
			answer := api
			if mode != "wrongapi" && hostAPI != "" && hostAPI < api {
				answer = hostAPI
			}
			respond(out, req.ID, map[string]any{
				"plugin":       map[string]any{"id": id, "name": "Testplugin", "version": "1.0.0"},
				"api":          answer,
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
		case "format.describe":
			respond(out, req.ID, map[string]any{
				"formats": []map[string]any{{
					"id": "testplugin.fmt", "name": "Testplugin format", "priority": 50,
					"hints": []string{"marker file"},
				}},
			})
		case "format.detect":
			{
				var p struct {
					Format string `json:"format"`
					Path   string `json:"path"`
				}
				_ = json.Unmarshal(req.Params, &p)
				marker := os.Getenv("TESTPLUGIN_DETECT_FILE")
				if marker == "" {
					marker = "testplugin.txt"
				}
				conf := os.Getenv("TESTPLUGIN_DETECT")
				if conf == "" {
					conf = "0.9"
				}
				ok := false
				if fi, err := os.Stat(p.Path); err == nil {
					if fi.IsDir() {
						_, err := os.Stat(filepath.Join(p.Path, marker))
						ok = err == nil
					} else {
						ok = filepath.Base(p.Path) == marker
					}
				}
				if !ok {
					respond(out, req.ID, map[string]any{"detected": false, "confidence": 0})
				} else {
					respond(out, req.ID, map[string]any{"detected": true, "confidence": json.RawMessage(conf)})
				}
			}
		case "format.convert":
			{
				var p struct {
					Format     string `json:"format"`
					Path       string `json:"path"`
					ScratchDir string `json:"scratchDir"`
				}
				_ = json.Unmarshal(req.Params, &p)
				res, cerr := convertFixture(out, req.ID, p.Path, p.ScratchDir, cancelled)
				if cerr != nil {
					rpcError(out, req.ID, -32001, cerr.Error())
					break
				}
				respond(out, req.ID, res)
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

func containsStr(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// atomicBool is a trivial atomically-set flag (cancel handling).
type atomicBool struct {
	mu sync.Mutex
	v  bool
}

func (a *atomicBool) Set(v bool) {
	a.mu.Lock()
	a.v = v
	a.mu.Unlock()
}

func (a *atomicBool) Get() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.v
}

// convertFixture implements the testplugin format's convert: source dir
// (or file) → one result JSON per line of a marker file, plus the
// adversarial misbehaviors TESTPLUGIN_SCRATCH selects. Slow mode sends
// progress notifications (deadline resets); hang mode never answers.
func convertFixture(out *bufio.Writer, id *int64, path, scratch string, cancelled *atomicBool) (map[string]any, error) {
	if os.Getenv("TESTPLUGIN_CONVERT_HANG") == "1" {
		for {
			time.Sleep(time.Hour) // never answers, never progresses
		}
	}
	progressEvery := 3
	if v := os.Getenv("TESTPLUGIN_PROGRESS_EVERY"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			progressEvery = n
		}
	}
	marker := os.Getenv("TESTPLUGIN_DETECT_FILE")
	if marker == "" {
		marker = "testplugin.txt"
	}
	var lines []string
	if fi, err := os.Stat(path); err == nil && !fi.IsDir() {
		raw, _ := os.ReadFile(path)
		lines = strings.Split(string(raw), "\n")
	} else if raw, err := os.ReadFile(filepath.Join(path, marker)); err == nil {
		lines = strings.Split(string(raw), "\n")
	}
	misbehave := os.Getenv("TESTPLUGIN_SCRATCH")
	// Emulate a long convert: progress notes reset the deadline; a cancel
	// observed mid-flight aborts with a JSON-RPC error (unless ignored).
	for round := 0; round < progressEvery; round++ {
		time.Sleep(150 * time.Millisecond)
		if cancelled.Get() && os.Getenv("TESTPLUGIN_IGNORE_CANCEL") != "1" {
			return nil, fmt.Errorf("cancelled")
		}
		write(out, map[string]any{"jsonrpc": "2.0", "method": "progress",
			"params": map[string]any{"id": *id, "message": fmt.Sprintf("round %d", round), "percent": round * 100 / maxInt(progressEvery, 1)}})
		_ = out.Flush()
	}
	if cancelled.Get() && os.Getenv("TESTPLUGIN_IGNORE_CANCEL") != "1" {
		return nil, fmt.Errorf("cancelled")
	}
	sum := map[string]any{"results": 0, "files": 0, "checksums": map[string]string{}}
	checksums := map[string]string{}
	writeFile := func(name string, data []byte) {
		full := filepath.Join(scratch, name)
		if err := os.WriteFile(full, data, 0o644); err != nil {
			return
		}
		h := sha256.Sum256(data)
		checksums[name] = hex.EncodeToString(h[:])
	}
	resultCount := 0
	for i, line := range lines {
		name := strings.TrimSpace(line)
		if name == "" {
			continue
		}
		resultCount++
		if misbehave == "nameless-result" {
			writeFile(fmt.Sprintf("%08d-result.json", i), []byte(`{"name":"" , "status":"passed"}`))
			continue
		}
		if misbehave == "statusless-result" {
			writeFile(fmt.Sprintf("%08d-result.json", i), []byte(`{"name":"x"}`))
			continue
		}
		if misbehave == "garbage-result" {
			writeFile(fmt.Sprintf("%08d-result.json", i), []byte(`{not json`))
			continue
		}
		doc := map[string]any{
			"uuid":     fmt.Sprintf("tp-%08d", i),
			"name":     name,
			"fullName": name,
			"status":   "passed",
			"start":    1700000000000,
			"stop":     1700000001000,
			"labels":   []map[string]any{{"name": "suite", "value": "testplugin"}},
		}
		raw, _ := json.Marshal(doc)
		writeFile(fmt.Sprintf("%08d-result.json", i), raw)
	}
	switch misbehave {
	case "symlink":
		_ = os.Symlink("/etc/passwd", filepath.Join(scratch, "evil-result.json"))
	case "subdir":
		_ = os.MkdirAll(filepath.Join(scratch, "nested"), 0o755)
		_ = os.WriteFile(filepath.Join(scratch, "nested", "x-result.json"), []byte(`{"name":"x","status":"passed"}`), 0o644)
	case "escape":
		_ = os.WriteFile(filepath.Join(filepath.Dir(scratch), "escaped.txt"), []byte("bad"), 0o644)
	case "oversize":
		n := 512*1024*1024 + 16
		if v := os.Getenv("TESTPLUGIN_OVERSIZE_BYTES"); v != "" {
			if m, err := strconv.Atoi(v); err == nil {
				n = m
			}
		}
		big := make([]byte, n)
		_ = os.WriteFile(filepath.Join(scratch, "big-attachment.bin"), big, 0o644)
	case "toomany":
		for i := 0; i < 32; i++ {
			_ = os.WriteFile(filepath.Join(scratch, fmt.Sprintf("%08d-attachment.txt", i)), []byte("x"), 0o644)
		}
	case "bad-checksum":
		checksums["00000000-result.json"] = "deadbeef"
	case "wrong-count":
		// handled below via summary
	}
	if resultCount == 0 {
		resultCount = 1 // a fixture with no marker lines still yields one result
		writeFile("00000000-result.json", []byte(`{"name":"empty-fixture","fullName":"empty-fixture","status":"passed","uuid":"tp-empty"}`))
	}
	files := len(checksums)
	if misbehave == "wrong-count" {
		sum["files"] = files + 5
	} else {
		sum["files"] = files
	}
	sum["results"] = resultCount
	if misbehave == "wrong-results" {
		sum["results"] = resultCount + 5
	}
	sum["checksums"] = checksums
	return sum, nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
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
