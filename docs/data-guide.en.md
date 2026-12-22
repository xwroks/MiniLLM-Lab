# Training Data Guide: Acquisition, Conversion, and Preprocessing

> 🌐 Language / 语言: [简体中文](data-guide.md) · **English**

This document explains where MiniLLM-Lab's training data comes from, what it should look like, how to convert it into the project format, and how to preprocess only the stages you need.

Intended audience: people preparing to train on their own data, or organizing data from a public dataset for the first time.

---

## 1. The project's data policy

MiniLLM-Lab does not download data automatically during training, and does not commit training data to Git.

The data flow is fixed:

```text
Raw data (your own data / public datasets)
        ↓  cleaning, field mapping
data/raw/*.jsonl
        ↓  MiniLLM-Lab prepare
data/processed/*.bin + *_meta.json
        ↓  MiniLLM-Lab train
checkpoints/
```

Three principles:

1. **Data is supplied by the user**: the repository keeps only code, format conventions, and conversion tools.
2. **Land as JSONL first**: `prepare` reads only local JSONL and does not read Parquet, CSV, or databases directly.
3. **Preprocessing is reproducible**: the training/validation split is deterministic by sample-content hash, so repeated runs produce the same result.

---

## 2. Required files

`prepare` identifies stages by file name. All corpus file names and data directories are determined by the `data` section of `user_config.yaml`:

```yaml
data:
  raw_dir: "data/raw"
  files:
    pretrain: "pretrain.jsonl"
    sft: "sft.jsonl"
    dpo: "dpo.jsonl"
```

Default directory structure:

```text
data/raw/
├── pretrain.jsonl   # pretraining
├── sft.jsonl        # supervised fine-tuning
└── dpo.jsonl        # preference alignment
```

If you need to change file names or use another data directory, change only the `data` section; `prepare` and the converter read it in sync, so no code changes are needed.

When training only one stage, you do not need all three files; select the stages with `--stages` (see section 5).

### 2.1 Pretraining data

One JSON object per line; the default field is `text`:

```json
{"text": "Large language models learn the patterns of language by predicting the next token."}
{"text": "A Transformer consists of an encoder and a decoder."}
```

Two-part `input` / `output` corpora are also supported; `prepare` joins the two parts with a newline into one document:

```json
{"input": "Once upon a time there was a little cat who lived...", "output": "...and from then on it learned to share."}
```

Requirements:

- UTF-8 encoding, one JSON object per line;
- `text` (or `input` / `output`) must be a non-empty string;
- text longer than `seq_len - 2` tokens is truncated;
- blank texts are skipped.

### 2.2 SFT data

One multi-turn conversation per line:

```json
{"conversations": [
  {"role": "user", "content": "What is overfitting?"},
  {"role": "assistant", "content": "Overfitting is when a model performs very well on the training set but performs worse on new data."}
]}
```

Single-turn `input` / `output` format is also supported, where `input` is the user question and `output` is the assistant reply:

```json
{"input": "Please continue this short story: once upon a time there was a little cat...", "output": "...it learned to share."}
```

Requirements:

- at least one `assistant` reply;
- the converter requires the last message to be `assistant` (to avoid training samples without an answer);
- loss is computed only on assistant content; user content is masked;
- `system` messages may come first;
- roles support `user`, `assistant`, `system`.

### 2.3 DPO data

Using the full conversation format is recommended:

```json
{"chosen": [
  {"role": "user", "content": "How should I learn deep learning?"},
  {"role": "assistant", "content": "Start with linear algebra and probability, then work on a small project."}
],
"rejected": [
  {"role": "user", "content": "How should I learn deep learning?"},
  {"role": "assistant", "content": "Just watch random videos."}
]}
```

Prompt + string format is also supported:

```json
{"prompt": "How should I learn deep learning?", "chosen": "Build the foundations first, then do projects.", "rejected": "Just watch random videos."}
```

You can also use `input` instead of `prompt`:

```json
{"input": "How should I learn deep learning?", "chosen": "Build the foundations first, then do projects.", "rejected": "Just watch random videos."}
```

Requirements:

- the prompts of chosen and rejected must be exactly the same;
- the last message on both sides must be `assistant`;
- replies must not be empty;
- the prompt must not end with assistant.

