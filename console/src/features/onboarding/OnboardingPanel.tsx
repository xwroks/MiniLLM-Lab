export function OnboardingPanel({
  onDoctor,
  onPrepare,
  busy,
}: {
  onDoctor: () => void;
  onPrepare: () => void;
  busy: boolean;
}) {
  return (
    <section className="card onboarding" aria-labelledby="onboarding-title">
      <h2 id="onboarding-title">首次运行引导</h2>
      <ol>
        <li>检查 Python、PyTorch、CUDA 与数据状态。</li>
        <li>确认配置和资源档位。</li>
        <li>准备数据后启动 tiny 训练。</li>
      </ol>
      <div className="actions">
        <button type="button" disabled={busy} onClick={onDoctor}>运行环境检查</button>
        <button type="button" disabled={busy} onClick={onPrepare}>创建数据准备任务</button>
      </div>
    </section>
  );
}

