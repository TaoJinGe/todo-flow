import { describe, expect, it } from "vitest";
import { parseBody, serializeBody, insertTaskBlock, removeTaskBlock, stripMarks } from "./bodyDoc";

describe("bodyDoc", () => {
  it("parses text and task marks in order", () => {
    const notes = "第一段\n[[tf:abc-1]]\n第二段\n第三行";
    const blocks = parseBody(notes);
    expect(blocks.map((b) => b.kind)).toEqual(["text", "task", "text"]);
    expect(blocks[1]).toMatchObject({ kind: "task", id: "abc-1" });
    expect(blocks[2]).toMatchObject({ kind: "text", text: "第二段\n第三行" });
  });

  it("round-trips without losing order", () => {
    const notes = "开头\n[[tf:t1]]\n中间\n[[tf:t2]]\n结尾";
    expect(serializeBody(parseBody(notes))).toBe(notes);
  });

  it("treats empty notes as a single empty text block", () => {
    const blocks = parseBody("");
    expect(blocks).toHaveLength(1);
    expect(blocks[0].kind).toBe("text");
  });

  it("inserts a task marker after the given block", () => {
    // 「甲」是一整块文字、「乙」是第二块（中间有子任务标记隔开）
    const blocks = parseBody("甲\n[[tf:x]]\n乙");
    expect(blocks.map((b) => b.kind)).toEqual(["text", "task", "text"]);
    const next = insertTaskBlock(blocks, 2, "new-1");
    const parsed = parseBody(next);
    expect(parsed.map((b) => b.kind)).toEqual(["text", "task", "text", "task"]);
    expect(parsed[3]).toMatchObject({ kind: "task", id: "new-1" });
  });

  it("removes only the targeted marker", () => {
    const notes = "甲\n[[tf:a]]\n乙\n[[tf:b]]";
    const next = removeTaskBlock(notes, "a");
    expect(next).not.toContain("[[tf:a]]");
    expect(next).toContain("[[tf:b]]");
  });

  it("strips every marker for external output", () => {
    expect(stripMarks("甲\n[[tf:a]]\n乙")).toBe("甲\n乙");
    expect(stripMarks("没有标记")).toBe("没有标记");
  });
});
