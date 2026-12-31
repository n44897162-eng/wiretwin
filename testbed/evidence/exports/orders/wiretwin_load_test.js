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
const STEPS = [{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798692874991,"request_id":"e6fd0b1d-6f27-4d67-8a72-b83791e0fef5","timestamp":"2026-12-31T04:54:34.9915819Z","trace_id":"65bc1520-1c27-48a9-8659-98d8a7382db2"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798692875001,"request_id":"94527c19-2db4-483b-849e-436d7344a0bb","timestamp":"2026-12-31T04:54:35.001451Z","trace_id":"70ef7dff-d5ce-4870-87ea-b17ca09c121e"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798692875005,"request_id":"ad4ac39c-0d9e-407c-958c-408d7b459696","timestamp":"2026-12-31T04:54:35.0050322Z","trace_id":"20facfe2-a438-4ce2-80eb-01cd6e5be153"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"GET","path":"/api/v1/products/prod_tail","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"currency":"CNY","id":"prod_tail","meta":{"epoch_ms":1798692875009,"request_id":"75e15ded-2993-4e32-94f2-da50be40a66d","timestamp":"2026-12-31T04:54:35.0096224Z","trace_id":"8936f240-56f1-4d09-986d-6f882003b582"},"name":"Tail Latency Widget","price":99,"rating":4.8,"stock":42,"tags":["widget","latency"]},"template":"/api/v1/products/prod_tail","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtX2I1Y2NmMDAwNmRjMTgyNDAyZTM0MzY4NzY2MGMwZWZkIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2J1bmRsZSIsInF0eSI6MX1dfQ==","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-31T04:54:35.0142775Z","currency":"CNY","customer_id":"hm_b5ccf0006dc182402e343687660c0efd","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798692875014,"request_id":"8218f42f-893a-4b72-ab5f-feba90a90f65","timestamp":"2026-12-31T04:54:35.0142775Z","trace_id":"4ec74a56-5f95-41ea-89b9-11f6e26b9837"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T04:54:35.0142775Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders/ord_1001","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-31T04:54:35.0142775Z","currency":"CNY","customer_id":"hm_b5ccf0006dc182402e343687660c0efd","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798692875015,"request_id":"9ecfb331-f4cd-4b08-9b7f-14a68764a740","timestamp":"2026-12-31T04:54:35.0153365Z","trace_id":"13a82ca8-532a-4e1f-af26-1784c8e8cb4e"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T04:54:35.0142775Z"},"template":"/api/v1/orders/{id_1}","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1001/pay","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-31T04:54:35.0142775Z","currency":"CNY","customer_id":"hm_b5ccf0006dc182402e343687660c0efd","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798692875016,"request_id":"e8741274-d07e-4d80-b65e-b1546ea50394","timestamp":"2026-12-31T04:54:35.016364Z","trace_id":"519a015b-bfb9-4d0f-896b-b1d002ea1d17"},"paid_at":"2026-12-31T04:54:35.016364Z","price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"paid","updated_at":"2026-12-31T04:54:35.016364Z"},"template":"/api/v1/orders/{id_1}/pay","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtX2I1Y2NmMDAwNmRjMTgyNDAyZTM0MzY4NzY2MGMwZWZkIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX3RhaWwiLCJxdHkiOjF9XX0=","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-31T04:54:35.0173968Z","currency":"CNY","customer_id":"hm_b5ccf0006dc182402e343687660c0efd","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798692875017,"request_id":"023e76f1-5732-4e6d-9568-1a255c21ce86","timestamp":"2026-12-31T04:54:35.0173968Z","trace_id":"e3bf3d55-735f-48f5-ad10-0fa781f37ef5"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T04:54:35.0173968Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders/ord_1002","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"created_at":"2026-12-31T04:54:35.0173968Z","currency":"CNY","customer_id":"hm_b5ccf0006dc182402e343687660c0efd","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798692875017,"request_id":"ddc4fad1-76fe-4efa-a952-b957b356650b","timestamp":"2026-12-31T04:54:35.0179069Z","trace_id":"fb91eeb2-b9e8-48b8-94e1-bfb9a7997540"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T04:54:35.0173968Z"},"template":"/api/v1/orders/{id_1}","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1002/cancel","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"cancelled_at":"2026-12-31T04:54:35.0189431Z","created_at":"2026-12-31T04:54:35.0173968Z","currency":"CNY","customer_id":"hm_b5ccf0006dc182402e343687660c0efd","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798692875018,"request_id":"40572c5e-4fe0-4574-b8d8-ac4a677c7e01","timestamp":"2026-12-31T04:54:35.0189431Z","trace_id":"d8d61747-f108-428d-8484-f14b57f849dd"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"cancelled","updated_at":"2026-12-31T04:54:35.0189431Z"},"template":"/api/v1/orders/{id_1}/cancel","protocol":"http"},{"method":"POST","path":"/api/v1/orders/ord_1002/pay","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":409,"expected_json":{"error":"order_cancelled","message":"cancelled orders cannot be paid","meta":{"epoch_ms":1798692875020,"request_id":"efe405c4-31fa-431e-b873-28b32d23c4fd","timestamp":"2026-12-31T04:54:35.0208811Z","trace_id":"1e7bd3bc-930b-4ce7-a852-60e6e62ff187"}},"template":"/api/v1/orders/{id_1}/pay","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtX2I1Y2NmMDAwNmRjMTgyNDAyZTM0MzY4NzY2MGMwZWZkIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX3RhaWwiLCJxdHkiOjF9XX0=","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-31T04:54:35.0223324Z","currency":"CNY","customer_id":"hm_b5ccf0006dc182402e343687660c0efd","id":"ord_1003","items":[{"id":"item_1003_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"epoch_ms":1798692875022,"request_id":"11a1c0cc-9858-4ecf-bbb2-655c6bb07917","timestamp":"2026-12-31T04:54:35.0223324Z","trace_id":"0391ce1f-3b03-445a-a514-3242a79d3c09"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T04:54:35.0223324Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtX2I1Y2NmMDAwNmRjMTgyNDAyZTM0MzY4NzY2MGMwZWZkIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2Jhc2ljIiwicXR5IjoyfV19","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-31T04:54:35.0233494Z","currency":"CNY","customer_id":"hm_b5ccf0006dc182402e343687660c0efd","id":"ord_1004","items":[{"id":"item_1004_1","product_id":"prod_basic","qty":2,"subtotal":99,"unit_price":49.5}],"meta":{"epoch_ms":1798692875023,"request_id":"c8fb1c63-e747-4578-bd4e-20e16e4963cc","timestamp":"2026-12-31T04:54:35.0233494Z","trace_id":"59100393-f26f-46be-85fc-f0d6475ab902"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T04:54:35.0233494Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"POST","path":"/api/v1/orders","query":"","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Content-Type":["application/json"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"eyJjdXN0b21lcl9pZCI6ImhtX2I1Y2NmMDAwNmRjMTgyNDAyZTM0MzY4NzY2MGMwZWZkIiwiaXRlbXMiOlt7InByb2R1Y3RfaWQiOiJwcm9kX2J1bmRsZSIsInF0eSI6MX1dfQ==","content_type":"application/json","expected_status":201,"expected_json":{"created_at":"2026-12-31T04:54:35.0238671Z","currency":"CNY","customer_id":"hm_b5ccf0006dc182402e343687660c0efd","id":"ord_1005","items":[{"id":"item_1005_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"epoch_ms":1798692875023,"request_id":"8edf088c-32e3-4824-ad41-43d446c7988f","timestamp":"2026-12-31T04:54:35.0238671Z","trace_id":"ecbe85dd-54f6-431d-971f-12146247445d"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T04:54:35.0238671Z"},"template":"/api/v1/orders","protocol":"http"},{"method":"GET","path":"/api/v1/orders","query":"customer_id=hm_b5ccf0006dc182402e343687660c0efd\u0026limit=50\u0026sort=id_desc","headers":{"Accept":["*/*"],"Accept-Language":["*"],"Sec-Fetch-Mode":["cors"],"User-Agent":["node"]},"body_b64":"","content_type":"","expected_status":200,"expected_json":{"items":[{"created_at":"2026-12-31T04:54:35.0238671Z","currency":"CNY","customer_id":"hm_b5ccf0006dc182402e343687660c0efd","id":"ord_1005","items":[{"id":"item_1005_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"created_at":"2026-12-31T04:54:35.0238671Z"},"price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T04:54:35.0238671Z"},{"created_at":"2026-12-31T04:54:35.0233494Z","currency":"CNY","customer_id":"hm_b5ccf0006dc182402e343687660c0efd","id":"ord_1004","items":[{"id":"item_1004_1","product_id":"prod_basic","qty":2,"subtotal":99,"unit_price":49.5}],"meta":{"created_at":"2026-12-31T04:54:35.0233494Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T04:54:35.0233494Z"},{"created_at":"2026-12-31T04:54:35.0223324Z","currency":"CNY","customer_id":"hm_b5ccf0006dc182402e343687660c0efd","id":"ord_1003","items":[{"id":"item_1003_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"created_at":"2026-12-31T04:54:35.0223324Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"created","updated_at":"2026-12-31T04:54:35.0223324Z"},{"cancelled_at":"2026-12-31T04:54:35.0189431Z","created_at":"2026-12-31T04:54:35.0173968Z","currency":"CNY","customer_id":"hm_b5ccf0006dc182402e343687660c0efd","id":"ord_1002","items":[{"id":"item_1002_1","product_id":"prod_tail","qty":1,"subtotal":99,"unit_price":99}],"meta":{"created_at":"2026-12-31T04:54:35.0173968Z"},"price":99,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"cancelled","updated_at":"2026-12-31T04:54:35.0189431Z"},{"created_at":"2026-12-31T04:54:35.0142775Z","currency":"CNY","customer_id":"hm_b5ccf0006dc182402e343687660c0efd","id":"ord_1001","items":[{"id":"item_1001_1","product_id":"prod_bundle","qty":1,"subtotal":129.5,"unit_price":129.5}],"meta":{"created_at":"2026-12-31T04:54:35.0142775Z"},"paid_at":"2026-12-31T04:54:35.016364Z","price":129.5,"shipping":{"address":"100 Causality Road","city":"Shanghai","country":"CN","recipient":"WireTwin Demo","zip":"200000"},"status":"paid","updated_at":"2026-12-31T04:54:35.016364Z"}],"meta":{"epoch_ms":1798692875024,"request_id":"6ffe86ee-0a55-4bab-81a3-96f4c216c905","timestamp":"2026-12-31T04:54:35.0243815Z","trace_id":"4a3bac9d-baec-440f-9043-c2b28e33f412"},"next_cursor":null,"sort":"id_desc","total":5},"template":"/api/v1/orders","protocol":"http"}];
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
