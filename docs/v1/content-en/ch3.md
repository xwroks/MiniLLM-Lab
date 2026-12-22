---
id: ch3
order: 3
number: '04'
section: Math Foundations
title: Matrices and Linear Transformations
nav_title: Matrices and Linear Maps
subtitle: How one layer transforms a set of numbers
level: Beginner
path: Main track
math_level: 2
code_level: 2
visual_min: 3
practice_min: 3
archetype: concept
duration: 30
prereq:
- ch2
objectives:
- State how the result shape changes after matrix multiplication
- Compute the parameter count of a fully connected layer (e.g., 768 → 3072), including bias
- Show in one line of formulas why two linear layers without activation are equivalent to one
- Read from the determinant what a linear transformation does to area (enlarge, shrink, flip, flatten)
objective_exercises:
- [3]
- [2]
- [3]
- [1]

labs:
- labs/02_matrix.py
commands:
- uv run python labs/02_matrix.py
format: markdown---

<div class="callout callout-tip">
<div class="callout-title">Stuck?</div>
          <p style="margin:0">First read <a href="basics.html#basic3">Basics 3: Matrices and Linear Transformations</a>, hand-calculate a matrix times a vector once, then come back.</p>
        </div>

        
<div class="figure">
<svg style="max-width:1000px" viewBox="0 0 1000 340" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Matrix multiplication: a 2×3 weight matrix W times a 3D column vector x gives a 2D output y">
  <title>Matrix multiplication: W(2×3) × x(3) = y(2)</title>
  <style>@media (prefers-reduced-motion: reduce) { }</style>
  <text x="240" y="48" text-anchor="middle" font-size="16" font-weight="700" fill="#4338CA">Weight matrix W (2×3)</text>
  <rect x="80" y="70" width="320" height="150" rx="8" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <text x="175" y="110" text-anchor="middle" font-size="16" fill="#1A1F2E">1</text>
  <text x="245" y="110" text-anchor="middle" font-size="16" fill="#1A1F2E">0</text>
  <text x="315" y="110" text-anchor="middle" font-size="16" fill="#1A1F2E">1</text>
  <text x="175" y="175" text-anchor="middle" font-size="16" fill="#1A1F2E">0</text>
  <text x="245" y="175" text-anchor="middle" font-size="16" fill="#1A1F2E">1</text>
  <text x="315" y="175" text-anchor="middle" font-size="16" fill="#1A1F2E">1</text>
  <text x="145" y="245" text-anchor="middle" font-size="14" fill="#5A6172">Rows = outputs, columns = inputs</text>
  <text x="515" y="48" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">Input x (3)</text>
  <rect x="470" y="85" width="90" height="120" rx="8" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <text x="515" y="125" text-anchor="middle" font-size="16" fill="#1A1F2E">1</text>
  <text x="515" y="160" text-anchor="middle" font-size="16" fill="#1A1F2E">2</text>
  <text x="515" y="195" text-anchor="middle" font-size="16" fill="#1A1F2E">3</text>
  <text x="515" y="245" text-anchor="middle" font-size="14" fill="#5A6172">Column vector</text>
  <text x="435" y="160" text-anchor="middle" font-size="24" fill="#5A6172">×</text>
  <text x="600" y="160" text-anchor="middle" font-size="24" fill="#5A6172">=</text>
  <text x="720" y="48" text-anchor="middle" font-size="16" font-weight="700" fill="#0E7490">Output y (2)</text>
  <rect x="660" y="105" width="120" height="80" rx="8" fill="#ECFEFF" stroke="#06B6D4" stroke-width="2"/>
  <text x="720" y="140" text-anchor="middle" font-size="17" fill="#1A1F2E">4</text>
  <text x="720" y="175" text-anchor="middle" font-size="17" fill="#1A1F2E">5</text>
  <text x="720" y="245" text-anchor="middle" font-size="14" fill="#5A6172">2D output</text>
  <text x="320" y="292" text-anchor="middle" font-size="16" fill="#1A1F2E">y₁ = 1·1 + 0·2 + 1·3 = 4</text>
  <text x="680" y="292" text-anchor="middle" font-size="16" fill="#1A1F2E">y₂ = 0·1 + 1·2 + 1·3 = 5</text>
  <text x="500" y="318" text-anchor="middle" font-size="14" fill="#5A6172">Each output = one row of the weight matrix × the input column vector (a weighted sum)</text>
</svg>
<p class="figure-caption"><strong>Figure 4-1</strong> Matrix multiplication: weight matrix W (2×3) times input column vector x (3D) gives the 2D output y; the 2 rows of W correspond to 2 outputs and the 3 columns to 3 inputs, and each output is a weighted sum of the input components.</p>
</div>
        
### Opening question

        
In the previous chapter, we learned that words can be represented by vectors. But what a neural network does is turn one vector into another, for example, turning "the vector of the input word" into "the probability distribution of the next word". What do we use to represent this transformation?

        
### Minimal approach: each output = a weighted sum of the inputs

        
Suppose the input is a 3D vector [x1, x2, x3] and we want a 2D output [y1, y2]. The simplest idea: each output is a weighted sum of all the inputs.

<div class="callout callout-tip">
<div class="callout-title">Weighted sum</div>
          <p style="margin:0 0 8px">y1 = w11·x1 + w12·x2 + w13·x3</p>
          <p style="margin:0">y2 = w21·x1 + w22·x2 + w23·x3</p>
        </div>
        
There are 6 weights here (w11, w12, w13, w21, w22, w23). If you arrange them in a table with 2 rows and 3 columns, you get a **matrix**.

        
### Where it falls short: writing formulas by hand is too cumbersome

        
If the input is 512-dimensional and the output is also 512-dimensional, you would have to write 512 formulas, each with 512 terms, for a total of 260,000 weights. Writing that by hand is simply impossible. We need a concise way to represent this "weighted sum" operation.

        
### Iteration: matrix multiplication

