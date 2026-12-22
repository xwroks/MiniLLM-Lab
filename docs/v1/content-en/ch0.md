---
id: ch0
order: 0
number: '01'
section: Getting Started
title: What AI Is
nav_title: What Is AI
subtitle: From programs and machine learning to language models
level: Beginner
path: Main track
math_level: 0
code_level: 0
visual_min: 3
practice_min: 3
archetype: onboarding
duration: 10
prereq: []
objectives:
- Distinguish ordinary programs from machine learning, and explain which category large language models belong to
- Explain how "predicting the next token" produces complete text
- Know what a token is and what training and inference are
objective_exercises:
- [1]
- [2]
- [3]

labs: []
commands:
- uv run python quickstart.py
format: markdown---

### Start with an analogy

        
When you use a calculator for 1+1, it always equals 2: this is an **ordinary program**, where a person hardcodes the rules and the machine just executes them.

        
But if you show a machine ten thousand photos of cats, it works out for itself the pattern "cats have pointed ears, whiskers, and four legs." Show it a new photo, and it can decide "this is a cat": this is **machine learning**, where the machine finds patterns in data on its own.

        
A large language model is one kind of machine learning: show it enormous amounts of text, and it learns for itself "what character should come next," so it can chat, write articles, and write code.

        
### What are we actually talking about?

        
From largest to smallest, these concepts are not parallel; they contain one another layer by layer. But AI is not only machine learning:

<div class="figure" id="ai-family-tree">
<svg class="family-tree-wide" style="max-width:980px" viewBox="0 0 980 620" xmlns="http://www.w3.org/2000/svg" role="img" data-static="true" aria-label="AI family tree: artificial intelligence contains rule-based systems and machine learning; machine learning contains traditional machine learning and deep learning; deep learning contains other network architectures and large language models">
  <title>AI family tree: AI → rule-based systems / machine learning → traditional ML / deep learning → large language models</title>
  <style>@media (prefers-reduced-motion: reduce) { }</style>
  <defs>
    <marker id="family-arrow" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto"><path d="M0,0 L8,4 L0,8 Z" fill="#64748B"/></marker>
    <marker id="family-arrow-hot" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto"><path d="M0,0 L8,4 L0,8 Z" fill="#EA580C"/></marker>
  </defs>
  <text x="490" y="30" text-anchor="middle" font-size="20" font-weight="700" fill="#1A1F2E">The AI Family Tree: four concepts are nested, not parallel</text>
  <text x="490" y="54" text-anchor="middle" font-size="14.5" fill="#5A6172">The further right, the more specific; large language models are just one branch of deep learning</text>
  <rect x="30" y="142" width="190" height="100" rx="12" fill="#EFF6FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="125" y="163" text-anchor="middle" font-size="18" font-weight="700" fill="#1D4ED8"><tspan x="125" dy="0">Artificial</tspan><tspan x="125" dy="20">Intelligence (AI)</tspan></text>
  <text x="125" y="203" text-anchor="middle" font-size="14.5" fill="#475569">Makes machines act smart</text>
  <text x="125" y="224" text-anchor="middle" font-size="14" fill="#64748B">Umbrella term · broadest</text>
  <rect x="275" y="90" width="200" height="90" rx="10" fill="#F8FAFC" stroke="#94A3B8" stroke-width="1.8" stroke-dasharray="5 4"/>
  <text x="375" y="121" text-anchor="middle" font-size="16.5" font-weight="700" fill="#334155">Rule-based systems</text>
  <text x="375" y="145" text-anchor="middle" font-size="14.5" fill="#475569">No learning; if/else by hand</text>
  <text x="375" y="168" text-anchor="middle" font-size="14" fill="#64748B">e.g. calculator, expert systems</text>
  <rect x="275" y="200" width="200" height="100" rx="10" fill="#ECFEFF" stroke="#0891B2" stroke-width="2"/>
  <text x="375" y="222" text-anchor="middle" font-size="18" font-weight="700" fill="#0E7490"><tspan x="375" dy="0">Machine</tspan><tspan x="375" dy="19">Learning (ML)</tspan></text>
  <text x="375" y="258" text-anchor="middle" font-size="14.5" fill="#475569">Finds patterns in data</text>
  <text x="375" y="280" text-anchor="middle" font-size="14" fill="#64748B">Tunes parameters, not rules</text>
  <rect x="530" y="90" width="190" height="90" rx="10" fill="#F0FDFA" stroke="#14B8A6" stroke-width="2"/>
  <text x="625" y="113" text-anchor="middle" font-size="16.5" font-weight="700" fill="#0F766E">Traditional ML</text>
  <text x="625" y="133" text-anchor="middle" font-size="14.5" fill="#475569">SVM / decision trees / KNN</text>
  <text x="625" y="151" text-anchor="middle" font-size="14" fill="#64748B"><tspan x="625" dy="0">Handcrafted features +</tspan><tspan x="625" dy="17">shallow models</tspan></text>
  <rect x="530" y="317" width="190" height="100" rx="10" fill="#F5F3FF" stroke="#7C3AED" stroke-width="2"/>
  <text x="625" y="349" text-anchor="middle" font-size="18" font-weight="700" fill="#6D28D9">Deep Learning (DL)</text>
  <text x="625" y="373" text-anchor="middle" font-size="14.5" fill="#475569">Multilayer neural networks</text>
  <text x="625" y="396" text-anchor="middle" font-size="14" fill="#64748B">Learns features by itself</text>
  <rect x="790" y="220" width="160" height="90" rx="10" fill="#FAF5FF" stroke="#A78BFA" stroke-width="1.8"/>
  <text x="870" y="253" text-anchor="middle" font-size="14.5" font-weight="700" fill="#6D28D9">CNN / RNN / …</text>
  <text x="870" y="278" text-anchor="middle" font-size="14" fill="#64748B">Other architectures</text>
  <rect x="790" y="414" width="160" height="110" rx="10" fill="#FFF7ED" stroke="#EA580C" stroke-width="2.5"/>
  <text x="870" y="435" text-anchor="middle" font-size="16" font-weight="700" fill="#C2410C"><tspan x="870" dy="0">Large Language</tspan><tspan x="870" dy="18">Model (LLM)</tspan></text>
  <text x="870" y="475" text-anchor="middle" font-size="14" fill="#475569">GPT / Gemini</text>
