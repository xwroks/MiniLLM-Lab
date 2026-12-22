---
id: ch1
order: 1
number: '02'
section: Getting Started
title: Your First End-to-End Run
nav_title: First End-to-End Run
subtitle: From environment setup to generating your first sentence
level: Beginner
path: Main track
math_level: 0
code_level: 1
visual_min: 3
practice_min: 3
archetype: onboarding
duration: 25
prereq: []
objectives:
- Run quickstart.py and describe the steps it takes from data to generation
- Read loss and generated samples together to tell whether the model is learning
- Know how the tiny and small presets differ in layers, parameters, time, and VRAM
objective_exercises:
- [4]
- [1]
- [3]

labs: []
commands:
- uv run python quickstart.py
format: markdown---

Don't rush into details. First run the whole pipeline once and get the big picture. The first environment setup takes about 15 minutes; if it is already set up, you can finish in a few minutes.

<div class="callout callout-tip">
<div class="callout-title">No project code yet?</div>
          <p style="margin:0">First clone the course repository, or unzip the ZIP package provided with the course; enter the extracted project root directory, then open a terminal. All commands below run in that directory. Readers who already have the code can start from the next step.</p>
        </div>

<div class="callout callout-tip">
<div class="callout-title">First 60 seconds: run an environment checkup</div>
          <p style="margin:0 0 6px">Open a terminal in the repository root and run the following three commands in order. Each should show a version number or a success message before you continue.</p>
          <p style="margin:0 0 4px"><code>uv --version</code> → you should see a version number such as <code>uv 0.?</code></p>
          <p style="margin:0 0 4px"><code>uv sync</code> → you should see dependency installation/verification finish with no red errors</p>
          <p style="margin:0"><code>uv run python -c "import llm_lab; print('ok')"</code> → it should print <code>ok</code></p>
        </div>

If the first command reports "command not found," install uv first; if `uv sync` hangs, check your network or proxy; if `import llm_lab` fails, confirm that the terminal's current directory is the repository root. The table below covers the 8 most common failures.

| Symptom | Cause | First thing to try |
| --- | --- | --- |
| `uv: command not found` | uv is not installed yet, or PATH has not taken effect | Install uv with the command in the project README, then reopen the terminal |
| `uv sync` hangs / SSL error | Network, proxy, or package index is unreachable | First confirm you can open the package index; on a corporate network, find the proxy address |
| `No module named llm_lab` | Not in the repository root, or dependencies are not installed | `cd` to the repository root, then run `uv sync` |
| `can't open file 'quickstart.py'` | The terminal is not in the project root, or the ZIP extracted into a subdirectory | Use `dir` (Windows) or `ls` (macOS/Linux) to confirm `quickstart.py` is visible in the current directory, then run it |
| `Permission denied` / access denied | The virtual environment or cache directory is not writable, or a file is locked | Retry from your user directory; close the editor or sync drive that is locking the directory |
| `torch` reports CUDA unavailable | No NVIDIA GPU, or the driver does not match | This does not block the tiny runthrough; the CPU can also complete Chapter 2 |
| `WinError 1455` / page file too small | Too many programs are open at once, so memory is insufficient | Close extra browser tabs and rerun |
| Garbled text output | Terminal encoding is not UTF-8 | Switch to Windows Terminal, or run `chcp 65001` |

### Run it: your first quick start

```text
uv run python quickstart.py
```

<div class="callout callout-tip">
<div class="callout-title">What you should see</div>
          <p style="margin:0 0 6px">It first prints hardware information, then training loss (starting around 8 and going down), and finally prints a sentence of English text continued by the model.</p>
          <p style="margin:0">As long as all three appear, the pipeline works; different numbers are normal, since the script fixes <code>seed=42</code>, but different hardware may still produce floating-point differences.</p>
        </div>

        
