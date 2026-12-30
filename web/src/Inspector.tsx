import { useEffect, useMemo, useState } from 'react';
import { apiPost } from './api';
import { Badge, CopyButton, EmptyState, ErrorPanel, JsonCode, MethodBadge, Skeleton, StatusBadge } from './components';
import { JsonCompareTree } from './JsonCompare';
import { IconClose, IconEndpoints, IconGraph, IconTraffic } from './icons';
import type { GraphSelection } from './views/GraphView';
import type { DiffFinding, EndpointInfo, ExchangeDetail, ExchangeItem, NoiseRule, ReplaySendResponse, SessionInfo } from './types';
import { badgeTone, compactValue, fmtBytes, fmtClock, fmtDateTime, fmtMs, isObject, prettyValue, protocolTone } from './util';
import { t } from './i18n';

interface Props {
  sessionInfo: SessionInfo | null;
  graphSelection: GraphSelection | null;
  finding: DiffFinding | null;
  selectedExchange: ExchangeItem | null;
  exchangeDetail: ExchangeDetail | null;
  exchangeLoading: boolean;
  exchangeError: string | null;
  selectedEndpoint: EndpointInfo | null;
  rules: NoiseRule[];
  onRetryExchange: () => void;
  onToggleNoise: (path: string, action: 'ignore' | 'strong' | 'auto') => Promise<void>;
  onClose: () => void;
  onOpenTraffic: () => void;
  onOpenGraph: () => void;
}

type ExTab = 'overview' | 'request' | 'response' | 'frames' | 'code' | 'replay';

export function Inspector(props: Props) {
  const { sessionInfo, graphSelection, finding, selectedExchange, exchangeDetail, exchangeLoading, exchangeError, selectedEndpoint, rules, onRetryExchange, onToggleNoise, onClose, onOpenTraffic, onOpenGraph } = props;
  const [tab, setTab] = useState<ExTab>('overview');
  const [pendingNoise, setPendingNoise] = useState(false);
  const [hideHeartbeat, setHideHeartbeat] = useState(true);

  useEffect(() => {
    setTab('overview');
  }, [selectedExchange?.id]);

  const title = graphSelection ? (graphSelection.kind === 'node' ? t("图谱节点") : t("字段映射")) : finding ? t("语义差异") : selectedExchange ? t("交换详情") : selectedEndpoint ? t("端点属性") : t("会话属性");

  return (
    <aside className="inspector">
      <div className="inspector-head">
        <div>
          <div className="eyebrow">INSPECTOR</div>
          <div className="inspector-title">{title}</div>
        </div>
        <button className="icon-btn inspector-close" onClick={onClose} aria-label={t("关闭检查器")}><IconClose size={16} /></button>
      </div>
      <div className="inspector-body">
        {graphSelection ? (
          <GraphInspector sel={graphSelection} onOpenGraph={onOpenGraph} />
        ) : finding ? (
          <FindingInspector finding={finding} rules={rules} pending={pendingNoise} onToggleNoise={async (path, action) => { setPendingNoise(true); try { await onToggleNoise(path, action); } finally { setPendingNoise(false); } }} />
        ) : selectedExchange ? (
          <>
            <div className="inspector-exchange-head">
              <div className="insp-method-row">
                <MethodBadge method={selectedExchange.method} />
                <span className="mono insp-path">{selectedExchange.path}</span>
              </div>
              <div className="insp-badges">
                <StatusBadge status={selectedExchange.status} error={selectedExchange.error} />
                <Badge tone={protocolTone(selectedExchange.protocol)}>{selectedExchange.protocol.toUpperCase()}</Badge>
                <Badge tone="info">#{selectedExchange.seq}</Badge>
              </div>
              <button className="btn btn-sm" onClick={onOpenTraffic}><IconTraffic size={14} /> {t(" 在瀑布流中查看")}</button>
            </div>
            <div className="insp-tabs">
              <button className={tab === 'overview' ? 'active' : ''} onClick={() => setTab('overview')}>{t("概览")}</button>
              <button className={tab === 'request' ? 'active' : ''} onClick={() => setTab('request')}>{t("请求")}</button>
              <button className={tab === 'response' ? 'active' : ''} onClick={() => setTab('response')}>{t("响应")}</button>
              <button className={tab === 'frames' ? 'active' : ''} onClick={() => setTab('frames')}>{t("分帧 ")}{exchangeDetail ? `(${exchangeDetail.frames.length})` : ''}</button>
              <button className={tab === 'code' ? 'active' : ''} onClick={() => setTab('code')}>{t("代码")}</button>
              <button className={tab === 'replay' ? 'active' : ''} onClick={() => setTab('replay')}>{t("编辑重放")}</button>
            </div>
            {exchangeLoading ? (
              <div className="insp-skeleton"><Skeleton height={60} radius={10} /><Skeleton height={160} radius={10} /><Skeleton height={90} radius={10} /></div>
            ) : exchangeError ? (
              <ErrorPanel message={exchangeError} onRetry={onRetryExchange} />
            ) : exchangeDetail ? (
              <>
                {tab === 'overview' && <ExchangeOverview detail={exchangeDetail} />}
                {tab === 'request' && <BodySection title={t("请求体")} body={exchangeDetail.request_body} headers={exchangeDetail.exchange.request_headers} contentType={exchangeDetail.exchange.request_content_type} />}
                {tab === 'response' && <BodySection title={t("响应体")} body={exchangeDetail.response_body} headers={exchangeDetail.exchange.response_headers} contentType={exchangeDetail.exchange.response_content_type} trailers={exchangeDetail.exchange.trailers} />}
                {tab === 'frames' && <FramesSection detail={exchangeDetail} hideHeartbeat={hideHeartbeat} onToggleHeartbeat={setHideHeartbeat} />}
                {tab === 'code' && <CodeSnippets detail={exchangeDetail} />}
                {tab === 'replay' && <ReplayEditor detail={exchangeDetail} />}
              </>
            ) : (
              <div className="muted small">{t("暂无详情数据")}</div>
            )}
          </>
        ) : selectedEndpoint ? (
          <EndpointInspector endpoint={selectedEndpoint} rules={rules} />
        ) : sessionInfo ? (
          <SessionInspector info={sessionInfo} />
        ) : (
          <EmptyState title={t("未选择对象")} description={t("点击端点、交换、图谱节点或差异字段查看属性。")} />
        )}
      </div>
    </aside>
  );
}

