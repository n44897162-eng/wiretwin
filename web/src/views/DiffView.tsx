import { useEffect, useMemo, useRef, useState } from 'react';
import { apiDownload } from '../api';
import { Badge, EmptyState, ErrorPanel, JsonCode, MethodBadge, Skeleton, StatusBadge } from '../components';
import { JsonCompareTree } from '../JsonCompare';
import { IconAlert, IconDiff, IconPlay, IconRefresh } from '../icons';
import type { DiffComparison, DiffFinding, DiffPayload, NoiseRule, SessionInfo } from '../types';
import { badgeTone, compactValue, fmtMs, fmtNumber, isObject, prettyValue } from '../util';
import { getLocale, t } from '../i18n';

interface Props {
  diff: DiffPayload | null;
  sessionInfo: SessionInfo | null;
  loading: boolean;
  error: string | null;
  busy: boolean;
  selectedFindingId: string | null;
  onSelectFinding: (f: DiffFinding | null) => void;
  onRunDiff: (a: string, b: string, rounds: number) => Promise<void>;
  onToggleNoise: (path: string, action: 'ignore' | 'strong' | 'auto') => Promise<void>;
  onRetry: () => void;
  notify?: (text: string, kind?: 'info' | 'error' | 'ok') => void;
}

type DiffMode = 'split' | 'unified';

