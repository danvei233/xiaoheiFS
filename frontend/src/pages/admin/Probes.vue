<template>
  <div class="probes-page">
    <div class="page-header">
      <div>
        <div class="page-title">探针监控<InfoHint label="刷新状态" :warning="!!refreshError" :text="refreshError ? '探针列表刷新失败，请稍后重试' : '上次刷新 ' + formatDate(lastRefreshAt)" /></div>
      </div>
      <t-space>
        <t-button theme="default" variant="outline" @click="fetchList" :loading="loading">刷新</t-button>
        <t-button theme="primary" variant="base"  @click="openCreate">新增探针</t-button>
      </t-space>
    </div>

    <t-card :bordered="false">
      <t-form :data="probeSettings" reset-type="initial" layout="inline" style="margin-bottom: 12px">
        <t-form-item name="heartbeat_interval_sec" label="心跳间隔(秒)">
          <t-input-number v-model="probeSettings.heartbeat_interval_sec" :min="5" :max="300" />
        </t-form-item>
        <t-form-item name="offline_grace_sec" label="离线宽限(秒)">
          <t-input-number v-model="probeSettings.offline_grace_sec" :min="15" :max="1800" />
        </t-form-item>
        <t-form-item>
          <t-button theme="default" variant="outline" @click="fetchProbeSettings" :loading="settingsLoading">刷新探针设置</t-button>
        </t-form-item>
        <t-form-item>
          <t-button theme="primary" variant="base"  @click="saveProbeSettings" :loading="settingsSaving">保存探针设置</t-button>
        </t-form-item>
      </t-form>

      <t-space style="margin-bottom: 12px">
        <t-input v-model="filters.keyword" clearable placeholder="按名称/AgentID 搜索" style="width: 240px" />
        <t-select v-model="filters.status" style="width: 140px" :options="statusOptions" clearable placeholder="状态" />
        <t-button theme="primary" variant="base"  @click="onSearch">查询</t-button>
      </t-space>
      <RecordTable
        row-key="id"
        :columns="columns"
        :data-source="rows"
        :loading="loading"
        :pagination="pagination"
        @change="onTableChange"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'status'">
            <StatusLabel :color="record.status === 'online' ? 'success' : 'default'">
              {{ record.status === "online" ? "在线" : "离线" }}
            </StatusLabel>
          </template>
          <template v-else-if="column.key === 'tags'">
            <StatusLabel v-for="tag in record.tags || []" :key="tag">{{ tag }}</StatusLabel>
            <span v-if="!(record.tags || []).length" class="subtle">-</span>
          </template>
          <template v-else-if="column.key === 'last_heartbeat_at'">
            {{ formatDate(record.last_heartbeat_at) }}
          </template>
          <template v-else-if="column.key === 'sla'">
            {{ formatSla(record.id) }}
          </template>
          <template v-else-if="column.key === 'cpu_usage'">
            <div class="usage-cell">
              <t-progress
                v-if="readUsage(record, 'cpu') != null"
                :percentage="readUsage(record, 'cpu') || 0"
                size="small"
                :color="usageColor(readUsage(record, 'cpu'))"
              />
              <span v-else class="subtle">-</span>
            </div>
          </template>
          <template v-else-if="column.key === 'mem_usage'">
            <div class="usage-cell">
              <t-progress
                v-if="readUsage(record, 'mem') != null"
                :percentage="readUsage(record, 'mem') || 0"
                size="small"
                :color="usageColor(readUsage(record, 'mem'))"
              />
              <span v-else class="subtle">-</span>
            </div>
          </template>
          <template v-else-if="column.key === 'action'">
            <t-space>
              <t-button theme="primary" variant="text"  @click="goDetail(record)">详情</t-button>
              <t-button theme="primary" variant="text"  @click="openEdit(record)">编辑</t-button>
              <t-button theme="primary" variant="text"  @click="resetEnroll(record)">重置注册码</t-button>
              <t-popconfirm content="确认删除这个探针？" confirm-btn="删除" cancel-btn="取消" @confirm="removeProbe(record)">
                <t-button theme="danger" variant="text"  >删除</t-button>
              </t-popconfirm>
            </t-space>
          </template>
        </template>
      </RecordTable>
    </t-card>

    <t-dialog v-model:visible="createOpen" header="新增探针" @confirm="submitCreate" :confirm-loading="creating">
      <t-form :data="createForm" reset-type="initial" label-align="top">
        <t-form-item name="name" label="探针名称">
          <t-input v-model="createForm.name" placeholder="例如：香港节点-A" />
        </t-form-item>
        <t-form-item name="agent_id" label="Agent ID">
          <t-input v-model="createForm.agent_id" placeholder="唯一标识，例如 hk-node-a" />
        </t-form-item>
        <t-form-item name="os_type" label="OS 类型">
          <t-select v-model="createForm.os_type" :options="osOptions" />
        </t-form-item>
        <t-form-item name="tags" label="标签">
          <t-tag-input v-model="createForm.tags"  delimiter="," placeholder="region:hkg,role:edge" />
        </t-form-item>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="editOpen" header="编辑探针" @confirm="submitEdit" :confirm-loading="editing">
      <t-form :data="editForm" reset-type="initial" label-align="top">
        <t-form-item name="name" label="探针名称">
          <t-input v-model="editForm.name" />
        </t-form-item>
        <t-form-item name="os_type" label="OS 类型">
          <t-select v-model="editForm.os_type" :options="osOptions" />
        </t-form-item>
        <t-form-item name="tags" label="标签">
          <t-tag-input v-model="editForm.tags"  delimiter="," />
        </t-form-item>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="tokenOpen" header="一次性注册码" :footer="false">
      <NoticeBox theme="warning"  title="仅展示一次，请尽快配置到探针端。" />
      <t-typography-text copyable style="margin-top: 12px; word-break: break-all;">
        {{ latestToken }}
      </t-typography-text>
    </t-dialog>
  </div>
