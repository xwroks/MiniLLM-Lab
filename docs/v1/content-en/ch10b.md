---
id: ch10b
order: 11
number: '12'
section: Language Model Evolution
title: Tokens and Tokenization
nav_title: Tokens and Tokenization
subtitle: What a language model actually sees
level: Core
path: Main track
math_level: 1
code_level: 1
visual_min: 3
practice_min: 3
archetype: concept
duration: 25
prereq:
- ch10
objectives:
- Explain the chain of text → token → id, and why it is not "one character = one token"
- Estimate the token count of a piece of text, and explain why it affects context, cost, and truncation
- Distinguish tokens, characters, and words, and explain why training and inference must share the same tokenizer
objective_exercises:
- [1]
- [3]
- [2]


labs:
- labs/15_tokenizer.py
commands:
- uv run python labs/15_tokenizer.py
format: markdown---

### Opening question

Language models do not read characters directly, nor do they read whole words. They only accept sequences of integers. So how does a piece of text become a pile of integers? Why can the same word be split into different numbers of tokens in different sentences? If this step is not clear, the context window, billing, truncation, and word vectors that follow will all rest on the wrong intuition.

<div class="callout callout-tip">
<div class="callout-title">Scope of this chapter: build intuition only, not the project implementation</div>
<p style="margin:0">This chapter answers "what is a token and why does it affect the budget" by observing the character count and token count of the three default sentences in the lab. Chapter 19 then opens up the project tokenizer's implementation: BPE merges, ByteLevel, the 6400-token vocabulary, special token ids, the chat template, and debugging the strawberry r-count. Both chapters use <code>labs/15_tokenizer.py</code>, but this chapter does not change <code>test_sentences</code>; Chapter 19 adds mixed English–Chinese and emoji tests.</p>
</div>

### Minimal approach: split by character

The most intuitive approach is to split by character:

```python
tokens = list("tokens")
ids = [vocab[ch] for ch in tokens]
```

It has three problems: the vocabulary explodes with languages and symbols; rare characters are still numerous; and characters are so fragmented that the model needs many layers just to assemble a word. Splitting on spaces is even worse: Chinese has no spaces, and punctuation, code, and emoji do not follow space rules either.

### BPE: from characters to fragments

Mainstream tokenizers use subword algorithms. Take BPE: it starts from characters or bytes and repeatedly merges the most frequent adjacent fragments in the corpus into a new token. Common fragments (such as "ing", "http", or frequent Chinese particles) gradually grow into one token, while rare words fall back to smaller subwords, so the vocabulary does not need a slot for every whole word. Byte-level BPE also guarantees that any UTF-8 text can be reassembled from tokens, with no unknown characters.

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 300" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="BPE merging process (schematic): start from characters, then repeatedly merge frequent adjacent fragments; the word tokens is represented by fewer tokens">
  <title>BPE is not character-by-character: frequent fragments become one token</title>
  <text x="450" y="26" text-anchor="middle" font-size="17" font-weight="700" fill="#1A1F2E">BPE merging (schematic): start from characters, merge frequent adjacent pairs round by round</text>
  <g font-size="14">
    <text x="30" y="62" fill="#5A6172">Round 0</text>
    <g fill="#1A1F2E">
      <rect x="120" y="45" width="40" height="32" rx="5" fill="#F1F5F9" stroke="#94A3B8"/><text x="140" y="66" text-anchor="middle">t</text>
      <rect x="168" y="45" width="40" height="32" rx="5" fill="#F1F5F9" stroke="#94A3B8"/><text x="188" y="66" text-anchor="middle">o</text>
      <rect x="216" y="45" width="40" height="32" rx="5" fill="#F1F5F9" stroke="#94A3B8"/><text x="236" y="66" text-anchor="middle">k</text>
      <rect x="264" y="45" width="40" height="32" rx="5" fill="#F1F5F9" stroke="#94A3B8"/><text x="284" y="66" text-anchor="middle">e</text>
      <rect x="312" y="45" width="40" height="32" rx="5" fill="#F1F5F9" stroke="#94A3B8"/><text x="332" y="66" text-anchor="middle">n</text>
      <rect x="360" y="45" width="40" height="32" rx="5" fill="#F1F5F9" stroke="#94A3B8"/><text x="380" y="66" text-anchor="middle">s</text>
    </g>
    <text x="30" y="124" fill="#5A6172">Round 1</text>
    <g>
      <rect x="120" y="107" width="88" height="32" rx="5" fill="#DBEAFE" stroke="#3B82F6"/><text x="164" y="128" text-anchor="middle" fill="#1D4ED8">tok</text>
      <rect x="216" y="107" width="88" height="32" rx="5" fill="#DBEAFE" stroke="#3B82F6"/><text x="260" y="128" text-anchor="middle" fill="#1D4ED8">en</text>
      <rect x="312" y="107" width="88" height="32" rx="5" fill="#DBEAFE" stroke="#3B82F6"/><text x="356" y="128" text-anchor="middle" fill="#1D4ED8">s</text>
    </g>
    <text x="30" y="186" fill="#5A6172">Round 2</text>
    <g>
      <rect x="120" y="169" width="184" height="32" rx="5" fill="#DDD6FE" stroke="#7C3AED"/><text x="212" y="190" text-anchor="middle" fill="#6D28D9">token</text>
      <rect x="312" y="169" width="88" height="32" rx="5" fill="#DDD6FE" stroke="#7C3AED"/><text x="356" y="190" text-anchor="middle" fill="#6D28D9">s</text>
    </g>
    <text x="430" y="190" font-size="13" fill="#5A6172">Common combinations grow into longer tokens</text>
    <text x="30" y="250" fill="#5A6172">Result</text>
    <rect x="120" y="230" width="280" height="34" rx="5" fill="#F0FDF4" stroke="#16A34A" stroke-width="2"/>
    <text x="260" y="252" text-anchor="middle" fill="#15803D">token / s: 2 tokens</text>
    <text x="430" y="252" font-size="13" fill="#5A6172">Rare words fall back to smaller pieces</text>
  </g>
