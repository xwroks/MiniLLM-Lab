---
id: ch2
order: 2
number: '03'
section: Math Foundations
title: Vectors and Similarity
nav_title: Vectors and Similarity
subtitle: How computers represent "similarity"
level: Beginner
path: Main track
math_level: 2
code_level: 1
visual_min: 3
practice_min: 3
archetype: concept
duration: 35
prereq:
- ch0
objectives:
- Use a sequence of numbers to represent a word's features
- Hand-calculate the dot product, magnitude, and cosine similarity of two vectors
- Explain the difference between cosine similarity and Euclidean distance, and why word vectors usually use cosine
objective_exercises:
- [1]
- [1]
- [2]

labs:
- labs/01_vector.py
commands:
- uv run python labs/01_vector.py
format: markdown---

<div class="callout callout-tip">
<div class="callout-title">Stuck?</div>
          <p style="margin:0">First read <a href="basics.html#basic1">Basics 1: Vectors</a> and <a href="basics.html#basic2">Basics 2: Vector Operations</a>, do the hand calculation once in 5 minutes, then come back.</p>
        </div>

        
<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 250" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="1D size score: goldfish 0.05, bird 0.15, cat 0.25, rabbit 0.26, dog 0.45, tiger 0.90, shark 0.95; cat and rabbit almost overlap">
  <title>1D size score: one number cannot hold rich meaning</title>
  <style>@media (prefers-reduced-motion: reduce) { }</style>
  <defs>
    <marker id="arrow-ch21-axis" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#5A6172"/></marker>
  </defs>
  <text x="40" y="30" font-size="16" font-weight="700" fill="#1A1F2E">Size in one dimension: one number cannot hold rich meaning</text>
  <text x="40" y="52" font-size="14" fill="#5A6172">Compress 7 animals into one "size score": 0 = tiny, 1 = huge</text>
  <line x1="90" y1="130" x2="840" y2="130" stroke="#5A6172" stroke-width="2" marker-end="url(#arrow-ch21-axis)" data-fixed="true"/>
  <text x="855" y="134" font-size="14" fill="#5A6172">Size</text>
  <circle cx="126" cy="130" r="7" fill="#3B82F6"/>
  <circle cx="200" cy="130" r="7" fill="#3B82F6"/>
  <circle cx="273" cy="130" r="7" fill="#3B82F6"/>
  <circle cx="281" cy="130" r="7" fill="#3B82F6"/>
  <circle cx="419" cy="130" r="7" fill="#3B82F6"/>
  <circle cx="747" cy="130" r="7" fill="#3B82F6"/>
  <circle cx="784" cy="130" r="7" fill="#3B82F6"/>
  <text x="126" y="112" text-anchor="middle" font-size="14" fill="#1A1F2E">Goldfish</text>
  <text x="126" y="162" text-anchor="middle" font-size="14" fill="#5A6172">0.05</text>
  <text x="200" y="112" text-anchor="middle" font-size="14" fill="#1A1F2E">Bird</text>
  <text x="200" y="162" text-anchor="middle" font-size="14" fill="#5A6172">0.15</text>
  <text x="277" y="112" text-anchor="middle" font-size="14" fill="#1A1F2E">Cat / Rabbit</text>
  <text x="277" y="162" text-anchor="middle" font-size="14" fill="#5A6172">0.25 / 0.26</text>
  <text x="419" y="112" text-anchor="middle" font-size="14" fill="#1A1F2E">Dog</text>
  <text x="419" y="162" text-anchor="middle" font-size="14" fill="#5A6172">0.45</text>
  <text x="765" y="112" text-anchor="middle" font-size="14" fill="#1A1F2E">Tiger / Shark</text>
  <text x="765" y="162" text-anchor="middle" font-size="14" fill="#5A6172">0.90 / 0.95</text>
  <text x="450" y="214" text-anchor="middle" font-size="14" fill="#5A6172">Cat 0.25 / Rabbit 0.26 almost overlap; cat and shark differ by only 0.70,</text>
  <text x="450" y="236" text-anchor="middle" font-size="14" fill="#5A6172">but one lives on land and one in water. One dimension cannot separate meaning.</text>
