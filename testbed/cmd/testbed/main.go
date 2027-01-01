package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"github.com/n44897162-eng/wiretwin/internal/grpcproto"
)

//go:embed approval.proto
var approvalProtoSrc string

func uuid() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func nowISO() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func newMeta() map[string]any {
	return map[string]any{
		"request_id": uuid(),
		"trace_id":   uuid(),
		"timestamp":  nowISO(),
		"epoch_ms":   time.Now().UnixMilli(),
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-Id", uuid())
	w.Header().Set("X-Trace-Id", uuid())
	w.Header().Set("ETag", `"`+uuid()+`"`)
	w.Header().Set("X-Runtime", fmt.Sprintf("%.2f", 0.15+float64(time.Now().UnixNano()%400)/1000.0))
	w.Header().Set("X-Powered-By", "WireTwin-Testbed")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// ---------------- Orders REST service ----------------

type orderItem struct {
	ID        string  `json:"id"`
	ProductID string  `json:"product_id"`
	Qty       int     `json:"qty"`
	UnitPrice float64 `json:"unit_price"`
	Subtotal  float64 `json:"subtotal"`
}

type order struct {
	ID          string
	CustomerID  string
	Status      string
	Price       float64
	Items       []orderItem
	Recipient   string
	Address     string
	City        string
	Zip         string
	Country     string
	CreatedAt   string
	UpdatedAt   string
	PaidAt      *string
	CancelledAt *string
	OmitZip     bool
	Seq         int64
}

type ordersSvc struct {
	v2      bool
	pii     bool
	mu      sync.Mutex
	seq     int64
	orders  map[string]*order
	bySeq   []*order
	product map[string]map[string]any
}

func newOrdersSvc(v2 bool) *ordersSvc {
	return &ordersSvc{
		v2: v2, seq: 1000, orders: map[string]*order{},
		product: map[string]map[string]any{
			"prod_tail":   {"id": "prod_tail", "name": "Tail Latency Widget", "price": 99.0, "currency": "CNY", "stock": 42, "rating": 4.8, "tags": []string{"widget", "latency"}},
			"prod_basic":  {"id": "prod_basic", "name": "Basic Causality Cable", "price": 49.5, "currency": "CNY", "stock": 120, "rating": 4.6, "tags": []string{"cable", "basic"}},
			"prod_bundle": {"id": "prod_bundle", "name": "WireTwin Starter Bundle", "price": 129.5, "currency": "CNY", "stock": 30, "rating": 4.9, "tags": []string{"bundle", "starter"}},
		},
	}
}

func (s *ordersSvc) priceFor(productID string) float64 {
	if p, ok := s.product[productID]; ok {
		if f, ok := p["price"].(float64); ok {
			return f
		}
	}
	return 10.0
}

func (s *ordersSvc) orderMap(o *order, meta map[string]any) map[string]any {
	items := make([]any, 0, len(o.Items))
	for _, it := range o.Items {
		items = append(items, map[string]any{
			"id": it.ID, "product_id": it.ProductID, "qty": it.Qty, "unit_price": it.UnitPrice, "subtotal": it.Subtotal,
		})
	}
	shipping := map[string]any{"recipient": o.Recipient, "address": o.Address, "city": o.City, "country": o.Country}
	if !(s.v2 && o.OmitZip) {
		shipping["zip"] = o.Zip
	}
	m := map[string]any{
		"id": o.ID, "customer_id": o.CustomerID, "status": o.Status, "currency": "CNY", "items": items,
		"shipping": shipping, "created_at": o.CreatedAt, "updated_at": o.UpdatedAt, "meta": meta,
	}
	if s.v2 {
		m["price"] = strconv.FormatFloat(o.Price, 'f', 2, 64)
	} else {
		m["price"] = o.Price
	}
	if o.PaidAt != nil {
		m["paid_at"] = *o.PaidAt
	}
	if o.CancelledAt != nil {
		m["cancelled_at"] = *o.CancelledAt
	}
	return m
}

func (s *ordersSvc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/health" {
		writeJSON(w, 200, map[string]any{"status": "ok", "service": "orders", "variant": map[bool]string{true: "v2", false: "v1"}[s.v2]})
		return
	}
	segs := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if r.URL.Path == "/api/v1/orders" {
		switch r.Method {
		case http.MethodPost:
			s.create(w, r)
		case http.MethodGet:
			s.list(w, r)
		default:
			writeJSON(w, 405, map[string]any{"error": "method_not_allowed", "meta": newMeta()})
		}
		return
	}
	if len(segs) == 4 && segs[0] == "api" && segs[1] == "v1" && segs[2] == "orders" {
		if r.Method != http.MethodGet {
			writeJSON(w, 405, map[string]any{"error": "method_not_allowed", "meta": newMeta()})
			return
		}
		s.get(w, r, segs[3])
		return
	}
	if len(segs) == 5 && segs[0] == "api" && segs[1] == "v1" && segs[2] == "orders" {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]any{"error": "method_not_allowed", "meta": newMeta()})
			return
		}
		switch segs[4] {
		case "cancel":
			s.cancel(w, r, segs[3])
		case "pay":
			s.pay(w, r, segs[3])
		default:
			writeJSON(w, 404, map[string]any{"error": "not_found", "meta": newMeta()})
		}
		return
	}
	if len(segs) == 4 && segs[0] == "api" && segs[1] == "v1" && segs[2] == "products" && r.Method == http.MethodGet {
		s.getProduct(w, r, segs[3])
		return
	}
	writeJSON(w, 404, map[string]any{"error": "not_found", "path": r.URL.Path, "meta": newMeta()})
}

