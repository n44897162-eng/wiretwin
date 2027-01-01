package proxy

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/codec"
	"github.com/n44897162-eng/wiretwin/internal/model"
	"github.com/n44897162-eng/wiretwin/internal/redact"
	"github.com/n44897162-eng/wiretwin/internal/storage"
)

type harFile struct {
	Log struct {
		Version string `json:"version"`
		Creator struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"creator"`
		Entries []harEntry `json:"entries"`
	} `json:"log"`
}

type harNameValue struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type harEntry struct {
	StartedDateTime string  `json:"startedDateTime"`
	Time            float64 `json:"time"`
	Request         struct {
		Method      string          `json:"method"`
		URL         string          `json:"url"`
		HTTPVersion string          `json:"httpVersion"`
		Headers     []harNameValue  `json:"headers"`
		QueryString []harNameValue  `json:"queryString"`
		Cookies     []harNameValue  `json:"cookies"`
		PostData    *struct {
			MimeType string         `json:"mimeType"`
			Text     string         `json:"text"`
			Params   []harNameValue `json:"params"`
		} `json:"postData"`
		HeadersSize int64 `json:"headersSize"`
		BodySize    int64 `json:"bodySize"`
	} `json:"request"`
	Response struct {
		Status      int            `json:"status"`
		StatusText  string         `json:"statusText"`
		HTTPVersion string         `json:"httpVersion"`
		Headers     []harNameValue `json:"headers"`
		Cookies     []harNameValue `json:"cookies"`
		Content     struct {
			Size        int64  `json:"size"`
			Compression int64  `json:"compression"`
			MimeType    string `json:"mimeType"`
			Text        string `json:"text"`
			Encoding    string `json:"encoding"`
		} `json:"content"`
		RedirectURL string `json:"redirectURL"`
	} `json:"response"`
	Timings struct {
		Blocked float64 `json:"blocked"`
		DNS     float64 `json:"dns"`
		Connect float64 `json:"connect"`
		Send    float64 `json:"send"`
		Wait    float64 `json:"wait"`
		Receive float64 `json:"receive"`
		SSL     float64 `json:"ssl"`
	} `json:"timings"`
}

func harHeaders(items []harNameValue) model.Headers {
	h := model.Headers{}
	for _, it := range items {
		h[it.Name] = append(h[it.Name], it.Value)
	}
	return h
}

func harBody(text, encoding string) []byte {
	if text == "" {
		return nil
	}
	if strings.EqualFold(encoding, "base64") {
		if b, err := base64.StdEncoding.DecodeString(text); err == nil {
			return b
		}
	}
	return []byte(text)
}

func ImportHAR(store *storage.Store, path string, red *redact.Redactor, name string) (*model.Session, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var hf harFile
	if err := json.Unmarshal(raw, &hf); err != nil {
		return nil, fmt.Errorf("parse HAR: %w", err)
	}
	if name == "" {
		name = strings.TrimSuffix(pathBase(path), ".har")
	}
	sess, err := store.CreateSession(name, "har")
	if err != nil {
		return nil, err
	}
	for idx, entry := range hf.Log.Entries {
		u, err := url.Parse(entry.Request.URL)
		if err != nil {
			continue
		}
		if u.Path == "" {
			u.Path = "/"
		}
		escPath := u.EscapedPath()
		if escPath == "" {
			escPath = "/"
		}
		reqH := harHeaders(entry.Request.Headers)
		respH := harHeaders(entry.Response.Headers)
		reqCT := reqH.Get("Content-Type")
		if entry.Request.PostData != nil && entry.Request.PostData.MimeType != "" {
			reqCT = entry.Request.PostData.MimeType
		}
		respCT := entry.Response.Content.MimeType
		if respCT == "" {
			respCT = respH.Get("Content-Type")
		}
		var reqBody []byte
		if entry.Request.PostData != nil {
			if entry.Request.PostData.Text != "" {
				reqBody = []byte(entry.Request.PostData.Text)
			} else if len(entry.Request.PostData.Params) > 0 {
				vals := url.Values{}
				for _, p := range entry.Request.PostData.Params {
					vals.Add(p.Name, p.Value)
				}
				reqBody = []byte(vals.Encode())
			}
		}
		respBody := harBody(entry.Response.Content.Text, entry.Response.Content.Encoding)
		started := time.Now()
		if t, err := time.Parse(time.RFC3339Nano, entry.StartedDateTime); err == nil {
			started = t
		}
		dur := time.Duration(entry.Time * float64(time.Millisecond))
		if dur <= 0 {
			dur = time.Millisecond
		}
		queryRedacted := red.RedactQuery(u.RawQuery)
		reqHR := red.RedactHeaders(reqH)
		respHR := red.RedactHeaders(respH)
		// HAR stores decoded response content; drop transfer encoding headers.
		respHRedacted := respHR.Clone()
		respHRedacted.Del("Content-Encoding")
		respHRedacted.Del("Transfer-Encoding")
		reqBodyRed := red.RedactBody(reqCT, reqBody)
		respBodyRed := red.RedactBody(respCT, respBody)
		reqHash, reqSize, reqPrev := storeHARBody(store, reqBodyRed, reqCT)
		respHash, respSize, respPrev := storeHARBody(store, respBodyRed, respCT)
		if respHR.Get("Content-Length") != "" {
			respHRedacted.Set("Content-Length", strconv.Itoa(int(respSize)))
		}
		protocol := model.ProtoHTTP
		if codec.MediaType(respCT) == "text/event-stream" {
			protocol = model.ProtoSSE
		} else if strings.HasPrefix(codec.MediaType(respCT), "application/grpc") {
			protocol = model.ProtoGRPC
		}
		ex := &model.Exchange{
			SessionID:           sess.ID,
			Seq:                 idx + 1,
			Method:              entry.Request.Method,
			Scheme:              u.Scheme,
			Host:                u.Host,
			Path:                u.Path,
			Query:               queryRedacted,
			URL:                 u.Scheme + "://" + u.Host + escPath,
			Protocol:            protocol,
			Status:              entry.Response.Status,
			RequestHeaders:      reqHR,
			ResponseHeaders:     respHRedacted,
			RequestBodyHash:     reqHash,
			ResponseBodyHash:    respHash,
			RequestBodySize:     reqSize,
			ResponseBodySize:    respSize,
			RequestContentType:  reqCT,
			ResponseContentType: respCT,
			StartedAtNs:         started.UnixNano(),
			DurationNs:          dur.Nanoseconds(),
			SessionKey:          sessionKeyFromHeaders(reqHR),
			RequestPreview:      reqPrev,
			ResponsePreview:     respPrev,
			Meta:                map[string]any{"imported_from": "har", "status_text": entry.Response.StatusText},
		}
		if queryRedacted != "" {
			ex.URL += "?" + queryRedacted
		}
		if protocol == model.ProtoSSE {
			ttft := time.Duration(entry.Timings.Wait * float64(time.Millisecond))
			if ttft <= 0 {
				ttft = dur / 4
			}
			if ttft > dur {
				ttft = dur
			}
			ex.TTFTNs = ttft.Nanoseconds()
			evs := ParseSSE(respBodyRed)
			for i, ev := range evs {
				off := int64(0)
				if len(evs) > 1 {
					off = int64(i) * (dur.Microseconds() - ttft.Microseconds()) / int64(len(evs))
				}
				payload := ev.Raw
				h, _ := store.PutBlobBytes(payload)
				ex.Frames = append(ex.Frames, model.Frame{
					Direction: model.DirS2C, Kind: model.FrameSSE, OffsetUs: off, DataHash: h, DataSize: len(payload),
					Text: truncateString(string(payload), 1024),
					Meta: map[string]any{"event": ev.Event, "id": ev.ID, "retry": ev.Retry, "data_preview": truncateString(ev.Data, 512)},
				})
			}
		}
		if err := store.CreateExchange(ex); err != nil {
			return sess, err
		}
	}
	return sess, nil
}

func storeHARBody(store *storage.Store, data []byte, contentType string) (string, int64, string) {
	if len(data) == 0 {
		return "", 0, ""
	}
	h, err := store.PutBlobBytes(data)
	if err != nil {
		return "", 0, ""
	}
	return h, int64(len(data)), previewFromBytes(data, contentType)
}

func pathBase(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}
