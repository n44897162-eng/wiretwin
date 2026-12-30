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
const STEPS = [{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798635729820,"request_id":"e7e401de-af18-4d12-9a14-547eb5f3e806","timestamp":"2026-12-30T13:02:09.8204712Z","trace_id":"ec287cc7-9701-4437-a850-fb14d22e8ea0"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798635729830,"request_id":"a68c6c64-8752-4a0e-a399-f5ab97e4885b","timestamp":"2026-12-30T13:02:09.8301678Z","trace_id":"4d1c4c1e-2c80-4e64-b87a-c2a5bbc7a4e7"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798635729834,"request_id":"630f81b6-eb07-4bbc-94c2-09007f437764","timestamp":"2026-12-30T13:02:09.8340525Z","trace_id":"8f3915cd-0b88-4e42-acd3-22ff072bc834"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798635729837,"request_id":"fa800947-e87c-4a6e-b53e-8f138f661fc2","timestamp":"2026-12-30T13:02:09.8377823Z","trace_id":"9b0f7b23-0b63-4467-8458-dbbc6953c24a"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzkwYmM2YzI5YWE1NTc3YmQ3OGIxMzg5OWM2ZGU5NzM5IiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2J1bmRsZSIsInF0eSI6MX1dfQ==","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T13:02:09.8408239Z","currency":"CNY","customer_id":"hm_90bc6c29aa5577bd78b13899c6de9739","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798635729840,"request_id":"4839326c-5f2e-4ee2-b3e8-47bc8c5bd0d7","timestamp":"2026-12-30T13:02:09.8408239Z","trace_id":"8c2f4e20-5ba7-4a61-94d3-513074398116"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T13:02:09.8408239Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders/ord_1001","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-30T13:02:09.8408239Z","currency":"CNY","customer_id":"hm_90bc6c29aa5577bd78b13899c6de9739","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798635729842,"request_id":"d456dac2-c0c7-4fcb-98c8-81f07fe9126f","timestamp":"2026-12-30T13:02:09.8423597Z","trace_id":"ca1d6755-6be7-4595-9fa7-a10f3e854dcb"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T13:02:09.8408239Z"},"template":"/api/v1/orders/{id_1}","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1001/pay","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-30T13:02:09.8408239Z","currency":"CNY","customer_id":"hm_90bc6c29aa5577bd78b13899c6de9739","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798635729843,"request_id":"6eec4ae9-8bc5-4b36-bbdb-f71c8dc76740","timestamp":"2026-12-30T13:02:09.8437404Z","trace_id":"78bf5171-06af-4802-81ce-3d11d8fedb1c"},"paid_at":"2026-12-30T13:02:09.8437404Z","price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"paid","updated_at":"2026-12-30T13:02:09.8437404Z"},"template":"/api/v1/orders/{id_1}/pay","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzkwYmM2YzI5YWE1NTc3YmQ3OGIxMzg5OWM2ZGU5NzM5IiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX3RhaWwiLCJxdHkiOjF9XX0=","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T13:02:09.8447582Z","currency":"CNY","customer_id":"hm_90bc6c29aa5577bd78b13899c6de9739","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798635729844,"request_id":"bef13c71-dc70-4a42-895e-f5351f5d9944","timestamp":"2026-12-30T13:02:09.8447582Z","trace_id":"cd7431d2-299b-4457-8e6d-ece9cca85aad"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T13:02:09.8447582Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders/ord_1002","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-30T13:02:09.8447582Z","currency":"CNY","customer_id":"hm_90bc6c29aa5577bd78b13899c6de9739","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798635729845,"request_id":"23c09c7c-c6ad-438f-bb36-6d0df9962983","timestamp":"2026-12-30T13:02:09.8452712Z","trace_id":"174f49d3-69ba-4851-9163-61fae468820e"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T13:02:09.8447582Z"},"template":"/api/v1/orders/{id_1}","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1002/cancel","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"cancelled_at":"2026-12-30T13:02:09.8464101Z","created_at":"2026-12-30T13:02:09.8447582Z","currency":"CNY","customer_id":"hm_90bc6c29aa5577bd78b13899c6de9739","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798635729846,"request_id":"23f19d2b-a0f6-43ad-8075-1b3df14436ec","timestamp":"2026-12-30T13:02:09.8464101Z","trace_id":"eaf1c072-74c4-4ea4-b431-54f4a2e25157"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"cancelled","updated_at":"2026-12-30T13:02:09.8464101Z"},"template":"/api/v1/orders/{id_1}/cancel","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1002/pay","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":409,"expected_json":{"error":"order_cancelled","message":"cancelled orders cannot be paid","meta":{"epoch_ms":1798635729847,"request_id":"6d7e8aa2-76b0-4aac-884d-408571e0aa0d","timestamp":"2026-12-30T13:02:09.8479614Z","trace_id":"371bc0d7-f883-4560-b13b-645eb1d91bce"}},"template":"/api/v1/orders/{id_1}/pay","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzkwYmM2YzI5YWE1NTc3YmQ3OGIxMzg5OWM2ZGU5NzM5IiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX3RhaWwiLCJxdHkiOjF9XX0=","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T13:02:09.849547Z","currency":"CNY","customer_id":"hm_90bc6c29aa5577bd78b13899c6de9739","id":"ord_1003","items":[{"id":"item_1003_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798635729849,"request_id":"c9b82c53-6a35-4697-b64c-9f66106ac61a","timestamp":"2026-12-30T13:02:09.849547Z","trace_id":"dfbfc329-46a5-4fbe-8e62-30ab7880eea6"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T13:02:09.849547Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzkwYmM2YzI5YWE1NTc3YmQ3OGIxMzg5OWM2ZGU5NzM5IiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2Jhc2ljIiwicXR5IjoyfV19","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T13:02:09.850569Z","currency":"CNY","customer_id":"hm_90bc6c29aa5577bd78b13899c6de9739","id":"ord_1004","items":[{"id":"item_1004_1","product_id":"prod_basic","qty":2,"subtotal":99,"unit_price":49.5}],"meta":{"epoch_ms":1798635729850,"request_id":"c8bee246-fd31-45eb-a711-af9565a86f41","timestamp":"2026-12-30T13:02:09.850569Z","trace_id":"65543949-334d-4f17-af4a-9fbb72820283"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T13:02:09.850569Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtXzkwYmM2YzI5YWE1NTc3YmQ3OGIxMzg5OWM2ZGU5NzM5IiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2J1bmRsZSIsInF0eSI6MX1dfQ==","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T13:02:09.8515998Z","currency":"CNY","customer_id":"hm_90bc6c29aa5577bd78b13899c6de9739","id":"ord_1005","items":[{"id":"item_1005_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798635729851,"request_id":"277c4897-50df-4377-9dfe-e543d7a5763f","timestamp":"2026-12-30T13:02:09.8515998Z","trace_id":"e53cfe67-d151-4743-9ce0-4d40753b39ec"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T13:02:09.8515998Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders","query":"customer_id=hm_90bc6c29aa5577bd78b13899c6de9739\u0026limit=50\u0026sort=id_desc","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"items":[{"created_at":"2026-12-30T13:02:09.8515998Z","currency":"CNY","customer_id":"hm_90bc6c29aa5577bd78b13899c6de9739","id":"ord_1005","items":[{"id":"item_1005_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"created_at":"2026-12-30T13:02:09.8515998Z"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T13:02:09.8515998Z"},{"created_at":"2026-12-30T13:02:09.850569Z","currency":"CNY","customer_id":"hm_90bc6c29aa5577bd78b13899c6de9739","id":"ord_1004","items":[{"id":"item_1004_1","product_id":"prod_basic","qty":2,"subtotal":99,"unit_price":49.5}],"meta":{"created_at":"2026-12-30T13:02:09.850569Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T13:02:09.850569Z"},{"created_at":"2026-12-30T13:02:09.849547Z","currency":"CNY","customer_id":"hm_90bc6c29aa5577bd78b13899c6de9739","id":"ord_1003","items":[{"id":"item_1003_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"created_at":"2026-12-30T13:02:09.849547Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T13:02:09.849547Z"},{"cancelled_at":"2026-12-30T13:02:09.8464101Z","created_at":"2026-12-30T13:02:09.8447582Z","currency":"CNY","customer_id":"hm_90bc6c29aa5577bd78b13899c6de9739","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"created_at":"2026-12-30T13:02:09.8447582Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"cancelled","updated_at":"2026-12-30T13:02:09.8464101Z"},{"created_at":"2026-12-30T13:02:09.8408239Z","currency":"CNY","customer_id":"hm_90bc6c29aa5577bd78b13899c6de9739","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"created_at":"2026-12-30T13:02:09.8408239Z"},"paid_at":"2026-12-30T13:02:09.8437404Z","price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"paid","updated_at":"2026-12-30T13:02:09.8437404Z"}],"meta":{"epoch_ms":1798635729852,"request_id":"4a166b6c-eac6-4183-a72f-f62ff20fb6a2","timestamp":"2026-12-30T13:02:09.8521127Z","trace_id":"fc01c6aa-d198-4320-9e07-892f3878e3de"},"next_cursor":null,"sort":"id_desc","total":5},"template":"/api/v1/orders","protocol":"http"}];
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
