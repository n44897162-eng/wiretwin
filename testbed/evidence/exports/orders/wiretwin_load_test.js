// WireTwin generated k6 load / contract script for session: orders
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
const STEPS = [{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798641298871,"request_id":"a2e39416-0dcf-4043-9876-5b87b2663baf","timestamp":"2026-12-30T14:34:58.8711607Z","trace_id":"3ce69cac-023a-41af-ba05-ffc4f7c561ac"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798641298881,"request_id":"5cb51794-8714-4b70-9b72-b26301f5977e","timestamp":"2026-12-30T14:34:58.8814162Z","trace_id":"d5092966-3201-446a-89a2-f73cf37f8ac1"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798641298885,"request_id":"7cd65645-a503-4307-bbdc-2ff2b027d7cc","timestamp":"2026-12-30T14:34:58.8854782Z","trace_id":"1506b4c2-55e1-4417-ad42-5401226b091e"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798641298889,"request_id":"503a0c61-75a3-4887-8a90-87e75c1d33fa","timestamp":"2026-12-30T14:34:58.8896634Z","trace_id":"6a87a413-ad54-402c-a4d5-ccf9775744af"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzkwZDlhYWZmNzgwYzM4Yjg4YTU3MjAxNDM3NTdlZmI0IiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2J1bmRsZSIsInF0eSI6MX1dfQ==","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T14:34:58.8935559Z","currency":"CNY","customer_id":"hm_90d9aaff780c38b88a5720143757efb4","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798641298893,"request_id":"4796d601-b292-433a-a3b5-4e2b3d8e91c8","timestamp":"2026-12-30T14:34:58.8935559Z","trace_id":"25c2a301-0743-4026-acff-a03e2ab95a20"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T14:34:58.8935559Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders/ord_1001","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-30T14:34:58.8935559Z","currency":"CNY","customer_id":"hm_90d9aaff780c38b88a5720143757efb4","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798641298895,"request_id":"cc1a0b61-01cd-4e7f-860f-6f8e485083d1","timestamp":"2026-12-30T14:34:58.8951124Z","trace_id":"aae81c96-a593-40ab-a1cb-f1b8030573ff"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T14:34:58.8935559Z"},"template":"/api/v1/orders/{id_1}","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1001/pay","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-30T14:34:58.8935559Z","currency":"CNY","customer_id":"hm_90d9aaff780c38b88a5720143757efb4","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798641298896,"request_id":"b5ba5f49-a841-44e6-bfaf-30d27b987319","timestamp":"2026-12-30T14:34:58.8967008Z","trace_id":"3944183d-174d-4a03-b5e5-763e8e524c43"},"paid_at":"2026-12-30T14:34:58.8967008Z","price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"paid","updated_at":"2026-12-30T14:34:58.8967008Z"},"template":"/api/v1/orders/{id_1}/pay","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzkwZDlhYWZmNzgwYzM4Yjg4YTU3MjAxNDM3NTdlZmI0IiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX3RhaWwiLCJxdHkiOjF9XX0=","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T14:34:58.8983898Z","currency":"CNY","customer_id":"hm_90d9aaff780c38b88a5720143757efb4","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798641298898,"request_id":"d65b51b8-75d6-482d-ac38-44a52a4e0be6","timestamp":"2026-12-30T14:34:58.8983898Z","trace_id":"e1487386-7c77-449e-9d0c-c394bb5e617b"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T14:34:58.8983898Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders/ord_1002","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-30T14:34:58.8983898Z","currency":"CNY","customer_id":"hm_90d9aaff780c38b88a5720143757efb4","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798641298899,"request_id":"dbcafad9-fa70-483d-90fc-8f3bb52920c6","timestamp":"2026-12-30T14:34:58.8994272Z","trace_id":"f73e68b9-a7f8-49c6-83a2-48c1aaaa336e"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T14:34:58.8983898Z"},"template":"/api/v1/orders/{id_1}","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1002/cancel","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"cancelled_at":"2026-12-30T14:34:58.9004551Z","created_at":"2026-12-30T14:34:58.8983898Z","currency":"CNY","customer_id":"hm_90d9aaff780c38b88a5720143757efb4","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798641298900,"request_id":"1612f2e7-3c33-4b6b-852d-115b54d8f99b","timestamp":"2026-12-30T14:34:58.9004551Z","trace_id":"4fc41a3c-f40b-4d1c-b91b-c450ca21c00c"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"cancelled","updated_at":"2026-12-30T14:34:58.9004551Z"},"template":"/api/v1/orders/{id_1}/cancel","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1002/pay","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":409,"expected_json":{"error":"order_cancelled","message":"cancelled orders cannot be paid","meta":{"epoch_ms":1798641298901,"request_id":"501ce5c2-2f78-4048-aad6-27eb59dc881f","timestamp":"2026-12-30T14:34:58.901999Z","trace_id":"a3c85e2f-d76e-494a-8dc8-dc8e6abcb4af"}},"template":"/api/v1/orders/{id_1}/pay","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzkwZDlhYWZmNzgwYzM4Yjg4YTU3MjAxNDM3NTdlZmI0IiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX3RhaWwiLCJxdHkiOjF9XX0=","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T14:34:58.9033395Z","currency":"CNY","customer_id":"hm_90d9aaff780c38b88a5720143757efb4","id":"ord_1003","items":[{"id":"item_1003_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798641298903,"request_id":"4af75951-fb30-49d8-b661-1ad7a671d90f","timestamp":"2026-12-30T14:34:58.9033395Z","trace_id":"10fee7f6-4473-4769-8467-8e7a0ea3cae7"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T14:34:58.9033395Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzkwZDlhYWZmNzgwYzM4Yjg4YTU3MjAxNDM3NTdlZmI0IiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2Jhc2ljIiwicXR5IjoyfV19","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T14:34:58.9044948Z","currency":"CNY","customer_id":"hm_90d9aaff780c38b88a5720143757efb4","id":"ord_1004","items":[{"id":"item_1004_1","product_id":"prod_basic","qty":2,"subtotal":99,"unit_price":49.5}],"meta":{"epoch_ms":1798641298904,"request_id":"ba7b2b43-5708-4df2-ba87-bead0a6df2f7","timestamp":"2026-12-30T14:34:58.9044948Z","trace_id":"eeb1f450-c5b5-46b6-8398-853441605e2b"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T14:34:58.9044948Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzkwZDlhYWZmNzgwYzM4Yjg4YTU3MjAxNDM3NTdlZmI0IiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2J1bmRsZSIsInF0eSI6MX1dfQ==","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T14:34:58.905532Z","currency":"CNY","customer_id":"hm_90d9aaff780c38b88a5720143757efb4","id":"ord_1005","items":[{"id":"item_1005_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798641298905,"request_id":"11f9d7e8-d207-4862-ba97-0d81a08650e8","timestamp":"2026-12-30T14:34:58.905532Z","trace_id":"6153f730-f00b-4616-a2bf-8c5df9bff20a"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T14:34:58.905532Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders","query":"customer_id=hm_90d9aaff780c38b88a5720143757efb4\u0026limit=50\u0026sort=id_desc","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"items":[{"created_at":"2026-12-30T14:34:58.905532Z","currency":"CNY","customer_id":"hm_90d9aaff780c38b88a5720143757efb4","id":"ord_1005","items":[{"id":"item_1005_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"created_at":"2026-12-30T14:34:58.905532Z"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T14:34:58.905532Z"},{"created_at":"2026-12-30T14:34:58.9044948Z","currency":"CNY","customer_id":"hm_90d9aaff780c38b88a5720143757efb4","id":"ord_1004","items":[{"id":"item_1004_1","product_id":"prod_basic","qty":2,"subtotal":99,"unit_price":49.5}],"meta":{"created_at":"2026-12-30T14:34:58.9044948Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T14:34:58.9044948Z"},{"created_at":"2026-12-30T14:34:58.9033395Z","currency":"CNY","customer_id":"hm_90d9aaff780c38b88a5720143757efb4","id":"ord_1003","items":[{"id":"item_1003_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"created_at":"2026-12-30T14:34:58.9033395Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T14:34:58.9033395Z"},{"cancelled_at":"2026-12-30T14:34:58.9004551Z","created_at":"2026-12-30T14:34:58.8983898Z","currency":"CNY","customer_id":"hm_90d9aaff780c38b88a5720143757efb4","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"created_at":"2026-12-30T14:34:58.8983898Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"cancelled","updated_at":"2026-12-30T14:34:58.9004551Z"},{"created_at":"2026-12-30T14:34:58.8935559Z","currency":"CNY","customer_id":"hm_90d9aaff780c38b88a5720143757efb4","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"created_at":"2026-12-30T14:34:58.8935559Z"},"paid_at":"2026-12-30T14:34:58.8967008Z","price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"paid","updated_at":"2026-12-30T14:34:58.8967008Z"}],"meta":{"epoch_ms":1798641298906,"request_id":"3d60e581-5ba8-47f0-8fc3-71d6c805571d","timestamp":"2026-12-30T14:34:58.9065675Z","trace_id":"bff4ae03-21d7-47c3-b65b-b396eafb28b9"},"next_cursor":null,"sort":"id_desc","total":5},"template":"/api/v1/orders","protocol":"http"}];
const WS_STEPS = [];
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
      const url = base + step.path + (step.query ? '?' + step.query : '');
      ws.connect(url, {}, function (socket) {
        socket.on('open', function () {
          (step.texts || []).forEach((text) => socket.send(applyText(text)));
        });
        socket.on('message', function () {});
        socket.setTimeout(function () { socket.close(); }, 400);
      });
    });
  }
}
