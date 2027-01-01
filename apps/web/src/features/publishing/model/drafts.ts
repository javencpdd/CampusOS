import { inject, provide, reactive, type InjectionKey } from "vue";
import { commandFor } from "@campusos/http-client";
import { blank, type Manuscript } from "./manuscript";

function create(initial: Manuscript) {
  return { data: reactive(initial), command: commandFor(), attempted: false };
}
type Draft = ReturnType<typeof create>;

// Keep one new article and at most one authorized edit in this tab.
export function articleDrafts() {
  let owner = "";
  let compose: Draft | undefined;
  let edit: { id: string; draft: Draft } | undefined;

  function select(account: string) {
    if (!account || account !== owner) { compose = edit = undefined; }
    owner = account;
  }
  function open(id: string, initial = blank()) {
    if (!id) return compose ??= create(initial);
    if (edit?.id !== id || edit.draft.data.revision !== initial.revision) edit = { id, draft: create(initial) };
    return edit.draft;
  }
  function forget(id: string) {
    if (!id) compose = undefined;
    else if (edit?.id === id) edit = undefined;
  }
  return { select, open, forget };
}

const key: InjectionKey<ReturnType<typeof articleDrafts>> = Symbol("article-drafts");
export function provideArticles() {
  const drafts = articleDrafts();
  provide(key, drafts);
  return drafts.select;
}
export function useArticles() {
  const drafts = inject(key);
  if (!drafts) throw new Error("Missing article drafts");
  return drafts;
}
