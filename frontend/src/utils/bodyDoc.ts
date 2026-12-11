// 正文混排文档：正文按「行」组织，一行一个块；子任务在 notes 里占一行标记 `[[tf:<id>]]`。
// 只有回车（换行符）才产生新的一行，界面上的自动换行不算新行。
export type BodyBlock =
  | { kind: "text"; id: string; text: string }
  | { kind: "task"; id: string };

const MARK = /^\[\[tf:([^\]]+)\]\]$/;

let seq = 0;
export function nextBlockId(): string {
  seq += 1;
  return `b${Date.now().toString(36)}${seq}`;
}

export function isTaskMark(line: string): string | null {
  const match = MARK.exec(line.trim());
  return match ? match[1] : null;
}

/** 把 notes 解析成有序块；每个换行分隔出独立的一行文字块。 */
export function parseBody(notes: string): BodyBlock[] {
  const lines = String(notes ?? "").split("\n");
  if (lines.length === 0) return [{ kind: "text", id: nextBlockId(), text: "" }];
  const blocks: BodyBlock[] = [];
  for (const line of lines) {
    const taskId = isTaskMark(line);
    if (taskId) {
      blocks.push({ kind: "task", id: taskId });
      continue;
    }
    blocks.push({ kind: "text", id: nextBlockId(), text: line });
  }
  return blocks;
}

/** 反向序列化：每块占一行，子任务块写成标记行。 */
export function serializeBody(blocks: BodyBlock[]): string {
  const lines = blocks.map((block) => (block.kind === "task" ? `[[tf:${block.id}]]` : block.text));
  // 末尾的空行没有意义，去掉；中间的空行保留
  while (lines.length > 0 && lines[lines.length - 1] === "") lines.pop();
  return lines.join("\n");
}

/** 在指定块之后插入一个子任务标记行，返回新的 notes。 */
export function insertTaskBlock(blocks: BodyBlock[], afterIndex: number, taskId: string): string {
  const next = blocks.slice();
  next.splice(afterIndex + 1, 0, { kind: "task", id: taskId });
  return serializeBody(next);
}

/** 移除某个子任务的标记行（删除子任务时同步）。 */
export function removeTaskBlock(notes: string, taskId: string): string {
  return String(notes ?? "")
    .split("\n")
    .filter((line) => isTaskMark(line) !== taskId)
    .join("\n");
}

/** 导出/外部展示用的纯正文：去掉所有子任务标记行。 */
export function stripMarks(notes: string): string {
  return String(notes ?? "")
    .split("\n")
    .filter((line) => !isTaskMark(line))
    .join("\n")
    .replace(/\n{3,}/g, "\n\n")
    .trimEnd();
}
