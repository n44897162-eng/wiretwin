package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/n44897162-eng/wiretwin/internal/diff"
)

func TestWebhookSSRFGuards(t *testing.T) {
	if _, err := ValidateWebhookURL("http://169.254.169.254/latest/meta-data", true); err == nil {
		t.Fatal("metadata link-local IP must always be blocked even with AllowPrivate")
	}
	if _, err := ValidateWebhookURL("http://127.0.0.1:9999/hook", false); err == nil {
		t.Fatal("loopback IP must be blocked when AllowPrivate=false")
	}
	if _, err := ValidateWebhookURL("file:///etc/passwd", true); err == nil {
		t.Fatal("non-http scheme must be rejected")
	}
}

func TestWebhookSendJSONAndSlack(t *testing.T) {
	var gotBody []byte
	var gotCT string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCT = r.Header.Get("Content-Type")
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ev := EventFromDiff(&diff.Result{
		SessionName: "orders",
		TargetA:     "http://v1",
		TargetB:     "http://v2",
		Summary:     diff.Summary{HealthScore: 70, Regressions: 2, Breaking: 1, NoiseMasked: 5},
		Findings: []diff.Finding{
			{Category: diff.CatTypeDrift, Method: "GET", Path: "$.price", Message: "number -> string"},
		},
	})

	// Blocked without AllowPrivate on loopback.
	if err := Send(context.Background(), Options{URL: srv.URL, Format: "json", AllowPrivate: false}, ev); err == nil {
		t.Fatal("expected loopback send to fail when AllowPrivate=false")
	}

	// Succeeds with AllowPrivate=true in Slack format.
	if err := Send(context.Background(), Options{URL: srv.URL, Format: "slack", AllowPrivate: true}, ev); err != nil {
		t.Fatalf("Send slack failed: %v", err)
	}
	if gotCT != "application/json" {
		t.Fatalf("unexpected content-type: %q", gotCT)
	}
	var parsed map[string]any
	if err := json.Unmarshal(gotBody, &parsed); err != nil {
		t.Fatalf("invalid slack json: %v", err)
	}
	txt, _ := parsed["text"].(string)
	if !strings.Contains(txt, "REGRESSION") || !strings.Contains(txt, "$.price") {
		t.Fatalf("unexpected slack text: %q", txt)
	}
}
