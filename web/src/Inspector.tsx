import { useEffect, useState } from 'react';
import { Badge, EmptyState, ErrorPanel, JsonCode, MethodBadge, Skeleton, StatusBadge } from './components';
import { IconClose, IconEndpoints, IconGraph, IconTraffic } from './icons';
import type { GraphSelection } from './views/GraphView';
import type { DiffFinding, EndpointInfo, ExchangeDetail, ExchangeItem, NoiseRule, SessionInfo } from './types';
import { badgeTone, compactValue, fmtBytes, fmtClock, fmtDateTime, fmtMs, isObject, prettyValue, protocolTone } from './util';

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

type ExTab = 'overview' | 'request' | 'response' | 'frames';

export function Inspector(props: Props) {
  const { sessionInfo, graphSelection, finding, selectedExchange, exchangeDetail, exchangeLoading, exchangeError, selectedEndpoint, rules, onRetryExchange, onToggleNoise, onClose, onOpenTraffic, onOpenGraph } = props;
  const [tab, setTab] = useState<ExTab>('overview');
  const [pendingNoise, setPendingNoise] = useState(false);

  useEffect(() => {
    setTab('overview');
  }, [selectedExchange?.id]);

  const title = graphSelection ? (graphSelection.kind === 'node' ? '图谱节点' : '字段映射') : finding ? '语义差异' : selectedExchange ? '交换详情' : selectedEndpoint ? '端点属性' : '会话属性';

  return (
    <aside className="inspector">
      <div className="inspector-head">
        <div>
          <div className="eyebrow">INSPECTOR</div>
          <div className="inspector-title">{title}</div>
        </div>
        <button className="icon-btn inspector-close" onClick={onClose} aria-label="关闭检查器"><IconClose size={16} /></button>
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
              <button className="btn btn-sm" onClick={onOpenTraffic}><IconTraffic size={14} /> 在瀑布流中查看</button>
            </div>
            <div className="insp-tabs">
              <button className={tab === 'overview' ? 'active' : ''} onClick={() => setTab('overview')}>概览</button>
              <button className={tab === 'request' ? 'active' : ''} onClick={() => setTab('request')}>请求</button>
              <button className={tab === 'response' ? 'active' : ''} onClick={() => setTab('response')}>响应</button>
              <button className={tab === 'frames' ? 'active' : ''} onClick={() => setTab('frames')}>分帧 {exchangeDetail ? `(${exchangeDetail.frames.length})` : ''}</button>
            </div>
            {exchangeLoading ? (
              <div className="insp-skeleton"><Skeleton height={60} radius={10} /><Skeleton height={160} radius={10} /><Skeleton height={90} radius={10} /></div>
            ) : exchangeError ? (
              <ErrorPanel message={exchangeError} onRetry={onRetryExchange} />
            ) : exchangeDetail ? (
              <>
                {tab === 'overview' && <ExchangeOverview detail={exchangeDetail} />}
                {tab === 'request' && <BodySection title="请求体" body={exchangeDetail.request_body} headers={exchangeDetail.exchange.request_headers} contentType={exchangeDetail.exchange.request_content_type} />}
                {tab === 'response' && <BodySection title="响应体" body={exchangeDetail.response_body} headers={exchangeDetail.exchange.response_headers} contentType={exchangeDetail.exchange.response_content_type} trailers={exchangeDetail.exchange.trailers} />}
                {tab === 'frames' && (
                  exchangeDetail.frames.length === 0 ? (
                    <EmptyState title="该交换没有流式分帧" description="只有 SSE 与 WebSocket 请求会产生逐帧记录。" />
                  ) : (
                    <div className="insp-frames">
                      {exchangeDetail.frames.map((f, i) => (
                        <div className="insp-frame" key={`${f.id}-${i}`}>
                          <div className="insp-frame-head">
                            <span className="mono">#{f.seq}</span>
                            <span className={`dir-badge dir-${f.direction}`}>{f.direction === 'c2s' ? 'C→S' : 'S→C'}</span>
                            <Badge tone="info">{f.kind}</Badge>
                            <span className="mono muted">{fmtBytes(f.data_size)}</span>
                            <span className="mono muted">{(f.offset_us / 1000).toFixed(2)} ms</span>
                          </div>
                          <pre className="insp-frame-text mono">{f.text ? f.text.slice(0, 400) : '（binary）'}</pre>
                        </div>
                      ))}
                    </div>
                  )
                )}
              </>
            ) : (
              <div className="muted small">暂无详情数据</div>
            )}
          </>
        ) : selectedEndpoint ? (
          <EndpointInspector endpoint={selectedEndpoint} rules={rules} />
        ) : sessionInfo ? (
          <SessionInspector info={sessionInfo} />
        ) : (
          <EmptyState title="未选择对象" description="点击端点、交换、图谱节点或差异字段查看属性。" />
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
        <div><span>模板</span><b className="mono small">{ex.template || '—'}</b></div>
        <div><span>总耗时</span><b>{fmtMs(durationMs)}</b></div>
        <div><span>TTFT</span><b>{fmtMs(ttftMs)}</b></div>
        <div><span>开始时间</span><b>{fmtDateTime(ex.started_at_ns / 1e6)}</b></div>
        <div><span>请求大小</span><b>{fmtBytes(ex.request_body_size)}</b></div>
        <div><span>响应大小</span><b>{fmtBytes(ex.response_body_size)}</b></div>
        <div><span>分帧数</span><b>{ex.frame_count}</b></div>
      </div>
      {ex.error && <div className="inline-error">错误：{ex.error}</div>}
      <div className="section-label">请求头</div>
      <HeaderList headers={ex.request_headers} />
      <div className="section-label">响应头</div>
      <HeaderList headers={ex.response_headers} />
      {ex.meta && Object.keys(ex.meta).length > 0 && (
        <>
          <div className="section-label">元数据</div>
          <JsonCode text={prettyValue(ex.meta)} />
        </>
      )}
    </div>
  );
}

