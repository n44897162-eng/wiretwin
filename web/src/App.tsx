import { useCallback, useEffect, useMemo, useRef, useState, type CSSProperties } from 'react';
import { ApiError, apiGet, apiPost, apiPutText } from './api';
import { CommandPalette, type PaletteItem } from './CommandPalette';
import { Badge, EmptyState, ErrorBoundary, ErrorPanel, MethodBadge, StatusBadge } from './components';
import { ExportModal } from './ExportModal';
import {
  IconActivity, IconChaos, IconCheck, IconCommand, IconDiff, IconEndpoints, IconExport, IconGraph, IconMenu,
  IconMoon, IconOverview, IconPanelLeft, IconPanelRight, IconRefresh, IconSearch, IconSun, IconTerminal, IconTraffic,
} from './icons';
import { Inspector } from './Inspector';
import type { GraphSelection } from './views/GraphView';
import type {
  ChaosConfig, DiffFinding, DiffPayload, EndpointsPayload, ExchangeDetail, ExchangeItem, ExchangesPayload,
  ExportFile, ExportPayload, FSMGraph, LogEntry, NoiseRule, Overview, ReplayInfo, SessionInfo, TelemetryEnvelope, Theme, ViewKey,
} from './types';
import { clamp, fmtClock, fmtMs, protocolTone } from './util';
import { ChaosView } from './views/ChaosView';
import { DiffView } from './views/DiffView';
import { EndpointsView } from './views/EndpointsView';
import { GraphView } from './views/GraphView';
import { OverviewView } from './views/OverviewView';
import { TrafficView } from './views/TrafficView';

const VIEWS: { key: ViewKey; label: string; short: string; icon: (p: { size?: number }) => JSX.Element }[] = [
  { key: 'overview', label: '会话总览', short: '总览', icon: IconOverview },
  { key: 'endpoints', label: '端点目录', short: '端点', icon: IconEndpoints },
  { key: 'graph', label: '因果图谱', short: '图谱', icon: IconGraph },
  { key: 'traffic', label: '瀑布流与流', short: '流量', icon: IconTraffic },
  { key: 'diff', label: '语义差分', short: '差分', icon: IconDiff },
  { key: 'chaos', label: '混沌与遥测', short: '混沌', icon: IconChaos },
];

interface LayoutState {
  leftW: number;
  rightW: number;
  dockH: number;
  leftOpen: boolean;
  rightOpen: boolean;
  dockOpen: boolean;
}

function loadLayout(): LayoutState {
  const defaults: LayoutState = {
    leftW: 300,
    rightW: 360,
    dockH: 220,
    leftOpen: true,
    rightOpen: typeof window !== 'undefined' && window.innerWidth >= 1440,
    dockOpen: true,
  };
  try {
    const raw = localStorage.getItem('wt.layout');
    if (raw) {
      const parsed = JSON.parse(raw) as Partial<LayoutState>;
      return {
        ...defaults,
        ...parsed,
        leftW: clamp(Number(parsed.leftW) || defaults.leftW, 240, 360),
        rightW: clamp(Number(parsed.rightW) || defaults.rightW, 320, 480),
        dockH: clamp(Number(parsed.dockH) || defaults.dockH, 180, 320),
      };
    }
  } catch {
    /* ignore */
  }
  return defaults;
}

function loadTheme(): Theme {
  try {
    const t = localStorage.getItem('wt.theme');
    if (t === 'light' || t === 'dark') return t;
  } catch {
    /* ignore */
  }
  return 'dark';
}

