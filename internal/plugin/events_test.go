package plugin

// events_test.go — the event-delivery hook + dispatcher (openspec:
// add-notifications, slice 1). Runs against the REAL testplugin
// subprocess: a healthy events-capable plugin acks (or refuses) an
// event.deliver, a hung one exercises the same bounded-admission / drop /
// graceful-drain discipline as the transform dispatcher.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// eventManifest builds an events-capable manifest subscribing to subs.
func eventManifest(id string, subs ...string) string {
	var b strings.Builder
	// Caps must match what the testplugin reports with TESTPLUGIN_EVENTS=1
	// (the host enforces manifest/handshake capability parity).
	fmt.Fprintf(&b, "\nid: %s\nname: Testplugin\nversion: 1.0.0\n"+
		"api: \">=1.0.0 <2.0.0\"\nentrypoint: ./testplugin\n"+
		"capabilities: [hook:results.transform, provider:results.format, provider:defects.template, hook:requests.gate, observer:events]\n"+
		"formats: [testplugin.fmt]\n"+
		"transforms:\n  - hook: transform_results\n    fail: fail-open\n"+
		"subscriptions:\n", id)
	for _, s := range subs {
		fmt.Fprintf(&b, "  - %s\n", s)
	}
	return b.String()
}

// mkParams builds one event.deliver payload for eventType.
func mkParams(eventType, eventID string) EventDeliverParams {
	return EventDeliverParams{
		Event: EventMessage{
			ID: eventID, Type: eventType, Project: "proj1", TestRun: "run1",
			Actor: "system", OccurredAt: 1,
			Payload: map[string]any{"verdict": "failed", "counters": map[string]any{"newFails": 2}},
		},
		Notification: EventNotification{
			SubscriptionID: "sub1", Audience: "user:u1",
			Recipient: "ops@example.com", Digest: "immediate",
		},
	}
}

// startEventHost loads + starts a host over one events plugin and returns it.
func startEventHost(t *testing.T, id string, env map[string]string, subs ...string) *Host {
	t.Helper()
	h := newHost(t, map[string]PluginOptions{id: {Env: env}}, func(root string) {
		writePlugin(t, root, "ev", eventManifest(id, subs...), testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return h
}

type delResult struct {
	res EventDeliverResult
	err error
}

func deliverAsync(d *EventDispatcher, id, eventType, eventID string) <-chan delResult {
	ch := make(chan delResult, 1)
	go func() {
		r, e := d.Deliver(context.Background(), id, mkParams(eventType, eventID))
		ch <- delResult{r, e}
	}()
	return ch
}

// TestManifestSubscriptionsValidate: subscriptions require the events
// capability, reject unknown/duplicate event types, and accept the
// canonical set.
func TestManifestSubscriptionsValidate(t *testing.T) {
	base := Manifest{
		ID: "x.y", Name: "N", Version: "1.0.0", API: ">=1.0.0 <2.0.0",
		Entrypoint: "./x",
	}
	t.Run("without events cap", func(t *testing.T) {
		m := base
		m.Capabilities = []string{"hook:results.transform"}
		m.Subscriptions = []string{"testrun.finished"}
		if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "capability") {
			t.Fatalf("want capability error, got %v", err)
		}
	})
	t.Run("unknown event", func(t *testing.T) {
		m := base
		m.Capabilities = []string{"observer:events"}
		m.Subscriptions = []string{"testrun.exploded"}
		if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "not a subscribable") {
			t.Fatalf("want unknown-event error, got %v", err)
		}
	})
	t.Run("duplicate", func(t *testing.T) {
		m := base
		m.Capabilities = []string{"observer:events"}
		m.Subscriptions = []string{"testrun.finished", "testrun.finished"}
		if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "twice") {
			t.Fatalf("want duplicate error, got %v", err)
		}
	})
	t.Run("valid set", func(t *testing.T) {
		m := base
		m.Capabilities = []string{"observer:events"}
		m.Subscriptions = []string{"testrun.finished", "defect.created", "defect.state_changed"}
		if err := m.Validate(); err != nil {
			t.Fatalf("valid subscriptions rejected: %v", err)
		}
		if !m.SubscribesTo("defect.created") || m.SubscribesTo("defect.resolved") {
			t.Fatalf("SubscribesTo wrong")
		}
	})
	// add-case-collaboration slice 3.1: the comment trio joins the wire
	// contract (mirroring notify.SubscribableEvents); membership events do
	// not. A plugin may subscribe to comment events without any run scope.
	t.Run("case comment trio", func(t *testing.T) {
		m := base
		m.Capabilities = []string{"observer:events"}
		m.Subscriptions = []string{"case.comment.created", "case.comment.edited", "case.comment.deleted"}
		if err := m.Validate(); err != nil {
			t.Fatalf("case comment subscriptions rejected: %v", err)
		}
		if !m.SubscribesTo("case.comment.created") {
			t.Fatal("SubscribesTo(case.comment.created) = false")
		}
		m.Subscriptions = []string{"case.member.added"}
		if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "not a subscribable") {
			t.Fatalf("want unknown-event error, got %v", err)
		}
	})
}

