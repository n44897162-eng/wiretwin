package infer

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

// MCPInfo describes a JSON-RPC 2.0 MCP request detected in an exchange.
type MCPInfo struct {
	Method   string
	Name     string
	Template string
	ID       any
}

// ParseMCPRequest detects MCP JSON-RPC 2.0 requests (Streamable HTTP or SSE POST)
// and derives a virtual endpoint template keyed by method + params.name.
func ParseMCPRequest(ex *model.Exchange, reqBody []byte) (MCPInfo, bool) {
	if ex == nil || len(reqBody) == 0 {
		return MCPInfo{}, false
	}
	trimmed := strings.TrimSpace(string(reqBody))
	if !strings.HasPrefix(trimmed, "{") {
		return MCPInfo{}, false
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(trimmed), &obj); err != nil {
		return MCPInfo{}, false
	}
	if v, _ := obj["jsonrpc"].(string); v != "2.0" {
		return MCPInfo{}, false
	}
	method, _ := obj["method"].(string)
	if method == "" {
		return MCPInfo{}, false
	}
	name := ""
	if params, ok := obj["params"].(map[string]any); ok {
		if n, ok := params["name"].(string); ok {
			name = strings.TrimSpace(n)
		}
	}
	base := strings.TrimSuffix(ex.Path, "/")
	if base == "" {
		base = "/"
	}
	virtual := base + "#mcp:" + method
	if name != "" {
		virtual += ":" + name
	}
	return MCPInfo{Method: method, Name: name, Template: virtual, ID: obj["id"]}, true
}

// BuildMCPEdges links MCP lifecycle calls: initialize → tools/list → tools/call.
// It uses the most recent preceding lifecycle stage for each exchange.
func BuildMCPEdges(exchanges []*model.Exchange, templates map[int64]string, mcpByID map[int64]MCPInfo) []model.CausalEdge {
	if len(mcpByID) == 0 {
		return nil
	}
	var out []model.CausalEdge
	var lastInit, lastList *model.Exchange
	seen := map[string]bool{}
	addEdge := func(from, to *model.Exchange, stage string) {
		if from == nil || to == nil || from.ID == to.ID {
			return
		}
		key := fmt.Sprintf("%d->%d", from.ID, to.ID)
		if seen[key] {
			return
		}
		seen[key] = true
		fromTmpl := templates[from.ID]
		if fromTmpl == "" {
			fromTmpl = from.Template
		}
		toTmpl := templates[to.ID]
		if toTmpl == "" {
			toTmpl = to.Template
		}
		toInfo := mcpByID[to.ID]
		toPath := toInfo.Method
		if toInfo.Name != "" {
			toPath += ":" + toInfo.Name
		}
		out = append(out, model.CausalEdge{
			ID:           fmt.Sprintf("mcp-%d-%d", from.ID, to.ID),
			FromExchange: from.ID, ToExchange: to.ID,
			FromTemplate: fromTmpl, ToTemplate: toTmpl,
			FromPath: from.Path, ToLocation: "mcp:" + toInfo.Method,
			ToPath: toPath, Transform: stage, Confidence: 1.0, SessionMatch: true,
		})
	}
	for _, ex := range exchanges {
		info, ok := mcpByID[ex.ID]
		if !ok {
			continue
		}
		switch info.Method {
		case "initialize":
			lastInit = ex
		case "notifications/initialized":
			// notification has no response but completes the initialize stage
		case "tools/list":
			if lastInit != nil {
				addEdge(lastInit, ex, "mcp:lifecycle:initialize->tools/list")
			}
			lastList = ex
		case "tools/call":
			if lastList != nil {
				addEdge(lastList, ex, "mcp:lifecycle:tools/list->tools/call")
			} else if lastInit != nil {
				addEdge(lastInit, ex, "mcp:lifecycle:initialize->tools/call")
			}
		}
	}
	return out
}

func dedupeCausalEdges(in []model.CausalEdge) []model.CausalEdge {
	seen := map[string]bool{}
	out := make([]model.CausalEdge, 0, len(in))
	for _, e := range in {
		key := fmt.Sprintf("%d|%d|%s|%s", e.FromExchange, e.ToExchange, e.Transform, e.ToPath)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, e)
	}
	return out
}