</template>

<script setup lang="ts">
import InfoHint from '@/components/InfoHint.vue';
import { buildAdminUrl } from "@/services/adminPath";
import { onBeforeUnmount, onMounted, reactive, ref } from "vue";
import { message } from "@/ui/feedback";
import { useRouter } from "vue-router";
import {
  createAdminProbe,
  deleteAdminProbe,
  getAdminProbeSla,
  listAdminProbes,
  listSettings,
  resetAdminProbeEnrollToken,
  updateAdminProbe,
  updateSetting
} from "@/services/admin";

const router = useRouter();
const loading = ref(false);
const creating = ref(false);
const createOpen = ref(false);
const editOpen = ref(false);
const tokenOpen = ref(false);
const latestToken = ref("");
const editing = ref(false);
const settingsLoading = ref(false);
const settingsSaving = ref(false);
const editingProbeID = ref<number | null>(null);
const rows = ref<any[]>([]);
const refreshError = ref("");
const lastRefreshAt = ref("");
const slaMap = reactive<Record<string, number>>({});
const filters = reactive({ keyword: "", status: undefined as string | undefined });
const pagination = reactive({ current: 1, pageSize: 20, total: 0, showSizeChanger: true });
let refreshTimer: number | null = null;
let listInFlight = false;

const createForm = reactive({
  name: "",
  agent_id: "",
  os_type: "linux",
  tags: [] as string[]
});
const editForm = reactive({
  name: "",
  os_type: "linux",
  tags: [] as string[]
});
const probeSettings = reactive({
  heartbeat_interval_sec: 20,
  offline_grace_sec: 90
});

const statusOptions = [
  { label: "在线", value: "online" },
  { label: "离线", value: "offline" }
];

const osOptions = [
  { label: "Linux", value: "linux" },
  { label: "Windows", value: "windows" }
];

