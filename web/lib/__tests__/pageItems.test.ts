import { describe, it, expect } from "vitest";
import { pageItems } from "@/lib/present";

describe("pageItems", () => {
  it("lists every page when there are few", () => {
    expect(pageItems(1, 5)).toEqual([1, 2, 3, 4, 5]);
    expect(pageItems(4, 7)).toEqual([1, 2, 3, 4, 5, 6, 7]);
  });

  it("keeps first, last and the neighbours of the current page, with gaps", () => {
    expect(pageItems(10, 20)).toEqual([1, "gap", 9, 10, 11, "gap", 20]);
  });

  it("fills in near the start and end rather than leaving a one-page gap", () => {
    expect(pageItems(1, 20)).toEqual([1, 2, 3, 4, "gap", 20]);
    expect(pageItems(3, 20)).toEqual([1, 2, 3, 4, "gap", 20]);
    expect(pageItems(20, 20)).toEqual([1, "gap", 17, 18, 19, 20]);
  });

  it("never lists a page twice or out of range", () => {
    for (let pages = 1; pages <= 30; pages++) {
      for (let current = 1; current <= pages; current++) {
        const nums = pageItems(current, pages).filter((p): p is number => p !== "gap");
        expect(new Set(nums).size).toBe(nums.length);
        expect(nums.every((p) => p >= 1 && p <= pages)).toBe(true);
        expect(nums).toContain(current);
      }
    }
  });
});
