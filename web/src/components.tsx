import { Component, useEffect, useId, useRef, useState, type CSSProperties, type ReactNode } from 'react';
import { IconAlert, IconCheck, IconClose, IconCopy, IconRefresh } from './icons';
import { copyText, methodTone, statusTone } from './util';
import { t } from './i18n';

export class ErrorBoundary extends Component<{ children: ReactNode; label?: string }, { error: Error | null }> {
  constructor(props: { children: ReactNode; label?: string }) {
    super(props);
    this.state = { error: null };
  }
  static getDerivedStateFromError(error: Error) {
    return { error };
  }
  componentDidCatch(error: Error) {
    // Surface the error in the local boundary only; never crash the whole Studio shell.
    console.error('WireTwin view error:', error);
  }
  render() {
    if (this.state.error) {
      return (
        <div className="error-panel" role="alert">
          <div className="error-icon">
            <IconAlert size={22} />
          </div>
          <div>
            <div className="error-title">{this.props.label || t("此视图")}{t("渲染出现异常")}</div>
            <div className="error-desc">{this.state.error.message || t("未知错误")}</div>
            <button className="btn" onClick={() => this.setState({ error: null })}>
              <IconRefresh size={14} /> {t(" 重试渲染")}</button>
          </div>
        </div>
      );
    }
    return this.props.children;
  }
}

export function Skeleton({ width, height, radius, className, style }: { width?: number | string; height?: number | string; radius?: number; className?: string; style?: CSSProperties }) {
  return <div className={`skeleton ${className || ''}`} style={{ width, height, borderRadius: radius, ...style }} />;
}

export function ViewSkeleton({ rows = 4 }: { rows?: number }) {
  return (
    <div className="view-skeleton" aria-label={t("加载中")}>
      <div className="skeleton-kpis">
        {Array.from({ length: 4 }).map((_, i) => (
          <Skeleton key={i} height={96} radius={14} />
        ))}
      </div>
      <div className="skeleton-panels">
        <Skeleton height={220} radius={14} />
        <Skeleton height={220} radius={14} />
      </div>
      {Array.from({ length: rows }).map((_, i) => (
        <Skeleton key={i} height={44} radius={10} />
      ))}
    </div>
  );
}

export function EmptyState({ icon, title, description, action }: { icon?: ReactNode; title: string; description?: string; action?: ReactNode }) {
  return (
    <div className="empty-state">
      {icon && <div className="empty-icon">{icon}</div>}
      <div className="empty-title">{title}</div>
      {description && <div className="empty-desc">{description}</div>}
      {action && <div className="empty-action">{action}</div>}
    </div>
  );
}

export function ErrorPanel({ title, message, onRetry }: { title?: string; message: string; onRetry?: () => void }) {
  return (
    <div className="error-panel" role="alert">
      <div className="error-icon">
        <IconAlert size={22} />
      </div>
      <div>
        <div className="error-title">{title || t("数据加载失败")}</div>
        <div className="error-desc">{message}</div>
        {onRetry && (
          <button className="btn" onClick={onRetry}>
            <IconRefresh size={14} /> {t(" 重试")}</button>
        )}
      </div>
    </div>
  );
}

export function Badge({ tone, children, title }: { tone?: string; children: ReactNode; title?: string }) {
  return (
    <span className={`badge ${tone ? `tone-${tone}` : ''}`} title={title}>
      {children}
    </span>
  );
}

export function MethodBadge({ method }: { method: string }) {
  return <span className={`method-badge method-${methodTone(method)}`}>{(method || '').toUpperCase()}</span>;
}

export function StatusBadge({ status, error }: { status: number; error?: string }) {
  return (
    <span className={`status-badge status-${statusTone(status)}`} title={error || undefined}>
      {status || 'ERR'}
    </span>
  );
}

const DONUT_COLORS = ['var(--accent)', 'var(--green)', 'var(--amber)', 'var(--purple)', 'var(--red)', 'var(--cyan)'];

