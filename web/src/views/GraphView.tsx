import { useCallback, useEffect, useId, useMemo, useRef, useState } from 'react';
import { Badge, EmptyState, ErrorPanel, ViewSkeleton } from '../components';
import { IconClose, IconGraph, IconRefresh } from '../icons';
import type { CausalEdge, FSMGraph } from '../types';
import { clamp, methodTone } from '../util';
import { t } from '../i18n';

export interface GraphNodeView {
  id: string;
  label: string;
  sub: string;
  count: number;
  x: number;
  y: number;
  method?: string;
  statusCodes?: number[];
}

export interface GraphEdgeView {
  id: string;
  source: string;
  target: string;
  label: string;
  count: number;
  mappings: string[];
  guarded?: boolean;
  raw?: unknown;
  edges?: CausalEdge[];
}

export interface GraphSelection {
  kind: 'node' | 'edge';
  mode: 'fsm' | 'causal';
  title: string;
  subtitle: string;
  node?: GraphNodeView;
  edge?: GraphEdgeView;
}

interface Props {
  graph: FSMGraph | null;
  loading: boolean;
  error: string | null;
  onRetry: () => void;
  onInspect: (sel: GraphSelection | null) => void;
  selectedNodeId: string | null;
  onSelectNodeId: (id: string | null) => void;
}

interface LayoutResult {
  nodes: GraphNodeView[];
  edges: GraphEdgeView[];
  width: number;
  height: number;
}

function buildFsmGraph(graph: FSMGraph): { nodes: Omit<GraphNodeView, 'x' | 'y'>[]; edges: GraphEdgeView[] } {
  const nodes = graph.nodes.map((n) => ({
    id: n.id,
    label: n.name || `${n.method} ${n.template}`,
    sub: `${n.method} ${n.template}`,
    count: n.count,
    method: n.method,
    statusCodes: n.status_codes,
  }));
  const edges: GraphEdgeView[] = graph.edges.map((t) => ({
    id: t.id,
    source: t.from,
    target: t.to,
    label: t.guarded ? `×${t.max_iterations || 1} guarded` : `×${t.count}`,
    count: t.count,
    mappings: t.mappings || [],
    guarded: t.guarded,
    raw: t,
  }));
  return { nodes, edges };
}

function buildCausalGraph(graph: FSMGraph): { nodes: Omit<GraphNodeView, 'x' | 'y'>[]; edges: GraphEdgeView[] } {
  const map = new Map<string, { id: string; label: string; sub: string; count: number }>();
  const ensure = (tpl: string) => {
    const key = tpl || '(unknown)';
    if (!map.has(key)) {
      map.set(key, { id: key, label: key, sub: 'endpoint template', count: 0 });
    }
    return map.get(key)!;
  };
  const grouped = new Map<string, GraphEdgeView>();
  for (const e of graph.causal_edges || []) {
    const a = ensure(e.from_template || '(unknown)');
    const b = ensure(e.to_template || '(unknown)');
    a.count++;
    b.count++;
    const key = `${e.from_template}→${e.to_template}`;
    if (!grouped.has(key)) {
      grouped.set(key, {
        id: `causal:${key}`,
        source: e.from_template || '(unknown)',
        target: e.to_template || '(unknown)',
        label: e.from_path || e.to_path,
        count: 0,
        mappings: [],
        edges: [],
      });
    }
    const g = grouped.get(key)!;
    g.count++;
    const mapping = `${e.from_path} → ${e.to_location === 'body' ? '' : e.to_location + ':'}${e.to_path}`;
    if (g.mappings.length < 40) g.mappings.push(mapping);
    g.edges!.push(e);
  }
  const edges = Array.from(grouped.values());
  for (const e of edges) {
    const sample = e.edges?.[0];
    e.label = sample ? `${sample.from_path} → ${sample.to_path}` : `×${e.count}`;
  }
  return { nodes: Array.from(map.values()), edges };
}

