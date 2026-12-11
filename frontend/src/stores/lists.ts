import { defineStore } from "pinia";
import { platform } from "../platform";
import type { List, ListInput } from "../types";
import { listInput } from "../utils/inputs";

/** 清单与文件夹数据。 */
export const useListsStore = defineStore("lists", {
  state: () => ({
    lists: [] as List[],
    loading: false,
    error: "",
  }),
  getters: {
    folders(state): List[] {
      return state.lists.filter((l) => l.kind === "folder");
    },
    taskLists(state): List[] {
      return state.lists.filter((l) => l.kind === "list");
    },
    smartLists(state): List[] {
      return state.lists.filter((l) => l.kind === "smart");
    },
    inbox(state): List | undefined {
      return state.lists.find((l) => l.id === "inbox");
    },
    byId(state) {
      return (id: string): List | undefined => state.lists.find((l) => l.id === id);
    },
    /** 文件夹分组：[{folder, lists}]，未分组清单归入 folder=null。 */
    tree(state): Array<{ folder: List | null; lists: List[] }> {
      const groups: Array<{ folder: List | null; lists: List[] }> = [];
      const unfiled = state.lists.filter((l) => l.kind === "list" && !l.folderId);
      if (unfiled.length > 0) groups.push({ folder: null, lists: unfiled });
      for (const folder of state.lists.filter((l) => l.kind === "folder")) {
        const children = state.lists.filter((l) => l.kind === "list" && l.folderId === folder.id);
        groups.push({ folder, lists: children });
      }
      return groups;
    },
    totalCount(state): number {
      return state.lists.filter((l) => l.kind === "list").reduce((sum, l) => sum + (l.count ?? 0), 0);
    },
  },
  actions: {
    async load() {
      this.loading = true;
      try {
        this.lists = await platform.lists.all(true);
        this.error = "";
      } catch (err) {
        this.error = String(err);
      } finally {
        this.loading = false;
      }
    },
    async create(input: ListInput): Promise<List> {
      const created = await platform.lists.create(input);
      await this.load();
      return created;
    },
    async update(input: ListInput): Promise<List> {
      const updated = await platform.lists.update(input);
      await this.load();
      return updated;
    },
    async remove(id: string) {
      await platform.lists.remove(id);
      await this.load();
    },
    // 清空清单内的任务（进回收站），清单保留
    async clearTasks(id: string) {
      const count = await platform.lists.clearTasks(id);
      await this.load();
      return count;
    },
    // 删除清单连同其中的任务（进回收站），返回删除的任务数
    async removeWithTasks(id: string) {
      const count = await platform.lists.removeWithTasks(id);
      await this.load();
      return count;
    },
    async reorder(ids: string[]) {
      await platform.lists.reorder(ids);
      await this.load();
    },
    async setViewMode(id: string, viewMode: string, sortBy?: string, groupBy?: string) {
      await platform.lists.update(listInput({ id, viewMode, sortBy, groupBy }));
      await this.load();
    },
  },
});