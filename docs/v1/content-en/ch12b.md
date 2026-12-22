---
id: ch12b
order: 14
number: '15'
section: Language Model Evolution
title: Feed-Forward Language Models
nav_title: Feedforward LM
subtitle: The first leap after N-grams
level: Core
path: Main track
math_level: 2
code_level: 3
visual_min: 3
practice_min: 3
archetype: concept
duration: 25
prereq:
- ch12
objectives:
- Can draw the data flow and shapes of word vectors → concatenation → hidden layer → softmax
- Can explain why continuous representations generalize to unseen word combinations
- Can explain what a fixed window limits and what it costs to make the window longer
objective_exercises:
- [1]
- [1]
- [2,3]


labs:
- labs/17_ffnn_lm.py
commands:
- uv run python labs/17_ffnn_lm.py
format: markdown---

### Opening question

        
N-grams predict the next word from a statistics table, but as soon as the vocabulary grows a little, they run into the "sparsity disaster": the vast majority of word combinations never appear in the corpus. Is there a way for a model to make a reasonable guess about a combination it has never seen, based on semantic similarity?

        
### Minimal approach: word vectors + a feed-forward network

        
In 2003, Bengio et al. proposed the influential Neural Probabilistic Language Model (NPLM). The idea is straightforward:

        
1. Turn each of the previous n-1 words into a word vector (an embedding)
2. Concatenate these word vectors into one long vector
3. Pass the result through a feed-forward neural network (a linear layer + tanh activation)
4. The output layer gives a score for every word in the vocabulary, and Softmax turns the scores into probabilities

        
### Why it alleviates the sparsity problem

        
Word vectors are continuous real-valued vectors. "I eat apples" and "I eat bananas" are close together in vector space because the vectors for "apples" and "bananas" are similar. If the model has seen "I eat apples," it can generalize to "I eat bananas," instead of being limited, like a count table, to giving unseen combinations probability 0 or a smoothed value.

        
### Finding the gap: a fixed window

        
The FFNN LM can look at only a fixed number of preceding words (for example, the previous 3 words). If important information sits further back, the model cannot see it at all. For example, in "Yesterday at school I ran into an elementary school classmate I hadn't seen in years; he is now a ___," if the window is only 3, the model sees only "is now a" and has no idea what the earlier text is about.

        
### Iteration: giving the network a "memory"

        
The fixed-window flaw directly led to the RNN (recurrent neural network), which uses a hidden state to remember historical information of any length. That is the topic of the next chapter.

        
### Historical significance

        
The FFNN LM is one of the early influential neural probabilistic language model works, and it made "representing words with continuous vectors" a core component of language models. It also showed that neural networks can alleviate the N-gram sparsity problem, paving the way for later Word2Vec, RNNs, and the Transformer; but it is neither the sole origin of the word-vector concept nor the first neural network language model.

### From FFNN to RNN: how the window gets dismantled

The window of an FFNN LM is hard-coded: with `context_len=3` it can look at only 3 words, you have to reset it for a new task, and information from before the 4th word can never get in. The RNN idea replaces "concatenate a fixed number of word vectors" with "a hidden state that rolls forward over time." For each word read, a new state is computed from the previous state + the current word vector. The window then has no hard boundary, and the parameters are shared across all time steps. The same weight matrix is reused, so the parameter count does not grow with sequence length.

The cost is sequential dependence: step t must wait for step t−1 to finish, so training cannot push an entire window through a matrix multiplication at once the way an FFNN can. Later, the Transformer used attention to turn "order" into "positional encoding + pairwise scoring," recovering both long-range dependencies and parallelism at the same time.

<div class="hands-on">
<div class="hands-on-title">
<svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l3.77-3.77a6 6 0 0 1-7.94 7.94l-6.91 6.91a2.12 2.12 0 0 1-3-3l6.91-6.91a6 6 0 0 1 7.94-7.94l-3.76 3.76z"/></svg>
             Run it: feed-forward neural network language model
          </div>
