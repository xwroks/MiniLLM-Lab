import test from "node:test";
import assert from "node:assert/strict";
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { createRequire } from "node:module";
import path from "node:path";
import vm from "node:vm";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const require = createRequire(import.meta.url);
const Core = require("../core.js");
const chartDir = path.join(here, "..", "charts");
const dataDir = path.join(here, "..", "data");

function moduleNames() {
  return readdirSync(chartDir).filter((name) => name.endsWith(".js")).sort();
}

function loadSpec(file) {
  const specs = new Map();
  const sandbox = {
    window: {
      LLMLabChart: {
        registerChart: (id, spec) => specs.set(id, spec),
      },
    },
    console,
  };
  vm.createContext(sandbox);
  vm.runInContext(readFileSync(file, "utf8"), sandbox, { filename: file });
  return specs;
}

test("至少有一个图表模块", () => {
  assert.ok(moduleNames().length > 0, "docs/v2/charts/charts/ 里没有图表模块");
});

test("每个图表模块都注册自己且 spec 合法", () => {
  for (const name of moduleNames()) {
    const id = name.replace(/\.js$/, "");
    const specs = loadSpec(path.join(chartDir, name));
    assert.ok(specs.has(id), `${name} 没有注册 ${id}`);
    const problems = Core.validateSpec(specs.get(id));
    assert.deepEqual(problems, [], `${name} 的 spec 不合法：${problems.join("；")}`);
  }
});

test("每个图表模块都有对应的数据快照", () => {
  for (const name of moduleNames()) {
    const id = name.replace(/\.js$/, "");
    assert.ok(
      existsSync(path.join(dataDir, `${id}.json`)),
      `${id} 缺少数据快照 docs/v2/charts/data/${id}.json`
    );
  }
});

test("每个图表都写了教学点与关联图示", () => {
  for (const name of moduleNames()) {
    const id = name.replace(/\.js$/, "");
    const spec = loadSpec(path.join(chartDir, name)).get(id);
    assert.ok(spec.teaching.trim().length > 0, `${id} 的 teaching 是空的`);
    assert.ok(spec.annotations.length > 0, `${id} 没有注解`);
    const hasLinked = spec.linked && (
      typeof spec.linked.items === "function" ||
      (Array.isArray(spec.linked.items) && spec.linked.items.length > 0)
    );
    const hasTimeline = Array.isArray(spec.timeline) && spec.timeline.length > 0;
    assert.ok(hasLinked || hasTimeline, `${id} 既没有 linked 也没有 timeline`);
  }
});
