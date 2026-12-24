<script setup>
import { computed, Comment, Fragment, ref, useSlots } from 'vue';
import { useBreakpoints } from './feedback';
import { tablePage } from './contracts';
const props = defineProps({
  columns: Array,
  dataSource: Array,
  loading: Boolean,
  pagination: { type: [Boolean, Object], default: true },
  rowKey: { type: [String, Function], default: 'id' },
  rowSelection: Object,
  scroll: Object,
  tableLayout: { type: String, default: 'auto' },
  size: String,
  bordered: Boolean,
});
const emit = defineEmits(['change']);
const slots = useSlots();
const viewport = useBreakpoints();
const mobile = computed(() => !viewport.value.md);
const localPage = ref(1);
const localSize = ref(10);
const pager = computed(() => {
  const size = props.pagination?.pageSize || localSize.value;
  const lastPage = Math.max(1, Math.ceil(raw.value.length / size));
  return props.pagination === false
    ? false
    : {
        current: Math.min(localPage.value, lastPage),
        pageSize: localSize.value,
        total: raw.value.length,
        ...(props.pagination || {}),
      };
});
function changePage(page) {
  localPage.value = page.current;
  localSize.value = page.pageSize;
  emit('change', page);
}
const sort = ref();
const raw = computed(() => props.dataSource || []);
const rowId = (r, i) => (typeof props.rowKey === 'function' ? props.rowKey(r, i) : (r[props.rowKey] ?? i));
const data = computed(() => {
  const arr = raw.value.slice();
  const col = props.columns?.find((c) => (c.key || c.dataIndex) === sort.value?.sortBy);
  if (col && sort.value) {
    const compare =
      typeof col.sorter === 'function'
        ? col.sorter
        : (a, b) =>
            String(a[col.dataIndex] ?? '').localeCompare(String(b[col.dataIndex] ?? ''), 'zh-CN', { numeric: true });
    arr.sort((a, b) => (sort.value.descending ? -1 : 1) * compare(a, b));
  }
  return tablePage(arr, pager.value);
});
function valid(nodes) {
  return nodes?.some((n) => n.type !== Comment && (n.type !== Fragment || valid(n.children)));
}
function renderCell(column, row, index) {
  // The synthetic key belongs to the table, not the editable row model.
  if (row.__record) row = row.__record;
  const text = row[column.dataIndex || column.key];
  const args = { record: row, text, value: text, column, index };
  const body = slots.bodyCell?.(args);
  if (valid(body)) return body;
  if (column.customRender) return column.customRender(args);
  return text == null || text === '' ? '—' : String(text);
}
const Cell = ({ col, row, i }) => renderCell(col, row, i);
const columns = computed(() => {
  const cols = (props.columns || []).map((c, index) => ({
    colKey: c.key || c.dataIndex || String(index),
    title: c.title,
    width: c.width,
    minWidth: c.width || Math.max(84, String(c.title || '').length * 15 + 36),
    ellipsis: !!c.ellipsis,
    align: c.align,
    fixed: c.fixed,
    sorter: !!c.sorter,
    cell: (_, ctx) => renderCell(c, ctx.row, ctx.rowIndex),
  }));
  if (props.rowSelection) cols.unshift({ colKey: 'row-select', type: 'multiple', width: 44 });
  return cols;
});
const selected = computed(() => props.rowSelection?.selectedRowKeys || []);
function choose(keys) {
  props.rowSelection?.onChange?.(
    keys,
    raw.value.filter((x, i) => keys.includes(rowId(x, i))),
  );
}
function select(row, i, on) {
  const id = rowId(row, i);
  choose(on ? [...selected.value, id] : selected.value.filter((k) => k !== id));
}
const keyField = computed(() =>
  typeof props.rowKey === 'string' && data.value.every((r) => r[props.rowKey] != null) ? props.rowKey : '__cloudId',
);
const dataRows = computed(() =>
  keyField.value !== '__cloudId'
    ? data.value
    : data.value.map((r, i) => ({ ...r, __record: r, __cloudId: rowId(r, i) ?? i })),
);
</script>
<template>
  <div
    class="record-table"
    :style="{ '--xh-table-width': typeof scroll?.x === 'number' ? scroll.x + 'px' : scroll?.x }"
  >
    <t-table
      v-if="!mobile"
      :data="dataRows"
      :columns="columns"
      :row-key="keyField"
      :empty="slots.emptyText"
      :loading="loading"
      :bordered="bordered"
      hover
      :table-layout="tableLayout"
      :class="{ 'table-small': size === 'small' }"
      :max-height="scroll?.y"
      :size="size === 'small' ? 'small' : 'medium'"
      :sort="sort"
      :selected-row-keys="selected"
      @sort-change="(s) => (sort = s)"
      @select-change="choose"
    />
    <t-loading v-else :loading="loading">
      <t-empty v-if="!data.length">
        <template #title><slot name="emptyText">暂无数据</slot></template>
      </t-empty>
      <div class="mobile-record" v-for="(row, i) in data" :key="rowId(row, i)">
        <t-checkbox v-if="rowSelection" :checked="selected.includes(rowId(row, i))" @change="(v) => select(row, i, v)"
          >选择</t-checkbox
        >
        <div v-for="col in props.columns" :key="col.key || col.dataIndex" class="mobile-pair">
          <span>{{ col.title }}</span>
          <div><Cell :col="col" :row="row" :i="i" /></div>
        </div>
      </div>
    </t-loading>
    <t-pagination
      v-if="pager && (pager.total > pager.pageSize || pager.pageSize > 10)"
      :current="pager.current"
      :total="pager.total"
      :page-size="pager.pageSize"
      :show-page-size="!mobile && pager.showSizeChanger !== false"
      :theme="mobile ? 'simple' : 'default'"
      :total-content="!mobile"
      @change="changePage"
    />
  </div>
</template>
<style scoped>
.record-table {
  width: 100%;
  min-width: 0;
}
.record-table :deep(.t-table__content > table) {
  min-width: var(--xh-table-width, 100%);
}
.record-table :deep(.t-table__content) {
  overflow: auto;
}
.record-table :deep(th) {
  white-space: nowrap;
  background: var(--td-bg-color-secondarycontainer);
}
.record-table :deep(td) {
  overflow-wrap: anywhere;
}
.record-table :deep(td .t-button) {
  flex-shrink: 0;
}
.record-table :deep(td .t-space) {
  flex-wrap: wrap;
  row-gap: 4px;
}
.record-table :deep(.t-pagination) {
  padding-top: 16px;
}
.mobile-record {
  padding: 14px 0;
  border-bottom: 1px solid var(--td-component-stroke);
}
.mobile-pair {
  display: grid;
  grid-template-columns: minmax(72px, 28%) minmax(0, 1fr);
  gap: 10px;
  font-size: 14px;
  padding: 6px 0;
  align-items: center;
}
.mobile-pair > span {
  color: var(--td-text-color-secondary);
}
.mobile-pair > div {
  min-width: 0;
  overflow-wrap: anywhere;
}
.mobile-pair :deep(.t-space) {
  flex-wrap: wrap;
}
</style>
