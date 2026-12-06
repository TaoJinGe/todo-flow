// 中文优先的自然语言日期解析。纯函数，便于单元测试。
import { addDays, pad2, toDateString, todayString } from "./date";

export interface NaturalResult {
  title: string;
  dueDate: string;
  dueTime: string;
  allDay: boolean;
  priority: number;
  tags: string[];
  matched: string[];
}

const CN_DIGITS: Record<string, number> = {
  零: 0, 〇: 0, 一: 1, 二: 2, 两: 2, 三: 3, 四: 4, 五: 5, 六: 6, 七: 7, 八: 8, 九: 9, 十: 10,
};

function cnNumber(text: string): number | undefined {
  if (/^\d+$/.test(text)) return Number(text);
  if (!text) return undefined;
  if (text === "十") return 10;
  if (text.length === 2 && text[0] === "十") return 10 + (CN_DIGITS[text[1]] ?? 0);
  if (text.length === 2 && text[1] === "十") return (CN_DIGITS[text[0]] ?? 0) * 10;
  if (text.length === 3 && text[1] === "十") {
    return (CN_DIGITS[text[0]] ?? 0) * 10 + (CN_DIGITS[text[2]] ?? 0);
  }
  return CN_DIGITS[text];
}

function weekdayIndex(text: string): number {
  const map: Record<string, number> = { 一: 1, 二: 2, 三: 3, 四: 4, 五: 5, 六: 6, 日: 7, 天: 7 };
  if (map[text]) return map[text];
  const n = Number(text);
  return n >= 1 && n <= 7 ? n : 1;
}

function nextWeekday(base: Date, target: number, weekOffset: number): string {
  const current = base.getDay() === 0 ? 7 : base.getDay();
  let delta = (target - current + 7) % 7;
  if (delta === 0 && weekOffset === 0) delta = 7; // “周一”默认指下一个周一
  delta += weekOffset * 7;
  return addDays(toDateString(base), delta);
}

