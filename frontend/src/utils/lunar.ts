// 农历转换：以 1900-01-31（农历 1900 年正月初一）为基准的查表算法。
//
// 数据来源：1900-2100 年通行的农历数据表（每年一个整数：低 4 位为闰月月份，
// 0 表示无闰月；其余 12 位从高到低表示正月至腊月是否为大月）。
// 该表与紫金山天文台/香港天文台公布的农历日期一致，仅覆盖 1900-2100 年。
// 本文件只做日期换算与农历节日推导，不包含任何官方放假或调休安排。

const LUNAR_INFO: number[] = [
  0x04bd8, 0x04ae0, 0x0a570, 0x054d5, 0x0d260, 0x0d950, 0x16554, 0x056a0, 0x09ad0, 0x055d2, // 1900-1909
  0x04ae0, 0x0a5b6, 0x0a4d0, 0x0d250, 0x1d255, 0x0b540, 0x0d6a0, 0x0ada2, 0x095b0, 0x14977, // 1910-1919
  0x04970, 0x0a4b0, 0x0b4b5, 0x06a50, 0x06d40, 0x1ab54, 0x02b60, 0x09570, 0x052f2, 0x04970, // 1920-1929
  0x06566, 0x0d4a0, 0x0ea50, 0x16a95, 0x05ad0, 0x02b60, 0x186e3, 0x092e0, 0x1c8d7, 0x0c950, // 1930-1939
  0x0d4a0, 0x1d8a6, 0x0b550, 0x056a0, 0x1a5b4, 0x025d0, 0x092d0, 0x0d2b2, 0x0a950, 0x0b557, // 1940-1949
  0x06ca0, 0x0b550, 0x15355, 0x04da0, 0x0a5b0, 0x14573, 0x052b0, 0x0a9a8, 0x0e950, 0x06aa0, // 1950-1959
  0x0aea6, 0x0ab50, 0x04b60, 0x0aae4, 0x0a570, 0x05260, 0x0f263, 0x0d950, 0x05b57, 0x056a0, // 1960-1969
  0x096d0, 0x04dd5, 0x04ad0, 0x0a4d0, 0x0d4d4, 0x0d250, 0x0d558, 0x0b540, 0x0b6a0, 0x195a6, // 1970-1979
  0x095b0, 0x049b0, 0x0a974, 0x0a4b0, 0x0b27a, 0x06a50, 0x06d40, 0x0af46, 0x0ab60, 0x09570, // 1980-1989
  0x04af5, 0x04970, 0x064b0, 0x074a3, 0x0ea50, 0x06b58, 0x055c0, 0x0ab60, 0x096d5, 0x092e0, // 1990-1999
  0x0c960, 0x0d954, 0x0d4a0, 0x0da50, 0x07552, 0x056a0, 0x0abb7, 0x025d0, 0x092d0, 0x0cab5, // 2000-2009
  0x0a950, 0x0b4a0, 0x0baa4, 0x0ad50, 0x055d9, 0x04ba0, 0x0a5b0, 0x15176, 0x052b0, 0x0a930, // 2010-2019
  0x07954, 0x06aa0, 0x0ad50, 0x05b52, 0x04b60, 0x0a6e6, 0x0a4e0, 0x0d260, 0x0ea65, 0x0d530, // 2020-2029
  0x05aa0, 0x076a3, 0x096d0, 0x04afb, 0x04ad0, 0x0a4d0, 0x1d0b6, 0x0d250, 0x0d520, 0x0dd45, // 2030-2039
  0x0b5a0, 0x056d0, 0x055b2, 0x049b0, 0x0a577, 0x0a4b0, 0x0aa50, 0x1b255, 0x06d20, 0x0ada0, // 2040-2049
  0x14b63, 0x09370, 0x049f8, 0x04970, 0x064b0, 0x168a6, 0x0ea50, 0x06b20, 0x1a6c4, 0x0aae0, // 2050-2059
  0x0a2e0, 0x0d2e3, 0x0c960, 0x0d557, 0x0d4a0, 0x0da50, 0x05d55, 0x056a0, 0x0a6d0, 0x055d4, // 2060-2069
  0x052d0, 0x0a9b8, 0x0a950, 0x0b4a0, 0x0b6a6, 0x0ad50, 0x055a0, 0x0aba4, 0x0a5b0, 0x052b0, // 2070-2079
  0x0b273, 0x06930, 0x07337, 0x06aa0, 0x0ad50, 0x14b55, 0x04b60, 0x0a570, 0x054e4, 0x0d160, // 2080-2089
  0x0e968, 0x0d520, 0x0daa0, 0x16aa6, 0x056d0, 0x04ae0, 0x0a9d4, 0x0a2d0, 0x0d150, 0x0f252, // 2090-2099
  0x0d520, // 2100
];

export const LUNAR_MIN_YEAR = 1900;
export const LUNAR_MAX_YEAR = 2100;

export interface LunarDate {
  year: number;
  month: number;
  day: number;
  isLeap: boolean;
}

