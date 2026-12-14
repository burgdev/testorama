// Command email is Testorama's first-party email CHANNEL plugin
// (openspec: add-notifications, slice 3). It subscribes to the
// people-facing events (testrun.finished + the defect set), renders each
// routed notification, and sends it over SMTP — stdlib only, no
// Testorama imports (the wire contract is documented in
// docs/explanation/plugins.md; examples/plugins/hello is the full
// protocol reference).
//
// Configuration rides a NAMED CREDENTIAL (the imports.yaml pattern):
// plugins.yaml declares `credential: smtp` and a `credentials: smtp:`
// block; the host resolves the name and pushes the values over the
// private stdio wire (config.deliver) right after initialize — never
// through the manifest, never through the subprocess environment:
//
//	plugins:
//	  - id: testorama.email
//	    credential: smtp
//	credentials:
//	  smtp:
//	    host: smtp.example.test   # required
//	    port: "587"               # required
//	    username: ci              # optional (with password → SMTP AUTH PLAIN)
//	    password: hunter2         # optional
//	    from: testorama@example.test  # required (envelope + From:)
//
// The delivery address (RCPT TO) comes per-notification: the
// subscription's `recipient` field — the host never interprets it.
package main

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/smtp"
	"os"
	"strings"
	"sync"
	"time"
)

// identity mirrors plugin.yaml — the handshake result must agree with
// the manifest or the host refuses the plugin.
var (
	id      = "testorama.email"
	name    = "Email channel"
	version = "1.0.0"
	api     = "1.0.0" // MUST echo the api the host sent in initialize
	caps    = []string{"observer:events"}
)

// eventMessage / eventNotification mirror the event.deliver params shape
// (internal/plugin protocol.go — re-declared stdlib-only, like hello).
type eventMessage struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Project    string         `json:"project"`
	TestRun    string         `json:"testrun"`
	Actor      string         `json:"actor"`
	OccurredAt int64          `json:"occurred_at"`
	Payload    map[string]any `json:"payload"`
}

type eventNotification struct {
	SubscriptionID string `json:"subscription_id"`
	Audience       string `json:"audience"`
	Recipient      string `json:"recipient"`
	Digest         string `json:"digest"`
	BatchCount     int    `json:"batch_count"`
	Reason         string `json:"reason,omitempty"`
}

// smtpConfig is the resolved named credential (config.deliver).
type smtpConfig struct {
	name string
	vals map[string]string
}

var (
	cfgMu sync.Mutex
	cfg   *smtpConfig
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
			fmt.Fprintf(os.Stderr, "email: unreadable request: %v\n", err)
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
				if err := json.Unmarshal(req.Params, &p); err != nil {
					fmt.Fprintf(os.Stderr, "email: config.deliver: %v\n", err)
					continue
				}
				cfgMu.Lock()
				cfg = &smtpConfig{name: p.Name, vals: p.Values}
				cfgMu.Unlock()
				logf(out, "info", "credential %q delivered (%d values)", p.Name, len(p.Values))
			}
			continue
		}
		result, err := handle(req.Method, req.Params)
		if err != nil {
			write(out, frame{ID: *req.ID, Error: &rpcError{Code: -32001, Message: err.Error()}})
		} else {
			write(out, frame{ID: *req.ID, Result: result})
		}
		_ = out.Flush()
	}
}

