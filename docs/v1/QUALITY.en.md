# V1 Content Quality Standards

> 🌐 Language / 语言: [简体中文](QUALITY.md) · **English**

The goal of V1 is not "more chapters"; it is that every chapter independently completes a learning loop:

```text
learning objective → minimal approach → runnable example → finding the gap → iteration → common mistakes → exercises → self-check → summary
```

"Finding the gap → iteration" is the teaching loop for concept chapters (`concept`): first let the minimal approach expose a problem, then introduce the improvement. Evaluation, extension, and engineering chapters (chapters 31–48) expand by topic and do not require this pair of sections.

## 1. Chapter Contract

Every main-track chapter must have:

| Item | Requirement |
|---|---|
| Chapter type | `archetype` field, see the table below |
| Main title | ≤ 36 characters; Chinese first, in the form `中文主题（English）: one-line explanation`; avoid bare noun-only titles and forced metaphors; no em dash or question mark |
| Sidebar title | `nav_title`, display width ≤ 24 (double-byte = 2, single-byte = 1); used only in the chapter list to avoid wrapping |
| Subtitle | ≤ 28 characters, one plain-language sentence without jargon stacking |
| Learning objectives | ≥ 3, verifiable (3 per chapter site-wide) |
| Prerequisite | an explicit chapter id |
| Estimated time | 10–60 minutes (the Basics volume `basics` is a cumulative estimate for the whole volume: 150 minutes) |
| Runnable entry point | at least 1 lab / CLI / experiment |
| Body | ≥ 1,200 net characters (after removing code blocks, SVG, inline code, and HTML); 1,800–3,500 recommended |
| Exercises | ≥ 3 questions (2 concept + 1 code/debugging), with collapsible answers; no repeats within or across chapters |
| Last exercise | must be a runnable, observable task: contains inline code and a run instruction (`run` / `execute`), with an answer of ≥ 40 net characters |
| Common Mistakes | ≥ 3 items, specific to the chapter; generic boilerplate sentences forbidden |
| Self-Check | ≥ 3 items that let students judge for themselves whether they have mastered the chapter |
| Summary | required, ≥ 50 net characters, answering "what this chapter leaves you with" |
| Figures | have a caption; prefer SVG for complex flows |
| Difficulty metadata | `math_level`/`code_level` in 0–3; `visual_min` ≥ 3; `practice_min` ≥ 1 |

### Learning Scaffolds

Every chapter page provides fixed three-layer scaffolds before the body, and they can be read without JavaScript:

- **Prerequisite prompt**: one line, shown only in chapters with prerequisites; if unsure, it links back to the prerequisite chapter or the matching lesson in the Basics volume.
- **Concept Explanation**: first poses the question it asks ("It asks"), then expands three `<details>` layers in the order "In plain English" / "A concrete example" / "The precise version"; all three are expanded by default and can each be collapsed manually. Every chapter displays it as "Concept Explanation"; math chapters do not force formulas into it either.
- **Chapter map**: 3–6 knowledge card anchors; a floating panel at the bottom right, always expanded, takes no body width, and has no collapse state.
- **Wrong-answer diagnosis**: each exercise links back to its knowledge card and the relevant "Common Mistakes" item.

Before release, also run `scripts/audit/check_viewports.mjs`, covering the 360/768/1280 viewports and reduced motion.

### Chapter Numbering Conventions

`order` is the **authoritative sort key**, and `number` is for display only; the two must agree:

| Case | order | number | Example |
|---|---|---|---|
| Regular chapters | consecutive integers starting at 0 | order + 1, two digits | `order: 0` → `number: '01'` |
| Basics volume | 48 | `'49'` | `id: basics` |

V1 display numbers are consecutive `01–49`; decimal `order` values and letter suffixes after `number` are not used. A chapter's `id` is a **stable identifier**: do not rename it after release, or tutorial links, anchors, the search index, and the exercise index will all break. If a new chapter must be inserted, renumber `order` / `number` for the following chapters, but keep existing `id` values unchanged. `tests/test_v1_tutorial.py` checks the digit-only format and consecutive order.

### Order of the Closing Sections

The three sections at the end of every chapter must appear in a fixed order, all as **level-2 headings**:

```text
## Summary  →  ## Common Mistakes  →  ## Self-Check
```

With a uniform order and heading level, the generated table of contents will not jump between depths, and readers can close each chapter in a stable three-step rhythm: "what did this chapter leave me with / where do I tend to trip / have I mastered it?" `tests/test_v1_quality.py` checks this rule.

### Chapter Types (`archetype`)

Not every chapter should look the same. Front matter declares the type with `archetype`, and the tests check the teaching skeleton by type instead of applying one standard to every chapter:

