---
id: basics
order: 48
number: '49'
section: Foundations Supplement
title: Basics volume
nav_title: Basics Volume
subtitle: Twelve catch-up lessons from vectors to language models
level: Optional
path: Prerequisite
math_level: 2
code_level: 1
visual_min: 6
practice_min: 1
duration: 150
archetype: basics
format: markdown
prereq: []
objectives:
- Explain what problem each of the four concepts (vectors, matrices, gradients, and probability) solves
- Hand-calculate one dot product, one gradient update, one softmax, and one cross-entropy
- Explain the main line of evolution from the training loop to language models
objective_exercises:
- [1]
- [2]
- [3]

commands:
- uv run python labs/01_vector.py
- uv run python labs/04_probability.py
- uv run python labs/09_neural_network.py
labs:
- labs/01_vector.py
- labs/02_matrix.py
- labs/03_gradient.py
- labs/04_probability.py
- labs/05_neuron.py
- labs/06_activation.py
- labs/07_loss_function.py
- labs/08_backprop.py
- labs/09_neural_network.py
- labs/10_ngram.py
- labs/11_word_embedding.py
- labs/12_rnn_lstm.py
- labs/17_ffnn_lm.py
- labs/18_softmax.py
- labs/22_optimizers.py---

<section class="chapter" id="basic0">
    <div class="chapter-header">
      <span class="chapter-num">Basics volume · Optional catch-up</span>
      <h2>From Vectors to Language Models: 12 Catch-Up Lessons (Optional)</h2>
    </div>
    <p><strong>This is not an exercise book</strong>, but 12 catch-up lessons for readers with a weak foundation. If you can follow the main track, you can start directly at
      <a href="ch0.html#ch0">Chapter 1</a>; if you get stuck on vectors, matrices, gradients, or neural networks, come back here and review as needed.
      It corresponds to main-track Chapters 3–18 and does not need to be completed in order.</p>
    <div class="callout callout-tip">
      <div class="callout-title">How to use these 12 lessons</div>
      <p style="margin:0 0 8px">Read each lesson for 3–5 minutes first, then run the corresponding lab; when you hit a formula, work through it by hand.
        Quiz answers are folded under each question; write your own answer before expanding them.</p>
      <ol style="margin:0;padding-left:22px;line-height:1.9">
        <li><a href="#basic1">Vectors: how computers represent "similarity"</a></li>
        <li><a href="#basic2">Vector operations: similarity can be computed</a></li>
        <li><a href="#basic3">Matrices and linear transformations</a></li>
        <li><a href="#basic4">Gradients and optimizers</a></li>
        <li><a href="#basic5">Probability and entropy</a></li>
        <li><a href="#basic6">Softmax and sampling</a></li>
        <li><a href="#basic7">Neurons and activation functions</a></li>
        <li><a href="#basic8">Loss functions and backpropagation</a></li>
        <li><a href="#basic9">The training loop</a></li>
        <li><a href="#basic10">Three leaps in language models</a></li>
        <li><a href="#basic11">Logarithms and exponents: where the log in the loss comes from</a></li>
        <li><a href="#basic12">Command line and Python: your first run without panic</a></li>
      </ol>
    </div>
  </section>

