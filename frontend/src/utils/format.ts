// 时长与百分比格式化：纯函数，不依赖组件或 Store 状态。
import { formatTime, pad2 } from "./date";

/** 秒数转为计时器时钟文本：>=1 小时显示 H:MM:SS，否则 MM:SS。 */
export function durationClock(totalSeconds: number): string {
  const secs = Math.max(0, Math.floor(totalSeconds));
  const hours = Math.floor(secs / 3600);
  const minutes = Math.floor((secs % 3600) / 60);
  const seconds = secs % 60;
  if (hours > 0) return `${hours}:${pad2(minutes)}:${pad2(seconds)}`;
  return `${pad2(minutes)}:${pad2(seconds)}`;
}

/** 秒数四舍五入为分钟数。 */
export function toMinutes(totalSeconds: number): number {
  return Math.max(0, Math.round(totalSeconds / 60));
}

/** 百分比文本，value 为 0-100 的数值。 */
export function formatPercent(value: number, digits = 0): string {
  const safe = Number.isFinite(value) ? Math.max(0, Math.min(100, value)) : 0;
  return `${safe.toFixed(digits)}%`;
}

/** 解析 RFC3339 时间戳为本地时钟文本，无效值返回空串。 */
export function clockFromTimestamp(value: string, timeFormat: "12" | "24" = "24"): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  return formatTime(`${pad2(date.getHours())}:${pad2(date.getMinutes())}`, timeFormat);
}

/** 毫秒时间戳转为 UTC RFC3339（秒级，兼容 Go 的 time.RFC3339 解析）。 */
export function toRFC3339(ms: number): string {
  return new Date(ms).toISOString().replace(/\.\d{3}Z$/, "Z");
}

/** YYYY-MM-DD 截取为 MM-DD，用于图表坐标轴。 */
export function shortDate(value: string): string {
  return value.length >= 10 ? value.slice(5) : value;
}