<text x="870" y="494" text-anchor="middle" font-size="14" fill="#475569">DeepSeek / GLM</text>
  <text x="870" y="512" text-anchor="middle" font-size="14" font-weight="700" fill="#C2410C">What you're learning</text>
  <polyline points="220,192 247,192 247,135 272,135" fill="none" stroke="#64748B" stroke-width="1.8" data-fixed="true" marker-end="url(#family-arrow)"/>
  <polyline points="220,192 247,192 247,250 272,250" fill="none" stroke="#64748B" stroke-width="1.8" data-fixed="true" marker-end="url(#family-arrow)"/>
  <polyline points="475,250 502,250 502,135 527,135" fill="none" stroke="#64748B" stroke-width="1.8" data-fixed="true" marker-end="url(#family-arrow)"/>
  <polyline points="475,250 502,250 502,367 527,367" fill="none" stroke="#64748B" stroke-width="1.8" data-fixed="true" marker-end="url(#family-arrow)"/>
  <polyline points="720,367 755,367 755,265 787,265" fill="none" stroke="#64748B" stroke-width="1.8" data-fixed="true" marker-end="url(#family-arrow)"/>
  <polyline points="720,367 755,367 755,469 787,469" fill="none" stroke="#EA580C" stroke-width="2.4" data-fixed="true" marker-end="url(#family-arrow-hot)"/>
  <line x1="30" y1="555" x2="950" y2="555" stroke="#E2E8F0" stroke-width="1"/>
  <text x="490" y="580" text-anchor="middle" font-size="15" font-weight="700" fill="#334155">Hierarchy: AI contains ML; ML contains DL; DL contains LLMs</text>
  <text x="490" y="604" text-anchor="middle" font-size="14.5" fill="#64748B">Note: AI is more than ML; ML is more than deep learning.</text>
