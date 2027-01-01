package exporter

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/n44897162-eng/wiretwin/internal/infer"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/proxy"
	"github.com/n44897162-eng/wiretwin/internal/redact"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

func TestGeneratePostmanAndReimportRoundTrip(t *testing.T) {
	dir := t.TempDir()
	st, err := storage.Open(filepath.Join(dir, "src.wt"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	sess, err := st.CreateSession("orders", "test")
	if err != nil {
		t.Fatal(err)
	}
	reqB := []byte(`{"product_id":"prod_1"}`)
	respB := []byte(`{"id":"ord_1001","status":"created"}`)
	reqH, _ := st.PutBlobBytes(reqB)
	respH, _ := st.PutBlobBytes(respB)
	if err := st.CreateExchange(&model.Exchange{
		SessionID: sess.ID, Seq: 1, Method: "POST", Scheme: "http", Host: "127.0.0.1:18101", Path: "/api/v1/orders",
		URL: "http://127.0.0.1:18101/api/v1/orders", Protocol: model.ProtoHTTP, Status: 201,
		RequestHeaders: model.Headers{"Content-Type": {"application/json"}}, ResponseHeaders: model.Headers{"Content-Type": {"application/json"}},
		RequestBodyHash: reqH, ResponseBodyHash: respH, RequestBodySize: int64(len(reqB)), ResponseBodySize: int64(len(respB)),
		RequestContentType: "application/json", ResponseContentType: "application/json", StartedAtNs: 1000, DurationNs: 5_000_000,
	}); err != nil {
		t.Fatal(err)
	}
	a, err := infer.AnalyzeAndSave(st, sess.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	files, err := GenerateFiles(st, sess.ID, a, nil, "postman")
	if err != nil {
		t.Fatalf("GenerateFiles postman failed: %v", err)
	}
	raw := files["postman_collection.json"]
	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		t.Fatalf("invalid postman JSON: %v", err)
	}
	pmPath := filepath.Join(dir, "out.postman_collection.json")
	if err := os.WriteFile(pmPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	st2, err := storage.Open(filepath.Join(dir, "reimport.wt"))
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
	red, _ := redact.New("mask", nil)
	sess2, err := proxy.ImportPostman(st2, pmPath, red, "reimport")
	if err != nil {
		t.Fatalf("reimport failed: %v", err)
	}
	exs, _ := st2.ListExchanges(sess2.ID)
	if len(exs) != 1 || exs[0].Method != "POST" || exs[0].Status != 201 {
		t.Fatalf("unexpected reimported exchanges: %+v", exs)
	}
}