```text
uv run python labs/17_ffnn_lm.py
```
          <p style="margin-bottom:0;font-size:14px;color:var(--text-secondary)">Understand the structure of an FFNN LM: word-vector concatenation → feed-forward network → Softmax, and compare it with the N-gram sparsity problem.</p>
        </div>
        
        
### Code walkthrough: the core of 17_ffnn_lm.py

```python
class FeedForwardLM(nn.Module):
    def __init__(self, vocab_size, embed_dim, hidden_dim, context_len):
        super().__init__()
        self.embedding = nn.Embedding(vocab_size, embed_dim)
        self.fc1 = nn.Linear(context_len * embed_dim, hidden_dim)
        self.fc2 = nn.Linear(hidden_dim, vocab_size)

    def forward(self, x):
        embeds = self.embedding(x)  # [batch, context_len, embed_dim]
        flat = embeds.view(embeds.size(0), -1)  # concatenate into one long vector
        hidden = F.tanh(self.fc1(flat))  # hidden layer
        logits = self.fc2(hidden)  # one score per word
        return logits  # softmax into probabilities outside
```
        
The FFNN language model concatenates word vectors from a fixed window and feeds them to a feed-forward network. It is stronger than N-grams (it can learn semantics), but its window is fixed, so it cannot see earlier words. That is the problem RNNs set out to solve.

<div class="code-ref">Corresponding code: labs/17_ffnn_lm.py</div>

<figure style="margin:24px 0;text-align:center">
<img src="../diagrams/ffnn-lm-dataflow.svg" alt="Data flow of a feed-forward language model: window token blocks → word vectors → concatenation → hidden layer → Softmax" style="width:100%;max-width:1024px;border-radius:10px;border:1px solid var(--border)">
          <figcaption style="color:var(--text-muted);font-size:13px;margin-top:8px">Fixed window → word vectors → concatenation → feed-forward layer → Softmax: replacing a discrete count table with continuous representations</figcaption>
        </figure>
        
<div class="callout callout-tip" style="margin-top:18px">
<div class="callout-title">Run it (corresponding lab)</div>
```text
uv run python labs/17_ffnn_lm.py
```
          <p style="margin:8px 0 0;font-size:13px;color:var(--text-secondary)">Use word vectors + a feed-forward network to predict the next word.</p>
        </div>
## Knowledge Cards

### Card 1: How does a fixed-window language model work?

- **Question**: How does a fixed-window language model work?
- **30-second intuition**: Each time it looks at only the previous 4 words, concatenates them, and guesses the 5th.
- **Look at the figure**: Figure 15-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: For "the cat is chasing butterflies," mark the window and the prediction target.
- **One-sentence definition**: A fixed window concatenates the previous n word vectors and feeds them into an MLP to predict the next word.
- **Common misconception**: Keeping N-gram's one-hot inputs.
- **Check question**: Can you draw the data flow and shapes of "word vectors → concatenation → hidden layer → softmax"?

### Card 2: Why pass the concatenated vector through an MLP?

- **Question**: Why pass the concatenated vector through an MLP?
- **30-second intuition**: Concatenation just lines up the ingredients; the MLP is what mixes and judges them.
- **Look at the figure**: Figure 15-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Write down the concatenated dimension 4×d, then the first-layer weight dimensions.
- **One-sentence definition**: The MLP applies a nonlinear transformation to the concatenated vector and outputs a probability distribution over the vocabulary.
- **Common misconception**: Claiming it can model long-range dependencies even though the window is fixed.
- **Check question**: Can you explain why continuous representations generalize to unseen word combinations?

### Card 3: What does a window that is too short miss?

- **Question**: What does a window that is too short miss?
- **30-second intuition**: It is like reading only the last line of an article: all the earlier relationships between characters are lost.
- **Look at the figure**: Figure 15-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Build a sentence with "a negation earlier, an affirmation later" and move the key negation word out of the window.
- **One-sentence definition**: A fixed window cannot see context outside the window, so long-distance dependencies are lost.
- **Common misconception**: Switching models first when training does not converge.
- **Check question**: Can you explain what a fixed window limits and what it costs to make the window longer?

## Terminology Cards

