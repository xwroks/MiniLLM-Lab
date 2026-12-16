import { useState } from "react";

import { useI18n } from "@/i18n";

export function PrepareTaskForm({ onSubmit }: { onSubmit: (offline: boolean) => void }) {
  const { t } = useI18n();
  const [offline, setOffline] = useState(false);
  return (
    <form onSubmit={(event) => { event.preventDefault(); onSubmit(offline); }}>
      <label><input type="checkbox" checked={offline} onChange={(event) => setOffline(event.target.checked)} /> {t("prepare.offline")}</label>
      <button type="submit">{t("prepare.submit")}</button>
    </form>
  );
}
