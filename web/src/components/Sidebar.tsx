import type { RefObject } from 'react';
import { MethodBadge, StatusBadge } from '../components';
import { IconSearch } from '../icons';
import type { EndpointInfo, ExchangeItem, FSMGraph, SessionInfo } from '../types';
import { fmtMs, protocolTone } from '../util';
import { t } from '../i18n';

interface Props {
  sessionInfo: SessionInfo | null;
  exchanges: ExchangeItem[];
  filteredExchanges: ExchangeItem[];
  endpoints: EndpointInfo[];
  graphData: FSMGraph | null;
  search: string;
  setSearch: (v: string) => void;
  searchRef: RefObject<HTMLInputElement>;
  protoFilter: string;
  setProtoFilter: (v: string) => void;
  statusFilter: string;
  setStatusFilter: (v: string) => void;
  endpointFilter: string | null;
  setEndpointFilter: (v: string | null) => void;
  setSelectedEndpointKey: (v: string | null) => void;
  selectedExchangeId: number | null;
  selectExchange: (id: number, openTraffic?: boolean) => void;
  sidebarSelectEndpoint: (key: string) => void;
  exchangesErr: string | null;
  open: boolean;
}

export function Sidebar({
  sessionInfo, exchanges, filteredExchanges, endpoints, graphData, search, setSearch, searchRef,
  protoFilter, setProtoFilter, statusFilter, setStatusFilter, endpointFilter, setEndpointFilter,
  setSelectedEndpointKey, selectedExchangeId, selectExchange, sidebarSelectEndpoint, exchangesErr, open,
}: Props) {
  return (
    <aside className={`sidebar ${open ? 'open' : ''}`} aria-label={t("资源树")}>
      <div className="sidebar-session">
        <div className="sidebar-session-top">
          <div className="session-avatar">{(sessionInfo?.session.name || 'W').slice(0, 1).toUpperCase()}</div>
          <div className="sidebar-session-info">
            <div className="sidebar-session-name" title={sessionInfo?.session.name}>{sessionInfo?.session.name || t("加载中…")}</div>
            <div className="mono muted tiny">{sessionInfo?.session.id || '—'}</div>
          </div>
        </div>
        <div className="sidebar-stats">
          <div><b>{exchanges.length}</b><span>{t("请求")}</span></div>
          <div><b>{endpoints.length}</b><span>{t("端点")}</span></div>
          <div><b>{graphData?.causal_edges?.length ?? 0}</b><span>{t("因果边")}</span></div>
        </div>
      </div>
      <div className="sidebar-search">
        <IconSearch size={14} />
        <input ref={searchRef} value={search} onChange={(e) => setSearch(e.target.value)} placeholder={t("搜索路径 / 方法…  ( / )")} aria-label={t("搜索请求")} />
        {search && <button className="clear-x" onClick={() => setSearch('')} aria-label={t("清空搜索")}>✕</button>}
      </div>
      <div className="sidebar-filters">
        <select value={protoFilter} onChange={(e) => setProtoFilter(e.target.value)} aria-label={t("协议筛选")}>
          <option value="all">{t("全部协议")}</option>
          <option value="http">HTTP</option>
          <option value="sse">SSE</option>
          <option value="ws">WebSocket</option>
          <option value="grpc">gRPC</option>
          <option value="graphql">GraphQL</option>
        </select>
        <select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)} aria-label={t("状态码筛选")}>
          <option value="all">{t("全部状态")}</option>
          <option value="2xx">2xx</option>
          <option value="3xx">3xx</option>
          <option value="4xx">4xx</option>
          <option value="5xx">5xx</option>
        </select>
      </div>
      <div className="sidebar-section">
        <div className="sidebar-section-head">
          <span>{t("端点资源树")}</span>
          <span className="sidebar-count">{endpoints.length}</span>
          {endpointFilter && <button className="link-btn" onClick={() => { setEndpointFilter(null); setSelectedEndpointKey(null); }}>{t("清除")}</button>}
        </div>
        <div className="endpoint-tree">
          <button className={`tree-item tree-all ${!endpointFilter ? 'active' : ''}`} onClick={() => { setEndpointFilter(null); setSelectedEndpointKey(null); }}>
            <span className="tree-dot" />
            <span>{t("全部端点")}</span>
            <span className="tree-count">{exchanges.length}</span>
          </button>
          {endpoints.map((e) => (
            <button key={e.key} className={`tree-item ${endpointFilter === e.key ? 'active' : ''}`} onClick={() => sidebarSelectEndpoint(e.key)} title={`${e.method} ${e.template}`}>
              <MethodBadge method={e.method} />
              <span className="mono tree-label">{e.template}</span>
              <span className="tree-count">{e.count}</span>
            </button>
          ))}
          {endpoints.length === 0 && <div className="sidebar-empty">{t("暂无端点")}</div>}
        </div>
      </div>
      <div className="sidebar-section sidebar-exchanges">
        <div className="sidebar-section-head">
          <span>{t("交换请求")}</span>
          <span className="sidebar-count">{filteredExchanges.length} / {exchanges.length}</span>
        </div>
        <div className="exchange-list">
          {filteredExchanges.length === 0 ? (
            <div className="sidebar-empty">{t("没有匹配的请求。按 ")}<kbd>/</kbd> {t(" 修改搜索或清除筛选。")}</div>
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
        <span>{exchangesErr ? t("加载失败") : t("{0} 条录制请求", [exchanges.length])}</span>
        <span className="mono">{t("j/k 选择")}</span>
      </div>
    </aside>
  );
}
