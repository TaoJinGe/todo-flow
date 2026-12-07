// 专注会话：保存、按日期范围查询与删除。
import type { FocusSession } from "../../types";
import type { PlatformAdapter } from "../types";
import { addDays } from "../../utils/date";
import { newId, nextTimestamp, nowIso, readFocusSessions, writeFocusSessions } from "./repo";
import { localStartIso } from "./stats";
import { LocalizedError } from "../../utils/errors";

export async function saveFocusSession(input: FocusSession): Promise<FocusSession> {
  if (!["pomodoro", "stopwatch", "countdown"].includes(input.mode)) throw new LocalizedError("invalidInput");
  if ((input.actualSeconds ?? 0) < 0) throw new LocalizedError("invalidInput");
  const now = nowIso();
  const session: FocusSession = {
    ...input,
    id: newId(),
    taskId: input.taskId || "",
    plannedSeconds: input.plannedSeconds || 0,
    actualSeconds: input.actualSeconds || 0,
    startedAt: input.startedAt || now,
    endedAt: input.endedAt || now,
    note: input.note || "",
    createdAt: now,
    updatedAt: now,
    deletedAt: "",
    version: 1,
  };
  await writeFocusSessions([session]);
  return session;
}

export async function listFocusSessions(from: string, to: string): Promise<FocusSession[]> {
  const sessions = await readFocusSessions();
  const lower = from ? localStartIso(from) : "";
  const upper = to ? localStartIso(addDays(to, 1)) : "";
  return sessions
    .filter(
      (session) =>
        session.deletedAt === "" &&
        (!lower || session.startedAt >= lower) &&
        (!upper || session.startedAt < upper),
    )
    .sort((a, b) => b.startedAt.localeCompare(a.startedAt))
    .slice(0, 2000);
}

export async function removeFocusSession(id: string): Promise<void> {
  const sessions = await readFocusSessions();
  const session = sessions.find((item) => item.id === id);
  if (!session) throw new LocalizedError("notFound");
  const updated: FocusSession = {
    ...session,
    deletedAt: nowIso(),
    updatedAt: nextTimestamp(session.updatedAt),
    version: session.version + 1,
  };
  await writeFocusSessions([updated]);
}

export function createFocusMethods(): PlatformAdapter["focus"] {
  return {
    save: (session) => saveFocusSession(session),
    list: (from, to) => listFocusSessions(from, to),
    remove: (id) => removeFocusSession(id),
  };
}