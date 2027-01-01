package exporter

import (
	"encoding/base64"
	"encoding/json"
	"sort"
	"strings"

	"github.com/n44897162-eng/wiretwin/internal/model"
)

type k6Step struct {
	Method       string              `json:"method"`
	Path         string              `json:"path"`
	Query        string              `json:"query"`
	Headers      map[string][]string `json:"headers"`
	BodyB64      string              `json:"body_b64"`
	ContentType  string              `json:"content_type"`
	Expected     int                 `json:"expected_status"`
	ExpectedJSON any                 `json:"expected_json,omitempty"`
	Template     string              `json:"template"`
	Protocol     string              `json:"protocol"`
}

type k6WS struct {
	Path    string   `json:"path"`
	Query   string   `json:"query"`
	Texts   []string `json:"texts"`
	Binary  []string `json:"binary_b64"`
}

func GenerateK6(ctx *ExportContext) (string, error) {
	esByEx := map[int64]*EndpointSamples{}
	for _, es := range ctx.Endpoints {
		for _, ex := range es.Exchanges {
			esByEx[ex.ID] = es
		}
	}
	allEx := make([]*model.Exchange, 0, len(ctx.ExByID))
	for _, ex := range ctx.ExByID {
		allEx = append(allEx, ex)
	}
	sort.Slice(allEx, func(i, j int) bool { return allEx[i].Seq < allEx[j].Seq })
	steps := make([]k6Step, 0)
	wsSteps := make([]k6WS, 0)
	for _, ex := range allEx {
		es := esByEx[ex.ID]
		if es == nil {
			continue
		}
		if ex.Protocol == model.ProtoWS {
			ws := k6WS{Path: ex.Path, Query: ex.Query}
			for _, f := range loadFramesWithPayloads(ctx, ex) {
				if f.Direction != model.DirC2S {
					continue
				}
				op := wsOpcode(f)
				if op == 1 {
					ws.Texts = append(ws.Texts, f.Text)
				} else if op == 2 {
					ws.Binary = append(ws.Binary, base64.StdEncoding.EncodeToString([]byte(f.Text)))
				}
			}
			wsSteps = append(wsSteps, ws)
			continue
		}
		st := k6Step{
			Method: ex.Method, Path: ex.Path, Query: ex.Query, Headers: filterPyHeaders(ex.RequestHeaders),
			ContentType: ex.RequestContentType, Expected: ex.Status, Template: es.Info.Template, Protocol: ex.Protocol,
		}
		if b := es.ReqBodies[ex.ID]; len(b) > 0 {
			st.BodyB64 = base64.StdEncoding.EncodeToString(b)
		}
		if respBody := es.RespBodies[ex.ID]; len(respBody) > 0 && ex.Protocol != model.ProtoSSE {
			if v, ok := decodeJSONValue(respBody); ok {
				st.ExpectedJSON = v
			}
		}
		steps = append(steps, st)
	}
	stepsJSON, _ := json.Marshal(steps)
	wsJSON, _ := json.Marshal(wsSteps)
	js := strings.Replace(k6Template, "__STEPS__", string(stepsJSON), 1)
	js = strings.Replace(js, "__WS_STEPS__", string(wsJSON), 1)
	js = strings.Replace(js, "__SESSION__", strings.NewReplacer("\r", " ", "\n", " ").Replace(ctx.Session.Name), 1)
	return js, nil
}