export function DiffView({ diff, sessionInfo, loading, error, busy, selectedFindingId, onSelectFinding, onRunDiff, onToggleNoise, onRetry, notify }: Props) {
  const [targetA, setTargetA] = useState(diff?.targets.a || sessionInfo?.targets.a || '');
  const [targetB, setTargetB] = useState(diff?.targets.b || sessionInfo?.targets.b || '');
  const [rounds, setRounds] = useState(diff?.rounds || sessionInfo?.rounds || 10);
  const [mode, setMode] = useState<DiffMode>(() => {
    try {
      return localStorage.getItem('wt.diffMode') === 'unified' ? 'unified' : 'split';
    } catch {
      return 'split';
    }
  });
  const [breakingOnly, setBreakingOnly] = useState(false);
  const [showMasked, setShowMasked] = useState(false);
  const [latencyOnly, setLatencyOnly] = useState(false);
  const [q, setQ] = useState('');
  const [category, setCategory] = useState('all');
  const [compareId, setCompareId] = useState<number | null>(null);
  const [pendingNoise, setPendingNoise] = useState<string | null>(null);
  const paneARef = useRef<HTMLDivElement>(null);
  const paneBRef = useRef<HTMLDivElement>(null);
  const syncLock = useRef<'a' | 'b' | null>(null);

  useEffect(() => {
    if (diff?.targets.a && diff.targets.a !== targetA) setTargetA(diff.targets.a);
    if (diff?.targets.b && diff.targets.b !== targetB) setTargetB(diff.targets.b);
    if (diff?.rounds && diff.rounds !== rounds) setRounds(diff.rounds);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [diff?.targets.a, diff?.targets.b, diff?.rounds]);

  useEffect(() => {
    try {
      localStorage.setItem('wt.diffMode', mode);
    } catch {
      /* ignore */
    }
  }, [mode]);

  const result = diff?.result || null;
  const active = result?.findings || [];
  const masked = result?.masked || [];
  const allFindings = result?.all_findings || [];
  const comparisons = result?.comparisons || [];
  const latency = result?.latency || [];
  const rules: NoiseRule[] = result?.rules || sessionInfo?.rules || [];
  const maskedIds = useMemo(() => new Set(masked.map((f) => f.id)), [masked]);
  const rulesByPath = useMemo(() => {
    const m = new Map<string, NoiseRule>();
    rules.forEach((r) => m.set((r.path || '').toLowerCase(), r));
    return m;
  }, [rules]);

  const categories = useMemo(() => {
    const set = new Set<string>();
    [...active, ...masked].forEach((f) => set.add(f.category));
    return Array.from(set).sort();
  }, [active, masked]);

  const visible = useMemo(() => {
    const base = showMasked ? [...active, ...masked] : active;
    const needle = q.trim().toLowerCase();
    return base.filter((f) => {
      if (breakingOnly && !f.breaking) return false;
      if (latencyOnly && !f.latency) return false;
      if (category !== 'all' && f.category !== category) return false;
      if (needle) {
        const hay = `${f.path} ${f.message} ${f.method || ''} ${f.request_path || ''} ${f.badge} ${f.category}`.toLowerCase();
        if (!hay.includes(needle)) return false;
      }
      return true;
    });
  }, [active, masked, showMasked, breakingOnly, latencyOnly, category, q]);

  const resultKey = result ? `${result.session_id}|${result.generated_at}|${result.target_a}|${result.target_b}` : '';
  useEffect(() => {
    setCompareId(null);
  }, [resultKey]);

  const selectedComparison = useMemo(() => {
    if (comparisons.length === 0) return null;
    if (compareId !== null) {
      const found = comparisons.find((c) => c.exchange_id === compareId);
      if (found) return found;
    }
    return comparisons.find((c) => active.some((f) => f.exchange_id === c.exchange_id)) || comparisons.find((c) => allFindings.some((f) => f.exchange_id === c.exchange_id)) || comparisons[0];
  }, [comparisons, compareId, active, allFindings]);

  useEffect(() => {
    if (selectedFindingId) {
      const f = allFindings.find((x) => x.id === selectedFindingId);
      if (f && f.exchange_id) setCompareId(f.exchange_id);
    }
  }, [selectedFindingId, allFindings]);

  useEffect(() => {
    if (!selectedFindingId) return;
    const el = document.getElementById(`finding-${selectedFindingId}`);
    if (el) el.scrollIntoView({ block: 'nearest' });
  }, [selectedFindingId, visible.length]);

  const comparisonFindings = useMemo(() => {
    if (!selectedComparison) return [] as DiffFinding[];
    return allFindings.filter((f) => f.exchange_id === selectedComparison.exchange_id && f.path.startsWith('$'));
  }, [allFindings, selectedComparison]);

  const activeChangedPaths = useMemo(() => {
    const set = new Set<string>();
    if (selectedComparison) {
      active
        .filter((f) => f.exchange_id === selectedComparison.exchange_id && f.path.startsWith('$'))
        .forEach((f) => set.add(f.path));
    }
    return set;
  }, [active, selectedComparison]);

  const activeCountByExchange = useMemo(() => {
    const m = new Map<number, number>();
    active.forEach((f) => m.set(f.exchange_id, (m.get(f.exchange_id) || 0) + 1));
    return m;
  }, [active]);

  const toggleNoise = async (f: DiffFinding, isMasked: boolean) => {
    if (pendingNoise) return;
    const rule = rulesByPath.get((f.path || '').toLowerCase());
    let action: 'ignore' | 'strong' | 'auto';
    if (isMasked) action = 'strong';
    else if (rule?.action === 'strong') action = 'auto';
    else action = 'ignore';
    setPendingNoise(f.path);
    try {
      await onToggleNoise(f.path, action);
    } finally {
      setPendingNoise(null);
    }
  };

  const submitRun = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!Number.isInteger(rounds) || rounds < 1 || rounds > 50) {
      notify?.(t("轮数需为 1–50 的整数"), 'error');
      return;
    }
    await onRunDiff(targetA.trim(), targetB.trim(), rounds);
  };

  if (loading && !diff) return <div className="view diff-view"><Skeleton height={120} radius={14} /><div style={{ height: 14 }} /><Skeleton height={280} radius={14} /></div>;
  if (error && !diff) return <ErrorPanel message={error} onRetry={onRetry} />;

  const status = diff?.status || 'idle';
  const s = result?.summary;
  const latencyRows = latencyOnly ? latency.filter((l) => l.significant) : latency;
  const healthTone = s ? (s.health_score >= 80 ? 'good' : s.health_score >= 50 ? 'warn' : 'bad') : 'idle';

  return (
    <div className="view diff-view">
      <div className="view-head">
        <div>
          <div className="eyebrow">SEMANTIC DIFF STUDIO</div>
          <h1>{t("v1 vs v2 语义差分回归")}</h1>
          <p className="view-sub">{t("ID 映射归一化 · JSON 语义 Diff · SSE 文本重组 / WS 帧比对 · Mann-Whitney U 延迟检验 · 噪声规则实时重算。")}</p>
        </div>
        <div className="view-head-actions">
          <div className="seg-control">
            <button className={mode === 'split' ? 'active' : ''} onClick={() => setMode('split')}>Side-by-Side</button>
            <button className={mode === 'unified' ? 'active' : ''} onClick={() => setMode('unified')}>Unified</button>
          </div>
        </div>
      </div>

      {error && <div className="inline-error">{error}</div>}

      <section className={`diff-summary-card tone-${healthTone}`}>
        <div className="diff-health">
          <div className={`health-num health-${healthTone}`}>{s ? s.health_score : '—'}</div>
          <div>
            <div className="health-label">{t("回归健康分")}</div>
            <div className="health-sub">
              {result ? (
                <>{t("退出码 ")}<span className="mono">{s?.exit_code}</span> · {s?.rounds} {t(" 轮重放 · p < ")}{s?.p_value_threshold}</>
              ) : (
                t("等待差分结果")
              )}
            </div>
          </div>
        </div>
        <div className="diff-stat-grid">
          <div className="dstat dstat-bad"><span>{t("活跃回归")}</span><b>{s ? s.regressions : 0}</b></div>
          <div className="dstat dstat-bad"><span>{t("破坏性变更")}</span><b>{s ? s.breaking : 0}</b></div>
          <div className="dstat"><span>{t("类型漂移")}</span><b>{s ? s.type_drifts : 0}</b></div>
          <div className="dstat"><span>{t("Schema 破坏")}</span><b>{s ? s.schema_breaks : 0}</b></div>
          <div className="dstat"><span>{t("值变更")}</span><b>{s ? s.value_changes : 0}</b></div>
          <div className="dstat"><span>{t("状态码变更")}</span><b>{s ? s.status_changes : 0}</b></div>
          <div className="dstat"><span>{t("编码/流破坏")}</span><b>{s ? s.encoding_corruptions : 0}</b></div>
          <div className="dstat"><span>{t("延迟/ TTFT")}</span><b>{s ? s.latency_regressions + s.ttft_regressions : 0}</b></div>
          <div className="dstat dstat-noise"><span>{t("噪声已屏蔽")}</span><b>{s ? s.noise_masked : 0}</b></div>
          <div className="dstat dstat-noise"><span>{t("噪声字段")}</span><b>{s ? s.noise_fields : 0}</b></div>
        </div>
        <form className="diff-target-form" onSubmit={submitRun}>
          <div className="target-field">
            <label htmlFor="diff-a">{t("Target A · 基线")}</label>
            <input id="diff-a" className="mono" value={targetA} onChange={(e) => setTargetA(e.target.value)} placeholder="http://127.0.0.1:18101" />
          </div>
          <div className="target-field">
            <label htmlFor="diff-b">{t("Target B · 候选")}</label>
            <input id="diff-b" className="mono" value={targetB} onChange={(e) => setTargetB(e.target.value)} placeholder="http://127.0.0.1:18102" />
          </div>
          <div className="target-field narrow">
            <label htmlFor="diff-rounds">{t("轮数")}</label>
            <input id="diff-rounds" type="number" min={1} max={50} value={rounds} onChange={(e) => setRounds(Number(e.target.value) || 1)} />
          </div>
          <button className="btn btn-primary" type="submit" disabled={busy || !targetA.trim() || !targetB.trim()}>
            {busy || status === 'running' ? <IconRefresh size={15} className="spin" /> : <IconPlay size={15} />}
            {busy || status === 'running' ? t("差分运行中…") : result ? t("重新运行差分") : t("发起差分")}
          </button>
        </form>
        {diff?.error && status === 'error' && <div className="diff-error-banner"><IconAlert size={15} /> {diff.error}</div>}
      </section>

      {!result ? (
        <section className="panel diff-empty">
          <EmptyState
            icon={<IconDiff size={28} />}
            title={t("尚未生成差分结果")}
            description={status === 'running' ? t("正在对基线 A 与候选 B 执行多轮重放与语义对比…") : diff?.error ? t("差分失败：{0}", [diff.error]) : t("填写上方 Target A / Target B 地址后点击“发起差分”。Studio 会自动执行多轮回放、ID 归一化、SSE/WS 语义比对与统计检验。")}
            action={status === 'running' ? <Skeleton height={160} radius={12} style={{ width: 520 }} /> : undefined}
          />
        </section>
      ) : (
        <>
          <div className="diff-toolbar panel">
            <div className="filter-pills">
              <button className={`pill ${!breakingOnly && !showMasked && !latencyOnly && category === 'all' ? 'active' : ''}`} onClick={() => { setBreakingOnly(false); setShowMasked(false); setLatencyOnly(false); setCategory('all'); setQ(''); }}>
                {t("全部 ")}<span className="pill-count">{active.length}</span>
              </button>
              <button className={`pill pill-danger ${breakingOnly ? 'active' : ''}`} onClick={() => setBreakingOnly((v) => !v)}>
                {t("仅看破坏性变更 ")}<span className="pill-count">{active.filter((f) => f.breaking).length}</span>
              </button>
              <button className={`pill pill-noise ${showMasked ? 'active' : ''}`} onClick={() => setShowMasked((v) => !v)}>
                {t("含噪声字段 ")}<span className="pill-count">{masked.length}</span>
              </button>
              <button className={`pill pill-warn ${latencyOnly ? 'active' : ''}`} onClick={() => setLatencyOnly((v) => !v)}>
                {t("仅看延迟退化 ")}<span className="pill-count">{active.filter((f) => f.latency).length}</span>
              </button>
            </div>
            <div className="diff-toolbar-right">
              <select value={category} onChange={(e) => setCategory(e.target.value)} aria-label={t("按类别筛选")}>
                <option value="all">{t("所有类别")}</option>
                {categories.map((c) => <option key={c} value={c}>{c}</option>)}
              </select>
              <div className="search-box">
                <input value={q} onChange={(e) => setQ(e.target.value)} placeholder={t("搜索路径 / 消息 / 端点…")} aria-label={t("搜索差分结果")} />
              </div>
            </div>
          </div>

          <section className="panel compare-panel">
            <div className="panel-head">
              <div>
                <h3>{t("双栏 JSON 语义对比")}</h3>
                <span className="panel-sub">
                  {selectedComparison ? (
                    <>#{selectedComparison.exchange_seq} <MethodBadge method={selectedComparison.method} /> <span className="mono">{selectedComparison.request_path}</span></>
                  ) : (
                    t("选择一个交换查看响应体")
                  )}
                </span>
              </div>
              <div className="compare-meta">
                {selectedComparison && (
                  <>
                    <span>{t("状态 ")}<StatusBadge status={selectedComparison.a_status} /> → <StatusBadge status={selectedComparison.b_status} /></span>
                    <span>{t("中位延迟 ")}<b>{fmtMs(selectedComparison.median_duration_a_ms)}</b> → <b>{fmtMs(selectedComparison.median_duration_b_ms)}</b></span>
                    {selectedComparison.has_stream && (
                      <span>{t("流终止 ")}<Badge tone={selectedComparison.stream_done_a ? 'ok' : 'warn'}>{selectedComparison.stream_done_a ? 'A✓' : 'A✗'}</Badge> <Badge tone={selectedComparison.stream_done_b ? 'ok' : 'bad'}>{selectedComparison.stream_done_b ? 'B✓' : 'B✗'}</Badge></span>
                    )}
                  </>
                )}
              </div>
            </div>
            <div className="compare-chips">
              {comparisons.map((c) => {
                const cnt = activeCountByExchange.get(c.exchange_id) || 0;
                return (
                  <button key={c.exchange_id} className={`compare-chip ${selectedComparison?.exchange_id === c.exchange_id ? 'active' : ''} ${cnt > 0 ? 'has-diff' : ''}`} onClick={() => setCompareId(c.exchange_id)}>
                    <span className="mono">#{c.exchange_seq}</span>
                    <span className={`mini-method method-${c.method.toLowerCase()}`}>{c.method}</span>
                    <span className="mono chip-path">{c.template || c.request_path}</span>
                    {cnt > 0 && <span className="chip-count">{cnt}</span>}
                  </button>
                );
              })}
            </div>
            {selectedComparison ? (
              mode === 'split' ? (
                <div className="split-diff">
                  <div className="diff-pane pane-a">
                    <div className="pane-head">
                      <span><i className="pane-dot dot-a" /> {t(" A · 基线")}</span>
                      <span className="mono muted">status {selectedComparison.a_status} · {selectedComparison.a_body !== undefined ? 'body' : selectedComparison.a_text ? 'text' : 'empty'}</span>
                    </div>
                    <div
                      className="pane-scroll"
                      ref={paneARef}
                      onScroll={(e) => {
                        if (syncLock.current === 'b') { syncLock.current = null; return; }
                        syncLock.current = 'a';
                        const a = e.currentTarget;
                        const b = paneBRef.current;
                        if (b) b.scrollTop = (a.scrollTop / Math.max(1, a.scrollHeight - a.clientHeight)) * (b.scrollHeight - b.clientHeight);
                      }}
                    >
                      {selectedComparison.a_body !== undefined ? (
                        <JsonCompareTree value={selectedComparison.a_body} changed={activeChangedPaths} side="a" />
                      ) : selectedComparison.a_text ? (
                        <pre className="raw-pre mono">{selectedComparison.a_text}</pre>
                      ) : (
                        <div className="jt-missing">{t("（A 侧无响应体）")}</div>
                      )}
                    </div>
                  </div>
                  <div className="diff-pane pane-b">
                    <div className="pane-head">
                      <span><i className="pane-dot dot-b" /> {t(" B · 候选")}</span>
                      <span className="mono muted">status {selectedComparison.b_status} · {selectedComparison.b_body !== undefined ? 'body' : selectedComparison.b_text ? 'text' : 'empty'}</span>
                    </div>
                    <div
                      className="pane-scroll"
                      ref={paneBRef}
                      onScroll={(e) => {
                        if (syncLock.current === 'a') { syncLock.current = null; return; }
                        syncLock.current = 'b';
                        const b = e.currentTarget;
                        const a = paneARef.current;
                        if (a) a.scrollTop = (b.scrollTop / Math.max(1, b.scrollHeight - b.clientHeight)) * (a.scrollHeight - a.clientHeight);
                      }}
                    >
                      {selectedComparison.b_body !== undefined ? (
                        <JsonCompareTree value={selectedComparison.b_body} changed={activeChangedPaths} side="b" />
                      ) : selectedComparison.b_text ? (
                        <pre className="raw-pre mono">{selectedComparison.b_text}</pre>
                      ) : (
                        <div className="jt-missing">{t("（B 侧无响应体）")}</div>
                      )}
                    </div>
                  </div>
                </div>
              ) : (
                <div className="unified-diff">
                  {comparisonFindings.length === 0 ? (
                    <div className="muted small unified-none">{t("该交换在语义层面无差异；未变更 JSON 子树保持折叠。")}</div>
                  ) : (
                    comparisonFindings.map((f) => (
                      <div className={`ud-block ${f.noise_classified ? 'is-noise' : ''}`} key={f.id}>
                        <div className="ud-head"><Badge tone={badgeTone(f)}>{f.badge}</Badge> <span className="mono">{f.path}</span> <span className="muted small">{f.message}</span></div>
                        {f.a !== undefined && <pre className="ud-line ud-a mono">- {typeof f.a === 'string' ? f.a : JSON.stringify(f.a)}</pre>}
                        {f.b !== undefined && <pre className="ud-line ud-b mono">+ {typeof f.b === 'string' ? f.b : JSON.stringify(f.b)}</pre>}
                      </div>
                    ))
                  )}
                  <details className="unified-context">
                    <summary>{t("展开 A 基线 JSON 上下文（未变更子树默认折叠）")}</summary>
                    <JsonCompareTree value={selectedComparison.a_body} changed={activeChangedPaths} side="a" />
                  </details>
                  <details className="unified-context">
                    <summary>{t("展开 B 候选 JSON 上下文（未变更子树默认折叠）")}</summary>
                    <JsonCompareTree value={selectedComparison.b_body} changed={activeChangedPaths} side="b" />
                  </details>
                </div>
              )
            ) : (
              <EmptyState title={t("没有可对比的交换")} description={t("差分结果中不包含比较样本。")} />
            )}
          </section>

          <section className="diff-findings-section">
            <div className="section-head-row">
              <div>
                <h2>{t("语义差异明细")}</h2>
                <span className="muted small">{t("显示 ")}{visible.length} {t(" 条 · 每个字段旁可即时标记/取消噪声并重算回归结论")}</span>
              </div>
              <div className="muted small">{t("点击任意行联动右侧 Inspector")}</div>
            </div>
            {visible.length === 0 ? (
              <div className="panel">
                <EmptyState title={showMasked || breakingOnly || latencyOnly || q || category !== 'all' ? t("没有符合筛选条件的差异") : t("未发现活跃回归")} description={showMasked ? t("当前筛选条件下没有差异记录。") : t("可切换“含噪声字段”查看被分类器屏蔽的差异，或调整筛选条件。")} />
              </div>
            ) : (
              <div className="finding-list">
                {visible.map((f) => {
                  const isMasked = maskedIds.has(f.id) || f.noise_classified;
                  const rule = rulesByPath.get((f.path || '').toLowerCase());
                  const selected = selectedFindingId === f.id;
                  let btnLabel = t("标记为噪声");
                  let btnTitle = t("忽略该路径差异并实时重算健康分");
                  if (isMasked) { btnLabel = t("取消噪声"); btnTitle = t("添加 strong 规则强制校验该字段，取消噪声屏蔽"); }
                  else if (rule?.action === 'strong') { btnLabel = t("恢复自动"); btnTitle = t("移除 strong 规则，恢复自动噪声分类"); }
                  return (
                    <article
                      key={f.id}
                      id={`finding-${f.id}`}
                      className={`finding-card ${selected ? 'selected' : ''} ${isMasked ? 'is-masked' : ''} ${f.breaking ? 'is-breaking' : ''}`}
                      onClick={() => onSelectFinding(f)}
                    >
                      <div className="finding-top">
                        <Badge tone={badgeTone(f)}>{f.badge}</Badge>
                        <span className="mono finding-path">{f.path}</span>
                        {f.breaking && !isMasked && <Badge tone="break">BREAKING</Badge>}
                        {rule && <Badge tone={rule.action === 'strong' ? 'ok' : 'noise'}>{t("规则: ")}{rule.action}</Badge>}
                        <span className="finding-exchange">
                          #{f.exchange_seq} {f.method} <span className="mono">{f.request_path}</span>
                        </span>
                        <button
                          className={`btn btn-sm noise-toggle ${isMasked ? 'btn-ghost' : ''}`}
                          disabled={pendingNoise === f.path}
                          title={btnTitle}
                          onClick={(e) => { e.stopPropagation(); void toggleNoise(f, isMasked); }}
                        >
                          {pendingNoise === f.path ? t("重算中…") : btnLabel}
                        </button>
                      </div>
                      <div className="finding-msg">{f.message}</div>
                      {mode === 'split' ? (
                        <div className="finding-values split-values">
                          <div className="val-box val-a">
                            <div className="val-head"><span>{t("A · 基线")}</span></div>
                            <ValueBlock value={f.a} />
                          </div>
                          <div className="val-box val-b">
                            <div className="val-head"><span>{t("B · 候选")}</span></div>
                            <ValueBlock value={f.b} />
                          </div>
                        </div>
                      ) : (
                        <div className="finding-values unified-values">
                          <pre className="ud-line ud-a mono">- {linesOf(f.a).map((l, i) => <span key={i}>{i > 0 ? '\n  ' : ''}{l}</span>)}</pre>
                          <pre className="ud-line ud-b mono">+ {linesOf(f.b).map((l, i) => <span key={i}>{i > 0 ? '\n  ' : ''}{l}</span>)}</pre>
                        </div>
                      )}
                    </article>
                  );
                })}
              </div>
            )}
          </section>

          <section className="panel latency-stats-panel">
            <div className="panel-head">
              <div>
                <h3>{t("延迟统计检验（Mann-Whitney U）")}</h3>
                <span className="panel-sub">{t("P95 回归需同时满足 p < 0.05 与阈值 ")}{result.latency_threshold_ms}ms / TTFT {result.ttft_threshold_ms}ms</span>
              </div>
              <Badge tone={latency.some((l) => l.significant) ? 'latency' : 'ok'}>{latency.filter((l) => l.significant).length} {t(" 条显著退化")}</Badge>
            </div>
            {latencyRows.length === 0 ? (
              <EmptyState title={t("暂无延迟统计样本")} description={latencyOnly ? t("当前没有显著的延迟退化。") : t("差分未采集到延迟样本。")} />
            ) : (
              <div className="table-scroll">
                <table className="data-table latency-table">
                  <thead>
                    <tr>
                      <th>{t("类型")}</th>
                      <th>{t("方法")}</th>
                      <th>{t("端点 / 路径")}</th>
                      <th className="num">n A / B</th>
                      <th className="num">P95 A</th>
                      <th className="num">P95 B</th>
                      <th className="num">Δ P95</th>
                      <th className="num">{t("p 值")}</th>
                      <th>{t("结论")}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {latencyRows.map((l) => (
                      <tr
                        key={l.id}
                        className={l.significant ? 'row-warn' : ''}
                        onClick={() => {
                          const f = allFindings.find((x) => x.id === l.finding_id) || active.find((x) => x.latency && x.path === `${l.kind === 'ttft' ? 'ttft' : 'latency'}:p95:${l.method} ${l.path}`);
                          if (f) onSelectFinding(f);
                        }}
                      >
                        <td><Badge tone={l.kind === 'ttft' ? 'latency' : 'latency'}>{l.kind === 'ttft' ? 'TTFT' : 'LATENCY'}</Badge></td>
                        <td><MethodBadge method={l.method} /></td>
                        <td className="mono">{l.path}</td>
                        <td className="num mono">{l.n_a} / {l.n_b}</td>
                        <td className="num mono">{fmtMs(l.p95_a_ms)}</td>
                        <td className="num mono">{fmtMs(l.p95_b_ms)}</td>
                        <td className={`num mono ${l.delta_p95_ms > 0 ? 'delta-bad' : 'delta-ok'}`}>{l.delta_p95_ms > 0 ? '+' : ''}{fmtMs(l.delta_p95_ms)}</td>
                        <td className="num mono">{l.p_value < 0.0001 ? '<0.0001' : l.p_value.toFixed(4)}</td>
                        <td>{l.significant ? <Badge tone="latency">{t("显著退化")}</Badge> : <Badge tone="ok">{t("无显著差异")}</Badge>}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>

          <section className="diff-rules-row">
            <div className="panel rules-panel">
              <div className="panel-head">
                <div>
                  <h3>{t("实时噪声规则")}</h3>
                  <span className="panel-sub">{rules.length} {t(" 条规则 · 修改后立即重算健康分与退出码")}</span>
                </div>
                <button className="btn btn-sm" title={t("下载当前噪声规则 YAML，可直接用于 diff --rules")} onClick={() => { void apiDownload('/api/rules/export', undefined, '.wiretwin-rules.yaml').then(() => notify?.(t("已导出噪声规则 YAML"), 'ok')).catch((err) => notify?.(t("导出噪声规则失败：") + (err instanceof Error ? err.message : String(err)), 'error')); }}>{t("导出 .wiretwin-rules.yaml")}</button>
              </div>
              {rules.length === 0 ? (
                <div className="muted small">{t("当前没有显式覆盖规则（自动噪声分类器仍生效）。在任意差异旁点击“标记为噪声”即可创建 ignore 规则；对已屏蔽差异点击“取消噪声”创建 strong 规则。")}</div>
              ) : (
                <div className="rule-chips">
                  {rules.map((r) => (
                    <span key={`${r.path}-${r.action}`} className={`rule-chip ${r.action === 'strong' ? 'strong' : ''}`}>
                      <span className="mono">{r.path}</span>
                      <Badge tone={r.action === 'strong' ? 'ok' : 'noise'}>{r.action}</Badge>
                      <button className="rule-remove" title={t("移除规则")} disabled={pendingNoise === r.path} onClick={async () => { setPendingNoise(r.path); try { await onToggleNoise(r.path, 'auto'); } finally { setPendingNoise(null); } }}>✕</button>
                    </span>
                  ))}
                </div>
              )}
            </div>
            <div className="panel notes-panel">
              <div className="panel-head"><div><h3>{t("差分引擎说明")}</h3><span className="panel-sub">{t("本次运行的归一化与统计口径")}</span></div></div>
              <ul className="notes-list">
                {(result.notes || []).map((n, i) => <li key={i}>{n}</li>)}
                <li>{t("目标：")}<span className="mono">{result.target_a}</span> → <span className="mono">{result.target_b}</span></li>
                <li>{t("生成时间：")}{result.generated_at ? new Date(result.generated_at).toLocaleString(getLocale(), { hour12: false }) : '—'} · epsilon {result.epsilon}</li>
              </ul>
            </div>
          </section>
        </>
      )}
    </div>
  );
}

function ValueBlock({ value }: { value: unknown }) {
  if (value === undefined) return <div className="val-missing">{t("（缺失）")}</div>;
  if (value === null) return <pre className="val-pre mono">null</pre>;
  if (typeof value === 'string') {
    if (value === '') return <pre className="val-pre mono">""</pre>;
    return <pre className="val-pre mono">{value}</pre>;
  }
  if (isObject(value) || Array.isArray(value)) {
    return <JsonCode text={JSON.stringify(value, null, 2)} className="val-json" />;
  }
  return <pre className="val-pre mono">{String(value)}</pre>;
}

function linesOf(v: unknown): string[] {
  if (v === undefined) return [t("（缺失）")];
  if (typeof v === 'string') return v.split('\n');
  if (isObject(v) || Array.isArray(v)) return prettyValue(v).split('\n');
  return [String(v)];
}
