<template>
  <div class="page">
    <div class="page-header">
      <div>
        <div class="page-title">系统镜像<InfoHint label="页面说明" text="镜像库维护与同步" /></div>
      </div>
      <div class="page-header-actions">
        <t-space>
          <t-button theme="danger" variant="outline"  :disabled="!selectedKeys.length" @click="bulkRemove">批量删除</t-button>
          <t-button theme="default" variant="outline" @click="openSync">同步镜像</t-button>
          <t-button theme="default" variant="outline" @click="openLineConfig">线路镜像配置</t-button>
          <t-button theme="primary" variant="base"  @click="openCreate">新增镜像</t-button>
        </t-space>
      </div>
    </div>
    <div class="subtle" style="margin-bottom: 12px">
      先预览线路镜像差异，再勾选需要应用的变更。
    </div>

    <FilterBar
      :filters="filters"
      @update:filters="value => Object.assign(filters, value)"
      :show-range="false"
      :status-options="statusOptions"
      @search="pagination.current = 1; fetchData()"
      @refresh="fetchData"
      @reset="pagination.current = 1; fetchData()"
      :show-export="false"
    />
    <ProTable
      :columns="columns"
      :data-source="dataSource"
      :loading="loading"
      :pagination="pagination"
      :row-selection="rowSelection"
      @change="pager => Object.assign(pagination, pager)"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'type'">
          <StatusLabel :color="typeTagColor(record.type)">
            <WindowsOutlined v-if="isWindowsType(record.type)" />
            <CodeOutlined v-else-if="isLinuxType(record.type)" />
            <span style="margin-left: 6px">{{ formatImageType(record.type) }}</span>
          </StatusLabel>
        </template>
        <template v-else-if="column.key === 'enabled'">
          <StatusLabel :color="record.enabled ? 'green' : 'red'">{{ record.enabled ? '启用' : '停用' }}</StatusLabel>
        </template>
        <template v-else-if="column.key === 'action'">
          <t-space>
            <t-button theme="default" variant="outline" size="small" @click="openEdit(record)">编辑</t-button>
            <t-button theme="danger" variant="outline" size="small"  @click="remove(record)">删除</t-button>
          </t-space>
        </template>
      </template>
    </ProTable>

    <t-dialog v-model:visible="formOpen" header="系统镜像" @confirm="submit">
      <t-form :data="form" reset-type="initial" label-align="top">
        <t-form-item name="image_id" label="镜像 ID">
          <t-input-number v-model="form.image_id" :min="1" :decimal-places="0" style="width: 100%" />
        </t-form-item>
        <t-form-item name="name" label="名称"><t-input v-model="form.name" /></t-form-item>
        <t-form-item name="type" label="类型">
          <t-select v-model="form.type" :options="imageTypeOptions" placeholder="请选择镜像类型" />
        </t-form-item>
        <t-form-item name="enabled" label="启用"><t-switch v-model="form.enabled" /></t-form-item>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="configOpen" header="线路镜像配置" @confirm="submitLineConfig">
      <t-form :data="{ configLineId, configImageIds }" reset-type="initial" label-align="top">
        <t-form-item label="线路">
          <t-select v-model="configLineId" placeholder="选择线路">
            <t-option :label="String(`${line.name} (${lineImageCountByLineId(line.id)})`)" v-for="line in lines" :key="line.id" :value="line.id">
              {{ `${line.name} (${lineImageCountByLineId(line.id)})` }}
            </t-option>
          </t-select>
        </t-form-item>
        <t-form-item label="启用镜像">
          <t-select
            v-model="configImageIds"
            multiple
            placeholder="选择启用的镜像"
            :options="imageOptions"
          />
        </t-form-item>
      </t-form>
    </t-dialog>

    <CatalogSync ref="review" @completed="reloadCatalog" />
    <t-dialog v-model:visible="syncOpen" header="同步镜像" :confirm-btn="{ loading: syncing }" @confirm="submitSync">
      <t-form :data="{ syncLineId }" reset-type="initial" label-align="top">
        <t-form-item label="线路">
          <t-select v-model="syncLineId" placeholder="选择线路">
            <t-option :label="String(`${line.name} (${lineImageCountByLineId(line.id)})`)" v-for="line in lines" :key="line.id" :value="line.id">
              {{ `${line.name} (${lineImageCountByLineId(line.id)})` }}
            </t-option>
          </t-select>
        </t-form-item>
        <div class="subtle">先预览线路镜像差异，再勾选需要应用的变更。</div>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup>
