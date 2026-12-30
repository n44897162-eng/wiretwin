import type { ReactNode } from 'react';
import { isObject } from './util';
import { t } from './i18n';

export function pathHasChange(path: string, changed: Set<string>): boolean {
  for (const cp of changed) {
    if (cp === path) return true;
    if (cp.startsWith(path + '.') || cp.startsWith(path + '[')) return true;
    if (path === '$' && cp.startsWith('$')) return true;
  }
  return false;
}

function valueClass(v: unknown): string {
  if (v === null) return 'null';
  if (typeof v === 'string') return 'str';
  if (typeof v === 'number') return 'num';
  if (typeof v === 'boolean') return 'bool';
  return 'other';
}

function leafText(v: unknown): string {
  if (v === undefined) return t("（缺失）");
  if (typeof v === 'string') {
    const s = JSON.stringify(v);
    return s.length > 520 ? s.slice(0, 517) + '…"' : s;
  }
  if (v === null) return 'null';
  if (typeof v === 'number' || typeof v === 'boolean') return String(v);
  try {
    return JSON.stringify(v);
  } catch {
    return String(v);
  }
}

function TreeChildren({ value, path, changed, side }: { value: unknown; path: string; changed: Set<string>; side: 'a' | 'b' }) {
  if (Array.isArray(value)) {
    return (
      <>
        {value.map((item, i) => {
          let childPath = `${path}[${i}]`;
          let label = `[${i}]`;
          if (isObject(item) && (typeof item.id === 'string' || typeof item.id === 'number')) {
            childPath = `${path}[id=${String(item.id)}]`;
            label = `[id=${String(item.id)}]`;
          }
          return <TreeNode key={childPath + i} label={label} value={item} path={childPath} changed={changed} side={side} />;
        })}
      </>
    );
  }
  if (isObject(value)) {
    return (
      <>
        {Object.entries(value).map(([k, v]) => (
          <TreeNode key={k} label={JSON.stringify(k)} value={v} path={`${path}.${k}`} changed={changed} side={side} />
        ))}
      </>
    );
  }
  return <div className="jt-line muted">{t("（空）")}</div>;
}

function TreeNode({ label, value, path, changed, side }: { label: string; value: unknown; path: string; changed: Set<string>; side: 'a' | 'b' }) {
  const isBranch = (isObject(value) && Object.keys(value).length > 0) || (Array.isArray(value) && value.length > 0);
  if (!isBranch) {
    const isChanged = changed.has(path);
    return (
      <div className={`jt-leaf ${isChanged ? 'jt-changed' : ''} side-${side}`} data-path={path}>
        <span className="jt-key">{label}</span>
        <span className="jt-punct">: </span>
        <span className={`jt-val jt-${valueClass(value)}`}>{leafText(value)}</span>
        {isChanged && <span className="jt-delta" title={t("该字段存在语义差异")}>Δ</span>}
      </div>
    );
  }
  const open = Array.isArray(value) ? '[' : '{';
  const close = Array.isArray(value) ? ']' : '}';
  const count = Array.isArray(value) ? value.length : Object.keys(value as Record<string, unknown>).length;
  const contains = pathHasChange(path, changed);
  if (!contains) {
    return (
      <details className="jt-collapsed">
        <summary>
          <span className="jt-key">{label}</span>
          <span className="jt-punct">: {open}…{close}</span>
          <span className="jt-count">{count} {t(" 项 · 未变更")}</span>
        </summary>
        <div className="jt-children">
          <TreeChildren value={value} path={path} changed={changed} side={side} />
        </div>
      </details>
    );
  }
  return (
    <div className="jt-branch">
      <div className="jt-line">
        <span className="jt-key">{label}</span>
        <span className="jt-punct">: {open}</span>
      </div>
      <div className="jt-children">
        <TreeChildren value={value} path={path} changed={changed} side={side} />
      </div>
      <div className="jt-line jt-close">{close}</div>
    </div>
  );
}

export function JsonCompareTree({ value, changed, side, rootLabel = '$' }: { value: unknown; changed: Set<string>; side: 'a' | 'b'; rootLabel?: string }): ReactNode {
  if (value === undefined) {
    return <div className="jt-missing">{t("（无响应体或该侧缺失）")}</div>;
  }
  const isBranch = (isObject(value) && Object.keys(value).length > 0) || (Array.isArray(value) && value.length > 0);
  if (!isBranch) {
    return (
      <div className={`jt-root side-${side}`}>
        <div className="jt-leaf jt-changed">
          <span className="jt-key">{rootLabel}</span>
          <span className="jt-punct">: </span>
          <span className={`jt-val jt-${valueClass(value)}`}>{leafText(value)}</span>
        </div>
      </div>
    );
  }
  const open = Array.isArray(value) ? '[' : '{';
  const close = Array.isArray(value) ? ']' : '}';
  return (
    <div className={`jt-root side-${side}`}>
      <div className="jt-line jt-root-open">{rootLabel} {open}</div>
      <div className="jt-children">
        <TreeChildren value={value} path="$" changed={changed} side={side} />
      </div>
      <div className="jt-line jt-close">{close}</div>
    </div>
  );
}
