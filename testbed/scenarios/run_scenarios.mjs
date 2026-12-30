#!/usr/bin/env node
// Deterministic stateful scenario driver for the WireTwin testbed.
// Usage: node testbed/scenarios/run_scenarios.mjs <orders|ai|collab> <baseUrl> [v1|v2]

const [, , service = 'orders', baseArg = 'http://127.0.0.1:18101', variant = 'v1'] = process.argv;
const base = baseArg.replace(/\/+$/, '');

async function http(method, path, body, headers = {}) {
  const res = await fetch(base + path, {
    method,
    headers: { ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}), ...headers },
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });
  const text = await res.text();
  let json = null;
  try { json = JSON.parse(text); } catch {}
  return { status: res.status, json, text, headers: res.headers };
}

function assert(cond, msg) {
  if (!cond) throw new Error(msg);
}

async function runOrders() {
  const out = [];
  for (let i = 0; i < 4; i++) {
    const r = await http('GET', '/api/v1/products/prod_tail');
    assert(r.status === 200, `product status ${r.status}`);
    out.push(`product#${i + 1} 200`);
  }
  const create = async (items) => {
    const r = await http('POST', '/api/v1/orders', { customer_id: 'cust_demo', items });
    assert(r.status === 201 && r.json && r.json.id, `create failed: ${r.status} ${r.text.slice(0, 200)}`);
    out.push(`create ${r.json.id} 201 price=${JSON.stringify(r.json.price)} zip=${r.json.shipping?.zip}`);
    return r.json.id;
  };
  // Flow 1: create -> get -> pay.
  const o1 = await create([{ product_id: 'prod_bundle', qty: 1 }]);
  let r = await http('GET', `/api/v1/orders/${o1}`);
  assert(r.status === 200, `get ${o1} status ${r.status}`);
  out.push(`get ${o1} 200`);
  r = await http('POST', `/api/v1/orders/${o1}/pay`);
  out.push(`pay ${o1} ${r.status} status=${r.json?.status}`);
  if (variant === 'v1') assert(r.status === 200, 'v1 pay should succeed');

  // Flow 2: create -> get -> cancel -> pay (v1 409, v2 unauthorized 200).
  const o2 = await create([{ product_id: 'prod_tail', qty: 1 }]);
  r = await http('GET', `/api/v1/orders/${o2}`);
  out.push(`get ${o2} 200 zip=${r.json?.shipping?.zip}`);
  r = await http('POST', `/api/v1/orders/${o2}/cancel`);
  out.push(`cancel ${o2} ${r.status} status=${r.json?.status}`);
  if (variant === 'v1') assert(r.status === 200, 'v1 cancel should succeed');
  r = await http('POST', `/api/v1/orders/${o2}/pay`);
  out.push(`pay-after-cancel ${o2} ${r.status} status=${r.json?.status ?? r.json?.error}`);
  if (variant === 'v1') assert(r.status === 409, `v1 pay-after-cancel should be 409, got ${r.status}`);
  else assert(r.status === 200, `v2 pay-after-cancel should be 200 (bug 3), got ${r.status}`);

  // Flow 3: more orders for pagination.
  await create([{ product_id: 'prod_tail', qty: 1 }]);
  await create([{ product_id: 'prod_basic', qty: 2 }]);
  await create([{ product_id: 'prod_bundle', qty: 1 }]);
  r = await http('GET', '/api/v1/orders?customer_id=cust_demo&limit=50&sort=id_desc');
  assert(r.status === 200 && Array.isArray(r.json?.items), `list failed ${r.status}`);
  out.push(`list 200 items=${r.json.items.length} total=${r.json.total}`);
  if (variant === 'v2') {
    assert(r.json.items.length === 4, `v2 list should drop one item (bug 5), got ${r.json.items.length}`);
  }
  console.log(`orders scenario (${variant}) OK: ${out.length} exchanges\n  ` + out.join('\n  '));
}

async function runAI() {
  const out = [];
  const call = async (prompt, extra = {}) => {
    const r = await http('POST', '/v1/chat/completions', {
      model: 'gpt-wiretwin', stream: true, messages: [{ role: 'user', content: prompt }], ...extra,
    });
    assert(r.status === 200, `chat status ${r.status}`);
    assert(r.headers.get('content-type')?.includes('text/event-stream'), 'missing SSE content-type');
    const hasDone = r.text.includes('data: [DONE]');
    const chunks = (r.text.match(/^data: /gm) || []).length;
    out.push(`chat "${prompt}" 200 events=${chunks} done=${hasDone}`);
    return r.text;
  };
  await call('hello-normal');
  await call('chunk-only');
  await call('utf8-boundary');
  await call('done-check', { stream_options: { include_usage: true } });
  console.log(`ai scenario (${variant}) OK: ${out.length} exchanges\n  ` + out.join('\n  '));
}

