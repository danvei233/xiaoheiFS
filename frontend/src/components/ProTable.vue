<script setup>
import { computed, ref } from 'vue';
import { SettingIcon } from 'tdesign-icons-vue-next';
import { useBreakpoints } from '@/ui/feedback';
const props = defineProps({
  columns: Array,
  dataSource: Array,
  loading: Boolean,
  pagination: [Object, Boolean],
  cards: Boolean,
  rowKey: { type: [String, Function], default: 'id' },
  selectable: Boolean,
  rowSelection: Object,
});
const emit = defineEmits(['change', 'selectionChange']);
const screens = useBreakpoints(),
  mobile = computed(() => !screens.value.md),
  selected = ref([]),
  hidden = ref([]);
const key = (c) => c.key || c.dataIndex;
const visible = computed(() => props.columns.filter((c) => !hidden.value.includes(key(c))));
const width = computed(() =>
  visible.value.reduce((sum, column) => sum + (Number(column.width) || 120), selection.value ? 48 : 0),
);
const selection = computed(
  () =>
    props.rowSelection ||
    (props.selectable && !mobile.value
      ? {
          selectedRowKeys: selected.value,
          onChange(keys, rows) {
            selected.value = keys;
            emit('selectionChange', { keys, rows });
          },
        }
      : null),
);
function toggle(col, on) {
  if (on) hidden.value = hidden.value.filter((k) => k !== key(col));
  else if (visible.value.length > 1) hidden.value.push(key(col));
}
</script>
<template>
  <t-card class="records-panel" :bordered="false">
    <slot name="before" />
    <div class="table-toolbar">
      <slot name="summary"><span class="subtle">共 {{ pagination?.total ?? dataSource.length }} 条</span></slot>
      <t-space align="center">
        <slot name="toolbar" />
        <t-popup v-if="!(mobile || cards) || !$slots.mobile" trigger="click" placement="bottom-right">
          <t-button variant="outline" theme="default"
            ><template #icon><SettingIcon /></template>列设置</t-button
          >
          <template #content
            ><div class="column-chooser">
              <t-checkbox
                v-for="col in columns"
                :key="key(col)"
                :checked="!hidden.includes(key(col))"
                @change="(v) => toggle(col, v)"
                >{{ col.title }}</t-checkbox
              >
            </div></template
          >
        </t-popup>
      </t-space>
    </div>
    <template v-if="(mobile || cards) && $slots.mobile">
      <t-loading :loading="loading"><slot name="mobile" /></t-loading
      ><t-empty v-if="!loading && !dataSource.length" description="暂无记录" />
      <t-pagination
        v-if="pagination?.total > pagination?.pageSize"
        theme="simple"
        :total="pagination.total"
        :current="pagination.current"
        :page-size="pagination.pageSize"
        :show-page-size="false"
        @change="(p) => emit('change', p)"
      />
    </template>
    <RecordTable
      v-else
      :scroll="{ x: width }"
      :data-source="dataSource"
      :columns="visible"
      :loading="loading"
      :row-selection="selection"
      :pagination="pagination"
      :row-key="rowKey"
      @change="(p) => emit('change', p)"
    >
      <template #bodyCell="cell"><slot name="bodyCell" v-bind="cell" /></template>
    </RecordTable>
  </t-card>
</template>

<style scoped>
.table-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  padding: 0;
  margin-bottom: 16px;
}
.table-toolbar :deep(.t-space) {
  max-width: 100%;
  flex-wrap: wrap;
}
.column-chooser {
  display: grid;
  min-width: 112px;
  gap: 7px;
  padding: 8px;
  max-height: 65vh;
  overflow: auto;
}
</style>
