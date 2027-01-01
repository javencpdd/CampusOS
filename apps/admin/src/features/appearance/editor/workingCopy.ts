import { computed, ref, shallowRef, watch } from "vue";
import { problems, type Pack } from "@campusos/theme-schema";
import { useClient } from "../../../shared/api";
import { commandForForm, useMutation } from "../../../shared/resources";
import { blocker, explain, type Site, type Draft, type Source } from "../model/directory";
import { undoable } from "./history";

export function workingCopy(site: Site, initial: Source, state: Draft) {
  const history = undoable(initial.pack);
  const { value } = history;
  const { themeId, baseRevision } = initial;
  const api = useClient();
  const draft = shallowRef(state);
  const attached = ref(!!initial.draftRevision);
  const saved = shallowRef(value.value);
  const status = ref("");
  const { run, pending, problem } = useMutation(explain);
  const command = commandForForm();
  const replace = ref(false);

  const existing = computed(() => draft.value.entries[0]);
  const linked = computed(() => attached.value && existing.value?.pack.id === value.value.id);
  const source = computed<Source>(() => ({
    pack: value.value, themeId, baseRevision,
    ...(linked.value && { draftRevision: draft.value.revision }),
  }));
  const dirty = computed(() => value.value !== saved.value);
  const issues = computed(() => problems(value.value));
  const stale = computed(() => blocker(site, source.value, false));
  const blocked = computed(() => blocker(site, source.value));
  const valid = shallowRef<Pack>(initial.pack);
  watch(value, next => {
    problem.value = status.value = "";
    if (!issues.value.length) valid.value = next;
  });
  function save(confirmed = false) {
    if (issues.value.length || stale.value || pending.value) return;
    if (!confirmed && existing.value && !linked.value) {
      replace.value = true;
      return;
    }
    const edit = { pack: value.value, themeId, baseRevision };
    const input = { ...edit, expectedRevision: draft.value.revision };
    let revision = 0;
    void run(async signal => {
      const result = await api.appearanceSaveDraft({ ...input, commandId: command(input) }, { signal });
      revision = result.revision;
    }, () => {
      draft.value = { revision, entries: [edit] };
      attached.value = true;
      saved.value = edit.pack;
      history.mark();
      status.value = "草稿已保存，版本 " + revision + "。";
      replace.value = false;
    });
  }
  return { ...history, stale, blocked, issues, existing, linked, source, valid, dirty, status, pending, problem, replace, save };
}