<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 210" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="quickstart.py four-step pipeline: detect hardware, create model, train 200 steps, generate text; blue arrows connect the four steps">
  <title>quickstart.py four-step pipeline: detect hardware → create model → train 200 steps → generate text</title>
  <style>@media (prefers-reduced-motion: reduce) { }</style>
  <defs>
    <marker id="arrow-ch1-qa" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#3B82F6"/></marker>
  </defs>
  <text x="40" y="30" font-size="16" font-weight="700" fill="#1A1F2E">quickstart.py: run the full pipeline in four steps</text>
  <text x="40" y="50" font-size="14" fill="#5A6172">One command handles detection, modeling, training, and generation in order</text>
  <rect x="30" y="68" width="180" height="92" rx="9" fill="#EEF2FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="120" y="90" text-anchor="middle" font-size="14" fill="#5A6172">Step 1</text>
  <text x="120" y="115" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">Detect hardware</text>
  <text x="120" y="136" text-anchor="middle" font-size="14" fill="#5A6172">GPU, VRAM, acceleration</text>
  <rect x="250" y="68" width="180" height="92" rx="9" fill="#EEF2FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="340" y="90" text-anchor="middle" font-size="14" fill="#5A6172">Step 2</text>
  <text x="340" y="115" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">Create model</text>
  <text x="340" y="136" text-anchor="middle" font-size="14" fill="#5A6172">Mini Transformer</text>
  <rect x="470" y="68" width="180" height="92" rx="9" fill="#EEF2FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="560" y="90" text-anchor="middle" font-size="14" fill="#5A6172">Step 3</text>
  <text x="560" y="115" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">Train 200 steps</text>
  <text x="560" y="136" text-anchor="middle" font-size="14" fill="#5A6172">loss: ~8.7 → below 1</text>
  <rect x="690" y="68" width="180" height="92" rx="9" fill="#EEF2FF" stroke="#3B82F6" stroke-width="2"/>
  <text x="780" y="90" text-anchor="middle" font-size="14" fill="#5A6172">Step 4</text>
  <text x="780" y="115" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">Generate text</text>
  <text x="780" y="136" text-anchor="middle" font-size="14" fill="#5A6172">Prompt → model continues</text>
  <line x1="210" y1="114" x2="250" y2="114" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow-ch1-qa)"/>
  <line x1="430" y1="114" x2="470" y2="114" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow-ch1-qa)"/>
  <line x1="650" y1="114" x2="690" y2="114" stroke="#3B82F6" stroke-width="2.5" marker-end="url(#arrow-ch1-qa)"/>
  <text x="450" y="188" text-anchor="middle" font-size="14" fill="#5A6172">Run: uv run python quickstart.py</text>
</svg>
          <p class="figure-caption"><strong>Figure 2-1</strong> quickstart.py four-step pipeline: detect → create → train → generate</p>
        </div>

        
The program does these things in order:

        
1. **Detect hardware**: print your GPU model, VRAM size, and which acceleration technologies are supported
2. **Create a small model**: a mini Transformer with only a few million parameters
3. **Train for 200 steps**: watch the loss (error) shrink from large to small
4. **Generate text**: the trained model tries to write a sentence

        
### Take a look: what happened?

        
- During training, the `loss` number is dropping, which means the model is "learning" (expected: gradually dropping from ~8.7 to below 1; the script fixes `seed=42`, and a measured 200-step run in this repo ends at about 0.32, with floating-point differences across hardware)
- Finally it generates a simple but coherent passage: this is the basic ability of a large language model (expected: a piece of English text, possibly not fully fluent, but clearly "continuing the sentence")

        
### Take it apart: what is happening inside?

