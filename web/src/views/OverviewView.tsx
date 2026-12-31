import { useCallback, useEffect, useRef, useState } from 'react';
import { apiGet } from '../api';
import { Badge, Donut, EmptyState, ErrorPanel, Sparkline, ViewSkeleton } from '../components';
import { IconActivity, IconChaos, IconCheck, IconDiff, IconExport, IconGraph, IconHelp, IconPause, IconPlay, IconRefresh, IconTraffic } from '../icons';
import type { DiffFinding, Overview, ReplayInfo, SessionInfo, TrendsPayload, ViewKey } from '../types';
import { badgeTone, fmtMs, fmtNumber, shortId } from '../util';
import { getLocale, t } from '../i18n';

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
  onOpenGuide: () => void;
  onReplayStart: () => void;
  onReplayStop: () => void;
  onRunDiff: () => void;
  onRefresh: () => void;
}

export function OverviewView(props: Props) {
  const { overview, sessionInfo, replay, loading, error, busy, onRetry, onNavigate, onSelectFinding, onExport, onOpenGuide, onReplayStart, onReplayStop, onRunDiff, onRefresh } = props;
  const [trends, setTrends] = useState<TrendsPayload | null>(null);
  const [guideDismissed, setGuideDismissed] = useState(() => {
    try {
      return localStorage.getItem('wt.guideDismissed') === '1';
    } catch {
      return false;
    }
  });
  const dismissGuide = () => {
    setGuideDismissed(true);
    try {
      localStorage.setItem('wt.guideDismissed', '1');
    } catch {
      /* ignore */
    }
  };
  const [trendsErr, setTrendsErr] = useState<string | null>(null);
  const [trendNonce, setTrendNonce] = useState(0);
  const trendsSeq = useRef(0);
  const loadTrends = useCallback(async () => {
    const seq = ++trendsSeq.current;
    try {
      const data = await apiGet<TrendsPayload>('/api/trends');
      if (seq !== trendsSeq.current) return;
      setTrends(data);
      setTrendsErr(null);
    } catch (err) {
      if (seq !== trendsSeq.current) return;
      setTrendsErr(err instanceof Error ? err.message : String(err));
    }
  }, []);
  useEffect(() => {
    void loadTrends();
    return () => {
      trendsSeq.current++;
    };
  }, [loadTrends, overview?.session.id, overview?.kpis.health_score, trendNonce]);
  if (loading && !overview) return <ViewSkeleton />;
  if (error && !overview) return <ErrorPanel message={error} onRetry={onRetry} />;
  if (!overview) return <EmptyState title={t("暂无会话数据")} description={t("使用 wiretwin record 录制或导入 HAR 后打开会话。")} />;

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
          <h1>{t("会话总览与健康报告")}</h1>
          <p className="view-sub">
            {t("会话 ")}<span className="mono">{overview.session.name}</span> {t(" · 来源 ")}<span className="mono">{overview.session.source}</span> {t(" · 生成于")}{' '}
            {sessionInfo?.analysis_generated_at ? new Date(sessionInfo.analysis_generated_at).toLocaleString(getLocale(), { hour12: false }) : '—'}
          </p>
        </div>
        <div className="view-head-actions">
          <button className="btn btn-ghost" onClick={onRefresh} title={t("刷新会话数据")}>
            <IconRefresh size={15} /> {t(" 刷新")}</button>
          <button className="btn" onClick={onExport}>
            <IconExport size={15} /> {t(" 导出契约")}</button>
        </div>
      </div>

      {error && <div className="inline-error">{t("刷新失败：")}{error}</div>}

      {!guideDismissed && (
        <section className="overview-guide" aria-label={t("快速上手")}>
          <div className="overview-guide-copy">
            <span className="kpi-ico tone-blue"><IconHelp size={16} /></span>
            <div>
              <b>{t("第一次使用 WireTwin Studio？")}</b>
              <p className="muted small">{t("按「采集会话 → 看懂流量 → 语义差分 → 复现与导出」四步完成一次回归验证；功能指南会解释每个视图的用途与推荐操作。")}</p>
            </div>
          </div>
          <div className="overview-guide-actions">
            <button className="btn btn-sm btn-primary" onClick={onOpenGuide}><IconHelp size={14} /> {t(" 查看功能指南")}</button>
            <button className="btn btn-sm btn-ghost" onClick={dismissGuide}>{t("不再显示")}</button>
          </div>
        </section>
      )}

      <section className="bento-grid" aria-label={t("核心指标")}>
        <div className="kpi-card span-3">
          <div className="kpi-top">
            <span className="kpi-label">{t("总请求数")}</span>
            <span className="kpi-ico tone-blue">
              <IconActivity size={16} />
            </span>
          </div>
          <div className="kpi-value">{fmtNumber(k.requests)}</div>
          <div className="kpi-foot">
            <span className="kpi-sub">{t("已录制交换")}</span>
            <Sparkline values={sparkReq} color="var(--accent)" width={110} height={34} />
          </div>
        </div>
        <div className="kpi-card span-3">
          <div className="kpi-top">
            <span className="kpi-label">{t("推导端点数")}</span>
            <span className="kpi-ico tone-purple">
              <IconGraph size={16} />
            </span>
          </div>
          <div className="kpi-value">{fmtNumber(k.endpoints)}</div>
          <div className="kpi-foot">
            <span className="kpi-sub">{t("URL Trie 聚类 + GraphQL AST")}</span>
            <Sparkline values={sparkReq} color="var(--purple)" width={110} height={34} />
          </div>
        </div>
        <div className="kpi-card span-3">
          <div className="kpi-top">
            <span className="kpi-label">{t("因果边数")}</span>
            <span className="kpi-ico tone-green">
              <IconLayersMini />
            </span>
          </div>
          <div className="kpi-value">{fmtNumber(k.causal_edges)}</div>
          <div className="kpi-foot">
            <span className="kpi-sub">{sessionInfo?.analysis_summary.transition_count ?? 0} {t(" 条状态转移")}</span>
            <Sparkline values={sparkP95} color="var(--green)" width={110} height={34} />
          </div>
        </div>
        <div className="kpi-card span-3">
          <div className="kpi-top">
            <span className="kpi-label">{t("回归健康分")}</span>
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
              {k.regressions > 0 ? t("{0} 条活跃回归", [k.regressions]) : t("无活跃回归")} · {k.noise_masked} {t(" 条噪声屏蔽")}</span>
            <Sparkline values={sparkErr} color={healthTone === 'good' ? 'var(--green)' : healthTone === 'warn' ? 'var(--amber)' : 'var(--red)'} width={110} height={34} />
          </div>
        </div>

        <div className="panel span-5 proto-panel">
          <div className="panel-head">
            <div>
              <h3>{t("协议占比")}</h3>
              <span className="panel-sub">{t("按交换协议分布")}</span>
            </div>
          </div>
          {overview.protocols.length === 0 ? (
            <EmptyState title={t("暂无协议数据")} description={t("录制请求后自动统计 HTTP / SSE / WS / gRPC / GraphQL 占比。")} />
          ) : (
            <div className="proto-body">
              <Donut data={overview.protocols} size={156} thickness={20} centerValue={String(k.requests)} centerLabel={t("请求")} />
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
          <div className="status-strip" aria-label={t("状态码分布")}>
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
              <h3>{t("P50 / P95 / P99 延迟分布")}</h3>
              <span className="panel-sub">{t("全会话与端点维度（毫秒）")}</span>
            </div>
            <div className="latency-summary">
              <span>P50 <b>{fmtMs(overview.latency.p50_ms)}</b></span>
              <span>P95 <b>{fmtMs(overview.latency.p95_ms)}</b></span>
              <span>P99 <b>{fmtMs(overview.latency.p99_ms)}</b></span>
            </div>
          </div>
          <div className="latency-body">
            <div className="bar-chart" role="img" aria-label={t("延迟分位柱状图")}>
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
                <div className="muted small">{t("暂无端点延迟样本")}</div>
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
              <h3>{t("异常回归告警流")}</h3>
              <span className="panel-sub">
                {overview.diff_available && overview.diff_summary
                  ? t("{0} 条活跃回归 · {1} 条破坏性 · {2} 条已屏蔽", [overview.diff_summary.regressions, overview.diff_summary.breaking, overview.diff_summary.noise_masked])
                  : t("尚未运行 v1 vs v2 差分")}
              </span>
            </div>
            {overview.diff_available && (
              <button className="btn btn-ghost btn-sm" onClick={() => onNavigate('diff')}>
                <IconDiff size={14} /> {t(" 打开 Diff Studio")}</button>
            )}
          </div>
          {overview.anomalies.length === 0 ? (
            <EmptyState
              icon={<IconCheck size={22} />}
              title={overview.diff_available ? t("未发现活跃回归") : t("等待差分回归")}
              description={overview.diff_available ? t("当前基线 A 与候选 B 的所有活跃差异均已处理，健康分 {0}。", [k.health_score]) : t("配置 v1 / v2 目标后发起差分，回归告警将实时显示在这里。")}
              action={
                !overview.diff_available ? (
                  <button className="btn" onClick={() => onNavigate('diff')}>
                    <IconDiff size={15} /> {t(" 发起差分")}</button>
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
              <h3>{t("一键操作")}</h3>
              <span className="panel-sub">{t("数字孪生回放与契约导出")}</span>
            </div>
          </div>
          <div className="action-stack">
            {running ? (
              <button className="btn btn-danger" onClick={onReplayStop} disabled={busy === 'replay'}>
                <IconPause size={15} /> {t(" 停止内嵌回放")}</button>
            ) : (
              <button className="btn btn-primary" onClick={onReplayStart} disabled={busy === 'replay'}>
                <IconPlay size={15} /> {t(" 启动内嵌回放")}</button>
            )}
            <button className="btn" onClick={onRunDiff} disabled={busy === 'diff'}>
              <IconDiff size={15} /> {busy === 'diff' ? t("差分运行中…") : t("发起差分回归")}
            </button>
            <button className="btn" onClick={onExport}>
              <IconExport size={15} /> {t(" 导出 OpenAPI / pytest / k6")}</button>
          </div>
          <div className="quick-links">
            <button className="quick-link" onClick={() => onNavigate('graph')}>
              <IconGraph size={15} /> {t(" 因果 DAG / FSM")}</button>
            <button className="quick-link" onClick={() => onNavigate('traffic')}>
              <IconTraffic size={15} /> {t(" 瀑布流 / 流式播放器")}</button>
            <button className="quick-link" onClick={() => onNavigate('chaos')}>
              <IconChaos size={15} /> {t(" 混沌工程控制台")}</button>
          </div>
          <div className="replay-state">
            <span className={`dot ${running ? 'dot-live' : 'dot-idle'}`} />
            <span className="mono small">{running ? replayUrl || t("回放运行中") : t("回放未启动")}</span>
          </div>
          <div className="session-facts">
            <div><span>{t("会话 ID")}</span><span className="mono" title={overview.session.id}>{shortId(overview.session.id, 16)}</span></div>
            <div><span>{t("差分状态")}</span><span>{sessionInfo?.diff_status || 'idle'}</span></div>
            <div><span>{t("差分目标")}</span><span className="mono ellipsis" title={`${sessionInfo?.targets.a || '—'} → ${sessionInfo?.targets.b || '—'}`}>{sessionInfo?.targets.a || '—'} → {sessionInfo?.targets.b || '—'}</span></div>
          </div>
        </div>

        <div className="panel span-12 trend-panel">
          <div className="panel-head">
            <div>
              <h3>{t("基线趋势（SQLite 历史）")}</h3>
              <span className="panel-sub">
                {trends?.enabled
                  ? t("{0} 条历史基线 · 连续退化检测窗口 {1} · {2}", [trends.runs.length, trends.check.window, trends.db])
                  : t("使用 --trend-db history.wtdb 启动 Studio，baseline record 与 Studio 差分运行会自动写入历史")}
              </span>
            </div>
            <div className="view-head-actions">
              {trends?.enabled && (
                <Badge tone={trends.check.degraded ? 'bad' : 'ok'}>
                  {trends.check.degraded ? t("连续退化 {0}/{1}", [trends.check.consecutive_degradations, trends.check.window]) : t("基线稳定 · 连续退化 {0}/{1}", [trends.check.consecutive_degradations, trends.check.window])}
                </Badge>
              )}
              <button className="btn btn-ghost btn-sm" onClick={() => { setTrendNonce((n) => n + 1); void loadTrends(); }}><IconRefresh size={14} /> {t(" 刷新趋势")}</button>
            </div>
          </div>
          {trendsErr && <div className="inline-error">{t("趋势加载失败：")}{trendsErr}</div>}
          {!trends ? (
            <div className="muted small">{t("正在读取趋势历史…")}</div>
          ) : !trends.enabled ? (
            <EmptyState title={t("尚未挂载趋势历史库")} description={t("启动时传入 --trend-db history.wtdb，即可在此查看健康分趋势、回归数量与连续退化告警。")} />
          ) : trends.runs.length === 0 ? (
            <EmptyState title={t("暂无历史基线")} description={t("运行 wiretwin baseline record --db history.wtdb --report diff.json，或在 Studio 中运行一次差分。")} />
          ) : (
            <div className="trend-body">
              <div className="trend-summary">
                <div className="trend-spark">
                  <span className="section-label">{t("健康分走势")}</span>
                  <Sparkline values={trends.runs.map((r) => r.health_score)} color={trends.check.degraded ? 'var(--red)' : 'var(--green)'} width={220} height={54} />
                </div>
                <div className="trend-kpis">
                  <div><span>{t("最新健康分")}</span><b>{trends.check.latest_health}/100</b></div>
                  <div><span>{t("健康分变化")}</span><b className={trends.check.delta_health < 0 ? 'trend-down' : trends.check.delta_health > 0 ? 'trend-up' : ''}>{trends.check.delta_health > 0 ? '+' : ''}{trends.check.delta_health}</b></div>
                  <div><span>{t("回归变化")}</span><b className={trends.check.delta_regressions > 0 ? 'trend-down' : trends.check.delta_regressions < 0 ? 'trend-up' : ''}>{trends.check.delta_regressions > 0 ? '+' : ''}{trends.check.delta_regressions}</b></div>
                  <div><span>{t("连续退化")}</span><b>{trends.check.consecutive_degradations} / {trends.check.window}</b></div>
                </div>
                <div className={`trend-verdict ${trends.check.degraded ? 'bad' : 'ok'}`}>
                  {trends.check.degraded
                    ? t("检测到连续退化：{0} 次 >= 窗口 {1}", [trends.check.consecutive_degradations, trends.check.window])
                    : t("基线稳定：连续退化 {0} 次 < 窗口 {1}", [trends.check.consecutive_degradations, trends.check.window])}
                </div>
              </div>
              <div className="trend-table-wrap">
                <table className="trend-table">
                  <thead>
                    <tr><th>#</th><th>{t("时间")}</th><th>{t("健康分")}</th><th>{t("回归")}</th><th>{t("破坏性")}</th><th>{t("LLM 漂移")}</th><th>{t("目标 A → B")}</th></tr>
                  </thead>
                  <tbody>
                    {trends.runs.slice(-8).reverse().map((r) => (
                      <tr key={r.id}>
                        <td className="mono">#{r.id}</td>
                        <td className="mono">{new Date(r.created_at).toLocaleString(getLocale(), { hour12: false })}</td>
                        <td><Badge tone={r.health_score >= 80 ? 'ok' : r.health_score >= 50 ? 'warn' : 'bad'}>{r.health_score}</Badge></td>
                        <td className="mono">{r.regressions}</td>
                        <td className="mono">{r.breaking}</td>
                        <td className="mono">{(r.tool_call_drifts || 0) + (r.finish_reason_changes || 0) + (r.token_inflations || 0)}</td>
                        <td className="mono ellipsis" title={`${r.target_a} → ${r.target_b}`}>{r.target_a} → {r.target_b}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}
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
