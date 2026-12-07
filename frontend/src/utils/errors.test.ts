import { beforeAll, describe, expect, it, vi } from "vitest";

vi.mock("../platform", () => ({ platform: {} }));

let errorText: (err: unknown) => string;

beforeAll(async () => {
  vi.stubGlobal("localStorage", {
    getItem: () => null,
    setItem: () => undefined,
    removeItem: () => undefined,
  });
  const settings = await import("../stores/settings");
  errorText = settings.errorText;
});

describe("errorText", () => {
  it("translates localized codes", async () => {
    const { LocalizedError } = await import("./errors");
    const text = errorText(new LocalizedError("network"));
    expect(text).toBe("网络连接失败，请检查网络");
  });

  it("translates web-only codes", async () => {
    const { LocalizedError } = await import("./errors");
    expect(errorText(new LocalizedError("webUnsupported"))).toContain("桌面客户端");
    expect(errorText(new LocalizedError("nameRequired"))).toBe("名称不能为空");
    expect(errorText(new LocalizedError("notFound"))).toContain("不存在");
  });

  it("maps HTTP status codes", () => {
    expect(errorText({ status: 401, message: "nope" })).toBe("登录已过期，请重新登录");
    expect(errorText({ status: 429, message: "slow down" })).toBe("操作过于频繁，请稍后重试");
  });

  it("keeps plain messages", () => {
    expect(errorText(new Error("boom"))).toBe("boom");
  });
});