const columns = [
  { title: "ID", dataIndex: "id", key: "id", width: 80 },
  { title: "名称", dataIndex: "name", key: "name", width: 180 },
  { title: "Agent ID", dataIndex: "agent_id", key: "agent_id", width: 180 },
  { title: "状态", dataIndex: "status", key: "status", width: 90 },
  { title: "OS", dataIndex: "os_type", key: "os_type", width: 100 },
  { title: "CPU", key: "cpu_usage", width: 180 },
  { title: "内存", key: "mem_usage", width: 180 },
  { title: "标签", dataIndex: "tags", key: "tags" },
  { title: "最后心跳", dataIndex: "last_heartbeat_at", key: "last_heartbeat_at", width: 180 },
  { title: "7天 SLA", key: "sla", width: 110 },
  { title: "操作", key: "action", width: 280 }
];

const formatDate = (v?: string) => (v ? new Date(v).toLocaleString("zh-CN") : "-");
const formatSla = (id?: number) => {
  if (!id) return "-";
  const v = slaMap[String(id)];
  if (v == null) return "-";
  return `${v.toFixed(2)}%`;
};

const toPercent = (v: unknown) => {
  const n = Number(v);
  if (!Number.isFinite(n)) return null;
  return Math.max(0, Math.min(100, Number(n.toFixed(1))));
};

const readUsage = (record: any, kind: "cpu" | "mem") => {
  if (kind === "cpu") {
    return toPercent(record?.snapshot?.cpu?.usage_percent ?? record?.cpu_usage_percent);
  }
  return toPercent(record?.snapshot?.memory?.usage_percent ?? record?.mem_usage_percent);
};

const usageColor = (value: number | null) => {
  if (value == null) return "#d9d9d9";
  if (value < 60) return "#52c41a";
  if (value < 85) return "#faad14";
  return "#ff4d4f";
};

const loadSla = async () => {
  const ts = Date.now();
  const jobs = rows.value.map(async (item) => {
    const id = item.id;
    if (!id) return;
    try {
      const res = await getAdminProbeSla(id, { days: 7, _t: ts });
      slaMap[String(id)] = Number(res.data?.sla?.uptime_percent || 0);
    } catch {
      slaMap[String(id)] = 0;
    }
  });
  await Promise.all(jobs);
};

const fetchList = async () => {
  if (listInFlight) return;
  listInFlight = true;
  loading.value = true;
  try {
    const ts = Date.now();
    const res = await listAdminProbes({
      keyword: filters.keyword || undefined,
      status: filters.status || undefined,
      limit: pagination.pageSize,
      offset: (pagination.current - 1) * pagination.pageSize,
      _t: ts
    });
    rows.value = res.data?.items || [];
    pagination.total = res.data?.total || rows.value.length;
    await loadSla();
    lastRefreshAt.value = new Date().toISOString();
    refreshError.value = "";
  } catch (e: any) {
    refreshError.value = e?.message || "请求失败";
    message.error(`刷新失败: ${refreshError.value}`);
  } finally {
    loading.value = false;
    listInFlight = false;
  }
};

const toInt = (raw: unknown, fallback: number) => {
  const s = String(raw ?? "").trim();
  if (!s) return fallback;
  const n = Number.parseInt(s, 10);
  return Number.isFinite(n) ? n : fallback;
};

const fetchProbeSettings = async () => {
  settingsLoading.value = true;
  try {
    const res = await listSettings();
    const items = res.data?.items || [];
    const map: Record<string, string> = {};
    items.forEach((item: any) => {
      map[item.key] = item.value;
    });
    probeSettings.heartbeat_interval_sec = Math.max(5, toInt(map.probe_heartbeat_interval_sec, 20));
    probeSettings.offline_grace_sec = Math.max(15, toInt(map.probe_offline_grace_sec, 90));
  } catch (e: any) {
    message.error(e?.message || "加载探针设置失败");
  } finally {
    settingsLoading.value = false;
  }
};

