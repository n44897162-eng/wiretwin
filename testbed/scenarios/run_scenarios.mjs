#!/usr/bin/env node
// Deterministic stateful scenario driver for the WireTwin testbed.
// Usage: node testbed/scenarios/run_scenarios.mjs <orders|ai|collab> <baseUrl> [v1|v2]

import http2 from 'node:http2';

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
  for (let i = 0; i < 3; i++) send({ type: 'ping' });
  for (let i = 0; i < 3; i++) await waitFor((m) => m.type === 'pong', `pong #${i + 1}`);
  out.push('heartbeat ping/pong x3');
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

function pbVarint(n) {
  const out = [];
  let v = BigInt(n);
  while (v >= 0x80n) { out.push(Number((v & 0x7fn) | 0x80n)); v >>= 7n; }
  out.push(Number(v));
  return Buffer.from(out);
}
function pbString(field, str) {
  const b = Buffer.from(str, 'utf8');
  return Buffer.concat([pbVarint((field << 3) | 2), pbVarint(b.length), b]);
}
function grpcEncodeFrame(payload) {
  const hdr = Buffer.alloc(5);
  hdr[0] = 0;
  hdr.writeUInt32BE(payload.length, 1);
  return Buffer.concat([hdr, payload]);
}
function grpcParseFrames(body) {
  const frames = [];
  let pos = 0;
  while (pos + 5 <= body.length) {
    const len = body.readUInt32BE(pos + 1);
    if (pos + 5 + len > body.length) break;
    frames.push(body.subarray(pos + 5, pos + 5 + len));
    pos += 5 + len;
  }
  return frames;
}
function readVarint(buf, pos) {
  let v = 0n, shift = 0n;
  while (pos < buf.length) {
    const b = buf[pos++];
    v |= BigInt(b & 0x7f) << shift;
    if (b < 0x80) return { value: v, pos };
    shift += 7n;
  }
  return { value: v, pos };
}
function decodeApproval(buf) {
  const out = {};
  let pos = 0;
  while (pos < buf.length) {
    const tag = readVarint(buf, pos); pos = tag.pos;
    const field = Number(tag.value >> 3n), wire = Number(tag.value & 7n);
    if (wire === 0) { const v = readVarint(buf, pos); pos = v.pos; if (field === 2) out.decision = Number(v.value); }
    else if (wire === 1) { if (field === 3) out.amount = buf.readDoubleLE(pos); pos += 8; }
    else if (wire === 2) { const l = readVarint(buf, pos); pos = l.pos; const b = buf.subarray(pos, pos + Number(l.value)); pos += Number(l.value); if (field === 1) out.id = b.toString('utf8'); }
    else if (wire === 5) pos += 4;
    else break;
  }
  return out;
}
function grpcConnect() {
  return base.startsWith('https') ? http2.connect(base, { rejectUnauthorized: false }) : http2.connect(base);
}

async function grpcCall(method, payload) {
  const client = grpcConnect();
  return new Promise((resolve, reject) => {
    const chunks = [];
    let headers = {};
    let trailers = {};
    const req = client.request({
      ':method': 'POST',
      ':path': '/approval.ApprovalService/' + method,
      'content-type': 'application/grpc',
      'te': 'trailers',
    });
    req.on('response', (h) => { headers = h; });
    req.on('trailers', (t) => { trailers = t; });
    req.on('data', (c) => chunks.push(c));
    req.on('end', () => {
      client.close();
      resolve({ headers, trailers, body: Buffer.concat(chunks) });
    });
    req.on('error', (err) => { client.close(); reject(err); });
    req.end(grpcEncodeFrame(payload));
  });
}