async function runCollab() {
  const wsUrl = base.replace(/^http/, 'ws') + '/ws/rooms/room-1?user=alice&token=secret-token';
  const ws = new WebSocket(wsUrl);
  ws.binaryType = 'arraybuffer';
  const queue = [];
  const waiters = [];
  let closeInfo = null;
  let closeResolve;
  const closePromise = new Promise((resolve) => { closeResolve = resolve; });
  const push = (msg) => {
    const idx = waiters.findIndex((w) => w.pred(msg));
    if (idx >= 0) {
      const w = waiters.splice(idx, 1)[0];
      clearTimeout(w.timer);
      w.resolve(msg);
    } else {
      queue.push(msg);
    }
  };
  const waitFor = (pred, label, timeout = 2500) => {
    const idx = queue.findIndex(pred);
    if (idx >= 0) return Promise.resolve(queue.splice(idx, 1)[0]);
    return new Promise((resolve, reject) => {
      const w = { pred, resolve };
      w.timer = setTimeout(() => {
        const i = waiters.indexOf(w);
        if (i >= 0) waiters.splice(i, 1);
        reject(new Error(`timeout waiting for ${label}; close=${JSON.stringify(closeInfo)} queue=${queue.map((m) => m.type || m.kind).join(',')}`));
      }, timeout);
      waiters.push(w);
    });
  };
  ws.addEventListener('message', (ev) => {
    if (typeof ev.data === 'string') {
      let parsed = null;
      try { parsed = JSON.parse(ev.data); } catch {}
      push({ kind: 'text', type: parsed?.type || 'unknown', json: parsed, raw: ev.data });
    } else {
      push({ kind: 'binary', type: 'binary', bytes: ev.data.byteLength, data: ev.data });
    }
  });
  ws.addEventListener('close', (ev) => {
    closeInfo = { code: ev.code, reason: ev.reason, wasClean: ev.wasClean };
    closeResolve(closeInfo);
  });
  ws.addEventListener('error', () => {});
  await new Promise((resolve, reject) => {
    ws.addEventListener('open', resolve, { once: true });
    setTimeout(() => reject(new Error('websocket open timeout')), 3000);
  });
  const send = (obj) => ws.send(JSON.stringify(obj));
  const out = [];
  let welcome = await waitFor((m) => m.type === 'welcome', 'welcome');
  out.push(`welcome user=${welcome.json.user} seq=${welcome.json.seq}`);
  send({ type: 'join', user: 'alice' });
  let m = await waitFor((x) => x.type === 'presence', 'presence');
  out.push(`presence seq=${m.json.seq}`);
  send({ type: 'chat', text: 'hello twin' });
  m = await waitFor((x) => x.type === 'chat', 'chat');
  out.push(`chat seq=${m.json.seq} text=${m.json.text}`);
  send({ type: 'snapshot' });
  m = await waitFor((x) => x.kind === 'binary', 'binary snapshot');
  out.push(`snapshot binary bytes=${m.bytes}`);
  if (variant === 'v2') {
    const dv = new DataView(m.data);
    const magic = String.fromCharCode(dv.getUint8(0), dv.getUint8(1), dv.getUint8(2), dv.getUint8(3));
    const declared = dv.getUint32(4);
    assert(magic === 'WTS1' && m.bytes < 8 + declared, `v2 snapshot should be truncated, got ${m.bytes} declared=${declared} magic=${magic}`);
  }
  send({ type: 'explode' });
  m = await waitFor((x) => x.type === 'error', 'error');
  out.push(`explode error=${m.json.code}`);
  let earlyClose = false;
  if (variant === 'v2') {
    const info = await Promise.race([closePromise, new Promise((r) => setTimeout(() => r(null), 800))]);
    earlyClose = !!info;
    if (info) out.push(`early close code=${info.code} reason=${info.reason}`);
    assert(info && info.code === 1011, `v2 explode should close 1011, got ${JSON.stringify(info)}`);
  }
  if (!earlyClose) {
    await new Promise((r) => setTimeout(r, 30));
    send({ type: 'chat', text: 'after-explode' });
    m = await waitFor((x) => x.type === 'chat' && x.json.text === 'after-explode', 'chat after explode');
    out.push(`chat-after-explode seq=${m.json.seq} text=${m.json.text}`);
    ws.close(1000, 'done');
    const info = await Promise.race([closePromise, new Promise((r) => setTimeout(() => r(null), 1500))]);
    if (info) out.push(`close code=${info.code}`);
    else out.push('close timeout');
    if (variant === 'v1') assert(info && info.code === 1000, `v1 close should be 1000, got ${JSON.stringify(info)}`);
  }
  try { ws.close(); } catch {}
  console.log(`collab scenario (${variant}) OK: ${out.length} steps\n  ` + out.join('\n  '));
}

const main = async () => {
  if (service === 'orders') await runOrders();
  else if (service === 'ai') await runAI();
  else if (service === 'collab') await runCollab();
  else throw new Error(`unknown service ${service}`);
};
main().catch((err) => {
  console.error(`scenario failed: ${err.message}`);
  process.exit(1);
});