import CatalogSync from './CatalogSync.vue';
import InfoHint from '@/components/InfoHint.vue';
import { matchesRecord } from "@/components/admin/filters";
import { computed, reactive, ref, watch } from "vue";
import FilterBar from "@/components/FilterBar.vue";
import ProTable from "@/components/ProTable.vue";
import { CodeIcon as CodeOutlined, LogoWindowsIcon as WindowsOutlined } from "tdesign-icons-vue-next";
import {
  listSystemImages,
  createSystemImage,
  updateSystemImage,
  deleteSystemImage,
  bulkDeleteSystemImages,
  setLineSystemImages,
  listLines
} from "@/services/admin";
import { message, Modal } from "@/ui/feedback";

const filters = reactive({ keyword: "", status: undefined, range: [] });
const statusOptions = [
  { label: "enabled", value: "enabled" },
  { label: "disabled", value: "disabled" }
];

const loading = ref(false);
const dataSource = ref([]);
const pagination = reactive({ current: 1, pageSize: 20, total: 0, showSizeChanger: true });
const lines = ref([]);
const selectedKeys = ref([]);
const syncLineId = ref(null);
const syncOpen = ref(false);
const rowSelection = computed(() => ({
  selectedRowKeys: selectedKeys.value,
  onChange: (keys) => {
    selectedKeys.value = keys;
  }
}));

const formOpen = ref(false);
const form = reactive({ id: null, image_id: null, name: "", type: "linux", enabled: true });
const configOpen = ref(false);
const configLineId = ref(null);
const configImageIds = ref([]);
const allImages = ref([]);
const lineImageCountMap = ref({});
const imageTypeOptions = [
  { label: "Linux", value: "linux" },
  { label: "Windows", value: "windows" }
];

const imageOptions = computed(() =>
  allImages.value.map((img) => ({
    label: `${img.name} (${img.type || "-"})`,
    value: img.id
  }))
);

const columns = [
  { title: "ID", dataIndex: "id", key: "id" },
  { title: "镜像 ID", dataIndex: "image_id", key: "image_id" },
  { title: "名称", dataIndex: "name", key: "name" },
  { title: "类型", dataIndex: "type", key: "type" },
  { title: "启用", dataIndex: "enabled", key: "enabled" },
  { title: "操作", key: "action" }
];

const normalize = (row) => ({
  id: row.id ?? row.ID,
  image_id: row.image_id ?? row.ImageID,
  name: row.name ?? row.Name,
  type: row.type ?? row.Type,
  enabled: row.enabled ?? row.Enabled
});

const isWindowsType = (value) => String(value || "").toLowerCase().includes("win");
const isLinuxType = (value) => String(value || "").toLowerCase().includes("linux");
const formatImageType = (value) => (value ? String(value) : "-");
const typeTagColor = (value) => {
  if (isWindowsType(value)) return "blue";
  if (isLinuxType(value)) return "green";
  return "default";
};

const lineImageCountByLineId = (lineId) => {
  const id = Number(lineId);
  if (!Number.isFinite(id) || id <= 0) return 0;
  return Number(lineImageCountMap.value[id] || 0);
};

const fetchData = async () => {
  loading.value = true;
  try {
    const res = await listSystemImages();
    const payload = res.data || {};
    dataSource.value = (payload.items || []).map(normalize).filter(item =>
      matchesRecord(filters, [item.id, item.image_id, item.name, item.type])
    );
    if (filters.status) {
      dataSource.value = dataSource.value.filter((item) => (filters.status === "enabled" ? item.enabled : !item.enabled));
    }
    pagination.total = dataSource.value.length;
  } finally {
    loading.value = false;
  }
};

const openSync = () => {
  syncOpen.value = true;
};

const syncing = ref(false);
const submitSync = async () => {
  if (syncing.value) return;
  if (!syncLineId.value) {
    message.error("请先选择线路再同步镜像");
    return;
  }
  const cloudLineId = getCloudLineId(syncLineId.value);
  if (!cloudLineId) {
    message.error("无法解析线路 ID");
    return;
  }
  const line=lines.value.find(v=>Number(v.id)===Number(syncLineId.value));
  if (!line?.goods_type_id) return message.error("请先绑定商品类型");
  syncOpen.value=false;
  review.value?.open(Number(line.goods_type_id),line.name,Number(cloudLineId));
};
const review=ref();
const reloadCatalog=()=>Promise.all([fetchData(),loadLineImageCounts()]);