</svg>
<p class="figure-caption"><strong>Figure 12-1</strong> BPE merging schematic: start from characters and repeatedly merge frequent adjacent fragments; common combinations gradually become one token, while rare words fall back to smaller subwords. The split shown here only illustrates the principle; it is not the vocabulary of any real tokenizer.</p>
</div>


Vocabulary size is a trade-off: the larger the vocabulary, the more information each token carries and the shorter the sequence, but the more parameters the embedding and output layers need; if the vocabulary is too small, sequences get longer and attention and context costs rise. How merge rules are trained, how encoding applies them, and the project tokenizer's actual configuration are covered in Chapter 19.

### From token to id

A tokenizer does two things:

- **Encoding**: text → token sequence → integer ids;
- **Decoding**: integer ids → token sequence → text.

The same sentence can have very different token counts under different tokenizers; this is called **fertility**. Fertility differs especially noticeably for Chinese, code, and math symbols. Training and inference must use the same tokenizer; switching tokenizers is like switching to a different input encoding, and old checkpoints cannot be reused directly.

<div class="figure">
<svg style="max-width:900px" viewBox="0 0 900 230" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="The chain from text to model input: text is split into tokens, tokens are looked up in the vocabulary to become integer ids, and ids are looked up in the embedding table to become vectors">
  <title>Text → token → id → vector: the model only understands integers and vectors</title>
  <g font-size="14">
    <rect x="30" y="70" width="180" height="70" rx="9" fill="#EFF6FF" stroke="#3B82F6" stroke-width="2"/>
    <text x="120" y="98" text-anchor="middle" font-weight="700" fill="#1D4ED8">Text</text>
    <text x="120" y="120" text-anchor="middle" font-size="13" fill="#5A6172">"The weather is nice"</text>
    <rect x="250" y="70" width="180" height="70" rx="9" fill="#ECFEFF" stroke="#0891B2" stroke-width="2"/>
    <text x="340" y="98" text-anchor="middle" font-weight="700" fill="#0E7490">Token sequence</text>
    <text x="340" y="120" text-anchor="middle" font-size="13" fill="#5A6172">The / cat / is / very / cute</text>
    <rect x="470" y="70" width="180" height="70" rx="9" fill="#F5F3FF" stroke="#7C3AED" stroke-width="2"/>
    <text x="560" y="98" text-anchor="middle" font-weight="700" fill="#6D28D9">Integer ids</text>
<text x="560" y="120" text-anchor="middle" font-size="13" fill="#5A6172">[101,102,8731,105,106]</text>
    <rect x="690" y="70" width="180" height="70" rx="9" fill="#F0FDF4" stroke="#16A34A" stroke-width="2"/>
    <text x="780" y="98" text-anchor="middle" font-weight="700" fill="#15803D">Vectors</text>
    <text x="780" y="120" text-anchor="middle" font-size="13" fill="#5A6172">Look up one row per id</text>
  </g>
  <g stroke="#64748B" stroke-width="2" marker-end="url(#arrow11)">
    <defs><marker id="arrow11" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0, 8 3, 0 6" fill="#64748B"/></marker></defs>
    <line x1="210" y1="105" x2="246" y2="105"/>
    <line x1="430" y1="105" x2="466" y2="105"/>
    <line x1="650" y1="105" x2="686" y2="105"/>
  </g>
  <text x="450" y="180" text-anchor="middle" font-size="14" fill="#1A1F2E">Encoding: text → token → id; decoding: id → token → text</text>
  <text x="450" y="204" text-anchor="middle" font-size="13" fill="#B91C1C">Switching tokenizers = switching vocabulary and splits; the old checkpoint's ids and vectors no longer line up.</text>