<section class="chapter" id="basic1">
    <div class="chapter-header"><span class="chapter-num">Basics 01</span><h2>Vectors: how computers represent "similarity"</h2></div>
    <p><strong>Opening question:</strong> Computers only understand numbers; how do they know that "cat" and "tiger" are more alike than "cat" and "goldfish"?</p>
    <p>Give each feature a score and you get a list of numbers: a vector. For example, cat <span class="inline-code">[0.9, 0.1, 0.8]</span>,
      tiger <span class="inline-code">[0.8, 0.0, 0.9]</span>, and goldfish <span class="inline-code">[0.0, 1.0, 0.1]</span>
      (furry, aquatic, vocal).</p>
    <p><strong>Work it out:</strong> cat·tiger = 0.72 + 0 + 0.72 = 1.44, cosine ≈ 0.99;
      cat·goldfish = 0 + 0.1 + 0.08 = 0.18, cosine ≈ 0.15. The smaller the angle, the closer the meaning.</p>
    <div class="code-block"><pre><code>uv run python labs/01_vector.py</code></pre></div>
    <p><strong>What you should see:</strong> the "cat–tiger" cosine similarity is clearly higher than "cat–goldfish"; scaling the whole vector leaves cosine unchanged.</p>
    <div class="think-box"><div class="think-box-title">Quick check</div>
      <ol><li>If you multiply both the cat and tiger vectors by 10, does cosine change? Does Euclidean distance change? What if you scale only the cat vector?</li></ol>
      <details><summary>Reference answer</summary><p>Scaling both vectors: cosine is unchanged (the angle is unchanged), while Euclidean distance grows by 10×. Scaling only the cat vector: cosine is still unchanged, but Euclidean distance does not simply grow by 10×, because only one endpoint moved.</p></details>
    </div>
  </section>

<section class="chapter" id="basic2">
    <div class="chapter-header"><span class="chapter-num">Basics 02</span><h2>Vector operations: similarity can be computed</h2></div>
    <p>The dot product <span class="inline-code">a·b = Σaᵢbᵢ</span> measures how well two vectors agree in direction; cosine divides by their lengths;
      Euclidean distance measures the positional gap between two points.</p>
    <p><strong>Work it out:</strong> a=[1,2], b=[2,1]: dot product 4, |a|=|b|=√5, cosine 0.8, Euclidean distance √2≈1.414.
      Scale a to [2,4]; cosine is still 0.8, and the distance becomes 3.</p>
    <div class="code-block"><pre><code>uv run python labs/01_vector.py</code></pre></div>
    <p><strong>Key insight:</strong> cosine cares about direction, Euclidean distance cares about position; the word-vector analogy "king − man + woman ≈ queen" is direction arithmetic.</p>
    <figure class="chart-figure" data-chart="vector-similarity" data-fallback="../diagrams/vector-similarity.svg">
      <div class="chart-stage" role="img" aria-label="Word vectors of 7 animals in a 3D coordinate system and their cosine similarities"></div>
      <noscript><img src="../diagrams/vector-similarity.svg" alt="The static fallback figure shows only three representatives: cat and tiger point in almost the same direction, while cat and goldfish are nearly perpendicular"></noscript>
      <figcaption>Figure 3-1 The "size / ferocity / aquatic" 3D view of 7 animal word vectors (the "can fly" dimension is not drawn; the static fallback figure shows only three representatives). Cat and tiger have cosine 0.997, while cat and goldfish have only 0.0515; cosine looks only at direction.</figcaption>
    </figure>
    <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)"><a href="site/demos/vector-3d.html" target="_blank">Open the 3D vector demo (drag to rotate) →</a></p>
    <div class="think-box"><div class="think-box-title">Quick check</div>
      <ol><li>What does a dot product of 0 between two vectors mean?</li></ol>
      <details><summary>Reference answer</summary><p>The angle is 90°; geometrically the vectors share no direction, and the cosine similarity is 0.</p></details>
    </div>
  </section>

<section class="chapter" id="basic3">
    <div class="chapter-header"><span class="chapter-num">Basics 03</span><h2>Matrices and linear transformations</h2></div>
    <p>Matrix multiplication turns one set of numbers into another. For example, <span class="inline-code">[[2,0],[0,3]]</span>
      stretches the unit square into a 2×3 rectangle: 2× horizontally and 3× vertically.</p>
    <p><strong>Work it out:</strong> the four corners (0,0)(1,0)(1,1)(0,1) become (0,0)(2,0)(2,3)(0,3).</p>
    <p>A layer of a neural network is simply <span class="inline-code">y = Wx + b</span>; the shape of W is (output dimension, input dimension).
      With 3 input dimensions and 4 output dimensions, W has 12 weights and b has 4 biases.</p>
    <div class="code-block"><pre><code>uv run python labs/02_matrix.py</code></pre></div>
    <p><strong>Key insight:</strong> stacking two linear layers is still a linear transformation; you must add an activation function to fit nonlinearity.</p>
    <figure class="chart-figure" data-chart="matrix-transform" data-fallback="../diagrams/matrix-transform.svg">
  <div class="chart-stage" role="img" aria-label="Geometric meaning of matrix multiplication: a linear transformation stretches or rotates space"></div>
  <noscript><img src="../diagrams/matrix-transform.svg" alt="Geometric meaning of matrix multiplication: a linear transformation stretches or rotates space"></noscript>
  <figcaption>Figure 4-1 Matrix multiplication is a linear transformation: the unit square is stretched by the scaling matrix into a 2×3 rectangle, and the determinant 6 is the area scale factor.</figcaption>
