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
//
//	(format.describe answers one descriptor per
//	format id the double's OWN manifest declares,
//	read from TESTORAMA_PLUGIN_DIR's plugin.yaml;
//	testplugin.fmt when it declares none)
//
// TESTPLUGIN_API=1.1.0        the HIGHEST plugin API the double answers
//
//	(default: the host's current version, read
//	from TESTORAMA_PLUGIN_API, else 1.3.0; the
//	answer is clamped to the host's proposal,
//	so a 1.0.0 host still gets the 1.0.0 exact
//	echo; set 1.0.0 explicitly to pin the
//	1.0.0 answer against a newer host)
//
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
// Detector-provider surface (add-detector-plugin-protocol):
// TESTORAMA_TESTPLUGIN_DETECTOR_MODE switches the double's detector
// behaviors — design section 5's adversarial table, one mode per row
// class. Empty (the default) = no detector surface (the capability is
// not reported). Any mode adds provider:triage.detector to the reported
// capabilities and raises the initialize answer's api floor to 1.2.0
// (the minor the detector wire appeared in). TEST-ONLY: the variable
// is set through plugins.yaml env like every other knob; nothing in a
// real plugin reads it.
//
//	ok                lawful and deterministic (the healthy double): one
//	                  detector, one primary type, Keys derived from
//	                  status + the first message line
//	hang              H1: detector.detect never answers
//	late              H2: the FIRST detect is left unanswered when it
//	                  arrives; it is answered (Key "late") only once the
//	                  NEXT detect request has reached the double — after
//	                  the host has provably abandoned it — and that next
//	                  call is answered lawfully right after
//	progress-spam     H3: the first detect sends a progress note every
//	                  25 ms and keeps sending until the file
//	                  TESTPLUGIN_SPAM_RELEASE_FILE exists (the test
//	                  releases it once the call returned) or
//	                  TESTPLUGIN_DETECT_DELAY_MS passed (the cap, default
//	                  5000), then answers late
//	wedge             H4: the first detect stops reading stdin forever
//	                  (alive but deaf)
//	describe-hang     H5: detector.describe never answers
//	slow              H6: detect answers after TESTPLUGIN_DETECT_DELAY_MS
//	crash             F1: every detect exits 1 without answering
//	crash-once       P-10: the FIRST detect call after the plugin's
//	                  FIRST spawn is written and then dies mid-call,
//	                  exactly `crash` (F1's first call); every later
//	                  call, on that process or on its respawn, answers
//	                  lawfully, exactly `ok` — a plugin that crashes
//	                  once and then serves (a recovery oracle's
//	                  fixture; `crash` itself is unchanged). FIRST is
//	                  told by the spawn counter, so TESTPLUGIN_SPAWN_FILE
//	                  is REQUIRED: the respawn serves from its first
//	                  call; without the file the double refuses to start
//	                  (stderr names the variable, exit 2)
//	exit-after-answer the sent contract (design 2.1): every detect
//	                  answers lawfully, then exits 0 at once; the host
//	                  must read the answer before the death
//	nondeterministic  F3: the Key carries a per-call counter (the same
//	                  input, different Keys across calls)
//	garbage           G1 to G11: the detect ANSWER is garbage, selected by
//	                  TESTPLUGIN_DETECTOR_GARBAGE; the first call
//	                  misbehaves and later calls answer lawfully wherever
//	                  the process survives
//	describe-garbage  G13 and design 2.2: the DESCRIBE is refused, selected
//	                  by TESTPLUGIN_DETECTOR_GARBAGE (every spawn)
//	logflood          G14: detect writes TESTPLUGIN_LOG_FLOOD (default
//	                  3000) log notifications before answering lawfully
//
//	TESTPLUGIN_DETECTOR_GARBAGE (garbage):            row
//	  non-json-line                                   G1
//	  results-missing | results-not-array |           G2
//	  facts-missing | facts-not-array
//	  i-out-of-range | i-negative | i-duplicate |     G3
//	  i-non-integer | i-missing
//	  generation-mismatch                            G4
//	  oversize (4 MiB + 16 of lawful shape)           G5
//	  key-empty | key-too-long | key-invalid-utf8 |  G6
//	  key-nul | key-ufffd-escape (the last two are
//	  LAWFUL and must be accepted)
//	  type-foreign (TESTPLUGIN_DETECTOR_FACT_TYPE,   G7
//	  default plugin:not-mine)
//	  too-many-facts | type-twice                     G9
//	  all-invalid                                    G10
//	  oversize-line (64 MiB + 16, unterminated)      G11
//
//	TESTPLUGIN_DETECTOR_GARBAGE (describe-garbage):
//	  name-over-80 | description-over-400 |           G13
//	  warning-over-400 | name-newline | name-tab |
//	  name-rtl-override | description-bidi-isolate |
//	  warning-rlm | name-al-mark
//	  detectors-empty | missing-type |
//	  type-outside-manifest | detector-outside-manifest |
//	  role-mismatch | role-bogus | confidence-bogus |
//	  strictness-bogus | need-unknown | generation-empty |
//	  generation-bad-chars | generation-too-long |
//	  schema-not-compiling | schema-oversize | refines (its value
//	  carries a right-to-left override and 300 characters: the host
//	  must name the field and echo none of it)
//	  id-huge                           G16c (a 4 MiB detector id: the
//	  refusal detail must stay short)
//	  name-line-separator | name-paragraph-separator |
//	  name-zero-width-space | name-zwnj | name-zwj |
//	  warning-word-joiner | description-invisible-times |
//	  warning-invisible-plus | name-invisible-separator | name-bom
//	                                   G16h (design 2.2's added text
//	  law: the separators and the zero-width characters)
//	  ref-external | remote-dialect            G15 (the schema
//	  references TESTPLUGIN_DETECTOR_SCHEMA_REF — a file:// URL or an
//	  http(s) URL — through $ref, resp. $schema; the host must refuse
//	  it without reading the file or making the request)
//
//	TESTPLUGIN_DETECTOR_TYPE=slug     the detector id and its type name
//	                                 plugin:<slug> (default failing-file)
//	TESTPLUGIN_DETECTOR_ROLE=…        primary | suggest (default primary)
//	TESTPLUGIN_DETECTOR_NEEDS=a,b     needs (default status,message)
//	TESTPLUGIN_DETECTOR_GENERATION=g  the described generation (default 1)
//	TESTPLUGIN_DETECTOR_SCHEMA=json   the described configSchema (default
//	                                 null)
//	TESTPLUGIN_DETECT_DELAY_MS=n      the mode's delay (see the modes): slow
//	                                 (H6, the lawful delay), progress-spam
//	                                 (H3, the spam's cap)
//	TESTPLUGIN_DETECTOR_FACT_TYPE=t   the foreign type of a garbage fact
//	TESTPLUGIN_DETECTOR_SCHEMA_REF=u  the external reference of G15's
//	                                 ref-external / remote-dialect describes
//	TESTPLUGIN_DETECT_REQUEST_LOG=p   G12's recorder: every detector.detect
//	                                 params line is appended to p
//	TESTPLUGIN_START_GATE_FILE=p      every initialize waits until the file
//	                                 p exists before it is answered (a
//	                                 Starting window the TEST opens and
//	                                 closes: a probe of the window cannot
//	                                 race it; the host's handshake
//	                                 deadline bounds a gate never
//	                                 opened, and the double gives
//	                                 up after 60 s); G16f
//	TESTPLUGIN_FAIL_AT_CREDENTIAL_STEP=1
//	                                 on detector.describe: close stdin
//	                                 FIRST, then answer lawfully and stay
//	                                 alive (deaf) until the host kills
//	                                 the process (60 s at most, then it
//	                                 exits by itself) — the host
//	                                 (config.deliver) meets a closed
//	                                 pipe whatever the scheduling, so
//	                                 the spawn fails at its credential
//	                                 step after a VALID describe; G16g
//	TESTPLUGIN_SPAM_RELEASE_FILE=p   the progress spam's release: it ends
//	                                 once the file p exists (H3)
//	TESTPLUGIN_SPAWN_FILE=p           spawn counter (incremented at each
//	                                 initialize); with
//	                                 TESTPLUGIN_DETECTOR_RESPAWN=drop-type
//	                                 | extra-type | bump-generation the
//	                                 describe of every spawn after the
//	                                 FIRST is altered (F4, F5, F6)
//
// Rules-provider surface (add-plugin-supplied-rules):
// TESTPLUGIN_RULES switches the double's rules behaviors. Empty (the
// default) = no rules surface (the capability is not reported). Any
// value adds provider:triage.rules to the reported capabilities and
// raises the initialize answer's api floor to 1.3.0 (the minor the rules
// wire appeared in). The double's registration-time method log is
// TESTPLUGIN_RULES_REQUEST_LOG.
//
//	ok (ok:N)           lawful: N rules (default 1, at most 100), keys
//	                     rule-1..rule-N, a compiling pair each
//	garbage-structural  the answer is refused whole; the shape is
//	                     TESTPLUGIN_RULES_GARBAGE
//	garbage-content     three entries, the SECOND dropped; the defect is
//	                     TESTPLUGIN_RULES_GARBAGE
//	target-field        the first entry carries a refused field
//	                     (TESTPLUGIN_RULES_FIELD, default targetDefectId)
//	hang                H-row: detector.rules never answers (the call
//	                     budget must bound the spawn, and nothing may
//	                     count on the breaker)
//
//	TESTPLUGIN_RULES_GARBAGE (garbage-structural):
//	  not-object | rules-missing | rules-null | rules-not-list |
//	  too-many (101 entries) | duplicate-key | malformed-key |
//	  oversize (4 MiB + 16 of lawful shape)
//
//	TESTPLUGIN_RULES_GARBAGE (garbage-content):
//	  regex-no-compile | regex-too-long | pair-empty |
//	  unknown-field (LAWFUL: an unknown field is tolerated and stored) |
//	  all-dropped (EVERY entry garbage: the answer is refused) |
//	  empty-list (LAWFUL: {"rules": []}, the hook fires with no rule)
//
//	TESTPLUGIN_RULES_FIELD=f        the refused field of target-field:
//	                                 name | description | targetDefectId |
//	                                 target | defectId | mode | autoMerge |
//	                                 priority (the host keeps no name and
//	                                 no description: both refuse like a
//	                                 target)
//	TESTPLUGIN_RULES_REQUEST_LOG=p  appends one line per registration-time
//	                                 method the double sees, in order:
//	                                 initialized, detector.describe,
//	                                 detector.rules (the oracle of "asked
//	                                 once per spawn, after initialized")
//
// See examples/plugins/hello for the human-facing reference plugin.
package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// detectorWireLine and detectResponseCap mirror the host's wire limits
// (internal/plugin/process.go and hooks.go): the framing ceiling that
// kills a process and the parse cap that rejects a detect answer.
const (
	detectorWireLine    = 64 << 20
	detectResponseCap   = 4 << 20
	detectorSchemaMax   = 16 << 10
	capProviderDetector = "provider:triage.detector"
	detectorWireMinAPI  = "1.2.0"
	defaultDetectorType = "failing-file"
	capProviderRules    = "provider:triage.rules"
	rulesWireMinAPI     = "1.3.0"
	// currentAPI mirrors the host's PluginAPI (internal/plugin/protocol.go):
	// the double's default answer, so every fixture that declares a
	// capability over it without TESTPLUGIN_API negotiates the host's
	// current version — the version a real plugin answering "the highest
	// I implement, clamped to the host's proposal" negotiates. The host's
	// own environment carries the live value (TESTORAMA_PLUGIN_API), which
	// wins over this mirror; a raw driver without it gets the mirror.
	currentAPI       = "1.3.0"
	rulesResponseCap = detectResponseCap
	rulesPerAnswer   = 100
)