</svg>
<p class="figure-caption"><strong>Figure 3-1</strong> Compressing 7 animals into one "size score". Goldfish and bird are at the left end (small); cat and rabbit have almost the same size (0.25 / 0.26); shark and tiger are at the right end (large). Yet one dimension cannot hold rich meaning.</p>
</div>

### Opening question

Computers only understand numbers. If you tell it "cat", "tiger", "goldfish", "rabbit", or "shark", it has no idea what those words mean, let alone which ones are more alike. Yet large language models (LLMs) can accurately judge that "cat and tiger" are far more similar than "cat and goldfish", and that "rabbit and cat" are more alike than "rabbit and shark". How do they do it?

The answer to this question is the cornerstone of all large language model technology. Once you understand it, you understand the most basic principle of how AI processes language.

### Minimal approach: give each word an ID

The simplest idea: assign each word a number. Cat = 1, tiger = 2, dog = 3, goldfish = 4, rabbit = 5, bird = 6, shark = 7. Then use the difference between numbers to represent similarity: the smaller the difference, the more alike they are.

<div class="callout callout-tip">
<div class="callout-title">The problem with numbering</div>
          <p style="margin:0 0 6px">Cat (1) and tiger (2) differ by 1; cat (1) and goldfish (4) differ by 3 → cat and tiger seem more alike ✓</p>
          <p style="margin:0 0 6px">But try a different numbering: cat = 1, goldfish = 2, tiger = 3 → cat and goldfish now differ by 1 and seem more alike ✗</p>
          <p style="margin:0">Numbers are assigned by hand; change the order and the conclusion changes. <strong>The numbers themselves carry no semantic information.</strong></p>
        </div>

### Where it falls short: one number cannot hold a word's meaning

A word has many attributes: size, how fierce it is, whether it can fly, whether it lives in water or on land, whether it has fur, whether it is a mammal... A single number cannot express all of this information.

For example, in Figure 3-1, cat and rabbit have almost the same size score (0.25 vs. 0.26), yet one belongs to the cat family and the other to the rabbit family, completely different; shark and tiger also have close size scores (0.95 vs. 0.90), but one is aquatic and one is terrestrial. **A single dimension mixes completely different things together.**