### 2.4 Automatic validation

`prepare` checks:

- whether files exist and can be parsed line by line;
- whether sample counts, sequence lengths, and file byte counts are consistent;
- whether the tokenizer fingerprint matches;
- whether validation-set indices are complete.

Invalid samples are skipped and counted; if there are 0 valid samples, preprocessing fails outright.

---

## 3. Where data comes from

### 3.1 Your own data (recommended)

Suitable for enterprise documents, course materials, customer-service records, and domain corpora.

Suggested workflow:

1. Extract plain text and strip HTML, navigation bars, ads, and templates;
2. Redact names, phone numbers, email addresses, ID numbers, and addresses;
3. Split by paragraph or document, avoiding single items of hundreds of thousands of characters;
4. Deduplicate and filter out garbled text and very short texts;
5. Convert to JSONL and place it in `data/raw/`.

### 3.2 Public datasets

The project includes a public bilingual training corpus as the default data source, with mirrors on ModelScope and Hugging Face:

- ModelScope: `gongjy/minimind_dataset`
- Hugging Face: `jingyaogong/minimind_dataset`

By default, if a file is missing under `data/raw/` and `data.auto_download: true`, running `MiniLLM-Lab prepare` or `MiniLLM-Lab train` will:

1. benchmark both sites concurrently;
2. download from the faster site first;
3. fall back to the other site on failure;
4. save under the local names configured by `data.files` using an atomic rename.

Remote-to-local default mapping:

| Stage | Remote file | Local default |
|---|---|---|
| pretrain | `pretrain_t2t_mini.jsonl` | `data/raw/pretrain.jsonl` |
| sft | `sft_t2t_mini.jsonl` | `data/raw/sft.jsonl` |
| dpo | `dpo.jsonl` | `data/raw/dpo.jsonl` |

Existing local corpora are never overwritten; use `--offline` or `data.auto_download: false` to disable auto-download.

Other public datasets can still be downloaded from Hugging Face, ModelScope, or official sites; they usually need field mapping. For example, first download Parquet/JSONL to a temporary directory:

```bash
uv run huggingface-cli download <dataset-id> --repo-type dataset --local-dir data/raw/_source
```

Then use the converter to read the directory (supports `.jsonl`, `.jsonl.gz`, `.json`, `.parquet`):

```bash
uv run python scripts/convert_dataset.py \
  --stage pretrain \
  --input data/raw/_source
```

After conversion, `data/raw/_source` can be deleted; keep only the three target JSONL files.

### 3.3 Custom compatible datasets

If you find a custom ModelScope dataset whose internal file names and field formats match this project, set the environment variable to override the built-in dual-source downloader:

```bat
set LLM_LAB_DATASET_ID=your-dataset-id
uv run MiniLLM-Lab prepare
```

```bash
export LLM_LAB_DATASET_ID="your-dataset-id"
uv run MiniLLM-Lab prepare
```

Limitations:

- only ModelScope is supported in this override path;
- the file names inside the dataset must be exactly the configured file names from section 2;
- the environment variable must be set before running the command.

If the dataset fields are incompatible, download it and process it with the converter first; do not just change the environment variable.

### 3.4 Licenses and privacy

Before using any data, confirm:

- whether training models is allowed;
- whether commercial use or redistribution is allowed;
- whether it contains personal information or sensitive content;
- whether the dataset requires attribution notices.

When unsure, prefer your own data or datasets with clear licenses.

---

## 4. Generating the project format with the converter

The converter lives at `scripts/convert_dataset.py` and depends only on the Python standard library; reading Parquet requires the project's installed `pyarrow`.

### 4.1 Pretraining

Source data:

```json
{"text": "First passage of text"}
{"text": "Second passage of text"}
```

Or `input` / `output` two-part records (joined by a newline into one document by default):

```json
{"input": "The beginning of a story", "output": "The continuation of the story"}
```

Convert:

```bat
uv run python scripts\convert_dataset.py --stage pretrain --input data\raw\_source\corpus.jsonl
```

If the text field is not named `text`, specify it with `--source-field`; dotted paths are supported:

```bat
uv run python scripts\convert_dataset.py --stage pretrain --input corpus.jsonl --source-field content.body
```

Default output: `data/raw/pretrain.jsonl` (determined by `data.raw_dir` + `data.files`).

### 4.2 SFT

Three kinds of input are supported:

**Conversation format** (`conversations` or `messages`):

```json
{"messages": [
  {"role": "user", "content": "Hello"},
  {"role": "assistant", "content": "Hello, how can I help you?"}
]}
```

ShareGPT `from` / `value` fields are also supported.

**Instruction format**:

```json
{"instruction": "Explain overfitting", "input": "for beginners", "output": "Overfitting is memorizing the training set."}
```

Single-turn `input` / `output` records are also supported (`input` is used directly as the user question):

```json
{"input": "Please continue this short story: once upon a time there was a little cat...", "output": "...it learned to share."}
```

Convert:

```bat
uv run python scripts\convert_dataset.py --stage sft --input data\raw\_source\sft.jsonl
```

Force a format:

```bat
uv run python scripts\convert_dataset.py --stage sft --input sft.jsonl --format instruction
```

Default output: `data/raw/sft.jsonl`.

### 4.3 DPO

Supported:

- `{"prompt": "...", "chosen": "...", "rejected": "..."}`
- `{"input": "...", "chosen": "...", "rejected": "..."}` (`input` as the prompt)
- `{"chosen": [...], "rejected": [...]}` full conversations
- legacy format `{"conversations": [...], "chosen": "...", "rejected": "..."}`

In `prompt-response`, chosen/rejected should be strings; if they are full message lists, use the `conversations` format (auto detects it).

Convert:

```bat
uv run python scripts\convert_dataset.py --stage dpo --input data\raw\_source\pairs.jsonl
```

Default output: `data/raw/dpo.jsonl`.

### 4.4 Common parameters

| Parameter | Effect |
|---|---|
| `--output` | specify the output path |
| `--config user_config.yaml` | specify the config file; the default output name is read from `data.files` |
| `--limit 10000` | keep at most this many records |
| `--shuffle` | shuffle samples; uses memory |
| `--seed 42` | shuffle random seed |
| `--dedupe` | deduplicate by the normalized full sample |
| `--min-chars 20` | filter out samples that are too short |
| `--dry-run` | only count; do not write files |
| `--strict` | fail immediately on the first invalid sample |
| `--force` | allow overwriting an existing output |
| `--report stats.json` | write statistics to JSON |

Recommended: run a dry run first:

```bat
uv run python scripts\convert_dataset.py --stage sft --input sft.jsonl --dedupe --dry-run
```

After confirming that the "read / selected / skipped" counts look reasonable, remove `--dry-run` and write for real.

### 4.5 What the converter does

- unifies role names: `human` / `gpt` / `bot` etc. map to `user` / `assistant`;
- strips leading and trailing whitespace from message content and drops empty messages;
- checks that the last message is assistant;
- checks that the DPO prompts on both sides match;
- deduplicates with `--dedupe`;
- truncates with `--limit`;
- atomic writes: write a `.tmp` file first, then replace the target on success.

The converter does **not**:

- strip HTML;
- perform PII detection;
- perform language detection;
- make license judgments.

These must be handled during the raw-data cleaning stage.

---

## 5. Preprocessing: process only the stages you need

Full preprocessing:

```bat
uv run MiniLLM-Lab prepare
```

### No real data? Run the full pipeline with a synthetic corpus first

```bat
uv run MiniLLM-Lab prepare --synthetic
```

This generates three toy corpora of a few hundred KB on the fly (written to `data/raw/synthetic/`, never overwriting real data)
and then preprocesses them as usual. The corpus is a Chinese "weather broadcast" mini-world:

| Stage | Content |
|---|---|
| pretrain | combinations of short sentences (city, day, weather, temperature) |
| sft | a weather question followed by a complete answer |
| dpo | for the same prompt, a complete answer (chosen) vs. a perfunctory answer (rejected) |

Example generated lines:

```text
pretrain:  北京 今天 晴 气温 二十 度
sft:       北京今天天气怎么样？ → 北京今天晴，气温二十度。
dpo:       chosen 北京今天晴，气温二十度。 vs. rejected 不知道。
```

