package proxy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/n44897162-eng/wiretwin/internal/redact"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

func TestPostmanImportNestedFoldersAndVars(t *testing.T) {
	dir := t.TempDir()
	pmFile := filepath.Join(dir, "orders.postman_collection.json")
	raw := `{
  "info": {
    "name": "Orders API",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "variable": [
    {"key": "baseUrl", "value": "http://127.0.0.1:18101"}
  ],
  "item": [
    {
      "name": "Products",
      "item": [
        {
          "name": "Get Product",
          "request": {
            "method": "GET",
            "header": [{"key": "Accept", "value": "application/json"}],
            "url": "{{baseUrl}}/api/v1/products/prod_1?currency=USD"
          },
          "response": [
            {
              "name": "200 OK",
              "code": 200,
              "header": [{"key": "Content-Type", "value": "application/json"}],
              "body": "{\"id\":\"prod_1\",\"price\":49.5}"
            }
          ]
        }
      ]
    },
    {
      "name": "Create Order",
      "request": {
        "method": "POST",
        "header": [{"key": "Content-Type", "value": "application/json"}],
        "body": {"mode": "raw", "raw": "{\"product_id\":\"prod_1\"}", "options": {"raw": {"language": "json"}}},
        "url": {"raw": "{{baseUrl}}/api/v1/orders", "host": ["{{baseUrl}}"], "path": ["api", "v1", "orders"]}
      },
      "response": [
        {
          "name": "201 Created",
          "code": 201,
          "header": [{"key": "Content-Type", "value": "application/json"}],
          "body": "{\"id\":\"ord_1001\",\"status\":\"created\"}"
        }
      ]
    }
  ]
}`
	if err := os.WriteFile(pmFile, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := storage.Open(filepath.Join(dir, "pm.wt"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	red, _ := redact.New("mask", nil)
	sess, err := ImportPostman(st, pmFile, red, "")
	if err != nil {
		t.Fatalf("ImportPostman failed: %v", err)
	}
	exs, err := st.ListExchanges(sess.ID)
	if err != nil || len(exs) != 2 {
		t.Fatalf("expected 2 imported exchanges, got %d (err=%v)", len(exs), err)
	}
	if exs[0].Method != "GET" || exs[0].Path != "/api/v1/products/prod_1" || exs[0].Status != 200 {
		t.Fatalf("unexpected first exchange: %+v", exs[0])
	}
	if exs[1].Method != "POST" || exs[1].Path != "/api/v1/orders" || exs[1].Status != 201 {
		t.Fatalf("unexpected second exchange: %+v", exs[1])
	}
}