</figure>
    <div class="think-box"><div class="think-box-title">Quick check</div>
      <ol><li>How many parameters does <span class="inline-code">nn.Linear(768, 3072)</span> have?</li></ol>
      <details><summary>Reference answer</summary><p>768×3072 + 3072 = 2,362,368.</p></details>
    </div>
  </section>

<section class="chapter" id="basic4">
    <div class="chapter-header"><span class="chapter-num">Basics 04</span><h2>Gradients and optimizers</h2></div>
    <p>The gradient points in the direction where the loss rises fastest; take a small step in the opposite direction: <span class="inline-code">w ← w − lr × dL/dw</span>.</p>
    <p><strong>Work it out:</strong> L(w) = (w−3)², start at w=0, lr=0.1:
      0 → 0.6 → 1.08 → 1.464 → … → 2.678 (step 10), gradually approaching 3.</p>
    <p>If the learning rate is too large, it overshoots the valley; if too small, it barely moves. In a narrow valley, Momentum overshoots in the steep direction due to inertia, SGD converges monotonically, and Adam's adaptive step size is usually fastest.</p>
    <figure class="chart-figure" data-chart="optimizer-comparison" data-fallback="../diagrams/optimizer-comparison.svg">
      <div class="chart-stage" role="img" aria-label="3D comparison of three optimizer trajectories (SGD, Momentum, Adam) on a narrow valley"></div>
      <noscript><img src="../diagrams/optimizer-comparison.svg" alt="Comparison of convergence paths for SGD, Momentum, and Adam on a narrow valley"></noscript>
      <figcaption>Figure 5-1 Trajectories of three optimizers from the same starting point (9, 1) on the narrow valley L=(x²+20y²)/2. Momentum overshoots back and forth in the steep direction, SGD descends steadily, and Adam's adaptive step size converges fastest.</figcaption>
    </figure>
    <div class="code-block"><pre><code>uv run python labs/03_gradient.py
uv run python labs/22_optimizers.py</code></pre></div>
    <p><strong>What you should see:</strong> SGD descends steadily but slowly; Momentum overshoots in the steep direction yet speeds up overall progress; Adam is usually the most stable and fastest; when the learning rate is too large, the loss may rise or even diverge.</p>
    <div class="think-box"><div class="think-box-title">Quick check</div>
      <ol><li>What happens if the learning rate is 0?</li></ol>
      <details><summary>Reference answer</summary><p>Parameters never update, and the loss stays unchanged.</p></details>
    </div>
  </section>

<section class="chapter" id="basic5">
    <div class="chapter-header"><span class="chapter-num">Basics 05</span><h2>Probability, entropy, and cross-entropy</h2></div>
    <p>Information content <span class="inline-code">I = −ln p</span> (in nats); entropy is the average information content. The flatter the distribution, the larger the entropy.</p>
    <p><strong>Work it out:</strong> the entropy of p=[0.7,0.2,0.1] is ≈ 0.802 nats; the entropy of the uniform distribution [1/3,1/3,1/3] is ≈ 1.099 nats;
      a one-hot distribution has entropy 0.</p>
    <p>Cross-entropy <span class="inline-code">H(p,q) = −Σ p ln q</span>: when the correct answer has probability 0.7, it is ≈0.357;
      when it has only 0.1, it is ≈2.303. Perplexity = exp(cross-entropy).</p>
    <div class="code-block"><pre><code>uv run python labs/04_probability.py</code></pre></div>
    <p><strong>Key insight:</strong> cross-entropy cares only about how much probability the correct answer received, which makes it suitable for training classifiers and language models.</p>
    <div class="think-box"><div class="think-box-title">Quick check</div>
      <ol><li>What is the relationship between cross-entropy and perplexity?</li></ol>
      <details><summary>Reference answer</summary><p>Perplexity = exp(cross-entropy) (with natural logarithms); the lower the cross-entropy, the lower the perplexity.</p></details>
    </div>
  </section>

