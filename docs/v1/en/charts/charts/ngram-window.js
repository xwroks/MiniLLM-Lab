/* Figure 13-1 An N-gram's fixed window and the next-word distribution (2D).
   Data comes from chart_data() in labs/10_ngram.py: the same corpus and the same counts.
   Teaching point: an N-gram only counts frequencies — after "like", 2/3 of occurrences are
   "eating", but it does not understand meaning. */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("ngram-window", {
    dim: "2d",
    data: "ngram-window",
    title: "Fixed window: count only the preceding N-1 words",
    axes: {
      x: { label: "Candidate word (after 'like')", min: -0.5, max: 3.5, ticks: 5,
        marks: [{ at: 0, text: "eating" }, { at: 1, text: "apples" }, { at: 2, text: "bananas" }, { at: 3, text: "pears" }] },
      y: { label: "Occurrences", min: 0, max: 2.4, ticks: 5 },
    },
    teaching:
      "After 'like', 2/3 of occurrences are 'eating' and 1/3 are 'apples'; a longer window still just counts frequencies and does not understand meaning",
    annotations: [
      {
        id: "eat",
        at: { series: "counts", index: 0 },
        label: "'eating' appears 2 times, the most common next word in this excerpt",
        tone: "ok",
      },
      {
        id: "missing",
        at: { series: "counts", index: 3 },
        label: "'pears' never appears in the corpus — the window gives no information about it",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "Same corpus: longer context, fewer matches",
      items: function (data) {
        var unigram = 0;
        Object.keys(data.unigram).forEach(function (key) {
          unigram += data.unigram[key];
        });
        var bigram = 0;
        Object.keys(data.bigram_next).forEach(function (key) {
          bigram += data.bigram_next[key];
        });
        var trigram = 0;
        Object.keys(data.trigram_next).forEach(function (key) {
          trigram += data.trigram_next[key];
        });
        return [
          /* These three are counts for the whole corpus / after "like" / after "like eating",
             not the number of unique combinations across all unigrams, bigrams, or trigrams;
             the labels must state the context clearly. */
          { label: "Unigram total tokens", value: 1, display: String(unigram) },
          { label: "Bigram: like →", value: bigram / unigram, display: String(bigram) },
          { label: "Trigram: like eating →", value: trigram / unigram,
            display: String(trigram), tone: "warn" },
        ];
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["counts"] },
      { at: 700, do: "mark", id: "eat" },
      { at: 1100, do: "callout", id: "eat" },
      { at: 1700, do: "mark", id: "missing" },
      { at: 2100, do: "callout", id: "missing" },
      { at: 2700, do: "inset" },
    ],
    prepare: function (data) {
      var words = data.smoothing.candidates;
      var counts = data.smoothing.counts;
      return {
        marks: [
          {
            type: "bar",
            id: "counts",
            label: "Occurrences",
            color: "#4F46E5",
            points: words.map(function (word, index) {
              return [index, counts[index], word, 0.62];
            }),
          },
        ],
      };
    },
  });
})();
