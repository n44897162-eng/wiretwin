#!/usr/bin/env node
// WireTwin formal end-to-end verification and evidence generator.
// Requires: built bin/wiretwin.exe, bin/testbed.exe, bin/loadgen.exe; Python + pytest; Node + playwright-core.
import { spawn, spawnSync } from 'node:child_process';
import fs from 'node:fs';
import http from 'node:http';
import https from 'node:https';
import net from 'node:net';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const ROOT = path.resolve(__dirname, '..');
const EVIDENCE = path.join(ROOT, 'testbed', 'evidence');
const LOGS_DIR = path.join(EVIDENCE, 'logs');
const EXPORTS_DIR = path.join(EVIDENCE, 'exports');
const SHOTS_DIR = path.join(ROOT, 'docs', 'screenshots');
const BIN = path.join(ROOT, 'bin', 'wiretwin.exe');
const TESTBED_BIN = path.join(ROOT, 'bin', 'testbed.exe');
const LOADGEN_BIN = path.join(ROOT, 'bin', 'loadgen.exe');
const WORK = fs.mkdtempSync(path.join(os.tmpdir(), 'wiretwin-verify-'));
const SALT = path.join(WORK, 'redact.salt');

fs.mkdirSync(EVIDENCE, { recursive: true });
fs.mkdirSync(LOGS_DIR, { recursive: true });
fs.mkdirSync(EXPORTS_DIR, { recursive: true });
fs.mkdirSync(SHOTS_DIR, { recursive: true });

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const rel = (p) => path.relative(ROOT, p).replace(/\\/g, '/');
const procs = new Set();
const usedPorts = new Set();
const results = {
  started_at: new Date().toISOString(),
  environment: {},
  recording: {},
  analysis: {},
  diff: {},
  traps: {},
  self_diff: {},
  exports: {},
  replay: {},
  chaos: {},
  advanced: {},
  grpc: {},
  llm: {},
  transforms: {},
  security: {},
  shadow_isolation: {},
  trends: {},
  shadow: {},
  workspace: {},
  ui: {},
};

function log(msg) {
  process.stdout.write(`[verify] ${msg}\n`);
}
function tail(s, n = 1600) {
  s = String(s || '');
  return s.length > n ? s.slice(-n) : s;
}
let nextPort = 19100;
async function freePort() {
  for (let i = 0; i < 600; i++) {
    const port = nextPort++;
    if (usedPorts.has(port)) continue;
    try {
      await new Promise((resolve, reject) => {
        const srv = net.createServer();
        srv.once('error', reject);
        srv.listen(port, '127.0.0.1', () => srv.close(() => resolve()));
      });
      usedPorts.add(port);
      return port;
    } catch {}
  }
  throw new Error('unable to allocate a free port');
}
function startProc(label, cmd, args, opts = {}) {
  const p = spawn(cmd, args, {
    cwd: ROOT,
    env: { ...process.env, ...(opts.env || {}) },
    stdio: ['ignore', 'pipe', 'pipe'],
    windowsHide: true,
  });
  p._wt = { label, out: '', err: '' };
  p.stdout.on('data', (d) => { p._wt.out += d.toString(); });
  p.stderr.on('data', (d) => { p._wt.err += d.toString(); });
  procs.add(p);
  p.once('exit', () => procs.delete(p));
  return p;
}
function waitExit(p, timeout = 15000) {
  if (!p) return Promise.resolve(null);
  if (p.exitCode !== null) return Promise.resolve(p.exitCode);
  return new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error(`timeout waiting for ${p._wt?.label || 'process'} to exit`)), timeout);
    p.once('exit', (code) => { clearTimeout(timer); resolve(code); });
  });
}
async function stopProc(p) {
  if (!p || p.exitCode !== null) return p?.exitCode ?? null;
  try { p.kill(); } catch {}
  try { return await waitExit(p, 4000); } catch {
    try { spawnSync('taskkill', ['/PID', String(p.pid), '/T', '/F'], { windowsHide: true }); } catch {}
    try { return await waitExit(p, 2000); } catch { return null; }
  }
}
async function waitHttp(url, timeout = 20000, label = url, proc = null) {
  const t0 = Date.now();
  let lastErr = '';
  while (Date.now() - t0 < timeout) {
    if (proc && proc.exitCode !== null) {
      throw new Error(`${label}: process exited early code=${proc.exitCode}\nstdout: ${tail(proc._wt?.out)}\nstderr: ${tail(proc._wt?.err)}`);
    }
    try {
      const res = await fetch(url, { signal: AbortSignal.timeout(1500) });
      if (res.ok) return res;
      lastErr = `status ${res.status}`;
    } catch (e) {
      lastErr = e.message;
    }
    await sleep(120);
  }
  throw new Error(`${label}: timeout waiting for ${url} (${lastErr})${proc ? `\nstdout: ${tail(proc._wt?.out)}\nstderr: ${tail(proc._wt?.err)}` : ''}`);
}
function runSync(label, cmd, args, opts = {}) {
  const r = spawnSync(cmd, args, {
    cwd: opts.cwd || ROOT,
    encoding: 'utf8',
    env: { ...process.env, ...(opts.env || {}) },
    timeout: opts.timeout ?? 180000,
    maxBuffer: 128 * 1024 * 1024,
    windowsHide: true,
  });
  if (opts.saveStdout) fs.writeFileSync(opts.saveStdout, r.stdout || '');
  if (opts.saveStderr) fs.writeFileSync(opts.saveStderr, r.stderr || '');
  const expect = opts.expect ?? 0;
  if (r.error) {
    throw new Error(`${label}: spawn error ${r.error.message}`);
  }
  if (r.status !== expect) {
    throw new Error(`${label}: exit ${r.status} (expected ${expect})\ncmd: ${cmd} ${args.join(' ')}\nstdout: ${tail(r.stdout)}\nstderr: ${tail(r.stderr)}`);
  }
  return r;
}
async function stopAdmin(proc, baseUrl, adminPath = '/__wiretwin/shutdown', headers = {}) {
  try {
    await fetch(baseUrl + adminPath, { method: 'POST', headers, signal: AbortSignal.timeout(4000) });
  } catch {}
  try {
    const code = await waitExit(proc, 9000);
    return code;
  } catch {
    return await stopProc(proc);
  }
}
async function startTarget(service, variant, extraArgs = []) {
  const port = await freePort();
  const proc = startProc(`testbed-${service}-${variant}`, TESTBED_BIN, ['--service', service, '--variant', variant, '--listen', `127.0.0.1:${port}`, ...extraArgs]);
  const url = `http://127.0.0.1:${port}`;
  await waitHttp(url + '/health', 12000, `target ${service}/${variant}`, proc);
  return { url, port, proc, stop: () => stopProc(proc) };
}
async function waitHttps(url, timeout = 12000, label = url, proc = null) {
  const t0 = Date.now();
  let lastErr = '';
  while (Date.now() - t0 < timeout) {
    if (proc && proc.exitCode !== null) {
      throw new Error(`${label}: process exited early code=${proc.exitCode}\nstdout: ${tail(proc._wt?.out)}\nstderr: ${tail(proc._wt?.err)}`);
    }
    try {
      await new Promise((resolve, reject) => {
        const req = https.get(url, { rejectUnauthorized: false, timeout: 1500 }, (res) => {
          res.resume();
          if (res.statusCode === 200) resolve(); else reject(new Error(`status ${res.statusCode}`));
        });
        req.on('error', reject);
        req.on('timeout', () => req.destroy(new Error('timeout')));
      });
      return;
    } catch (e) {
      lastErr = e.message;
    }
    await sleep(120);
  }
  throw new Error(`${label}: timeout waiting for ${url} (${lastErr})${proc ? `\nstdout: ${tail(proc._wt?.out)}\nstderr: ${tail(proc._wt?.err)}` : ''}`);
}
async function startTlsTarget(service, variant) {
  const port = await freePort();
  const proc = startProc(`testbed-${service}-${variant}-tls`, TESTBED_BIN, ['--service', service, '--variant', variant, '--tls', '--listen', `127.0.0.1:${port}`]);
  const url = `https://127.0.0.1:${port}`;
  await waitHttps(url + '/health', 12000, `target ${service}/${variant} tls`, proc);
  return { url, port, proc, stop: () => stopProc(proc) };
}
async function startReplay(wt, extraArgs = []) {
  const port = await freePort();
  const proc = startProc('replay', BIN, ['replay', wt, '--listen', `127.0.0.1:${port}`, ...extraArgs]);
  const url = `http://127.0.0.1:${port}`;
  await waitHttp(url + '/__wiretwin/health', 15000, `replay ${path.basename(wt)}`, proc);
  return { url, port, proc, stop: async () => { await stopAdmin(proc, url); } };
}
async function fetchJSON(url, opts = {}) {
  const res = await fetch(url, { signal: AbortSignal.timeout(opts.timeout ?? 15000), ...opts });
  const text = await res.text();
  let json = null;
  try { json = JSON.parse(text); } catch {}
  return { status: res.status, headers: res.headers, json, text };
}
function parseJUnit(file) {
  const txt = fs.readFileSync(file, 'utf8');
  if (!txt.includes('<testsuite') || !txt.includes('</testsuite>')) {
    throw new Error(`invalid JUnit XML: ${file}`);
  }
  const tests = Number((txt.match(/\btests="(\d+)"/) || [])[1] || 0);
  const failures = Number((txt.match(/\bfailures="(\d+)"/) || [])[1] || 0);
  return { tests, failures, bytes: Buffer.byteLength(txt) };
}
function parseSarif(file) {
  const data = JSON.parse(fs.readFileSync(file, 'utf8'));
  if (data.version !== '2.1.0' || !Array.isArray(data.runs) || data.runs.length === 0) {
    throw new Error(`invalid SARIF 2.1.0: ${file}`);
  }
  const resultsCount = data.runs.reduce((n, run) => n + ((run.results && run.results.length) || 0), 0);
  return { version: data.version, runs: data.runs.length, results: resultsCount, bytes: fs.statSync(file).size };
}
function cleanupSidecars() {
  for (const name of fs.readdirSync(EVIDENCE)) {
    if (!name.endsWith('.wt')) continue;
    const wt = path.join(EVIDENCE, name);
    const wal = wt + '-wal';
    const shm = wt + '-shm';
    if (fs.existsSync(wal)) {
      if (fs.statSync(wal).size > 0) {
        try { runSync(`checkpoint ${name}`, BIN, ['analyze', wt, '--json'], { expect: 0, timeout: 60000 }); } catch {}
      }
      if (fs.existsSync(wal) && fs.statSync(wal).size === 0) {
        try { fs.unlinkSync(wal); } catch {}
      }
    }
    if (fs.existsSync(shm) && !fs.existsSync(wal)) {
      try { fs.unlinkSync(shm); } catch {}
    }
  }
}

// ---------------- 1. Recording: fresh v1 target -> record proxy -> scenario driver ----------------
async function recordService(service) {
  log(`recording ${service} from fresh v1 target`);
  const target = await startTarget(service, 'v1');
  const port = await freePort();
  const proxyUrl = `http://127.0.0.1:${port}`;
  const outPath = path.join(EVIDENCE, `${service}.wt`);
  for (const f of [outPath, outPath + '-wal', outPath + '-shm']) {
    try { fs.unlinkSync(f); } catch {}
  }
  const rec = startProc(`record-${service}`, BIN, [
    'record', '--upstream', target.url, '--listen', `127.0.0.1:${port}`,
    '--out', outPath, '--redact', 'hmac', '--salt-file', SALT, '--name', service,
  ]);
  try {
    await waitHttp(proxyUrl + '/__wiretwin/health', 15000, `record proxy ${service}`, rec);
    const sc = runSync(`scenario ${service}`, 'node', ['testbed/scenarios/run_scenarios.mjs', service, proxyUrl, 'v1'], { expect: 0 });
    fs.writeFileSync(path.join(LOGS_DIR, `${service}-scenario.log`), (sc.stdout || '') + (sc.stderr || ''));
    await sleep(450);
    const code = await stopAdmin(rec, proxyUrl);
    fs.writeFileSync(path.join(LOGS_DIR, `${service}-record.log`), (rec._wt.out || '') + (rec._wt.err || ''));
    if (code !== 0) throw new Error(`record ${service} exit code ${code}`);
    if (!fs.existsSync(outPath) || fs.statSync(outPath).size === 0) throw new Error(`record ${service} did not write ${outPath}`);
    results.recording[service] = {
      file: rel(outPath), bytes: fs.statSync(outPath).size,
      scenario_output: (sc.stdout || '').trim().split('\n'),
      proxy_url: proxyUrl, target_url: target.url,
    };
  } finally {
    await target.stop();
  }
}

function analyzeService(service) {
  log(`analyzing ${service}`);
  const wt = path.join(EVIDENCE, `${service}.wt`);
  const jsonPath = path.join(EVIDENCE, `${service}-analysis.json`);
  const junitPath = path.join(EVIDENCE, `${service}-analysis.xml`);
  const sarifPath = path.join(EVIDENCE, `${service}-analysis.sarif`);
  const r = runSync(`analyze ${service}`, BIN, ['analyze', wt, '--json', '--junit', junitPath, '--sarif', sarifPath], { expect: 0 });
  let data;
  try { data = JSON.parse(r.stdout); } catch (e) {
    throw new Error(`analyze ${service} stdout is not valid JSON: ${tail(r.stdout)}\nstderr: ${tail(r.stderr)}`);
  }
  fs.writeFileSync(jsonPath, JSON.stringify(data, null, 2));
  const junit = parseJUnit(junitPath);
  const sarif = parseSarif(sarifPath);
  const noiseFields = (data.noise && data.noise.fields) || [];
  const noiseHeaders = (data.noise && data.noise.headers) || [];
  const expected = { orders: 15, ai: 4, collab: 1 }[service];
  if (data.stats.exchange_count !== expected) throw new Error(`analyze ${service}: expected ${expected} exchanges, got ${data.stats.exchange_count}`);
  if (!(data.stats.endpoint_count > 0)) throw new Error(`analyze ${service}: endpoint_count=0`);
  results.analysis[service] = {
    json: rel(jsonPath), junit: { file: rel(junitPath), ...junit }, sarif: { file: rel(sarifPath), ...sarif },
    stats: data.stats,
    noise_fields: noiseFields.map((f) => f.path),
    noise_headers: noiseHeaders.map((h) => (typeof h === 'string' ? h : h.name || h.key || JSON.stringify(h))),
  };
}

// ---------------- 2. Semantic diff + 12 trap checks ----------------
function runDiff(name, wt, urlA, urlB, opts = {}) {
  const reportPath = path.join(EVIDENCE, `${name}.md`);
  const jsonPath = path.join(EVIDENCE, `${name}.json`);
  const junitPath = opts.junit || path.join(EVIDENCE, `${name}.xml`);
  const sarifPath = opts.sarif || path.join(EVIDENCE, `${name}.sarif`);
  const args = ['diff', wt, '--target-a', urlA, '--target-b', urlB, '--report', reportPath, '--json', '--rounds', String(opts.rounds ?? 10)];
  if (opts.withReports !== false) args.push('--junit', junitPath, '--sarif', sarifPath);
  const r = runSync(`diff ${name}`, BIN, args, { expect: opts.expect ?? 1, timeout: 240000 });
  let data;
  try { data = JSON.parse(r.stdout); } catch (e) {
    throw new Error(`diff ${name} stdout is not valid JSON: ${tail(r.stdout)}\nstderr: ${tail(r.stderr)}`);
  }
  fs.writeFileSync(jsonPath, JSON.stringify(data, null, 2));
  if (!fs.existsSync(reportPath) || fs.statSync(reportPath).size === 0) throw new Error(`diff ${name}: markdown report missing`);
  const out = {
    json: rel(jsonPath), report: rel(reportPath), data,
    summary: data.summary,
    latency: data.latency || [],
  };
  if (opts.withReports !== false) {
    out.junit = { file: rel(junitPath), ...parseJUnit(junitPath) };
    out.sarif = { file: rel(sarifPath), ...parseSarif(sarifPath) };
  }
  return out;
}
function findingSummary(f) {
  return `${f.category} ${f.path} — ${f.message}`;
}
function evaluateTraps(service, diff) {
  const fsActive = diff.findings || [];
  const lat = diff.latency || [];
  const find = (pred) => fsActive.find(pred);
  const trap = (id, name, match) => {
    const hit = match();
    return { id, service, name, pass: !!hit, detail: hit ? (typeof hit === 'string' ? hit : findingSummary(hit)) : 'not detected in active findings' };
  };
  if (service === 'orders') {
    return [
      trap(1, '价格字段 float → string 类型漂移', () => find((f) => f.category === 'TYPE_DRIFT' && /(^|\.)price$/.test(f.path || '') && typeof f.a === 'number' && typeof f.b === 'string')),
      trap(2, '深层嵌套 shipping.zip 偶发丢失', () => find((f) => f.category === 'SCHEMA_BREAK' && (f.path || '').includes('shipping.zip') && (f.message || '').includes('field missing'))),
      trap(3, '取消订单后仍允许支付（409 → 200）', () => find((f) => f.category === 'STATUS_CHANGE' && (f.path === 'status' || f.path === '$.status') && /\/pay$/.test(f.request_path || '') && Number(f.a) === 409 && Number(f.b) === 200)),
      trap(4, 'prod_tail 商品 +45ms 尾延迟退化', () => {
        const le = lat.find((l) => l.kind === 'latency' && (l.path || l.template || '').includes('prod_tail') && l.significant && Number(l.delta_p95_ms) >= 20);
        const f = find((x) => x.category === 'LATENCY_INCREASE' && (x.path || '').includes('prod_tail'));
        if (!le || !f) return null;
        return `${findingSummary(f)} (Mann-Whitney p=${Number(le.p_value).toExponential(2)}, ΔP95=+${Number(le.delta_p95_ms).toFixed(1)}ms, n=${le.n_a}/${le.n_b})`;
      }),
      trap(5, '分页列表漏掉最后一条记录（total 5 → 4 / 元素缺失）', () => {
        const total = find((f) => f.category === 'VALUE_CHANGE' && f.path === '$.total' && String(f.a) === '5' && String(f.b) === '4');
        if (total) return total;
        return find((f) => f.category === 'SCHEMA_BREAK' && (f.path || '').startsWith('$.items[') && (f.message || '').includes('array element missing'));
      }),
    ];
  }
  if (service === 'ai') {
    return [
      trap(6, 'SSE 重包语义文本被替换（语义重组比对）', () => find((f) => f.category === 'VALUE_CHANGE' && f.path === '$.content' && (f.message || '').includes('recombined SSE'))),
      trap(7, '中文多字节 UTF-8 在 chunk 边界被截断乱码', () => find((f) => f.category === 'ENCODING_CORRUPTION' && f.path === 'stream:utf8')),
      trap(8, '首字延迟 TTFT 退化 +60ms', () => {
        const le = lat.find((l) => l.kind === 'ttft' && l.significant && Number(l.delta_p95_ms) >= 20);
        const f = find((x) => x.category === 'TTFT_INCREASE' && (x.path || '').includes('ttft'));
        if (!le || !f) return null;
        return `${findingSummary(f)} (Mann-Whitney p=${Number(le.p_value).toExponential(2)}, ΔTTFT=+${Number(le.delta_p95_ms).toFixed(1)}ms, n=${le.n_a}/${le.n_b})`;
      }),
      trap(9, '丢失末尾 data: [DONE] 终止帧', () => find((f) => f.category === 'SCHEMA_BREAK' && f.path === 'stream:done' && (f.message || '').includes('[DONE]'))),
    ];
  }
  return [
    trap(10, '广播消息缺失 seq 递增字段', () => find((f) => f.category === 'SCHEMA_BREAK' && /^\$\.ws\[\d+\]\.seq$/.test(f.path || ''))),
    trap(11, '特定操作触发异常 Close 1011', () => find((f) => f.category === 'WS_CLOSE_CODE' && f.path === 'ws:close_code' && Number(f.a) === 1000 && Number(f.b) === 1011)),
    trap(12, '二进制快照帧 Payload 静默截断', () => {
      const f = find((x) => x.category === 'WS_BINARY_CHANGE' && x.a && x.b && Number(x.a.size) > Number(x.b.size));
      return f || null;
    }),
  ];
}

async function diffService(service) {
  log(`diffing ${service} v1 vs v2 with fresh targets`);
  const a = await startTarget(service, 'v1');
  const b = await startTarget(service, 'v2');
  try {
    const name = `${service}-diff`;
    const res = runDiff(name, path.join(EVIDENCE, `${service}.wt`), a.url, b.url, { expect: 1, rounds: 10 });
    const s = res.summary;
    if (s.exit_code !== 1) throw new Error(`${service} diff exit_code expected 1, got ${s.exit_code}`);
    if (!(s.regressions > 0)) throw new Error(`${service} diff produced 0 regressions`);
    if (s.noise_masked <= 0) throw new Error(`${service} diff masked 0 noise findings`);
    const traps = evaluateTraps(service, res.data);
    for (const t of traps) {
      if (!t.pass) throw new Error(`${service} trap #${t.id} (${t.name}) was not detected: ${t.detail}`);
    }
    results.diff[service] = {
      summary: s,
      latency: res.latency,
      json: res.json, report: res.report, junit: res.junit, sarif: res.sarif,
      active_findings: res.data.findings.length,
      masked_findings: (res.data.masked || []).length,
    };
    results.traps[service] = traps;
  } finally {
    await a.stop();
    await b.stop();
  }
}

// ---------------- 3. Self comparison / dynamic noise zero false positives ----------------
async function selfCompare() {
  log('recording dedicated read-only noise-self session');
  const target = await startTarget('orders', 'v1');
  const port = await freePort();
  const proxyUrl = `http://127.0.0.1:${port}`;
  const wt = path.join(EVIDENCE, 'noise-self.wt');
  for (const f of [wt, wt + '-wal', wt + '-shm']) {
    try { fs.unlinkSync(f); } catch {}
  }
  const rec = startProc('record-noise-self', BIN, [
    'record', '--upstream', target.url, '--listen', `127.0.0.1:${port}`,
    '--out', wt, '--redact', 'hmac', '--salt-file', SALT, '--name', 'noise-self',
  ]);
  try {
    await waitHttp(proxyUrl + '/__wiretwin/health', 15000, 'record noise-self', rec);
    for (let i = 0; i < 10; i++) {
      const r = await fetchJSON(proxyUrl + '/api/v1/products/prod_tail');
      if (r.status !== 200) throw new Error(`noise-self product GET failed: ${r.status}`);
      await sleep(12);
    }
    await sleep(350);
    const code = await stopAdmin(rec, proxyUrl);
    if (code !== 0) throw new Error(`record noise-self exit code ${code}`);
    const an = runSync('analyze noise-self', BIN, ['analyze', wt, '--json'], { expect: 0 });
    const data = JSON.parse(an.stdout);
    fs.writeFileSync(path.join(EVIDENCE, 'noise-self-analysis.json'), JSON.stringify(data, null, 2));
    const nf = ((data.noise && data.noise.fields) || []).length;
    const nh = ((data.noise && data.noise.headers) || []).length;
    if (!(nf > 0) || !(nh > 0)) throw new Error(`noise-self analysis did not classify dynamic fields/headers: fields=${nf} headers=${nh}`);
    // Same target on both sides, 10 rounds, read-only endpoint with UUIDs/timestamps/ETag/request-id.
    const d = runDiff('noise-self-diff', wt, target.url, target.url, { expect: 0, rounds: 10, withReports: false });
    if (d.summary.regressions !== 0 || d.summary.exit_code !== 0) {
      throw new Error(`noise-self self-diff false positives: ${JSON.stringify(d.summary)}`);
    }
    if (!(d.summary.noise_masked > 0)) throw new Error('noise-self self-diff masked 0 noise');
    results.self_diff['noise-self'] = {
      mode: 'same backend instance, read-only GET /api/v1/products/prod_tail, 10 recorded exchanges × 10 rounds',
      summary: d.summary, noise_fields: nf, noise_headers: nh, json: d.json, report: d.report,
    };
  } finally {
    await target.stop();
  }

  // Full-session self-diffs with isolated fresh instances of the same baseline version.
  // (The same-instance 10-round zero-false-positive requirement is covered by noise-self above;
  // stateful POST/WS flows mutate a shared instance, so isolated identical v1 instances are used here.)
  for (const service of ['orders', 'ai', 'collab']) {
    log(`self-diff ${service} (isolated fresh v1 instances)`);
    const a = await startTarget(service, 'v1');
    const b = await startTarget(service, 'v1');
    try {
      const name = `${service}-self-diff`;
      const d = runDiff(name, path.join(EVIDENCE, `${service}.wt`), a.url, b.url, { expect: 0, rounds: 10, withReports: false });
      if (d.summary.regressions !== 0 || d.summary.exit_code !== 0) {
        throw new Error(`${service} self-diff false positives: ${JSON.stringify(d.summary)}`);
      }
      results.self_diff[service] = {
        mode: 'two isolated fresh v1 instances replaying the same recorded stateful flow',
        summary: d.summary, json: d.json, report: d.report,
      };
    } finally {
      await b.stop();
      await a.stop();
    }
  }
}