Generation is deterministic (default `--synthetic-seed 42`), so the same arguments always yield the same files.
It is suitable for verifying the environment, running through `pretrain → SFT → DPO`, or demonstrating the training process to students;
for real results, still use the full corpus.

Preprocess only pretraining data:

```bat
uv run MiniLLM-Lab prepare --stages pretrain
```

Preprocess pretraining + SFT:

```bat
uv run MiniLLM-Lab prepare --stages pretrain,sft
```

You can also separate stages with spaces:

```bat
uv run MiniLLM-Lab prepare --stages pretrain sft
```

Use only local files and do not access the network:

```bat
uv run MiniLLM-Lab prepare --stages pretrain --offline
```

`--stages` only processes and validates the selected stages; unselected stages are not read and their files are not required to exist.

The setup scripts also support stage selection:

```bat
setup.bat -WithData -Stages pretrain,sft
```

```bash
./setup-linux.sh --with-data --stages pretrain,sft   # Linux
./setup-macos.sh --with-data --stages pretrain,sft   # macOS
```

### 5.1 Dataset size profiles

The config option `training.dataset_size` controls:

| Profile | pretrain | sft | dpo |
|---|---|---|---|
| `miniature` | first 10,000 rows | first 5,000 rows | first 1,000 rows |
| `standard` | full dataset | full dataset | full dataset |

Note: `miniature` takes **the first N rows in file order**, not a random sample. When preparing a small sample, it is recommended to shuffle and truncate in the conversion stage with `--shuffle --limit`.

### 5.2 Sequence length

Each stage's sequence length comes from the config:

```yaml
training:
  pretrain:
    seq_len: 512
  sft:
    seq_len: 512
  dpo:
    seq_len: 512
```

`prepare` treats these values as **upper bounds**: each sample is stored at its own actual length (flat tokens + `*_offsets.bin` index),
and padding is deferred to the batch stage, which pads to the longest sample in the batch, so disk and compute are not wasted on padding.
In the meta file, `seq_len` is the token count of the longest sample in this dataset, and `configured_seq_len` is the configured upper bound.

If the configured value becomes smaller at training time (a smaller `seq_len`), the data becomes unusable and must be preprocessed again; if the configured value becomes larger, the old data can still be used.

### 5.3 Training / validation split

`prepare` deterministically splits off 5% as the validation set using the sha256 of **the content that actually enters training** (the token sequence):

- repeating the run on the same data gives the same split;
- the split is independent of order within the file;
- duplicate samples (the same content) necessarily land in the same split, and cannot be half in train and half in val;
- each stage generates its own `*_val_indices.bin`;
- training reads the complement, and evaluation reads the validation set.

You do not need to split training and validation sets yourself beforehand.

**Data fingerprints and recovery**: besides shape and tokenizer fingerprints, `{stage}_meta.json` also records the **sha256 of the raw jsonl**
(`source_fingerprint`). A checkpoint's data fingerprint is determined by the meta, so:

- after re-running `prepare` on different data, the old checkpoint's compatibility check fails,
  and training will not quietly continue on old weights with new data;
- to include the preprocessed artifacts themselves in the fingerprint, set `data.fingerprint_mode` to `content`.

### 5.4 Output files

After preprocessing, `data/processed/` contains:

```text
pretrain_input_ids.bin
pretrain_labels.bin
pretrain_offsets.bin
pretrain_lengths.bin
pretrain_val_indices.bin
pretrain_meta.json

sft_input_ids.bin
sft_labels.bin
sft_offsets.bin
sft_lengths.bin
sft_val_indices.bin
sft_meta.json

dpo_chosen_input_ids.bin
dpo_chosen_labels.bin
dpo_chosen_offsets.bin
dpo_rejected_input_ids.bin
dpo_rejected_labels.bin
dpo_rejected_offsets.bin
dpo_lengths.bin
dpo_val_indices.bin
dpo_meta.json
```

`*_input_ids.bin` / `*_labels.bin` are **flat** token streams, and `*_offsets.bin` (uint32, length count+1)
gives each sample's range: sample i = `[offsets[i], offsets[i+1])`. This way disk space counts only effective tokens, and padding is filled at the batch stage to the longest sample in the batch.

