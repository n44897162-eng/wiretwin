import type { ChaosConfig, DiffFinding, FrameDetail } from './types';
import { getLocale } from './i18n';

export function fmtMs(v: number | undefined | null): string {
  if (v === undefined || v === null || Number.isNaN(v)) return '—';
  const n = Number(v);
  if (n === 0) return '0 ms';
  if (Math.abs(n) < 1) return `${n.toFixed(2)} ms`;
  if (Math.abs(n) < 100) return `${n.toFixed(1)} ms`;
  return `${Math.round(n)} ms`;
}

export function fmtNumber(v: number | undefined | null): string {
  if (v === undefined || v === null || Number.isNaN(v)) return '—';
  return Number(v).toLocaleString(getLocale());
}

export function fmtBytes(n: number | undefined | null): string {
  if (n === undefined || n === null || Number.isNaN(n)) return '—';
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${(n / 1024 / 1024).toFixed(2)} MB`;
}

export function fmtClock(epochMs: number | undefined | null): string {
  if (!epochMs) return '—';
  const d = new Date(epochMs);
  if (Number.isNaN(d.getTime())) return '—';
  return d.toLocaleTimeString(getLocale(), { hour12: false, hour: '2-digit', minute: '2-digit', second: '2-digit' });
}

export function fmtDateTime(epochMs: number | undefined | null): string {
  if (!epochMs) return '—';
  const d = new Date(epochMs);
  if (Number.isNaN(d.getTime())) return '—';
  return d.toLocaleString(getLocale(), { hour12: false, month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit' });
}

export function shortId(id: string, n = 10): string {
  if (!id) return '—';
  return id.length > n ? `${id.slice(0, n)}…` : id;
}

export function statusTone(status: number): string {
  if (status >= 200 && status < 300) return 'ok';
  if (status >= 300 && status < 400) return 'info';
  if (status >= 400 && status < 500) return 'warn';
  if (status >= 500) return 'bad';
  if (status === 101) return 'info';
  return 'muted';
}

export function methodTone(method: string): string {
  switch ((method || '').toUpperCase()) {
    case 'GET':
      return 'get';
    case 'POST':
      return 'post';
    case 'PUT':
    case 'PATCH':
      return 'put';
    case 'DELETE':
      return 'del';
    case 'WS':
    case 'UPGRADE':
      return 'ws';
    default:
      return 'muted';
  }
}

export function protocolTone(proto: string): string {
  switch ((proto || '').toLowerCase()) {
    case 'sse':
      return 'sse';
    case 'ws':
      return 'ws';
    case 'grpc':
      return 'grpc';
    case 'graphql':
      return 'gql';
    default:
      return 'http';
  }
}

export function badgeTone(f: Pick<DiffFinding, 'badge' | 'category' | 'latency' | 'breaking' | 'noise_classified'>): string {
  const b = (f.badge || '').toUpperCase();
  const c = (f.category || '').toLowerCase();
  if (b.includes('NOISE') || f.noise_classified) return 'noise';
  if (f.latency || c.startsWith('latency') || c.startsWith('ttft')) return 'latency';
  if (c.includes('encoding') || b.includes('UTF-8')) return 'encoding';
  if (c.includes('type_drift') || b.includes('TYPE DRIFT')) return 'drift';
  if (c.includes('schema') || b.includes('SCHEMA')) return 'break';
  if (c.includes('status') || b.includes('STATUS')) return 'status';
  if (c.includes('header') || b.includes('HEADER')) return 'header';
  if (c.includes('value') || b.includes('VALUE')) return 'value';
  if (f.breaking) return 'break';
  return 'info';
}

export function prettyValue(v: unknown): string {
  if (v === undefined) return '—';
  if (v === null) return 'null';
  if (typeof v === 'string') return v;
  try {
    return JSON.stringify(v, null, 2);
  } catch {
    return String(v);
  }
}

export function compactValue(v: unknown, max = 90): string {
  if (v === undefined) return '—';
  if (v === null) return 'null';
  if (typeof v === 'string') return v.length > max ? `${v.slice(0, max)}…` : v;
  try {
    const s = JSON.stringify(v);
    return s.length > max ? `${s.slice(0, max)}…` : s;
  } catch {
    return String(v);
  }
}

export function isObject(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null && !Array.isArray(v);
}

export async function copyText(text: string): Promise<boolean> {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text);
      return true;
    }
  } catch {
    /* fall through */
  }
  try {
    const ta = document.createElement('textarea');
    ta.value = text;
    ta.style.position = 'fixed';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.select();
    const ok = document.execCommand('copy');
    document.body.removeChild(ta);
    return ok;
  } catch {
    return false;
  }
}

export function downloadText(filename: string, content: string, type = 'text/plain;charset=utf-8') {
  const blob = new Blob([content], { type });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

export function serializeChaosYAML(c: ChaosConfig): string {
  const lines = [
    `enabled: ${c.enabled ? 'true' : 'false'}`,
    `seed: ${c.seed}`,
    `status_rate: ${trimNum(c.status_rate)}`,
    'status_codes:',
    ...(c.status_codes.length ? c.status_codes.map((n) => `  - ${n}`) : ['  - 503']),
    `utf8_split_rate: ${trimNum(c.utf8_split_rate)}`,
    `jitter_ms: ${trimNum(c.jitter_ms)}`,
    `long_tail_rate: ${trimNum(c.long_tail_rate)}`,
    `long_tail_ms: ${trimNum(c.long_tail_ms)}`,
    `tcp_cut_rate: ${trimNum(c.tcp_cut_rate)}`,
    `bandwidth_kbps: ${trimNum(c.bandwidth_kbps)}`,
    `clock_skew_ms: ${Math.round(c.clock_skew_ms)}`,
  ];
  return lines.join('\n') + '\n';
}

function trimNum(n: number): string {
  if (!Number.isFinite(n)) return '0';
  return String(Math.round(n * 10000) / 10000);
}

export function parseChaosYAML(text: string, fallback: ChaosConfig): ChaosConfig | null {
  const cfg: ChaosConfig = { ...fallback, status_codes: [...fallback.status_codes] };
  const lines = text.split(/\r?\n/);
  let inStatusCodes = false;
  let sawAny = false;
  let sawStatusCodes = false;
  const codes: number[] = [];
  const known = new Set([
    'enabled',
    'seed',
    'status_rate',
    'status_codes',
    'utf8_split_rate',
    'jitter_ms',
    'long_tail_rate',
    'long_tail_ms',
    'tcp_cut_rate',
    'bandwidth_kbps',
    'clock_skew_ms',
  ]);
  const validCode = (n: number) => Number.isInteger(n) && n >= 100 && n <= 599;
  const parseCodes = (s: string): number[] | null => {
    const parts = s
      .split(',')
      .map((x) => x.trim())
      .filter(Boolean);
    if (parts.length === 0) return null;
    const nums = parts.map(Number);
    if (nums.some((n) => !validCode(n))) return null;
    return nums;
  };
  for (const raw of lines) {
    const line = raw.replace(/#.*$/, '');
    if (!line.trim()) continue;
    const listMatch = line.match(/^\s*-\s*(-?\d+(?:\.\d+)?)\s*$/);
    if (listMatch && inStatusCodes) {
      const n = Number(listMatch[1]);
      if (!validCode(n)) return null;
      codes.push(n);
      continue;
    }
    const m = line.match(/^\s*([A-Za-z_][A-Za-z0-9_]*)\s*:\s*(.*)$/);
    if (!m) return null;
    const key = m[1];
    const val = m[2].trim();
    if (!known.has(key)) return null;
    if (key === 'status_codes') {
      sawStatusCodes = true;
      sawAny = true;
      inStatusCodes = false;
      if (val === '') {
        inStatusCodes = true;
      } else if (val.startsWith('[')) {
        if (!val.endsWith(']')) return null;
        const nums = parseCodes(val.slice(1, -1));
        if (!nums) return null;
        codes.push(...nums);
      } else {
        const nums = parseCodes(val);
        if (!nums) return null;
        codes.push(...nums);
      }
      continue;
    }
    inStatusCodes = false;
    sawAny = true;
    const unquote = val.replace(/^["']|["']$/g, '');
    if (key === 'enabled') {
      if (!/^(true|false)$/i.test(unquote)) return null;
      cfg.enabled = /^true$/i.test(unquote);
    } else if (key === 'seed' || key === 'clock_skew_ms') {
      const n = Number(unquote);
      if (!Number.isFinite(n) || !Number.isInteger(n) || !Number.isSafeInteger(n)) return null;
      if (key === 'seed') {
        cfg.seed = n;
      } else {
        if (n < -86400000 || n > 86400000) return null;
        cfg.clock_skew_ms = n;
      }
    } else if (key === 'status_rate' || key === 'utf8_split_rate' || key === 'long_tail_rate' || key === 'tcp_cut_rate') {
      const n = Number(unquote);
      if (!Number.isFinite(n) || n < 0 || n > 1) return null;
      (cfg as unknown as Record<string, number>)[key] = n;
    } else if (key === 'jitter_ms' || key === 'long_tail_ms' || key === 'bandwidth_kbps') {
      const n = Number(unquote);
      if (!Number.isFinite(n) || n < 0) return null;
      (cfg as unknown as Record<string, number>)[key] = n;
    }
  }
  if (!sawAny) return null;
  if (sawStatusCodes) {
    if (codes.length === 0) return null;
    cfg.status_codes = codes;
  }
  return cfg;
}

export interface SSEEvent {
  index: number;
  frameSeq: number;
  frameIndex: number;
  raw: string;
  dataRaw: string;
  json: Record<string, unknown> | null;
  content: string;
  role: string;
  finish: string;
  model: string;
  done: boolean;
}

export interface ParsedStream {
  events: SSEEvent[];
  logicalText: string;
  done: boolean;
  eventCount: number;
  frameCount: number;
  totalBytes: number;
  chunkTokens: string[];
}

export function parseSSEStream(frames: FrameDetail[]): ParsedStream {
  const events: SSEEvent[] = [];
  const chunkTokens: string[] = [];
  let logicalText = '';
  let done = false;
  let index = 0;
  frames.forEach((f, fi) => {
    if (f.direction !== 's2c' || f.kind !== 'sse') return;
    const chunks = (f.text || '').split(/\n\n+/);
    for (const chunk of chunks) {
      const raw = chunk.trim();
      if (!raw) continue;
      const dataLines = raw
        .split(/\n/)
        .filter((l) => l.startsWith('data:'))
        .map((l) => l.replace(/^data:\s?/, ''));
      if (dataLines.length === 0) continue;
      const dataRaw = dataLines.join('\n').trim();
      let json: Record<string, unknown> | null = null;
      let content = '';
      let role = '';
      let finish = '';
      let model = '';
      let isDone = false;
      if (dataRaw === '[DONE]') {
        isDone = true;
        done = true;
      } else {
        try {
          const parsed = JSON.parse(dataRaw);
          if (isObject(parsed)) {
            json = parsed;
            if (typeof parsed.model === 'string') model = parsed.model;
            const choices = parsed.choices;
            if (Array.isArray(choices) && choices.length > 0 && isObject(choices[0])) {
              const c0 = choices[0];
              if (typeof c0.finish_reason === 'string' && c0.finish_reason) finish = c0.finish_reason;
              const delta = c0.delta;
              if (isObject(delta)) {
                if (typeof delta.content === 'string') content = delta.content;
                if (typeof delta.role === 'string') role = delta.role;
              }
              if (!content && typeof c0.text === 'string') content = c0.text;
            }
            if (!content && typeof parsed.content === 'string') content = parsed.content;
            if (!content && typeof parsed.delta === 'string') content = parsed.delta;
          }
        } catch {
          /* raw non-json event */
        }
      }
      if (content) {
        logicalText += content;
        chunkTokens.push(content);
      }
      events.push({ index: index++, frameSeq: f.seq, frameIndex: fi, raw, dataRaw, json, content, role, finish, model, done: isDone });
    }
  });
  return {
    events,
    logicalText,
    done,
    eventCount: events.length,
    frameCount: frames.length,
    totalBytes: frames.reduce((a, f) => a + (f.data_size || 0), 0),
    chunkTokens,
  };
}

export interface HexLine {
  offset: number;
  bytes: number[];
}

export function hexToBytes(hex: string): Uint8Array {
  const clean = (hex || '').replace(/[^0-9a-fA-F]/g, '');
  const len = Math.floor(clean.length / 2);
  const out = new Uint8Array(len);
  for (let i = 0; i < len; i++) out[i] = parseInt(clean.slice(i * 2, i * 2 + 2), 16);
  return out;
}

export function bytesToHexLines(bytes: Uint8Array, perLine = 16): HexLine[] {
  const lines: HexLine[] = [];
  for (let i = 0; i < bytes.length; i += perLine) {
    lines.push({ offset: i, bytes: Array.from(bytes.slice(i, i + perLine)) });
  }
  return lines;
}

export function isValidUTF8(bytes: Uint8Array): boolean {
  try {
    new TextDecoder('utf-8', { fatal: true }).decode(bytes);
    return true;
  } catch {
    return false;
  }
}

export function byteKind(b: number): 'ascii' | 'lead' | 'cont' | 'invalid' {
  if (b < 0x80) return b >= 0x20 && b < 0x7f ? 'ascii' : 'invalid';
  if (b >= 0xc2 && b <= 0xf4) return 'lead';
  if (b >= 0x80 && b <= 0xbf) return 'cont';
  return 'invalid';
}

export function asciiOf(b: number): string {
  return b >= 0x20 && b < 0x7f ? String.fromCharCode(b) : '.';
}

export function extractTextPreview(body: { kind: string; text?: string; size: number } | undefined): string {
  if (!body) return '';
  if (body.text) return body.text;
  if (body.kind === 'binary') return `[binary ${body.size} bytes]`;
  return '';
}

export function safeJsonParse(text: string): unknown {
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}

export function clamp(n: number, lo: number, hi: number): number {
  return Math.max(lo, Math.min(hi, n));
}
