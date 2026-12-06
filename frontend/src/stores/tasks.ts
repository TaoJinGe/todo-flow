import { defineStore } from "pinia";
import { platform } from "../platform";
import type { Task, TaskDetail, TaskGroup, TaskInput, TaskQuery } from "../types";
import { taskInput, taskQuery } from "../utils/inputs";

type LoadMode = "list" | "groups";

/** 任务数据与当前查询上下文。 */
export const useTasksStore = defineStore("tasks", {
  state: () => ({
    tasks: [] as Task[],
    groups: [] as TaskGroup[],
    counts: {} as Record<string, number>,
    selectedId: "",
    detail: null as TaskDetail | null,
    loading: false,
    error: "",
    mode: "list" as LoadMode,
    lastQuery: taskQuery({}),
  }),
  getters: {
    selected: (state): Task | null => state.detail?.task ?? null,
    visibleTasks(state): Task[] {
      return state.mode === "groups" ? state.groups.flatMap((g) => g.tasks ?? []) : state.tasks;
    },
  },
  actions: {
    async load(query: TaskQuery, mode: LoadMode = "list") {
      this.loading = true;
      this.mode = mode;
      this.lastQuery = query;
      try {
        if (mode === "groups") {
          const groups = await platform.tasks.groups(query);
          this.groups = groups.map((group) => ({ ...group, tasks: group.tasks ?? [] }));
          this.tasks = this.groups.flatMap((g) => g.tasks ?? []);
        } else {
          this.tasks = await platform.tasks.list(query);
        }
        this.error = "";
      } catch (err) {
        this.error = String(err);
      } finally {
        this.loading = false;
      }
    },
    async refresh() {
      await this.load(this.lastQuery, this.mode);
    },
    async loadCounts() {
      try {
        this.counts = await platform.tasks.counts();
      } catch {
        this.counts = {};
      }
    },
    async select(id: string) {
      this.selectedId = id;
      try {
        this.detail = await platform.tasks.get(id);
      } catch (err) {
        this.error = String(err);
        this.detail = null;
      }
    },
    clearSelection() {
      this.selectedId = "";
      this.detail = null;
    },
    async reloadSelection() {
      if (this.selectedId) {
        this.detail = await platform.tasks.get(this.selectedId);
      }
    },
    async create(input: TaskInput): Promise<Task> {
      const created = await platform.tasks.create(input);
      await this.refresh();
      await this.loadCounts();
      return created;
    },
    async update(input: TaskInput): Promise<Task> {
      const updated = await platform.tasks.update(input);
      await this.refresh();
      await this.reloadSelection();
      return updated;
    },
    async patch(id: string, partial: Partial<TaskInput>) {
      await this.update(taskInput({ id, ...partial }));
    },
    async toggleDone(task: Task) {
      await platform.tasks.setStatus(task.id, task.status !== "done");
      await this.refresh();
      await this.loadCounts();
      await this.reloadSelection();
    },
    async remove(id: string) {
      await platform.tasks.remove(id);
      if (this.selectedId === id) this.clearSelection();
      await this.refresh();
      await this.loadCounts();
    },
    async restore(id: string) {
      await platform.tasks.restore(id);
      await this.refresh();
      await this.loadCounts();
    },
    async emptyTrash(): Promise<number> {
      const n = await platform.tasks.emptyTrash();
      await this.refresh();
      await this.loadCounts();
      return n;
    },
    async purge(id: string) {
      await platform.tasks.purge(id);
      await this.refresh();
      await this.loadCounts();
    },
    async move(id: string, listId: string) {
      await platform.tasks.move(id, listId);
      await this.refresh();
      await this.loadCounts();
    },
    async moveToQuadrant(id: string, quadrant: number) {
      await platform.tasks.update(taskInput({ id, quadrantOverride: quadrant }));
      await this.refresh();
      await this.reloadSelection();
    },
    async reorder(ids: string[]) {
      await platform.tasks.reorder(this.lastQuery.listId, ids);
      await this.refresh();
    },
    async duplicate(id: string) {
      await platform.tasks.duplicate(id);
      await this.refresh();
      await this.loadCounts();
    },
    async bulk(ids: string[], input: TaskInput) {
      await platform.tasks.bulk(ids, input);
      await this.refresh();
      await this.loadCounts();
    },
    async addReminder(taskId: string, offsetMinutes: number, absolute: string) {
      await platform.tasks.addReminder(taskId, offsetMinutes, absolute);
      await this.reloadSelection();
    },
    async deleteReminder(id: string) {
      await platform.tasks.deleteReminder(id);
      await this.reloadSelection();
    },
    async search(keyword: string, listId = "") {
      await this.load(taskQuery({ view: "all", keyword, listId, includeCompleted: true, limit: 200 }));
    },
    async loadTrash() {
      this.tasks = await platform.tasks.trash();
      this.groups = [];
      this.mode = "list";
      this.loading = false;
    },
    async addAttachment(taskId: string) {
      if (!platform.desktop) return;
      await platform.desktop.addAttachment(taskId);
      await this.reloadSelection();
    },
    async deleteAttachment(id: string) {
      await platform.desktop.deleteAttachment(id);
      await this.reloadSelection();
    },
  },
});