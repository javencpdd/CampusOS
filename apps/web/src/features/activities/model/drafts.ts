import { inject, provide, reactive, type InjectionKey } from "vue";
import { commandFor } from "@campusos/http-client";

export type CommonFields = { title: string; body: string; boardId: string; location: string };
type Form<T> = { fields: T & CommonFields; command: ReturnType<typeof commandFor>; attempted: boolean };

export function createActivities() {
  let owner = "";
  const forms = new Map<symbol, Form<object>>();
  function select(id: string) {
    if (!id || id !== owner) forms.clear();
    owner = id;
  }
  function open<T extends object>(token: symbol, initial: T) {
    if (!forms.has(token)) {
      const blank: CommonFields = { title: "", body: "", boardId: "", location: "" };
      forms.set(token, { fields: reactive({ ...blank, ...initial }), command: commandFor(), attempted: false });
    }
    const draft = forms.get(token) as Form<T>;
    return { draft, forget: () => forms.delete(token) };
  }
  return { select, open };
}

const scope: InjectionKey<ReturnType<typeof createActivities>> = Symbol("activity-drafts");
export function provideActivities() {
  const storage = createActivities();
  provide(scope, storage);
  return storage.select;
}
export function useForm<T extends object>(token: symbol, initial: T) {
  const storage = inject(scope);
  if (!storage) throw new Error("Missing activity drafts");
  return storage.open(token, initial);
}
