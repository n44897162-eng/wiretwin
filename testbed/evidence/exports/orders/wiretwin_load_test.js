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
const STEPS = [{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798683509941,"request_id":"21a11d1f-305a-4b86-9d9f-1265a6f53f30","timestamp":"2026-12-31T02:18:29.9411085Z","trace_id":"60d1e192-77dc-425f-82fd-29db9296084f"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798683509951,"request_id":"c4e2e22f-b400-4290-b0d0-56c088ba86a6","timestamp":"2026-12-31T02:18:29.9510066Z","trace_id":"36d01f56-3b3c-436a-8fff-583ac7b9f7db"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798683509954,"request_id":"fb1fa7ad-bd46-47c4-9677-d6841d9671c6","timestamp":"2026-12-31T02:18:29.9546676Z","trace_id":"62a7cd7b-4007-4a95-9ed8-9b5263a0a744"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798683509958,"request_id":"a0fa611f-15ad-48e3-9e4c-68b54e33a44a","timestamp":"2026-12-31T02:18:29.9580753Z","trace_id":"af60daa3-2b3d-42ab-9726-25ed06fd3376"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzYyNmU1NmYxMmFlYzc4ZWUyZjViZTY3MGU0ZjU3NjhlIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2J1bmRsZSIsInF0eSI6MX1dfQ==","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-31T02:18:29.9616592Z","currency":"CNY","customer_id":"hm_626e56f12aec78ee2f5be670e4f5768e","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798683509961,"request_id":"38dd1758-d477-4bfd-96b4-b6db3de67b93","timestamp":"2026-12-31T02:18:29.9616592Z","trace_id":"113327d8-581d-4bdf-9087-a142e492b31e"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T02:18:29.9616592Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders/ord_1001","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-31T02:18:29.9616592Z","currency":"CNY","customer_id":"hm_626e56f12aec78ee2f5be670e4f5768e","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798683509963,"request_id":"692d4a95-73b3-41c1-9176-e062a8e291ed","timestamp":"2026-12-31T02:18:29.9633457Z","trace_id":"b35372f1-332f-4907-8182-15479e87f2ac"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T02:18:29.9616592Z"},"template":"/api/v1/orders/{id_1}","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1001/pay","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-31T02:18:29.9616592Z","currency":"CNY","customer_id":"hm_626e56f12aec78ee2f5be670e4f5768e","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798683509964,"request_id":"f2c1cd9d-3507-4ffb-9bb0-425ef0008f76","timestamp":"2026-12-31T02:18:29.9643741Z","trace_id":"5a3302df-dde8-4fba-847d-562da36215b5"},"paid_at":"2026-12-31T02:18:29.9643741Z","price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"paid","updated_at":"2026-12-31T02:18:29.9643741Z"},"template":"/api/v1/orders/{id_1}/pay","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzYyNmU1NmYxMmFlYzc4ZWUyZjViZTY3MGU0ZjU3NjhlIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX3RhaWwiLCJxdHkiOjF9XX0=","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-31T02:18:29.9664173Z","currency":"CNY","customer_id":"hm_626e56f12aec78ee2f5be670e4f5768e","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798683509966,"request_id":"9ffb319e-4e3f-4d09-bf70-83b909b5b4db","timestamp":"2026-12-31T02:18:29.9664173Z","trace_id":"0b1ff8ac-a528-4bf6-8f2a-2060505509bf"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T02:18:29.9664173Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders/ord_1002","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-31T02:18:29.9664173Z","currency":"CNY","customer_id":"hm_626e56f12aec78ee2f5be670e4f5768e","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798683509967,"request_id":"5497abe8-098a-489a-950f-7f703eec7630","timestamp":"2026-12-31T02:18:29.9674558Z","trace_id":"2820f9e8-da09-44fc-989d-b8af39d41b41"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T02:18:29.9664173Z"},"template":"/api/v1/orders/{id_1}","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1002/cancel","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"cancelled_at":"2026-12-31T02:18:29.9684981Z","created_at":"2026-12-31T02:18:29.9664173Z","currency":"CNY","customer_id":"hm_626e56f12aec78ee2f5be670e4f5768e","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798683509968,"request_id":"f3b17c33-fd49-4741-83d2-6d193d61dc95","timestamp":"2026-12-31T02:18:29.9684981Z","trace_id":"7f137b8e-d553-4c9d-a17a-3d8d28fcd905"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"cancelled","updated_at":"2026-12-31T02:18:29.9684981Z"},"template":"/api/v1/orders/{id_1}/cancel","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1002/pay","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":409,"expected_json":{"error":"order_cancelled","message":"cancelled orders cannot be paid","meta":{"epoch_ms":1798683509970,"request_id":"a24c6bd4-0731-4280-872b-4897cfe126a5","timestamp":"2026-12-31T02:18:29.9700399Z","trace_id":"3f9e4585-5282-4375-a5a8-71d776311bae"}},"template":"/api/v1/orders/{id_1}/pay","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzYyNmU1NmYxMmFlYzc4ZWUyZjViZTY3MGU0ZjU3NjhlIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX3RhaWwiLCJxdHkiOjF9XX0=","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-31T02:18:29.9712764Z","currency":"CNY","customer_id":"hm_626e56f12aec78ee2f5be670e4f5768e","id":"ord_1003","items":[{"id":"item_1003_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798683509971,"request_id":"d1e9f0ea-249f-4b69-8d19-b6f7598ef5c5","timestamp":"2026-12-31T02:18:29.9712764Z","trace_id":"abe84e4b-704e-4a8b-a2ec-345d5c923933"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T02:18:29.9712764Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzYyNmU1NmYxMmFlYzc4ZWUyZjViZTY3MGU0ZjU3NjhlIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2Jhc2ljIiwicXR5IjoyfV19","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-31T02:18:29.9723321Z","currency":"CNY","customer_id":"hm_626e56f12aec78ee2f5be670e4f5768e","id":"ord_1004","items":[{"id":"item_1004_1","product_id":"prod_basic","qty":2,"subtotal":99,"unit_price":49.5}],"meta":{"epoch_ms":1798683509972,"request_id":"db8138d6-0b18-40f2-a570-58cfd4ce0f4d","timestamp":"2026-12-31T02:18:29.9723321Z","trace_id":"e62807fa-1f5b-47a5-9df1-61414087452e"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T02:18:29.9723321Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzYyNmU1NmYxMmFlYzc4ZWUyZjViZTY3MGU0ZjU3NjhlIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2J1bmRsZSIsInF0eSI6MX1dfQ==","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-31T02:18:29.9733714Z","currency":"CNY","customer_id":"hm_626e56f12aec78ee2f5be670e4f5768e","id":"ord_1005","items":[{"id":"item_1005_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798683509973,"request_id":"21a2761f-9238-4db6-a263-afec5c6d490e","timestamp":"2026-12-31T02:18:29.9733714Z","trace_id":"ef4e85ca-7640-4343-b527-d81c025a4db3"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T02:18:29.9733714Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders","query":"customer_id=hm_626e56f12aec78ee2f5be670e4f5768e\u0026limit=50\u0026sort=id_desc","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"items":[{"created_at":"2026-12-31T02:18:29.9733714Z","currency":"CNY","customer_id":"hm_626e56f12aec78ee2f5be670e4f5768e","id":"ord_1005","items":[{"id":"item_1005_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"created_at":"2026-12-31T02:18:29.9733714Z"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T02:18:29.9733714Z"},{"created_at":"2026-12-31T02:18:29.9723321Z","currency":"CNY","customer_id":"hm_626e56f12aec78ee2f5be670e4f5768e","id":"ord_1004","items":[{"id":"item_1004_1","product_id":"prod_basic","qty":2,"subtotal":99,"unit_price":49.5}],"meta":{"created_at":"2026-12-31T02:18:29.9723321Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T02:18:29.9723321Z"},{"created_at":"2026-12-31T02:18:29.9712764Z","currency":"CNY","customer_id":"hm_626e56f12aec78ee2f5be670e4f5768e","id":"ord_1003","items":[{"id":"item_1003_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"created_at":"2026-12-31T02:18:29.9712764Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T02:18:29.9712764Z"},{"cancelled_at":"2026-12-31T02:18:29.9684981Z","created_at":"2026-12-31T02:18:29.9664173Z","currency":"CNY","customer_id":"hm_626e56f12aec78ee2f5be670e4f5768e","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"created_at":"2026-12-31T02:18:29.9664173Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"cancelled","updated_at":"2026-12-31T02:18:29.9684981Z"},{"created_at":"2026-12-31T02:18:29.9616592Z","currency":"CNY","customer_id":"hm_626e56f12aec78ee2f5be670e4f5768e","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"created_at":"2026-12-31T02:18:29.9616592Z"},"paid_at":"2026-12-31T02:18:29.9643741Z","price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"paid","updated_at":"2026-12-31T02:18:29.9643741Z"}],"meta":{"epoch_ms":1798683509974,"request_id":"8a635394-50bf-4b60-a257-48e84e3e0158","timestamp":"2026-12-31T02:18:29.9744045Z","trace_id":"b669dc10-c1c8-4098-9ca5-d9df1701372c"},"next_cursor":null,"sort":"id_desc","total":5},"template":"/api/v1/orders","protocol":"http"}];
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
