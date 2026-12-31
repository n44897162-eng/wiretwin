import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { IconCommand, IconSearch } from './icons';
import { t } from './i18n';

export interface PaletteItem {
  id: string;
  section: string;
  label: string;
  hint?: string;
  icon?: ReactNode;
  run: () => void;
}

export function CommandPalette({ items, onClose }: { items: PaletteItem[]; onClose: () => void }) {
  const [q, setQ] = useState('');
  const [idx, setIdx] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);
  const listRef = useRef<HTMLDivElement>(null);
  const paletteRef = useRef<HTMLDivElement>(null);

  const filtered = useMemo(() => {
    const needle = q.trim().toLowerCase();
    if (!needle) return items;
    return items.filter((it) => `${it.section} ${it.label} ${it.hint || ''}`.toLowerCase().includes(needle));
  }, [items, q]);

  useEffect(() => {
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    inputRef.current?.focus();
    return () => {
      if (previous && document.contains(previous)) previous.focus();
    };
  }, []);
  useEffect(() => {
    setIdx(0);
  }, [q]);
  useEffect(() => {
    setIdx((i) => (filtered.length === 0 ? 0 : Math.min(i, filtered.length - 1)));
  }, [filtered]);
  useEffect(() => {
    const el = listRef.current?.querySelector('.palette-item.active');
    if (el) el.scrollIntoView({ block: 'nearest' });
  }, [idx]);

  const sections = useMemo(() => {
    const map = new Map<string, { item: PaletteItem; index: number }[]>();
    filtered.forEach((it, index) => {
      if (!map.has(it.section)) map.set(it.section, []);
      map.get(it.section)!.push({ item: it, index });
    });
    return Array.from(map.entries());
  }, [filtered]);

  const onKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation();
      onClose();
    } else if (e.key === 'ArrowDown') {
      e.preventDefault();
      setIdx((i) => (filtered.length === 0 ? 0 : Math.min(filtered.length - 1, i + 1)));
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setIdx((i) => (filtered.length === 0 ? 0 : Math.max(0, i - 1)));
    } else if (e.key === 'Enter') {
      e.preventDefault();
      const it = filtered[idx];
      if (it) {
        onClose();
        it.run();
      }
    } else if (e.key === 'Tab') {
      const root = paletteRef.current;
      if (!root) return;
      const items = Array.from(root.querySelectorAll<HTMLElement>('input, button:not([disabled]), [tabindex]:not([tabindex="-1"])')).filter((el) => el.getClientRects().length > 0);
      if (items.length === 0) return;
      const first = items[0];
      const last = items[items.length - 1];
      const active = document.activeElement;
      if (e.shiftKey && (active === first || !root.contains(active))) {
        e.preventDefault();
        last.focus();
      } else if (!e.shiftKey && (active === last || !root.contains(active))) {
        e.preventDefault();
        first.focus();
      }
    }
  };

  return (
    <div className="palette-backdrop" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div className="palette" role="dialog" aria-modal="true" aria-label={t("命令面板")} onKeyDown={onKeyDown} ref={paletteRef} tabIndex={-1}>
        <div className="palette-input-row">
          <IconSearch size={18} />
          <input ref={inputRef} value={q} onChange={(e) => setQ(e.target.value)} placeholder={t("跳转端点、切换视图、切换主题或执行导出…")} aria-label={t("命令面板搜索")} />
          <span className="kbd-hint"><kbd>Esc</kbd> {t(" 关闭")}</span>
        </div>
        <div className="palette-list" ref={listRef}>
          {filtered.length === 0 ? (
            <div className="palette-empty">{t("没有匹配的命令或端点。")}</div>
          ) : (
            sections.map(([section, entries]) => (
              <div key={section} className="palette-section">
                <div className="palette-section-title">{section}</div>
                {entries.map(({ item, index }) => (
                  <button
                    key={item.id}
                    className={`palette-item ${index === idx ? 'active' : ''}`}
                    onMouseEnter={() => setIdx(index)}
                    onClick={() => { onClose(); item.run(); }}
                  >
                    <span className="palette-icon">{item.icon || <IconCommand size={15} />}</span>
                    <span className="palette-label">{item.label}</span>
                    {item.hint && <span className="palette-hint">{item.hint}</span>}
                  </button>
                ))}
              </div>
            ))
          )}
        </div>
        <div className="palette-foot">
          <span><kbd>↑</kbd><kbd>↓</kbd> {t(" 选择")}</span>
          <span><kbd>Enter</kbd> {t(" 执行")}</span>
          <span><kbd>Ctrl/⌘</kbd>+<kbd>K</kbd> {t(" 随时呼出")}</span>
        </div>
      </div>
    </div>
  );
}
