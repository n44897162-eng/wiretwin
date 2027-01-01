package exporter

import (
	"bytes"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

func sanitizeOpID(s string) string {
	re := regexp.MustCompile(`[^A-Za-z0-9]+`)
	out := strings.Trim(re.ReplaceAllString(s, "_"), "_")
	if out == "" {
		out = "operation"
	}
	return strings.ToLower(out)
}

func pathParamNames(tmpl string) []string {
	var out []string
	for _, part := range strings.Split(tmpl, "/") {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") && len(part) > 2 {
			out = append(out, strings.Trim(part, "{}"))
		}
	}
	return out
}

func GenerateOpenAPI(ctx *ExportContext) (string, error) {
	paths := map[string]any{}
	usedOpIDs := map[string]int{}
	var gqlEndpoints []*EndpointSamples
	var wsList []any
	for _, es := range ctx.Endpoints {
		ep := es.Info
		if ep.Protocol == model.ProtoWS {
			wsList = append(wsList, map[string]any{"method": ep.Method, "template": ep.Template, "samples": ep.Count, "messages": len(es.Exchanges)})
			continue
		}
		if ep.Protocol == model.ProtoGraphQL || ep.GraphQLHash != "" {
			gqlEndpoints = append(gqlEndpoints, es)
			continue
		}
		method := strings.ToLower(ep.Method)
		pathKey := ep.Template
		if pathKey == "" {
			pathKey = "/"
		}
		item, ok := paths[pathKey].(map[string]any)
		if !ok {
			item = map[string]any{}
			paths[pathKey] = item
		}
		op := map[string]any{}
		baseID := sanitizeOpID(method + "_" + pathKey)
		usedOpIDs[baseID]++
		opID := baseID
		if usedOpIDs[baseID] > 1 {
			opID = fmt.Sprintf("%s_%d", baseID, usedOpIDs[baseID])
		}
		op["operationId"] = opID
		op["summary"] = ep.Method + " " + ep.Template
		op["tags"] = []string{ep.Protocol}
		op["x-wiretwin-endpoint"] = ep.Key
		op["x-wiretwin-sample-count"] = ep.Count

		var params []any
		for _, name := range pathParamNames(ep.Template) {
			params = append(params, map[string]any{
				"name": name, "in": "path", "required": true, "schema": map[string]any{"type": "string"},
			})
		}
		for _, q := range es.QueryKeys {
			params = append(params, map[string]any{
				"name": q, "in": "query", "required": false, "schema": map[string]any{"type": "string"},
			})
		}
		if len(params) > 0 {
			op["parameters"] = params
		}
		if len(es.ReqBodies) > 0 {
			ct, schema := ctx.RequestSchema(es)
			op["requestBody"] = map[string]any{
				"required": true, "content": map[string]any{ct: map[string]any{"schema": schema}},
			}
		}
		responses := map[string]any{}
		schemas := ctx.ResponseSchemas(es)
		statuses := make([]int, 0, len(schemas))
		for st := range schemas {
			statuses = append(statuses, st)
		}
		sort.Ints(statuses)
		if len(statuses) == 0 {
			statuses = append(statuses, 200)
			schemas[200] = map[string]any{"type": "string"}
		}
		for _, st := range statuses {
			schema := schemas[st]
			resp := map[string]any{"description": fmt.Sprintf("Recorded response (HTTP %d)", st)}
			if ep.Protocol == model.ProtoSSE {
				resp["content"] = map[string]any{"text/event-stream": map[string]any{"schema": schema}}
			} else if ep.Protocol == model.ProtoGRPC {
				resp["content"] = map[string]any{"application/grpc": map[string]any{"schema": schema}}
			} else {
				ct := es.RespCT[st]
				if ct == "" {
					if len(es.RespJSON[st]) > 0 {
						ct = "application/json"
					} else {
						ct = "application/octet-stream"
					}
				}
				resp["content"] = map[string]any{ct: map[string]any{"schema": schema}}
			}
			responses[fmt.Sprintf("%d", st)] = resp
		}
		op["responses"] = responses
		item[method] = op
	}

	if len(gqlEndpoints) > 0 {
		item, ok := paths["/graphql"].(map[string]any)
		if !ok {
			item = map[string]any{}
			paths["/graphql"] = item
		}
		ops := make([]any, 0, len(gqlEndpoints))
		var branches []any
		for _, es := range gqlEndpoints {
			ops = append(ops, map[string]any{
				"operationName": es.Info.GraphQLOp, "hash": es.Info.GraphQLHash, "template": es.Info.Template, "samples": es.Info.Count,
			})
			schemas := ctx.ResponseSchemas(es)
			if s, ok := schemas[200]; ok && len(s) > 0 {
				branches = append(branches, s)
			}
		}
		var respSchema map[string]any
		if len(branches) == 1 {
			respSchema, _ = branches[0].(map[string]any)
		} else if len(branches) > 1 {
			respSchema = map[string]any{"oneOf": branches}
		} else {
			respSchema = map[string]any{"type": "object"}
		}
		item["post"] = map[string]any{
			"operationId": "post_graphql",
			"summary":     "GraphQL endpoint (split by operationName + normalized query AST hash)",
			"tags":        []string{"graphql"},
			"x-wiretwin-operations": ops,
			"requestBody": map[string]any{
				"required": true,
				"content": map[string]any{"application/json": map[string]any{"schema": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"query": map[string]any{"type": "string"}, "operationName": map[string]any{"type": "string"},
						"variables": map[string]any{"type": "object"},
					},
					"required": []string{"query"},
				}}},
			},
			"responses": map[string]any{
				"200": map[string]any{
					"description": "GraphQL response",
					"content":     map[string]any{"application/json": map[string]any{"schema": respSchema}},
				},
			},
		}
	}

	doc := map[string]any{
		"openapi": "3.1.0",
		"info": map[string]any{
			"title": "WireTwin Inferred API", "version": "1.0.0",
			"description": fmt.Sprintf("OpenAPI 3.1 contract inferred from WireTwin session %q (%d exchanges, %d endpoints).", ctx.Session.Name, len(ctx.ExByID), len(ctx.Endpoints)),
		},
		"servers":    []any{map[string]any{"url": "http://127.0.0.1:8080", "description": "WireTwin replay server"}},
		"paths":      paths,
		"components": map[string]any{"schemas": map[string]any{}},
		"x-wiretwin": map[string]any{
			"session_id": ctx.Session.ID, "generated_at": nowRFC3339(), "endpoints": len(ctx.Endpoints),
			"graphql_operations": len(gqlEndpoints), "websockets": wsList,
		},
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return "", err
	}
	_ = enc.Close()
	out := buf.String()
	if err := ValidateOpenAPI(out); err != nil {
		return "", fmt.Errorf("generated OpenAPI failed validation: %w", err)
	}
	return out, nil
}

