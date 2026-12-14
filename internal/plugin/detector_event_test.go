package plugin

// detector_event_test.go — detector.generation.activated joins the wire
// contract's closed set (openspec add-js-detector-runtime task 9, Zone E):
// a channel plugin may subscribe to the JS detector activation event —
// the org-scoped event whose default audience is the org's admins — and
// the two declarations (this map and notify.SubscribableEvents) stay
// mirrors by the wire-contract law.

import (
	"testing"
)

func TestManifestSubscribesDetectorGenerationActivated(t *testing.T) {
	if !SubscribableEvents["detector.generation.activated"] {
		t.Fatal("detector.generation.activated is not in the closed subscribable set — a channel plugin cannot name it")
	}
	m := Manifest{
		ID: "x.y", Name: "N", Version: "1.0.0", API: ">=1.0.0 <2.0.0",
		Entrypoint: "./x", Capabilities: []string{"observer:events"},
		Subscriptions: []string{"detector.generation.activated"},
	}
	if err := m.Validate(); err != nil {
		t.Fatalf("a manifest subscribing to the activation event must validate: %v", err)
	}
	if !m.SubscribesTo("detector.generation.activated") {
		t.Fatal("SubscribesTo(detector.generation.activated) = false")
	}
}