func (s *ordersSvc) create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CustomerID string `json:"customer_id"`
		Items      []struct {
			ProductID string `json:"product_id"`
			Qty       int    `json:"qty"`
		} `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "invalid_request", "message": err.Error(), "meta": newMeta()})
		return
	}
	if req.CustomerID == "" {
		req.CustomerID = "cust_demo"
	}
	if len(req.Items) == 0 {
		req.Items = append(req.Items, struct {
			ProductID string `json:"product_id"`
			Qty       int    `json:"qty"`
		}{ProductID: "prod_bundle", Qty: 1})
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	seq := s.seq
	now := nowISO()
	o := &order{
		ID: fmt.Sprintf("ord_%d", seq), CustomerID: req.CustomerID, Status: "created",
		Recipient: "WireTwin Demo", Address: "100 Causality Road", City: "Shanghai", Zip: "200000", Country: "CN",
		CreatedAt: now, UpdatedAt: now, Seq: seq, OmitZip: s.v2 && seq%3 == 2,
	}
	for i, it := range req.Items {
		qty := it.Qty
		if qty <= 0 {
			qty = 1
		}
		unit := s.priceFor(it.ProductID)
		sub := float64(qty) * unit
		o.Price += sub
		o.Items = append(o.Items, orderItem{
			ID: fmt.Sprintf("item_%d_%d", seq, i+1), ProductID: it.ProductID, Qty: qty, UnitPrice: unit, Subtotal: sub,
		})
	}
	s.orders[o.ID] = o
	s.bySeq = append(s.bySeq, o)
	w.Header().Set("Location", "/api/v1/orders/"+o.ID)
	writeJSON(w, http.StatusCreated, s.orderMap(o, newMeta()))
}

func (s *ordersSvc) get(w http.ResponseWriter, r *http.Request, id string) {
	s.mu.Lock()
	o := s.orders[id]
	s.mu.Unlock()
	if o == nil {
		writeJSON(w, 404, map[string]any{"error": "order_not_found", "id": id, "meta": newMeta()})
		return
	}
	writeJSON(w, 200, s.orderMap(o, newMeta()))
}

func (s *ordersSvc) cancel(w http.ResponseWriter, r *http.Request, id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o := s.orders[id]
	if o == nil {
		writeJSON(w, 404, map[string]any{"error": "order_not_found", "id": id, "meta": newMeta()})
		return
	}
	if o.Status == "paid" {
		writeJSON(w, 409, map[string]any{"error": "order_already_paid", "message": "paid orders cannot be cancelled", "meta": newMeta()})
		return
	}
	now := nowISO()
	o.Status = "cancelled"
	o.CancelledAt = &now
	o.UpdatedAt = now
	writeJSON(w, 200, s.orderMap(o, newMeta()))
}

func (s *ordersSvc) pay(w http.ResponseWriter, r *http.Request, id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o := s.orders[id]
	if o == nil {
		writeJSON(w, 404, map[string]any{"error": "order_not_found", "id": id, "meta": newMeta()})
		return
	}
	if o.Status == "cancelled" && !s.v2 {
		writeJSON(w, 409, map[string]any{"error": "order_cancelled", "message": "cancelled orders cannot be paid", "meta": newMeta()})
		return
	}
	if o.Status == "paid" {
		writeJSON(w, 409, map[string]any{"error": "order_already_paid", "message": "order is already paid", "meta": newMeta()})
		return
	}
	now := nowISO()
	o.Status = "paid"
	o.PaidAt = &now
	o.UpdatedAt = now
	writeJSON(w, 200, s.orderMap(o, newMeta()))
}

func (s *ordersSvc) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	customer := q.Get("customer_id")
	limit := 50
	if v, err := strconv.Atoi(q.Get("limit")); err == nil && v > 0 && v <= 100 {
		limit = v
	}
	sortParam := q.Get("sort")
	if sortParam == "" {
		sortParam = "id_desc"
	}
	s.mu.Lock()
	var list []*order
	for i := len(s.bySeq) - 1; i >= 0; i-- {
		o := s.bySeq[i]
		if customer != "" && o.CustomerID != customer {
			continue
		}
		list = append(list, o)
		if len(list) >= limit {
			break
		}
	}
	if s.v2 && len(list) > 0 {
		list = list[:len(list)-1]
	}
	items := make([]any, 0, len(list))
	for _, o := range list {
		items = append(items, s.orderMap(o, map[string]any{"created_at": o.CreatedAt}))
	}
	s.mu.Unlock()
	writeJSON(w, 200, map[string]any{"items": items, "total": len(items), "next_cursor": nil, "sort": sortParam, "meta": newMeta()})
}

func (s *ordersSvc) getProduct(w http.ResponseWriter, r *http.Request, id string) {
	time.Sleep(2 * time.Millisecond)
	if s.v2 && id == "prod_tail" {
		time.Sleep(45 * time.Millisecond)
	}
	p, ok := s.product[id]
	if !ok {
		p = map[string]any{"id": id, "name": "Product " + id, "price": 19.9, "currency": "CNY", "stock": 10, "rating": 4.5, "tags": []string{"synthetic"}}
	}
	out := make(map[string]any, len(p)+1)
	for k, v := range p {
		out[k] = v
	}
	out["meta"] = newMeta()
	if s.pii {
		out["contact"] = map[string]any{
			"email": "support@wiretwin.test",
			"phone": "+8613800138000",
			"card":  "4111111111111111",
		}
		out["debug"] = map[string]any{
			"api_key": "sk-wiretwin1234567890abcdef",
			"jwt":     "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJ3aXJldHdpbiJ9.abcdefghijklmnop",
		}
	}
	writeJSON(w, 200, out)
}

// ---------------- OpenAI-compatible SSE AI gateway ----------------

type aiSvc struct {
	v2 bool
}

func (s *aiSvc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/health" {
		writeJSON(w, 200, map[string]any{"status": "ok", "service": "ai", "variant": map[bool]string{true: "v2", false: "v1"}[s.v2]})
		return
	}
	if r.URL.Path != "/v1/chat/completions" || r.Method != http.MethodPost {
		writeJSON(w, 404, map[string]any{"error": "not_found", "meta": newMeta()})
		return
	}
	var req struct {
		Model         string `json:"model"`
		Stream        bool   `json:"stream"`
		StreamOptions struct {
			IncludeUsage bool `json:"include_usage"`
		} `json:"stream_options"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "invalid_request", "message": err.Error(), "meta": newMeta()})
		return
	}
	if req.Model == "" {
		req.Model = "gpt-wiretwin"
	}
	prompt := ""
	for _, m := range req.Messages {
		if strings.EqualFold(m.Role, "user") {
			prompt = m.Content
		}
	}
	low := strings.ToLower(prompt)
	scenario := "normal"
	switch {
	case strings.Contains(low, "chunk-only"):
		scenario = "chunk-only"
	case strings.Contains(low, "utf8"):
		scenario = "utf8"
	case strings.Contains(low, "done-check"):
		scenario = "done-check"
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("X-Request-Id", uuid())
	w.Header().Set("X-Trace-Id", uuid())
	w.Header().Set("ETag", `"`+uuid()+`"`)
	w.Header().Set("X-Runtime", fmt.Sprintf("%.2f", 0.2+float64(time.Now().UnixNano()%500)/1000.0))
	w.Header().Set("X-Powered-By", "WireTwin-Testbed")
	w.WriteHeader(200)
	flusher, _ := w.(http.Flusher)
	flush := func() {
		if flusher != nil {
			flusher.Flush()
		}
	}

	// TTFT: bug 8 adds +60ms in v2.
	time.Sleep(6 * time.Millisecond)
	if s.v2 {
		time.Sleep(60 * time.Millisecond)
	}
	id := "chatcmpl-" + uuid()
	created := time.Now().Unix()
	model := req.Model
	writeMap := func(v map[string]any) {
		b, _ := json.Marshal(v)
		fmt.Fprintf(w, "data: %s\n\n", b)
		flush()
	}
	writeRaw := func(payload []byte) {
		_, _ = w.Write([]byte("data: "))
		_, _ = w.Write(payload)
		_, _ = w.Write([]byte("\n\n"))
		flush()
	}
	chunkMap := func(delta map[string]any, finish any) map[string]any {
		return map[string]any{
			"id": id, "object": "chat.completion.chunk", "created": created, "model": model,
			"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}},
		}
	}
	writeMap(chunkMap(map[string]any{"role": "assistant"}, nil))
	time.Sleep(3 * time.Millisecond)

	includeUsage := req.StreamOptions.IncludeUsage || scenario == "done-check"
	omitDone := s.v2 && scenario == "done-check"

	writeChunks := func(chunks []string) {
		for _, ch := range chunks {
			writeMap(chunkMap(map[string]any{"content": ch}, nil))
			time.Sleep(3 * time.Millisecond)
		}
	}
	writeInvalidChunk := func(raw string) {
		payload := fmt.Sprintf(`{"id":%q,"object":"chat.completion.chunk","created":%d,"model":%q,"choices":[{"index":0,"delta":{"content":"%s"},"finish_reason":null}]}`, id, created, model, raw)
		writeRaw([]byte(payload))
		time.Sleep(3 * time.Millisecond)
	}

	switch scenario {
	case "chunk-only":
		text := "分包边界不应产生误报。"
		if s.v2 {
			writeChunks([]string{"分包边界", "不应产生", "误报。"})
		} else {
			writeChunks([]string{"分包", "边界", "不应", "产生", "误报。"})
		}
		_ = text
	case "utf8":
		if s.v2 {
			// Bug 7: truncate a 3-byte Chinese character at a chunk boundary, producing real mojibake.
			writeChunks([]string{"中文多字节"})
			writeInvalidChunk(string([]byte("界")[:2]) + "测试")
			writeChunks([]string{"成功。"})
		} else {
			writeChunks([]string{"中文", "多字节", "边界", "测试", "成功。"})
		}
	case "done-check":
		if s.v2 {
			writeChunks([]string{"流式终止", "帧检查", "通过。"})
		} else {
			writeChunks([]string{"流式", "终止帧", "检查", "通过。"})
		}
	default:
		if s.v2 {
			// Bug 6: chunk boundaries differ AND a real semantic replacement is injected.
			writeChunks([]string{"你好", "，世界！Wire", "Twin 流式", "网关已降级。"})
		} else {
			writeChunks([]string{"你好，", "世界！", "WireTwin ", "流式网关", "工作正常。"})
		}
	}
	writeMap(chunkMap(map[string]any{}, "stop"))
	if includeUsage {
		writeMap(map[string]any{
			"id": id, "object": "chat.completion.chunk", "created": created, "model": model, "choices": []any{},
			"usage": map[string]any{"prompt_tokens": 12, "completion_tokens": 8, "total_tokens": 20},
		})
	}
	if !omitDone {
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
		flush()
	}
}

