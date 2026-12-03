package plugin

// dispatch_logger_test.go: the pin of openspec fix-plugin-logger-carry
// (design R-L3): the two dispatchers carry the logger they are GIVEN,
// fall back to their host's when none was given, and never write a
// dead-letter warning through the process default.

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// TestDispatchersCarryTheGivenLogger: a dead-lettered submission's
// warning reaches the logger the dispatcher was given, or its host's
// when none was given, and no other. Three recorders (the given, the
// host's, the process default), two healthy started hosts over the host
// recorder (a transform plugin, an events plugin), the table
// {transform, event} x {given, none given}: one dispatcher per cell, its
// global in-flight budget filled by hand so the one submission
// dead-letters at the global budget deterministically, without a wire
// call (nothing drains the channel while no job is admitted; the lane
// worker blocks on an empty lane).
//
// SERIAL: this test swaps the process default logger for its duration
// and restores it in t.Cleanup. That is safe because NO test in this
// package calls t.Parallel() (a parallel test added later would race
// it). The swap is registered first, so it is undone LAST: t.Cleanup is
// LIFO, every dispatcher's Stop was registered after its host's, and
// the dispatchers stop before their hosts, the default coming back
// after both.
func TestDispatchersCarryTheGivenLogger(t *testing.T) {
	dflt := &syncBuffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(dflt, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	// Three DISTINCT loggers, so the reading can name the buffer the
	// warning reached and the two it did not. Each recorder is a
	// syncBuffer: the hosts' goroutines write theirs while the test
	// reads (a bare bytes.Buffer would race under -race).
	given := &syncBuffer{}
	givenLog := slog.New(slog.NewTextHandler(given, nil))
	host := &syncBuffer{}
	hostLog := slog.New(slog.NewTextHandler(host, nil))

	ctx := context.Background()

	// The transform host: the healthy testplugin, wired as
	// TestDispatchHealthyRoundTrip wires it, over the host recorder.
	tRoot := t.TempDir()
	writePlugin(t, tRoot, "tp", testPluginManifest, testPluginBin, "testplugin")
	tHost := NewHost(Options{
		Enabled: true, Dir: tRoot,
		Plugins: map[string]PluginOptions{"testorama.testplugin": {}},
	}, hostLog, nil)
	t.Cleanup(func() { tHost.Stop(context.Background()) })
	if err := tHost.Load(ctx); err != nil {
		t.Fatalf("transform host Load: %v", err)
	}
	if err := tHost.Start(ctx); err != nil {
		t.Fatalf("transform host Start: %v", err)
	}

	// The events host: the events-capable testplugin (TESTPLUGIN_EVENTS=1
	// is the env that reports the capability at the handshake), wired as
	// startEventHost wires it, over the same host recorder.
	evID := "testorama.evplugin"
	eRoot := t.TempDir()
	writePlugin(t, eRoot, "ev", eventManifest(evID, "testrun.finished"), testPluginBin, "testplugin")
	eHost := NewHost(Options{
		Enabled: true, Dir: eRoot,
		Plugins: map[string]PluginOptions{evID: {Env: map[string]string{"TESTPLUGIN_EVENTS": "1"}}},
	}, hostLog, nil)
	t.Cleanup(func() { eHost.Stop(context.Background()) })
	if err := eHost.Load(ctx); err != nil {
		t.Fatalf("events host Load: %v", err)
	}
	if err := eHost.Start(ctx); err != nil {
		t.Fatalf("events host Start: %v", err)
	}

	cells := []struct {
		name    string
		event   bool   // the event dispatcher (else the transform one)
		given   bool   // a logger passed (else nil: the host fallback)
		message string // the warning's text
	}{
		{"transform/given", false, true, "transform job dead-lettered"},
		{"transform/none given", false, false, "transform job dead-lettered"},
		{"event/given", true, true, "event delivery dead-lettered"},
		{"event/none given", true, false, "event delivery dead-lettered"},
	}
	for _, c := range cells {
		var log *slog.Logger
		if c.given {
			log = givenLog
		}
		var submit func() error
		var id string
		if c.event {
			d := NewEventDispatcher(eHost, EventDispatcherOptions{EnqueueTimeout: 20 * time.Millisecond}, log)
			t.Cleanup(func() { _ = d.Stop(context.Background()) })
			fillInflight(d.inflight)
			id = evID
			evt := "evt-" + c.name
			submit = func() error {
				_, err := d.Deliver(context.Background(), evID, mkParams("testrun.finished", evt))
				return err
			}
		} else {
			d := NewTransformDispatcher(tHost, TransformDispatcherOptions{EnqueueTimeout: 20 * time.Millisecond}, log)
			t.Cleanup(func() { _ = d.Stop(context.Background()) })
			fillInflight(d.inflight)
			hooks := d.TransformHooks()
			if len(hooks) != 1 {
				t.Fatalf("%s: %d transform hooks, want the one running plugin's", c.name, len(hooks))
			}
			id = hooks[0].ID()
			submit = func() error {
				return hooks[0].Apply(context.Background(), []model.Result{{Name: "r", Source: "r.json"}})
			}
		}

		// The reading runs over what THIS cell's submission wrote: the
		// recorders are shared (both hosts and both none-given cells
		// write `host`, both given cells `given`), so a cumulative read
		// would see an earlier cell's warning. Lengths before, suffixes
		// after.
		g0, h0, f0 := len(given.String()), len(host.String()), len(dflt.String())
		err := submit()
		got := map[string]string{
			"given":   given.String()[g0:],
			"host":    host.String()[h0:],
			"default": dflt.String()[f0:],
		}
		if !errors.Is(err, ErrDropped) || !strings.Contains(err.Error(), "global in-flight budget (") {
			t.Errorf("%s: want ErrDropped at the global in-flight budget, got %v", c.name, err)
			continue
		}
		want := "host"
		if c.given {
			want = "given"
		}
		if w := got[want]; !strings.Contains(w, c.message) {
			t.Errorf("%s: the warning reached the %s logger, want the %s one", c.name, reached(c.message, got), want)
		} else if !strings.Contains(w, "plugin="+id) || !strings.Contains(w, `reason="global in-flight budget (`) {
			t.Errorf("%s: the warning's attributes moved; want plugin=%s and the quoted reason, got %q", c.name, id, strings.TrimSpace(w))
		}
		for name, s := range got {
			if name != want && strings.Contains(s, "dead-lettered") {
				t.Errorf("%s: a dead-letter warning in the %s recorder, want the %s one alone", c.name, name, want)
			}
		}
	}

	// The ruling's "never the process default", once over all four cells.
	if lines := linesWith(dflt.String(), "dead-lettered"); lines != "" {
		t.Errorf("the default logger holds a dead-letter warning at the end, want none:\n%s", lines)
	}
}

// fillInflight fills a dispatcher's global in-flight channel to its
// capacity. The field is the package's own; nothing drains it while no
// job is admitted (the lane worker blocks on an empty lane), so the next
// submission fails at the global budget after EnqueueTimeout.
func fillInflight(ch chan struct{}) {
	for i := 0; i < cap(ch); i++ {
		ch <- struct{}{}
	}
}

// reached names the recorders holding the warning, for a failure line
// that says where it went ("the warning reached the default logger").
func reached(message string, got map[string]string) string {
	var names []string
	for _, name := range []string{"given", "host", "default"} {
		if strings.Contains(got[name], message) {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return "no"
	}
	return strings.Join(names, " and ")
}

// linesWith returns the lines of s holding sub, one per line; "" when none.
func linesWith(s, sub string) string {
	var out []string
	for _, line := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		if strings.Contains(line, sub) {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}
