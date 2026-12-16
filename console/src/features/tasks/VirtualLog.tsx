import { useI18n } from "@/i18n";

export function VirtualLog({
  lines,
  viewportRows = 80,
}: {
  lines: string[];
  viewportRows?: number;
}) {
  const { t } = useI18n();
  const visible = lines.slice(-Math.max(1, viewportRows * 2));
  return (
    <pre className="virtual-log" aria-label={t("tasks.log.aria")}>
      {visible.map((line, index) => (
        <div data-testid="log-line" key={`${lines.length - visible.length + index}-${line}`}>
          {line}
        </div>
      ))}
    </pre>
  );
}
