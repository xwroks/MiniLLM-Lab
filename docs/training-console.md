# 本地训练控制台

> 🌐 语言 / Language: **简体中文** · [English](training-console.en.md)

训练控制台是单机、单用户、仅回环地址可访问的 Web 控制面。它复用现有训练、评估、生成和 Chat Completions 核心，不加载第二份模型逻辑。

## 启动

```text
uv run MiniLLM-Lab console
```

命令会打印包含一次性会话 token 的本地 URL。浏览器首次打开后 token 保存到当前标签页的 `sessionStorage`，地址栏随即移除 token。不要转发该 URL；控制台不提供远程认证，也不允许监听 `0.0.0.0`。

## 推荐流程

1. 在总览运行环境检查和数据准备。
2. 在配置中心确认解析后的硬件档位，在数据中心确认 manifest；命令行可用 `MiniLLM-Lab ready --stage pretrain` 执行严格门禁。
3. 创建 Pretrain、SFT 或 DPO 任务；同一时刻只运行一个 GPU 独占任务。
4. “安全暂停”会等待完整 optimizer 更新、原子保存 checkpoint 后退出；“恢复训练”校验并使用该 checkpoint 新建 attempt。
5. 完成后依次运行评估、试验场生成或本地推理服务。

## 监控与告警

主机采样在有任务时每 2 秒、空闲时每 10 秒执行，SQLite 只保存十秒汇总，页面再次限制到图表预算。NVML 是可选能力：未安装、权限不足或驱动错误会明确显示能力状态，不会阻止控制台启动。磁盘不足、worker 崩溃和遥测异常不会自动删除 checkpoint 或终止活进程。

## 恢复与删除

控制面重启时按 worker result、进程身份与 heartbeat、进程缺失的证据顺序对账；无法证明完成的任务标记为 `interrupted`。删除 checkpoint 前检查暂停任务引用，成功删除也只移动到 `runs/.console/trash/checkpoints`（即 `state_dir/trash/checkpoints`），可人工恢复。

## 构建与发布

```text
scripts/build_console.bat
```

Linux：

```bash
bash scripts/linux/build_console.sh
```

macOS：

```bash
bash scripts/macos/build_console.sh
```

脚本执行前端测试、类型检查和生产构建，只替换 `llm_lab/console/static`，随后生成 wheel 并验证静态入口与空闲控制面不导入 PyTorch。

各平台构建脚本共用同一个同步实现 `scripts/sync_console_static.py`：它只允许写入
`llm_lab/console/static` 这一个目录，并在写完后逐文件比对 SHA256，确保打包进
wheel 的静态资源与 `console/dist` 完全一致。可单独使用：

```bash
uv run python scripts/sync_console_static.py           # 同步
uv run python scripts/sync_console_static.py --check   # 只校验是否已同步
```

`scripts/release.py` 在发布前会自动重建前端并同步静态资源；本机没有安装前端
依赖（`console/node_modules` 不存在）时跳过这一步，不会因此卡住发布。