export default function App() {
  const [theme, setTheme] = useState<Theme>(loadTheme);
  const [view, setView] = useState<ViewKey>('overview');
  const [layout, setLayout] = useState<LayoutState>(loadLayout);
  const [isNarrow, setIsNarrow] = useState(() => typeof window !== 'undefined' && window.innerWidth < 1024);
  const [mobileSidebarOpen, setMobileSidebarOpen] = useState(false);
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [exportOpen, setExportOpen] = useState(false);
  const [dockTab, setDockTab] = useState<'logs' | 'traffic'>('logs');
  const [toast, setToast] = useState<{ text: string; kind: 'info' | 'error' | 'ok' } | null>(null);
  const toastTimer = useRef<number | null>(null);
  const searchRef = useRef<HTMLInputElement>(null);

  const [sessionInfo, setSessionInfo] = useState<SessionInfo | null>(null);
  const [overview, setOverview] = useState<Overview | null>(null);
  const [endpointsData, setEndpointsData] = useState<EndpointsPayload | null>(null);
  const [graphData, setGraphData] = useState<FSMGraph | null>(null);
  const [exchanges, setExchanges] = useState<ExchangeItem[]>([]);
  const [diffPayload, setDiffPayload] = useState<DiffPayload | null>(null);
  const [replayInfo, setReplayInfo] = useState<ReplayInfo | null>(null);
  const [chaosData, setChaosData] = useState<{ config: ChaosConfig; yaml: string } | null>(null);
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [telemetry, setTelemetry] = useState<TelemetryEnvelope | null>(null);
  const [telemetryLive, setTelemetryLive] = useState(false);
  const wsConnectedRef = useRef(false);

  const [bootLoading, setBootLoading] = useState(true);
  const [fatalError, setFatalError] = useState<string | null>(null);
  const [overviewErr, setOverviewErr] = useState<string | null>(null);
  const [endpointsErr, setEndpointsErr] = useState<string | null>(null);
  const [graphErr, setGraphErr] = useState<string | null>(null);
  const [diffErr, setDiffErr] = useState<string | null>(null);
  const [diffActionError, setDiffActionError] = useState<string | null>(null);
  const [exchangesErr, setExchangesErr] = useState<string | null>(null);
  const [busy, setBusy] = useState('');

  const [selectedExchangeId, setSelectedExchangeId] = useState<number | null>(null);
  const [exchangeDetail, setExchangeDetail] = useState<ExchangeDetail | null>(null);
  const [exchangeLoading, setExchangeLoading] = useState(false);
  const [exchangeError, setExchangeError] = useState<string | null>(null);
  const [detailReloadKey, setDetailReloadKey] = useState(0);
  const [selectedEndpointKey, setSelectedEndpointKey] = useState<string | null>(null);
  const [endpointFilter, setEndpointFilter] = useState<string | null>(null);
  const [selectedFinding, setSelectedFinding] = useState<DiffFinding | null>(null);
  const [graphSelection, setGraphSelection] = useState<GraphSelection | null>(null);
  const [selectedGraphNodeId, setSelectedGraphNodeId] = useState<string | null>(null);
  const [search, setSearch] = useState('');
  const [protoFilter, setProtoFilter] = useState('all');
  const [statusFilter, setStatusFilter] = useState('all');

  const [exportFormat, setExportFormat] = useState('openapi');
  const [exportFiles, setExportFiles] = useState<ExportFile[]>([]);
  const [exportLoading, setExportLoading] = useState(false);
  const [exportError, setExportError] = useState<string | null>(null);

  const notify = useCallback((text: string, kind: 'info' | 'error' | 'ok' = 'info') => {
    setToast({ text, kind });
    if (toastTimer.current) window.clearTimeout(toastTimer.current);
    toastTimer.current = window.setTimeout(() => setToast(null), 3600);
  }, []);

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme);
    try {
      localStorage.setItem('wt.theme', theme);
    } catch {
      /* ignore */
    }
  }, [theme]);

  useEffect(() => {
    try {
      localStorage.setItem('wt.layout', JSON.stringify(layout));
    } catch {
      /* ignore */
    }
  }, [layout]);

  useEffect(() => {
    const onResize = () => {
      const narrow = window.innerWidth < 1024;
      setIsNarrow((prev) => {
        if (narrow && !prev) {
          setMobileSidebarOpen(false);
          setLayout((l) => ({ ...l, rightOpen: false }));
        }
        return narrow;
      });
    };
    window.addEventListener('resize', onResize);
    return () => window.removeEventListener('resize', onResize);
  }, []);

  const toggleLeftPanel = useCallback(() => {
    if (window.innerWidth < 1024) setMobileSidebarOpen((v) => !v);
    else setLayout((l) => ({ ...l, leftOpen: !l.leftOpen }));
  }, []);

  const loadAll = useCallback(async () => {
    setBootLoading(true);
    setFatalError(null);
    const [s, o, e, g, ex, d, r, c, l, t] = await Promise.allSettled([
      apiGet<SessionInfo>('/api/session'),
      apiGet<Overview>('/api/overview'),
      apiGet<EndpointsPayload>('/api/endpoints'),
      apiGet<FSMGraph>('/api/graph'),
      apiGet<ExchangesPayload>('/api/exchanges?limit=1000'),
      apiGet<DiffPayload>('/api/diff'),
      apiGet<ReplayInfo>('/api/replay'),
      apiGet<{ config: ChaosConfig; yaml: string }>('/api/replay/chaos'),
      apiGet<{ logs: LogEntry[] }>('/api/logs'),
      apiGet<TelemetryEnvelope>('/api/telemetry'),
    ]);
    if (s.status === 'fulfilled') setSessionInfo(s.value);
    else setFatalError(s.reason instanceof Error ? s.reason.message : String(s.reason));
    if (o.status === 'fulfilled') { setOverview(o.value); setOverviewErr(null); } else setOverviewErr(o.reason instanceof Error ? o.reason.message : String(o.reason));
    if (e.status === 'fulfilled') { setEndpointsData(e.value); setEndpointsErr(null); } else setEndpointsErr(e.reason instanceof Error ? e.reason.message : String(e.reason));
    if (g.status === 'fulfilled') { setGraphData(g.value); setGraphErr(null); } else setGraphErr(g.reason instanceof Error ? g.reason.message : String(g.reason));
    if (ex.status === 'fulfilled') { setExchanges(ex.value.items || []); setExchangesErr(null); } else setExchangesErr(ex.reason instanceof Error ? ex.reason.message : String(ex.reason));
    if (d.status === 'fulfilled') { setDiffPayload(d.value); setDiffErr(null); } else setDiffErr(d.reason instanceof Error ? d.reason.message : String(d.reason));
    if (r.status === 'fulfilled') setReplayInfo(r.value);
    if (c.status === 'fulfilled') setChaosData(c.value);
    if (l.status === 'fulfilled') setLogs(l.value.logs || []);
    if (t.status === 'fulfilled') setTelemetry(t.value);
    setBootLoading(false);
  }, []);

  useEffect(() => {
    void loadAll();
  }, [loadAll]);

  const refreshSession = useCallback(async () => {
    try {
      const s = await apiGet<SessionInfo>('/api/session');
      setSessionInfo(s);
    } catch {
      /* ignore */
    }
  }, []);

  const refreshOverview = useCallback(async () => {
    try {
      const o = await apiGet<Overview>('/api/overview');
      setOverview(o);
      setOverviewErr(null);
    } catch (err) {
      setOverviewErr(err instanceof Error ? err.message : String(err));
    }
  }, []);

  const refreshLogs = useCallback(async () => {
    try {
      const l = await apiGet<{ logs: LogEntry[] }>('/api/logs');
      setLogs(l.logs || []);
    } catch {
      /* ignore */
    }
  }, []);

  useEffect(() => {
    const timer = window.setInterval(() => { void refreshLogs(); }, 3000);
    return () => window.clearInterval(timer);
  }, [refreshLogs]);

  useEffect(() => {
    let closed = false;
    let ws: WebSocket | null = null;
    let reconnectTimer: number | undefined;
    const connect = () => {
      if (closed) return;
      try {
        const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
        ws = new WebSocket(`${proto}://${window.location.host}/ws/telemetry`);
      } catch {
        reconnectTimer = window.setTimeout(connect, 3000);
        return;
      }
      ws.onopen = () => {
        if (closed) {
          ws?.close();
          return;
        }
        wsConnectedRef.current = true;
        setTelemetryLive(true);
      };
      ws.onmessage = (ev) => {
        try {
          const msg = JSON.parse(ev.data) as { type?: string; data?: TelemetryEnvelope };
          if (msg.type === 'telemetry' && msg.data) {
            const d = msg.data;
            setTelemetry(d);
            setReplayInfo((prev) => ({
              running: d.running,
              url: d.replay_url,
              chaos: d.chaos,
              seed: d.chaos?.seed ?? prev?.seed ?? 42,
            }));
          }
        } catch {
          /* ignore malformed frame */
        }
      };
      ws.onclose = () => {
        wsConnectedRef.current = false;
        setTelemetryLive(false);
        if (!closed) reconnectTimer = window.setTimeout(connect, 3000);
      };
      ws.onerror = () => {
        try {
          ws?.close();
        } catch {
          /* ignore */
        }
      };
    };
    connect();
    const fallback = window.setInterval(async () => {
      if (wsConnectedRef.current) return;
      try {
        const t = await apiGet<TelemetryEnvelope>('/api/telemetry');
        setTelemetry(t);
        setReplayInfo((prev) => ({
          running: t.running,
          url: t.replay_url,
          chaos: t.chaos,
          seed: t.chaos?.seed ?? prev?.seed ?? 42,
        }));
      } catch {
        /* ignore */
      }
    }, 1500);
    return () => {
      closed = true;
      wsConnectedRef.current = false;
      window.clearInterval(fallback);
      if (reconnectTimer) window.clearTimeout(reconnectTimer);
      try {
        ws?.close();
      } catch {
        /* ignore */
      }
    };
  }, []);

  useEffect(() => {
    if (selectedExchangeId === null) {
      setExchangeDetail(null);
      setExchangeError(null);
      return;
    }
    let cancelled = false;
    setExchangeLoading(true);
    setExchangeError(null);
    apiGet<ExchangeDetail>(`/api/exchanges/${selectedExchangeId}`)
      .then((d) => {
        if (!cancelled) {
          setExchangeDetail(d);
          setExchangeLoading(false);
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setExchangeError(err instanceof Error ? err.message : String(err));
          setExchangeLoading(false);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [selectedExchangeId, detailReloadKey]);

  const endpoints = endpointsData?.endpoints || [];
  const selectedEndpoint = useMemo(() => endpoints.find((e) => e.key === selectedEndpointKey) || null, [endpoints, selectedEndpointKey]);

  const filteredExchanges = useMemo(() => {
    const needle = search.trim().toLowerCase();
    return exchanges.filter((ex) => {
      if (endpointFilter && ex.endpoint !== endpointFilter && ex.template !== endpointFilter) return false;
      if (protoFilter !== 'all') {
        const p = ex.graphql_op ? 'graphql' : ex.protocol;
        if (p.toLowerCase() !== protoFilter) return false;
      }
      if (statusFilter !== 'all') {
        const cls = `${Math.floor(ex.status / 100)}xx`;
        if (cls !== statusFilter) return false;
      }
      if (needle) {
        const hay = `${ex.method} ${ex.path} ${ex.template} ${ex.endpoint} ${ex.summary}`.toLowerCase();
        if (!hay.includes(needle)) return false;
      }
      return true;
    });
  }, [exchanges, endpointFilter, protoFilter, statusFilter, search]);

  const rules: NoiseRule[] = diffPayload?.result?.rules || sessionInfo?.rules || [];

  const selectExchange = useCallback((id: number, openTraffic = false) => {
    setSelectedExchangeId(id);
    setSelectedFinding(null);
    setGraphSelection(null);
    if (openTraffic) {
      setView('traffic');
      if (window.innerWidth < 1024) setMobileSidebarOpen(false);
    }
  }, []);

  const handleSelectFinding = useCallback((f: DiffFinding | null) => {
    setSelectedFinding(f);
    if (f) setGraphSelection(null);
  }, []);

  const handleInspectGraph = useCallback((sel: GraphSelection | null) => {
    setGraphSelection(sel);
    if (sel) setSelectedFinding(null);
  }, []);

  const handleSelectEndpoint = useCallback((key: string | null) => {
    setSelectedEndpointKey(key);
    setEndpointFilter(key);
    setSelectedFinding(null);
    setGraphSelection(null);
  }, []);

  const sidebarSelectEndpoint = (key: string) => {
    setSelectedEndpointKey(key);
    setEndpointFilter(key);
    setSelectedFinding(null);
    setGraphSelection(null);
    if (view !== 'traffic') setView('endpoints');
    if (window.innerWidth < 1024) setMobileSidebarOpen(false);
  };

  const openEndpointTraffic = (key: string) => {
    setSelectedEndpointKey(key);
    setEndpointFilter(key);
    setSelectedFinding(null);
    setGraphSelection(null);
    setView('traffic');
  };

  const runDiff = async (a?: string, b?: string, rounds?: number) => {
    const ta = (a ?? diffPayload?.targets.a ?? sessionInfo?.targets.a ?? '').trim();
    const tb = (b ?? diffPayload?.targets.b ?? sessionInfo?.targets.b ?? '').trim();
    const rd = rounds ?? diffPayload?.rounds ?? sessionInfo?.rounds ?? 10;
    if (!ta || !tb) {
      const msg = '请填写 Target A 与 Target B 地址';
      setDiffActionError(msg);
      notify(msg, 'error');
      return;
    }
    setBusy('diff');
    setDiffActionError(null);
    try {
      const res = await apiPost<DiffPayload>('/api/diff/run', { target_a: ta, target_b: tb, rounds: rd });
      setDiffPayload(res);
      const sum = res.result?.summary;
      notify(sum ? `差分完成：${sum.regressions} 条回归（${sum.breaking} 破坏性），${sum.noise_masked} 条噪声屏蔽` : '差分完成', 'ok');
      await Promise.all([refreshOverview(), refreshSession(), refreshLogs()]);
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      setDiffActionError(msg);
      notify('差分失败：' + msg, 'error');
    } finally {
      setBusy('');
    }
  };

  const toggleNoise = async (path: string, action: 'ignore' | 'strong' | 'auto') => {
    try {
      const res = await apiPost<{ rules: NoiseRule[]; diff: DiffPayload }>('/api/noise', { path, action });
      setDiffPayload(res.diff);
      setSessionInfo((prev) => (prev ? { ...prev, rules: res.rules, health_score: res.diff.result?.summary.health_score ?? prev.health_score } : prev));
      const label = action === 'ignore' ? '已标记为噪声' : action === 'strong' ? '已取消噪声（强校验）' : '已恢复自动分类';
      notify(`${label}：${path} → ${res.diff.result?.summary.regressions ?? 0} 条活跃回归`, 'ok');
      await Promise.all([refreshOverview(), refreshSession(), refreshLogs()]);
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err);
      setDiffActionError(msg);
      notify('噪声规则更新失败：' + msg, 'error');
    }
  };

  const replayAction = async (action: 'start' | 'stop' | 'restart') => {
    setBusy('replay');
    try {
      const res = await apiPost<ReplayInfo>(`/api/replay/${action}`);
      setReplayInfo(res);
      setSessionInfo((prev) => (prev ? { ...prev, replay_running: res.running, replay_url: res.url } : prev));
      try {
        const env = await apiGet<TelemetryEnvelope>('/api/telemetry');
        setTelemetry(env);
      } catch {
        /* ignore */
      }
      notify(action === 'start' ? '内嵌回放已启动' : action === 'stop' ? '内嵌回放已停止' : '内嵌回放已重启', 'ok');
      await refreshLogs();
    } catch (err) {
      notify('回放操作失败：' + (err instanceof Error ? err.message : String(err)), 'error');
    } finally {
      setBusy('');
    }
  };

  const applyChaos = async (yaml: string) => {
    setBusy('chaos');
    try {
      const res = await apiPutText<{ status: string; running: boolean; config: ChaosConfig; yaml: string; telemetry: TelemetryEnvelope }>('/api/replay/chaos', yaml);
      setChaosData({ config: res.config, yaml: res.yaml });
      setTelemetry(res.telemetry);
      setReplayInfo((prev) => ({ running: res.running, url: prev?.url || res.telemetry?.replay_url || '', chaos: res.config, seed: res.config.seed }));
      notify(res.running ? '混沌配置已热更新到运行中的回放' : '混沌配置已应用', 'ok');
      await refreshLogs();
    } catch (err) {
      notify('应用混沌配置失败：' + (err instanceof Error ? err.message : String(err)), 'error');
      throw err;
    } finally {
      setBusy('');
    }
  };

  const loadExport = async (fmt: string) => {
    setExportLoading(true);
    setExportError(null);
    try {
      const res = await apiPost<ExportPayload>('/api/export', { format: fmt });
      setExportFiles(res.files || []);
    } catch (err) {
      setExportError(err instanceof Error ? err.message : String(err));
      setExportFiles([]);
    } finally {
      setExportLoading(false);
    }
  };

  const openExport = (fmt = 'openapi') => {
    setExportOpen(true);
    setExportFormat(fmt);
    setExportFiles([]);
    void loadExport(fmt);
  };

  const changeExportFormat = (fmt: string) => {
    setExportFormat(fmt);
    void loadExport(fmt);
  };

  const startResize = (kind: 'left' | 'right' | 'dock', e: React.PointerEvent) => {
    e.preventDefault();
    const startX = e.clientX;
    const startY = e.clientY;
    const startLeft = layout.leftW;
    const startRight = layout.rightW;
    const startDock = layout.dockH;
    const onMove = (ev: PointerEvent) => {
      if (kind === 'left') setLayout((l) => ({ ...l, leftW: clamp(startLeft + (ev.clientX - startX), 240, 360) }));
      else if (kind === 'right') setLayout((l) => ({ ...l, rightW: clamp(startRight - (ev.clientX - startX), 320, 480) }));
      else setLayout((l) => ({ ...l, dockH: clamp(startDock - (ev.clientY - startY), 180, 320) }));
    };
    const onUp = () => {
      window.removeEventListener('pointermove', onMove);
      window.removeEventListener('pointerup', onUp);
    };
    window.addEventListener('pointermove', onMove);
    window.addEventListener('pointerup', onUp);
  };

  const filteredRef = useRef(filteredExchanges);
  filteredRef.current = filteredExchanges;
  const selectedIdRef = useRef(selectedExchangeId);
  selectedIdRef.current = selectedExchangeId;

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement | null;
      const typing = !!target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.tagName === 'SELECT' || target.isContentEditable);
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setPaletteOpen((o) => !o);
        return;
      }
      if (e.key === 'Escape') {
        if (paletteOpen) { setPaletteOpen(false); return; }
        if (exportOpen) { setExportOpen(false); return; }
        if (isNarrow && mobileSidebarOpen) { setMobileSidebarOpen(false); return; }
        if (layout.rightOpen) { setLayout((l) => ({ ...l, rightOpen: false })); return; }
        if (layout.leftOpen && window.innerWidth < 1024) { setLayout((l) => ({ ...l, leftOpen: false })); return; }
        if (graphSelection) { setGraphSelection(null); return; }
        return;
      }
      if (typing || paletteOpen || exportOpen) return;
      if (e.key === '/') {
        e.preventDefault();
        if (window.innerWidth < 1024) setMobileSidebarOpen(true);
        else setLayout((l) => ({ ...l, leftOpen: true }));
        window.setTimeout(() => searchRef.current?.focus(), 0);
        return;
      }
      if (e.key === 'j' || e.key === 'k') {
        const list = filteredRef.current;
        if (list.length === 0) return;
        const cur = list.findIndex((x) => x.id === selectedIdRef.current);
        let next: number;
        if (cur < 0) next = e.key === 'j' ? 0 : list.length - 1;
        else next = clamp(cur + (e.key === 'j' ? 1 : -1), 0, list.length - 1);
        const id = list[next].id;
        setSelectedExchangeId(id);
        setSelectedFinding(null);
        setGraphSelection(null);
        e.preventDefault();
        window.setTimeout(() => document.getElementById(`sb-exchange-${id}`)?.scrollIntoView({ block: 'nearest' }), 0);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [paletteOpen, exportOpen, layout.rightOpen, layout.leftOpen, graphSelection, isNarrow, mobileSidebarOpen]);

  const paletteItems: PaletteItem[] = useMemo(() => {
    const items: PaletteItem[] = VIEWS.map((v) => {
      const Icon = v.icon;
      return { id: `view-${v.key}`, section: '视图', label: `切换到 ${v.label}`, hint: v.key, icon: <Icon size={15} />, run: () => setView(v.key) };
    });
    endpoints.forEach((e) => {
      items.push({
        id: `ep-${e.key}`,
        section: '端点',
        label: `${e.method} ${e.template}`,
        hint: `${e.count} 次 · ${e.protocol.toUpperCase()}`,
        icon: <IconEndpoints size={15} />,
        run: () => { sidebarSelectEndpoint(e.key); },
      });
    });
    items.push(
      { id: 'theme', section: '操作', label: theme === 'dark' ? '切换到浅色主题' : '切换到暗色主题', hint: 'Theme', icon: theme === 'dark' ? <IconSun size={15} /> : <IconMoon size={15} />, run: () => setTheme((t) => (t === 'dark' ? 'light' : 'dark')) },
      { id: 'export-openapi', section: '操作', label: '导出 OpenAPI 3.1 契约', hint: 'Export', icon: <IconExport size={15} />, run: () => openExport('openapi') },
      { id: 'export-pytest', section: '操作', label: '导出 pytest 回归脚本', hint: 'Export', icon: <IconExport size={15} />, run: () => openExport('pytest') },
      { id: 'export-k6', section: '操作', label: '导出 k6 压测脚本', hint: 'Export', icon: <IconExport size={15} />, run: () => openExport('k6') },
      { id: 'run-diff', section: '操作', label: '发起差分回归', hint: 'Diff', icon: <IconDiff size={15} />, run: () => { setView('diff'); void runDiff(); } },
      { id: 'replay', section: '操作', label: replayInfo?.running ? '停止内嵌回放' : '启动内嵌回放', hint: 'Replay', icon: <IconActivity size={15} />, run: () => { void replayAction(replayInfo?.running ? 'stop' : 'start'); } },
      { id: 'toggle-left', section: '操作', label: layout.leftOpen ? '收起左侧资源树' : '展开左侧资源树', icon: <IconPanelLeft size={15} />, run: () => toggleLeftPanel() },
      { id: 'toggle-right', section: '操作', label: layout.rightOpen ? '收起右侧检查器' : '展开右侧检查器', icon: <IconPanelRight size={15} />, run: () => setLayout((l) => ({ ...l, rightOpen: !l.rightOpen })) },
      { id: 'toggle-dock', section: '操作', label: layout.dockOpen ? '收起底部 Dock' : '展开底部 Dock', icon: <IconTerminal size={15} />, run: () => setLayout((l) => ({ ...l, dockOpen: !l.dockOpen })) },
      { id: 'focus-search', section: '操作', label: '聚焦资源树搜索', hint: '/', icon: <IconSearch size={15} />, run: () => { if (window.innerWidth < 1024) setMobileSidebarOpen(true); else setLayout((l) => ({ ...l, leftOpen: true })); window.setTimeout(() => searchRef.current?.focus(), 0); } },
      { id: 'refresh', section: '操作', label: '刷新全部会话数据', hint: 'Refresh', icon: <IconRefresh size={15} />, run: () => { void loadAll(); } },
    );
    return items;
  }, [endpoints, theme, replayInfo?.running, layout.leftOpen, layout.rightOpen, layout.dockOpen, loadAll]);

  const renderView = () => {
    switch (view) {
      case 'overview':
        return (
          <OverviewView
            overview={overview}
            sessionInfo={sessionInfo}
            replay={replayInfo}
            loading={bootLoading}
            error={overviewErr}
            busy={busy}
            onRetry={() => { void loadAll(); }}
            onNavigate={(v) => setView(v)}
            onSelectFinding={(f) => { handleSelectFinding(f); setView('diff'); }}
            onExport={() => openExport('openapi')}
            onReplayStart={() => { void replayAction('start'); }}
            onReplayStop={() => { void replayAction('stop'); }}
            onRunDiff={() => { setView('diff'); void runDiff(); }}
            onRefresh={() => { void Promise.all([refreshOverview(), refreshSession(), refreshLogs(), loadAll()]); }}
          />
        );
      case 'endpoints':
        return (
          <EndpointsView
            data={endpointsData}
            exchanges={exchanges}
            selectedEndpoint={selectedEndpointKey}
            onSelectEndpoint={handleSelectEndpoint}
            onOpenTraffic={openEndpointTraffic}
            onSelectExchange={(id) => selectExchange(id, true)}
            loading={bootLoading}
            error={endpointsErr}
            onRetry={() => { void loadAll(); }}
          />
        );
      case 'graph':
        return (
          <GraphView
            graph={graphData}
            loading={bootLoading}
            error={graphErr}
            onRetry={() => { void loadAll(); }}
            onInspect={handleInspectGraph}
            selectedNodeId={selectedGraphNodeId}
            onSelectNodeId={setSelectedGraphNodeId}
          />
        );
      case 'traffic':
        return (
          <TrafficView
            exchanges={exchanges}
            selectedId={selectedExchangeId}
            onSelectExchange={(id) => selectExchange(id, false)}
            detail={exchangeDetail}
            detailLoading={exchangeLoading}
            detailError={exchangeError}
            onRetryDetail={() => setDetailReloadKey((k) => k + 1)}
            endpointFilter={endpointFilter}
            onClearEndpointFilter={() => { setEndpointFilter(null); setSelectedEndpointKey(null); }}
          />
        );
      case 'diff':
        return (
          <DiffView
            diff={diffPayload}
            sessionInfo={sessionInfo}
            loading={bootLoading && !diffPayload}
            error={diffActionError || diffErr}
            busy={busy === 'diff'}
            selectedFindingId={selectedFinding?.id || null}
            onSelectFinding={handleSelectFinding}
            onRunDiff={async (a, b, r) => { await runDiff(a, b, r); }}
            onToggleNoise={toggleNoise}
            onRetry={() => { void loadAll(); }}
          />
        );
      case 'chaos':
        return (
          <ChaosView
            replay={replayInfo}
            chaos={chaosData}
            telemetry={telemetry}
            telemetryLive={telemetryLive}
            busy={busy}
            sessionName={sessionInfo?.session.name || 'session'}
            onApplyChaos={applyChaos}
            onStartReplay={() => replayAction('start')}
            onStopReplay={() => replayAction('stop')}
            onRestartReplay={() => replayAction('restart')}
          />
        );
    }
  };

  const shellStyle = {
    '--left-w': `${layout.leftW}px`,
    '--right-w': `${layout.rightW}px`,
    '--dock-h': `${layout.dockH}px`,
  } as CSSProperties;

  if (fatalError && !sessionInfo) {
    return (
      <div className="fatal-screen">
        <div className="fatal-card">
          <div className="brand-mark big">WT</div>
          <h1>WireTwin Studio 无法连接后端</h1>
          <p>{fatalError}</p>
          <button className="btn btn-primary" onClick={() => { void loadAll(); }}><IconRefresh size={15} /> 重试连接</button>
        </div>
      </div>
    );
  }

  const health = sessionInfo?.health_score ?? overview?.kpis.health_score ?? 100;
  const runningReplay = !!(replayInfo?.running ?? sessionInfo?.replay_running);
  const currentView = VIEWS.find((v) => v.key === view)!;

  return (
    <div className={`app-shell ${layout.leftOpen ? '' : 'left-closed'} ${layout.rightOpen ? '' : 'right-closed'} ${layout.dockOpen ? '' : 'dock-closed'}`} style={shellStyle}>
      <aside className="icon-rail" aria-label="主导航">
        <div className="rail-logo" title="WireTwin Studio"><span>WT</span></div>
        <nav className="rail-nav">
          {VIEWS.map((v) => {
            const Icon = v.icon;
            return (
              <button key={v.key} className={`rail-btn ${view === v.key ? 'active' : ''}`} onClick={() => setView(v.key)} title={v.label} aria-label={v.label}>
                <Icon size={19} />
                <span>{v.short}</span>
              </button>
            );
          })}
        </nav>
        <div className="rail-bottom">
          <button className="rail-btn" onClick={() => setPaletteOpen(true)} title="命令面板 (Ctrl/⌘+K)" aria-label="命令面板">
            <IconCommand size={18} />
            <span>命令</span>
          </button>
          <button className="rail-btn" onClick={() => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))} title="切换暗/浅主题" aria-label="切换主题">
            {theme === 'dark' ? <IconSun size={18} /> : <IconMoon size={18} />}
            <span>主题</span>
          </button>
        </div>
      </aside>

      <div className="app-main">
        <header className="topbar">
          <button className="icon-btn mobile-menu-btn" onClick={() => setMobileSidebarOpen((v) => !v)} aria-label="打开资源树"><IconMenu size={18} /></button>
          <div className="brand-crumb">
            <span className="brand-name">WireTwin</span>
            <span className="crumb-sep">/</span>
            <span className="session-crumb">{sessionInfo?.session.name || 'Studio'}</span>
            {sessionInfo && <Badge tone="info">{sessionInfo.session.source}</Badge>}
            <Badge tone={health >= 80 ? 'ok' : health >= 50 ? 'warn' : 'bad'}>健康 {health}</Badge>
          </div>
          <div className="topbar-view-title"><currentView.icon size={15} /> {currentView.label}</div>
          <div className="topbar-actions">
            <button className="search-trigger" onClick={() => setPaletteOpen(true)} title="搜索端点 / 命令 (Ctrl/⌘+K)">
              <IconSearch size={14} />
              <span>搜索 / 命令</span>
              <kbd>⌘K</kbd>
            </button>
            <button className="icon-btn" onClick={() => openExport('openapi')} title="导出契约"><IconExport size={17} /></button>
            <button className="icon-btn" onClick={() => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))} title="切换主题">{theme === 'dark' ? <IconSun size={17} /> : <IconMoon size={17} />}</button>
            <button className={`icon-btn ${(isNarrow ? mobileSidebarOpen : layout.leftOpen) ? 'active' : ''}`} onClick={toggleLeftPanel} title="切换左侧资源树"><IconPanelLeft size={17} /></button>
            <button className={`icon-btn ${layout.rightOpen ? 'active' : ''}`} onClick={() => setLayout((l) => ({ ...l, rightOpen: !l.rightOpen }))} title="切换右侧检查器"><IconPanelRight size={17} /></button>
            <button className={`icon-btn ${layout.dockOpen ? 'active' : ''}`} onClick={() => setLayout((l) => ({ ...l, dockOpen: !l.dockOpen }))} title="切换底部 Dock"><IconTerminal size={17} /></button>
          </div>
        </header>

        <nav className="mobile-nav" aria-label="移动端导航">
          {VIEWS.map((v) => {
            const Icon = v.icon;
            return (
              <button key={v.key} className={`mobile-nav-btn ${view === v.key ? 'active' : ''}`} onClick={() => setView(v.key)}>
                <Icon size={17} />
                <span>{v.short}</span>
              </button>
            );
          })}
        </nav>

        <div className="content-row">
          {isNarrow && mobileSidebarOpen && <div className="mobile-sidebar-backdrop" onClick={() => setMobileSidebarOpen(false)} />}
          <aside className={`sidebar ${(isNarrow ? mobileSidebarOpen : layout.leftOpen) ? 'open' : ''}`} aria-label="资源树">
            <div className="sidebar-session">
              <div className="sidebar-session-top">
                <div className="session-avatar">{(sessionInfo?.session.name || 'W').slice(0, 1).toUpperCase()}</div>
                <div className="sidebar-session-info">
                  <div className="sidebar-session-name" title={sessionInfo?.session.name}>{sessionInfo?.session.name || '加载中…'}</div>
                  <div className="mono muted tiny">{sessionInfo?.session.id || '—'}</div>
                </div>
              </div>
              <div className="sidebar-stats">
                <div><b>{exchanges.length}</b><span>请求</span></div>
                <div><b>{endpoints.length}</b><span>端点</span></div>
                <div><b>{graphData?.causal_edges?.length ?? 0}</b><span>因果边</span></div>
              </div>
            </div>
            <div className="sidebar-search">
              <IconSearch size={14} />
              <input ref={searchRef} value={search} onChange={(e) => setSearch(e.target.value)} placeholder="搜索路径 / 方法…  ( / )" aria-label="搜索请求" />
              {search && <button className="clear-x" onClick={() => setSearch('')} aria-label="清空搜索">✕</button>}
            </div>
            <div className="sidebar-filters">
              <select value={protoFilter} onChange={(e) => setProtoFilter(e.target.value)} aria-label="协议筛选">
                <option value="all">全部协议</option>
                <option value="http">HTTP</option>
                <option value="sse">SSE</option>
                <option value="ws">WebSocket</option>
                <option value="grpc">gRPC</option>
                <option value="graphql">GraphQL</option>
              </select>
              <select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)} aria-label="状态码筛选">
                <option value="all">全部状态</option>
                <option value="2xx">2xx</option>
                <option value="3xx">3xx</option>
                <option value="4xx">4xx</option>
                <option value="5xx">5xx</option>
              </select>
            </div>
            <div className="sidebar-section">
              <div className="sidebar-section-head">
                <span>端点资源树</span>
                <span className="sidebar-count">{endpoints.length}</span>
                {endpointFilter && <button className="link-btn" onClick={() => { setEndpointFilter(null); setSelectedEndpointKey(null); }}>清除</button>}
              </div>
              <div className="endpoint-tree">
                <button className={`tree-item tree-all ${!endpointFilter ? 'active' : ''}`} onClick={() => { setEndpointFilter(null); setSelectedEndpointKey(null); }}>
                  <span className="tree-dot" />
                  <span>全部端点</span>
                  <span className="tree-count">{exchanges.length}</span>
                </button>
                {endpoints.map((e) => (
                  <button key={e.key} className={`tree-item ${endpointFilter === e.key ? 'active' : ''}`} onClick={() => sidebarSelectEndpoint(e.key)} title={`${e.method} ${e.template}`}>
                    <MethodBadge method={e.method} />
                    <span className="mono tree-label">{e.template}</span>
                    <span className="tree-count">{e.count}</span>
                  </button>
                ))}
                {endpoints.length === 0 && <div className="sidebar-empty">暂无端点</div>}
              </div>
            </div>
            <div className="sidebar-section sidebar-exchanges">
              <div className="sidebar-section-head">
                <span>交换请求</span>
                <span className="sidebar-count">{filteredExchanges.length} / {exchanges.length}</span>
              </div>
              <div className="exchange-list">
                {filteredExchanges.length === 0 ? (
                  <div className="sidebar-empty">没有匹配的请求。按 <kbd>/</kbd> 修改搜索或清除筛选。</div>
                ) : (
                  filteredExchanges.map((ex) => (
                    <button
                      key={ex.id}
                      id={`sb-exchange-${ex.id}`}
                      className={`exchange-item ${selectedExchangeId === ex.id ? 'active' : ''}`}
                      onClick={() => selectExchange(ex.id, true)}
                    >
                      <span className="mono ex-seq">{String(ex.seq).padStart(2, '0')}</span>
                      <MethodBadge method={ex.method} />
                      <span className="mono ex-path" title={`${ex.method} ${ex.path}`}>{ex.template || ex.path}</span>
                      <span className="ex-meta">
                        <StatusBadge status={ex.status} />
                        <span className="mono ex-dur">{fmtMs(ex.duration_ms)}</span>
                      </span>
                      {ex.protocol !== 'http' && <span className={`proto-dot proto-${protocolTone(ex.protocol)}`} title={ex.protocol.toUpperCase()} />}
                    </button>
                  ))
                )}
              </div>
            </div>
            <div className="sidebar-foot">
              <span>{exchangesErr ? '加载失败' : `${exchanges.length} 条录制请求`}</span>
              <span className="mono">j/k 选择</span>
            </div>
          </aside>

          <div className="resizer resizer-left" onPointerDown={(e) => startResize('left', e)} title="拖拽调整资源树宽度" />

          <main className="main-area">
            <div className="main-scroll">
              <ErrorBoundary key={view} label={currentView.label}>{renderView()}</ErrorBoundary>
            </div>
          </main>

          <div className="resizer resizer-right" onPointerDown={(e) => startResize('right', e)} title="拖拽调整检查器宽度" />

          <div className={`inspector-wrap ${layout.rightOpen ? 'open' : ''}`}>
            <ErrorBoundary key={`inspector-${selectedFinding?.id || ''}-${selectedExchangeId ?? ''}-${selectedEndpointKey || ''}-${graphSelection?.title || ''}`} label="属性检查器">
              <Inspector
                sessionInfo={sessionInfo}
                graphSelection={graphSelection}
                finding={selectedFinding}
                selectedExchange={exchanges.find((e) => e.id === selectedExchangeId) || null}
                exchangeDetail={exchangeDetail}
                exchangeLoading={exchangeLoading}
                exchangeError={exchangeError}
                selectedEndpoint={selectedEndpoint}
                rules={rules}
                onRetryExchange={() => setDetailReloadKey((k) => k + 1)}
                onToggleNoise={toggleNoise}
                onClose={() => setLayout((l) => ({ ...l, rightOpen: false }))}
                onOpenTraffic={() => setView('traffic')}
                onOpenGraph={() => setView('graph')}
              />
            </ErrorBoundary>
          </div>
          {layout.rightOpen && <div className="inspector-backdrop" onClick={() => setLayout((l) => ({ ...l, rightOpen: false }))} />}
        </div>

        <div className="dock-resizer" onPointerDown={(e) => startResize('dock', e)} title="拖拽调整底部 Dock 高度" />
        <section className={`dock ${layout.dockOpen ? 'open' : 'collapsed'}`} aria-label="实时日志与代理流量">
          <div className="dock-head">
            <div className="dock-tabs">
              <button className={`dock-tab ${dockTab === 'logs' ? 'active' : ''}`} onClick={() => { setDockTab('logs'); setLayout((l) => ({ ...l, dockOpen: true })); }}>
                <IconTerminal size={14} /> 实时日志 <span className="dock-count">{logs.length}</span>
              </button>
              <button className={`dock-tab ${dockTab === 'traffic' ? 'active' : ''}`} onClick={() => { setDockTab('traffic'); setLayout((l) => ({ ...l, dockOpen: true })); }}>
                <IconActivity size={14} /> 代理流量 <span className="dock-count">{exchanges.length}</span>
              </button>
            </div>
            <div className="dock-head-right">
              <span className={`live-pill ${runningReplay ? 'live' : ''}`}><i className="dot" /> {runningReplay ? '回放运行中' : '回放空闲'}</span>
              <span className="muted small mono">{telemetryLive ? 'WS telemetry' : 'poll telemetry'}</span>
              <button className="icon-btn tiny" onClick={() => setLayout((l) => ({ ...l, dockOpen: !l.dockOpen }))} title={layout.dockOpen ? '折叠 Dock' : '展开 Dock'} aria-label="切换 Dock">
                {layout.dockOpen ? '▾' : '▴'}
              </button>
            </div>
          </div>
          {layout.dockOpen && (
            <div className="dock-body">
              {dockTab === 'logs' ? (
                logs.length === 0 ? (
                  <div className="dock-empty">暂无日志。录制、回放、差分与噪声规则变更事件会实时出现在这里。</div>
                ) : (
                  <div className="log-list">
                    {logs.map((l) => (
                      <div key={`${l.id}-${l.time}`} className={`log-row level-${l.level}`} onClick={() => { if (l.exchange_id) selectExchange(l.exchange_id, true); }}>
                        <span className="mono log-time">{fmtClock(l.time)}</span>
                        <span className={`log-level lv-${l.level}`}>{l.level.toUpperCase()}</span>
                        <span className="mono log-source">{l.source}</span>
                        <span className="log-msg">{l.message}</span>
                      </div>
                    ))}
                  </div>
                )
              ) : exchanges.length === 0 ? (
                <div className="dock-empty">当前会话没有代理流量记录。</div>
              ) : (
                <div className="log-list">
                  {exchanges.map((ex) => (
                    <div key={ex.id} className={`log-row traffic-row ${selectedExchangeId === ex.id ? 'active' : ''}`} onClick={() => selectExchange(ex.id, true)}>
                      <span className="mono log-time">#{String(ex.seq).padStart(2, '0')}</span>
                      <MethodBadge method={ex.method} />
                      <span className="mono log-source">{ex.protocol.toUpperCase()}</span>
                      <span className="mono log-msg">{ex.method} {ex.path} {ex.query ? '?' + ex.query : ''}</span>
                      <StatusBadge status={ex.status} />
                      <span className="mono log-dur">{fmtMs(ex.duration_ms)}</span>
                      <span className="mono muted">{ex.response_body_size} B</span>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}
        </section>
      </div>

      {paletteOpen && <CommandPalette items={paletteItems} onClose={() => setPaletteOpen(false)} />}
      {exportOpen && (
        <ExportModal
          format={exportFormat}
          onFormatChange={changeExportFormat}
          files={exportFiles}
          loading={exportLoading}
          error={exportError}
          onReload={() => { void loadExport(exportFormat); }}
          onClose={() => setExportOpen(false)}
        />
      )}
      {toast && (
        <div className={`toast toast-${toast.kind}`} role="status">
          {toast.kind === 'ok' ? <IconCheck size={15} /> : toast.kind === 'error' ? <IconExport size={15} /> : <IconCommand size={15} />}
          <span>{toast.text}</span>
        </div>
      )}
    </div>
  );
}