<div class="figure" id="pipeline-loop">
<svg class="pipeline-wide" style="max-width:980px" viewBox="0 0 980 400" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="The full pipeline: text → split into tokens → turn into vectors → Transformer processing → predict the next token → compare with the correct answer and compute error → backpropagate to adjust parameters → repeat">
<title>The full pipeline: one forward pass, one backward pass, then repeat</title>
<defs>
<marker id="pipeline-arrow" markerWidth="7" markerHeight="7" refX="6" refY="3.5" orient="auto"><path d="M0,0 L7,3.5 L0,7 Z" fill="#64748B"/></marker>
<marker id="pipeline-arrow-loop" markerWidth="7" markerHeight="7" refX="6" refY="3.5" orient="auto"><path d="M0,0 L7,3.5 L0,7 Z" fill="#7C3AED"/></marker>
</defs>
<rect x="8" y="52" width="216" height="96" rx="12" fill="#F8FAFC" stroke="#94A3B8" stroke-width="2"/><g class="pipeline-badge"><circle cx="27" cy="71" r="11" fill="#FFFFFF" stroke="#94A3B8" stroke-width="1.5"/><text x="27" y="75" text-anchor="middle" font-size="14.5" font-weight="700" fill="#334155">1</text></g><text x="52" y="80" font-size="16" font-weight="700" fill="#334155">Text</text><text x="24" y="114" font-size="13.5" fill="#475569">Input a sentence or a prompt</text>
<rect x="258" y="52" width="216" height="96" rx="12" fill="#F8FAFC" stroke="#94A3B8" stroke-width="2"/><g class="pipeline-badge"><circle cx="277" cy="71" r="11" fill="#FFFFFF" stroke="#94A3B8" stroke-width="1.5"/><text x="277" y="75" text-anchor="middle" font-size="14.5" font-weight="700" fill="#334155">2</text></g><text x="302" y="80" font-size="16" font-weight="700" fill="#334155">Split into tokens</text><text x="274" y="114" font-size="13.5" fill="#475569">Split into pieces by vocabulary</text>
<rect x="508" y="52" width="216" height="96" rx="12" fill="#EFF6FF" stroke="#3B82F6" stroke-width="2"/><g class="pipeline-badge"><circle cx="527" cy="71" r="11" fill="#FFFFFF" stroke="#3B82F6" stroke-width="1.5"/><text x="527" y="75" text-anchor="middle" font-size="14.5" font-weight="700" fill="#1D4ED8">3</text></g><text x="552" y="80" font-size="16" font-weight="700" fill="#1D4ED8">Turn into vectors</text><text x="524" y="114" font-size="13.5" fill="#475569">Embedding: look up the vector</text>
<rect x="758" y="52" width="216" height="96" rx="12" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/><g class="pipeline-badge"><circle cx="777" cy="71" r="11" fill="#FFFFFF" stroke="#4F46E5" stroke-width="1.5"/><text x="777" y="75" text-anchor="middle" font-size="14.5" font-weight="700" fill="#4338CA">4</text></g><text x="802" y="80" font-size="16" font-weight="700" fill="#4338CA">Transformer layers</text><text x="774" y="114" font-size="13.5" fill="#475569">Attention + FFN, layer by layer</text>
<rect x="758" y="206" width="216" height="96" rx="12" fill="#ECFEFF" stroke="#0891B2" stroke-width="2"/><g class="pipeline-badge"><circle cx="777" cy="225" r="11" fill="#FFFFFF" stroke="#0891B2" stroke-width="1.5"/><text x="777" y="229" text-anchor="middle" font-size="14.5" font-weight="700" fill="#0E7490">5</text></g><text x="802" y="234" font-size="16" font-weight="700" fill="#0E7490">Predict next token</text><text x="774" y="268" font-size="13.5" fill="#475569">Probability over vocabulary</text>
<rect x="508" y="206" width="216" height="96" rx="12" fill="#FFF7ED" stroke="#EA580C" stroke-width="2"/><g class="pipeline-badge"><circle cx="527" cy="225" r="11" fill="#FFFFFF" stroke="#EA580C" stroke-width="1.5"/><text x="527" y="229" text-anchor="middle" font-size="14.5" font-weight="700" fill="#C2410C">6</text></g><text x="552" y="234" font-size="16" font-weight="700" fill="#C2410C">Compare with target</text><text x="524" y="268" font-size="13.5" fill="#475569">Compute error (loss)</text>
<rect x="258" y="206" width="216" height="96" rx="12" fill="#FFF7ED" stroke="#EA580C" stroke-width="2"/><g class="pipeline-badge"><circle cx="277" cy="225" r="11" fill="#FFFFFF" stroke="#EA580C" stroke-width="1.5"/><text x="277" y="229" text-anchor="middle" font-size="14.5" font-weight="700" fill="#C2410C">7</text></g><text x="302" y="234" font-size="16" font-weight="700" fill="#C2410C">Backprop and update</text><text x="274" y="268" font-size="13.5" fill="#475569">Gradients back; update weights</text>
<rect x="8" y="206" width="216" height="96" rx="12" fill="#F5F3FF" stroke="#7C3AED" stroke-width="2"/><g class="pipeline-badge"><circle cx="27" cy="225" r="11" fill="#FFFFFF" stroke="#7C3AED" stroke-width="1.5"/><text x="27" y="229" text-anchor="middle" font-size="14.5" font-weight="700" fill="#6D28D9">8</text></g><text x="52" y="234" font-size="16" font-weight="700" fill="#6D28D9">Repeat</text><text x="24" y="268" font-size="13.5" fill="#475569">Next batch of data, run again</text>
<line x1="227" y1="100" x2="255" y2="100" stroke="#64748B" stroke-width="2" style="animation-delay:0.28s" marker-end="url(#pipeline-arrow)"/>
<line x1="477" y1="100" x2="505" y2="100" stroke="#64748B" stroke-width="2" style="animation-delay:0.56s" marker-end="url(#pipeline-arrow)"/>
<line x1="727" y1="100" x2="755" y2="100" stroke="#64748B" stroke-width="2" style="animation-delay:0.84s" marker-end="url(#pipeline-arrow)"/>
<line x1="755" y1="254" x2="727" y2="254" stroke="#64748B" stroke-width="2" style="animation-delay:1.4s" marker-end="url(#pipeline-arrow)"/>
<line x1="505" y1="254" x2="477" y2="254" stroke="#64748B" stroke-width="2" style="animation-delay:1.68s" marker-end="url(#pipeline-arrow)"/>
<line x1="255" y1="254" x2="227" y2="254" stroke="#64748B" stroke-width="2" style="animation-delay:1.96s" marker-end="url(#pipeline-arrow)"/>
<line x1="866" y1="151" x2="866" y2="202" stroke="#0891B2" stroke-width="2" style="animation-delay:1.12s" marker-end="url(#pipeline-arrow)"/>
<path d="M 116,203 L 116,152" fill="none" stroke="#7C3AED" stroke-width="2" style="animation-delay:2.24s" marker-end="url(#pipeline-arrow-loop)"/>
<text x="128" y="182" font-size="13.5" font-weight="700" fill="#7C3AED">Repeat</text>
<line x1="8" y1="328" x2="972" y2="328" stroke="#E2E8F0" stroke-width="1"/>
<text x="490" y="352" text-anchor="middle" font-size="14.5" font-weight="700" fill="#334155">Training: run all steps 1 → 8; every forward pass pairs with one backward update</text>
<text x="490" y="373" text-anchor="middle" font-size="14" fill="#64748B">Generation (inference): only steps 1 → 5; stop after predicting the next token, no backward pass</text>
</svg>
<svg class="pipeline-narrow" style="max-width:360px" viewBox="0 0 360 840" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Full pipeline (mobile): text → split into tokens → turn into vectors → Transformer processing → predict the next token → compare with the correct answer and compute error → backpropagate to adjust parameters → repeat">
<title>The full pipeline: mobile version</title>
<defs>
<marker id="pipeline-arrow-n" markerWidth="7" markerHeight="7" refX="6" refY="3.5" orient="auto"><path d="M0,0 L7,3.5 L0,7 Z" fill="#64748B"/></marker>
<marker id="pipeline-arrow-loop-n" markerWidth="7" markerHeight="7" refX="6" refY="3.5" orient="auto"><path d="M0,0 L7,3.5 L0,7 Z" fill="#7C3AED"/></marker>
</defs>
<rect x="46" y="36" width="296" height="70" rx="10" fill="#F8FAFC" stroke="#94A3B8" stroke-width="2"/>
<g class="pipeline-badge" style="animation-delay:0s"><circle cx="78" cy="60" r="10" fill="#FFFFFF" stroke="#94A3B8" stroke-width="1.5"/><text x="78" y="64" text-anchor="middle" font-size="13" font-weight="700" fill="#334155">1</text></g>
<text x="96" y="64" font-size="15" font-weight="700" fill="#334155">Text</text>
<text x="64" y="88" font-size="13" fill="#475569">Input a sentence or a prompt</text>
<rect x="46" y="130" width="296" height="70" rx="10" fill="#F8FAFC" stroke="#94A3B8" stroke-width="2"/>
<g class="pipeline-badge" style="animation-delay:0.28s"><circle cx="78" cy="154" r="10" fill="#FFFFFF" stroke="#94A3B8" stroke-width="1.5"/><text x="78" y="158" text-anchor="middle" font-size="13" font-weight="700" fill="#334155">2</text></g>
<text x="96" y="158" font-size="15" font-weight="700" fill="#334155">Split into tokens</text>
<text x="64" y="182" font-size="13" fill="#475569">Split into pieces by vocabulary</text>
<rect x="46" y="224" width="296" height="70" rx="10" fill="#EFF6FF" stroke="#3B82F6" stroke-width="2"/>
<g class="pipeline-badge" style="animation-delay:0.56s"><circle cx="78" cy="248" r="10" fill="#FFFFFF" stroke="#3B82F6" stroke-width="1.5"/><text x="78" y="252" text-anchor="middle" font-size="13" font-weight="700" fill="#1D4ED8">3</text></g>
<text x="96" y="252" font-size="15" font-weight="700" fill="#1D4ED8">Turn into vectors</text>
<text x="64" y="276" font-size="13" fill="#475569">Embedding: look up the vector</text>
<rect x="46" y="318" width="296" height="70" rx="10" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
<g class="pipeline-badge" style="animation-delay:0.84s"><circle cx="78" cy="342" r="10" fill="#FFFFFF" stroke="#4F46E5" stroke-width="1.5"/><text x="78" y="346" text-anchor="middle" font-size="13" font-weight="700" fill="#4338CA">4</text></g>
<text x="96" y="346" font-size="15" font-weight="700" fill="#4338CA">Transformer layers</text>
<text x="64" y="370" font-size="13" fill="#475569">Attention + FFN, layer by layer</text>
<rect x="46" y="412" width="296" height="70" rx="10" fill="#ECFEFF" stroke="#0891B2" stroke-width="2"/>
<g class="pipeline-badge" style="animation-delay:1.12s"><circle cx="78" cy="436" r="10" fill="#FFFFFF" stroke="#0891B2" stroke-width="1.5"/><text x="78" y="440" text-anchor="middle" font-size="13" font-weight="700" fill="#0E7490">5</text></g>
<text x="96" y="440" font-size="15" font-weight="700" fill="#0E7490">Predict next token</text>
<text x="64" y="464" font-size="13" fill="#475569">Probability over vocabulary</text>
<rect x="46" y="506" width="296" height="70" rx="10" fill="#FFF7ED" stroke="#EA580C" stroke-width="2"/>
<g class="pipeline-badge" style="animation-delay:1.4s"><circle cx="78" cy="530" r="10" fill="#FFFFFF" stroke="#EA580C" stroke-width="1.5"/><text x="78" y="534" text-anchor="middle" font-size="13" font-weight="700" fill="#C2410C">6</text></g>
<text x="96" y="534" font-size="15" font-weight="700" fill="#C2410C">Compare with target</text>
<text x="64" y="558" font-size="13" fill="#475569">Compute error (loss)</text>
<rect x="46" y="600" width="296" height="70" rx="10" fill="#FFF7ED" stroke="#EA580C" stroke-width="2"/>
<g class="pipeline-badge" style="animation-delay:1.68s"><circle cx="78" cy="624" r="10" fill="#FFFFFF" stroke="#EA580C" stroke-width="1.5"/><text x="78" y="628" text-anchor="middle" font-size="13" font-weight="700" fill="#C2410C">7</text></g>
<text x="96" y="628" font-size="15" font-weight="700" fill="#C2410C">Backprop and update</text>
<text x="64" y="652" font-size="13" fill="#475569">Gradients back; update weights</text>
<rect x="46" y="694" width="296" height="70" rx="10" fill="#F5F3FF" stroke="#7C3AED" stroke-width="2"/>
<g class="pipeline-badge" style="animation-delay:1.96s"><circle cx="78" cy="718" r="10" fill="#FFFFFF" stroke="#7C3AED" stroke-width="1.5"/><text x="78" y="722" text-anchor="middle" font-size="13" font-weight="700" fill="#6D28D9">8</text></g>
<text x="96" y="722" font-size="15" font-weight="700" fill="#6D28D9">Repeat</text>
<text x="64" y="746" font-size="13" fill="#475569">Next batch of data, run again</text>
<line x1="194.0" y1="109" x2="194.0" y2="127" stroke="#64748B" stroke-width="2" style="animation-delay:0.28s" marker-end="url(#pipeline-arrow-n)"/>
<line x1="194.0" y1="203" x2="194.0" y2="221" stroke="#64748B" stroke-width="2" style="animation-delay:0.56s" marker-end="url(#pipeline-arrow-n)"/>
<line x1="194.0" y1="297" x2="194.0" y2="315" stroke="#64748B" stroke-width="2" style="animation-delay:0.84s" marker-end="url(#pipeline-arrow-n)"/>
<line x1="194.0" y1="391" x2="194.0" y2="409" stroke="#64748B" stroke-width="2" style="animation-delay:1.12s" marker-end="url(#pipeline-arrow-n)"/>
<line x1="194.0" y1="485" x2="194.0" y2="503" stroke="#64748B" stroke-width="2" style="animation-delay:1.4s" marker-end="url(#pipeline-arrow-n)"/>
<line x1="194.0" y1="579" x2="194.0" y2="597" stroke="#64748B" stroke-width="2" style="animation-delay:1.68s" marker-end="url(#pipeline-arrow-n)"/>
<line x1="194.0" y1="673" x2="194.0" y2="691" stroke="#64748B" stroke-width="2" style="animation-delay:1.96s" marker-end="url(#pipeline-arrow-n)"/>
<path d="M 46,729.0 L 30,729.0 L 30,71.0 L 44,71.0" fill="none" stroke="#7C3AED" stroke-width="2" style="animation-delay:2.24s" marker-end="url(#pipeline-arrow-loop-n)"/>
<text x="16" y="400" transform="rotate(-90 16 400)" text-anchor="middle" font-size="13" font-weight="700" fill="#7C3AED">Repeat</text>
<text x="180" y="800" text-anchor="middle" font-size="14" font-weight="700" fill="#334155">Training: 1 → 8; generation: 1 → 5.</text>
<text x="180" y="820" text-anchor="middle" font-size="13.5" fill="#64748B">Stop after predicting a token; no backprop.</text>
</svg>
<figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px"><strong>Figure 2-2</strong> The full pipeline: text is first split into tokens, then turned into vectors, and a Transformer predicts the next token; during training, the model compares against the answer to compute error, backpropagates to update parameters, and then repeats.</figcaption>
</div>
        
