import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { apiDownload, apiGet, apiPost, apiPut, apiUpload } from '../api';
import { Badge, EmptyState, ErrorPanel } from '../components';
import { IconCheck, IconCopy, IconRefresh, IconTerminal, IconTraffic } from '../icons';
import type { ExchangeDetail, ExchangeItem, MockRule, MocksPayload, RecordStatus, SessionEntry, SessionInfo, SessionsPayload } from '../types';
import { copyText as copyToClipboard, fmtBytes, fmtClock } from '../util';
import { t } from '../i18n';

interface Props {
  sessionInfo: SessionInfo | null;
  exchanges: ExchangeItem[];
  onSessionChanged: () => Promise<void>;
  notify: (text: string, kind?: 'info' | 'error' | 'ok') => void;
}

function headersToText(headers?: Record<string, string[]>): string {
  if (!headers) return '';
  const lines: string[] = [];
  Object.entries(headers).forEach(([k, vals]) => {
    const lk = k.toLowerCase();
    if (lk === 'content-length' || lk === 'date' || lk === 'connection' || lk === 'transfer-encoding') return;
    (vals || []).forEach((v) => lines.push(`${k}: ${v}`));
  });
  return lines.join('\n');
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

export function SessionsView({ sessionInfo, exchanges, onSessionChanged, notify }: Props) {
  const [sessions, setSessions] = useState<SessionEntry[]>([]);
  const [sessionsErr, setSessionsErr] = useState<string | null>(null);
  const [sessionsLoading, setSessionsLoading] = useState(true);
  const [opening, setOpening] = useState<string | null>(null);

  const [record, setRecord] = useState<RecordStatus>({ running: false });
  const [recName, setRecName] = useState('');
  const [recUpstream, setRecUpstream] = useState('');
  const [recListen, setRecListen] = useState('127.0.0.1:0');
  const [recRedact, setRecRedact] = useState('mask');
  const [recBusy, setRecBusy] = useState(false);
  const [recError, setRecError] = useState<string | null>(null);

  const [mocks, setMocks] = useState<MockRule[]>([]);
  const [mockFile, setMockFile] = useState('');
  const [mocksErr, setMocksErr] = useState<string | null>(null);
  const [mockBusy, setMockBusy] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [mockMethod, setMockMethod] = useState('GET');
  const [mockPath, setMockPath] = useState('');
  const [mockStatus, setMockStatus] = useState('200');
  const [mockHeaders, setMockHeaders] = useState('Content-Type: application/json');
  const [mockBody, setMockBody] = useState('{\n  "ok": true\n}');
  const [mockDelay, setMockDelay] = useState('0');
  const [mockEnabled, setMockEnabled] = useState(true);
  const [prefillId, setPrefillId] = useState<string>('');

  const [dragOver, setDragOver] = useState(false);
  const [harBusy, setHarBusy] = useState(false);
  const fileRef = useRef<HTMLInputElement>(null);
  const openingRef = useRef(false);
  const uploadInFlightRef = useRef(false);

  const loadSessions = useCallback(async () => {
    setSessionsLoading(true);
    try {
      const res = await apiGet<SessionsPayload>('/api/sessions');
      setSessions(res.sessions || []);
      setSessionsErr(null);
    } catch (err) {
      setSessionsErr(err instanceof Error ? err.message : String(err));
    } finally {
      setSessionsLoading(false);
    }
  }, []);

  const loadMocks = useCallback(async () => {
    try {
      const res = await apiGet<MocksPayload>('/api/mocks');
      setMocks(res.mocks || []);
      setMockFile(res.file || '');
      setMocksErr(null);
    } catch (err) {
      setMocksErr(err instanceof Error ? err.message : String(err));
    }
  }, []);

  const loadRecord = useCallback(async () => {
    try {
      const res = await apiGet<RecordStatus>('/api/record/status');
      setRecord(res);
    } catch {
      /* ignore polling errors */
    }
  }, []);

  useEffect(() => {
    void loadSessions();
    void loadMocks();
    void loadRecord();
  }, [loadSessions, loadMocks, loadRecord, sessionInfo?.session.id]);

  useEffect(() => {
    const timer = window.setInterval(() => { void loadRecord(); }, 1000);
    return () => window.clearInterval(timer);
  }, [loadRecord]);

  const prefillSessionRef = useRef(sessionInfo?.session.id || '');
  useEffect(() => {
    const sid = sessionInfo?.session.id || '';
    if (prefillSessionRef.current !== sid) {
      prefillSessionRef.current = sid;
      setPrefillId('');
    }
  }, [sessionInfo?.session.id]);

  useEffect(() => {
    if (exchanges.length === 0) {
      if (prefillId) setPrefillId('');
      return;
    }
    if (!prefillId || !exchanges.some((ex) => String(ex.id) === prefillId)) {
      setPrefillId(String(exchanges[0].id));
    }
  }, [exchanges, prefillId]);

  const openSession = async (path: string) => {
    if (openingRef.current) return;
    if (record.running) {
      notify(t("录制进行中，请先停止录制再切换会话"), 'error');
      return;
    }
    openingRef.current = true;
    setOpening(path);
    try {
      await apiPost('/api/session/open', { path });
      notify(t("已切换会话：{0}", [path.split(/[\\/]/).pop()]), 'ok');
      await onSessionChanged();
      await Promise.all([loadSessions(), loadMocks()]);
    } catch (err) {
      notify(t("切换会话失败：") + (err instanceof Error ? err.message : String(err)), 'error');
    } finally {
      openingRef.current = false;
      setOpening(null);
    }
  };

  const startRecording = async () => {
    if (!recUpstream.trim()) {
      notify(t("请填写上游地址（例如 http://127.0.0.1:18101）"), 'error');
      return;
    }
    setRecBusy(true);
    setRecError(null);
    try {
      const res = await apiPost<RecordStatus>('/api/record/start', {
        name: recName.trim(), upstream: recUpstream.trim(), listen: recListen.trim() || '127.0.0.1:0', redact: recRedact,
      });
      setRecord(res);
      notify(t("录制已启动：{0}", [res.url || '']), 'ok');
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      setRecError(msg);
      notify(t("启动录制失败：") + msg, 'error');
    } finally {
      setRecBusy(false);
    }
  };

  const stopRecording = async () => {
    setRecBusy(true);
    setRecError(null);
    try {
      const res = await apiPost<{ stopped: boolean; session_path?: string }>('/api/record/stop');
      await loadRecord();
      if (res.stopped) {
        notify(t("录制已停止并打开新会话"), 'ok');
        await onSessionChanged();
        await Promise.all([loadSessions(), loadMocks()]);
      }
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      setRecError(msg);
      notify(t("停止录制失败：") + msg, 'error');
    } finally {
      setRecBusy(false);
    }
  };

  const uploadHAR = async (file: File) => {
    setHarBusy(true);
    try {
      const fd = new FormData();
      fd.append('file', file, file.name);
      fd.append('name', file.name.replace(/\.har$/i, '') || 'har-import');
      await apiUpload('/api/import/har', fd);
      notify(t("HAR 已导入并打开：{0}", [file.name]), 'ok');
      await onSessionChanged();
      await Promise.all([loadSessions(), loadMocks()]);
    } catch (err) {
      notify(t("导入 HAR 失败：") + (err instanceof Error ? err.message : String(err)), 'error');
    } finally {
      setHarBusy(false);
      if (fileRef.current) fileRef.current.value = '';
    }
  };

  const uploadPostman = async (file: File) => {
    setHarBusy(true);
    try {
      const fd = new FormData();
      fd.append('file', file, file.name);
      await apiUpload('/api/import/postman', fd);
      notify(t("Postman 集合已导入并打开：{0}", [file.name]), 'ok');
      await onSessionChanged();
      await Promise.all([loadSessions(), loadMocks()]);
    } catch (err) {
      notify(t("导入 Postman 集合失败：") + (err instanceof Error ? err.message : String(err)), 'error');
    } finally {
      setHarBusy(false);
      if (fileRef.current) fileRef.current.value = '';
    }
  };

  const uploadWT = async (file: File) => {
    setHarBusy(true);
    try {
      const fd = new FormData();
      fd.append('file', file, file.name);
      await apiUpload('/api/import/wt', fd);
      notify(t(".wt 会话已上传并打开：{0}", [file.name]), 'ok');
      await onSessionChanged();
      await Promise.all([loadSessions(), loadMocks()]);
    } catch (err) {
      notify(t("上传 .wt 会话失败：") + (err instanceof Error ? err.message : String(err)), 'error');
    } finally {
      setHarBusy(false);
      if (fileRef.current) fileRef.current.value = '';
    }
  };

  const resetFileInput = () => {
    if (fileRef.current) fileRef.current.value = '';
  };

  const uploadFile = async (file: File) => {
    if (uploadInFlightRef.current) return;
    if (record.running) {
      notify(t("录制进行中，请先停止录制再导入会话"), 'error');
      resetFileInput();
      return;
    }
    const isWT = /\.wt$/i.test(file.name);
    const isHAR = /\.(har|json)$/i.test(file.name);
    if (!isWT && !isHAR) {
      notify(t("仅支持导入 .har 或 .wt 文件"), 'error');
      resetFileInput();
      return;
    }
    if (isHAR && file.size > 64 * 1024 * 1024) {
      notify(t("HAR 文件不能超过 64MB"), 'error');
      resetFileInput();
      return;
    }
    if (isWT && file.size > 256 * 1024 * 1024) {
      notify(t("会话文件不能超过 256MB"), 'error');
      resetFileInput();
      return;
    }
    uploadInFlightRef.current = true;
    try {
      if (isWT) {
        await uploadWT(file);
      } else {
        let isPostman = /postman/i.test(file.name);
        if (!isPostman && /\.json$/i.test(file.name) && file.size < 16 * 1024 * 1024) {
          try {
            const head = await file.slice(0, 4096).text();
            if (head.includes('getpostman.com') || (head.includes('"item"') && !head.includes('"log"'))) {
              isPostman = true;
            }
          } catch {
            /* fallback to HAR */
          }
        }
        if (isPostman) await uploadPostman(file);
        else await uploadHAR(file);
      }
    } finally {
      uploadInFlightRef.current = false;
      resetFileInput();
    }
  };

  const exportMocksYAML = async () => {
    try {
      await apiDownload('/api/mocks/export', undefined, '.wiretwin-mocks.yaml');
      notify(t("Mock YAML 已导出"), 'ok');
    } catch (err) {
      notify(t("导出 Mock YAML 失败：") + (err instanceof Error ? err.message : String(err)), 'error');
    }
  };

  const persistMocks = async (next: MockRule[], message: string): Promise<boolean> => {
    setMockBusy(true);
    try {
      const res = await apiPut<MocksPayload>('/api/mocks', { mocks: next });
      setMocks(res.mocks || []);
      setMockFile(res.file || mockFile);
      setMocksErr(null);
      notify(message, 'ok');
      return true;
    } catch (err) {
      notify(t("保存 Mock 模板失败：") + (err instanceof Error ? err.message : String(err)), 'error');
      return false;
    } finally {
      setMockBusy(false);
    }
  };

  const resetMockForm = () => {
    setEditingId(null);
    setMockMethod('GET');
    setMockPath('');
    setMockStatus('200');
    setMockHeaders('Content-Type: application/json');
    setMockBody('{\n  "ok": true\n}');
    setMockDelay('0');
    setMockEnabled(true);
  };

  const editMock = (m: MockRule) => {
    setEditingId(m.id || null);
    setMockMethod(m.method || 'GET');
    setMockPath(m.path || '');
    setMockStatus(String(m.status || 200));
    setMockHeaders(Object.entries(m.headers || {}).map(([k, v]) => `${k}: ${v}`).join('\n'));
    setMockBody(m.body || '');
    setMockDelay(String(m.delay_ms || 0));
    setMockEnabled(m.enabled !== false);
  };

  const saveMock = async () => {
    const path = mockPath.trim();
    if (!path) {
      notify(t("Mock 路径不能为空"), 'error');
      return;
    }
    const status = Number(mockStatus);
    if (!Number.isInteger(status) || status < 100 || status > 599) {
      notify(t("状态码需为 100–599 的整数"), 'error');
      return;
    }
    const delay = Number(mockDelay);
    if (!Number.isFinite(delay) || delay < 0 || delay > 60000) {
      notify(t("延迟需为 0–60000 ms 的数字"), 'error');
      return;
    }
    const rule: MockRule = {
      id: editingId || undefined,
      method: mockMethod.trim().toUpperCase() || '*',
      path,
      status,
      headers: parseHeaderLines(mockHeaders),
      body: mockBody,
      delay_ms: Math.round(delay),
      enabled: mockEnabled,
    };
    const next = editingId ? mocks.map((m) => (m.id === editingId ? { ...m, ...rule } : m)) : [...mocks, rule];
    const ok = await persistMocks(next, editingId ? t("Mock 模板已更新并热应用") : t("Mock 模板已创建并热应用"));
    if (ok) resetMockForm();
  };

  const deleteMock = async (id?: string) => {
    if (!id) return;
    await persistMocks(mocks.filter((m) => m.id !== id), t("Mock 模板已删除"));
    if (editingId === id) resetMockForm();
  };

  const toggleMock = async (m: MockRule) => {
    if (!m.id) return;
    await persistMocks(mocks.map((x) => (x.id === m.id ? { ...x, enabled: !x.enabled } : x)), m.enabled ? t("Mock 已停用") : t("Mock 已启用"));
  };

  const prefillFromExchange = async () => {
    if (!prefillId) return;
    try {
      const detail = await apiGet<ExchangeDetail>(`/api/exchanges/${prefillId}`);
      const ex = detail.exchange;
      setEditingId(null);
      setMockMethod(ex.method);
      setMockPath(ex.template || ex.path);
      setMockStatus(String(ex.status || 200));
      setMockHeaders(headersToText(ex.response_headers) || 'Content-Type: application/json');
      setMockBody(detail.response_body.text || '');
      setMockDelay('0');
      setMockEnabled(true);
      notify(t("已从 #{0} {1} {2} 载入响应模板", [ex.seq, ex.method, ex.template || ex.path]), 'info');
    } catch (err) {
      notify(t("载入请求模板失败：") + (err instanceof Error ? err.message : String(err)), 'error');
    }
  };

  const copyText = async (text: string) => {
    if (await copyToClipboard(text)) notify(t("已复制：") + text, 'ok');
    else notify(t("复制失败，请手动选择文本"), 'error');
  };

  const currentPath = sessionInfo?.session_path || '';
  const mockCount = useMemo(() => mocks.filter((m) => m.enabled).length, [mocks]);

  return (
    <div className="view sessions-view">
      <div className="view-head">
        <div>
          <div className="eyebrow">RECORD · SWITCH · MOCK</div>
          <h1>{t("会话、录制与 Mock 工作台")}</h1>
          <p className="view-sub">{t("一键开始/停止录制、拖入 HAR 导入、切换多个 ")}<span className="mono">.wt</span> {t(" 会话，并把任意接口响应保存为可视化 Mock 模板（写入 ")}<span className="mono">.wiretwin-mocks.yaml</span> {t(" 并热更新到回放）。")}</p>
        </div>
        <div className="view-head-actions">
          <button className="btn btn-ghost btn-sm" onClick={() => { void Promise.all([loadSessions(), loadMocks(), loadRecord()]); }}><IconRefresh size={14} /> {t(" 刷新")}</button>
        </div>
      </div>

      <div className="sessions-grid">
        <section className="panel sessions-panel">
          <div className="panel-head">
            <div>
              <h3>{t("当前会话")}</h3>
              <span className="panel-sub">{sessionInfo?.session.name || t("加载中…")} · {t("{0} 个交换 · {1} 个端点", [sessionInfo?.analysis_summary.exchange_count ?? 0, sessionInfo?.analysis_summary.endpoint_count ?? 0])}</span>
            </div>
            <Badge tone="info">{sessionInfo?.session.source || '—'}</Badge>
          </div>
          <div className="session-current-card">
            <div className="session-current-icon"><IconTerminal size={18} /></div>
            <div className="session-current-info">
              <div className="session-current-name">{sessionInfo?.session.name || '—'}</div>
              <div className="mono muted small session-path" title={currentPath}>{currentPath || t("（未知路径）")}</div>
            </div>
          </div>
          <div className="panel-head compact">
            <div>
              <h3>{t("会话文件")}</h3>
              <span className="panel-sub">{t("扫描当前会话目录与 --session-dir 中的 .wt 文件，点击即切换（含分析、回放与 Mock 热重载）。")}</span>
            </div>
          </div>
          {sessionsErr ? (
            <ErrorPanel title={t("会话列表加载失败")} message={sessionsErr} onRetry={() => { void loadSessions(); }} />
          ) : sessionsLoading && sessions.length === 0 ? (
            <EmptyState title={t("正在扫描会话…")} description={t("读取 .wt 会话文件。")} />
          ) : sessions.length === 0 ? (
            <EmptyState icon={<IconTerminal size={22} />} title={t("没有发现 .wt 会话")} description={t("使用下方录制或拖入 HAR 创建第一个会话。")} />
          ) : (
            <div className="session-list">
              {sessions.map((s) => (
                <div key={s.path} className={`session-row ${s.current ? 'current' : ''}`}>
                  <div className="session-row-main">
                    <div className="session-row-name">
                      {s.name}
                      {s.current && <Badge tone="ok">{t("当前")}</Badge>}
                    </div>
                    <div className="mono muted tiny session-row-path" title={s.path}>{s.path}</div>
                  </div>
                  <div className="session-row-meta mono tiny muted">{fmtBytes(s.size)} · {fmtClock(s.updated_at)}</div>
                  <button
                    className="btn btn-sm btn-ghost"
                    disabled={s.current || !!opening || record.running}
                    onClick={() => { void openSession(s.path); }}
                  >
                    {opening === s.path ? t("打开中…") : s.current ? t("已打开") : t("打开")}
                  </button>
                </div>
              ))}
            </div>
          )}
        </section>

        <section className="panel sessions-panel">
          <div className="panel-head">
            <div>
              <h3>{t("一键录制")}</h3>
              <span className="panel-sub">{t("在 Studio 内启动录制代理，停止后自动保存为 .wt 并切换过去。")}</span>
            </div>
            {record.running ? <Badge tone="ok">{t("录制中")}</Badge> : <Badge tone="neutral">{t("空闲")}</Badge>}
          </div>
          {record.running ? (
            <div className="record-running">
              <div className="record-url-row">
                <span className="section-label">{t("录制代理地址")}</span>
                <div className="record-url mono">{record.url}</div>
                <button className="btn btn-sm btn-ghost" onClick={() => { if (record.url) void copyText(record.url); }}><IconCopy size={14} /> {t(" 复制")}</button>
              </div>
              <div className="record-stats">
                <div><span className="muted small">{t("会话")}</span><b>{record.name}</b></div>
                <div><span className="muted small">{t("上游")}</span><span className="mono small">{record.upstream}</span></div>
                <div><span className="muted small">{t("已录制")}</span><b>{String(record.stats?.recorded ?? 0)}</b></div>
                <div><span className="muted small">{t("错误")}</span><b>{String(record.stats?.errors ?? 0)}</b></div>
              </div>
              <p className="muted small">{t("把测试流量指向该代理地址（支持 HTTP/1.1、HTTP/2 h2c、SSE、WebSocket、gRPC），完成后点击停止并打开会话。")}</p>
              {(recError || record.error) && <div className="form-error">{recError || record.error}</div>}
              <button className="btn btn-primary" disabled={recBusy} onClick={() => { void stopRecording(); }}>
                {recBusy ? t("正在停止…") : t("停止录制并打开会话")}
              </button>
            </div>
          ) : (
            <div className="record-form">
              <label className="form-field">
                <span>{t("上游地址 ")}<em>*</em></span>
                <input className="input mono" placeholder="http://127.0.0.1:18101" value={recUpstream} onChange={(e) => setRecUpstream(e.target.value)} />
              </label>
              <div className="form-row">
                <label className="form-field">
                  <span>{t("会话名称")}</span>
                  <input className="input" placeholder="studio-rec" value={recName} onChange={(e) => setRecName(e.target.value)} />
                </label>
                <label className="form-field">
                  <span>{t("监听地址（仅 loopback）")}</span>
                  <input className="input mono" value={recListen} onChange={(e) => setRecListen(e.target.value)} title={t("Studio 内录制代理仅监听 loopback；远程录制请使用 CLI wiretwin record --auth-token")} />
                </label>
              </div>
              <label className="form-field">
                <span>{t("脱敏模式")}</span>
                <select className="input" value={recRedact} onChange={(e) => setRecRedact(e.target.value)}>
                  <option value="mask">{t("mask（脱敏占位）")}</option>
                  <option value="hmac">{t("hmac（临时随机盐）")}</option>
                  <option value="off">{t("off（不脱敏，仅本地调试）")}</option>
                </select>
              </label>
              <button className="btn btn-primary" disabled={recBusy} onClick={() => { void startRecording(); }}>
                {recBusy ? t("正在启动…") : t("开始录制")}
              </button>
              <p className="muted small">{t("Studio 内录制代理仅监听 loopback（127.0.0.1 / localhost / ::1）；需要远程录制时请使用 ")}<span className="mono">wiretwin record --listen &lt;addr&gt; --auth-token &lt;token&gt;</span>{t("。")}</p>
              {(recError || record.error) && <div className="form-error">{recError || record.error}</div>}
            </div>
          )}

          <div className="panel-head compact">
            <div>
              <h3>{t("导入 HAR / Postman / 上传 .wt")}</h3>
              <span className="panel-sub">{t("拖入 .har、Postman Collection (.json) 或 .wt 文件，自动解析并打开新会话。")}</span>
            </div>
          </div>
          <div
            className={`har-drop ${dragOver ? 'drag-over' : ''} ${harBusy ? 'busy' : ''} ${record.running ? 'disabled' : ''}`}
            aria-busy={harBusy}
            onDragOver={(e) => { e.preventDefault(); if (!record.running && !harBusy) setDragOver(true); }}
            onDragLeave={() => setDragOver(false)}
            onDrop={(e) => {
              e.preventDefault();
              setDragOver(false);
              if (harBusy) return;
              const f = e.dataTransfer.files?.[0];
              if (f) void uploadFile(f);
            }}
            onClick={() => {
              if (harBusy) { notify(t("正在上传 / 导入，请稍候…"), 'info'); return; }
              if (record.running) { notify(t("录制进行中，请先停止录制再导入会话"), 'error'); return; }
              fileRef.current?.click();
            }}
            role="button"
            tabIndex={0}
            onKeyDown={(e) => {
              if (e.key !== 'Enter' && e.key !== ' ') return;
              e.preventDefault();
              if (harBusy) { notify(t("正在上传 / 导入，请稍候…"), 'info'); return; }
              if (record.running) { notify(t("录制进行中，请先停止录制再导入会话"), 'error'); return; }
              fileRef.current?.click();
            }}
          >
            <IconTraffic size={22} />
            <div>
              <b>{record.running ? t("录制进行中，停止录制后可导入 HAR / .wt") : harBusy ? t("正在上传 / 导入…") : t("拖入 HAR 或 .wt 会话文件到这里，或点击选择")}</b>
              <div className="muted small">{t("支持 HAR 1.2（最大 64MB）与 WireTwin .wt 会话（最大 256MB）；导入后自动分析并切换会话。")}</div>
            </div>
            <input ref={fileRef} type="file" accept=".har,.wt,.json,application/json" hidden onChange={(e) => { const f = e.target.files?.[0]; if (f) void uploadFile(f); }} />
          </div>
        </section>
      </div>

      <section className="panel mock-panel">
        <div className="panel-head">
          <div>
            <h3>{t("可视化 Mock 响应模板")}</h3>
            <span className="panel-sub">
              {t("共 ")}{mocks.length} {t(" 条规则（启用 ")}{mockCount}{t("） · 持久化文件：")}<span className="mono">{mockFile || '—'}</span> {t(" · 保存后立即热更新到内嵌回放")}</span>
          </div>
          <div className="view-head-actions">
            <button className="btn btn-ghost btn-sm" disabled={mockBusy} onClick={() => { void loadMocks(); }}><IconRefresh size={14} /> {t(" 刷新")}</button>
            <button className="btn btn-ghost btn-sm" onClick={() => { void exportMocksYAML(); }}><IconCopy size={14} /> {t(" 导出 YAML")}</button>
          </div>
        </div>
        {mocksErr && <ErrorPanel title={t("Mock 规则加载失败")} message={mocksErr} onRetry={() => { void loadMocks(); }} />}
        <div className="mock-layout">
          <div className="mock-list">
            {mocks.length === 0 ? (
              <EmptyState title={t("还没有 Mock 模板")} description={t("在右侧从已录制请求载入响应模板，或手动填写路径/状态码/响应体并保存。")} />
            ) : (
              mocks.map((m) => (
                <div key={m.id || `${m.method}-${m.path}`} className={`mock-row ${m.enabled ? '' : 'disabled'}`}>
                  <label className="mock-toggle" title={m.enabled ? t("点击停用") : t("点击启用")}>
                    <input type="checkbox" checked={m.enabled} onChange={() => { void toggleMock(m); }} disabled={mockBusy} />
                  </label>
                  <div className="mock-row-main">
                    <div className="mock-row-title">
                      <Badge tone={m.enabled ? 'ok' : 'neutral'}>{m.method}</Badge>
                      <span className="mono">{m.path}</span>
                      <span className="mono muted">→ {m.status}</span>
                      {!!m.delay_ms && <span className="muted tiny">{t("延迟 {0} ms", [m.delay_ms])}</span>}
                    </div>
                    <div className="mono muted tiny mock-row-body">{m.body ? m.body.replace(/\s+/g, ' ').slice(0, 120) : t("（空响应体）")}</div>
                  </div>
                  <div className="mock-row-actions">
                    <button className="btn btn-sm btn-ghost" disabled={mockBusy} onClick={() => editMock(m)}>{t("编辑")}</button>
                    <button className="btn btn-sm btn-ghost danger" disabled={mockBusy} onClick={() => { void deleteMock(m.id); }}>{t("删除")}</button>
                  </div>
                </div>
              ))
            )}
          </div>
          <div className="mock-editor">
            <div className="mock-editor-head">
              <b>{editingId ? t("编辑 Mock 模板") : t("新建 Mock 模板")}</b>
              {editingId && <button className="btn btn-sm btn-ghost" onClick={resetMockForm}>{t("取消编辑")}</button>}
            </div>
            <div className="mock-prefill">
              <select className="input" value={prefillId} onChange={(e) => setPrefillId(e.target.value)} aria-label={t("选择已录制请求")}>
                {exchanges.map((ex) => (
                  <option key={ex.id} value={ex.id}>#{ex.seq} {ex.method} {ex.template || ex.path}</option>
                ))}
              </select>
              <button className="btn btn-sm btn-ghost" onClick={() => { void prefillFromExchange(); }} disabled={!prefillId}>{t("从请求载入模板")}</button>
            </div>
            <div className="form-row">
              <label className="form-field narrow">
                <span>{t("方法")}</span>
                <select className="input" value={mockMethod} onChange={(e) => setMockMethod(e.target.value)}>
                  {['*', 'GET', 'POST', 'PUT', 'PATCH', 'DELETE'].map((m) => <option key={m} value={m}>{m}</option>)}
                </select>
              </label>
              <label className="form-field grow">
                <span>{t("路径 / 模板 ")}<em>*</em></span>
                <input className="input mono" placeholder="/api/v1/orders/{id}" value={mockPath} onChange={(e) => setMockPath(e.target.value)} />
              </label>
              <label className="form-field narrow">
                <span>{t("状态码")}</span>
                <input className="input mono" value={mockStatus} onChange={(e) => setMockStatus(e.target.value)} />
              </label>
            </div>
            <div className="form-row">
              <label className="form-field narrow">
                <span>{t("延迟 (ms)")}</span>
                <input className="input mono" value={mockDelay} onChange={(e) => setMockDelay(e.target.value)} />
              </label>
              <label className="form-field grow checkbox-field">
                <span>{t("启用")}</span>
                <label className="inline-check"><input type="checkbox" checked={mockEnabled} onChange={(e) => setMockEnabled(e.target.checked)} /> {t(" 保存后立即生效")}</label>
              </label>
            </div>
            <label className="form-field">
              <span>{t("响应头（每行 Name: Value）")}</span>
              <textarea className="input mono" rows={2} value={mockHeaders} onChange={(e) => setMockHeaders(e.target.value)} />
            </label>
            <label className="form-field">
              <span>{t("响应体模板")}</span>
              <textarea className="input mono" rows={6} value={mockBody} onChange={(e) => setMockBody(e.target.value)} />
            </label>
            <div className="mock-editor-actions">
              <button className="btn btn-primary" disabled={mockBusy} onClick={() => { void saveMock(); }}>
                <IconCheck size={14} /> {mockBusy ? t("保存中…") : t("保存并热应用")}
              </button>
              <button className="btn btn-ghost" onClick={resetMockForm}>{t("清空表单")}</button>
            </div>
          </div>
        </div>
      </section>
    </div>
  );
}