// TestPluginEventDeliverRoundTrip: a healthy events plugin subscribed to
// testrun.finished acks the delivery, and the pushed params (event +
// routing context) land verbatim in its sink — the router's audit depends
// on this ack being load-bearing.
func TestPluginEventDeliverRoundTrip(t *testing.T) {
	sink := filepath.Join(t.TempDir(), "events.log")
	id := "testorama.evplugin"
	h := startEventHost(t, id, map[string]string{
		"TESTPLUGIN_EVENTS": "1", "TESTPLUGIN_EVENTLOG": sink,
	}, "testrun.finished", "defect.created")
	d := NewEventDispatcher(h, EventDispatcherOptions{}, nil)
	t.Cleanup(func() { _ = d.Stop(context.Background()) })

	res, err := d.Deliver(context.Background(), id, mkParams("testrun.finished", "evt-1"))
	if err != nil {
		t.Fatalf("Deliver: %v", err)
	}
	if !res.Accepted {
		t.Fatalf("Accepted = false, want true (healthy channel ack)")
	}
	raw, rerr := os.ReadFile(sink) //nolint:gosec // G304: the test's own temp dir joined with the constant events.log, the event log the test handed its plugin through the environment (fix-lint-gosec, R-LG-4)
	if rerr != nil {
		t.Fatalf("read sink: %v", rerr)
	}
	for _, want := range []string{`"evt-1"`, `"testrun.finished"`, `"ops@example.com"`, `"sub1"`} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("sink missing %s\n%s", want, raw)
		}
	}
	if st := h.Statuses()[0]; st.Pending != 0 || st.Dropped != 0 {
		t.Fatalf("counters after healthy delivery: pending %d dropped %d, want 0/0", st.Pending, st.Dropped)
	}
}

// TestPluginEventDeliverRefusal: a terminal channel refusal (bad address,
// unconfigured sink) comes back Accepted=false with a detail and NO error
// — the router audits it as failed, never retries it as a hold.
func TestPluginEventDeliverRefusal(t *testing.T) {
	id := "testorama.evplugin"
	h := startEventHost(t, id, map[string]string{
		"TESTPLUGIN_EVENTS": "1", "TESTPLUGIN_REFUSE": "1",
	}, "testrun.finished")
	d := NewEventDispatcher(h, EventDispatcherOptions{}, nil)
	t.Cleanup(func() { _ = d.Stop(context.Background()) })

	res, err := d.Deliver(context.Background(), id, mkParams("testrun.finished", "evt-1"))
	if err != nil {
		t.Fatalf("refusal must not be a transport error, got %v", err)
	}
	if res.Accepted {
		t.Fatalf("Accepted = true, want false (terminal refusal)")
	}
	if res.Detail == "" {
		t.Fatalf("refusal must carry a detail for the audit trail")
	}
}

// TestPluginEventDeliverNotSubscriber: delivering an event the plugin did
// not subscribe to errors (a typo'd/absent subscription must not read as
// delivered). Mirrors EventSubscribers' subscription gate.
func TestPluginEventDeliverNotSubscriber(t *testing.T) {
	id := "testorama.evplugin"
	h := startEventHost(t, id, map[string]string{"TESTPLUGIN_EVENTS": "1"}, "defect.created")
	d := NewEventDispatcher(h, EventDispatcherOptions{}, nil)
	t.Cleanup(func() { _ = d.Stop(context.Background()) })

	_, err := d.Deliver(context.Background(), id, mkParams("testrun.finished", "evt-1"))
	if err == nil || !strings.Contains(err.Error(), "not a running subscriber") {
		t.Fatalf("want not-a-subscriber error, got %v", err)
	}
}

