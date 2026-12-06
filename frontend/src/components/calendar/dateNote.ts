// 日历格子角标：按设置组合节日与农历信息，供月视图与周/日视图复用。
import { holidaysFor } from "../../utils/holidays";
import { lunarDayLabel, lunarFestival } from "../../utils/lunar";

export interface DateNote {
  text: string;
  holiday: boolean;
}

export function dateNote(
  date: string,
  showHolidays: boolean,
  showLunar: boolean,
  t: (key: string) => string,
): DateNote {
  if (showHolidays) {
    const marks = holidaysFor(date);
    if (marks.length > 0) {
      return { text: t(`calendar.holidays.${marks[0].id}`), holiday: true };
    }
  }
  if (showLunar) {
    const festival = lunarFestival(date);
    if (festival) {
      return { text: t(`calendar.lunarFestivals.${festival}`), holiday: false };
    }
    const label = lunarDayLabel(date);
    if (label) return { text: label, holiday: false };
  }
  return { text: "", holiday: false };
}