Matrix multiplication is the concise notation for a "weighted sum": an (m×n) matrix multiplied by an (n×k) matrix gives an (m×k) matrix, and each element is "row times column, then add". This sentence usually does not click on the first read because it packs three ideas into one line. Let's unpack it below and work through a small set of numbers by hand.

First, let's be clear about the problem it solves. If the input is 512-dimensional and the output is also 512-dimensional, you would have to write 512 formulas with 512 terms each; the weights alone number 260,000. What a matrix does is simple: arrange these weights in a table, then define one uniform algorithm so that "computing all the weighted sums" becomes a single table operation.

**In one sentence**: Matrix multiplication = repeat "row times column, then add" once for each row.

#### Hand calculation: one row of W produces one output

Let the weight matrix W have 2 rows and 3 columns, and let the input x be 3 numbers:

- Row 1 of W: 0.5, −1, 2
- Row 2 of W: 1, 1, −0.5
- x: 2, 1, 4

<div class="figure">
<svg style="max-width:820px" viewBox="0 0 820 366" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Hand-calculating matrix times vector: the two rows of W are each multiplied term by term with x and summed, giving the two components of y, 8 and 1">
  <title>Row times column: each row of W(2×3) is multiplied term by term with x(3) and summed</title>
  <style>
    @keyframes mv-lit-w { 0% { fill: #EEF2FF; } 14% { fill: #C7D2FE; } 72% { fill: #C7D2FE; } 100% { fill: #EEF2FF; } }
    @keyframes mv-lit-x { 0% { fill: #DBEAFE; } 14% { fill: #93C5FD; } 72% { fill: #93C5FD; } 100% { fill: #DBEAFE; } }
    @keyframes mv-keep { 0% { fill: #ECFEFF; } 100% { fill: #A5F3FC; } }
    .hl-a { animation: mv-lit-w 2.4s ease-in-out 0.2s 1 both; }
    .hl-b { animation: mv-lit-w 2.4s ease-in-out 0.55s 1 both; }
    .hl-c { animation: mv-lit-w 2.4s ease-in-out 0.9s 1 both; }
    .hl-d { animation: mv-lit-w 2.4s ease-in-out 3.4s 1 both; }
    .hl-e { animation: mv-lit-w 2.4s ease-in-out 3.75s 1 both; }
    .hl-f { animation: mv-lit-w 2.4s ease-in-out 4.1s 1 both; }
    .xl-a { animation: mv-lit-x 2.4s ease-in-out 0.2s 1 both, mv-lit-x 2.4s ease-in-out 3.4s 1 forwards; }
    .xl-b { animation: mv-lit-x 2.4s ease-in-out 0.55s 1 both, mv-lit-x 2.4s ease-in-out 3.75s 1 forwards; }
    .xl-c { animation: mv-lit-x 2.4s ease-in-out 0.9s 1 both, mv-lit-x 2.4s ease-in-out 4.1s 1 forwards; }
    .keep-1 { animation: mv-keep 0.6s ease-out 2.6s 1 both; }
    .keep-2 { animation: mv-keep 0.6s ease-out 5.6s 1 both; }
    @media (prefers-reduced-motion: reduce) {
      .hl-a, .hl-b, .hl-c, .hl-d, .hl-e, .hl-f, .xl-a, .xl-b, .xl-c, .keep-1, .keep-2 { animation: none; }
    }
  </style>
  <text x="216" y="40" text-anchor="middle" font-size="16" font-weight="700" fill="#4338CA">Weight matrix W (2×3)</text>
  <text x="466" y="40" text-anchor="middle" font-size="16" font-weight="700" fill="#1D4ED8">Input x (3)</text>
  <text x="680" y="40" text-anchor="middle" font-size="16" font-weight="700" fill="#0E7490">Output y (2)</text>
  <rect class="hl-a" x="70" y="64" width="92" height="64" rx="6" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <rect class="hl-b" x="170" y="64" width="92" height="64" rx="6" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <rect class="hl-c" x="270" y="64" width="92" height="64" rx="6" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <rect class="hl-d" x="70" y="136" width="92" height="64" rx="6" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <rect class="hl-e" x="170" y="136" width="92" height="64" rx="6" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <rect class="hl-f" x="270" y="136" width="92" height="64" rx="6" fill="#EEF2FF" stroke="#4F46E5" stroke-width="2"/>
  <text x="116" y="101" text-anchor="middle" font-size="17" fill="#1A1F2E">0.5</text>
  <text x="216" y="101" text-anchor="middle" font-size="17" fill="#1A1F2E">−1</text>
  <text x="316" y="101" text-anchor="middle" font-size="17" fill="#1A1F2E">2</text>
  <text x="116" y="173" text-anchor="middle" font-size="17" fill="#1A1F2E">1</text>
  <text x="216" y="173" text-anchor="middle" font-size="17" fill="#1A1F2E">1</text>
  <text x="316" y="173" text-anchor="middle" font-size="17" fill="#1A1F2E">−0.5</text>
  <rect class="xl-a" x="430" y="64" width="72" height="48" rx="6" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <rect class="xl-b" x="430" y="120" width="72" height="48" rx="6" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <rect class="xl-c" x="430" y="176" width="72" height="48" rx="6" fill="#DBEAFE" stroke="#3B82F6" stroke-width="2"/>
  <text x="466" y="94" text-anchor="middle" font-size="17" fill="#1A1F2E">2</text>
  <text x="466" y="150" text-anchor="middle" font-size="17" fill="#1A1F2E">1</text>
  <text x="466" y="206" text-anchor="middle" font-size="17" fill="#1A1F2E">4</text>
  <text x="398" y="148" text-anchor="middle" font-size="24" fill="#5A6172">×</text>
  <text x="568" y="148" text-anchor="middle" font-size="24" fill="#5A6172">=</text>
  <rect class="keep-1" x="634" y="64" width="92" height="64" rx="6" fill="#ECFEFF" stroke="#06B6D4" stroke-width="2"/>
  <rect class="keep-2" x="634" y="136" width="92" height="64" rx="6" fill="#ECFEFF" stroke="#06B6D4" stroke-width="2"/>
  <text x="680" y="102" text-anchor="middle" font-size="20" font-weight="700" fill="#1A1F2E">8</text>
  <text x="680" y="174" text-anchor="middle" font-size="20" font-weight="700" fill="#1A1F2E">1</text>
  <text x="62" y="101" text-anchor="end" font-size="14" fill="#5A6172">Row 1</text>
  <text x="62" y="173" text-anchor="end" font-size="14" fill="#5A6172">Row 2</text>
  <text x="736" y="101" font-size="15" fill="#0E7490">→ y₁</text>
  <text x="736" y="173" font-size="15" fill="#0E7490">→ y₂</text>
  <text x="70" y="266" font-size="16" fill="#1A1F2E">y₁ = 0.5×2 + (−1)×1 + 2×4 = 1 − 1 + 8 = 8</text>
  <text x="70" y="302" font-size="16" fill="#1A1F2E">y₂ = 1×2 + 1×1 + (−0.5)×4 = 2 + 1 − 2 = 1</text>
  <text x="70" y="336" font-size="14" fill="#5A6172">The highlight sweeps one row of W and one column of x in turn: multiply in pairs,</text>
  <text x="70" y="356" font-size="14" fill="#5A6172">then add the three products to get one output component.</text>
</svg>
<p class="figure-caption"><strong>Figure 4-2</strong> One complete row-times-column demonstration: the 2 rows of W are each multiplied term by term with x and summed to produce the 2 components of y; the number of rows determines the output dimension, and the number of columns must equal the input length, or the multiplication is not defined.</p>
</div>

To compute the 1st component of y, you do only three things: take row 1 of W, multiply it with x element by element, and add the three products.

1. Align and multiply: 0.5×2 = 1, (−1)×1 = −1, 2×4 = 8
2. Add the three terms: 1 + (−1) + 8 = 8; this is y₁
3. Switch to row 2 and repeat: 1×2 + 1×1 + (−0.5)×4 = 2 + 1 − 2 = 1; this is y₂

So y = [8, 1]. Three details in these steps are easy to overlook:

- **Repeat once per row of W**: 2 rows mean 2 repetitions, so the output is naturally 2D.
- **Use the full x every time**: only the row of W changes; x stays fixed.
- **Negative weights are subtraction**: −1 times 2 is −2, so do not drop the sign.

#### Why the shapes must line up

Matrix multiplication has only one hard rule: **the number of columns in the left matrix must equal the number of rows in the right matrix**. When this holds, the result shape takes the two "outer" numbers:

| Quantity | Shape | Meaning |
| --- | --- | --- |
| W | 2×3 | 2 outputs, each determined by 3 weights |
| x | 3 (a column vector written 3×1) | 3 input components |
| W @ x | 2 (that is, 2×1) | 2 output components |

An easy way to remember it is "cancel the middle number": (m×n) times (n×k) gives (m×k). The middle n is canceled, provided that the n's on both sides are the same size. Above we have (2×3) times (3×1): the 3's in the middle match, so the result is (2×1).

At real scale: a 768-dimensional input feeding a 3072-dimensional hidden layer is (3072×768) times (768); the middle 768's match, and the output is 3072-dimensional. The weight parameters of this layer are 3072×768 ≈ 2.36 million.

<div class="callout callout-warning">
<div class="callout-title">The three most common ways to get "cannot multiply"</div>
          <p style="margin:0 0 8px">① (2×3) times (2×3): the left has 3 columns and the right has 2 rows; they do not match, so it cannot be multiplied.</p>
          <p style="margin:0 0 8px">② Recording x as a row vector (1×3) and then writing W @ x: the left has 3 columns and the right has 1 row, still no match; either make x a column vector or rewrite it as x @ W.T.</p>
          <p style="margin:0">③ Writing the result as (3×2): the shape is computed, not written. (2×3) times (3×1) can only give (2×1); writing (3×2) means the expression has already become W.T @ x.</p>
        </div>

#### Two readings, the same result

The same multiplication can be viewed from two angles, and both match the numbers above:

- **Row reading** (for hand calculation): the i-th output = the dot product of row i of W with x. One output is determined by one row alone, so "rows = output dimension".
- **Column reading** (for understanding influence): y = x₁·(column 1 of W) + x₂·(column 2 of W) + x₃·(column 3 of W). Each dimension of the output is a mixture of the columns of W, weighted by the input values.

Check the column reading with the numbers above: 2×(0.5, 1) + 1×(−1, 1) + 4×(2, −0.5) = (1, 2) + (−1, 1) + (8, −2) = (8, 1), the same result as the row reading. The row reading is good for hand-calculating one component; the column reading is good for answering "if one input grows, where does the whole output go?"

#### Back to neural networks: y = W @ x + b

A fully connected layer fixes the actions above: x is the input vector, W is the weight matrix, b is the bias vector, and @ denotes matrix multiplication. Taking a 3D input and a 2D output as an example, let's trace the shapes all the way through:

| Step | Shape | Explanation |
| --- | --- | --- |
| x | (3,) | Input vector; its length must equal the number of columns of W |
| W @ x | (2,) | Each component is computed from one row of W |
| + b | (2,) | b has the same shape as the result and is added element-wise |

PyTorch's `nn.Linear(in, out)` stores the weights as `(out, in)`: rows correspond to outputs and columns correspond to inputs, exactly matching "one row computes one output" in hand calculation. So `nn.Linear(3, 2).weight.shape` is `(2, 3)`, and the shape of `bias` is `(2,)`.

For a batch of inputs, x has shape `(batch, in)`, and the same computation is written `y = x @ W.T + b`: matrix multiplication requires "left columns = right rows"; x is (batch, in), so W must be transposed to (in, out) for the shapes to match, giving (batch, out). Transposition does not change what is computed; it only flips the storage layout from "rows = outputs" to "columns = outputs", so every sample can be computed in one pass.

One point about bias: only when `bias=False` is `W @ x` a strictly linear transformation (if the input is all 0, the output is all 0, and the origin stays fixed); the default with b is an affine transformation, though by convention it is still called a linear layer. The parameter count is therefore in×out (weights) plus out (bias).

#### The three-second check

Given any matrix multiplication, ask these three questions in order and you will not go wrong:

1. Do the middle dimensions match: left columns = right rows?
2. What are the outer dimensions: is the result (left rows × right columns)?
3. Who determines whom: for W @ x, row i of W determines only component i of y.

### What matrix multiplication really does: linear transformation

Up to here, matrix multiplication has only been about "how to calculate". This section answers "what it actually does": treat a matrix as an action that acts on the whole plane at once. It does not move a single point; it moves the entire grid, along with the shapes on it.

#### One number to remember it: determinant = area multiplier

First set the input to 2D as well, so the matrix is 2×2 and the change in the plane can be drawn. The meaning of [[2,0],[0,3]] is obvious: stretch horizontally by 2 and vertically by 3. The unit square (side 1, area 1) is stretched into a 2×3 rectangle, and its area becomes 6. The figure below draws the unit square first and then overlays the transformed rectangle; the shapes are drawn step by step, so click "Replay" to watch again, and click the hollow dots to see annotations.

<figure class="chart-figure" data-chart="matrix-transform" data-fallback="../diagrams/matrix-transform.svg">
  <div class="chart-stage" role="img" aria-label="A matrix as a linear transformation"></div>
  <noscript><img src="../diagrams/matrix-transform.svg" alt="A matrix as a linear transformation"></noscript>
  <figcaption>Figure 4-3 Matrix multiplication is a linear transformation: the unit square is stretched by the scaling matrix into a 2×3 rectangle, and the determinant 6 is the area multiplier.</figcaption>
</figure>

The determinant det = 2×3 = 6 is exactly the area multiplier. Remember three corollaries: the area is governed by |det|, where a value greater than 1 enlarges and one less than 1 shrinks; the orientation is governed by the sign, where det less than 0 means a flip (like looking in a mirror, the orientation reverses); and det = 0 means the plane is flattened into a line or even a point, so information is lost and the transformation is not invertible.

#### Three basic actions build every linear transformation

A 2×2 matrix looks varied, but there are only three basic actions:

- **Scaling** [[2,0],[0,3]]: stretch each of the two directions by its factor; a negative factor flips it. Area changes, and when the two factors differ, the aspect ratio changes too.
- **Shear** [[1,k],[0,1]]: pushes the top sideways. Area stays the same, while lengths and angles change.
- **Rotation** [[cosθ,−sinθ],[sinθ,cosθ]]: rotates direction only. Lengths, areas, and angles all stay unchanged.

<figure class="chart-figure" data-chart="linear-transform-zoo" data-fallback="../diagrams/linear-transform-zoo.svg">
  <div class="chart-stage" role="img" aria-label="Three basic shapes of linear transformations: scaling (area changes), shear (area unchanged), rotation (preserves length)"></div>
  <noscript><img src="../diagrams/linear-transform-zoo.svg" alt="Three basic shapes of linear transformations: scaling (area changes), shear (area unchanged), rotation (preserves length)"></noscript>
  <figcaption>Figure 4-4 Three linear transformations: scaling enlarges the area by 6, shear keeps the area at 1, and rotation changes only direction, not shape.</figcaption>
</figure>

The dots in the figure mark the vertices of each shape; when several shapes share a vertex (for example, the origin), the dots are split into petals by shape color to show that they all pass through that point and are not hidden by the shape drawn last.

What all three have in common: straight lines stay straight after transformation, parallel lines stay parallel, and equal distances stay equal. Any 2×2 matrix can be decomposed into "rotation–scaling–rotation" (singular value decomposition; if there is a flip, replace one step with a flip), and shear itself can also be assembled from rotations and scalings. So the answer to "what can a matrix do" is "scaling, shear, rotation, and their combinations".

In the previous figure, the determinants of all three actions are positive. Make one scaling factor negative, for example M = [[−1,0],[0,1]], and the square mirrors across the y-axis: the area is still 1, but the winding direction of the four vertices changes from counterclockwise to clockwise. This is the "flip" when det is less than 0.

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 440" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Flip: matrix M = [[-1,0],[0,1]] mirrors the unit square across the y-axis; the area is still 1, but the winding direction changes from counterclockwise to clockwise">
  <title>Flip: same area, reversed winding direction (det = −1)</title>
  <style>
    @keyframes flip-g { from { fill: #A7F3D0; } to { fill: #059669; } }
    @keyframes flip-r { from { fill: #FECACA; } to { fill: #DC2626; } }
    .fg1 { fill: #059669; animation: flip-g 0.45s ease-out 0.2s 1 both; }
    .fg2 { fill: #059669; animation: flip-g 0.45s ease-out 0.7s 1 both; }
    .fg3 { fill: #059669; animation: flip-g 0.45s ease-out 1.2s 1 both; }
    .fg4 { fill: #059669; animation: flip-g 0.45s ease-out 1.7s 1 both; }
    .fr1 { fill: #DC2626; animation: flip-r 0.45s ease-out 2.6s 1 both; }
    .fr2 { fill: #DC2626; animation: flip-r 0.45s ease-out 3.1s 1 both; }
    .fr3 { fill: #DC2626; animation: flip-r 0.45s ease-out 3.6s 1 both; }
    .fr4 { fill: #DC2626; animation: flip-r 0.45s ease-out 4.1s 1 both; }
    @media (prefers-reduced-motion: reduce) {
      .fg1, .fg2, .fg3, .fg4, .fr1, .fr2, .fr3, .fr4 { animation: none; }
    }
  </style>
  <text x="450" y="34" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">Flip: same area, reversed winding direction</text>
  <text x="450" y="60" text-anchor="middle" font-size="14" fill="#5A6172">M = [[−1,0],[0,1]]: each point's x becomes its negation; the shape mirrors across the y-axis</text>
  <text x="300" y="98" text-anchor="middle" font-size="15" font-weight="700" fill="#059669">Before: counterclockwise (det = +1)</text>
  <text x="570" y="98" text-anchor="middle" font-size="15" font-weight="700" fill="#DC2626">After M: clockwise (det = −1)</text>
  <line x1="190" y1="340" x2="392" y2="340" stroke="#94A3B8" stroke-width="1.2"/>
  <polygon points="392,335 402,340 392,345" fill="#94A3B8"/>
  <line x1="250" y1="390" x2="250" y2="206" stroke="#94A3B8" stroke-width="1.2"/>
  <polygon points="245,206 250,196 255,206" fill="#94A3B8"/>
  <line x1="490" y1="340" x2="700" y2="340" stroke="#94A3B8" stroke-width="1.2"/>
  <polygon points="700,335 710,340 700,345" fill="#94A3B8"/>
  <line x1="620" y1="390" x2="620" y2="206" stroke="#94A3B8" stroke-width="1.2" stroke-dasharray="5 5"/>
  <polygon points="615,206 620,196 625,206" fill="#94A3B8"/>
  <text x="408" y="344" font-size="14" fill="#5A6172">x</text>
  <text x="258" y="202" font-size="14" fill="#5A6172">y</text>
  <text x="716" y="344" font-size="14" fill="#5A6172">x</text>
  <text x="606" y="202" font-size="14" fill="#5A6172">y</text>
  <text x="630" y="222" font-size="13" fill="#64748B">Mirror axis</text>
  <polygon points="250,340 350,340 350,240 250,240" fill="#ECFDF5" stroke="#059669" stroke-width="2"/>
  <polygon points="620,340 520,340 520,240 620,240" fill="#FEF2F2" stroke="#DC2626" stroke-width="2"/>
  <text x="300" y="298" text-anchor="middle" font-size="15" fill="#065F46">Area 1</text>
  <text x="570" y="298" text-anchor="middle" font-size="15" fill="#991B1B">Area 1</text>
  <polygon class="fg1" points="294,334 306,340 294,346"/>
  <polygon class="fg2" points="344,296 350,284 356,296"/>
  <polygon class="fg3" points="306,234 294,240 306,246"/>
  <polygon class="fg4" points="244,284 250,296 256,284"/>
  <polygon class="fr1" points="576,334 564,340 576,346"/>
  <polygon class="fr2" points="514,296 520,284 526,296"/>
  <polygon class="fr3" points="564,234 576,240 564,246"/>
  <polygon class="fr4" points="614,284 620,296 626,284"/>
  <text x="300" y="392" text-anchor="middle" font-size="13" fill="#5A6172">Winding: bottom → right → top → left</text>
  <text x="570" y="392" text-anchor="middle" font-size="13" fill="#5A6172">Winding: bottom → left → top → right</text>
  <text x="450" y="424" text-anchor="middle" font-size="15" fill="#1A1F2E">det = (−1)×1 − 0×0 = −1: |det| sets the area; the sign sets the orientation</text>
</svg>
<p class="figure-caption"><strong>Figure 4-5</strong> Flip: M = [[−1,0],[0,1]] mirrors the square across the y-axis. The area is still 1 (|det| = 1), but the winding direction changes from counterclockwise to clockwise; the sign of det records exactly this orientation.</p>
</div>

Flipping is also a linear transformation: the origin stays fixed, straight lines stay straight, and equal distances remain equal; the entire plane is simply turned over. So "scaling (including negative factors), shear, rotation" already covers all 2×2 matrices.

#### Why it is called "linear": addition order can be swapped

There are only two defining properties: additivity f(x+y)=f(x)+f(y), and homogeneity f(ax)=a·f(x). Put plainly: adding two vectors first and then transforming must give the same result as transforming each first and then adding; stretching a vector by a factor of 3 and then transforming must give the same result as transforming and then stretching by 3.

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 470" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="Additivity illustration: shear matrix M transforms a and b separately and then adds them, landing exactly at the transformed position of a+b">
  <title>Additivity: M(a+b) = Ma + Mb</title>
  <style>
    @keyframes lx-green { from { stroke: #6EE7B7; } to { stroke: #059669; } }
    @keyframes lx-blue { from { stroke: #93C5FD; } to { stroke: #2563EB; } }
    @keyframes lx-purple { from { stroke: #C4B5FD; } to { stroke: #7C3AED; } }
    @keyframes lxf-green { from { fill: #6EE7B7; } to { fill: #059669; } }
    @keyframes lxf-blue { from { fill: #93C5FD; } to { fill: #2563EB; } }
    @keyframes lxf-purple { from { fill: #C4B5FD; } to { fill: #7C3AED; } }
    .lx-a { animation: lx-green 0.5s ease-out 0.3s 1 both; }
    .lx-ah { animation: lxf-green 0.5s ease-out 0.3s 1 both; }
    .lx-b { animation: lx-blue 0.5s ease-out 1.1s 1 both; }
    .lx-bh { animation: lxf-blue 0.5s ease-out 1.1s 1 both; }
    .lx-c { animation: lx-purple 0.5s ease-out 1.9s 1 both; }
    .lx-ch { animation: lxf-purple 0.5s ease-out 1.9s 1 both; }
    @media (prefers-reduced-motion: reduce) {
      .lx-a, .lx-ah, .lx-b, .lx-bh, .lx-c, .lx-ch { animation: none; }
    }
  </style>
  <defs>
    <marker id="lx-axis" markerUnits="userSpaceOnUse" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0,8 3,0 6" fill="#94A3B8"/></marker>
  </defs>
  <text x="450" y="36" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">Why linear: add then transform = transform then add</text>
  <text x="450" y="62" text-anchor="middle" font-size="14" fill="#5A6172">Take shear matrix M = [[1,1],[0,1]], a = (1,0), b = (0,1); then a+b = (1,1)</text>
  <text x="290" y="152" text-anchor="middle" font-size="15" font-weight="700" fill="#4338CA">Before transformation</text>
  <text x="690" y="152" text-anchor="middle" font-size="15" font-weight="700" fill="#0E7490">After transformation: M acts on the same plane</text>
  <g stroke="#E5E7EB" stroke-width="1">
    <line x1="130" y1="210" x2="130" y2="440"/>
    <line x1="200" y1="210" x2="200" y2="440"/>
    <line x1="270" y1="210" x2="270" y2="440"/>
    <line x1="340" y1="210" x2="340" y2="440"/>
    <line x1="410" y1="210" x2="410" y2="440"/>
    <line x1="130" y1="230" x2="410" y2="230"/>
    <line x1="130" y1="300" x2="410" y2="300"/>
    <line x1="130" y1="370" x2="410" y2="370"/>
    <line x1="130" y1="440" x2="410" y2="440"/>
    <line x1="530" y1="210" x2="530" y2="440"/>
    <line x1="600" y1="210" x2="600" y2="440"/>
    <line x1="670" y1="210" x2="670" y2="440"/>
    <line x1="740" y1="210" x2="740" y2="440"/>
    <line x1="810" y1="210" x2="810" y2="440"/>
    <line x1="530" y1="230" x2="810" y2="230"/>
    <line x1="530" y1="300" x2="810" y2="300"/>
    <line x1="530" y1="370" x2="810" y2="370"/>
    <line x1="530" y1="440" x2="810" y2="440"/>
  </g>
  <line x1="130" y1="370" x2="430" y2="370" stroke="#94A3B8" stroke-width="1.2" marker-end="url(#lx-axis)" data-fixed="true"/>
  <line x1="200" y1="440" x2="200" y2="200" stroke="#94A3B8" stroke-width="1.2" marker-end="url(#lx-axis)" data-fixed="true"/>
  <line x1="530" y1="370" x2="830" y2="370" stroke="#94A3B8" stroke-width="1.2" marker-end="url(#lx-axis)" data-fixed="true"/>
  <line x1="600" y1="440" x2="600" y2="200" stroke="#94A3B8" stroke-width="1.2" marker-end="url(#lx-axis)" data-fixed="true"/>
  <line x1="270" y1="370" x2="270" y2="300" stroke="#93C5FD" stroke-width="1.6" stroke-dasharray="5 5"/>
  <line x1="200" y1="300" x2="270" y2="300" stroke="#6EE7B7" stroke-width="1.6" stroke-dasharray="5 5"/>
  <line x1="670" y1="370" x2="740" y2="300" stroke="#93C5FD" stroke-width="1.6" stroke-dasharray="5 5"/>
  <line x1="670" y1="300" x2="740" y2="300" stroke="#6EE7B7" stroke-width="1.6" stroke-dasharray="5 5"/>
  <line x1="200" y1="370" x2="268" y2="370" stroke="#059669" stroke-width="2.5"/>
  <polygon points="270,370 260,365.5 260,374.5" fill="#059669"/>
  <line x1="200" y1="370" x2="200" y2="302" stroke="#2563EB" stroke-width="2.5"/>
  <polygon points="200,300 195.5,310 204.5,310" fill="#2563EB"/>
  <line x1="200" y1="370" x2="268" y2="302" stroke="#7C3AED" stroke-width="3"/>
  <polygon points="270,300 266.2,310.2 259.8,303.8" fill="#7C3AED"/>
  <line class="lx-a" x1="600" y1="370" x2="668" y2="370" stroke="#059669" stroke-width="2.5"/>
  <polygon class="lx-ah" points="670,370 660,365.5 660,374.5" fill="#059669"/>
  <line class="lx-b" x1="600" y1="370" x2="668" y2="302" stroke="#2563EB" stroke-width="2.5"/>
  <polygon class="lx-bh" points="670,300 666.2,310.2 659.8,303.8" fill="#2563EB"/>
  <line class="lx-c" x1="600" y1="370" x2="737" y2="301.5" stroke="#7C3AED" stroke-width="3"/>
  <polygon class="lx-ch" points="740,300 733.1,308.5 729.1,300.5" fill="#7C3AED"/>
  <text x="276" y="362" font-size="14" fill="#059669">a</text>
  <text x="192" y="306" text-anchor="end" font-size="14" fill="#2563EB">b</text>
  <text x="278" y="292" font-size="14" fill="#7C3AED">a+b</text>
  <text x="676" y="362" font-size="14" fill="#059669">Ma</text>
  <text x="676" y="292" font-size="14" fill="#2563EB">Mb</text>
  <text x="748" y="292" font-size="14" fill="#7C3AED">M(a+b)</text>
  <text x="450" y="458" text-anchor="middle" font-size="15" fill="#1A1F2E">The sum of the two edges lands on the same point: Ma + Mb = (1,0) + (1,1) = (2,1) = M(a+b)</text>
</svg>
<p class="figure-caption"><strong>Figure 4-6</strong> Additivity demo: on the right, Ma, Mb, and M(a+b) light up in turn; the endpoints of the blue and green arrows add up to exactly the endpoint of the purple arrow: adding first and then transforming lands on the same point as transforming first and then adding.</p>
</div>

Verify with the numbers in the figure. Take M = [[1,1],[0,1]] (shear), a = (1,0), b = (0,1): a+b = (1,1); Ma = (1,0), Mb = (1,1), M(a+b) = (2,1), while Ma+Mb = (1,0)+(1,1) = (2,1); both sides are equal.

The figure only demonstrates additivity; homogeneity works the same way: stretch a by a factor of 3, and Ma also grows exactly by a factor of 3 with the same direction, so no separate figure is needed.

Geometrically there are three intuitive properties: the origin stays fixed (f(0)=0); straight lines stay straight (they do not bend); points that are equally spaced stay equally spaced (the midpoint is still the midpoint). The latter two also hold for affine transformations with bias, so they only "look linear"; the real dividing line is whether the origin moves, and the criteria are still additivity and homogeneity.

As soon as a bias is added, the origin is shifted away: f(0)=b≠0, and additivity fails immediately. So `W @ x + b` is an affine transformation; strict linearity belongs only to `W @ x`.

#### Stack two layers, still one matrix

One layer is W₁x; two layers are W₂(W₁x) = (W₂W₁)x (setting bias aside for now, since it only contributes an extra translation). The parentheses can move because matrix multiplication is associative: the composition of two linear transformations is still one matrix. In the figure below, shearing first and then scaling has exactly the same effect as applying the composite matrix [[2,2],[0,3]] in one step.

<figure class="chart-figure" data-chart="two-linear-layers" data-fallback="../diagrams/two-linear-layers.svg">
  <div class="chart-stage" role="img" aria-label="Two consecutive linear layers are still equivalent to a single linear layer unless a nonlinearity is inserted in between"></div>
  <noscript><img src="../diagrams/two-linear-layers.svg" alt="Two consecutive linear layers are still equivalent to a single linear layer unless a nonlinearity is inserted in between"></noscript>
  <figcaption>Figure 4-7 Shearing first and then scaling gives the same result as the composite matrix [[2,2],[0,3]] in one step: without a nonlinearity, no matter how many layers you stack, it is still just one matrix.</figcaption>
</figure>

This is exactly why depth must be supported by nonlinearity: if you only stack linear layers, the parameter count grows while the expressive power does not, and the whole network is still equivalent to one matrix. Only by inserting an activation function in between (<a href="ch7.html">Chapter 8: Activation Functions</a>) can a straight line be folded into an arbitrary curve.

## Knowledge Cards

### Card 1: Why is a matrix a "transformation manual"?

- **Question**: Why is a matrix a "transformation manual"?
- **30-second intuition**: Think of a matrix as a machine: drop in a point, get back a new position.
- **Look at the figure**: Figure 4-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Multiply [[2,1],[0,1]] by (1,0) and watch (1,0) move to (2,0).
- **One-sentence definition**: A matrix moves an input vector linearly into the output space according to fixed rules.
- **Common misconception**: Writing `x @ W.T + b` as `x @ W + b` in batched computation.
- **Check question**: Can you multiply `(2×3)` and `(3×4)` matrices and state the result shape?

### Card 2: Why does the determinant equal area scaling?

- **Question**: Why does the determinant equal area scaling?
- **30-second intuition**: The unit square is stretched into a parallelogram; the area scales by some factor, and the determinant is that factor.
- **Look at the figure**: Figure 4-2. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Compute det([[2,1],[0,1]]) = 2×1−1×0 = 2; the area goes from 1 to 2.
- **One-sentence definition**: The 2×2 determinant is the factor by which a transformation scales area; 0 means the plane is flattened.
- **Common misconception**: Forgetting the bias.
- **Check question**: Can you compute the parameter count of `nn.Linear(768, 3072)` (including bias)?

### Card 3: Why can't composed transformations be reordered?

- **Question**: Why can't composed transformations be reordered?
- **30-second intuition**: Putting on socks and then shoes is completely different from putting on shoes and then socks.
- **Look at the figure**: Figure 4-3. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Rotate 90° first and then stretch horizontally, and do it in the reverse order; plot one point for each and compare.
- **One-sentence definition**: Matrix multiplication corresponds to applying transformations one after another; in general AB≠BA, and changing the order changes the result.
- **Common misconception**: Thinking that stacking more linear layers makes the network stronger.
- **Check question**: Can you write the `weight` shape of `nn.Linear(in, out)` and explain how single-sample `W @ x + b` corresponds to batched `x @ W.T + b`?

## Terminology Cards

- **Matrix**: A table of numbers arranged in rows and columns, also viewed as a linear transformation. Role: Performs projection, scaling, rotation, and feature mixing in batches. [Glossary](../site/en/glossary.html#term-matrix)
- **Linear Transformation**: A coordinate transformation that preserves addition and scalar multiplication and can be represented by a Matrix. Role: Provides shared language for rotation, scaling, projection, and linear layers. [Glossary](../site/en/glossary.html#term-linear-transformation)
- **Vector**: An ordered list of numbers that can represent direction, position, or features. Role: Turns objects into coordinates that can be computed and compared. [Glossary](../site/en/glossary.html#term-vector)
- **Fully Connected Layer**: A linear layer where every input feature connects to every output feature, computed as y = Wx + b. Role: Mixes, expands, or reduces features as a basic neural-network linear building block. [Glossary](../site/en/glossary.html#term-fully-connected-layer)
- **Gradient**: A vector of partial derivatives pointing in the direction of steepest increase. Role: Tells training which way and how much to adjust each parameter. [Glossary](../site/en/glossary.html#term-gradient)

## Summary

        
Starting from "how do you turn one vector into another?", we found that weighted sums are the most natural approach, but there are too many weights to write out, so we invented matrices: arrange the weights in a table and use matrix multiplication to compute all the weighted sums at once. Matrix multiplication is a linear transformation: the determinant tells you by what factor it scales area, and additivity and homogeneity say that "add then transform" and "transform then add" are equivalent. Adding a bias makes it an affine transformation, which is the basic operation of every neural network layer.

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
             Run it: hand-calculate matrix multiplication
          </div>
```text
uv run python labs/02_matrix.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">Hand-calculate matrix multiplication, understand scaling and rotation transformations, and see matrix multiplication inside a neural network.</p>
        </div>
        
        
### Code walkthrough: the core of 02_matrix.py

```python
# 1) Linear transformation: a scaling matrix acts on a point in the plane
point = torch.tensor([1.0, 1.0])
scale = torch.tensor([[2.0, 0.0], [0.0, 3.0]])  # x scaled by 2, y scaled by 3
scaled = scale @ point  # → tensor([2., 3.])

# 2) One neural network layer: 1×4 input → 1×3 output (nn.Linear(4, 3))
x = torch.randn(1, 4)  # 1 sample, 4 features (in=4)
linear = torch.nn.Linear(4, 3)  # out=3: weight shape (3, 4), bias shape (3,)
y = linear(x)  # → 1×3
y_manual = x @ linear.weight.T + linear.bias  # batched form, equivalent to linear(x)
```

`@` is shorthand for matrix multiplication. The scaling matrix `[[2,0],[0,3]]` turns the point `[1,1]` into `[2,3]`; each neural network layer is `activation(x @ W.T + b)`, where `W` is stored as `(out, in)`. For a single sample written as a column vector, this is `W @ x + b`; the two forms describe the same set of weighted sums.

<div class="code-ref">Corresponding code: labs/02_matrix.py</div>

<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">Run it (corresponding lab)</div>
```text
uv run python labs/02_matrix.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">Observe how the scaling matrix and rotation matrix act on the same point, and how a 1×4 input becomes a 1×3 output through a 4×3 weight matrix.</p>
        </div>

## Common Mistakes

- **Writing `x @ W.T + b` as `x @ W + b` in batched computation.** `nn.Linear`'s `weight` has shape `(out, in)` and batched input is `(batch, in)`, so it must be transposed before multiplying; only when `in == out` does the wrong form happen to avoid an error.
- **Forgetting the bias.** For `nn.Linear(in, out)`, `weight` is `(out, in)` and the total parameter count is `in×out + out` (including bias); omitting bias makes both GPU memory estimates and parameter-count comparisons too small.
- **Thinking that stacking more linear layers makes the network stronger.** Without nonlinearity, `W₂(W₁x+b₁)+b₂` is still an affine transformation, so the depth is completely wasted.
- **Calling an affine transformation with bias a strict linear transformation.** `W @ x` keeps the origin fixed, while `W @ x + b` translates the origin; the conclusion that "stacking multiple layers equals one layer" is unchanged, but the terminology must be kept straight.
- **Treating matrix multiplication as commutative.** `AB` and `BA` are usually not equal, and sometimes only one order can even be multiplied.
- **Using the element count instead of checking shapes.** Two matrices with the same total number of elements may still not be multipliable; first check whether the middle dimensions in `(m×n)×(n×k)` match.

## Self-Check

> If you get an item wrong, go back to this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, go back to the "By hand / demo" items.

- [ ] I can multiply `(2×3)` and `(3×4)` matrices and state the result shape;
- [ ] I can compute the parameter count of `nn.Linear(768, 3072)` (including bias);
- [ ] I can write the `weight` shape of `nn.Linear(in, out)` and explain how single-sample `W @ x + b` corresponds to batched `x @ W.T + b`;
- [ ] I can use |det| to state the area multiplier and use the sign of det to judge whether there is a flip;
- [ ] I can state the two properties of a linear transformation (additivity, homogeneity) and explain why `W @ x + b` is not strictly linear;
- [ ] I can show in one line of formulas why "two linear layers + no activation" is equivalent to one layer;
- [ ] I can run `labs/02_matrix.py` successfully and match the output to the hand-calculated weighted sums.

<div class="think-box exercise-box" id="exercises-ch3">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>What does the matrix [[2,0],[0,0.5]] do to the unit square? What is its determinant? (Hint: compare with the scaling matrix [[2,0],[0,3]] in the main text; how does the area multiplier change?)</li>
            <li>How many parameters does nn.Linear(768, 3072) have?</li>
            <li>`nn.Linear(4, 3)` receives an input of shape `[B, 4]`; what shape does it output? If you chain an activation-free `nn.Linear(4, 3)` with `nn.Linear(3, 2)`, why is it equivalent to one `nn.Linear(4, 2)`? What is the shape of the composite weight?</li>
          <li>Take M = [[1,1],[0,1]], a = (1,0), b = (0,1). Compute M(a+b) first, then Ma + Mb, to verify additivity; then replace M with the biased f(x) = Mx + (1,1) and explain why additivity fails.</li>
          <li>Run `labs/02_matrix.py`, change the scaling matrix from "x scaled by 2, y scaled by 3" to scaling both directions by 3, record the transformed result and area multiplier, and explain why the determinant can represent area scaling.</li></ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>It stretches the horizontal direction by 2 and flattens the vertical direction by half; the determinant = 2×0.5 = 1, so the area is unchanged.</li>
              <li>Parameter count = 768×3072 + 3072 = 2,362,368 (weights plus bias).</li>
              <li>The output shape is `[B, 3]`. The first layer is `y = W₁x + b₁`, and the second is `z = W₂y + b₂ = (W₂W₁)x + (W₂b₁ + b₂)`, still an affine transformation, equivalent to a 4→2 linear layer; the composite weight `W₂W₁` has shape `(2, 4)`.</li>
              <li>a+b = (1,1), M(a+b) = (2,1); Ma = (1,0), Mb = (1,1), Ma+Mb = (2,1); the two are equal. With bias, f(a) = (2,1), f(b) = (2,2), whose sum is (4,3); but f(a+b) = (3,2), off by exactly (1,1). The bias was added twice, so additivity fails.</li>
              <li>The determinant changes from 2×3=6 to 3×3=9, and the area scaling factor changes with it; the determinant equals the product of the scaling factors along each direction, so it can represent the overall area scaling of a linear transformation. When the determinant is 0, space is flattened and the transformation is not invertible.</li></ol>
          </details>
        </div>