Moreover, the "distance" between numbers is meaningless: the difference between 2 and 3 has nothing to do with "how similar a cat and a tiger are". We need a representation that can express multiple features at once.

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 480" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="2D scatter plot: positions of 7 animals on size (horizontal axis) and ferocity (vertical axis); cat and rabbit have almost the same size but different ferocity; tiger and shark sit in the upper right">
  <title>A 2D vector: size × ferocity</title>
  <style>@media (prefers-reduced-motion: reduce) { }</style>
  <defs>
    <marker id="arrow-ch22-x" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#5A6172"/></marker>
    <marker id="arrow-ch22-y" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#5A6172"/></marker>
  </defs>
  <text x="40" y="30" font-size="16" font-weight="700" fill="#1A1F2E">A 2D vector: size × ferocity</text>
  <text x="40" y="52" font-size="14" fill="#5A6172">Only 2 of the 4 dimensions (size, ferocity, flies, aquatic) are drawn; flies and aquatic are omitted.</text>
  <line x1="272.5" y1="80" x2="272.5" y2="410" stroke="#E5E7EB" stroke-width="1"/>
  <line x1="435" y1="80" x2="435" y2="410" stroke="#E5E7EB" stroke-width="1"/>
  <line x1="597.5" y1="80" x2="597.5" y2="410" stroke="#E5E7EB" stroke-width="1"/>
  <line x1="110" y1="325" x2="760" y2="325" stroke="#E5E7EB" stroke-width="1"/>
  <line x1="110" y1="240" x2="760" y2="240" stroke="#E5E7EB" stroke-width="1"/>
  <line x1="110" y1="155" x2="760" y2="155" stroke="#E5E7EB" stroke-width="1"/>
  <line x1="96" y1="410" x2="780" y2="410" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow-ch22-x)" data-fixed="true"/>
  <line x1="110" y1="410" x2="110" y2="70" stroke="#5A6172" stroke-width="1.5" marker-end="url(#arrow-ch22-y)" data-fixed="true"/>
  <line x1="110" y1="410" x2="110" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="272.5" y1="410" x2="272.5" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="435" y1="410" x2="435" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="597.5" y1="410" x2="597.5" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="760" y1="410" x2="760" y2="416" stroke="#5A6172" stroke-width="1"/>
  <line x1="104" y1="410" x2="110" y2="410" stroke="#5A6172" stroke-width="1"/>
  <line x1="104" y1="325" x2="110" y2="325" stroke="#5A6172" stroke-width="1"/>
  <line x1="104" y1="240" x2="110" y2="240" stroke="#5A6172" stroke-width="1"/>
  <line x1="104" y1="155" x2="110" y2="155" stroke="#5A6172" stroke-width="1"/>
  <line x1="104" y1="80" x2="110" y2="80" stroke="#5A6172" stroke-width="1"/>
  <text x="110" y="452" text-anchor="middle" font-size="14" fill="#5A6172">0</text>
  <text x="272.5" y="452" text-anchor="middle" font-size="14" fill="#5A6172">0.25</text>
  <text x="435" y="452" text-anchor="middle" font-size="14" fill="#5A6172">0.50</text>
  <text x="597.5" y="452" text-anchor="middle" font-size="14" fill="#5A6172">0.75</text>
  <text x="760" y="452" text-anchor="middle" font-size="14" fill="#5A6172">1.00</text>
  <text x="98" y="414" text-anchor="end" font-size="14" fill="#5A6172">0</text>
  <text x="98" y="329" text-anchor="end" font-size="14" fill="#5A6172">0.25</text>
  <text x="98" y="244" text-anchor="end" font-size="14" fill="#5A6172">0.50</text>
  <text x="98" y="159" text-anchor="end" font-size="14" fill="#5A6172">0.75</text>
  <text x="98" y="84" text-anchor="end" font-size="14" fill="#5A6172">1.00</text>
  <text x="435" y="474" text-anchor="middle" font-size="14" fill="#5A6172">Size (0 = small, 1 = large)</text>
  <text x="54" y="240" text-anchor="middle" font-size="14" fill="#5A6172" transform="rotate(-90 54 240)">Ferocity</text>
  <circle cx="142.5" cy="403.4" r="6" fill="#3B82F6"/>
  <circle cx="207.5" cy="377.0" r="6" fill="#3B82F6"/>
  <circle cx="272.5" cy="344.0" r="6" fill="#3B82F6"/>
  <circle cx="279.0" cy="393.5" r="6" fill="#3B82F6"/>
  <circle cx="402.5" cy="245.0" r="6" fill="#3B82F6"/>
  <circle cx="695.0" cy="129.5" r="6" fill="#3B82F6"/>
  <circle cx="727.5" cy="162.5" r="6" fill="#3B82F6"/>
  <text x="152" y="402" text-anchor="start" font-size="14" fill="#1A1F2E">Goldfish (0.05, 0.02)</text>
  <text x="150" y="356" text-anchor="start" font-size="14" fill="#1A1F2E">Bird (0.15, 0.10)</text>
  <text x="292" y="338" text-anchor="start" font-size="14" fill="#1A1F2E">Cat (0.25, 0.20)</text>
  <text x="296" y="384" text-anchor="start" font-size="14" fill="#1A1F2E">Rabbit (0.26, 0.05)</text>
  <text x="415" y="241" text-anchor="start" font-size="14" fill="#1A1F2E">Dog (0.45, 0.50)</text>
  <text x="683" y="116" text-anchor="end" font-size="14" fill="#1A1F2E">Tiger (0.90, 0.85)</text>
  <text x="740" y="167" text-anchor="start" font-size="14" fill="#1A1F2E">Shark (0.95, 0.75)</text>
</svg>
          <p class="figure-caption"><strong>Figure 3-2</strong> A 2D vector: the positions of 7 animals in the "size + ferocity" coordinate system. Cat and rabbit have almost the same size, while bird and goldfish are smaller; dog is in the middle; tiger and shark are in the upper right, with shark largest in size and tiger highest in ferocity</p>
        </div>

        
### Iteration: represent a word with a sequence of numbers

        
Since one number is not enough, use a sequence of numbers. Each number represents one feature dimension. For example, use 4 numbers to describe an animal: `[size, ferocity, flies, aquatic]`. Each dimension takes a value from 0 to 1, where 0 means not at all and 1 means very strong.

