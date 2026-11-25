/* 图 18-4　字符数 ≠ token 数（2D 分组柱状图）。
   数据来自 scripts/export_chart_data.py 用项目自带 tokenizer 的真实编码结果。
   教学点：字符和 token 没有固定比例；中文常见词能合并，英文按子词，emoji/部分汉字回退到字节。 */
(function () {
  "use strict";

  window.LLMLabChart.registerChart("tokenizer-counts", {
    dim: "2d",
    data: "tokenizer-counts",
    title: "字符数 ≠ token 数：同一段文本，切法不同",
    axes: {
      x: { label: "示例文本", min: 0, max: 6, ticks: 6,
        marks: [
          { at: 0.5, text: "中文常用" }, { at: 1.5, text: "英文短语" },
          { at: 2.5, text: "年份" }, { at: 3.5, text: "小数" },
          { at: 4.5, text: "emoji" }, { at: 5.5, text: "含生僻字" },
        ] },
      y: { label: "数量", min: 0, max: 14, ticks: 7 },
    },
    teaching:
      "同一段文本的字符数和 token 数没有固定比例：hello world 有 11 个字符但只有 2 个 token；😊 只有 1 个字符却占 3 个 token；含生僻字的中文 10 个字符占 12 个 token。",
    annotations: [
      {
        id: "emoji",
        at: { series: "tokens", index: 4 },
        label: "😊 只有 1 个字符，却回退成 3 个 byte token",
        tone: "warn",
      },
      {
        id: "rare",
        at: { series: "tokens", index: 5 },
        label: "含生僻字的中文：10 个字符 → 12 个 token，不能按字数估窗口",
        tone: "warn",
      },
    ],
    linked: {
      type: "inset",
      title: "字符数 → token 数（项目 tokenizer）",
      items: function (data) {
        var maxTokens = Math.max.apply(null, data.samples.map(function (sample) {
          return sample.tokens;
        }));
        return data.samples.map(function (sample) {
          return {
            label: sample.label,
            /* inset 的条形宽度按 0–1 归一化，不能直接传 3–12 的 token 数。 */
            value: sample.tokens / maxTokens,
            display: sample.chars + " → " + sample.tokens,
            tone: sample.tokens > sample.chars ? "warn" : "default",
          };
        });
      },
    },
    timeline: [
      { at: 0, do: "draw", series: ["chars"] },
      { at: 700, do: "draw", series: ["tokens"] },
      { at: 1500, do: "mark", id: "emoji" },
      { at: 1900, do: "callout", id: "emoji" },
      { at: 2500, do: "mark", id: "rare" },
      { at: 2900, do: "callout", id: "rare" },
      { at: 3500, do: "inset" },
    ],
    prepare: function (data) {
      return {
        marks: [
          {
            type: "bar",
            id: "chars",
            label: "字符数",
            color: "#94A3B8",
            points: data.samples.map(function (sample, index) {
              return [index + 0.36, sample.chars, "", 0.28];
            }),
          },
          {
            type: "bar",
            id: "tokens",
            label: "token 数",
            color: "#4F46E5",
            points: data.samples.map(function (sample, index) {
              return [index + 0.64, sample.tokens, "", 0.28];
            }),
          },
        ],
      };
    },
  });
})();