/** 解析一句自然语言输入，返回标题与结构化字段。 */
export function parseNatural(input: string, base: Date = new Date()): NaturalResult {
  const result: NaturalResult = {
    title: input.trim(),
    dueDate: "",
    dueTime: "",
    allDay: false,
    priority: 0,
    tags: [],
    matched: [],
  };
  let text = ` ${input} `;

  const consume = (pattern: RegExp, handler: (match: RegExpMatchArray) => void) => {
    const match = text.match(pattern);
    if (!match) return;
    handler(match);
    result.matched.push(match[0]);
    text = text.replace(match[0], " ");
  };

  // 标签
  const tagPattern = /#([\p{L}\p{N}_-]+)/gu;
  let tagMatch: RegExpExecArray | null;
  while ((tagMatch = tagPattern.exec(text)) !== null) {
    result.tags.push(tagMatch[1]);
  }
  text = text.replace(tagPattern, " ");

  // 优先级
  consume(/(高优先级|重要|紧急|!!!)/, () => {
    result.priority = 5;
  });
  consume(/(中优先级|!!)/, () => {
    result.priority = 3;
  });
  consume(/(低优先级|!)/, () => {
    result.priority = 1;
  });

  // 英文日期
  consume(/\b(today|tomorrow|the day after tomorrow)\b/i, (m) => {
    const word = m[1].toLowerCase();
    result.dueDate = word === "today" ? todayString() : word === "tomorrow" ? addDays(todayString(), 1) : addDays(todayString(), 2);
  });

  // ISO 日期
  consume(/(\d{4})-(\d{1,2})-(\d{1,2})/, (m) => {
    result.dueDate = `${m[1]}-${pad2(Number(m[2]))}-${pad2(Number(m[3]))}`;
  });

  // 相对天数
  consume(/(\d+)\s*天后/, (m) => {
    result.dueDate = addDays(toDateString(base), Number(m[1]));
  });
  consume(/(大后天)/, () => {
    result.dueDate = addDays(toDateString(base), 3);
  });
  consume(/(后天)/, () => {
    result.dueDate = addDays(toDateString(base), 2);
  });
  consume(/(明天|明日)/, () => {
    result.dueDate = addDays(toDateString(base), 1);
  });
  consume(/(今天|今日)/, () => {
    result.dueDate = toDateString(base);
  });

  // 星期
  consume(/(下下|下)?(?:周|星期|礼拜)([一二三四五六日天1-7])/, (m) => {
    const weekOffset = m[1] === "下下" ? 2 : m[1] === "下" ? 1 : 0;
    result.dueDate = nextWeekday(base, weekdayIndex(m[2]), weekOffset);
  });

  // 月日
  consume(/(\d{1,2})月(\d{1,2})[日号]/, (m) => {
    const year = base.getFullYear();
    const month = Number(m[1]);
    const day = Number(m[2]);
    const candidate = new Date(year, month - 1, day);
    const formatted = toDateString(candidate);
    result.dueDate = formatted < toDateString(base) ? toDateString(new Date(year + 1, month - 1, day)) : formatted;
  });
  consume(/(本|这个)?月底/, () => {
    const last = new Date(base.getFullYear(), base.getMonth() + 1, 0);
    result.dueDate = toDateString(last);
  });
  consume(/(下个?月)(\d{1,2})[日号]/, (m) => {
    const next = new Date(base.getFullYear(), base.getMonth() + 1, Number(m[2]));
    result.dueDate = toDateString(next);
  });
  consume(/(下个?月)/, () => {
    const next = new Date(base.getFullYear(), base.getMonth() + 1, 1);
    result.dueDate = toDateString(next);
  });

  // 时间：HH:mm
  consume(/(\d{1,2}):(\d{2})/, (m) => {
    const hour = Number(m[1]);
    const minute = Number(m[2]);
    if (hour <= 23 && minute <= 59) {
      result.dueTime = `${pad2(hour)}:${pad2(minute)}`;
    }
  });

  // 时间：中文/阿拉伯数字 + 点
  if (!result.dueTime) {
    consume(/(凌晨|早上|上午|中午|下午|傍晚|晚上)?\s*(\d{1,2}|[零〇一二两三四五六七八九十]{1,3})\s*[点時时](半|\d{1,2}|[零〇一二两三四五六七八九十]{1,3})?分?/, (m) => {
      const period = m[1] ?? "";
      let hour = cnNumber(m[2]) ?? 0;
      let minute = 0;
      if (m[3] === "半") minute = 30;
      else if (m[3]) minute = cnNumber(m[3]) ?? 0;
      if (period === "下午" || period === "傍晚" || period === "晚上") {
        if (hour < 12) hour += 12;
      } else if (period === "中午") {
        if (hour < 11) hour += 12;
      } else if (period === "凌晨") {
        if (hour === 12) hour = 0;
      }
      if (hour <= 23 && minute <= 59) {
        result.dueTime = `${pad2(hour)}:${pad2(minute)}`;
      }
    });
  }

  // 英文时间 at 3pm / 15:30 已处理
  if (!result.dueTime) {
    consume(/\bat\s+(\d{1,2})(?::(\d{2}))?\s*(am|pm)?\b/i, (m) => {
      let hour = Number(m[1]);
      const minute = m[2] ? Number(m[2]) : 0;
      const suffix = (m[3] ?? "").toLowerCase();
      if (suffix === "pm" && hour < 12) hour += 12;
      if (suffix === "am" && hour === 12) hour = 0;
      if (hour <= 23 && minute <= 59) result.dueTime = `${pad2(hour)}:${pad2(minute)}`;
    });
  }

  result.allDay = Boolean(result.dueDate) && !result.dueTime;
  let title = text
    .replace(/[，,。;；!！?？]/g, " ")
    .replace(/(remind me to|提醒我|记得|叫我)/gi, " ")
    .replace(/\s+/g, " ")
    .trim();
  if (!title) title = input.trim();
  result.title = title;
  return result;
}