import { translate, type Locale } from "./dictionary";

export type { Locale } from "./dictionary";

export const LOCALE_STORAGE_KEY = "llm-lab.lang";
export const DEFAULT_LOCALE: Locale = "zh";
export const SUPPORTED_LOCALES: readonly Locale[] = ["zh", "en"];

export function isLocale(value: unknown): value is Locale {
  return value === "zh" || value === "en";
}

/** "zh" -> "zh-CN", "en" -> "en": the value applied to `<html lang>`. */
export function htmlLang(locale: Locale): string {
  return locale === "en" ? "en" : "zh-CN";
}

/** Localized document title; mirrors the early boot script in console/index.html. */
export function documentTitle(locale: Locale): string {
  return translate(locale, "meta.title");
}

/**
 * Read the shared language preference (`localStorage["llm-lab.lang"]`).
 * Missing, invalid, or unavailable storage all fall back to Chinese.
 */
export function readLocale(): Locale {
  try {
    const value = globalThis.localStorage?.getItem(LOCALE_STORAGE_KEY);
    return isLocale(value) ? value : DEFAULT_LOCALE;
  } catch {
    return DEFAULT_LOCALE;
  }
}

/** Persist the preference; a blocked or absent storage is ignored. */
export function writeLocale(locale: Locale): void {
  try {
    globalThis.localStorage?.setItem(LOCALE_STORAGE_KEY, locale);
  } catch {
    // Storage may be unavailable (private mode, file://, quota); switching still works in memory.
  }
}

/** Apply locale to the document without reloading: `<html lang>` and `document.title`. */
export function applyDocumentLocale(locale: Locale): void {
  if (typeof document === "undefined") return;
  document.documentElement.lang = htmlLang(locale);
  document.title = documentTitle(locale);
}
