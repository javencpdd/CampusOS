import { inject, provide, reactive, type InjectionKey } from "vue";
import type { Post } from "../api";
import { commandId } from "@campusos/http-client";

export type Draft = Omit<Post, "commandId"> & { tags: string[]; attempted?: Post };

function blank(): Draft {
  return { title: "", boardId: "", body: "", visibility: "members", tags: [], attempted: undefined };
}

export function createDraft() {
  const data = reactive<Draft>(blank());
  let owner = "";

  function clear() {
    Object.assign(data, blank());
  }
  function select(account: string) {
    if (!account || account !== owner) clear();
    owner = account;
  }
  function prepare() {
    const tags = data.tags.map(t => t.trim()).filter(Boolean);
    const values = { tags, title: data.title.trim(), body: data.body.trim(), boardId: data.boardId, visibility: data.visibility };
    const prior = data.attempted;
    if (prior && prior.body === values.body && prior.title === values.title &&
        prior.boardId === values.boardId && prior.visibility === values.visibility &&
        JSON.stringify(prior.tags) === JSON.stringify(tags)) return { ...prior };
    const post = { ...values, commandId: commandId() };
    data.attempted = post;
    return post;
  }
  return { data, clear, select, prepare };
}

const key: InjectionKey<ReturnType<typeof createDraft>> = Symbol("thread-draft");

// One volatile draft per mounted application. No content in storage, URLs
// or broadcasts. A temporary visibility check does not change the owner.
export function provideDraft() {
  const draft = createDraft();
  provide(key, draft);
  return draft.select;
}

export function useDraft() {
  const draft = inject(key);
  if (!draft) throw new Error("Missing thread draft");
  return draft;
}