// orphanGuard bounds every wait in this double that is meant to be ended
// by the HOST — the breaker's kill, a process-group kill, a gate the test
// opens. A double whose host never came (a SIGKILLed test binary, a kill
// that failed) exits by itself after it instead of orphaning; every test
// ends such a double within seconds, so the guard changes nothing a test
// observes.
const orphanGuard = 60 * time.Second

// waitUntilKilled is that wait: block for the guard, then exit.
func waitUntilKilled() {
	time.Sleep(orphanGuard)
	os.Exit(0)
}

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
		waitUntilKilled() // only a process-group kill reaches us
	}
	// Alpha law: canonical grammar names only (the bare 1.0.0 aliases
	// were dropped; a manifest or handshake carrying them is refused).
	caps := []string{
		"hook:results.transform",
		"provider:results.format",
		"provider:defects.template",
		"hook:requests.gate",
	}
	if os.Getenv("TESTPLUGIN_EVENTS") == "1" {
		caps = append(caps, "observer:events")
	}
	det := newDetectorDouble(os.Getenv("TESTORAMA_TESTPLUGIN_DETECTOR_MODE"))
	if det.mode != "" {
		caps = append(caps, capProviderDetector)
	}
	rules := newRulesDouble(os.Getenv("TESTPLUGIN_RULES"), os.Getenv("TESTPLUGIN_RULES_GARBAGE"))
	if rules.mode != "" {
		caps = append(caps, capProviderRules)
	}
	// crash-once without its spawn counter is a fixture trap, not a
	// plugin that never recovers: refuse to start, naming the variable.
	if det.mode == "crash-once" && det.spawnFile == "" {
		fmt.Fprintln(os.Stderr, "testplugin: TESTORAMA_TESTPLUGIN_DETECTOR_MODE=crash-once needs TESTPLUGIN_SPAWN_FILE: without it every process counts as the first spawn and crashes on its own first call, so the plugin would look like one that never recovers")
		os.Exit(2)
	}
	// TESTPLUGIN_FORMATS=1 keeps its format-surface meaning
	// (describe/detect/convert answer); provider:results.format is
	// always in the capability list under the canonical vocabulary.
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
	// The double answers the highest version it implements, within the
	// host's proposal (the version law). TESTPLUGIN_API pins that highest
	// version for a fixture (1.0.0 ONLY when it says so: a double at the
	// 1.0.0 answer would be refused by a 1.3.0 host for every capability
	// that needs a later minor); unset, it is the host's CURRENT version
	// from the environment the host builds (TESTORAMA_PLUGIN_API), else
	// the mirror constant — so a fixture that declares provider:results.format
	// over the double negotiates the current version and registers through
	// format.describe like a real plugin, never through the removed 1.0.x
	// call (add-plugin-supplied-rules, REVIEW ROUND 1, FIX 7).
	api := os.Getenv("TESTPLUGIN_API")
	if api == "" {
		api = envOr("TESTORAMA_PLUGIN_API", currentAPI)
	}
	if mode == "wrongapi" {
		api = "2.0.0"
	}
	// A detector double speaks at least the detector wire's minor: a
	// manifest declaring the capability with a 1.0.0 answer would never
	// be asked to describe (the host skips describe below 1.2.0) — a
	// confusing fixture, never a test's intent. A rules double, the same.
	if det.mode != "" && api < detectorWireMinAPI {
		api = detectorWireMinAPI
	}
	if rules.mode != "" && api < rulesWireMinAPI {
		api = rulesWireMinAPI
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
			// initialized is a notification on the real wire: the registration
			// log records it here (the request-shaped case below is the
			// tolerated oddity).
			rules.noteMethod(req.Method)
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
			det.noteSpawn()
			det.waitStartGate()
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
					// A bare context, the context-carrying API's form
					// (fix-lint-context R-LC-4): the test plugin carries no
					// context anywhere, and this child's lifetime is the
					// HOST's group kill, which it exists to receive; a
					// context that could end it would defeat the mode.
					c := exec.CommandContext(context.Background(), exe) //nolint:gosec // G204: the test plugin re-executes its own binary (os.Executable(): an absolute path, so no PATH lookup; the binary the host started from its validated plugin directory) with no arguments: the child the host's group kill must reach, the test plugin's own mode (fix-lint-gosec, R-LG-6)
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
			rules.noteMethod("initialized")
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
		case "format.describe":
			respond(out, req.ID, map[string]any{"formats": describedFormats()})
			_ = out.Flush()
			if mode == "stallreads" {
				// Registration is done; NOW go deaf. The next host write
				// (transform.apply, big enough to fill the pipe) must still
				// respect its call budget instead of wedging the writer.
				waitUntilKilled() // alive but deaf: stdin is never read again
			}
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
						_, err := os.Stat(filepath.Join(p.Path, marker)) //nolint:gosec // G703: p.Path is the host-handed import location (format.detect's path: importfmt's stageLocation, a local import location's root or the service's own MkdirTemp staging dir; the plugin is the host's own subprocess) and marker the constant testplugin.txt, else the test's own TESTPLUGIN_DETECT_FILE (fix-lint-gosec, R-LG-4)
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
				if f, err := os.OpenFile(eventLog, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil { //nolint:gosec // G304: eventLog is the test's own TESTPLUGIN_EVENTLOG, the path the host test handed its own subprocess through the environment; G703: the same source (os.Getenv), the test's own file (fix-lint-gosec, R-LG-4)
					_, _ = f.Write(append(req.Params, '\n'))
					_ = f.Close()
				}
			}
			if refuseEvents {
				respond(out, req.ID, map[string]any{"accepted": false, "detail": "testplugin channel refusal"})
				break
			}
			respond(out, req.ID, map[string]any{"accepted": true})
		case "detector.describe":
			// The registration call (once per spawn). describe-hang swallows
			// it; describe-garbage answers a refused shape; otherwise the
			// lawful describe (altered on a respawn when the fixture asks).
			rules.noteMethod("detector.describe")
			switch det.mode {
			case "describe-hang":
				continue
			}
			if det.failAtCredential {
				// G16g: the READ end closes BEFORE the lawful answer goes out,
				// so the host's next write (the credential step) meets a
				// closed pipe whatever the scheduling: the close is ordered
				// before the answer, and that write after the answer's
				// reading. (Closing AFTER the answer raced the host's write:
				// on a loaded box the deliver landed in the pipe first and
				// the spawn succeeded.)
				if err := os.Stdin.Close(); err != nil {
					_, _ = fmt.Fprintln(os.Stderr, "testplugin: closing stdin:", err)
					os.Exit(90)
				}
			}
			if raw, ok := det.describe(); ok {
				write(out, map[string]any{"jsonrpc": "2.0", "id": *req.ID, "result": json.RawMessage(raw)})
				_ = out.Flush()
			}
			if det.failAtCredential {
				// Alive but deaf until the host's fail path kills this process.
				// Exiting here instead would race the host's reading of the
				// answer: a dead process turns a VALID describe into a
				// "plugin dead" refusal row.
				waitUntilKilled()
			}
		case "detector.detect":
			det.detect(out, req.ID, req.Params)
		case "detector.rules":
			rules.noteMethod("detector.rules")
			rules.answer(out, req.ID)
		default:
			rpcError(out, req.ID, -32601, "method not found: "+req.Method)
		}
		_ = out.Flush()
		_ = handshaken
	}
}