async function runGRPC() {
  const out = [];
  for (let i = 0; i < 4; i++) {
    const resp = await grpcCall('GetApproval', pbString(1, 'apr_1001'));
    assert(resp.trailers['grpc-status'] === '0', `GetApproval grpc-status=${resp.trailers['grpc-status']}`);
    const frames = grpcParseFrames(resp.body);
    assert(frames.length === 1, `GetApproval expected 1 frame, got ${frames.length}`);
    const msg = decodeApproval(frames[0]);
    assert(msg.id === 'apr_1001', `GetApproval id=${msg.id}`);
    if (variant === 'v1') {
      assert(msg.decision === 1 && msg.amount === 12.5, `v1 GetApproval decision=${msg.decision} amount=${msg.amount}`);
    } else {
      assert(msg.decision === 2 && msg.amount === 13.5, `v2 GetApproval decision=${msg.decision} amount=${msg.amount}`);
    }
    out.push(`GetApproval#${i + 1} id=${msg.id} decision=${msg.decision} amount=${msg.amount}`);
  }
  const created = await grpcCall('CreateApproval', Buffer.concat([pbString(1, 'apr_2001'), pbString(2, 'approve'), pbString(3, 'scenario')]));
  const createdFrames = grpcParseFrames(created.body);
  assert(createdFrames.length === 1 && decodeApproval(createdFrames[0]).id === 'apr_2001', 'CreateApproval response mismatch');
  out.push(`CreateApproval id=apr_2001 decision=${decodeApproval(createdFrames[0]).decision}`);
  const watched = await grpcCall('WatchApprovals', pbString(1, 'apr_1001'));
  const watchFrames = grpcParseFrames(watched.body).map(decodeApproval);
  assert(watchFrames.length === 2, `WatchApprovals expected 2 frames, got ${watchFrames.length}`);
  if (variant === 'v1') {
    assert(watchFrames[0].decision === 1 && watchFrames[1].decision === 2, `v1 watch decisions=${watchFrames.map((m) => m.decision)}`);
  } else {
    assert(watchFrames[0].decision === 2 && watchFrames[1].decision === 3, `v2 watch decisions=${watchFrames.map((m) => m.decision)}`);
  }
  out.push(`WatchApprovals frames=${watchFrames.length} decisions=${watchFrames.map((m) => m.decision).join(',')}`);
  const bidi = await new Promise((resolve, reject) => {
    const client = grpcConnect();
    const replies = [];
    let pending = Buffer.alloc(0);
    let trailers = {};
    const req = client.request({
      ':method': 'POST',
      ':path': '/approval.ApprovalService/Chat',
      'content-type': 'application/grpc',
      'te': 'trailers',
    });
    req.on('trailers', (t) => { trailers = t; });
    req.on('data', (chunk) => {
      pending = Buffer.concat([pending, chunk]);
      while (pending.length >= 5) {
        const len = pending.readUInt32BE(1);
        if (pending.length < 5 + len) break;
        const frame = pending.subarray(0, 5 + len);
        pending = pending.subarray(5 + len);
        replies.push(decodeApproval(frame.subarray(5)));
        if (replies.length < 3) {
          const nextId = 'apr_bidi_' + (replies.length + 1);
          req.write(grpcEncodeFrame(pbString(1, nextId)));
        } else {
          req.end();
        }
      }
    });
    req.on('end', () => { client.close(); resolve({ replies, trailers }); });
    req.on('error', (err) => { client.close(); reject(err); });
    req.write(grpcEncodeFrame(pbString(1, 'apr_bidi_1')));
  });
  assert(bidi.trailers['grpc-status'] === '0', `Chat grpc-status=${bidi.trailers['grpc-status']}`);
  assert(bidi.replies.length === 3, `Chat expected 3 replies, got ${bidi.replies.length}`);
  assert(bidi.replies.map((m) => m.id).join(',') === 'apr_bidi_1,apr_bidi_2,apr_bidi_3', `Chat reply ids=${bidi.replies.map((m) => m.id)}`);
  const wantDecision = variant === 'v1' ? 2 : 3;
  assert(bidi.replies.every((m) => m.decision === wantDecision), `Chat decisions=${bidi.replies.map((m) => m.decision)}`);
  out.push(`Chat bidi frames=${bidi.replies.length} ids=${bidi.replies.map((m) => m.id).join(',')} decision=${wantDecision}`);
  console.log(`grpc scenario (${variant}) OK: ${out.length} exchanges\n  ` + out.join('\n  '));
}

