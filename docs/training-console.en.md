# Local Training Console

> 🌐 Language / 语言: [简体中文](training-console.md) · **English**

The training console is a single-machine, single-user web control plane accessible only on the loopback address. It reuses the existing training, evaluation, generation, and Chat Completions core and does not load a second copy of model logic.

## Starting

```text
uv run MiniLLM-Lab console
```

The command prints a local URL containing a one-time session token. When the browser opens it for the first time, the token is saved to the current tab's `sessionStorage`, and the address bar then removes the token. Do not share that URL; the console does not provide remote authentication and refuses to listen on `0.0.0.0`.

## Recommended flow

1. Run the environment check and data preparation on the Overview page.
2. Confirm the resolved hardware profile in the Config Center and the manifest in the Data Center; on the command line, `MiniLLM-Lab ready --stage pretrain` runs the strict gate.
3. Create a Pretrain, SFT, or DPO task; only one GPU-exclusive task runs at a time.
4. "Safe pause" waits for a complete optimizer update, saves the checkpoint atomically, and then exits; "Resume training" validates that checkpoint and uses it to create a new attempt.
5. After completion, run evaluation, playground generation, or the local inference service in turn.

## Monitoring and alerts

Host sampling runs every 2 seconds when a task is active and every 10 seconds when idle; SQLite stores only ten-second aggregates, and the page further limits them to the chart budget. NVML is an optional capability: if it is not installed, permission is insufficient, or the driver errors, the capability status is shown explicitly and the console still starts. Low disk, worker crashes, and telemetry anomalies never automatically delete checkpoints or kill live processes.

## Recovery and deletion

On a control-plane restart, reconciliation follows the evidence order of worker result, process identity and heartbeat, then missing process; a task that cannot be proven complete is marked `interrupted`. Before deleting a checkpoint, the console checks references from paused tasks; even a successful deletion only moves the files to `runs/.console/trash/checkpoints` (that is, `state_dir/trash/checkpoints`), from which they can be restored manually.

## Build and release

```text
scripts/build_console.bat
```

Linux:

```bash
bash scripts/linux/build_console.sh
```

macOS:

```bash
bash scripts/macos/build_console.sh
```

The scripts run front-end tests, type checks, and a production build, replace only `llm_lab/console/static`, then build the wheel and verify the static entry point and that the idle control plane does not import PyTorch.

The build scripts on all platforms share one sync implementation, `scripts/sync_console_static.py`: it is allowed to write only the single directory
`llm_lab/console/static`, and after writing it compares SHA256 file by file, ensuring the static assets packed into the
wheel match `console/dist` exactly. It can also be used on its own:

```bash
uv run python scripts/sync_console_static.py           # sync
uv run python scripts/sync_console_static.py --check   # check only whether it is already synced
```

`scripts/release.py` rebuilds the front end and syncs the static assets automatically before a release; if front-end
dependencies are not installed locally (`console/node_modules` does not exist), this step is skipped and does not block the release.
