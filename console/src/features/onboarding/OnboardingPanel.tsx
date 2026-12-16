import { useI18n } from "@/i18n";

export function OnboardingPanel({
  onDoctor,
  onPrepare,
  busy,
}: {
  onDoctor: () => void;
  onPrepare: () => void;
  busy: boolean;
}) {
  const { t } = useI18n();
  return (
    <section className="card onboarding" aria-labelledby="onboarding-title">
      <h2 id="onboarding-title">{t("onboarding.title")}</h2>
      <ol>
        <li>{t("onboarding.step1")}</li>
        <li>{t("onboarding.step2")}</li>
        <li>{t("onboarding.step3")}</li>
      </ol>
      <div className="actions">
        <button type="button" disabled={busy} onClick={onDoctor}>{t("onboarding.doctor")}</button>
        <button type="button" disabled={busy} onClick={onPrepare}>{t("onboarding.prepare")}</button>
      </div>
    </section>
  );
}