// handle dispatches one request. The ack is load-bearing: accepted=false
// is a TERMINAL refusal the router audits as failed (bad address,
// unconfigured sink) — not an error it would retry pointlessly.
func handle(method string, params json.RawMessage) (any, error) {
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
		cfgMu.Lock()
		have := cfg != nil
		cfgMu.Unlock()
		if have {
			return map[string]any{"status": "ok"}, nil
		}
		return map[string]any{"status": "degraded", "detail": "no SMTP credential delivered (plugins.yaml credential: <name>)"}, nil

	case "event.deliver":
		var p struct {
			Event        eventMessage      `json:"event"`
			Notification eventNotification `json:"notification"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("event.deliver: bad params: %w", err)
		}
		if p.Notification.Recipient == "" {
			return map[string]any{"accepted": false,
				"detail": "subscription has no recipient (email address)"}, nil
		}
		if err := send(p.Event, p.Notification); err != nil {
			// A send failure is a channel refusal, not a protocol error:
			// the router audits it (and its retry policy decides).
			return map[string]any{"accepted": false, "detail": err.Error()}, nil
		}
		return map[string]any{"accepted": true, "detail": "sent"}, nil

	default:
		return nil, fmt.Errorf("method not found: %s", method)
	}
}

// send renders + delivers one notification over SMTP.
func send(ev eventMessage, nt eventNotification) error {
	cfgMu.Lock()
	c := cfg
	cfgMu.Unlock()
	if c == nil {
		return fmt.Errorf("no SMTP credential configured (plugins.yaml credential: <name>)")
	}
	host := c.vals["host"]
	port := c.vals["port"]
	from := c.vals["from"]
	if host == "" || port == "" || from == "" {
		return fmt.Errorf("credential %q needs host, port and from values", c.name)
	}
	addr := host + ":" + port
	var auth smtp.Auth
	if u := c.vals["username"]; u != "" {
		auth = smtp.PlainAuth("", u, c.vals["password"], host)
	}
	// The envelope is only as trustworthy as its addresses: the host
	// validates recipients at subscription write, but the plugin treats
	// that as a distant rumor — a stored row predating that gate, a
	// hand-edited DB, or a config typo all land here. Refuse (terminally
	// — retrying cannot fix an address) rather than sanitize-and-send:
	// a stripped address would mail the WRONG person.
	if err := validAddress(nt.Recipient, "recipient"); err != nil {
		return err
	}
	if err := validAddress(from, "from"); err != nil {
		return err
	}
	msg := buildMessage(from, nt.Recipient, renderSubject(ev, nt), renderBody(ev, nt))
	return smtp.SendMail(addr, auth, from, []string{nt.Recipient}, msg)
}

// validAddress enforces a strict ASCII addr-spec-ish shape (RFC 5321
// front-half + dot-atom domain, no quoting tricks, no SMTPUTF8 — the
// stdlib client does not negotiate it). Anything the SMTP conversation
// or the headers could misread — control characters, whitespace,
// non-ASCII, a second @, empty halves — is refused.
func validAddress(s, what string) error {
	if s == "" {
		return fmt.Errorf("%s is empty", what)
	}
	if len(s) > 254 { // RFC 5321 forward-path limit
		return fmt.Errorf("%s longer than 254 characters", what)
	}
	for _, r := range s {
		switch {
		case r < 0x20 || (r >= 0x7f && r <= 0x9f): // C0 + DEL + C1 (incl. NEL)
			return fmt.Errorf("%s carries control character %q", what, r)
		case r > 0x7e: // ASCII only — no SMTPUTF8
			return fmt.Errorf("%s carries non-ASCII character %q (SMTPUTF8 is not supported)", what, r)
		case r == ' ' || r == '\t':
			return fmt.Errorf("%s carries whitespace", what)
		}
	}
	local, domain, ok := strings.Cut(s, "@")
	if !ok || local == "" || domain == "" || strings.Contains(domain, "@") {
		return fmt.Errorf("%s %q is not a valid address (want local@domain)", what, s)
	}
	return nil
}

// buildMessage renders the RFC 5322 message (headers + body, CRLF).
// Every header value goes through headerSafe: control characters and
// Unicode line separators are replaced by spaces so no payload — a
// project id, a verdict, a recipient from a row that predates the
// write-time gate — can smuggle a header of its own into the DATA
// stream (a stripped CRLF cannot re-open a header line). Defense in
// depth: the send path already refuses such addresses and the subject
// is server-rendered, but the cost of the strip is zero and the cost of
// one injected Bcc: is not.
func buildMessage(from, to, subject, body string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\n", headerSafe(from))
	fmt.Fprintf(&b, "To: %s\r\n", headerSafe(to))
	fmt.Fprintf(&b, "Subject: %s\r\n", headerSafe(subject))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	fmt.Fprintf(&b, "Message-ID: <%s@email.testorama>\r\n", messageID())
	fmt.Fprintf(&b, "MIME-Version: 1.0\r\n")
	fmt.Fprintf(&b, "Content-Type: text/plain; charset=utf-8\r\n\r\n")
	b.WriteString(strings.ReplaceAll(body, "\n", "\r\n"))
	return []byte(b.String())
}

// headerSafe neutralizes header-injection carriers in one header value:
// CR, LF, C0/C1 controls and the Unicode line/paragraph separators
// become spaces (the header stays one line, structurally).
func headerSafe(s string) string {
	mapf := func(r rune) rune {
		if r < 0x20 || (r >= 0x7f && r <= 0x9f) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}
	return strings.Map(mapf, s)
}

// messageID mints an unguessable id (no counter state to maintain).
func messageID() string {
	var raw [12]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return fmt.Sprintf("%d-fallback", time.Now().UnixNano())
	}
	return hex.EncodeToString(raw[:]) + "." + fmt.Sprint(time.Now().Unix())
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

// logf emits the plugin→host "log" notification (method + params, no
// id — best-effort).
func logf(out *bufio.Writer, level, msg string, args ...any) {
	raw, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "method": "log",
		"params": map[string]any{"level": level, "message": fmt.Sprintf(msg, args...)}})
	_, _ = out.Write(append(raw, '\n'))
	_ = out.Flush()
}
