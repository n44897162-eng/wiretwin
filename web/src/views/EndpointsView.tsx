import { useMemo, useState } from 'react';
import { Badge, EmptyState, ErrorPanel, MethodBadge, StatusBadge, ViewSkeleton } from '../components';
import { IconEndpoints, IconSearch, IconTraffic } from '../icons';
import type { EndpointsPayload, ExchangeItem } from '../types';
import { fmtBytes, fmtMs, fmtNumber, protocolTone } from '../util';
import { t } from '../i18n';

interface Props {
  data: EndpointsPayload | null;
  exchanges: ExchangeItem[];
  selectedEndpoint: string | null;
  onSelectEndpoint: (key: string | null) => void;
  onOpenTraffic: (endpointKey: string) => void;
  onSelectExchange: (id: number) => void;
  loading: boolean;
  error: string | null;
  onRetry: () => void;
}

export function EndpointsView({ data, exchanges, selectedEndpoint, onSelectEndpoint, onOpenTraffic, onSelectExchange, loading, error, onRetry }: Props) {
  const [q, setQ] = useState('');
  const [proto, setProto] = useState('all');

  const endpoints = data?.endpoints || [];
  const protocols = useMemo(() => Array.from(new Set(endpoints.map((e) => (e.graphql_hash ? 'graphql' : e.protocol)))), [endpoints]);
  const filtered = useMemo(() => {
    const needle = q.trim().toLowerCase();
    return endpoints.filter((e) => {
      const p = e.graphql_hash ? 'graphql' : e.protocol;
      if (proto !== 'all' && p !== proto) return false;
      if (!needle) return true;
      return `${e.method} ${e.template} ${e.key} ${e.protocol}`.toLowerCase().includes(needle);
    });
  }, [endpoints, q, proto]);

  const active = useMemo(() => {
    if (selectedEndpoint) return endpoints.find((e) => e.key === selectedEndpoint) || null;
    return filtered[0] || null;
  }, [endpoints, filtered, selectedEndpoint]);

  if (loading && !data) return <ViewSkeleton />;
  if (error && !data) return <ErrorPanel message={error} onRetry={onRetry} />;

  const activeExchanges = active ? exchanges.filter((ex) => ex.endpoint === active.key || ex.template === active.template).slice(0, 12) : [];
  const noiseFields = data?.noise_fields || [];
  const noiseHeaders = data?.noise_headers || [];

  return (
    <div className="view endpoints-view">
      <div className="view-head">
        <div>
          <div className="eyebrow">ENDPOINT CATALOG</div>
          <h1>{t("端点资源与契约画像")}</h1>
          <p className="view-sub">{t("URL Trie 聚类、GraphQL AST 哈希与状态码/延迟画像，全部来自当前会话分析结果。")}</p>
        </div>
      </div>

      <div className="mini-stats">
        <div className="mini-stat"><span>{t("推导端点")}</span><b>{fmtNumber(endpoints.length)}</b></div>
        <div className="mini-stat"><span>{t("总请求")}</span><b>{fmtNumber(data?.stats.exchange_count || 0)}</b></div>
        <div className="mini-stat"><span>{t("平均延迟")}</span><b>{fmtMs(data?.stats.avg_latency_ms || 0)}</b></div>
        <div className="mini-stat"><span>{t("P95 延迟")}</span><b>{fmtMs(data?.stats.p95_latency_ms || 0)}</b></div>
        <div className="mini-stat"><span>{t("噪声字段")}</span><b>{noiseFields.length}</b></div>
      </div>

      {endpoints.length === 0 ? (
        <EmptyState
          icon={<IconEndpoints size={26} />}
          title={t("尚未推导出端点")}
          description={t("录制包含 HTTP/SSE/WS 流量的会话后，WireTwin 会自动聚类 URL 模板并生成端点目录。")}
        />
      ) : (
        <div className="endpoints-layout">
          <section className="panel endpoint-list-panel">
            <div className="panel-head">
              <div>
                <h3>{t("端点目录")}</h3>
                <span className="panel-sub">{filtered.length} / {endpoints.length} {t(" 个端点")}</span>
              </div>
              <div className="search-box">
                <IconSearch size={14} />
                <input value={q} onChange={(e) => setQ(e.target.value)} placeholder={t("筛选方法 / 路径…")} aria-label={t("筛选端点")} />
              </div>
            </div>
            <div className="filter-pills">
              <button className={`pill ${proto === 'all' ? 'active' : ''}`} onClick={() => setProto('all')}>{t("全部")}</button>
              {protocols.map((p) => (
                <button key={p} className={`pill ${proto === p ? 'active' : ''}`} onClick={() => setProto(p)}>
                  {p.toUpperCase()}
                </button>
              ))}
            </div>
            <div className="endpoint-table-wrap">
              <table className="data-table endpoint-table">
                <thead>
                  <tr>
                    <th>{t("端点")}</th>
                    <th>{t("协议")}</th>
                    <th className="num">{t("请求")}</th>
                    <th className="num">P95</th>
                    <th>{t("状态码")}</th>
                  </tr>
                </thead>
                <tbody>
                  {filtered.map((e) => (
                    <tr
                      key={e.key}
                      className={active?.key === e.key ? 'selected' : ''}
                      tabIndex={0}
                      aria-selected={active?.key === e.key}
                      onClick={() => onSelectEndpoint(e.key)}
                      onDoubleClick={() => onOpenTraffic(e.key)}
                      onKeyDown={(ev) => {
                        if (ev.key === 'Enter' || ev.key === ' ') {
                          ev.preventDefault();
                          onSelectEndpoint(e.key);
                        }
                      }}
                    >
                      <td>
                        <div className="ep-cell">
                          <MethodBadge method={e.method} />
                          <span className="mono ep-path" title={e.template}>{e.template}</span>
                        </div>
                      </td>
                      <td><Badge tone={protocolTone(e.graphql_hash ? 'graphql' : e.protocol)}>{e.graphql_hash ? `GraphQL ${e.graphql_op || ''}` : e.protocol.toUpperCase()}</Badge></td>
                      <td className="num mono">{e.count}</td>
                      <td className="num mono">{fmtMs(e.p95_duration_ms)}</td>
                      <td>
                        <div className="status-dots">
                          {e.status_codes.slice(0, 5).map((s, i) => (
                            <StatusBadge key={`${s}-${i}`} status={s} />
                          ))}
                          {e.error_count > 0 && <Badge tone="bad">{t("{0} 个错误", [e.error_count])}</Badge>}
                        </div>
                      </td>
                    </tr>
                  ))}
                  {filtered.length === 0 && (
                    <tr>
                      <td colSpan={5}>
                        <EmptyState title={t("没有匹配的端点")} description={t("调整筛选条件或清空搜索关键字。")} />
                      </td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </section>

          <div className="endpoint-side">
            {active ? (
              <section className="panel endpoint-detail">
                <div className="panel-head">
                  <div>
                    <h3>{t("端点详情")}</h3>
                    <span className="panel-sub">{t("选中端点契约与样本")}</span>
                  </div>
                  <button className="btn btn-sm" onClick={() => onOpenTraffic(active.key)}>
                    <IconTraffic size={14} /> {t(" 查看流量")}</button>
                </div>
                <div className="ep-detail-title">
                  <MethodBadge method={active.method} />
                  <span className="mono">{active.template}</span>
                </div>
                <div className="detail-grid">
                  <div><span>{t("协议")}</span><b>{active.graphql_hash ? `GraphQL (${active.graphql_op || 'query'})` : active.protocol.toUpperCase()}</b></div>
                  <div><span>{t("请求数")}</span><b>{active.count}</b></div>
                  <div><span>{t("平均延迟")}</span><b>{fmtMs(active.avg_duration_ms)}</b></div>
                  <div><span>{t("P95 延迟")}</span><b>{fmtMs(active.p95_duration_ms)}</b></div>
                  <div><span>{t("错误数")}</span><b>{active.error_count}</b></div>
                  <div><span>{t("内容类型")}</span><b className="mono small">{active.content_types?.join(', ') || '—'}</b></div>
                </div>
                {active.graphql_hash && (
                  <div className="kv-line"><span>GraphQL AST Hash</span><code>{active.graphql_hash}</code></div>
                )}
                <div className="section-label">{t("端点样本交换")}</div>
                <div className="sample-list">
                  {activeExchanges.length === 0 ? (
                    <div className="muted small">{t("无样本")}</div>
                  ) : (
                    activeExchanges.map((ex) => (
                      <button key={ex.id} className="sample-row" onClick={() => onSelectExchange(ex.id)}>
                        <span className="mono muted">#{ex.seq}</span>
                        <StatusBadge status={ex.status} />
                        <span className="mono ellipsis">{ex.path}</span>
                        <span className="mono muted">{fmtMs(ex.duration_ms)}</span>
                        <span className="mono muted">{fmtBytes(ex.response_body_size)}</span>
                      </button>
                    ))
                  )}
                </div>
              </section>
            ) : (
              <section className="panel endpoint-detail">
                <EmptyState title={t("选择一个端点")} description={t("在左侧列表中点击端点查看契约详情与样本请求。")} />
              </section>
            )}

            <section className="panel noise-panel">
              <div className="panel-head">
                <div>
                  <h3>{t("噪声分类器")}</h3>
                  <span className="panel-sub">{noiseFields.length} {t(" 个字段 · ")}{noiseHeaders.length} {t(" 个响应头")}</span>
                </div>
              </div>
              {noiseFields.length === 0 && noiseHeaders.length === 0 ? (
                <div className="muted small">{t("未识别到统计噪声字段。")}</div>
              ) : (
                <>
                  <div className="noise-tags">
                    {noiseHeaders.map((h) => (
                      <Badge key={h} tone="noise">header:{h}</Badge>
                    ))}
                  </div>
                  <div className="noise-list">
                    {noiseFields.slice(0, 18).map((nf) => (
                      <div className="noise-row" key={nf.path}>
                        <span className="mono noise-path" title={nf.path}>{nf.path}</span>
                        <Badge tone="noise">{nf.kind}</Badge>
                        <span className="muted small">{nf.reason}</span>
                      </div>
                    ))}
                  </div>
                </>
              )}
            </section>
          </div>
        </div>
      )}
    </div>
  );
}
