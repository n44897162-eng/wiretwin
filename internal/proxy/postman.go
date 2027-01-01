package proxy

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/codec"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/redact"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type postmanCollection struct {
	Info struct {
		Name   string `json:"name"`
		Schema string `json:"schema"`
	} `json:"info"`
	Variable []postmanKV   `json:"variable"`
	Item     []postmanItem `json:"item"`
}

type postmanKV struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Disabled bool   `json:"disabled,omitempty"`
}

type postmanItem struct {
	Name     string            `json:"name"`
	Item     []postmanItem     `json:"item,omitempty"`
	Request  *postmanRequest   `json:"request,omitempty"`
	Response []postmanResponse `json:"response,omitempty"`
}

type postmanRequest struct {
	Method string          `json:"method"`
	Header []postmanKV     `json:"header,omitempty"`
	Body   *postmanBody    `json:"body,omitempty"`
	URL    json.RawMessage `json:"url"`
}

type postmanBody struct {
	Mode       string      `json:"mode"`
	Raw        string      `json:"raw,omitempty"`
	URLEncoded []postmanKV `json:"urlencoded,omitempty"`
	Options    *struct {
		Raw *struct {
			Language string `json:"language"`
		} `json:"raw,omitempty"`
	} `json:"options,omitempty"`
}

type postmanResponse struct {
	Name   string      `json:"name"`
	Code   int         `json:"code"`
	Status string      `json:"status"`
	Header []postmanKV `json:"header,omitempty"`
	Body   string      `json:"body,omitempty"`
}

type postmanURLObj struct {
	Raw      string          `json:"raw"`
	Protocol string          `json:"protocol"`
	Host     json.RawMessage `json:"host"`
	Port     string          `json:"port"`
	Path     json.RawMessage `json:"path"`
	Query    []postmanKV     `json:"query"`
}

func substitutePostmanVars(s string, vars map[string]string) string {
	for k, v := range vars {
		s = strings.ReplaceAll(s, "{{"+k+"}}", v)
	}
	return s
}

func parsePostmanURL(raw json.RawMessage, vars map[string]string) (*url.URL, error) {
	if len(raw) == 0 {
		return nil, errors.New("empty url")
	}
	var direct string
	if err := json.Unmarshal(raw, &direct); err == nil {
		return parseResolvedURL(substitutePostmanVars(direct, vars))
	}
	var obj postmanURLObj
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, err
	}
	if strings.TrimSpace(obj.Raw) != "" {
		return parseResolvedURL(substitutePostmanVars(obj.Raw, vars))
	}
	scheme := strings.TrimSpace(obj.Protocol)
	if scheme == "" {
		scheme = "http"
	}
	host := decodeStringOrJoin(obj.Host, ".")
	if host == "" {
		host = "localhost"
	}
	if obj.Port != "" && !strings.Contains(host, ":") {
		host += ":" + obj.Port
	}
	p := decodeStringOrJoin(obj.Path, "/")
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	q := url.Values{}
	for _, kv := range obj.Query {
		if kv.Disabled || kv.Key == "" {
			continue
		}
		q.Add(substitutePostmanVars(kv.Key, vars), substitutePostmanVars(kv.Value, vars))
	}
	built := scheme + "://" + substitutePostmanVars(host, vars) + substitutePostmanVars(p, vars)
	if enc := q.Encode(); enc != "" {
		built += "?" + enc
	}
	return parseResolvedURL(built)
}

func decodeStringOrJoin(raw json.RawMessage, sep string) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	var arr []string
	if err := json.Unmarshal(raw, &arr); err == nil {
		return strings.Join(arr, sep)
	}
	return ""
}

func parseResolvedURL(s string) (*url.URL, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, errors.New("empty URL")
	}
	if !strings.Contains(s, "://") {
		if strings.HasPrefix(s, "/") {
			s = "http://localhost" + s
		} else {
			s = "http://" + s
		}
	}
	u, err := url.Parse(s)
	if err != nil {
		return nil, err
	}
	if u.Path == "" {
		u.Path = "/"
	}
	return u, nil
}