// ---------------- 4. Exports + executable pytest + k6 syntax ----------------
async function exportAndTest(service) {
  log(`exporting ${service} (openapi/pytest/k6) and running pytest`);
  const wt = path.join(EVIDENCE, `${service}.wt`);
  const outDir = path.join(EXPORTS_DIR, service);
  fs.mkdirSync(outDir, { recursive: true });
  for (const fmt of ['openapi', 'pytest', 'k6', 'rules']) {
    runSync(`export ${service} ${fmt}`, BIN, ['export', wt, '--format', fmt, '--out', outDir], { expect: 0 });
  }
  const openapiPath = path.join(outDir, 'openapi.yaml');
  const pytestPath = path.join(outDir, 'test_wiretwin_contract.py');
  const k6Path = path.join(outDir, 'wiretwin_load_test.js');
  const rulesPath = path.join(outDir, '.wiretwin-rules.yaml');
  for (const f of [openapiPath, pytestPath, k6Path, rulesPath]) {
    if (!fs.existsSync(f) || fs.statSync(f).size === 0) throw new Error(`missing export artifact ${f}`);
  }
  const rulesYaml = fs.readFileSync(rulesPath, 'utf8');
  if (!/^rules:/m.test(rulesYaml)) throw new Error(`${service} rules YAML missing rules key`);
  const rulesCount = (rulesYaml.match(/^\s*- path:/gm) || []).length;
  const openapi = fs.readFileSync(openapiPath, 'utf8');
  if (!openapi.includes('openapi: 3.1.0')) throw new Error(`${service} OpenAPI missing 3.1.0 version`);
  if (!openapi.includes('paths:')) throw new Error(`${service} OpenAPI missing paths`);
  const pathCount = (openapi.match(/^  \//gm) || []).length;

  const target = await startTarget(service, 'v1');
  try {
    const env = { ...process.env, WIRETWIN_BASE_URL: target.url, PYTHONIOENCODING: 'utf-8', PYTHONUTF8: '1', PYTHONDONTWRITEBYTECODE: '1' };
    const py = spawnSync('python', ['-m', 'pytest', '-q', '-p', 'no:cacheprovider'], {
      cwd: outDir, encoding: 'utf8', env, timeout: 180000, maxBuffer: 32 * 1024 * 1024, windowsHide: true,
    });
    const pyLog = `$ WIRETWIN_BASE_URL=${target.url} python -m pytest -q -p no:cacheprovider\n\n${py.stdout || ''}${py.stderr || ''}`;
    fs.writeFileSync(path.join(EVIDENCE, `${service}-pytest.txt`), pyLog);
    if (py.status !== 0) throw new Error(`${service} pytest failed exit=${py.status}\n${tail(pyLog)}`);
    const m = (py.stdout || '').match(/(\d+)\s+passed/);
    const passed = m ? Number(m[1]) : 0;
    if (!(passed > 0)) throw new Error(`${service} pytest reported no passed tests: ${tail(py.stdout)}`);
    const failedMatch = (py.stdout || '').match(/(\d+)\s+failed/);
    if (failedMatch && Number(failedMatch[1]) > 0) throw new Error(`${service} pytest reported failures`);

    const k6Tmp = path.join(WORK, `${service}-k6-check.mjs`);
    fs.copyFileSync(k6Path, k6Tmp);
    const k6 = spawnSync('node', ['--check', k6Tmp], { encoding: 'utf8', timeout: 30000, windowsHide: true });
    const k6Log = `$ node --check ${rel(k6Path)} (via ${path.basename(k6Tmp)})\nexit=${k6.status}\n${k6.stdout || ''}${k6.stderr || ''}`;
    fs.writeFileSync(path.join(EVIDENCE, `${service}-k6-check.txt`), k6Log);
    if (k6.status !== 0) throw new Error(`${service} k6 syntax check failed: ${tail(k6Log)}`);
    results.exports[service] = {
      dir: rel(outDir), openapi: { bytes: fs.statSync(openapiPath).size, version: '3.1.0', paths: pathCount },
      pytest: { passed, exit_code: py.status, log: rel(path.join(EVIDENCE, `${service}-pytest.txt`)) },
      k6: { syntax_check: 'passed', bytes: fs.statSync(k6Path).size, log: rel(path.join(EVIDENCE, `${service}-k6-check.txt`)) },
      rules: { file: rel(rulesPath), bytes: fs.statSync(rulesPath).size, rules: rulesCount },
    };
  } finally {
    await target.stop();
  }
}


// ---------------- 4.1 Advanced auth/header/safe-only/hooks + rules round-trip ----------------
async function advancedChecks() {
  log('advanced auth/header/safe-only/hooks diff + replay safe-only + rules round-trip');
  const ordersWt = path.join(EVIDENCE, 'orders.wt');
  const port = await freePort();
  const serverScript = path.join(WORK, 'auth-target.mjs');
  fs.writeFileSync(serverScript, [
    "import http from 'node:http';",
    "const port = Number(process.argv[2]);",
    "let authHits = 0; let badHits = 0; const seen = [];",
    "const fixedMeta = { request_id: 'fixed', trace_id: 'fixed', timestamp: '2026-01-01T00:00:00Z', epoch_ms: 1 };",
    "const server = http.createServer((req, res) => {",
    "  if (req.url === '/__health') { res.writeHead(200, { 'Content-Type': 'application/json' }); res.end('{\"ok\":true}'); return; }",
    "  if (req.url === '/__stats') { res.writeHead(200, { 'Content-Type': 'application/json' }); res.end(JSON.stringify({ authHits, badHits, seen: seen.slice(0, 8) })); return; }",
    "  const authOk = req.headers['authorization'] === 'Bearer verify-token' && req.headers['x-verify'] === '1';",
    "  if (!authOk) {",
    "    badHits++;",
    "    res.writeHead(401, { 'Content-Type': 'application/json' });",
    "    res.end(JSON.stringify({ error: 'unauthorized' }));",
    "    return;",
    "  }",
    "  authHits++;",
    "  seen.push(req.method + ' ' + req.url);",
    "  if (req.method === 'GET') {",
    "    const pathOnly = req.url.split('?')[0];",
    "    let body;",
    "    if (pathOnly.includes('/products/')) {",
    "      body = { id: 'prod_tail', name: 'Tail Latency Bundle', price: 12.5, currency: 'CNY', stock: 10, rating: 4.5, tags: [], meta: fixedMeta };",
    "    } else if (pathOnly.includes('/orders/')) {",
    "      const id = decodeURIComponent(pathOnly.split('/').pop());",
    "      body = { id, status: 'pending', price: 12.5, currency: 'CNY', items: [], shipping: { zip: '100000' }, meta: fixedMeta };",
    "    } else {",
    "      body = { items: [], total: 0, page: 1, limit: 50, meta: fixedMeta };",
    "    }",
    "    res.writeHead(200, { 'Content-Type': 'application/json' });",
    "    res.end(JSON.stringify(body));",
    "    return;",
    "  }",
    "  if (req.method === 'POST' && req.url === '/api/v1/orders') {",
    "    res.writeHead(201, { 'Content-Type': 'application/json' });",
    "    res.end(JSON.stringify({ status: 'pending', price: 12.5, currency: 'CNY', shipping: { zip: '100000' }, meta: fixedMeta }));",
    "    return;",
    "  }",
    "  res.writeHead(405, { 'Content-Type': 'application/json' });",
    "  res.end(JSON.stringify({ error: 'method_not_allowed' }));",
    "});",
    "server.listen(port, '127.0.0.1', () => console.log('ready'));",
    "",
  ].join('\n'));
  const serverProc = startProc('auth-target', process.execPath, [serverScript, String(port)]);
  await waitHttp(`http://127.0.0.1:${port}/__health`, 10000, 'auth target', serverProc);
  try {
    const jsonPath = path.join(EVIDENCE, 'orders-auth-safe-diff.json');
    const reportPath = path.join(EVIDENCE, 'orders-auth-safe-diff.md');
    const r = runSync('diff auth-safe', BIN, [
      'diff', ordersWt, '--target-a', `http://127.0.0.1:${port}`, '--target-b', `http://127.0.0.1:${port}`,
      '--rounds', '2', '--latency-threshold-ms', '5000', '--ttft-threshold-ms', '5000',
      '--header', 'X-Verify: 1', '--auth-hook', 'echo Authorization: Bearer verify-token',
      '--safe-only', '--allow-path', 'POST /api/v1/orders',
      '--before-round', 'echo before-round', '--after-round', 'echo after-round',
      '--report', reportPath, '--json',
    ], { expect: 0, timeout: 120000 });
    let data;
    try { data = JSON.parse(r.stdout); } catch { throw new Error(`diff auth-safe stdout is not JSON: ${tail(r.stdout)}`); }
    fs.writeFileSync(jsonPath, JSON.stringify(data, null, 2));
    if (!fs.existsSync(reportPath) || fs.statSync(reportPath).size === 0) throw new Error('diff auth-safe report missing');
    const statsRes = await fetchJSON(`http://127.0.0.1:${port}/__stats`);
    const stats = statsRes.json || {};
    const authHits = Number(stats.authHits || 0);
    const badHits = Number(stats.badHits || 0);
    const seen = Array.isArray(stats.seen) ? stats.seen : [];
    const checks = [
      { name: 'safe_only mode enabled', pass: data.safe_only === true, detail: data.safe_only },
      { name: 'unsafe mutating exchanges skipped (pay/cancel)', pass: data.skipped_unsafe === 3, detail: data.skipped_unsafe },
      { name: 'all allowed requests carried auth-hook + header overrides', pass: authHits === 48 && badHits === 0, detail: { authHits, badHits } },
      { name: 'round hooks ran and zero regressions on identical targets', pass: data.summary.regressions === 0 && data.rounds === 2, detail: { regressions: data.summary.regressions, rounds: data.rounds } },
    ];
    const failed = checks.find((c) => !c.pass);
    if (failed) throw new Error(`advanced diff check failed: ${failed.name}: ${JSON.stringify(failed.detail)}`);
    results.advanced.authSafeDiff = {
      json: rel(jsonPath), report: rel(reportPath), checks,
      summary: data.summary, safe_only: data.safe_only, skipped_unsafe: data.skipped_unsafe,
      requests_seen: authHits, unauthorized_requests: badHits, sample_paths: seen,
    };
  } finally {
    await stopProc(serverProc);
  }

  // Rules YAML export with explicit rules + round-trip back into analyze.
  const rulesInput = path.join(EVIDENCE, 'orders-verify-rules.yaml');
  fs.writeFileSync(rulesInput, [
    'rules:',
    '  - path: $.meta.request_id',
    '    action: ignore',
    '    reason: verify trace id noise',
    '  - path: $.price',
    '    action: strong',
    '    reason: verify type drift must fail',
    '',
  ].join('\n'));
  const rulesOutDir = path.join(EXPORTS_DIR, 'orders-rules');
  fs.mkdirSync(rulesOutDir, { recursive: true });
  runSync('export orders rules sample', BIN, ['export', ordersWt, '--format', 'rules', '--rules', rulesInput, '--out', rulesOutDir], { expect: 0 });
  const rulesFile = path.join(rulesOutDir, '.wiretwin-rules.yaml');
  if (!fs.existsSync(rulesFile)) throw new Error('explicit rules export missing .wiretwin-rules.yaml');
  const rulesText = fs.readFileSync(rulesFile, 'utf8');
  const exportedRules = (rulesText.match(/^\s*- path:/gm) || []).length;
  if (exportedRules !== 2 || !rulesText.includes('path: $.meta.request_id') || !rulesText.includes('action: strong')) {
    throw new Error(`explicit rules export content invalid: ${tail(rulesText)}`);
  }
  const ar = runSync('analyze with exported rules', BIN, ['analyze', ordersWt, '--rules', rulesFile, '--json'], { expect: 0, timeout: 60000 });
  let ad;
  try { ad = JSON.parse(ar.stdout); } catch { throw new Error(`analyze with rules stdout is not JSON: ${tail(ar.stdout)}`); }
  if (ad.stats.exchange_count !== 15) throw new Error(`rules round-trip analyze exchange_count=${ad.stats.exchange_count}`);
  results.advanced.rulesRoundTrip = {
    input: rel(rulesInput), dir: rel(rulesOutDir), file: rel(rulesFile), bytes: fs.statSync(rulesFile).size,
    exported_rules: exportedRules, exchange_count: ad.stats.exchange_count,
    noise_fields: (ad.noise && ad.noise.fields ? ad.noise.fields.length : 0),
    preview: rulesText.trim().split('\n').slice(0, 8).join('\n'),
  };

  // Replay safe-only + header overrides.
  const rp = await startReplay(ordersWt, [
    '--seed', '42', '--safe-only', '--header', 'X-Demo: 1', '--auth-hook', 'echo Authorization: Bearer verify-token',
  ]);
  try {
    const health = await fetchJSON(rp.url + '/__wiretwin/health');
    const getKnown = await fetchJSON(rp.url + '/api/v1/orders/ord_1001');
    const getList = await fetchJSON(rp.url + '/api/v1/orders');
    const postCreate = await fetchJSON(rp.url + '/api/v1/orders', {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ customer_id: 'cust_demo', items: [{ product_id: 'prod_basic', qty: 1 }] }),
    });
    const postPay = await fetchJSON(rp.url + '/api/v1/orders/ord_1001/pay', { method: 'POST' });
    const blockedHeader = postCreate.headers.get('x-wiretwin-safe-only') || '';
    const checks = [
      { name: 'health reports safe_only + request_overrides', pass: health.status === 200 && health.json?.safe_only === true && health.json?.request_overrides === 2, detail: { status: health.status, safe_only: health.json?.safe_only, request_overrides: health.json?.request_overrides } },
      { name: 'GET recorded resource allowed in safe-only mode', pass: getKnown.status === 200 && getKnown.json?.id === 'ord_1001', detail: { status: getKnown.status, id: getKnown.json?.id } },
      { name: 'GET collection allowed in safe-only mode', pass: getList.status === 200 && Array.isArray(getList.json?.items), detail: { status: getList.status, items: getList.json?.items?.length } },
      { name: 'POST create rejected 403 safe_only_mode + X-Wiretwin-Safe-Only', pass: postCreate.status === 403 && blockedHeader === 'blocked' && postCreate.json?.error === 'safe_only_mode', detail: { status: postCreate.status, header: blockedHeader, body: postCreate.json } },
      { name: 'POST pay rejected 403 safe_only_mode', pass: postPay.status === 403 && postPay.json?.error === 'safe_only_mode', detail: { status: postPay.status, body: postPay.json } },
    ];
    const failed = checks.find((c) => !c.pass);
    if (failed) throw new Error(`replay safe-only check failed: ${failed.name}: ${JSON.stringify(failed.detail)}`);
    const outPath = path.join(EVIDENCE, 'orders-replay-safe.json');
    fs.writeFileSync(outPath, JSON.stringify({ generated_at: new Date().toISOString(), replay_url: rp.url, health: health.json, checks, ok: true }, null, 2));
    results.advanced.replaySafe = { file: rel(outPath), checks, health: health.json };
  } finally {
    await rp.stop();
  }
}

// ---------------- 5. Replay CRUD lifecycle + strict mode + loadgen ----------------
async function replayChecks() {
  log('replay dynamic CRUD lifecycle + strict mode + loadgen');
  const wt = path.join(EVIDENCE, 'orders.wt');
  const rp = await startReplay(wt, ['--seed', '42']);
  const checks = [];
  const addCheck = (name, pass, detail) => {
    checks.push({ name, pass: !!pass, detail });
    if (!pass) throw new Error(`replay CRUD check failed: ${name}: ${JSON.stringify(detail)}`);
  };
  try {
    const known = await fetchJSON(rp.url + '/api/v1/orders/ord_1001');
    addCheck('GET recorded order ord_1001', known.status === 200 && known.json && known.json.id, { status: known.status, id: known.json?.id });
    const cold = await fetchJSON(rp.url + '/api/v1/orders/ord_999999');
    addCheck('cold-start unknown ID fallback synth (non-strict)', cold.status === 200 && cold.json && cold.json.id, { status: cold.status, id: cold.json?.id, fallback: cold.headers.get('x-wiretwin-fallback') || cold.headers.get('X-Wiretwin-Fallback') });
    const created = await fetchJSON(rp.url + '/api/v1/orders', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ customer_id: 'cust_dynamic', items: [{ product_id: 'prod_basic', qty: 2 }] }),
    });
    const newId = created.json?.id;
    addCheck('POST create dynamic resource ID', created.status === 201 && typeof newId === 'string' && newId.length > 0, { status: created.status, id: newId, price: created.json?.price });
    const got = await fetchJSON(rp.url + '/api/v1/orders/' + encodeURIComponent(newId));
    addCheck('GET dynamic resource by new ID', got.status === 200 && got.json?.id === newId, { status: got.status, id: got.json?.id });
    const cancelled = await fetchJSON(rp.url + '/api/v1/orders/' + encodeURIComponent(newId) + '/cancel', { method: 'POST' });
    addCheck('POST cancel dynamic resource -> cancelled', cancelled.status === 200 && cancelled.json?.status === 'cancelled', { status: cancelled.status, state: cancelled.json?.status });
    const pay = await fetchJSON(rp.url + '/api/v1/orders/' + encodeURIComponent(newId) + '/pay', { method: 'POST' });
    addCheck('POST pay after cancel -> 409 conflict', pay.status === 409, { status: pay.status, body: pay.text.slice(0, 200) });
    const crudPath = path.join(EVIDENCE, 'orders-replay-crud.json');
    fs.writeFileSync(crudPath, JSON.stringify({ generated_at: new Date().toISOString(), replay_url: rp.url, checks, ok: checks.every((c) => c.pass) }, null, 2));
    results.replay.crud = { file: rel(crudPath), checks };

    log('running loadgen (32 concurrency, 5s, warmup 500ms)');
    const lg = runSync('loadgen', LOADGEN_BIN, ['-url', rp.url + '/api/v1/orders/ord_1001', '-concurrency', '32', '-duration', '5s', '-warmup', '500ms', '-json'], { expect: 0, timeout: 60000 });
    const load = JSON.parse(lg.stdout);
    const loadPath = path.join(EVIDENCE, 'orders-replay-load.json');
    fs.writeFileSync(loadPath, JSON.stringify(load, null, 2));
    if (load.errors !== 0) throw new Error(`loadgen errors=${load.errors}`);
    if (!(load.rps >= 5000)) throw new Error(`loadgen rps=${load.rps} < 5000`);
    results.replay.load = { file: rel(loadPath), ...load };
  } finally {
    await rp.stop();
  }

  log('replay strict mode check');
  const strict = await startReplay(wt, ['--seed', '42', '--strict']);
  try {
    const known = await fetchJSON(strict.url + '/api/v1/orders/ord_1001');
    const unknown = await fetchJSON(strict.url + '/api/v1/orders/ord_missing_xyz');
    const strictPath = path.join(EVIDENCE, 'orders-replay-strict.json');
    const data = {
      known: { status: known.status, id: known.json?.id },
      unknown: { status: unknown.status, body: unknown.text.slice(0, 200) },
      ok: known.status === 200 && unknown.status === 404,
    };
    fs.writeFileSync(strictPath, JSON.stringify(data, null, 2));
    if (!data.ok) throw new Error(`strict replay check failed: ${JSON.stringify(data)}`);
    results.replay.strict = { file: rel(strictPath), ...data };
  } finally {
    await strict.stop();
  }
}

// ---------------- 6. Deterministic chaos replay + hot update ----------------
async function chaosChecks() {
  log('chaos replay on ai.wt (seed 777)');
  const chaosYaml = `enabled: true
seed: 777
status_rate: 0.2
status_codes:
  - 429
  - 502
  - 503
  - 504
utf8_split_rate: 0.7
jitter_ms: 2
long_tail_rate: 0.3
long_tail_ms: 10
tcp_cut_rate: 0.25
bandwidth_kbps: 0
clock_skew_ms: 0
`;
  const cfgPath = path.join(WORK, 'chaos-ai.yaml');
  fs.writeFileSync(cfgPath, chaosYaml);
  const rp = await startReplay(path.join(EVIDENCE, 'ai.wt'), ['--chaos', cfgPath, '--seed', '777']);
  try {
    const health0 = await fetchJSON(rp.url + '/__wiretwin/health');
    if (!health0.json?.chaos?.enabled || health0.json?.chaos?.seed !== 777) throw new Error(`unexpected chaos health: ${JSON.stringify(health0.json?.chaos)}`);
    const body = JSON.stringify({ model: 'gpt-wiretwin', stream: true, messages: [{ role: 'user', content: 'hello-normal' }] });
    const statuses = {};
    let networkErrors = 0;
    let readCuts = 0;
    for (let i = 0; i < 40; i++) {
      try {
        const res = await fetch(rp.url + '/v1/chat/completions', {
          method: 'POST', headers: { 'Content-Type': 'application/json' }, body, signal: AbortSignal.timeout(8000),
        });
        statuses[res.status] = (statuses[res.status] || 0) + 1;
        try { await res.arrayBuffer(); } catch { readCuts++; }
      } catch {
        networkErrors++;
      }
    }
    await sleep(150);
    const traceRes = await fetchJSON(rp.url + '/__wiretwin/trace');
    const telemetryRes = await fetchJSON(rp.url + '/__wiretwin/telemetry');
    const tracePath = path.join(EVIDENCE, 'ai-chaos-trace.json');
    const telemetryPath = path.join(EVIDENCE, 'ai-chaos-telemetry.json');
    fs.writeFileSync(tracePath, JSON.stringify(traceRes.json, null, 2));
    fs.writeFileSync(telemetryPath, JSON.stringify(telemetryRes.json, null, 2));
    const events = traceRes.json?.events || [];
    const typeCounts = {};
    let longTailFrames = 0;
    for (const ev of events) {
      typeCounts[ev.type] = (typeCounts[ev.type] || 0) + 1;
      if (ev.type === 'sse_frame' && ev.detail && ev.detail.long_tail) longTailFrames++;
    }
    const fc = telemetryRes.json?.fault_counts || {};
    const requiredFaults = ['status_inject', 'utf8_split', 'tcp_cut', 'long_tail'];
    const missingFaults = requiredFaults.filter((k) => !(Number(fc[k]) > 0));
    const hasTraceStatus = (typeCounts.status_inject || 0) > 0;
    const hasTraceUtf8 = (typeCounts.utf8_split || 0) > 0;
    const hasTraceCut = (typeCounts.tcp_cut || 0) > 0;
    const hasLongTail = (fc.long_tail || 0) > 0 || longTailFrames > 0;
    if (traceRes.json?.seed !== 777) throw new Error(`chaos trace seed expected 777, got ${traceRes.json?.seed}`);
    if (missingFaults.length || !hasTraceStatus || !hasTraceUtf8 || !hasTraceCut || !hasLongTail) {
      throw new Error(`chaos faults incomplete: missing=${JSON.stringify(missingFaults)} typeCounts=${JSON.stringify(typeCounts)} fault_counts=${JSON.stringify(fc)} longTailFrames=${longTailFrames}`);
    }
    // Hot-update via admin API (loopback only).
    const put = await fetchJSON(rp.url + '/__wiretwin/chaos', {
      method: 'PUT', headers: { 'Content-Type': 'application/yaml' },
      body: 'enabled: false\nseed: 99\nstatus_rate: 0\nstatus_codes:\n  - 503\nutf8_split_rate: 0\njitter_ms: 0\nlong_tail_rate: 0\nlong_tail_ms: 0\ntcp_cut_rate: 0\nbandwidth_kbps: 0\nclock_skew_ms: 0\n',
    });
    const health1 = await fetchJSON(rp.url + '/__wiretwin/health');
    const hotPath = path.join(EVIDENCE, 'ai-chaos-hotupdate.json');
    const hot = {
      put_status: put.status, put_response: put.json,
      health_after: { chaos: health1.json?.chaos },
      ok: put.status === 200 && health1.json?.chaos?.enabled === false && health1.json?.chaos?.seed === 99,
    };
    fs.writeFileSync(hotPath, JSON.stringify(hot, null, 2));
    if (!hot.ok) throw new Error(`chaos hot update failed: ${JSON.stringify(hot)}`);
    results.chaos = {
      seed: 777, requests: 40, statuses, network_errors: networkErrors, read_cuts: readCuts,
      trace_events: events.length, trace_type_counts: typeCounts, long_tail_frames: longTailFrames,
      fault_counts: fc, trace: rel(tracePath), telemetry: rel(telemetryPath), hot_update: { file: rel(hotPath), ...hot },
    };
  } finally {
    await rp.stop();
  }
}

