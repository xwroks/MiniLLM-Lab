import type { PropsWithChildren } from "react";
import { NavLink } from "react-router-dom";

import type { ConnectionState } from "@/api/connection";
import { useI18n, type MessageKey } from "@/i18n";
import { useThemeStore, type ThemePreference } from "@/theme/themeStore";

export type { ConnectionState } from "@/api/connection";

/** Sidebar destinations as [message key, route]. Labels are translated at render time. */
export const NAV_ITEMS = [
  ["shell.nav.overview", "/"],
  ["shell.nav.tasks", "/tasks"],
  ["shell.nav.data", "/data"],
  ["shell.nav.config", "/config"],
  ["shell.nav.training", "/training"],
  ["shell.nav.checkpoints", "/checkpoints"],
  ["shell.nav.evaluation", "/evaluation"],
  ["shell.nav.playground", "/playground"],
  ["shell.nav.services", "/services"],
  ["shell.nav.benchmark", "/benchmark"],
  ["shell.nav.monitoring", "/monitoring"],
  ["shell.nav.alerts", "/alerts"],
] as const satisfies ReadonlyArray<readonly [MessageKey, string]>;

const CONNECTION_KEYS: Record<ConnectionState, MessageKey> = {
  online: "shell.connection.online",
  connecting: "shell.connection.connecting",
  offline: "shell.connection.offline",
};

export function AppShell({
  children,
  connection,
}: PropsWithChildren<{ connection: ConnectionState }>) {
  const preference = useThemeStore((state) => state.preference);
  const setPreference = useThemeStore((state) => state.setPreference);
  const { t, toggleLocale } = useI18n();
  return (
    <div className="app-shell">
      <a className="skip-link" href="#main-content">{t("shell.skipLink")}</a>
      <header className="topbar">
        <span className="brand">MiniLLM-Lab</span>
        <span>{t("shell.subtitle")}</span>
        <span className={`connection ${connection}`} role="status" aria-live="polite">
          {t(CONNECTION_KEYS[connection])}
        </span>
        <label>
          <span className="sr-only">{t("shell.theme")}</span>
          <select
            aria-label={t("shell.theme")}
            value={preference}
            onChange={(event) => setPreference(event.target.value as ThemePreference)}
          >
            <option value="system">{t("shell.theme.system")}</option>
            <option value="dark">{t("shell.theme.dark")}</option>
            <option value="light">{t("shell.theme.light")}</option>
          </select>
        </label>
        <button
          type="button"
          className="lang-switch"
          data-testid="lang-switch"
          aria-label={t("lang.switch.aria")}
          title={t("lang.switch.title")}
          onClick={toggleLocale}
        >
          {t("lang.switch.label")}
        </button>
      </header>
      <aside className="sidebar">
        <nav aria-label={t("shell.navAria")}>
          {NAV_ITEMS.map(([key, href]) => (
            <NavLink key={href} to={href} end={href === "/"}>
              {t(key)}
            </NavLink>
          ))}
        </nav>
      </aside>
      <main className="main-content" id="main-content">{children}</main>
    </div>
  );
}
