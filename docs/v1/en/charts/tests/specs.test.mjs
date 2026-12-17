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

test("there is at least one chart module", () => {
  assert.ok(moduleNames().length > 0, "no chart modules in docs/v1/charts/charts/");
});

test("every chart module registers itself and has a valid spec", () => {
  for (const name of moduleNames()) {
    const id = name.replace(/\.js$/, "");
    const specs = loadSpec(path.join(chartDir, name));
    assert.ok(specs.has(id), `${name} did not register ${id}`);
    const problems = Core.validateSpec(specs.get(id));
    assert.deepEqual(problems, [], `${name} has an invalid spec: ${problems.join("; ")}`);
  }
});

test("every chart module has a matching data snapshot", () => {
  for (const name of moduleNames()) {
    const id = name.replace(/\.js$/, "");
    assert.ok(
      existsSync(path.join(dataDir, `${id}.json`)),
      `${id} is missing the data snapshot docs/v1/charts/data/${id}.json`
    );
  }
});

test("every chart declares a teaching point and a linked figure", () => {
  for (const name of moduleNames()) {
    const id = name.replace(/\.js$/, "");
    const spec = loadSpec(path.join(chartDir, name)).get(id);
    assert.ok(spec.teaching.trim().length > 0, `${id} has an empty teaching`);
    assert.ok(spec.annotations.length > 0, `${id} has no annotations`);
    const hasLinked = spec.linked && (
      typeof spec.linked.items === "function" ||
      (Array.isArray(spec.linked.items) && spec.linked.items.length > 0)
    );
    const hasTimeline = Array.isArray(spec.timeline) && spec.timeline.length > 0;
    assert.ok(hasLinked || hasTimeline, `${id} has neither linked nor timeline`);
  }
});
