# Frequently Asked Questions (FAQ)

> 🌐 Language / 语言: [简体中文](faq.md) · **English**

Before formal training, run `uv run MiniLLM-Lab ready --stage pretrain` first; it checks CUDA, disk, data, and stage dependencies together. For one-command deployment and offline recovery on Windows/Linux/macOS, see `docs/deployment.en.md`.

## The training console will not connect, or buttons are disabled

Confirm that `MiniLLM-Lab console` is still running in the terminal and use the new URL printed by that launch. The console accepts only loopback Hosts, trusted Origins, and the current session token; when the WebSocket disconnects, all destructive task operations are disabled. Unavailable NVML/GPU telemetry does not prevent training; you can check the specific capability status on the "System Monitoring" page.

---

## ❌ Problem 1: OOM (out of memory)

**Symptom:** training reports `CUDA out of memory`

**Bottom line first: with the default config you usually do not need to handle this manually.** At startup, the program will:
1. Probe your actual GPU (VRAM, and whether bf16/TF32/Flash attention are supported);
2. Theoretically estimate a micro batch;
3. If `auto_tune: true`, run a **real forward+backward step-by-step probe** before training to measure the largest batch that does not OOM;
4. If an OOM still occurs during training, it halves the forward compute chunk, rolls back to the latest checkpoint, and retries; the logical micro batch and gradient accumulation group stay unchanged (at most 3 retries).

**If the automatic mechanism still OOMs, handle it manually in this order:**

1. **Confirm the automatic switches were not turned off**: in `user_config.yaml`, `auto_tune: true`,
   `precision: "auto"`, `gradient_checkpointing: "auto"`,
   `hardware.memory_safety.on_oom: "auto_reduce"`.

2. **Reduce the model size**: change `size_preset` from `small` to `tiny`.

3. **Lower the micro batch manually**: set `micro_batch_size: 2` (or even 1) for the stage.
   Do not worry that a smaller batch hurts results — the program uses **gradient accumulation** to fill the equivalent batch up to
   `target_effective_batch_size` (default 32) automatically.

4. **Force gradient checkpointing on**: `gradient_checkpointing: true` (trades about 15–25% more time for a large amount of memory).

5. **Cap VRAM manually**: set `vram_limit_gb` to a value below physical VRAM (such as 6/4 GB)
   to leave headroom for the desktop and other programs.

6. **Reduce the data size / sequence length**: confirm `dataset_size: miniature`, or lower each stage's `seq_len`.

> To see directly how much memory each optimization saves and how much faster it is, run
> `uv run python experiments/02_performance_optimization.py`.

---

## ❌ Problem 2: CUDA is unavailable (the program says it is running on CPU)

**Symptom:** at startup a prominent multi-line warning appears (printed in Chinese, starting with the line below), or `check_env.py` shows that no GPU was detected:

```text
⚠️  ⚠️  ⚠️  GPU 不可用，本次将使用【CPU】运行  ⚠️  ⚠️  ⚠️
```

**Device policy:** this project is **GPU first**; when no usable CUDA is detected it **falls back to CPU + fp32** so the pipeline still runs,
but training large models on the CPU is very slow and only recommended for running through the concepts / debugging code (which is why it prints a prominent banner).

**Cause:** usually there is no discrete NVIDIA GPU, the driver is too old, or a CPU build of PyTorch was installed.

> **macOS (Apple Silicon) users**: macOS PyTorch does not provide CUDA, and `uv sync` installs CPU wheels,
> so a CPU warning is expected behavior; for GPU training, use Linux/Windows with an NVIDIA GPU.

**Solution (recommended, one command):**

The project pins PyTorch to the **CUDA 12.8 (cu128)** source in `pyproject.toml`, so a plain sync installs the right build:

```text
uv sync
```

After syncing, confirm with the command below; it should print a GPU build version, `True`, and your GPU model:

```text
uv run python -c "import torch; print(torch.__version__, torch.cuda.is_available(), torch.cuda.get_device_name(0) if torch.cuda.is_available() else 'N/A')"
```

**Notes:**
- **RTX 50 series (Blackwell, sm_120) requires cu128 and PyTorch >= 2.7**; older cu121 / cu118 wheels do not support sm_120.
- cu128 wheels bundle the CUDA runtime libraries, so you do **not** need to install a full CUDA Toolkit separately, but you do need a sufficiently new NVIDIA driver (supporting CUDA 12.8, roughly 570 or higher).
- Use `nvidia-smi` to view the GPU model and the highest CUDA version supported by the driver.
- If you truly have no discrete NVIDIA GPU, you can still run small concept experiments such as `labs/` and `quickstart.py` on the CPU (the three training stages will be very slow).

