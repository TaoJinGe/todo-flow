import { defineStore } from "pinia";
import { platform } from "../platform";
import type { Task, TaskDetail, TaskGroup, TaskInput, TaskQuery, TaskSection } from "../types";
import { taskInput, taskQuery } from "../utils/inputs";

type LoadMode = "list" | "groups";

/** 任务数据与当前查询上下文。 */
export const useTasksStore = defineStore("tasks", {
  state: () => ({
    tasks: [] as Task[],
    groups: [] as TaskGroup[],
    sections: [] as TaskSection[],
    counts: {} as Record<string, number>,
    selectedId: "",
    detail: null as TaskDetail | null,
    loading: false,
    error: "",
    requestSeq: 0,
    detailSeq: 0,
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
      const seq = ++this.requestSeq;
      this.loading = true;
      this.mode = mode;
      this.lastQuery = query;
      try {
        if (mode === "groups") {
          const groups = await platform.tasks.groups(query);
          if (seq !== this.requestSeq) return;
          this.groups = groups.map((group) => ({ ...group, tasks: group.tasks ?? [] }));
          this.tasks = this.groups.flatMap((g) => g.tasks ?? []);
        } else {
          const tasks = await platform.tasks.list(query);
          if (seq !== this.requestSeq) return;
          this.tasks = tasks;
        }
        this.error = "";
      } catch (err) {
        if (seq === this.requestSeq) this.error = String(err);
      } finally {
        if (seq === this.requestSeq) this.loading = false;
      }
    },
    async refresh() {
      if (this.lastQuery.trash) {
        this.tasks = await platform.tasks.trash();
        this.groups = [];
        return;
      }
      await this.load(this.lastQuery, this.mode);
    },
    async loadSections(listId: string) {
      this.sections = listId ? await platform.sections.list(listId) : [];
    },
    async createSection(listId: string, name: string) {
      const section = await platform.sections.create(listId || "inbox", name);
      this.sections.push(section);
      return section;
    },
    async renameSection(id: string, name: string) {
      const section = await platform.sections.rename(id, name);
      const index = this.sections.findIndex((item) => item.id === id);
      if (index >= 0) this.sections[index] = section;
      return section;
    },
    async removeSection(id: string) {
      await platform.sections.remove(id);
      this.sections = this.sections.filter((item) => item.id !== id);
      await this.refresh();
    },
    async reorderSections(ids: string[]) {
      await platform.sections.reorder(ids);
      await this.loadSections(this.lastQuery.listId);
    },
    async loadCounts() {
      try {
        this.counts = await platform.tasks.counts();
      } catch {
        this.counts = {};
      }
    },
    async select(id: string) {
      const seq = ++this.detailSeq;
      this.selectedId = id;
      try {
        const detail = await platform.tasks.get(id);
        if (seq !== this.detailSeq) return;
        this.detail = detail;
      } catch (err) {
        if (seq !== this.detailSeq) return;
        this.error = String(err);
        this.detail = null;
      }
    },
    clearSelection() {
      this.detailSeq++;
      this.selectedId = "";
      this.detail = null;
    },
    async reloadSelection() {
      if (!this.selectedId) return;
      const seq = ++this.detailSeq;
      try {
        const detail = await platform.tasks.get(this.selectedId);
        if (seq === this.detailSeq) this.detail = detail;
      } catch (err) {
        if (seq === this.detailSeq) this.error = String(err);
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
    async removeMany(ids: string[]) {
      if (ids.length === 0) return;
      await platform.tasks.bulkDelete(ids);
      if (ids.includes(this.selectedId)) this.clearSelection();
      await this.refresh();
      await this.loadCounts();
    },
    async restoreMany(ids: string[]) {
      if (ids.length === 0) return;
      await platform.tasks.bulkRestore(ids);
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
      this.lastQuery = taskQuery({ view: "trash", trash: true, limit: 1000 });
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