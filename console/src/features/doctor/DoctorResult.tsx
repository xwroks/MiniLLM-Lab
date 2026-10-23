export function DoctorResult({ status, message }: { status: "idle" | "running" | "done" | "error"; message?: string }) {
  return (
    <div className="card" role="status">
      <h3>环境检查</h3>
      <p>{status === "idle" ? "尚未运行" : status === "running" ? "检查任务已创建" : message ?? status}</p>
    </div>
  );
}

