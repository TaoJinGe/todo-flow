// 节日标记：只根据日期推导固定节日，用于日历格子的角标。
//
// 范围说明：
// - 公历固定节日：元旦（01-01）、劳动节（05-01）、国庆节（10-01）。
// - 农历传统节日：春节（正月初一）、端午节（五月初五）、中秋节（八月十五）。
// - 本文件不包含调休、补班、放假起止日期等任何官方放假安排，也不代表法定节假日；
//   需要准确放假信息时应由用户自行确认或导入日历数据。

import { lunarFestival } from "./lunar";

export type HolidayId =
  | "newYear"
  | "labour"
  | "national"
  | "springFestival"
  | "dragonBoat"
  | "midAutumn";

export interface HolidayMark {
  id: HolidayId;
  /** solar：公历固定节日；lunar：农历节日。 */
  kind: "solar" | "lunar";
}

const SOLAR_HOLIDAYS: Record<string, HolidayId> = {
  "01-01": "newYear",
  "05-01": "labour",
  "10-01": "national",
};

const LUNAR_HOLIDAYS: Record<string, HolidayId> = {
  springFestival: "springFestival",
  dragonBoat: "dragonBoat",
  midAutumn: "midAutumn",
};

/**
 * 返回某天的节日标记（最多两个：公历 + 农历）。
 * 输入格式必须为 YYYY-MM-DD；非法日期返回空数组。
 */
export function holidaysFor(value: string): HolidayMark[] {
  const marks: HolidayMark[] = [];
  const monthDay = value.slice(5);
  const solar = SOLAR_HOLIDAYS[monthDay];
  if (solar) marks.push({ id: solar, kind: "solar" });

  const festival = lunarFestival(value);
  const lunar = festival ? LUNAR_HOLIDAYS[festival] : undefined;
  if (lunar) marks.push({ id: lunar, kind: "lunar" });
  return marks;
}

/** 是否存在节日标记。 */
export function hasHoliday(value: string): boolean {
  return holidaysFor(value).length > 0;
}