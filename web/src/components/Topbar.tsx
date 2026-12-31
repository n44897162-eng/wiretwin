import type { SessionInfo, Theme, ViewKey } from '../types';
import { Badge } from '../components';
import {
  IconExport, IconMenu, IconMoon, IconPanelLeft, IconPanelRight, IconSearch, IconSun, IconTerminal,
} from '../icons';
import { t } from '../i18n';

interface Props {
  sessionInfo: SessionInfo | null;
  health: number;
  view: ViewKey;
  currentView: { key: ViewKey; label: string; icon: (p: { size?: number }) => JSX.Element };
  theme: Theme;
  onToggleTheme: () => void;
  onOpenSessions: () => void;
  onOpenExport: () => void;
  onOpenPalette: () => void;
  onToggleMobileMenu: () => void;
  onToggleLeft: () => void;
  onToggleRight: () => void;
  onToggleDock: () => void;
  isNarrow: boolean;
  mobileSidebarOpen: boolean;
  leftOpen: boolean;
  rightOpen: boolean;
  dockOpen: boolean;
}

export function Topbar({
  sessionInfo, health, view, currentView, theme, onToggleTheme, onOpenSessions, onOpenExport, onOpenPalette,
  onToggleMobileMenu, onToggleLeft, onToggleRight, onToggleDock, isNarrow, mobileSidebarOpen, leftOpen, rightOpen, dockOpen,
}: Props) {
  const ViewIcon = currentView.icon;
  return (
    <header className="topbar">
      <button className="icon-btn mobile-menu-btn" onClick={onToggleMobileMenu} aria-label={t("打开资源树")} aria-expanded={mobileSidebarOpen}><IconMenu size={18} /></button>
      <div className="brand-crumb">
        <span className="brand-name">WireTwin</span>
        <span className="crumb-sep">/</span>
        <button className="session-crumb session-switch-btn" onClick={onOpenSessions} title={t("切换会话 / 录制 / Mock")}>{sessionInfo?.session.name || 'Studio'}</button>
        {sessionInfo && <Badge tone="info">{sessionInfo.session.source}</Badge>}
        <Badge tone={health >= 80 ? 'ok' : health >= 50 ? 'warn' : 'bad'}>{t("健康 ")}{health}</Badge>
      </div>
      <div className="topbar-view-title"><ViewIcon size={15} /> {currentView.label}</div>
      <div className="topbar-actions">
        <button className="search-trigger" onClick={onOpenPalette} title={t("搜索端点 / 命令 (Ctrl/⌘+K)")}>
          <IconSearch size={14} />
          <span>{t("搜索 / 命令")}</span>
          <kbd>⌘K</kbd>
        </button>
        <button className="icon-btn" onClick={onOpenExport} title={t("导出契约")} aria-label={t("导出契约")}><IconExport size={17} /></button>
        <button className="icon-btn" onClick={onToggleTheme} title={t("切换主题")} aria-label={t("切换主题")}>{theme === 'dark' ? <IconSun size={17} /> : <IconMoon size={17} />}</button>
        <button className={`icon-btn ${(isNarrow ? mobileSidebarOpen : leftOpen) ? 'active' : ''}`} onClick={onToggleLeft} title={t("切换左侧资源树")} aria-label={t("切换左侧资源树")} aria-pressed={isNarrow ? mobileSidebarOpen : leftOpen}><IconPanelLeft size={17} /></button>
        <button className={`icon-btn ${rightOpen ? 'active' : ''}`} onClick={onToggleRight} title={t("切换右侧检查器")} aria-label={t("切换右侧检查器")} aria-pressed={rightOpen}><IconPanelRight size={17} /></button>
        <button className={`icon-btn ${dockOpen ? 'active' : ''}`} onClick={onToggleDock} title={t("切换底部 Dock")} aria-label={t("切换底部 Dock")} aria-pressed={dockOpen}><IconTerminal size={17} /></button>
      </div>
      <span className="sr-only">{view}</span>
    </header>
  );
}