### How do tiny and small differ?

quickstart uses the tiny preset: 4 layers, 256 dimensions, 4 attention heads, and about 4.5M parameters, so an ordinary computer can finish it in a few minutes. The formal training entry point `uv run MiniLLM-Lab train pretrain` does not read these constants; instead it chooses the model size through `model.size_preset` in `user_config.yaml` (`core/config_schema.py` defines three presets: tiny / small / standard), and `--profile` only determines the hardware profile (minimal / balanced / throughput); changing quickstart's `hidden_size` only affects that demo. The project's **small** preset has 8 layers and 512 dimensions, so its parameter count, training time, and VRAM use are several times larger than tiny. First use tiny to confirm that the environment, data, and paths all work, then switch to small to see how loss and generation quality change as the model grows.

### Code walkthrough: what each step of quickstart.py does

        
The script is not long, yet it contains the full pipeline of large language model training. Let's break it down section by section:

        
#### Step 1: Detect hardware (`detect_hardware()` and `resolve_device()`)

```python
profile = detect_hardware()  # probe GPU model, VRAM, and compute capability
device = resolve_device(profile, "auto")  # prefer GPU; fall back to CPU if there is none
```
        
`detect_hardware()` automatically detects your graphics card: how much VRAM it has, whether it supports BF16, and whether FlashAttention is available. `resolve_device()` decides whether to use GPU or CPU: if there is a GPU, use it; if not, use the CPU and print a prominent warning.

        
#### Step 2: Create the model (`LLMConfig` and `LLMForCausalLM`)

