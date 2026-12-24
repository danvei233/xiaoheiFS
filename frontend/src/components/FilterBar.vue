<template>
  <t-card class="card">
    <div v-if="tabOptions.length" class="status-tabs">
      <ChoiceBar :options="tabOptions" v-model="tabValue" @change="onTabChange" />
    </div>
    <div class="filter-bar">
      <SearchField v-model="local.keyword" placeholder="关键词搜索" style="width: 220px" @search="emitSearch" />
      <t-select v-model="local.status" @change="liveStatus && emitSearch()" placeholder="状态" style="width: 160px" clearable>
        <t-option :label="String(item.label)" v-for="item in statusOptions" :key="item.value" :value="item.value">
          {{ item.label }}
        </t-option>
      </t-select>
      <CalendarField kind="range" v-if="showRange" v-model="local.range" />
      <t-popup trigger="click" placement="bottom-left">
        <template #content>
          <slot name="advanced">
            <div class="subtle">无高级筛选项</div>
          </slot>
        </template>
        <t-button theme="default" variant="outline">高级筛选</t-button>
      </t-popup>
      <t-button theme="default" variant="outline" @click="emitReset">重置</t-button>
      <t-button theme="default" variant="outline" @click="$emit('refresh')">刷新</t-button>
      <t-button theme="default" variant="outline" v-if="showExport" @click="$emit('export')">导出 CSV</t-button>
      <slot name="actions" />
    </div>
  </t-card>
</template>

<script setup>
import { computed, reactive, ref, watch } from "vue";

const props = defineProps({
  filters: { type: Object, required: true },
  statusOptions: { type: Array, default: () => [] },
  statusTabs: { type: Array, default: () => [] },
  liveStatus: { type: Boolean, default: false },
  showRange: { type: Boolean, default: true },
  showExport: { type: Boolean, default: true }
});

const emit = defineEmits(["update:filters", "search", "refresh", "reset", "export"]);

const local = reactive({
  keyword: props.filters.keyword || "",
  status: props.filters.status || undefined,
  range: props.filters.range || []
});

const tabOptions = computed(() => {
  if (!props.statusTabs.length) return [];
  return [
    { label: "全部", value: "all" },
    ...props.statusTabs.map((item) => ({ label: item.label, value: item.value }))
  ];
});

const tabValue = ref(local.status ?? "all");

watch(
  () => props.filters,
  (next) => {
    local.keyword = next.keyword || "";
    local.status = next.status || undefined;
    local.range = next.range || [];
    tabValue.value = next.status || "all";
  },
  { deep: true }
);

const emitSearch = () => {
  emit("update:filters", { ...props.filters, ...local });
  emit("search", { ...local });
};

const emitReset = () => {
  local.keyword = "";
  local.status = undefined;
  local.range = [];
  tabValue.value = "all";
  emit("update:filters", { keyword: "", status: undefined, range: [] });
  emit("reset");
};

const onTabChange = (val) => {
  if (val === "all") {
    local.status = undefined;
  } else {
    local.status = val;
  }
  emitSearch();
};
</script>