const saveProbeSettings = async () => {
  settingsSaving.value = true;
  try {
    const heartbeat = Math.max(5, Number(probeSettings.heartbeat_interval_sec || 20));
    const grace = Math.max(heartbeat * 3, Number(probeSettings.offline_grace_sec || 90));
    await updateSetting({
      items: [
        { key: "probe_heartbeat_interval_sec", value: String(heartbeat) },
        { key: "probe_offline_grace_sec", value: String(grace) }
      ]
    });
    probeSettings.heartbeat_interval_sec = heartbeat;
    probeSettings.offline_grace_sec = grace;
    message.success("探针设置已保存");
  } catch (e: any) {
    message.error(e?.message || "保存探针设置失败");
  } finally {
    settingsSaving.value = false;
  }
};

const onSearch = () => {
  pagination.current = 1;
  fetchList();
};

const onTableChange = (pager: any) => {
  pagination.current = pager.current || 1;
  pagination.pageSize = pager.pageSize || 20;
  fetchList();
};

const openCreate = () => {
  createForm.name = "";
  createForm.agent_id = "";
  createForm.os_type = "linux";
  createForm.tags = [];
  createOpen.value = true;
};

const submitCreate = async () => {
  if (!createForm.agent_id.trim()) {
    message.warning("请输入 Agent ID");
    return;
  }
  creating.value = true;
  try {
    const res = await createAdminProbe({
      name: createForm.name,
      agent_id: createForm.agent_id.trim(),
      os_type: createForm.os_type,
      tags: createForm.tags
    });
    latestToken.value = String(res.data?.enroll_token || "");
    tokenOpen.value = !!latestToken.value;
    createOpen.value = false;
    message.success("创建成功");
    fetchList();
  } catch (e: any) {
    message.error(e?.message || "创建失败");
  } finally {
    creating.value = false;
  }
};

const resetEnroll = async (record: any) => {
  try {
    const res = await resetAdminProbeEnrollToken(record.id);
    latestToken.value = String(res.data?.enroll_token || "");
    tokenOpen.value = !!latestToken.value;
    message.success("已重置注册码");
  } catch (e: any) {
    message.error(e?.message || "重置失败");
  }
};

const openEdit = (record: any) => {
  editingProbeID.value = Number(record?.id || 0);
  if (!editingProbeID.value) return;
  editForm.name = String(record?.name || "");
  editForm.os_type = String(record?.os_type || "linux");
  editForm.tags = Array.isArray(record?.tags) ? record.tags.map((x: unknown) => String(x)) : [];
  editOpen.value = true;
};

const submitEdit = async () => {
  const id = editingProbeID.value;
  if (!id) return;
  editing.value = true;
  try {
    await updateAdminProbe(id, {
      name: editForm.name,
      os_type: editForm.os_type,
      tags: editForm.tags
    });
    message.success("探针已更新");
    editOpen.value = false;
    await fetchList();
  } catch (e: any) {
    message.error(e?.message || "更新失败");
  } finally {
    editing.value = false;
  }
};

const removeProbe = async (record: any) => {
  const id = Number(record?.id || 0);
  if (!id) return;
  try {
    await deleteAdminProbe(id);
    message.success("探针已删除");
    await fetchList();
  } catch (e: any) {
    message.error(e?.message || "删除失败");
  }
};

const goDetail = (record: any) => {
  router.push(buildAdminUrl(`probes/${record.id}`));
};

onMounted(() => {
  fetchList();
  fetchProbeSettings();
  refreshTimer = window.setInterval(() => {
    fetchList();
  }, 10000);
});

onBeforeUnmount(() => {
  if (refreshTimer != null) {
    window.clearInterval(refreshTimer);
    refreshTimer = null;
  }
});
</script>

<style scoped>
.probes-page {
  padding: 16px;
}

.probes-page .page-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}
.probes-page .title {
  font-size: 20px;
  font-weight: 600;
}
.probes-page .subtle {
  color: #8c8c8c;
}

.usage-cell {
  min-width: 150px;
}
</style>
