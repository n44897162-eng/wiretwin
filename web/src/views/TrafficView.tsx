import { useEffect, useMemo, useRef, useState } from 'react';
import { Badge, EmptyState, ErrorPanel, JsonCode, MethodBadge, Skeleton, StatusBadge } from '../components';
import { IconDownload, IconPause, IconPlay, IconStepBack, IconStepForward, IconTraffic } from '../icons';
import { apiDownload } from '../api';
import type { BodyView, DiffFinding, ExchangeDetail, ExchangeItem, FrameDetail, LLMDetail } from '../types';
import {
  asciiOf,
  byteKind,
  bytesToHexLines,
  compactValue,
  fmtBytes,
  fmtClock,
  fmtMs,
  hexToBytes,
  isValidUTF8,
  parseSSEStream,
  protocolTone,
  statusTone,
} from '../util';
import { t } from '../i18n';

interface Props {
  exchanges: ExchangeItem[];
  selectedId: number | null;
  onSelectExchange: (id: number) => void;
  detail: ExchangeDetail | null;
  detailLoading: boolean;
  detailError: string | null;
  onRetryDetail: () => void;
  sessionId?: string;
  endpointFilter: string | null;
  onClearEndpointFilter: () => void;
  findings?: DiffFinding[];
  maskedFindings?: DiffFinding[];
  notify?: (text: string, kind?: 'info' | 'error' | 'ok') => void;
}

type StreamMode = 'semantic' | 'raw' | 'hex';
type Speed = 0.5 | 1 | 2 | 4;

const ROW_H = 36;
const HEAD_H = 30;

function bodyBytes(body: BodyView | undefined): Uint8Array {
  if (!body) return new Uint8Array();
  if (body.base64) {
    try {
      const bin = atob(body.base64);
      const out = new Uint8Array(bin.length);
      for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
      return out;
    } catch {
      /* fall through */
    }
  }
  return new TextEncoder().encode(body.text || '');
}