---

## ❌ Problem 3: Data preparation fails

**Symptom:** running `MiniLLM-Lab prepare` or `setup.bat -WithData` reports missing data files.

**Cause:** no data source is configured, or the network download failed.

**Solutions:**

1. **Use local data (recommended)**
   Put `pretrain.jsonl`, `sft.jsonl`, and `dpo.jsonl` in `data/raw/`.
   File names and directories can be changed in the `data` section of `user_config.yaml`.
   If your data is in another format, convert it first:

   ```bat
   uv run python scripts/convert_dataset.py --stage pretrain --input corpus.jsonl
   ```

2. **Prepare only the stages you need**
   When training only pretraining:

   ```bat
   uv run MiniLLM-Lab prepare --stages pretrain
   ```

3. **Auto-download built-in datasets**
   Keep `data.auto_download: true`; when `MiniLLM-Lab prepare` or `train` runs and a file is missing under `data/raw/`, it benchmarks ModelScope and Hugging Face and downloads from the faster site. You can also set `LLM_LAB_DATASET_ID` to override with a custom ModelScope dataset.

4. **Check the network and file names**
   The default file names are `data/raw/pretrain.jsonl`, `sft.jsonl`, and `dpo.jsonl`; if you rename them or change the directory, update `data.raw_dir` and `data.files` in `user_config.yaml` rather than editing `prepare.py`.

For complete formats and conversion instructions, see [data-guide.en.md](data-guide.en.md).

---

## ❌ Problem 4: Loss does not decrease

**Symptom:** after training for a long time, the loss stays high and does not go down.

**Possible causes:**

1. **Learning rate too small**:
   - check whether `learning_rate` is too small (< 1e-5)
   - try changing it to 5e-4

2. **Data not loaded correctly**:
   - check whether the data files exist
   - check whether the dataset size looks normal

3. **Too few training steps**:
   - pretraining needs enough steps to show an effect
   - with `miniature` data in the teaching stages, 3 epochs of training should show the loss decreasing

4. **Check whether the loss value looks normal**:
   - the initial loss should be around 5–10 (ln(vocab_size))
   - if the initial loss is already very high, there is a problem with the data or the model

---

## ❌ Problem 5: Generated text is gibberish

**Symptom:** after training, the generated text is garbled.

**Cause:** this is normal!

**Explanation:**
- A model at the pretraining stage only "continues" text; it does not "chat"
- Only a model at the SFT stage learns the dialogue format
- The teaching stages use a small amount of data (10k rows), so the model's quality will not be great

**Solutions:**
- Continue with SFT
- Train with more data
- This is normal behavior; do not panic

---

## ❌ Problem 6: Python version is too old

**Symptom:** running the program reports that the Python version is not supported.

**Solution:**
- Install Python 3.10–3.14 (3.12 by default)
- Download address: https://www.python.org/downloads/

---

## ❌ Problem 7: The uv command is not found

**Symptom:** running `uv run` or the Windows `setup.bat` reports an error.

**Solution:**
```text
pip install uv
```

You can also install the official standalone version from <https://astral.sh/uv>. The Windows batch scripts (`setup.bat` and others) do not install uv automatically; install it once. Linux's `setup-linux.sh` and macOS's `setup-macos.sh` install it automatically.

---

## ❌ Problem 8: DataLoader multiprocessing errors on Windows

**Symptom:** training reports multiprocessing-related errors.

**Solution:**
- The code already sets `num_workers=0`
- If you changed it to another value, change it back to 0
- Multiprocessing DataLoader is prone to problems on Windows
- The program safely replaces status symbols that the current terminal cannot encode, so a GBK console no longer aborts on emoji;
  if you want Chinese characters and symbols to display in full, set `PYTHONUTF8=1`.

---

## ❌ Problem 9: Checkpoint loading fails

**Symptom:** training SFT reports that the upstream pretrain checkpoint cannot be found.

**Solution:**
- Finish pretraining first: `uv run MiniLLM-Lab train pretrain` (the teaching entry `uv run python -m pipeline.train.pretrain` is equivalent)
- Confirm that `checkpoints/pretrain_best.pth` exists (the end-of-stage weights saved by the unified CLI)
- If you changed the config, data, or tokenizer, the checkpoint fingerprint will not match and loading will be refused; retrain that stage according to the message

---

## ❌ Problem 10: VRAM usage stays high even with a small batch size

**Cause:** PyTorch's VRAM caching mechanism.