var validSchemaTypes = map[string]bool{"null": true, "boolean": true, "object": true, "array": true, "number": true, "string": true, "integer": true}
var validHTTPMethods = map[string]bool{"get": true, "put": true, "post": true, "delete": true, "options": true, "head": true, "patch": true, "trace": true}

func ValidateOpenAPI(yamlText string) error {
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(yamlText), &doc); err != nil {
		return fmt.Errorf("invalid YAML: %w", err)
	}
	ver, _ := doc["openapi"].(string)
	if !strings.HasPrefix(ver, "3.1.") {
		return fmt.Errorf("openapi version must be 3.1.x, got %q", ver)
	}
	info, ok := doc["info"].(map[string]any)
	if !ok {
		return fmt.Errorf("missing info object")
	}
	if t, _ := info["title"].(string); t == "" {
		return fmt.Errorf("info.title is required")
	}
	if v, _ := info["version"].(string); v == "" {
		return fmt.Errorf("info.version is required")
	}
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		return fmt.Errorf("paths must be an object")
	}
	if len(paths) == 0 {
		// OpenAPI 3.1 permits an empty Paths Object; for WireTwin documents accept it
		// when the session's WebSocket endpoints are documented in x-wiretwin.websockets.
		meta, _ := doc["x-wiretwin"].(map[string]any)
		ws, _ := meta["websockets"].([]any)
		if len(ws) == 0 {
			return fmt.Errorf("paths must be a non-empty object")
		}
	}
	components, _ := doc["components"].(map[string]any)
	compSchemas := map[string]any{}
	if components != nil {
		if cs, ok := components["schemas"].(map[string]any); ok {
			compSchemas = cs
		}
	}
	for path, rawItem := range paths {
		if !strings.HasPrefix(path, "/") {
			return fmt.Errorf("path %q must start with /", path)
		}
		item, ok := rawItem.(map[string]any)
		if !ok {
			return fmt.Errorf("path %q item must be an object", path)
		}
		declaredPathParams := map[string]bool{}
		if params, ok := item["parameters"].([]any); ok {
			for _, p := range params {
				if pm, ok := p.(map[string]any); ok {
					if pm["in"] == "path" {
						name, _ := pm["name"].(string)
						if name == "" || pm["required"] != true {
							return fmt.Errorf("path %q: path parameter must have name and required=true", path)
						}
						declaredPathParams[name] = true
					}
				}
			}
		}
		opCount := 0
		for method, rawOp := range item {
			if method == "parameters" || method == "summary" || method == "description" || method == "servers" || strings.HasPrefix(method, "x-") {
				continue
			}
			if !validHTTPMethods[strings.ToLower(method)] {
				return fmt.Errorf("path %q: unsupported method %q", path, method)
			}
			opCount++
			op, ok := rawOp.(map[string]any)
			if !ok {
				return fmt.Errorf("path %q %s: operation must be an object", path, method)
			}
			if opID, _ := op["operationId"].(string); opID == "" {
				return fmt.Errorf("path %q %s: operationId is required", path, method)
			}
			opPathParams := map[string]bool{}
			for k := range declaredPathParams {
				opPathParams[k] = true
			}
			if params, ok := op["parameters"].([]any); ok {
				for _, p := range params {
					pm, ok := p.(map[string]any)
					if !ok {
						return fmt.Errorf("path %q %s: parameter must be an object", path, method)
					}
					name, _ := pm["name"].(string)
					in, _ := pm["in"].(string)
					if name == "" || in == "" {
						return fmt.Errorf("path %q %s: parameter requires name and in", path, method)
					}
					if in == "path" {
						if pm["required"] != true {
							return fmt.Errorf("path %q %s: path parameter %q must be required", path, method, name)
						}
						opPathParams[name] = true
					}
					if schema, ok := pm["schema"].(map[string]any); ok {
						if err := validateSchema(schema, doc, compSchemas, path+" "+method+" param "+name); err != nil {
							return err
						}
					}
				}
			}
			for _, need := range pathParamNames(path) {
				if !opPathParams[need] {
					return fmt.Errorf("path %q %s: template parameter {%s} is not declared", path, method, need)
				}
			}
			if rb, ok := op["requestBody"].(map[string]any); ok {
				content, ok := rb["content"].(map[string]any)
				if !ok || len(content) == 0 {
					return fmt.Errorf("path %q %s: requestBody.content must be non-empty", path, method)
				}
				for ct, rawMedia := range content {
					media, _ := rawMedia.(map[string]any)
					schema, _ := media["schema"].(map[string]any)
					if err := validateSchema(schema, doc, compSchemas, path+" "+method+" requestBody "+ct); err != nil {
						return err
					}
				}
			}
			responses, ok := op["responses"].(map[string]any)
			if !ok || len(responses) == 0 {
				return fmt.Errorf("path %q %s: responses must be a non-empty object", path, method)
			}
			for code, rawResp := range responses {
				resp, ok := rawResp.(map[string]any)
				if !ok {
					return fmt.Errorf("path %q %s response %s must be an object", path, method, code)
				}
				if desc, _ := resp["description"].(string); desc == "" {
					return fmt.Errorf("path %q %s response %s: description is required", path, method, code)
				}
				if content, ok := resp["content"].(map[string]any); ok {
					for ct, rawMedia := range content {
						media, _ := rawMedia.(map[string]any)
						schema, _ := media["schema"].(map[string]any)
						if err := validateSchema(schema, doc, compSchemas, path+" "+method+" response "+code+" "+ct); err != nil {
							return err
						}
					}
				}
			}
		}
		if opCount == 0 {
			return fmt.Errorf("path %q has no operations", path)
		}
	}
	return nil
}

