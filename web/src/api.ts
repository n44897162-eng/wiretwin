import { t } from './i18n';

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
    this.name = 'ApiError';
  }
}

export function authToken(): string {
  try {
    const url = new URL(window.location.href);
    const q = url.searchParams.get('token');
    if (q) {
      try {
        localStorage.setItem('wt.token', q);
      } catch {
        /* ignore storage failures */
      }
      try {
        url.searchParams.delete('token');
        window.history.replaceState(null, '', `${url.pathname}${url.search}${url.hash}`);
      } catch {
        /* ignore history failures */
      }
      return q;
    }
  } catch {
    /* ignore URL failures */
  }
  try {
    return localStorage.getItem('wt.token') || '';
  } catch {
    return '';
  }
}

export function authHeaders(extra?: HeadersInit): Record<string, string> {
  const out: Record<string, string> = {};
  if (extra && !(extra instanceof Headers) && !Array.isArray(extra)) Object.assign(out, extra as Record<string, string>);
  const token = authToken();
  if (token) out['X-WireTwin-Token'] = token;
  return out;
}

async function readErrorMessage(res: Response): Promise<string> {
  let text = '';
  try {
    text = await res.text();
  } catch {
    /* ignore */
  }
  if (text) {
    try {
      const data = JSON.parse(text) as { error?: unknown; message?: unknown };
      if (data && typeof data.error === 'string' && data.error) return data.error;
      if (data && typeof data.message === 'string' && data.message) return data.message;
    } catch {
      /* non-JSON error body */
    }
    return text.slice(0, 300);
  }
  return `${res.status} ${res.statusText}`;
}

export async function apiDownload(path: string, body?: unknown, filename?: string): Promise<void> {
  const res = await fetch(path, {
    method: body === undefined ? 'GET' : 'POST',
    headers: { 'Content-Type': 'application/json', ...authHeaders() },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) {
    throw new ApiError(res.status, await readErrorMessage(res));
  }
  const blob = await res.blob();
  let name = filename || 'download.bin';
  const cd = res.headers.get('Content-Disposition') || '';
  const m = /filename="?([^";]+)"?/i.exec(cd);
  if (m) name = m[1];
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = name;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 2000);
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response;
  try {
    res = await fetch(path, {
      ...init,
      headers: { 'Content-Type': 'application/json', ...authHeaders(init?.headers || {}) },
    });
  } catch (err) {
    throw new ApiError(0, t("无法连接到 WireTwin Studio 后端：{0}", [err instanceof Error ? err.message : String(err)]));
  }
  if (!res.ok) {
    throw new ApiError(res.status, await readErrorMessage(res));
  }
  return (await res.json()) as T;
}

export function apiGet<T>(path: string): Promise<T> {
  return request<T>(path);
}

export function apiPost<T>(path: string, body?: unknown): Promise<T> {
  return request<T>(path, { method: 'POST', body: body === undefined ? undefined : JSON.stringify(body) });
}

export function apiPut<T>(path: string, body: unknown): Promise<T> {
  return request<T>(path, { method: 'PUT', body: JSON.stringify(body) });
}

export function apiPutText<T>(path: string, body: string): Promise<T> {
  return request<T>(path, { method: 'PUT', body, headers: { 'Content-Type': 'application/yaml' } });
}

export async function apiUpload<T>(path: string, form: FormData): Promise<T> {
  let res: Response;
  try {
    res = await fetch(path, { method: 'POST', body: form, headers: authHeaders() });
  } catch (err) {
    throw new ApiError(0, t("上传失败：{0}", [err instanceof Error ? err.message : String(err)]));
  }
  if (!res.ok) {
    throw new ApiError(res.status, await readErrorMessage(res));
  }
  return (await res.json()) as T;
}
