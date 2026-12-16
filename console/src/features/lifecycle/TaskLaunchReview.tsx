import { useI18n } from "@/i18n";

export function TaskLaunchReview({ resource, dependencies }: { resource: string; dependencies: string[] }) {
  const { t } = useI18n();
  return (
    <aside className="review-panel" aria-label={t("review.aria")}>
      <strong>{t("review.title")}</strong>
      <span>{t("review.resource", { resource })}</span>
      <span>{t("review.dependencies", { dependencies: dependencies.length ? dependencies.join(t("review.separator")) : t("review.none") })}</span>
    </aside>
  );
}