// ---------------- 6b. gRPC Protobuf decoding, reflection & semantic diff ----------------
async function grpcChecks() {
  log('recording gRPC approval service via h2c proxy + proto/reflection semantic diff');
  const protoFile = path.join(ROOT, 'testbed', 'cmd', 'testbed', 'approval.proto');
  const targetV1 = await startTarget('grpc', 'v1');
  const port = await freePort();
  const proxyUrl = `http://127.0.0.1:${port}`;
  const wt = path.join(EVIDENCE, 'grpc.wt');
  for (const f of [wt, wt + '-wal', wt + '-shm']) {
    try { fs.unlinkSync(f); } catch {}
  }
  const rec = startProc('record-grpc', BIN, [
    'record', '--upstream', `h2c://127.0.0.1:${targetV1.port}`, '--listen', `127.0.0.1:${port}`,
    '--out', wt, '--redact', 'hmac', '--salt-file', SALT, '--name', 'grpc',
  ]);
  try {
    await waitHttp(proxyUrl + '/__wiretwin/health', 15000, 'record proxy grpc', rec);
    const sc = runSync('scenario grpc', 'node', ['testbed/scenarios/run_scenarios.mjs', 'grpc', proxyUrl, 'v1'], { expect: 0, timeout: 60000 });
    fs.writeFileSync(path.join(LOGS_DIR, 'grpc-scenario.log'), (sc.stdout || '') + (sc.stderr || ''));
    await sleep(450);
    const code = await stopAdmin(rec, proxyUrl);
    fs.writeFileSync(path.join(LOGS_DIR, 'grpc-record.log'), (rec._wt.out || '') + (rec._wt.err || ''));
    if (code !== 0) throw new Error(`record grpc exit code ${code}`);
    if (!fs.existsSync(wt) || fs.statSync(wt).size === 0) throw new Error(`record grpc did not write ${wt}`);
    results.recording.grpc = {
      file: rel(wt), bytes: fs.statSync(wt).size,
      scenario_output: (sc.stdout || '').trim().split('\n'),
      proxy_url: proxyUrl, target_url: targetV1.url,
    };
  } finally {
    await targetV1.stop();
  }

  // 1) analyze with .proto schema: gRPC frames decoded to JSON, noise fields inferred
  const analysisJson = path.join(EVIDENCE, 'grpc-analysis.json');
  const analysisXml = path.join(EVIDENCE, 'grpc-analysis.xml');
  const analysisSarif = path.join(EVIDENCE, 'grpc-analysis.sarif');
  const an = runSync('analyze grpc --proto', BIN, [
    'analyze', wt, '--proto', protoFile, '--json', '--junit', analysisXml, '--sarif', analysisSarif,
  ], { expect: 0, timeout: 90000 });
  let adata;
  try { adata = JSON.parse(an.stdout); } catch { throw new Error(`analyze grpc stdout is not JSON: ${tail(an.stdout)}`); }
  fs.writeFileSync(analysisJson, JSON.stringify(adata, null, 2));
  const noiseFields = ((adata.noise && adata.noise.fields) || []).map((f) => f.path);
  if (adata.stats.exchange_count !== 7) throw new Error(`analyze grpc: expected 7 exchanges, got ${adata.stats.exchange_count}`);
  if (!noiseFields.includes('$.trace_id') || !noiseFields.includes('$.updated_at')) {
    throw new Error(`analyze grpc: expected protobuf noise fields $.trace_id/$.updated_at, got ${JSON.stringify(noiseFields)}`);
  }
  const grpcEndpoint = (adata.endpoints || []).find((e) => e.protocol === 'grpc');
  if (!grpcEndpoint) throw new Error('analyze grpc: no grpc endpoint inferred');

  // 2) analyze via live gRPC Server Reflection (no .proto file supplied)
  const reflectTarget = await startTarget('grpc', 'v1');
  let reflectionData;
  try {
    const refl = runSync('analyze grpc --grpc-reflect', BIN, [
      'analyze', wt, '--grpc-reflect', reflectTarget.url, '--json',
    ], { expect: 0, timeout: 90000 });
    try { reflectionData = JSON.parse(refl.stdout); } catch { throw new Error(`analyze grpc reflection stdout is not JSON: ${tail(refl.stdout)}`); }
    const rnoise = ((reflectionData.noise && reflectionData.noise.fields) || []).map((f) => f.path);
    if (!rnoise.includes('$.trace_id')) throw new Error(`reflection analyze: missing protobuf noise fields: ${JSON.stringify(rnoise)}`);
    fs.writeFileSync(path.join(EVIDENCE, 'grpc-analysis-reflect.json'), JSON.stringify(reflectionData, null, 2));
  } finally {
    await reflectTarget.stop();
  }

  // 3) semantic diff v1 vs v2 using the proto schema
  const a = await startTarget('grpc', 'v1');
  const b = await startTarget('grpc', 'v2');
  try {
    const reportMd = path.join(EVIDENCE, 'grpc-diff.md');
    const reportJson = path.join(EVIDENCE, 'grpc-diff.json');
    const reportXml = path.join(EVIDENCE, 'grpc-diff.xml');
    const reportSarif = path.join(EVIDENCE, 'grpc-diff.sarif');
    const dr = runSync('diff grpc --proto', BIN, [
      'diff', wt, '--target-a', a.url, '--target-b', b.url, '--report', reportMd, '--json', '--rounds', '3',
      '--proto', protoFile, '--junit', reportXml, '--sarif', reportSarif,
    ], { expect: 1, timeout: 120000 });
    let ddata;
    try { ddata = JSON.parse(dr.stdout); } catch { throw new Error(`diff grpc stdout is not JSON: ${tail(dr.stdout)}`); }
    fs.writeFileSync(reportJson, JSON.stringify(ddata, null, 2));
    const findings = ddata.findings || [];
    const amountFinding = findings.find((f) => /(^|\.)amount$/.test(f.path || '') && String(f.a) === '12.5' && String(f.b) === '13.5');
    const decisionFinding = findings.find((f) => /(^|\.)decision$/.test(f.path || '') && String(f.a) === 'PENDING' && String(f.b) === 'APPROVED');
    const bidiFinding = findings.find((f) => /^\$\.grpc\.frames\[\d+\]\.(decision|amount)$/.test(f.path || ''));
    if (!amountFinding || !decisionFinding || !bidiFinding) {
      throw new Error(`diff grpc: missing expected semantic findings; got ${JSON.stringify(findings.map((f) => `${f.category} ${f.path} ${f.a}->${f.b}`))}`);
    }
    if (!(ddata.summary.regressions > 0) || !(ddata.summary.noise_masked > 0)) {
      throw new Error(`diff grpc: unexpected summary ${JSON.stringify(ddata.summary)}`);
    }
    results.grpc = {
      proto: rel(protoFile),
      recording: results.recording.grpc,
      analysis: {
        json: rel(analysisJson), junit: { file: rel(analysisXml), ...parseJUnit(analysisXml) },
        sarif: { file: rel(analysisSarif), ...parseSarif(analysisSarif) },
        stats: adata.stats, noise_fields: noiseFields,
        endpoint: { method: grpcEndpoint.method, template: grpcEndpoint.template, protocol: grpcEndpoint.protocol, count: grpcEndpoint.count },
      },
      reflection: {
        target: reflectTarget.url, noise_fields: ((reflectionData.noise && reflectionData.noise.fields) || []).map((f) => f.path),
        exchange_count: reflectionData.stats.exchange_count,
        file: 'testbed/evidence/grpc-analysis-reflect.json',
      },
      diff: {
        report: rel(reportMd), json: rel(reportJson), summary: ddata.summary,
        bidi_frame_finding: { category: bidiFinding.category, path: bidiFinding.path, a: bidiFinding.a, b: bidiFinding.b, message: bidiFinding.message },
        junit: { file: rel(reportXml), ...parseJUnit(reportXml) },
        sarif: { file: rel(reportSarif), ...parseSarif(reportSarif) },
        findings: findings.map((f) => ({ category: f.category, path: f.path, a: f.a, b: f.b, message: f.message })),
        amount: amountFinding, decision: decisionFinding,
      },
    };
  } finally {
    await a.stop();
    await b.stop();
  }

  // 4) TLS + ALPN h2 reverse proxy: testbed grpc with --tls, proxy negotiates h2 upstream
  log('recording TLS h2 gRPC target via reverse proxy (--insecure-upstream)');
  const tlsTarget = await startTlsTarget('grpc', 'v1');
  const tlsPort = await freePort();
  const tlsProxyUrl = `http://127.0.0.1:${tlsPort}`;
  const tlsWt = path.join(EVIDENCE, 'grpc-tls.wt');
  for (const f of [tlsWt, tlsWt + '-wal', tlsWt + '-shm']) {
    try { fs.unlinkSync(f); } catch {}
  }
  const tlsRec = startProc('record-grpc-tls', BIN, [
    'record', '--upstream', tlsTarget.url, '--insecure-upstream', '--listen', `127.0.0.1:${tlsPort}`,
    '--out', tlsWt, '--redact', 'hmac', '--salt-file', SALT, '--name', 'grpc-tls',
  ]);
  try {
    await waitHttp(tlsProxyUrl + '/__wiretwin/health', 15000, 'record proxy grpc tls', tlsRec);
    const scTls = runSync('scenario grpc tls', 'node', ['testbed/scenarios/run_scenarios.mjs', 'grpc', tlsProxyUrl, 'v1'], { expect: 0, timeout: 60000 });
    fs.writeFileSync(path.join(LOGS_DIR, 'grpc-tls-scenario.log'), (scTls.stdout || '') + (scTls.stderr || ''));
    await sleep(450);
    const code = await stopAdmin(tlsRec, tlsProxyUrl);
    fs.writeFileSync(path.join(LOGS_DIR, 'grpc-tls-record.log'), (tlsRec._wt.out || '') + (tlsRec._wt.err || ''));
    if (code !== 0) throw new Error(`record grpc tls exit code ${code}`);
    if (!fs.existsSync(tlsWt) || fs.statSync(tlsWt).size === 0) throw new Error('record grpc tls did not write session');
  } finally {
    await tlsTarget.stop();
  }
  const tlsAnalysisPath = path.join(EVIDENCE, 'grpc-tls-analysis.json');
  const tlsAn = runSync('analyze grpc tls', BIN, ['analyze', tlsWt, '--proto', protoFile, '--json'], { expect: 0, timeout: 90000 });
  const tlsAdata = JSON.parse(tlsAn.stdout);
  fs.writeFileSync(tlsAnalysisPath, JSON.stringify(tlsAdata, null, 2));
  if (tlsAdata.stats.exchange_count !== 7) throw new Error(`analyze grpc tls: expected 7 exchanges, got ${tlsAdata.stats.exchange_count}`);
  const tlsUiPort = await freePort();
  const tlsUi = startProc('studio-grpc-tls', BIN, ['ui', tlsWt, '--listen', `127.0.0.1:${tlsUiPort}`, '--no-replay', '--proto', protoFile]);
  try {
    const tlsBase = `http://127.0.0.1:${tlsUiPort}`;
    await waitHttp(tlsBase + '/api/health', 20000, 'studio grpc tls', tlsUi);
    const exList = (await fetchJSON(tlsBase + '/api/exchanges?limit=20')).json?.items || [];
    const chatEx = exList.find((x) => String(x.path).includes('/Chat')) || exList[0];
    const detail = (await fetchJSON(tlsBase + `/api/exchanges/${chatEx.id}`)).json || {};
    const meta = detail.exchange?.meta || {};
    if (meta.upstream_proto !== 'HTTP/2.0') {
      throw new Error(`TLS reverse proxy did not negotiate HTTP/2 upstream: meta=${JSON.stringify(meta)}`);
    }
    const frames = detail.frames || [];
    const c2s = frames.filter((f) => f.direction === 'c2s' && f.kind === 'grpc').length;
    const s2c = frames.filter((f) => f.direction === 's2c' && f.kind === 'grpc').length;
    if (c2s < 3 || s2c < 3) throw new Error(`TLS gRPC bidi frames missing: c2s=${c2s} s2c=${s2c}`);
    const grpc = detail.grpc || {};
    if (grpc.rpc !== 'Chat' || !grpc.client_streaming || !grpc.server_streaming) {
      throw new Error(`TLS gRPC bidi schema detail unexpected: ${JSON.stringify({ rpc: grpc.rpc, client: grpc.client_streaming, server: grpc.server_streaming })}`);
    }
    results.grpc.tls_h2_bidi = {
      file: rel(tlsWt), analysis: rel(tlsAnalysisPath), exchange_count: tlsAdata.stats.exchange_count,
      chat_exchange: { seq: chatEx.seq, path: chatEx.path, meta, c2s_frames: c2s, s2c_frames: s2c, rpc: grpc.rpc, client_streaming: grpc.client_streaming, server_streaming: grpc.server_streaming },
    };
    fs.writeFileSync(path.join(EVIDENCE, 'grpc-tls.json'), JSON.stringify(results.grpc.tls_h2_bidi, null, 2));
  } finally {
    await stopProc(tlsUi);
  }
}

// ---------------- 6c. Live Shadow Diff proxy ----------------
async function shadowChecks() {
  log('running live shadow diff proxy against orders v1 (primary) and v2 (candidate)');
  const a = await startTarget('orders', 'v1');
  const b = await startTarget('orders', 'v2');
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  const reportMd = path.join(EVIDENCE, 'shadow-report.md');
  const reportJson = path.join(EVIDENCE, 'shadow-report.json');
  for (const f of [reportMd, reportJson]) {
    try { fs.unlinkSync(f); } catch {}
  }
  const proc = startProc('shadow', BIN, [
    'shadow', '--primary', a.url, '--candidate', b.url, '--listen', `127.0.0.1:${port}`,
    '--mirror-writes', '--timeout', '5s', '--report', reportMd, '--json', reportJson,
  ]);
  try {
    await waitHttp(base + '/__wiretwin/shadow/health', 15000, 'shadow proxy', proc);
    const sent = [];
    for (let round = 0; round < 3; round++) {
      for (const p of ['/api/v1/products/prod_tail', '/api/v1/products/prod_basic', '/api/v1/products/prod_bundle']) {
        const r = await fetch(base + p, { signal: AbortSignal.timeout(5000) });
        if (r.status !== 200) throw new Error(`shadow GET ${p} status ${r.status}`);
        sent.push(`GET ${p}`);
      }
    }
    for (let i = 0; i < 2; i++) {
      const r = await fetch(base + '/api/v1/orders', {
        method: 'POST', headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ customer_id: 'shadow', items: [{ product_id: 'prod_bundle', qty: 1 }] }),
        signal: AbortSignal.timeout(5000),
      });
      if (r.status !== 201) throw new Error(`shadow POST /api/v1/orders status ${r.status}`);
      sent.push('POST /api/v1/orders');
      await sleep(250);
    }
    for (let round = 0; round < 2; round++) {
      for (const id of ['ord_1001', 'ord_1002']) {
        const r = await fetch(base + '/api/v1/orders/' + id, { signal: AbortSignal.timeout(5000) });
        if (r.status !== 200) throw new Error(`shadow GET order ${id} status ${r.status}`);
        sent.push(`GET /api/v1/orders/${id}`);
      }
    }
    await sleep(700);
    const stats = await fetchJSON(base + '/__wiretwin/shadow/stats');
    const findingsRes = await fetchJSON(base + '/__wiretwin/shadow/findings');
    const markdown = await fetch(base + '/__wiretwin/shadow/report', { signal: AbortSignal.timeout(5000) });
    const adminMd = await markdown.text();
    if (stats.status !== 200 || !stats.json || !stats.json.summary) throw new Error(`shadow stats invalid: ${stats.status}`);
    const sum = stats.json.summary;
    if (!(sum.mirrored >= 10) || !(sum.compared >= 10)) throw new Error(`shadow did not mirror enough requests: ${JSON.stringify(sum)}`);
    if (!(sum.active_findings > 0) || !(sum.breaking_findings > 0)) throw new Error(`shadow did not detect expected regressions: ${JSON.stringify(sum)}`);
    if (!(sum.noise_masked > 0)) throw new Error(`shadow did not mask dynamic noise: ${JSON.stringify(sum)}`);
    if (!sum.mirror_writes) throw new Error('shadow mirror_writes flag not reflected in summary');
    const activeFindings = (findingsRes.json?.findings || []).filter((f) => !f.noise_classified);
    if (activeFindings.length === 0) throw new Error('shadow findings endpoint returned no active findings');
    const hasTypeDrift = activeFindings.some((f) => f.category === 'TYPE_DRIFT' && /price/.test(f.field_path || ''));
    const hasStatusOrSchema = activeFindings.some((f) => ['SCHEMA_BREAK', 'VALUE_CHANGE', 'STATUS_CHANGE', 'TYPE_DRIFT'].includes(f.category));
    if (!hasTypeDrift || !hasStatusOrSchema) throw new Error(`shadow active findings missing expected categories: ${JSON.stringify(activeFindings.slice(0, 8).map((f) => `${f.category} ${f.field_path}`))}`);
    const code = await stopAdmin(proc, base, '/__wiretwin/shutdown');
    fs.writeFileSync(path.join(LOGS_DIR, 'shadow.log'), (proc._wt.out || '') + (proc._wt.err || ''));
    if (code !== 0) throw new Error(`shadow exit code ${code}`);
    if (!fs.existsSync(reportMd) || !fs.existsSync(reportJson)) throw new Error('shadow report files were not written on shutdown');
    const fileJson = JSON.parse(fs.readFileSync(reportJson, 'utf8'));
    if (!fileJson.summary || fileJson.summary.active_findings !== sum.active_findings) {
      throw new Error(`shadow JSON report summary mismatch: ${JSON.stringify(fileJson.summary)} vs ${JSON.stringify(sum)}`);
    }
    const md = fs.readFileSync(reportMd, 'utf8');
    if (!md.includes('Live Shadow Diff Report') || !md.includes('Active findings')) throw new Error('shadow markdown report missing expected headings');
    if (!adminMd.includes('Live Shadow Diff Report')) throw new Error('shadow admin markdown report invalid');
    results.shadow = {
      report: rel(reportMd), json: rel(reportJson), log: 'testbed/evidence/logs/shadow.log',
      requests_sent: sent.length, summary: sum,
      active_findings: activeFindings.length,
      findings_by_category: activeFindings.reduce((acc, f) => { acc[f.category] = (acc[f.category] || 0) + 1; return acc; }, {}),
      sample_findings: activeFindings.slice(0, 8).map((f) => ({ category: f.category, method: f.method, path: f.path, field_path: f.field_path, message: f.message })),
      endpoints: stats.json.endpoints || [],
      report_bytes: fs.statSync(reportMd).size,
      json_bytes: fs.statSync(reportJson).size,
    };
  } finally {
    if (proc.exitCode === null) await stopProc(proc);
    await a.stop();
    await b.stop();
  }
}

