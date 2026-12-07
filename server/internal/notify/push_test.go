package notify

import (
	"encoding/base64"
	"testing"
	"time"
)

func TestPushPayload(t *testing.T) {
	n := &Notifier{adminURL: "https://admin.test"}
	ref := &MonRef{ID: 4, Name: "API", Type: "http", Target: "https://api.test/health"}
	p := n.pushPayload(Message{Event: "down", Title: "API is down", Body: "HTTP 503 Service Unavailable\nmore", Monitor: ref,
		URL: "https://admin.test/monitors/4", Status: "down"})
	if p.Title != "API is down" || p.Body != "HTTP 503 Service Unavailable · api.test/health" || p.URL != "/m/monitors/4" || p.Tag != "monitor-4" {
		t.Fatalf("%+v", p)
	}

	inc := n.pushPayload(Message{Event: "incident", Title: "Incident: Errors (Investigating)", Label: "Incident · Investigating",
		Body: "Looking into it.", URL: "https://admin.test/incidents/9", At: time.Now()})
	if inc.Body != "Incident · Investigating · Looking into it." || inc.URL != "/m/incidents/9" || inc.Tag != "incident-9" {
		t.Fatalf("%+v", inc)
	}

	for _, s := range SampleMessages("https://admin.test", "https://status.test", time.Now()) {
		p := n.pushPayload(s)
		if p.Title == "" || p.URL == "" || len(p.Title) > 125 {
			t.Fatalf("%+v", p)
		}
		if p.Title[:6] != "Test: " {
			t.Fatalf("sample not marked as test: %q", p.Title)
		}
	}
	// Apple rejects topics that aren't valid base64 (BadWebPushTopic):
	// every tag must give 24 base64url characters that decode.
	seen := map[string]bool{}
	for _, tag := range []string{"monitor-1", "monitor-4", "monitor-12", "incident-1", "abcdefghijklmnopqrstuvwxyz0123456789-_!"} {
		topic := pushTopic(tag)
		if len(topic) != 24 || seen[topic] {
			t.Fatalf("topic %q for %q", topic, tag)
		}
		if _, err := base64.RawURLEncoding.DecodeString(topic); err != nil {
			t.Fatalf("topic %q for %q is not base64url: %v", topic, tag, err)
		}
		seen[topic] = true
	}
	if pushTopic("monitor-4") != pushTopic("monitor-4") || pushTopic("") != "" {
		t.Fatal("topic must be stable, and empty for no tag")
	}
}
