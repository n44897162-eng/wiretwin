import { useEffect, useMemo, useState } from 'react';
import { Badge, CopyButton, EmptyState, MethodBadge, StatusBadge } from '../components';
import { IconActivity, IconChaos, IconExternal, IconLock, IconPause, IconPlay, IconRefresh, IconUnlock } from '../icons';
import type { ChaosConfig, ReplayInfo, TelemetryEnvelope, TelemetrySnapshot } from '../types';
import { fmtBytes, fmtClock, fmtMs, fmtNumber, parseChaosYAML, serializeChaosYAML } from '../util';
import { t } from '../i18n';

interface Props {
  replay: ReplayInfo | null;
  chaos: { config: ChaosConfig; yaml: string } | null;
  telemetry: TelemetryEnvelope | null;
  telemetryLive: boolean;
  busy: string;
  sessionName: string;
  onApplyChaos: (yaml: string) => Promise<void>;
  onStartReplay: () => Promise<void>;
  onStopReplay: () => Promise<void>;
  onRestartReplay: () => Promise<void>;
}

const EMPTY_SNAPSHOT: TelemetrySnapshot = {
  now: 0, uptime_ms: 0, total: 0, active_requests: 0, active_streams: 0, rps: 0,
  status_2xx: 0, status_4xx: 0, status_5xx: 0, status_other: 0, faults: 0,
  rps_series: [], ttft_buckets: [], fault_counts: {}, recent: [], total_bytes: 0,
};

const COMMON_CODES = [429, 500, 502, 503, 504];

function defaultConfig(): ChaosConfig {
  return {
    enabled: true, seed: 42, status_rate: 0, status_codes: [429, 502, 503, 504], utf8_split_rate: 0,
    jitter_ms: 0, long_tail_rate: 0, long_tail_ms: 0, tcp_cut_rate: 0, bandwidth_kbps: 0, clock_skew_ms: 0,
  };
}