function ExchangeOverview({ detail }: { detail: ExchangeDetail }) {
  const ex = detail.exchange;
  const durationMs = ex.duration_ms ?? ex.duration_ns / 1e6;
  const ttftMs = ex.ttft_ms ?? ex.ttft_ns / 1e6;
  return (
    <div className="insp-section">
      <div className="detail-grid">
        <div><span>URL</span><b className="mono small break">{ex.url || ex.path}</b></div>
        <div><span>{t("模板")}</span><b className="mono small">{ex.template || '—'}</b></div>
        <div><span>{t("总耗时")}</span><b>{fmtMs(durationMs)}</b></div>
        <div><span>TTFT</span><b>{fmtMs(ttftMs)}</b></div>
        <div><span>{t("开始时间")}</span><b>{fmtDateTime(ex.started_at_ns / 1e6)}</b></div>
        <div><span>{t("请求大小")}</span><b>{fmtBytes(ex.request_body_size)}</b></div>
        <div><span>{t("响应大小")}</span><b>{fmtBytes(ex.response_body_size)}</b></div>
        <div><span>{t("分帧数")}</span><b>{ex.frame_count}</b></div>
      </div>
      {ex.error && <div className="inline-error">{t("错误：")}{ex.error}</div>}
      {detail.llm?.detected && (
        <div className="insp-llm-summary">
          <div className="section-label">{t("LLM 语义摘要")}</div>
          <div className="detail-grid">
            <div><span>Provider / Model</span><b className="mono small">{detail.llm.provider} / {detail.llm.model || '—'}</b></div>
            <div><span>Finish</span><b className="mono small">{detail.llm.finish_reason || '—'}</b></div>
            <div><span>TTFT / TPOT</span><b className="mono small">{detail.llm.ttft_ms !== undefined ? fmtMs(detail.llm.ttft_ms) : '—'} / {detail.llm.tpot_ms !== undefined ? `${detail.llm.tpot_ms.toFixed(2)} ms/tok` : '—'}</b></div>
            <div><span>Tokens (in/out/total)</span><b className="mono small">{detail.llm.usage.input_tokens}/{detail.llm.usage.output_tokens}/{detail.llm.usage.total_tokens}</b></div>
            <div><span>Tool Calls</span><b className="mono small">{detail.llm.tool_calls?.length || 0}</b></div>
            <div><span>{t("SSE 事件")}</span><b className="mono small">{detail.llm.event_count}</b></div>
          </div>
        </div>
      )}
      <div className="section-label">{t("请求头")}</div>
      <HeaderList headers={ex.request_headers} />
      <div className="section-label">{t("响应头")}</div>
      <HeaderList headers={ex.response_headers} />
      {ex.meta && Object.keys(ex.meta).length > 0 && (
        <>
          <div className="section-label">{t("元数据")}</div>
          <JsonCode text={prettyValue(ex.meta)} />
        </>
      )}
    </div>
  );
}

