import { defineStore } from "pinia";
import { platform } from "../platform";
import type { Tag, TagInput } from "../types";

/** 标签数据。 */
export const useTagsStore = defineStore("tags", {
  state: () => ({
    tags: [] as Tag[],
    loading: false,
    error: "",
  }),
  getters: {
    byId(state) {
      return (id: string): Tag | undefined => state.tags.find((t) => t.id === id);
    },
  },
  actions: {
    async load() {
      this.loading = true;
      try {
        this.tags = await platform.tags.all();
        this.error = "";
      } catch (err) {
        this.error = String(err);
      } finally {
        this.loading = false;
      }
    },
    async create(input: TagInput): Promise<Tag> {
      const created = await platform.tags.create(input);
      await this.load();
      return created;
    },
    async update(input: TagInput): Promise<Tag> {
      const updated = await platform.tags.update(input);
      await this.load();
      return updated;
    },
    async remove(id: string) {
      await platform.tags.remove(id);
      await this.load();
    },
  },
});