<section class="chapter" id="basic6">
    <div class="chapter-header"><span class="chapter-num">Basics 06</span><h2>Softmax and sampling</h2></div>
    <p>Softmax turns arbitrary scores into probabilities: <span class="inline-code">pᵢ = exp(zᵢ) / Σexp(zⱼ)</span>. Temperature T controls the sharpness.</p>
    <p><strong>Work it out:</strong> z=[2,1,0.1,−1] → [63.8%, 23.5%, 9.5%, 3.2%];
      at T=0.5 the first class rises to 86.2%, and at T=2.0 it falls to 45.1%.</p>
    <div class="code-block"><pre><code>uv run python labs/18_softmax.py</code></pre></div>
    <p><strong>Interactive:</strong> <a href="site/demos/softmax.html" target="_blank">drag the temperature slider to see probabilities and cross-entropy in real time</a>.</p>
    <div class="think-box"><div class="think-box-title">Quick check</div>
      <ol><li>What does the output approach as the temperature approaches 0?</li></ol>
      <details><summary>Reference answer</summary><p>It approaches one-hot: almost all probability goes to the highest-scoring class (greedy).</p></details>
    </div>
  </section>

<section class="chapter" id="basic7">
    <div class="chapter-header"><span class="chapter-num">Basics 07</span><h2>Neurons and activation functions</h2></div>
    <p>A neuron = weighted sum + bias + activation: <span class="inline-code">z = w·x + b, y = activation(z)</span>.</p>
    <p><strong>Work it out:</strong> w=[0.5,−0.2,0.1], x=[2,1,3], b=0.1 → z=1.2;
      ReLU=1.2, Sigmoid≈0.769, Tanh≈0.834.</p>
    <p>Without an activation function, a deep network is still equivalent to one linear transformation; ReLU/GELU/SiLU provide nonlinearity.</p>
    <figure style="margin:24px 0;text-align:center">
<img src="../diagrams/neuron-flow.svg" alt="Data flow inside a neuron: weighted sum, bias, and activation function" style="width:100%;max-width:900px;border-radius:10px;border:1px solid var(--border)">
          <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">Inside a neuron: weighted sum → add bias → apply activation function</figcaption>
        </figure>
    <div class="code-block"><pre><code>uv run python labs/05_neuron.py
uv run python labs/06_activation.py</code></pre></div>
    <div class="think-box"><div class="think-box-title">Quick check</div>
      <ol><li>Why can ReLU let a network fit nonlinear functions?</li></ol>
      <details><summary>Reference answer</summary><p>It bends at 0; stacking multiple bends can approximate piecewise linear functions.</p></details>
    </div>
  </section>

<section class="chapter" id="basic8">
    <div class="chapter-header"><span class="chapter-num">Basics 08</span><h2>Loss functions and backpropagation</h2></div>
    <p>The loss produces a scalar; backpropagation uses the chain rule to work backward from the output and compute the gradient of each parameter.</p>
    <p><strong>Work it out:</strong> ŷ=wx, x=1, y=2, w=1, squared loss L=(1−2)²=1;
      dL/dw=2(ŷ−y)x=−2; with lr=0.1, w updates to 1.2 and L drops to 0.64.</p>
    <div class="code-block"><pre><code>uv run python labs/07_loss_function.py
uv run python labs/08_backprop.py</code></pre></div>
    <p><strong>Key insight:</strong> in a deep network, gradients are multiplied many times and easily vanish or explode; residual connections, LayerNorm, and gradient clipping exist for this reason.</p>
    <figure style="margin:24px 0;text-align:center">