const openCreate = () => {
  Object.assign(form, { id: null, image_id: null, name: "", type: "linux", enabled: true });
  formOpen.value = true;
};

const openEdit = (record) => {
  Object.assign(form, {
    id: record.id ?? null,
    image_id: Number(record.image_id ?? 0) || null,
    name: record.name ?? "",
    type: String(record.type || "").toLowerCase() || "linux",
    enabled: !!record.enabled
  });
  formOpen.value = true;
};

const submit = async () => {
  const imageID = Number(form.image_id || 0);
  if (!Number.isInteger(imageID) || imageID <= 0) {
    message.error("镜像 ID 必须是正整数");
    return;
  }
  const imageType = String(form.type || "").trim().toLowerCase();
  if (!["linux", "windows"].includes(imageType)) {
    message.error("请选择镜像类型");
    return;
  }
  const payload = {
    id: form.id,
    image_id: imageID,
    name: String(form.name || "").trim(),
    type: imageType,
    enabled: !!form.enabled
  };
  if (form.id) {
    await updateSystemImage(form.id, payload);
  } else {
    await createSystemImage(payload);
  }
  message.success("已保存镜像");
  formOpen.value = false;
  fetchData();
};

const remove = (record) => {
  Modal.confirm({
    title: "确认删除该镜像?",
    onOk: async () => {
      await deleteSystemImage(record.id);
      message.success("已删除");
      fetchData();
    }
  });
};

const bulkRemove = () => {
  Modal.confirm({
    title: `确认删除所选 ${selectedKeys.value.length} 个镜像?`,
    onOk: async () => {
      await bulkDeleteSystemImages(selectedKeys.value);
      selectedKeys.value = [];
      message.success("已批量删除");
      fetchData();
    }
  });
};

const openLineConfig = async () => {
  configOpen.value = true;
  if (syncLineId.value) configLineId.value = syncLineId.value;
  await loadAllImages();
  if (configLineId.value) {
    await loadLineImages(configLineId.value);
  }
};

const loadAllImages = async () => {
  const res = await listSystemImages();
  const payload = res.data || {};
  allImages.value = (payload.items || []).map((row) => ({
    id: row.id ?? row.ID,
    name: row.name ?? row.Name,
    type: row.type ?? row.Type
  }));
};

const loadLineImages = async (lineId) => {
  const cloudLineId = getCloudLineId(lineId);
  if (!cloudLineId) {
    configImageIds.value = [];
    return;
  }
  const res = await listSystemImages({ line_id: cloudLineId });
  const payload = res.data || {};
  configImageIds.value = (payload.items || []).map((row) => row.id ?? row.ID);
};

const loadLineImageCounts = async () => {
  const map = {};
  const tasks = (lines.value || []).map(async (line) => {
    const localLineId = Number(line?.id || 0);
    if (!Number.isFinite(localLineId) || localLineId <= 0) return;
    const cloudLineId = getCloudLineId(localLineId);
    if (!cloudLineId) {
      map[localLineId] = 0;
      return;
    }
    const res = await listSystemImages({ line_id: cloudLineId });
    map[localLineId] = Array.isArray(res.data?.items) ? res.data.items.length : 0;
  });
  await Promise.all(tasks);
  lineImageCountMap.value = map;
};

const submitLineConfig = async () => {
  if (!configLineId.value) {
    message.error("请选择线路");
    return;
  }
  await setLineSystemImages(configLineId.value, { image_ids: configImageIds.value });
  message.success("已保存线路镜像配置");
  await loadLineImageCounts();
  configOpen.value = false;
};

watch(
  () => configLineId.value,
  async (val) => {
    if (!val) {
      configImageIds.value = [];
      return;
    }
    await loadLineImages(val);
  }
);

const loadLines = async () => {
  const res = await listLines();
  lines.value = (res.data?.items || []).map((row) => ({
    id: row.id ?? row.ID,
    name: row.name ?? row.Name ?? row.line_name ?? row.LineName,
    goods_type_id: row.goods_type_id ?? row.GoodsTypeID,
    line_id: row.line_id ?? row.LineID
  }));
  await loadLineImageCounts();
};

const getCloudLineId = (lineId) => {
  const match = lines.value.find((line) => Number(line.id) === Number(lineId));
  return match?.line_id ?? null;
};

const init = async () => {
  await loadLines();
  await fetchData();
};

init();
</script>