// ---------------- 6d. Studio workspace APIs: sessions, mock hot-apply, HAR import, in-process recording ----------------
async function workspaceChecks() {
  log('verifying Studio workspace APIs (session switch, mock hot apply, HAR import, one-click record)');
  const studioDir = path.join(WORK, 'studio');
  fs.mkdirSync(studioDir, { recursive: true });
  const ordersCopy = path.join(studioDir, 'orders.wt');
  const aiCopy = path.join(studioDir, 'ai.wt');
  fs.copyFileSync(path.join(EVIDENCE, 'orders.wt'), ordersCopy);
  fs.copyFileSync(path.join(EVIDENCE, 'ai.wt'), aiCopy);
  const mockFile = path.join(studioDir, 'mocks.yaml');
  const workspaceTrendDb = path.join(studioDir, 'workspace-trend.wtdb');
  for (const f of [workspaceTrendDb, workspaceTrendDb + '-wal', workspaceTrendDb + '-shm']) { try { fs.unlinkSync(f); } catch {} }
  runSync('workspace trend record healthy', BIN, ['baseline', 'record', '--db', workspaceTrendDb, '--report', path.join(EVIDENCE, 'orders-auth-safe-diff.json')], { expect: 0, timeout: 30000 });
  runSync('workspace trend record degraded', BIN, ['baseline', 'record', '--db', workspaceTrendDb, '--report', path.join(EVIDENCE, 'orders-diff.json')], { expect: 0, timeout: 30000 });
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  const target = await startTarget('orders', 'v1');
  const studio = startProc('studio-workspace', BIN, [
    'ui', ordersCopy, '--listen', `127.0.0.1:${port}`, '--mock-file', mockFile, '--session-dir', studioDir, '--trend-db', workspaceTrendDb,
  ]);
  try {
    await waitHttp(base + '/api/health', 20000, 'studio workspace', studio);
    const sessionsRes = await fetchJSON(base + '/api/sessions');
    const sessions = sessionsRes.json?.sessions || [];
    if (sessionsRes.status !== 200 || !sessions.some((x) => x.name === 'orders.wt' && x.current) || !sessions.some((x) => x.name === 'ai.wt')) {
      throw new Error(`sessions list unexpected: ${JSON.stringify(sessions)}`);
    }
    const trendsRes = await fetchJSON(base + '/api/trends?window=2');
    const trendsJson = trendsRes.json || {};
    if (trendsRes.status !== 200 || trendsJson.enabled !== true || !(trendsJson.runs?.length === 2) || !trendsJson.check?.degraded || trendsJson.check?.consecutive_degradations !== 2) {
      throw new Error(`Studio /api/trends unexpected: ${trendsRes.status} ${tail(trendsRes.text)}`);
    }

    // Mock save -> hot apply to embedded replay (path template wildcard + custom status/header/body)
    const mockRule = {
      id: 'mock-verify', method: 'GET', path: '/api/v1/products/{id}', status: 209,
      headers: { 'Content-Type': 'application/json', 'X-Mock-Test': 'wiretwin' },
      body: '{"mocked":true,"source":"studio-mock"}', delay_ms: 12, enabled: true,
    };
    const put = await fetchJSON(base + '/api/mocks', {
      method: 'PUT', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ mocks: [mockRule] }),
    });
    if (put.status !== 200 || !(put.json?.mocks || []).some((m) => m.id === 'mock-verify')) {
      throw new Error(`PUT /api/mocks failed: ${put.status} ${tail(put.text)}`);
    }
    if (!fs.existsSync(mockFile)) throw new Error('mock YAML sidecar was not written');
    const mockYaml = fs.readFileSync(mockFile, 'utf8');
    if (!mockYaml.includes('/api/v1/products/{id}') || !mockYaml.includes('mock-verify')) throw new Error('mock YAML missing saved rule');
    const mocksExport = await fetch(base + '/api/mocks/export', { signal: AbortSignal.timeout(5000) });
    const mocksExportText = await mocksExport.text();
    if (mocksExport.status !== 200 || !String(mocksExport.headers.get('content-type') || '').includes('yaml') || !mocksExportText.includes('mock-verify') || !mocksExportText.includes('/api/v1/products/{id}')) {
      throw new Error(`/api/mocks/export failed: ${mocksExport.status} ${tail(mocksExportText)}`);
    }
    const replayInfo = (await fetchJSON(base + '/api/replay')).json || {};
    if (!replayInfo.running || !replayInfo.url) throw new Error(`embedded replay not running: ${JSON.stringify(replayInfo)}`);
    const t0 = Date.now();
    const mockResp = await fetch(replayInfo.url + '/api/v1/products/studio-mock-check', { signal: AbortSignal.timeout(5000) });
    const mockBody = await mockResp.text();
    const mockElapsed = Date.now() - t0;
    if (mockResp.status !== 209 || mockResp.headers.get('x-wiretwin-mock') !== 'mock-verify' || mockResp.headers.get('x-mock-test') !== 'wiretwin' || !mockBody.includes('studio-mock')) {
      throw new Error(`mock hot apply failed: status=${mockResp.status} hdr=${mockResp.headers.get('x-wiretwin-mock')} body=${mockBody}`);
    }
    if (mockElapsed < 8) throw new Error(`mock delay_ms not applied (elapsed ${mockElapsed}ms)`);

    // HAR import (multipart) -> new session auto-analyzed and opened
    const har = {
      log: {
        version: '1.2', creator: { name: 'wiretwin-verify', version: '1.0' },
        entries: [{
          startedDateTime: new Date().toISOString(), time: 12.5,
          request: { method: 'GET', url: 'https://har.example.test/api/v1/products/har-imported', httpVersion: 'HTTP/1.1', headers: [{ name: 'Accept', value: 'application/json' }], queryString: [], cookies: [], headersSize: -1, bodySize: 0 },
          response: { status: 200, statusText: 'OK', httpVersion: 'HTTP/1.1', headers: [{ name: 'Content-Type', value: 'application/json' }], cookies: [], content: { size: 34, mimeType: 'application/json', text: '{"har":true,"item":"har-imported"}' }, redirectURL: '' },
          timings: { blocked: 0, dns: 1, connect: 1, send: 0.5, wait: 8, receive: 2, ssl: 0 },
        }],
      },
    };
    const harPath = path.join(studioDir, 'verify-import.har');
    fs.writeFileSync(harPath, JSON.stringify(har, null, 2));
    const fd = new FormData();
    fd.append('file', new Blob([fs.readFileSync(harPath)], { type: 'application/json' }), 'verify-import.har');
    fd.append('name', 'har-verify');
    const harRes = await fetchJSON(base + '/api/import/har', { method: 'POST', body: fd });
    if (harRes.status !== 200 || !harRes.json?.session_path || !fs.existsSync(harRes.json.session_path)) {
      throw new Error(`HAR import failed: ${harRes.status} ${tail(harRes.text)}`);
    }
    const harSession = (await fetchJSON(base + '/api/session')).json || {};
    if (harSession.session?.name !== 'har-verify') throw new Error(`HAR session not opened: ${JSON.stringify(harSession.session)}`);
    const harEx = (await fetchJSON(base + '/api/exchanges?limit=20')).json?.items || [];
    if (!harEx.some((x) => String(x.path).includes('/api/v1/products/har-imported'))) {
      throw new Error(`HAR imported exchange missing: ${JSON.stringify(harEx.map((x) => x.path))}`);
    }

    // One-click recording: start -> send traffic through proxy -> stop -> auto-open recorded session
    const startRes = await fetchJSON(base + '/api/record/start', {
      method: 'POST', headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ name: 'studio-rec-verify', upstream: target.url, listen: '127.0.0.1:0', redact: 'mask' }),
    });
    if (startRes.status !== 200 || !startRes.json?.running || !startRes.json?.url) {
      throw new Error(`record start failed: ${startRes.status} ${tail(startRes.text)}`);
    }
    const recUrl = startRes.json.url;
    const recCall = await fetch(recUrl + '/api/v1/products/prod_basic', { signal: AbortSignal.timeout(5000) });
    if (recCall.status !== 200) throw new Error(`recording proxy upstream call failed: ${recCall.status}`);
    await sleep(350);
    const recStatus = (await fetchJSON(base + '/api/record/status')).json || {};
    if (!recStatus.running || Number(recStatus.stats?.recorded || 0) < 1) {
      throw new Error(`record status unexpected: ${JSON.stringify(recStatus)}`);
    }
    const conflictSwitch = await fetchJSON(base + '/api/session/open', {
      method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ path: aiCopy }),
    });
    if (conflictSwitch.status !== 409) throw new Error(`session switch during recording should be 409, got ${conflictSwitch.status}`);
    const stopRes = await fetchJSON(base + '/api/record/stop', { method: 'POST' });
    if (stopRes.status !== 200 || !stopRes.json?.stopped || !stopRes.json?.session_path || !fs.existsSync(stopRes.json.session_path)) {
      throw new Error(`record stop failed: ${stopRes.status} ${tail(stopRes.text)}`);
    }
    const recSession = (await fetchJSON(base + '/api/session')).json || {};
    if (recSession.session?.name !== 'studio-rec-verify') throw new Error(`recorded session not opened: ${JSON.stringify(recSession.session)}`);
    const recEx = (await fetchJSON(base + '/api/exchanges?limit=20')).json?.items || [];
    if (!recEx.some((x) => String(x.path).includes('/api/v1/products/prod_basic'))) {
      throw new Error(`recorded exchange missing: ${JSON.stringify(recEx.map((x) => x.path))}`);
    }
    const afterStopStatus = (await fetchJSON(base + '/api/record/status')).json || {};
    if (afterStopStatus.running) throw new Error('recording still running after stop');

    // Switch sessions back and forth
    const switchRes = await fetchJSON(base + '/api/session/open', {
      method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ path: aiCopy }),
    });
    if (switchRes.status !== 200 || switchRes.json?.session?.name !== 'ai') {
      throw new Error(`session switch to ai failed: ${switchRes.status} ${tail(switchRes.text)}`);
    }
    const aiEx = (await fetchJSON(base + '/api/exchanges?limit=20')).json?.items || [];
    if (aiEx.length !== 4) throw new Error(`switched ai session expected 4 exchanges, got ${aiEx.length}`);
    const switchBack = await fetchJSON(base + '/api/session/open', {
      method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ path: ordersCopy }),
    });
    if (switchBack.status !== 200 || switchBack.json?.session?.name !== 'orders') {
      throw new Error(`session switch back failed: ${switchBack.status} ${tail(switchBack.text)}`);
    }
    const afterSessions = (await fetchJSON(base + '/api/sessions')).json?.sessions || [];

    // Edited replay send: unchanged request + edited path, with side-by-side diff.
    const ordersEx = (await fetchJSON(base + '/api/exchanges?limit=50')).json?.items || [];
    const getOrder = ordersEx.find((x) => x.method === 'GET' && x.path === '/api/v1/orders/ord_1001');
    const payOrder = ordersEx.find((x) => x.method === 'POST' && /\/pay$/.test(x.path));
    if (!getOrder || !payOrder) throw new Error(`workspace orders exchanges missing for replay/repro: ${JSON.stringify(ordersEx.map((x) => `${x.method} ${x.path}`))}`);
    const replayNow = (await fetchJSON(base + '/api/replay')).json || {};
    if (!replayNow.running || !replayNow.url) throw new Error(`embedded replay not running after session switches: ${JSON.stringify(replayNow)}`);
    const replayUrl = replayNow.url;
    const sendSame = await fetchJSON(base + '/api/replay/send', {
      method: 'POST', headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ exchange_id: getOrder.id, method: getOrder.method, path: getOrder.path, target: replayUrl }),
    });
    if (sendSame.status !== 200 || sendSame.json?.live?.status !== 200 || sendSame.json?.recorded?.status !== 200 || !sendSame.json?.side_by_side?.a || !sendSame.json?.side_by_side?.b) {
      throw new Error(`replay/send unchanged failed: ${sendSame.status} ${tail(sendSame.text)}`);
    }
    const sendEdited = await fetchJSON(base + '/api/replay/send', {
      method: 'POST', headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ exchange_id: getOrder.id, method: 'GET', path: '/api/v1/orders/ord_1002', target: replayUrl }),
    });
    if (sendEdited.status !== 200 || sendEdited.json?.live?.status !== 200 || !(sendEdited.json?.findings?.length > 0) || !sendEdited.json?.side_by_side?.a || !sendEdited.json?.side_by_side?.b) {
      throw new Error(`replay/send edited failed: ${sendEdited.status} ${tail(sendEdited.text)}`);
    }
    if (!sendEdited.json.live.body.includes('ord_1002')) throw new Error('replay/send edited response did not come from edited path');

    // Minimal reproduction bundle (zip with repro.wt, README.md, manifest.json).
    const reproIds = [getOrder.id, payOrder.id];
    const reproRes = await fetch(base + '/api/export/repro', {
      method: 'POST', headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ ids: reproIds, with_causal: true, name: 'verify-repro' }),
    });
    const reproBuf = Buffer.from(await reproRes.arrayBuffer());
    if (reproRes.status !== 200 || !String(reproRes.headers.get('content-type') || '').includes('zip') || reproBuf.length < 4 || reproBuf[0] !== 0x50 || reproBuf[1] !== 0x4b) {
      throw new Error(`export/repro failed: status=${reproRes.status} bytes=${reproBuf.length}`);
    }
    const reproPath = path.join(EVIDENCE, 'repro-bundle.zip');
    fs.writeFileSync(reproPath, reproBuf);
    const reproEntries = parseZipEntries(reproPath);
    const reproNames = reproEntries.map((e) => e.name);
    for (const need of ['repro.wt', 'README.md', 'manifest.json', 'findings.json']) {
      if (!reproNames.includes(need)) throw new Error(`repro zip missing ${need}: ${JSON.stringify(reproNames)}`);
    }
    const reproManifest = JSON.parse(readZipEntry(reproPath, 'manifest.json'));
    if (!(reproManifest.exchange_count > reproIds.length) || !(reproManifest.causal_edges > 0) || reproManifest.with_causal !== true) {
      throw new Error(`repro manifest unexpected: ${JSON.stringify({ count: reproManifest.exchange_count, edges: reproManifest.causal_edges, with_causal: reproManifest.with_causal })}`);
    }
    const reproReadme = readZipEntry(reproPath, 'README.md');
    if (!reproReadme.includes('WireTwin minimal reproduction bundle') || !reproReadme.includes('repro.wt')) throw new Error('repro README invalid');

    // Upload a .wt session through Studio API and auto-open it.
    const uploadSource = path.join(EVIDENCE, 'orders-slice.wt');
    const uploadFd = new FormData();
    uploadFd.append('file', new Blob([fs.readFileSync(uploadSource)], { type: 'application/octet-stream' }), 'uploaded-slice.wt');
    const uploadRes = await fetchJSON(base + '/api/import/wt', { method: 'POST', body: uploadFd });
    if (uploadRes.status !== 200 || uploadRes.json?.status !== 'imported' || !uploadRes.json?.session_path || !fs.existsSync(uploadRes.json.session_path)) {
      throw new Error(`/api/import/wt failed: ${uploadRes.status} ${tail(uploadRes.text)}`);
    }
    const uploadSession = (await fetchJSON(base + '/api/session')).json || {};
    if (uploadSession.session?.name !== 'orders-slice') throw new Error(`uploaded session not opened: ${JSON.stringify(uploadSession.session)}`);
    const uploadEx = (await fetchJSON(base + '/api/exchanges?limit=20')).json?.items || [];
    if (uploadEx.length !== 2) throw new Error(`uploaded session expected 2 exchanges, got ${uploadEx.length}`);
    const switchBackAfterUpload = await fetchJSON(base + '/api/session/open', {
      method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ path: ordersCopy }),
    });
    if (switchBackAfterUpload.status !== 200 || switchBackAfterUpload.json?.session?.name !== 'orders') {
      throw new Error(`switch back after upload failed: ${switchBackAfterUpload.status} ${tail(switchBackAfterUpload.text)}`);
    }
    const finalSessions = (await fetchJSON(base + '/api/sessions')).json?.sessions || [];
    if (!finalSessions.some((x) => x.name === 'uploaded-slice.wt')) throw new Error(`uploaded session missing from sessions list: ${JSON.stringify(finalSessions.map((x) => x.name))}`);

    const evidence = {
      sessions_list: sessions.map((x) => ({ name: x.name, current: x.current, size: x.size })),
      mock: {
        saved: put.json, yaml_file: rel(mockFile), yaml_bytes: fs.statSync(mockFile).size,
        replay_status: mockResp.status, replay_header: mockResp.headers.get('x-wiretwin-mock'),
        replay_body: mockBody, delay_ms_observed: mockElapsed,
        export_status: mocksExport.status, export_bytes: Buffer.byteLength(mocksExportText), export_preview: mocksExportText.split('\n').slice(0, 6).join('\n'),
      },
      trends: {
        enabled: trendsJson.enabled, db: trendsJson.db, runs: trendsJson.runs?.length,
        check: { degraded: trendsJson.check?.degraded, consecutive: trendsJson.check?.consecutive_degradations, window: trendsJson.check?.window, message: trendsJson.check?.message },
      },
      replay_send: {
        same: { status: sendSame.status, live_status: sendSame.json.live.status, findings: sendSame.json.findings?.length || 0, has_side_by_side: !!(sendSame.json.side_by_side?.a && sendSame.json.side_by_side?.b) },
        edited: { status: sendEdited.status, live_status: sendEdited.json.live.status, path: '/api/v1/orders/ord_1002', findings: sendEdited.json.findings?.length || 0, sample_finding: sendEdited.json.findings?.[0] ? { category: sendEdited.json.findings[0].category, path: sendEdited.json.findings[0].path, message: sendEdited.json.findings[0].message } : null, live_body_has_ord_1002: sendEdited.json.live.body.includes('ord_1002') },
      },
      repro_bundle: {
        file: rel(reproPath), bytes: reproBuf.length, selected_ids: reproIds, entries: reproEntries,
        manifest: { exchange_count: reproManifest.exchange_count, causal_edges: reproManifest.causal_edges, with_causal: reproManifest.with_causal, source_exchange_ids: reproManifest.source_exchange_ids },
      },
      import_wt: {
        session_path: uploadRes.json.session_path, session_name: uploadSession.session?.name, exchange_count: uploadEx.length,
        reopened_orders: switchBackAfterUpload.json.session?.name, final_sessions: finalSessions.map((x) => x.name),
      },
      har_import: { session_path: harRes.json.session_path, session_name: harSession.session?.name, exchange_count: harEx.length, har_exchange: harEx.map((x) => x.path) },
      record: {
        started: startRes.json, status_while_running: recStatus, stop: stopRes.json,
        session_name: recSession.session?.name, exchange_count: recEx.length, exchange_paths: recEx.map((x) => x.path),
        switch_conflict_status: conflictSwitch.status,
      },
      session_switch: { to_ai: switchRes.json.session?.name, ai_exchange_count: aiEx.length, back_orders: switchBack.json.session?.name, sessions_after: afterSessions.map((x) => ({ name: x.name, current: x.current })) },
    };
    fs.writeFileSync(path.join(EVIDENCE, 'studio-workspace.json'), JSON.stringify(evidence, null, 2));
    results.workspace = { file: 'testbed/evidence/studio-workspace.json', ...evidence };
  } finally {
    await stopProc(studio);
    await target.stop();
  }
}


// ---------------- 6e. LLM/MCP semantic recording, diff, PR comment & Studio detail ----------------
async function llmChecks() {
  log('recording llm/MCP v1 session');
  const target = await startTarget('llm', 'v1');
  const port = await freePort();
  const proxyUrl = `http://127.0.0.1:${port}`;
  const wt = path.join(EVIDENCE, 'llm.wt');
  for (const f of [wt, wt + '-wal', wt + '-shm']) {
    try { fs.unlinkSync(f); } catch {}
  }
  const rec = startProc('record-llm', BIN, [
    'record', '--upstream', target.url, '--listen', `127.0.0.1:${port}`,
    '--out', wt, '--redact', 'hmac', '--salt-file', SALT, '--name', 'llm',
  ]);
  try {
    await waitHttp(proxyUrl + '/__wiretwin/health', 15000, 'record proxy llm', rec);
    const sc = runSync('scenario llm', 'node', ['testbed/scenarios/run_scenarios.mjs', 'llm', proxyUrl, 'v1'], { expect: 0, timeout: 60000 });
    fs.writeFileSync(path.join(LOGS_DIR, 'llm-scenario.log'), (sc.stdout || '') + (sc.stderr || ''));
    await sleep(450);
    const code = await stopAdmin(rec, proxyUrl);
    fs.writeFileSync(path.join(LOGS_DIR, 'llm-record.log'), (rec._wt.out || '') + (rec._wt.err || ''));
    if (code !== 0) throw new Error(`record llm exit code ${code}`);
    if (!fs.existsSync(wt) || fs.statSync(wt).size === 0) throw new Error('record llm did not write session');
    results.recording.llm = {
      file: rel(wt), bytes: fs.statSync(wt).size,
      scenario_output: (sc.stdout || '').trim().split('\n'),
      proxy_url: proxyUrl, target_url: target.url,
    };
  } finally {
    await target.stop();
  }

  log('analyzing LLM/MCP session');
  const analysisPath = path.join(EVIDENCE, 'llm-analysis.json');
  const an = runSync('analyze llm', BIN, ['analyze', wt, '--json'], { expect: 0, timeout: 60000 });
  let adata;
  try { adata = JSON.parse(an.stdout); } catch { throw new Error(`analyze llm stdout is not JSON: ${tail(an.stdout)}`); }
  fs.writeFileSync(analysisPath, JSON.stringify(adata, null, 2));
  if (adata.stats.exchange_count !== 7) throw new Error(`analyze llm: expected 7 exchanges, got ${adata.stats.exchange_count}`);
  const mcpEndpoints = (adata.endpoints || []).filter((e) => e.protocol === 'mcp');
  const mcpTemplates = mcpEndpoints.map((e) => e.template).sort();
  const wantTemplates = [
    '/mcp#mcp:initialize',
    '/mcp#mcp:tools/call:get_time',
    '/mcp#mcp:tools/call:get_weather',
    '/mcp#mcp:tools/list',
  ].sort();
  if (JSON.stringify(mcpTemplates) !== JSON.stringify(wantTemplates)) {
    throw new Error(`analyze llm MCP virtual endpoints unexpected: ${JSON.stringify(mcpTemplates)}`);
  }
  const mcpEdges = (adata.edges || []).filter((e) => String(e.transform || '').startsWith('mcp:lifecycle'));
  if (mcpEdges.length !== 3) throw new Error(`analyze llm expected 3 MCP lifecycle edges, got ${mcpEdges.length}: ${JSON.stringify(mcpEdges)}`);

  log('diffing LLM/MCP v1 vs v2 (semantic findings + PR comment)');
  const v1 = await startTarget('llm', 'v1');
  const v2 = await startTarget('llm', 'v2');
  const prPath = path.join(EVIDENCE, 'llm-pr-comment.md');
  const diffJsonPath = path.join(EVIDENCE, 'llm-diff.json');
  try {
    const dr = runSync('diff llm pr-comment', BIN, [
      'diff', wt, '--target-a', v1.url, '--target-b', v2.url,
      '--report', prPath, '--format', 'pr-comment', '--json', '--rounds', '3', '--timeout', '15s',
    ], { expect: 1, timeout: 120000 });
    let ddata;
    try { ddata = JSON.parse(dr.stdout); } catch { throw new Error(`diff llm stdout is not JSON: ${tail(dr.stdout)}`); }
    fs.writeFileSync(diffJsonPath, JSON.stringify(ddata, null, 2));
    const findings = ddata.findings || [];
    const cats = new Set(findings.map((f) => f.category));
    for (const want of ['TOOL_CALL_SCHEMA_DRIFT', 'FINISH_REASON_CHANGE', 'TOKEN_INFLATION']) {
      if (!cats.has(want)) throw new Error(`diff llm missing ${want}: ${JSON.stringify([...cats])}`);
    }
    const toolDrift = findings.find((f) => f.category === 'TOOL_CALL_SCHEMA_DRIFT' && /llm\.tool_calls\[0\]\.name/.test(f.path || '') && String(f.a) === 'get_weather' && String(f.b) === 'lookup_weather');
    const invalidArgs = findings.find((f) => f.category === 'TOOL_CALL_SCHEMA_DRIFT' && /llm\.tool_calls\[0\]\.arguments/.test(f.path || ''));
    const finish = findings.find((f) => f.category === 'FINISH_REASON_CHANGE' && String(f.a) === 'tool_calls' && String(f.b) === 'length');
    const tokens = findings.find((f) => f.category === 'TOKEN_INFLATION' && /llm\.usage\.output_tokens/.test(f.path || '') && Number(f.a) === 24 && Number(f.b) === 52);
    const p95 = findings.find((f) => f.category === 'TOKEN_INFLATION' && /llm\.usage\.p95_output_tokens/.test(f.path || ''));
    if (!toolDrift || !invalidArgs || !finish || !tokens || !p95) {
      throw new Error(`diff llm expected findings incomplete: ${JSON.stringify(findings.map((f) => `${f.category} ${f.path} ${f.a}->${f.b}`))}`);
    }
    if (!(ddata.summary.tool_call_drifts > 0) || !(ddata.summary.finish_reason_changes > 0) || !(ddata.summary.token_inflations > 0)) {
      throw new Error(`diff llm summary counts unexpected: ${JSON.stringify(ddata.summary)}`);
    }
    const prText = fs.readFileSync(prPath, 'utf8');
    for (const needle of ['WireTwin Semantic Diff', 'REGRESSION', 'Tool drift', 'Finish', 'Token', 'Generated by WireTwin']) {
      if (!prText.includes(needle)) throw new Error(`PR comment missing ${JSON.stringify(needle)}`);
    }
    if (!prText.includes('TOOL_CALL_SCHEMA_DRIFT') && !prText.includes('[TOOL CALL DRIFT]')) throw new Error('PR comment missing tool drift badge');
    results.llm = {
      recording: results.recording.llm,
      analysis: {
        file: rel(analysisPath), stats: adata.stats,
        mcp_endpoints: mcpEndpoints.map((e) => ({ method: e.method, template: e.template, protocol: e.protocol, count: e.count })),
        mcp_edges: mcpEdges.map((e) => ({ transform: e.transform, from: e.from_path || e.from_template, to: e.to_path, to_location: e.to_location })),
      },
      diff: {
        report: rel(prPath), json: rel(diffJsonPath), summary: ddata.summary,
        categories: [...cats].sort(),
        tool_drift: { path: toolDrift.path, a: toolDrift.a, b: toolDrift.b, message: toolDrift.message },
        invalid_args: { path: invalidArgs.path, message: invalidArgs.message },
        finish: { path: finish.path, a: finish.a, b: finish.b },
        tokens: { path: tokens.path, a: tokens.a, b: tokens.b, message: tokens.message },
        p95_tokens: { path: p95.path, a: p95.a, b: p95.b, message: p95.message },
      },
      pr_comment: { file: rel(prPath), bytes: fs.statSync(prPath).size, preview: prText.split('\n').slice(0, 8).join('\n') },
    };
  } finally {
    await v1.stop();
    await v2.stop();
  }

  log('verifying Studio LLM semantic detail API');
  const uiPort = await freePort();
  const ui = startProc('studio-llm', BIN, ['ui', wt, '--listen', `127.0.0.1:${uiPort}`, '--no-replay']);
  try {
    const base = `http://127.0.0.1:${uiPort}`;
    await waitHttp(base + '/api/health', 20000, 'studio llm', ui);
    const items = (await fetchJSON(base + '/api/exchanges?limit=20')).json?.items || [];
    const chatItem = items.find((x) => x.path === '/v1/chat/completions' && x.protocol === 'sse') || items.find((x) => x.path === '/v1/chat/completions');
    const anthItem = items.find((x) => x.path === '/v1/messages');
    if (!chatItem || !anthItem) throw new Error(`llm exchanges missing: ${JSON.stringify(items.map((x) => `${x.method} ${x.path} ${x.protocol}`))}`);
    const chatDetail = (await fetchJSON(base + `/api/exchanges/${chatItem.id}`)).json || {};
    const anthDetail = (await fetchJSON(base + `/api/exchanges/${anthItem.id}`)).json || {};
    const cl = chatDetail.llm || {};
    const al = anthDetail.llm || {};
    if (cl.provider !== 'openai' || cl.model !== 'gpt-4o-mini' || cl.finish_reason !== 'tool_calls' || !Array.isArray(cl.tool_calls) || cl.tool_calls[0]?.name !== 'get_weather') {
      throw new Error(`Studio chat LLM detail unexpected: ${JSON.stringify({ provider: cl.provider, model: cl.model, finish: cl.finish_reason, tool: cl.tool_calls?.[0]?.name, output: cl.output_tokens })}`);
    }
    if (cl.output_tokens !== 24 || cl.usage?.output_tokens !== 24 || !(cl.event_count >= 1)) {
      throw new Error(`Studio chat LLM usage/events unexpected: ${JSON.stringify({ output: cl.output_tokens, usage: cl.usage, events: cl.event_count })}`);
    }
    if (al.provider !== 'anthropic' || al.finish_reason !== 'end_turn' || !String(al.thinking || '').includes('Plan the answer') || al.output_tokens !== 12) {
      throw new Error(`Studio anthropic LLM detail unexpected: ${JSON.stringify({ provider: al.provider, finish: al.finish_reason, thinking: al.thinking, output: al.output_tokens })}`);
    }
    results.llm.studio_detail = {
      chat: { exchange_seq: chatItem.seq, provider: cl.provider, protocol: cl.protocol, model: cl.model, streaming: cl.streaming, finish_reason: cl.finish_reason, output_tokens: cl.output_tokens, event_count: cl.event_count, tool_calls: cl.tool_calls.map((t) => ({ name: t.name, arguments_valid: t.arguments_valid })) },
      anthropic: { exchange_seq: anthItem.seq, provider: al.provider, model: al.model, finish_reason: al.finish_reason, output_tokens: al.output_tokens, thinking: al.thinking, tool_calls: al.tool_calls.map((t) => t.name) },
    };
  } finally {
    await stopProc(ui);
  }
}