</svg>
<p class="figure-caption"><strong>Figure 12-2</strong> The full chain text → token → id → vector: the tokenizer handles the first two steps and the embedding table handles the last; training and inference must share the same tokenizer and id space.</p>
</div>


### Special tokens and role boundaries

Chat models also need special tokens to mark roles and stopping. They must be registered in the vocabulary to be treated as a single token; if you copy a marker that is not in the vocabulary, it gets split into several ordinary tokens, and the role boundary disappears. `<|im_end|>` is usually also the `eos_token`; whether it is counted in the loss during training and whether inference stops both depend on it. Training and inference must also use the same special tokens and the same chat template, or roles and stop positions will be misaligned. The project's concrete ids and templates are checked in Chapter 19.

### What token count affects

- **Context window**: the window is counted in tokens, not in characters;
- **Billing**: APIs usually charge per input and output token;
- **Truncation**: a long document may be truncated before you think it exceeds the limit;
- **Training cost**: longer sequences mean O(n²) attention and a larger KV cache;
- **Word vectors**: the number of rows in the embedding table is the vocabulary size, not the number of characters.

A practical rule of thumb: ordinary English text is roughly 0.2–0.35 token per character (the three default sentences in Lab 15 measure 0.22–0.33); Chinese text is denser, often about 0.5–1 token per Chinese character; code and rare symbols can be higher still. Always count with your actual tokenizer instead of guessing from character count. For example, take the same 1000-character document: at an average of 0.3 token per character it is about 300 tokens; with a more fragmented tokenizer, or with code and rare symbols, it can become 1200 tokens. An 8K window holds about 27 such documents in the first case but only about 6 in the second; the window, cost, and truncation point all change with the tokenizer.

<figure class="chart-figure" data-chart="token-budget" data-fallback="../diagrams/token-budget.svg">
  <div class="chart-stage" role="img" aria-label="Animated bar chart: a 1000-character document split at four ratios from 0.3 to 1.2 tokens per character, with token counts rising from 300 to 1200 and 8K-window capacity falling from 27 to 6 documents"></div>
  <noscript><img src="../diagrams/token-budget.svg" alt="Animated bar chart: a 1000-character document split at four ratios from 0.3 to 1.2 tokens per character, with token counts rising from 300 to 1200 and 8K-window capacity falling from 27 to 6 documents"></noscript>
  <figcaption>Figure 12-3 The animation marks splits from coarse to fine (0.3→1.2 tokens/character). For the same 1000 characters, the token count rises from 300 to 1200, and an 8K window holds from 27 down to 6 documents. 0.3 is near the English sentences' measured range (0.22–0.33 tokens/character); 0.5 and 0.8 are illustrative scenarios; 1.2 is a conservative estimate for code and rare symbols. Chinese text is denser, often about 0.5–1 token per Chinese character. Actual values depend on your tokenizer.</figcaption>
</figure>

### How this chapter connects to later chapters

This chapter only builds interface intuition: where token ids come from and what token counts affect. Chapter 14's word vectors look up token ids in a table; Chapter 17's attention computes over token positions; Chapter 18 combines these token representations into a Transformer.

Chapter 19 goes deeper into the project tokenizer's implementation: the byte-level BPE merges table, the 6400-token vocabulary, the real special token ids, the chat template, and debugging the strawberry r-count. This chapter does not cover those algorithms or the project configuration, and it does not repeat Chapter 19's exercises; this chapter observes the character/token ratio of the default three sentences, while Chapter 19 modifies `test_sentences` for mixed English–Chinese and emoji tests. Get the "text → token → id" chain straight first, so you do not later conflate tokens, characters, and words.

## Knowledge Cards

### Card 1: Why character count does not always equal token count

- **Question**: Why doesn't character count always equal token count?
- **30-second intuition**: Tokens are like building blocks. They are not cut one character at a time; they follow common fragments.
- **Look at the figure**: Figure 12-1. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Count the tokens in "I love large language models" and "I love LLMs" separately and compare the difference.
- **One-sentence definition**: A token is the smallest unit in which the model processes text; it can be a character, a word, or part of a word.
- **Common misconception**: Treating character count as token count.
- **Check question**: Can you draw the chain "text → token → id → embedding"?

### Card 2: The intuition behind BPE merging