</svg>
<svg class="family-tree-narrow" style="max-width:360px" viewBox="0 0 340 735" xmlns="http://www.w3.org/2000/svg" role="img" data-static="true" aria-label="AI family tree (mobile): artificial intelligence contains rule-based systems and machine learning; machine learning contains traditional machine learning and deep learning; deep learning contains other network architectures and large language models">
  <title>AI family tree: mobile version</title>
  <style>@media (prefers-reduced-motion: reduce) { }</style>
  <defs>
    <marker id="family-arrow-narrow" markerWidth="7" markerHeight="7" refX="6" refY="3.5" orient="auto"><path d="M0,0 L7,3.5 L0,7 Z" fill="#94A3B8"/></marker>
    <marker id="family-arrow-narrow-hot" markerWidth="7" markerHeight="7" refX="6" refY="3.5" orient="auto"><path d="M0,0 L7,3.5 L0,7 Z" fill="#EA580C"/></marker>
  </defs>
  <text x="170" y="24" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">The AI Family Tree</text>
  <text x="170" y="44" text-anchor="middle" font-size="14" fill="#5A6172">Four nested concepts, not four parallel terms</text>
  <rect x="20" y="62" width="300" height="68" rx="10" fill="#EFF6FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="170" y="89" text-anchor="middle" font-size="18" font-weight="700" fill="#1D4ED8">Artificial Intelligence (AI)</text>
  <text x="170" y="111" text-anchor="middle" font-size="14" fill="#475569">Makes machines act smart · umbrella term</text>
  <rect x="60" y="150" width="260" height="58" rx="8" fill="#F8FAFC" stroke="#94A3B8" stroke-width="1.6" stroke-dasharray="5 4"/>
  <text x="75" y="174" font-size="15" font-weight="700" fill="#334155">Rule-based (no learning)</text>
  <text x="75" y="195" font-size="14" fill="#64748B">Humans write if/else; e.g. calculator</text>
  <rect x="60" y="230" width="260" height="64" rx="8" fill="#ECFEFF" stroke="#0891B2" stroke-width="2"/>
  <text x="75" y="257" font-size="17" font-weight="700" fill="#0E7490">Machine Learning (ML)</text>
  <text x="75" y="279" font-size="14" fill="#475569">Learns from data; tunes parameters</text>
  <rect x="100" y="315" width="220" height="58" rx="8" fill="#F0FDFA" stroke="#14B8A6" stroke-width="2"/>
  <text x="115" y="339" font-size="15" font-weight="700" fill="#0F766E">Traditional ML</text>
  <text x="115" y="360" font-size="14" fill="#64748B">SVM / decision trees / KNN</text>
  <rect x="100" y="395" width="220" height="64" rx="8" fill="#F5F3FF" stroke="#7C3AED" stroke-width="2"/>
  <text x="115" y="422" font-size="17" font-weight="700" fill="#6D28D9">Deep Learning (DL)</text>
  <text x="115" y="444" font-size="14" fill="#475569">Deep nets auto-learn features</text>
  <rect x="140" y="480" width="180" height="58" rx="8" fill="#FAF5FF" stroke="#A78BFA" stroke-width="1.8"/>
  <text x="155" y="504" font-size="14.5" font-weight="700" fill="#6D28D9">CNN / RNN / …</text>
  <text x="155" y="525" font-size="14" fill="#64748B">Other architectures</text>
  <rect x="140" y="560" width="180" height="100" rx="8" fill="#FFF7ED" stroke="#EA580C" stroke-width="2.5"/>
  <text x="155" y="578" font-size="16" font-weight="700" fill="#C2410C"><tspan x="155" dy="0">Large Language</tspan><tspan x="155" dy="18">Model (LLM)</tspan></text>
  <text x="155" y="614" font-size="14" fill="#475569">GPT / Gemini</text>
  <text x="155" y="631" font-size="14" fill="#475569">DeepSeek / GLM / Kimi</text>
  <text x="155" y="649" font-size="14" font-weight="700" fill="#C2410C">What you're learning</text>
  <line x1="40" y1="130" x2="40" y2="262" stroke="#94A3B8" stroke-width="1.6"/>
  <line x1="40" y1="179" x2="57" y2="179" stroke="#94A3B8" stroke-width="1.6" marker-end="url(#family-arrow-narrow)"/>
  <line x1="40" y1="262" x2="57" y2="262" stroke="#94A3B8" stroke-width="1.6" marker-end="url(#family-arrow-narrow)"/>
  <line x1="70" y1="294" x2="70" y2="427" stroke="#94A3B8" stroke-width="1.6"/>
  <line x1="70" y1="344" x2="97" y2="344" stroke="#94A3B8" stroke-width="1.6" marker-end="url(#family-arrow-narrow)"/>
  <line x1="70" y1="427" x2="97" y2="427" stroke="#94A3B8" stroke-width="1.6" marker-end="url(#family-arrow-narrow)"/>
  <line x1="105" y1="459" x2="105" y2="610" stroke="#94A3B8" stroke-width="1.6"/>
  <line x1="105" y1="509" x2="137" y2="509" stroke="#94A3B8" stroke-width="1.6" marker-end="url(#family-arrow-narrow)"/>
  <line x1="105" y1="610" x2="137" y2="610" stroke="#EA580C" stroke-width="2.2" marker-end="url(#family-arrow-narrow-hot)"/>
  <line x1="20" y1="675" x2="320" y2="675" stroke="#E2E8F0" stroke-width="1"/>
  <text x="170" y="700" text-anchor="middle" font-size="14" font-weight="700" fill="#334155">AI is more than ML; ML is more than DL.</text>
  <text x="170" y="720" text-anchor="middle" font-size="14" fill="#64748B">Lower = more specific; LLMs at the bottom.</text>