- **Embedding**: A lookup representation that maps discrete Token IDs to continuous Vectors. Role: Makes Token meaning and relationships computable with Vector operations. [Glossary](../site/en/glossary.html#term-embedding)
- **N-gram**: A classical language model that predicts the next Token from statistics over the previous n-1 Tokens. Role: The smallest understandable language-model prototype for illustrating sparsity. [Glossary](../site/en/glossary.html#term-n-gram)
- **Context Window**: The maximum number of Tokens a model can read in one Inference or training pass. Role: Limits single-input length and directly affects GPU memory and cost. [Glossary](../site/en/glossary.html#term-context-window)
- **Perplexity**: The exponential of average Cross-Entropy, exp(L); roughly how many candidates the model hesitates among. Role: Tracks language-model prediction quality on a comparable scale. [Glossary](../site/en/glossary.html#term-perplexity)
- **Token**: The smallest unit of text the model reads and writes, such as a character, word, or subword piece. Role: Turns raw text into the integer sequence the model processes. [Glossary](../site/en/glossary.html#term-token)

## Summary

The FFNN language model moves from "counting combinations" to "learning representations": continuous word vectors let unseen combinations receive probability, and shared parameters keep model size from growing exponentially with n. But it only shifts the window from n words to n−1 words; the question of how far back the model can see remains untouched. It is exactly this gap that pushed language models toward RNNs and then toward attention.

<figure class="chart-figure" data-chart="window-vs-rnn" data-fallback="../diagrams/window-vs-rnn.svg">
  <div class="chart-stage" role="img" aria-label="Parameter count of a fixed-length window grows with context length: from window 1 to 5, parameters rise from 5444 to 7492"></div>
  <noscript><img src="../diagrams/window-vs-rnn.svg" alt="Parameter count of a fixed-length window grows with context length; the static figure also compares the cost of three ways of using history"></noscript>
  <figcaption>Figure 15-1 The cost of a fixed-length window: as the window grows from 1 to 5, the parameter count rises from 5444 to 7492, yet no matter how long it gets, the model cannot see words outside the window.</figcaption>
</figure>

## Common Mistakes

- **Keeping N-gram's one-hot inputs**. That just carries the sparsity problem over unchanged and leaves the whole point of word vectors unused.
- **Claiming to model long-range dependencies with a fixed window**. Information beyond n−1 words is genuinely invisible; it is not a matter of "not learning well enough."
- **Switching models first when training does not converge**. Most problems come from the data, the learning rate, or misaligned labels.
- **Overlooking the output layer and vocabulary size**. When the vocabulary is large, the output projection's parameters and compute take the lion's share.

## Self-Check

> If you get an item wrong, go back to this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, go back to the "By hand / demo" items.

- [ ] I can draw the data flow and shapes of "word vectors → concatenation → hidden layer → softmax";
- [ ] I can explain why continuous representations generalize to unseen word combinations;
- [ ] I can explain what a fixed window limits and what it costs to make the window longer;
- [ ] I can compare how the parameter count of an FFNN LM and an N-gram grows;
- [ ] I can run `labs/17_ffnn_lm.py` successfully and explain how the loss and predictions change before and after training.

<div class="think-box exercise-box" id="exercises-ch12b">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>What is the key improvement of a feed-forward neural network language model over N-grams?</li>
            <li>An FFNN language model still uses a fixed context window; what limitation does that bring?</li>
          <li>Run `labs/17_ffnn_lm.py`, change `context_len` from 3 to 1 and 2, record how the loss and predictions change, and explain why a shorter window loses information.</li></ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>It replaces discrete counts with continuous word vectors and shared parameters, so it can generalize to unseen word combinations and alleviates the sparsity problem.</li>
              <li>Information outside the window is completely invisible, so it cannot model arbitrarily long-range dependencies; and when the window grows, parameters and compute rise quickly.</li>
              <li>With context_len=1, the model sees only the last word, and [3] corresponds to both apples and bananas, so the loss cannot go down; with context_len=2, [2,3] still conflicts; only when all 3 words are visible are the four samples distinguishable. The window is capacity: too short and it loses key context, but longer is not always better either, since positions beyond the true dependency length are only noise and add parameters.</li></ol>
          </details>
        </div>