// ---------------- Collaborative WebSocket rooms ----------------

type wsClient struct {
	conn *websocket.Conn
	user string
	room string
	mu   sync.Mutex
}

func (c *wsClient) sendText(v any) error {
	b, _ := json.Marshal(v)
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	return c.conn.WriteMessage(websocket.TextMessage, b)
}

func (c *wsClient) sendBinary(b []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	return c.conn.WriteMessage(websocket.BinaryMessage, b)
}

type wsRoom struct {
	seq      int
	users    map[string]bool
	messages []string
	conns    map[*wsClient]bool
}

type collabSvc struct {
	v2    bool
	mu    sync.Mutex
	rooms map[string]*wsRoom
}

func newCollabSvc(v2 bool) *collabSvc {
	return &collabSvc{v2: v2, rooms: map[string]*wsRoom{}}
}

func (s *collabSvc) room(name string) *wsRoom {
	r := s.rooms[name]
	if r == nil {
		r = &wsRoom{users: map[string]bool{}, conns: map[*wsClient]bool{}}
		s.rooms[name] = r
	}
	return r
}

func (r *wsRoom) sortedUsers() []string {
	out := make([]string, 0, len(r.users))
	for u := range r.users {
		out = append(out, u)
	}
	sort.Strings(out)
	return out
}

