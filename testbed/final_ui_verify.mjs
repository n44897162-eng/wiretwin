#!/usr/bin/env node
// Final Web Studio verification + deterministic screenshot capture against formal evidence sessions.
// Usage: node testbed/final_ui_verify.mjs --orders <url> --ai <url> --collab <url> --shots <dir> --out <json>
import { chromium } from 'playwright-core';
import fs from 'node:fs';
import path from 'node:path';

const args = {};
for (let i = 2; i < process.argv.length; i++) {
  const a = process.argv[i];
  if (a.startsWith('--')) {
    const k = a.slice(2);
    args[k] = process.argv[i + 1];
    i++;
  }
}
const ordersBase = (args.orders || '').replace(/\/+$/, '');
const aiBase = (args.ai || '').replace(/\/+$/, '');
const collabBase = (args.collab || '').replace(/\/+$/, '');
const grpcBase = (args.grpc || '').replace(/\/+$/, '');
const llmBase = (args.llm || '').replace(/\/+$/, '');
const shotsDir = args.shots || 'docs/screenshots';
const outFile = args.out || 'testbed/evidence/ui-verification.json';
if (!ordersBase || !aiBase || !collabBase || !grpcBase || !llmBase) {
  console.error('usage: final_ui_verify.mjs --orders <url> --ai <url> --collab <url> --grpc <url> --llm <url> --shots <dir> --out <json>');
  process.exit(2);
}
fs.mkdirSync(shotsDir, { recursive: true });
fs.mkdirSync(path.dirname(outFile), { recursive: true });

const exe = fs.existsSync('C:/Program Files/Google/Chrome/Application/chrome.exe')
  ? 'C:/Program Files/Google/Chrome/Application/chrome.exe'
  : 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe';
const allowedOrigins = new Set([new URL(ordersBase).origin, new URL(aiBase).origin, new URL(collabBase).origin, new URL(grpcBase).origin, new URL(llmBase).origin]);
const report = {
  generated_at: new Date().toISOString(),
  bases: { orders: ordersBase, ai: aiBase, collab: collabBase, grpc: grpcBase, llm: llmBase },
  screenshots: [],
  console_errors: [],
  page_errors: [],
  origins: [],
  external_origins: [],
  checks: {},
  failures: [],
};
const failures = [];
let stage = 'boot';
const mark = (s) => { stage = s; };
const check = (cond, msg) => {
  if (!cond) failures.push(msg);
  return !!cond;
};
const shot = async (page, name) => {
  const p = path.join(shotsDir, name);
  await page.screenshot({ path: p });
  report.screenshots.push(name);
};
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
async function getJSON(url, opts) {
  const res = await fetch(url, opts);
  const text = await res.text();
  let json = null;
  try { json = JSON.parse(text); } catch {}
  return { status: res.status, json, text };
}
async function waitRule(base, predicate, label, timeout = 6000) {
  const t0 = Date.now();
  let last = null;
  while (Date.now() - t0 < timeout) {
    const r = await getJSON(base + '/api/rules');
    last = r.json?.rules || [];
    if (predicate(last)) return last;
    await sleep(120);
  }
  throw new Error(`timeout waiting for rule ${label}: ${JSON.stringify(last)}`);
}

const browser = await chromium.launch({ executablePath: exe, headless: true, args: ['--disable-gpu'] });
const ctx = await browser.newContext({ viewport: { width: 1600, height: 1000 }, deviceScaleFactor: 1 });
ctx.setDefaultTimeout(10000);
function track(page, label) {
  page.on('console', (m) => {
    if (m.type() === 'error') report.console_errors.push(`${label}@${stage}: ${m.text()}`);
  });
  page.on('pageerror', (e) => report.page_errors.push(`${label}@${stage}: ${e.message}`));
  page.on('request', (r) => {
    try {
      const u = new URL(r.url());
      if (u.protocol === 'http:' || u.protocol === 'https:') {
        if (!allowedOrigins.has(u.origin)) report.external_origins.push(u.origin);
      }
    } catch {}
  });
}