<div class="callout callout-tip">
<div class="callout-title">Describing 7 animals with numbers</div>
          <p style="margin:0 0 6px">Cat = [0.25, 0.20, 0.0, 0.0] (small, somewhat fierce, cannot fly, not aquatic)</p>
          <p style="margin:0 0 6px">Dog = [0.45, 0.50, 0.0, 0.0] (medium, fairly fierce, cannot fly, not aquatic)</p>
          <p style="margin:0 0 6px">Tiger = [0.90, 0.85, 0.0, 0.0] (large, very fierce, cannot fly, not aquatic)</p>
          <p style="margin:0 0 6px">Shark = [0.95, 0.75, 0.0, 1.0] (largest, very fierce, cannot fly, aquatic)</p>
          <p style="margin:0 0 6px">Rabbit = [0.26, 0.05, 0.0, 0.0] (about as large as a cat, gentle, cannot fly, not aquatic)</p>
          <p style="margin:0 0 6px">Bird = [0.15, 0.10, 1.0, 0.0] (small, gentle, can fly, not aquatic)</p>
          <p style="margin:0">Goldfish = [0.05, 0.02, 0.0, 1.0] (tiny, gentle, cannot fly, aquatic)</p>
        </div>
        
This sequence of numbers is called a **vector**. Each number is called a "dimension". Looking at the vectors above, you can spot patterns:

        
- **Cat, dog, tiger**: The first two dimensions (size, ferocity) grow steadily, while the last two are 0; they are all terrestrial mammals.
- **Cat and rabbit**: Almost the same size (0.25 / 0.26), and both are gentle; **bird** is smaller, but its "flies" dimension is 1, unlike cat and rabbit.
- **Shark and goldfish**: Their "aquatic" dimension is 1, but shark is large and fierce while goldfish is small and gentle.
- **Tiger vs. shark**: Close in size and ferocity, but one is terrestrial and one is aquatic; the vectors differ in the 4th dimension.

        
That is the power of vectors: **words with similar meanings have similar vectors; words with different meanings differ along the corresponding dimensions.**

        
### How to measure similarity: dot product and cosine similarity

        
With vectors in hand, how do we quantify how similar two vectors are? The most intuitive method is the **dot product**: multiply corresponding positions and add them up. The larger the dot product, the more the two vectors point in the same direction.

<div class="callout callout-tip">
<div class="callout-title">Hand-calculating dot products: several comparisons</div>
          <p style="margin:0 0 6px"><strong>Cat · tiger</strong> = 0.25×0.90 + 0.20×0.85 + 0×0 + 0×0 = 0.225 + 0.170 = <strong>0.395</strong></p>
          <p style="margin:0 0 6px"><strong>Cat · dog</strong> = 0.25×0.45 + 0.20×0.50 + 0×0 + 0×0 = 0.1125 + 0.100 = <strong>0.213</strong></p>
          <p style="margin:0 0 6px"><strong>Cat · rabbit</strong> = 0.25×0.26 + 0.20×0.05 + 0×0 + 0×0 = 0.065 + 0.010 = <strong>0.075</strong></p>
          <p style="margin:0 0 6px"><strong>Cat · goldfish</strong> = 0.25×0.05 + 0.20×0.02 + 0×0 + 0×1.0 = 0.0125 + 0.004 = <strong>0.0165</strong> (float32 has tiny internal rounding errors; the lab displays 4 decimal places)</p>
          <p style="margin:0"><strong>Tiger · shark</strong> = 0.90×0.95 + 0.85×0.75 + 0×0 + 0×1.0 = 0.855 + 0.6375 = <strong>1.4925 ≈ 1.493</strong></p>
        </div>
        
Looking at the results: the dot product of cat and tiger (0.395) is far larger than that of cat and goldfish (0.0165), which matches intuition. But notice that the dot product of tiger · shark (1.493) is much larger than that of cat · tiger: this is because the tiger and shark vectors are longer (their values are larger), and **the dot product is affected by vector length**.

        
#### Problem: the dot product is unfair

        
If you multiply every number in the tiger vector by 2, the dot product also doubles, but the tiger's "direction" has not changed. Two vectors with exactly the same direction but different lengths can have very different dot products, which is unfair. We need a similarity measure that looks only at direction, not length.

        
#### Solution: cosine similarity

        
**Cosine similarity** = dot product ÷ (length of vector A × length of vector B). Normalize the vectors first (make their length 1), then compute the dot product. This way we look only at direction, not length.