// ImportPostman imports a Postman Collection v2.1 JSON file into a WireTwin session.
func ImportPostman(store *storage.Store, path string, red *redact.Redactor, name string) (*model.Session, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var col postmanCollection
	if err := json.Unmarshal(raw, &col); err != nil {
		return nil, fmt.Errorf("parse Postman collection: %w", err)
	}
	if len(col.Item) == 0 {
		return nil, errors.New("parse Postman collection: collection has no items")
	}
	vars := map[string]string{}
	for _, v := range col.Variable {
		if !v.Disabled && strings.TrimSpace(v.Key) != "" {
			vars[v.Key] = v.Value
		}
	}
	if name == "" {
		name = strings.TrimSpace(col.Info.Name)
	}
	if name == "" {
		name = strings.TrimSuffix(pathBase(path), ".json")
	}
	sess, err := store.CreateSession(name, "postman")
	if err != nil {
		return nil, err
	}
	var flat []postmanItem
	var walk func(items []postmanItem)
	walk = func(items []postmanItem) {
		for _, it := range items {
			if len(it.Item) > 0 {
				walk(it.Item)
			}
			if it.Request != nil {
				flat = append(flat, it)
			}
		}
	}
	walk(col.Item)
	if len(flat) == 0 {
		return sess, errors.New("parse Postman collection: no request items found")
	}

	baseTime := time.Now().UTC()
	seq := 0
	for _, it := range flat {
		req := it.Request
		u, uerr := parsePostmanURL(req.URL, vars)
		if uerr != nil {
			continue
		}
		seq++
		method := strings.ToUpper(strings.TrimSpace(req.Method))
		if method == "" {
			method = "GET"
		}
		reqH := model.Headers{}
		for _, h := range req.Header {
			if h.Disabled || strings.TrimSpace(h.Key) == "" {
				continue
			}
			reqH[h.Key] = append(reqH[h.Key], substitutePostmanVars(h.Value, vars))
		}
		var reqBody []byte
		reqCT := reqH.Get("Content-Type")
		if req.Body != nil {
			switch strings.ToLower(req.Body.Mode) {
			case "raw":
				reqBody = []byte(substitutePostmanVars(req.Body.Raw, vars))
				if reqCT == "" && req.Body.Options != nil && req.Body.Options.Raw != nil {
					if strings.EqualFold(req.Body.Options.Raw.Language, "json") {
						reqCT = "application/json"
						reqH.Set("Content-Type", reqCT)
					}
				}
			case "urlencoded":
				vals := url.Values{}
				for _, kv := range req.Body.URLEncoded {
					if kv.Disabled || kv.Key == "" {
						continue
					}
					vals.Add(substitutePostmanVars(kv.Key, vars), substitutePostmanVars(kv.Value, vars))
				}
				reqBody = []byte(vals.Encode())
				if reqCT == "" {
					reqCT = "application/x-www-form-urlencoded"
					reqH.Set("Content-Type", reqCT)
				}
			}
		}

		status := 200
		respH := model.Headers{}
		var respBody []byte
		if len(it.Response) > 0 {
			exResp := it.Response[0]
			if exResp.Code > 0 {
				status = exResp.Code
			}
			for _, h := range exResp.Header {
				if h.Disabled || strings.TrimSpace(h.Key) == "" {
					continue
				}
				respH[h.Key] = append(respH[h.Key], substitutePostmanVars(h.Value, vars))
			}
			respBody = []byte(exResp.Body)
		}
		respCT := respH.Get("Content-Type")
		if respCT == "" && len(respBody) > 0 && json.Valid(respBody) {
			respCT = "application/json"
			respH.Set("Content-Type", respCT)
		}

		queryRed := red.RedactQuery(u.RawQuery)
		reqHR := red.RedactHeaders(reqH)
		respHR := red.RedactHeaders(respH)
		reqBodyRed := red.RedactBody(reqCT, reqBody)
		respBodyRed := red.RedactBody(respCT, respBody)
		reqHash, reqSize, reqPrev := storeHARBody(store, reqBodyRed, reqCT)
		respHash, respSize, respPrev := storeHARBody(store, respBodyRed, respCT)

		proto := model.ProtoHTTP
		if codec.MediaType(respCT) == "text/event-stream" {
			proto = model.ProtoSSE
		} else if strings.HasPrefix(codec.MediaType(respCT), "application/grpc") || strings.HasPrefix(codec.MediaType(reqCT), "application/grpc") {
			proto = model.ProtoGRPC
		}
		escPath := u.EscapedPath()
		if escPath == "" {
			escPath = "/"
		}
		ex := &model.Exchange{
			SessionID:           sess.ID,
			Seq:                 seq,
			Method:              method,
			Scheme:              u.Scheme,
			Host:                u.Host,
			Path:                u.Path,
			Query:               queryRed,
			URL:                 u.Scheme + "://" + u.Host + escPath,
			Protocol:            proto,
			Status:              status,
			RequestHeaders:      reqHR,
			ResponseHeaders:     respHR,
			RequestBodyHash:     reqHash,
			ResponseBodyHash:    respHash,
			RequestBodySize:     reqSize,
			ResponseBodySize:    respSize,
			RequestContentType:  reqCT,
			ResponseContentType: respCT,
			StartedAtNs:         baseTime.Add(time.Duration(seq) * 10 * time.Millisecond).UnixNano(),
			DurationNs:          int64(5 * time.Millisecond),
			SessionKey:          sessionKeyFromHeaders(reqHR),
			RequestPreview:      reqPrev,
			ResponsePreview:     respPrev,
			Meta:                map[string]any{"imported_from": "postman", "item_name": it.Name},
		}
		if queryRed != "" {
			ex.URL += "?" + queryRed
		}
		if err := store.CreateExchange(ex); err != nil {
			return sess, err
		}
	}
	if seq == 0 {
		return sess, errors.New("parse Postman collection: no valid request URLs found")
	}
	return sess, nil
}
