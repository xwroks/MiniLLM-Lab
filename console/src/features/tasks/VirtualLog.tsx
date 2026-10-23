export function VirtualLog({
  lines,
  viewportRows = 80,
}: {
  lines: string[];
  viewportRows?: number;
}) {
  const visible = lines.slice(-Math.max(1, viewportRows * 2));
  return (
    <pre className="virtual-log" aria-label="任务日志">
      {visible.map((line, index) => (
        <div data-testid="log-line" key={`${lines.length - visible.length + index}-${line}`}>
          {line}
        </div>
      ))}
    </pre>
  );
}

