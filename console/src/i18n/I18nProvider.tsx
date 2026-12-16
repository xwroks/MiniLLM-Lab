import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type PropsWithChildren,
} from "react";

import { translate, type Locale, type MessageKey, type MessageParams, type Translate } from "./dictionary";
import { applyDocumentLocale, readLocale, writeLocale } from "./locale";

export interface I18nContextValue {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  toggleLocale: () => void;
  t: Translate;
}

const I18nContext = createContext<I18nContextValue | null>(null);

/** Default-safe value for components rendered without a provider (tests, isolated stories): Chinese. */
function fallbackValue(): I18nContextValue {
  const t: Translate = (key, params) => translate("zh", key, params);
  return {
    locale: "zh",
    setLocale: (locale) => {
      writeLocale(locale);
      applyDocumentLocale(locale);
    },
    toggleLocale: () => {
      writeLocale("en");
      applyDocumentLocale("en");
    },
    t,
  };
}

const FALLBACK = fallbackValue();

export function I18nProvider({ children }: PropsWithChildren) {
  const [locale, setLocaleState] = useState<Locale>(() => readLocale());

  useEffect(() => {
    applyDocumentLocale(locale);
  }, [locale]);

  const setLocale = useCallback((next: Locale) => {
    const normalized: Locale = next === "en" ? "en" : "zh";
    writeLocale(normalized);
    applyDocumentLocale(normalized);
    setLocaleState(normalized);
  }, []);

  const value = useMemo<I18nContextValue>(() => {
    return {
      locale,
      setLocale,
      toggleLocale: () => setLocale(locale === "en" ? "zh" : "en"),
      t: (key: MessageKey, params?: MessageParams) => translate(locale, key, params),
    };
  }, [locale, setLocale]);

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

/**
 * Active locale + translator. Components rendered outside I18nProvider fall back
 * to the default Chinese catalog so isolated unit tests keep working unchanged.
 */
export function useI18n(): I18nContextValue {
  return useContext(I18nContext) ?? FALLBACK;
}
