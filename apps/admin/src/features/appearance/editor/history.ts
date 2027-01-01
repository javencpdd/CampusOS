import { computed, shallowRef } from "vue";
import type { Pack } from "@campusos/theme-schema";

// Snapshots share immutable fields, especially base64 strings. Keep at most
// 40 steps and combine typing in the same field into one undo operation.
export function undoable(initial: Pack) {
  const value = shallowRef(initial);
  const past = shallowRef<Pack[]>([]);
  const future = shallowRef<Pack[]>([]);
  let last = "";
  let time = 0;
  function patch(changes: Partial<Pack>, group = "") {
    const now = Date.now();
    if (!group || last !== group || now - time > 700) past.value = [...past.value.slice(-39), value.value];
    future.value = [];
    value.value = { ...value.value, ...changes };
    last = group;
    time = now;
  }
  function undo() {
    if (!past.value.length) return;
    future.value = [value.value, ...future.value];
    value.value = past.value[past.value.length - 1];
    past.value = past.value.slice(0,-1);
    last = "";
  }
  function redo() {
    if (!future.value.length) return;
    past.value = [...past.value,value.value];
    value.value = future.value[0];
    future.value = future.value.slice(1);
    last = "";
  }
  function mark() { last = ""; }
  return { value, patch, undo, redo, mark, canUndo: computed(() => !!past.value.length), canRedo: computed(() => !!future.value.length) };
}
