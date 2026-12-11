// 正文混排文档：正文文字与子任务行按顺序存放在 notes 里。
// 子任务在 notes 中占一行标记 `[[tf:<id>]]`，渲染时替换成真正可勾选的行。
export type BodyBlock =
  | { kind: "text"; id: string; text: string }
  | { kind: "task"; id: string };

const MARK = /^\[\[tf:([^\]]+)\]\]$/;

let seq = 0;
function blockId(): string {
  seq += 1;
  return `b${seq}`;
}

export function isTaskMark(line: string): string | null {
  const match = MARK.exec(line.trim());
  return match ? match[1] : null;
}

/** 把 notes 解析成有序块；连续的文字行合并成一个文字块。 */
export function parseBody(notes: string): BodyBlock[] {
  const lines = String(notes ?? "").split("\n");
  const blocks: BodyBlock[] = [];
  let buffer: string[] = [];
  const flush = () => {
    if (buffer.length === 0) return;
    blocks.push({ kind: "text", id: blockId(), text: buffer.join("\n") });
    buffer = [];
  };
  for (const line of lines) {
    const taskId = isTaskMark(line);
    if (taskId) {
      flush();
      blocks.push({ kind: "task", id: taskId });
      continue;
    }
    buffer.push(line);
  }
  flush();
  return blocks;
}

/** 反向序列化：文字块按行写入，子任务块写成标记行。 */
export function serializeBody(blocks: BodyBlock[]): string {
  const lines: string[] = [];
  for (const block of blocks) {
    if (block.kind === "task") {
      lines.push(`[[tf:${block.id}]]`);
      continue;
    }
    lines.push(...block.text.split("\n"));
  }
  return lines.join("\n").replace(/\n{3,}/g, "\n\n").trimEnd();
}

/** 在指定块之后插入一个子任务标记行，返回新的 notes。 */
export function insertTaskBlock(blocks: BodyBlock[], afterIndex: number, taskId: string): string {
  const next = blocks.slice();
  next.splice(afterIndex + 1, 0, { kind: "task", id: taskId });
  return serializeBody(next);
}

/** 移除某个子任务的标记行（删除子任务时同步）。 */
export function removeTaskBlock(notes: string, taskId: string): string {
  const kept = String(notes ?? "")
    .split("\n")
    .filter((line) => isTaskMark(line) !== taskId);
  return kept.join("\n");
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