// ---------------- 6f. Session slice/sanitize/merge, baseline CLI & security/limits ----------------
function parseZipEntries(zipPath) {
  const py = `import json,sys,zipfile\nz=zipfile.ZipFile(sys.argv[1])\nprint(json.dumps([{"name":i.filename,"size":i.file_size} for i in z.infolist()]))`;
  const r = spawnSync('python', ['-c', py, zipPath], { encoding: 'utf8', windowsHide: true });
  if (r.status !== 0) throw new Error(`zip inspect failed: ${r.stderr || r.stdout}`);
  return JSON.parse(r.stdout);
}
function readZipEntry(zipPath, name) {
  const py = `import sys,zipfile\nz=zipfile.ZipFile(sys.argv[1])\nsys.stdout.write(z.read(sys.argv[2]).decode("utf-8"))`;
  const r = spawnSync('python', ['-c', py, zipPath, name], { encoding: 'utf8', windowsHide: true });
  if (r.status !== 0) throw new Error(`zip read ${name} failed: ${r.stderr || r.stdout}`);
  return r.stdout;
}

async function transformAndSecurityChecks() {
  log('recording raw orders session for sanitize leak audit');
  const target = await startTarget('orders', 'v1', ['--pii']);
  const rawPort = await freePort();
  const rawProxy = `http://127.0.0.1:${rawPort}`;
  const rawWt = path.join(EVIDENCE, 'orders-raw.wt');
  for (const f of [rawWt, rawWt + '-wal', rawWt + '-shm']) {
    try { fs.unlinkSync(f); } catch {}
  }
  const rawRec = startProc('record-orders-raw', BIN, [
    'record', '--upstream', target.url, '--listen', `127.0.0.1:${rawPort}`,
    '--out', rawWt, '--redact', 'off', '--name', 'orders-raw',
  ]);
  try {
    await waitHttp(rawProxy + '/__wiretwin/health', 15000, 'record proxy orders raw', rawRec);
    const sc = runSync('scenario orders raw', 'node', ['testbed/scenarios/run_scenarios.mjs', 'orders', rawProxy, 'v1'], { expect: 0, timeout: 60000 });
    fs.writeFileSync(path.join(LOGS_DIR, 'orders-raw-scenario.log'), (sc.stdout || '') + (sc.stderr || ''));
    await sleep(450);
    const code = await stopAdmin(rawRec, rawProxy);
    fs.writeFileSync(path.join(LOGS_DIR, 'orders-raw-record.log'), (rawRec._wt.out || '') + (rawRec._wt.err || ''));
    if (code !== 0) throw new Error(`record orders raw exit code ${code}`);
    if (!fs.existsSync(rawWt) || fs.statSync(rawWt).size === 0) throw new Error('record orders raw did not write session');
  } finally {
    await target.stop();
  }

  // Security guards: non-loopback listen rejected without token/opt-in; token auth on record proxy.
  log('checking listen guards, token auth and recording limits');
  const guardPort = await freePort();
  const guardOut = runSync('record non-loopback guard', BIN, [
    'record', '--upstream', 'http://127.0.0.1:1', '--listen', `0.0.0.0:${guardPort}`, '--out', path.join(WORK, 'guard.wt'),
  ], { expect: 2, timeout: 15000 });
  const guardText = (guardOut.stdout || '') + (guardOut.stderr || '');
  if (!/refusing non-loopback/.test(guardText) || !/--auth-token/.test(guardText)) {
    throw new Error(`non-loopback guard message unexpected: ${tail(guardText)}`);
  }
  const uiGuardPort = await freePort();
  const uiGuardOut = runSync('ui non-loopback guard', BIN, [
    'ui', path.join(EVIDENCE, 'orders.wt'), '--listen', `0.0.0.0:${uiGuardPort}`, '--no-replay',
  ], { expect: 2, timeout: 15000 });
  if (!/refusing non-loopback/.test((uiGuardOut.stdout || '') + (uiGuardOut.stderr || ''))) {
    throw new Error(`ui non-loopback guard message unexpected: ${tail((uiGuardOut.stdout || '') + (uiGuardOut.stderr || ''))}`);
  }

  const guardTarget = await startTarget('orders', 'v1');
  let authEvidence;
  let limitEvidence;
  try {
    // Token auth on record proxy.
    const authPort = await freePort();
    const authBase = `http://127.0.0.1:${authPort}`;
    const authWt = path.join(WORK, 'auth-record.wt');
    const token = 'verify-token-9f3a';
    const authRec = startProc('record-auth', BIN, [
      'record', '--upstream', guardTarget.url, '--listen', `127.0.0.1:${authPort}`,
      '--out', authWt, '--redact', 'hmac', '--salt-file', SALT, '--auth-token', token, '--name', 'auth-record',
    ]);
    try {
      await waitHttp(`${authBase}/__wiretwin/health?token=${encodeURIComponent(token)}`, 15000, 'record auth proxy', authRec);
      const noTokenHealth = await fetchJSON(authBase + '/__wiretwin/health');
      const bearerHealth = await fetchJSON(authBase + '/__wiretwin/health', { headers: { Authorization: `Bearer ${token}` } });
      const headerHealth = await fetchJSON(authBase + '/__wiretwin/health', { headers: { 'X-WireTwin-Token': token } });
      const noTokenProxy = await fetchJSON(authBase + '/api/v1/products/prod_basic');
      const tokenProxy = await fetchJSON(authBase + '/api/v1/products/prod_basic', { headers: { Authorization: `Bearer ${token}` } });
      await sleep(350);
      const statsRes = await fetchJSON(authBase + '/__wiretwin/health?token=' + encodeURIComponent(token));
      const code = await stopAdmin(authRec, authBase, '/__wiretwin/shutdown', { Authorization: `Bearer ${token}` });
      if (code !== 0) throw new Error(`record auth exit code ${code}`);
      if (noTokenHealth.status !== 401 || noTokenProxy.status !== 401) throw new Error(`auth missing rejection: health=${noTokenHealth.status} proxy=${noTokenProxy.status}`);
      if (bearerHealth.status !== 200 || headerHealth.status !== 200 || tokenProxy.status !== 200) {
        throw new Error(`auth token accepted failure: bearer=${bearerHealth.status} header=${headerHealth.status} proxy=${tokenProxy.status}`);
      }
      if (!(Number(statsRes.json?.stats?.recorded || 0) >= 1)) throw new Error(`auth record stats unexpected: ${JSON.stringify(statsRes.json)}`);
      authEvidence = {
        token_required: true,
        no_token_health: noTokenHealth.status, no_token_proxy: noTokenProxy.status,
        bearer_health: bearerHealth.status, header_health: headerHealth.status, token_proxy: tokenProxy.status,
        recorded: statsRes.json.stats.recorded, www_authenticate: noTokenHealth.headers.get('www-authenticate') || '',
      };
    } finally {
      if (authRec.exitCode === null) await stopProc(authRec);
    }

    // Recording max-exchanges limit -> 507 with X-Wiretwin-Limit header.
    const limitPort = await freePort();
    const limitBase = `http://127.0.0.1:${limitPort}`;
    const limitWt = path.join(WORK, 'limit-record.wt');
    const limitRec = startProc('record-limits', BIN, [
      'record', '--upstream', guardTarget.url, '--listen', `127.0.0.1:${limitPort}`,
      '--out', limitWt, '--redact', 'hmac', '--salt-file', SALT, '--max-exchanges', '2', '--name', 'limit-record',
    ]);
    try {
      await waitHttp(limitBase + '/__wiretwin/health', 15000, 'record limit proxy', limitRec);
      const statuses = [];
      let limitHeader = '';
      let limitBody = '';
      for (let i = 0; i < 3; i++) {
        const r = await fetch(limitBase + '/api/v1/products/prod_basic', { signal: AbortSignal.timeout(5000) });
        statuses.push(r.status);
        if (r.status === 507) {
          limitHeader = r.headers.get('x-wiretwin-limit') || '';
          limitBody = await r.text();
        } else {
          await r.text();
        }
      }
      await sleep(400);
      const health = (await fetchJSON(limitBase + '/__wiretwin/health')).json || {};
      const code = await stopAdmin(limitRec, limitBase);
      if (code !== 0) throw new Error(`record limits exit code ${code}`);
      if (JSON.stringify(statuses) !== JSON.stringify([200, 200, 507])) throw new Error(`record limit statuses unexpected: ${JSON.stringify(statuses)}`);
      if (limitHeader !== 'reached') throw new Error(`record limit header unexpected: ${JSON.stringify(limitHeader)}`);
      if (!(health.stats?.limit_hits >= 1) || health.stats?.max_exchanges !== 2 || !(health.stats?.recorded === 2)) {
        throw new Error(`record limit health stats unexpected: ${JSON.stringify(health)}`);
      }
      const an = runSync('analyze limit session', BIN, ['analyze', limitWt, '--json'], { expect: 0, timeout: 60000 });
      const adata = JSON.parse(an.stdout);
      if (adata.stats.exchange_count !== 2) throw new Error(`limit session exchange_count=${adata.stats.exchange_count}, want 2`);
      limitEvidence = {
        statuses, limit_header: limitHeader, limit_body: limitBody,
        health_stats: health.stats, recorded_exchanges: adata.stats.exchange_count,
      };
    } finally {
      if (limitRec.exitCode === null) await stopProc(limitRec);
    }
  } finally {
    await guardTarget.stop();
  }

  // Studio API auth token guard.
  let studioAuth;
  {
    const port = await freePort();
    const base = `http://127.0.0.1:${port}`;
    const token = 'studio-secret-7c1e';
    const proc = startProc('studio-auth', BIN, [
      'ui', path.join(EVIDENCE, 'orders.wt'), '--listen', `127.0.0.1:${port}`, '--no-replay', '--auth-token', token,
    ]);
    try {
      await waitHttp(`${base}/api/health?token=${encodeURIComponent(token)}`, 20000, 'studio auth', proc);
      const noToken = await fetchJSON(base + '/api/session');
      const bearer = await fetchJSON(base + '/api/session', { headers: { Authorization: `Bearer ${token}` } });
      const header = await fetchJSON(base + '/api/session', { headers: { 'X-WireTwin-Token': token } });
      const query = await fetchJSON(base + '/api/session?token=' + encodeURIComponent(token));
      const root = await fetch(base + '/', { signal: AbortSignal.timeout(5000) });
      const rootText = await root.text();
      if (noToken.status !== 401) throw new Error(`studio auth missing 401: ${noToken.status}`);
      if (bearer.status !== 200 || header.status !== 200 || query.status !== 200) {
        throw new Error(`studio auth accepted failure: ${bearer.status}/${header.status}/${query.status}`);
      }
      if (root.status !== 200 || !rootText.includes('<div id="root"')) throw new Error(`studio static root failed: ${root.status}`);
      studioAuth = { no_token_status: noToken.status, bearer_status: bearer.status, header_status: header.status, query_status: query.status, static_root_status: root.status };
    } finally {
      if (proc.exitCode === null) await stopProc(proc);
    }
  }

  // Sanitize with rules file + built-in leak redaction + audit report.
  log('sanitizing raw session with custom rules and built-in leak redaction');
  const rulesPath = path.join(EVIDENCE, 'sanitize-rules.json');
  fs.writeFileSync(rulesPath, JSON.stringify({
    regex: [{ name: 'recipient', pattern: 'WireTwin Demo', replacement: '[CUSTOMER]' }],
    jsonpath: [{ path: '$.shipping.zip', replacement: '[ZIP]' }],
  }, null, 2));
  const sanWt = path.join(EVIDENCE, 'orders-sanitized.wt');
  const sanReportPath = path.join(EVIDENCE, 'orders-sanitize-report.json');
  for (const f of [sanWt, sanWt + '-wal', sanWt + '-shm']) {
    try { fs.unlinkSync(f); } catch {}
  }
  const sanOut = runSync('sanitize orders raw', BIN, [
    'sanitize', rawWt, '--out', sanWt, '--rules', rulesPath, '--redact-leaks', '--report', sanReportPath, '--json', '--name', 'orders-sanitized',
  ], { expect: 0, timeout: 90000 });
  let sanReport;
  try { sanReport = JSON.parse(sanOut.stdout); } catch { throw new Error(`sanitize stdout not JSON: ${tail(sanOut.stdout)}`); }
  if (sanReport.exchanges !== 15) throw new Error(`sanitize exchanges=${sanReport.exchanges}, want 15`);
  if (!(sanReport.before?.total > 0) || sanReport.after?.total !== 0) {
    throw new Error(`sanitize leak audit unexpected: before=${JSON.stringify(sanReport.before)} after=${JSON.stringify(sanReport.after)}`);
  }
  for (const leakType of ['email', 'phone', 'bank_card', 'jwt', 'api_key']) {
    if (!(sanReport.before?.by_type?.[leakType] > 0)) throw new Error(`sanitize expected ${leakType} leak findings before: ${JSON.stringify(sanReport.before?.by_type)}`);
  }
  if (sanReport.rules?.regex !== 1 || sanReport.rules?.jsonpath !== 1) throw new Error(`sanitize rules count unexpected: ${JSON.stringify(sanReport.rules)}`);
  const sanAn = runSync('analyze sanitized', BIN, ['analyze', sanWt, '--json'], { expect: 0, timeout: 60000 });
  const sanAnalysis = JSON.parse(sanAn.stdout);
  if (sanAnalysis.stats.exchange_count !== 15) throw new Error(`sanitized analyze exchange_count=${sanAnalysis.stats.exchange_count}`);

  // Verify sanitized content via Studio detail API: custom regex/jsonpath and leak removal applied.
  let sanInspect;
  {
    const port = await freePort();
    const base = `http://127.0.0.1:${port}`;
    const proc = startProc('studio-sanitized', BIN, ['ui', sanWt, '--listen', `127.0.0.1:${port}`, '--no-replay']);
    try {
      await waitHttp(base + '/api/health', 20000, 'studio sanitized', proc);
      const items = (await fetchJSON(base + '/api/exchanges?limit=20')).json?.items || [];
      const created = items.find((x) => x.method === 'POST' && x.path === '/api/v1/orders') || items[0];
      const detail = (await fetchJSON(base + `/api/exchanges/${created.id}`)).json || {};
      const bodyText = JSON.stringify(detail.response_body || {}) + JSON.stringify(detail.request_body || {});
      if (bodyText.includes('WireTwin Demo')) throw new Error('sanitized body still contains custom regex secret');
      if (/"zip"\s*:\s*"200000"/.test(bodyText)) throw new Error('sanitized body still contains JSONPath zip value');
      if (!bodyText.includes('[CUSTOMER]') || !bodyText.includes('[ZIP]')) throw new Error(`sanitized body missing replacement markers: ${bodyText.slice(0, 300)}`);
      sanInspect = { exchange_seq: created.seq, contains_customer_marker: bodyText.includes('[CUSTOMER]'), contains_zip_marker: bodyText.includes('[ZIP]'), raw_recipient_removed: !bodyText.includes('WireTwin Demo') };
    } finally {
      if (proc.exitCode === null) await stopProc(proc);
    }
  }

  // Slice by endpoint + causal closure, then merge.
  log('slicing session by endpoint with causal closure and merging');
  const sliceWt = path.join(EVIDENCE, 'orders-slice.wt');
  const causalWt = path.join(EVIDENCE, 'orders-slice-causal.wt');
  const mergeWt = path.join(EVIDENCE, 'orders-merge.wt');
  for (const wt of [sliceWt, causalWt, mergeWt]) {
    for (const f of [wt, wt + '-wal', wt + '-shm']) { try { fs.unlinkSync(f); } catch {} }
  }
  const sliceOut = runSync('slice orders pay endpoint', BIN, [
    'slice', path.join(EVIDENCE, 'orders.wt'), '--out', sliceWt, '--endpoint', '*pay*', '--name', 'orders-slice', '--force',
  ], { expect: 0, timeout: 90000 });
  const sliceText = (sliceOut.stdout || '') + (sliceOut.stderr || '');
  const sliceMatch = sliceText.match(/Sliced (\d+) exchanges.*?\(session ([^,]+), (\d+) causal edges\)/);
  if (!sliceMatch) throw new Error(`slice output unexpected: ${tail(sliceText)}`);
  const sliceCount = Number(sliceMatch[1]);
  const sliceEdges = Number(sliceMatch[3]);
  if (sliceCount !== 2) throw new Error(`endpoint slice count=${sliceCount}, want 2 pay exchanges`);
  const sliceAn = JSON.parse(runSync('analyze slice', BIN, ['analyze', sliceWt, '--json'], { expect: 0, timeout: 60000 }).stdout);
  if (sliceAn.stats.exchange_count !== sliceCount) throw new Error(`slice analyze count=${sliceAn.stats.exchange_count}, output=${sliceCount}`);

  const causalOut = runSync('slice orders pay + causal closure', BIN, [
    'slice', path.join(EVIDENCE, 'orders.wt'), '--out', causalWt, '--endpoint', '*pay*', '--with-causal', '--name', 'orders-slice-causal', '--force',
  ], { expect: 0, timeout: 90000 });
  const causalText = (causalOut.stdout || '') + (causalOut.stderr || '');
  const causalMatch = causalText.match(/Sliced (\d+) exchanges.*?\(session ([^,]+), (\d+) causal edges\)/);
  if (!causalMatch) throw new Error(`causal slice output unexpected: ${tail(causalText)}`);
  const causalCount = Number(causalMatch[1]);
  const causalEdges = Number(causalMatch[3]);
  if (!(causalCount > sliceCount) || causalCount !== 15) throw new Error(`causal slice count=${causalCount}, want full 15-exchange closure (> endpoint-only ${sliceCount})`);
  if (!(causalEdges > 0)) throw new Error(`causal slice edges expected >0, got ${causalEdges}`);
  const causalAn = JSON.parse(runSync('analyze causal slice', BIN, ['analyze', causalWt, '--json'], { expect: 0, timeout: 60000 }).stdout);
  if (causalAn.stats.exchange_count !== causalCount) throw new Error(`causal slice analyze count=${causalAn.stats.exchange_count}, output=${causalCount}`);

  const mergeOut = runSync('merge orders + slice', BIN, [
    'merge', path.join(EVIDENCE, 'orders.wt'), sliceWt, '--out', mergeWt, '--name', 'orders-merge', '--force',
  ], { expect: 0, timeout: 90000 });
  const mergeText = (mergeOut.stdout || '') + (mergeOut.stderr || '');
  const mergeMatch = mergeText.match(/Merged (\d+) exchanges/);
  if (!mergeMatch) throw new Error(`merge output unexpected: ${tail(mergeText)}`);
  const mergeCount = Number(mergeMatch[1]);
  if (mergeCount !== 15 + sliceCount) throw new Error(`merge count=${mergeCount}, want ${15 + sliceCount}`);
  const mergeAn = JSON.parse(runSync('analyze merge', BIN, ['analyze', mergeWt, '--json'], { expect: 0, timeout: 60000 }).stdout);
  if (mergeAn.stats.exchange_count !== mergeCount) throw new Error(`merge analyze count=${mergeAn.stats.exchange_count}, want ${mergeCount}`);

  // Baseline CLI record/check/list using real diff reports.
  log('checking baseline trend CLI with real diff reports');
  const trendDb = path.join(EVIDENCE, 'trend-history.wtdb');
  for (const f of [trendDb, trendDb + '-wal', trendDb + '-shm']) { try { fs.unlinkSync(f); } catch {} }
  const recHealthy = runSync('baseline record healthy', BIN, [
    'baseline', 'record', '--db', trendDb, '--report', path.join(EVIDENCE, 'orders-auth-safe-diff.json'), '--json',
  ], { expect: 0, timeout: 30000 });
  const recDegraded = runSync('baseline record degraded', BIN, [
    'baseline', 'record', '--db', trendDb, '--report', path.join(EVIDENCE, 'orders-diff.json'), '--json',
  ], { expect: 0, timeout: 30000 });
  const healthyRun = JSON.parse(recHealthy.stdout);
  const degradedRun = JSON.parse(recDegraded.stdout);
  if (!(degradedRun.health_score < healthyRun.health_score) || !(degradedRun.regressions > healthyRun.regressions)) {
    throw new Error(`baseline runs not degrading: healthy=${JSON.stringify({ h: healthyRun.health_score, r: healthyRun.regressions })} degraded=${JSON.stringify({ h: degradedRun.health_score, r: degradedRun.regressions })}`);
  }
  const listOut = runSync('baseline list', BIN, ['baseline', 'list', '--db', trendDb, '--json'], { expect: 0, timeout: 30000 });
  const listRuns = JSON.parse(listOut.stdout);
  if (!Array.isArray(listRuns) || listRuns.length !== 2) throw new Error(`baseline list expected 2 runs, got ${listRuns?.length}`);
  const chk5 = JSON.parse(runSync('baseline check window 5', BIN, ['baseline', 'check', '--db', trendDb, '--window', '5', '--json'], { expect: 0, timeout: 30000 }).stdout);
  if (chk5.degraded || chk5.consecutive_degradations !== 2) throw new Error(`baseline check window 5 unexpected: ${JSON.stringify(chk5)}`);
  const chk2Out = runSync('baseline check window 2', BIN, ['baseline', 'check', '--db', trendDb, '--window', '2', '--json'], { expect: 1, timeout: 30000 });
  let chk2;
  try { chk2 = JSON.parse(chk2Out.stdout); } catch { throw new Error(`baseline check window 2 stdout not JSON: ${tail(chk2Out.stdout)}`); }
  if (!chk2.degraded || chk2.consecutive_degradations !== 2) throw new Error(`baseline check window 2 unexpected: ${JSON.stringify(chk2)}`);

  results.security = {
    non_loopback_guard: { record_exit: 2, record_message: tail(guardText, 300), ui_exit: 2 },
    record_auth: authEvidence,
    record_limits: limitEvidence,
    studio_auth: studioAuth,
  };
  results.transforms = {
    raw_session: { file: rel(rawWt), bytes: fs.statSync(rawWt).size },
    sanitize: {
      rules: rel(rulesPath), output: rel(sanWt), report: rel(sanReportPath),
      exchanges: sanReport.exchanges, rules_counts: sanReport.rules,
      before_total: sanReport.before.total, before_by_type: sanReport.before.by_type,
      after_total: sanReport.after.total, after_by_type: sanReport.after.by_type,
      studio_inspect: sanInspect,
    },
    slice: { output: rel(sliceWt), exchanges: sliceCount, causal_edges: sliceEdges, analyze_count: sliceAn.stats.exchange_count, stdout: sliceText.trim() },
    slice_causal: { output: rel(causalWt), exchanges: causalCount, causal_edges: causalEdges, analyze_count: causalAn.stats.exchange_count, stdout: causalText.trim() },
    merge: { output: rel(mergeWt), exchanges: mergeCount, analyze_count: mergeAn.stats.exchange_count, stdout: mergeText.trim() },
  };
  results.trends = {
    db: rel(trendDb),
    runs: listRuns.map((r) => ({ id: r.id, session_id: r.session_id, health_score: r.health_score, regressions: r.regressions, breaking: r.breaking })),
    check_window_5: { exit_code: 0, degraded: chk5.degraded, consecutive: chk5.consecutive_degradations, message: chk5.message },
    check_window_2: { exit_code: 1, degraded: chk2.degraded, consecutive: chk2.consecutive_degradations, message: chk2.message },
  };
  fs.writeFileSync(path.join(EVIDENCE, 'transforms-security.json'), JSON.stringify({ security: results.security, transforms: results.transforms, trends: results.trends }, null, 2));
}