<img src="../diagrams/backprop-flow.svg" alt="Forward and backward propagation: signals flow forward, gradients flow backward" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
          <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">Backpropagation: the loss works from the end backward, and gradients travel layer by layer along the computation graph</figcaption>
        </figure>
    <div class="think-box"><div class="think-box-title">Quick check</div>
      <ol><li>What is the root cause of vanishing gradients?</li></ol>
      <details><summary>Reference answer</summary><p>The chain rule multiplies many derivatives; when each layer's derivative is less than 1, the product approaches 0 exponentially.</p></details>
    </div>
  </section>

<section class="chapter" id="basic9">
    <div class="chapter-header"><span class="chapter-num">Basics 09</span><h2>Putting the pieces together: the training loop</h2></div>
    <p>A four-step loop: forward pass → compute loss → backpropagation → optimizer update.</p>
    <p><strong>Work it out:</strong> 1000 samples, batch=32 → 32 steps per epoch; 10 epochs = 320 updates.
      When GPU memory allows only micro=8, accumulating gradients for 4 steps is equivalent to batch=32.</p>
    <div class="code-block"><pre><code>uv run python labs/09_neural_network.py</code></pre></div>
    <p><strong>What you should see:</strong> the loss shrinks from large to small, and the parameters gradually approach the target y=2x+1.</p>
    <figure style="margin:24px 0;text-align:center">
<img src="../diagrams/training-loop.svg" alt="Training loop: forward pass, compute loss, backpropagation, optimizer update" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
          <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">The four training-loop steps: forward pass → compute loss → backpropagation → update parameters</figcaption>
        </figure>
    <div class="think-box"><div class="think-box-title">Quick check</div>
      <ol><li>Why can gradient accumulation simulate a large batch with small GPU memory?</li></ol>
      <details><summary>Reference answer</summary><p>Accumulate the gradients of several micro-batches and update once; peak GPU memory is based on only one micro-batch.</p></details>
    </div>
  </section>

<section class="chapter" id="basic10">
    <div class="chapter-header"><span class="chapter-num">Basics 10</span><h2>Three leaps in language models: N-gram → word vectors → FFNN → RNN/LSTM</h2></div>
    <p><strong>N-gram:</strong> P(eating | we like)=30/100=0.3; unseen combinations have probability 0; this is the sparsity disaster.</p>
    <p><strong>Word vectors + FFNN:</strong> use continuous vectors and neural networks to alleviate sparsity.</p>
    <p><strong>RNN/LSTM:</strong> h_t = tanh(Wx_t + Uh_{t-1}); LSTM uses a forget gate, an input gate, and an output gate to control memory.</p>
    <div class="code-block"><pre><code>uv run python labs/10_ngram.py
uv run python labs/11_word_embedding.py
uv run python labs/17_ffnn_lm.py
uv run python labs/12_rnn_lstm.py</code></pre></div>
    <p><strong>Key insight:</strong> RNNs/LSTMs are still hard to parallelize and decay over long distances; attention and the Transformer are the next stop.</p>
    <figure style="margin:24px 0;text-align:center">
<img src="../diagrams/model-evolution.svg" alt="Seven milestones in language-model evolution: N-gram, word vectors, FFNN, RNN, LSTM, attention, and Transformer" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
          <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">Seven stages of language models: N-gram → word vectors → FFNN LM → RNN → LSTM → attention → Transformer</figcaption>
        </figure>
    <div class="think-box"><div class="think-box-title">Quick check</div>
      <ol><li>What exactly is the N-gram sparsity disaster?</li></ol>
      <details><summary>Reference answer</summary><p>The number of combinations grows exponentially with n; most combinations never appear in the corpus, so their conditional probabilities are 0.</p></details>
    </div>
  </section>

