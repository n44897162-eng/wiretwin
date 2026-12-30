import { Badge, Donut, EmptyState, ErrorPanel, Sparkline, ViewSkeleton } from '../components';
import { IconActivity, IconChaos, IconCheck, IconDiff, IconExport, IconGraph, IconPause, IconPlay, IconRefresh, IconTraffic } from '../icons';
import type { DiffFinding, Overview, ReplayInfo, SessionInfo, ViewKey } from '../types';
import { badgeTone, fmtMs, fmtNumber, shortId } from '../util';

interface Props {
  overview: Overview | null;
  sessionInfo: SessionInfo | null;
  replay: ReplayInfo | null;
  loading: boolean;
  error: string | null;
  busy: string;
  onRetry: () => void;
  onNavigate: (v: ViewKey) => void;
  onSelectFinding: (f: DiffFinding) => void;
  onExport: () => void;
  onReplayStart: () => void;
  onReplayStop: () => void;
  onRunDiff: () => void;
  onRefresh: () => void;
}

export function OverviewView(props: Props) {
  const { overview, sessionInfo, replay, loading, error, busy, onRetry, onNavigate, onSelectFinding, onExport, onReplayStart, onReplayStop, onRunDiff, onRefresh } = props;
  if (loading && !overview) return <ViewSkeleton />;
  if (error && !overview) return <ErrorPanel message={error} onRetry={onRetry} />;
  if (!overview) return <EmptyState title="暂无会话数据" description="使用 wiretwin record 录制或导入 HAR 后打开会话。" />;

  const k = overview.kpis;
  const sparkReq = overview.sparkline.map((s) => s.requests);
  const sparkErr = overview.sparkline.map((s) => s.errors);
  const sparkP95 = overview.sparkline.map((s) => s.p95_ms);
  const healthTone = k.health_score >= 80 ? 'good' : k.health_score >= 50 ? 'warn' : 'bad';
  const statusTotal = Object.values(overview.status_counts).reduce((a, b) => a + b, 0) || 1;
  const latencyMax = Math.max(overview.latency.p99_ms, overview.latency.p95_ms, overview.latency.p50_ms, 1);
  const endpointMax = Math.max(...overview.latency.endpoints.map((e) => e.p95), 1);
  const running = !!(replay?.running ?? sessionInfo?.replay_running);
  const replayUrl = replay?.url || sessionInfo?.replay_url || overview.replay_url;

  return (
    <div className="view overview-view">
      <div className="view-head">
        <div>
          <div className="eyebrow">SESSION OVERVIEW</div>
          <h1>会话总览与健康报告</h1>
          <p className="view-sub">
            会话 <span className="mono">{overview.session.name}</span> · 来源 <span className="mono">{overview.session.source}</span> · 生成于{' '}
            {sessionInfo?.analysis_generated_at ? new Date(sessionInfo.analysis_generated_at).toLocaleString('zh-CN', { hour12: false }) : '—'}
          </p>
        </div>
        <div className="view-head-actions">
          <button className="btn btn-ghost" onClick={onRefresh} title="刷新会话数据">
            <IconRefresh size={15} /> 刷新
          </button>
          <button className="btn" onClick={onExport}>
            <IconExport size={15} /> 导出契约
          </button>
        </div>
      </div>

      {error && <div className="inline-error">刷新失败：{error}</div>}

      <section className="bento-grid" aria-label="核心指标">
        <div className="kpi-card span-3">
          <div className="kpi-top">
            <span className="kpi-label">总请求数</span>
            <span className="kpi-ico tone-blue">
              <IconActivity size={16} />
            </span>
          </div>
          <div className="kpi-value">{fmtNumber(k.requests)}</div>
          <div className="kpi-foot">
            <span className="kpi-sub">已录制交换</span>
            <Sparkline values={sparkReq} color="var(--accent)" width={110} height={34} />
          </div>
        </div>
        <div className="kpi-card span-3">
          <div className="kpi-top">
            <span className="kpi-label">推导端点数</span>
            <span className="kpi-ico tone-purple">
              <IconGraph size={16} />
            </span>
          </div>
          <div className="kpi-value">{fmtNumber(k.endpoints)}</div>
          <div className="kpi-foot">
            <span className="kpi-sub">URL Trie 聚类 + GraphQL AST</span>
            <Sparkline values={sparkReq} color="var(--purple)" width={110} height={34} />
          </div>
        </div>
        <div className="kpi-card span-3">
          <div className="kpi-top">
            <span className="kpi-label">因果边数</span>
            <span className="kpi-ico tone-green">
              <IconLayersMini />
            </span>
          </div>
          <div className="kpi-value">{fmtNumber(k.causal_edges)}</div>
          <div className="kpi-foot">
            <span className="kpi-sub">{sessionInfo?.analysis_summary.transition_count ?? 0} 条状态转移</span>
            <Sparkline values={sparkP95} color="var(--green)" width={110} height={34} />
          </div>
        </div>
        <div className="kpi-card span-3">
          <div className="kpi-top">
            <span className="kpi-label">回归健康分</span>
            <span className={`kpi-ico tone-${healthTone === 'good' ? 'green' : healthTone === 'warn' ? 'amber' : 'red'}`}>
              <IconCheck size={16} />
            </span>
          </div>
          <div className={`kpi-value health-${healthTone}`}>
            {k.health_score}
            <span className="kpi-unit">/100</span>
          </div>
          <div className="kpi-foot">
            <span className="kpi-sub">
              {k.regressions > 0 ? `${k.regressions} 条活跃回归` : '无活跃回归'} · {k.noise_masked} 条噪声屏蔽
            </span>
            <Sparkline values={sparkErr} color={healthTone === 'good' ? 'var(--green)' : healthTone === 'warn' ? 'var(--amber)' : 'var(--red)'} width={110} height={34} />
          </div>
        </div>

        <div className="panel span-5 proto-panel">
          <div className="panel-head">
            <div>
              <h3>协议占比</h3>
              <span className="panel-sub">按交换协议分布</span>
            </div>
          </div>
          {overview.protocols.length === 0 ? (
            <EmptyState title="暂无协议数据" description="录制请求后自动统计 HTTP / SSE / WS / gRPC / GraphQL 占比。" />
          ) : (
            <div className="proto-body">
              <Donut data={overview.protocols} size={156} thickness={20} centerValue={String(k.requests)} centerLabel="请求" />
              <div className="legend">
                {overview.protocols.map((p, i) => (
                  <div className="legend-row" key={p.name}>
                    <span className={`legend-dot dot-${i % 6}`} />
                    <span className="legend-name">{p.name}</span>
                    <span className="legend-val">{p.value}</span>
                    <span className="legend-pct">{Math.round((p.value / (k.requests || 1)) * 100)}%</span>
                  </div>
                ))}
              </div>
            </div>
          )}
          <div className="status-strip" aria-label="状态码分布">
            {(['2xx', '3xx', '4xx', '5xx', 'other'] as const).map((key) => {
              const val = overview.status_counts[key] || 0;
              const pct = (val / statusTotal) * 100;
              return (
                <div className={`status-seg seg-${key}`} key={key} style={{ width: `${pct}%` }} title={`${key}: ${val}`} />
              );
            })}
          </div>
          <div className="status-legend">
            {(['2xx', '3xx', '4xx', '5xx'] as const).map((key) => (
              <span key={key}>
                <i className={`seg-dot seg-${key}`} /> {key} {overview.status_counts[key] || 0}
              </span>
            ))}
          </div>
        </div>

        <div className="panel span-7 latency-panel">
          <div className="panel-head">
            <div>
              <h3>P50 / P95 / P99 延迟分布</h3>
              <span className="panel-sub">全会话与端点维度（毫秒）</span>
            </div>
            <div className="latency-summary">
              <span>P50 <b>{fmtMs(overview.latency.p50_ms)}</b></span>
              <span>P95 <b>{fmtMs(overview.latency.p95_ms)}</b></span>
              <span>P99 <b>{fmtMs(overview.latency.p99_ms)}</b></span>
            </div>
          </div>
          <div className="latency-body">
            <div className="bar-chart" role="img" aria-label="延迟分位柱状图">
              {[
                { label: 'P50', value: overview.latency.p50_ms, cls: 'bar-blue' },
                { label: 'P95', value: overview.latency.p95_ms, cls: 'bar-amber' },
                { label: 'P99', value: overview.latency.p99_ms, cls: 'bar-red' },
              ].map((b) => (
                <div className="bar-col" key={b.label}>
                  <div className="bar-val">{fmtMs(b.value)}</div>
                  <div className="bar-track">
                    <div className={`bar-fill ${b.cls}`} style={{ height: `${Math.max(4, (b.value / latencyMax) * 100)}%` }} />
                  </div>
                  <div className="bar-label">{b.label}</div>
                </div>
              ))}
            </div>
            <div className="ep-lat-list">
              {overview.latency.endpoints.length === 0 ? (
                <div className="muted small">暂无端点延迟样本</div>
              ) : (
                overview.latency.endpoints.slice(0, 6).map((e) => (
                  <div className="ep-lat-row" key={e.endpoint}>
                    <span className="ep-lat-name mono" title={e.endpoint}>{e.endpoint}</span>
                    <div className="ep-lat-track">
                      <div className="ep-lat-fill" style={{ width: `${Math.max(3, (e.p95 / endpointMax) * 100)}%` }} />
                    </div>
                    <span className="ep-lat-val">{fmtMs(e.p95)}</span>
                    <span className="ep-lat-count">×{e.count}</span>
                  </div>
                ))
              )}
            </div>
          </div>
        </div>

        <div className="panel span-8 anomalies-panel">
          <div className="panel-head">
            <div>
              <h3>异常回归告警流</h3>
              <span className="panel-sub">
                {overview.diff_available && overview.diff_summary
                  ? `${overview.diff_summary.regressions} 条活跃回归 · ${overview.diff_summary.breaking} 条破坏性 · ${overview.diff_summary.noise_masked} 条已屏蔽`
                  : '尚未运行 v1 vs v2 差分'}
              </span>
            </div>
            {overview.diff_available && (
              <button className="btn btn-ghost btn-sm" onClick={() => onNavigate('diff')}>
                <IconDiff size={14} /> 打开 Diff Studio
              </button>
            )}
          </div>
          {overview.anomalies.length === 0 ? (
            <EmptyState
              icon={<IconCheck size={22} />}
              title={overview.diff_available ? '未发现活跃回归' : '等待差分回归'}
              description={overview.diff_available ? '当前基线 A 与候选 B 的所有活跃差异均已处理，健康分 ' + k.health_score + '。' : '配置 v1 / v2 目标后发起差分，回归告警将实时显示在这里。'}
              action={
                !overview.diff_available ? (
                  <button className="btn" onClick={() => onNavigate('diff')}>
                    <IconDiff size={15} /> 发起差分
                  </button>
                ) : undefined
              }
            />
          ) : (
            <div className="anomaly-list">
              {overview.anomalies.map((f) => (
                <button className="anomaly-row" key={f.id} onClick={() => onSelectFinding(f)}>
                  <Badge tone={badgeTone(f)}>{f.badge}</Badge>
                  <span className="anomaly-msg">{f.message}</span>
                  <span className="anomaly-path mono">{f.path}</span>
                  <span className="anomaly-meta">
                    #{f.exchange_seq} {f.method} {f.request_path}
                  </span>
                </button>
              ))}
            </div>
          )}
        </div>

        <div className="panel span-4 actions-panel">
          <div className="panel-head">
            <div>
              <h3>一键操作</h3>
              <span className="panel-sub">数字孪生回放与契约导出</span>
            </div>
          </div>
          <div className="action-stack">
            {running ? (
              <button className="btn btn-danger" onClick={onReplayStop} disabled={busy === 'replay'}>
                <IconPause size={15} /> 停止内嵌回放
              </button>
            ) : (
              <button className="btn btn-primary" onClick={onReplayStart} disabled={busy === 'replay'}>
                <IconPlay size={15} /> 启动内嵌回放
              </button>
            )}
            <button className="btn" onClick={onRunDiff} disabled={busy === 'diff'}>
              <IconDiff size={15} /> {busy === 'diff' ? '差分运行中…' : '发起差分回归'}
            </button>
            <button className="btn" onClick={onExport}>
              <IconExport size={15} /> 导出 OpenAPI / pytest / k6
            </button>
          </div>
          <div className="quick-links">
            <button className="quick-link" onClick={() => onNavigate('graph')}>
              <IconGraph size={15} /> 因果 DAG / FSM
            </button>
            <button className="quick-link" onClick={() => onNavigate('traffic')}>
              <IconTraffic size={15} /> 瀑布流 / 流式播放器
            </button>
            <button className="quick-link" onClick={() => onNavigate('chaos')}>
              <IconChaos size={15} /> 混沌工程控制台
            </button>
          </div>
          <div className="replay-state">
            <span className={`dot ${running ? 'dot-live' : 'dot-idle'}`} />
            <span className="mono small">{running ? replayUrl || '回放运行中' : '回放未启动'}</span>
          </div>
          <div className="session-facts">
            <div><span>会话 ID</span><span className="mono" title={overview.session.id}>{shortId(overview.session.id, 16)}</span></div>
            <div><span>差分状态</span><span>{sessionInfo?.diff_status || 'idle'}</span></div>
            <div><span>差分目标</span><span className="mono ellipsis" title={`${sessionInfo?.targets.a || '—'} → ${sessionInfo?.targets.b || '—'}`}>{sessionInfo?.targets.a || '—'} → {sessionInfo?.targets.b || '—'}</span></div>
          </div>
        </div>
      </section>
    </div>
  );
}

function IconLayersMini() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M12 3l9 5-9 5-9-5 9-5z" />
      <path d="M3 12l9 5 9-5" />
      <path d="M3 16l9 5 9-5" />
    </svg>
  );
}