function layoutHierarchical(nodes: Omit<GraphNodeView, 'x' | 'y'>[], edges: GraphEdgeView[]): LayoutResult {
  if (nodes.length === 0) return { nodes: [], edges, width: 800, height: 500 };
  const ids = new Set(nodes.map((n) => n.id));
  const validEdges = edges.filter((e) => ids.has(e.source) && ids.has(e.target));
  const indeg = new Map<string, number>();
  const out = new Map<string, string[]>();
  nodes.forEach((n) => {
    indeg.set(n.id, 0);
    out.set(n.id, []);
  });
  validEdges.forEach((e) => {
    if (e.source === e.target) return;
    indeg.set(e.target, (indeg.get(e.target) || 0) + 1);
    out.get(e.source)!.push(e.target);
  });
  const level = new Map<string, number>();
  const queue: string[] = [];
  nodes.forEach((n) => {
    if ((indeg.get(n.id) || 0) === 0) {
      level.set(n.id, 0);
      queue.push(n.id);
    }
  });
  if (queue.length === 0) {
    queue.push(nodes[0].id);
    level.set(nodes[0].id, 0);
  }
  let head = 0;
  while (head < queue.length) {
    const cur = queue[head++];
    const lv = level.get(cur) || 0;
    for (const nxt of out.get(cur) || []) {
      if (!level.has(nxt)) {
        level.set(nxt, lv + 1);
        queue.push(nxt);
      }
    }
  }
  nodes.forEach((n) => {
    if (!level.has(n.id)) {
      level.set(n.id, 0);
      const q = [n.id];
      let h = 0;
      while (h < q.length) {
        const c = q[h++];
        const l = level.get(c) || 0;
        for (const nx of out.get(c) || []) {
          if (!level.has(nx)) {
            level.set(nx, l + 1);
            q.push(nx);
          }
        }
      }
    }
  });
  let maxLevel = 0;
  nodes.forEach((n) => {
    maxLevel = Math.max(maxLevel, level.get(n.id) || 0);
  });
  const layers: string[][] = Array.from({ length: maxLevel + 1 }, () => []);
  nodes.forEach((n) => layers[level.get(n.id) || 0].push(n.id));
  const pos = new Map<string, { x: number; y: number }>();
  const colW = 236;
  const rowH = 108;
  let maxRows = 1;
  layers.forEach((idsInLayer) => (maxRows = Math.max(maxRows, idsInLayer.length)));
  const height = Math.max(430, maxRows * rowH + 150);
  layers.forEach((layerIds, li) => {
    const total = layerIds.length;
    layerIds.forEach((id, i) => {
      const y = height / 2 + (i - (total - 1) / 2) * rowH;
      pos.set(id, { x: 140 + li * colW, y });
    });
  });
  const placed: GraphNodeView[] = nodes.map((n) => ({ ...n, x: pos.get(n.id)!.x, y: pos.get(n.id)!.y }));
  const width = Math.max(760, 140 + maxLevel * colW + 220);
  return { nodes: placed, edges: validEdges, width, height };
}

