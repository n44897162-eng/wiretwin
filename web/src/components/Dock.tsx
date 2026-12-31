import { MethodBadge, StatusBadge } from '../components';
import { IconActivity, IconTerminal } from '../icons';
import type { ExchangeItem, LogEntry } from '../types';
import { fmtClock, fmtMs } from '../util';
import { t } from '../i18n';

interface Props {
  logs: LogEntry[];
  exchanges: ExchangeItem[];
  selectedExchangeId: number | null;
  dockTab: 'logs' | 'traffic';
  setDockTab: (tab: 'logs' | 'traffic') => void;
  dockOpen: boolean;
  onToggleDock: () => void;
  onOpenDock: () => void;
  runningReplay: boolean;
  telemetryLive: boolean;
  selectExchange: (id: number, openTraffic?: boolean) => void;
}

export function Dock({
  logs, exchanges, selectedExchangeId, dockTab, setDockTab, dockOpen, onToggleDock, onOpenDock,
  runningReplay, telemetryLive, selectExchange,
}: Props) {
  const onRowKey = (e: React.KeyboardEvent, run: () => void) => {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault();
      run();
    }
  };
  return (
    <section className={`dock ${dockOpen ? 'open' : 'collapsed'}`} aria-label={t("实时日志与代理流量")}>
      <div className="dock-head">
        <div className="dock-tabs">
          <button className={`dock-tab ${dockTab === 'logs' ? 'active' : ''}`} onClick={() => { setDockTab('logs'); onOpenDock(); }}>
            <IconTerminal size={14} /> {t(" 实时日志 ")}<span className="dock-count">{logs.length}</span>
          </button>
          <button className={`dock-tab ${dockTab === 'traffic' ? 'active' : ''}`} onClick={() => { setDockTab('traffic'); onOpenDock(); }}>
            <IconActivity size={14} /> {t(" 代理流量 ")}<span className="dock-count">{exchanges.length}</span>
          </button>
        </div>
        <div className="dock-head-right">
          <span className={`live-pill ${runningReplay ? 'live' : ''}`}><i className="dot" /> {runningReplay ? t("回放运行中") : t("回放空闲")}</span>
          <span className="muted small mono">{telemetryLive ? t("WebSocket 实时") : t("轮询回退")}</span>
          <button className="icon-btn tiny" onClick={onToggleDock} title={dockOpen ? t("折叠 Dock") : t("展开 Dock")} aria-label={t("切换 Dock")}>
            {dockOpen ? '▾' : '▴'}
          </button>
        </div>
      </div>
      {dockOpen && (
        <div className="dock-body">
          {dockTab === 'logs' ? (
            logs.length === 0 ? (
              <div className="dock-empty">{t("暂无日志。录制、回放、差分与噪声规则变更事件会实时出现在这里。")}</div>
            ) : (
              <div className="log-list">
                {logs.map((l) => {
                  const exchangeId = l.exchange_id;
                  return (
                    <div
                      key={`${l.id}-${l.time}`}
                      className={`log-row level-${l.level} ${exchangeId ? 'clickable' : ''}`}
                      role={exchangeId ? 'button' : undefined}
                      tabIndex={exchangeId ? 0 : undefined}
                      onClick={() => { if (exchangeId) selectExchange(exchangeId, true); }}
                      onKeyDown={(e) => { if (exchangeId) onRowKey(e, () => selectExchange(exchangeId, true)); }}
                    >
                      <span className="mono log-time">{fmtClock(l.time)}</span>
                      <span className={`log-level lv-${l.level}`}>{l.level.toUpperCase()}</span>
                      <span className="mono log-source">{l.source}</span>
                      <span className="log-msg">{l.message}</span>
                    </div>
                  );
                })}
              </div>
            )
          ) : exchanges.length === 0 ? (
            <div className="dock-empty">{t("当前会话没有代理流量记录。")}</div>
          ) : (
            <div className="log-list">
              {exchanges.map((ex) => (
                <div
                  key={ex.id}
                  className={`log-row traffic-row ${selectedExchangeId === ex.id ? 'active' : ''}`}
                  role="button"
                  tabIndex={0}
                  onClick={() => selectExchange(ex.id, true)}
                  onKeyDown={(e) => onRowKey(e, () => selectExchange(ex.id, true))}
                >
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
  );
}
