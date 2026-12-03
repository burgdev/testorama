package main

// render_test.go — the notification→email rendering: run-finished with
// counters, defect state transitions, digest folding, and the RFC 5322
// message shape the SMTP path sends.

import (
	"strings"
	"testing"
)

func finishedEvent() eventMessage {
	return eventMessage{
		ID: "e1", Type: "testrun.finished", Project: "demo", TestRun: "TR-1",
		Payload: map[string]any{
			"reason":  "explicit",
			"verdict": "failed",
			"counters": map[string]any{
				"passed": 8.0, "failed": 2.0, "newFails": 1.0,
			},
		},
	}
}

func TestRenderFinishedImmediate(t *testing.T) {
	ev := finishedEvent()
	nt := eventNotification{Audience: "user:admin", Recipient: "ops@example.test",
		Digest: "immediate", BatchCount: 1, Reason: "immediate"}

	subj := renderSubject(ev, nt)
	if subj != "[Testorama][demo] testrun finished: failed (immediate)" {
		t.Fatalf("subject = %q", subj)
	}
	body := renderBody(ev, nt)
	for _, want := range []string{"Project: demo", "Run: TR-1", "Verdict: failed",
		"Reason: explicit", "newFails: 1", "passed: 8"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "Digest:") {
		t.Errorf("immediate delivery must not carry digest boilerplate:\n%s", body)
	}
}

func TestRenderDigestContext(t *testing.T) {
	ev := finishedEvent()
	nt := eventNotification{Audience: "group:qa", Recipient: "qa@example.test",
		Digest: "per-run", BatchCount: 4, Reason: "per-run digest"}

	if got := renderSubject(ev, nt); got != "[Testorama][demo] testrun finished: failed (per-run digest, 4 events)" {
		t.Fatalf("subject = %q", got)
	}
	body := renderBody(ev, nt)
	if !strings.Contains(body, "4 events folded") || !strings.Contains(body, "per-run") {
		t.Fatalf("digest body:\n%s", body)
	}
	if !strings.Contains(body, "Routing: per-run digest.") {
		t.Fatalf("routing reason missing:\n%s", body)
	}
}

func TestRenderDefectStateChange(t *testing.T) {
	ev := eventMessage{ID: "e2", Type: "defect.state_changed", Project: "demo",
		Payload: map[string]any{"defect": "D-42", "from": "open", "to": "resolved",
			"title": "Login flaky on retry"}}
	nt := eventNotification{Audience: "group:qa", Recipient: "qa@example.test",
		Digest: "daily", BatchCount: 3, Reason: "daily digest"}

	subj := renderSubject(ev, nt)
	if subj != "[Testorama][demo] defect defect.state_changed (daily digest, 3 events)" {
		t.Fatalf("subject = %q", subj)
	}
	body := renderBody(ev, nt)
	for _, want := range []string{"Defect: D-42", "State: open → resolved", "Title: Login flaky on retry"} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q:\n%s", want, body)
		}
	}
}

func TestBuildMessage(t *testing.T) {
	msg := string(buildMessage("from@example.test", "to@example.test", "Subj é", "Line one\nLine two"))
	for _, want := range []string{
		"From: from@example.test\r\n",
		"To: to@example.test\r\n",
		"Subject: Subj é\r\n",
		"Date: ",
		"Message-ID: <",
		"Content-Type: text/plain; charset=utf-8\r\n",
		"\r\n\r\nLine one\r\nLine two",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("message missing %q:\n%s", want, msg)
		}
	}
}