func (s *collabSvc) broadcast(roomName string, v any) {
	s.mu.Lock()
	r := s.rooms[roomName]
	var conns []*wsClient
	if r != nil {
		for c := range r.conns {
			conns = append(conns, c)
		}
	}
	s.mu.Unlock()
	for _, c := range conns {
		_ = c.sendText(v)
	}
}

func (s *collabSvc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/health" {
		writeJSON(w, 200, map[string]any{"status": "ok", "service": "collab", "variant": map[bool]string{true: "v2", false: "v1"}[s.v2]})
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/ws/rooms/") {
		writeJSON(w, 404, map[string]any{"error": "not_found", "meta": newMeta()})
		return
	}
	roomName := strings.TrimPrefix(r.URL.Path, "/ws/rooms/")
	roomName = strings.Trim(roomName, "/")
	if roomName == "" {
		writeJSON(w, 400, map[string]any{"error": "room_required"})
		return
	}
	user := r.URL.Query().Get("user")
	if user == "" {
		user = "alice"
	}
	up := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	conn, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := &wsClient{conn: conn, user: user, room: roomName}
	s.mu.Lock()
	rm := s.room(roomName)
	rm.conns[client] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		if r2 := s.rooms[roomName]; r2 != nil {
			delete(r2.conns, client)
		}
		s.mu.Unlock()
		_ = conn.Close()
	}()

	_ = client.sendText(map[string]any{
		"type": "welcome", "room": roomName, "user": user, "seq": 0,
		"server_time": nowISO(), "nonce": uuid(),
	})
	for {
		mt, data, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseNoStatusReceived) {
				_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(2*time.Second))
			}
			return
		}
		if mt != websocket.TextMessage {
			_ = client.sendText(map[string]any{"type": "error", "code": "binary_not_supported", "message": "client messages must be JSON text", "server_time": nowISO(), "nonce": uuid()})
			continue
		}
		var msg map[string]any
		if err := json.Unmarshal(data, &msg); err != nil {
			_ = client.sendText(map[string]any{"type": "error", "code": "invalid_json", "message": err.Error(), "server_time": nowISO(), "nonce": uuid()})
			continue
		}
		typ, _ := msg["type"].(string)
		switch typ {
		case "join":
			s.mu.Lock()
			rm.users[user] = true
			rm.seq++
			seq := rm.seq
			users := rm.sortedUsers()
			s.mu.Unlock()
			ev := map[string]any{"type": "presence", "room": roomName, "users": users, "server_time": nowISO(), "nonce": uuid()}
			if !s.v2 {
				ev["seq"] = seq
			}
			s.broadcast(roomName, ev)
		case "chat":
			text, _ := msg["text"].(string)
			s.mu.Lock()
			rm.messages = append(rm.messages, text)
			rm.seq++
			seq := rm.seq
			s.mu.Unlock()
			ev := map[string]any{
				"type": "chat", "room": roomName, "from": user, "text": text, "ts": time.Now().UnixMilli(),
				"server_time": nowISO(), "nonce": uuid(),
			}
			if !s.v2 {
				ev["seq"] = seq
			}
			s.broadcast(roomName, ev)
		case "snapshot":
			s.mu.Lock()
			seq := rm.seq
			users := rm.sortedUsers()
			msgs := append([]string(nil), rm.messages...)
			s.mu.Unlock()
			payload := buildSnapshot(roomName, seq, users, msgs)
			if s.v2 && len(payload) > 16 {
				// Bug 12: silently truncate binary snapshot payload.
				payload = payload[:len(payload)-16]
			}
			_ = client.sendBinary(payload)
		case "ping":
			_ = client.sendText(map[string]any{"type": "pong"})
		case "explode":
			_ = client.sendText(map[string]any{
				"type": "error", "code": "bad_op", "message": "unsupported operation: explode",
				"server_time": nowISO(), "nonce": uuid(),
			})
			if s.v2 {
				// Bug 11: unexpected 1011 close triggered by a specific operation.
				client.mu.Lock()
				_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseInternalServerErr, "unexpected operation"), time.Now().Add(2*time.Second))
				client.mu.Unlock()
				return
			}
		default:
			_ = client.sendText(map[string]any{"type": "error", "code": "unknown_type", "message": "unknown message type: " + typ, "server_time": nowISO(), "nonce": uuid()})
		}
	}
}