- **Question**: What is the intuition behind BPE merging?
- **30-second intuition**: It is like gluing the two blocks that appear together most often into one block; repeat, and the vocabulary grows.
- **Look at the figure**: Figure 12-2. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Given a corpus of six characters, manually perform the three most frequent adjacent merges.
- **One-sentence definition**: BPE repeatedly merges frequent adjacent fragments, covering common words and unseen words with a finite vocabulary.
- **Common misconception**: Using different tokenizers for training and inference.
- **Check question**: Can you explain in your own words why subword tokenization handles both common and rare words?

### Card 3: Why token count directly affects cost and context

- **Question**: Why does token count directly affect cost and context?
- **30-second intuition**: Tokens are the ruler for billing and the unit of capacity for the context drawer.
- **Look at the figure**: Figure 12-3. First find the input, output, and conclusion, then read the caption.
- **By hand / demo**: Take a 1000-token text and compute its cost from the price per thousand tokens.
- **One-sentence definition**: APIs bill by token, and the context window is also counted in tokens.
- **Common misconception**: Not registering special tokens in the vocabulary.
- **Check question**: Can you name three things that token count affects?

## Terminology Cards

- **Token**: The smallest unit of text the model reads and writes, such as a character, word, or subword piece. Role: Turns raw text into the integer sequence the model processes. [Glossary](../site/en/glossary.html#term-token)
- **Tokenizer**: A tool that converts between text and Token sequences while maintaining the Vocabulary and split rules. Role: Keeps text segmentation consistent across training, fine-tuning, and Inference. [Glossary](../site/en/glossary.html#term-tokenizer)
- **BPE**: A Tokenizer algorithm that repeatedly merges frequent adjacent pieces to build a subword Vocabulary. Role: Balances Vocabulary size against unknown words. [Glossary](../site/en/glossary.html#term-bpe)
- **Vocabulary**: The complete set of Tokens and their integer IDs recognized by a Tokenizer. Role: Defines the discrete input and output space of the model. [Glossary](../site/en/glossary.html#term-vocabulary)
- **Special Token**: Reserved Tokens with control or structural roles, such as beginning, end, padding, and role boundaries. Role: Provides structural signals for Chat Templates and training samples. [Glossary](../site/en/glossary.html#term-special-token)

## Summary

The tokenizer is the interface between text and the model: text is first split into tokens, then mapped to integer ids; BPE uses subwords to balance vocabulary size and sequence length; special tokens mark roles and stopping. Token count determines context, cost, truncation, and attention overhead; training and inference must use the same tokenizer.

## Common Mistakes

- **Treating character count as token count**. English, Chinese, code, and symbols have different token densities; estimating by character count introduces systematic bias.
- **Switching tokenizers between training and inference**. Both ids and splits change, so the model already sees a different distribution.
- **Not registering special tokens in the vocabulary**. Role markers get split into ordinary characters and the chat template breaks.
- **Assuming bigger tokens are always better**. Larger tokens shorten sequences, but embedding and output-layer parameters and sparsity rise as well.

## Self-Check

> If you get an item wrong, go back to this chapter's "Common Mistakes" and "Knowledge Cards"; for formula questions, go back to the "By hand / demo" items.

- [ ] I can draw the chain "text → token → id → embedding";
- [ ] I can explain in my own words why subword tokenization handles both common and rare words;
- [ ] I can name three things that token count affects;
- [ ] I know why training and inference must share the same tokenizer.

<div class="think-box exercise-box" id="exercises-ch10b">
<div class="think-box-title">Exercises</div>
          <ol>
            <li>Why is the assumption "one character = one token" unreliable for Chinese, code, and emoji?</li>
            <li>Does the token count of the same text change when you switch tokenizers? Why must training and inference share the same tokenizer?</li>
          <li>Run `uv run python labs/15_tokenizer.py` without modifying the script, record each default sentence's `Character count` and `Token count`, estimate each sentence's ratio with "character count ÷ token count", and explain why a context budget cannot be set by character count.</li></ol>
          <details>
            <summary>Reference answer</summary>
            <ol>
              <li>Chinese has no spaces, so character count does not map one-to-one to semantic units; code and emoji consist of multibyte symbols and can be split into several byte-level tokens; the same word can also be split differently in different contexts.</li>
              <li>Yes. Different tokenizers have different vocabularies and merge rules, so the same sentence can be split into a different number of tokens with different boundaries; the id space changes too, and the old checkpoint's embedding weights no longer line up. Training and inference must share the same tokenizer; otherwise the input distribution the model sees is already different.</li>
              <li>The three default sentences are 24 characters / 8 tokens (about 3.0 characters/token, 0.33 tokens/character), 46 characters / 10 tokens (about 4.6, 0.22), and 26 characters / 7 tokens (about 3.7, 0.27). The ratios are not fixed; code, numbers, and emoji can be even more fragmented, while Chinese is denser, often about 0.5–1 token per character. So the context window, cost, and truncation must all be estimated from actual token counts, not from character counts.</li></ol>
          </details>
        </div>
