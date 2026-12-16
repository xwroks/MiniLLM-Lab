import { useI18n } from "@/i18n";

export function PlaceholderPage({ title }: { title: string }) {
  const { t } = useI18n();
  return (
    <section>
      <h1 className="page-title">{title}</h1>
      <p className="subtitle">{t("placeholder.subtitle")}</p>
      <div className="card">{t("placeholder.empty")}</div>
    </section>
  );
}