export function Sparkline({ values, color = 'var(--accent)', height = 36, width = 120, fill = true }: { values: number[]; color?: string; height?: number; width?: number; fill?: boolean }) {
  const id = useId().replace(/:/g, '');
  const data = values.length > 0 ? values : [0, 0];
  const max = Math.max(...data, 1);
  const min = Math.min(...data, 0);
  const span = max - min || 1;
  const pts = data.map((v, i) => {
    const x = data.length === 1 ? width : (i / (data.length - 1)) * width;
    const y = height - 3 - ((v - min) / span) * (height - 6);
    return [x, y] as const;
  });
  const line = pts.map(([x, y]) => `${x.toFixed(1)},${y.toFixed(1)}`).join(' ');
  const area = `${pts[0][0].toFixed(1)},${height} ${line} ${pts[pts.length - 1][0].toFixed(1)},${height}`;
  return (
    <svg className="sparkline" width={width} height={height} viewBox={`0 0 ${width} ${height}`} preserveAspectRatio="none" aria-hidden="true">
      <defs>
        <linearGradient id={`sp-${id}`} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stopColor={color} stopOpacity="0.32" />
          <stop offset="100%" stopColor={color} stopOpacity="0" />
        </linearGradient>
      </defs>
      {fill && <polygon points={area} fill={`url(#sp-${id})`} />}
      <polyline points={line} fill="none" stroke={color} strokeWidth="1.8" strokeLinejoin="round" strokeLinecap="round" />
      {pts.length > 0 && <circle cx={pts[pts.length - 1][0]} cy={pts[pts.length - 1][1]} r="2.4" fill={color} />}
    </svg>
  );
}

export function Donut({ data, size = 150, thickness = 20, centerLabel, centerValue }: { data: { name: string; value: number }[]; size?: number; thickness?: number; centerLabel?: string; centerValue?: string }) {
  const total = data.reduce((a, d) => a + d.value, 0);
  const r = (size - thickness) / 2;
  const c = 2 * Math.PI * r;
  let offset = 0;
  const segs = data.map((d, i) => {
    const frac = total > 0 ? d.value / total : 0;
    const seg = { ...d, frac, dash: frac * c, offset, color: DONUT_COLORS[i % DONUT_COLORS.length] };
    offset += frac * c;
    return seg;
  });
  return (
    <div className="donut-wrap" style={{ width: size, height: size }}>
      <svg width={size} height={size} viewBox={`0 0 ${size} ${size}`} role="img" aria-label={t("协议占比")}>
        <circle cx={size / 2} cy={size / 2} r={r} fill="none" stroke="var(--track)" strokeWidth={thickness} />
        {segs.map((s, i) =>
          s.frac > 0 ? (
            <circle
              key={i}
              cx={size / 2}
              cy={size / 2}
              r={r}
              fill="none"
              stroke={s.color}
              strokeWidth={thickness}
              strokeDasharray={`${s.dash} ${c - s.dash}`}
              strokeDashoffset={-s.offset}
              transform={`rotate(-90 ${size / 2} ${size / 2})`}
              strokeLinecap="butt"
            />
          ) : null,
        )}
      </svg>
      <div className="donut-center">
        <div className="donut-value">{centerValue ?? total}</div>
        <div className="donut-label">{centerLabel || t("总计")}</div>
      </div>
    </div>
  );
}

const FOCUSABLE_SELECTOR = 'a[href], button:not([disabled]), textarea:not([disabled]), input:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])';

function visibleFocusables(root: HTMLElement): HTMLElement[] {
  return Array.from(root.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR)).filter((el) => el.getClientRects().length > 0);
}