func validateSchema(schema map[string]any, doc map[string]any, compSchemas map[string]any, where string) error {
	if schema == nil {
		return nil
	}
	if ref, ok := schema["$ref"].(string); ok {
		if strings.HasPrefix(ref, "#/components/schemas/") {
			name := strings.TrimPrefix(ref, "#/components/schemas/")
			if _, exists := compSchemas[name]; !exists {
				return fmt.Errorf("%s: unresolved $ref %q", where, ref)
			}
			return nil
		}
		return fmt.Errorf("%s: unsupported $ref %q", where, ref)
	}
	if t, ok := schema["type"].(string); ok && !validSchemaTypes[t] {
		return fmt.Errorf("%s: invalid schema type %q", where, t)
	}
	if oneOf, ok := schema["oneOf"].([]any); ok {
		if len(oneOf) == 0 {
			return fmt.Errorf("%s: oneOf must not be empty", where)
		}
		for i, b := range oneOf {
			bm, ok := b.(map[string]any)
			if !ok {
				return fmt.Errorf("%s: oneOf[%d] must be an object", where, i)
			}
			if err := validateSchema(bm, doc, compSchemas, where); err != nil {
				return err
			}
		}
	}
	if items, ok := schema["items"].(map[string]any); ok {
		if err := validateSchema(items, doc, compSchemas, where+" items"); err != nil {
			return err
		}
	}
	if props, ok := schema["properties"].(map[string]any); ok {
		for k, raw := range props {
			pm, ok := raw.(map[string]any)
			if !ok {
				return fmt.Errorf("%s: property %q schema must be an object", where, k)
			}
			if err := validateSchema(pm, doc, compSchemas, where+"."+k); err != nil {
				return err
			}
		}
	}
	if req, ok := schema["required"].([]any); ok {
		props, _ := schema["properties"].(map[string]any)
		for _, r := range req {
			name, ok := r.(string)
			if !ok {
				return fmt.Errorf("%s: required entries must be strings", where)
			}
			if props != nil {
				if _, exists := props[name]; !exists {
					return fmt.Errorf("%s: required property %q is not defined in properties", where, name)
				}
			}
		}
	}
	if enum, ok := schema["enum"].([]any); ok && len(enum) == 0 {
		return fmt.Errorf("%s: enum must not be empty", where)
	}
	return nil
}