export function TrafficView({ exchanges, selectedId, onSelectExchange, detail, detailLoading, detailError, onRetryDetail, sessionId, endpointFilter, onClearEndpointFilter, findings = [], maskedFindings = [], notify }: Props) {
  const [brush, setBrush] = useState<{ x1: number; x2: number; fromMs: number; toMs: number } | null>(null);
  const [drag, setDrag] = useState<{ x: number; y: number; moved: boolean } | null>(null);
  const overlayRef = useRef<HTMLDivElement>(null);
  const [mode, setMode] = useState<StreamMode>('semantic');
  const [playing, setPlaying] = useState(false);
  const [speed, setSpeed] = useState<Speed>(1);
  const [frameIdx, setFrameIdx] = useState(0);
  const listRef = useRef<HTMLDivElement>(null);
  const [wfProto, setWfProto] = useState('all');
  const [wfStatus, setWfStatus] = useState('all');
  const [wfMinDur, setWfMinDur] = useState('');
  const [wfKeyword, setWfKeyword] = useState('');
  const [wfOnlyRegress, setWfOnlyRegress] = useState(false);
  const [wfOnlyNoise, setWfOnlyNoise] = useState(false);
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set());
  const [reproCausal, setReproCausal] = useState(true);
  const [reproBusy, setReproBusy] = useState(false);
  const [hideHeartbeat, setHideHeartbeat] = useState(true);

  useEffect(() => {
    setSelectedIds(new Set());
    setBrush(null);
  }, [sessionId]);

  const scoped = useMemo(() => {
    return endpointFilter ? exchanges.filter((e) => e.endpoint === endpointFilter || e.template === endpointFilter) : exchanges;
  }, [exchanges, endpointFilter]);

  const activeRegIds = useMemo(() => new Set(findings.map((f) => f.exchange_id).filter((id) => id > 0)), [findings]);
  const maskedIds = useMemo(() => new Set(maskedFindings.map((f) => f.exchange_id).filter((id) => id > 0)), [maskedFindings]);

  const filtered = useMemo(() => {
    const kw = wfKeyword.trim().toLowerCase();
    const minDur = wfMinDur.trim() === '' ? null : Number(wfMinDur);
    return scoped.filter((ex) => {
      if (wfProto !== 'all') {
        const p = (ex.graphql_op ? 'graphql' : ex.protocol).toLowerCase();
        if (p !== wfProto) return false;
      }
      if (wfStatus !== 'all') {
        if (wfStatus === 'error') {
          if (!(ex.error || ex.status >= 400 || ex.status === 0)) return false;
        } else if (wfStatus === '4xx5xx') {
          if (!(ex.status >= 400 && ex.status < 600)) return false;
        } else {
          if (`${Math.floor(ex.status / 100)}xx` !== wfStatus) return false;
        }
      }
      if (minDur !== null && Number.isFinite(minDur) && ex.duration_ms < minDur) return false;
      if (kw) {
        const hay = `${ex.method} ${ex.path} ${ex.template} ${ex.endpoint} ${ex.summary} ${ex.preview || ''}`.toLowerCase();
        if (!hay.includes(kw)) return false;
      }
      if (wfOnlyRegress || wfOnlyNoise) {
        const inReg = activeRegIds.has(ex.id);
        const inNoise = maskedIds.has(ex.id);
        if (!((wfOnlyRegress && inReg) || (wfOnlyNoise && inNoise))) return false;
      }
      return true;
    });
  }, [scoped, wfProto, wfStatus, wfMinDur, wfKeyword, wfOnlyRegress, wfOnlyNoise, activeRegIds, maskedIds]);

  const range = useMemo(() => {
    const base = filtered.length > 0 ? filtered : scoped;
    if (base.length === 0) return { min: 0, max: 1 };
    let min = Infinity;
    let max = -Infinity;
    base.forEach((e) => {
      const s = e.started_at_ns / 1e6;
      min = Math.min(min, s);
      max = Math.max(max, s + Math.max(e.duration_ms, 0.05));
    });
    return { min, max: max - min < 0.001 ? min + 1 : max };
  }, [filtered, scoped]);

  const rows = useMemo(() => {
    if (!brush) return filtered;
    return filtered.filter((e) => {
      const s = e.started_at_ns / 1e6;
      return s >= brush.fromMs && s <= brush.toMs;
    });
  }, [filtered, brush]);

  const rawFrames = detail?.frames || [];
  const isWs = detail?.exchange.protocol === 'ws';
  const isGrpc = detail?.exchange.protocol === 'grpc';
  const heartbeatCount = useMemo(() => rawFrames.filter((f) => !!(f.meta && typeof f.meta === 'object' && (f.meta as Record<string, unknown>).heartbeat)).length, [rawFrames]);
  const frames = useMemo(() => {
    if (isWs && hideHeartbeat && heartbeatCount > 0) {
      return rawFrames.filter((f) => !(f.meta && typeof f.meta === 'object' && (f.meta as Record<string, unknown>).heartbeat));
    }
    return rawFrames;
  }, [rawFrames, isWs, hideHeartbeat, heartbeatCount]);
  const sse = useMemo(() => parseSSEStream(frames), [frames]);
  const hasFrames = frames.length > 0;
  const curFrame: FrameDetail | null = frames.length > 0 ? frames[Math.min(frameIdx, frames.length - 1)] : null;

  useEffect(() => {
    const n = frames.length;
    setFrameIdx(n > 0 ? n - 1 : 0);
    setPlaying(false);
  }, [selectedId, detail?.exchange.id, frames.length, hideHeartbeat]);

  useEffect(() => {
    if (!playing || frames.length === 0) return;
    const timer = window.setInterval(() => {
      setFrameIdx((i) => {
        if (i >= frames.length - 1) {
          setPlaying(false);
          return i;
        }
        return i + 1;
      });
    }, 160 / speed);
    return () => window.clearInterval(timer);
  }, [playing, speed, frames.length]);

  useEffect(() => {
    if (playing && listRef.current) {
      const el = listRef.current.querySelector('.frame-current');
      if (el) el.scrollIntoView({ block: 'nearest' });
    }
  }, [frameIdx, playing]);

  const onOverlayDown = (e: React.PointerEvent<HTMLDivElement>) => {
    if (e.button !== 0) return;
    const rect = e.currentTarget.getBoundingClientRect();
    const x = Math.max(0, Math.min(rect.width, e.clientX - rect.left));
    const y = e.clientY - rect.top;
    e.currentTarget.setPointerCapture(e.pointerId);
    setDrag({ x, y, moved: false });
    setBrush(null);
  };
  const onOverlayMove = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!drag) return;
    const rect = e.currentTarget.getBoundingClientRect();
    const x = Math.max(0, Math.min(rect.width, e.clientX - rect.left));
    const y = e.clientY - rect.top;
    if (Math.abs(x - drag.x) > 4 || Math.abs(y - drag.y) > 4) {
      setDrag({ x: drag.x, y: drag.y, moved: true });
      const lo = Math.min(drag.x, x);
      const hi = Math.max(drag.x, x);
      if (hi - lo > 3) {
        const span = range.max - range.min;
        setBrush({ x1: lo, x2: hi, fromMs: range.min + (lo / rect.width) * span, toMs: range.min + (hi / rect.width) * span });
      }
    }
  };
  const onOverlayUp = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!drag) return;
    const rect = e.currentTarget.getBoundingClientRect();
    const y = e.clientY - rect.top;
    try {
      e.currentTarget.releasePointerCapture(e.pointerId);
    } catch {
      /* ignore */
    }
    if (!drag.moved) {
      const rowIndex = Math.floor((y - HEAD_H) / ROW_H);
      if (rowIndex >= 0 && rowIndex < rows.length) {
        onSelectExchange(rows[rowIndex].id);
      } else if (rowIndex < 0) {
        setBrush(null);
      }
    }
    setDrag(null);
  };

  const switchMode = (next: StreamMode) => {
    setPlaying(false);
    if (next === 'semantic' && frames.length > 0) {
      setFrameIdx(frames.length - 1);
    } else if (next === 'hex' && curFrame) {
      const curNon = nonAsciiCount(curFrame.hex);
      if (curNon === 0) {
        let best = -1;
        let bestNon = 0;
        frames.forEach((f, i) => {
          const n = nonAsciiCount(f.hex);
          if (n > bestNon) { bestNon = n; best = i; }
        });
        if (best >= 0) setFrameIdx(best);
      }
    } else if (next === 'raw' && curFrame && curFrame.text.trim() === 'data: [DONE]') {
      let best = 0;
      let bestLen = -1;
      frames.forEach((f, i) => {
        if (f.kind !== 'binary' && f.text.length > bestLen) { bestLen = f.text.length; best = i; }
      });
      setFrameIdx(best);
    }
    setMode(next);
  };

  const toggleSelect = (id: number) => {
    setSelectedIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const exportRepro = async () => {
    if (selectedIds.size === 0) return;
    setReproBusy(true);
    try {
      await apiDownload('/api/export/repro', { ids: Array.from(selectedIds), with_causal: reproCausal }, 'wiretwin-repro.zip');
      notify?.(t("已导出最小复现包（{0} 个请求{1}）", [selectedIds.size, reproCausal ? t(" + 因果闭包") : '']), 'ok');
    } catch (err) {
      notify?.(t("导出复现包失败：") + (err instanceof Error ? err.message : String(err)), 'error');
    } finally {
      setReproBusy(false);
    }
  };

  const resetWfFilters = () => {
    setWfProto('all');
    setWfStatus('all');
    setWfMinDur('');
    setWfKeyword('');
    setWfOnlyRegress(false);
    setWfOnlyNoise(false);
  };

  const selectedItem = exchanges.find((e) => e.id === selectedId) || null;
  const selected = detail?.exchange || selectedItem;
  const selectedDurationMs = selectedItem?.duration_ms ?? (detail ? detail.exchange.duration_ns / 1e6 : 0);
  const selectedTtftMs = selectedItem?.ttft_ms ?? (detail ? detail.exchange.ttft_ns / 1e6 : 0);
  const frameBytes = frames.reduce((a, f) => a + (f.data_size || 0), 0);
  const totalSpan = range.max - range.min;

  return (
    <div className="view traffic-view">
      <div className="view-head">
        <div>
          <div className="eyebrow">RECORDING &amp; STREAM INSPECTOR</div>
          <h1>{t("瀑布流与流式分帧播放器")}</h1>
          <p className="view-sub">{t("微秒级时间轴分段着色 · 时间区间框选过滤 · SSE Token 到达回放 / WebSocket 双向消息气泡流。")}</p>
        </div>
        <div className="view-head-actions">
          {endpointFilter && (
            <button className="chip chip-active" onClick={onClearEndpointFilter} title={t("清除端点筛选")}>
              {t("端点：")}<span className="mono">{endpointFilter}</span> ✕
            </button>
          )}
          {brush && (
            <button className="chip chip-active" onClick={() => setBrush(null)}>
              {t("区间 ")}{(brush.fromMs - range.min).toFixed(2)} – {(brush.toMs - range.min).toFixed(2)} ms ✕
            </button>
          )}
          <label className="inline-check small" title={t("导出时自动包含与所选请求相连的因果闭包")}>
            <input type="checkbox" checked={reproCausal} onChange={(e) => setReproCausal(e.target.checked)} /> {t(" 含因果闭包")}</label>
          <button className="btn btn-sm btn-primary" disabled={selectedIds.size === 0 || reproBusy} onClick={() => { void exportRepro(); }}>
            <IconDownload size={14} /> {reproBusy ? t("导出中…") : t("导出复现包 ({0})", [selectedIds.size])}
          </button>
        </div>
      </div>

      <section className="panel waterfall-panel">
        <div className="panel-head">
          <div>
            <h3>{t("请求瀑布流")}</h3>
            <span className="panel-sub">
              {rows.length} / {filtered.length} {t(" 个请求（共 ")}{scoped.length}{t("） · 总跨度 ")}{fmtMs(totalSpan)} {t(" · 点击选择 / 拖拽框选时间区间")}</span>
          </div>
          <div className="wf-legend">
            <span><i className="wf-seg seg-ttft" /> {t(" 建连 / TTFT")}</span>
            <span><i className="wf-seg seg-stream" /> {t(" 流式传输")}</span>
            <span><i className="wf-seg seg-http" /> {t(" 常规响应")}</span>
          </div>
        </div>
        <div className="wf-filters">
          <select className="input input-sm" value={wfProto} onChange={(e) => setWfProto(e.target.value)} aria-label={t("协议筛选")}>
            <option value="all">{t("全部协议")}</option>
            <option value="http">HTTP</option>
            <option value="sse">SSE</option>
            <option value="ws">WebSocket</option>
            <option value="grpc">gRPC</option>
            <option value="graphql">GraphQL</option>
            <option value="mcp">MCP</option>
          </select>
          <select className="input input-sm" value={wfStatus} onChange={(e) => setWfStatus(e.target.value)} aria-label={t("状态码筛选")}>
            <option value="all">{t("全部状态")}</option>
            <option value="2xx">2xx</option>
            <option value="3xx">3xx</option>
            <option value="4xx">4xx</option>
            <option value="5xx">5xx</option>
            <option value="4xx5xx">4xx–5xx</option>
            <option value="error">{t("错误 / 异常")}</option>
          </select>
          <input className="input input-sm wf-min-dur" type="number" min={0} placeholder={t("耗时 ≥ ms")} value={wfMinDur} onChange={(e) => setWfMinDur(e.target.value)} aria-label={t("最小耗时毫秒")} />
          <input className="input input-sm wf-keyword" placeholder={t("正文关键词（预览/路径）")} value={wfKeyword} onChange={(e) => setWfKeyword(e.target.value)} aria-label={t("正文关键词")} />
          <label className="inline-check small"><input type="checkbox" checked={wfOnlyRegress} onChange={(e) => setWfOnlyRegress(e.target.checked)} /> {t(" 仅回归 (")}{activeRegIds.size})</label>
          <label className="inline-check small"><input type="checkbox" checked={wfOnlyNoise} onChange={(e) => setWfOnlyNoise(e.target.checked)} /> {t(" 噪声 (")}{maskedIds.size})</label>
          <button className="btn btn-ghost btn-sm" onClick={resetWfFilters}>{t("重置筛选")}</button>
        </div>
        {scoped.length === 0 ? (
          <EmptyState icon={<IconTraffic size={24} />} title={t("没有可展示的请求")} description={t("调整左侧筛选条件或录制更多流量。")} />
        ) : (
          <div className="waterfall" style={{ height: HEAD_H + Math.max(rows.length, 1) * ROW_H + 8 }}>
            <div className="wf-left-head">{t("请求")}</div>
            <div className="wf-axis" style={{ height: HEAD_H }}>
              {[0, 0.25, 0.5, 0.75, 1].map((p) => (
                <span key={p} className="wf-tick" style={{ left: `${p * 100}%` }}>
                  {fmtMs(totalSpan * p)}
                </span>
              ))}
            </div>
            <div className="wf-rows">
              {rows.map((ex, i) => {
                const relStart = (ex.started_at_ns / 1e6 - range.min) / totalSpan;
                const dur = Math.max(ex.duration_ms, 0.02);
                const widthPct = Math.max(0.6, (dur / totalSpan) * 100);
                const ttft = Math.min(Math.max(ex.ttft_ms, 0), dur);
                const isStream = ex.protocol === 'sse' || ex.protocol === 'ws';
                const ttftPct = isStream && dur > 0 ? (ttft / dur) * 100 : 100;
                const isSel = ex.id === selectedId;
                return (
                  <div key={ex.id} className={`wf-row ${isSel ? 'selected' : ''}`} style={{ top: HEAD_H + i * ROW_H, height: ROW_H }}>
                    <div className="wf-label">
                      <input
                        type="checkbox"
                        className="wf-check"
                        checked={selectedIds.has(ex.id)}
                        onChange={() => toggleSelect(ex.id)}
                        onClick={(e) => e.stopPropagation()}
                        title={t("多选导出最小复现包")}
                        aria-label={t("选择请求 #{0}", [ex.seq])}
                      />
                      <span className="wf-seq mono">{String(ex.seq).padStart(2, '0')}</span>
                      <MethodBadge method={ex.method} />
                      <span className="mono wf-path" title={`${ex.method} ${ex.path}`}>{ex.template || ex.path}</span>
                      <StatusBadge status={ex.status} />
                      <span className="mono wf-dur">{fmtMs(ex.duration_ms)}</span>
                    </div>
                    <div className="wf-track">
                      <div
                        className={`wf-bar ${isStream ? 'is-stream' : 'is-http'}`}
                        style={{ left: `${relStart * 100}%`, width: `${widthPct}%` }}
                        title={`#${ex.seq} ${ex.method} ${ex.path} · ${fmtMs(ex.duration_ms)} · TTFT ${fmtMs(ex.ttft_ms)}`}
                      >
                        {isStream ? (
                          <>
                            <span className="wf-seg seg-ttft" style={{ width: `${ttftPct}%` }} />
                            <span className="wf-seg seg-stream" style={{ width: `${100 - ttftPct}%` }} />
                          </>
                        ) : (
                          <span className="wf-seg seg-http" style={{ width: '100%' }} />
                        )}
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
            <div
              className="wf-overlay"
              ref={overlayRef}
              onPointerDown={onOverlayDown}
              onPointerMove={onOverlayMove}
              onPointerUp={onOverlayUp}
              onPointerCancel={() => setDrag(null)}
              style={{ left: 'var(--wf-label-w)', top: 0, height: HEAD_H + rows.length * ROW_H }}
            >
              {brush && (
                <div className="wf-brush" style={{ left: brush.x1, width: Math.max(2, brush.x2 - brush.x1), top: HEAD_H }} />
              )}
            </div>
          </div>
        )}
      </section>

      <section className="panel stream-panel">
        <div className="panel-head">
          <div>
            <h3>{t("流式分帧播放器")}</h3>
            <span className="panel-sub">
              {selected ? (
                <>
                  #{selected.seq} <MethodBadge method={selected.method} /> <span className="mono">{selected.path}</span> · <Badge tone={protocolTone(selected.protocol)}>{selected.protocol.toUpperCase()}</Badge> · {frames.length} {t(" 帧")}</>
              ) : (
                t("从上方瀑布流选择一个请求")
              )}
            </span>
          </div>
          <div className="stream-head-tools">
            {isWs && heartbeatCount > 0 && (
              <label className="inline-check small heartbeat-toggle" title={t("折叠高频重复心跳帧（ping/pong 与重复小消息）")}>
                <input type="checkbox" checked={hideHeartbeat} onChange={(e) => setHideHeartbeat(e.target.checked)} /> {t(" 折叠心跳 (")}{heartbeatCount})
              </label>
            )}
          <div className="stream-tabs">
            <button className={mode === 'semantic' ? 'active' : ''} onClick={() => switchMode('semantic')}>{t("语义重组视图")}</button>
            <button className={mode === 'raw' ? 'active' : ''} onClick={() => switchMode('raw')}>{t("原始帧视图")}</button>
            <button className={mode === 'hex' ? 'active' : ''} onClick={() => switchMode('hex')}>{t("UTF-8 字节边界 Hex")}</button>
          </div>
          </div>
        </div>

        {!selected ? (
          <EmptyState icon={<IconTraffic size={24} />} title={t("未选择请求")} description={t("点击上方瀑布流中的任意请求行，查看 SSE 语义重组、WS 消息气泡流与字节级 Hex 检视。")} />
        ) : detailLoading ? (
          <div className="stream-loading">
            <Skeleton height={44} radius={10} />
            <Skeleton height={160} radius={12} />
          </div>
        ) : detailError ? (
          <ErrorPanel title={t("交换详情加载失败")} message={detailError} onRetry={onRetryDetail} />
        ) : detail ? (
          <>
            <div className="player-controls">
              <button className="icon-btn primary" onClick={() => { if (!hasFrames) return; if (!playing && frameIdx >= frames.length - 1) setFrameIdx(0); setPlaying((p) => !p); }} disabled={!hasFrames} aria-label={playing ? t("暂停") : t("播放")}>
                {playing ? <IconPause size={16} /> : <IconPlay size={16} />}
              </button>
              <button className="icon-btn" onClick={() => setFrameIdx((i) => Math.max(0, i - 1))} disabled={!hasFrames || frameIdx <= 0} aria-label={t("上一帧")}><IconStepBack size={15} /></button>
              <button className="icon-btn" onClick={() => setFrameIdx((i) => Math.min(Math.max(0, frames.length - 1), i + 1))} disabled={!hasFrames || frameIdx >= frames.length - 1} aria-label={t("下一帧")}><IconStepForward size={15} /></button>
              <input
                className="frame-range"
                type="range"
                min={0}
                max={Math.max(0, frames.length - 1)}
                value={Math.min(frameIdx, Math.max(0, frames.length - 1))}
                onChange={(e) => { setPlaying(false); setFrameIdx(Number(e.target.value)); }}
                disabled={!hasFrames}
                aria-label={t("帧进度")}
              />
              <span className="mono frame-counter">{hasFrames ? `${frameIdx + 1} / ${frames.length}` : t("无分帧")}</span>
              <select className="speed-select" value={speed} onChange={(e) => setSpeed(Number(e.target.value) as Speed)} disabled={!hasFrames} aria-label={t("播放倍速")}>
                {[0.5, 1, 2, 4].map((s) => <option key={s} value={s}>{s}×</option>)}
              </select>
              <button className="btn btn-ghost btn-sm" onClick={() => { setPlaying(false); setFrameIdx(0); }} disabled={!hasFrames}>{t("重置")}</button>
              <div className="player-metrics">
                <span>{t("时长 ")}<b>{fmtMs(selectedDurationMs)}</b></span>
                <span>TTFT <b>{fmtMs(selectedTtftMs)}</b></span>
                <span>{t("大小 ")}<b>{fmtBytes(hasFrames ? frameBytes : selectedItem?.response_body_size ?? 0)}</b></span>
              </div>
            </div>

            {mode === 'semantic' && (
              detail.llm?.detected ? (
                <LLMSemanticPanel llm={detail.llm} />
              ) : isGrpc ? (
                <GrpcPanel detail={detail} />
              ) : hasFrames ? (
                isWs ? (
                  <WsBubbles frames={frames} current={frameIdx} onPick={(i) => { setPlaying(false); setFrameIdx(i); }} />
                ) : (
                  <div className="sse-semantic">
                    <div className="semantic-main">
                      <div className="semantic-head">
                        <span className="section-label">{t("语义重组文本")}</span>
                        <div className="semantic-meta">
                          {sse.done ? <Badge tone="ok">{t("[DONE] 已收到")}</Badge> : <Badge tone="warn">{t("缺少 [DONE]")}</Badge>}
                          <span className="muted small">{sse.eventCount} {t(" 个事件 · ")}{sse.totalBytes} {t(" 字节")}</span>
                        </div>
                      </div>
                      <div className="semantic-text mono">
                        {reconstructed(frames, frameIdx, sse.events.map((e) => ({ frameIndex: e.frameIndex, content: e.content, done: e.done })))}
                        {playing && <span className="caret" />}
                        {sse.logicalText === '' && <span className="muted">{t("（当前帧之前没有文本内容）")}</span>}
                      </div>
                      <div className="semantic-footer">
                        <span>{t("当前帧 #")}{curFrame?.seq ?? 0} · offset {curFrame ? (curFrame.offset_us / 1000).toFixed(2) : '0'} ms</span>
                        <span>{t("已揭示 ")}{Math.min(frameIdx + 1, frames.length)} / {frames.length} {t(" 帧")}</span>
                      </div>
                    </div>
                    <div className="semantic-events" ref={listRef}>
                      {sse.events.map((ev) => {
                        const revealed = ev.frameIndex <= frameIdx;
                        return (
                          <div key={ev.index} className={`sse-event ${revealed ? '' : 'future'} ${ev.frameIndex === frameIdx ? 'frame-current' : ''}`}>
                            <div className="sse-event-head">
                              <span className="mono">#{ev.index}</span>
                              <span className="muted mono">f{ev.frameSeq}</span>
                              {ev.done && <Badge tone="ok">DONE</Badge>}
                              {ev.role && <Badge tone="info">{ev.role}</Badge>}
                              {ev.finish && <Badge tone="warn">finish: {ev.finish}</Badge>}
                              {ev.model && <span className="muted small mono">{ev.model}</span>}
                            </div>
                            {ev.content ? (
                              <div className="sse-token mono">{ev.content}</div>
                            ) : (
                              <div className="sse-raw mono muted">{ev.dataRaw.length > 120 ? ev.dataRaw.slice(0, 120) + '…' : ev.dataRaw}</div>
                            )}
                          </div>
                        );
                      })}
                    </div>
                  </div>
                )
              ) : (
                <div className="nonstream-semantic">
                  <div className="semantic-head">
                    <span className="section-label">{t("响应体")}</span>
                    <div className="semantic-meta">
                      <Badge tone="info">{detail.response_body.kind}</Badge>
                      <span className="muted small">{fmtBytes(detail.response_body.size)}</span>
                    </div>
                  </div>
                  {detail.response_body.text ? (
                    detail.response_body.kind === 'json' ? <JsonCode text={detail.response_body.text} /> : <pre className="raw-pre mono">{detail.response_body.text}</pre>
                  ) : (
                    <EmptyState title={t("空响应体")} description={t("该请求没有文本响应体（{0}）。", [detail.response_body.kind])} />
                  )}
                </div>
              )
            )}

            {mode === 'raw' && (
              hasFrames ? (
                <div className="raw-frames">
                  <div className="frame-list" ref={listRef}>
                    {frames.map((f, i) => (
                      <button key={`${f.id}-${i}`} className={`frame-item ${i === frameIdx ? 'frame-current' : ''} ${i > frameIdx ? 'future' : ''}`} onClick={() => { setPlaying(false); setFrameIdx(i); }}>
                        <span className="mono muted">#{f.seq}</span>
                        <span className={`dir-badge dir-${f.direction}`}>{f.direction === 'c2s' ? 'C→S' : 'S→C'}</span>
                        <span className="mono frame-kind">{f.kind}</span>
                        {!!(f.meta && typeof f.meta === 'object' && (f.meta as Record<string, unknown>).heartbeat) && <Badge tone="warn">heartbeat</Badge>}
                        <span className="mono muted">{fmtBytes(f.data_size)}</span>
                        <span className="mono muted">{fmtMs(f.offset_us / 1000)}</span>
                        <span className="mono frame-preview">{f.text ? f.text.replace(/\s+/g, ' ').slice(0, 52) : '⟨binary⟩'}</span>
                      </button>
                    ))}
                  </div>
                  <div className="frame-detail">
                    {curFrame && (
                      <>
                        <div className="frame-detail-head">
                          <span>{t("帧 #")}{curFrame.seq}</span>
                          <span className="dir-badge">{curFrame.direction === 'c2s' ? 'Client → Server' : 'Server → Client'}</span>
                          <Badge tone="info">{curFrame.kind}</Badge>
                          <span className="mono muted">{curFrame.data_size} bytes · offset {curFrame.offset_us} µs</span>
                        </div>
                        {isJsonText(curFrame.text) ? (
                          <JsonCode text={prettyJson(curFrame.text)} />
                        ) : (
                          <pre className="raw-pre mono">{curFrame.text || t("（二进制帧，切换到 Hex 视图查看字节）")}</pre>
                        )}
                      </>
                    )}
                  </div>
                </div>
              ) : (
                <div className="raw-frames single">
                  <div className="frame-detail">
                    <div className="frame-detail-head"><span>{t("请求头")}</span></div>
                    <pre className="raw-pre mono">{headersText(detail.exchange.request_headers)}</pre>
                    <div className="frame-detail-head"><span>{t("响应头")}</span></div>
                    <pre className="raw-pre mono">{headersText(detail.exchange.response_headers)}</pre>
                    <div className="frame-detail-head"><span>{t("请求体")}</span><span className="mono muted">{fmtBytes(detail.request_body.size)}</span></div>
                    <pre className="raw-pre mono">{detail.request_body.text || t("（空）")}</pre>
                  </div>
                </div>
              )
            )}

            {mode === 'hex' && (
              <HexPanel frames={frames} curFrame={curFrame} frameIdx={frameIdx} fallback={detail.response_body} isWs={isWs} />
            )}
          </>
        ) : (
          <EmptyState title={t("暂无详情")} description={t("选择一个请求以加载详情。")} />
        )}
      </section>
    </div>
  );
}

function LLMSemanticPanel({ llm }: { llm: LLMDetail }) {
  const u = llm.usage || { input_tokens: 0, output_tokens: 0, total_tokens: 0 };
  const tools = llm.tool_calls || [];
  const argsText = (tc: { arguments?: unknown; arguments_raw?: string }) => {
    if (tc.arguments !== undefined) {
      try { return JSON.stringify(tc.arguments, null, 2); } catch { /* fall through */ }
    }
    return tc.arguments_raw || t("（空参数）");
  };
  return (
    <div className="llm-panel">
      <div className="llm-head">
        <Badge tone="info">{t("LLM 语义分轨")}</Badge>
        <span className="mono llm-model">{llm.model || 'unknown-model'}</span>
        <Badge tone="neutral">{llm.provider || 'unknown'}</Badge>
        <Badge tone="info">{llm.protocol || 'protocol'}</Badge>
        {llm.streaming ? <Badge tone="ok">streaming</Badge> : <Badge tone="neutral">non-stream</Badge>}
        {llm.finish_reason && <Badge tone={llm.finish_reason === 'stop' || llm.finish_reason === 'end_turn' || llm.finish_reason === 'tool_calls' ? 'ok' : 'warn'}>finish: {llm.finish_reason}</Badge>}
        {llm.error && <Badge tone="bad">{llm.error}</Badge>}
      </div>
      <div className="llm-metrics">
        <div><span>TTFT</span><b>{llm.ttft_ms !== undefined ? fmtMs(llm.ttft_ms) : '—'}</b></div>
        <div><span>TPOT</span><b>{llm.tpot_ms !== undefined ? `${llm.tpot_ms.toFixed(2)} ms/tok` : '—'}</b></div>
        <div><span>{t("总耗时")}</span><b>{llm.duration_ms !== undefined ? fmtMs(llm.duration_ms) : '—'}</b></div>
        <div><span>{t("输入 Token")}</span><b>{u.input_tokens ?? 0}</b></div>
        <div><span>{t("输出 Token")}</span><b>{u.output_tokens ?? llm.output_tokens ?? 0}</b></div>
        <div><span>{t("总 Token")}</span><b>{u.total_tokens ?? 0}</b></div>
        {(!!u.cache_read_tokens || !!u.cache_write_tokens) && <div><span>{t("缓存 Token")}</span><b>{(u.cache_read_tokens || 0) + (u.cache_write_tokens || 0)}</b></div>}
        {!!u.reasoning_tokens && <div><span>{t("推理 Token")}</span><b>{u.reasoning_tokens}</b></div>}
        {llm.cost?.estimated && (
          <div title={`in: $${llm.cost.input_usd.toFixed(6)} · out: $${llm.cost.output_usd.toFixed(6)} (${llm.cost.matched_rule || llm.model})`}>
            <span>{t("估算费用")}</span>
            <b>${llm.cost.total_usd < 0.01 ? llm.cost.total_usd.toFixed(5) : llm.cost.total_usd.toFixed(4)}</b>
          </div>
        )}
        <div><span>{t("SSE 事件")}</span><b>{llm.event_count ?? 0}</b></div>
      </div>
      {llm.prompt?.system_prompt && (
        <details className="llm-thinking llm-prompt-box">
          <summary>{t("System Prompt / 请求提示词")} ({llm.prompt.message_count || 0} msgs · {llm.prompt.tool_count || 0} tools)</summary>
          <pre className="raw-pre mono">{llm.prompt.system_prompt}</pre>
        </details>
      )}
      <div className="llm-tracks">
        <div className="llm-track">
          <div className="semantic-head">
            <span className="section-label">{t("思考链（Reasoning / Thinking）")}</span>
            <Badge tone={llm.thinking ? 'warn' : 'neutral'}>{llm.thinking ? `${llm.thinking.length} chars` : t("无")}</Badge>
          </div>
          {llm.thinking ? (
            <details className="llm-thinking">
              <summary>{t("展开 / 折叠思考链内容")}</summary>
              <pre className="raw-pre mono">{llm.thinking}</pre>
            </details>
          ) : (
            <div className="muted small">{t("该响应未包含思考链字段（如 reasoning_content / thinking / reasoning）。")}</div>
          )}
          <div className="semantic-head llm-content-head">
            <span className="section-label">{t("正文内容")}</span>
            <span className="muted small">{llm.content ? `${llm.content.length} chars` : t("空")}</span>
          </div>
          {llm.content ? <pre className="llm-content mono">{llm.content}</pre> : <div className="muted small">{t("（无正文文本，可能为纯 Tool Call 响应）")}</div>}
        </div>
        <div className="llm-track">
          <div className="semantic-head">
            <span className="section-label">Tool Calls</span>
            <Badge tone={tools.length ? 'ok' : 'neutral'}>{tools.length}</Badge>
          </div>
          {tools.length === 0 ? (
            <div className="muted small">{t("本次响应没有工具调用。")}</div>
          ) : (
            <div className="tool-call-list">
              {tools.map((tc, i) => (
                <div className={`tool-call-card ${tc.arguments_valid ? '' : 'invalid'}`} key={`${tc.id || 'tc'}-${i}`}>
                  <div className="tool-call-head">
                    <span className="mono tool-call-name">{tc.name || t("（未命名工具）")}</span>
                    <Badge tone={tc.arguments_valid ? 'ok' : 'bad'}>{tc.arguments_valid ? 'args valid JSON' : 'args invalid / truncated'}</Badge>
                    {tc.id && <span className="mono muted tiny">{tc.id}</span>}
                  </div>
                  <pre className="raw-pre mono tool-call-args">{argsText(tc)}</pre>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

function printableMagic(text: string): string {
  const head = (text || '').slice(0, 4);
  return /^[\x20-\x7e]{4}$/.test(head) ? head : 'BIN';
}

function nonAsciiCount(hex: string): number {
  let count = 0;
  for (let i = 0; i + 1 < hex.length; i += 2) {
    if (parseInt(hex.slice(i, i + 2), 16) >= 0x80) count++;
  }
  return count;
}

function reconstructed(frames: FrameDetail[], frameIdx: number, events: { frameIndex: number; content: string; done: boolean }[]): string {
  // Map frame index to cumulative SSE text so scrubbing is strictly frame-synchronized.
  const maxFrame = Math.min(frameIdx, frames.length - 1);
  let text = '';
  for (const ev of events) {
    if (ev.frameIndex <= maxFrame) text += ev.content;
  }
  return text;
}

function isJsonText(text: string): boolean {
  const t = (text || '').trim();
  if (!t || (t[0] !== '{' && t[0] !== '[')) return false;
  try {
    JSON.parse(t);
    return true;
  } catch {
    return false;
  }
}

function prettyJson(text: string): string {
  try {
    return JSON.stringify(JSON.parse(text), null, 2);
  } catch {
    return text;
  }
}

function headersText(headers?: Record<string, string[]>): string {
  if (!headers) return t("（无）");
  const lines: string[] = [];
  Object.entries(headers).forEach(([k, vals]) => {
    (vals || []).forEach((v) => lines.push(`${k}: ${v}`));
  });
  return lines.join('\n') || t("（无）");
}

function GrpcPanel({ detail }: { detail: ExchangeDetail }) {
  const g = detail.grpc;
  if (!g) {
    return <EmptyState title={t("缺少 gRPC 解码信息")} description={t("该请求没有 gRPC 元数据。")} />;
  }
  if (!g.schema_loaded) {
    return (
      <div className="grpc-panel grpc-empty">
        <div className="grpc-head"><Badge tone="warn">{t("gRPC · 未加载 Protobuf Schema")}</Badge><span className="mono muted small">{g.method}</span></div>
        <p className="muted">{t("启动 Studio 时传入 ")}<span className="mono">--proto &lt;file.proto&gt;</span>{t("、")}<span className="mono">--proto-dir &lt;dir&gt;</span> {t(" 或 ")}<span className="mono">--grpc-reflect &lt;target&gt;</span>{t("，即可将 length-prefixed Protobuf 帧解码为字段级 JSON 并参与语义差分与噪声屏蔽。")}</p>
      </div>
    );
  }
  if (g.error) {
    return (
      <div className="grpc-panel grpc-empty">
        <div className="grpc-head"><Badge tone="bad">{t("gRPC 解码失败")}</Badge><span className="mono muted small">{g.method}</span></div>
        <p className="muted">{g.error}</p>
      </div>
    );
  }
  const reqText = g.request === undefined ? '' : JSON.stringify(g.request, null, 2);
  const respText = g.response === undefined ? '' : JSON.stringify(g.response, null, 2);
  const respFrames = g.response_frames || [];
  return (
    <div className="grpc-panel">
      <div className="grpc-head">
        <Badge tone="info">gRPC Protobuf</Badge>
        <span className="mono grpc-rpc">{g.service} / {g.rpc}</span>
        <span className="muted small mono">in {g.input_type} · out {g.output_type}</span>
        {g.server_streaming && <Badge tone="warn">server streaming</Badge>}
        {g.client_streaming && <Badge tone="warn">client streaming</Badge>}
        <span className="muted small">{respFrames.length || 0} response frame(s)</span>
      </div>
      {g.request_error && <div className="form-error">{t("请求解码：")}{g.request_error}</div>}
      {g.response_error && <div className="form-error">{t("响应解码：")}{g.response_error}</div>}
      <div className="grpc-grid">
        <div className="grpc-column">
          <div className="semantic-head">
            <span className="section-label">{t("请求消息解码")}</span>
            <span className="muted small mono">{g.input_type}</span>
          </div>
          {reqText ? <JsonCode text={reqText} /> : <pre className="raw-pre mono muted">{t("（无请求消息或解码失败）")}</pre>}
        </div>
        <div className="grpc-column">
          <div className="semantic-head">
            <span className="section-label">{t("响应消息解码")}</span>
            <span className="muted small mono">{g.output_type}</span>
          </div>
          {respText ? <JsonCode text={respText} /> : <pre className="raw-pre mono muted">{t("（无响应消息或解码失败）")}</pre>}
        </div>
      </div>
      {(g.request_frames || []).length > 0 && (
        <div className="grpc-frames">
          <div className="section-label">{t("请求帧（C→S · {0}）", [g.request_frames?.length || 0])}</div>
          <div className="grpc-frame-list">
            {(g.request_frames || []).map((f) => (
              <div key={`req-${f.index}`} className={`grpc-frame ${f.error ? 'error' : ''}`}>
                <div className="grpc-frame-head">
                  <span className="mono">C→S frame #{f.index + 1}</span>
                  <span className="mono muted">{f.length} bytes</span>
                  {f.error ? <Badge tone="bad">decode error</Badge> : <Badge tone="ok">decoded</Badge>}
                </div>
                {f.error ? <div className="form-error">{f.error}</div> : <JsonCode text={JSON.stringify(f.message, null, 2)} />}
              </div>
            ))}
          </div>
        </div>
      )}
      {respFrames.length > 0 && (
        <div className="grpc-frames">
          <div className="section-label">{t("响应帧（S→C · length-prefixed Protobuf）")}</div>
          <div className="grpc-frame-list">
            {respFrames.map((f) => (
              <div key={f.index} className={`grpc-frame ${f.error ? 'error' : ''}`}>
                <div className="grpc-frame-head">
                  <span className="mono">frame #{f.index + 1}</span>
                  <span className="mono muted">{f.length} bytes</span>
                  {f.compressed && <Badge tone="warn">gzip</Badge>}
                  {f.trailer ? <Badge tone="info">gRPC-Web trailer</Badge> : f.error ? <Badge tone="bad">decode error</Badge> : <Badge tone="ok">decoded</Badge>}
                </div>
                {f.trailer ? <JsonCode text={JSON.stringify(f.trailers || {}, null, 2)} /> : f.error ? <div className="form-error">{f.error}</div> : <JsonCode text={JSON.stringify(f.message, null, 2)} />}
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

function WsBubbles({ frames, current, onPick }: { frames: FrameDetail[]; current: number; onPick: (i: number) => void }) {
  const endRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    endRef.current?.scrollIntoView({ block: 'nearest' });
  }, [current]);
  return (
    <div className="ws-stream">
      {frames.map((f, i) => {
        const c2s = f.direction === 'c2s';
        const revealed = i <= current;
        const isCur = i === current;
        const text = f.text || '';
        const json = isJsonText(text);
        const parsed = json ? prettyJson(text) : '';
        const binary = f.kind === 'binary' || f.kind === 'close';
        const closeCode = f.meta && typeof f.meta === 'object' ? (f.meta as Record<string, unknown>).close_code : undefined;
        return (
          <div key={`${f.id}-${i}`} className={`ws-bubble-row ${c2s ? 'c2s' : 's2c'} ${revealed ? '' : 'future'} ${isCur ? 'frame-current' : ''}`}>
            <button className={`ws-bubble ${c2s ? 'from-client' : 'from-server'} ${isCur ? 'current' : ''}`} onClick={() => onPick(i)}>
              <div className="ws-bubble-meta">
                <span className="mono">#{f.seq}</span>
                <span>{c2s ? 'Client → Server' : 'Server → Client'}</span>
                <Badge tone={binary ? 'warn' : 'info'}>{f.kind}</Badge>
                {!!(f.meta && typeof f.meta === 'object' && (f.meta as Record<string, unknown>).heartbeat) && <Badge tone="warn">{t("心跳")}</Badge>}
                <span className="mono">{fmtBytes(f.data_size)}</span>
                <span className="mono muted">{(f.offset_us / 1000).toFixed(2)} ms</span>
                {f.kind === 'close' && <Badge tone="bad">close {String(closeCode ?? '—')}</Badge>}
              </div>
              {f.kind === 'close' ? (
                <div className="ws-binary mono">
                  <span className="ws-magic close-magic">CLOSE</span>
                  <span>code {String(closeCode ?? '—')} · {f.data_size} bytes{f.meta && typeof (f.meta as Record<string, unknown>).close_reason === 'string' ? ` · ${(f.meta as Record<string, unknown>).close_reason}` : ''}</span>
                </div>
              ) : binary ? (
                <div className="ws-binary mono">
                  <span className="ws-magic">{printableMagic(text) || 'BIN'}</span>
                  <span>{f.data_size} {t(" bytes · 二进制帧（Hex 视图可查看字节边界）")}</span>
                </div>
              ) : json ? (
                <pre className="ws-json mono">{parsed}</pre>
              ) : (
                <div className="ws-text mono">{compactValue(text, 300)}</div>
              )}
            </button>
          </div>
        );
      })}
      <div ref={endRef} />
    </div>
  );
}

function HexPanel({ frames, curFrame, frameIdx, fallback, isWs }: { frames: FrameDetail[]; curFrame: FrameDetail | null; frameIdx: number; fallback: BodyView; isWs: boolean }) {
  const [showAll, setShowAll] = useState(false);
  const bytes = useMemo(() => {
    if (curFrame) return hexToBytes(curFrame.hex);
    return bodyBytes(fallback);
  }, [curFrame, fallback]);
  const valid = useMemo(() => isValidUTF8(bytes), [bytes]);
  const lines = useMemo(() => bytesToHexLines(bytes, 16), [bytes]);
  const multiCount = bytes.filter((b) => b >= 0x80).length;
  return (
    <div className="hex-panel">
      <div className="hex-head">
        <div>
          <span className="section-label">{t("UTF-8 字节边界 Hex 视图")}</span>
          <span className="muted small">
            {curFrame ? t("帧 #{0} · {1} · {2} · ", [curFrame.seq, curFrame.direction, curFrame.kind]) : t("响应体 · ")}
            {bytes.length} {t(" 字节 · ")}{multiCount} {t(" 个非 ASCII 字节")}</span>
        </div>
        <div className="hex-head-right">
          {(curFrame?.truncated || (!curFrame && fallback.truncated)) && <Badge tone="warn">{t("已截断")}</Badge>}
          {valid ? <Badge tone="ok">{t("UTF-8 合法")}</Badge> : <Badge tone="bad">{t("非法 UTF-8 字节边界")}</Badge>}
          {frames.length > 1 && (
            <label className="hex-toggle">
              <input type="checkbox" checked={showAll} onChange={(e) => setShowAll(e.target.checked)} /> {t(" 显示全部帧")}</label>
          )}
        </div>
      </div>
      <div className="hex-legend">
        <span><i className="hb hb-ascii" /> ASCII</span>
        <span><i className="hb hb-lead" /> {t(" 多字节起始")}</span>
        <span><i className="hb hb-cont" /> {t(" 续字节")}</span>
        <span><i className="hb hb-invalid" /> {t(" 非法/控制字节")}</span>
        {isWs && <span className="muted">{t("WebSocket 帧按方向独立校验")}</span>}
      </div>
      {showAll && frames.length > 1 ? (
        <div className="hex-all">
          {frames.map((f, i) => (
            <HexDump key={`${f.id}-${i}`} bytes={hexToBytes(f.hex)} title={`#${f.seq} ${f.direction} ${f.kind} · ${f.data_size} bytes`} active={i === frameIdx} />
          ))}
        </div>
      ) : lines.length === 0 ? (
        <EmptyState title={t("没有字节数据")} description={t("当前帧或响应体为空。")} />
      ) : (
        <div className="hex-dump">
          {lines.map((line) => (
            <div className="hex-line" key={line.offset}>
              <span className="hex-offset">{line.offset.toString(16).padStart(8, '0')}</span>
              <span className="hex-bytes">
                {line.bytes.map((b, i) => (
                  <span key={i} className={`hex-byte hb-${byteKind(b)}`}>{b.toString(16).padStart(2, '0')}</span>
                ))}
              </span>
              <span className="hex-ascii">{line.bytes.map((b) => asciiOf(b)).join('')}</span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

function HexDump({ bytes, title, active }: { bytes: Uint8Array; title: string; active?: boolean }) {
  const lines = bytesToHexLines(bytes, 16);
  const valid = isValidUTF8(bytes);
  return (
    <div className={`hex-frame ${active ? 'active' : ''}`}>
      <div className="hex-frame-head">
        <span className="mono">{title}</span>
        {valid ? <Badge tone="ok">valid</Badge> : <Badge tone="bad">invalid UTF-8</Badge>}
      </div>
      <div className="hex-dump compact">
        {lines.slice(0, 12).map((line) => (
          <div className="hex-line" key={line.offset}>
            <span className="hex-offset">{line.offset.toString(16).padStart(8, '0')}</span>
            <span className="hex-bytes">
              {line.bytes.map((b, i) => (
                <span key={i} className={`hex-byte hb-${byteKind(b)}`}>{b.toString(16).padStart(2, '0')}</span>
              ))}
            </span>
            <span className="hex-ascii">{line.bytes.map((b) => asciiOf(b)).join('')}</span>
          </div>
        ))}
        {lines.length > 12 && <div className="muted small">{t("… 省略 ")}{lines.length - 12} {t(" 行")}</div>}
      </div>
    </div>
  );
}