func buildSnapshot(room string, seq int, users, messages []string) []byte {
	obj := map[string]any{"room": room, "seq": seq, "users": users, "messages": messages}
	body, _ := json.Marshal(obj)
	digest := sha256.Sum256(body)
	obj["digest"] = hex.EncodeToString(digest[:])
	body, _ = json.Marshal(obj)
	out := make([]byte, 8+len(body))
	copy(out[0:4], []byte("WTS1"))
	binary.BigEndian.PutUint32(out[4:8], uint32(len(body)))
	copy(out[8:], body)
	return out
}

// ---------------- gRPC approval service (h2c + reflection) ----------------

type grpcSvc struct {
	v2     bool
	schema *grpcproto.Schema
}

func newGrpcSvc(v2 bool) *grpcSvc {
	schema, err := grpcproto.ParseSchema("approval.proto", approvalProtoSrc)
	if err != nil {
		log.Fatalf("parse approval.proto: %v", err)
	}
	return &grpcSvc{v2: v2, schema: schema}
}

func (s *grpcSvc) approval(id string) map[string]any {
	decision := "PENDING"
	amount := 12.5
	if s.v2 {
		decision = "APPROVED"
		amount = 13.5
	}
	return map[string]any{
		"id": id, "decision": decision, "amount": amount,
		"updated_at": nowISO(), "trace_id": uuid(),
		"attachment": base64.StdEncoding.EncodeToString([]byte("approval-doc-" + id)),
		"tags":       []any{"finance", "urgent"},
		"labels":     map[string]any{"region": "cn-east", "owner": "alice"},
		"address":    map[string]any{"city": "Shanghai", "zip": "200000"},
		"items": []any{
			map[string]any{"sku": "sku-1", "qty": int64(2), "adjustment": int64(-7)},
			map[string]any{"sku": "sku-2", "qty": int64(1), "adjustment": int64(12)},
		},
	}
}

