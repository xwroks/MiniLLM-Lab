import { useI18n } from "@/i18n";

export function DoctorResult({ status, message }: { status: "idle" | "running" | "done" | "error"; message?: string }) {
  const { t } = useI18n();
  return (
    <div className="card" role="status">
      <h3>{t("doctor.title")}</h3>
      <p>{status === "idle" ? t("doctor.idle") : status === "running" ? t("doctor.running") : message ?? status}</p>
    </div>
  );
}
