export {
  catalogs,
  en,
  formatMessage,
  translate,
  zh,
  type Locale,
  type MessageKey,
  type MessageParams,
  type Translate,
} from "./dictionary";
export {
  applyDocumentLocale,
  DEFAULT_LOCALE,
  documentTitle,
  htmlLang,
  isLocale,
  LOCALE_STORAGE_KEY,
  readLocale,
  SUPPORTED_LOCALES,
  writeLocale,
} from "./locale";
export { I18nProvider, useI18n, type I18nContextValue } from "./I18nProvider";
export { noticeFromError, noticeKey, noticeText, resolveNotice, type Notice } from "./notice";
