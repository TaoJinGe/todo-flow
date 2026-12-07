import type { ListInput, TaskInput, TaskQuery } from "../types";

/** 构造完整 TaskInput：未提供的字段为 null（表示不修改）。 */
export function taskInput(partial: Partial<TaskInput>): TaskInput {
  return {
    id: "",
    listId: null,
    sectionId: null,
    parentId: null,
    title: null,
    notes: null,
    status: null,
    priority: null,
    dueDate: null,
    dueTime: null,
    allDay: null,
    startDate: null,
    startTime: null,
    repeatRule: null,
    repeatUntil: null,
    sortOrder: null,
    pinned: null,
    tagIds: null,
    quadrantOverride: null,
    ...partial,
  };
}

/** 构造完整 ListInput。 */
export function listInput(partial: Partial<ListInput>): ListInput {
  return {
    id: "",
    name: null,
    color: null,
    icon: null,
    kind: null,
    folderId: null,
    sortOrder: null,
    viewMode: null,
    sortBy: null,
    groupBy: null,
    archived: null,
    ruleJson: null,
    ...partial,
  };
}

/** 构造完整 TaskQuery。 */
export function taskQuery(partial: Partial<TaskQuery>): TaskQuery {
  return {
    view: "",
    listId: "",
    keyword: "",
    tagIds: null,
    priorities: null,
    dateFrom: "",
    dateTo: "",
    includeCompleted: false,
    completedOnly: false,
    trash: false,
    sortBy: "manual",
    sortDesc: false,
    groupBy: "none",
    limit: 0,
    offset: 0,
    includeSubtasks: false,
    ...partial,
  };
}