// ---------------- 6g. Shadow backpressure + candidate stall isolation ----------------
function startNodeServer(handler) {
  return new Promise((resolve, reject) => {
    const srv = http.createServer(handler);
    srv.once('error', reject);
    srv.listen(0, '127.0.0.1', () => resolve({ server: srv, url: `http://127.0.0.1:${srv.address().port}` }));
  });
}
function closeNodeServer(s) {
  return new Promise((resolve) => {
    if (!s) return resolve();
    try { s.close(() => resolve()); } catch { resolve(); }
    setTimeout(resolve, 500);
  });
}
function latencyStats(ms) {
  const arr = [...ms].sort((a, b) => a - b);
  const pick = (p) => arr[Math.min(arr.length - 1, Math.max(0, Math.ceil(arr.length * p) - 1))] || 0;
  return { n: arr.length, p50_ms: pick(0.5), p95_ms: pick(0.95), p99_ms: pick(0.99), max_ms: arr[arr.length - 1] || 0, avg_ms: arr.reduce((a, b) => a + b, 0) / Math.max(1, arr.length) };
}
async function timedGet(url, agent) {
  const t0 = process.hrtime.bigint();
  const res = await fetch(url, { signal: AbortSignal.timeout(5000), headers: { Connection: 'keep-alive' } });
  const body = await res.text();
  const ms = Number(process.hrtime.bigint() - t0) / 1e6;
  if (res.status !== 200) throw new Error(`timedGet ${url} status ${res.status}`);
  return { ms, body };
}

async function shadowIsolationChecks() {
  log('checking shadow backpressure and candidate stall isolation');
  const primary = await startNodeServer((req, res) => {
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end('{"ok":true,"source":"primary"}');
  });
  const candidate = await startNodeServer((req, res) => {
    const timer = setTimeout(() => {
      if (!res.destroyed) {
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end('{"ok":true,"source":"candidate"}');
      }
    }, 600);
    req.on('close', () => clearTimeout(timer));
  });
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  const reportMd = path.join(EVIDENCE, 'shadow-isolation-report.md');
  const reportJson = path.join(EVIDENCE, 'shadow-isolation-report.json');
  for (const f of [reportMd, reportJson]) { try { fs.unlinkSync(f); } catch {} }
  const proc = startProc('shadow-isolation', BIN, [
    'shadow', '--primary', primary.url, '--candidate', candidate.url, '--listen', `127.0.0.1:${port}`,
    '--timeout', '3s', '--max-inflight', '2', '--max-queue', '2', '--drop-policy', 'newest',
    '--report', reportMd, '--json', reportJson,
  ]);
  try {
    await waitHttp(base + '/__wiretwin/shadow/health', 15000, 'shadow isolation', proc);
    // Warm keep-alive connections.
    for (let i = 0; i < 5; i++) await timedGet(primary.url + '/warm', null);
    await sleep(100);
    const baseSamples = [];
    for (let i = 0; i < 40; i++) baseSamples.push((await timedGet(primary.url + '/baseline', null)).ms);
    // Warm the shadow proxy path, then hammer while candidate is stalled 600ms.
    for (let i = 0; i < 3; i++) await timedGet(base + '/warm', null);
    await sleep(800);
    const proxySamples = [];
    const statuses = [];
    for (let i = 0; i < 40; i++) {
      const r = await timedGet(base + '/api/v1/items/' + i, null);
      proxySamples.push(r.ms);
      statuses.push(r.body.includes('"primary"') ? 'primary' : 'wrong');
    }
    await sleep(900);
    const stats = (await fetchJSON(base + '/__wiretwin/shadow/stats')).json || {};
    const sum = stats.summary || {};
    if (!(sum.requests_forwarded === 43)) throw new Error(`shadow isolation forwarded=${sum.requests_forwarded}, want 43 (3 warmup + 40 measured)`);
    if (!(sum.dropped >= 30)) throw new Error(`shadow isolation expected >=30 dropped under 600ms stall, got ${JSON.stringify(sum)}`);
    if (sum.mirrored + sum.dropped !== sum.requests_forwarded) {
      throw new Error(`shadow isolation accounting mismatch mirrored+dropped=${sum.mirrored + sum.dropped} forwarded=${sum.requests_forwarded}: ${JSON.stringify(sum)}`);
    }
    if (sum.mirror_errors !== 0) throw new Error(`shadow isolation mirror_errors=${sum.mirror_errors}`);
    if (!(stats.max_inflight === 2) || !(stats.max_queue === 2) || stats.drop_policy !== 'newest') {
      throw new Error(`shadow isolation config not reflected: ${JSON.stringify({ max_inflight: stats.max_inflight, max_queue: stats.max_queue, drop_policy: stats.drop_policy })}`);
    }
    if (statuses.some((s) => s !== 'primary')) throw new Error(`shadow isolation primary response corrupted: ${JSON.stringify(statuses.slice(0, 10))}`);
    const baseStats = latencyStats(baseSamples);
    const proxyStats = latencyStats(proxySamples);
    const p99Delta = proxyStats.p99_ms - baseStats.p99_ms;
    if (proxyStats.max_ms > 100) throw new Error(`shadow isolation primary latency spike under candidate stall: max=${proxyStats.max_ms.toFixed(2)}ms`);
    const code = await stopAdmin(proc, base);
    if (code !== 0) throw new Error(`shadow isolation exit code ${code}`);
    const file = JSON.parse(fs.readFileSync(reportJson, 'utf8'));
    if (file.summary.dropped !== sum.dropped || file.summary.mirrored !== sum.mirrored) {
      throw new Error(`shadow isolation report mismatch: ${JSON.stringify(file.summary)} vs ${JSON.stringify(sum)}`);
    }
    results.shadow_isolation = {
      report: rel(reportMd), json: rel(reportJson),
      candidate_delay_ms: 600, max_inflight: 2, max_queue: 2, drop_policy: 'newest',
      sent: 40, warmup_requests: 3, forwarded_total: sum.requests_forwarded, all_primary_ok: true, summary: sum,
      baseline_latency: baseStats, proxy_latency: proxyStats, p99_delta_ms: p99Delta,
      within_1ms: p99Delta < 1.0,
    };
  } finally {
    if (proc.exitCode === null) await stopProc(proc);
    await closeNodeServer(primary.server);
    await closeNodeServer(candidate.server);
  }
}


// ---------------- 7. Studio + final UI verification & screenshots ----------------
async function uiChecks() {
  log('starting Studio instances with formal evidence');
  const ordersA = await startTarget('orders', 'v1');
  const ordersB = await startTarget('orders', 'v2');
  const aiTarget = null;
  const uiPortOrders = await freePort();
  const uiPortAI = await freePort();
  const uiPortCollab = await freePort();
  const uiPortGrpc = await freePort();
  const uiPortLlm = await freePort();
  const uiMocks = path.join(WORK, 'ui-mocks.yaml');
  const uiTrendDb = path.join(WORK, 'ui-trend.wtdb');
  for (const f of [uiTrendDb, uiTrendDb + '-wal', uiTrendDb + '-shm']) { try { fs.unlinkSync(f); } catch {} }
  const ordersUI = startProc('studio-orders', BIN, [
    'ui', path.join(EVIDENCE, 'orders.wt'), '--listen', `127.0.0.1:${uiPortOrders}`,
    '--target-a', ordersA.url, '--target-b', ordersB.url, '--rounds', '10', '--mock-file', uiMocks, '--trend-db', uiTrendDb,
  ]);
  const aiUI = startProc('studio-ai', BIN, ['ui', path.join(EVIDENCE, 'ai.wt'), '--listen', `127.0.0.1:${uiPortAI}`, '--no-replay']);
  const collabUI = startProc('studio-collab', BIN, ['ui', path.join(EVIDENCE, 'collab.wt'), '--listen', `127.0.0.1:${uiPortCollab}`, '--no-replay']);
  const grpcUI = startProc('studio-grpc', BIN, [
    'ui', path.join(EVIDENCE, 'grpc.wt'), '--listen', `127.0.0.1:${uiPortGrpc}`, '--no-replay',
    '--proto', path.join(ROOT, 'testbed', 'cmd', 'testbed', 'approval.proto'),
  ]);
  const llmUI = startProc('studio-llm-ui', BIN, [
    'ui', path.join(EVIDENCE, 'llm.wt'), '--listen', `127.0.0.1:${uiPortLlm}`, '--no-replay',
  ]);
  const ordersBase = `http://127.0.0.1:${uiPortOrders}`;
  const aiBase = `http://127.0.0.1:${uiPortAI}`;
  const collabBase = `http://127.0.0.1:${uiPortCollab}`;
  const grpcBase = `http://127.0.0.1:${uiPortGrpc}`;
  const llmBase = `http://127.0.0.1:${uiPortLlm}`;
  try {
    await waitHttp(ordersBase + '/api/health', 20000, 'studio orders', ordersUI);
    await waitHttp(aiBase + '/api/health', 20000, 'studio ai', aiUI);
    await waitHttp(collabBase + '/api/health', 20000, 'studio collab', collabUI);
    await waitHttp(grpcBase + '/api/health', 20000, 'studio grpc', grpcUI);
    await waitHttp(llmBase + '/api/health', 20000, 'studio llm', llmUI);
    let diffPayload = null;
    const t0 = Date.now();
    while (Date.now() - t0 < 90000) {
      const d = await fetchJSON(ordersBase + '/api/diff');
      diffPayload = d.json;
      if (diffPayload && diffPayload.status === 'done') break;
      if (diffPayload && diffPayload.status === 'error') throw new Error(`Studio diff error: ${diffPayload.error}`);
      await sleep(250);
    }
    if (!diffPayload || diffPayload.status !== 'done') throw new Error('Studio diff did not finish in 90s');
    const studioDiffPath = path.join(EVIDENCE, 'orders-studio-diff.json');
    fs.writeFileSync(studioDiffPath, JSON.stringify(diffPayload, null, 2));
    const ssum = diffPayload.result?.summary;
    if (!ssum || !(ssum.regressions > 0) || ssum.exit_code !== 1) throw new Error(`Studio diff summary unexpected: ${JSON.stringify(ssum)}`);
    const studioTrendsRes = await fetchJSON(ordersBase + '/api/trends');
    const studioTrends = studioTrendsRes.json || {};
    if (studioTrendsRes.status !== 200 || !studioTrends.enabled || !(studioTrends.runs?.length >= 1)) {
      throw new Error(`Studio diff did not auto-record trend run: ${studioTrendsRes.status} ${tail(studioTrendsRes.text)}`);
    }
    const latestTrend = studioTrends.runs[studioTrends.runs.length - 1];
    if (latestTrend.regressions !== ssum.regressions || latestTrend.health_score !== ssum.health_score) {
      throw new Error(`Studio trend latest run mismatch: ${JSON.stringify(latestTrend)} vs ${JSON.stringify({ regressions: ssum.regressions, health_score: ssum.health_score })}`);
    }
    results.trends.studio = {
      db: uiTrendDb ? path.basename(uiTrendDb) : '',
      enabled: studioTrends.enabled, runs: studioTrends.runs.length,
      latest: { id: latestTrend.id, health_score: latestTrend.health_score, regressions: latestTrend.regressions, breaking: latestTrend.breaking },
      check: studioTrends.check ? { degraded: studioTrends.check.degraded, consecutive: studioTrends.check.consecutive_degradations, window: studioTrends.check.window } : null,
    };

    const uiOut = path.join(EVIDENCE, 'ui-verification.json');
    const ui = runSync('final UI verification', 'node', [
      'testbed/final_ui_verify.mjs', '--orders', ordersBase, '--ai', aiBase, '--collab', collabBase, '--grpc', grpcBase, '--llm', llmBase,
      '--wt-upload', path.join(EVIDENCE, 'orders-slice.wt'), '--shots', SHOTS_DIR, '--out', uiOut,
    ], { expect: 0, timeout: 180000 });
    fs.writeFileSync(path.join(LOGS_DIR, 'ui-verify.log'), (ui.stdout || '') + (ui.stderr || ''));
    const uiData = JSON.parse(fs.readFileSync(uiOut, 'utf8'));
    if (!uiData.ok) throw new Error(`UI verification failures: ${JSON.stringify(uiData.failures)}`);
    results.ui = {
      file: rel(uiOut), ok: uiData.ok, screenshots: uiData.screenshots,
      console_errors: uiData.console_errors, page_errors: uiData.page_errors,
      external_origins: uiData.external_origins, checks: uiData.checks,
      studio_diff_summary: ssum, studio_diff_file: rel(studioDiffPath),
    };
  } finally {
    await stopProc(ordersUI);
    await stopProc(aiUI);
    await stopProc(collabUI);
    await stopProc(grpcUI);
    await stopProc(llmUI);
    for (const f of fs.readdirSync(EVIDENCE)) {
      if (/^orders-slice-\d+\.wt(?:-wal|-shm)?$/.test(f)) { try { fs.unlinkSync(path.join(EVIDENCE, f)); } catch {} }
    }
    await ordersA.stop();
    await ordersB.stop();
  }
}