function layoutForce(nodes: Omit<GraphNodeView, 'x' | 'y'>[], edges: GraphEdgeView[]): LayoutResult {
  if (nodes.length === 0) return { nodes: [], edges, width: 800, height: 500 };
  const ids = new Set(nodes.map((n) => n.id));
  const validEdges = edges.filter((e) => ids.has(e.source) && ids.has(e.target));
  const n = nodes.length;
  const W = Math.max(900, 300 + n * 30);
  const H = Math.max(560, 340 + Math.sqrt(n) * 90);
  const cx = W / 2;
  const cy = H / 2;
  const idx = new Map(nodes.map((nd, i) => [nd.id, i]));
  const pos = nodes.map((_, i) => {
    const angle = (i / Math.max(1, n)) * Math.PI * 2 + 0.35;
    const radius = n === 1 ? 0 : 130 + ((i * 53) % 90);
    return { x: cx + Math.cos(angle) * radius, y: cy + Math.sin(angle) * radius };
  });
  const area = W * H;
  const k = Math.sqrt(area / Math.max(1, n)) * 0.62;
  const iterations = n <= 60 ? 220 : 90;
  for (let it = 0; it < iterations; it++) {
    const disp = pos.map(() => ({ x: 0, y: 0 }));
    for (let i = 0; i < n; i++) {
      for (let j = i + 1; j < n; j++) {
        let dx = pos[i].x - pos[j].x;
        let dy = pos[i].y - pos[j].y;
        let d = Math.sqrt(dx * dx + dy * dy);
        if (d < 0.01) {
          dx = ((i + 1) % 7) - 3 + 0.11;
          dy = ((j + 1) % 5) - 2 + 0.07;
          d = Math.sqrt(dx * dx + dy * dy);
        }
        const force = (k * k) / d;
        const fx = (dx / d) * force;
        const fy = (dy / d) * force;
        disp[i].x += fx;
        disp[i].y += fy;
        disp[j].x -= fx;
        disp[j].y -= fy;
      }
    }
    for (const e of validEdges) {
      const si = idx.get(e.source);
      const ti = idx.get(e.target);
      if (si === undefined || ti === undefined || si === ti) continue;
      let dx = pos[si].x - pos[ti].x;
      let dy = pos[si].y - pos[ti].y;
      let d = Math.sqrt(dx * dx + dy * dy);
      if (d < 0.01) d = 0.01;
      const force = (d * d) / k;
      const fx = (dx / d) * force * 0.9;
      const fy = (dy / d) * force * 0.9;
      disp[si].x -= fx;
      disp[si].y -= fy;
      disp[ti].x += fx;
      disp[ti].y += fy;
    }
    const temp = 26 * (1 - it / iterations) + 1.5;
    for (let i = 0; i < n; i++) {
      // gentle gravity toward centre
      disp[i].x += (cx - pos[i].x) * 0.015;
      disp[i].y += (cy - pos[i].y) * 0.015;
      const len = Math.sqrt(disp[i].x * disp[i].x + disp[i].y * disp[i].y);
      if (len > 0.001) {
        const step = Math.min(len, temp);
        pos[i].x += (disp[i].x / len) * step;
        pos[i].y += (disp[i].y / len) * step;
      }
      pos[i].x = clamp(pos[i].x, 90, W - 90);
      pos[i].y = clamp(pos[i].y, 70, H - 70);
    }
  }
  const placed: GraphNodeView[] = nodes.map((nd, i) => ({ ...nd, x: pos[i].x, y: pos[i].y }));
  return { nodes: placed, edges: validEdges, width: W, height: H };
}

