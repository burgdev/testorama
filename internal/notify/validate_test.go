package notify

// validate_test.go — write-time shape refusals (the silent-never-fires
// failure modes) and the canonicalizing defaults.

import (
	"strings"
	"testing"
)

func TestValidateSubscription(t *testing.T) {
	valid := func() Subscription {
		return Subscription{
			Audience:  "user:admin",
			EventType: "testrun.finished",
			Channel:   "testorama.email",
			Recipient: "ops@example.test",
			Predicate: "verdict != passed",
			Digest:    DigestImmediate,
		}
	}
	cases := []struct {
		name  string
		mut   func(*Subscription)
		errIn string
	}{
		{"ok", func(*Subscription) {}, ""},
		{"ok wildcard", func(s *Subscription) { s.EventType = WildcardEvent }, ""},
		// add-case-collaboration slice 3.1: the comment trio joins the
		// subscribable set; membership events deliberately do NOT (yet).
		{"ok case comment created", func(s *Subscription) { s.EventType = "case.comment.created" }, ""},
		{"ok case comment edited", func(s *Subscription) { s.EventType = "case.comment.edited" }, ""},
		{"ok case comment deleted", func(s *Subscription) { s.EventType = "case.comment.deleted" }, ""},
		{"member events not subscribable", func(s *Subscription) { s.EventType = "case.member.added" }, "eventType"},
		{"ok per-run digest no predicate", func(s *Subscription) {
			s.Digest = DigestPerRun
			s.Predicate = ""
		}, ""},
		{"ok quiet hours", func(s *Subscription) { s.QuietStart, s.QuietEnd = 1320, 420 }, ""},
		{"bad audience", func(s *Subscription) { s.Audience = "everyone" }, "audience"},
		{"empty audience kind", func(s *Subscription) { s.Audience = "group:" }, "audience"},
		{"unknown audience kind", func(s *Subscription) { s.Audience = "team:qa" }, "audience"},
		{"bad event type", func(s *Subscription) { s.EventType = "testrun.aborted" }, "eventType"},
		{"missing event type", func(s *Subscription) { s.EventType = "" }, "eventType"},
		{"missing channel", func(s *Subscription) { s.Channel = "" }, "channel"},
		{"channel with space", func(s *Subscription) { s.Channel = "testo rama" }, "channel"},
		{"bad predicate", func(s *Subscription) { s.Predicate = "verdict ~= passed" }, "predicate"},
		{"bad digest", func(s *Subscription) { s.Digest = "weekly" }, "digest"},
		{"half quiet window", func(s *Subscription) { s.QuietStart = 600; s.QuietEnd = -1 }, "quietStart and quietEnd"},
		{"half quiet window (end only)", func(s *Subscription) { s.QuietStart = -1; s.QuietEnd = 600 }, "quietStart and quietEnd"},
		{"quiet out of range", func(s *Subscription) { s.QuietStart, s.QuietEnd = 1440, 200 }, "0–1439"},
		{"long recipient", func(s *Subscription) { s.Recipient = strings.Repeat("x", 513) }, "recipient"},

		// The injection gate (adversarial): a recipient is interpolated
		// into channel envelopes (To: headers, RCPT arguments, request
		// headers) — CRLF/control/whitespace shapes are refused at write,
		// whatever the channel.
		{"recipient CRLF header injection", func(s *Subscription) {
			s.Recipient = "ops@example.test\r\nBcc: victim@evil.test"
		}, "control character"},
		{"recipient LF command split", func(s *Subscription) {
			s.Recipient = "ops@example.test\nRCPT TO:<victim@evil.test"
		}, "control character"},
		{"recipient bare CR", func(s *Subscription) {
			s.Recipient = "ops@example.test\rBcc: v@e.test"
		}, "control character"},
		{"recipient NUL", func(s *Subscription) { s.Recipient = "ops\x00@evil.test" }, "control character"},
		{"recipient DEL", func(s *Subscription) { s.Recipient = "ops\x7f@example.test" }, "control character"},
		{"recipient C1 NEL unicode trick", func(s *Subscription) { s.Recipient = "ops\u0085@example.test" }, "control character"},
		{"recipient C1 ESC unicode trick", func(s *Subscription) { s.Recipient = "\u001bops@example.test" }, "control character"},
		{"recipient unicode line separator", func(s *Subscription) {
			s.Recipient = "ops\u2028@example.test"
		}, "line separator"},
		{"recipient unicode paragraph separator", func(s *Subscription) {
			s.Recipient = "ops\u2029b@x"
		}, "line separator"},
		{"recipient tab (header folding)", func(s *Subscription) {
			s.Recipient = "ops\t@example.test"
		}, "control character"},
		{"recipient space", func(s *Subscription) { s.Recipient = "ops @example.test" }, "whitespace"},
		{"recipient non-breaking space", func(s *Subscription) { s.Recipient = "ops\u00a0@example.test" }, "whitespace"},
		{"recipient vertical tab", func(s *Subscription) { s.Recipient = "ops\v@example.test" }, "control character"},
	}
	for _, c := range cases {
		s := valid()
		c.mut(&s)
		err := ValidateSubscription(&s)
		if c.errIn == "" {
			if err != nil {
				t.Errorf("%s: unexpected error: %v", c.name, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.errIn) {
			t.Errorf("%s: error %v, want substring %q", c.name, err, c.errIn)
		}
	}
}

func TestValidateSubscriptionDefaults(t *testing.T) {
	s := Subscription{Audience: "group:qa", EventType: WildcardEvent, Channel: "testorama.email"}
	if err := ValidateSubscription(&s); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if s.Digest != DigestImmediate {
		t.Errorf("digest default = %q, want immediate", s.Digest)
	}
	// An unset quiet window is the zero pair (0–0 = empty window, never
	// quiet); ValidateSubscription leaves it as written.
	// Whitespace canonicalization: the stored row carries trimmed values.
	s2 := Subscription{Audience: " user:admin ", EventType: " testrun.finished ", Channel: " testorama.email "}
	if err := ValidateSubscription(&s2); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if s2.Audience != "user:admin" || s2.EventType != "testrun.finished" || s2.Channel != "testorama.email" {
		t.Errorf("trimming: %+v", s2)
	}
}

// TestValidateRecipientChannelGeneric pins the gate's scope: it refuses
// INJECTION shapes for every channel, but stays channel-generic — the
// channel plugin owns its address grammar (the email plugin refuses
// non-addr-spec recipients at send; a future webhook channel may accept
// a URL). Non-ASCII outside the control/separator set is writable.
func TestValidateRecipientChannelGeneric(t *testing.T) {
	for _, ok := range []string{
		"ops@example.test",                   // plain
		"https://hooks.example.test/x/y%20z", // a webhook-recipient shape
		"café@example.test",                  // non-ASCII, not an injection carrier
		"",                                   // the channel decides (email refuses at send)
	} {
		if err := ValidateRecipient(ok); err != nil {
			t.Errorf("ValidateRecipient(%q) = %v, want accepted (channel-generic)", ok, err)
		}
	}
	for _, bad := range []string{
		"a@x\r\nb", "a@x\rb", "a@x\nb", "a\x00b", "a\x7fb", "a\u0085b",
		"a\u2028b", "a\u2029b", "a b", "a\tb", "a\vb", "a\fb",
	} {
		if err := ValidateRecipient(bad); err == nil {
			t.Errorf("ValidateRecipient(%q) accepted an injection carrier", bad)
		}
	}
}