| archetype | Applicable chapters | Additional required sections |
|---|---|---|
| `concept` | Concept chapters (chapters 3–28, 31–34, 36–37, 39–47) | `Opening question`, `Minimal approach` |
| `practice` | Single-topic practice chapters (chapter 35) | `Opening question`, `Run it` |
| `capstone` | Capstone practice chapters (chapters 38, 48) | `Opening question`, `Run it`, `Acceptance criteria` |
| `onboarding` | Onboarding chapters (chapters 1, 2) | None (get the pipeline running first) |
| `basics` | Basics volume (chapter 49, optional catch-up) | None (catch-up material; does not follow the main-track skeleton) |
| `survey` | Survey/frontier chapters (chapters 29, 30) | None (no forced teaching skeleton) |

Common requirements (objectives, body, common mistakes, self-check, exercises, summary) are the same for all types.

"Net characters" follow the definition in `tests/test_v1_quality.py`: first remove ```` ``` ```` code blocks, `<svg>` figures, inline code, and HTML tags, then strip all whitespace and count the length. This keeps code-heavy chapters with empty prose from slipping through.

## 2. Content Quality Checks

### Technical Accuracy

- Class names, function names, parameter names, and file paths match the repository;
- Shapes, parameter counts, and memory estimates can be recomputed;
- Commands can be copied and run directly;
- Dependency versions match `pyproject.toml`.

### Teaching Quality

- Give the problem first, then the minimal approach, then iterate;
- Do not pile on jargon; explain every term at first use;
- Each section answers "why do we need it," not only "what is it";
- Include at least one counterexample or failure scenario.

### Exercises

- At least 2 concept questions + 1 code/debugging question;
- The last question must actually run: point to the chapter's lab / CLI / experiment, name the parameter to change and the metric to record;
- Answers explain "why," not just the conclusion;
- Exercises must map to the chapter's objectives;
- The same question must not repeat within or across chapters;
- Use backticks for inline code; the generator renders backticks inside HTML containers as `<code>` and does not show literal backticks.

### Accessibility

- Images have alt / caption;
- Do not convey information by color alone;
- Code blocks have a language label;
- Collapsible answers use `<details>`.

### Figure Caption Numbering

- Body references use "Figure <chapter display number>-<index>"; figure indexes in a chapter start at 1 and are consecutive, with no gaps or reuse;
- Main figures referenced by the body must be numbered; supplementary diagrams may be unnumbered but must have a caption and must not be referenced by figure number in the body;
- When referencing a figure from another chapter, use that chapter's number (e.g., `Figure 12-1` for chapter 12), not a renumbering under the current chapter;
- The figure number in the header comment of a chart module must match the published page, so figures can be traced back to source by number.

### Lab Scripts

- Shared output scaffolding lives in `labs/_common.py`: `banner` / `section` / `expect` /
  `key_points` / `next_step` / `check`; each lab keeps only its own experiment logic;
- `check(condition, message)` is an **experiment self-check**: when the condition does not hold, it exits with a non-zero code,
  so the reader immediately sees ❌ and CI also flags the failed lab;
  the chapters with the firmest conclusions (vectors, probability, neurons, activation, loss, training, attention, softmax, LoRA)
  all use it to turn "what you should see" into machine-verifiable assertions;
- Labs that use random numbers (`torch.randn`, `nn.Linear`, `nn.Embedding`, etc.) **must** call `torch.manual_seed(...)` at the start of `main()`;
- Running the same lab twice in a row must produce identical output except for timing lines,
  guarded by `tests/test_lab_reproducibility.py`;
- `tests/test_lab_numeric_contracts.py` separately verifies key numeric conclusions;
  all 40 labs have assertion coverage (32 asserted directly in that file, 23–30 covered by
  `tests/test_lab_outputs.py`);
- That way the numbers in "what you should see" match what readers get when they run the lab themselves.

## 3. Current Status

| Scope | Body format | Net characters | Learning objectives | Exercises | Common Mistakes / Self-Check / Summary |
|---|---|---|---|---|---|
| 01–30 foundational and main-track chapters (30 chapters) | Markdown | 2,909–8,469 | ✅ 3 objectives | ✅ ≥3 questions | ✅ chapter-specific |
| 31–38 practice chapters (8 chapters) | Markdown | 4,880–5,941 | ✅ 3 objectives | ✅ ≥3 questions | ✅ chapter-specific |
| Engineering systems (chapters 39–48, 10 chapters) | Markdown | 3,374–4,092 | ✅ 3 objectives | ✅ ≥3 questions | ✅ chapter-specific |
| Basics volume | Markdown | 8,270 | ✅ 3 objectives | ✅ ≥3 questions | ✅ chapter-specific |

- Readability: all 49 chapters stay within the gate (average ≤ 40 characters/sentence, long sentences ≤ 20%); site-wide average **34.7 characters/sentence**; long sentences (> 60 characters) **9.8%**.

All 48 non-Basics chapters exceed the 1,200 net-character gate (minimum 2,909); the 30 main-track chapters and 8 practice chapters are above the recommended 1,800 lower bound, while the engineering-system chapters are driven by code and tables and have more compact prose. The templated sentences "just memorize conclusions / get the experiment running / ignore the validation set" are gone, there are no cross-chapter repeated exercises, and the last exercise of every chapter is a runnable, observable task.

The ranges above are checked by `test_quality_doc_reports_current_prose_ranges` in `tests/test_v1_quality.py`; changing a chapter makes the test remind you to update them.

## 4. Acceptance Gates

Automated gates are enforced by `tests/test_v1_quality.py`; failing any one of them fails CI:

- `format: markdown`, ≥ 3 learning objectives, and ≥ 1 runnable command per chapter;
- Net characters ≥ 1,200;
- Exercises ≥ 3 questions with the same number of questions and answers;
- The last exercise contains inline code and a run instruction (`run` / `execute`), with an answer of ≥ 40 net characters;
- No repeated questions within a chapter or across chapters;
- Common Mistakes ≥ 3, Self-Check ≥ 3, and a non-empty Summary;
- No generic boilerplate sentences anywhere in the chapter.

In addition:

- The full test suite passes;
- Chart runtime unit tests pass (`node --test "docs/v1/charts/tests/*.test.mjs"`);
- V1 generated artifacts match the content source (`docs/v1/site/`);
- Every chapter's links, anchors, images, and commands resolve;
- No API or parameter is introduced that disagrees with the repository code.

### Figure and Animation Gates (`scripts/audit/check_figures.py`)

- Every referenced figure exists, every `<img>` has non-empty `alt`, and every `<figure>` has a `<figcaption>`;
- Every SVG parses, contains at least one animation definition (`@keyframes` or `<animate>`),
  and includes a `@media (prefers-reduced-motion: reduce)` fallback;
- Every SVG has `role="img"` + `aria-label` (or a `<title>`);
- Asset copies in the site match `docs/diagrams` and `docs/v1/assets` byte for byte;
- The 11 interactive demos reference `demo.css`, have a mount point, and give controls accessible names;
  dynamic clickable elements must have `role="button"` + `tabindex`;
- `demo.css` must handle `prefers-reduced-motion`;
- **No keyframe may animate `opacity` or `transform`**: opacity fades, box slides, and bar growth
  make text flicker or elements jitter, directly interfering with reading (F11 / F12);
- The only animation channels allowed inside figures are `stroke-dashoffset` and `fill` / `stroke`;
- **Except for "dashed connector flow," no infinite loop animations are allowed** (F13): blinking, morphing, and other loops have no endpoint and keep pulling the eye away from the text; slow dashed flow on connector lines only changes the stroke pattern without moving any element, guiding the eye along the line to see the flow direction, so it counts as a reading aid and stays;
- Therefore the site keeps only **one-shot** animations: curve/path stroke drawing (revealing the direction, then coming to rest);
  purely static figures mark the root node with `data-static="true"` and state the reason.

**Layout and art rules** (G1–G9, see `scripts/audit/check_geometry.py`):

| Rule | Content |
|---|---|
| G1 | Diagram source font sizes ≥ 14px and inline figures ≥ 11px; the "baseline +2 sizes" rule for all chart text and formulas is checked figure by figure by `check_diagram_fonts.py` |
| G2 | **Horizontal** flow arrows ≥ 60px; vertical inter-layer connectors ≥ 20px; short arrows must have a text label |
| G3 | Content box width ≥ 90px; height depends on line count (single line 30px, multiple lines 44px); label chips and grid cells are exempt |
| G4 | Gap between adjacent boxes in the same row ≥ 16px; position-aligned dense label strips are exempt |
| G5 | Arrow direction matches the dashed flow direction |
| G6 | Content fills the canvas (coverage ≥ 45%) without going out of bounds; icon sizes are exempt |
| G7 | Two content boxes must not overlap; annotation boxes (`fill="none"`) are exempt |
| G8 | Text must not sit against a box edge (anchor ≤ 6px from the box edge and vertically inside the box) |
| G9 | Text must not overflow its box (width estimated from the actual font size) |

There are also F14 (internal SVG references must not be broken, or arrows silently disappear) and F15 (do not use the old palette). The font gate `scripts/audit/check_diagram_fonts.py --check` reads `scripts/audit/diagram_font_baseline.json` and checks figure by figure the baseline font sizes after +2, the formula minimums, and the figure-frame fingerprints.

Coordinate/data charts use the Three.js chart runtime and have separate gates: charts referenced by chapters must have a module and a data snapshot and be registered; modules must declare `teaching` and `annotations`, and at least one of `linked` and `timeline` must be non-empty; modules must not bring their own persistent render loop; numbers in captions must be findable in the data snapshot; site copies must match the source. Rules and algorithms are in `scripts/audit/check_figures.py` and the `docs/v1/charts/` source.

> Animation principle: animation may only provide guiding assistance for reading; it must not become superfluous effects that distract from reading.