export function ChaosView({ replay, chaos, telemetry, telemetryLive, busy, sessionName, onApplyChaos, onStartReplay, onStopReplay, onRestartReplay }: Props) {
  const initial = chaos?.config || replay?.chaos || defaultConfig();
  const [cfg, setCfg] = useState<ChaosConfig>(initial);
  const [yaml, setYaml] = useState(chaos?.yaml || serializeChaosYAML(initial));
  const [dirty, setDirty] = useState(false);
  const [yamlError, setYamlError] = useState<string | null>(null);
  const [applyError, setApplyError] = useState<string | null>(null);
  const [seedLocked, setSeedLocked] = useState(true);

  const serverYaml = chaos?.yaml || '';
  const serverCfgKey = JSON.stringify(replay?.chaos || chaos?.config || null);

  useEffect(() => {
    if (!dirty && chaos?.yaml) {
      setYaml(chaos.yaml);
      setYamlError(null);
      try {
        const parsed = parseChaosYAML(chaos.yaml, cfg);
        if (parsed) setCfg(parsed);
      } catch {
        /* keep existing */
      }
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [serverYaml]);

  useEffect(() => {
    if (!dirty && replay?.chaos) {
      setCfg(replay.chaos);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [serverCfgKey]);

  const updateCfg = (next: ChaosConfig) => {
    setCfg(next);
    setYaml(serializeChaosYAML(next));
    setYamlError(null);
    setApplyError(null);
    setDirty(true);
  };

  const patch = (p: Partial<ChaosConfig>) => updateCfg({ ...cfg, ...p });

  const onYamlChange = (text: string) => {
    setYaml(text);
    setDirty(true);
    setApplyError(null);
    const parsed = parseChaosYAML(text, cfg);
    if (!parsed) {
      setYamlError(t("YAML 解析失败：请检查字段名与数值格式（仅支持 chaos 配置字段）。"));
    } else {
      setYamlError(null);
      setCfg(parsed);
    }
  };

  const apply = async () => {
    if (yamlError) return;
    setApplyError(null);
    try {
      await onApplyChaos(yaml);
      setDirty(false);
    } catch (err) {
      setApplyError(err instanceof Error ? err.message : String(err));
    }
  };

  const resetToServer = () => {
    if (chaos?.yaml) {
      setYaml(chaos.yaml);
      const parsed = parseChaosYAML(chaos.yaml, cfg);
      if (parsed) setCfg(parsed);
    } else if (replay?.chaos) {
      setCfg(replay.chaos);
      setYaml(serializeChaosYAML(replay.chaos));
    }
    setDirty(false);
    setYamlError(null);
    setApplyError(null);
  };

  const randomizeSeed = () => {
    if (seedLocked) return;
    const next = Math.floor(Math.random() * 2147483647) + 1;
    patch({ seed: next });
  };

  const running = !!(telemetry?.running ?? replay?.running);
  const replayUrl = telemetry?.replay_url || replay?.url || '';
  const snap = telemetry?.snapshot || EMPTY_SNAPSHOT;
  const cliCommand = `wiretwin replay ${sessionName || 'session'}.wt --chaos chaos.yaml --seed ${cfg.seed}`;
  const statusTotal = snap.status_2xx + snap.status_4xx + snap.status_5xx + snap.status_other;
  const faultRate = snap.total > 0 ? ((snap.status_4xx + snap.status_5xx) / snap.total) * 100 : 0;

  return (
    <div className="view chaos-view">
      <div className="view-head">
        <div>
          <div className="eyebrow">CHAOS ENGINEERING &amp; LIVE TELEMETRY</div>
          <h1>{t("混沌编排与实时遥测")}</h1>
          <p className="view-sub">{t("可视化滑块与原生 YAML 双向同步 · Seed 锁定确定性故障 · 回放运行中热更新 · 每秒实时遥测推送。")}</p>
        </div>
        <div className="view-head-actions">
          <span className={`live-pill ${telemetryLive ? 'live' : ''}`}><i className="dot" /> {telemetryLive ? t("WebSocket 实时") : t("轮询回退")}</span>
        </div>
      </div>

      <div className="chaos-layout">
        <section className="panel chaos-config-panel">
          <div className="panel-head">
            <div>
              <h3>{t("混沌配置编排器")}</h3>
              <span className="panel-sub">{t("Split Configurator · 表单 ⇄ YAML")}</span>
            </div>
            <div className="replay-controls">
              {running ? (
                <>
                  <button className="btn btn-sm" onClick={() => void onRestartReplay()} disabled={busy === 'replay'}><IconRefresh size={14} /> {t(" 重启")}</button>
                  <button className="btn btn-sm btn-danger" onClick={() => void onStopReplay()} disabled={busy === 'replay'}><IconPause size={14} /> {t(" 停止回放")}</button>
                </>
              ) : (
                <button className="btn btn-sm btn-primary" onClick={() => void onStartReplay()} disabled={busy === 'replay'}><IconPlay size={14} /> {t(" 启动回放")}</button>
              )}
            </div>
          </div>

          <div className="replay-status-row">
            <span className={`dot ${running ? 'dot-live' : 'dot-idle'}`} />
            <span className="mono">{running ? replayUrl : t("回放未启动")}</span>
            {running && (
              <>
                <CopyButton text={replayUrl} label={t("复制 URL")} />
                <a className="btn btn-ghost btn-sm" href={replayUrl} target="_blank" rel="noreferrer"><IconExternal size={14} /> {t(" 打开")}</a>
              </>
            )}
            <span className="muted small">{running ? t("已服务 {0} 请求", [fmtNumber(snap.total)]) : t("点击启动后发送请求即可看到遥测")}</span>
          </div>

          <div className="chaos-form">
            <div className="form-section">
              <div className="form-section-title">{t("种子与开关")}</div>
              <div className="form-row">
                <label className="switch-label">
                  <input type="checkbox" checked={cfg.enabled} onChange={(e) => patch({ enabled: e.target.checked })} />
                  <span className="switch-ui" />
                  <span>{t("启用混沌注入")}</span>
                </label>
                <div className="seed-control">
                  <label htmlFor="chaos-seed">Seed</label>
                  <input id="chaos-seed" className="mono seed-input" type="number" value={cfg.seed} onChange={(e) => patch({ seed: Math.trunc(Number(e.target.value) || 0) })} />
                  <button type="button" className={`icon-btn ${seedLocked ? 'locked' : ''}`} title={seedLocked ? t("Seed 已锁定（解锁后可随机）") : t("Seed 未锁定")} aria-label={seedLocked ? t("Seed 已锁定（解锁后可随机）") : t("Seed 未锁定")} aria-pressed={seedLocked} onClick={() => setSeedLocked((v) => !v)}>
                    {seedLocked ? <IconLock size={15} /> : <IconUnlock size={15} />}
                  </button>
                  <button className="btn btn-sm btn-ghost" onClick={randomizeSeed} disabled={seedLocked} title={seedLocked ? t("先解锁 Seed") : t("生成随机 Seed")}>{t("随机")}</button>
                </div>
              </div>
            </div>

            <div className="form-section">
              <div className="form-section-title">{t("故障注入矩阵")}</div>
              <SliderField label={t("状态码故障率")} hint={t("按 SplitMix64 序列注入 4xx/5xx")} value={cfg.status_rate} min={0} max={1} step={0.01} format={(v) => `${Math.round(v * 100)}%`} onChange={(v) => patch({ status_rate: v })} />
              <div className="code-select-row">
                <span className="field-label">{t("注入状态码")}</span>
                <div className="code-checks">
                  {COMMON_CODES.map((code) => {
                    const checked = cfg.status_codes.includes(code);
                    return (
                      <label key={code} className={`code-check ${checked ? 'checked' : ''}`}>
                        <input
                          type="checkbox"
                          checked={checked}
                          onChange={(e) => {
                            const next = e.target.checked ? Array.from(new Set([...cfg.status_codes, code])).sort((a, b) => a - b) : cfg.status_codes.filter((c) => c !== code);
                            patch({ status_codes: next.length ? next : [503] });
                          }}
                        />
                        <span className="mono">{code}</span>
                      </label>
                    );
                  })}
                </div>
              </div>
              <SliderField label={t("UTF-8 多字节拆包率")} hint={t("在中文 3 字节字符中间切分 SSE 分帧")} value={cfg.utf8_split_rate} min={0} max={1} step={0.01} format={(v) => `${Math.round(v * 100)}%`} onChange={(v) => patch({ utf8_split_rate: v })} />
              <SliderField label={t("TCP 连接截断率")} hint={t("流式响应中途强制断开连接")} value={cfg.tcp_cut_rate} min={0} max={1} step={0.01} format={(v) => `${Math.round(v * 100)}%`} onChange={(v) => patch({ tcp_cut_rate: v })} />
              <SliderField label={t("带宽限制")} hint={t("0 表示不限速，按字节节流输出")} value={cfg.bandwidth_kbps} min={0} max={4000} step={50} format={(v) => (v <= 0 ? t("不限速") : `${v} kbps`)} onChange={(v) => patch({ bandwidth_kbps: v })} />
            </div>

            <div className="form-section">
              <div className="form-section-title">{t("延迟与时钟扰动")}</div>
              <SliderField label={t("基础抖动 Jitter")} hint={t("每个响应随机附加延迟")} value={cfg.jitter_ms} min={0} max={500} step={5} format={(v) => `${v} ms`} onChange={(v) => patch({ jitter_ms: v })} />
              <SliderField label={t("长尾延迟概率")} hint={t("概率触发长尾延迟（P95 退化来源）")} value={cfg.long_tail_rate} min={0} max={1} step={0.01} format={(v) => `${Math.round(v * 100)}%`} onChange={(v) => patch({ long_tail_rate: v })} />
              <SliderField label={t("长尾延迟时长")} hint={t("长尾请求额外延迟")} value={cfg.long_tail_ms} min={0} max={2000} step={25} format={(v) => `${v} ms`} onChange={(v) => patch({ long_tail_ms: v })} />
              <SliderField label={t("时钟偏移")} hint={t("影响 Date / 时间戳类响应头")} value={cfg.clock_skew_ms} min={-5000} max={5000} step={100} format={(v) => `${v >= 0 ? '+' : ''}${v} ms`} onChange={(v) => patch({ clock_skew_ms: v })} />
            </div>
          </div>

          <div className="yaml-editor-wrap">
            <div className="yaml-head">
              <div>
                <span className="section-label">{t("原生 YAML 编辑器")}</span>
                <span className="muted small">{t("与上方表单实时双向同步")}</span>
              </div>
              <div className="yaml-actions">
                <CopyButton text={yaml} label={t("复制 YAML")} />
                <CopyButton text={cliCommand} label={t("复制 CLI 命令")} />
              </div>
            </div>
            <div className="yaml-editor-box">
              <div className="yaml-gutter" aria-hidden="true">
                {yaml.split('\n').map((_, i) => <span key={i}>{i + 1}</span>)}
              </div>
              <textarea
                className={`yaml-editor mono ${yamlError ? 'invalid' : ''}`}
                value={yaml}
                onChange={(e) => onYamlChange(e.target.value)}
                spellCheck={false}
                aria-label={t("混沌配置 YAML")}
              />
            </div>
            {yamlError && <div className="field-error">{yamlError}</div>}
            <div className="cli-hint">
              <span className="section-label">{t("CLI 等价命令")}</span>
              <code className="mono">{cliCommand}</code>
            </div>
          </div>

          <div className="chaos-apply-row">
            {applyError && <div className="field-error">{applyError}</div>}
            {dirty && !yamlError && <span className="dirty-hint">{t("● 配置已修改，尚未应用到回放服务")}</span>}
            <div className="chaos-apply-buttons">
              <button className="btn btn-ghost" onClick={resetToServer} disabled={!dirty}>{t("恢复生效配置")}</button>
              <button className="btn btn-primary" onClick={() => void apply()} disabled={busy === 'chaos' || !!yamlError || !dirty}>
                <IconChaos size={15} /> {running ? t("热更新到运行中的回放") : t("应用混沌配置")}
              </button>
            </div>
          </div>
        </section>

        <section className="panel chaos-telemetry-panel">
          <div className="panel-head">
            <div>
              <h3>{t("实时遥测监控")}</h3>
              <span className="panel-sub">Live Telemetry · {running ? t("回放运行中") : t("等待启动回放")}</span>
            </div>
            <div className="telemetry-kpis">
              <span>RPS <b>{snap.rps.toFixed(1)}</b></span>
              <span>{t("活跃流 ")}<b>{snap.active_streams}</b></span>
              <span>{t("总请求 ")}<b>{fmtNumber(snap.total)}</b></span>
            </div>
          </div>

          <div className="telemetry-cards">
            <div className="tele-card">
              <div className="tele-card-head"><span>{t("每秒吞吐 RPS")}</span><b className="mono">{snap.rps.toFixed(1)}</b></div>
              <LineChart points={snap.rps_series} />
            </div>
            <div className="tele-grid-2">
              <div className="tele-card">
                <div className="tele-card-head"><span>{t("4xx / 5xx 故障占比")}</span><b className="mono">{faultRate.toFixed(1)}%</b></div>
                <FaultBar snap={snap} total={statusTotal} />
              </div>
              <div className="tele-card">
                <div className="tele-card-head"><span>{t("活跃连接 / 故障数")}</span></div>
                <div className="tele-big-pair">
                  <div><b className="mono">{snap.active_requests}</b><span>{t("活跃请求")}</span></div>
                  <div><b className="mono">{fmtNumber(snap.faults)}</b><span>{t("累计故障")}</span></div>
                  <div><b className="mono">{snap.active_streams}</b><span>{t("活跃流")}</span></div>
                  <div><b className="mono">{fmtBytes(snap.total_bytes)}</b><span>{t("总字节")}</span></div>
                </div>
              </div>
            </div>
            <div className="tele-card">
              <div className="tele-card-head"><span>{t("TTFT 实时直方图")}</span><b className="mono">{snap.ttft_buckets.reduce((a, b) => a + b.count, 0)} {t(" 样本")}</b></div>
              <Histogram buckets={snap.ttft_buckets} />
            </div>
            <div className="tele-card">
              <div className="tele-card-head"><span>{t("故障类型分布")}</span><span className="muted small">{Object.keys(snap.fault_counts).length} {t(" 类")}</span></div>
              {Object.keys(snap.fault_counts).length === 0 ? (
                <div className="tele-empty">{t("尚未触发混沌故障。设置故障率并发送请求后，这里会显示实际注入的故障类型计数。")}</div>
              ) : (
                <div className="fault-chips">
                  {Object.entries(snap.fault_counts).map(([k, v]) => (
                    <span className="fault-chip" key={k}><span className="mono">{k}</span><b>{v}</b></span>
                  ))}
                </div>
              )}
            </div>
            <div className="tele-card">
              <div className="tele-card-head"><span>{t("最近回放请求")}</span><span className="muted small">{snap.recent.length} {t(" 条")}</span></div>
              {snap.recent.length === 0 ? (
                <EmptyState icon={<IconActivity size={20} />} title={t("暂无回放流量")} description={t("启动内嵌回放后，向回放地址发送请求（或运行生成的 pytest / k6）即可看到实时遥测。")} />
              ) : (
                <div className="recent-table-wrap">
                  <table className="data-table recent-table">
                    <thead>
                      <tr><th>{t("时间")}</th><th>{t("请求")}</th><th>{t("状态")}</th><th className="num">{t("耗时")}</th><th>{t("故障")}</th><th>{t("来源")}</th></tr>
                    </thead>
                    <tbody>
                      {snap.recent.slice(0, 12).map((r) => (
                        <tr key={r.id}>
                          <td className="mono muted">{fmtClock(r.time)}</td>
                          <td><MethodBadge method={r.method} /> <span className="mono">{r.path}</span></td>
                          <td><StatusBadge status={r.status} error={r.error} /></td>
                          <td className="num mono">{fmtMs(r.duration_ms)}</td>
                          <td>{r.faults && r.faults.length > 0 ? r.faults.map((f) => <Badge key={f} tone="latency">{f}</Badge>) : <span className="muted">—</span>}</td>
                          <td>{r.fallback ? <Badge tone="info">{r.fallback}</Badge> : <span className="muted">{t("录制")}</span>}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          </div>
        </section>
      </div>
    </div>
  );
}

function SliderField({ label, hint, value, min, max, step, format, onChange }: { label: string; hint?: string; value: number; min: number; max: number; step: number; format: (v: number) => string; onChange: (v: number) => void }) {
  const id = `slider-${label.replace(/\s+/g, '-')}`;
  const pct = ((value - min) / (max - min || 1)) * 100;
  return (
    <div className="slider-field">
      <div className="slider-head">
        <label htmlFor={id}>{label}</label>
        <input
          className="slider-num mono"
          type="number"
          aria-label={label}
          value={value}
          min={min}
          max={max}
          step={step}
          onChange={(e) => {
            const n = Number(e.target.value);
            if (Number.isFinite(n)) onChange(Math.max(min, Math.min(max, n)));
          }}
        />
        <span className="slider-val mono">{format(value)}</span>
      </div>
      <input
        id={id}
        className="range-slider"
        type="range"
        min={min}
        max={max}
        step={step}
        value={value}
        style={{ background: `linear-gradient(to right, var(--accent) 0%, var(--accent) ${Math.max(0, Math.min(100, pct))}%, var(--track) ${Math.max(0, Math.min(100, pct))}%, var(--track) 100%)` }}
        onChange={(e) => onChange(Number(e.target.value))}
      />
      {hint && <div className="slider-hint">{hint}</div>}
    </div>
  );
}

function LineChart({ points }: { points: { t: number; rps: number }[] }) {
  const W = 400;
  const H = 138;
  const padL = 34;
  const padR = 10;
  const padT = 12;
  const padB = 22;
  if (!points || points.length === 0) {
    return <div className="chart-empty">{t("暂无 RPS 时间序列 — 启动回放并发送请求后实时绘制")}</div>;
  }
  const max = Math.max(...points.map((p) => p.rps), 1);
  const minT = points[0].t;
  const maxT = points[points.length - 1].t;
  const spanT = Math.max(1, maxT - minT);
  const x = (t: number) => padL + ((t - minT) / spanT) * (W - padL - padR);
  const y = (v: number) => padT + (1 - v / (max * 1.15)) * (H - padT - padB);
  const pts = points.map((p) => [x(p.t), y(p.rps)] as const);
  const line = pts.map(([px, py]) => `${px.toFixed(1)},${py.toFixed(1)}`).join(' ');
  const area = `${padL},${H - padB} ${line} ${(W - padR).toFixed(1)},${H - padB}`;
  const last = pts[pts.length - 1];
  return (
    <svg className="rps-chart" viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="none" role="img" aria-label={t("RPS 折线图")}>
      {[0, 0.5, 1].map((g) => (
        <g key={g}>
          <line x1={padL} x2={W - padR} y1={y(max * g)} y2={y(max * g)} className="chart-grid" />
          <text x={padL - 6} y={y(max * g) + 3} textAnchor="end" className="chart-label">{max * g >= 10 ? Math.round(max * g) : (max * g).toFixed(1)}</text>
        </g>
      ))}
      <polygon points={area} className="chart-area" />
      <polyline points={line} className="chart-line" fill="none" />
      {last && <circle cx={last[0]} cy={last[1]} r="3" className="chart-dot" />}
      <text x={padL} y={H - 6} className="chart-label">-{Math.round(spanT / 1000)}s</text>
      <text x={W - padR} y={H - 6} textAnchor="end" className="chart-label">{t("现在")}</text>
    </svg>
  );
}

function FaultBar({ snap, total }: { snap: TelemetrySnapshot; total: number }) {
  const parts = [
    { key: '2xx', label: '2xx', value: snap.status_2xx, cls: 'fb-2xx' },
    { key: '4xx', label: '4xx', value: snap.status_4xx, cls: 'fb-4xx' },
    { key: '5xx', label: '5xx', value: snap.status_5xx, cls: 'fb-5xx' },
    { key: 'other', label: t("其他"), value: snap.status_other, cls: 'fb-other' },
  ];
  return (
    <div className="fault-bar-wrap">
      <div className="fault-bar">
        {total === 0 ? <div className="fault-bar-empty" /> : parts.map((p) => (p.value > 0 ? <div key={p.key} className={`fault-seg ${p.cls}`} style={{ width: `${(p.value / total) * 100}%` }} title={`${p.label}: ${p.value}`} /> : null))}
      </div>
      <div className="fault-legend">
        {parts.map((p) => (
          <span key={p.key}><i className={`fb-dot ${p.cls}`} /> {p.label} <b>{p.value}</b></span>
        ))}
      </div>
    </div>
  );
}

function Histogram({ buckets }: { buckets: { label: string; count: number }[] }) {
  if (!buckets || buckets.length === 0) {
    return <div className="chart-empty">{t("暂无 TTFT 样本 — 流式请求完成后自动统计")}</div>;
  }
  const max = Math.max(...buckets.map((b) => b.count), 1);
  const total = buckets.reduce((a, b) => a + b.count, 0);
  if (total === 0) return <div className="chart-empty">{t("暂无 TTFT 样本 — 流式请求完成后自动统计")}</div>;
  return (
    <div className="histogram" role="img" aria-label={t("TTFT 直方图")}>
      {buckets.map((b, i) => (
        <div className="hist-col" key={`${b.label}-${i}`} title={`${b.label}: ${b.count}`}>
          <div className="hist-count">{b.count > 0 ? b.count : ''}</div>
          <div className="hist-bar-track">
            <div className="hist-bar" style={{ height: `${Math.max(b.count > 0 ? 4 : 0, (b.count / max) * 100)}%` }} />
          </div>
          <div className="hist-label">{i % Math.max(1, Math.ceil(buckets.length / 7)) === 0 ? b.label : ''}</div>
        </div>
      ))}
    </div>
  );
}