function HeaderList({ headers }: { headers?: Record<string, string[]> }) {
  const entries = headers ? Object.entries(headers) : [];
  if (entries.length === 0) return <div className="muted small">{t("（无）")}</div>;
  return (
    <div className="header-list">
      {entries.map(([k, vals]) => (
        <div className="header-row" key={k}>
          <span className="mono header-key">{k}</span>
          <span className="mono header-val break">{(vals || []).join(', ')}</span>
        </div>
      ))}
    </div>
  );
}

function BodySection({ title, body, headers, contentType, trailers }: { title: string; body: { kind: string; text?: string; size: number; magic?: string; truncated?: boolean; sha256?: string }; headers?: Record<string, string[]>; contentType?: string; trailers?: Record<string, string[]> }) {
  return (
    <div className="insp-section">
      <div className="body-meta">
        <Badge tone="info">{body.kind}</Badge>
        <span className="mono muted">{fmtBytes(body.size)}</span>
        {contentType && <span className="mono muted small">{contentType}</span>}
        {body.magic && <Badge tone="warn">{body.magic}</Badge>}
        {body.truncated && <Badge tone="warn">{t("已截断")}</Badge>}
      </div>
      {body.text ? (
        body.kind === 'json' ? <JsonCode text={body.text} /> : <pre className="raw-pre mono">{body.text}</pre>
      ) : (
        <div className="muted small">（{body.kind === 'empty' ? t("空请求/响应体") : t("二进制内容，Hex 视图可查看字节")}）</div>
      )}
      {body.sha256 && <div className="kv-line"><span>SHA-256</span><code>{body.sha256}</code></div>}
      <div className="section-label">{title === t("请求体") ? t("请求头") : t("响应头")}</div>
      <HeaderList headers={headers} />
      {trailers && Object.keys(trailers).length > 0 && (
        <>
          <div className="section-label">Trailers</div>
          <HeaderList headers={trailers} />
        </>
      )}
    </div>
  );
}

function isHeartbeatFrame(f: { meta?: Record<string, unknown> }): boolean {
  return !!(f.meta && typeof f.meta === 'object' && (f.meta as Record<string, unknown>).heartbeat);
}

function FramesSection({ detail, hideHeartbeat, onToggleHeartbeat }: { detail: ExchangeDetail; hideHeartbeat: boolean; onToggleHeartbeat: (v: boolean) => void }) {
  const frames = detail.frames || [];
  const hbCount = frames.filter(isHeartbeatFrame).length;
  const shown = hideHeartbeat && hbCount > 0 ? frames.filter((f) => !isHeartbeatFrame(f)) : frames;
  if (frames.length === 0) {
    return <EmptyState title={t("该交换没有流式分帧")} description={t("只有 SSE、WebSocket 与 gRPC 流式请求会产生逐帧记录。")} />;
  }
  return (
    <div className="insp-frames">
      {hbCount > 0 && (
        <label className="inline-check small insp-heartbeat-toggle">
          <input type="checkbox" checked={hideHeartbeat} onChange={(e) => onToggleHeartbeat(e.target.checked)} /> {t(" 折叠心跳帧（")}{hbCount} {t(" 个 ping/pong 或重复小消息）")}</label>
      )}
      {shown.map((f, i) => (
        <div className="insp-frame" key={`${f.id}-${i}`}>
          <div className="insp-frame-head">
            <span className="mono">#{f.seq}</span>
            <span className={`dir-badge dir-${f.direction}`}>{f.direction === 'c2s' ? 'C→S' : 'S→C'}</span>
            <Badge tone="info">{f.kind}</Badge>
            {isHeartbeatFrame(f) && <Badge tone="warn">heartbeat</Badge>}
            <span className="mono muted">{fmtBytes(f.data_size)}</span>
            <span className="mono muted">{(f.offset_us / 1000).toFixed(2)} ms</span>
          </div>
          <pre className="insp-frame-text mono">{f.text ? f.text.slice(0, 400) : '（binary）'}</pre>
        </div>
      ))}
      {shown.length === 0 && <div className="muted small">{t("全部帧均为心跳帧，已折叠。")}</div>}
    </div>
  );
}