async function runLLM() {
  const out = [];
  const chat = await http('POST', '/v1/chat/completions', {
    model: 'gpt-4o-mini', stream: true, messages: [{ role: 'user', content: 'weather in Shanghai?' }],
  });
  assert(chat.status === 200 && chat.headers.get('content-type')?.includes('text/event-stream'), `chat stream status ${chat.status}`);
  const wantTool = variant === 'v1' ? 'get_weather' : 'lookup_weather';
  const wantFinish = variant === 'v1' ? 'tool_calls' : 'length';
  assert(chat.text.includes(wantTool), `chat stream missing tool ${wantTool}`);
  assert(chat.text.includes(wantFinish), `chat stream missing finish ${wantFinish}`);
  assert(chat.text.includes('[DONE]'), 'chat stream missing [DONE]');
  out.push(`chat stream 200 tool=${wantTool} finish=${wantFinish} events=${(chat.text.match(/^data: /gm) || []).length}`);

  const chatJson = await http('POST', '/v1/chat/completions', {
    model: 'gpt-4o-mini', stream: false, messages: [{ role: 'user', content: 'weather in Shanghai?' }],
  });
  assert(chatJson.status === 200 && chatJson.json?.choices?.[0]?.message?.tool_calls?.[0]?.function?.name === wantTool, `chat json tool mismatch: ${chatJson.text.slice(0, 160)}`);
  out.push(`chat json 200 tool=${wantTool} finish=${chatJson.json.choices[0].finish_reason}`);

  const anth = await http('POST', '/v1/messages', { model: 'claude-3-7-sonnet', max_tokens: 128, messages: [{ role: 'user', content: 'hi' }] });
  const wantStop = variant === 'v1' ? 'end_turn' : 'max_tokens';
  assert(anth.status === 200 && anth.json?.stop_reason === wantStop, `anthropic stop_reason mismatch: ${anth.text.slice(0, 160)}`);
  out.push(`anthropic 200 stop_reason=${wantStop}`);

  const init = await http('POST', '/mcp', { jsonrpc: '2.0', id: 1, method: 'initialize', params: { protocolVersion: '2025-03-26', clientInfo: { name: 'scenario', version: '1' } } });
  assert(init.status === 200 && init.json?.result?.protocolVersion, `mcp initialize failed: ${init.text.slice(0, 160)}`);
  out.push(`mcp initialize 200 protocol=${init.json.result.protocolVersion}`);

  const list = await http('POST', '/mcp?stream=1', { jsonrpc: '2.0', id: 2, method: 'tools/list', params: {} }, { Accept: 'text/event-stream' });
  assert(list.status === 200 && list.headers.get('content-type')?.includes('text/event-stream'), `mcp tools/list stream failed: ${list.status}`);
  const dataLine = list.text.split('\n').find((l) => l.startsWith('data: ')) || '';
  const listed = JSON.parse(dataLine.slice(6));
  assert(Array.isArray(listed.result?.tools) && listed.result.tools.length >= 2, `mcp tools/list payload unexpected: ${list.text.slice(0, 200)}`);
  out.push(`mcp tools/list 200 stream=true tools=${listed.result.tools.length}`);

  const weather = await http('POST', '/mcp', { jsonrpc: '2.0', id: 3, method: 'tools/call', params: { name: 'get_weather', arguments: { city: 'Shanghai' } } });
  assert(weather.status === 200 && JSON.stringify(weather.json?.result || {}).includes('Shanghai'), `mcp get_weather failed: ${weather.text.slice(0, 160)}`);
  out.push('mcp tools/call:get_weather 200');

  const time = await http('POST', '/mcp', { jsonrpc: '2.0', id: 4, method: 'tools/call', params: { name: 'get_time', arguments: { tz: 'UTC' } } });
  assert(time.status === 200 && JSON.stringify(time.json?.result || {}).includes('UTC'), `mcp get_time failed: ${time.text.slice(0, 160)}`);
  out.push('mcp tools/call:get_time 200');

  console.log(`llm scenario (${variant}) OK: ${out.length} exchanges\n  ` + out.join('\n  '));
}

const main = async () => {
  if (service === 'orders') await runOrders();
  else if (service === 'ai') await runAI();
  else if (service === 'collab') await runCollab();
  else if (service === 'grpc') await runGRPC();
  else if (service === 'llm') await runLLM();
  else throw new Error(`unknown service ${service}`);
};
main().catch((err) => {
  console.error(`scenario failed: ${err.message}`);
  process.exit(1);
});