// describedFormats is the double's registration-time answer: one
// descriptor per format id ITS OWN manifest declares. The host requires
// format.describe to stay within the manifest's `formats:` declaration
// (a plugin may not invent formats the operator never approved at load),
// and a fixture's manifest may name any id (internal/server's hung
// fail-closed fixture copies hello's `formats: [hello.fmt]` over this
// double); under the removed 1.0.x adapter the double's fixed id slipped
// through unchecked, under format.describe it would be refused. The
// declaration is read from TESTORAMA_PLUGIN_DIR's plugin.yaml by a line
// scan (the double has no YAML library and needs none for the one shape
// every fixture writes); unreadable, undeclared or unparsable, the
// double answers its own testplugin.fmt.
func describedFormats() []map[string]any {
	ids := []string{"testplugin.fmt"}
	if dir := os.Getenv("TESTORAMA_PLUGIN_DIR"); dir != "" {
		//nolint:gosec // TESTORAMA_PLUGIN_DIR is the host-created plugin directory the double runs from (the double only reads its own manifest)
		if raw, err := os.ReadFile(filepath.Join(dir, "plugin.yaml")); err == nil {
			if m := manifestFormatsLine.FindSubmatch(raw); m != nil {
				var declared []string
				for _, id := range strings.Split(string(m[1]), ",") {
					if id = strings.Trim(strings.TrimSpace(id), `"'`); id != "" {
						declared = append(declared, id)
					}
				}
				if len(declared) > 0 {
					ids = declared
				}
			}
		}
	}
	out := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		name := "Testplugin format"
		if id != "testplugin.fmt" {
			name += " " + id
		}
		out = append(out, map[string]any{"id": id, "name": name, "priority": 50, "hints": []string{"marker file"}})
	}
	return out
}