func (s *grpcSvc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/health" {
		writeJSON(w, 200, map[string]any{"status": "ok", "service": "grpc", "variant": map[bool]string{true: "v2", false: "v1"}[s.v2]})
		return
	}
	if strings.HasSuffix(r.URL.Path, "/ServerReflectionInfo") {
		body, _ := io.ReadAll(r.Body)
		resp, err := grpcproto.BuildReflectionResponse(s.schema, body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/grpc")
		w.Header().Set("Trailer", "Grpc-Status, Grpc-Message")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(resp)
		w.Header().Set("Grpc-Status", "0")
		return
	}
	method := s.schema.MethodForPath(r.URL.Path)
	if method == nil {
		w.Header().Set("Content-Type", "application/grpc")
		w.Header().Set("Trailer", "Grpc-Status, Grpc-Message")
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Grpc-Status", "12")
		w.Header().Set("Grpc-Message", "unimplemented")
		return
	}
	if method.Name == "Chat" {
		w.Header().Set("Content-Type", "application/grpc")
		w.Header().Set("Trailer", "Grpc-Status, Grpc-Message")
		w.WriteHeader(http.StatusOK)
		fl, _ := w.(http.Flusher)
		if fl != nil {
			fl.Flush()
		}
		for {
			hdr := make([]byte, 5)
			if _, err := io.ReadFull(r.Body, hdr); err != nil {
				break
			}
			n := binary.BigEndian.Uint32(hdr[1:5])
			if n > 1<<20 {
				break
			}
			payload := make([]byte, n)
			if _, err := io.ReadFull(r.Body, payload); err != nil {
				break
			}
			reqMsg, err := grpcproto.DecodeMessage(method.Input, payload)
			if err != nil {
				continue
			}
			id, _ := reqMsg["id"].(string)
			if id == "" {
				id = "apr_chat"
			}
			msg := s.approval(id)
			if s.v2 {
				msg["decision"] = "REJECTED"
			} else {
				msg["decision"] = "APPROVED"
			}
			raw, err := grpcproto.EncodeMessage(method.Output, msg)
			if err != nil {
				break
			}
			time.Sleep(2 * time.Millisecond)
			if _, err := w.Write(grpcproto.JoinFrames([][]byte{raw})); err != nil {
				break
			}
			if fl != nil {
				fl.Flush()
			}
		}
		w.Header().Set("Grpc-Status", "0")
		return
	}
	body, _ := io.ReadAll(r.Body)
	frames, err := grpcproto.SplitFrames(body)
	if err != nil || len(frames) == 0 {
		w.Header().Set("Content-Type", "application/grpc")
		w.Header().Set("Trailer", "Grpc-Status, Grpc-Message")
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Grpc-Status", "3")
		w.Header().Set("Grpc-Message", "invalid request frame")
		return
	}
	req, err := grpcproto.DecodeMessage(method.Input, frames[0].Payload)
	if err != nil {
		w.Header().Set("Content-Type", "application/grpc")
		w.Header().Set("Trailer", "Grpc-Status, Grpc-Message")
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Grpc-Status", "3")
		w.Header().Set("Grpc-Message", "decode request")
		return
	}
	id, _ := req["id"].(string)
	if id == "" {
		id = "apr_1001"
	}
	var payloads [][]byte
	switch method.Name {
	case "GetApproval", "CreateApproval":
		raw, err := grpcproto.EncodeMessage(method.Output, s.approval(id))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		payloads = append(payloads, raw)
	case "WatchApprovals":
		first := s.approval(id)
		second := s.approval(id)
		second["decision"] = "APPROVED"
		if s.v2 {
			second["decision"] = "REJECTED"
		}
		for _, msg := range []map[string]any{first, second} {
			raw, err := grpcproto.EncodeMessage(method.Output, msg)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			payloads = append(payloads, raw)
		}
	default:
		w.Header().Set("Content-Type", "application/grpc")
		w.Header().Set("Trailer", "Grpc-Status, Grpc-Message")
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Grpc-Status", "12")
		w.Header().Set("Grpc-Message", "unimplemented")
		return
	}
	w.Header().Set("Content-Type", "application/grpc")
	w.Header().Set("Trailer", "Grpc-Status, Grpc-Message")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(grpcproto.JoinFrames(payloads))
	w.Header().Set("Grpc-Status", "0")
}

