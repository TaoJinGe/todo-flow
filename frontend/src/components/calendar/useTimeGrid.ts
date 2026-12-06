// 周/日时间轴的布局与拖放逻辑，供 CalendarTimeGrid 复用。
import { computed, ref } from "vue";
import type { CalendarDropPayload } from "./useCalendar";
import type { Task } from "../../types";
import { formatTime, pad2, parseDate, todayString } from "../../utils/date";

const HOUR_HEIGHT = 48;
const TOTAL_MINUTES = 1440;

export interface TimeGridProps {
  dates: string[];
  locale: string;
  timeFormat: "12" | "24";
  allDayTasksFor: (date: string) => Task[];
  timedTasksFor: (date: string) => Task[];
}

interface Entry {
  task: Task;
  top: number;
  lane: number;
}

export function useTimeGrid(
  props: TimeGridProps,
  emitDrop: (payload: CalendarDropPayload) => void,
) {
  const today = todayString();
  const dragOver = ref("");
  const hours = Array.from({ length: 24 }, (_, index) => index);
  const totalHeight = HOUR_HEIGHT * 24;
  const gridStyle = computed(() => ({
    gridTemplateColumns: `56px repeat(${props.dates.length}, minmax(120px, 1fr))`,
  }));
  const minWidth = computed(() => 56 + props.dates.length * 120);

  function minuteOf(time: string): number {
    const [hour, minute] = time.split(":").map(Number);
    return (hour || 0) * 60 + (minute || 0);
  }

  const timedLayout = computed(() => {
    const map = new Map<string, Entry[]>();
    for (const date of props.dates) {
      const seen: Record<string, number> = {};
      map.set(
        date,
        props.timedTasksFor(date).map((task) => {
          const lane = seen[task.dueTime] ?? 0;
          seen[task.dueTime] = lane + 1;
          return {
            task,
            top: (minuteOf(task.dueTime) / 60) * HOUR_HEIGHT,
            lane: Math.min(lane, 2),
          };
        }),
      );
    }
    return map;
  });

  function entriesFor(date: string): Entry[] {
    return timedLayout.value.get(date) ?? [];
  }

  function chipStyle(entry: Entry) {
    return {
      top: `${entry.top}px`,
      left: `${3 + entry.lane * 10}%`,
      width: `${94 - entry.lane * 10}%`,
    };
  }

  function hourLabel(hour: number): string {
    return formatTime(`${pad2(hour)}:00`, props.timeFormat);
  }

  function weekdayName(date: string): string {
    try {
      return new Intl.DateTimeFormat(props.locale, { weekday: "short" }).format(parseDate(date));
    } catch {
      return "";
    }
  }

  function monthDay(date: string): string {
    try {
      return new Intl.DateTimeFormat(props.locale, { month: "short", day: "numeric" }).format(
        parseDate(date),
      );
    } catch {
      return date;
    }
  }

  function readId(event: DragEvent): string {
    return (
      event.dataTransfer?.getData("text/plain") ||
      event.dataTransfer?.getData("application/x-todo-flow-task") ||
      ""
    );
  }

  function onDragOver(event: DragEvent, key: string) {
    event.preventDefault();
    if (event.dataTransfer) event.dataTransfer.dropEffect = "move";
    dragOver.value = key;
  }

  function onDragLeave(key: string) {
    if (dragOver.value === key) dragOver.value = "";
  }

  function onDropAllDay(event: DragEvent, date: string) {
    event.preventDefault();
    dragOver.value = "";
    const id = readId(event);
    if (id) emitDrop({ id, date, allDay: true });
  }

  function onDropTimed(event: DragEvent, date: string) {
    event.preventDefault();
    dragOver.value = "";
    const id = readId(event);
    if (!id) return;
    const rect = (event.currentTarget as HTMLElement).getBoundingClientRect();
    const ratio = Math.min(1, Math.max(0, (event.clientY - rect.top) / rect.height));
    const minutes = Math.min(TOTAL_MINUTES - 30, Math.round((ratio * TOTAL_MINUTES) / 30) * 30);
    emitDrop({
      id,
      date,
      time: `${pad2(Math.floor(minutes / 60))}:${pad2(minutes % 60)}`,
    });
  }

  return {
    HOUR_HEIGHT,
    today,
    dragOver,
    hours,
    totalHeight,
    gridStyle,
    minWidth,
    entriesFor,
    chipStyle,
    hourLabel,
    weekdayName,
    monthDay,
    onDragOver,
    onDragLeave,
    onDropAllDay,
    onDropTimed,
  };
}