const MONTH_NAMES = ["正", "二", "三", "四", "五", "六", "七", "八", "九", "十", "冬", "腊"] as const;
const DIGITS = ["一", "二", "三", "四", "五", "六", "七", "八", "九", "十"] as const;
const BASE_UTC = Date.UTC(1900, 0, 31);
const DAY_MS = 86400000;

function info(year: number): number {
  return LUNAR_INFO[year - LUNAR_MIN_YEAR] ?? 0;
}

/** 闰月月份，0 表示当年无闰月。 */
export function leapMonth(year: number): number {
  return info(year) & 0xf;
}

/** 闰月天数，无闰月时为 0。 */
export function leapDays(year: number): number {
  if (!leapMonth(year)) return 0;
  return info(year) & 0x10000 ? 30 : 29;
}

/** 农历某月的天数（month 为 1-12 的普通月份）。 */
export function lunarMonthDays(year: number, month: number): number {
  return info(year) & (0x10000 >> month) ? 30 : 29;
}

/** 农历一年总天数。 */
export function lunarYearDays(year: number): number {
  let days = 348;
  for (let bit = 0x8000; bit > 0x8; bit >>= 1) {
    if (info(year) & bit) days += 1;
  }
  return days + leapDays(year);
}

/** 公历 YYYY-MM-DD 转农历；超出 1900-2100 或日期非法时返回 null。 */
export function solarToLunar(value: string): LunarDate | null {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value);
  if (!match) return null;
  const year = Number(match[1]);
  const month = Number(match[2]);
  const day = Number(match[3]);
  if (year < LUNAR_MIN_YEAR || year > LUNAR_MAX_YEAR) return null;
  const target = Date.UTC(year, month - 1, day);
  const probe = new Date(target);
  if (probe.getUTCFullYear() !== year || probe.getUTCMonth() !== month - 1 || probe.getUTCDate() !== day) {
    return null;
  }

  let offset = Math.round((target - BASE_UTC) / DAY_MS);
  if (offset < 0) return null;

  let lunarYear = LUNAR_MIN_YEAR;
  while (lunarYear <= LUNAR_MAX_YEAR && offset >= lunarYearDays(lunarYear)) {
    offset -= lunarYearDays(lunarYear);
    lunarYear += 1;
  }
  if (lunarYear > LUNAR_MAX_YEAR) return null;

  const leap = leapMonth(lunarYear);
  for (let m = 1; m <= 12; m += 1) {
    const days = lunarMonthDays(lunarYear, m);
    if (offset < days) return { year: lunarYear, month: m, day: offset + 1, isLeap: false };
    offset -= days;
    if (m === leap) {
      const extra = leapDays(lunarYear);
      if (offset < extra) return { year: lunarYear, month: m, day: offset + 1, isLeap: true };
      offset -= extra;
    }
  }
  return null;
}

/** 农历日名称：初一、十五、廿九、三十。 */
export function lunarDayName(day: number): string {
  if (day === 10) return "初十";
  if (day === 20) return "二十";
  if (day === 30) return "三十";
  const prefix = day < 11 ? "初" : day < 20 ? "十" : day < 30 ? "廿" : "三";
  const unit = day % 10;
  return `${prefix}${unit === 0 ? "十" : DIGITS[unit - 1]}`;
}

/** 农历月名称：正月、闰四月、腊月。 */
export function lunarMonthName(month: number, isLeap = false): string {
  return `${isLeap ? "闰" : ""}${MONTH_NAMES[month - 1] ?? ""}月`;
}

/** 日期格中展示的农历短文本：初一显示月份，其余显示农历日。 */
export function lunarDayLabel(value: string): string {
  const lunar = solarToLunar(value);
  if (!lunar) return "";
  return lunar.day === 1 ? lunarMonthName(lunar.month, lunar.isLeap) : lunarDayName(lunar.day);
}

/** 完整农历日期文本，便于提示与调试。 */
export function lunarFullLabel(value: string): string {
  const lunar = solarToLunar(value);
  if (!lunar) return "";
  return `${lunarYearName(lunar.year)}${lunarMonthName(lunar.month, lunar.isLeap)}${lunarDayName(lunar.day)}`;
}

/** 农历年干支文本（如甲辰年）。 */
export function lunarYearName(year: number): string {
  const stems = "甲乙丙丁戊己庚辛壬癸";
  const branches = "子丑寅卯辰巳午未申酉戌亥";
  return `${stems[(year - 4) % 10]}${branches[(year - 4) % 12]}年`;
}

export type LunarFestivalKey =
  | "springFestival"
  | "lantern"
  | "dragonBoat"
  | "qixi"
  | "midAutumn"
  | "doubleNinth"
  | "laba";

const FESTIVALS: Record<string, LunarFestivalKey> = {
  "1-1": "springFestival",
  "1-15": "lantern",
  "5-5": "dragonBoat",
  "7-7": "qixi",
  "8-15": "midAutumn",
  "9-9": "doubleNinth",
  "12-8": "laba",
};

/** 按农历月日推导传统节日；闰月不重复计为节日。 */
export function lunarFestival(value: string): LunarFestivalKey | "" {
  const lunar = solarToLunar(value);
  if (!lunar || lunar.isLeap) return "";
  return FESTIVALS[`${lunar.month}-${lunar.day}`] ?? "";
}