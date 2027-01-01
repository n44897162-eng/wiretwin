import { useCallback, useEffect, useMemo, useRef, useState, type CSSProperties } from 'react';
import { ApiError, apiGet, apiPost, apiPutText } from './api';
import { CommandPalette, type PaletteItem } from './CommandPalette';
import { Badge, EmptyState, ErrorBoundary, ErrorPanel, MethodBadge, StatusBadge } from './components';
import { ExportModal } from './ExportModal';
import { GuideModal } from './GuideModal';
import {
  IconActivity, IconChaos, IconCheck, IconCommand, IconDiff, IconEndpoints, IconExport, IconGraph, IconHelp, IconLanguage, IconMenu,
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
import { ShadowView } from './views/ShadowView';
import { TrafficView } from './views/TrafficView';
import { SessionsView } from './views/SessionsView';
import { useStudioData } from './state/useStudioData';
import { Topbar } from './components/Topbar';
import { Sidebar } from './components/Sidebar';
import { Dock } from './components/Dock';
import { getLang, setLang, t, useLang } from './i18n';

const VIEWS: { key: ViewKey; label: string; short: string; icon: (p: { size?: number }) => JSX.Element }[] = [
  { key: 'overview', label: "会话总览", short: "总览", icon: IconOverview },
  { key: 'endpoints', label: "端点目录", short: "端点", icon: IconEndpoints },
  { key: 'graph', label: "因果图谱", short: "图谱", icon: IconGraph },
  { key: 'traffic', label: "瀑布流与流", short: "流量", icon: IconTraffic },
  { key: 'diff', label: "语义差分", short: "差分", icon: IconDiff },
  { key: 'shadow', label: "实时影子差分", short: "影子", icon: IconActivity },
  { key: 'chaos', label: "混沌与遥测", short: "混沌", icon: IconChaos },
  { key: 'sessions', label: "会话、录制与 Mock", short: "会话", icon: IconTerminal },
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
  const lang = useLang();
  const [theme, setTheme] = useState<Theme>(loadTheme);
  const [view, setView] = useState<ViewKey>('overview');
  const [layout, setLayout] = useState<LayoutState>(loadLayout);
  const [isNarrow, setIsNarrow] = useState(() => typeof window !== 'undefined' && window.innerWidth < 1024);
  const [mobileSidebarOpen, setMobileSidebarOpen] = useState(false);
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [exportOpen, setExportOpen] = useState(false);
  const [guideOpen, setGuideOpen] = useState(false);
  const [dockTab, setDockTab] = useState<'logs' | 'traffic'>('logs');
  const [toast, setToast] = useState<{ text: string; kind: 'info' | 'error' | 'ok' } | null>(null);
  const toastTimer = useRef<number | null>(null);
  const searchRef = useRef<HTMLInputElement>(null);
  const exportSeqRef = useRef(0);
  const diffSeqRef = useRef(0);
  const sessionEpochRef = useRef(0);

  const {
    sessionInfo, setSessionInfo, overview, endpointsData, graphData, exchanges, setExchanges,
    diffPayload, setDiffPayload, replayInfo, setReplayInfo, chaosData, setChaosData,
    logs, setLogs, telemetry, setTelemetry, telemetryLive, bootLoading, fatalError,
    overviewErr, endpointsErr, graphErr, diffErr, exchangesErr,
    loadAll, resetForSession, refreshSession, refreshOverview, refreshLogs,
  } = useStudioData();

  const [diffActionError, setDiffActionError] = useState<string | null>(null);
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

  useEffect(() => {
    if (selectedExchangeId === null) {
      setExchangeDetail(null);
      setExchangeError(null);
      return;
    }
    let cancelled = false;
    setExchangeDetail(null);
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

  const handleSessionChanged = useCallback(async () => {
    sessionEpochRef.current++;
    diffSeqRef.current++;
    setBusy((prev) => (prev === 'diff' ? '' : prev));
    setDiffActionError(null);
    setSelectedExchangeId(null);
    setExchangeDetail(null);
    setSelectedFinding(null);
    setGraphSelection(null);
    setSelectedGraphNodeId(null);
    setEndpointFilter(null);
    setSelectedEndpointKey(null);
    resetForSession();
    await loadAll();
  }, [loadAll, resetForSession]);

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
      const msg = t("请填写 Target A 与 Target B 地址");
      setDiffActionError(msg);
      notify(msg, 'error');
      return;
    }
    const seq = ++diffSeqRef.current;
    const epoch = sessionEpochRef.current;
    setBusy('diff');
    setDiffActionError(null);
    try {
      const res = await apiPost<DiffPayload>('/api/diff/run', { target_a: ta, target_b: tb, rounds: rd });
      if (seq !== diffSeqRef.current || epoch !== sessionEpochRef.current) return;
      setDiffPayload(res);
      const sum = res.result?.summary;
      notify(sum ? t("差分完成：{0} 条回归（{1} 破坏性），{2} 条噪声屏蔽", [sum.regressions, sum.breaking, sum.noise_masked]) : t("差分完成"), 'ok');
      await Promise.all([refreshOverview(), refreshSession(), refreshLogs()]);
    } catch (err) {
      if (seq !== diffSeqRef.current || epoch !== sessionEpochRef.current) return;
      const msg = err instanceof Error ? err.message : String(err);
      setDiffActionError(msg);
      notify(t("差分失败：") + msg, 'error');
    } finally {
      setBusy((prev) => (prev === 'diff' ? '' : prev));
    }
  };

  const toggleNoise = async (path: string, action: 'ignore' | 'strong' | 'auto') => {
    const seq = ++diffSeqRef.current;
    const epoch = sessionEpochRef.current;
    try {
      const res = await apiPost<{ rules: NoiseRule[]; diff: DiffPayload }>('/api/noise', { path, action });
      if (seq !== diffSeqRef.current || epoch !== sessionEpochRef.current) return;
      setDiffPayload(res.diff);
      setSelectedFinding((prev) => {
        if (!prev) return prev;
        const all = res.diff.result?.all_findings || [];
        return all.find((f) => f.id === prev.id) || null;
      });
      setSessionInfo((prev) => (prev ? { ...prev, rules: res.rules, health_score: res.diff.result?.summary.health_score ?? prev.health_score } : prev));
      const label = action === 'ignore' ? t("已标记为噪声") : action === 'strong' ? t("已取消噪声（强校验）") : t("已恢复自动分类");
      notify(t("{0}：{1} → {2} 条活跃回归", [label, path, res.diff.result?.summary.regressions ?? 0]), 'ok');
      await Promise.all([refreshOverview(), refreshSession(), refreshLogs()]);
    } catch (err) {
      if (seq !== diffSeqRef.current || epoch !== sessionEpochRef.current) return;
      const msg = err instanceof Error ? err.message : String(err);
      setDiffActionError(msg);
      notify(t("噪声规则更新失败：") + msg, 'error');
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
      notify(action === 'start' ? t("内嵌回放已启动") : action === 'stop' ? t("内嵌回放已停止") : t("内嵌回放已重启"), 'ok');
      await refreshLogs();
    } catch (err) {
      notify(t("回放操作失败：") + (err instanceof Error ? err.message : String(err)), 'error');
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
      notify(res.running ? t("混沌配置已热更新到运行中的回放") : t("混沌配置已应用"), 'ok');
      await refreshLogs();
    } catch (err) {
      notify(t("应用混沌配置失败：") + (err instanceof Error ? err.message : String(err)), 'error');
      throw err;
    } finally {
      setBusy('');
    }
  };

  const loadExport = async (fmt: string) => {
    const seq = ++exportSeqRef.current;
    setExportLoading(true);
    setExportError(null);
    try {
      const res = await apiPost<ExportPayload>('/api/export', { format: fmt });
      if (seq !== exportSeqRef.current) return;
      setExportFiles(res.files || []);
    } catch (err) {
      if (seq !== exportSeqRef.current) return;
      setExportError(err instanceof Error ? err.message : String(err));
      setExportFiles([]);
    } finally {
      if (seq === exportSeqRef.current) setExportLoading(false);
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
      window.removeEventListener('pointercancel', onUp);
    };
    window.addEventListener('pointermove', onMove);
    window.addEventListener('pointerup', onUp);
    window.addEventListener('pointercancel', onUp);
  };

  const onResizeKey = (kind: 'left' | 'right' | 'dock', e: React.KeyboardEvent) => {
    let delta = 0;
    if (kind === 'left') {
      if (e.key === 'ArrowLeft') delta = -16;
      else if (e.key === 'ArrowRight') delta = 16;
      else return;
      setLayout((l) => ({ ...l, leftW: clamp(l.leftW + delta, 240, 360) }));
    } else if (kind === 'right') {
      if (e.key === 'ArrowLeft') delta = 16;
      else if (e.key === 'ArrowRight') delta = -16;
      else return;
      setLayout((l) => ({ ...l, rightW: clamp(l.rightW + delta, 320, 480) }));
    } else {
      if (e.key === 'ArrowUp') delta = 16;
      else if (e.key === 'ArrowDown') delta = -16;
      else return;
      setLayout((l) => ({ ...l, dockH: clamp(l.dockH + delta, 180, 320) }));
    }
    e.preventDefault();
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
        if (guideOpen) { setGuideOpen(false); return; }
        if (isNarrow && mobileSidebarOpen) { setMobileSidebarOpen(false); return; }
        if (layout.rightOpen) { setLayout((l) => ({ ...l, rightOpen: false })); return; }
        if (layout.leftOpen && window.innerWidth < 1024) { setLayout((l) => ({ ...l, leftOpen: false })); return; }
        if (graphSelection) { setGraphSelection(null); return; }
        return;
      }
      if (typing || paletteOpen || exportOpen || guideOpen) return;
      if (e.key === '?') {
        e.preventDefault();
        setGuideOpen(true);
        return;
      }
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
  }, [paletteOpen, exportOpen, guideOpen, layout.rightOpen, layout.leftOpen, graphSelection, isNarrow, mobileSidebarOpen]);

  const localizedViews = useMemo(
    () => VIEWS.map((v) => ({ ...v, label: t(v.label), short: t(v.short) })),
    [lang],
  );
  const toggleLang = useCallback(() => {
    setLang(getLang() === 'zh' ? 'en' : 'zh');
  }, []);

  const paletteItems: PaletteItem[] = useMemo(() => {
    const items: PaletteItem[] = localizedViews.map((v) => {
      const Icon = v.icon;
      return { id: `view-${v.key}`, section: t("视图"), label: t("切换到 {0}", [v.label]), hint: v.key, icon: <Icon size={15} />, run: () => setView(v.key) };
    });
    endpoints.forEach((e) => {
      items.push({
        id: `ep-${e.key}`,
        section: t("端点"),
        label: `${e.method} ${e.template}`,
        hint: t("{0} 次 · {1}", [e.count, e.protocol.toUpperCase()]),
        icon: <IconEndpoints size={15} />,
        run: () => { sidebarSelectEndpoint(e.key); },
      });
    });
    items.push(
      { id: 'guide', section: t("操作"), label: t("打开功能指南 / 快速上手"), hint: 'Guide · ?', icon: <IconHelp size={15} />, run: () => setGuideOpen(true) },
      { id: 'lang', section: t("操作"), label: lang === 'zh' ? t("切换到英文界面") : t("切换到中文界面"), hint: lang === 'zh' ? 'English' : '中文', icon: <IconLanguage size={15} />, run: toggleLang },
      { id: 'theme', section: t("操作"), label: theme === 'dark' ? t("切换到浅色主题") : t("切换到暗色主题"), hint: 'Theme', icon: theme === 'dark' ? <IconSun size={15} /> : <IconMoon size={15} />, run: () => setTheme((t) => (t === 'dark' ? 'light' : 'dark')) },
      { id: 'export-openapi', section: t("操作"), label: t("导出 OpenAPI 3.1 契约"), hint: 'Export', icon: <IconExport size={15} />, run: () => openExport('openapi') },
      { id: 'export-pytest', section: t("操作"), label: t("导出 pytest 回归脚本"), hint: 'Export', icon: <IconExport size={15} />, run: () => openExport('pytest') },
      { id: 'export-k6', section: t("操作"), label: t("导出 k6 压测脚本"), hint: 'Export', icon: <IconExport size={15} />, run: () => openExport('k6') },
      { id: 'export-postman', section: t("操作"), label: t("导出 Postman v2.1"), hint: 'Export', icon: <IconExport size={15} />, run: () => openExport('postman') },
      { id: 'sessions', section: t("操作"), label: t("打开会话 / 录制 / Mock 工作台"), hint: 'Workspace', icon: <IconTerminal size={15} />, run: () => setView('sessions') },
      { id: 'run-diff', section: t("操作"), label: t("发起差分回归"), hint: 'Diff', icon: <IconDiff size={15} />, run: () => { setView('diff'); void runDiff(); } },
      { id: 'replay', section: t("操作"), label: replayInfo?.running ? t("停止内嵌回放") : t("启动内嵌回放"), hint: 'Replay', icon: <IconActivity size={15} />, run: () => { void replayAction(replayInfo?.running ? 'stop' : 'start'); } },
      { id: 'toggle-left', section: t("操作"), label: layout.leftOpen ? t("收起左侧资源树") : t("展开左侧资源树"), icon: <IconPanelLeft size={15} />, run: () => toggleLeftPanel() },
      { id: 'toggle-right', section: t("操作"), label: layout.rightOpen ? t("收起右侧检查器") : t("展开右侧检查器"), icon: <IconPanelRight size={15} />, run: () => setLayout((l) => ({ ...l, rightOpen: !l.rightOpen })) },
      { id: 'toggle-dock', section: t("操作"), label: layout.dockOpen ? t("收起底部 Dock") : t("展开底部 Dock"), icon: <IconTerminal size={15} />, run: () => setLayout((l) => ({ ...l, dockOpen: !l.dockOpen })) },
      { id: 'focus-search', section: t("操作"), label: t("聚焦资源树搜索"), hint: '/', icon: <IconSearch size={15} />, run: () => { if (window.innerWidth < 1024) setMobileSidebarOpen(true); else setLayout((l) => ({ ...l, leftOpen: true })); window.setTimeout(() => searchRef.current?.focus(), 0); } },
      { id: 'refresh', section: t("操作"), label: t("刷新全部会话数据"), hint: 'Refresh', icon: <IconRefresh size={15} />, run: () => { void loadAll(); } },
    );
    return items;
  }, [
    endpoints, theme, lang, localizedViews, toggleLang, replayInfo?.running, view,
    layout.leftOpen, layout.rightOpen, layout.dockOpen, loadAll,
    diffPayload?.targets.a, diffPayload?.targets.b, diffPayload?.rounds,
    sessionInfo?.targets.a, sessionInfo?.targets.b, sessionInfo?.rounds,
  ]);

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
            onOpenGuide={() => setGuideOpen(true)}
            onReplayStart={() => { void replayAction('start'); }}
            onReplayStop={() => { void replayAction('stop'); }}
            onRunDiff={() => { setView('diff'); void runDiff(); }}
            onRefresh={() => { void loadAll(); }}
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
            sessionId={sessionInfo?.session.id}
            endpointFilter={endpointFilter}
            onClearEndpointFilter={() => { setEndpointFilter(null); setSelectedEndpointKey(null); }}
            findings={diffPayload?.result?.findings || []}
            maskedFindings={diffPayload?.result?.masked || []}
            notify={notify}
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
            notify={notify}
          />
        );
      case 'shadow':
        return <ShadowView sessionInfo={sessionInfo} notify={notify} />;
      case 'sessions':
        return (
          <SessionsView
            sessionInfo={sessionInfo}
            exchanges={exchanges}
            onSessionChanged={handleSessionChanged}
            notify={notify}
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
          <h1>{t("WireTwin Studio 无法连接后端")}</h1>
          <p>{fatalError}</p>
          <button className="btn btn-primary" onClick={() => { void loadAll(); }}><IconRefresh size={15} /> {t(" 重试连接")}</button>
        </div>
      </div>
    );
  }

  const health = sessionInfo?.health_score ?? overview?.kpis.health_score ?? 100;
  const runningReplay = !!(replayInfo?.running ?? sessionInfo?.replay_running);
  const currentView = localizedViews.find((v) => v.key === view)!;

  return (
    <div className={`app-shell ${layout.leftOpen ? '' : 'left-closed'} ${layout.rightOpen ? '' : 'right-closed'} ${layout.dockOpen ? '' : 'dock-closed'}`} style={shellStyle}>
      <aside className="icon-rail" aria-label={t("主导航")}>
        <div className="rail-logo" title="WireTwin Studio"><span>WT</span></div>
        <nav className="rail-nav">
          {localizedViews.map((v) => {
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
          <button className="rail-btn" onClick={() => setGuideOpen(true)} title={t("功能指南 (?)")} aria-label={t("功能指南")}>
            <IconHelp size={18} />
            <span>{t("指南")}</span>
          </button>
          <button className="rail-btn" onClick={() => setPaletteOpen(true)} title={t("命令面板 (Ctrl/⌘+K)")} aria-label={t("命令面板")}>
            <IconCommand size={18} />
            <span>{t("命令")}</span>
          </button>
          <button className="rail-btn" onClick={toggleLang} title={t("切换界面语言")} aria-label={t("切换界面语言")}>
            <IconLanguage size={18} />
            <span>{lang === 'zh' ? 'EN' : '中文'}</span>
          </button>
          <button className="rail-btn" onClick={() => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))} title={t("切换暗/浅主题")} aria-label={t("切换主题")}>
            {theme === 'dark' ? <IconSun size={18} /> : <IconMoon size={18} />}
            <span>{t("主题")}</span>
          </button>
        </div>
      </aside>

      <div className="app-main">
        <Topbar
          sessionInfo={sessionInfo}
          health={health}
          view={view}
          currentView={currentView}
          theme={theme}
          onToggleTheme={() => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))}
          onOpenSessions={() => setView('sessions')}
          onOpenExport={() => openExport('openapi')}
          onOpenPalette={() => setPaletteOpen(true)}
          onToggleMobileMenu={() => setMobileSidebarOpen((v) => !v)}
          onToggleLeft={toggleLeftPanel}
          onToggleRight={() => setLayout((l) => ({ ...l, rightOpen: !l.rightOpen }))}
          onToggleDock={() => setLayout((l) => ({ ...l, dockOpen: !l.dockOpen }))}
          isNarrow={isNarrow}
          mobileSidebarOpen={mobileSidebarOpen}
          leftOpen={layout.leftOpen}
          rightOpen={layout.rightOpen}
          dockOpen={layout.dockOpen}
        />

        <nav className="mobile-nav" aria-label={t("移动端导航")}>
          {localizedViews.map((v) => {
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
          <Sidebar
            sessionInfo={sessionInfo}
            exchanges={exchanges}
            filteredExchanges={filteredExchanges}
            endpoints={endpoints}
            graphData={graphData}
            search={search}
            setSearch={setSearch}
            searchRef={searchRef}
            protoFilter={protoFilter}
            setProtoFilter={setProtoFilter}
            statusFilter={statusFilter}
            setStatusFilter={setStatusFilter}
            endpointFilter={endpointFilter}
            setEndpointFilter={setEndpointFilter}
            setSelectedEndpointKey={setSelectedEndpointKey}
            selectedExchangeId={selectedExchangeId}
            selectExchange={selectExchange}
            sidebarSelectEndpoint={sidebarSelectEndpoint}
            exchangesErr={exchangesErr}
            open={isNarrow ? mobileSidebarOpen : layout.leftOpen}
          />

          <div className="resizer resizer-left" role="separator" aria-orientation="vertical" tabIndex={0} onPointerDown={(e) => startResize('left', e)} onKeyDown={(e) => onResizeKey('left', e)} title={t("拖拽调整资源树宽度")} aria-label={t("拖拽调整资源树宽度")} />

          <main className="main-area">
            <div className="main-scroll">
              <ErrorBoundary key={view} label={currentView.label}>{renderView()}</ErrorBoundary>
            </div>
          </main>

          <div className="resizer resizer-right" role="separator" aria-orientation="vertical" tabIndex={0} onPointerDown={(e) => startResize('right', e)} onKeyDown={(e) => onResizeKey('right', e)} title={t("拖拽调整检查器宽度")} aria-label={t("拖拽调整检查器宽度")} />

          <div className={`inspector-wrap ${layout.rightOpen ? 'open' : ''}`}>
            <ErrorBoundary key={`inspector-${selectedFinding?.id || ''}-${selectedExchangeId ?? ''}-${selectedEndpointKey || ''}-${graphSelection?.title || ''}`} label={t("属性检查器")}>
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

        <div className="dock-resizer" role="separator" aria-orientation="horizontal" tabIndex={0} onPointerDown={(e) => startResize('dock', e)} onKeyDown={(e) => onResizeKey('dock', e)} title={t("拖拽调整底部 Dock 高度")} aria-label={t("拖拽调整底部 Dock 高度")} />
        <Dock
          logs={logs}
          exchanges={exchanges}
          selectedExchangeId={selectedExchangeId}
          dockTab={dockTab}
          setDockTab={setDockTab}
          dockOpen={layout.dockOpen}
          onToggleDock={() => setLayout((l) => ({ ...l, dockOpen: !l.dockOpen }))}
          onOpenDock={() => setLayout((l) => ({ ...l, dockOpen: true }))}
          runningReplay={runningReplay}
          telemetryLive={telemetryLive}
          selectExchange={selectExchange}
        />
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
      {guideOpen && (
        <GuideModal
          onClose={() => setGuideOpen(false)}
          onNavigate={(v) => { setGuideOpen(false); setView(v); }}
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
