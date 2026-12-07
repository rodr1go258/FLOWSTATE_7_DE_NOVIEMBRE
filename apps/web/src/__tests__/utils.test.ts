import { describe, it, expect } from "vitest";
import { cn, uuid } from "../lib/utils";

describe("cn", () => {
  it("joins simple class names", () => {
    expect(cn("px-2", "py-1")).toBe("px-2 py-1");
  });

  it("ignores falsy values", () => {
    expect(cn("base", false && "hidden", undefined, null, "extra")).toBe("base extra");
  });

  it("resolves conflicting tailwind classes keeping the last one", () => {
    expect(cn("p-2", "p-4")).toBe("p-4");
    expect(cn("text-sm", "text-lg")).toBe("text-lg");
  });

  it("supports conditional objects and arrays", () => {
    expect(cn(["a", "b"], { c: true, d: false })).toBe("a b c");
  });
});

describe("uuid", () => {
  it("returns a string with the expected 8-4-4-4-12 shape", () => {
    expect(uuid()).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[0-9a-f]{4}-[0-9a-f]{12}$/);
  });

  it("uses version 4 and the rfc 4122 variant nibble", () => {
    const value = uuid();
    expect(value[14]).toBe("4");
    expect(["8", "9", "a", "b"]).toContain(value[19]);
  });

  it("generates unique values", () => {
    const values = new Set(Array.from({ length: 200 }, () => uuid()));
    expect(values.size).toBe(200);
  });
});
