export function PlaceholderPage({ title }: { title: string }) {
  return (
    <section>
      <h1 className="page-title">{title}</h1>
      <p className="subtitle">该功能将在当前实施计划的后续任务中接入。</p>
      <div className="card">暂无数据</div>
    </section>
  );
}