</svg>
<p class="figure-caption"><strong>Figure 1-1</strong> The AI family tree: AI contains rule-based systems and machine learning; machine learning contains traditional machine learning and deep learning; large language models are one branch of deep learning. Once you see the branching relationships, you will no longer treat "AI, machine learning, deep learning, and large language models" as four parallel terms.</p>
</div>
        
**The essence of a large language model in one sentence**: give it the text that comes before. It predicts what the next token (the smallest unit of text, roughly a character or a word piece) is most likely to be. Predict repeatedly, and it generates a complete passage.

        
For example, with the input "The weather today is really", the model computes probabilities for the next token (shown here at the word level): "nice" 60%, "hot" 20%, "cold" 5%, and so on. It picks the highest-probability "nice"; the input becomes "The weather today is really nice", and it guesses the next token again.

        
### Three keywords: token, training, inference

- **Token**: the smallest unit of text that a model reads and writes, not the same as a character. In Chinese, one token may be a character or a word; in English, it may be only part of a word. Context windows, billing, and truncation all count tokens. For tokenization details, see <a href="ch16.html">Chapter 19: Tokenizers and Vocabulary</a>.
- **Training**: repeatedly practicing "predict the next token" on large amounts of text, computing the loss, backpropagating, and updating parameters. Training changes the model's parameters.
- **Inference**: after training is complete, using the fixed parameters to generate output from an input. Inference does not change parameters; it only repeats forward computation. Everyday chatting and API calls are both inference.

In one line: training "changes the parameters," inference "uses the parameters," and a token is the unit of text both work with.

### A 3-minute math primer

        
Don't panic: you do not need to do the math yourself, just know what these words mean:

        
- **Vector**: a string of numbers. For example, [0.2, -0.5, 0.8] is a 3-dimensional vector. In a large language model, a word is represented by a string of numbers; the more numbers there are, the finer the description.
- **Matrix**: a table of numbers. A vector is one row; a matrix is many rows. The "parameters" in a model are one big matrix.
- **Similarity**: how "alike" two vectors are. Words with similar meanings have vectors pointing in similar directions, so their similarity is high.
- **Gradient**: imagine walking down a mountain blindfolded, feeling around with your feet to find the steepest uphill direction. The gradient points in the steepest uphill direction; the negative gradient is downhill. A model updates its parameters along the negative gradient, so it knows which way to adjust.
- **Loss**: how much the model's prediction is wrong. The larger the loss, the worse the error; training is about finding a way to make the loss smaller and smaller.

        
### Setting up the environment

        
Before you start, open the terminal for your platform:

        
1. **Windows: Command Prompt (cmd)**. Press `Win + X` and select "Terminal" or "Command Prompt" to open it. The project scripts are native `.bat` files, so you can run them directly.
2. **Linux: terminal (bash/zsh)**. The project provides `setup-linux.sh`; make it executable before the first run.
3. **macOS: terminal (bash/zsh)**. The project provides `setup-macos.sh`; only Apple Silicon (arm64) + macOS 11+ is supported.

        
First confirm that `uv` is installed on your computer (this project uses it to manage Python and dependencies). If not, install it once from `https://astral.sh/uv` by following the prompts in `setup.bat` on Windows, `setup-linux.sh` on Linux, or `setup-macos.sh` on macOS. Then enter the project directory and run the script for your platform:

```text
:: Windows
cd your-project-path (for example D:\AIProjects\Projects\MiniLLM-Lab)
setup.bat -WithData

# Linux
cd your-project-path
chmod +x setup-linux.sh
./setup-linux.sh --with-data

# macOS (Apple Silicon, CPU)
cd your-project-path
chmod +x setup-macos.sh
./setup-macos.sh --with-data
```
        
These platform scripts do everything automatically: locate uv → install Python 3.12 with uv → sync locked dependencies → download and preprocess training data → run the environment checkup and pretraining readiness check. Rerunning them is safe.

> **macOS note**: only Apple Silicon (arm64) + macOS 11 or later is supported; PyTorch is installed from PyPI as CPU wheels, and the project does not integrate MPS, so it actually runs on the CPU. `setup-macos.sh` automatically allows the CPU fallback; Intel Macs are outside the supported range.

<div class="callout callout-warning" style="margin-top:12px">
<div class="callout-title">No extra terminal policy setup needed</div>
          <p style="margin:0">Batch scripts are executed directly by <span class="inline-code">cmd</span>, so you do not need to change the script execution policy. If it reports that <span class="inline-code">uv</span> cannot be found, install it as prompted and rerun <span class="inline-code">setup.bat</span>; if you want to skip the data download for now, remove <span class="inline-code">-WithData</span> and run <span class="inline-code">uv run MiniLLM-Lab prepare</span> before formal training. On Linux/macOS, remove <span class="inline-code">--with-data</span> accordingly, and run <span class="inline-code">chmod +x setup-linux.sh setup-macos.sh</span> before the first run.</p>
        </div>

#### Minimum and recommended configurations

Hardware requirements vary a lot by goal: to run concept experiments, an ordinary laptop is enough; to run the full pretraining → SFT → DPO pipeline, an NVIDIA GPU is recommended. The values in the table come from the project's own gates and automatic profile rules; after setup, you can check them with `uv run MiniLLM-Lab doctor`.

| Item | Minimum (concept / teaching experiments) | Recommended (full three-stage training) |
|---|---|---|
| Operating system | Windows 10/11, x86_64 Linux (Bash 3.2+), or Apple Silicon macOS 11+ (Bash 3.2+) | Same as left |
| Python | 3.10 – 3.14 | 3.12 (script default) |
| GPU | Not required; on Windows/Linux without an NVIDIA GPU it falls back to CPU + fp32, and macOS always uses CPU | NVIDIA discrete GPU, starting at 8GB VRAM; 12/16/24GB is better (macOS does not support CUDA) |
| VRAM | 4GB with a GPU, automatically entering the `minimal` profile | 8GB enters `balanced`; above 8GB automatically enters `throughput` |
| Driver | — | NVIDIA driver ≥ 570 (CUDA 12.8 / cu128); no driver is needed on macOS |
| CUDA Toolkit | No separate installation needed | Same as left; the cu128 wheel bundles the runtime |
| Free disk space | 15GB (`miniature` dataset) | 40GB (`standard` full dataset) |
| System memory | No hard threshold set by the project | Not quantified; reserve according to data scale |

<div class="callout callout-warning" style="margin-top:12px">
<div class="callout-title">Limits of the minimum configuration</div>
          <p style="margin:0">The CPU can only run small-scale experiments such as <span class="inline-code">quickstart.py</span> and <span class="inline-code">labs/</span>; formal training's <span class="inline-code">MiniLLM-Lab ready</span> requires usable CUDA by default, and CPU use requires explicitly adding <span class="inline-code">--allow-cpu</span>. The 4GB VRAM profile exists to ensure that the pipeline can start; the project has not yet done throughput acceptance testing on a physical 4GB GPU.</p>
        </div>

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
            Run it: environment check (run after setup.bat finishes)
          </div>
