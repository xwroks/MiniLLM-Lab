import { useQuery } from "@tanstack/react-query";

import { consoleApi } from "@/features/tasks/api";
import { useI18n } from "@/i18n";

export function DataPage() {
  const { t } = useI18n();
  const data = useQuery({ queryKey: ["data"], queryFn: () => consoleApi.data() });
  return (
    <section>
      <h1 className="page-title">{t("data.title")}</h1>
      <p className="subtitle">{t("data.subtitle")}</p>
      {data.isError && <p role="alert">{t("data.error", { message: data.error.message })}</p>}
      <div className="card table-scroll">
        <table><thead><tr><th>{t("data.col.manifest")}</th><th>{t("common.stage")}</th><th>{t("data.col.samples")}</th><th>{t("data.col.sequenceLength")}</th><th>{t("data.col.status")}</th></tr></thead>
          <tbody>{data.data?.items.map((item) => <tr key={item.id}>
            <td>{item.name}</td><td>{String(item.stage ?? "-")}</td><td>{String(item.count ?? "-")}</td>
            <td>{String(item.seq_len ?? "-")}</td><td>{item.valid ? t("data.valid") : t("data.corrupt")}</td>
          </tr>)}</tbody></table>
        {!data.data?.items.length && <p>{t("data.empty")}</p>}
      </div>
    </section>
  );
}