// ---------------- LLM + MCP testbed service ----------------

type llmSvc struct {
	v2 bool
}

func (s *llmSvc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/health" {
		writeJSON(w, 200, map[string]any{"status": "ok", "service": "llm", "variant": map[bool]string{true: "v2", false: "v1"}[s.v2]})
		return
	}
	switch r.URL.Path {
	case "/v1/chat/completions":
		s.chatCompletions(w, r)
	case "/v1/messages":
		s.anthropicMessages(w, r)
	case "/mcp":
		s.mcp(w, r)
	default:
		writeJSON(w, 404, map[string]any{"error": "not_found", "path": r.URL.Path})
	}
}

func (s *llmSvc) toolName() string {
	if s.v2 {
		return "lookup_weather"
	}
	return "get_weather"
}

func (s *llmSvc) toolArgs() string {
	if s.v2 {
		return `{"city":"Shanghai"` // truncated/invalid JSON to simulate token-limit cut
	}
	return `{"city":"Shanghai","unit":"celsius"}`
}

func (s *llmSvc) finishReason() string {
	if s.v2 {
		return "length"
	}
	return "tool_calls"
}

func (s *llmSvc) outputTokens() int {
	if s.v2 {
		return 52
	}
	return 24
}

func (s *llmSvc) chatCompletions(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Model  string `json:"model"`
		Stream bool   `json:"stream"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	model := req.Model
	if model == "" {
		model = "gpt-4o-mini"
	}
	args := s.toolArgs()
	if !req.Stream {
		writeJSON(w, 200, map[string]any{
			"id": "chatcmpl-wiretwin", "object": "chat.completion", "model": model,
			"choices": []any{map[string]any{
				"index": 0, "finish_reason": s.finishReason(),
				"message": map[string]any{
					"role": "assistant", "content": "I will check the weather.",
					"reasoning_content": "The user asks about weather; call the weather tool.",
					"tool_calls": []any{map[string]any{
						"id": "call_weather_1", "type": "function",
						"function": map[string]any{"name": s.toolName(), "arguments": args},
					}},
				},
			}},
			"usage": map[string]any{"prompt_tokens": 120, "completion_tokens": s.outputTokens(), "total_tokens": 120 + s.outputTokens()},
		})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(200)
	fl, _ := w.(http.Flusher)
	emit := func(v any) {
		b, _ := json.Marshal(v)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
		if fl != nil {
			fl.Flush()
		}
	}
	emit(map[string]any{"id": "chatcmpl-wiretwin", "object": "chat.completion.chunk", "model": model,
		"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"role": "assistant", "reasoning_content": "The user asks about weather; "}}}})
	emit(map[string]any{"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"reasoning_content": "call the weather tool."}}}})
	emit(map[string]any{"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"content": "I will check the weather."}}}})
	half := len(args) / 2
	emit(map[string]any{"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"tool_calls": []any{map[string]any{"index": 0, "id": "call_weather_1", "type": "function", "function": map[string]any{"name": s.toolName(), "arguments": args[:half]}}}}}}})
	emit(map[string]any{"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"tool_calls": []any{map[string]any{"index": 0, "function": map[string]any{"arguments": args[half:]}}}}}}})
	emit(map[string]any{"choices": []any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": s.finishReason()}}})
	emit(map[string]any{"choices": []any{}, "usage": map[string]any{"prompt_tokens": 120, "completion_tokens": s.outputTokens(), "total_tokens": 120 + s.outputTokens()}})
	_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	if fl != nil {
		fl.Flush()
	}
}

func (s *llmSvc) anthropicMessages(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Model    string `json:"model"`
		Stream   bool   `json:"stream"`
		Messages []any  `json:"messages"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	model := req.Model
	if model == "" {
		model = "claude-3-7-sonnet"
	}
	stop := "end_turn"
	if s.v2 {
		stop = "max_tokens"
	}
	writeJSON(w, 200, map[string]any{
		"id": "msg_wiretwin", "type": "message", "role": "assistant", "model": model,
		"content": []any{
			map[string]any{"type": "thinking", "thinking": "Plan the answer briefly."},
			map[string]any{"type": "text", "text": "WireTwin Anthropic response."},
			map[string]any{"type": "tool_use", "id": "toolu_1", "name": s.toolName(), "input": map[string]any{"city": "Shanghai"}},
		},
		"stop_reason": stop,
		"usage":       map[string]any{"input_tokens": 60, "output_tokens": s.outputTokens() / 2, "cache_read_input_tokens": 10},
	})
}