// manifestFormatsLine finds a manifest's `formats: [a, b]` line.
var manifestFormatsLine = regexp.MustCompile(`(?m)^\s*formats:\s*\[([^\]]*)\]`)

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
		waitUntilKilled() // never answers, never progresses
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
		raw, _ := os.ReadFile(path) //nolint:gosec // G304: path is the host-handed import location (format.convert's path: importfmt's stageLocation, a local import location's root or the service's own MkdirTemp staging dir; the plugin is the host's own subprocess) (fix-lint-gosec, R-LG-4)
		lines = strings.Split(string(raw), "\n")
	} else if raw, err := os.ReadFile(filepath.Join(path, marker)); err == nil { //nolint:gosec // G304: the same host-handed path joined with marker, the constant testplugin.txt else the test's own TESTPLUGIN_DETECT_FILE; G703: the taint source is that environment variable, the test's own (fix-lint-gosec, R-LG-4)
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
		if err := os.WriteFile(full, data, 0o600); err != nil {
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
		_ = os.MkdirAll(filepath.Join(scratch, "nested"), 0o750)
		_ = os.WriteFile(filepath.Join(scratch, "nested", "x-result.json"), []byte(`{"name":"x","status":"passed"}`), 0o600)
	case "escape":
		_ = os.WriteFile(filepath.Join(filepath.Dir(scratch), "escaped.txt"), []byte("bad"), 0o600)
	case "oversize":
		n := 512*1024*1024 + 16
		if v := os.Getenv("TESTPLUGIN_OVERSIZE_BYTES"); v != "" {
			if m, err := strconv.Atoi(v); err == nil {
				n = m
			}
		}
		big := make([]byte, n)
		_ = os.WriteFile(filepath.Join(scratch, "big-attachment.bin"), big, 0o600)
	case "toomany":
		for i := 0; i < 32; i++ {
			_ = os.WriteFile(filepath.Join(scratch, fmt.Sprintf("%08d-attachment.txt", i)), []byte("x"), 0o600)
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

// --- the detector double (add-detector-plugin-protocol) -------------------------
//
// One detector, one type, scripted misbehaviors. The LAWFUL answer is
// deterministic: the Key is status + "\n" + the first message line +
// "\n", so two identical calls answer identical Keys (the determinism
// probe's premise) and tests group failures by message.

// detectorDouble is the test double's detector-provider surface (the
// file header documents every mode and knob).
type detectorDouble struct {
	mode       string
	variant    string // TESTPLUGIN_DETECTOR_GARBAGE
	slug       string // the detector id; its type name is plugin:<slug>
	role       string
	needs      []string
	generation string
	schema     json.RawMessage // nil = null
	delay      time.Duration
	reqLog     string
	factType   string
	spawnFile  string
	respawn    string
	logFlood   int
	// startGate is TESTPLUGIN_START_GATE_FILE: every initialize waits
	// until the file exists before it is answered (waitStartGate), so a
	// test owns how long the host's Starting window lasts.
	startGate string
	// failAtCredential is TESTPLUGIN_FAIL_AT_CREDENTIAL_STEP: a lawful
	// describe answered after closing stdin, then deaf until killed, so
	// the host's credential step fails after a VALID describe (G16g).
	failAtCredential bool
	// spamRelease is TESTPLUGIN_SPAM_RELEASE_FILE: the progress spam ends
	// once the file exists (the test releases it) or the delay, its
	// cap, passes (H3).
	spamRelease string
	// held is the late mode's first detect: read, not answered until the
	// next request arrives (H2).
	held *heldDetect

	calls int // detector.detect calls seen (the first one misbehaves)
	spawn int // 1-based spawn count (0 = no counter file)
}

func newDetectorDouble(mode string) *detectorDouble {
	d := &detectorDouble{
		mode:       mode,
		variant:    os.Getenv("TESTPLUGIN_DETECTOR_GARBAGE"),
		slug:       envOr("TESTPLUGIN_DETECTOR_TYPE", defaultDetectorType),
		role:       envOr("TESTPLUGIN_DETECTOR_ROLE", "primary"),
		generation: envOr("TESTPLUGIN_DETECTOR_GENERATION", "1"),
		delay:      time.Duration(envInt("TESTPLUGIN_DETECT_DELAY_MS", 0)) * time.Millisecond,
		reqLog:     os.Getenv("TESTPLUGIN_DETECT_REQUEST_LOG"),
		factType:   envOr("TESTPLUGIN_DETECTOR_FACT_TYPE", "plugin:not-mine"),
		spawnFile:  os.Getenv("TESTPLUGIN_SPAWN_FILE"),
		respawn:    os.Getenv("TESTPLUGIN_DETECTOR_RESPAWN"),
		logFlood:   envInt("TESTPLUGIN_LOG_FLOOD", 3000),
	}
	for _, n := range strings.Split(envOr("TESTPLUGIN_DETECTOR_NEEDS", "status,message"), ",") {
		if n = strings.TrimSpace(n); n != "" {
			d.needs = append(d.needs, n)
		}
	}
	if s := os.Getenv("TESTPLUGIN_DETECTOR_SCHEMA"); s != "" {
		d.schema = json.RawMessage(s)
	}
	if d.delay == 0 && mode == "progress-spam" {
		d.delay = 5 * time.Second // the spam's cap (H3): 5× the row's budget; the release file ends it earlier
	}
	d.startGate = os.Getenv("TESTPLUGIN_START_GATE_FILE")
	d.failAtCredential = os.Getenv("TESTPLUGIN_FAIL_AT_CREDENTIAL_STEP") == "1"
	d.spamRelease = os.Getenv("TESTPLUGIN_SPAM_RELEASE_FILE")
	return d
}

// waitStartGate holds the initialize answer until the start gate opens:
// with TESTPLUGIN_START_GATE_FILE set, every initialize of every spawn
// waits for the file to exist (polled every 10 ms). The host's handshake
// runs under its own deadline, so a gate the test never opens fails the
// spawn there instead of wedging it; and the wait is bounded by
// orphanGuard besides, so no double outlives a host that stopped asking.
// Without the knob it returns at once.
func (d *detectorDouble) waitStartGate() {
	if d.startGate == "" {
		return
	}
	deadline := time.Now().Add(orphanGuard)
	for {
		//nolint:gosec // TESTPLUGIN_START_GATE_FILE names a test fixture path the test itself supplies (the double only stats it)
		if _, err := os.Stat(d.startGate); err == nil {
			return
		}
		if time.Now().After(deadline) {
			return // never opened: answer rather than orphan (the host gave up long before)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// released reports whether the progress spam was released: its release
// file exists. No file configured means never (the cap alone ends it).
func (d *detectorDouble) released() bool {
	if d.spamRelease == "" {
		return false
	}
	//nolint:gosec // TESTPLUGIN_SPAM_RELEASE_FILE names a test fixture path the test itself supplies (the double only stats it)
	_, err := os.Stat(d.spamRelease)
	return err == nil
}

func (d *detectorDouble) typeName() string { return "plugin:" + d.slug }

// noteSpawn records one process start. Without a counter file every
// process is a "first spawn" (spawn = 1). With one, the FIRST spawn
// creates it exclusively and every later spawn finds it (spawn = 2): the
// respawn-altered describe of F4/F5/F6 and the "only the first process
// misbehaves" garbage law key on that.
func (d *detectorDouble) noteSpawn() {
	d.spawn = 1
	if d.spawnFile == "" {
		return
	}
	//nolint:gosec // TESTPLUGIN_SPAWN_FILE names a test fixture path the test itself supplies (the double only creates it exclusively)
	f, err := os.OpenFile(d.spawnFile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		d.spawn = 2 // the file exists: an earlier spawn created it
		return
	}
	_ = f.Close()
}

// describe answers detector.describe (ok=false = swallow the call).
func (d *detectorDouble) describe() (json.RawMessage, bool) {
	doc := d.lawfulDescribeDoc()
	if d.mode == "describe-garbage" {
		if g, ok := d.garbageDescribeDoc(doc); ok {
			doc = g
		}
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		return nil, false
	}
	if d.mode == "describe-garbage" && d.variant == "refines" {
		// G16d: the override must reach the host as the RAW character, not
		// as an escape (encoding/json would write \u202e).
		raw = bytes.ReplaceAll(raw, []byte(`\u202e`), []byte("\u202e"))
	}
	return raw, true
}

// lawfulDescribeDoc is the describe every well-formed mode answers.
func (d *detectorDouble) lawfulDescribeDoc() map[string]any {
	types := []any{map[string]any{
		"name": d.typeName(), "role": d.role, "confidence": "high", "strictness": "window", "warning": "",
	}}
	gen := d.generation
	if d.spawn > 1 {
		switch d.respawn {
		case "drop-type":
			types = []any{}
		case "extra-type":
			types = append(types, map[string]any{
				"name": "plugin:extra", "role": "primary", "confidence": "high", "strictness": "window", "warning": "",
			})
		case "bump-generation":
			gen = "2"
		}
	}
	det := map[string]any{
		"id":           d.slug,
		"name":         "Testplugin " + d.slug,
		"description":  "One defect per failing file (the test double).",
		"generation":   gen,
		"needs":        d.needs,
		"types":        types,
		"configSchema": nil,
	}
	if len(d.schema) > 0 {
		det["configSchema"] = d.schema
	}
	return map[string]any{"detectors": []any{det}}
}

// garbageDescribeDoc mutates the lawful describe into one refused shape
// (ok=false: unknown variant, the lawful describe stands).
func (d *detectorDouble) garbageDescribeDoc(doc map[string]any) (map[string]any, bool) {
	det := doc["detectors"].([]any)[0].(map[string]any)
	// The lawful describe carries exactly one type; the variants below
	// mutate it in place.
	typ := det["types"].([]any)[0].(map[string]any)
	otherRole := "suggest"
	if d.role == "suggest" {
		otherRole = "primary"
	}
	switch d.variant {
	// G13: the text caps (bytes, not runes) and the clean-text law.
	case "name-over-80":
		det["name"] = strings.Repeat("n", 81)
	case "name-over-80-multibyte":
		det["name"] = strings.Repeat("é", 41) // 41 runes, 82 bytes
	case "description-over-400":
		det["description"] = strings.Repeat("d", 401)
	case "warning-over-400":
		typ["warning"] = strings.Repeat("w", 401)
	case "name-newline":
		det["name"] = "Failing\nfile"
	case "name-tab":
		det["name"] = "Failing\tfile"
	case "name-rtl-override":
		det["name"] = "Failing \u202Efile" // U+202E right-to-left override
	case "description-bidi-isolate":
		det["description"] = "One \u2066defect per failing file." // U+2066 first strong isolate
	case "warning-rlm":
		typ["warning"] = "merges \u200Fgroups" // U+200F right-to-left mark
	case "name-al-mark":
		det["name"] = "Failing \u061Cfile" // U+061C arabic letter mark
	// Design 2.2: the set must equal the manifest's declaration.
	case "detectors-empty":
		doc["detectors"] = []any{}
	case "missing-type":
		det["types"] = []any{}
	case "type-outside-manifest":
		typ["name"] = "plugin:other"
	case "detector-outside-manifest":
		det["id"] = "other"
	// Design 2.2: the vocabularies.
	case "role-mismatch":
		typ["role"] = otherRole
	case "role-bogus":
		typ["role"] = "maybe"
	case "confidence-bogus":
		typ["confidence"] = "low"
	case "strictness-bogus":
		typ["strictness"] = "strict"
	case "need-unknown":
		det["needs"] = []any{"status", "hostname"}
	case "generation-empty":
		det["generation"] = ""
	case "generation-bad-chars":
		det["generation"] = "v1 beta"
	case "generation-too-long":
		det["generation"] = strings.Repeat("g", 33)
	case "schema-not-compiling":
		det["configSchema"] = map[string]any{"type": 12, "required": "x"}
	case "schema-oversize":
		det["configSchema"] = map[string]any{"type": "object", "description": strings.Repeat("s", detectorSchemaMax+16)}
	case "refines":
		// G16d: the value carries a right-to-left override and a long run;
		// the host must name the field and echo none of it.
		typ["refines"] = []any{"top\u202E" + strings.Repeat("r", 300)}
	// G16c: a 4 MiB detector id. The refusal detail must not carry it.
	case "id-huge":
		det["id"] = strings.Repeat("i", 4<<20)
	// G16h: design 2.2's added text law, one variant per class.
	case "name-line-separator":
		det["name"] = "Failing\u2028file"
	case "name-paragraph-separator":
		det["name"] = "Failing\u2029file"
	case "name-zero-width-space":
		det["name"] = "Failing\u200Bfile"
	case "name-zwnj":
		det["name"] = "Failing\u200Cfile"
	case "name-zwj":
		det["name"] = "Failing\u200Dfile"
	case "warning-word-joiner":
		typ["warning"] = "merges\u2060groups"
	case "description-invisible-times":
		det["description"] = "One\u2061defect per failing file."
	case "warning-invisible-plus":
		typ["warning"] = "a\u2062b"
	case "name-invisible-separator":
		det["name"] = "Failing\u2063file"
	case "name-bom":
		det["name"] = "\uFEFFFailing file"
	// G15: the describe's schema compile must be HERMETIC. The double
	// only NAMES the reference; it never reads the file or dials the URL
	// itself — whether the host does is the row's whole question.
	case "ref-external":
		det["configSchema"] = map[string]any{"$ref": os.Getenv("TESTPLUGIN_DETECTOR_SCHEMA_REF")}
	case "remote-dialect":
		det["configSchema"] = map[string]any{"$schema": os.Getenv("TESTPLUGIN_DETECTOR_SCHEMA_REF"), "type": "object"}
	default:
		return nil, false
	}
	return doc, true
}

// detectReq is one detector.detect request entry.
type detectReq struct {
	I         int    `json:"i"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	Trace     string `json:"trace"`
	StableKey string `json:"stableKey"`
}

type detectParams struct {
	Detector   string      `json:"detector"`
	Generation string      `json:"generation"`
	Requests   []detectReq `json:"requests"`
}

// detect answers one detector.detect call per the mode. Modes that
// leave the loop (wedge, crash) never return.
func (d *detectorDouble) detect(out *bufio.Writer, id *int64, params json.RawMessage) {
	d.calls++
	if d.reqLog != "" {
		if f, err := os.OpenFile(d.reqLog, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
			_, _ = f.Write(append(append([]byte(nil), params...), '\n'))
			_ = f.Close()
		}
	}
	var p detectParams
	_ = json.Unmarshal(params, &p)
	answer := func(result any) {
		respond(out, id, result)
		_ = out.Flush()
	}
	lawful := func() { answer(d.lawfulDetectResult(p.Generation, p.Requests, 0)) }

	switch d.mode {
	case "hang": // H1: never answers; keeps reading
		return
	case "late": // H2: the first answer goes out only once the NEXT call has arrived
		if d.held != nil {
			// The host sent this call only after it abandoned the held one,
			// so the held answer is late by construction, not by a clock:
			// it reaches the host while THIS call is the pending one.
			held := d.held
			d.held = nil
			respond(out, &held.id, d.keyedResult(held.gen, held.reqs, "late"))
			_ = out.Flush()
		}
		if d.calls == 1 {
			d.held = &heldDetect{id: *id, gen: p.Generation, reqs: p.Requests}
			return
		}
	case "progress-spam": // H3: progress notes must not extend the deadline (the first call)
		if d.calls > 1 {
			break
		}
		// The notes flow until the test releases the spam (after the call
		// returned, so they provably crossed the deadline) or the cap
		// passes — a host that let notes extend its deadline returns the
		// late answer at the cap instead of hanging.
		deadline := time.Now().Add(d.delay)
		percent := 0
		for !d.released() && time.Now().Before(deadline) {
			write(out, map[string]any{"jsonrpc": "2.0", "method": "progress", "params": map[string]any{
				"id": *id, "message": "still working", "percent": percent,
			}})
			_ = out.Flush()
			percent = (percent + 1) % 100
			time.Sleep(25 * time.Millisecond)
		}
		answer(d.keyedResult(p.Generation, p.Requests, "late-after-spam"))
		return
	case "wedge": // H4: alive but deaf; stdin is never read again
		waitUntilKilled()
	case "slow": // H6: lawful, after the configured delay
		time.Sleep(d.delay)
	case "crash": // F1: dies mid-detect on every call
		fmt.Fprintln(os.Stderr, "testplugin: simulated crash mid-detect")
		_ = out.Flush()
		os.Exit(1)
	case "crash-once": // P-10: the first call after the plugin's first spawn dies mid-call, exactly `crash`; every later call falls through to the lawful answer
		if d.calls == 1 && d.spawn < 2 {
			fmt.Fprintln(os.Stderr, "testplugin: simulated crash mid-detect")
			_ = out.Flush()
			os.Exit(1)
		}
	case "exit-after-answer": // the sent contract: the answer is on the wire, then the process is gone
		answer(d.lawfulDetectResult(p.Generation, p.Requests, 0))
		os.Exit(0)
	case "nondeterministic": // F3: the same input, a different Key per call
		answer(d.lawfulDetectResult(p.Generation, p.Requests, d.calls))
		return
	case "logflood": // G14: a log notification flood before a lawful answer
		for i := 0; i < d.logFlood; i++ {
			write(out, map[string]any{"jsonrpc": "2.0", "method": "log", "params": map[string]any{
				"level": "info", "message": fmt.Sprintf("flood line %d", i),
			}})
		}
		_ = out.Flush()
	case "garbage": // G1 to G11: the FIRST process's first answer misbehaves
		if d.calls == 1 && d.spawn < 2 {
			if d.variant == "oversize-line" { // G11: streamed, never buffered whole
				writeOversizeLine(out, *id)
				return
			}
			if raw, ok := d.garbageDetectRaw(*id, p); ok {
				_, _ = out.Write(raw)
				_ = out.Flush()
				return
			}
			answer(d.garbageDetectResult(p))
			return
		}
	}
	lawful()
}

// heldDetect is a detector.detect request the double read but has not
// answered: the late mode's first call (H2).
type heldDetect struct {
	id   int64
	gen  string
	reqs []detectReq
}

// keyedResult answers every request with the same Key (the late and
// post-spam answers carry a recognizable Key so a test can prove they
// were dropped).
func (d *detectorDouble) keyedResult(gen string, reqs []detectReq, key string) map[string]any {
	results := make([]any, 0, len(reqs))
	for i := range reqs {
		results = append(results, map[string]any{"i": i, "facts": []any{map[string]any{"type": d.typeName(), "key": key}}})
	}
	return map[string]any{"generation": gen, "results": results}
}

// lawfulDetectResult is the healthy double's answer: one owned fact per
// request, the Key derived from status + the first message line. salt
// > 0 suffixes the Key (the nondeterministic mode).
func (d *detectorDouble) lawfulDetectResult(gen string, reqs []detectReq, salt int) map[string]any {
	results := make([]any, 0, len(reqs))
	for i, r := range reqs {
		key := r.Status + "\n" + firstLine(r.Message) + "\n"
		if salt > 0 {
			key += "#" + strconv.Itoa(salt)
		}
		results = append(results, map[string]any{"i": i, "facts": []any{map[string]any{"type": d.typeName(), "key": key}}})
	}
	return map[string]any{"generation": gen, "results": results}
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// garbageDetectResult builds the garbage answers that are valid JSON
// frames (ok=false = the variant rides a raw line instead).
func (d *detectorDouble) garbageDetectResult(p detectParams) map[string]any {
	owned := func(key string) map[string]any { return map[string]any{"type": d.typeName(), "key": key} }
	fact := func(typ, key string) map[string]any { return map[string]any{"type": typ, "key": key} }
	one := func(i int, facts ...any) map[string]any { return map[string]any{"i": i, "facts": facts} }
	res := func(entries ...any) map[string]any {
		return map[string]any{"generation": p.Generation, "results": entries}
	}
	// The variants with an invalid and a valid result index the second
	// request; a shorter batch repeats index 0.
	second := 0
	if len(p.Requests) > 1 {
		second = 1
	}
	gen := p.Generation // G4: an echo that differs from whatever the request carried
	if gen == "2" {
		gen = "3"
	} else {
		gen = "2"
	}
	switch d.variant {
	case "results-missing": // G2
		return map[string]any{"generation": p.Generation}
	case "results-not-array": // G2
		return map[string]any{"generation": p.Generation, "results": "none"}
	case "facts-missing": // G2
		return res(map[string]any{"i": 0})
	case "facts-not-array": // G2
		return res(map[string]any{"i": 0, "facts": "x"})
	case "i-out-of-range": // G3
		return res(one(len(p.Requests), owned("k")))
	case "i-negative": // G3
		return res(one(-1, owned("k")))
	case "i-duplicate": // G3
		return res(one(0, owned("a")), one(0, owned("b")))
	case "i-non-integer": // G3
		return res(map[string]any{"i": 0.5, "facts": []any{owned("k")}})
	case "i-missing": // G3
		return res(map[string]any{"facts": []any{owned("k")}})
	case "generation-mismatch": // G4
		return map[string]any{"generation": gen, "results": d.lawfulDetectResult(p.Generation, p.Requests, 0)["results"]}
	case "oversize": // G5: lawful shape over the 4 MiB parse cap
		out := d.lawfulDetectResult(p.Generation, p.Requests, 0)
		out["results"].([]any)[0].(map[string]any)["pad"] = strings.Repeat("x", detectResponseCap+16)
		return out
	case "key-empty": // G6
		return res(one(0, owned("")), one(second, owned("ok-1")))
	case "key-too-long": // G6: 600 bytes
		return res(one(0, owned(strings.Repeat("k", 600))), one(second, owned("ok-1")))
	case "type-foreign": // G7: unknown, a builtin or a js: name
		return res(one(0, fact(d.factType, "k-0")), one(second, owned("ok-1")))
	case "too-many-facts": // G9: five facts, the first one lawful
		return res(one(0, owned("valid"), fact("plugin:f1", "a"), fact("plugin:f2", "b"), fact("plugin:f3", "c"), fact("plugin:f4", "d")),
			one(second, owned("ok-1")))
	case "type-twice": // G9: the owned type twice
		return res(one(0, owned("a"), owned("b")), one(second, owned("ok-1")))
	case "all-invalid": // G10: at least one answered, none valid
		entries := make([]any, 0, maxInt(len(p.Requests), 1))
		for i := 0; i < maxInt(len(p.Requests), 1); i++ {
			entries = append(entries, one(i, owned("")))
		}
		return res(entries...)
	}
	return d.lawfulDetectResult(p.Generation, p.Requests, 0)
}

// garbageDetectRaw builds the garbage answers that must reach the wire
// BYTE-EXACT: an invalid UTF-8 Key (G6; encoding/json would coerce the
// bad byte to U+FFFD), the escape forms that decode to U+FFFD or a NUL
// (G6: lawful, accepted) and the unterminated line over the framing
// ceiling (G11). ok=false = the variant is not a raw one.
func (d *detectorDouble) garbageDetectRaw(id int64, p detectParams) ([]byte, bool) {
	entry := func(i int, keyJSON string) string {
		return fmt.Sprintf(`{"i":%d,"facts":[{"type":%q,"key":%s}]}`, i, d.typeName(), keyJSON)
	}
	// A frame ends with its newline: without it the host's scanner sits
	// on an unterminated token until the pipe closes. (The oversize line
	// below is the one deliberate exception.)
	line := func(entries ...string) []byte {
		return []byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":{"generation":%q,"results":[%s]}}`+"\n",
			id, p.Generation, strings.Join(entries, ",")))
	}
	switch d.variant {
	case "non-json-line": // G1: the read loop kills the process
		return []byte("this is not json\n"), true
	case "key-invalid-utf8": // G6: judged on the RAW bytes, before decoding (encoding/json would coerce the byte to \ufffd)
		// An INTERPRETED literal: the byte 0xFF itself must reach the wire.
		return line(entry(0, "\"bad\xff\""), entry(1, `"ok-1"`)), true
	case "key-nul": // G6: a NUL inside a Key is lawful text
		return line(entry(0, `"a\u0000b"`), entry(1, `"ok-1"`)), true
	case "key-ufffd-escape": // G6: an escape decoding to U+FFFD is valid UTF-8
		return line(entry(0, `"a\udbffb"`), entry(1, `"b\ufffdc"`)), true
	}
	return nil, false
}

// writeOversizeLine writes one UNTERMINATED line over the host's 64 MiB
// framing ceiling (G11) straight to the pipe in chunks — the line is
// never buffered whole on the plugin side.
func writeOversizeLine(out *bufio.Writer, id int64) {
	_, _ = fmt.Fprintf(out, `{"jsonrpc":"2.0","id":%d,"result":"`, id)
	chunk := strings.Repeat("x", 256<<10)
	for written := 0; written < detectorWireLine+16; written += len(chunk) {
		_, _ = out.WriteString(chunk[:minInt(len(chunk), detectorWireLine+16-written)])
	}
	_ = out.Flush()
}

// --- the rules double (add-plugin-supplied-rules) ---
//
// The proposed-rules surface: TESTPLUGIN_RULES selects the behavior,
// TESTPLUGIN_RULES_GARBAGE the shape within the garbage behaviors, the
// file header documents every knob. The LAWFUL answer is deterministic:
// rule i carries a compiling pair, so two spawns of one plugin answer
// the same set (the idempotent-booking premise of a later zone).

type rulesDouble struct {
	mode    string
	variant string // TESTPLUGIN_RULES_GARBAGE
	field   string // TESTPLUGIN_RULES_FIELD (target-field)
	reqLog  string // TESTPLUGIN_RULES_REQUEST_LOG
	calls   int    // detector.rules calls seen
}

func newRulesDouble(mode, variant string) *rulesDouble {
	return &rulesDouble{
		mode:    mode,
		variant: variant,
		field:   envOr("TESTPLUGIN_RULES_FIELD", "targetDefectId"),
		reqLog:  os.Getenv("TESTPLUGIN_RULES_REQUEST_LOG"),
	}
}

// noteMethod appends one registration-time method name to the request
// log, in arrival order (the oracle of "once per spawn, after
// initialized, after the detector describe"). No log configured: a no-op.
func (r *rulesDouble) noteMethod(method string) {
	if r.reqLog == "" {
		return
	}
	//nolint:gosec // TESTPLUGIN_RULES_REQUEST_LOG names a test fixture path the test itself supplies (the double only appends to it)
	if f, err := os.OpenFile(r.reqLog, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		_, _ = f.Write([]byte(method + "\n"))
		_ = f.Close()
	}
}

// lawfulRule is rule i as the lawful answer carries it: a key and a
// pair, nothing else (a name and a description are refused by presence:
// the host keeps neither).
func lawfulRule(i int) map[string]any {
	return map[string]any{
		"key":       fmt.Sprintf("rule-%d", i),
		"messageRe": fmt.Sprintf("^timeout in step %d$", i),
		"traceRe":   fmt.Sprintf("at step-%d", i),
	}
}

// answer writes one detector.rules response per the mode. hang leaves
// the call unanswered and keeps reading.
func (r *rulesDouble) answer(out *bufio.Writer, id *int64) {
	r.calls++
	if r.mode == "hang" {
		return // never answers; the call budget bounds the spawn
	}
	respond(out, id, r.result(id))
	_ = out.Flush()
}

// result builds the answer document of the mode.
func (r *rulesDouble) result(id *int64) any {
	switch r.mode {
	case "garbage-structural":
		return r.garbageStructural(id)
	case "garbage-content":
		return r.garbageContent()
	case "target-field":
		rule := lawfulRule(1)
		rule[r.field] = refusedFieldValue(r.field)
		return map[string]any{"rules": []any{rule, lawfulRule(2)}}
	default: // ok, ok:N
		n := 1
		if strings.HasPrefix(r.mode, "ok:") {
			if v, err := strconv.Atoi(strings.TrimPrefix(r.mode, "ok:")); err == nil {
				n = v
			}
		}
		rules := make([]any, 0, n)
		for i := 1; i <= n; i++ {
			rules = append(rules, lawfulRule(i))
		}
		return map[string]any{"rules": rules}
	}
}

// refusedFieldValue is the value the target-field mode puts on the
// refused field: plausible, and irrelevant — the field's presence is
// what refuses the answer, the value is never echoed.
func refusedFieldValue(field string) any {
	switch field {
	case "autoMerge":
		return true
	case "priority":
		return 100
	case "mode":
		return "replace"
	case "name", "description":
		return "plugin text the host refuses to keep"
	default: // targetDefectId, target, defectId
		return "DFC-01HZZZZZZZZZZZZZZZZZZZZZZZ"
	}
}

// garbageStructural builds the answers the host must refuse WHOLE
// (design R-R2's structural list), one shape per variant. An unknown
// variant answers the lawful single rule.
func (r *rulesDouble) garbageStructural(id *int64) any {
	// rules builds the answer over its entries; called with none it is
	// {"rules": []} (a variadic called empty is nil, which would marshal
	// as null — a REFUSED shape, never this one).
	rules := func(entries ...any) map[string]any {
		if entries == nil {
			entries = []any{}
		}
		return map[string]any{"rules": entries}
	}
	switch r.variant {
	case "not-object": // a JSON array where the object should be
		return json.RawMessage("[]")
	case "rules-missing":
		return map[string]any{}
	case "rules-null":
		return map[string]any{"rules": nil}
	case "rules-not-list":
		return map[string]any{"rules": map[string]any{"key": "rule-1"}}
	case "too-many":
		entries := make([]any, 0, rulesPerAnswer+1)
		for i := 1; i <= rulesPerAnswer+1; i++ {
			entries = append(entries, lawfulRule(i))
		}
		return rules(entries...)
	case "duplicate-key":
		return rules(lawfulRule(1), lawfulRule(1))
	case "malformed-key":
		rule := lawfulRule(1)
		rule["key"] = "Bad_Key"
		return rules(rule)
	case "oversize": // lawful shape over the 4 MiB parse cap
		doc := rules(lawfulRule(1))
		doc["pad"] = strings.Repeat("x", rulesResponseCap+16)
		return doc
	}
	_ = id
	return rules(lawfulRule(1))
}

// garbageContent builds the answers whose SECOND entry (of three) is
// content garbage the host must DROP, leaving the first and the third
// (design R-R2's content list), plus the two lawful shapes the content
// law must not refuse: an unknown field (tolerated) and the empty list.
// all-dropped makes every entry garbage: the host must refuse. An
// unknown variant answers three lawful rules.
func (r *rulesDouble) garbageContent() any {
	// rules builds the answer over its entries; called with none it is
	// {"rules": []} (a variadic called empty is nil, which would marshal
	// as null — a REFUSED shape, never this one).
	rules := func(entries ...any) map[string]any {
		if entries == nil {
			entries = []any{}
		}
		return map[string]any{"rules": entries}
	}
	bad := lawfulRule(2)
	switch r.variant {
	case "regex-no-compile":
		bad["messageRe"] = "(unclosed"
		return rules(lawfulRule(1), bad, lawfulRule(3))
	case "regex-too-long":
		bad["messageRe"] = strings.Repeat("a", (2<<10)+1)
		return rules(lawfulRule(1), bad, lawfulRule(3))
	case "pair-empty":
		bad["messageRe"], bad["traceRe"] = "", ""
		return rules(lawfulRule(1), bad, lawfulRule(3))
	case "unknown-field": // LAWFUL: the wire tolerates what it does not know
		bad["future"] = map[string]any{"x": 1}
		return rules(lawfulRule(1), bad, lawfulRule(3))
	case "all-dropped":
		first, second := lawfulRule(1), lawfulRule(2)
		first["traceRe"], second["messageRe"] = "(", "["
		return rules(first, second)
	case "empty-list": // LAWFUL: the plugin proposes nothing this spawn
		return rules()
	}
	return rules(lawfulRule(1), lawfulRule(2), lawfulRule(3))
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
