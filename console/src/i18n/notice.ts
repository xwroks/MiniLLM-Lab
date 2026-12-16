import type { MessageKey, MessageParams, Translate } from "./dictionary";

/**
 * A UI message that can be re-localized on every render.
 *
 * Client-generated status text (e.g. "Training task created") is stored as a
 * key so it follows live language switches. Text that came from the backend or
 * any other opaque source is stored verbatim and deliberately left untranslated.
 */
export type Notice = { key: MessageKey; params?: MessageParams } | { text: string };

export function noticeKey(key: MessageKey, params?: MessageParams): Notice {
  return params ? { key, params } : { key };
}

export function noticeText(text: string): Notice {
  return { text };
}

/** Convert a caught error to a Notice: backend/Error text stays verbatim, fallback is localized. */
export function noticeFromError(reason: unknown, fallbackKey: MessageKey): Notice {
  return reason instanceof Error ? noticeText(reason.message) : noticeKey(fallbackKey);
}

/** Resolve a Notice with the active translator at render time. */
export function resolveNotice(
  t: Translate,
  notice: Notice | null | undefined,
  fallback = "",
): string {
  if (!notice) return fallback;
  return "text" in notice ? notice.text : t(notice.key, notice.params);
}
