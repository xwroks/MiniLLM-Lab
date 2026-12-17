# V1 Glossary

> 🌐 Language / 语言: [简体中文](GLOSSARY.md) · **English**

Ordered by learning sequence. Each entry gives a one-sentence definition you can repeat, the problem it solves, and the chapter where it is first explained systematically.
When you meet an unfamiliar term, look it up here first, then go back to the chapter to see the figure and the experiment.

## Math and representation

| Term | One-sentence definition | Problem it solves | Chapter |
|---|---|---|---|
| Vector | A sequence of ordered numbers that can represent direction, position, or features | Turns objects into computable coordinates | 02 |
| Similarity | A measure of how close two vectors are | Decides whether two pieces of text or two images are the same kind | 02 |
| Cosine similarity | The cosine of the angle between two vectors; it looks only at direction, not length | Compares texts of different lengths | 02 |
| Matrix | A table of numbers laid out in rows and columns; can be viewed as a linear transformation | Applies coordinate transformations and projections in batches | 03 |
| Linear transformation | A coordinate transformation that preserves addition and scalar multiplication | The shared language for rotation, scaling, and projection | 03 |
| Eigenvalue / eigenvector | A vector whose direction is unchanged and is only scaled by a transformation | Finds the "principal axes" of a transformation | 03 |
| Gradient | The direction in which a function rises fastest; it points up the steepest slope | Tells parameters which way to adjust | 04 |
| Learning rate | How far each step moves along the gradient | Controls step size to prevent oscillation or crawling | 04 |
| Probability | The likelihood of an event occurring, from 0 to 1 | Lets the model output comparable confidence | 05 |
| Cross-entropy | The gap between the predicted distribution and the true distribution | The standard loss for classification and language models | 05 |
| Softmax | Turns a set of scores into a probability distribution | Normalizes multi-class outputs | 05 |

## Neural networks

| Term | One-sentence definition | Problem it solves | Chapter |
|---|---|---|---|
| Neuron | A computational unit of weighted sum + bias + activation | Fits nonlinear relationships | 06 |
| Activation function | An artificial gate that adds nonlinearity to a linear output | Keeps a multi-layer network from being one big linear transformation | 07 |
| ReLU | `max(0, x)`; negative values become zero | Simple, cheap, and eases vanishing gradients | 07 |
| Loss function | A scalar measuring the gap between prediction and target | Gives training a direction to optimize | 08 |
| MSE | Mean squared error: the average squared difference between prediction and target | The common loss for regression tasks | 08 |
| Backpropagation | Computes each parameter's gradient backward from the loss | Lets millions of parameters be updated | 09 |
| Computation graph | Records operations as nodes and edges | The basis for automatic differentiation | 09 |
| Fully connected layer | Every input is connected to every output | Mixes features and raises or lowers dimension | 10 |
| Overfitting | Great on the training set, poor on new data | Reminds you to look at the validation set | 10 |
| Regularization | Techniques that restrict model complexity | Suppresses overfitting | 10 |

## Language models

| Term | One-sentence definition | Problem it solves | Chapter |
|---|---|---|---|
| Token | The smallest unit the model processes from text | Turns strings into integer sequences | 11 |
| Tokenizer | A tool that converts between text and token sequences | Keeps segmentation consistent between training and inference | 11, 18 |
| BPE | A subword algorithm that repeatedly merges frequent adjacent pieces | Balances vocabulary size and unknown words | 11 |
| N-gram | A statistical model that predicts the next word from the previous n-1 words | The smallest prototype of a language model | 12 |
| Embedding | Maps discrete ids to continuous vectors | Makes word meaning computable | 13 |
| Feed-forward language model | A fixed window + word vectors + a neural network predict the next word | Replaces counting with continuous representations | 14 |
| RNN | A network with a hidden state reused across time steps | Handles variable-length sequences | 15 |
| LSTM | A gated RNN that eases forgetting over long dependencies | Remembers earlier information | 15 |
| Attention | Assigns weights to different positions by relevance | Builds long-range dependencies directly | 16 |
| Self-attention | Each position in a sequence looks at every other position | The core of the Transformer | 16 |
| Multi-head attention | Several attention heads run in parallel and attend to different subspaces | Captures several kinds of relationships at once | 16 |
| Transformer | A parallelizable architecture with attention as its backbone | The foundation of the large-model era | 17 |
| Encoder / decoder | The encoder reads the input; the decoder generates token by token | The division of labor between understanding and generation | 19 |
| Pretraining | Learns language first on large-scale unlabeled corpora | Acquires general capabilities | 21 |
| SFT | Supervised fine-tuning on instruction–answer data | Teaches the model to follow instructions | 23 |
| Preference alignment | Adjusts outputs using human preference data | Makes the model more useful and safer | 24 |
| DPO | A loss that directly optimizes preference pairs, without a reward model | Simplifies the RLHF pipeline | 24 |
| Scaling laws | Loss falls as a power law with parameters, data, and compute | Guides budget allocation | 22 |