const k6Template = `// WireTwin generated k6 load / contract script for session: __SESSION__
// Run: BASE_URL=http://127.0.0.1:8080 k6 run wiretwin_load_test.js
import http from 'k6/http';
import ws from 'k6/ws';
import encoding from 'k6/encoding';
import { check, sleep } from 'k6';

export const options = {
  vus: 5,
  duration: '15s',
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<1000'],
  },
};

const BASE_URL = (__ENV.BASE_URL || 'http://127.0.0.1:8080').replace(/\/+$/, '');
const STEPS = __STEPS__;
const WS_STEPS = __WS_STEPS__;
const vars = {};

function normKey(k) {
  return k.toLowerCase().replace(/[_-]/g, '');
}

function isIdKey(k) {
  const nk = normKey(k);
  if (nk === 'id') return true;
  if (nk.endsWith('id')) return !['requestid', 'traceid', 'spanid', 'correlationid', 'sessionid'].includes(nk);
  return false;
}

function scalar(v) {
  if (typeof v === 'string') return v;
  if (typeof v === 'number') return String(v);
  return null;
}

function applyText(value) {
  if (!value) return value;
  let out = value;
  Object.keys(vars).sort((a, b) => b.length - a.length).forEach((k) => {
    if (k.length >= 2) out = out.split(k).join(vars[k]);
  });
  return out;
}

function applyPath(path) {
  return path.split('/').map((seg) => (vars[seg] !== undefined ? vars[seg] : applyText(seg))).join('/');
}

function applyQuery(query) {
  if (!query) return '';
  return query.split('&').map((pair) => {
    const idx = pair.indexOf('=');
    if (idx < 0) return pair;
    const k = pair.slice(0, idx);
    let v = decodeURIComponent(pair.slice(idx + 1));
    v = vars[v] !== undefined ? vars[v] : applyText(v);
    return k + '=' + encodeURIComponent(v);
  }).join('&');
}

function applyObj(v) {
  if (Array.isArray(v)) return v.map(applyObj);
  if (v && typeof v === 'object') {
    const out = {};
    Object.keys(v).forEach((k) => { out[k] = applyObj(v[k]); });
    return out;
  }
  if (typeof v === 'string') return vars[v] !== undefined ? vars[v] : applyText(v);
  if (typeof v === 'number') {
    const live = vars[String(v)];
    if (live !== undefined) return isNaN(Number(live)) ? live : Number(live);
  }
  return v;
}

function learn(expected, res) {
  if (!expected || typeof expected !== 'object' || Array.isArray(expected)) return;
  if (res.status < 200 || res.status >= 300) return;
  let live;
  try { live = res.json(); } catch (e) { return; }
  if (!live || typeof live !== 'object' || Array.isArray(live)) return;
  if (!Object.keys(expected).some(isIdKey)) return;
  walk(expected, live);
}

function walk(rec, live) {
  if (Array.isArray(rec) && Array.isArray(live) && rec.length === live.length) {
    rec.forEach((item, i) => walk(item, live[i]));
    return;
  }
  if (!rec || typeof rec !== 'object' || Array.isArray(rec)) return;
  if (!live || typeof live !== 'object' || Array.isArray(live)) return;
  Object.keys(rec).forEach((k) => {
    if (!(k in live)) return;
    if (isIdKey(k)) {
      const rs = scalar(rec[k]);
      const ls = scalar(live[k]);
      if (rs && ls && rs !== ls) vars[rs] = ls;
    } else {
      walk(rec[k], live[k]);
    }
  });
}

export default function () {
  STEPS.forEach((step, idx) => {
    let url = BASE_URL + applyPath(step.path);
    const q = applyQuery(step.query || '');
    if (q) url += '?' + q;
    const headers = {};
    Object.keys(step.headers || {}).forEach((k) => { headers[k] = applyText((step.headers[k] || []).join(', ')); });
    let body = null;
    if (step.body_b64) {
      const raw = encoding.b64decode(step.body_b64, 'std', 's');
      const ct = (step.content_type || '').toLowerCase();
      const trimmed = raw.trim();
      if (ct.includes('json') || trimmed.startsWith('{') || trimmed.startsWith('[')) {
        try {
          body = JSON.stringify(applyObj(JSON.parse(raw)));
          if (!headers['Content-Type'] && !headers['content-type']) headers['Content-Type'] = 'application/json';
        } catch (e) {
          body = raw;
        }
      } else {
        body = applyText(raw);
      }
    }
    const res = http.request(step.method, url, body, {
      headers,
      tags: { endpoint: step.template || step.path, step: String(idx + 1) },
    });
    check(res, {
      ['step ' + (idx + 1) + ' status is ' + step.expected_status]: (r) => r.status === step.expected_status,
    });
    learn(step.expected_json, res);
    sleep(0.02);
  });
  if (WS_STEPS.length > 0 && __VU === 1 && __ITER === 0) {
    const base = BASE_URL.replace(/^http/, 'ws');
    WS_STEPS.forEach((step) => {
      const path = applyPath(step.path);
      const query = applyQuery(step.query || '');
      const url = base + path + (query ? '?' + query : '');
      ws.connect(url, {}, function (socket) {
        socket.on('open', function () {
          (step.texts || []).forEach((text) => socket.send(applyText(text)));
          (step.binary_b64 || []).forEach((b64) => socket.sendBinary(encoding.b64decode(b64, 'std')));
        });
        socket.on('message', function () {});
        socket.setTimeout(function () { socket.close(); }, 400);
      });
    });
  }
}
`