<div class="callout callout-tip">
<div class="callout-title">Hand-calculating cosine similarity (4D vectors)</div>
          <p style="margin:0 0 6px">Vector length formula: |v| = √(v₁² + v₂² + v₃² + v₄²)</p>
          <p style="margin:0 0 6px">|cat| = √(0.25² + 0.20² + 0² + 0²) = √0.1025 ≈ 0.320</p>
          <p style="margin:0 0 6px">|tiger| = √(0.90² + 0.85² + 0² + 0²) = √1.5325 ≈ 1.238</p>
          <p style="margin:0 0 6px">|goldfish| = √(0.05² + 0.02² + 0² + 1²) = √1.0029 ≈ 1.001</p>
          <p style="margin:0 0 6px"><strong>cos(cat, tiger)</strong> = 0.395 ÷ (0.320 × 1.238) ≈ <strong>0.997</strong> (both are terrestrial carnivores, so their directions are almost identical)</p>
          <p style="margin:0 0 6px"><strong>cos(cat, dog)</strong> = 0.213 ÷ (0.320 × 0.673) ≈ <strong>0.987</strong></p>
          <p style="margin:0 0 6px"><strong>cos(cat, rabbit)</strong> = 0.075 ÷ (0.320 × 0.265) ≈ <strong>0.885</strong></p>
          <p style="margin:0"><strong>cos(cat, goldfish)</strong> = 0.0165 ÷ (0.320 × 1.001) ≈ <strong>0.0515</strong> (one is terrestrial and one is aquatic, so their directions are nearly perpendicular)</p>
        </div>
        
Cosine similarity ranges from [-1, 1]:

        
- **Close to 1**: The directions are almost the same, and the meanings are very similar (cat and tiger 0.997, both terrestrial carnivores).
- **Close to 0**: The directions are perpendicular, and the meanings are unrelated (cat and goldfish 0.0515, one terrestrial and one aquatic).
- **Close to -1**: The directions are opposite, and the meanings are opposite.

        
Large language models use cosine similarity to judge whether word meanings are similar. Note: cat and goldfish have a cosine similarity of only 0.0515 because goldfish's "aquatic" dimension is 1 while cat's is 0. **The more dimensions, the stronger the discrimination; a 4D vector can already clearly distinguish terrestrial and aquatic animals.**

        
#### Another measure: Euclidean distance

        
Besides the dot product and cosine, there is **Euclidean distance**: the straight-line distance between the endpoints of two vectors. Formula: √((x₁-y₁)² + (x₂-y₂)² + ...). The smaller the distance, the more similar.

<div class="callout callout-tip">
<div class="callout-title">Comparing Euclidean distances</div>
          <p style="margin:0 0 6px">distance(cat, tiger) = √((0.25-0.90)² + (0.20-0.85)²) = √(0.4225 + 0.4225) ≈ <strong>0.919</strong></p>
          <p style="margin:0 0 6px">distance(cat, dog) = √((0.25-0.45)² + (0.20-0.50)²) = √(0.04 + 0.09) ≈ <strong>0.361</strong></p>
          <p style="margin:0">distance(cat, rabbit) = √((0.25-0.26)² + (0.20-0.05)²) = √(0.0001 + 0.0225) ≈ <strong>0.150</strong></p>
        </div>
        
Euclidean distance looks at the "difference in absolute position", while cosine similarity looks at the "difference in direction". In large language models, word vectors usually use cosine similarity because we care about semantic direction rather than the absolute length of the vector.

        
### Vector addition: combining features

        
Adding two vectors means adding the numbers at corresponding positions. Intuitively, this combines two features.

