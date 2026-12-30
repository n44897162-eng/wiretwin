import type { ReactNode, SVGProps } from 'react';

type IconProps = SVGProps<SVGSVGElement> & { size?: number };

function base({ size = 18, children, ...rest }: IconProps & { children: ReactNode }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.7"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      {...rest}
    >
      {children}
    </svg>
  );
}

export const IconLogo = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <path d="M4 5h4l3 7-3 7H4" />
        <path d="M20 5h-4l-3 7 3 7h4" />
        <path d="M9 12h6" />
      </>
    ),
  });

export const IconOverview = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <rect x="3" y="3" width="7" height="9" rx="1.5" />
        <rect x="14" y="3" width="7" height="5" rx="1.5" />
        <rect x="14" y="12" width="7" height="9" rx="1.5" />
        <rect x="3" y="16" width="7" height="5" rx="1.5" />
      </>
    ),
  });

export const IconEndpoints = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <path d="M4 6h16M4 12h16M4 18h10" />
        <circle cx="18" cy="18" r="2" />
      </>
    ),
  });

export const IconGraph = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <circle cx="5" cy="6" r="2.2" />
        <circle cx="19" cy="6" r="2.2" />
        <circle cx="12" cy="18" r="2.2" />
        <path d="M7 7.5l3.4 8M17 7.5l-3.4 8M7.2 6h9.6" />
      </>
    ),
  });

export const IconTraffic = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <path d="M3 6h10M3 12h16M3 18h7" />
        <path d="M17 15l3 3-3 3" />
      </>
    ),
  });

export const IconDiff = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <path d="M8 4H5a1 1 0 0 0-1 1v14a1 1 0 0 0 1 1h3" />
        <path d="M16 4h3a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1h-3" />
        <path d="M12 3v18" />
        <path d="M7 9h2M15 9h2M7 15h2M15 15h2" />
      </>
    ),
  });

export const IconChaos = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <path d="M13 2L4 14h7l-1 8 9-12h-7l1-8z" />
      </>
    ),
  });

export const IconSun = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <circle cx="12" cy="12" r="4" />
        <path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
      </>
    ),
  });

export const IconMoon = (p: IconProps) =>
  base({
    ...p,
    children: <path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z" />,
  });

export const IconSearch = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <circle cx="11" cy="11" r="7" />
        <path d="M20 20l-4-4" />
      </>
    ),
  });

export const IconCommand = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <path d="M9 6V5a3 3 0 1 0-3 3h12a3 3 0 1 0-3-3v14a3 3 0 1 0 3-3H6a3 3 0 1 0 3 3V6z" />
      </>
    ),
  });

export const IconChevron = (p: IconProps) =>
  base({
    ...p,
    children: <path d="M9 6l6 6-6 6" />,
  });

export const IconClose = (p: IconProps) =>
  base({
    ...p,
    children: <path d="M6 6l12 12M18 6L6 18" />,
  });

export const IconPlay = (p: IconProps) =>
  base({
    ...p,
    children: <path d="M7 4l12 8-12 8V4z" fill="currentColor" stroke="none" />,
  });

export const IconPause = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <rect x="6" y="4" width="4" height="16" rx="1" fill="currentColor" stroke="none" />
        <rect x="14" y="4" width="4" height="16" rx="1" fill="currentColor" stroke="none" />
      </>
    ),
  });

export const IconStepBack = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <path d="M18 5v14l-9-7 9-7z" fill="currentColor" stroke="none" />
        <path d="M6 5v14" />
      </>
    ),
  });

export const IconStepForward = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <path d="M6 5v14l9-7-9-7z" fill="currentColor" stroke="none" />
        <path d="M18 5v14" />
      </>
    ),
  });

export const IconDownload = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <path d="M12 3v12M7 10l5 5 5-5" />
        <path d="M4 19h16" />
      </>
    ),
  });

export const IconCopy = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <rect x="8" y="8" width="12" height="12" rx="2" />
        <path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2" />
      </>
    ),
  });

export const IconLock = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <rect x="5" y="11" width="14" height="9" rx="2" />
        <path d="M8 11V8a4 4 0 0 1 8 0v3" />
      </>
    ),
  });

export const IconUnlock = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <rect x="5" y="11" width="14" height="9" rx="2" />
        <path d="M8 11V8a4 4 0 0 1 7.5-2" />
      </>
    ),
  });

export const IconRefresh = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <path d="M20 11a8 8 0 0 0-14.9-3M4 5v4h4" />
        <path d="M4 13a8 8 0 0 0 14.9 3M20 19v-4h-4" />
      </>
    ),
  });

export const IconMenu = (p: IconProps) =>
  base({
    ...p,
    children: <path d="M4 6h16M4 12h16M4 18h16" />,
  });

export const IconPanelRight = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <rect x="3" y="4" width="18" height="16" rx="2" />
        <path d="M15 4v16" />
      </>
    ),
  });

export const IconPanelLeft = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <rect x="3" y="4" width="18" height="16" rx="2" />
        <path d="M9 4v16" />
      </>
    ),
  });

export const IconTerminal = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <rect x="3" y="4" width="18" height="16" rx="2" />
        <path d="M7 9l3 3-3 3M13 15h4" />
      </>
    ),
  });

export const IconAlert = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <path d="M12 3l9.5 17h-19L12 3z" />
        <path d="M12 9v5M12 17.5v.2" />
      </>
    ),
  });

export const IconCheck = (p: IconProps) =>
  base({
    ...p,
    children: <path d="M5 12l4.5 4.5L19 7" />,
  });

export const IconActivity = (p: IconProps) =>
  base({
    ...p,
    children: <path d="M3 12h4l2.5-7 4 14 2.5-7h5" />,
  });

export const IconLayers = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <path d="M12 3l9 5-9 5-9-5 9-5z" />
        <path d="M3 12l9 5 9-5" />
        <path d="M3 16l9 5 9-5" />
      </>
    ),
  });

export const IconExport = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <path d="M12 15V3M7 8l5-5 5 5" />
        <path d="M4 15v4a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-4" />
      </>
    ),
  });

export const IconFilter = (p: IconProps) =>
  base({
    ...p,
    children: <path d="M3 5h18l-7 8v6l-4 2v-8L3 5z" />,
  });

export const IconExternal = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <path d="M14 4h6v6M20 4l-9 9" />
        <path d="M19 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1h5" />
      </>
    ),
  });

export const IconHelp = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <circle cx="12" cy="12" r="9" />
        <path d="M9.4 9.2a2.7 2.7 0 1 1 4.4 2c-.9.7-1.8 1.3-1.8 2.3" />
        <path d="M12 17.4v.2" />
      </>
    ),
  });

export const IconLanguage = (p: IconProps) =>
  base({
    ...p,
    children: (
      <>
        <circle cx="12" cy="12" r="9" />
        <path d="M3 12h18" />
        <path d="M12 3c2.4 2.6 3.7 5.6 3.7 9s-1.3 6.4-3.7 9c-2.4-2.6-3.7-5.6-3.7-9S9.6 5.6 12 3z" />
      </>
    ),
  });