try {
  // ---------------- Orders Studio: all 12 desktop/mobile screenshots + interactions ----------------
  const page = await ctx.newPage();
  track(page, 'orders');
  await page.goto(ordersBase, { waitUntil: 'networkidle' });
  await page.waitForSelector('.kpi-card', { timeout: 20000 });
  await page.waitForTimeout(700);
  const kpis = await page.locator('.kpi-card').allTextContents();
  report.checks.orders_kpi_cards = kpis.length;
  check(kpis.length >= 4, `expected >=4 KPI cards, got ${kpis.length}`);
  mark('trends');
  await page.waitForSelector('.trend-panel', { timeout: 15000 });
  await page.waitForTimeout(500);
  const trendText = ((await page.locator('.trend-panel').textContent().catch(() => '')) || '').trim();
  const trendRows = await page.locator('.trend-table tbody tr').count();
  const trendSpark = await page.locator('.trend-spark svg').count();
  const trendVerdict = ((await page.locator('.trend-verdict').textContent().catch(() => '')) || '').trim();
  report.checks.trends = { rows: trendRows, sparkline: trendSpark, verdict: trendVerdict, text_sample: trendText.slice(0, 220) };
  check(trendText.includes('历史基线'), `trend panel missing baseline history text: ${trendText.slice(0, 120)}`);
  check(trendRows >= 1, `trend panel expected >=1 run row, got ${trendRows}`);
  check(trendSpark > 0, 'trend panel sparkline not rendered');
  await shot(page, '01-overview.png');

  // Endpoints
  mark('endpoints');
  await page.locator('.rail-btn[aria-label="端点目录"]').click();
  await page.waitForTimeout(600);
  await page.screenshot({ path: path.join(shotsDir, '02-endpoints.png') });
  report.screenshots.push('02-endpoints.png');
  const endpointRows = await page.locator('.endpoint-row, .endpoint-table tbody tr, .endpoint-item').count();
  report.checks.endpoint_rows = endpointRows;
  check(endpointRows > 0, 'endpoints view rendered no rows');

  // Traffic waterfall
  mark('traffic');
  await page.locator('.rail-btn[aria-label="瀑布流与流"]').click();
  await page.waitForTimeout(700);
  await page.screenshot({ path: path.join(shotsDir, '04-traffic.png') });
  report.screenshots.push('04-traffic.png');
  const exchangeItems = await page.locator('.exchange-item').count();
  report.checks.traffic_exchange_items = exchangeItems;
  check(exchangeItems >= 10, `expected >=10 exchanges in orders traffic, got ${exchangeItems}`);

  // Waterfall combined filters + multi-select repro export
  mark('traffic-filters');
  const initialRows = await page.locator('.wf-row').count();
  const protoSel = page.locator('.wf-filters select[aria-label="协议筛选"]');
  await protoSel.selectOption('sse');
  await page.waitForTimeout(300);
  const sseRows = await page.locator('.wf-row').count();
  check(sseRows === 0, `SSE filter on orders expected 0 rows, got ${sseRows}`);
  await page.locator('.wf-filters button', { hasText: '重置筛选' }).click();
  await page.waitForTimeout(300);
  const statusSel = page.locator('.wf-filters select[aria-label="状态码筛选"]');
  await statusSel.selectOption('4xx5xx');
  await page.waitForTimeout(300);
  const statusRows = await page.locator('.wf-row').count();
  check(statusRows >= 1 && statusRows < initialRows, `4xx-5xx filter unexpected rows: ${statusRows}/${initialRows}`);
  await page.locator('.wf-filters button', { hasText: '重置筛选' }).click();
  await page.waitForTimeout(250);
  const kwInput = page.locator('.wf-filters input[aria-label="正文关键词"]');
  await kwInput.fill('prod_tail');
  await page.waitForTimeout(350);
  const kwRows = await page.locator('.wf-row').count();
  check(kwRows >= 1 && kwRows < initialRows, `keyword filter unexpected rows: ${kwRows}/${initialRows}`);
  await page.locator('.wf-filters button', { hasText: '重置筛选' }).click();
  await page.waitForTimeout(250);
  const regFilter = page.locator('.wf-filters label', { hasText: '仅回归' }).locator('input');
  await regFilter.check();
  await page.waitForTimeout(350);
  const regRows = await page.locator('.wf-row').count();
  check(regRows >= 1 && regRows < initialRows, `regression filter unexpected rows: ${regRows}/${initialRows}`);
  await page.locator('.wf-filters button', { hasText: '重置筛选' }).click();
  await page.waitForTimeout(250);
  await page.locator('.wf-row .wf-check').nth(0).check();
  await page.locator('.wf-row .wf-check').nth(1).check();
  await page.waitForTimeout(200);
  const exportReproBtn = page.locator('.view-head-actions button', { hasText: '导出复现包' });
  const exportReproText = ((await exportReproBtn.textContent().catch(() => '')) || '').trim();
  check(exportReproText.includes('(2)'), `multi-select export button expected (2), got ${exportReproText}`);
  const causalChecked = await page.locator('.view-head-actions label input').isChecked();
  check(causalChecked, 'causal closure checkbox should be checked by default');
  const reproDlPromise = page.waitForEvent('download', { timeout: 10000 });
  await exportReproBtn.click();
  const reproDl = await reproDlPromise;
  const reproDlName = reproDl.suggestedFilename();
  check(reproDlName.includes('wiretwin-repro') && reproDlName.endsWith('.zip'), `unexpected repro download filename: ${reproDlName}`);
  await reproDl.cancel().catch(() => {});
  await page.locator('.wf-row .wf-check').nth(0).uncheck();
  await page.locator('.wf-row .wf-check').nth(1).uncheck();
  await page.waitForTimeout(200);
  report.checks.traffic_filters = { initial_rows: initialRows, sse_rows: sseRows, status_rows: statusRows, keyword_rows: kwRows, regression_rows: regRows, export_button: exportReproText, causal_default: causalChecked, download_name: reproDlName };

  // Inspector: Copy-as-Code + edited replay side-by-side diff
  mark('inspector-code');
  const orderGetItem = page.locator('.exchange-item', { hasText: '/api/v1/orders/{id_1}' }).first();
  check((await orderGetItem.count()) > 0, 'orders GET exchange item missing in sidebar');
  if ((await orderGetItem.count()) > 0) await orderGetItem.click();
  await page.waitForTimeout(500);
  const insp = page.locator('.inspector');
  await insp.locator('.insp-tabs button', { hasText: '代码' }).click();
  await page.waitForSelector('.code-snippets', { timeout: 5000 });
  const curlSnippet = ((await page.locator('.code-snippet').textContent().catch(() => '')) || '').trim();
  check(curlSnippet.includes('curl -X GET'), `curl snippet unexpected: ${curlSnippet.slice(0, 80)}`);
  await page.locator('.code-tabs .chip', { hasText: 'fetch' }).click();
  await page.waitForTimeout(200);
  const fetchSnippet = ((await page.locator('.code-snippet').textContent().catch(() => '')) || '').trim();
  check(fetchSnippet.includes('await fetch('), 'fetch snippet missing await fetch');
  await page.locator('.code-tabs .chip', { hasText: 'python' }).click();
  await page.waitForTimeout(200);
  const pySnippet = ((await page.locator('.code-snippet').textContent().catch(() => '')) || '').trim();
  check(pySnippet.includes('import requests'), 'python snippet missing import requests');
  await page.locator('.code-tabs .chip', { hasText: 'pytest' }).click();
  await page.waitForTimeout(200);
  const pytestSnippet = ((await page.locator('.code-snippet').textContent().catch(() => '')) || '').trim();
  check(pytestSnippet.includes('def test_'), 'pytest snippet missing test function');
  const copyCodeBtn = ((await page.locator('.code-toolbar button', { hasText: '复制代码' }).textContent().catch(() => '')) || '').trim();
  check(copyCodeBtn.includes('复制代码'), 'copy-as-code button missing');
  await shot(page, '21-inspector-code.png');

  mark('inspector-replay');
  await insp.locator('.insp-tabs button', { hasText: '编辑重放' }).click();
  await page.waitForSelector('.replay-editor', { timeout: 5000 });
  const replayPathInput = page.locator('.replay-editor .form-field.grow input');
  await replayPathInput.fill('/api/v1/orders/ord_1002');
  await page.locator('.replay-editor-actions button', { hasText: '发送并对比' }).click();
  await page.waitForSelector('.replay-result', { timeout: 15000 });
  await page.waitForTimeout(400);
  const replayHeadText = ((await page.locator('.replay-result-head').textContent().catch(() => '')) || '').trim();
  const replaySbsPanes = await page.locator('.replay-sbs-pane').count();
  const replayFindingCards = await page.locator('.replay-finding').count();
  report.checks.inspector = { code: { curl: curlSnippet.slice(0, 80), fetch: fetchSnippet.slice(0, 60), python: pySnippet.slice(0, 60), pytest: pytestSnippet.slice(0, 80), copy_button: copyCodeBtn }, replay: { head: replayHeadText, sbs_panes: replaySbsPanes, findings: replayFindingCards } };
  check(replaySbsPanes === 2, `replay side-by-side panes expected 2, got ${replaySbsPanes}`);
  check(replayFindingCards > 0, 'edited replay expected at least one diff finding');
  check(replayHeadText.includes('200'), `replay result status text unexpected: ${replayHeadText}`);
  await page.locator('.replay-result').scrollIntoViewIfNeeded();
  await page.waitForTimeout(250);
  await shot(page, '22-inspector-replay.png');
  // Switch back to a clean selection/tab for later views
  await insp.locator('.insp-tabs button', { hasText: '概览' }).click().catch(() => {});

  // Graph
  mark('graph');
  await page.locator('.rail-btn[aria-label="因果图谱"]').click();
  await page.waitForTimeout(900);
  await shot(page, '03-graph.png');
  const nodeCount = await page.locator('.graph-node').count();
  report.checks.graph_nodes = nodeCount;
  check(nodeCount > 0, 'graph rendered no nodes');
  await page.locator('.graph-node').first().click();
  await page.waitForTimeout(350);
  const selectedNodes = await page.locator('.graph-node.selected').count();
  report.checks.graph_selected_nodes = selectedNodes;
  check(selectedNodes > 0, 'graph node click did not select a node');
  await page.locator('.graph-edge').first().click({ force: true });
  await page.waitForTimeout(350);
  const edgeCardCount = await page.locator('.edge-card').count();
  const edgeCardMap = await page.locator('.edge-card-map').textContent().catch(() => '');
  report.checks.graph_edge_card = { count: edgeCardCount, mapping: (edgeCardMap || '').trim() };
  check(edgeCardCount > 0 && (edgeCardMap || '').trim().length > 0, 'graph edge mapping card not shown');
  await shot(page, '03-graph-edge.png');
  mark('graph-causal');
  await page.locator('.seg-control button', { hasText: '因果 DAG' }).click();
  await page.waitForTimeout(550);
  await shot(page, '03-graph-causal.png');

  // Diff studio
  mark('diff');
  await page.locator('.rail-btn[aria-label="语义差分"]').click();
  await page.waitForTimeout(900);
  await shot(page, '05-diff.png');
  const compareHeader = ((await page.locator('.compare-panel .panel-sub').textContent().catch(() => '')) || '').trim();
  const findingCount = await page.locator('.finding-card').count();
  const regBefore = Number((await page.locator('.dstat-bad b').first().textContent()) || '0');
  report.checks.diff = { compare_header: compareHeader, finding_count: findingCount, regressions_before: regBefore };
  check(findingCount > 0, 'diff view shows no findings');
  check(regBefore > 0, `diff view expected active regressions, got ${regBefore}`);
  const firstPath = ((await page.locator('.finding-card .finding-path').first().textContent()) || '').trim();
  report.checks.diff.first_path = firstPath;
  check(firstPath.length > 0, 'first finding has no path');
  await shot(page, '05-diff-findings.png');

  const rulesBefore = (await getJSON(ordersBase + '/api/rules')).json?.rules || [];
  const findCardIndex = async (p) => page.locator('.finding-card').evaluateAll((els, wanted) => els.findIndex((e) => (e.querySelector('.finding-path')?.textContent || '').trim() === wanted), p);
  const cardFor = async (p) => {
    const idx = await findCardIndex(p);
    if (idx < 0) throw new Error(`finding card for path ${p} not found`);
    return page.locator('.finding-card').nth(idx);
  };
  // 1) ignore
  mark('noise-ignore');
  let card = await cardFor(firstPath);
  await card.locator('.noise-toggle').click();
  const rulesIgnore = await waitRule(ordersBase, (rs) => rs.some((r) => r.path.toLowerCase() === firstPath.toLowerCase() && r.action === 'ignore'), 'ignore');
  await page.waitForTimeout(800);
  const regAfterIgnore = Number((await page.locator('.dstat-bad b').first().textContent()) || '0');
  const toast1 = ((await page.locator('.toast').textContent().catch(() => '')) || '').trim();
  report.checks.noise = { path: firstPath, before: regBefore, after_ignore: regAfterIgnore, toast: toast1, rules_ignore: rulesIgnore };
  check(regAfterIgnore < regBefore, `ignore rule did not reduce active regressions (${regBefore} -> ${regAfterIgnore})`);

  // 2) strong: show masked, click "取消噪声"
  mark('noise-strong');
  await page.locator('.pill-noise').click();
  await page.waitForTimeout(350);
  card = await cardFor(firstPath);
  const ignoreBtnLabel = ((await card.locator('.noise-toggle').textContent()) || '').trim();
  check(ignoreBtnLabel.includes('取消噪声'), `masked card button should say 取消噪声, got ${ignoreBtnLabel}`);
  await card.locator('.noise-toggle').click();
  const rulesStrong = await waitRule(ordersBase, (rs) => rs.some((r) => r.path.toLowerCase() === firstPath.toLowerCase() && r.action === 'strong'), 'strong');
  await page.waitForTimeout(800);
  card = await cardFor(firstPath);
  const strongBtnLabel = ((await card.locator('.noise-toggle').textContent()) || '').trim();
  report.checks.noise.after_strong = { button: strongBtnLabel, rules: rulesStrong };
  check(strongBtnLabel.includes('恢复自动'), `strong-rule card button should say 恢复自动, got ${strongBtnLabel}`);

  // 3) auto: remove rule, regression count restored, rules list empty again
  mark('noise-auto');
  await card.locator('.noise-toggle').click();
  const rulesAuto = await waitRule(ordersBase, (rs) => !rs.some((r) => r.path.toLowerCase() === firstPath.toLowerCase()), 'auto');
  await page.waitForTimeout(800);
  const regRestored = Number((await page.locator('.dstat-bad b').first().textContent()) || '0');
  const rulesFinal = (await getJSON(ordersBase + '/api/rules')).json?.rules || [];
  report.checks.noise.after_auto = { regressions: regRestored, rules: rulesAuto, final_rules: rulesFinal, rules_before_count: rulesBefore.length };
  check(regRestored === regBefore, `auto rollback did not restore regressions (${regBefore} -> ${regRestored})`);
  check(rulesFinal.length === rulesBefore.length, `rules not restored to original count: ${JSON.stringify(rulesFinal)}`);
  await page.locator('.pill-noise').click().catch(() => {});
  await page.waitForTimeout(250);

  // Unified view
  mark('unified');
  await page.locator('.view-head-actions .seg-control button', { hasText: 'Unified' }).click();
  await page.waitForTimeout(350);
  await shot(page, '05-diff-unified.png');
  await page.locator('.view-head-actions .seg-control button', { hasText: 'Side-by-Side' }).click();
  await page.waitForTimeout(250);

  const rulesExportLinks = await page.locator('.diff-rules-row button', { hasText: '导出 .wiretwin-rules.yaml' }).count();
  report.checks.rules_export_link = rulesExportLinks;
  check(rulesExportLinks === 1, `expected one .wiretwin-rules.yaml export button, got ${rulesExportLinks}`);

  // Export modal: switch through all formats and verify generated files
  mark('export');
  await page.locator('.topbar-actions .icon-btn[title="导出契约"]').click();
  await page.waitForSelector('.export-file', { timeout: 15000 });
  await page.waitForTimeout(300);
  const exportFiles = [...await page.locator('.export-file-name').allTextContents()];
  await page.locator('.export-format', { hasText: 'pytest' }).click();
  await page.waitForFunction(() => [...document.querySelectorAll('.export-file-name')].some((e) => (e.textContent || '').includes('test_wiretwin_contract.py')), null, { timeout: 15000 });
  await page.waitForTimeout(250);
  for (const t of await page.locator('.export-file-name').allTextContents()) if (!exportFiles.includes(t)) exportFiles.push(t);
  await page.locator('.export-format', { hasText: 'k6' }).click();
  await page.waitForFunction(() => [...document.querySelectorAll('.export-file-name')].some((e) => (e.textContent || '').includes('wiretwin_load_test.js')), null, { timeout: 15000 });
  await page.waitForTimeout(250);
  for (const t of await page.locator('.export-file-name').allTextContents()) if (!exportFiles.includes(t)) exportFiles.push(t);
  await page.locator('.export-format', { hasText: 'Rules YAML' }).click();
  await page.waitForFunction(() => [...document.querySelectorAll('.export-file-name')].some((e) => (e.textContent || '').includes('.wiretwin-rules.yaml')), null, { timeout: 15000 });
  await page.waitForTimeout(250);
  for (const t of await page.locator('.export-file-name').allTextContents()) if (!exportFiles.includes(t)) exportFiles.push(t);
  const rulesPreview = (await page.locator('.export-code').textContent().catch(() => '')) || '';
  report.checks.rules_export_preview = rulesPreview.slice(0, 200);
  check(rulesPreview.includes('rules:'), 'rules YAML export preview missing rules key');
  report.checks.export_files = exportFiles;
  check(exportFiles.length >= 4, `expected >=4 export formats, got ${JSON.stringify(exportFiles)}`);
  await shot(page, '07-export.png');
  await page.keyboard.press('Escape');
  await page.waitForTimeout(250);
  check((await page.locator('.modal').count()) === 0, 'export modal did not close on Escape');

  // Command palette
  mark('palette');
  await page.keyboard.press('Control+k');
  await page.waitForTimeout(300);
  const paletteVisible = await page.locator('.palette').count();
  report.checks.palette_visible = paletteVisible;
  check(paletteVisible > 0, 'command palette did not open');
  await page.keyboard.type('主题');
  await page.waitForTimeout(250);
  await shot(page, '08-palette.png');
  await page.keyboard.press('Escape');
  await page.waitForTimeout(250);
  check((await page.locator('.palette').count()) === 0, 'command palette did not close on Escape');

  // Theme toggle -> light overview
  mark('theme');
  await page.locator('.topbar-actions .icon-btn[title="切换主题"]').click();
  await page.waitForTimeout(450);
  await page.locator('.rail-btn[aria-label="会话总览"]').click();
  await page.waitForTimeout(450);
  await shot(page, '09-overview-light.png');
  const themeAttr = await page.evaluate(() => document.documentElement.getAttribute('data-theme') || document.body.getAttribute('data-theme') || '');
  report.checks.theme_light_attr = themeAttr;
  check(themeAttr === 'light', `expected light theme attr, got ${themeAttr}`);
  await page.locator('.topbar-actions .icon-btn[title="切换主题"]').click();
  await page.waitForTimeout(350);

  // Chaos telemetry with embedded replay traffic
  mark('chaos');
  const sessInfo = (await getJSON(ordersBase + '/api/session')).json || {};
  report.checks.embedded_replay = { running: sessInfo.replay_running, url: sessInfo.replay_url };
  if (sessInfo.replay_running && sessInfo.replay_url) {
    const target = sessInfo.replay_url.replace(/\/+$/, '') + '/api/v1/orders/ord_1001';
    for (let i = 0; i < 24; i++) {
      try { await fetch(target); } catch {}
    }
    await sleep(450);
  }
  await page.locator('.rail-btn[aria-label="混沌与遥测"]').click();
  await page.waitForTimeout(1300);
  const chaosLayout = await page.locator('.chaos-layout').count();
  const rpsChart = await page.locator('.rps-chart').count();
  const telemetryEnv = (await getJSON(ordersBase + '/api/telemetry')).json || {};
  const telemetry = telemetryEnv.snapshot || {};
  report.checks.chaos = { layout: chaosLayout, rps_chart: rpsChart, telemetry_total: telemetry.total, active_requests: telemetry.active_requests, replay_running: telemetryEnv.running };
  check(chaosLayout > 0 && rpsChart > 0, 'chaos split layout / telemetry chart not rendered');
  await shot(page, '06-chaos.png');

  // Sessions / recording / HAR / Mock workspace
  mark('sessions');
  await page.locator('.rail-btn[aria-label="会话、录制与 Mock"]').click();
  await page.waitForSelector('.sessions-view', { timeout: 10000 });
  await page.waitForTimeout(600);
  const sessionRows = await page.locator('.session-row').count();
  const currentCard = await page.locator('.session-current-card').count();
  const recordForm = await page.locator('.record-form').count();
  const harDrop = await page.locator('.har-drop').count();
  const mockEditor = await page.locator('.mock-editor').count();
  check(sessionRows >= 1, `sessions view expected >=1 session row, got ${sessionRows}`);
  check(currentCard > 0, 'sessions view missing current session card');
  check(recordForm > 0, 'sessions view missing record form');
  check(harDrop > 0, 'sessions view missing HAR drop zone');
  check(mockEditor > 0, 'sessions view missing mock editor');
  await page.locator('.mock-prefill button', { hasText: '从请求载入模板' }).click();
  await page.waitForTimeout(500);
  const mockPath = await page.locator('.mock-editor .form-field.grow:not(.checkbox-field) input').inputValue();
  check(mockPath.length > 0, 'mock prefill did not populate path');
  await page.locator('.mock-editor-actions button', { hasText: '保存并热应用' }).click();
  await page.waitForFunction((wanted) => [...document.querySelectorAll('.mock-row')].some((e) => (e.textContent || '').includes(wanted)), mockPath, { timeout: 10000 });
  await page.waitForTimeout(600);
  const savedMocks = (await getJSON(ordersBase + '/api/mocks')).json?.mocks || [];
  check(savedMocks.some((m) => m.path === mockPath), `saved mock not returned by API: ${JSON.stringify(savedMocks)}`);
  const uiReplay = (await getJSON(ordersBase + '/api/replay')).json || {};
  let mockHotApplied = false;
  if (uiReplay.url) {
    const reqPath = mockPath.replace(/\{[^}]+\}/g, 'ui-mock-check');
    const rr = await fetch(uiReplay.url + reqPath, { signal: AbortSignal.timeout(5000) });
    mockHotApplied = rr.headers.get('x-wiretwin-mock') !== null;
    await rr.text();
  }
  check(mockHotApplied, 'saved mock template was not hot-applied to embedded replay');
  mark('sessions-export');
  const mockExportBtn = page.locator('.mock-panel .view-head-actions button', { hasText: '导出 YAML' });
  check((await mockExportBtn.count()) > 0, 'mock YAML export button missing');
  const mockDlPromise = page.waitForEvent('download', { timeout: 10000 });
  await mockExportBtn.click();
  const mockDl = await mockDlPromise;
  const mockDlName = mockDl.suggestedFilename();
  check(/^\.?wiretwin-mocks\.yaml$/.test(mockDlName) || mockDlName.includes('wiretwin-mocks.yaml'), `unexpected mock export filename: ${mockDlName}`);
  await mockDl.cancel().catch(() => {});
  report.checks.sessions = {
    session_rows: sessionRows, current_card: currentCard, record_form: recordForm, har_drop: harDrop,
    mock_editor: mockEditor, prefilled_path: mockPath, mocks_after_save: savedMocks.length, hot_applied: mockHotApplied,
    mock_export_download: mockDlName,
  };
  await page.evaluate(() => { const el = document.querySelector('.main-scroll'); if (el) el.scrollTo(0, 0); });
  await page.waitForTimeout(300);
  await shot(page, '18-sessions.png');
  await page.locator('.mock-row').first().locator('button', { hasText: '删除' }).click();
  await page.waitForFunction(() => document.querySelectorAll('.mock-row').length === 0, null, { timeout: 10000 });
  const afterDeleteMocks = (await getJSON(ordersBase + '/api/mocks')).json?.mocks || [];
  check(afterDeleteMocks.length === 0, `mock delete did not clean up: ${JSON.stringify(afterDeleteMocks)}`);
  mark('sessions-upload');
  const uploadInput = page.locator('.har-drop input[type="file"]');
  const acceptAttr = (await uploadInput.getAttribute('accept')) || '';
  check(acceptAttr.includes('.wt'), `upload input accept missing .wt: ${acceptAttr}`);
  if (args['wt-upload'] && fs.existsSync(args['wt-upload'])) {
    await uploadInput.setInputFiles(args['wt-upload']);
    await page.waitForFunction(() => (document.querySelector('.session-current-name')?.textContent || '').includes('orders-slice'), null, { timeout: 15000 });
    await page.waitForTimeout(500);
    const uploadInfo = (await getJSON(ordersBase + '/api/session')).json || {};
    const uploadExCount = (await getJSON(ordersBase + '/api/exchanges?limit=20')).json?.items?.length || 0;
    report.checks.sessions.upload_wt = { accept: acceptAttr, session_name: uploadInfo.session?.name, exchange_count: uploadExCount };
    check(String(uploadInfo.session?.name || '').includes('orders-slice'), `UI .wt upload did not open session: ${JSON.stringify(uploadInfo.session)}`);
    check(uploadExCount === 2, `UI .wt upload expected 2 exchanges, got ${uploadExCount}`);
    const backRow = page.locator('.session-row', { hasText: 'orders.wt' }).first();
    await backRow.locator('button', { hasText: '打开' }).click();
    await page.waitForFunction(() => (document.querySelector('.session-current-name')?.textContent || '').includes('orders'), null, { timeout: 15000 });
    await page.waitForTimeout(500);
  }
  await page.locator('.rail-btn[aria-label="会话总览"]').click();
  await page.waitForTimeout(500);

  // Responsive
  mark('responsive');
  await page.locator('.rail-btn[aria-label="会话总览"]').click();
  await page.waitForTimeout(400);
  await page.setViewportSize({ width: 1280, height: 860 });
  await page.waitForTimeout(500);
  await page.locator('.topbar-actions .icon-btn[title="切换右侧检查器"]').click();
  await page.waitForTimeout(350);
  await shot(page, '10-medium-1280.png');
  await page.setViewportSize({ width: 900, height: 860 });
  await page.waitForTimeout(500);
  const mobileNavVisible = await page.locator('.mobile-nav').isVisible();
  await shot(page, '11-mobile-900.png');
  await page.setViewportSize({ width: 390, height: 844 });
  await page.waitForTimeout(500);
  await shot(page, '12-phone-390.png');
  const overflow = await page.evaluate(() => ({ sw: document.documentElement.scrollWidth, iw: window.innerWidth, bodySw: document.body.scrollWidth }));
  report.checks.responsive = { mobile_nav_visible: mobileNavVisible, phone_overflow: overflow };
  check(mobileNavVisible, 'mobile nav not visible at 900px');
  check(overflow.sw <= overflow.iw + 1, `phone horizontal overflow: ${JSON.stringify(overflow)}`);
  mark('session-switch');
  await page.setViewportSize({ width: 1600, height: 1000 });
  await page.waitForTimeout(400);
  await page.locator('.rail-btn[aria-label="会话、录制与 Mock"]').click();
  await page.waitForSelector('.sessions-view', { timeout: 10000 });
  await page.waitForTimeout(500);
  const aiRow = page.locator('.session-row', { hasText: 'ai.wt' }).first();
  check((await aiRow.count()) > 0, 'ai.wt not listed in sessions view');
  if ((await aiRow.count()) > 0) {
    await aiRow.locator('button', { hasText: '打开' }).click();
    await page.waitForFunction(() => (document.querySelector('.session-current-name')?.textContent || '').includes('ai'), null, { timeout: 15000 });
    await page.waitForTimeout(600);
    const aiInfo = (await getJSON(ordersBase + '/api/session')).json || {};
    check(String(aiInfo.session?.name || '').includes('ai'), `session switch to ai failed: ${JSON.stringify(aiInfo.session)}`);
    const ordersRow = page.locator('.session-row', { hasText: 'orders.wt' }).first();
    await ordersRow.locator('button', { hasText: '打开' }).click();
    await page.waitForFunction(() => (document.querySelector('.session-current-name')?.textContent || '').includes('orders'), null, { timeout: 15000 });
    await page.waitForTimeout(600);
    const backInfo = (await getJSON(ordersBase + '/api/session')).json || {};
    check(String(backInfo.session?.name || '').includes('orders'), `session switch back failed: ${JSON.stringify(backInfo.session)}`);
    report.checks.session_switch = { to_ai: aiInfo.session?.name, back_orders: backInfo.session?.name };
  }
  await page.close();

  // ---------------- AI SSE stream player screenshots ----------------
  mark('ai');
  const aiPage = await ctx.newPage();
  track(aiPage, 'ai');
  await aiPage.goto(aiBase, { waitUntil: 'networkidle' });
  await aiPage.waitForSelector('.kpi-card', { timeout: 20000 });
  await aiPage.waitForTimeout(500);
  await aiPage.locator('.rail-btn[aria-label="瀑布流与流"]').click();
  await aiPage.waitForTimeout(600);
  await aiPage.locator('.exchange-item').first().click();
  await aiPage.waitForTimeout(800);
  await aiPage.locator('.stream-panel').scrollIntoViewIfNeeded();
  await aiPage.waitForTimeout(350);
  await aiPage.waitForSelector('.llm-panel', { timeout: 10000 });
  await shot(aiPage, '13-ai-sse-player.png');
  const aiLlmHead = ((await aiPage.locator('.llm-head').textContent().catch(() => '')) || '').trim();
  const aiLlmMetrics = ((await aiPage.locator('.llm-metrics').textContent().catch(() => '')) || '').trim();
  const aiLlmContent = ((await aiPage.locator('.llm-content').textContent().catch(() => '')) || '').trim();
  const aiEvents = await aiPage.locator('.sse-event').count();
  const aiPlayBtn = aiPage.locator('.player-controls .icon-btn.primary');
  await aiPlayBtn.click();
  await aiPage.waitForTimeout(350);
  const aiPlayingLabel = (await aiPlayBtn.getAttribute('aria-label').catch(() => '')) || '';
  await aiPlayBtn.click().catch(() => {});
  report.checks.ai_stream = { llm_head: aiLlmHead, llm_metrics: aiLlmMetrics.slice(0, 200), content: aiLlmContent, sse_events: aiEvents, play_label: aiPlayingLabel };
  check(aiLlmHead.includes('LLM 语义分轨') && aiLlmHead.includes('openai'), `AI LLM semantic head unexpected: ${aiLlmHead}`);
  check(aiLlmContent.length > 0, 'AI LLM semantic panel rendered no content');
  check(aiLlmMetrics.includes('输入 Token') && aiLlmMetrics.includes('输出 Token') && aiLlmMetrics.includes('SSE 事件'), `AI LLM metrics missing token/event fields: ${aiLlmMetrics.slice(0, 120)}`);
  check(aiPlayingLabel === '暂停', `AI player play button did not toggle to 暂停, got ${aiPlayingLabel}`);
  await aiPage.locator('.stream-tabs button', { hasText: '原始帧视图' }).click();
  await aiPage.waitForTimeout(300);
  await shot(aiPage, '14-ai-raw-frames.png');
  await aiPage.locator('.exchange-item').nth(2).click();
  await aiPage.waitForTimeout(650);
  await aiPage.locator('.stream-tabs button', { hasText: 'UTF-8 字节边界 Hex' }).click();
  await aiPage.waitForTimeout(350);
  await aiPage.locator('.hex-panel').scrollIntoViewIfNeeded();
  await aiPage.waitForTimeout(200);
  const aiHexBytes = await aiPage.locator('.hex-byte').count();
  report.checks.ai_stream.hex_bytes = aiHexBytes;
  check(aiHexBytes > 0, 'AI hex view rendered no bytes');
  await shot(aiPage, '15-ai-hex.png');
  await aiPage.close();

  // ---------------- Collab WebSocket stream player screenshots ----------------
  mark('collab');
  const wsPage = await ctx.newPage();
  track(wsPage, 'collab');
  await wsPage.goto(collabBase, { waitUntil: 'networkidle' });
  await wsPage.waitForSelector('.kpi-card', { timeout: 20000 });
  await wsPage.waitForTimeout(500);
  await wsPage.locator('.rail-btn[aria-label="瀑布流与流"]').click();
  await wsPage.waitForTimeout(600);
  await wsPage.locator('.exchange-item').first().click();
  await wsPage.waitForTimeout(850);
  await wsPage.locator('.stream-panel').scrollIntoViewIfNeeded();
  await wsPage.waitForTimeout(350);
  const wsBubbles = await wsPage.locator('.ws-bubble').count();
  const hbToggle = wsPage.locator('.heartbeat-toggle');
  const hbToggleCount = await hbToggle.count();
  const hbToggleText = ((await hbToggle.textContent().catch(() => '')) || '').trim();
  report.checks.ws_stream = { bubbles: wsBubbles, heartbeat_toggle: hbToggleText, heartbeat_toggle_visible: hbToggleCount };
  check(wsBubbles > 0, 'WS player rendered no message bubbles');
  check(hbToggleCount > 0, 'WS heartbeat fold toggle missing');
  let wsExpanded = wsBubbles;
  let wsHeartbeatBadges = 0;
  if (hbToggleCount > 0) {
    check(await hbToggle.locator('input').isChecked(), 'WS heartbeat toggle should default to folded');
    await hbToggle.locator('input').uncheck();
    await wsPage.waitForTimeout(400);
    wsExpanded = await wsPage.locator('.ws-bubble').count();
    wsHeartbeatBadges = await wsPage.locator('.ws-bubble .badge', { hasText: '心跳' }).count();
    check(wsExpanded > wsBubbles, `expanding WS heartbeats did not add bubbles (${wsBubbles} -> ${wsExpanded})`);
    check(wsHeartbeatBadges >= 1, `expanded WS bubbles missing heartbeat badges: ${wsHeartbeatBadges}`);
    report.checks.ws_stream.bubbles_with_heartbeats = wsExpanded;
    report.checks.ws_stream.heartbeat_badges = wsHeartbeatBadges;
    await shot(wsPage, '23-collab-heartbeats.png');
    await hbToggle.locator('input').check();
    await wsPage.waitForTimeout(350);
    const wsRefolded = await wsPage.locator('.ws-bubble').count();
    report.checks.ws_stream.bubbles_refolded = wsRefolded;
    check(wsRefolded === wsBubbles, `refolding WS heartbeats did not restore bubbles (${wsRefolded} vs ${wsBubbles})`);
  }
  await shot(wsPage, '16-collab-ws-player.png');
  let binaryBubble = wsPage.locator('.ws-bubble').filter({ hasText: 'binary' }).first();
  if ((await binaryBubble.count()) === 0) {
    binaryBubble = wsPage.locator('.ws-bubble').nth(6);
  }
  await binaryBubble.click();
  await wsPage.waitForTimeout(350);
  await wsPage.locator('.stream-tabs button', { hasText: 'UTF-8 字节边界 Hex' }).click();
  await wsPage.waitForTimeout(350);
  const wsHexBytes = await wsPage.locator('.hex-byte').count();
  report.checks.ws_stream.hex_bytes = wsHexBytes;
  check(wsHexBytes > 0, 'WS hex view rendered no bytes');
  await shot(wsPage, '17-collab-ws-hex.png');
  await wsPage.close();

  // ---------------- gRPC Protobuf semantic panel ----------------
  mark('grpc');
  const grpcPage = await ctx.newPage();
  track(grpcPage, 'grpc');
  await grpcPage.goto(grpcBase, { waitUntil: 'networkidle' });
  await grpcPage.waitForSelector('.kpi-card', { timeout: 20000 });
  await grpcPage.waitForTimeout(500);
  await grpcPage.locator('.rail-btn[aria-label="瀑布流与流"]').click();
  await grpcPage.waitForTimeout(650);
  const grpcItems = await grpcPage.locator('.exchange-item').count();
  report.checks.grpc = { exchange_items: grpcItems };
  check(grpcItems >= 7, `expected >=7 gRPC exchanges, got ${grpcItems}`);
  await grpcPage.locator('.exchange-item').first().click();
  await grpcPage.waitForSelector('.grpc-panel', { timeout: 10000 });
  await grpcPage.waitForTimeout(600);
  const grpcText = ((await grpcPage.locator('.grpc-panel').textContent().catch(() => '')) || '').trim();
  const grpcRpc = ((await grpcPage.locator('.grpc-rpc').textContent().catch(() => '')) || '').trim();
  const grpcJsonBlocks = await grpcPage.locator('.grpc-column').count();
  report.checks.grpc.rpc = grpcRpc;
  report.checks.grpc.json_columns = grpcJsonBlocks;
  report.checks.grpc.decoded_sample = grpcText.slice(0, 220);
  check(grpcText.includes('gRPC Protobuf') && grpcRpc.length > 0, `gRPC panel not decoded: ${grpcText.slice(0, 120)}`);
  check(grpcText.includes('apr_1001') || grpcText.includes('PENDING'), 'gRPC decoded message content missing expected fields');
  check(grpcJsonBlocks >= 2, `expected request/response columns, got ${grpcJsonBlocks}`);
  await shot(grpcPage, '19-grpc.png');
  let watchItem = grpcPage.locator('.exchange-item', { hasText: 'WatchApprovals' }).first();
  if ((await watchItem.count()) === 0) watchItem = grpcPage.locator('.exchange-item').last();
  await watchItem.click();
  await grpcPage.waitForTimeout(900);
  const grpcFrames = await grpcPage.locator('.grpc-frame').count();
  const streamingBadge = await grpcPage.locator('.grpc-head .badge', { hasText: 'server streaming' }).count();
  report.checks.grpc.watch_frames = grpcFrames;
  report.checks.grpc.streaming_badge = streamingBadge;
  check(grpcFrames >= 2, `expected >=2 decoded frames for WatchApprovals, got ${grpcFrames}`);
  check(streamingBadge > 0, 'server streaming badge missing in gRPC panel');
  await shot(grpcPage, '20-grpc-stream.png');

  mark('grpc-bidi');
  const chatItem = grpcPage.locator('.exchange-item', { hasText: 'Chat' }).first();
  check((await chatItem.count()) > 0, 'Chat bidi gRPC exchange missing from sidebar');
  if ((await chatItem.count()) > 0) {
    await chatItem.click();
    await grpcPage.waitForTimeout(800);
    await grpcPage.waitForSelector('.grpc-panel', { timeout: 10000 });
    const bidiHead = ((await grpcPage.locator('.grpc-head').textContent().catch(() => '')) || '').trim();
    const bidiReqFrames = await grpcPage.locator('.grpc-frames .section-label', { hasText: '请求帧' }).count();
    const bidiFrameCards = await grpcPage.locator('.grpc-frame').count();
    report.checks.grpc.bidi = { head: bidiHead, request_frame_labels: bidiReqFrames, frame_cards: bidiFrameCards };
    check(bidiHead.includes('client streaming') && bidiHead.includes('server streaming'), `Chat bidi badges missing: ${bidiHead}`);
    check(bidiReqFrames > 0, 'Chat bidi request frames section missing');
    check(bidiFrameCards >= 6, `Chat bidi expected >=6 decoded frames, got ${bidiFrameCards}`);
    await shot(grpcPage, '24-grpc-bidi.png');
  }
  await grpcPage.close();

  // ---------------- LLM semantic tracks (tool calls / reasoning / metrics) ----------------
  mark('llm');
  const llmPage = await ctx.newPage();
  track(llmPage, 'llm');
  await llmPage.goto(llmBase, { waitUntil: 'networkidle' });
  await llmPage.waitForSelector('.kpi-card', { timeout: 20000 });
  await llmPage.waitForTimeout(500);
  await llmPage.locator('.rail-btn[aria-label="瀑布流与流"]').click();
  await llmPage.waitForTimeout(650);
  const llmItems = await llmPage.locator('.exchange-item').count();
  check(llmItems >= 7, `expected >=7 LLM/MCP exchanges, got ${llmItems}`);
  const llmChatItem = llmPage.locator('.exchange-item', { hasText: '/v1/chat/completions' }).first();
  check((await llmChatItem.count()) > 0, 'LLM chat exchange missing');
  if ((await llmChatItem.count()) > 0) {
    await llmChatItem.click();
    await llmPage.waitForSelector('.llm-panel', { timeout: 10000 });
    await llmPage.waitForTimeout(500);
    const chatHead = ((await llmPage.locator('.llm-head').textContent().catch(() => '')) || '').trim();
    const chatMetrics = ((await llmPage.locator('.llm-metrics').textContent().catch(() => '')) || '').trim();
    const chatThinking = ((await llmPage.locator('.llm-thinking').textContent().catch(() => '')) || '').trim();
    const chatContent = ((await llmPage.locator('.llm-content').textContent().catch(() => '')) || '').trim();
    const toolCards = await llmPage.locator('.tool-call-card').count();
    const toolName = ((await llmPage.locator('.tool-call-name').first().textContent().catch(() => '')) || '').trim();
    const toolBadge = ((await llmPage.locator('.tool-call-card .badge').first().textContent().catch(() => '')) || '').trim();
    report.checks.llm = {
      exchange_items: llmItems,
      chat: { head: chatHead, metrics: chatMetrics.slice(0, 220), thinking: chatThinking.slice(0, 160), content: chatContent, tool_cards: toolCards, tool_name: toolName, tool_badge: toolBadge },
    };
    check(chatHead.includes('LLM 语义分轨') && chatHead.includes('gpt-4o-mini') && chatHead.includes('openai') && chatHead.includes('finish: tool_calls'), `LLM chat head unexpected: ${chatHead}`);
    check(chatMetrics.includes('输入 Token') && chatMetrics.includes('输出 Token') && chatMetrics.includes('SSE 事件'), 'LLM chat metrics missing token/event fields');
    check(chatThinking.includes('The user asks about weather'), `LLM chat thinking missing: ${chatThinking.slice(0, 100)}`);
    check(chatContent.includes('I will check the weather'), `LLM chat content missing: ${chatContent.slice(0, 100)}`);
    check(toolCards >= 1 && toolName === 'get_weather', `LLM chat tool call unexpected: cards=${toolCards} name=${toolName}`);
    check(toolBadge.includes('args valid JSON'), `LLM chat tool args badge unexpected: ${toolBadge}`);
    await llmPage.locator('.llm-panel').scrollIntoViewIfNeeded();
    await llmPage.waitForTimeout(250);
    await shot(llmPage, '25-llm-panel.png');
  }
  const llmAnthItem = llmPage.locator('.exchange-item', { hasText: '/v1/messages' }).first();
  check((await llmAnthItem.count()) > 0, 'Anthropic LLM exchange missing');
  if ((await llmAnthItem.count()) > 0) {
    await llmAnthItem.click();
    await llmPage.waitForSelector('.llm-panel', { timeout: 10000 });
    await llmPage.waitForTimeout(600);
    const anthHead = ((await llmPage.locator('.llm-head').textContent().catch(() => '')) || '').trim();
    const anthThinking = ((await llmPage.locator('.llm-thinking').textContent().catch(() => '')) || '').trim();
    const anthTools = await llmPage.locator('.tool-call-name').allTextContents();
    report.checks.llm.anthropic = { head: anthHead, thinking: anthThinking.slice(0, 160), tools: anthTools };
    check(anthHead.includes('anthropic') && anthHead.includes('finish: end_turn'), `LLM anthropic head unexpected: ${anthHead}`);
    check(anthThinking.includes('Plan the answer'), `LLM anthropic thinking missing: ${anthThinking.slice(0, 100)}`);
    check(anthTools.some((t) => t.includes('get_weather')), `LLM anthropic tool call missing: ${JSON.stringify(anthTools)}`);
    await llmPage.locator('.llm-panel').scrollIntoViewIfNeeded();
    await llmPage.waitForTimeout(250);
    await shot(llmPage, '26-llm-anthropic.png');
  }
  await llmPage.close();

  report.origins = [...new Set(report.external_origins)];
  check(report.console_errors.length === 0, `console errors: ${report.console_errors.join('; ')}`);
  check(report.page_errors.length === 0, `page errors: ${report.page_errors.join('; ')}`);
  check(report.external_origins.length === 0, `external origins observed: ${JSON.stringify([...new Set(report.external_origins)])}`);
} catch (err) {
  failures.push(`exception: ${err.message}`);
  report.console_errors.push(`exception: ${err.stack || err.message}`);
} finally {
  report.failures = failures;
  report.ok = failures.length === 0;
  fs.writeFileSync(outFile, JSON.stringify(report, null, 2));
  await browser.close().catch(() => {});
}
console.log(JSON.stringify({ ok: report.ok, screenshots: report.screenshots.length, failures: report.failures, console_errors: report.console_errors.length, external_origins: [...new Set(report.external_origins)] }));
process.exit(report.ok ? 0 : 1);
