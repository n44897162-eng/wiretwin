package proxy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/n44897162-eng/wiretwin/internal/redact"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

func TestParseByteSizeRejectsInvalidValues(t *testing.T) {
	for _, in := range []string{"NaN", "Inf", "+Inf", "-1", "abc", "1e309MB", "999999999999999999999"} {
		if v, err := ParseByteSize(in); err == nil {
			t.Fatalf("ParseByteSize(%q)=%d, want error", in, v)
		}
	}
}

func TestHARImportRootURLNormalizesPath(t *testing.T) {
	har := map[string]any{
		"log": map[string]any{
			"version": "1.2",
			"entries": []any{
				map[string]any{
					"startedDateTime": "2026-01-01T00:00:00Z",
					"time":            1,
					"request": map[string]any{
						"method": "GET", "url": "https://example.test", "httpVersion": "HTTP/1.1", "headers": []any{},
					},
					"response": map[string]any{
						"status": 200, "statusText": "OK", "httpVersion": "HTTP/1.1",
						"headers": []any{map[string]any{"name": "Content-Type", "value": "text/plain"}},
						"content": map[string]any{"size": 2, "mimeType": "text/plain", "text": "ok"},
					},
					"timings": map[string]any{"wait": 1},
				},
			},
		},
	}
	raw, err := json.Marshal(har)
	if err != nil {
		t.Fatal(err)
	}
	harPath := filepath.Join(t.TempDir(), "root.har")
	if err := os.WriteFile(harPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := storage.Open(filepath.Join(t.TempDir(), "har-root.wt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	red, err := redact.New("hmac", []byte("salt"))
	if err != nil {
		t.Fatal(err)
	}
	sess, err := ImportHAR(st, harPath, red, "root")
	if err != nil {
		t.Fatal(err)
	}
	list, err := st.ListExchanges(sess.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("imported exchanges=%d err=%v", len(list), err)
	}
	if list[0].Path != "/" || list[0].URL != "https://example.test/" {
		t.Fatalf("root URL not normalized: path=%q url=%q", list[0].Path, list[0].URL)
	}
}
