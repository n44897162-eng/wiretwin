import { useEffect, useMemo, useRef, useState } from 'react';
import { Badge, EmptyState, ErrorPanel, JsonCode, MethodBadge, Skeleton, StatusBadge } from '../components';
import { IconPause, IconPlay, IconStepBack, IconStepForward, IconTraffic } from '../icons';
import type { BodyView, ExchangeDetail, ExchangeItem, FrameDetail } from '../types';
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

interface Props {
  exchanges: ExchangeItem[];
  selectedId: number | null;
  onSelectExchange: (id: number) => void;
  detail: ExchangeDetail | null;
  detailLoading: boolean;
  detailError: string | null;
  onRetryDetail: () => void;
  endpointFilter: string | null;
  onClearEndpointFilter: () => void;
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

export function TrafficView({ exchanges, selectedId, onSelectExchange, detail, detailLoading, detailError, onRetryDetail, endpointFilter, onClearEndpointFilter }: Props) {
  const [brush, setBrush] = useState<{ x1: number; x2: number; fromMs: number; toMs: number } | null>(null);
  const [drag, setDrag] = useState<{ x: number; y: number; moved: boolean } | null>(null);
  const overlayRef = useRef<HTMLDivElement>(null);
  const [mode, setMode] = useState<StreamMode>('semantic');
  const [playing, setPlaying] = useState(false);
  const [speed, setSpeed] = useState<Speed>(1);
  const [frameIdx, setFrameIdx] = useState(0);
  const listRef = useRef<HTMLDivElement>(null);

  const scoped = useMemo(() => {
    return endpointFilter ? exchanges.filter((e) => e.endpoint === endpointFilter || e.template === endpointFilter) : exchanges;
  }, [exchanges, endpointFilter]);

  const range = useMemo(() => {
    if (scoped.length === 0) return { min: 0, max: 1 };
    let min = Infinity;
    let max = -Infinity;
    scoped.forEach((e) => {
      const s = e.started_at_ns / 1e6;
      min = Math.min(min, s);
      max = Math.max(max, s + Math.max(e.duration_ms, 0.05));
    });
    return { min, max: max - min < 0.001 ? min + 1 : max };
  }, [scoped]);

  const rows = useMemo(() => {
    if (!brush) return scoped;
    return scoped.filter((e) => {
      const s = e.started_at_ns / 1e6;
      return s >= brush.fromMs && s <= brush.toMs;
    });
  }, [scoped, brush]);

  const frames = detail?.frames || [];
  const sse = useMemo(() => parseSSEStream(frames), [frames]);
  const isWs = detail?.exchange.protocol === 'ws';
  const isGrpc = detail?.exchange.protocol === 'grpc';
  const hasFrames = frames.length > 0;
  const curFrame: FrameDetail | null = frames.length > 0 ? frames[Math.min(frameIdx, frames.length - 1)] : null;

  useEffect(() => {
    const n = detail?.frames.length || 0;
    setFrameIdx(n > 0 ? n - 1 : 0);
    setPlaying(false);
  }, [selectedId, detail?.exchange.id, detail?.frames.length]);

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
          <h1>瀑布流与流式分帧播放器</h1>
          <p className="view-sub">微秒级时间轴分段着色 · 时间区间框选过滤 · SSE Token 到达回放 / WebSocket 双向消息气泡流。</p>
        </div>
        <div className="view-head-actions">
          {endpointFilter && (
            <button className="chip chip-active" onClick={onClearEndpointFilter} title="清除端点筛选">
              端点：<span className="mono">{endpointFilter}</span> ✕
            </button>
          )}
          {brush && (
            <button className="chip chip-active" onClick={() => setBrush(null)}>
              区间 {(brush.fromMs - range.min).toFixed(2)} – {(brush.toMs - range.min).toFixed(2)} ms ✕
            </button>
          )}
        </div>
      </div>

      <section className="panel waterfall-panel">
        <div className="panel-head">
          <div>
            <h3>请求瀑布流</h3>
            <span className="panel-sub">
              {rows.length} / {scoped.length} 个请求 · 总跨度 {fmtMs(totalSpan)} · 点击选择 / 拖拽框选时间区间
            </span>
          </div>
          <div className="wf-legend">
            <span><i className="wf-seg seg-ttft" /> 建连 / TTFT</span>
            <span><i className="wf-seg seg-stream" /> 流式传输</span>
            <span><i className="wf-seg seg-http" /> 常规响应</span>
          </div>
        </div>
        {scoped.length === 0 ? (
          <EmptyState icon={<IconTraffic size={24} />} title="没有可展示的请求" description="调整左侧筛选条件或录制更多流量。" />
        ) : (
          <div className="waterfall" style={{ height: HEAD_H + Math.max(rows.length, 1) * ROW_H + 8 }}>
            <div className="wf-left-head">请求</div>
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
            <h3>流式分帧播放器</h3>
            <span className="panel-sub">
              {selected ? (
                <>
                  #{selected.seq} <MethodBadge method={selected.method} /> <span className="mono">{selected.path}</span> · <Badge tone={protocolTone(selected.protocol)}>{selected.protocol.toUpperCase()}</Badge> · {frames.length} 帧
                </>
              ) : (
                '从上方瀑布流选择一个请求'
              )}
            </span>
          </div>
          <div className="stream-tabs">
            <button className={mode === 'semantic' ? 'active' : ''} onClick={() => switchMode('semantic')}>语义重组视图</button>
            <button className={mode === 'raw' ? 'active' : ''} onClick={() => switchMode('raw')}>原始帧视图</button>
            <button className={mode === 'hex' ? 'active' : ''} onClick={() => switchMode('hex')}>UTF-8 字节边界 Hex</button>
          </div>
        </div>

        {!selected ? (
          <EmptyState icon={<IconTraffic size={24} />} title="未选择请求" description="点击上方瀑布流中的任意请求行，查看 SSE 语义重组、WS 消息气泡流与字节级 Hex 检视。" />
        ) : detailLoading ? (
          <div className="stream-loading">
            <Skeleton height={44} radius={10} />
            <Skeleton height={160} radius={12} />
          </div>
        ) : detailError ? (
          <ErrorPanel title="交换详情加载失败" message={detailError} onRetry={onRetryDetail} />
        ) : detail ? (
          <>
            <div className="player-controls">
              <button className="icon-btn primary" onClick={() => { if (!hasFrames) return; if (!playing && frameIdx >= frames.length - 1) setFrameIdx(0); setPlaying((p) => !p); }} disabled={!hasFrames} aria-label={playing ? '暂停' : '播放'}>
                {playing ? <IconPause size={16} /> : <IconPlay size={16} />}
              </button>
              <button className="icon-btn" onClick={() => setFrameIdx((i) => Math.max(0, i - 1))} disabled={!hasFrames || frameIdx <= 0} aria-label="上一帧"><IconStepBack size={15} /></button>
              <button className="icon-btn" onClick={() => setFrameIdx((i) => Math.min(Math.max(0, frames.length - 1), i + 1))} disabled={!hasFrames || frameIdx >= frames.length - 1} aria-label="下一帧"><IconStepForward size={15} /></button>
              <input
                className="frame-range"
                type="range"
                min={0}
                max={Math.max(0, frames.length - 1)}
                value={Math.min(frameIdx, Math.max(0, frames.length - 1))}
                onChange={(e) => { setPlaying(false); setFrameIdx(Number(e.target.value)); }}
                disabled={!hasFrames}
                aria-label="帧进度"
              />
              <span className="mono frame-counter">{hasFrames ? `${frameIdx + 1} / ${frames.length}` : '无分帧'}</span>
              <select className="speed-select" value={speed} onChange={(e) => setSpeed(Number(e.target.value) as Speed)} disabled={!hasFrames} aria-label="播放倍速">
                {[0.5, 1, 2, 4].map((s) => <option key={s} value={s}>{s}×</option>)}
              </select>
              <button className="btn btn-ghost btn-sm" onClick={() => { setPlaying(false); setFrameIdx(0); }} disabled={!hasFrames}>重置</button>
              <div className="player-metrics">
                <span>时长 <b>{fmtMs(selectedDurationMs)}</b></span>
                <span>TTFT <b>{fmtMs(selectedTtftMs)}</b></span>
                <span>大小 <b>{fmtBytes(hasFrames ? frameBytes : selectedItem?.response_body_size ?? 0)}</b></span>
              </div>
            </div>

            {mode === 'semantic' && (
              isGrpc ? (
                <GrpcPanel detail={detail} />
              ) : hasFrames ? (
                isWs ? (
                  <WsBubbles frames={frames} current={frameIdx} onPick={(i) => { setPlaying(false); setFrameIdx(i); }} />
                ) : (
                  <div className="sse-semantic">
                    <div className="semantic-main">
                      <div className="semantic-head">
                        <span className="section-label">语义重组文本</span>
                        <div className="semantic-meta">
                          {sse.done ? <Badge tone="ok">[DONE] 已收到</Badge> : <Badge tone="warn">缺少 [DONE]</Badge>}
                          <span className="muted small">{sse.eventCount} 个事件 · {sse.totalBytes} 字节</span>
                        </div>
                      </div>
                      <div className="semantic-text mono">
                        {reconstructed(frames, frameIdx, sse.events.map((e) => ({ frameIndex: e.frameIndex, content: e.content, done: e.done })))}
                        {playing && <span className="caret" />}
                        {sse.logicalText === '' && <span className="muted">（当前帧之前没有文本内容）</span>}
                      </div>
                      <div className="semantic-footer">
                        <span>当前帧 #{curFrame?.seq ?? 0} · offset {curFrame ? (curFrame.offset_us / 1000).toFixed(2) : '0'} ms</span>
                        <span>已揭示 {Math.min(frameIdx + 1, frames.length)} / {frames.length} 帧</span>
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
                    <span className="section-label">响应体</span>
                    <div className="semantic-meta">
                      <Badge tone="info">{detail.response_body.kind}</Badge>
                      <span className="muted small">{fmtBytes(detail.response_body.size)}</span>
                    </div>
                  </div>
                  {detail.response_body.text ? (
                    detail.response_body.kind === 'json' ? <JsonCode text={detail.response_body.text} /> : <pre className="raw-pre mono">{detail.response_body.text}</pre>
                  ) : (
                    <EmptyState title="空响应体" description={`该请求没有文本响应体（${detail.response_body.kind}）。`} />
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
                          <span>帧 #{curFrame.seq}</span>
                          <span className="dir-badge">{curFrame.direction === 'c2s' ? 'Client → Server' : 'Server → Client'}</span>
                          <Badge tone="info">{curFrame.kind}</Badge>
                          <span className="mono muted">{curFrame.data_size} bytes · offset {curFrame.offset_us} µs</span>
                        </div>
                        {isJsonText(curFrame.text) ? (
                          <JsonCode text={prettyJson(curFrame.text)} />
                        ) : (
                          <pre className="raw-pre mono">{curFrame.text || '（二进制帧，切换到 Hex 视图查看字节）'}</pre>
                        )}
                      </>
                    )}
                  </div>
                </div>
              ) : (
                <div className="raw-frames single">
                  <div className="frame-detail">
                    <div className="frame-detail-head"><span>请求头</span></div>
                    <pre className="raw-pre mono">{headersText(detail.exchange.request_headers)}</pre>
                    <div className="frame-detail-head"><span>响应头</span></div>
                    <pre className="raw-pre mono">{headersText(detail.exchange.response_headers)}</pre>
                    <div className="frame-detail-head"><span>请求体</span><span className="mono muted">{fmtBytes(detail.request_body.size)}</span></div>
                    <pre className="raw-pre mono">{detail.request_body.text || '（空）'}</pre>
                  </div>
                </div>
              )
            )}

            {mode === 'hex' && (
              <HexPanel frames={frames} curFrame={curFrame} frameIdx={frameIdx} fallback={detail.response_body} isWs={isWs} />
            )}
          </>
        ) : (
          <EmptyState title="暂无详情" description="选择一个请求以加载详情。" />
        )}
      </section>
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
  if (!headers) return '（无）';
  const lines: string[] = [];
  Object.entries(headers).forEach(([k, vals]) => {
    (vals || []).forEach((v) => lines.push(`${k}: ${v}`));
  });
  return lines.join('\n') || '（无）';
}

function GrpcPanel({ detail }: { detail: ExchangeDetail }) {
  const g = detail.grpc;
  if (!g) {
    return <EmptyState title="缺少 gRPC 解码信息" description="该请求没有 gRPC 元数据。" />;
  }
  if (!g.schema_loaded) {
    return (
      <div className="grpc-panel grpc-empty">
        <div className="grpc-head"><Badge tone="warn">gRPC · 未加载 Protobuf Schema</Badge><span className="mono muted small">{g.method}</span></div>
        <p className="muted">启动 Studio 时传入 <span className="mono">--proto &lt;file.proto&gt;</span>、<span className="mono">--proto-dir &lt;dir&gt;</span> 或 <span className="mono">--grpc-reflect &lt;target&gt;</span>，即可将 length-prefixed Protobuf 帧解码为字段级 JSON 并参与语义差分与噪声屏蔽。</p>
      </div>
    );
  }
  if (g.error) {
    return (
      <div className="grpc-panel grpc-empty">
        <div className="grpc-head"><Badge tone="bad">gRPC 解码失败</Badge><span className="mono muted small">{g.method}</span></div>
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
      {g.request_error && <div className="form-error">请求解码：{g.request_error}</div>}
      {g.response_error && <div className="form-error">响应解码：{g.response_error}</div>}
      <div className="grpc-grid">
        <div className="grpc-column">
          <div className="semantic-head">
            <span className="section-label">请求消息解码</span>
            <span className="muted small mono">{g.input_type}</span>
          </div>
          {reqText ? <JsonCode text={reqText} /> : <pre className="raw-pre mono muted">（无请求消息或解码失败）</pre>}
        </div>
        <div className="grpc-column">
          <div className="semantic-head">
            <span className="section-label">响应消息解码</span>
            <span className="muted small mono">{g.output_type}</span>
          </div>
          {respText ? <JsonCode text={respText} /> : <pre className="raw-pre mono muted">（无响应消息或解码失败）</pre>}
        </div>
      </div>
      {respFrames.length > 0 && (
        <div className="grpc-frames">
          <div className="section-label">逐帧解码（length-prefixed Protobuf）</div>
          <div className="grpc-frame-list">
            {respFrames.map((f) => (
              <div key={f.index} className={`grpc-frame ${f.error ? 'error' : ''}`}>
                <div className="grpc-frame-head">
                  <span className="mono">frame #{f.index + 1}</span>
                  <span className="mono muted">{f.length} bytes</span>
                  {f.compressed && <Badge tone="warn">gzip</Badge>}
                  {f.error ? <Badge tone="bad">decode error</Badge> : <Badge tone="ok">decoded</Badge>}
                </div>
                {f.error ? <div className="form-error">{f.error}</div> : <JsonCode text={JSON.stringify(f.message, null, 2)} />}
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
                  <span>{f.data_size} bytes · 二进制帧（Hex 视图可查看字节边界）</span>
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
          <span className="section-label">UTF-8 字节边界 Hex 视图</span>
          <span className="muted small">
            {curFrame ? `帧 #${curFrame.seq} · ${curFrame.direction} · ${curFrame.kind} · ` : '响应体 · '}
            {bytes.length} 字节 · {multiCount} 个非 ASCII 字节
          </span>
        </div>
        <div className="hex-head-right">
          {valid ? <Badge tone="ok">UTF-8 合法</Badge> : <Badge tone="bad">非法 UTF-8 字节边界</Badge>}
          {frames.length > 1 && (
            <label className="hex-toggle">
              <input type="checkbox" checked={showAll} onChange={(e) => setShowAll(e.target.checked)} /> 显示全部帧
            </label>
          )}
        </div>
      </div>
      <div className="hex-legend">
        <span><i className="hb hb-ascii" /> ASCII</span>
        <span><i className="hb hb-lead" /> 多字节起始</span>
        <span><i className="hb hb-cont" /> 续字节</span>
        <span><i className="hb hb-invalid" /> 非法/控制字节</span>
        {isWs && <span className="muted">WebSocket 帧按方向独立校验</span>}
      </div>
      {showAll && frames.length > 1 ? (
        <div className="hex-all">
          {frames.map((f, i) => (
            <HexDump key={`${f.id}-${i}`} bytes={hexToBytes(f.hex)} title={`#${f.seq} ${f.direction} ${f.kind} · ${f.data_size} bytes`} active={i === frameIdx} />
          ))}
        </div>
      ) : lines.length === 0 ? (
        <EmptyState title="没有字节数据" description="当前帧或响应体为空。" />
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
        {lines.length > 12 && <div className="muted small">… 省略 {lines.length - 12} 行</div>}
      </div>
    </div>
  );
}