// TestPluginEventSubscribersFilter: EventSubscribers returns only running
// plugins subscribed to the type, while EventCapabilityPlugins returns
// every events-capable plugin regardless of subscription.
func TestPluginEventSubscribersFilter(t *testing.T) {
	h := newHost(t, map[string]PluginOptions{
		"testorama.a": {Env: map[string]string{"TESTPLUGIN_EVENTS": "1"}},
		"testorama.b": {Env: map[string]string{"TESTPLUGIN_EVENTS": "1"}},
	}, func(root string) {
		writePlugin(t, root, "a", eventManifest("testorama.a", "testrun.finished"), testPluginBin, "testplugin")
		writePlugin(t, root, "b", eventManifest("testorama.b", "defect.created"), testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}

	subs := h.EventSubscribers("testrun.finished")
	if len(subs) != 1 || subs[0].ID() != "testorama.a" {
		t.Fatalf("testrun.finished subscribers = %v, want [testorama.a]", ids(subs))
	}
	if all := h.EventCapabilityPlugins(); len(all) != 2 {
		t.Fatalf("EventCapabilityPlugins = %v, want both", ids(all))
	}
}

func ids(hooks []EventHook) []string {
	out := make([]string, len(hooks))
	for i, h := range hooks {
		out[i] = h.ID()
	}
	return out
}

// TestPluginEventDispatcherDrops: against a hung plugin, one delivery
// occupies the worker, one fills the queue (cap 1), the third drops at
// admission within the enqueue budget — the same per-plugin backpressure
// the transform lane has. Dropped is accounted; Pending settles to 0.
func TestPluginEventDispatcherDrops(t *testing.T) {
	id := "testorama.evplugin"
	// Tight per-plugin timeout so the hung wire call returns within budget.
	h := newHost(t, map[string]PluginOptions{id: {
		Env:     map[string]string{"TESTPLUGIN_EVENTS": "1", "TESTPLUGIN_MODE": "hang"},
		Timeout: 300 * time.Millisecond,
	}}, func(root string) {
		writePlugin(t, root, "ev", eventManifest(id, "testrun.finished"), testPluginBin, "testplugin")
	})
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("Start (hang completes handshake): %v", err)
	}
	d := NewEventDispatcher(h, EventDispatcherOptions{
		QueuePerPlugin: 1, MaxInFlight: 4, EnqueueTimeout: 50 * time.Millisecond,
		DrainTimeout: 5 * time.Second,
	}, nil)
	t.Cleanup(func() { _ = d.Stop(context.Background()) })

	pendingIs := func(n int) bool { return h.Statuses()[0].Pending == n }
	r1 := deliverAsync(d, id, "testrun.finished", "1")
	waitUntil(t, 2*time.Second, func() bool { return pendingIs(1) }, "delivery 1 admitted")
	r2 := deliverAsync(d, id, "testrun.finished", "2")
	waitUntil(t, 2*time.Second, func() bool { return pendingIs(2) }, "delivery 2 queued")

	start := time.Now()
	_, err3 := d.Deliver(context.Background(), id, mkParams("testrun.finished", "3"))
	if el := time.Since(start); el > 2*time.Second {
		t.Fatalf("drop took %s — admission must bound it near EnqueueTimeout", el)
	}
	if !errors.Is(err3, ErrDropped) {
		t.Fatalf("delivery 3: want ErrDropped, got %T %v", err3, err3)
	}
	<-r1
	<-r2
	if st := h.Statuses()[0]; st.Dropped < 1 {
		t.Fatalf("Dropped = %d, want ≥1 (dead-letter accounting)", st.Dropped)
	}
	waitUntil(t, 2*time.Second, func() bool { return pendingIs(0) }, "all deliveries settled")
}

// TestPluginEventDispatcherStopIdempotent: Stop drains, closes admission
// (post-stop Deliver fails fast), and a repeat Stop converges on nil.
func TestPluginEventDispatcherStopIdempotent(t *testing.T) {
	id := "testorama.evplugin"
	h := startEventHost(t, id, map[string]string{"TESTPLUGIN_EVENTS": "1"}, "testrun.finished")
	d := NewEventDispatcher(h, EventDispatcherOptions{}, nil)

	if _, err := d.Deliver(context.Background(), id, mkParams("testrun.finished", "1")); err != nil {
		t.Fatalf("Deliver before stop: %v", err)
	}
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if _, err := d.Deliver(context.Background(), id, mkParams("testrun.finished", "2")); err == nil {
		t.Fatalf("post-stop Deliver must fail")
	}
	if err := d.Stop(context.Background()); err != nil {
		t.Fatalf("second Stop: %v", err)
	}
}