<section class="chapter" id="basic11">
    <div class="chapter-header"><span class="chapter-num">Basics 11</span><h2>Logarithms and exponents: where the log in the loss comes from</h2></div>
    <p><strong>Opening question:</strong> the model gives the correct answer probability 0.2; why is the loss 1.61 rather than 0.8?</p>
    <p><strong>30-second intuition:</strong> the closer the probability gets to 0, the faster the penalty should grow. log has exactly this shape: the closer to 0, the steeper the drop.</p>
    <p>A logarithm is the inverse of exponentiation: <span class="inline-code">log(1)=0</span>, <span class="inline-code">log(0.5)≈−0.693</span>,
      <span class="inline-code">log(0.2)≈−1.609</span>. Cross-entropy takes the negative, turning negative values into a positive loss:
      <span class="inline-code">loss = −log(p)</span>.</p>
    <p><strong>Work it out:</strong> p=0.9 → loss≈0.105; p=0.5 → 0.693; p=0.2 → 1.609; p=0.01 → 4.605.
      As probability drops from 0.9 to 0.2, the loss rises from 0.1 to 1.6, about 15×.</p>
    <div class="code-block"><pre><code>uv run python labs/04_probability.py</code></pre></div>
    <p><strong>What you should see:</strong> the script prints cross-entropy for different probabilities; the lower the probability, the larger the loss, and growth is not linear.</p>
    <p><strong>Common misconception:</strong> "the loss is the error rate." It is not. The loss is the negative logarithm of the probability the model assigns to the correct answer; a loss of 1.61 at probability 0.2 does not mean "80% of samples are wrong."</p>
    <div class="think-box"><div class="think-box-title">Quick check</div>
      <ol><li>If the model's probability for the correct answer rises from 0.5 to 0.9, how much does the loss fall?</li></ol>
      <details><summary>Reference answer</summary><p>−log(0.5)≈0.693 and −log(0.9)≈0.105; the loss falls by about 0.588.</p></details>
    </div>
  </section>

<section class="chapter" id="basic12">
    <div class="chapter-header"><span class="chapter-num">Basics 12</span><h2>Command line and Python: your first run without panic</h2></div>
    <p><strong>Opening question:</strong> the tutorial's commands look like hieroglyphics, and one wrong character triggers an error; where do you start?</p>
    <p><strong>30-second intuition:</strong> the command line is just "telling the computer in words which folder to enter and which file to run." First learn three things: the current directory, the command, and its arguments.</p>
    <p>Open a terminal in the project root and first confirm where you are:</p>
    <div class="code-block"><pre><code>pwd
ls</code></pre></div>
    <p><strong>What you should see:</strong> `pwd` prints a path ending in `MiniLLM-Lab-EN`; `ls` lists `labs/`, `docs/`, and `pyproject.toml`.
      In the Windows Command Prompt, the equivalents are `cd` and `dir`.</p>
    <p>Run a minimal Python file:</p>
    <div class="code-block"><pre><code>uv run python labs/01_vector.py</code></pre></div>
    <p><strong>What you should see:</strong> the terminal prints the similarity of cat–tiger and cat–goldfish, then exits with code 0.
      If you see no numbers, only a red error, read the last line first: `ModuleNotFoundError` usually means you are not in the project root;
      `command not found` usually means `uv` is not installed correctly.</p>
    <p>Minimal Python syntax is just three lines: a variable, a list, and a loop.</p>
    <div class="code-block"><pre><code>scores = [0.9, 0.1, 0.8]
total = sum(scores)
for s in scores:
    print(s, s / total)</code></pre></div>
    <p><strong>What you should see:</strong> three lines of decimals, each showing "the original score + its share of the sum of the three scores."</p>
    <div class="think-box"><div class="think-box-title">Quick check</div>
      <ol><li>If a command reports `No such file or directory`, what should you check first?</li></ol>
      <details><summary>Reference answer</summary><p>First check whether the current directory is the project root, then whether the filename and relative path are misspelled.</p></details>
    </div>
  </section>

## Knowledge Cards

### Card 1: What exactly is a vector?

- **Question**: What exactly is a vector?
- **30-second intuition**: Like making a feature list for an object, with one number per feature.
- **Look at the figure**: Figure 3-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Write 4 feature numbers for a cat to form a 4-dimensional vector.
- **One-sentence definition**: A vector is an ordered list of numbers that can represent a position, a direction, or features.
- **Common misconception**: Treating a vector as "a column of numbers" rather than "a point of features."
- **Check question**: Can you explain which calculation shows that "a cat and a tiger are more alike than a cat and a goldfish," and why we normalize first?