<div class="callout callout-tip">
<div class="callout-title">Adding animal vectors</div>
          <p style="margin:0 0 6px">Cat + tiger = [0.25+0.90, 0.20+0.85, 0+0, 0+0] = [1.15, 1.05, 0, 0]</p>
          <p style="margin:0 0 6px">Meaning: a "super felid" even bigger and fiercer than a tiger (the values exceed 1 because they are not normalized)</p>
          <p style="margin:0 0 6px">Bird + goldfish = [0.15+0.05, 0.10+0.02, 1.0+0, 0+1.0] = [0.20, 0.12, 1.0, 1.0]</p>
          <p style="margin:0">Meaning: a "flying fish" that both flies and swims; vector addition can combine concepts that do not exist in nature</p>
        </div>
        
A classic example is analogical reasoning with word vectors: **king - man + woman ≈ queen**. This shows that semantic relationships are hidden in vector space: subtract the "male" feature and add the "female" feature, and you get "queen" from "king". LLM word vectors can learn such relationships automatically, with no manual specification.

        
### High-dimensional vectors: word vectors in LLMs

        
The examples above use only 4 dimensions (size, ferocity, flies, aquatic), but a word's real meaning is far more complex than 4 features. For example, the word "cat" also includes: whether it has fur, whether it catches mice, whether it is a pet, what sound it makes, its relationship with humans... These all need dimensions to express.

<div class="callout callout-tip">
<div class="callout-title">Word vector dimensions of different models</div>
          <p style="margin:0 0 6px">This project's quickstart teaching model: <strong>256 dimensions</strong> (4 layers, 4 heads)</p>
          <p style="margin:0 0 6px">This project's default small preset: <strong>512 dimensions</strong> (8 layers, 8 heads)</p>
          <p style="margin:0 0 6px">GPT-2: <strong>768 dimensions</strong></p>
          <p style="margin:0 0 6px">GPT-3: <strong>12288 dimensions</strong></p>
          <p style="margin:0">LLaMA-7B: <strong>4096 dimensions</strong></p>
        </div>
        
The higher the dimension, the more nuanced the features it can represent, but the more computation it requires (the cost of matrix multiplication grows with the square of the dimension). You can imagine it as describing all the semantic features of a word with thousands of numbers, and these features are **not specified by hand**: the model learns them automatically from massive amounts of text. The model might learn that dimension 137 means "is cute" and dimension 2048 means "is related to water"; we do not need to define these in advance.

        
This is the magic of deep learning: **we only provide data and objectives, and the model discovers useful feature representations on its own.**

        
## Knowledge Cards

### Card 1: Why can't we just assign each word an ID?

- **Question**: Why can't we just assign each word an ID?
- **30-second intuition**: An ID is like a student number: it only says "who it is", not "who it resembles".
- **Look at the figure**: Figure 3-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Number cat, tiger, and goldfish two different ways, compute the differences each time, and see whether the conclusion flips.
- **One-sentence definition**: An ID is an arbitrary order; change the ordering and the distances change, so it cannot carry meaning.
- **Common misconception**: Directly comparing the dot products of vectors with different lengths.
- **Check question**: Can you hand-calculate the dot product, magnitude, and cosine similarity of two 4D vectors?

### Card 2: What does cosine similarity actually measure?

- **Question**: What does cosine similarity actually measure?
- **30-second intuition**: It is like looking at the directions of two arrows, not how long the arrows are.
- **Look at the figure**: Figure 3-2. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Use (1,2) and (2,1): the dot product is 4, both magnitudes are √5, and the cosine is 0.8.
- **One-sentence definition**: Cosine equals the dot product divided by the product of the two magnitudes; it looks only at the angle and ranges from -1 to 1.
- **Common misconception**: Assuming cosine "is always positive".
- **Check question**: Can you state the range of cosine similarity and what 1, 0, and -1 each represent?

### Card 3: Where do word vectors come from?

- **Question**: Where do word vectors come from?
- **30-second intuition**: They are not a dictionary filled in by a teacher, but coordinates the model learns from many sentences.
- **Look at the figure**: Figure 3-3. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Run `labs/01_vector.py` and compare the cosine scores for cat–tiger and cat–goldfish.
- **One-sentence definition**: Word vectors are learned parameters; training usually places words with similar contexts close together in space.
- **Common misconception**: Forgetting to normalize vectors before storing them in an index.
- **Check question**: Can you explain why word vectors usually use cosine rather than the raw dot product?

## Terminology Cards

