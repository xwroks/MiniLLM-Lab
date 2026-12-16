import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { consoleApi } from "@/features/tasks/api";
import { useI18n } from "@/i18n";

export function ConfigPage() {
  const { t } = useI18n();
  const configs = useQuery({ queryKey: ["configs"], queryFn: () => consoleApi.configs() });
  const [selected, setSelected] = useState("user");
  const active = configs.data?.items.find((item) => item.id === selected) ?? configs.data?.items[0];
  const validate = useMutation({ mutationFn: (id: string) => consoleApi.validateConfigFile(id) });
  const resolve = useMutation({ mutationFn: (id: string) => consoleApi.resolveConfigFile(id) });
  const error = validate.error ?? resolve.error;
  return (
    <section>
      <h1 className="page-title">{t("config.title")}</h1>
      <p className="subtitle">{t("config.subtitle")}</p>
      {configs.isError && <p role="alert">{t("config.loadError", { message: configs.error.message })}</p>}
      <div className="card">
        <label>{t("config.fileLabel")} <select value={active?.id ?? ""} onChange={(event) => setSelected(event.target.value)}>
          {configs.data?.items.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
        </select></label>
        <div className="actions">
          <button type="button" disabled={!active} onClick={() => active && validate.mutate(active.id)}>
            {t("config.validate")}
          </button>
          <button type="button" disabled={!active} onClick={() => active && resolve.mutate(active.id)}>
            {t("config.resolve")}
          </button>
        </div>
        <h2>{t("config.yamlPreview")}</h2>
        <pre className="virtual-log">{active?.yaml ?? t("config.loading")}</pre>
        {error && <p role="alert">{t("config.processError", { message: error.message })}</p>}
        {(validate.data || resolve.data) && (
          <pre className="card">{JSON.stringify(resolve.data ?? validate.data, null, 2)}</pre>
        )}
      </div>
    </section>
  );
}