```python
tokenizer = AutoTokenizer.from_pretrained("llm_lab/model")
config = LLMConfig(
    hidden_size=256,  # turn each token into a 256-dimensional vector
    num_layers=4,  # 4 Transformer layers
    num_heads=4,  # 4 attention heads
    vocab_size=6400,  # vocabulary size
)
model = LLMForCausalLM(config).to(device)
```
        
This is a **mini GPT**: only 4 layers, 256 dimensions, and about 4.5M parameters (the real GPT-3 has 175 billion parameters). It is small, but its structure is exactly the same; later chapters will take each component apart.

        
#### Step 3: The training loop (a 200-step `for` loop)

```python
for step in range(200):
    outputs = model(
        input_tensor, labels=labels
    )  # forward: predict the next token and compute error
    loss = outputs["loss"]
    optimizer.zero_grad()  # clear the previous step's gradients
    loss.backward()  # backward: compute how much each parameter should change
    optimizer.step()  # update the parameters
```
        
These 4 lines are the core of training: **forward pass computes error → backward pass computes gradients → update parameters**. Repeat 200 times, and the loss drops from ~8.7 to below 1. This loop is essentially identical to the loop that trains GPT-4; only the scale differs.

        
#### Step 4: Generate text (`GenerationEngine.generate`)