export function Modal({ title, subtitle, onClose, children, wide }: { title: string; subtitle?: string; onClose: () => void; children: ReactNode; wide?: boolean }) {
  const ref = useRef<HTMLDivElement>(null);
  const onCloseRef = useRef(onClose);
  onCloseRef.current = onClose;
  useEffect(() => {
    const node = ref.current;
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    const focusFirst = () => {
      if (!node) return;
      const items = visibleFocusables(node);
      (items[0] || node).focus();
    };
    focusFirst();
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        onCloseRef.current();
        return;
      }
      if (e.key !== 'Tab' || !node) return;
      const items = visibleFocusables(node);
      if (items.length === 0) {
        e.preventDefault();
        node.focus();
        return;
      }
      const first = items[0];
      const last = items[items.length - 1];
      const active = document.activeElement;
      if (e.shiftKey) {
        if (active === first || !node.contains(active)) {
          e.preventDefault();
          last.focus();
        }
      } else if (active === last || !node.contains(active)) {
        e.preventDefault();
        first.focus();
      }
    };
    document.addEventListener('keydown', onKey, true);
    return () => {
      document.removeEventListener('keydown', onKey, true);
      if (previous && document.contains(previous)) previous.focus();
    };
  }, []);
  return (
    <div className="modal-backdrop" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div className={`modal ${wide ? 'modal-wide' : ''}`} role="dialog" aria-modal="true" aria-label={title} ref={ref} tabIndex={-1}>
        <div className="modal-head">
          <div>
            <div className="modal-title">{title}</div>
            {subtitle && <div className="modal-sub">{subtitle}</div>}
          </div>
          <button className="icon-btn" onClick={onClose} aria-label={t("关闭")}>
            <IconClose size={18} />
          </button>
        </div>
        <div className="modal-body">{children}</div>
      </div>
    </div>
  );
}

export function CopyButton({ text, label, className }: { text: string; label?: string; className?: string }) {
  const [ok, setOk] = useState(false);
  const timerRef = useRef<number | null>(null);
  useEffect(() => () => {
    if (timerRef.current) window.clearTimeout(timerRef.current);
  }, []);
  return (
    <button
      className={className || 'btn btn-ghost'}
      onClick={async (e) => {
        e.stopPropagation();
        const done = await copyText(text);
        if (done) {
          setOk(true);
          if (timerRef.current) window.clearTimeout(timerRef.current);
          timerRef.current = window.setTimeout(() => setOk(false), 1400);
        }
      }}
      title={t("复制到剪贴板")}
    >
      {ok ? <IconCheck size={14} /> : <IconCopy size={14} />}
      {label && <span>{ok ? t("已复制") : label}</span>}
    </button>
  );
}

const JSON_TOKEN = /("(?:\\.|[^"\\])*")(\s*:)?|(-?\b\d+(?:\.\d+)?(?:[eE][+-]?\d+)?\b)|\b(true|false)\b|\b(null)\b/g;

export function JsonCode({ text, className }: { text: string; className?: string }) {
  const lines = text.split('\n');
  return (
    <pre className={`json-code ${className || ''}`}>
      {lines.map((line, li) => {
        const parts: ReactNode[] = [];
        let last = 0;
        let m: RegExpExecArray | null;
        JSON_TOKEN.lastIndex = 0;
        while ((m = JSON_TOKEN.exec(line)) !== null) {
          if (m.index > last) parts.push(line.slice(last, m.index));
          if (m[1] !== undefined) {
            if (m[2]) {
              parts.push(
                <span key={`${li}-${m.index}`} className="jt-key">
                  {m[1]}
                </span>,
              );
              parts.push(m[2]);
            } else {
              parts.push(
                <span key={`${li}-${m.index}`} className="jt-str">
                  {m[1]}
                </span>,
              );
            }
          } else if (m[3] !== undefined) {
            parts.push(
              <span key={`${li}-${m.index}`} className="jt-num">
                {m[3]}
              </span>,
            );
          } else if (m[4] !== undefined) {
            parts.push(
              <span key={`${li}-${m.index}`} className="jt-bool">
                {m[4]}
              </span>,
            );
          } else if (m[5] !== undefined) {
            parts.push(
              <span key={`${li}-${m.index}`} className="jt-null">
                {m[5]}
              </span>,
            );
          }
          last = m.index + m[0].length;
        }
        if (last < line.length) parts.push(line.slice(last));
        return (
          <div key={li} className="json-line">
            <span className="json-ln">{li + 1}</span>
            <span className="json-text">{parts.length ? parts : ' '}</span>
          </div>
        );
      })}
    </pre>
  );
}
