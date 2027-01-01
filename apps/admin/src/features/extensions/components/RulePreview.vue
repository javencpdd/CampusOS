<script setup lang="ts">
import { computed, reactive } from "vue";
import { terms, type Package } from "../model/directory";
import { ages, counts, coverage, selectRule, states, type Conditions } from "../model/preview";

const props = defineProps<{ pkg: Package; previous?: Package }>();
const input = reactive<Conditions>({ state: "pending", countBand: "one", ageBand: "over-24h" });
const report = computed(() => coverage(props.pkg.rules, props.previous?.rules));
function result(pkg: Package) {
  const match = selectRule(pkg.rules, input);
  return match ? "第 " + match.rule + " 条 · " + terms[match.hint] : "没有匹配的提示";
}
function reveal(event: Event) {
  const panel = event.currentTarget as HTMLDetailsElement;
  if (panel.open) panel.scrollIntoView({ block: "nearest" });
}
function showChange() {
  const rows = report.value.changed;
  const index = rows.findIndex(row => row.state === input.state && row.countBand === input.countBand && row.ageBand === input.ageBand);
  if (rows.length) Object.assign(input, rows[(index + 1) % rows.length]);
}
</script>

<template>
  <div v-if="pkg.trusted && (!previous || previous.trusted)" class="rehearsal">
    <p v-if="report.shadowed.length" class="warning">
      第 {{ report.shadowed.join("、") }} 条始终被前面的规则覆盖。请核对规则顺序。
    </p>
    <details @toggle="reveal">
      <summary>
        <strong>{{ previous ? '对比两版提示' : '试算规则' }}</strong>
        <span v-if="previous">{{ report.cases }} 组条件中有 {{ report.changed.length }} 组提示变化</span>
        <span v-else>{{ report.cases }} 组条件中有 {{ report.withHint }} 组会提示</span>
      </summary>
      <div class="sample">
        <p>仅用示例条件试算，不读取真实举报。组合数不代表实际案件数。</p>
        <div class="fields">
          <label>案件状态
            <select v-model="input.state">
              <option v-for="item in states" :key="item" :value="item">{{ terms[item] }}</option>
            </select>
          </label>
          <label>举报次数
            <select v-model="input.countBand">
              <option v-for="item in counts" :key="item" :value="item">{{ terms[item] }}</option>
            </select>
          </label>
          <label class="age">建案时长
            <select v-model="input.ageBand">
              <option v-for="item in ages" :key="item" :value="item">{{ terms[item] }}</option>
            </select>
          </label>
        </div>
        <output aria-label="试算提示" aria-live="polite" aria-atomic="true">
          <span v-if="previous">当前 {{ previous.version }} · {{ result(previous) }}</span>
          <strong><template v-if="previous">目标 {{ pkg.version }} · </template>{{ result(pkg) }}</strong>
        </output>
        <button v-if="previous && report.changed.length" type="button" @click="showChange">查看有变化的条件</button>
      </div>
    </details>
  </div>
</template>

<style scoped>
.rehearsal { margin-top: .8rem; font-size: .9rem; overflow-wrap: anywhere; container-type: inline-size }
details { border-top: 1px solid var(--border); padding-top: .65rem }
summary { padding-block: .35rem; cursor: pointer }
summary span { color: var(--muted); font-size: .82rem; margin-left: .5rem }
summary strong { color: var(--brand) }
.sample { display: grid; gap: .75rem; grid-template-columns: minmax(0, 1fr); padding: .5rem 0 .25rem }
.sample p, output span { margin: 0; color: var(--muted); line-height: 1.6 }
.fields { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: .7rem }
.fields label, select { min-width: 0; width: 100% }
.age { grid-column: 1 / -1 }
output { display: grid; gap: .35rem; padding: .85rem; border-radius: var(--control-radius); background: var(--pale) }
@container (max-width: 21rem) { .fields { grid-template-columns: minmax(0, 1fr) } summary span { display: block; margin: .25rem 0 0 } }
</style>
