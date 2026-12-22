# V1 Learning Contract: How to Write and Accept Zero-Background Chapters

> 🌐 Language / 语言: [简体中文](LEARNING.md) · **English**

This contract constrains how `docs/v1/content/*.md` is written. It does not replace the hard contract in `QUALITY.en.md`; where the two conflict, the stricter one wins.

## 1. The Reader

Target readers: middle- or high-school graduates with no AI background and no Python background.

Assumed prior knowledge:

- The four arithmetic operations, ratios, percentages, and 2D coordinates.
- Visual intuition for linear and quadratic functions.
- Averages and simple probability (rolling dice).
- Chinese reading ability.

Not assumed:

- Vectors, matrices, derivatives, integrals, logarithms, softmax.
- Python, the command line, Git, GPUs, processes or ports.

## 2. The Four Gates

### Language

- Average sentence length ≤ 35 characters; ≤ 40 characters in any single chapter.
- Long sentences (> 60 characters) ≤ 15%; ≤ 20% in any chapter.
- One paragraph ≤ 3 sentences; each paragraph makes one point.
- First use of a term: use the canonical English main term, with a Chinese alias and a one-sentence explanation in parentheses when needed; terminology cards link to the glossary.
- Do not use "obviously", "as everyone knows", "it is easy to see", "just", or "simply".

### Math

Every formula comes as a set of three:

1. Chinese reading: read the symbols aloud as one sentence.
2. Symbol table: what each symbol is and what its unit is.
3. Worked numeric example: plug in 3–5 small numbers and compute the result.

Three layers of presentation: intuition → good enough to use → rigorous (kept in collapsible sections, not deleted).

### Operations

- Each command has a "Before you start" check before it.
- Each command has a "What you should see" after it.
- Each common error gives "cause → check → fix".
- Without a GPU there is a CPU/tiny path; without installing an environment there is a paper-and-pencil or browser path.

### Visuals

- Each chapter has ≥ 3 visual units; P0/P1 body chapters have ≥ 1 mechanism animation or step-by-step figure.
- Every figure is referenced in the body; captions state "conclusion + how to read it".
- Numbers on figures must be findable in the data snapshot.
- Data-point tooltips use the fixed form "name / axis name = value"; do not stuff explanatory sentences into the data-point panel.
- 3D data points do not get annotation hollow rings; duplicate points at the same coordinates merge into one.

## 3. Chapter Skeleton

1. Chapter opening card: track, prerequisite, duration, and what you can do after finishing.
2. Prerequisite prompt: one line, shown only in chapters with prerequisites; if unsure, links back to the prerequisite chapter or the Basics volume.
3. Real-life question: ≤ 120 characters.
4. Knowledge cards 1–N: 5–8 minutes per card.
5. Minimal approach: a hand calculation or a minimal runnable version.
6. Failure and improvement: one counterexample.
7. Formal concept: one sentence + good enough to use + rigorous (collapsible).
8. Code observation points: which 3 files and which 20 lines to look at in engineering chapters.
9. Common mistakes: symptom → cause → fix.
10. Exercise ladder: Recognize / Calculate / Modify / Think.
11. Self-check + terminology cards.

Keep the fixed ending from `QUALITY.en.md`: `Summary → Common Mistakes → Self-Check`.

## 4. Knowledge Cards

Every card has exactly 7 lines:

1. Question: what does this card answer?
2. 30-second intuition: one everyday analogy, ≤ 3 sentences.
3. One figure: include only one main figure.
4. By hand / demo: 3–5 numbers, or a 10-second operation.
5. One-sentence definition: ≤ 40 characters.
6. Common misconception: one counterexample.
7. Check question: 1 question, answerable within 1 minute.

## 5. Exercises

- 4 levels: Recognize, Calculate, Modify, Think.
- At least 3 questions; the last must be a runnable/actionable task that keeps inline code and a run instruction (`run` / `execute`).
- Answers give "why + common wrong approach"; wrong-answer diagnosis points to the specific knowledge card.
- Each chapter has at least 1 hand calculation, 1 counterexample, and 1 runnable exercise.

## 6. Data

- Teaching data has three tiers: hand-calculation (≤ 8 objects), demo (≤ 100 objects), and real snapshot (precomputed).
- Write chart data as JSON first, then write the caption and body.
- JSON must include at least: `story`, `seed`, `unit`, `source`, `checks`.
- Numbers cited in captions, body text, and exercises must be findable in the snapshot.

Five storylines: `animals`, `tiny-corpus`, `tiny-net`, `three-class`, `four-token`.

## 7. Acceptance

Definition of Done for a single chapter:

- [ ] The chapter opening card has all 4 lines; chapters with prerequisites show one prerequisite prompt line; the three Concept Explanation layers ("In plain English" / "A concrete example" / "The precise version"); the chapter map has 3–6 card anchors.
- [ ] 3–6 knowledge cards; 7 lines per card; wrong-answer diagnosis links each exercise back.
- [ ] ≥ 3 visuals; P0/P1 body chapters have ≥ 1 mechanism animation or step-by-step figure.
- [ ] Every formula has a Chinese reading, a symbol table, and a worked numeric example.
- [ ] 1 hand calculation, 1 counterexample, and 1 runnable/actionable exercise.
- [ ] 4-level exercises; the last one is runnable and contains inline code.
- [ ] 0 unexplained terms; 5 terminology cards at the end of the chapter.
- [ ] Caption numbers match the JSON; figure numbers are consecutive.
- [ ] No horizontal scrolling at the 360/768/1280 viewports; readable under reduced motion.
- [ ] All 16 steps of `check.bat` pass; reader testing is deferred and not part of current acceptance.

## 8. Metrics

| Metric | Target |
|---|---|
| Average sentence length | ≤ 35 characters |
| Long-sentence share | ≤ 15% |
| Chapters with zero visuals | 0 |
| Chapters with < 3 visuals | 0 |
| Horizontal overflow at three viewports | 0 (360/768/1280, 168 checks) |
| Animations still running under reduced motion | 0 |
| Unexplained terms | 0 |
| Formulas with a worked numeric example | 100% |
| Commands with expected output | 100% |
| Reader completion rate | Deferred; not part of current acceptance |
| Reader transfer test | Deferred; not part of current acceptance |

Metrics are release gates, not writing suggestions; items marked "deferred" do not take part in the version-bump decision.
