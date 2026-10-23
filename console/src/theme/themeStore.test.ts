import { beforeEach, describe, expect, it } from "vitest";

import { readThemePreference, useThemeStore } from "./themeStore";

describe("themeStore", () => {
  beforeEach(() => {
    localStorage.clear();
    useThemeStore.setState({ preference: "system" });
  });

  it("falls back to system for an invalid persisted theme", () => {
    localStorage.setItem("llm-lab.theme", "neon");
    expect(readThemePreference()).toBe("system");
  });

  it("persists a valid explicit preference", () => {
    useThemeStore.getState().setPreference("dark");
    expect(localStorage.getItem("llm-lab.theme")).toBe("dark");
    expect(document.documentElement.dataset.theme).toBe("dark");
  });
});