### Card 2: How to multiply matrices by hand

- **Question**: How do you multiply matrices by hand?
- **30-second intuition**: Pair rows with columns, multiply and add, like ordering dishes and paying item by item.
- **Look at the figure**: Figure 4-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Hand-calculate [[1,2],[3,4]]×[[1,0],[0,1]].
- **One-sentence definition**: The entry in row i, column j of the result is the dot product of row i of the left matrix and column j of the right matrix.
- **Common misconception**: Setting the gradient step size by feel.
- **Check question**: Can you hand-calculate one `w ← w − lr × dL/dw` and describe what the loss curve looks like when lr is too large or too small?

### Card 3: How does gradient descent take one step?

- **Question**: How does gradient descent take one step?
- **30-second intuition**: Standing on a hillside, take a small step in the steepest downhill direction.
- **Look at the figure**: Figure 5-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: w=2, gradient 1.5, learning rate 0.1; compute the new w.
- **One-sentence definition**: The new parameter equals the old parameter minus the learning rate times the gradient.
- **Common misconception**: Looking only at the final loss, not the direction of each step.
- **Check question**: Can you explain why cross-entropy penalizes "confident and wrong" predictions more heavily?

### Card 4: How to compute softmax by hand

- **Question**: How do you compute softmax by hand?
- **30-second intuition**: Turn three scores into three popularity votes whose total is fixed at 1.
- **Look at the figure**: The first figure in this chapter's matching section; if there is no figure, use the worked table in the text.
- **By hand / demo**: Compute softmax for (1,1,1); the result should be three equal parts.
- **One-sentence definition**: Exponentiate first, then divide by the sum.
- **Common misconception**: Treating softmax outputs directly as confidence scores.
- **Check question**: Can you draw the complete training loop: "forward pass computes loss → backward pass computes gradients → update parameters → next round"?

### Card 5: How does a single neuron compute?

- **Question**: How does one neuron compute?
- **30-second intuition**: Multiply inputs by weights and add them, add the bias, then apply the activation.
- **Look at the figure**: The first figure in this chapter's matching section; if there is no figure, use the worked table in the text.
- **By hand / demo**: x=(1,2), w=(0.5,0.3), b=0; compute the weighted sum.
- **One-sentence definition**: The output is the activation function applied to w·x+b.
- **Common misconception**: Treating a vector as "a column of numbers" rather than "a point of features."
- **Check question**: Can you explain which calculation shows that "a cat and a tiger are more alike than a cat and a goldfish," and why we normalize first?

### Card 6: How does backpropagation assign responsibility?

- **Question**: How does backpropagation pass responsibility back?
- **30-second intuition**: Whatever the final error is, share it backward in proportion to each layer's influence.
- **Look at the figure**: The first figure in this chapter's matching section; if there is no figure, use the worked table in the text.
- **By hand / demo**: If the output gradient is 0.5 and the middle layer's derivative is 2, compute the gradient of the previous layer.
- **One-sentence definition**: Use the chain rule to compute gradients layer by layer from the loss backward.
- **Common misconception**: Setting the gradient step size by feel.
- **Check question**: Can you hand-calculate one `w ← w − lr × dL/dw` and describe what the loss curve looks like when lr is too large or too small?

## Terminology Cards