// ---------------- Report generation ----------------
function esc(s) {
  return String(s ?? '').replace(/\|/g, '\\|').replace(/\n/g, ' ');
}
function generateReport() {
  const env = results.environment;
  const lines = [];
  lines.push('# WireTwin 端到端验证报告');
  lines.push('');
  lines.push(`- 生成时间：${new Date().toISOString()}`);
  lines.push(`- 运行环境：${env.os || ''} · Node ${env.node || ''} · Python ${env.python || ''}`);
  lines.push(`- 二进制：\`${env.version || ''}\``);
  lines.push('- 证据目录：`testbed/evidence/`；截图目录：`docs/screenshots/`');
  lines.push('');
  lines.push('## 1. 总结');
  lines.push('');
  const trapsAll = Object.values(results.traps).flat();
  const trapsHit = trapsAll.filter((t) => t.pass).length;
  lines.push(`- 3 个靶机（orders / ai / collab）均完成正式录制 → 分析 → v1 vs v2 语义差分 → 导出 → 回放 → Web Studio 全链路验证。`);
  lines.push(`- **12 项埋雷自动检出：${trapsHit}/${trapsAll.length}**（全部来自真实 v1/v2 靶机运行与正式会话）。`);
  lines.push(`- **动态噪声自比对 0 误报**：专用只读会话 \`noise-self.wt\` 对同一后端实例连续 10 轮自比对，活跃回归 ${results.self_diff['noise-self'].summary.regressions}，屏蔽噪声 ${results.self_diff['noise-self'].summary.noise_masked}；orders/ai/collab 全量会话同版本自比对同样 0 回归。`);
  lines.push(`- **导出可执行契约测试**：pytest ${Object.entries(results.exports).map(([s, e]) => `${s} ${e.pytest.passed} passed`).join(' / ')}；OpenAPI 3.1 由导出器内置校验；k6 脚本全部通过 \`node --check\`。`);
  lines.push(`- **回放性能**：\`orders.wt\` 正式会话上 loadgen 32 并发 5s 实测 **${Math.round(results.replay.load.rps)} RPS**、errors=${results.replay.load.errors}、P50=${results.replay.load.p50_ms.toFixed(3)}ms、P95=${results.replay.load.p95_ms.toFixed(3)}ms、P99=${results.replay.load.p99_ms.toFixed(3)}ms（门禁要求 ≥ 5,000 RPS）。`);
  lines.push(`- **混沌回放**：seed=777 的 40 次请求触发故障类型 ${Object.keys(results.chaos.fault_counts).join(' / ')}，热更新成功；同 Seed 5 次逐字节确定性由 Go 测试 \`TestChaosTraceDeterminismFiveRuns\` 覆盖。`);
  lines.push(`- **鉴权覆写 / 只读模式 / 轮次钩子 / 规则导出**：\`diff --safe-only\` 仅放行 GET/HEAD/OPTIONS 与 \`--allow-path\` 白名单（本次跳过 ${results.advanced.authSafeDiff.skipped_unsafe} 个危险交换），header/auth-hook 覆写使 ${results.advanced.authSafeDiff.requests_seen} 次请求全部通过鉴权、${results.advanced.authSafeDiff.unauthorized_requests} 次未授权；导出 \`.wiretwin-rules.yaml\` 已回灌 \`analyze --rules\` 验证。`);
  const G = results.grpc;
  if (G.analysis) {
    lines.push(`- **gRPC Protobuf 语义解码 / Reflection / 双向流**：h2c 录制 \`grpc.wt\` ${G.analysis.stats.exchange_count} 个交换（含 Chat 双向流 3 帧 C→S / 3 帧 S→C）；\`analyze --proto approval.proto\` 推断 Protobuf 噪声字段 ${G.analysis.noise_fields.map((x) => `\`${x}\``).join(' / ')}，\`--grpc-reflect\` 从真实靶机 Server Reflection 拉取描述符并成功解码；\`diff --proto\` 检出 ${G.diff.summary.regressions} 个回归（\`$.amount\` ${G.diff.amount.a} → ${G.diff.amount.b}、\`$.decision\` ${G.diff.decision.a} → ${G.diff.decision.b}、双向流逐帧 \`${G.diff.bidi_frame_finding.path}\` ${G.diff.bidi_frame_finding.a} → ${G.diff.bidi_frame_finding.b}），屏蔽噪声 ${G.diff.summary.noise_masked}。`);
    if (G.tls_h2_bidi) {
      const T = G.tls_h2_bidi;
      lines.push(`- **TLS h2 反向代理**：gRPC 靶机启用自签 TLS + ALPN h2，录制代理 \`--insecure-upstream\` 协商 \`upstream_proto=${T.chat_exchange.meta.upstream_proto}\`，Chat 双向流记录 ${T.chat_exchange.c2s_frames} 个 C→S 帧与 ${T.chat_exchange.s2c_frames} 个 S→C 帧（\`${T.file}\`）。`);
    }
  }
  if (results.llm.analysis) {
    const L = results.llm;
    lines.push(`- **LLM / MCP 语义**：录制 \`llm.wt\` ${L.analysis.stats.exchange_count} 个交换，\`analyze\` 推断 ${L.analysis.mcp_endpoints.length} 个 MCP 虚拟端点（\`${L.analysis.mcp_endpoints.map((e) => e.template).join('\` / \`')}\`）与 ${L.analysis.mcp_edges.length} 条 MCP 生命周期边；\`diff\` 检出 TOOL_CALL_SCHEMA_DRIFT（\`${L.diff.tool_drift.path}\`：${L.diff.tool_drift.a} → ${L.diff.tool_drift.b}，参数截断/非法 JSON）、FINISH_REASON_CHANGE（${L.diff.finish.a} → ${L.diff.finish.b}）与 TOKEN_INFLATION（${L.diff.tokens.a} → ${L.diff.tokens.b}，含 P95 ${L.diff.p95_tokens.a} → ${L.diff.p95_tokens.b}）；PR Comment 报告 \`${L.pr_comment.file}\`（${L.pr_comment.bytes} B）。`);
  }
  if (results.transforms.sanitize) {
    const T = results.transforms;
    const SEC = results.security;
    lines.push(`- **会话 slice / sanitize / merge 与安全背压**：\`slice --endpoint '*pay*'\` 得到 ${T.slice.exchanges} 个交换、\`--with-causal\` 展开为 ${T.slice_causal.exchanges} 个交换（${T.slice_causal.causal_edges} 条因果边）；\`sanitize\` 使用 regex+JSONPath 规则与 \`--redact-leaks\` 将泄露 ${T.sanitize.before_total} → ${T.sanitize.after_total}（${JSON.stringify(T.sanitize.before_by_type)} → ${JSON.stringify(T.sanitize.after_by_type)}）；\`merge\` 合并为 ${T.merge.exchanges} 个交换。非 loopback 监听无 token 拒绝退出码 ${SEC.non_loopback_guard.record_exit}；录制代理 token 未授权 ${SEC.record_auth.no_token_proxy}、Bearer/header 通过 ${SEC.record_auth.bearer_health}/${SEC.record_auth.header_health}；\`--max-exchanges 2\` 触发 [${SEC.record_limits.statuses.join(', ')}] + \`X-Wiretwin-Limit: ${SEC.record_limits.limit_header}\`；Studio token 未授权 ${SEC.studio_auth.no_token_status}。`);
    lines.push(`- **趋势基线与 PR Comment**：真实 diff 报告写入 \`${results.trends.db}\` 后 \`baseline check --window 5\` 退出码 0（连续退化 ${results.trends.check_window_5.consecutive}/5），\`--window 2\` 触发退出码 1（连续退化 ${results.trends.check_window_2.consecutive}/2）；Studio diff 自动写入趋势库 ${results.trends.studio?.runs ?? 0} 条 run。`);
  }
  if (results.shadow.summary) {
    const S = results.shadow;
    lines.push(`- **Live Shadow Diff**：镜像代理转发 ${S.summary.requests_forwarded}、镜像 ${S.summary.mirrored}、比较 ${S.summary.compared}，检出活跃回归 ${S.summary.active_findings}（破坏性 ${S.summary.breaking_findings}）、噪声屏蔽 ${S.summary.noise_masked}；\`--mirror-writes\` 生效，报告写入 \`${S.report}\` / \`${S.json}\`。`);
  }
  if (results.shadow_isolation.summary) {
    const SI = results.shadow_isolation;
    lines.push(`- **Shadow 背压与卡死隔离**：candidate 延迟 ${SI.candidate_delay_ms}ms、\`max-inflight=${SI.max_inflight}\` / \`max-queue=${SI.max_queue}\` / \`drop-policy=${SI.drop_policy}\` 下 40 次主链路请求全部成功，mirrored=${SI.summary.mirrored}、dropped=${SI.summary.dropped}、mirror_errors=${SI.summary.mirror_errors}；主链路 P99 ${SI.baseline_latency.p99_ms.toFixed(3)}ms → ${SI.proxy_latency.p99_ms.toFixed(3)}ms（Δ ${SI.p99_delta_ms >= 0 ? '+' : ''}${SI.p99_delta_ms.toFixed(3)}ms，<1ms=${SI.within_1ms}）。`);
  }
  if (results.workspace.file) {
    const W = results.workspace;
    lines.push(`- **Studio 工作台**：多会话列表与切换（orders ⇄ ai，AI 会话 ${W.session_switch.ai_exchange_count} 个交换）、Mock 模板保存至 sidecar 并热应用到内嵌回放（HTTP ${W.mock.replay_status}，\`X-Wiretwin-Mock: ${W.mock.replay_header}\`，延迟 ${W.mock.delay_ms_observed}ms，YAML 导出 ${W.mock.export_bytes} B）、HAR 1.2 导入自动分析并打开（${W.har_import.exchange_count} 个交换）、.wt 上传自动打开（${W.import_wt.session_name}，${W.import_wt.exchange_count} 个交换）、一键录制启动/停止并自动打开（记录 ${W.record.exchange_count} 个交换，录制中切换会话返回 ${W.record.switch_conflict_status}）、编辑重放 Side-by-Side Diff（修改路径产生 ${W.replay_send.edited.findings} 条差异）、最小复现包 zip（${W.repro_bundle.bytes} B，${W.repro_bundle.manifest.exchange_count} 个交换 + ${W.repro_bundle.manifest.causal_edges} 条因果边）、趋势 API（${W.trends.runs} 条 run，degraded=${W.trends.check.degraded}）。`);
  }
  lines.push(`- **Web Studio**：控制台错误 ${results.ui.console_errors.length}、页面异常 ${results.ui.page_errors.length}、外部 origin 请求 ${results.ui.external_origins.length}；截图 ${results.ui.screenshots.length} 张；噪声规则 ignore → strong → auto 三态回滚后规则清空且回归数恢复；导出面板覆盖 OpenAPI / pytest / k6 / Rules YAML 四种格式；新增趋势面板、瀑布流组合筛选与多选复现导出、Copy-as-Code、编辑重放 Side-by-Side、WS 心跳折叠、LLM 语义分轨与 gRPC 双向流请求帧检查。`);
  lines.push('');
  lines.push('## 2. 录制与分析');
  lines.push('');
  lines.push('| 服务 | 会话文件 | 大小 | 请求数 | 端点数 | 因果边 | 噪声字段 | 噪声头 | 分析产物 |');
  lines.push('| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | :--- |');
  for (const s of ['orders', 'ai', 'collab']) {
    const r = results.recording[s];
    const a = results.analysis[s];
    lines.push(`| ${s} | \`${r.file}\` | ${r.bytes} B | ${a.stats.exchange_count} | ${a.stats.endpoint_count} | ${a.stats.edge_count} | ${a.noise_fields.length} | ${a.noise_headers.length} | \`${a.json}\` · \`${a.junit.file}\` (${a.junit.tests} tests, ${a.junit.failures} failures) · \`${a.sarif.file}\` (${a.sarif.results} results) |`);
  }
  lines.push('');
  lines.push('场景驱动输出（节选）：');
  lines.push('');
  for (const s of ['orders', 'ai', 'collab']) {
    lines.push(`- **${s}**：\`${esc(results.recording[s].scenario_output.join(' / '))}\``);
  }
  if (results.recording.grpc) {
    lines.push(`- **grpc**：\`${esc(results.recording.grpc.scenario_output.join(' / '))}\``);
  }
  lines.push('');
  lines.push('## 3. 12 项埋雷检出明细');
  lines.push('');
  lines.push('| # | 服务 | 埋入的回归 Bug | 检出 Finding（活跃回归） | 结果 |');
  lines.push('| ---: | :--- | :--- | :--- | :--- |');
  for (const s of ['orders', 'ai', 'collab']) {
    for (const t of results.traps[s]) {
      lines.push(`| ${t.id} | ${t.service} | ${esc(t.name)} | ${esc(t.detail)} | ${t.pass ? '✅ 检出' : '❌ 未检出'} |`);
    }
  }
  lines.push('');
  lines.push(`合计：**${trapsHit}/${trapsAll.length}** 检出。`);
  lines.push('');
  lines.push('## 4. 语义差分摘要与噪声零误报自比对');
  lines.push('');
  lines.push('| 服务 | 活跃回归 | 破坏性 | 类型漂移 | Schema 破坏 | 值变更 | 状态码变更 | 延迟退化 | TTFT 退化 | 编码损坏 | 屏蔽噪声 | 健康分 | 退出码 | 差分报告 |');
  lines.push('| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :--- |');
  for (const s of ['orders', 'ai', 'collab']) {
    const x = results.diff[s];
    const q = x.summary;
    lines.push(`| ${s} | ${q.regressions} | ${q.breaking} | ${q.type_drifts} | ${q.schema_breaks} | ${q.value_changes} | ${q.status_changes} | ${q.latency_regressions} | ${q.ttft_regressions} | ${q.encoding_corruptions} | ${q.noise_masked} | ${q.health_score} | ${q.exit_code} | \`${x.report}\` · \`${x.json}\` · \`${x.junit.file}\` · \`${x.sarif.file}\` |`);
  }
  lines.push('');
  lines.push('CI 导出校验：analysis/diff 的 JUnit XML 与 SARIF 2.1.0 均可被解析；差分退出码为 `1`（检测到回归），自比对退出码为 `0`（无回归）。');
  lines.push('');
  lines.push('| 自比对会话 | 比对方式 | 活跃回归 | 屏蔽噪声 | 退出码 | 证据 |');
  lines.push('| :--- | :--- | ---: | ---: | ---: | :--- |');
  for (const [name, x] of Object.entries(results.self_diff)) {
    lines.push(`| ${name} | ${esc(x.mode)} | ${x.summary.regressions} | ${x.summary.noise_masked} | ${x.summary.exit_code} | \`${x.json}\` · \`${x.report}\` |`);
  }
  lines.push('');
  lines.push('说明：`noise-self.wt` 专门录制只读商品接口 10 次（含随机 UUID `request_id`/`trace_id`、ISO/Unix 时间戳、动态 `ETag`、`X-Request-Id`、`X-Trace-Id`、`X-Runtime`），对**同一后端实例**连续 10 轮自比对，误报严格为 0；`collab` 因 WebSocket 房间消息会在同一实例内累积，使用两个隔离的 fresh v1 实例验证同版本自比对，避免把真实状态累积误判为噪声。');
  lines.push('');
  lines.push('## 5. 导出器与可执行契约测试');
  lines.push('');
  lines.push('| 服务 | OpenAPI 3.1 | pytest 实测 | k6 语法检查 | Rules YAML | 导出目录 |');
  lines.push('| :--- | :--- | :--- | :--- | :--- | :--- |');
  for (const s of ['orders', 'ai', 'collab']) {
    const e = results.exports[s];
    lines.push(`| ${s} | \`openapi.yaml\` ${e.openapi.bytes} B, ${e.openapi.paths} paths, version ${e.openapi.version}（内置校验通过） | **${e.pytest.passed} passed**, exit ${e.pytest.exit_code}（\`${e.pytest.log}\`） | 通过（\`${e.k6.log}\`） | \`.wiretwin-rules.yaml\` ${e.rules.bytes} B, ${e.rules.rules} 条规则（\`${e.rules.file}\`） | \`${e.dir}\` |`);
  }
  lines.push('');
  lines.push('## 6. 回放服务、动态生命周期与混沌引擎');
  lines.push('');
  lines.push('动态 CRUD 与严格模式：');
  lines.push('');
  lines.push('| 检查项 | 结果 | 详情 |');
  lines.push('| :--- | :--- | :--- |');
  for (const c of results.replay.crud.checks) {
    lines.push(`| ${esc(c.name)} | ${c.pass ? '✅' : '❌'} | \`${esc(JSON.stringify(c.detail))}\` |`);
  }
  lines.push(`| strict: 已录制 ID GET | ${results.replay.strict.known.status === 200 ? '✅' : '❌'} | ${JSON.stringify(results.replay.strict.known)} |`);
  lines.push(`| strict: 未知 ID GET | ${results.replay.strict.unknown.status === 404 ? '✅' : '❌'} | ${JSON.stringify(results.replay.strict.unknown)} |`);
  lines.push('');
  lines.push(`证据：\`${results.replay.crud.file}\` · \`${results.replay.strict.file}\`。`);
  lines.push('');
  lines.push('负载测试（正式 `orders.wt`，loadgen 32 并发，5s，warmup 500ms）：');
  lines.push('');
  lines.push('| 指标 | 实测值 |');
  lines.push('| :--- | ---: |');
  const L = results.replay.load;
  lines.push(`| requests | ${L.requests} |`);
  lines.push(`| errors | ${L.errors} |`);
  lines.push(`| RPS | **${L.rps.toFixed(1)}** |`);
  lines.push(`| P50 | ${L.p50_ms.toFixed(3)} ms |`);
  lines.push(`| P95 | ${L.p95_ms.toFixed(3)} ms |`);
  lines.push(`| P99 | ${L.p99_ms.toFixed(3)} ms |`);
  lines.push(`| Max | ${L.max_ms.toFixed(3)} ms |`);
  lines.push('');
  lines.push(`证据：\`${results.replay.load.file}\`。`);
  lines.push('');
  lines.push('确定性混沌回放（`ai.wt`，seed=777，40 次 SSE 请求）：');
  lines.push('');
  lines.push(`- 响应状态分布：\`${JSON.stringify(results.chaos.statuses)}\`；读取中断 ${results.chaos.read_cuts} 次；网络错误 ${results.chaos.network_errors} 次。`);
  lines.push(`- Trace 事件 ${results.chaos.trace_events} 条，类型计数：\`${JSON.stringify(results.chaos.trace_type_counts)}\`；long_tail SSE 帧 ${results.chaos.long_tail_frames} 次。`);
  lines.push(`- 遥测故障计数：\`${JSON.stringify(results.chaos.fault_counts)}\`（包含 status_inject / utf8_split / tcp_cut / long_tail）。`);
  lines.push(`- 热更新：PUT \`/__wiretwin/chaos\` → enabled=false, seed=99，随后 health 返回一致；证据 \`${results.chaos.hot_update.file}\`。`);
  lines.push(`- 证据文件：\`${results.chaos.trace}\` · \`${results.chaos.telemetry}\`。`);
  lines.push('- 同 Seed 连续 5 次逐字节一致、触发序号从 1 递增：由 `go test ./internal/replay -run TestChaosTraceDeterminismFiveRuns` 验证。');
  lines.push('');
  lines.push('## 7. 鉴权覆写、只读模式、轮次钩子与规则 YAML 导出');
  lines.push('');
  const A = results.advanced;
  lines.push('真实 `orders.wt` 对临时 Node HTTP 靶机执行 `diff --safe-only --allow-path \"POST /api/v1/orders\" --header X-Verify:1 --auth-hook ... --before-round ... --after-round ... --rounds 2`（A/B 同一实例，鉴权头由 auth-hook 动态注入；缺少 `Authorization: Bearer verify-token` 或 `X-Verify: 1` 即返回 401）：');
  lines.push('');
  lines.push('| 检查项 | 结果 | 详情 |');
  lines.push('| :--- | :--- | :--- |');
  for (const c of A.authSafeDiff.checks) {
    lines.push(`| ${esc(c.name)} | ${c.pass ? '✅' : '❌'} | \`${esc(JSON.stringify(c.detail))}\` |`);
  }
  lines.push('');
  lines.push(`证据：\`${A.authSafeDiff.json}\` · \`${A.authSafeDiff.report}\`；观察到请求示例：\`${esc(A.authSafeDiff.sample_paths.join(' / '))}\`。`);
  lines.push('');
  lines.push('`replay --safe-only --header X-Demo:1 --auth-hook ...` 只读保护与 health 元数据：');
  lines.push('');
  lines.push('| 检查项 | 结果 | 详情 |');
  lines.push('| :--- | :--- | :--- |');
  for (const c of A.replaySafe.checks) {
    lines.push(`| ${esc(c.name)} | ${c.pass ? '✅' : '❌'} | \`${esc(JSON.stringify(c.detail))}\` |`);
  }
  lines.push('');
  lines.push(`证据：\`${A.replaySafe.file}\`。规则 YAML 导出与回灌：以显式规则 \`${A.rulesRoundTrip.input}\` 执行 \`export --format rules\` 生成 \`${A.rulesRoundTrip.file}\`（${A.rulesRoundTrip.bytes} B，${A.rulesRoundTrip.exported_rules} 条规则），再经 \`analyze --rules\` 成功解析（${A.rulesRoundTrip.exchange_count} 个交换，${A.rulesRoundTrip.noise_fields} 个噪声字段）。`);
  lines.push('');
  lines.push('## 8. gRPC / TLS h2 / LLM·MCP 语义与 Live Shadow Diff');
  lines.push('');
  const GG = results.grpc;
  if (GG.analysis) {
    lines.push('### 8.1 gRPC 录制、.proto 解码与 Server Reflection');
    lines.push('');
    lines.push(`- 会话：\`${GG.recording.file}\`（${GG.recording.bytes} B，h2c 录制代理 → gRPC 靶机）；场景输出见第 2 节。`);
    lines.push(`- \`analyze grpc.wt --proto ${GG.proto}\`：${GG.analysis.stats.exchange_count} 个交换、${GG.analysis.stats.endpoint_count} 个端点、${GG.analysis.stats.edge_count} 条因果边；gRPC 端点 \`${GG.analysis.endpoint.method} ${GG.analysis.endpoint.template}\`（protocol=${GG.analysis.endpoint.protocol}，count=${GG.analysis.endpoint.count}）。`);
    lines.push(`- Protobuf 语义噪声字段：${GG.analysis.noise_fields.map((x) => `\`${x}\``).join('、')}；JUnit \`${GG.analysis.junit.file}\`（${GG.analysis.junit.tests} tests / ${GG.analysis.junit.failures} failures）、SARIF \`${GG.analysis.sarif.file}\`（${GG.analysis.sarif.results} results）、JSON \`${GG.analysis.json}\`。`);
    lines.push(`- Server Reflection：对真实 h2c gRPC 靶机 \`${GG.reflection.target}\` 执行 \`analyze --grpc-reflect\`，无需本地 \`.proto\` 即拉取 FileDescriptorProto 并识别噪声字段 ${GG.reflection.noise_fields.map((x) => `\`${x}\``).join('、')}（\`${GG.reflection.file}\`）。`);
    lines.push(`- \`diff grpc.wt --target-a v1 --target-b v2 --proto ${GG.proto}\`：退出码 1，summary regressions=${GG.diff.summary.regressions}、noise_masked=${GG.diff.summary.noise_masked}；关键语义发现 \`${esc(GG.diff.amount.category)} ${esc(GG.diff.amount.path)}: ${esc(JSON.stringify(GG.diff.amount.a))} → ${esc(JSON.stringify(GG.diff.amount.b))}\`、\`${esc(GG.diff.decision.category)} ${esc(GG.diff.decision.path)}: ${esc(JSON.stringify(GG.diff.decision.a))} → ${esc(JSON.stringify(GG.diff.decision.b))}\`，以及双向流 Chat 逐帧发现 \`${esc(GG.diff.bidi_frame_finding.category)} ${esc(GG.diff.bidi_frame_finding.path)}: ${esc(JSON.stringify(GG.diff.bidi_frame_finding.a))} → ${esc(JSON.stringify(GG.diff.bidi_frame_finding.b))}\`；报告 \`${GG.diff.report}\` · \`${GG.diff.json}\` · \`${GG.diff.junit.file}\` · \`${GG.diff.sarif.file}\`。`);
    lines.push('');
    lines.push('| 类别 | 字段路径 | A | B | 消息 |');
    lines.push('| :--- | :--- | :--- | :--- | :--- |');
    for (const f of GG.diff.findings.slice(0, 12)) {
      lines.push(`| ${esc(f.category)} | \`${esc(f.path)}\` | \`${esc(JSON.stringify(f.a))}\` | \`${esc(JSON.stringify(f.b))}\` | ${esc(f.message)} |`);
    }
    lines.push('');
  }
  if (GG.tls_h2_bidi) {
    const T = GG.tls_h2_bidi;
    lines.push('### 8.2 TLS + ALPN h2 反向代理与 gRPC 双向流');
    lines.push('');
    lines.push(`- 靶机：testbed grpc 启用 \`--tls\` 自签证书并仅提供 ALPN h2；录制代理以 \`--insecure-upstream\` 访问 https 上游。`);
    lines.push(`- 会话：\`${T.file}\`（${T.exchange_count} 个交换）；分析产物 \`${T.analysis}\`。`);
    lines.push(`- 协议协商：Chat 交换 #${T.chat_exchange.seq} \`${T.chat_exchange.path}\` 的 meta 为 \`${esc(JSON.stringify(T.chat_exchange.meta))}\`，证明代理上游协商为 HTTP/2.0 且 gRPC status=0。`);
    lines.push(`- 双向流帧：C→S ${T.chat_exchange.c2s_frames} 帧、S→C ${T.chat_exchange.s2c_frames} 帧；Studio 依据 schema 标记 \`rpc=${T.chat_exchange.rpc}\`、\`client_streaming=${T.chat_exchange.client_streaming}\`、\`server_streaming=${T.chat_exchange.server_streaming}\`。`);
    lines.push('');
  }
  if (results.llm.analysis) {
    const L = results.llm;
    lines.push('### 8.3 LLM / MCP 语义解析、差分与 PR Comment');
    lines.push('');
    lines.push(`- 会话：\`${L.recording.file}\`（${L.recording.bytes} B，${L.recording.scenario_output.length} 行场景输出）；场景：${esc(L.recording.scenario_output.join(' / '))}。`);
    lines.push(`- MCP 虚拟端点（${L.analysis.mcp_endpoints.length} 个）：${L.analysis.mcp_endpoints.map((e) => `\`${e.method} ${e.template}\``).join('、')}；MCP 生命周期边（${L.analysis.mcp_edges.length} 条）：${L.analysis.mcp_edges.map((e) => `\`${e.transform} → ${e.to}\``).join('、')}。`);
    lines.push(`- 语义差分（v1 vs v2，rounds=${L.diff.summary.rounds}）：regressions=${L.diff.summary.regressions}、tool_call_drifts=${L.diff.summary.tool_call_drifts}、finish_reason_changes=${L.diff.summary.finish_reason_changes}、token_inflations=${L.diff.summary.token_inflations}；分类集合 \`${L.diff.categories.join(', ')}\`。`);
    lines.push(`- 关键发现：\`${esc(L.diff.tool_drift.path)}\` ${esc(L.diff.tool_drift.a)} → ${esc(L.diff.tool_drift.b)}（${esc(L.diff.tool_drift.message)}）；\`${esc(L.diff.invalid_args.path)}\` ${esc(L.diff.invalid_args.message)}；\`${esc(L.diff.finish.path)}\` ${esc(L.diff.finish.a)} → ${esc(L.diff.finish.b)}；\`${esc(L.diff.tokens.path)}\` ${esc(L.diff.tokens.a)} → ${esc(L.diff.tokens.b)}（${esc(L.diff.tokens.message)}）；P95 \`${esc(L.diff.p95_tokens.path)}\` ${esc(L.diff.p95_tokens.a)} → ${esc(L.diff.p95_tokens.b)}。`);
    lines.push(`- PR Comment：\`${L.pr_comment.file}\`（${L.pr_comment.bytes} B，Markdown 摘要 + Top findings，含 Tool drift / Finish / Token 指标列）。`);
    if (L.studio_detail) {
      const C = L.studio_detail.chat;
      const A = L.studio_detail.anthropic;
      lines.push(`- Studio LLM detail API：OpenAI SSE 交换 #${C.exchange_seq} provider=${C.provider} model=${C.model} finish=${C.finish_reason} output_tokens=${C.output_tokens} events=${C.event_count} tool=${C.tool_calls.map((t) => `${t.name}(valid=${t.arguments_valid})`).join(',')}；Anthropic 交换 #${A.exchange_seq} provider=${A.provider} finish=${A.finish_reason} output_tokens=${A.output_tokens} thinking=${esc(A.thinking)} tool=${A.tool_calls.join(',')}。`);
    }
    lines.push('');
  }
  if (results.shadow.summary) {
    const SH = results.shadow;
    lines.push('### 8.4 Live Shadow Diff 异步镜像对比');
    lines.push('');
    lines.push(`- 场景：主流量发往 orders v1（primary），Shadow 异步镜像到 orders v2（candidate），开启 \`--mirror-writes\`；共发送 ${SH.requests_sent} 个请求（商品读取 + 创建订单 + 订单读取）。`);
    lines.push(`- 统计：forwarded=${SH.summary.requests_forwarded}、mirrored=${SH.summary.mirrored}、compared=${SH.summary.compared}、active_findings=${SH.summary.active_findings}、breaking=${SH.summary.breaking_findings}、noise_masked=${SH.summary.noise_masked}、mirror_errors=${SH.summary.mirror_errors}。`);
    lines.push(`- 活跃发现分类：\`${JSON.stringify(SH.findings_by_category)}\`；报告 \`${SH.report}\`（${SH.report_bytes} B）· \`${SH.json}\`（${SH.json_bytes} B）· 日志 \`${SH.log}\`。`);
    lines.push('');
    lines.push('| 类别 | 方法 | 路径 | 字段 | 消息 |');
    lines.push('| :--- | :--- | :--- | :--- | :--- |');
    for (const f of SH.sample_findings) {
      lines.push(`| ${esc(f.category)} | ${esc(f.method)} | \`${esc(f.path)}\` | \`${esc(f.field_path)}\` | ${esc(f.message)} |`);
    }
    lines.push('');
  }
  if (results.shadow_isolation.summary) {
    const SI = results.shadow_isolation;
    lines.push('### 8.5 Shadow 背压丢弃与 candidate 卡死隔离');
    lines.push('');
    lines.push(`- 场景：primary/candidate 为真实本地 HTTP 服务，candidate 每个响应延迟 ${SI.candidate_delay_ms}ms；Shadow 配置 \`--max-inflight ${SI.max_inflight} --max-queue ${SI.max_queue} --drop-policy ${SI.drop_policy}\`，发送 ${SI.sent} 个主链路请求（另有 ${SI.warmup_requests} 个预热请求）。`);
    lines.push(`- 统计：forwarded=${SI.summary.requests_forwarded}、mirrored=${SI.summary.mirrored}、compared=${SI.summary.compared}、dropped=${SI.summary.dropped}、mirror_errors=${SI.summary.mirror_errors}；所有主链路响应均为 primary 且状态 200。`);
    lines.push(`- 主链路延迟：直连 primary P50/P95/P99 = ${SI.baseline_latency.p50_ms.toFixed(3)}/${SI.baseline_latency.p95_ms.toFixed(3)}/${SI.baseline_latency.p99_ms.toFixed(3)}ms；经 Shadow P50/P95/P99 = ${SI.proxy_latency.p50_ms.toFixed(3)}/${SI.proxy_latency.p95_ms.toFixed(3)}/${SI.proxy_latency.p99_ms.toFixed(3)}ms；P99 增量 ${SI.p99_delta_ms >= 0 ? '+' : ''}${SI.p99_delta_ms.toFixed(3)}ms（<1ms 门禁=${SI.within_1ms}），最大 ${SI.proxy_latency.max_ms.toFixed(3)}ms（未出现 candidate 600ms 卡死传导）。`);
    lines.push(`- 报告：\`${SI.report}\` · \`${SI.json}\`。`);
    lines.push('');
  }
  lines.push('## 9. Studio 一键录制、多会话、HAR/.wt 导入、Mock 热应用与排障');
  lines.push('');
  if (results.workspace.file) {
    const WS = results.workspace;
    lines.push(`- 证据：\`${WS.file}\`（真实 \`wiretwin ui\` 进程 + HTTP API 调用，临时副本会话与 sidecar 位于 OS 临时目录）。`);
    lines.push(`- 会话列表：${WS.sessions_list.map((x) => `\`${x.name}\`${x.current ? '（当前）' : ''}`).join('、')}；切换 orders → ai 后交换数 ${WS.session_switch.ai_exchange_count}，再切回 ${WS.session_switch.back_orders}。`);
    lines.push(`- Mock 热应用：PUT \`/api/mocks\` 保存 \`${WS.mock.saved.mocks[0].method} ${WS.mock.saved.mocks[0].path}\` 到 \`${WS.mock.yaml_file}\`（${WS.mock.yaml_bytes} B）；内嵌回放立即命中，状态 ${WS.mock.replay_status}、\`X-Wiretwin-Mock: ${WS.mock.replay_header}\`、延迟 ${WS.mock.delay_ms_observed}ms、响应体 \`${esc(WS.mock.replay_body)}\`。`);
    lines.push(`- HAR 导入：multipart 上传 HAR 1.2 → 自动分析并打开会话 \`${WS.har_import.session_name}\`（\`${WS.har_import.session_path}\`，${WS.har_import.exchange_count} 个交换）。`);
    lines.push(`- 一键录制：POST \`/api/record/start\`（upstream=${WS.record.started.upstream}，listen=${WS.record.started.listen}）→ 通过录制代理请求后 stats.recorded=${WS.record.status_while_running.stats?.recorded} → POST \`/api/record/stop\` 自动打开 \`${WS.record.session_name}\`（${WS.record.exchange_count} 个交换）；录制中切换会话被拒绝（HTTP ${WS.record.switch_conflict_status}）。`);
    lines.push(`- 趋势 API：GET \`/api/trends?window=2\` → enabled=${WS.trends.enabled}、runs=${WS.trends.runs}、degraded=${WS.trends.check.degraded}、consecutive=${WS.trends.check.consecutive}/${WS.trends.check.window}（${esc(WS.trends.check.message)}）。`);
    lines.push(`- 编辑重放：POST \`/api/replay/send\` 原请求 live=${WS.replay_send.same.live_status}/findings=${WS.replay_send.same.findings}；将路径改为 \`${WS.replay_send.edited.path}\` 后 live=${WS.replay_send.edited.live_status}、findings=${WS.replay_send.edited.findings}（示例：${esc(WS.replay_send.edited.sample_finding?.category || '')} \`${esc(WS.replay_send.edited.sample_finding?.path || '')}\` ${esc(WS.replay_send.edited.sample_finding?.message || '')}），响应含 \`side_by_side\`。`);
    lines.push(`- 最小复现包：POST \`/api/export/repro\` 选中 ${WS.repro_bundle.selected_ids.length} 个请求并含因果闭包 → zip ${WS.repro_bundle.bytes} B，条目 ${WS.repro_bundle.entries.map((e) => `\`${e.name}\`(${e.size}B)`).join('、')}；manifest exchange_count=${WS.repro_bundle.manifest.exchange_count}、causal_edges=${WS.repro_bundle.manifest.causal_edges}。`);
    lines.push(`- .wt 上传：POST \`/api/import/wt\` multipart 上传并自动打开 \`${WS.import_wt.session_name}\`（${WS.import_wt.exchange_count} 个交换），切回 ${WS.import_wt.reopened_orders}；会话列表包含 ${WS.import_wt.final_sessions.map((x) => `\`${x}\``).join('、')}。Mock YAML 导出：GET \`/api/mocks/export\` → ${WS.mock.export_status}（${WS.mock.export_bytes} B）。`);
  } else {
    lines.push('- 未采集到工作台证据。');
  }
  lines.push('');
  if (results.transforms.sanitize) {
    const T = results.transforms;
    const SEC = results.security;
    lines.push('### 9.1 会话 slice / sanitize / merge 与安全/录制上限');
    lines.push('');
    lines.push(`- **slice**：\`slice orders.wt --endpoint '*pay*'\` → \`${T.slice.output}\`（${T.slice.exchanges} 个交换，${T.slice.causal_edges} 条因果边）；加 \`--with-causal\` → \`${T.slice_causal.output}\`（${T.slice_causal.exchanges} 个交换，${T.slice_causal.causal_edges} 条因果边）；\`merge orders.wt orders-slice.wt\` → \`${T.merge.output}\`（${T.merge.exchanges} 个交换）。`);
    lines.push(`- **sanitize**：\`${T.raw_session.file}\`（${T.raw_session.bytes} B，含合成 PII/密钥的未脱敏审计夹具，已由 .gitignore 排除不入库）→ \`${T.sanitize.output}\`；规则文件 \`${T.sanitize.rules}\`（regex=${T.sanitize.rules_counts.regex}、jsonpath=${T.sanitize.rules_counts.jsonpath}）+ \`--redact-leaks\`；审计报告 \`${T.sanitize.report}\`：before=${T.sanitize.before_total}（${esc(JSON.stringify(T.sanitize.before_by_type))}）→ after=${T.sanitize.after_total}（${esc(JSON.stringify(T.sanitize.after_by_type))}）；Studio 抽查确认自定义规则标记与原始收件人移除（\`${esc(JSON.stringify(T.sanitize.studio_inspect))}\`）。`);
    lines.push(`- **安全守卫**：非 loopback 监听无 token 被拒绝（record/ui 退出码 ${SEC.non_loopback_guard.record_exit}/${SEC.non_loopback_guard.ui_exit}，消息：\`${esc(SEC.non_loopback_guard.record_message)}\`）；录制代理启用 token 后未授权 health/proxy=${SEC.record_auth.no_token_health}/${SEC.record_auth.no_token_proxy}，Bearer/header 均 200，录制 ${SEC.record_auth.recorded} 个交换；Studio 未授权=${SEC.studio_auth.no_token_status}、Bearer/header/query=${SEC.studio_auth.bearer_status}/${SEC.studio_auth.header_status}/${SEC.studio_auth.query_status}、静态资源=${SEC.studio_auth.static_root_status}。`);
    lines.push(`- **录制上限**：\`--max-exchanges 2\` 连续 3 次请求状态 \`${SEC.record_limits.statuses.join(', ')}\`，响应头 \`X-Wiretwin-Limit: ${SEC.record_limits.limit_header}\`，health stats accepted=${SEC.record_limits.health_stats.accepted}、recorded=${SEC.record_limits.health_stats.recorded}、limit_hits=${SEC.record_limits.health_stats.limit_hits}；落库交换数 ${SEC.record_limits.recorded_exchanges}。`);
    lines.push(`- **趋势 CLI**：\`${results.trends.db}\` 记录真实报告 run：${results.trends.runs.map((r) => `#${r.id}(health=${r.health_score}, regressions=${r.regressions}, breaking=${r.breaking})`).join(' → ')}；\`baseline check --window 5\` 退出码 ${results.trends.check_window_5.exit_code}（${esc(results.trends.check_window_5.message)}），\`--window 2\` 退出码 ${results.trends.check_window_2.exit_code}（${esc(results.trends.check_window_2.message)}）；Studio 差分自动写入趋势库 ${results.trends.studio?.runs ?? 0} 条 run（latest health=${results.trends.studio?.latest?.health_score}, regressions=${results.trends.studio?.latest?.regressions}）。`);
    lines.push('- 说明：5 连降窗口的算法边界由 Go 单测 `TestCheckConsecutiveDegradation` 覆盖；正式 CLI 使用两份真实 diff 报告（健康自比对 + 真实回归）验证窗口 5 放行、窗口 2 告警。');
    lines.push('');
  }
  lines.push('## 10. Web Studio 最终验证');
  lines.push('');
  const U = results.ui;
  lines.push(`- 验证输出：\`${U.file}\`；控制台错误 **${U.console_errors.length}**，页面异常 **${U.page_errors.length}**，外部 origin **${U.external_origins.length}**。`);
  lines.push(`- 因果图谱节点数：${U.checks.graph_nodes}；端点目录行数：${U.checks.endpoint_rows}；差分活跃 Finding：${U.checks.diff.finding_count}；Studio 内嵌差分 summary：regressions=${U.studio_diff_summary.regressions}, breaking=${U.studio_diff_summary.breaking}, masked=${U.studio_diff_summary.noise_masked}, exit_code=${U.studio_diff_summary.exit_code}（\`${U.studio_diff_file}\`）。`);
  const N = U.checks.noise || {};
  lines.push(`- 噪声三态交互（路径 \`${N.path}\`）：初始活跃回归 ${N.before} → 点击“标记为噪声”（ignore 规则）后 ${N.after_ignore} → 显示被屏蔽并点击“取消噪声”（strong 规则，按钮变为“${N.after_strong?.button}”）→ 点击“恢复自动”（auto 规则移除）后回归数恢复 ${N.after_auto?.regressions}，最终规则数 ${N.after_auto?.final_rules?.length ?? '?'}（与初始一致）。`);
  lines.push(`- 响应式：900px 移动导航可见=${U.checks.responsive?.mobile_nav_visible}；390px 横向溢出检测=${JSON.stringify(U.checks.responsive?.phone_overflow)}。`);
  lines.push(`- 规则 YAML 导出入口：差分规则面板下载链接数=${U.checks.rules_export_link}；导出面板文件列表=${JSON.stringify(U.checks.export_files)}；Rules YAML 预览含 \`rules:\`=${String(U.checks.rules_export_preview || '').includes('rules:')}。`);
  const SU = U.checks.sessions || {};
  lines.push(`- 会话/录制/Mock 工作台 UI：会话行 ${SU.session_rows}、当前会话卡片 ${SU.current_card}、录制表单 ${SU.record_form}、HAR/.wt 拖拽区 ${SU.har_drop}、Mock 编辑器 ${SU.mock_editor}；从已录制请求预填 \`${SU.prefilled_path}\` → 保存后 API 规则数 ${SU.mocks_after_save}，内嵌回放热命中=${SU.hot_applied}，Mock YAML 下载=\`${esc(SU.mock_export_download || '')}\`；删除后规则清空；.wt 上传会话=${esc(SU.upload_wt?.session_name || '')}（${SU.upload_wt?.exchange_count} 个交换，accept 含 .wt）。`);
  const SW = U.checks.session_switch || {};
  lines.push(`- UI 会话切换：切换到 ai 会话=${SW.to_ai}，切回 orders=${SW.back_orders}。`);
  const GU = U.checks.grpc || {};
  lines.push(`- gRPC UI 面板：交换数 ${GU.exchange_items}，解码 RPC \`${GU.rpc}\`，请求/响应列 ${GU.json_columns}，WatchApprovals 逐帧解码 ${GU.watch_frames} 帧、server streaming 标记=${GU.streaming_badge}；Chat 双向流 badges=${esc((GU.bidi?.head || '').slice(0, 100))}、请求帧区块=${GU.bidi?.request_frame_labels}、解码帧卡片=${GU.bidi?.frame_cards}。`);
  const TR = U.checks.trends || {};
  lines.push(`- 趋势面板 UI：历史基线行数=${TR.rows}、Sparkline=${TR.sparkline}、verdict=\`${esc(TR.verdict)}\`。`);
  const TF = U.checks.traffic_filters || {};
  lines.push(`- 瀑布流组合筛选与复现包：初始行 ${TF.initial_rows}；SSE 筛选 ${TF.sse_rows}；4xx-5xx ${TF.status_rows}；关键词 ${TF.keyword_rows}；仅回归 ${TF.regression_rows}；多选导出按钮 \`${esc(TF.export_button)}\`、下载文件名 \`${esc(TF.download_name)}\`、含因果闭包默认=${TF.causal_default}。`);
  const IN = U.checks.inspector || {};
  lines.push(`- Inspector 排障：Copy-as-Code 覆盖 curl/fetch/python/pytest（\`${esc(IN.code?.curl || '')}\` …），复制按钮=\`${esc(IN.code?.copy_button || '')}\`；编辑重放将路径改为 ord_1002 后 Side-by-Side 面板=${IN.replay?.sbs_panes}、差异=${IN.replay?.findings}、结果头部=\`${esc(IN.replay?.head || '')}\`。`);
  const WS = U.checks.ws_stream || {};
  lines.push(`- WS 心跳折叠：默认折叠 bubbles=${WS.bubbles}，展开心跳后 bubbles=${WS.bubbles_with_heartbeats}、heartbeat badges=${WS.heartbeat_badges}，重新折叠恢复=${WS.bubbles_refolded}；开关文案=\`${esc(WS.heartbeat_toggle || '')}\`。`);
  const LLM = U.checks.llm || {};
  lines.push(`- LLM 语义分轨 UI：交换数=${LLM.exchange_items}；OpenAI 面板头=\`${esc((LLM.chat?.head || '').slice(0, 120))}\`、Tool Calls=${LLM.chat?.tool_cards}（${esc(LLM.chat?.tool_name || '')}，${esc(LLM.chat?.tool_badge || '')}）、思考链=\`${esc((LLM.chat?.thinking || '').slice(0, 80))}\`、正文=\`${esc((LLM.chat?.content || '').slice(0, 60))}\`；Anthropic 面板头=\`${esc((LLM.anthropic?.head || '').slice(0, 100))}\`、tools=${esc(JSON.stringify(LLM.anthropic?.tools || []))}。`);
  lines.push(`- 内嵌回放：running=${U.checks.embedded_replay?.running}；遥测请求总数=${U.checks.chaos?.telemetry_total}，混沌分屏布局与 RPS 图表均渲染。`);
  lines.push(`- 截图（${U.screenshots.length} 张，位于 \`docs/screenshots/\`）：${U.screenshots.map((s) => `\`${s}\``).join('、')}。`);
  lines.push('');
  lines.push('## 11. 复现命令');
  lines.push('');
  lines.push('```bash');
  lines.push('cd F:/WireTwin');
  lines.push('./bin/wiretwin.exe record --upstream http://127.0.0.1:<v1> --listen 127.0.0.1:<proxy> --out testbed/evidence/orders.wt --redact hmac --salt-file <tmp-salt> --name orders');
  lines.push('node testbed/scenarios/run_scenarios.mjs orders http://127.0.0.1:<proxy> v1');
  lines.push('./bin/wiretwin.exe analyze testbed/evidence/orders.wt --json --junit testbed/evidence/orders-analysis.xml --sarif testbed/evidence/orders-analysis.sarif');
  lines.push('./bin/wiretwin.exe diff testbed/evidence/orders.wt --target-a http://127.0.0.1:<v1> --target-b http://127.0.0.1:<v2> --report testbed/evidence/orders-diff.md --json --junit testbed/evidence/orders-diff.xml --sarif testbed/evidence/orders-diff.sarif --rounds 10');
  lines.push('./bin/wiretwin.exe export testbed/evidence/orders.wt --format openapi --out testbed/evidence/exports/orders');
  lines.push('./bin/wiretwin.exe export testbed/evidence/orders.wt --format rules --out testbed/evidence/exports/orders');
  lines.push('./bin/wiretwin.exe diff testbed/evidence/orders.wt --target-a http://127.0.0.1:<v1> --target-b http://127.0.0.1:<v1> --safe-only --allow-path \"POST /api/v1/orders\" --header \"X-Verify: 1\" --auth-hook \"echo Authorization: Bearer verify-token\" --before-round \"echo before\" --after-round \"echo after\" --report testbed/evidence/orders-auth-safe-diff.md --json');
  lines.push('./bin/wiretwin.exe replay testbed/evidence/orders.wt --listen 127.0.0.1:18082 --safe-only --header \"X-Demo: 1\" --auth-hook \"echo Authorization: Bearer verify-token\"');
  lines.push('./bin/wiretwin.exe record --upstream h2c://127.0.0.1:<grpc-v1> --listen 127.0.0.1:<proxy> --out testbed/evidence/grpc.wt --redact hmac --salt-file <tmp-salt> --name grpc');
  lines.push('node testbed/scenarios/run_scenarios.mjs grpc http://127.0.0.1:<proxy> v1');
  lines.push('./bin/wiretwin.exe analyze testbed/evidence/grpc.wt --proto testbed/cmd/testbed/approval.proto --json --junit testbed/evidence/grpc-analysis.xml --sarif testbed/evidence/grpc-analysis.sarif');
  lines.push('./bin/wiretwin.exe analyze testbed/evidence/grpc.wt --grpc-reflect http://127.0.0.1:<grpc-v1> --json');
  lines.push('./bin/wiretwin.exe diff testbed/evidence/grpc.wt --target-a http://127.0.0.1:<grpc-v1> --target-b http://127.0.0.1:<grpc-v2> --proto testbed/cmd/testbed/approval.proto --rounds 3 --report testbed/evidence/grpc-diff.md --json');
  lines.push('./bin/wiretwin.exe record --upstream https://127.0.0.1:<grpc-tls-v1> --insecure-upstream --listen 127.0.0.1:<proxy> --out testbed/evidence/grpc-tls.wt --redact hmac --salt-file <tmp-salt> --name grpc-tls');
  lines.push('node testbed/scenarios/run_scenarios.mjs grpc http://127.0.0.1:<proxy> v1');
  lines.push('./bin/wiretwin.exe record --upstream http://127.0.0.1:<llm-v1> --listen 127.0.0.1:<proxy> --out testbed/evidence/llm.wt --redact hmac --salt-file <tmp-salt> --name llm');
  lines.push('node testbed/scenarios/run_scenarios.mjs llm http://127.0.0.1:<proxy> v1');
  lines.push('./bin/wiretwin.exe analyze testbed/evidence/llm.wt --json');
  lines.push('./bin/wiretwin.exe diff testbed/evidence/llm.wt --target-a http://127.0.0.1:<llm-v1> --target-b http://127.0.0.1:<llm-v2> --rounds 3 --format pr-comment --report testbed/evidence/llm-pr-comment.md --json');
  lines.push('./bin/wiretwin.exe record --upstream http://127.0.0.1:<orders-v1> --listen 127.0.0.1:<proxy> --out testbed/evidence/orders-raw.wt --redact off --name orders-raw');
  lines.push('node testbed/scenarios/run_scenarios.mjs orders http://127.0.0.1:<proxy> v1');
  lines.push('./bin/wiretwin.exe sanitize testbed/evidence/orders-raw.wt --out testbed/evidence/orders-sanitized.wt --rules testbed/evidence/sanitize-rules.json --redact-leaks --report testbed/evidence/orders-sanitize-report.json --json');
  lines.push('./bin/wiretwin.exe slice testbed/evidence/orders.wt --out testbed/evidence/orders-slice.wt --endpoint "*pay*" --name orders-slice --force');
  lines.push('./bin/wiretwin.exe slice testbed/evidence/orders.wt --out testbed/evidence/orders-slice-causal.wt --endpoint "*pay*" --with-causal --name orders-slice-causal --force');
  lines.push('./bin/wiretwin.exe merge testbed/evidence/orders.wt testbed/evidence/orders-slice.wt --out testbed/evidence/orders-merge.wt --name orders-merge --force');
  lines.push('./bin/wiretwin.exe baseline record --db testbed/evidence/trend-history.wtdb --report testbed/evidence/orders-auth-safe-diff.json');
  lines.push('./bin/wiretwin.exe baseline record --db testbed/evidence/trend-history.wtdb --report testbed/evidence/orders-diff.json');
  lines.push('./bin/wiretwin.exe baseline check --db testbed/evidence/trend-history.wtdb --window 5 --json');
  lines.push('./bin/wiretwin.exe baseline check --db testbed/evidence/trend-history.wtdb --window 2 --json');
  lines.push('./bin/wiretwin.exe record --upstream http://127.0.0.1:<orders-v1> --listen 127.0.0.1:<proxy> --out <tmp.wt> --auth-token <token> --max-exchanges 2 --redact hmac --salt-file <tmp-salt>');
  lines.push('./bin/wiretwin.exe shadow --primary http://127.0.0.1:<orders-v1> --candidate http://127.0.0.1:<orders-v2> --listen 127.0.0.1:<shadow> --mirror-writes --report testbed/evidence/shadow-report.md --json testbed/evidence/shadow-report.json');
  lines.push('./bin/wiretwin.exe shadow --primary http://127.0.0.1:<primary> --candidate http://127.0.0.1:<slow-candidate> --listen 127.0.0.1:<shadow> --max-inflight 2 --max-queue 2 --drop-policy newest --report testbed/evidence/shadow-isolation-report.md --json testbed/evidence/shadow-isolation-report.json');
  lines.push('./bin/wiretwin.exe replay testbed/evidence/orders.wt --listen 127.0.0.1:18081 --seed 42 --mock-file <mocks.yaml>');
  lines.push('./bin/wiretwin.exe ui testbed/evidence/grpc.wt --listen 127.0.0.1:18090 --proto testbed/cmd/testbed/approval.proto');
  lines.push('./bin/wiretwin.exe ui testbed/evidence/llm.wt --listen 127.0.0.1:18092 --no-replay');
  lines.push('./bin/wiretwin.exe ui testbed/evidence/orders.wt --listen 127.0.0.1:18091 --mock-file <mocks.yaml> --trend-db testbed/evidence/trend-history.wtdb');
  lines.push('./bin/loadgen.exe -url http://127.0.0.1:18081/api/v1/orders/ord_1001 -concurrency 32 -duration 5s -warmup 500ms -json');
  lines.push('node testbed/verify.mjs   # 重新生成全部正式证据、报告与 UI 截图');
  lines.push('```');
  lines.push('');
  lines.push('## 12. 正式证据文件索引');
  lines.push('');
  lines.push('- 会话：`orders.wt`、`ai.wt`、`collab.wt`、`grpc.wt`、`grpc-tls.wt`、`llm.wt`、`noise-self.wt`、`orders-sanitized.wt`、`orders-slice.wt`、`orders-slice-causal.wt`、`orders-merge.wt`（salt 仅在 OS 临时目录，不入库；`orders-raw.wt` 为未脱敏合成泄露夹具，由 verify 生成但不入库）');
  lines.push('- 分析：`*-analysis.json`、`*-analysis.xml`、`*-analysis.sarif`、`grpc-analysis-reflect.json`、`llm-analysis.json`、`noise-self-analysis.json`');
  lines.push('- 差分：`*-diff.json`、`*-diff.md`、`*-diff.xml`、`*-diff.sarif`、`*-self-diff.*`、`noise-self-diff.*`、`llm-pr-comment.md`、`llm-diff.json`');
  lines.push('- 导出：`exports/<service>/openapi.yaml`、`test_wiretwin_contract.py`、`requirements.txt`、`wiretwin_load_test.js`、`.wiretwin-rules.yaml`、`repro-bundle.zip`');
  lines.push('- 增强能力：`orders-auth-safe-diff.json`、`orders-auth-safe-diff.md`、`orders-replay-safe.json`、`transforms-security.json`、`orders-sanitize-report.json`、`sanitize-rules.json`、`trend-history.wtdb`');
  lines.push('- gRPC / TLS / LLM / Shadow / Studio 工作台：`grpc-diff.*`、`grpc-tls.*`、`grpc-tls-analysis.json`、`grpc-scenario.log`、`grpc-tls-scenario.log`、`llm-scenario.log`、`shadow-report.*`、`shadow-isolation-report.*`、`logs/shadow.log`、`studio-workspace.json`');
  lines.push('- 测试日志：`*-pytest.txt`、`*-k6-check.txt`、`logs/*`');
  lines.push('- 回放：`orders-replay-crud.json`、`orders-replay-load.json`、`orders-replay-strict.json`、`ai-chaos-trace.json`、`ai-chaos-telemetry.json`、`ai-chaos-hotupdate.json`');
  lines.push('- Studio/UI：`orders-studio-diff.json`、`ui-verification.json`、`docs/screenshots/01..26-*.png`（含 `18-sessions.png`、`19-grpc.png`、`20-grpc-stream.png`、`21-inspector-code.png`、`22-inspector-replay.png`、`23-collab-heartbeats.png`、`24-grpc-bidi.png`、`25-llm-panel.png`、`26-llm-anthropic.png`）');
  lines.push('');
  lines.push('> 所有数据均由 `testbed/verify.mjs` 当次真实运行采集；未使用模拟 UI 数据或硬编码测试结果。');
  lines.push('');
  const out = path.join(ROOT, 'testbed', 'verification_report.md');
  fs.writeFileSync(out, lines.join('\n'));
  log(`wrote ${rel(out)}`);
}