## Training, inference, and optimization

| Term | One-sentence definition | Problem it solves | Chapter |
|---|---|---|---|
| GPU memory | Memory on the GPU available to tensors | Decides whether a model can run and how large a batch can be | 26 |
| KV Cache | Caches the Key/Value of tokens already generated | Avoids recomputing history at every step | 26 |
| Quantization | Represents weights/activations with fewer bits | Reduces GPU memory and bandwidth | 35 |
| LoRA | Freezes the original weights and trains only a low-rank side path | Fine-tunes large models at low cost | 31 |
| Gradient accumulation | Accumulates gradients over several micro-batches before updating | Reaches a large batch on small memory | 26 |
| Gradient checkpointing | Does not store all activations; recomputes them during the backward pass | Trades compute for memory | 26 |
| Mixed precision | Computes in fp16/bf16 with fp32 as a fallback | Speeds up training and saves memory | 26 |
| FlashAttention | Computes attention in tiles to reduce memory reads and writes | Makes long-sequence attention faster and leaner | 26 |
| Speculative decoding | A small model drafts; a large model verifies | Reduces generation latency | 26 |
| Length bucketing | Puts samples of similar length in one batch | Reduces padding waste | 26 |
| MoE | Multiple experts + a router; each token activates only a few experts | Large total parameters with cheap per-token compute | 27 |
| Distillation | A small model learns a large model's output distribution | Compresses capability into a small model | 27 |

## Applications and engineering

| Term | One-sentence definition | Problem it solves | Chapter |
|---|---|---|---|
| Benchmark | Standardized evaluation sets and metrics | Compares model capabilities across models | 30 |
| Data contamination | Test questions leak into the training corpus | Inflated scores and distorted evaluation | 30 |
| RAG | Retrieves external documents first, then lets the model answer based on them | Adds knowledge and reduces hallucination | 32 |
| Vector retrieval | Uses Embedding similarity to find relevant passages | Recalls candidates from a huge document collection | 32 |
| Agent | Lets the model propose tool calls; an execution layer validates and executes them | Connects the model to the real world | 33 |
| Tool calling | The model outputs a structured call request | Queries, computes, and operates external systems | 33 |
| Guardrails | Rules and filters at the input/output/tool layers | Limits the blast radius | 34 |
| Privilege escalation | The model or a user does something outside its permissions | The core risk in security audits | 34, 46 |
| Minimum runnable | A version that keeps only one end-to-end main path | Gets it running first, then adds features | 40 |
| Data pipeline | A pipeline from collection → cleaning → deduplication → bucketing → writing to disk | Makes training data reproducible | 41 |
| Checkpoint | Weights and optimizer state saved during training | Resumes from a breakpoint and rolls back | 43 |
| Atomic write | Writes a temporary file first, then renames it, avoiding partial files | Prevents power loss from corrupting checkpoints | 43 |
| Exit code | The integer status a process returns when it exits | Lets CI and scripts judge success or failure | 40 |
| Control plane | The service layer that manages tasks, quotas, and state | Makes inference serving operable | 46 |
| Release gate | Automated checks that must pass before merge or launch | Prevents regressions and incidents | 47 |

## How to use this table

1. When you meet a new term, check its "one-sentence definition" first; continue once you can repeat it.
2. If it still does not click, go to the chapter in the "Chapter" column and find the matching figure and smallest example.
3. After finishing a chapter, cover the right columns and explain three terms from the left column in your own words; if you cannot, go back and review.
