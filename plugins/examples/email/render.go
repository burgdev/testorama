package main

// render.go — notification → email text. Pure functions, tested in
// render_test.go; the wire/SMTP path lives in main.go. The plugin stays
// channel-generic: it renders WHAT the host routed (event + digest
// context) without knowing the routing rules.

import (
	"fmt"
	"sort"
	"strings"
)

// renderSubject renders the email subject for one delivery.
func renderSubject(ev eventMessage, nt eventNotification) string {
	verdict := ""
	if v, ok := ev.Payload["verdict"].(string); ok && v != "" {
		verdict = ": " + v
	}
	switch ev.Type {
	case "testrun.finished":
		return fmt.Sprintf("[Testorama][%s] testrun finished%s (%s)",
			ev.Project, verdict, digestTag(nt))
	case "defect.created", "defect.updated", "defect.state_changed":
		return fmt.Sprintf("[Testorama][%s] defect %s (%s)",
			ev.Project, ev.Type, digestTag(nt))
	default:
		return fmt.Sprintf("[Testorama][%s] %s (%s)", ev.Project, ev.Type, digestTag(nt))
	}
}

// renderBody renders the email body for one delivery.
func renderBody(ev eventMessage, nt eventNotification) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Testorama notification for %s\n\n", nt.Audience)
	if nt.Recipient != "" {
		// The audience's channel address (the To: header).
	}
	switch ev.Type {
	case "testrun.finished":
		renderFinished(&b, ev)
	case "defect.created", "defect.updated", "defect.state_changed":
		renderDefect(&b, ev)
	default:
		fmt.Fprintf(&b, "Event: %s\nRun: %s\n", ev.Type, ev.TestRun)
	}
	if nt.BatchCount > 1 {
		fmt.Fprintf(&b, "\nDigest: %d events folded into this notification (%s).\n",
			nt.BatchCount, nt.Digest)
	}
	if nt.Reason != "" && nt.Reason != "immediate" {
		fmt.Fprintf(&b, "Routing: %s.\n", nt.Reason)
	}
	return b.String()
}

// renderFinished renders a testrun.finished body from the canonical
// payload (reason + presented verdict + counters).
func renderFinished(b *strings.Builder, ev eventMessage) {
	fmt.Fprintf(b, "Test run finished.\n\n")
	fmt.Fprintf(b, "Project: %s\nRun: %s\n", ev.Project, ev.TestRun)
	if v, ok := ev.Payload["verdict"].(string); ok {
		fmt.Fprintf(b, "Verdict: %s\n", v)
	}
	if r, ok := ev.Payload["reason"].(string); ok {
		fmt.Fprintf(b, "Reason: %s\n", r)
	}
	if c, ok := ev.Payload["counters"].(map[string]any); ok {
		keys := make([]string, 0, len(c))
		for k := range c {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteString("\nCounters:\n")
		for _, k := range keys {
			fmt.Fprintf(b, "  %s: %v\n", k, c[k])
		}
	}
}

// renderDefect renders a defect-event body. The payload vocabulary is
// the triage plane's: {defect} for created/updated, {from,to} for
// state_changed.
func renderDefect(b *strings.Builder, ev eventMessage) {
	fmt.Fprintf(b, "Defect event: %s\n\nProject: %s\n", ev.Type, ev.Project)
	if d, ok := ev.Payload["defect"].(string); ok && d != "" {
		fmt.Fprintf(b, "Defect: %s\n", d)
	}
	if f, ok := ev.Payload["from"].(string); ok {
		if to, ok := ev.Payload["to"].(string); ok {
			fmt.Fprintf(b, "State: %s → %s\n", f, to)
		}
	}
	for _, k := range []string{"title", "severity", "actor"} {
		if v, ok := ev.Payload[k].(string); ok && v != "" {
			fmt.Fprintf(b, "%s: %s\n", strings.ToUpper(k[:1])+k[1:], v)
		}
	}
}

func digestTag(nt eventNotification) string {
	if nt.BatchCount > 1 {
		return fmt.Sprintf("%s digest, %d events", nt.Digest, nt.BatchCount)
	}
	return "immediate"
}
