<script setup lang="ts">
import { computed, ref, watch } from "vue";
const props = defineProps<{ value?: string }>();
const emit = defineEmits<{ (event: "change", value: string): void }>();
const rows = ref<{ area: string; nodes: string }[]>([]);
const encoded = computed(() =>
  rows.value
    .map(({ area, nodes }) => area.trim() + "=" + nodes.trim())
    .join(";"),
);
watch(
  () => props.value,
  (text) => {
    if ((text || "") === encoded.value) return;
    rows.value = text
      ? text.split(";").map((entry) => {
          const pos = entry.indexOf("=");
          return {
            area: pos < 0 ? entry : entry.slice(0, pos),
            nodes: pos < 0 ? "" : entry.slice(pos + 1),
          };
        })
      : [];
  },
  { immediate: true },
);
function update() {
  emit("change", encoded.value);
}
function remove(index: number) {
  rows.value.splice(index, 1);
  update();
}
const invalid = computed(() => {
  const seen = new Set<string>();
  return rows.value.some((row) => {
    const area = row.area.trim(),
      nodes = row.nodes.split(",").map((n) => n.trim());
    if (!/^[1-9]\d*$/.test(area) || seen.has(area)) return true;
    seen.add(area);
    return (
      nodes.some((n) => !/^[1-9]\d*$/.test(n)) ||
      new Set(nodes).size !== nodes.length
    );
  });
});
</script>
<template>
  <div class="node-filter">
    <div v-if="!rows.length" class="hint">自动匹配各线路的可用镜像</div>
    <div v-for="(row, i) in rows" :key="i" class="node-row">
      <t-input
        v-model="row.area"
        aria-label="上游区域编号"
        placeholder="区域，如 4"
        @change="update"
      />
      <t-input
        v-model="row.nodes"
        aria-label="上游节点编号"
        placeholder="节点，如 7,9"
        @change="update"
      />
      <t-button variant="text" theme="danger" type="button" @click="remove(i)"
        >移除</t-button
      >
    </div>
    <div v-if="invalid" role="alert">
      编号须为正整数。每个区域只填一次，同一区域的节点用英文逗号分隔，不能重复。
    </div>
    <t-button
      type="button"
      size="small"
      theme="primary"
      variant="outline"
      @click="rows.push({ area: '', nodes: '' })"
      >添加区域筛选</t-button
    >
  </div>
</template>
<style scoped>
.node-filter {
  width: 100%;
  min-width: 0;
  display: grid;
  gap: 8px;
  justify-items: start;
}
.node-row {
  display: grid;
  width: 100%;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.5fr) auto;
  gap: 6px;
}
.hint {
  color: var(--td-text-color-secondary);
}
[role="alert"] {
  color: var(--td-error-color);
}
@media (max-width: 480px) {
  .node-row {
    grid-template-columns: minmax(0, 1fr) auto;
  }
  .node-row > :first-child {
    grid-column: 1/-1;
  }
}
</style>