**Explanation:**
- PyTorch caches VRAM and does not release it immediately
- This is normal, not a leak
- Actual usage is not that high

**Solution:**
- No action needed; this is normal behavior
- If you really hit OOM, follow the solutions in Problem 1

---

## ❌ Problem 11: I have 12/16/24 GB of VRAM; how do I make it run faster?

**It will use it automatically by default, with no manual change needed.** When `vram_limit_gb: null`, the program budgets about 92% of
physical VRAM, automatically increases the micro batch, prefers bf16, and turns gradient checkpointing off when VRAM is plentiful (checkpointing slows things down).

To squeeze out more performance, you can:
- confirm `precision: "auto"` (new cards choose bf16, which is faster than fp32 and halves activation memory)
- keep `auto_tune: true` so it measures a larger batch
- switch to a larger model preset: `size_preset: standard`
- run `check_env.py` to see the detected GPU capabilities (bf16 / TF32 / Flash attention / fused AdamW)

> 8 GB is only the minimum baseline, not the ceiling; the goal is the best overall "memory–speed–quality" result on your card.

---

## ❌ Problem 12: What are bf16 / fp16 / fp32? And what is gradient accumulation?

- **fp32**: traditional 32-bit floating point; the most stable, but uses the most memory and is the slowest.
- **bf16 / fp16**: 16-bit "mixed precision"; forward activations use only 2 bytes (halving memory; tensor cores are usually faster, subject to measurement),
  while weights and optimizer states stay fp32, so accuracy is hardly affected.
  - **bf16**: large dynamic range and stable training; **needs no gradient scaling**; the first choice on new cards (Ampere and later).
  - **fp16**: the fallback option for older cards; needs `GradScaler` to prevent underflow, which the code handles automatically.
  - `precision: "auto"` chooses automatically based on GPU capability; on the CPU it is always fp32.
- **Gradient accumulation**: when VRAM only fits a small micro batch, run several forward+backward passes in a row,
  accumulate the gradients, and then update the parameters once. This gives small batches the stable gradients of a large batch:
  `effective batch = micro_batch_size × accumulation steps`, and the program automatically fills it to near
  `target_effective_batch_size` (rounded up, so the actual value may slightly exceed the target).
  Strictly speaking, under token reduction the accumulation group is the "average of each micro-batch's mean effective-token loss",
  which differs slightly from the global token-weighted average of a truly merged large batch when effective token counts are unequal.
- **Gradient checkpointing**: does not save all intermediate activations and recomputes them on demand in the backward pass, trading about 15–25% extra time for a large amount of memory.

You can see the actual gains of these switches item by item by running `experiments/02_performance_optimization.py`.

---

## ❌ Problem 13: Why does the API return 422, 400, or a truncated generation?

- `422` means the request structure is invalid, for example empty messages, an unknown role, or out-of-range sampling parameters; unsupported optional fields carried by the client (such as `frequency_penalty`) are ignored and do not cause an error.
- `400` means the structure is valid but the context cannot fit into the model's capacity; the system only drops earlier history by whole messages and never truncates role markers.
- `finish_reason=length` means `max_tokens` or the model context limit was reached; `stop` means EOS or a stop string was hit.
- After an SSE client disconnects, the service closes the generation iterator and releases the single generation slot.

The service has no authentication. Unless there is a trusted reverse proxy in front, do not change the listen address to `0.0.0.0`.

## ❌ Problem 14: How do I choose among the three resource profiles?

- `minimal`: prioritizes low peak memory; recommended for 4 GB target workflows or background runs; enables gradient checkpointing by default.
- `balanced`: for 6–8 GB target workflows; a compromise between speed and capacity.
- `throughput`: reduces recomputation and raises the calibration ceiling when VRAM is more plentiful.

These are policy profiles, not hardware guarantees. Run `MiniLLM-Lab doctor` first, then measure your own machine with
`MiniLLM-Lab benchmark --profile minimal`. Non-`auto` values in the config have the highest priority.

## ❌ Problem 15: Why is DPO slow the first time and uses less VRAM afterward?

`reference_mode: auto` computes the frozen reference model's chosen/rejected log-probs on the first run
and binds the cache to fingerprints of the checkpoint, data, tokenizer, and lengths. Once the cache is complete, training no longer keeps the reference model resident.
If building is interrupted, a `building` cache is not read, and the next run rebuilds it safely.

## 📞 Still have questions?

1. Check whether you followed the steps in `docs/guide.en.md`
2. Copy the error message and search for it
3. Check GitHub issues

---

Happy learning! 🎉