function parseHeaderLines(text: string): Record<string, string> {
  const out: Record<string, string> = {};
  text.split(/\r?\n/).forEach((line) => {
    const i = line.indexOf(':');
    if (i <= 0) return;
    const k = line.slice(0, i).trim();
    const v = line.slice(i + 1).trim();
    if (k) out[k] = v;
  });
  return out;
}

function requestHeaderLines(headers?: Record<string, string[]>): [string, string][] {
  if (!headers) return [];
  const out: [string, string][] = [];
  Object.entries(headers).forEach(([k, vals]) => {
    const lk = k.toLowerCase();
    if (lk === 'content-length' || lk === 'host' || lk === 'accept-encoding' || lk === 'connection') return;
    (vals || []).forEach((v) => out.push([k, v]));
  });
  return out;
}

function requestURLOf(detail: ExchangeDetail): string {
  const ex = detail.exchange;
  if (ex.url) return ex.url;
  const q = ex.query ? `?${ex.query}` : '';
  return `${ex.scheme || 'http'}://${ex.host || '127.0.0.1'}${ex.path || '/'}${q}`;
}

function shQuote(s: string): string {
  return "'" + s.replace(/'/g, "'\\''") + "'";
}

function buildCodeSnippet(detail: ExchangeDetail, format: 'curl' | 'fetch' | 'python' | 'pytest'): string {
  const ex = detail.exchange;
  const method = ex.method;
  const url = requestURLOf(detail);
  const hdrs = requestHeaderLines(ex.request_headers);
  const body = detail.request_body.text || '';
  const headerObj: Record<string, string> = {};
  hdrs.forEach(([k, v]) => { headerObj[k] = v; });
  if (format === 'curl') {
    const lines = [`curl -X ${method} ${shQuote(url)}`];
    hdrs.forEach(([k, v]) => lines.push(`  -H ${shQuote(`${k}: ${v}`)}`));
    if (body) lines.push(`  --data-raw ${shQuote(body)}`);
    return lines.join(' \\\n');
  }
  if (format === 'fetch') {
    return `const res = await fetch(${JSON.stringify(url)}, {\n  method: ${JSON.stringify(method)},\n  headers: ${JSON.stringify(headerObj, null, 2).replace(/\n/g, '\n  ')},\n${body ? `  body: ${JSON.stringify(body)},\n` : ''}});\nconst data = await res.json();\nconsole.log(res.status, data);`;
  }
  const pyHeaders = JSON.stringify(headerObj, null, 2).replace(/true/g, 'True').replace(/false/g, 'False');
  const call = `requests.request(\n    ${JSON.stringify(method)},\n    ${JSON.stringify(url)},\n    headers=${pyHeaders.replace(/\n/g, '\n    ')},\n${body ? `    data=${JSON.stringify(body)},\n` : ''})`;
  if (format === 'python') {
    return `import requests\n\nresp = ${call}\nprint(resp.status_code)\nprint(resp.text)`;
  }
  const isJson = detail.response_body.kind === 'json';
  return `import requests\n\ndef test_${String(ex.method + '_' + (ex.template || ex.path)).replace(/[^a-zA-Z0-9]+/g, '_').replace(/^_+|_+$/g, '').toLowerCase()}():\n    resp = ${call.replace(/\n/g, '\n    ')}\n    assert resp.status_code == ${ex.status}\n${isJson ? '    assert resp.json() is not None\n' : '    assert resp.text is not None\n'}`;
}

function CodeSnippets({ detail }: { detail: ExchangeDetail }) {
  const [format, setFormat] = useState<'curl' | 'fetch' | 'python' | 'pytest'>('curl');
  const code = useMemo(() => buildCodeSnippet(detail, format), [detail, format]);
  return (
    <div className="insp-section code-snippets">
      <div className="code-toolbar">
        <div className="code-tabs">
          {(['curl', 'fetch', 'python', 'pytest'] as const).map((f) => (
            <button key={f} className={`chip ${format === f ? 'chip-active' : ''}`} onClick={() => setFormat(f)}>{f}</button>
          ))}
        </div>
        <CopyButton text={code} label={t("复制代码")} className="btn btn-sm btn-ghost" />
      </div>
      <pre className="raw-pre mono code-snippet">{code}</pre>
      <div className="insp-tip">{t("Copy-as-Code 基于当前录制请求生成，可直接粘贴到终端、浏览器控制台、Python 脚本或 pytest 回归用例中复现该请求。")}</div>
    </div>
  );
}

function ReplayEditor({ detail }: { detail: ExchangeDetail }) {
  const ex = detail.exchange;
  const [method, setMethod] = useState(ex.method);
  const [path, setPath] = useState(ex.path);
  const [query, setQuery] = useState(ex.query || '');
  const [headersText, setHeadersText] = useState(requestHeaderLines(ex.request_headers).map(([k, v]) => `${k}: ${v}`).join('\n'));
  const [bodyText, setBodyText] = useState(detail.request_body.text || '');
  const [target, setTarget] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<ReplaySendResponse | null>(null);

  useEffect(() => {
    setMethod(ex.method);
    setPath(ex.path);
    setQuery(ex.query || '');
    setHeadersText(requestHeaderLines(ex.request_headers).map(([k, v]) => `${k}: ${v}`).join('\n'));
    setBodyText(detail.request_body.text || '');
    setResult(null);
    setError(null);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [detail.exchange.id]);

  const send = async () => {
    setBusy(true);
    setError(null);
    try {
      const res = await apiPost<ReplaySendResponse>('/api/replay/send', {
        exchange_id: ex.id,
        method,
        path,
        query,
        headers: parseHeaderLines(headersText),
        body: bodyText,
        target: target.trim() || undefined,
      });
      setResult(res);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  const changedPaths = useMemo(() => {
    const set = new Set<string>();
    (result?.findings || []).forEach((f) => { if (f.path?.startsWith('$')) set.add(f.path); });
    return set;
  }, [result]);

  return (
    <div className="insp-section replay-editor">
      <div className="replay-editor-head">
        <b>{t("编辑并重发单个请求")}</b>
        <span className="muted small">{t("发送到 Target A 或内嵌回放，立即与录制响应做 Side-by-Side Diff")}</span>
      </div>
      <div className="form-row">
        <label className="form-field narrow">
          <span>{t("方法")}</span>
          <select className="input" value={method} onChange={(e) => setMethod(e.target.value)}>
            {['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS'].map((m) => <option key={m} value={m}>{m}</option>)}
          </select>
        </label>
        <label className="form-field grow">
          <span>{t("路径")}</span>
          <input className="input mono" value={path} onChange={(e) => setPath(e.target.value)} />
        </label>
      </div>
      <label className="form-field">
        <span>Query String</span>
        <input className="input mono" value={query} onChange={(e) => setQuery(e.target.value)} placeholder="page=1&limit=20" />
      </label>
      <label className="form-field">
        <span>{t("目标覆盖（可选，默认 Target A / 内嵌回放）")}</span>
        <input className="input mono" value={target} onChange={(e) => setTarget(e.target.value)} placeholder="http://127.0.0.1:18101" />
      </label>
      <label className="form-field">
        <span>{t("请求头（每行 Name: Value）")}</span>
        <textarea className="input mono" rows={4} value={headersText} onChange={(e) => setHeadersText(e.target.value)} />
      </label>
      <label className="form-field">
        <span>{t("请求体")}</span>
        <textarea className="input mono" rows={6} value={bodyText} onChange={(e) => setBodyText(e.target.value)} />
      </label>
      <div className="replay-editor-actions">
        <button className="btn btn-primary" disabled={busy} onClick={() => { void send(); }}>{busy ? t("发送中…") : t("发送并对比")}</button>
      </div>
      {error && <div className="inline-error">{t("重发失败：")}{error}</div>}
      {result && (
        <div className="replay-result">
          <div className="replay-result-head">
            <Badge tone={result.live.status === result.recorded.status ? 'ok' : 'bad'}>{t("录制 ")}{result.recorded.status} {t(" → 实际 ")}{result.live.status}</Badge>
            <span className="mono muted small">{result.live.duration_ms.toFixed(2)} ms · {fmtBytes(result.live.size)}</span>
            <Badge tone={result.findings.length === 0 ? 'ok' : 'bad'}>{result.findings.length === 0 ? t("响应一致") : t("{0} 条差异", [result.findings.length])}</Badge>
          </div>
          {result.findings.length > 0 && (
            <div className="replay-findings">
              {result.findings.map((f, i) => (
                <div className="replay-finding" key={`${f.id || i}`}>
                  <Badge tone={badgeTone(f)}>{f.badge}</Badge>
                  <span className="mono small">{f.path}</span>
                  <span className="small">{f.message}</span>
                </div>
              ))}
            </div>
          )}
          {result.side_by_side && result.side_by_side.a_json && result.side_by_side.b_json ? (
            <div className="replay-sbs">
              <div className="replay-sbs-pane">
                <div className="section-label">{t("录制响应（A）")}</div>
                <JsonCompareTree value={result.side_by_side.a} changed={changedPaths} side="a" />
              </div>
              <div className="replay-sbs-pane">
                <div className="section-label">{t("重发响应（B）")}</div>
                <JsonCompareTree value={result.side_by_side.b} changed={changedPaths} side="b" />
              </div>
            </div>
          ) : (
            <div className="replay-sbs">
              <div className="replay-sbs-pane">
                <div className="section-label">{t("录制响应（A）")}</div>
                <pre className="raw-pre mono">{result.recorded.body || t("（二进制或无响应体）")}</pre>
              </div>
              <div className="replay-sbs-pane">
                <div className="section-label">{t("重发响应（B）")}</div>
                <pre className="raw-pre mono">{result.live.body || t("（二进制或无响应体）")}</pre>
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}

function GraphInspector({ sel, onOpenGraph }: { sel: GraphSelection; onOpenGraph: () => void }) {
  const [showAll, setShowAll] = useState(false);
  return (
    <div className="insp-section">
      <div className="insp-graph-title">
        <span className={`kpi-ico ${sel.kind === 'node' ? 'tone-purple' : 'tone-green'}`}><IconGraph size={16} /></span>
        <div>
          <div className="mono strong">{sel.title}</div>
          <div className="muted small">{sel.subtitle}</div>
        </div>
      </div>
      {sel.kind === 'node' && sel.node && (
        <>
          <div className="detail-grid">
            <div><span>{t("节点 ID")}</span><b className="mono small">{sel.node.id}</b></div>
            <div><span>{t("模式")}</span><b>{sel.mode === 'fsm' ? t("FSM 状态机") : t("因果 DAG")}</b></div>
            <div><span>{t("请求次数")}</span><b>{sel.node.count}</b></div>
            <div><span>{t("方法")}</span><b>{sel.node.method || '—'}</b></div>
          </div>
          {sel.node.statusCodes && sel.node.statusCodes.length > 0 && (
            <>
              <div className="section-label">{t("状态码")}</div>
              <div className="status-dots">{sel.node.statusCodes.map((s, i) => <StatusBadge key={i} status={s} />)}</div>
            </>
          )}
          <div className="insp-tip">{t("点击画布中其他节点可继续追踪上下游因果链路；左侧高亮颜色区分上游（紫）与下游（绿）。")}</div>
        </>
      )}
      {sel.kind === 'edge' && sel.edge && (
        <>
          <div className="edge-map-card mono">{sel.title}</div>
          <div className="detail-grid">
            <div><span>{t("源节点")}</span><b className="mono small">{sel.edge.source}</b></div>
            <div><span>{t("目标节点")}</span><b className="mono small">{sel.edge.target}</b></div>
            <div><span>{t("映射数量")}</span><b>{sel.edge.count}</b></div>
            <div><span>{t("受保护")}</span><b>{sel.edge.guarded ? t("是（环守卫）") : t("否")}</b></div>
          </div>
          <div className="section-label">{t("字段映射列表")}</div>
          <div className="mapping-list">
            {(showAll ? sel.edge.mappings : sel.edge.mappings.slice(0, 8)).map((m, i) => (
              <div className="mapping-row mono" key={i}>{m}</div>
            ))}
            {sel.edge.mappings.length === 0 && <div className="muted small">{t("（无字段映射明细）")}</div>}
          </div>
          {sel.edge.mappings.length > 8 && (
            <button className="btn btn-ghost btn-sm" onClick={() => setShowAll((v) => !v)}>{showAll ? t("收起") : t("展开全部 {0} 条", [sel.edge.mappings.length])}</button>
          )}
          {sel.edge.edges && sel.edge.edges.length > 0 && (
            <>
              <div className="section-label">{t("样本因果边")}</div>
              {sel.edge.edges.slice(0, 5).map((e) => (
                <div className="edge-sample" key={e.id}>
                  <div className="mono small">{e.from_path} → {e.to_path}</div>
                  <div className="muted small">transform {e.transform} · confidence {Math.round(e.confidence * 100)}{t("% · 样本 ")}<code>{e.sample_value || '—'}</code></div>
                </div>
              ))}
            </>
          )}
        </>
      )}
      <button className="btn btn-sm" onClick={onOpenGraph}><IconGraph size={14} /> {t(" 返回图谱视图")}</button>
    </div>
  );
}

function FindingInspector({ finding: f, rules, pending, onToggleNoise }: { finding: DiffFinding; rules: NoiseRule[]; pending: boolean; onToggleNoise: (path: string, action: 'ignore' | 'strong' | 'auto') => Promise<void> }) {
  const rule = rules.find((r) => (r.path || '').toLowerCase() === (f.path || '').toLowerCase());
  const isMasked = f.noise_classified || (f.badge || '').toUpperCase().includes('NOISE');
  let label = t("标记为噪声");
  let action: 'ignore' | 'strong' | 'auto' = 'ignore';
  if (isMasked) { label = t("取消噪声（强校验）"); action = 'strong'; }
  else if (rule?.action === 'strong') { label = t("恢复自动噪声分类"); action = 'auto'; }
  return (
    <div className="insp-section">
      <div className="insp-finding-head">
        <Badge tone={badgeTone(f)}>{f.badge}</Badge>
        {f.breaking && !isMasked && <Badge tone="break">BREAKING</Badge>}
        {f.latency && <Badge tone="latency">LATENCY</Badge>}
        {rule && <Badge tone={rule.action === 'strong' ? 'ok' : 'noise'}>{t("规则 ")}{rule.action}</Badge>}
      </div>
      <div className="mono insp-finding-path">{f.path}</div>
      <div className="finding-msg">{f.message}</div>
      <div className="detail-grid">
        <div><span>{t("类别")}</span><b className="mono small">{f.category}</b></div>
        <div><span>{t("严重度")}</span><b>{f.severity}</b></div>
        <div><span>{t("交换")}</span><b>#{f.exchange_seq} {f.method} {f.request_path}</b></div>
        <div><span>{t("来源")}</span><b>{f.source || 'diff'}</b></div>
      </div>
      <div className="section-label">{t("A · 基线值")}</div>
      <div className="insp-val val-a">{renderVal(f.a)}</div>
      <div className="section-label">{t("B · 候选值")}</div>
      <div className="insp-val val-b">{renderVal(f.b)}</div>
      <button className={`btn btn-sm ${isMasked ? 'btn-primary' : ''}`} disabled={pending} onClick={() => void onToggleNoise(f.path, action)}>
        {pending ? t("重算中…") : label}
      </button>
      {rule && (
        <>
          <div className="section-label">{t("当前生效规则")}</div>
          <div className="rule-chip"><span className="mono">{rule.path}</span><Badge tone={rule.action === 'strong' ? 'ok' : 'noise'}>{rule.action}</Badge></div>
          <div className="muted small">{t("原因：")}{rule.reason || '—'} {t(" · 来源 ")}{rule.source || '—'}</div>
        </>
      )}
      <div className="insp-tip">{t("点击该开关会通过 POST /api/noise 创建 ignore 或 strong 规则，并由后端实时重算健康分、退出码与概览告警流。")}</div>
    </div>
  );
}

function renderVal(v: unknown) {
  if (v === undefined) return <span className="muted">{t("（缺失）")}</span>;
  if (v === null) return <span className="mono">null</span>;
  if (typeof v === 'string') return <pre className="raw-pre mono">{v}</pre>;
  if (isObject(v) || Array.isArray(v)) return <JsonCode text={JSON.stringify(v, null, 2)} />;
  return <span className="mono">{String(v)}</span>;
}

function EndpointInspector({ endpoint: e, rules }: { endpoint: EndpointInfo; rules: NoiseRule[] }) {
  return (
    <div className="insp-section">
      <div className="insp-graph-title">
        <span className="kpi-ico tone-purple"><IconEndpoints size={16} /></span>
        <div>
          <div className="insp-method-row"><MethodBadge method={e.method} /><span className="mono strong">{e.template}</span></div>
          <div className="muted small">{e.key}</div>
        </div>
      </div>
      <div className="detail-grid">
        <div><span>{t("协议")}</span><b>{e.protocol.toUpperCase()}</b></div>
        <div><span>{t("请求数")}</span><b>{e.count}</b></div>
        <div><span>{t("平均延迟")}</span><b>{fmtMs(e.avg_duration_ms)}</b></div>
        <div><span>{t("P95 延迟")}</span><b>{fmtMs(e.p95_duration_ms)}</b></div>
        <div><span>{t("错误数")}</span><b>{e.error_count}</b></div>
        <div><span>{t("内容类型")}</span><b className="mono small">{e.content_types?.join(', ') || '—'}</b></div>
      </div>
      <div className="section-label">{t("状态码")}</div>
      <div className="status-dots">{e.status_codes.map((s, i) => <StatusBadge key={i} status={s} />)}</div>
      <div className="section-label">{t("样本交换 ID")}</div>
      <div className="mono small muted">{e.exchange_ids.join(', ')}</div>
      {rules.length > 0 && (
        <>
          <div className="section-label">{t("当前噪声规则")}</div>
          {rules.map((r) => <div className="rule-chip" key={`${r.path}-${r.action}`}><span className="mono">{r.path}</span><Badge tone={r.action === 'strong' ? 'ok' : 'noise'}>{r.action}</Badge></div>)}
        </>
      )}
    </div>
  );
}

function SessionInspector({ info }: { info: SessionInfo }) {
  const s = info.session;
  const ruleList = Array.isArray(info.rules) ? info.rules : [];
  return (
    <div className="insp-section">
      <div className="session-card">
        <div className="session-name">{s.name}</div>
        <div className="mono muted small">{s.id}</div>
        <div className="insp-badges">
          <Badge tone="info">{s.source}</Badge>
          <Badge tone={info.health_score >= 80 ? 'ok' : info.health_score >= 50 ? 'warn' : 'bad'}>{t("健康分 ")}{info.health_score}</Badge>
        </div>
      </div>
      <div className="detail-grid">
        <div><span>{t("创建时间")}</span><b>{fmtDateTime(s.created_at)}</b></div>
        <div><span>{t("更新时间")}</span><b>{fmtDateTime(s.updated_at)}</b></div>
        <div><span>{t("请求数")}</span><b>{info.analysis_summary.exchange_count}</b></div>
        <div><span>{t("端点数")}</span><b>{info.analysis_summary.endpoint_count}</b></div>
        <div><span>{t("因果边")}</span><b>{info.analysis_summary.edge_count}</b></div>
        <div><span>{t("状态转移")}</span><b>{info.analysis_summary.transition_count}</b></div>
        <div><span>{t("平均延迟")}</span><b>{fmtMs(info.analysis_summary.avg_latency_ms)}</b></div>
        <div><span>{t("P95 延迟")}</span><b>{fmtMs(info.analysis_summary.p95_latency_ms)}</b></div>
      </div>
      <div className="section-label">{t("差分目标")}</div>
      <div className="target-kv"><span>A</span><code>{info.targets.a || t("未配置")}</code></div>
      <div className="target-kv"><span>B</span><code>{info.targets.b || t("未配置")}</code></div>
      <div className="section-label">{t("噪声规则 (")}{ruleList.length})</div>
      {ruleList.length === 0 ? <div className="muted small">{t("暂无显式规则")}</div> : ruleList.map((r) => (
        <div className="rule-chip" key={`${r.path}-${r.action}`}><span className="mono">{r.path}</span><Badge tone={r.action === 'strong' ? 'ok' : 'noise'}>{r.action}</Badge></div>
      ))}
      <div className="insp-tip">{t("快捷键：")}<kbd>Ctrl/⌘</kbd>+<kbd>K</kbd> {t(" 命令面板 · ")}<kbd>/</kbd> {t(" 聚焦搜索 · ")}<kbd>j</kbd>/<kbd>k</kbd> {t(" 上下选择请求 · ")}<kbd>Esc</kbd> {t(" 关闭弹层/抽屉。")}</div>
    </div>
  );
}
