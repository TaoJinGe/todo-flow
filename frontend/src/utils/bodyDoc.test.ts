import { describe, expect, it } from "vitest";
import { parseBody, serializeBody, insertTaskBlock, removeTaskBlock, stripMarks } from "./bodyDoc";

describe("bodyDoc", () => {
  it("拆分：每个换行一行文字块，子任务标记单独成块", () => {
    const notes = "第一行\n[[tf:abc-1]]\n第二行\n第三行";
    const blocks = parseBody(notes);
    expect(blocks.map((b) => b.kind)).toEqual(["text", "task", "text", "text"]);
    expect(blocks[1]).toMatchObject({ kind: "task", id: "abc-1" });
    expect(blocks[3]).toMatchObject({ kind: "text", text: "第三行" });
  });

  it("往返不丢顺序", () => {
    const notes = "开头\n[[tf:t1]]\n中间\n[[tf:t2]]\n结尾";
    expect(serializeBody(parseBody(notes))).toBe(notes);
  });

  it("空 notes 给一个空文字块", () => {
    const blocks = parseBody("");
    expect(blocks).toHaveLength(1);
    expect(blocks[0].kind).toBe("text");
  });

  it("序列化时丢掉末尾空行", () => {
    const blocks = parseBody("甲\n\n");
    expect(serializeBody(blocks)).toBe("甲");
  });

  it("在指定块之后插入子任务标记", () => {
    const blocks = parseBody("甲\n[[tf:x]]\n乙");
    expect(blocks.map((b) => b.kind)).toEqual(["text", "task", "text"]);
    const next = insertTaskBlock(blocks, 2, "new-1");
    const parsed = parseBody(next);
    expect(parsed.map((b) => b.kind)).toEqual(["text", "task", "text", "task"]);
    expect(parsed[3]).toMatchObject({ kind: "task", id: "new-1" });
  });

  it("只删除目标子任务标记", () => {
    const notes = "甲\n[[tf:a]]\n乙\n[[tf:b]]";
    const next = removeTaskBlock(notes, "a");
    expect(next).not.toContain("[[tf:a]]");
    expect(next).toContain("[[tf:b]]");
  });

  it("导出前剥离全部标记", () => {
    expect(stripMarks("甲\n[[tf:a]]\n乙")).toBe("甲\n乙");
    expect(stripMarks("没有标记")).toBe("没有标记");
  });
});