- **Vector**: An ordered list of numbers that can represent direction, position, or features. Role: Turns objects into coordinates that can be computed and compared. [Glossary](../site/en/glossary.html#term-vector)
- **Cosine Similarity**: The cosine of the angle between two vectors; it measures direction rather than length. Role: Compares semantic closeness between texts, Embeddings, or retrieved passages. [Glossary](../site/en/glossary.html#term-cosine-similarity)
- **Embedding**: A lookup representation that maps discrete Token IDs to continuous Vectors. Role: Makes Token meaning and relationships computable with Vector operations. [Glossary](../site/en/glossary.html#term-embedding)
- **Matrix**: A table of numbers arranged in rows and columns, also viewed as a linear transformation. Role: Performs projection, scaling, rotation, and feature mixing in batches. [Glossary](../site/en/glossary.html#term-matrix)
- **Token**: The smallest unit of text the model reads and writes, such as a character, word, or subword piece. Role: Turns raw text into the integer sequence the model processes. [Glossary](../site/en/glossary.html#term-token)

## Summary

        
We started from the question "How does a computer know how similar two words are?" and went through a complete iterative process:

        
1. **Numbering scheme**: Give each word an ID → fails; IDs carry no meaning
2. **One-dimensional score**: Use a single number (such as size) → not enough; one dimension cannot hold rich meaning
3. **Vectors**: Represent a word with a sequence of numbers → succeeds; multiple dimensions can express rich features
4. **Dot product**: Quantify similarity → flawed; affected by vector length
5. **Cosine similarity**: Normalize first and look only at direction → mature solution; the standard practice in LLMs

        
Vectors are the most basic tool LLMs use to process language: every word, every character, and every token becomes a vector, and all computations (attention, feed-forward networks, training) happen in vector space. Once you understand vectors, you understand 80% of the mathematical foundation of LLMs.

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
             Run it: hand-calculate vector similarity
          </div>
```text
uv run python labs/01_vector.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">Hand-calculate vector addition, dot products, and cosine similarity, and use numbers to prove that "cat and tiger are more alike than cat and goldfish".</p>
        </div>
        
        
### Code walkthrough: the core of 01_vector.py

```python
# 4D vectors for 7 animals: [size, ferocity, flies, aquatic]
cat = torch.tensor([0.25, 0.20, 0.0, 0.0])
tiger = torch.tensor([0.90, 0.85, 0.0, 0.0])
shark = torch.tensor([0.95, 0.75, 0.0, 1.0])
rabbit = torch.tensor([0.26, 0.05, 0.0, 0.0])

dot = torch.dot(cat, tiger)  # dot product: multiply corresponding positions and add = 0.395
cos = torch.dot(cat, tiger) / (cat.norm() * tiger.norm())  # cosine similarity ≈ 0.997
dist = torch.norm(cat - tiger)  # Euclidean distance ≈ 0.919
```
        
`torch.tensor()` creates a vector, `torch.dot()` computes the dot product, `.norm()` computes vector length, and `torch.norm(a-b)` computes Euclidean distance. Cosine similarity = dot product ÷ the product of the lengths; it looks only at direction, not length.

<div class="code-ref">Corresponding code: labs/01_vector.py</div>
      
<figure class="chart-figure" data-chart="vector-similarity" data-fallback="../diagrams/vector-similarity.svg">
  <div class="chart-stage" role="img" aria-label="Word vectors of 7 animals in a 3D coordinate system and their cosine similarities"></div>
  <noscript><img src="../diagrams/vector-similarity.svg" alt="The static fallback figure shows only three representative animals: cat and tiger point in almost the same direction, while cat and goldfish are nearly perpendicular"></noscript>
  <figcaption>Figure 3-3 Word vectors of 7 animals in the "size / ferocity / aquatic" 3D view (the "flies" dimension is not drawn; the static fallback shows only three representatives). Cat and tiger have cosine 0.997, while cat and goldfish have only 0.0515; cosine looks only at direction.</figcaption>
</figure>

<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">Rotate it (interactive)</div>
<p style="margin:0 0 6px">The figure above is a static projection. The demo below presents the same three vectors in a 3D coordinate system; you can drag to rotate and scroll to zoom, and by turning to different angles you can see what "cat and tiger point almost the same way, cat and goldfish are nearly perpendicular" looks like in 3D.</p>
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)"><a href="site/demos/vector-3d.html" target="_blank">Open the 3D vector demo →</a></p>
        </div>

<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">Run it (corresponding lab)</div>
```text
uv run python labs/01_vector.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">Observe the difference in cosine similarity between cat–tiger and cat–goldfish.</p>
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">The animal vectors in the output show only 2 decimal places: PyTorch stores decimals as float32 by default, and 0.2 cannot be represented exactly in binary, so internally it is 0.2000000029...; dot products, cosine, and other computations still use full precision.</p>
        </div>
<figure class="chart-figure" data-chart="vector-evolution" data-fallback="../diagrams/vector-evolution.svg">
  <div class="chart-stage" role="img" aria-label="From vocabulary IDs to one-hot to dense vectors, and finally measuring similarity with dot product and cosine"></div>
  <noscript><img src="../diagrams/vector-evolution.svg" alt="From IDs to one-hot to dense vectors: one-hot vectors are pairwise orthogonal, while dense vectors bring cat and tiger close in direction"></noscript>
  <figcaption>Figure 3-4 From vocabulary IDs to one-hot to dense vectors: the three one-hot vectors are pairwise orthogonal, equally distant from one another, and only say "who it is"; dense vectors are what make cat and tiger point in similar directions. The interactive 3D view takes the first three semantic dimensions (size, ferocity, can fly), where "can fly" is 0 for all three animals; the static fallback draws only the size and ferocity axes. The two sets of axes mean different things: the one-hot axes are three vocabulary positions, while the dense-vector axes are semantic dimensions; here they are placed in the same schematic box for comparison.</figcaption>
</figure>

## Common Mistakes

- **Directly comparing dot products of vectors with different lengths.** Long vectors have a natural advantage; a large dot product does not mean greater semantic similarity. Normalize first or use cosine instead.
- **Assuming cosine "is always positive".** Its range is `[-1, 1]`, and it is negative when the directions are opposite; thresholds must be calibrated against the actual distribution, never assumed to start at 0.
- **Forgetting to normalize vectors before indexing them.** With inner-product retrieval, long documents systematically rank higher and look "highly relevant".
- **Mixing thresholds for cosine and Euclidean distance.** The two have different scales; the same 0.8 can mean very similar under cosine and far apart under distance.
- **Using IDs or single-dimensional scores instead of vectors.** IDs carry no meaning, one dimension cannot hold multiple features, and changing the order changes the conclusion.

## Self-Check

> If you get an item wrong, go back to this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, go back to the "By hand / demo" items.

- [ ] I can hand-calculate the dot product, magnitude, and cosine similarity of two 4D vectors;
- [ ] I can state the range of cosine similarity and what 1, 0, and -1 each represent;
- [ ] I can explain why word vectors usually use cosine rather than the raw dot product;
- [ ] I can explain the relationship between "normalize vectors first, then take the inner product" and "compute cosine directly";
- [ ] I can run `labs/01_vector.py` successfully and explain the score difference between cat–tiger and cat–goldfish.

<div class="think-box exercise-box" id="exercises-ch2">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>Cat · tiger = 0.395, cat · goldfish = 0.0165. Why are the cosine similarities about 0.997 and 0.0515, respectively? What does cosine actually look at?</li>
            <li>If you multiply every component of cat's vector by 10, how do the cosine similarity and Euclidean distance change?</li>
            <li>Run `labs/01_vector.py`, change cat's "flies" dimension from 0 to 0.8, then look at the cosine similarities for cat–tiger and cat–goldfish again, and explain whether the ranking changes and why.</li>
          </ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>Cosine is the dot product divided by the product of the two vector lengths; it looks only at direction, not length. Cat and tiger point in similar directions, while cat and goldfish differ greatly in direction.</li>
              <li>Cosine stays unchanged (the direction does not change); Euclidean distance grows by a factor of 10.</li>
              <li>Cosine only looks at direction: once cat's vector gains a nonzero dimension, its magnitude grows and its direction shifts, the angle with tiger (flies = 0) increases, and similarity drops; its similarity with goldfish also changes. Whether the ranking flips depends on the size of the shift, which shows that "adding one more dimension" is enough to change nearest-neighbor relationships, so vector design must fit the task.</li>
            </ol>
          </details>
        </div>
