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
const STEPS = [{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798620606172,"request_id":"f131a360-e803-48d0-aaaf-d11086def27e","timestamp":"2026-12-30T08:50:06.1728116Z","trace_id":"2b17d8ee-6c2f-4f50-9c0c-253a41c96bb5"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798620606183,"request_id":"03723698-cc09-47bf-ab1e-2f062450e799","timestamp":"2026-12-30T08:50:06.1838095Z","trace_id":"59fd497f-15ef-451b-aa25-ebf70f550062"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798620606188,"request_id":"2b0142e7-e164-447d-b9a5-32edc3a213d9","timestamp":"2026-12-30T08:50:06.1884199Z","trace_id":"ebbb5a72-9d8b-40f2-a741-7c204dcfd88d"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798620606192,"request_id":"9c028afe-ce5f-427e-99c2-98aed26d7a61","timestamp":"2026-12-30T08:50:06.1924844Z","trace_id":"6d8b84de-eae3-4a3c-a870-25e3f0188e30"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtX2UyZDAwNjEyMjA5ZjcwZjJhNjU4NDY0NzcwMzNlYzAxIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2J1bmRsZSIsInF0eSI6MX1dfQ==","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T08:50:06.1961617Z","currency":"CNY","customer_id":"hm_e2d00612209f70f2a65846477033ec01","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798620606196,"request_id":"58b6d142-40a5-40b2-a00d-4c19508b1325","timestamp":"2026-12-30T08:50:06.1961617Z","trace_id":"fb8cc1e8-93c1-4803-8b9e-ad2d315cce73"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T08:50:06.1961617Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders/ord_1001","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-30T08:50:06.1961617Z","currency":"CNY","customer_id":"hm_e2d00612209f70f2a65846477033ec01","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798620606197,"request_id":"6b2d29bd-8b72-416f-9936-c196566f17d9","timestamp":"2026-12-30T08:50:06.197712Z","trace_id":"9b9c41bc-6efa-438b-924d-8570c751b047"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T08:50:06.1961617Z"},"template":"/api/v1/orders/{id_1}","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1001/pay","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-30T08:50:06.1961617Z","currency":"CNY","customer_id":"hm_e2d00612209f70f2a65846477033ec01","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798620606198,"request_id":"0119e3fc-71a9-4193-9288-720b47d7ebd3","timestamp":"2026-12-30T08:50:06.1987367Z","trace_id":"ffc2a415-0cb4-444e-9f3d-ac4ef7765f71"},"paid_at":"2026-12-30T08:50:06.1987367Z","price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"paid","updated_at":"2026-12-30T08:50:06.1987367Z"},"template":"/api/v1/orders/{id_1}/pay","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtX2UyZDAwNjEyMjA5ZjcwZjJhNjU4NDY0NzcwMzNlYzAxIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX3RhaWwiLCJxdHkiOjF9XX0=","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T08:50:06.1997612Z","currency":"CNY","customer_id":"hm_e2d00612209f70f2a65846477033ec01","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798620606199,"request_id":"50c69b09-40bf-4b31-9197-94616650c0c8","timestamp":"2026-12-30T08:50:06.1997612Z","trace_id":"b974360a-026a-49b4-add7-801a92f5501f"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T08:50:06.1997612Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders/ord_1002","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-30T08:50:06.1997612Z","currency":"CNY","customer_id":"hm_e2d00612209f70f2a65846477033ec01","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798620606200,"request_id":"f1b735ae-e763-4207-a250-a2c9fbd004d6","timestamp":"2026-12-30T08:50:06.2007834Z","trace_id":"6993a017-89a7-4b26-bc20-dd2e49dc91db"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T08:50:06.1997612Z"},"template":"/api/v1/orders/{id_1}","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1002/cancel","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"cancelled_at":"2026-12-30T08:50:06.2018221Z","created_at":"2026-12-30T08:50:06.1997612Z","currency":"CNY","customer_id":"hm_e2d00612209f70f2a65846477033ec01","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798620606201,"request_id":"8585b7a2-453c-4f53-8f1d-fd81b61fbd21","timestamp":"2026-12-30T08:50:06.2018221Z","trace_id":"b5ec8e29-d47d-4d0b-9ad8-8b94585c0c5f"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"cancelled","updated_at":"2026-12-30T08:50:06.2018221Z"},"template":"/api/v1/orders/{id_1}/cancel","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1002/pay","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":409,"expected_json":{"error":"order_cancelled","message":"cancelled orders cannot be paid","meta":{"epoch_ms":1798620606202,"request_id":"15f69624-4fc1-4330-9a6c-9d14939b529f","timestamp":"2026-12-30T08:50:06.2028488Z","trace_id":"d249b32c-a537-4984-bfdb-3fdce9a90b1d"}},"template":"/api/v1/orders/{id_1}/pay","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtX2UyZDAwNjEyMjA5ZjcwZjJhNjU4NDY0NzcwMzNlYzAxIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX3RhaWwiLCJxdHkiOjF9XX0=","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T08:50:06.2044613Z","currency":"CNY","customer_id":"hm_e2d00612209f70f2a65846477033ec01","id":"ord_1003","items":[{"id":"item_1003_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798620606204,"request_id":"1a71ce62-1459-4269-8b2e-7e82b68f4e57","timestamp":"2026-12-30T08:50:06.2044613Z","trace_id":"063d2bba-137f-46fa-8072-97a88b9bde82"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T08:50:06.2044613Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtX2UyZDAwNjEyMjA5ZjcwZjJhNjU4NDY0NzcwMzNlYzAxIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2Jhc2ljIiwicXR5IjoyfV19","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T08:50:06.2049661Z","currency":"CNY","customer_id":"hm_e2d00612209f70f2a65846477033ec01","id":"ord_1004","items":[{"id":"item_1004_1","product_id":"prod_basic","qty":2,"subtotal":99,"unit_price":49.5}],"meta":{"epoch_ms":1798620606204,"request_id":"84e95bb2-4a16-4595-b3d2-0ffe51da2135","timestamp":"2026-12-30T08:50:06.2049661Z","trace_id":"dfddbf99-41fc-47c8-bec6-4d1f8eeea359"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T08:50:06.2049661Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtX2UyZDAwNjEyMjA5ZjcwZjJhNjU4NDY0NzcwMzNlYzAxIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2J1bmRsZSIsInF0eSI6MX1dfQ==","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-30T08:50:06.2059966Z","currency":"CNY","customer_id":"hm_e2d00612209f70f2a65846477033ec01","id":"ord_1005","items":[{"id":"item_1005_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798620606205,"request_id":"7301bab1-67b3-4ea7-9874-9b0f16279ce8","timestamp":"2026-12-30T08:50:06.2059966Z","trace_id":"c52fd314-06f1-4ad6-8489-1214a380a02e"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T08:50:06.2059966Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders","query":"customer_id=hm_e2d00612209f70f2a65846477033ec01\u0026limit=50\u0026sort=id_desc","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"items":[{"created_at":"2026-12-30T08:50:06.2059966Z","currency":"CNY","customer_id":"hm_e2d00612209f70f2a65846477033ec01","id":"ord_1005","items":[{"id":"item_1005_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"created_at":"2026-12-30T08:50:06.2059966Z"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T08:50:06.2059966Z"},{"created_at":"2026-12-30T08:50:06.2049661Z","currency":"CNY","customer_id":"hm_e2d00612209f70f2a65846477033ec01","id":"ord_1004","items":[{"id":"item_1004_1","product_id":"prod_basic","qty":2,"subtotal":99,"unit_price":49.5}],"meta":{"created_at":"2026-12-30T08:50:06.2049661Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T08:50:06.2049661Z"},{"created_at":"2026-12-30T08:50:06.2044613Z","currency":"CNY","customer_id":"hm_e2d00612209f70f2a65846477033ec01","id":"ord_1003","items":[{"id":"item_1003_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"created_at":"2026-12-30T08:50:06.2044613Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-30T08:50:06.2044613Z"},{"cancelled_at":"2026-12-30T08:50:06.2018221Z","created_at":"2026-12-30T08:50:06.1997612Z","currency":"CNY","customer_id":"hm_e2d00612209f70f2a65846477033ec01","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"created_at":"2026-12-30T08:50:06.1997612Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"cancelled","updated_at":"2026-12-30T08:50:06.2018221Z"},{"created_at":"2026-12-30T08:50:06.1961617Z","currency":"CNY","customer_id":"hm_e2d00612209f70f2a65846477033ec01","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"created_at":"2026-12-30T08:50:06.1961617Z"},"paid_at":"2026-12-30T08:50:06.1987367Z","price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"paid","updated_at":"2026-12-30T08:50:06.1987367Z"}],"meta":{"epoch_ms":1798620606207,"request_id":"0888381e-ec03-4cd9-95e3-bc94c4e65026","timestamp":"2026-12-30T08:50:06.2070223Z","trace_id":"23f80159-872e-43fa-a11e-20559d821d51"},"next_cursor":null,"sort":"id_desc","total":5},"template":"/api/v1/orders","protocol":"http"}];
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
