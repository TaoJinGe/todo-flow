import { describe, expect, it } from "vitest";
import { decideMerge, decideSettingMerge, isTombstone } from "./merge";

const local = { updatedAt: "2026-12-06T10:00:00Z", deletedAt: "" };

describe("同步合并规则", () => {
  it("本地不存在时应用远端", () => {
    expect(decideMerge(undefined, { updatedAt: "2026-12-06T10:00:00Z", deletedAt: "" }, false)).toBe(
      "apply-remote",
    );
  });

  it("远端 updatedAt 较新时覆盖本地", () => {
    expect(
      decideMerge(local, { updatedAt: "2026-12-06T11:00:00Z", deletedAt: "" }, false),
    ).toBe("apply-remote");
  });

  it("本地 updatedAt 较新时保留本地", () => {
    expect(
      decideMerge(local, { updatedAt: "2026-12-06T09:00:00Z", deletedAt: "" }, false),
    ).toBe("keep-local");
  });

  it("本地存在未推送变更时保留本地", () => {
    expect(
      decideMerge(local, { updatedAt: "2026-12-06T23:00:00Z", deletedAt: "" }, true),
    ).toBe("keep-local");
  });

  it("时间相同且远端是墓碑时墓碑优先", () => {
    expect(
      decideMerge(local, { updatedAt: local.updatedAt, deletedAt: "2026-12-06T10:00:00Z" }, false),
    ).toBe("apply-remote");
  });

  it("时间相同且双方都不是墓碑时保留本地", () => {
    expect(decideMerge(local, { updatedAt: local.updatedAt, deletedAt: "" }, false)).toBe("keep-local");
  });

  it("远端硬删除墓碑直接应用", () => {
    expect(
      decideMerge(local, { updatedAt: local.updatedAt, deletedAt: "2026-12-06T10:00:00Z", hard: true }, false),
    ).toBe("apply-remote");
  });

  it("远端时间更旧但为墓碑时不覆盖较新的本地", () => {
    expect(
      decideMerge(
        { updatedAt: "2026-12-06T12:00:00Z", deletedAt: "" },
        { updatedAt: "2026-12-06T10:00:00Z", deletedAt: "2026-12-06T10:00:00Z" },
        false,
      ),
    ).toBe("keep-local");
  });

  it("设置项按是否存在本地待推送写入决定", () => {
    expect(decideSettingMerge(false)).toBe("apply-remote");
    expect(decideSettingMerge(true)).toBe("keep-local");
  });

  it("墓碑判定覆盖 deletedAt 与 hard", () => {
    expect(isTombstone({ deletedAt: "" })).toBe(false);
    expect(isTombstone({ deletedAt: "2026-12-06T10:00:00Z" })).toBe(true);
    expect(isTombstone({ hard: true })).toBe(true);
  });
});