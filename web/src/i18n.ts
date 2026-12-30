import { useSyncExternalStore } from 'react';
import { EN } from './i18n.en';

export type Lang = 'zh' | 'en';

const STORAGE_KEY = 'wt.lang';
const listeners = new Set<() => void>();

function loadLang(): Lang {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved === 'en' || saved === 'zh') return saved;
  } catch {
    /* ignore */
  }
  return 'zh';
}

let currentLang: Lang = typeof window !== 'undefined' ? loadLang() : 'zh';

function syncDocumentLang(lang: Lang): void {
  if (typeof document !== 'undefined') {
    document.documentElement.lang = lang === 'en' ? 'en' : 'zh-CN';
  }
}

syncDocumentLang(currentLang);

export function getLang(): Lang {
  return currentLang;
}

export function getLocale(): string {
  return currentLang === 'en' ? 'en-US' : 'zh-CN';
}

export function setLang(lang: Lang): void {
  if (lang === currentLang) return;
  currentLang = lang;
  syncDocumentLang(lang);
  try {
    localStorage.setItem(STORAGE_KEY, lang);
  } catch {
    /* ignore */
  }
  listeners.forEach((fn) => fn());
}

function subscribeLang(fn: () => void): () => void {
  listeners.add(fn);
  return () => {
    listeners.delete(fn);
  };
}

export function useLang(): Lang {
  return useSyncExternalStore(subscribeLang, getLang, () => 'zh');
}

export function t(key: string, args?: readonly unknown[]): string {
  let text = key;
  if (currentLang === 'en') {
    const translated = EN[key];
    if (typeof translated === 'string' && translated.length > 0) text = translated;
  }
  if (args && args.length > 0) {
    text = text.replace(/\{(\d+)\}/g, (match, idx) => {
      const value = args[Number(idx)];
      return value === undefined || value === null ? '' : String(value);
    });
  }
  return text;
}