// ---------------- Main ----------------
let exitCode = 0;
try {
  for (const b of [BIN, TESTBED_BIN, LOADGEN_BIN]) {
    if (!fs.existsSync(b)) throw new Error(`missing binary ${b}; build with go build first`);
  }
  const ver = runSync('version', BIN, ['version'], { expect: 0 });
  const pyVer = spawnSync('python', ['--version'], { encoding: 'utf8', windowsHide: true });
  results.environment = {
    os: `${os.platform()} ${os.release()} (${os.arch()})`,
    node: process.version,
    python: ((pyVer.stdout || '') + (pyVer.stderr || '')).trim(),
    version: (ver.stdout || '').trim(),
  };
  log(`environment: ${JSON.stringify(results.environment)}`);

  // Remove old tmp-* evidence debris if any.
  for (const f of fs.readdirSync(EVIDENCE)) {
    if (f.startsWith('tmp-') || f === 'tmp.salt') {
      try { fs.unlinkSync(path.join(EVIDENCE, f)); } catch {}
    }
  }

  for (const s of ['orders', 'ai', 'collab']) await recordService(s);
  for (const s of ['orders', 'ai', 'collab']) analyzeService(s);
  for (const s of ['orders', 'ai', 'collab']) await diffService(s);
  await selfCompare();
  for (const s of ['orders', 'ai', 'collab']) await exportAndTest(s);
  await advancedChecks();
  await grpcChecks();
  await llmChecks();
  await transformAndSecurityChecks();
  await shadowChecks();
  await shadowIsolationChecks();
  await workspaceChecks();
  await replayChecks();
  await chaosChecks();
  await uiChecks();
  await sleep(300);
  cleanupSidecars();
  results.finished_at = new Date().toISOString();
  fs.writeFileSync(path.join(EVIDENCE, 'verification-summary.json'), JSON.stringify(results, null, 2));
  try { fs.unlinkSync(path.join(EVIDENCE, 'verification-failure.json')); } catch {}
  generateReport();
  log('ALL VERIFICATION CHECKS PASSED');
} catch (err) {
  exitCode = 1;
  console.error(`[verify] FAILED: ${err.stack || err.message}`);
  try {
    fs.writeFileSync(path.join(EVIDENCE, 'verification-failure.json'), JSON.stringify({ error: err.message, stack: err.stack, partial: results }, null, 2));
  } catch {}
} finally {
  for (const p of [...procs]) {
    try { p.kill(); } catch {}
  }
  await sleep(250);
  for (const p of [...procs]) {
    try { spawnSync('taskkill', ['/PID', String(p.pid), '/T', '/F'], { windowsHide: true }); } catch {}
  }
  try { fs.rmSync(WORK, { recursive: true, force: true }); } catch {}
}
process.exit(exitCode);