function HeaderList({ headers }: { headers?: Record<string, string[]> }) {
  const entries = headers ? Object.entries(headers) : [];
  if (entries.length === 0) return <div className="muted small">（无）</div>;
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
        {body.truncated && <Badge tone="warn">已截断</Badge>}
      </div>
      {body.text ? (
        body.kind === 'json' ? <JsonCode text={body.text} /> : <pre className="raw-pre mono">{body.text}</pre>
      ) : (
        <div className="muted small">（{body.kind === 'empty' ? '空请求/响应体' : '二进制内容，Hex 视图可查看字节'}）</div>
      )}
      {body.sha256 && <div className="kv-line"><span>SHA-256</span><code>{body.sha256}</code></div>}
      <div className="section-label">响应头 / 请求头</div>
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
            <div><span>节点 ID</span><b className="mono small">{sel.node.id}</b></div>
            <div><span>模式</span><b>{sel.mode === 'fsm' ? 'FSM 状态机' : '因果 DAG'}</b></div>
            <div><span>请求次数</span><b>{sel.node.count}</b></div>
            <div><span>方法</span><b>{sel.node.method || '—'}</b></div>
          </div>
          {sel.node.statusCodes && sel.node.statusCodes.length > 0 && (
            <>
              <div className="section-label">状态码</div>
              <div className="status-dots">{sel.node.statusCodes.map((s, i) => <StatusBadge key={i} status={s} />)}</div>
            </>
          )}
          <div className="insp-tip">点击画布中其他节点可继续追踪上下游因果链路；左侧高亮颜色区分上游（紫）与下游（绿）。</div>
        </>
      )}
      {sel.kind === 'edge' && sel.edge && (
        <>
          <div className="edge-map-card mono">{sel.title}</div>
          <div className="detail-grid">
            <div><span>源节点</span><b className="mono small">{sel.edge.source}</b></div>
            <div><span>目标节点</span><b className="mono small">{sel.edge.target}</b></div>
            <div><span>映射数量</span><b>{sel.edge.count}</b></div>
            <div><span>受保护</span><b>{sel.edge.guarded ? '是（环守卫）' : '否'}</b></div>
          </div>
          <div className="section-label">字段映射列表</div>
          <div className="mapping-list">
            {(showAll ? sel.edge.mappings : sel.edge.mappings.slice(0, 8)).map((m, i) => (
              <div className="mapping-row mono" key={i}>{m}</div>
            ))}
            {sel.edge.mappings.length === 0 && <div className="muted small">（无字段映射明细）</div>}
          </div>
          {sel.edge.mappings.length > 8 && (
            <button className="btn btn-ghost btn-sm" onClick={() => setShowAll((v) => !v)}>{showAll ? '收起' : `展开全部 ${sel.edge.mappings.length} 条`}</button>
          )}
          {sel.edge.edges && sel.edge.edges.length > 0 && (
            <>
              <div className="section-label">样本因果边</div>
              {sel.edge.edges.slice(0, 5).map((e) => (
                <div className="edge-sample" key={e.id}>
                  <div className="mono small">{e.from_path} → {e.to_path}</div>
                  <div className="muted small">transform {e.transform} · confidence {Math.round(e.confidence * 100)}% · 样本 <code>{e.sample_value || '—'}</code></div>
                </div>
              ))}
            </>
          )}
        </>
      )}
      <button className="btn btn-sm" onClick={onOpenGraph}><IconGraph size={14} /> 返回图谱视图</button>
    </div>
  );
}

