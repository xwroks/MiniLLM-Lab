import { describe, expect, it } from "vitest";

import { toPayload } from "./configForm";

describe("config form serialization", () => {
  it("preserves false and zero while normalizing an empty optional field", () => {
    expect(toPayload({ offline: false, warmup: 0, optionalNote: "" })).toEqual({
      offline: false,
      warmup: 0,
      optionalNote: null,
    });
  });
});
