<template>
  <t-card class="card">
    <div v-if="!cardView || $slots.toolbar" class="table-toolbar flex space-between">
      <div class="subtle">共 {{ pagination.total }} 条</div>
      <div class="flex gap-8">
        <ActionMenu>
          <t-button theme="default" variant="outline">列设置</t-button>
          <template #content>
            <div>
              <t-button variant="text" theme="default" v-for="col in columns" :key="col.key" @click="toggleColumn(col.key)">
                <t-checkbox :checked="visibleKeys.includes(col.key)">{{ col.title }}</t-checkbox>
              </t-button>
            </div>
          </template>
        </ActionMenu>
        <slot name="toolbar" />
      </div>
    </div>
    <template v-if="cardView">
      <slot name="mobile" />
    </template>
    <RecordTable
      v-else
      :columns="visibleColumns"
      :scroll="{ x: tableWidth }"
      :data-source="dataSource"
      :loading="loading"
      :row-selection="computedRowSelection"
      :pagination="pagination"
      :row-key="rowKey"
      @change="$emit('change', $event)"
    >
      <template #bodyCell="slotProps">
        <slot name="bodyCell" v-bind="slotProps" />
      </template>
    </RecordTable>
  </t-card>
</template>

<script setup>
import { computed, ref, useSlots } from "vue";
import { useBreakpoints } from "@/ui/feedback";

const props = defineProps({
  cards: { type: Boolean, default:false },
  columns: { type: Array, required: true },
  dataSource: { type: Array, default: () => [] },
  loading: { type: Boolean, default: false },
  pagination: { type: Object, required: true },
  rowKey: { type: [String, Function], default: "id" },
  selectable: { type: Boolean, default: false },
  rowSelection: { type: Object, default: null }
});

const emit = defineEmits(["change", "selectionChange"]);

const visibleKeys = ref(props.columns.map((col) => col.key));
const screens = useBreakpoints();

const isMobile = computed(() => !screens.value?.md);

const slots = useSlots();
const cardView = computed(() => !!slots.mobile && (props.cards || isMobile.value));
const visibleColumns = computed(() => props.columns.filter((col) => visibleKeys.value.includes(col.key)));

const tableWidth = computed(() =>
  visibleColumns.value.reduce((total,col) => total + (Number(col.width) || 168),props.selectable || props.rowSelection ? 48 : 0)
);
const computedRowSelection = computed(() => {
  if (props.rowSelection) return props.rowSelection;
  if (!props.selectable) return null;
  return {
    selectedRowKeys: [],
    onChange: (keys, rows) => emit("selectionChange", { keys, rows })
  };
});

const toggleColumn = (key) => {
  if (visibleKeys.value.includes(key)) {
    visibleKeys.value = visibleKeys.value.filter((k) => k !== key);
  } else {
    visibleKeys.value.push(key);
  }
};
</script>

<style scoped>
.table-toolbar,.table-toolbar > .flex { flex-wrap:wrap; gap:8px; min-width:0 }
.table-toolbar > .subtle { white-space:nowrap }
.table-toolbar > .flex { max-width:100% }
.table-toolbar :deep(.t-select),.table-toolbar :deep(.t-input__wrap) {max-width:100%}
@media(max-width:680px){
  .table-toolbar > .flex {width:100%}
  .table-toolbar :deep(.t-space) {flex-wrap:wrap}
}
</style>
