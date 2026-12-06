// 统一导出 Wails 生成的领域模型类型，供页面与 Store 使用。
export type * from "../bindings/github.com/TaoJinGe/todo-flow/app/model/models.js";
export type * from "../bindings/github.com/TaoJinGe/todo-flow/app/settings/models.js";
export type * from "../bindings/github.com/TaoJinGe/todo-flow/app/backup/models.js";
export type * from "../bindings/github.com/TaoJinGe/todo-flow/app/update/models.js";
export type * from "../bindings/github.com/TaoJinGe/todo-flow/app/sync/models.js";
export type * from "../bindings/github.com/TaoJinGe/todo-flow/app/service/models.js";

/** 视图标识。 */
export type ViewKey = "inbox" | "today" | "tomorrow" | "next7" | "all" | "completed" | "trash" | "list";

/** 视图模式。 */
export type ViewMode = "list" | "board" | "calendar" | "quadrant";

/** 任务分组展示用。 */
export interface GroupWithMeta {
  key: string;
  label: string;
  count: number;
  tasks: import("../bindings/github.com/TaoJinGe/todo-flow/app/model/models.js").Task[];
}