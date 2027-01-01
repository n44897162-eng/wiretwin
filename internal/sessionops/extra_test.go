package sessionops

import (
	"bytes"
	"compress/gzip"
	"strings"
	"testing"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/codec"
	"github.com/n44897162-eng/wiretwin/internal/model"
)

func gzipBytes(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestSliceTimeRangeOnly(t *testing.T) {
	src := openTestStore(t, "src.wt")
	sess, err := src.CreateSession("orders", "test")
	if err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	addExchange(t, src, sess.ID, "GET", "/api/one", "application/json", "application/json", nil, []byte(`{"n":1}`), base, 200)
	addExchange(t, src, sess.ID, "GET", "/api/two", "application/json", "application/json", nil, []byte(`{"n":2}`), base.Add(time.Second), 200)
	addExchange(t, src, sess.ID, "GET", "/api/three", "application/json", "application/json", nil, []byte(`{"n":3}`), base.Add(2*time.Second), 200)
	dst := openTestStore(t, "slice-time.wt")
	from := base.Add(time.Second)
	to := from
	sl, _, count, err := Slice(src, sess.ID, dst, SliceOptions{From: &from, To: &to})
	if err != nil || count != 1 || sl == nil {
		t.Fatalf("time-range slice count=%d err=%v", count, err)
	}
	exs, err := dst.ListExchanges(sl.ID)
	if err != nil || len(exs) != 1 || exs[0].Path != "/api/two" {
		t.Fatalf("unexpected sliced exchanges: %+v err=%v", exs, err)
	}
}

func TestMergeRejectsNoUsableInputs(t *testing.T) {
	dst := openTestStore(t, "merge-empty.wt")
	for _, inputs := range [][]MergeInput{nil, {}, {{}}} {
		if _, _, _, err := Merge(inputs, dst, "merged"); err == nil {
			t.Fatalf("Merge(%+v) should error", inputs)
		}
	}
}

func TestSanitizerBodyEncodedAndBinary(t *testing.T) {
	san, err := NewSanitizer(SanitizeRules{Regex: []RegexRule{{Name: "order", Pattern: `ORD-\d+`}}})
	if err != nil {
		t.Fatal(err)
	}
	gz := gzipBytes(t, []byte("hello ORD-1234"))
	out := san.Body(gz, "text/plain", "gzip")
	decoded, err := codec.Decode(out, "gzip")
	if err != nil || string(decoded) != "hello [REDACTED]" {
		t.Fatalf("encoded body not sanitized/re-encoded: decoded=%q err=%v", decoded, err)
	}
	unchangedGz := gzipBytes(t, []byte("hello world"))
	if got := san.Body(unchangedGz, "text/plain", "gzip"); !bytes.Equal(got, unchangedGz) {
		t.Fatal("encoded body with no changes should be returned byte-for-byte")
	}
	if got := san.Body([]byte("ORD-1234"), "text/plain", "gzip"); !bytes.Equal(got, []byte("ORD-1234")) {
		t.Fatal("undecodable encoded body should be returned unchanged")
	}
	bin := []byte("ORD-1234\x00\xff")
	if got := san.Body(bin, "application/octet-stream", ""); !bytes.Equal(got, bin) {
		t.Fatal("binary body should pass through")
	}
	if _, ok := decodeJSONValue([]byte(`{"a":1} trailing`)); ok {
		t.Fatal("decodeJSONValue should reject trailing data")
	}
}

func TestSanitizeRedactsPathAndTemplate(t *testing.T) {
	src := openTestStore(t, "raw-path.wt")
	sess, err := src.CreateSession("raw", "test")
	if err != nil {
		t.Fatal(err)
	}
	respBody := []byte(`{"ok":true}`)
	respHash, err := src.PutBlobBytes(respBody)
	if err != nil {
		t.Fatal(err)
	}
	ex := &model.Exchange{
		SessionID: sess.ID, Seq: 1, Method: "GET", Scheme: "http", Host: "example.test",
		Path: "/users/alice@example.com/profile", Template: "/users/alice@example.com/{id}",
		URL: "http://example.test/users/alice@example.com/profile", Protocol: model.ProtoHTTP, Status: 200,
		RequestHeaders: model.Headers{}, ResponseHeaders: model.Headers{"Content-Type": {"application/json"}},
		ResponseBodyHash: respHash, ResponseBodySize: int64(len(respBody)), ResponseContentType: "application/json",
		StartedAtNs: time.Now().UnixNano(), DurationNs: int64(time.Millisecond),
	}
	if err := src.CreateExchange(ex); err != nil {
		t.Fatal(err)
	}
	dst := openTestStore(t, "sanitized-path.wt")
	rules := SanitizeRules{Regex: []RegexRule{{Name: "email", Pattern: `alice@example\.com`}}}
	outSess, _, err := Sanitize(src, sess.ID, dst, "clean", rules)
	if err != nil {
		t.Fatal(err)
	}
	outExs, err := dst.ListExchanges(outSess.ID)
	if err != nil || len(outExs) != 1 {
		t.Fatalf("out exchanges=%d err=%v", len(outExs), err)
	}
	if strings.Contains(outExs[0].Path, "alice") || strings.Contains(outExs[0].Template, "alice") || strings.Contains(outExs[0].URL, "alice") {
		t.Fatalf("path/template/url not sanitized: %+v", outExs[0])
	}
}
