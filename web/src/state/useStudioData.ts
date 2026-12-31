import { useCallback, useEffect, useRef, useState } from 'react';
import { apiGet, authToken } from '../api';
import type {
  ChaosConfig, DiffPayload, EndpointsPayload, ExchangeItem, ExchangesPayload, FSMGraph, LogEntry, Overview,
  ReplayInfo, SessionInfo, TelemetryEnvelope,
} from '../types';

export interface StudioDataState {
  sessionInfo: SessionInfo | null;
  setSessionInfo: React.Dispatch<React.SetStateAction<SessionInfo | null>>;
  overview: Overview | null;
  endpointsData: EndpointsPayload | null;
  graphData: FSMGraph | null;
  exchanges: ExchangeItem[];
  setExchanges: React.Dispatch<React.SetStateAction<ExchangeItem[]>>;
  diffPayload: DiffPayload | null;
  setDiffPayload: React.Dispatch<React.SetStateAction<DiffPayload | null>>;
  replayInfo: ReplayInfo | null;
  setReplayInfo: React.Dispatch<React.SetStateAction<ReplayInfo | null>>;
  chaosData: { config: ChaosConfig; yaml: string } | null;
  setChaosData: React.Dispatch<React.SetStateAction<{ config: ChaosConfig; yaml: string } | null>>;
  logs: LogEntry[];
  setLogs: React.Dispatch<React.SetStateAction<LogEntry[]>>;
  telemetry: TelemetryEnvelope | null;
  setTelemetry: React.Dispatch<React.SetStateAction<TelemetryEnvelope | null>>;
  telemetryLive: boolean;
  bootLoading: boolean;
  fatalError: string | null;
  overviewErr: string | null;
  endpointsErr: string | null;
  graphErr: string | null;
  diffErr: string | null;
  exchangesErr: string | null;
  loadAll: () => Promise<void>;
  resetForSession: () => void;
  refreshSession: () => Promise<void>;
  refreshOverview: () => Promise<void>;
  refreshLogs: () => Promise<void>;
}

export function useStudioData(): StudioDataState {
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
  const [bootLoading, setBootLoading] = useState(true);
  const [fatalError, setFatalError] = useState<string | null>(null);
  const [overviewErr, setOverviewErr] = useState<string | null>(null);
  const [endpointsErr, setEndpointsErr] = useState<string | null>(null);
  const [graphErr, setGraphErr] = useState<string | null>(null);
  const [diffErr, setDiffErr] = useState<string | null>(null);
  const [exchangesErr, setExchangesErr] = useState<string | null>(null);
  const wsConnectedRef = useRef(false);
  const loadSeqRef = useRef(0);

  const loadAll = useCallback(async () => {
    const seq = ++loadSeqRef.current;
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
    if (seq !== loadSeqRef.current) return;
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

  const resetForSession = useCallback(() => {
    setSessionInfo(null);
    setOverview(null);
    setEndpointsData(null);
    setGraphData(null);
    setExchanges([]);
    setDiffPayload(null);
    setReplayInfo(null);
    setChaosData(null);
    setLogs([]);
    setTelemetry(null);
    setOverviewErr(null);
    setEndpointsErr(null);
    setGraphErr(null);
    setDiffErr(null);
    setExchangesErr(null);
    setFatalError(null);
    setBootLoading(true);
  }, [setExchanges, setDiffPayload, setLogs, setTelemetry]);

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
        const token = authToken();
        ws = new WebSocket(`${proto}://${window.location.host}/ws/telemetry${token ? `?token=${encodeURIComponent(token)}` : ''}`);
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

  return {
    sessionInfo, setSessionInfo, overview, endpointsData, graphData, exchanges, setExchanges,
    diffPayload, setDiffPayload, replayInfo, setReplayInfo, chaosData, setChaosData,
    logs, setLogs, telemetry, setTelemetry, telemetryLive, bootLoading, fatalError,
    overviewErr, endpointsErr, graphErr, diffErr, exchangesErr,
    loadAll, resetForSession, refreshSession, refreshOverview, refreshLogs,
  };
}
