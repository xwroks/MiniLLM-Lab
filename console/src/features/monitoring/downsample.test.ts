import { describe, expect, it } from "vitest";
import { downsampleLttb } from "./downsample";

describe("LTTB", () => {
  it("将十小时两秒历史限制到图表预算并保留首尾", () => {
    const points = Array.from({ length: 18_000 }, (_, index) => ({ x: index * 2, y: Math.sin(index / 20) }));
    const result = downsampleLttb(points, 800);
    expect(result).toHaveLength(800);
    expect(result[0]).toEqual(points[0]);
    expect(result.at(-1)).toEqual(points.at(-1));
  });
});