```python
result = GenerationEngine(model, tokenizer).generate(
    GenerationRequest(input_ids=prompt_tokens, max_tokens=20, temperature=0.5)
)
```
        
How do you use a trained model? Give it a prompt ("Artificial intelligence"), and it predicts the most likely next token one token at a time; repeat 20 times and it has generated a sentence. `temperature` controls randomness: the lower it is, the more conservative; the higher it is, the more creative.

        
Each chapter that follows takes one link in this pipeline apart and explains it slowly and clearly.

<div class="code-ref">Corresponding code: quickstart.py (the smallest miniature of the whole project)</div>

<figure style="margin:24px 0;text-align:center">
<img src="../diagrams/pipeline-overview.svg" alt="One complete forward and backward pass" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">Text → Token → Embedding → Transformer → predict → loss → update: one complete forward and backward pass</figcaption>
</figure>

<figure style="margin:24px 0;text-align:center">
<img src="../diagrams/training-stages.svg" alt="Three-stage training" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
  <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">Pretraining → SFT → DPO: the output of each stage automatically becomes the starting point of the next stage</figcaption>
</figure>

      
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">Run it (corresponding lab)</div>
```text
uv run python quickstart.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">One run through: build the model → train for 200 steps → generate a sentence.</p>
        </div>
## Knowledge Cards

### Card 1: What does each piece of the environment trio do?

- **Question**: What does each piece of the environment trio do?
- **30-second intuition**: The terminal is the steering wheel, Python is the engine, and uv is the toolbox in the trunk.
- **Look at the figure**: Figure 2-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Run `uv --version` and `python --version` in order, and confirm that both print something.
- **One-sentence definition**: The terminal takes commands, Python runs the code, and uv installs dependencies and runs scripts.
- **Common misconception**: Cranking `hidden_size`/`num_layers` way up right from the start.
- **Check question**: Can you describe the stages quickstart goes through from data to generation?

### Card 2: What are the four steps of the end-to-end run?

- **Question**: What are the four steps of the end-to-end run?
- **30-second intuition**: It is like cooking: prep the ingredients, put the pan on the heat, watch the flame, and taste; skip one step and there is no meal.
- **Look at the figure**: Figure 2-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Copy this chapter's four commands in order, and write the "what you should see" line under each step.
- **One-sentence definition**: Install dependencies, prepare data, start training, and generate samples; together they form a minimal closed loop.
- **Common misconception**: Treating garbled generated text as a bug.
- **Check question**: Can you explain why a nonzero loss is normal, and which two signals to watch to judge whether the model is learning?

### Card 3: What does a falling loss show, and what does it not show?

- **Question**: What does a falling loss show, and what does it not show?
- **30-second intuition**: Loss is like losing points on an exam: a low loss shows you can do the problems, but it does not mean you get every new problem right.
- **Look at the figure**: Figure 2-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Look at this chapter's loss dropping from 2.3 to 1.8, and say what it proves and what it does not prove.
- **One-sentence definition**: Loss measures prediction error on the training samples; a drop shows better fit, not guaranteed generation quality.
- **Common misconception**: Changing `hidden_size` but forgetting to update `num_heads` to match.
- **Check question**: Do you know roughly how tiny and small differ in parameters, time, and VRAM?

## Terminology Cards

- **CLI Entrypoint**: A command-line entry point that starts training, evaluation, or serving with one command. Role: Lowers the usage barrier and enables scriptable runs. [Glossary](../site/en/glossary.html#term-cli-entrypoint)
- **Token**: The smallest unit of text the model reads and writes, such as a character, word, or subword piece. Role: Turns raw text into the integer sequence the model processes. [Glossary](../site/en/glossary.html#term-token)
- **Transformer**: A highly parallelizable sequence architecture built around Attention. Role: The shared backbone of modern large language models. [Glossary](../site/en/glossary.html#term-transformer)
- **Loss**: A scalar measuring the gap between a model's prediction and the target. Role: Gives training an optimizable quantity to reduce. [Glossary](../site/en/glossary.html#term-loss)
- **Backpropagation**: The process of applying the chain rule backward from Loss to compute every parameter's Gradient. Role: Gives all parameters in a large network an update direction. [Glossary](../site/en/glossary.html#term-backpropagation)

## Summary

The value of quickstart is that it lets you see the whole picture at the lowest cost first: prepare data, build a model, train for some steps, and generate text directly. To stay "quick to get started," it deliberately writes nothing to disk and loads no checkpoint; once it runs, each step can be expanded in later chapters. If the first run goes poorly, the cause is usually the environment, the preset, or the paths, not the model itself.

## Common Mistakes

- **Cranking `hidden_size`/`num_layers` way up right from the start.** VRAM use and training time grow multiplicatively; first run the pipeline with the default configuration, then increase them one at a time.
- **Treating garbled generated text as a bug.** A small model trained for a few hundred steps has only learned character frequencies; awkward output is normal. Watch the loss trend first.
- **Changing `hidden_size` but forgetting to update `num_heads` to match.** `head_dim = hidden_size // num_heads` rounds down: for example, 250 dimensions with 4 heads gives 62 dimensions per head, and the Q/K/V projections are computed at `4×62=248` dimensions. quickstart will not raise an error because of this, but the model structure no longer matches the intended 250 dimensions. After changing it, it is best to make `hidden_size` divisible by `num_heads`.
- **Assuming quickstart leaves a checkpoint behind.** It trains and generates only in memory and writes nothing to `checkpoints/`; to save weights, use `MiniLLM-Lab train`.
- **Looking only at loss and never at generated samples.** If the loss is falling but the output keeps repeating the same character, the model has degenerated; watch both signals together.