func (s *llmSvc) mcp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]any{"jsonrpc": "2.0", "error": map[string]any{"code": -32600, "message": "POST required"}})
		return
	}
	var req struct {
		JSONRPC string         `json:"jsonrpc"`
		ID      any            `json:"id"`
		Method  string         `json:"method"`
		Params  map[string]any `json:"params"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Method == "" {
		writeJSON(w, 400, map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": -32700, "message": "parse error"}})
		return
	}
	var result any
	switch req.Method {
	case "initialize":
		result = map[string]any{"protocolVersion": "2025-03-26", "capabilities": map[string]any{"tools": map[string]any{"listChanged": true}}, "serverInfo": map[string]any{"name": "wiretwin-mcp", "version": "1.0.0"}}
	case "notifications/initialized":
		result = map[string]any{}
	case "tools/list":
		result = map[string]any{"tools": []any{
			map[string]any{"name": "get_weather", "description": "Get city weather", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"city": map[string]any{"type": "string"}}}},
			map[string]any{"name": "get_time", "description": "Get time in timezone", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"tz": map[string]any{"type": "string"}}}},
		}}
	case "tools/call":
		name, _ := req.Params["name"].(string)
		args, _ := req.Params["arguments"].(map[string]any)
		city, _ := args["city"].(string)
		tz, _ := args["tz"].(string)
		switch name {
		case "get_weather":
			if city == "" {
				city = "Shanghai"
			}
			result = map[string]any{"content": []any{map[string]any{"type": "text", "text": city + ": sunny 24C"}}}
		case "get_time":
			if tz == "" {
				tz = "UTC"
			}
			result = map[string]any{"content": []any{map[string]any{"type": "text", "text": tz + " 12:00"}}}
		default:
			result = map[string]any{"isError": true, "content": []any{map[string]any{"type": "text", "text": "unknown tool " + name}}}
		}
	default:
		resp := map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": -32601, "message": "method not found"}}
		writeJSON(w, 200, resp)
		return
	}
	resp := map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result}
	if r.URL.Query().Get("stream") == "1" {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(200)
		b, _ := json.Marshal(resp)
		_, _ = fmt.Fprintf(w, "event: message\ndata: %s\n\n", b)
		return
	}
	writeJSON(w, 200, resp)
}

func selfSignedCert() (tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "localhost", Organization: []string{"WireTwin Testbed"}},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.AddDate(0, 0, 7),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}

func main() {
	service := flag.String("service", "orders", "orders|ai|collab|grpc|llm")
	variant := flag.String("variant", "v1", "v1|v2")
	listen := flag.String("listen", "127.0.0.1:18101", "listen address")
	useTLS := flag.Bool("tls", false, "serve HTTPS with ALPN h2 using a self-signed certificate")
	pii := flag.Bool("pii", false, "include synthetic PII/secret fixtures in product responses (sanitize audit)")
	flag.Parse()
	v2 := strings.EqualFold(*variant, "v2")
	var h http.Handler
	switch *service {
	case "orders":
		svc := newOrdersSvc(v2)
		svc.pii = *pii
		h = svc
	case "ai":
		h = &aiSvc{v2: v2}
	case "collab":
		h = newCollabSvc(v2)
	case "grpc":
		h = h2c.NewHandler(newGrpcSvc(v2), &http2.Server{})
	case "llm":
		h = &llmSvc{v2: v2}
	default:
		log.Fatalf("unknown service %q", *service)
	}
	srv := &http.Server{Addr: *listen, Handler: h, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		<-sig
		_ = srv.Close()
	}()
	scheme := "http"
	if *useTLS {
		scheme = "https"
		cert, err := selfSignedCert()
		if err != nil {
			log.Fatalf("generate self-signed cert: %v", err)
		}
		if err := http2.ConfigureServer(srv, &http2.Server{}); err != nil {
			log.Fatalf("configure http2: %v", err)
		}
		ln, err := tls.Listen("tcp", *listen, &tls.Config{
			Certificates: []tls.Certificate{cert},
			NextProtos:   []string{"h2", "http/1.1"},
			MinVersion:   tls.VersionTLS12,
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("WireTwin testbed service=%s variant=%s listen=%s://%s\n", *service, *variant, scheme, *listen)
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
		return
	}
	fmt.Printf("WireTwin testbed service=%s variant=%s listen=%s://%s\n", *service, *variant, scheme, *listen)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