function FindingInspector({ finding: f, rules, pending, onToggleNoise }: { finding: DiffFinding; rules: NoiseRule[]; pending: boolean; onToggleNoise: (path: string, action: 'ignore' | 'strong' | 'auto') => Promise<void> }) {
  const rule = rules.find((r) => (r.path || '').toLowerCase() === (f.path || '').toLowerCase());
  const isMasked = f.noise_classified || (f.badge || '').toUpperCase().includes('NOISE');
  let label = '标记为噪声';
  let action: 'ignore' | 'strong' | 'auto' = 'ignore';
  if (isMasked) { label = '取消噪声（强校验）'; action = 'strong'; }
  else if (rule?.action === 'strong') { label = '恢复自动噪声分类'; action = 'auto'; }
  return (
    <div className="insp-section">
      <div className="insp-finding-head">
        <Badge tone={badgeTone(f)}>{f.badge}</Badge>
        {f.breaking && !isMasked && <Badge tone="break">BREAKING</Badge>}
        {f.latency && <Badge tone="latency">LATENCY</Badge>}
        {rule && <Badge tone={rule.action === 'strong' ? 'ok' : 'noise'}>规则 {rule.action}</Badge>}
      </div>
      <div className="mono insp-finding-path">{f.path}</div>
      <div className="finding-msg">{f.message}</div>
      <div className="detail-grid">
        <div><span>类别</span><b className="mono small">{f.category}</b></div>
        <div><span>严重度</span><b>{f.severity}</b></div>
        <div><span>交换</span><b>#{f.exchange_seq} {f.method} {f.request_path}</b></div>
        <div><span>来源</span><b>{f.source || 'diff'}</b></div>
      </div>
      <div className="section-label">A · 基线值</div>
      <div className="insp-val val-a">{renderVal(f.a)}</div>
      <div className="section-label">B · 候选值</div>
      <div className="insp-val val-b">{renderVal(f.b)}</div>
      <button className={`btn btn-sm ${isMasked ? 'btn-primary' : ''}`} disabled={pending} onClick={() => void onToggleNoise(f.path, action)}>
        {pending ? '重算中…' : label}
      </button>
      {rule && (
        <>
          <div className="section-label">当前生效规则</div>
          <div className="rule-chip"><span className="mono">{rule.path}</span><Badge tone={rule.action === 'strong' ? 'ok' : 'noise'}>{rule.action}</Badge></div>
          <div className="muted small">原因：{rule.reason || '—'} · 来源 {rule.source || '—'}</div>
        </>
      )}
      <div className="insp-tip">点击该开关会通过 POST /api/noise 创建 ignore 或 strong 规则，并由后端实时重算健康分、退出码与概览告警流。</div>
    </div>
  );
}

function renderVal(v: unknown) {
  if (v === undefined) return <span className="muted">（缺失）</span>;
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
        <div><span>协议</span><b>{e.protocol.toUpperCase()}</b></div>
        <div><span>请求数</span><b>{e.count}</b></div>
        <div><span>平均延迟</span><b>{fmtMs(e.avg_duration_ms)}</b></div>
        <div><span>P95 延迟</span><b>{fmtMs(e.p95_duration_ms)}</b></div>
        <div><span>错误数</span><b>{e.error_count}</b></div>
        <div><span>内容类型</span><b className="mono small">{e.content_types?.join(', ') || '—'}</b></div>
      </div>
      <div className="section-label">状态码</div>
      <div className="status-dots">{e.status_codes.map((s, i) => <StatusBadge key={i} status={s} />)}</div>
      <div className="section-label">样本交换 ID</div>
      <div className="mono small muted">{e.exchange_ids.join(', ')}</div>
      {rules.length > 0 && (
        <>
          <div className="section-label">相关噪声规则</div>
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
          <Badge tone={info.health_score >= 80 ? 'ok' : info.health_score >= 50 ? 'warn' : 'bad'}>健康分 {info.health_score}</Badge>
        </div>
      </div>
      <div className="detail-grid">
        <div><span>创建时间</span><b>{fmtDateTime(s.created_at)}</b></div>
        <div><span>更新时间</span><b>{fmtDateTime(s.updated_at)}</b></div>
        <div><span>请求数</span><b>{info.analysis_summary.exchange_count}</b></div>
        <div><span>端点数</span><b>{info.analysis_summary.endpoint_count}</b></div>
        <div><span>因果边</span><b>{info.analysis_summary.edge_count}</b></div>
        <div><span>状态转移</span><b>{info.analysis_summary.transition_count}</b></div>
        <div><span>平均延迟</span><b>{fmtMs(info.analysis_summary.avg_latency_ms)}</b></div>
        <div><span>P95 延迟</span><b>{fmtMs(info.analysis_summary.p95_latency_ms)}</b></div>
      </div>
      <div className="section-label">差分目标</div>
      <div className="target-kv"><span>A</span><code>{info.targets.a || '未配置'}</code></div>
      <div className="target-kv"><span>B</span><code>{info.targets.b || '未配置'}</code></div>
      <div className="section-label">噪声规则 ({ruleList.length})</div>
      {ruleList.length === 0 ? <div className="muted small">暂无显式规则</div> : ruleList.map((r) => (
        <div className="rule-chip" key={`${r.path}-${r.action}`}><span className="mono">{r.path}</span><Badge tone={r.action === 'strong' ? 'ok' : 'noise'}>{r.action}</Badge></div>
      ))}
      <div className="insp-tip">快捷键：<kbd>Ctrl/⌘</kbd>+<kbd>K</kbd> 命令面板 · <kbd>/</kbd> 聚焦搜索 · <kbd>j</kbd>/<kbd>k</kbd> 上下选择请求 · <kbd>Esc</kbd> 关闭弹层/抽屉。</div>
    </div>
  );
}
