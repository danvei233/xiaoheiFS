<template>
  <div class="page">
    <div class="page-header">
      <div>
        <div class="page-title">VPS 管理<InfoHint label="页面说明" text="管理实例状态与生命周期" /></div>
      </div>
      <t-button theme="primary" variant="base"  @click="openCreateRecord">一键添加记录</t-button>
    </div>

    <FilterBar
      :filters="filters"
      @update:filters="value => Object.assign(filters, value)"
      placeholder="本页关键词搜索"
      :status-options="statusOptions"
      :status-tabs="statusTabs"
      @search="fetchData"
      @refresh="fetchData"
      @reset="pagination.current = 1; fetchData()"
      @export="exportCsv"
    />
    <ProTable
      :columns="columns"
      :data-source="dataSource"
      :loading="loading"
      :pagination="pagination"
      selectable
      @change="onTableChange"
    >
      <template #bodyCell="{ column, record }">
        <AdminUserIdentity v-if="column.key === 'user_id'" :id="record.user_id" />
        <template v-else-if="column.key === 'status'">
          <VpsStatusTag :status="record.status" />
        </template>
        <template v-else-if="column.key === 'admin_status'">
          <StatusTag :status="record.admin_status" />
        </template>
        <template v-else-if="column.key === 'expire_at'">
          <span>{{ formatLocalDateTime(record.expire_at) }}</span>
        </template>
        <template v-else-if="column.key === 'action'">
          <t-button theme="primary" variant="text" @click="showInstance(record.id)">详情</t-button>
          <ActionMenu>
            <t-button theme="primary" variant="text">操作</t-button>
            <template #content>
              <div>
                <t-button variant="text" theme="default" @click="openEdit(record)">编辑</t-button>
                <t-button variant="text" theme="default" @click="openStatus(record)">设置状态</t-button>
                <t-button variant="text" theme="default" @click="openExpire(record)">修改到期</t-button>
                <t-button variant="text" theme="default" @click="refresh(record)">刷新</t-button>
                <t-button variant="text" theme="default" @click="emergencyRenew(record)">紧急续费</t-button>
                <t-button variant="text" theme="default" @click="confirmAction('锁定该实例?', () => lock(record))">锁定</t-button>
                <t-button variant="text" theme="default" @click="confirmAction('解锁该实例?', () => unlock(record))">解锁</t-button>
                <t-button variant="text" theme="default" @click="openResize(record)">改配</t-button>
                <t-button variant="text" theme="danger"  @click="openDelete(record)">删除</t-button>
              </div>
            </template>
          </ActionMenu>
        </template>
      </template>
    </ProTable>

    <t-drawer :close-btn="true" :footer="false" v-model:visible="instanceOpen" header="实例详情" size="520px">
      <template v-if="instance">
        <t-descriptions :column="1" bordered size="small">
          <t-descriptions-item label="实例名称">{{ instance.name }} (#{{ instance.id }})</t-descriptions-item>
          <t-descriptions-item label="用户"><AdminUserIdentity :id="instance.user_id" /></t-descriptions-item>
          <t-descriptions-item label="运行状态"><VpsStatusTag :status="instance.status" /></t-descriptions-item>
          <t-descriptions-item label="管理状态"><StatusTag :status="instance.admin_status" /></t-descriptions-item>
          <t-descriptions-item label="地域">{{ instance.region || '—' }}</t-descriptions-item>
          <t-descriptions-item label="套餐">{{ instance.package_name || '—' }}</t-descriptions-item>
          <t-descriptions-item label="配置">{{ instance.cpu }} 核 · {{ instance.memory_gb }} GB 内存 · {{ instance.disk_gb }} GB 磁盘</t-descriptions-item>
          <t-descriptions-item label="带宽">{{ instance.bandwidth_mbps }} Mbps</t-descriptions-item>
          <t-descriptions-item label="月费">¥{{ Number(instance.monthly_price).toFixed(2) }}</t-descriptions-item>
          <t-descriptions-item label="到期时间">{{ formatLocalDateTime(instance.expire_at) }}</t-descriptions-item>
        </t-descriptions>
        <t-space style="margin-top:16px">
          <t-button @click="instanceOpen=false; openEdit(instance)">编辑实例</t-button>
          <t-button variant="outline" @click="instanceOpen=false; openExpire(instance)">修改到期</t-button>
        </t-space>
      </template>
    </t-drawer>
    <t-dialog v-model:visible="createOpen" header="一键添加记录" destroy-on-close width="720px" @confirm="submitCreateRecord" :confirm-loading="createLoading">
      <t-form ref="createFormRef" :rules="createRules" :data="createForm" reset-type="initial" label-align="top">
        <t-row :gutter="12">
          <t-col :span="6">
            <t-form-item name="user_id" label="用户" required-mark>
              <t-select
                v-model="createForm.user_id"
                placeholder="选择用户"
                filterable

              >
                <t-option
                  v-for="item in createUsers"
                  :key="item.id"
                  :value="item.id"
                  :label="`${item.username || '用户'} (#${item.id}) ${item.email || ''}`"
                >
                  {{ item.username || `用户#${item.id}` }} (ID: {{ item.id }}) <span v-if="item.email">- {{ item.email }}</span>
                </t-option>
              </t-select>
            </t-form-item>
          </t-col>
          <t-col :span="6">
            <t-form-item name="name" label="机器名" required-mark>
              <t-input v-model="createForm.name" placeholder="必须与自动化系统机器名一致" />
            </t-form-item>
          </t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="6">
            <t-form-item name="goods_type_id" label="商品类型" required-mark>
              <t-select v-model="createForm.goods_type_id" placeholder="选择商品类型" @change="onCreateGoodsTypeChange">
                <t-option :label="String(item.name || item.code || item.id)" v-for="item in createGoodsTypes" :key="item.id" :value="item.id">
                  {{ item.name || item.code || item.id }}
                </t-option>
              </t-select>
            </t-form-item>
          </t-col>
          <t-col :span="6">
            <t-form-item name="region_id" label="地区" required-mark>
              <t-select v-model="createForm.region_id" placeholder="选择地区" @change="onCreateRegionChange">
                <t-option :label="String(item.name || item.code || item.id)" v-for="item in createRegions" :key="item.id" :value="item.id">
                  {{ item.name || item.code || item.id }}
                </t-option>
              </t-select>
            </t-form-item>
          </t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="6">
            <t-form-item name="line_id" label="线路" required-mark>
              <t-select v-model="createForm.line_id" placeholder="选择线路" @change="onCreateLineChange">
                <t-option :label="String(item.name || item.id)" v-for="item in createLines" :key="item.id" :value="item.id">
                  {{ item.name || item.id }}
                </t-option>
              </t-select>
            </t-form-item>
          </t-col>
          <t-col :span="6">
            <t-form-item name="package_id" label="套餐" required-mark>
              <t-select v-model="createForm.package_id" placeholder="选择套餐" @change="onCreatePackageChange">
                <t-option :label="String(item.name || item.id)" v-for="item in createPackages" :key="item.id" :value="item.id">
                  {{ item.name || item.id }}
                </t-option>
              </t-select>
            </t-form-item>
          </t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="6">
            <t-form-item name="monthly_price" label="价格(月费)" required-mark>
              <t-input-number v-model="createForm.monthly_price" :min="0" :decimal-places="2" style="width: 100%" />
            </t-form-item>
          </t-col>
          <t-col :span="6">
            <t-form-item name="expire_at" label="到期时间">
              <CalendarField v-model="createForm.expire_at" show-time style="width: 100%" />
            </t-form-item>
          </t-col>
        </t-row>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="statusOpen" header="设置实例状态" @confirm="submitStatus">
      <t-form :data="statusForm" reset-type="initial" label-align="top">
        <t-form-item name="status" label="状态">
          <t-select v-model="statusForm.status">
            <t-option label="normal" value="normal">normal</t-option>
            <t-option label="abuse" value="abuse">abuse</t-option>
            <t-option label="fraud" value="fraud">fraud</t-option>
            <t-option label="locked" value="locked">locked</t-option>
          </t-select>
        </t-form-item>
        <t-form-item name="reason" label="原因">
          <t-textarea v-model="statusForm.reason" :autosize="{minRows:3,maxRows:Math.max(12,3)}" />
        </t-form-item>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="renewOpen" header="紧急续费" @confirm="submitRenew">
      <NoticeBox theme="info" title="紧急续费将按生命周期设置的天数、时间窗口和冷却期执行。" />
    </t-dialog>

    <t-dialog v-model:visible="resizeOpen" header="改配" @confirm="submitResize">
      <t-form :data="resizeForm" reset-type="initial" label-align="top">
        <t-row :gutter="12">
          <t-col :span="6"><t-form-item name="cpu" label="CPU">
              <t-input-number v-model="resizeForm.cpu" :min="0" style="width: 100%" />
            </t-form-item></t-col>
          <t-col :span="6"><t-form-item name="memory_gb" label="内存(GB)">
              <t-input-number v-model="resizeForm.memory_gb" :min="0" style="width: 100%" />
            </t-form-item></t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="6"><t-form-item name="disk_gb" label="磁盘(GB)">
              <t-input-number v-model="resizeForm.disk_gb" :min="0" style="width: 100%" />
            </t-form-item></t-col>
          <t-col :span="6"><t-form-item name="bandwidth_mbps" label="带宽(Mbps)">
              <t-input-number v-model="resizeForm.bandwidth_mbps" :min="0" style="width: 100%" />
            </t-form-item></t-col>
        </t-row>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="expireOpen" header="修改到期时间" @confirm="submitExpire">
      <t-form :data="expireForm" reset-type="initial" label-align="top">
        <t-form-item name="expire_at" label="到期时间">
          <CalendarField v-model="expireForm.expire_at" show-time style="width: 100%" />
        </t-form-item>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="deleteOpen" header="删除实例" @confirm="submitDelete">
      <t-form :data="{ deleteReason }" reset-type="initial" label-align="top">
        <t-form-item label="删除原因">
          <t-textarea v-model="deleteReason" :autosize="{minRows:3,maxRows:Math.max(12,3)}" placeholder="可选，便于审计与自动退款" />
        </t-form-item>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="editOpen" header="编辑 VPS" width="640px" @confirm="submitEdit">
      <t-form :data="editForm" reset-type="initial" label-align="top">
        <t-row :gutter="12">
          <t-col :span="6">
            <t-form-item name="sync_mode" label="同步模式">
              <t-select v-model="editForm.sync_mode">
                <t-option label="只修改本地" value="local">只修改本地</t-option>
                <t-option label="同步到自动化" value="automation">同步到自动化</t-option>
              </t-select>
            </t-form-item>
          </t-col>
          <t-col :span="6">
            <t-form-item name="package_id" label="套餐 ID">
              <t-input-number v-model="editForm.package_id" :min="0" style="width: 100%" />
            </t-form-item>
          </t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="6">
            <t-form-item name="monthly_price" label="月费">
              <t-input-number v-model="editForm.monthly_price" :min="0" :decimal-places="2" style="width: 100%" />
            </t-form-item>
          </t-col>
          <t-col :span="6">
            <t-form-item name="package_name" label="套餐名称">
              <t-input v-model="editForm.package_name" />
            </t-form-item>
          </t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="4">
            <t-form-item name="cpu" label="CPU (核)">
              <t-input-number v-model="editForm.cpu" :min="0" style="width: 100%" />
            </t-form-item>
          </t-col>
          <t-col :span="4">
            <t-form-item name="memory_gb" label="内存 (GB)">
              <t-input-number v-model="editForm.memory_gb" :min="0" style="width: 100%" />
            </t-form-item>
          </t-col>
          <t-col :span="4">
            <t-form-item name="disk_gb" label="磁盘 (GB)">
              <t-input-number v-model="editForm.disk_gb" :min="0" style="width: 100%" />
            </t-form-item>
          </t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="6">
            <t-form-item name="bandwidth_mbps" label="带宽 (Mbps)">
              <t-input-number v-model="editForm.bandwidth_mbps" :min="0" style="width: 100%" />
            </t-form-item>
          </t-col>
          <t-col :span="6">
            <t-form-item name="port_num" label="端口数">
              <t-input-number v-model="editForm.port_num" :min="0" style="width: 100%" />
            </t-form-item>
          </t-col>
        </t-row>
        <ProviderFields v-if="editForm.sync_mode==='automation' && editSchema" instance :schema="editSchema" :values="values" :unavailable="false" :disk="editForm.disk_gb" :bandwidth="editForm.bandwidth_mbps" :ports="editForm.port_num" />
        <t-row :gutter="12">
          <t-col :span="6">
            <t-form-item name="region" label="地区">
              <t-input v-model="editForm.region" disabled />
            </t-form-item>
          </t-col>
          <t-col :span="6">
            <t-form-item name="line_id" label="线路 ID">
              <t-input-number v-model="editForm.line_id" disabled style="width: 100%" />
            </t-form-item>
          </t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="6">
            <t-form-item name="name" label="实例名称">
              <t-input v-model="editForm.name" disabled />
            </t-form-item>
          </t-col>
          <t-col :span="6">
            <t-form-item name="automation_instance_id" label="自动化实例 ID">
              <t-input v-model="editForm.automation_instance_id" disabled />
            </t-form-item>
          </t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="6">
            <t-form-item name="status" label="状态">
              <t-select v-model="editForm.status">
                <t-option label="运行中" value="running">运行中</t-option>
                <t-option label="已关机" value="stopped">已关机</t-option>
                <t-option label="开通中" value="provisioning">开通中</t-option>
              </t-select>
            </t-form-item>
          </t-col>
          <t-col :span="6">
            <t-form-item name="admin_status" label="管理状态">
              <t-select v-model="editForm.admin_status">
                <t-option label="normal" value="normal">normal</t-option>
                <t-option label="abuse" value="abuse">abuse</t-option>
                <t-option label="fraud" value="fraud">fraud</t-option>
                <t-option label="locked" value="locked">locked</t-option>
              </t-select>
            </t-form-item>
          </t-col>
        </t-row>
        <t-form-item name="system_id" label="系统镜像 ID">
          <t-input-number v-model="editForm.system_id" :min="0" style="width: 100%" />
        </t-form-item>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup>
import InfoHint from '@/components/InfoHint.vue';
import AdminUserIdentity from '@/components/AdminUserIdentity.vue';
import { matchesRecord } from "@/components/admin/filters";
import { reactive, ref, watch } from "vue";
import { useRoute } from "vue-router";
import FilterBar from "@/components/FilterBar.vue";
import ProTable from "@/components/ProTable.vue";
import StatusTag from "@/components/StatusTag.vue";
import ProviderFields from "./ProviderFields.vue";
import VpsStatusTag from "@/components/VpsStatusTag.vue";
import {
  getGoodsTypeCapabilities,
  listAdminVps,
  getAdminVpsDetail,
  createAdminVps,
  listAdminUsers,
  listGoodsTypes,
  listRegions,
  listPlanGroups,
  listPackages,
  lockAdminVps,
  unlockAdminVps,
  deleteAdminVps,
  resizeAdminVps,
  refreshAdminVps,
  updateAdminVps,
  updateAdminVpsStatus,
  emergencyRenewAdminVps,
  updateAdminVpsExpire
} from "@/services/admin";
import { message, Modal } from "@/ui/feedback";

const filters = reactive({ keyword: "", status: undefined, range: [] });
const statusOptions = [
  { label: "normal", value: "normal" },
  { label: "abuse", value: "abuse" },
  { label: "fraud", value: "fraud" },
  { label: "locked", value: "locked" }
];

const statusTabs = [
  { label: "normal", value: "normal" },
  { label: "abuse", value: "abuse" },
  { label: "fraud", value: "fraud" }
];

const loading = ref(false);
const dataSource = ref([]);
const pagination = reactive({ current: 1, pageSize: 20, total: 0, showSizeChanger: true });

const createOpen = ref(false);
const createLoading = ref(false);
const createUsers = ref([]);
const createGoodsTypes = ref([]);
const createRegions = ref([]);
const createLines = ref([]);
const createPackages = ref([]);
const createForm = reactive({
  user_id: null,
  name: "",
  goods_type_id: null,
  region_id: null,
  line_id: null,
  package_id: null,
  monthly_price: 0,
  expire_at: null
});

const statusOpen = ref(false);
const renewOpen = ref(false);
const resizeOpen = ref(false);
const expireOpen = ref(false);
const deleteOpen = ref(false);
const editOpen = ref(false);
const activeRecord = ref(null);
const statusForm = reactive({ status: "normal", reason: "" });
const resizeForm = reactive({ cpu: 0, memory_gb: 0, disk_gb: 0, bandwidth_mbps: 0 });
const expireForm = reactive({ expire_at: null });
const deleteReason = ref("");
const editForm = reactive({
  sync_mode: "local",
  package_id: 0,
  monthly_price: 0,
  package_name: "",
  cpu: 0,
  memory_gb: 0,
  disk_gb: 0,
  bandwidth_mbps: 0,
  port_num: 0,
  status: "running",
  admin_status: "normal",
  system_id: 0,
  region: "",
  line_id: 0,
  name: "",
  automation_instance_id: ""
});

const columns = [
  { title: "实例 ID", dataIndex: "id", key: "id" },
  { title: "用户", dataIndex: "user_id", key: "user_id", width: 168 },
  { title: "地区", dataIndex: "region", key: "region" },
  { title: "套餐", dataIndex: "package_name", key: "package_name" },
  { title: "月费", dataIndex: "monthly_price", key: "monthly_price" },
  { title: "状态", dataIndex: "status", key: "status" },
  { title: "管理状态", dataIndex: "admin_status", key: "admin_status" },
  { title: "到期时间", dataIndex: "expire_at", key: "expire_at" },
  { title: "操作", key: "action" }
];

const readItems = (res) => {
  const data = res?.data;
  if (Array.isArray(data?.items)) return data.items;
  if (Array.isArray(data)) return data;
  if (Array.isArray(res?.items)) return res.items;
  return [];
};

const normalizeGoodsType = (row) => ({
  id: Number(row?.id ?? row?.ID ?? 0) || 0,
  name: row?.name ?? row?.Name ?? "",
  code: row?.code ?? row?.Code ?? ""
});

const normalizeRegion = (row) => ({
  id: Number(row?.id ?? row?.ID ?? 0) || 0,
  goods_type_id: Number(row?.goods_type_id ?? row?.GoodsTypeID ?? 0) || 0,
  name: row?.name ?? row?.Name ?? "",
  code: row?.code ?? row?.Code ?? ""
});

const normalizeLine = (row) => ({
  id: Number(row?.id ?? row?.ID ?? 0) || 0,
  region_id: Number(row?.region_id ?? row?.RegionID ?? 0) || 0,
  name: row?.name ?? row?.Name ?? ""
});

const normalizePackage = (row) => ({
  id: Number(row?.id ?? row?.ID ?? 0) || 0,
  plan_group_id: Number(row?.plan_group_id ?? row?.PlanGroupID ?? 0) || 0,
  name: row?.name ?? row?.Name ?? "",
  monthly_price: row?.monthly_price ?? row?.MonthlyPrice ?? 0
});

const normalizeUser = (row) => ({
  id: Number(row?.id ?? row?.ID ?? 0) || 0,
  username: row?.username ?? row?.Username ?? "",
  email: row?.email ?? row?.Email ?? ""
});

const statusFromAutomation = (state) => {
  switch (Number(state)) {
    case 1:
    case 13:
      return "provisioning";
    case 2:
      return "running";
    case 3:
      return "stopped";
    case 4:
      return "reinstalling";
    case 5:
      return "reinstall_failed";
    case 10:
      return "locked";
    case 11:
      return "failed";
    case 12:
      return "deleting";
    default:
      return "";
  }
};

const isExpired = (row) => {
  const expireAt = row?.expire_at ?? row?.ExpireAt;
  if (!expireAt) return false;
  const expire = new Date(expireAt).getTime();
  if (Number.isNaN(expire)) return false;
  return expire <= Date.now();
};

const shouldShowExpiredLocked = (row, status) => {
  if (!isExpired(row)) return false;
  return status === "locked" || status === "expired_locked";
};

const normalize = (row) => {
  const rawStatus = row.status ?? row.Status ?? "";
  const rawAutomationState = row.automation_state ?? row.AutomationState ?? null;
  const baseStatus =
    rawAutomationState !== null && rawAutomationState !== undefined
      ? statusFromAutomation(rawAutomationState)
      : rawStatus;
  const resolvedStatus = shouldShowExpiredLocked(row, baseStatus) ? "expired_locked" : baseStatus;
  return {
    id: row.id ?? row.ID,
    user_id: row.user_id ?? row.UserID,
    goods_type_id: row.goods_type_id ?? row.GoodsTypeID,
    provider_values: row.spec?.provider_values || {},
    region: row.region ?? row.Region,
    region_id: row.region_id ?? row.RegionID ?? 0,
    line_id: row.line_id ?? row.LineID ?? 0,
    package_id: row.package_id ?? row.PackageID ?? 0,
    status: resolvedStatus,
    admin_status: row.admin_status ?? row.AdminStatus,
    created_at: row.created_at ?? row.CreatedAt,
    expire_at: row.expire_at ?? row.ExpireAt,
    monthly_price: row.monthly_price ?? row.MonthlyPrice ?? 0,
    package_name: row.package_name ?? row.PackageName ?? "",
    cpu: row.cpu ?? row.CPU ?? 0,
    memory_gb: row.memory_gb ?? row.MemoryGB ?? 0,
    disk_gb: row.disk_gb ?? row.DiskGB ?? 0,
    bandwidth_mbps: row.bandwidth_mbps ?? row.BandwidthMB ?? 0,
    port_num: row.port_num ?? row.PortNum ?? 0,
    system_id: row.system_id ?? row.SystemID ?? 0,
    name: row.name ?? row.Name ?? "",
    automation_instance_id: row.automation_instance_id ?? row.AutomationInstanceID ?? ""
  };
};

const instance = ref(null);
const instanceOpen = ref(false);
const route = useRoute();
let latestRequest = 0;

async function showInstance(id) {
  const request = ++latestRequest;
  try {
    const {data} = await getAdminVpsDetail(id);
    if (request !== latestRequest) return;
    instance.value = normalize(data);
    instanceOpen.value = true;
  } catch {
    message.error("无法加载实例详情");
  }
}
watch(() => route.query.id, id => {
  if (typeof id === "string" && /^[1-9]\d*$/.test(id)) showInstance(id);
}, {immediate:true});

const formatLocalDateTime = (value) => {
  if (!value) return "-";
  const dt = new Date(value);
  if (Number.isNaN(dt.getTime())) return String(value);
  return dt.toLocaleString("zh-CN", { hour12: false });
};

const loadCreateUsers = async () => {
  const res = await listAdminUsers({ limit: 200, offset: 0 });
  createUsers.value = readItems(res).map(normalizeUser).filter((u) => u.id > 0);
};

const loadCreateGoodsTypes = async () => {
  const res = await listGoodsTypes();
  createGoodsTypes.value = readItems(res).map(normalizeGoodsType).filter((item) => item.id > 0);
};

const loadCreateRegions = async (goodsTypeId) => {
  if (!goodsTypeId) {
    createRegions.value = [];
    return;
  }
  const res = await listRegions({ goods_type_id: goodsTypeId });
  createRegions.value = readItems(res).map(normalizeRegion).filter((item) => item.id > 0);
};

const loadCreateLines = async (goodsTypeId, regionId) => {
  if (!goodsTypeId) {
    createLines.value = [];
    return;
  }
  const res = await listPlanGroups({ goods_type_id: goodsTypeId });
  const items = readItems(res).map(normalizeLine).filter((item) => item.id > 0);
  createLines.value = regionId ? items.filter((it) => Number(it.region_id) === Number(regionId)) : items;
};

const loadCreatePackages = async (goodsTypeId, lineId) => {
  if (!goodsTypeId || !lineId) {
    createPackages.value = [];
    return;
  }
  const res = await listPackages({ goods_type_id: goodsTypeId, plan_group_id: lineId });
  createPackages.value = readItems(res).map(normalizePackage).filter((item) => item.id > 0);
};

const fetchData = async () => {
  loading.value = true;
  try {
    const res = await listAdminVps({
      limit: pagination.pageSize,
      offset: (pagination.current - 1) * pagination.pageSize
    });
    const payload = res.data || {};
    let items = (payload.items || []).map(normalize).filter(item =>
      matchesRecord(filters, [item.id,item.name,item.region,item.user_id,item.package_name], item.created_at)
    );
    if (filters.status) {
      items = items.filter((item) => item.admin_status === filters.status);
    }
    dataSource.value = items;
    pagination.total = payload.total || dataSource.value.length;
  } finally {
    loading.value = false;
  }
};

const openCreateRecord = async () => {
  createForm.user_id = null;
  createForm.name = "";
  createForm.goods_type_id = null;
  createForm.region_id = null;
  createForm.line_id = null;
  createForm.package_id = null;
  createForm.monthly_price = 0;
  createForm.expire_at = null;
  createRegions.value = [];
  createLines.value = [];
  createPackages.value = [];
  await Promise.all([loadCreateUsers(), loadCreateGoodsTypes()]);
  createOpen.value = true;
};

const onCreateGoodsTypeChange = async () => {
  createForm.region_id = null;
  createForm.line_id = null;
  createForm.package_id = null;
  createForm.monthly_price = 0;
  createLines.value = [];
  createPackages.value = [];
  await loadCreateRegions(createForm.goods_type_id);
  await loadCreateLines(createForm.goods_type_id, null);
};

const onCreateRegionChange = async () => {
  createForm.line_id = null;
  createForm.package_id = null;
  createForm.monthly_price = 0;
  createPackages.value = [];
  await loadCreateLines(createForm.goods_type_id, createForm.region_id);
};

const onCreateLineChange = async () => {
  createForm.package_id = null;
  createForm.monthly_price = 0;
  await loadCreatePackages(createForm.goods_type_id, createForm.line_id);
};

const onCreatePackageChange = () => {
  const selected = createPackages.value.find((it) => Number(it.id) === Number(createForm.package_id));
  if (selected && selected.monthly_price !== undefined && selected.monthly_price !== null) {
    createForm.monthly_price = Number(selected.monthly_price || 0);
  }
};

const createFormRef = ref();
const createRules = {
  user_id: [{ required: true, message: "请选择用户" }],
  name: [{ required: true, message: "请输入机器名" }],
  goods_type_id: [{ required: true, message: "请选择商品类型" }],
  region_id: [{ required: true, message: "请选择地区" }],
  line_id: [{ required: true, message: "请选择线路" }],
  package_id: [{ required: true, message: "请选择套餐" }]
};
const submitCreateRecord = async () => {
  if (createLoading.value || await createFormRef.value?.validate() !== true) return;
  const expireAt = createForm.expire_at?.toISOString ? createForm.expire_at.toISOString() : createForm.expire_at;
  createLoading.value = true;
  try {
    await createAdminVps({
      user_id: createForm.user_id,
      name: createForm.name,
      goods_type_id: createForm.goods_type_id,
      region_id: createForm.region_id,
      line_id: createForm.line_id,
      package_id: createForm.package_id,
      monthly_price: createForm.monthly_price,
      ...(expireAt ? { expire_at: expireAt } : {}),
      provision: false
    });
    createOpen.value = false;
    message.success("记录添加成功");
    fetchData();
  } catch (error) {
    message.error(error?.response?.data?.error || "添加记录失败");
  } finally {
    createLoading.value = false;
  }
};

const onTableChange = (pager) => {
  pagination.current = pager.current;
  pagination.pageSize = pager.pageSize;
  fetchData();
};

const exportCsv = () => {
  const csv = "id,status\n" + dataSource.value.map((i) => `${i.id},${i.status}`).join("\n");
  const blob = new Blob([csv], { type: "text/csv;charset=utf-8;" });
  const link = document.createElement("a");
  link.href = URL.createObjectURL(blob);
  link.download = "admin-vps.csv";
  link.click();
};

const confirmAction = (title, action) => {
  Modal.confirm({
    title,
    onOk: action
  });
};

const lock = async (record) => {
  await lockAdminVps(record.id);
  message.success("已锁定");
  fetchData();
};

const unlock = async (record) => {
  await unlockAdminVps(record.id);
  message.success("已解锁");
  fetchData();
};

const remove = async (record) => {
  await deleteAdminVps(record.id, { reason: deleteReason.value });
  message.success("已删除");
  fetchData();
};

const refresh = async (record) => {
  await refreshAdminVps(record.id);
  message.success("已刷新");
  fetchData();
};

const openResize = (record) => {
  activeRecord.value = record;
  resizeForm.cpu = 0;
  resizeForm.memory_gb = 0;
  resizeForm.disk_gb = 0;
  resizeForm.bandwidth_mbps = 0;
  resizeOpen.value = true;
};

const submitResize = async () => {
  if (!activeRecord.value) return;
  await resizeAdminVps(activeRecord.value.id, {
    cpu: resizeForm.cpu,
    memory_gb: resizeForm.memory_gb,
    disk_gb: resizeForm.disk_gb,
    bandwidth_mbps: resizeForm.bandwidth_mbps
  });
  resizeOpen.value = false;
  message.success("已提交改配");
};

const openStatus = (record) => {
  activeRecord.value = record;
  statusForm.status = record.admin_status || "normal";
  statusForm.reason = "";
  statusOpen.value = true;
};

const submitStatus = async () => {
  if (!activeRecord.value) return;
  await updateAdminVpsStatus(activeRecord.value.id, {
    status: statusForm.status,
    reason: statusForm.reason
  });
  try {
    await refreshAdminVps(activeRecord.value.id);
  } catch (error) {
    message.warning(error.response?.data?.error || "同步状态失败");
  }
  statusOpen.value = false;
  message.success("已更新状态");
  fetchData();
};

const emergencyRenew = (record) => {
  activeRecord.value = record;
  renewOpen.value = true;
};

const submitRenew = async () => {
  if (!activeRecord.value) return;
  await emergencyRenewAdminVps(activeRecord.value.id, {});
  renewOpen.value = false;
  message.success("已触发紧急续费");
  fetchData();
};

const openExpire = (record) => {
  activeRecord.value = record;
  expireForm.expire_at = null;
  expireOpen.value = true;
};

const submitExpire = async () => {
  if (!activeRecord.value || !expireForm.expire_at) return;
  const value = expireForm.expire_at?.toISOString ? expireForm.expire_at.toISOString() : expireForm.expire_at;
  await updateAdminVpsExpire(activeRecord.value.id, { expire_at: value });
  expireOpen.value = false;
  message.success("已修改到期时间");
  fetchData();
};

const openDelete = (record) => {
  activeRecord.value = record;
  deleteReason.value = "";
  deleteOpen.value = true;
};

const submitDelete = async () => {
  if (!activeRecord.value) return;
  await remove(activeRecord.value);
  deleteOpen.value = false;
};

const editSchema = ref(null);
const values = ref({});
const openEdit = (record) => {
  editSchema.value=null;
  values.value={...record.provider_values};
  if(record.goods_type_id) getGoodsTypeCapabilities(record.goods_type_id).then(res=>{
    if(activeRecord.value?.id===record.id && !res.data.provider_unavailable) editSchema.value=res.data.provider;
  }).catch(()=>{if (activeRecord.value?.id === record.id) editSchema.value=null;});
  activeRecord.value = record;
  editForm.sync_mode = "local";
  editForm.package_id = record.package_id ?? record.PackageID ?? 0;
  editForm.monthly_price = record.monthly_price ?? record.MonthlyPrice ?? 0;
  editForm.package_name = record.package_name ?? record.PackageName ?? "";
  editForm.cpu = record.cpu ?? record.CPU ?? 0;
  editForm.memory_gb = record.memory_gb ?? record.MemoryGB ?? 0;
  editForm.disk_gb = record.disk_gb ?? record.DiskGB ?? 0;
  editForm.bandwidth_mbps = record.bandwidth_mbps ?? record.BandwidthMB ?? 0;
  editForm.port_num = record.port_num ?? record.PortNum ?? 0;
  editForm.status = record.status ?? record.Status ?? "running";
  editForm.admin_status = record.admin_status ?? record.AdminStatus ?? "normal";
  editForm.system_id = record.system_id ?? record.SystemID ?? 0;
  editForm.region = record.region ?? record.Region ?? "";
  editForm.line_id = record.line_id ?? record.LineID ?? 0;
  editForm.name = record.name ?? record.Name ?? "";
  editForm.automation_instance_id = record.automation_instance_id ?? record.AutomationInstanceID ?? "";
  editOpen.value = true;
};

const submitEdit = async () => {
  if (!activeRecord.value) return;
  const payload = {
    sync_mode: editForm.sync_mode,
    ...(editForm.sync_mode==="automation" && editSchema.value && JSON.stringify(values.value)!==JSON.stringify(activeRecord.value.provider_values) ? {provider_values:values.value} : {}),
    package_id: editForm.package_id || undefined,
    monthly_price: editForm.monthly_price,
    package_name: editForm.package_name || undefined,
    cpu: editForm.cpu,
    memory_gb: editForm.memory_gb,
    disk_gb: editForm.disk_gb,
    bandwidth_mbps: editForm.bandwidth_mbps,
    port_num: editForm.port_num,
    status: editForm.status,
    admin_status: editForm.admin_status,
    system_id: editForm.system_id || undefined
  };
  await updateAdminVps(activeRecord.value.id, payload);
  editOpen.value = false;
  message.success("已更新 VPS");
  fetchData();
};

fetchData();
</script>