These files are derived data; they can be deleted and regenerated at any time, and should not be committed to Git.

---

## 6. Check and train

After preprocessing, check first:

```bat
uv run MiniLLM-Lab ready --stage pretrain
```

Then train:

```bat
uv run MiniLLM-Lab train pretrain
uv run MiniLLM-Lab train sft
uv run MiniLLM-Lab train dpo
```

Evaluate:

```bat
uv run MiniLLM-Lab evaluate pretrain --output-dir runs/evaluation
```

If `ready` fails, read the remediation it reports first and do not start training directly.

---

## 7. Data quality checklist

When preparing data, confirm each item:

- [ ] the license allows training and redistribution
- [ ] personal information and sensitive content have been removed
- [ ] HTML, navigation bars, ads, and garbled text have been removed
- [ ] near-duplicate detection has been performed
- [ ] very short texts, empty texts, and template replies have been filtered out
- [ ] there is no leakage between the training and validation sets
- [ ] the data language matches the tokenizer
- [ ] the source, date, count, and cleaning rules have been recorded
- [ ] a raw-data checksum has been kept

### 7.1 About the tokenizer

The project uses the tokenizer under `llm_lab/model/` by default. It determines:

- vocabulary size;
- BOS / EOS / PAD symbols;
- chat template;
- model Embedding dimensions.

If you change the tokenizer, you must update the model config's `vocab_size` at the same time and retrain; changing only the data without changing the tokenizer is safe.

### 7.2 About evaluation contamination

The validation set is split by `prepare` from the same dataset. If you evaluate the model on a public benchmark, make sure the benchmark questions do not appear in the training data.

---

## 8. Data card template

Keeping a data card for each dataset is recommended:

```text
Dataset name:
Version / date:
Source URL:
License:
Raw rows:
Cleaned rows:
Language:
Field mapping:
Deduplication:
PII handling:
Filter rules:
Train/validation split:
File SHA256:
Notes:
```

Data cards can be kept alongside the raw data, but do not commit original text containing private information or license-restricted content.

---

## 9. FAQ

### Q1: `prepare` reports that `data/raw/sft.jsonl` is missing

You prepared only pretraining data, but by default all three stages are processed. You can:

```bat
uv run MiniLLM-Lab prepare --stages pretrain
```

Or make sure `data.auto_download: true` and the network is reachable so missing built-in files are downloaded automatically; or supply the missing SFT file manually.

### Q2: I only want to train SFT; do I still need pretraining data?

No. `prepare --stages sft` processes only SFT; however, training SFT usually requires a pretraining checkpoint.

### Q3: Auto-download failed

Check:

- whether ModelScope or Hugging Face is reachable;
- whether `data.auto_download` is `true` in `user_config.yaml`;
- whether `--offline` was used;
- whether the target `data/files` directory is writable and has enough disk space.

If `LLM_LAB_DATASET_ID` is set, the program downloads from that ModelScope dataset instead and expects file names matching `data.files` and field formats from section 2. Otherwise download it and process it with the converter.

### Q4: The converted sample count dropped

Common reasons:

- empty texts were skipped;
- message roles are not in the supported list;
- the last message is not assistant;
- the DPO prompts on both sides do not match;
- `--min-chars` filtered out short samples;
- `--dedupe` removed duplicate samples.

Use `--dry-run` to see the distribution of skip reasons.

### Q5: The `miniature` profile has too little data or an uneven distribution

It takes the first N rows in file order. Shuffle first during conversion:

```bat
uv run python scripts\convert_dataset.py --stage sft --input sft.jsonl --shuffle --limit 5000 --seed 42
```

### Q6: Can I commit `data/raw`?

Not recommended. Training data is usually large, may contain private information, or may be license-restricted. The repository already ignores the entire `data/` directory via `.gitignore` (real corpora are gigabytes in size; committing them would make clones unmanageably large).

---

## 10. Related documents

- First-run order: [first-run-guide.en.md](first-run-guide.en.md)
- Common problems: [faq.en.md](faq.en.md)
- Deployment and offline mode: [deployment.en.md](deployment.en.md)
- Training architecture: [architecture.en.md](architecture.en.md)
