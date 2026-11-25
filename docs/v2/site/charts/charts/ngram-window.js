/* 图 12-1　N-gram 的固定窗口与下一个词的分布（2D）。
   数据来自 labs/10_ngram.py 的 chart_data()：同一份语料、同一套计数。
   教学点：N-gram 只会数频次——「喜欢」后面 2/3 是「吃」，但它不理解语义。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("ngram-window", {
    dim: "2d",
    data: "ngram-window",
    title: "固定窗口：只数前 N-1 个词的频次",
    axes: {
      x: { label: "候选词（喜欢 之后）", min: -0.5, max: 3.5, ticks: 5,
        marks: [{ at: 0, text: "吃" }, { at: 1, text: "苹果" }, { at: 2, text: "香蕉" }, { at: 3, text: "梨" }] },
      y: { label: "出现次数", min: 0, max: 2.4, ticks: 5 },
    },
    teaching:
      "「喜欢」之后 2/3 是「吃」、1/3 是「苹果」；窗口再长也只是数频次，不懂语义",
    annotations: [
      {
        id: "eat",
        at: { series: "counts", index: 0 },
        label: "「吃」出现 2 次，是这一段里最常接的词",
        tone: "ok",
      },
      {
        id: "missing",
        at: { series: "counts", index: 3 },
        label: "「梨」在语料里从未出现过——窗口给不出任何信息",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "同一段语料：上下文越长，匹配越少",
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
          /* 这三个是「整段语料 / 「喜欢」之后 / 「喜欢 吃」之后」的计数，
             不是全部 unigram、bigram、trigram 的唯一组合数，标签必须写清上下文。 */
          { label: "Unigram 总 token", value: 1, display: String(unigram) },
          { label: "Bigram「喜欢 →」", value: bigram / unigram, display: String(bigram) },
          { label: "Trigram「喜欢 吃 →」", value: trigram / unigram,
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
            label: "出现次数",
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