```text
uv run MiniLLM-Lab doctor
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">This is the project's built-in environment checkup command. It prints Python/PyTorch versions, GPU model, VRAM, CUDA availability, and a VRAM budget table for pretrain/sft/dpo (suggested micro_batch, estimated VRAM, and safety status). If it shows CUDA available and a GPU model, the environment is ready. If no NVIDIA GPU is detected, it automatically falls back to CPU (much slower) and prints a prominent warning.</p>
          <p style="margin-top:8px;font-size:13px;color:var(--text-muted)"><strong>Expected output (key parts):</strong><br>[PASS] python: Python 3.12.x (Windows)<br>[PASS] dependency.torch: torch x.x.x<br>[PASS] hardware.cuda: NVIDIA GeForce RTX xxxx, x.x GB VRAM<br>Result: READY<br>[pretrain] micro_batch_size: xx / Estimated total VRAM: xx.xx GB ✅ safe<br>[sft] ...<br>[dpo] ...</p>
          <p style="margin-top:6px;font-size:13px;color:var(--text-secondary)">Note: `doctor` only checks the environment and VRAM, not data. To confirm that pretraining data is usable, run `uv run MiniLLM-Lab ready --stage pretrain`; it will additionally print `[PASS] data.pretrain`.</p>
          <p style="margin:0;font-size:14px;color:var(--text-secondary)"></p>
        </div>

<div class="think-box">
<div class="think-box-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:14px;height:14px"><path d="M9 18h6"/><path d="M10 22h4"/><path d="M15.09 14c.18-.98.65-1.74 1.41-2.5A4.65 4.65 0 0 0 18 8 6 6 0 0 0 6 8c0 1 .23 2.23 1.5 3.5A4.61 4.61 0 0 1 8.91 14"/></svg>
            Think it through yourself
          </div>
          <ol>
            <li>What is the difference between a large language model and a search engine? Why can a large language model "create" new content, while a search engine can only "find" existing content?</li>
            <li>If the model always picks the highest-probability next character, what problems would the generated text have? (Hint: think about diversity.)</li>
          </ol>
        </div>
<div class="code-ref">Corresponding code: setup.bat / setup-linux.sh / setup-macos.sh (one-command environment setup on all three platforms), pyproject.toml (project configuration and dependency list)</div>
<figure style="margin:24px 0;text-align:center">
<img src="../diagrams/learning-map.svg" alt="49-chapter learning roadmap: 10 main-track groups and the Basics volume route" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">10 main-track groups + Basics volume: Getting Started (01–02) → Math Foundations (03–06) → Neural Networks (07–11) → Language Model Evolution (12–16) → Transformers and Tokenization (17–20) → Training and Inference (21–28, including data engineering and scaling laws) → Landscape and Frontiers (29–30) → Evaluation and Extensions (31–35) → Engineering and Projects (36–38) → MiniLLM-Lab Design and Implementation (39–48). The Basics volume (49) can be read at any time and does not count toward the main-track order.</figcaption>
</figure>

<div class="callout callout-tip">
<div class="callout-title">How to choose a route</div>
          <ul style="margin:0;padding-left:20px;line-height:1.9">
            <li><strong>Main track</strong>: follow the sidebar order 01 → 48, from principles to applications. First-time readers should take this route; read the Basics volume (49) as needed.</li>
            <li><strong>Systems track</strong>: if your goal is to build a training platform, you can enter the engineering parallel track in Chapters 39–48 after finishing Chapter 26 (Inference and Deployment); Chapter 39 (Requirements and Boundaries) starts from requirements and boundaries.</li>
            <li><strong>Application track</strong>: after reading Chapters 29–30, move to Chapters 31–35 (evaluation, LoRA, RAG, Agents, safety), then complete the hands-on project in Chapter 38.</li>
          </ul>
        </div>
## Knowledge Cards

### Card 1: How are AI, machine learning, deep learning, and large language models related?

- **Question**: How are AI, machine learning, deep learning, and large language models related?
- **30-second intuition**: It is like a tree: AI is the trunk, machine learning is the main branch, deep learning is a branch off it, and large language models are the smallest twigs at the end.
- **Look at the figure**: Figure 1-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Draw the tree on paper: AI splits into rule-based systems and machine learning; machine learning splits into traditional machine learning and deep learning; deep learning splits into large language models.
- **One-sentence definition**: AI is the umbrella term; machine learning is the category that learns from data; deep learning is machine learning with multilayer networks; large language models are one kind within it.
- **Common misconception**: Treating a large language model as a database.
- **Check question**: Can you give one example of "hardcoded rules" and one of "learning from data," and say which category large language models belong to?

### Card 2: What is the difference between hardcoded rules and learning from data?

- **Question**: What is the difference between hardcoded rules and learning from data?
- **30-second intuition**: Rules are like a handwritten recipe with fixed steps; learning is like watching many cooking videos and working out the heat on your own.
- **Look at the figure**: Figure 1-2. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Use if rules and samples, respectively, to decide "is this email spam?"
- **One-sentence definition**: A rule-based system has its decision conditions written by humans; a learning system tunes parameters from samples; large language models belong to the latter.
- **Common misconception**: Using "it understands" to explain everything.
- **Check question**: Can you explain in your own words how "predicting the next token" becomes a complete answer?

### Card 3: Why can next-token prediction generate a whole passage?

- **Question**: Why can next-token prediction generate a whole passage?
- **30-second intuition**: It is like a word-chain game: guess only the next word each time, append it to the end of the sentence, then guess again.
- **Look at the figure**: Figure 1-2. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Given "The weather today is really", continue with three candidate words and compare their probabilities.
- **One-sentence definition**: A language model outputs a probability distribution over the next token, samples one and appends it, and repeats until it stops.
- **Common misconception**: Thinking that training and inference are the same thing.
- **Check question**: Can you distinguish the three terms token, training, and inference, and say at which step each occurs?

## Terminology Cards

- **LLM**: A large language model trained on massive text with Token prediction as its core task. Role: Unifies language understanding, generation, and tool use behind one model interface. [Glossary](../site/en/glossary.html#term-llm)
- **Throughput**: Requests processed or Tokens generated per unit time by a system. Role: Measures overall service capacity and resource utilization. [Glossary](../site/en/glossary.html#term-throughput)
- **Loss**: A scalar measuring the gap between a model's prediction and the target. Role: Gives training an optimizable quantity to reduce. [Glossary](../site/en/glossary.html#term-loss)
- **Inference**: Using a trained model with fixed parameters to predict or generate for new inputs. Role: Turns a trained model into a usable service capability. [Glossary](../site/en/glossary.html#term-inference)
- **Transformer**: A highly parallelizable sequence architecture built around Attention. Role: The shared backbone of modern large language models. [Glossary](../site/en/glossary.html#term-transformer)

## Summary

Artificial intelligence, machine learning, deep learning, and large language models form a nested relationship: a large language model is trained on massive amounts of text, and its essence is repeatedly predicting the next token. It does not store facts; it compresses the statistical patterns of language into its parameters, so it can answer fluently and also fabricate details. Once you understand this, the tokenizer, training, inference, and evaluation covered later all have a place to land.

Compress the main thread of this chapter into four steps (Figure 1-2): **hardcoded rules → learning from data → multilayer neural network → pretrained large model**.

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 240" xmlns="http://www.w3.org/2000/svg" role="img" data-static="true" aria-label="This chapter's main thread in four steps: rules → learning → networks → large model">
  <title>Main thread of this chapter: hardcoded rules → learning from data → multilayer neural network → pretrained large model</title>
  <text x="450" y="30" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">This chapter's main thread: rules → learning → networks → large model</text>
  <rect x="30" y="66" width="165" height="82" rx="9" fill="#EFF6FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="112" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#1D4ED8">Step 1</text>
  <text x="112" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">Hardcoded rules</text>
  <line x1="195" y1="107" x2="255" y2="107" stroke="#64748B" stroke-width="2" marker-end="url(#arr0)"/>
  <rect x="255" y="66" width="165" height="82" rx="9" fill="#ECFEFF" stroke="#0891B2" stroke-width="2"/>
  <text x="337" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#0E7490">Step 2</text>
  <text x="337" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">Learn from data</text>
  <line x1="420" y1="107" x2="480" y2="107" stroke="#64748B" stroke-width="2" marker-end="url(#arr0)"/>
  <rect x="480" y="66" width="165" height="82" rx="9" fill="#F5F3FF" stroke="#7C3AED" stroke-width="2"/>
  <text x="562" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#6D28D9">Step 3</text>
  <text x="562" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">Multilayer network</text>
  <line x1="645" y1="107" x2="705" y2="107" stroke="#64748B" stroke-width="2" marker-end="url(#arr0)"/>
  <rect x="705" y="66" width="165" height="82" rx="9" fill="#FFF7ED" stroke="#EA580C" stroke-width="2"/>
  <text x="787" y="96" text-anchor="middle" font-size="14" font-weight="700" fill="#C2410C">Step 4</text>
  <text x="787" y="122" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1A1F2E">Pretrained LLM</text>
  <defs><marker id="arr0" markerWidth="8" markerHeight="8" refX="7" refY="4" orient="auto"><path d="M0,0 L8,4 L0,8 Z" fill="#64748B"/></marker></defs>
  <text x="450" y="190" text-anchor="middle" font-size="13" fill="#5A6172">If you can retell these four steps in order, you have the backbone of this chapter; return to the text for details.</text>
</svg>
<p class="figure-caption"><strong>Figure 1-2</strong> Chapter main-thread review: rules → learning → networks → large model. Together, the four steps form a roadmap you can retell; if any step is unclear, go back to the matching section.</p>
</div>


## Common Mistakes

- **Treating a large language model as a database.** It does not store the original text; its parameters are compressed statistical patterns. If you ask about a detail absent from training, it will make up a fluent answer.
- **Explaining everything with "it understands."** Predicting the next token is a description of the mechanism; "understanding" is an anthropomorphic label. Mixing them up leads you to misjudge the model's capability boundaries.
- **Thinking training and inference are the same thing.** Training changes parameters; inference does not change parameters, it just repeats forward passes. When something goes wrong in production, first determine which side you are on.
- **Ignoring the difference between tokens and characters.** Context windows, billing, and truncation all count tokens; estimating by character count will systematically underestimate.

## Self-Check

> If you get an item wrong, go back to this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, go back to the "By hand / demo" items.

- [ ] I can give one example each of "hardcoded rules" and "learning from data," and say which category large language models belong to;
- [ ] I can explain in my own words how "predicting the next token" becomes a complete answer;
- [ ] I can distinguish the three terms token, training, and inference, and say at which step each occurs;
- [ ] I can explain why a large language model can "confidently make things up" instead of saying it has no answer when it cannot look it up;
- [ ] I can run `uv run python quickstart.py` and point out which part of the output is the input and which part is generated.

<div class="think-box exercise-box" id="exercises-ch0">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>What is the core difference between an ordinary program and a machine-learning program? Which kind is a large language model?</li>
            <li>Why do we say "the essence of a large language model is predicting the next token"? Does that contradict "understanding language"?</li>
          <li>Run `uv run python quickstart.py`, change the training steps from 200 to 20 and to 500, record the changes in loss and generated text, and explain why doubling the steps does not double the quality.</li></ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>An ordinary program has its rules hardcoded by humans; machine learning finds patterns in data. A large language model is a kind of machine learning / deep learning, trained on massive amounts of text.</li>
              <li>At each generation step, the model computes the probability of the next token from the preceding text. Being able to consistently predict reasonable next tokens shows that the model has compressed language patterns; this is not the same as human understanding, but it is enough for many language tasks.</li>
            <li>At 20 steps the loss is still high, and the output is mostly high-frequency characters and repeated fragments; at 500 steps the loss is lower and the text is more coherent, but the gains diminish and it may even start repeating the training corpus. The reason is that the model quickly fits a limited amount of data, and returns diminish as steps increase; adding more steps shifts toward overfitting. The criterion is validation loss and sample quality, not the number of steps.</li></ol>
          </details>
        </div>
