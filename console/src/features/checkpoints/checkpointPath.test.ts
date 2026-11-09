import { describe, expect, it } from "vitest";

import type { Artifact } from "@/api/types";

import { checkpointPath } from "./checkpointPath";

function checkpoint(overrides: Partial<Artifact>): Artifact {
  return {
    id: "id-1",
    kind: "checkpoint",
    canonical_path: "/project/checkpoints/latest.pth",
    fingerprint: null,
    metadata: { root: "checkpoints" },
    observed_at: new Date(0).toISOString(),
    name: "latest.pth",
    ...overrides,
  };
}

describe("checkpointPath", () => {
  it("优先使用相对 checkpoints/ 的路径", () => {
    expect(checkpointPath(checkpoint({ relative_path: "pretrain_state/latest.pth" })))
      .toBe("pretrain_state/latest.pth");
  });

  it("缺少 relative_path 时回退到文件名", () => {
    expect(checkpointPath(checkpoint({ relative_path: null }))).toBe("latest.pth");
  });
});