export function GraphView({ graph, loading, error, onRetry, onInspect, selectedNodeId, onSelectNodeId }: Props) {
  const [mode, setMode] = useState<'fsm' | 'causal'>('fsm');
  const [layout, setLayout] = useState<'hier' | 'force'>('hier');
  const [view, setView] = useState({ x: 40, y: 20, scale: 1 });
  const [selectedEdgeId, setSelectedEdgeId] = useState<string | null>(null);
  const [size, setSize] = useState({ w: 900, h: 560 });
  const wrapRef = useRef<HTMLDivElement>(null);
  const dragRef = useRef<{ x: number; y: number; vx: number; vy: number; moved: boolean } | null>(null);
  const markerId = useId().replace(/:/g, '');

  const raw = useMemo(() => {
    if (!graph) return { nodes: [], edges: [] };
    return mode === 'fsm' ? buildFsmGraph(graph) : buildCausalGraph(graph);
  }, [graph, mode]);

  const laid = useMemo(() => (layout === 'hier' ? layoutHierarchical(raw.nodes, raw.edges) : layoutForce(raw.nodes, raw.edges)), [raw, layout]);

  const nodeMap = useMemo(() => new Map(laid.nodes.map((n) => [n.id, n])), [laid.nodes]);

  const highlight = useMemo(() => {
    if (!selectedNodeId) return null;
    const up = new Set<string>();
    const down = new Set<string>();
    const rev = new Map<string, string[]>();
    const fwd = new Map<string, string[]>();
    laid.edges.forEach((e) => {
      if (!fwd.has(e.source)) fwd.set(e.source, []);
      if (!rev.has(e.target)) rev.set(e.target, []);
      fwd.get(e.source)!.push(e.target);
      rev.get(e.target)!.push(e.source);
    });
    const bfs = (start: string, adj: Map<string, string[]>, acc: Set<string>) => {
      const q = [start];
      const seen = new Set<string>([start]);
      while (q.length) {
        const cur = q.shift()!;
        for (const nxt of adj.get(cur) || []) {
          if (!seen.has(nxt)) {
            seen.add(nxt);
            acc.add(nxt);
            q.push(nxt);
          }
        }
      }
    };
    bfs(selectedNodeId, rev, up);
    bfs(selectedNodeId, fwd, down);
    return { up, down, nodes: new Set([...up, selectedNodeId, ...down]) };
  }, [selectedNodeId, laid.edges]);

  useEffect(() => {
    const el = wrapRef.current;
    if (!el) return;
    const ro = new ResizeObserver((entries) => {
      const r = entries[0]?.contentRect;
      if (r) setSize({ w: Math.max(320, r.width), h: Math.max(300, r.height) });
    });
    ro.observe(el);
    return () => ro.disconnect();
  }, []);

  useEffect(() => {
    setSelectedEdgeId(null);
    onSelectNodeId(null);
    onInspect(null);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [mode]);

  const resetView = useCallback(() => {
    const scale = clamp(Math.min(size.w / (laid.width + 80), size.h / (laid.height + 60)), 0.35, 1.25);
    setView({ x: (size.w - laid.width * scale) / 2, y: (size.h - laid.height * scale) / 2, scale });
  }, [laid.width, laid.height, size.w, size.h]);

  useEffect(() => {
    resetView();
  }, [mode, layout, resetView]);

  const onWheel = (e: React.WheelEvent<SVGSVGElement>) => {
    e.preventDefault();
    const rect = e.currentTarget.getBoundingClientRect();
    const px = e.clientX - rect.left;
    const py = e.clientY - rect.top;
    const factor = e.deltaY < 0 ? 1.12 : 1 / 1.12;
    setView((v) => {
      const ns = clamp(v.scale * factor, 0.2, 3);
      const wx = (px - v.x) / v.scale;
      const wy = (py - v.y) / v.scale;
      return { scale: ns, x: px - wx * ns, y: py - wy * ns };
    });
  };

  const onBgPointerDown = (e: React.PointerEvent<SVGSVGElement>) => {
    if (e.button !== 0) return;
    const target = e.target as Element;
    if (target.closest('[data-node]') || target.closest('[data-edge]') || target.closest('.edge-card')) return;
    (e.currentTarget as Element).setPointerCapture(e.pointerId);
    dragRef.current = { x: e.clientX, y: e.clientY, vx: view.x, vy: view.y, moved: false };
  };

  const onPointerMove = (e: React.PointerEvent<SVGSVGElement>) => {
    const d = dragRef.current;
    if (!d) return;
    const dx = e.clientX - d.x;
    const dy = e.clientY - d.y;
    if (Math.abs(dx) + Math.abs(dy) > 3) d.moved = true;
    setView((v) => ({ ...v, x: d.vx + dx, y: d.vy + dy }));
  };

  const onPointerUp = (e: React.PointerEvent<SVGSVGElement>) => {
    const d = dragRef.current;
    dragRef.current = null;
    try {
      (e.currentTarget as Element).releasePointerCapture(e.pointerId);
    } catch {
      /* ignore */
    }
    if (d && !d.moved) {
      onSelectNodeId(null);
      setSelectedEdgeId(null);
      onInspect(null);
    }
  };

  const selectNode = (n: GraphNodeView) => {
    setSelectedEdgeId(null);
    onSelectNodeId(n.id);
    onInspect({ kind: 'node', mode, title: n.label, subtitle: n.sub, node: n });
  };

  const selectEdge = (e: GraphEdgeView, ev?: { stopPropagation: () => void }) => {
    ev?.stopPropagation();
    setSelectedEdgeId(e.id);
    onSelectNodeId(null);
    const first = e.edges?.[0];
    const mapping = first ? `${first.from_path} → ${first.to_location === 'body' ? '' : first.to_location + ':'}${first.to_path}` : e.mappings[0] || e.label;
    onInspect({ kind: 'edge', mode, title: mapping, subtitle: t("{0} → {1} · {2} 条映射", [e.source, e.target, e.count]), edge: e });
  };

  if (loading && !graph) return <ViewSkeleton />;
  if (error && !graph) return <ErrorPanel message={error} onRetry={onRetry} />;
  if (!graph) return <EmptyState title={t("暂无图谱数据")} description={t("录制会话并完成分析后查看因果 DAG 与 FSM。")} />;

  const selectedEdge = laid.edges.find((e) => e.id === selectedEdgeId) || null;
  const edgeMid = (e: GraphEdgeView) => {
    const a = nodeMap.get(e.source);
    const b = nodeMap.get(e.target);
    if (!a || !b) return { x: 0, y: 0 };
    return { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 };
  };
  const edgeCardPos = selectedEdge
    ? (() => {
        const m = edgeMid(selectedEdge);
        const sx = m.x * view.scale + view.x;
        const sy = m.y * view.scale + view.y;
        return { left: clamp(sx - 130, 12, Math.max(12, size.w - 280)), top: clamp(sy - 140, 56, Math.max(56, size.h - 170)) };
      })()
    : null;

  const hasCycles = graph.cycles.length > 0;

  return (
    <div className="view graph-view">
      <div className="view-head">
        <div>
          <div className="eyebrow">CAUSAL GRAPH &amp; FSM</div>
          <h1>{t("无限画布图谱")}</h1>
          <p className="view-sub">{t("滚轮缩放 20%–300% · 拖拽平移 · 点击节点高亮完整上下游链路 · 点击边查看字段映射。")}</p>
        </div>
        <div className="view-head-actions">
          <button className="btn btn-ghost" onClick={resetView}><IconRefresh size={14} /> {t(" 居中复位")}</button>
        </div>
      </div>

      <div className="graph-stage" ref={wrapRef}>
        <div className="graph-toolbar">
          <div className="seg-control">
            <button type="button" aria-pressed={mode === 'fsm'} className={mode === 'fsm' ? 'active' : ''} onClick={() => setMode('fsm')}>{t("FSM 状态机")}</button>
            <button type="button" aria-pressed={mode === 'causal'} className={mode === 'causal' ? 'active' : ''} onClick={() => setMode('causal')}>{t("因果 DAG")}</button>
          </div>
          <span className="toolbar-sep" />
          <div className="seg-control">
            <button type="button" aria-pressed={layout === 'hier'} className={layout === 'hier' ? 'active' : ''} onClick={() => setLayout('hier')}>{t("分层拓扑")}</button>
            <button type="button" aria-pressed={layout === 'force'} className={layout === 'force' ? 'active' : ''} onClick={() => setLayout('force')}>{t("力导向")}</button>
          </div>
          <span className="toolbar-sep" />
          <div className="zoom-control">
            <button className="icon-btn" onClick={() => setView((v) => ({ ...v, scale: clamp(v.scale / 1.2, 0.2, 3) }))} aria-label={t("缩小")}>−</button>
            <span className="mono zoom-val">{Math.round(view.scale * 100)}%</span>
            <button className="icon-btn" onClick={() => setView((v) => ({ ...v, scale: clamp(v.scale * 1.2, 0.2, 3) }))} aria-label={t("放大")}>+</button>
          </div>
        </div>

        <div className="graph-legend">
          {mode === 'fsm' ? (
            <>
              <span><i className="lg-dot lg-node" /> {t(" 状态节点 ")}{laid.nodes.length}</span>
              <span><i className="lg-dot lg-edge" /> {t(" 转移边 ")}{laid.edges.length}</span>
              {hasCycles && <Badge tone="warn">{graph.cycles.length} {t(" 个受保护环")}</Badge>}
            </>
          ) : (
            <>
              <span><i className="lg-dot lg-node" /> {t(" 模板节点 ")}{laid.nodes.length}</span>
              <span><i className="lg-dot lg-edge" /> {t(" 因果映射 ")}{graph.causal_edges.length}</span>
            </>
          )}
          {highlight && (
            <>
              <span><i className="lg-dot lg-up" /> {t(" 上游 ")}{highlight.up.size}</span>
              <span><i className="lg-dot lg-cur" /> {t(" 当前")}</span>
              <span><i className="lg-dot lg-down" /> {t(" 下游 ")}{highlight.down.size}</span>
            </>
          )}
        </div>

        {laid.nodes.length === 0 ? (
          <div className="graph-empty">
            <EmptyState icon={<IconGraph size={26} />} title={t("当前视图没有可绘制节点")} description={mode === 'causal' ? t("该会话没有推导出跨请求因果边，可切换到 FSM 状态机查看请求流转。") : t("该会话仅包含单个请求，尚无状态转移。")} />
          </div>
        ) : (
          <>
            <svg
              className="graph-svg"
              width={size.w}
              height={size.h}
              onWheel={onWheel}
              onPointerDown={onBgPointerDown}
              onPointerMove={onPointerMove}
              onPointerUp={onPointerUp}
              onPointerCancel={onPointerUp}
              role="img"
              aria-label={t("交互式因果图谱")}
            >
              <defs>
                <pattern id={`grid-${markerId}`} width="28" height="28" patternUnits="userSpaceOnUse">
                  <circle cx="1" cy="1" r="1" className="grid-dot" />
                </pattern>
                <marker id={`arrow-${markerId}`} viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="6.5" markerHeight="6.5" orient="auto-start-reverse">
                  <path d="M 0 1 L 9 5 L 0 9 z" className="edge-arrow" />
                </marker>
              </defs>
              <rect width={size.w} height={size.h} fill={`url(#grid-${markerId})`} className="graph-bg" />
              <g transform={`translate(${view.x},${view.y}) scale(${view.scale})`}>
                {laid.edges.map((e) => {
                  const a = nodeMap.get(e.source);
                  const b = nodeMap.get(e.target);
                  if (!a || !b) return null;
                  const dx = b.x - a.x;
                  const dy = b.y - a.y;
                  const len = Math.sqrt(dx * dx + dy * dy) || 1;
                  const ux = dx / len;
                  const uy = dy / len;
                  const exitRect = (x0: number, y0: number, dirx: number, diry: number) => {
                    const t = Math.min(86 / Math.max(Math.abs(dirx), 1e-6), 30 / Math.max(Math.abs(diry), 1e-6));
                    return { x: x0 + dirx * t, y: y0 + diry * t };
                  };
                  const self = e.source === e.target;
                  const startP = exitRect(a.x, a.y, ux, uy);
                  const endP = exitRect(b.x, b.y, -ux, -uy);
                  const sx = startP.x;
                  const sy = startP.y;
                  const tx = endP.x - (self ? 0 : ux * 8);
                  const ty = endP.y - (self ? 0 : uy * 8);
                  const mx = (a.x + b.x) / 2 - uy * (self ? 0 : 16);
                  const my = (a.y + b.y) / 2 + ux * (self ? 0 : 16);
                  const d = self
                    ? `M ${a.x - 20} ${a.y - 24} C ${a.x - 110} ${a.y - 120}, ${a.x + 110} ${a.y - 120}, ${a.x + 20} ${a.y - 24}`
                    : `M ${sx} ${sy} Q ${mx} ${my} ${tx} ${ty}`;
                  const lx = self ? a.x : 0.25 * sx + 0.5 * mx + 0.25 * tx;
                  const ly = self ? a.y - 106 : 0.25 * sy + 0.5 * my + 0.25 * ty;
                  const active = !highlight || (highlight.nodes.has(e.source) && highlight.nodes.has(e.target));
                  const isSel = e.id === selectedEdgeId;
                  const isUp = highlight && highlight.up.has(e.source) && highlight.nodes.has(e.target);
                  const isDown = highlight && highlight.down.has(e.target) && highlight.nodes.has(e.source);
                  return (
                    <g
                      key={e.id}
                      data-edge="1"
                      role="button"
                      tabIndex={0}
                      aria-label={`${e.source} → ${e.target} · ${e.label}`}
                      className={`graph-edge ${isSel ? 'selected' : ''} ${active ? '' : 'dim'} ${isUp ? 'edge-up' : ''} ${isDown ? 'edge-down' : ''}`}
                      onClick={(ev) => selectEdge(e, ev)}
                      onKeyDown={(ev) => {
                        if (ev.key === 'Enter' || ev.key === ' ') {
                          ev.preventDefault();
                          ev.stopPropagation();
                          selectEdge(e);
                        }
                      }}
                    >
                      <path d={d} className="edge-hit" fill="none" stroke="transparent" strokeWidth="14" />
                      <path d={d} className="edge-line" fill="none" markerEnd={`url(#arrow-${markerId})`} />
                      {laid.edges.length <= 26 && e.count > 1 && (
                        <text x={lx} y={ly} textAnchor="middle" className="edge-label">×{e.count}</text>
                      )}
                    </g>
                  );
                })}
                {laid.nodes.map((n) => {
                  const isSelected = n.id === selectedNodeId;
                  const role = highlight ? (isSelected ? 'cur' : highlight.up.has(n.id) ? 'up' : highlight.down.has(n.id) ? 'down' : 'dim') : '';
                  return (
                    <g
                      key={n.id}
                      data-node="1"
                      role="button"
                      tabIndex={0}
                      aria-label={`${n.label} · ${n.sub}`}
                      className={`graph-node role-${role} ${isSelected ? 'selected' : ''}`}
                      transform={`translate(${n.x},${n.y})`}
                      onClick={(ev) => {
                        ev.stopPropagation();
                        selectNode(n);
                      }}
                      onKeyDown={(ev) => {
                        if (ev.key === 'Enter' || ev.key === ' ') {
                          ev.preventDefault();
                          ev.stopPropagation();
                          selectNode(n);
                        }
                      }}
                    >
                      <rect x="-88" y="-32" width="176" height="64" rx="15" className="node-halo" />
                      <rect x="-82" y="-26" width="164" height="52" rx="11" className="node-body" />
                      <text y="-3" textAnchor="middle" className="node-title">
                        {shortNodeLabel(n.label)}
                      </text>
                      <text y="13" textAnchor="middle" className="node-sub">
                        {n.method ? `${n.method} · ` : ''}{n.count} {t(" 次")}</text>
                    </g>
                  );
                })}
              </g>
            </svg>

            {selectedEdge && edgeCardPos && (
              <div className="edge-card" style={{ left: edgeCardPos.left, top: edgeCardPos.top }}>
                <div className="edge-card-head">
                  <span>{t("字段映射")}</span>
                  <button className="icon-btn tiny" onClick={() => { setSelectedEdgeId(null); onInspect(null); }} aria-label={t("关闭映射卡片")}><IconClose size={13} /></button>
                </div>
                <div className="edge-card-map mono">
                  {selectedEdge.edges && selectedEdge.edges.length > 0
                    ? `${selectedEdge.edges[0].from_path} → ${selectedEdge.edges[0].to_location === 'body' ? '' : selectedEdge.edges[0].to_location + ':'}${selectedEdge.edges[0].to_path}`
                    : selectedEdge.mappings[0] || selectedEdge.label}
                </div>
                <div className="edge-card-meta">
                  <span className="mono">{selectedEdge.source}</span>
                  <span>→</span>
                  <span className="mono">{selectedEdge.target}</span>
                </div>
                {selectedEdge.edges?.[0] && (
                  <div className="edge-card-detail">
                    <span>{t("变换 ")}<b>{selectedEdge.edges[0].transform}</b></span>
                    <span>{t("置信度 ")}<b>{Math.round(selectedEdge.edges[0].confidence * 100)}%</b></span>
                    {selectedEdge.edges[0].sample_value && <span>{t("样本 ")}<code>{selectedEdge.edges[0].sample_value}</code></span>}
                  </div>
                )}
                {selectedEdge.mappings.length > 1 && <div className="edge-card-more">{t("共 ")}{selectedEdge.count} {t(" 条字段映射，详见右侧检查器")}</div>}
              </div>
            )}

            <div className="minimap" role="group" aria-label={t("缩略图")}>
              <svg
                width="190"
                height="116"
                viewBox={`0 0 ${laid.width} ${laid.height}`}
                preserveAspectRatio="xMidYMid meet"
                onClick={(ev) => {
                  const rect = ev.currentTarget.getBoundingClientRect();
                  const fx = (ev.clientX - rect.left) / rect.width;
                  const fy = (ev.clientY - rect.top) / rect.height;
                  const wx = fx * laid.width;
                  const wy = fy * laid.height;
                  setView((v) => ({ ...v, x: size.w / 2 - wx * v.scale, y: size.h / 2 - wy * v.scale }));
                }}
              >
                <rect x="0" y="0" width={laid.width} height={laid.height} className="mini-bg" />
                {laid.edges.map((e) => {
                  const a = nodeMap.get(e.source);
                  const b = nodeMap.get(e.target);
                  if (!a || !b) return null;
                  return <line key={e.id} x1={a.x} y1={a.y} x2={b.x} y2={b.y} className="mini-edge" />;
                })}
                {laid.nodes.map((n) => (
                  <rect key={n.id} x={n.x - 32} y={n.y - 10} width="64" height="20" rx="4" className={`mini-node ${n.id === selectedNodeId ? 'selected' : ''}`} />
                ))}
                <rect
                  x={(-view.x) / view.scale}
                  y={(-view.y) / view.scale}
                  width={size.w / view.scale}
                  height={size.h / view.scale}
                  className="mini-viewport"
                />
              </svg>
              <div className="minimap-label">{t("缩略图")}</div>
            </div>
          </>
        )}

        {hasCycles && mode === 'fsm' && (
          <div className="cycle-chips">
            {graph.cycles.slice(0, 4).map((cyc, i) => (
              <button key={i} className="cycle-chip" onClick={() => { const first = cyc[0]; if (first) { onSelectNodeId(first); onInspect({ kind: 'node', mode: 'fsm', title: first, subtitle: t("受保护环成员"), node: nodeMap.get(first) }); } }}>
                <Badge tone="warn">{t("受保护环 #")}{i + 1}</Badge>
                <span className="mono">{cyc.length} {t(" 步")}</span>
              </button>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

function shortNodeLabel(label: string): string {
  const clean = label
    .replace(/^https?:\/\/[^/]+/, '')
    .replace(/^\/api\/v\d+(?=\/)/, '')
    .replace(/^\/v\d+(?=\/)/, '');
  if (clean.length <= 22) return clean;
  return clean.slice(0, 21) + '…';
}