- **Vector**: An ordered list of numbers that can represent direction, position, or features. Role: Turns objects into coordinates that can be computed and compared. [Glossary](../site/en/glossary.html#term-vector)
- **Matrix**: A table of numbers arranged in rows and columns, also viewed as a linear transformation. Role: Performs projection, scaling, rotation, and feature mixing in batches. [Glossary](../site/en/glossary.html#term-matrix)
- **Gradient**: A vector of partial derivatives pointing in the direction of steepest increase. Role: Tells training which way and how much to adjust each parameter. [Glossary](../site/en/glossary.html#term-gradient)
- **Softmax**: A function that turns a set of real scores into a probability distribution summing to 1. Role: Turns Logits or Attention scores into interpretable probabilities or weights. [Glossary](../site/en/glossary.html#term-softmax)
- **Backpropagation**: The process of applying the chain rule backward from Loss to compute every parameter's Gradient. Role: Gives all parameters in a large network an update direction. [Glossary](../site/en/glossary.html#term-backpropagation)

## Summary

In the order "vectors → matrices → gradients → probability → neurons → activation → loss → backpropagation → training loop → language models → logarithms → command line," these 12 lessons fill in the mathematical and practical intuition that the main track assumes you already have. The point of the catch-up lessons is not to memorize formulas but to let you, when the main track raises "why normalize here?" or "why stop at this step?", immediately return to the matching lab and look at the numbers again. After finishing, go directly to Chapter 3 of the main track.

<figure class="chart-figure" data-chart="gradient-accumulation" data-fallback="../diagrams/gradient-accumulation.svg">
  <div class="chart-stage" role="img" aria-label="Gradient accumulation: 4 micro-batches are accumulated before one step; in the lab, micro=1 and the effective batch is 4"></div>
  <noscript><img src="../diagrams/gradient-accumulation.svg" alt="Gradient accumulation: 4 micro-batches are accumulated before one step; in the lab, micro=1 and the effective batch is 4"></noscript>
  <figcaption>Figure 11-1 Gradient accumulation: the sum of gradients from 4 micro-batches matches a single large batch exactly (maximum difference 0).</figcaption>
</figure>

## Common Mistakes

- **Treating a vector as "a column of numbers" rather than "a point of features."** A vector's direction represents meaning, while its length represents only strength; normalize before comparing similarity, or long vectors will naturally look "more similar."
- **Setting the gradient step size by feel.** Too large a step makes the loss oscillate or even diverge; too small and it barely moves. First fix a step size that converges, then raise or lower it and watch the curve.
- **Looking only at the final loss, not the direction of each step.** When the loss grows, the gradient direction is usually wrong or the step is too large, not "the model is bad."
- **Using softmax outputs directly as confidence scores.** They are relative magnitudes and not calibrated; on a different dataset, the same logits may correspond to completely different actual probabilities.

## Self-Check

> If you get an item wrong, go back to this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, go back to the "By hand / demo" items.

- [ ] I can explain which calculation shows that "a cat and a tiger are more alike than a cat and a goldfish," and why we normalize first;
- [ ] I can hand-calculate one `w ← w − lr × dL/dw` and describe the loss curve when lr is too large and when it is too small;
- [ ] I can explain why cross-entropy penalizes "confident and wrong" predictions more heavily;
- [ ] I can draw the complete training loop: "forward pass computes loss → backward pass computes gradients → update parameters → next round."

<div class="think-box exercise-box" id="exercises-basics">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>What is the dot product of vectors [0.9, 0.1, 0.8] and [0.8, 0.0, 0.9]? If one of the vectors is multiplied by 10 as a whole, what does the dot product become?</li>
            <li>The model predicts probability 0.2 for "cat". What is the cross-entropy loss? If the probability rises to 0.9, does the loss grow or shrink?</li>
            <li>Run `uv run python labs/09_neural_network.py`, change the number of training steps from 100 to 10, record the gap between the final weight and the target 2.0, and explain why the gap grows.</li></ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>Dot product = 0.9×0.8 + 0.1×0.0 + 0.8×0.9 = 1.44. After multiplying one vector by 10, the dot product is multiplied by 100 and becomes 144. This shows that the raw dot product is polluted by vector length, so semantic similarity comparisons should use cosine similarity.</li>
              <li>loss = −log(0.2) ≈ 1.61. When the probability rises to 0.9, loss = −log(0.9) ≈ 0.105, so it shrinks. Cross-entropy penalizes "giving the correct answer too little probability"; the higher the probability, the lower the loss.</li>
              <li>With steps cut from 100 to 10, the parameters have not finished their gradient-descent journey, and the weight still falls short of 2.0 (for example, about 1.96). Gradient descent approaches the target step by step; too few steps means training is unfinished, not that the model structure is wrong.</li></ol>
          </details>
        </div>
