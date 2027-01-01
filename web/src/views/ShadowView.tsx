import { useCallback, useEffect, useState } from 'react';
import { apiDownload, apiGet, apiPost } from '../api';
import { Badge, EmptyState, MethodBadge, StatusBadge } from '../components';
import { IconActivity, IconCopy, IconDownload, IconRefresh } from '../icons';
import type { SessionInfo, ShadowStatus } from '../types';
import { copyText, fmtClock, fmtMs } from '../util';
import { t } from '../i18n';

interface Props {
  sessionInfo: SessionInfo | null;
  notify: (text: string, kind?: 'info' | 'error' | 'ok') => void;
}

export function ShadowView({ sessionInfo, notify }: Props) {
  const [status, setStatus] = useState<ShadowStatus>({ running: false });
  const [primary, setPrimary] = useState(sessionInfo?.targets?.a || '');
  const [candidate, setCandidate] = useState(sessionInfo?.targets?.b || '');
  const [listen, setListen] = useState('127.0.0.1:0');
  const [sampleRate, setSampleRate] = useState('1');
  const [maxInflight, setMaxInflight] = useState('4');
  const [maxQueue, setMaxQueue] = useState('512');
  const [dropPolicy, setDropPolicy] = useState<'newest' | 'oldest'>('newest');
  const [mirrorWrites, setMirrorWrites] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [tab, setTab] = useState<'findings' | 'endpoints' | 'recent'>('findings');
  const [showNoise, setShowNoise] = useState(false);

  const loadStatus = useCallback(async () => {
    try {
      const res = await apiGet<ShadowStatus>('/api/shadow/status');
      setStatus(res);
    } catch {
      /* ignore polling error */
    }
  }, []);

  useEffect(() => {
    void loadStatus();
  }, [loadStatus]);

  useEffect(() => {
    if (!primary && sessionInfo?.targets?.a) setPrimary(sessionInfo.targets.a);
    if (!candidate && sessionInfo?.targets?.b) setCandidate(sessionInfo.targets.b);
  }, [sessionInfo?.targets?.a, sessionInfo?.targets?.b, primary, candidate]);

  useEffect(() => {
    const ms = status.running ? 1000 : 4000;
    const timer = window.setInterval(() => { void loadStatus(); }, ms);
    return () => window.clearInterval(timer);
  }, [status.running, loadStatus]);

  const startShadow = async () => {
    if (!primary.trim() || !candidate.trim()) {
      setError(t("请填写 Primary 与 Candidate 上游地址"));
      return;
    }
    const sr = Number(sampleRate);
    const mi = Number(maxInflight);
    const mq = Number(maxQueue);
    if (!Number.isFinite(sr) || sr <= 0 || sr > 1) {
      setError(t("采样率必须在 (0, 1] 之间"));
      return;
    }
    if (!Number.isInteger(mi) || mi < 1 || mi > 64) {
      setError(t("最大并发需为 1–64 的整数"));
      return;
    }
    if (!Number.isInteger(mq) || mq < 1 || mq > 4096) {
      setError(t("最大队列需为 1–4096 的整数"));
      return;
    }
    setBusy(true);
    setError(null);
    try {
      const res = await apiPost<ShadowStatus>('/api/shadow/start', {
        primary_url: primary.trim(),
        candidate_url: candidate.trim(),
        listen: listen.trim() || '127.0.0.1:0',
        mirror_writes: mirrorWrites,
        sample_rate: sr,
        max_inflight: mi,
        max_queue: mq,
        drop_policy: dropPolicy,
      });
      setStatus(res);
      notify(t("影子代理已启动：{0}", [res.url || '']), 'ok');
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      setError(msg);
      notify(t("启动影子代理失败：") + msg, 'error');
    } finally {
      setBusy(false);
    }
  };

  const stopShadow = async () => {
    setBusy(true);
    setError(null);
    try {
      const res = await apiPost<ShadowStatus>('/api/shadow/stop', {});
      setStatus(res);
      notify(t("影子代理已停止"), 'info');
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      setError(msg);
      notify(t("停止影子代理失败：") + msg, 'error');
    } finally {
      setBusy(false);
    }
  };

  const downloadReport = async (fmt: 'md' | 'json') => {
    try {
      await apiDownload(`/api/shadow/report?format=${fmt}`, undefined, `wiretwin-shadow-report.${fmt}`);
      notify(t("影子差分报告已导出"), 'ok');
    } catch (err) {
      notify(t("导出影子报告失败：") + (err instanceof Error ? err.message : String(err)), 'error');
    }
  };

  const copyProxyUrl = async () => {
    if (!status.url) return;
    if (await copyText(status.url)) notify(t("已复制到剪贴板"), 'ok');
    else notify(t("复制失败"), 'error');
  };

  const snap = status.snapshot;
  const sum = snap?.summary;
  const allFindings = snap?.findings || [];
  const findings = showNoise ? allFindings : allFindings.filter((f) => !f.noise_classified);
  const endpoints = snap?.endpoints || [];
  const recent = [...(snap?.recent || [])].reverse();

  return (
    <div className="view-stack">
      <div className="view-head">
        <div>
          <h2>{t("实时影子差分")}</h2>
          <p className="muted">{t("将流量同步转发至 Primary，同时在后台异步镜像至 Candidate 并做语义对比；支持背压丢弃与卡死隔离。")}</p>
        </div>
        <div className="view-head-actions">
          {snap && (
            <>
              <button className="btn btn-sm btn-ghost" onClick={() => { void downloadReport('md'); }}>
                <IconDownload size={14} /> Markdown
              </button>
              <button className="btn btn-sm btn-ghost" onClick={() => { void downloadReport('json'); }}>
                <IconDownload size={14} /> JSON
              </button>
            </>
          )}
          <button className="btn btn-sm btn-ghost" onClick={() => { void loadStatus(); }}>
            <IconRefresh size={14} /> {t("刷新")}
          </button>
        </div>
      </div>

      <section className="panel">
        <div className="panel-head">
          <div>
            <h3>{t("影子代理控制面")}</h3>
            <span className="panel-sub">{t("进程内代理仅允许绑定本机回环地址（127.0.0.1 / localhost / ::1）；远端镜像请使用 CLI `wiretwin shadow --auth-token`。")}</span>
          </div>
          {status.running ? <Badge tone="ok">{t("运行中")}</Badge> : <Badge tone="neutral">{t("空闲")}</Badge>}
        </div>

        {status.running ? (
          <div className="record-running">
            <div className="record-url-row">
              <span className="section-label">{t("影子入口地址")}</span>
              <div className="record-url mono">{status.url}</div>
              <button className="btn btn-sm btn-ghost" onClick={() => { void copyProxyUrl(); }}>
                <IconCopy size={14} /> {t(" 复制")}
              </button>
              <button className="btn btn-sm btn-primary" disabled={busy} onClick={() => { void stopShadow(); }}>
                {busy ? t("正在停止…") : t("停止影子代理")}
              </button>
            </div>
            <div className="shadow-meta-row muted small mono">
              <span>Primary: {status.primary_url}</span>
              <span>→</span>
              <span>Candidate: {status.candidate_url}</span>
              <span>·</span>
              <span>sample={status.sample_rate ?? 1} · inflight={status.max_inflight ?? 4} · queue={status.max_queue ?? 512} ({status.drop_policy || 'newest'})</span>
            </div>
          </div>
        ) : (
          <div className="record-form">
            <div className="form-row">
              <label className="form-field">
                <span>Primary URL <em>*</em></span>
                <input className="input mono" placeholder="http://127.0.0.1:18101" value={primary} onChange={(e) => setPrimary(e.target.value)} />
              </label>
              <label className="form-field">
                <span>Candidate URL <em>*</em></span>
                <input className="input mono" placeholder="http://127.0.0.1:18102" value={candidate} onChange={(e) => setCandidate(e.target.value)} />
              </label>
            </div>
            <div className="form-row">
              <label className="form-field">
                <span>{t("监听地址（仅回环）")}</span>
                <input className="input mono" value={listen} onChange={(e) => setListen(e.target.value)} />
              </label>
              <label className="form-field narrow">
                <span>{t("采样率 (0–1)")}</span>
                <input className="input mono" value={sampleRate} onChange={(e) => setSampleRate(e.target.value)} />
              </label>
              <label className="form-field narrow">
                <span>{t("最大并发")}</span>
                <input className="input mono" value={maxInflight} onChange={(e) => setMaxInflight(e.target.value)} />
              </label>
              <label className="form-field narrow">
                <span>{t("队列上限")}</span>
                <input className="input mono" value={maxQueue} onChange={(e) => setMaxQueue(e.target.value)} />
              </label>
              <label className="form-field narrow">
                <span>{t("溢流策略")}</span>
                <select className="input" value={dropPolicy} onChange={(e) => setDropPolicy(e.target.value as 'newest' | 'oldest')}>
                  <option value="newest">newest</option>
                  <option value="oldest">oldest</option>
                </select>
              </label>
            </div>
            <div className="shadow-actions-row">
              <label className="checkbox-inline">
                <input type="checkbox" checked={mirrorWrites} onChange={(e) => setMirrorWrites(e.target.checked)} />
                <span>{t("同时镜像写请求（POST/PUT/PATCH/DELETE，默认仅只读）")}</span>
              </label>
              <button className="btn btn-primary" disabled={busy} onClick={() => { void startShadow(); }}>
                {busy ? t("启动中…") : t("启动实时影子差分")}
              </button>
            </div>
          </div>
        )}
        {error && <div className="form-error">{error}</div>}
      </section>

      {sum ? (
        <>
          <div className="shadow-kpi-grid">
            <div className="kpi-card">
              <div className="kpi-label">{t("主链路转发")}</div>
              <div className="kpi-val">{sum.requests_forwarded}</div>
              <div className="kpi-sub">{t("镜像 {0} · 比对 {1}", [sum.mirrored, sum.compared])}</div>
            </div>
            <div className="kpi-card">
              <div className="kpi-label">{t("活跃差异")}</div>
              <div className={`kpi-val ${sum.active_findings > 0 ? 'bad' : 'ok'}`}>{sum.active_findings}</div>
              <div className="kpi-sub">{t("破坏性 {0} · 不一致请求 {1}", [sum.breaking_findings, sum.mismatches])}</div>
            </div>
            <div className="kpi-card">
              <div className="kpi-label">{t("噪声屏蔽")}</div>
              <div className="kpi-val">{sum.noise_masked}</div>
              <div className="kpi-sub">{t("跳过写 {0} · 采样跳过 {1}", [sum.skipped_unsafe, sum.skipped_sampled])}</div>
            </div>
            <div className="kpi-card">
              <div className="kpi-label">{t("背压丢弃 / 错误")}</div>
              <div className={`kpi-val ${sum.dropped > 0 || sum.mirror_errors > 0 ? 'warn' : ''}`}>{sum.dropped} / {sum.mirror_errors}</div>
              <div className="kpi-sub">{t("策略 {0} · 队列 {1}", [snap.drop_policy, snap.max_queue])}</div>
            </div>
          </div>

          <section className="panel">
            <div className="panel-head">
              <div className="seg-group">
                <button className={`seg-btn ${tab === 'findings' ? 'active' : ''}`} onClick={() => setTab('findings')}>
                  {t("活跃差异")} ({findings.length})
                </button>
                <button className={`seg-btn ${tab === 'endpoints' ? 'active' : ''}`} onClick={() => setTab('endpoints')}>
                  {t("端点聚合")} ({endpoints.length})
                </button>
                <button className={`seg-btn ${tab === 'recent' ? 'active' : ''}`} onClick={() => setTab('recent')}>
                  {t("最近镜像")} ({recent.length})
                </button>
              </div>
              {tab === 'findings' && (
                <label className="checkbox-inline small">
                  <input type="checkbox" checked={showNoise} onChange={(e) => setShowNoise(e.target.checked)} />
                  <span>{t("显示已屏蔽噪声")} ({allFindings.length - allFindings.filter((f) => !f.noise_classified).length})</span>
                </label>
              )}
            </div>

            {tab === 'findings' && (
              findings.length === 0 ? (
                <EmptyState icon={<IconActivity size={20} />} title={t("暂无活跃差异")} description={t("发送流量到影子入口地址后，语义差异将实时出现在此列表中。")} />
              ) : (
                <div className="table-wrap">
                  <table className="data-table">
                    <thead>
                      <tr>
                        <th>{t("时间")}</th>
                        <th>{t("请求")}</th>
                        <th>{t("类别")}</th>
                        <th>{t("字段路径")}</th>
                        <th>{t("说明")}</th>
                        <th>A → B</th>
                      </tr>
                    </thead>
                    <tbody>
                      {findings.map((f) => (
                        <tr key={f.id}>
                          <td className="mono tiny muted">{fmtClock(f.time)}</td>
                          <td className="mono small"><MethodBadge method={f.method} /> {f.path}</td>
                          <td>
                            <Badge tone={f.noise_classified ? 'neutral' : f.breaking ? 'bad' : 'warn'}>
                              {f.noise_classified ? 'NOISE' : f.category}
                            </Badge>
                          </td>
                          <td className="mono small">{f.field_path}</td>
                          <td className="small">{f.message}</td>
                          <td className="mono tiny muted">{JSON.stringify(f.a)} → {JSON.stringify(f.b)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )
            )}

            {tab === 'endpoints' && (
              endpoints.length === 0 ? (
                <EmptyState title={t("暂无端点统计")} description={t("等待镜像流量到达。")} />
              ) : (
                <div className="table-wrap">
                  <table className="data-table">
                    <thead>
                      <tr>
                        <th>{t("端点")}</th>
                        <th>{t("镜像次数")}</th>
                        <th>{t("不一致")}</th>
                        <th>{t("错误")}</th>
                        <th>Avg A</th>
                        <th>Avg B</th>
                        <th>Δ</th>
                      </tr>
                    </thead>
                    <tbody>
                      {endpoints.map((ep) => (
                        <tr key={`${ep.method} ${ep.template}`}>
                          <td className="mono small"><MethodBadge method={ep.method} /> {ep.template}</td>
                          <td className="mono">{ep.mirrored}</td>
                          <td className="mono">{ep.mismatches > 0 ? <Badge tone="bad">{ep.mismatches}</Badge> : 0}</td>
                          <td className="mono">{ep.errors}</td>
                          <td className="mono">{fmtMs(ep.avg_latency_a_ms)}</td>
                          <td className="mono">{fmtMs(ep.avg_latency_b_ms)}</td>
                          <td className="mono">{`${ep.avg_delta_ms >= 0 ? '+' : ''}${ep.avg_delta_ms.toFixed(2)}ms`}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )
            )}

            {tab === 'recent' && (
              recent.length === 0 ? (
                <EmptyState title={t("暂无镜像记录")} description={t("等待请求通过影子入口。")} />
              ) : (
                <div className="table-wrap">
                  <table className="data-table">
                    <thead>
                      <tr>
                        <th>{t("时间")}</th>
                        <th>{t("请求")}</th>
                        <th>{t("状态 A → B")}</th>
                        <th>{t("耗时 A → B")}</th>
                        <th>{t("差异 / 噪声")}</th>
                      </tr>
                    </thead>
                    <tbody>
                      {recent.map((r) => (
                        <tr key={r.id}>
                          <td className="mono tiny muted">{fmtClock(r.time)}</td>
                          <td className="mono small"><MethodBadge method={r.method} /> {r.path}</td>
                          <td>
                            <StatusBadge status={r.status_a} /> → {r.status_b ? <StatusBadge status={r.status_b} /> : <Badge tone="neutral">{r.skipped || r.error || '—'}</Badge>}
                          </td>
                          <td className="mono small">{fmtMs(r.latency_a_ms)} → {fmtMs(r.latency_b_ms)}</td>
                          <td className="mono small">{r.findings} / {r.noise_masked}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )
            )}
          </section>
        </>
      ) : (
        <section className="panel">
          <EmptyState
            icon={<IconActivity size={24} />}
            title={t("尚未启动实时影子差分")}
            description={t("填写 Primary 与 Candidate 地址并点击启动后，可将线上或测试流量导向本机回环影子入口，实时观测双写对比、背压丢弃与动态噪声屏蔽。")}
          />
        </section>
      )}
    </div>
  );
}
