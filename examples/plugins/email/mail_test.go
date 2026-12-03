package main

// mail_test.go — the send-side injection gate (adversarial, the
// notify-plane review's hard rule 4): the write-time recipient gate in
// the host is a distant rumor to the plugin (stored rows can predate it,
// DBs can be hand-edited), so the send path refuses injection carriers
// terminally and the header builder strips them defensively.

import (
	"strings"
	"testing"
)

func TestValidAddressAccepts(t *testing.T) {
	for _, addr := range []string{
		"ops@example.test",
		"a.b+c@sub.example.test",
		"x@127.0.0.1",
		"nobody@localhost",
	} {
		if err := validAddress(addr, "recipient"); err != nil {
			t.Errorf("validAddress(%q) = %v, want accepted", addr, err)
		}
	}
	// A quoted local part with an embedded space is RFC-legal but strict
	// front-half only: refuse (the space is a folding carrier).
	if err := validAddress(`"quoted local"@example.test`, "recipient"); err == nil {
		t.Error(`validAddress("quoted local"@…) accepted an embedded space`)
	}
}

func TestValidAddressRefusesInjection(t *testing.T) {
	cases := []struct {
		addr string
		want string
		note string
	}{
		{"a@x\r\nBcc: victim@evil.test", "control character", "CRLF header injection into DATA"},
		{"a@x\r\nRCPT TO:<victim@evil.test>", "control character", "CRLF SMTP command split"},
		{"a@x\nBcc: v@e.test", "control character", "bare LF variant"},
		{"a@x\rBcc: v@e.test", "control character", "bare CR variant"},
		{"a\x00@example.test", "control character", "NUL"},
		{"a\x7f@example.test", "control character", "DEL"},
		{"a\u0085b@example.test", "control character", "C1 NEL unicode trick"},
		{"a\u001b@example.test", "control character", "ESC"},
		{"a\u2028b@example.test", "non-ASCII", "unicode line separator"},
		{"café@example.test", "non-ASCII", "no SMTPUTF8"},
		{"ops @example.test", "whitespace", "space folds headers"},
		{"ops\t@example.test", "control character", "tab (folding WSP)"},
		{"a b@example.test", "whitespace", "interior space"},
		{"a@x@y", "not a valid address", "two @ signs"},
		{"@example.test", "not a valid address", "empty local"},
		{"ops@", "not a valid address", "empty domain"},
		{"no-at-sign.example.test", "not a valid address", "no @"},
		{strings.Repeat("a", 255) + "@example.test", "254", "RFC 5321 path limit"},
		{"", "empty", "empty recipient"},
	}
	for _, c := range cases {
		err := validAddress(c.addr, "recipient")
		if err == nil {
			t.Errorf("validAddress(%q) accepted (%s)", c.addr, c.note)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("validAddress(%q) = %q, want %q (%s)", c.addr, err, c.want, c.note)
		}
	}
}

// TestBuildMessageSanitizesHeaders drives the header builder DIRECTLY
// with hostile values (the send path refuses them earlier — this pins
// the last line of defense): no header line may start with one, and the
// CRLF carriers inside a value become spaces.
func TestBuildMessageSanitizesHeaders(t *testing.T) {
	msg := string(buildMessage(
		"from@example.test\r\nBcc: evil@e.test",
		"a@x\r\nBcc: victim@e.test",
		"run finished\r\nBcc: injected@e.test",
		"body line one\nbody line two"))

	lines := strings.Split(msg, "\r\n")
	for i, line := range lines {
		if i < 6 { // the header block (From/To/Subject/Date/Message-ID/MIME)
			for _, smuggled := range []string{"Bcc:", "Cc:", "RCPT"} {
				if strings.HasPrefix(strings.ToUpper(line), smuggled) {
					t.Fatalf("header line %d starts a smuggled header: %q", i, line)
				}
			}
		}
	}
	toLine := ""
	for _, line := range lines {
		if strings.HasPrefix(line, "To: ") {
			toLine = line
			break
		}
	}
	if toLine != "To: a@x  Bcc: victim@e.test" {
		t.Fatalf("To header = %q, want the sanitized single line", toLine)
	}
	// The body keeps its (legitimate) CRLF line breaks.
	if !strings.Contains(msg, "body line one\r\nbody line two") {
		t.Fatal("body line breaks mangled")
	}
}
