import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  applyDocumentLocale,
  DEFAULT_LOCALE,
  documentTitle,
  htmlLang,
  isLocale,
  LOCALE_STORAGE_KEY,
  readLocale,
  SUPPORTED_LOCALES,
  writeLocale,
} from "./locale";

describe("console locale preference", () => {
  beforeEach(() => {
    localStorage.clear();
    document.documentElement.lang = "zh-CN";
    document.title = "MiniLLM-Lab 训练控制台";
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("uses the shared llm-lab.lang key and defaults to Chinese", () => {
    expect(LOCALE_STORAGE_KEY).toBe("llm-lab.lang");
    expect(DEFAULT_LOCALE).toBe("zh");
    expect(SUPPORTED_LOCALES).toEqual(["zh", "en"]);
    expect(readLocale()).toBe("zh");
  });

  it("reads stored zh and en and ignores invalid values", () => {
    localStorage.setItem(LOCALE_STORAGE_KEY, "en");
    expect(readLocale()).toBe("en");
    localStorage.setItem(LOCALE_STORAGE_KEY, "zh");
    expect(readLocale()).toBe("zh");
    for (const invalid of ["fr", "", "EN", "english", "null"]) {
      localStorage.setItem(LOCALE_STORAGE_KEY, invalid);
      expect(readLocale(), invalid).toBe("zh");
    }
  });

  it("falls back to Chinese when storage cannot be read", () => {
    localStorage.setItem(LOCALE_STORAGE_KEY, "en");
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("storage blocked");
    });
    expect(readLocale()).toBe("zh");
  });

  it("persists the selected locale under llm-lab.lang", () => {
    writeLocale("en");
    expect(localStorage.getItem("llm-lab.lang")).toBe("en");
    writeLocale("zh");
    expect(localStorage.getItem("llm-lab.lang")).toBe("zh");
  });

  it("does not throw when persistence fails", () => {
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("quota exceeded");
    });
    expect(() => writeLocale("en")).not.toThrow();
  });

  it("applies <html lang> and the localized console title", () => {
    applyDocumentLocale("en");
    expect(document.documentElement.lang).toBe("en");
    expect(document.title).toBe("MiniLLM-Lab Training Console");

    applyDocumentLocale("zh");
    expect(document.documentElement.lang).toBe("zh-CN");
    expect(document.title).toBe("MiniLLM-Lab 训练控制台");

    expect(htmlLang("zh")).toBe("zh-CN");
    expect(htmlLang("en")).toBe("en");
    expect(documentTitle("en")).toBe("MiniLLM-Lab Training Console");
    expect(documentTitle("zh")).toBe("MiniLLM-Lab 训练控制台");
    expect(isLocale("en")).toBe(true);
    expect(isLocale("zh")).toBe(true);
    expect(isLocale("fr")).toBe(false);
    expect(isLocale(null)).toBe(false);
    expect(isLocale(undefined)).toBe(false);
  });
});
