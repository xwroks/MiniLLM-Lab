export function TaskLaunchReview({ resource, dependencies }: { resource: string; dependencies: string[] }) {
  return (
    <aside className="review-panel" aria-label="启动前检查">
      <strong>启动前检查</strong>
      <span>资源：{resource}</span>
      <span>依赖：{dependencies.length ? dependencies.join("、") : "无"}</span>
    </aside>
  );
}
