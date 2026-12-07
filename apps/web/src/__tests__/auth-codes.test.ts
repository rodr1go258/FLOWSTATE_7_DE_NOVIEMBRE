import { describe, it, expect } from "vitest";
import { setCode, verifyCode } from "../lib/auth-codes";

const stamp = Date.now();

describe("auth verification codes", () => {
  it("accepts the code that was stored for the email", () => {
    const email = `codigo-${stamp}@flowstate.app`;
    setCode(email, "123456");
    expect(verifyCode(email, "123456")).toBe(true);
  });

  it("is case insensitive on the email address", () => {
    const email = `Mayus-${stamp}@FlowState.App`;
    setCode(email, "654321");
    expect(verifyCode(email.toLowerCase(), "654321")).toBe(true);
  });

  it("invalidates the code after a successful verification", () => {
    const email = `usado-${stamp}@flowstate.app`;
    setCode(email, "111111");
    expect(verifyCode(email, "111111")).toBe(true);
    expect(verifyCode(email, "111111")).toBe(false);
  });

  it("rejects a wrong code without consuming the stored one", () => {
    const email = `erroneo-${stamp}@flowstate.app`;
    setCode(email, "222222");
    expect(verifyCode(email, "000000")).toBe(false);
    expect(verifyCode(email, "222222")).toBe(true);
  });

  it("rejects codes for unknown emails", () => {
    expect(verifyCode(`desconocido-${stamp}@flowstate.app`, "123456")).toBe(false);
  });

  it("rejects an expired code", () => {
    const email = `expirado-${stamp}@flowstate.app`;
    setCode(email, "333333");
    const realNow = Date.now;
    Date.now = () => realNow() + 6 * 60 * 1000;
    try {
      expect(verifyCode(email, "333333")).toBe(false);
    } finally {
      Date.now = realNow;
    }
  });

  it("overwrites a previous code for the same email", () => {
    const email = `reemplazo-${stamp}@flowstate.app`;
    setCode(email, "444444");
    setCode(email, "555555");
    expect(verifyCode(email, "444444")).toBe(false);
    expect(verifyCode(email, "555555")).toBe(true);
  });
});