## Self-Check

> If you get an item wrong, go back to this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, go back to the "By hand / demo" items.

- [ ] I can describe the stages quickstart goes through from data to generation;
- [ ] I can explain why a nonzero loss is normal, and which two signals to watch to judge whether the model is learning;
- [ ] I know roughly how tiny and small differ in parameters, time, and VRAM;
- [ ] I can locate quickstart's entry script and explain why it needs no checkpoint (both the model and the training data live in memory);
- [ ] I can rerun it independently and explain why each run recreates the model, prepares the fixed data again in memory, and trains from scratch instead of reusing the previous result.

<div class="think-box exercise-box" id="exercises-ch1">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>After quickstart.py trains for 200 steps, the loss is still not 0. Is that normal? Why?</li>
            <li>If you change `SEQ_LEN` from 128 to 64, how do training speed, VRAM, and loss change? Why can't you directly compare the loss of the two runs?</li>
          <li>quickstart fixes tiny (4 layers, 256 dimensions, 4 heads), while formal training's small preset is 8 layers, 512 dimensions. Roughly how many times larger is the parameter count? Why can't you judge which configuration is better by parameter count alone?</li>
          <li>Run `uv run python quickstart.py`, change `hidden_size` from 256 to 128, record the changes in parameter count, per-step time, and generation results, and explain why you cannot judge the effect by parameter count alone.</li></ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>Yes, that is normal. Language itself is uncertain, and the model predicts a distribution over the next token, so the loss will not drop to 0; a stable validation loss and coherent generated text show that the model has learned patterns.</li>
              <li>With a shorter sequence, each step's activation and attention computations decrease, so training is faster and uses less VRAM; but the context the model can see also becomes shorter, and each sample has a different number of effective tokens, so the statistical basis of the loss changes. Therefore the two losses cannot be compared directly; only their respective downward trends can be compared.</li>
            <li>With twice the layers and twice the width, linear-layer parameters grow roughly by 2×2²=8 times (the embedding and output layers are closer to 4 times), not simply 2 times. Parameter count is only a capacity ceiling; data volume, training steps, and task difficulty jointly determine the final result.</li>
            <li>The parameter count drops to roughly one quarter of the original (with the rest of the architecture unchanged), and each step is faster and uses less VRAM; but lower capacity gives higher loss and worse generation. Parameter count is only a capacity ceiling; data volume, training steps, and task difficulty jointly determine the final result, and a small model can certainly outperform on a small task.</li></ol>
          </details>
        </div>
