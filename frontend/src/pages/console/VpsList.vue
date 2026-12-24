
<template>
  <div class="vps-list-page">
    <div class="instance-toolbar">
      <TButton @click="goBuy"><template #icon><PlusOutlined/></template>新建实例</TButton>
      <t-radio-group v-model="display" variant="outline" aria-label="实例展示方式">
        <t-radio-button value="grid">卡片</t-radio-button>
        <t-radio-button value="list">列表</t-radio-button>
      </t-radio-group>
    </div>
    <div class="stats-container">
      <div class="stat-card stat-running">
        <div class="stat-icon-wrapper">
          <PlayCircleOutlined class="stat-icon" />
        </div>
        <div class="stat-content">
          <div class="stat-value">{{ stats.running }}</div>
          <div class="stat-label">运行中</div>
        </div>
      </div>
      <div class="stat-card stat-stopped">
        <div class="stat-icon-wrapper">
          <StopOutlined class="stat-icon" />
        </div>
        <div class="stat-content">
          <div class="stat-value">{{ stats.stopped }}</div>
          <div class="stat-label">已关机</div>
        </div>
      </div>
      <div class="stat-card stat-provisioning">
        <div class="stat-icon-wrapper">
          <SyncOutlined class="stat-icon" />
        </div>
        <div class="stat-content">
          <div class="stat-value">{{ stats.provisioning }}</div>
          <div class="stat-label">开通中</div>
        </div>
      </div>
      <div class="stat-card stat-expiring">
        <div class="stat-icon-wrapper">
          <ClockCircleOutlined class="stat-icon" />
        </div>
        <div class="stat-content">
          <div class="stat-value">{{ stats.expiring }}</div>
          <div class="stat-label">即将到期</div>
        </div>
      </div>
    </div>

    <FilterBar
      :filters="filters" live-status :show-range="false"
      @update:filters="updateFilters"
      :status-options="statusOptions"
      :status-tabs="statusTabs"

      @refresh="fetchData"

      @export="exportCsv"
    >
      <template #advanced>
        <t-space direction="vertical" style="width: 260px">
          <t-input v-model="filters.region" placeholder="地区">
            <template #prefixIcon><GlobalOutlined /></template>
          </t-input>
          <t-input v-model="filters.expire_days" placeholder="到期天数">
            <template #prefixIcon><CalendarOutlined /></template>
          </t-input>
        </t-space>
      </template>
    </FilterBar>

    <ProTable
      :cards="display==='grid'"
      :columns="columns"
      :data-source="dataSource"
      :loading="loading"
      :pagination="pagination"
      @change="onTableChange"
    >
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'name'">
          <div class="name-cell">
            <CloudOutlined class="name-icon" />
            <div>
              <div class="name-text">{{ record.name || "-" }}</div>
              <div class="name-id">ID: {{ record.id }}</div>
            </div>
          </div>
        </template>
        <template v-else-if="column.key === 'regionLine'">
          <span>{{ record.regionLine }}</span>
        </template>
        <template v-else-if="column.key === 'spec'">
          <StatusLabel color="blue">{{ record.specText }}</StatusLabel>
        </template>
        <template v-else-if="column.key === 'ip'">
          <t-typography-text copyable>{{ record.ip }}</t-typography-text>
        </template>
        <template v-else-if="column.key === 'status'">
          <VpsStatusTag :status="record.status" />
        </template>
        <template v-else-if="column.key === 'expire_at'">
          <div>
            <span :class="{ expiring: isExpiring(record.expire_at) }">{{ formatLocalDateTime(record.expire_at) }}</span>
            <div v-if="record.destroy_in_days !== undefined && record.destroy_in_days !== null" class="destroy-hint">
              将在 {{ record.destroy_in_days }} 天后自动删除
            </div>
          </div>
        </template>
        <template v-else-if="column.key === 'action'">
          <t-space :size="4">
            <t-tooltip content="详情">
              <t-button theme="default" variant="text"  size="small" @click="goDetail(record)">
                <template #icon><EyeOutlined /></template>
              </t-button>
            </t-tooltip>
            <t-tooltip content="控制面板">
              <t-button theme="default" variant="text"  size="small" @click="openPanel(record)">
                <template #icon><ControlOutlined /></template>
              </t-button>
            </t-tooltip>
            <t-tooltip v-if="emergencyRenewEligible(record)" content="紧急续费">
              <t-button theme="danger" variant="base"  size="small"  class="urgent-renew-btn" @click="submitEmergencyRenew(record)">
                紧急续费
              </t-button>
            </t-tooltip>
            <ActionMenu>
              <t-button theme="default" variant="text"  size="small">
                <template #icon><MoreOutlined /></template>
              </t-button>
              <template #content>
                <div>
                  <t-button variant="text" theme="default" key="start" @click="start(record)">开机</t-button>
                  <t-button variant="text" theme="default" key="shutdown" @click="shutdown(record)">关机</t-button>
                  <t-button variant="text" theme="default" key="reboot" @click="reboot(record)">重启</t-button>
                  <t-divider />
                  <t-button variant="text" theme="default" key="renew" @click="openRenew(record)">续费</t-button>
                  <t-button variant="text" theme="default" v-if="emergencyRenewEligible(record)" key="urgent-renew" @click="submitEmergencyRenew(record)">
                    紧急续费
                  </t-button>
                  <t-button variant="text" theme="default" key="resize" :disabled="isExpired(record)" @click="openResize(record)">升降配</t-button>
                  <t-button variant="text" theme="default" key="refresh" @click="refresh(record)">刷新状态</t-button>
                  <t-divider />
                  <t-button variant="text" theme="danger" key="refund"  @click="openRefund(record)">申请退款</t-button>
                </div>
              </template>
            </ActionMenu>
          </t-space>
        </template>
      </template>

      <template #mobile>
        <t-skeleton animation="gradient" v-if="loading" />
        <t-empty v-else-if="!pageItems.length" description="暂无匹配的实例" />
        <div v-else class="vps-mobile-list">
          <div v-for="item in pageItems" :key="item.id" class="vps-mobile-card" tabindex="0" @keydown.enter.self="goDetail(item)" @click="goDetail(item)">
            <div class="vps-card-header">
              <div class="vps-card-title">
                <CloudOutlined class="vps-card-icon" />
                <span class="vps-card-name">{{ item.name || "-" }}</span>
              </div>
              <VpsStatusTag :status="item.status" />
            </div>
            <div class="vps-card-body">
              <div class="vps-info-row">
                <span class="vps-info-label">
                  <IdcardOutlined class="info-icon" />
                  ID
                </span>
                <span class="vps-info-value">{{ item.id }}</span>
              </div>
              <div class="vps-info-row">
                <span class="vps-info-label">
                  <GlobalOutlined class="info-icon" />
                  地区
                </span>
                <span class="vps-info-value">{{ item.regionLine }}</span>
              </div>
              <div class="vps-info-row">
                <span class="vps-info-label">
                  <ApartmentOutlined class="info-icon" />
                  配置
                </span>
                <StatusLabel size="small" color="blue" class="vps-spec-tag">{{ item.specText }}</StatusLabel>
              </div>
              <div class="vps-info-row">
                <span class="vps-info-label">
                  <EnvironmentOutlined class="info-icon" />
                  IP
                </span>
                <t-typography-text class="vps-info-value" copyable>{{ item.ip }}</t-typography-text>
              </div>
              <div class="vps-info-row">
                <span class="vps-info-label">
                  <CalendarOutlined class="info-icon" />
                  到期
                </span>
                <span class="vps-info-value" :class="{ expiring: isExpiring(item.expire_at) }">
                  {{ formatLocalDateTime(item.expire_at) }}
                </span>
              </div>
              <div v-if="item.destroy_in_days !== undefined && item.destroy_in_days !== null" class="vps-info-row vps-destroy-row">
                <WarningOutlined class="info-icon warning" />
                <span class="vps-info-value destroy-hint">
                  将在 {{ item.destroy_in_days }} 天后自动删除
                </span>
              </div>
            </div>
            <div class="vps-card-actions">
              <t-tooltip content="详情">
                <div class="vps-action-btn" @click.stop="goDetail(item)">
                  <EyeOutlined />
                </div>
              </t-tooltip>
              <t-tooltip content="控制面板">
                <div class="vps-action-btn" @click.stop="openPanel(item)">
                  <ControlOutlined />
                </div>
              </t-tooltip>
              <t-tooltip v-if="emergencyRenewEligible(item)" content="紧急续费">
                <div class="vps-action-btn vps-action-urgent" @click.stop="submitEmergencyRenew(item)">
                  <CalendarOutlined />
                </div>
              </t-tooltip>
              <t-tooltip content="VNC">
                <div class="vps-action-btn" @click.stop="openVnc(item)">
                  <DesktopOutlined />
                </div>
              </t-tooltip>
              <t-tooltip content="更多操作">
                <div class="vps-action-btn vps-action-more" @click.stop="showMobileActions(item)">
                  <MoreOutlined />
                </div>
              </t-tooltip>
            </div>
          </div>
        </div>
        <t-pagination class="instance-pagination" v-if="pagination.total>pagination.pageSize"
          v-model:current="pagination.current" :total="pagination.total" :page-size="pagination.pageSize" :show-page-size="false" />
      </template>
    </ProTable>

    <t-dialog v-model:visible="renewOpen" header="续费 VPS" :width="500" @confirm="submitRenew" :confirm-loading="renewing">
      <NoticeBox
        title="续费说明"
        description="续费将延长 VPS 使用期限，请在到期前完成续费以避免服务中断。"
        theme="info"

        style="margin-bottom: 20px"
      />
      <t-form :data="renewForm" reset-type="initial" label-align="top">
        <t-form-item name="months" label="续费时长">
          <t-input-number v-model="renewForm.months" :min="1" :max="120" style="width: 100%" size="large">
            <template #suffix>个月</template>
          </t-input-number>
        </t-form-item>
        <NoticeBox
          title="金额自动计算"
          :description="`系统将根据月费 ￥${activeRecord?.monthly_price || 0} × ${renewForm.months} 个月自动计算`"
          theme="info"

        />
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="resizeOpen" header="升降配 VPS" :width="560" @confirm="submitResize" :confirm-loading="resizing" :confirm-btn="{ disabled: isExpired(activeRecord) }">
      <t-form :data="resizeForm" reset-type="initial" label-align="top">
        <t-form-item label="目标套餐">
          <t-select v-model="resizeForm.target_package_id" placeholder="选择套餐" size="large" :disabled="!resizeEnabled">
              <t-option :label="pkg.name" v-for="pkg in packageOptions" :key="pkg.id" :value="pkg.id">
                {{ pkg.name }} (￥{{ Number(pkg.monthly_price || 0).toFixed(2) }}/月)
              </t-option>
            </t-select>
          </t-form-item>
        <NoticeBox
          v-if="isSameTargetSelection"
          theme="warning"

          title="不能选择当前套餐"
          style="margin-bottom: 12px"
        />
        <NoticeBox
          v-if="!resizeEnabled"
          theme="warning"

          title="升降配功能已关闭"
          style="margin-bottom: 12px"
        />
        <NoticeBox
          v-if="isExpired(activeRecord)"
          theme="warning"

          title="已到期实例不支持升降配"
          style="margin-bottom: 12px"
        />
        <t-form-item name="schedule_mode" label="执行时间">
          <t-radio-group v-model="resizeForm.schedule_mode">
            <t-radio value="now">立即执行</t-radio>
            <t-radio value="later">指定时间</t-radio>
          </t-radio-group>
        </t-form-item>
        <t-form-item name="scheduled_at" v-if="resizeForm.schedule_mode === 'later'" label="指定时间">
          <CalendarField v-model="resizeForm.scheduled_at" show-time style="width: 100%" placeholder="选择执行时间" />
        </t-form-item>
        <t-form-item>
          <t-switch v-model="resizeForm.reset_addons" />
          <span style="margin-left: 8px">清零附加项（本单差额直接体现）</span>
        </t-form-item>
        <t-row :gutter="16">
          <t-col :span="6">
            <t-form-item name="add_cores" label="CPU 附加">
              <t-input-number v-model="resizeForm.add_cores" :min="addonMin.add_cores" :max="addonMax.add_cores" :step="addonStep.add_cores" :disabled="resizeForm.reset_addons" style="width: 100%" size="large">
                <template #suffix>核</template>
              </t-input-number>
            </t-form-item>
          </t-col>
          <t-col :span="6">
            <t-form-item name="add_mem_gb" label="内存 附加">
              <t-input-number v-model="resizeForm.add_mem_gb" :min="addonMin.add_mem_gb" :max="addonMax.add_mem_gb" :step="addonStep.add_mem_gb" :disabled="resizeForm.reset_addons" style="width: 100%" size="large">
                <template #suffix>GB</template>
              </t-input-number>
            </t-form-item>
          </t-col>
        </t-row>
        <t-row :gutter="16">
          <t-col :span="6">
            <t-form-item name="add_disk_gb" label="磁盘 附加">
              <t-input-number v-model="resizeForm.add_disk_gb" :min="addonMin.add_disk_gb" :max="addonMax.add_disk_gb" :step="addonStep.add_disk_gb" :disabled="resizeForm.reset_addons" style="width: 100%" size="large">
                <template #suffix>GB</template>
              </t-input-number>
            </t-form-item>
          </t-col>
          <t-col :span="6">
            <t-form-item name="add_bw_mbps" label="带宽 附加">
              <t-input-number v-model="resizeForm.add_bw_mbps" :min="addonMin.add_bw_mbps" :max="addonMax.add_bw_mbps" :step="addonStep.add_bw_mbps" :disabled="resizeForm.reset_addons" style="width: 100%" size="large">
                <template #suffix>Mbps</template>
              </t-input-number>
            </t-form-item>
          </t-col>
        </t-row>
        <NoticeBox
          v-if="resizeQuoteLoading"
          theme="info"

          title="正在计算价格..."
          style="margin-top: 8px"
        />
        <NoticeBox
          v-else-if="resizeQuoteError"
          theme="error"

          :title="resizeQuoteError"
          style="margin-top: 8px"
        />
        <NoticeBox
          v-else-if="resizeQuote"
          theme="success"

          style="margin-top: 8px"
        >
          <template #title>
            <span v-if="resizeQuoteAmount >= 0">
              本周期需支付：￥{{ resizeQuoteAmount.toFixed(2) }}
            </span>
            <span v-else>
              本周期差额：-￥{{ Math.abs(resizeQuoteAmount).toFixed(2) }}
            </span>
          </template>
          <template #description>
            <span v-if="resizeQuoteAmount < 0">退款方式以支付渠道为准。</span>
            <span v-else>金额以系统最终计算为准。</span>
          </template>
        </NoticeBox>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="refundOpen" header="申请退款" :width="500" @confirm="submitRefund" :confirm-loading="refunding">
      <NoticeBox
        title="退款说明"
        description="提交退款申请后，管理员将进行审核。审核通过后，退款将退回余额。"
        theme="warning"

        style="margin-bottom: 20px"
      />
      <t-form :data="{ refundReason }" reset-type="initial" label-align="top">
        <t-form-item label="退款原因" required-mark>
          <t-textarea
            v-model="refundReason"
            :autosize="{minRows:4,maxRows:Math.max(12,4)}"
            placeholder="请详细说明退款原因..."
            :maxlength="INPUT_LIMITS.REFUND_REASON"
            show-limit-number
          />
        </t-form-item>
      </t-form>
    </t-dialog>

    <t-drawer :footer="false" v-model:visible="mobileActionsOpen" header="操作" placement="bottom" :size="320">
      <div class="instance-tools">
        <div><div class="action-grid-item" @click="handleMobileAction('detail')"><EyeOutlined class="action-icon" /><span>详情</span></div></div>
        <div><div class="action-grid-item" @click="handleMobileAction('panel')"><ControlOutlined class="action-icon" /><span>面板</span></div></div>
        <div><div class="action-grid-item" @click="handleMobileAction('vnc')"><DesktopOutlined class="action-icon" /><span>VNC</span></div></div>
        <div><div class="action-grid-item" @click="handleMobileAction('start')"><PlayCircleOutlined class="action-icon start" /><span>开机</span></div></div>
        <div><div class="action-grid-item" @click="handleMobileAction('shutdown')"><StopOutlined class="action-icon stop" /><span>关机</span></div></div>
        <div><div class="action-grid-item" @click="handleMobileAction('reboot')"><ReloadOutlined class="action-icon reboot" /><span>重启</span></div></div>
        <div><div class="action-grid-item" @click="handleMobileAction('renew')"><CalendarOutlined class="action-icon renew" /><span>续费</span></div></div>
        <div v-if="emergencyRenewEligible(mobileActionRecord)"><div class="action-grid-item danger" @click="handleMobileAction('urgent-renew')"><CalendarOutlined class="action-icon renew" /><span>紧急续费</span></div></div>
        <div><div class="action-grid-item" @click="handleMobileAction('resize')"><ApartmentOutlined class="action-icon resize" /><span>升降配</span></div></div>
        <div><div class="action-grid-item" @click="handleMobileAction('refresh')"><SyncOutlined class="action-icon" /><span>刷新</span></div></div>
        <div><div class="action-grid-item danger" @click="handleMobileAction('refund')"><RollbackOutlined class="action-icon" /><span>退款</span></div></div>
      </div>
    </t-drawer>
  </div>
</template>
<script setup>
import { vpsSpec } from "@/utils/vpsSpec";
import { Button as TButton } from "tdesign-vue-next";
import { reactive, ref, computed, watch } from "vue";
import FilterBar from "@/components/FilterBar.vue";
import ProTable from "@/components/ProTable.vue";
import VpsStatusTag from "@/components/VpsStatusTag.vue";
import { useRouter } from "vue-router";
import { useVpsStore } from "@/stores/vps";
import { useCatalogStore } from "@/stores/catalog";
import { useAuthStore } from "@/stores/auth";
import { useSiteStore } from "@/stores/site";
import {
  createVpsRenewOrder,
  emergencyRenewVps,
  createVpsResizeOrder,
  quoteVpsResizeOrder,
  rebootVps,
  shutdownVps,
  startVps,
  requestVpsRefund
} from "@/services/user";
import { INPUT_LIMITS } from "@/constants/inputLimits";
import { message, Modal } from "@/ui/feedback";
import dayjs from "dayjs";
import { PlusIcon as PlusOutlined, RefreshIcon as ReloadOutlined, CloudIcon as CloudOutlined, ServerIcon as CloudServerOutlined, LocationIcon as EnvironmentOutlined, InternetIcon as GlobalOutlined, CalendarIcon as CalendarOutlined, BrowseIcon as EyeOutlined, ControlPlatformIcon as ControlOutlined, DesktopIcon as DesktopOutlined, MoreIcon as MoreOutlined, PlayCircleIcon as PlayCircleOutlined, StopIcon as StopOutlined, RelationIcon as ApartmentOutlined, RefreshIcon as SyncOutlined, RollbackIcon as RollbackOutlined, TimeIcon as ClockCircleOutlined, ErrorTriangleIcon as WarningOutlined, UserBusinessIcon as IdcardOutlined } from "tdesign-icons-vue-next";

const router = useRouter();
const store = useVpsStore();
const auth = useAuthStore();
const catalog = useCatalogStore();
const site = useSiteStore();

const display = ref("grid");
const updateFilters = (value) => {
  Object.assign(filters, {region:"",expire_days:""}, value);
  pagination.current=1;
};
const filters = reactive({
  keyword: "",
  status: undefined,
  range: [],
  region: "",
  expire_days: ""
});

const statusOptions = [
  { label: "运行中", value: "running" },
  { label: "已关机", value: "stopped" },
  { label: "锁定", value: "locked" },
  { label: "已到期", value: "expired_locked" },
  { label: "开通中", value: "provisioning" },
  { label: "重装系统中", value: "reinstalling" },
  { label: "重装系统失败", value: "reinstall_failed" },
  { label: "创建失败", value: "failed" },
  { label: "删除中", value: "deleting" }
];

const statusTabs = [
  { label: "运行中", value: "running" },
  { label: "已关机", value: "stopped" },
  { label: "锁定", value: "locked" },
  { label: "已到期", value: "expired_locked" },
  { label: "重装中", value: "reinstalling" }
];

const loading = computed(() => store.loading);
const pagination = reactive({ current: 1, pageSize: 10, total: 0, showSizeChanger: true });

const columns = [
  { title: "实例", dataIndex: "name", key: "name", width: 200 },
  { title: "地区/线路", dataIndex: "regionLine", key: "regionLine", width: 150 },
  { title: "配置", dataIndex: "spec", key: "spec", width: 200 },
  { title: "IP地址", dataIndex: "ip", key: "ip", width: 140 },
  { title: "状态", dataIndex: "status", key: "status", width: 100 },
  { title: "到期时间", dataIndex: "expire_at", key: "expire_at", width: 170 },
  { title: "操作", key: "action", width: 160, fixed: "right" }
];

const parseJson = (input) => {
  if (!input) return {};
  if (typeof input === "string") {
    try {
      return JSON.parse(input);
    } catch {
      return {};
    }
  }
  return input;
};

const getSettingBool = (key) => {
  const raw = site.settings?.[key];
  if (raw === undefined || raw === null || raw === "") return undefined;
  if (typeof raw === "boolean") return raw;
  const normalized = String(raw).trim().toLowerCase();
  if (["true", "1", "yes", "on"].includes(normalized)) return true;
  if (["false", "0", "no", "off"].includes(normalized)) return false;
  return undefined;
};

const formatSpec = ({ cpu, memory_gb: mem, disk_gb: disk, bandwidth_mbps: bw }) => {
  const parts = [`CPU ${cpu}核`, `内存 ${mem}G`, `磁盘 ${disk}G`];
  if (bw != null) parts.push(`带宽 ${bw}M`);
  return parts.join(" / ");
};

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

const dataSource = computed(() => {
  let items = store.items.map((row) => {
    const access = parseJson(row.access_info ?? row.AccessInfo ?? row.access_info_json ?? row.AccessInfoJSON);
    const ip = access.remote_ip ?? access.ip ?? access.public_ip ?? access.ipv4 ?? access.Ip ?? "-";
    const region = row.region ?? row.Region ?? "-";
    const line = row.line ?? row.Line ?? row.line_name ?? row.LineName ?? access.line ?? "";
    const specFields = vpsSpec(row);
    const rawStatus = row.status ?? row.Status ?? "";
    const rawAutomationState = row.automation_state ?? row.AutomationState ?? null;
    const baseStatus =
      rawAutomationState !== null && rawAutomationState !== undefined
        ? statusFromAutomation(rawAutomationState)
        : rawStatus;
    const resolvedStatus = shouldShowExpiredLocked(row, baseStatus) ? "expired_locked" : baseStatus;
      return {
        id: row.id ?? row.ID,
        name: row.name ?? row.Name,
        regionLine: line ? `${region}/${line}` : region,
          status: resolvedStatus,
          expire_at: row.expire_at ?? row.ExpireAt,
          destroy_in_days: row.destroy_in_days ?? row.DestroyInDays,
          last_emergency_renew_at: row.last_emergency_renew_at ?? row.LastEmergencyRenewAt ?? null,
          package_id: row.package_id ?? row.PackageID ?? 0,
        spec_raw: row.spec ?? row.Spec ?? row.spec_json ?? row.SpecJSON,
        ...specFields,
        specText: formatSpec(specFields),
        ip,
      monthly_price: row.monthly_price ?? row.MonthlyPrice ?? 0
    };
  });

  if (filters.keyword) {
    const key = filters.keyword.trim().toLowerCase();
    items = items.filter((item) =>
      String(item.id).includes(key) ||
      String(item.name || "").toLowerCase().includes(key) ||
      String(item.ip || "").toLowerCase().includes(key)
    );
  }
  if (filters.status) {
    items = items.filter((item) => item.status === filters.status);
  }
  if (filters.region) {
    items = items.filter((item) => String(item.regionLine || "").includes(filters.region));
  }
  if (filters.expire_days) {
    const days = Number(filters.expire_days);
    if (!Number.isNaN(days)) {
      const now = Date.now();
      items = items.filter((item) => {
        const expire = new Date(item.expire_at).getTime();
        if (Number.isNaN(expire)) return false;
        const diff = Math.ceil((expire - now) / (24 * 3600 * 1000));
        return diff <= days;
      });
    }
  }

  return items;
});
watch(()=>dataSource.value.length, length=>{
  pagination.total = length;
  pagination.current = Math.min(pagination.current, Math.max(1,Math.ceil(length/pagination.pageSize)));
}, {immediate:true});
const pageItems = computed(()=>dataSource.value.slice((pagination.current-1)*pagination.pageSize,pagination.current*pagination.pageSize));

const currentAddons = computed(() => {
  const spec = parseJson(activeRecord.value?.spec_raw);
  return {
    add_cores: Number(spec?.add_cores ?? spec?.AddCores ?? 0),
    add_mem_gb: Number(spec?.add_mem_gb ?? spec?.AddMemGB ?? 0),
    add_disk_gb: Number(spec?.add_disk_gb ?? spec?.AddDiskGB ?? 0),
    add_bw_mbps: Number(spec?.add_bw_mbps ?? spec?.AddBWMbps ?? 0)
  };
});

const currentPackage = computed(() => {
  const id = activeRecord.value?.package_id;
  if (!id) return null;
  return catalog.packages.find((pkg) => String(pkg.id) === String(id)) || null;
});

const currentPlanGroup = computed(() => {
  if (!currentPackage.value) return null;
  const groupId = currentPackage.value.plan_group_id ?? currentPackage.value.planGroupId ?? currentPackage.value.PlanGroupID;
  return catalog.planGroups.find((g) => String(g.id) === String(groupId)) || null;
});

const packageOptions = computed(() => {
  if (!currentPlanGroup.value) return [];
  const groupId = currentPlanGroup.value.id ?? currentPlanGroup.value.ID;
  return catalog.packages
    .filter((pkg) => {
      const pkgGroup = pkg.plan_group_id ?? pkg.planGroupId ?? pkg.PlanGroupID;
      if (String(pkgGroup) !== String(groupId)) return false;
      if (pkg.active === false || pkg.visible === false) return false;
      return true;
    })
    .sort((a, b) => Number(a.monthly_price || 0) - Number(b.monthly_price || 0));
});

const resizeEnabled = computed(() => getSettingBool("resize_enabled") !== false);

const supportsScheduledResize = computed(() => {
  const byKey =
    getSettingBool("resize_scheduled_enabled") ??
    getSettingBool("resize_schedule_enabled") ??
    getSettingBool("resize_scheduled");
  return byKey === true;
});

const normalizePackageSpec = (pkg) => ({
  cpu: Number(pkg?.cores ?? pkg?.cpu ?? pkg?.CPU ?? pkg?.Cores ?? 0),
  memory_gb: Number(pkg?.memory_gb ?? pkg?.mem_gb ?? pkg?.MemoryGB ?? 0),
  disk_gb: Number(pkg?.disk_gb ?? pkg?.DiskGB ?? 0),
  bandwidth_mbps: Number(pkg?.bandwidth_mbps ?? pkg?.BandwidthMB ?? pkg?.bandwidth ?? 0)
});

const currentSpecForCompare = computed(() => {
  const fallback = {
    cpu: Number(activeRecord.value?.cpu || 0),
    memory_gb: Number(activeRecord.value?.memory_gb || 0),
    disk_gb: Number(activeRecord.value?.disk_gb || 0),
    bandwidth_mbps: Number(activeRecord.value?.bandwidth_mbps || 0)
  };
  if (!currentPackage.value) return fallback;
  const fromPackage = normalizePackageSpec(currentPackage.value);
  const hasSpec = Object.values(fromPackage).some((val) => Number(val) > 0);
  return hasSpec ? fromPackage : fallback;
});

const isSamePackageOption = (pkg) => {
  if (!pkg) return false;
  if (currentPackage.value?.id && String(pkg.id) === String(currentPackage.value.id)) return true;
  const pkgProduct = pkg.product_id ?? pkg.ProductID;
  const currentProduct = currentPackage.value?.product_id ?? currentPackage.value?.ProductID;
  if (pkgProduct && currentProduct && String(pkgProduct) === String(currentProduct)) return true;
  const pkgSpec = normalizePackageSpec(pkg);
  const currentSpec = currentSpecForCompare.value;
  return (
    pkgSpec.cpu === currentSpec.cpu &&
    pkgSpec.memory_gb === currentSpec.memory_gb &&
    pkgSpec.disk_gb === currentSpec.disk_gb &&
    pkgSpec.bandwidth_mbps === currentSpec.bandwidth_mbps
  );
};

  const isSameAddonsSelection = computed(() => {
    const current = currentAddons.value;
    return (
      Number(resizeForm.add_cores || 0) === Number(current.add_cores || 0) &&
      Number(resizeForm.add_mem_gb || 0) === Number(current.add_mem_gb || 0) &&
      Number(resizeForm.add_disk_gb || 0) === Number(current.add_disk_gb || 0) &&
      Number(resizeForm.add_bw_mbps || 0) === Number(current.add_bw_mbps || 0)
    );
  });

  const isSameTargetSelection = computed(() => {
    if (!resizeForm.target_package_id) return false;
    const target = packageOptions.value.find((pkg) => String(pkg.id) === String(resizeForm.target_package_id));
    return target ? isSamePackageOption(target) && isSameAddonsSelection.value : false;
  });

const addonMin = computed(() => ({
  add_cores: 0,
  add_mem_gb: 0,
  add_disk_gb: 0,
  add_bw_mbps: 0
}));

const addonMax = computed(() => {
  const group = currentPlanGroup.value || {};
  return {
    add_cores: group.add_core_max ?? 64,
    add_mem_gb: group.add_mem_max ?? 256,
    add_disk_gb: group.add_disk_max ?? 2000,
    add_bw_mbps: group.add_bw_max ?? 1000
  };
});

const addonStep = computed(() => {
  const group = currentPlanGroup.value || {};
  return {
    add_cores: group.add_core_step ?? 1,
    add_mem_gb: group.add_mem_step ?? 1,
    add_disk_gb: group.add_disk_step ?? 10,
    add_bw_mbps: group.add_bw_step ?? 10
  };
});

const stats = computed(() => {
  const items = store.items || [];
  const mapStatus = (row) => {
    const rawStatus = row.status ?? row.Status ?? "";
    const rawAutomationState = row.automation_state ?? row.AutomationState ?? null;
    return rawAutomationState !== null && rawAutomationState !== undefined
      ? statusFromAutomation(rawAutomationState)
      : rawStatus;
  };
  const running = items.filter((i) => mapStatus(i) === "running").length;
  const stopped = items.filter((i) => mapStatus(i) === "stopped").length;
  const provisioning = items.filter((i) => mapStatus(i) === "provisioning").length;
  const now = Date.now();
  const expiring = items.filter((i) => {
    const expire = new Date(i.expire_at ?? i.ExpireAt).getTime();
    if (Number.isNaN(expire)) return false;
    const diff = Math.ceil((expire - now) / (24 * 3600 * 1000));
    return diff <= 7 && diff > 0;
  }).length;
  return { running, stopped, provisioning, expiring };
});

const isExpiring = (dateStr) => {
  if (!dateStr) return false;
  const expire = new Date(dateStr).getTime();
  if (Number.isNaN(expire)) return false;
  const diff = Math.ceil((expire - Date.now()) / (24 * 3600 * 1000));
  return diff <= 7 && diff > 0;
};

const formatLocalDateTime = (value) => {
  if (!value) return "-";
  const dt = new Date(value);
  if (Number.isNaN(dt.getTime())) return String(value);
  return dt.toLocaleString("zh-CN", { hour12: false });
};

const emergencyRenewPolicy = computed(() => {
  const settings = site.settings || {};
  const enabledValue = settings.emergency_renew_enabled;
  const enabled =
    enabledValue === undefined ||
    enabledValue === null ||
    (typeof enabledValue === "string"
      ? enabledValue.toLowerCase() !== "false" && enabledValue !== "0"
      : enabledValue !== false);
  let windowDays = Number.parseInt(settings.emergency_renew_window_days ?? "7", 10);
  let intervalHours = Number.parseInt(settings.emergency_renew_interval_hours ?? "720", 10);
  if (!Number.isFinite(windowDays)) windowDays = 7;
  if (!Number.isFinite(intervalHours)) intervalHours = 720;
  if (windowDays < 0) windowDays = 0;
  if (intervalHours <= 0) intervalHours = 24;
  return {
    enabled,
    windowDays,
    intervalHours
  };
});

const emergencyRenewEligible = (record) => {
  if (!record?.expire_at) return false;
  if (!emergencyRenewPolicy.value.enabled) return false;
  const now = dayjs();
  const expire = dayjs(record.expire_at);
  if (expire.isBefore(now)) return false;
  const windowDays = emergencyRenewPolicy.value.windowDays;
  if (windowDays > 0) {
    const windowStart = expire.subtract(windowDays, "day");
    if (now.isBefore(windowStart)) return false;
  }
  if (record.last_emergency_renew_at) {
    const lastAt = dayjs(record.last_emergency_renew_at);
    const intervalHours = emergencyRenewPolicy.value.intervalHours;
    if (intervalHours > 0 && now.diff(lastAt, "hour", true) < intervalHours) return false;
  }
  return true;
};

const fetchData = () => {
  store.fetchVps();
};

const onTableChange = (pager) => {
  pagination.current = pager.current;
  pagination.pageSize = pager.pageSize;
};

const exportCsv = () => {
  const csv = "id,name,status\n" + dataSource.value.map((i) => `${i.id},${i.name},${i.status}`).join("\n");
  const blob = new Blob([csv], { type: "text/csv;charset=utf-8;" });
  const link = document.createElement("a");
  link.href = URL.createObjectURL(blob);
  link.download = "vps.csv";
  link.click();
};

const goDetail = (record) => router.push(`/console/vps/${record.id}`);
const goBuy = () => router.push("/console/buy");

const base = import.meta.env.VITE_API_BASE || "";

const openPanel = (record) => {
  const token = auth.token;
  const query = token ? `?token=${encodeURIComponent(token)}` : "";
  window.open(`${base}/api/v1/vps/${record.id}/panel${query}`, "_blank");
};

const openVnc = (record) => {
  const token = auth.token;
  const query = token ? `?token=${encodeURIComponent(token)}` : "";
  window.open(`${base}/api/v1/vps/${record.id}/vnc${query}`, "_blank");
};

const refresh = async (record) => {
  await store.refresh(record.id);
  message.success("已刷新");
};

const start = async (record) => {
  await startVps(record.id);
  message.success("已触发开机");
  fetchData();
};

const shutdown = async (record) => {
  await shutdownVps(record.id);
  message.success("已触发关机");
  fetchData();
};

const reboot = async (record) => {
  await rebootVps(record.id);
  message.success("已触发重启");
  fetchData();
};

const renewOpen = ref(false);
const resizeOpen = ref(false);
const refundOpen = ref(false);
const renewing = ref(false);
const resizing = ref(false);
const refunding = ref(false);
const resizeQuote = ref(null);
const resizeQuoteLoading = ref(false);
const resizeQuoteError = ref("");
const activeRecord = ref(null);
const renewForm = reactive({ months: 1 });
const resizeForm = reactive({
  add_cores: 0,
  add_mem_gb: 0,
  add_disk_gb: 0,
  add_bw_mbps: 0,
  target_package_id: null,
  reset_addons: false,
  schedule_mode: "now",
  scheduled_at: null
});
const refundReason = ref("");

const openRenew = (record) => {
  activeRecord.value = record;
  renewForm.months = 1;
  renewOpen.value = true;
};

const submitRenew = async () => {
  if (!activeRecord.value) return;
  renewing.value = true;
  try {
    await createVpsRenewOrder(activeRecord.value.id, { duration_months: renewForm.months });
    message.success("已生成续费订单");
    renewOpen.value = false;
  } catch (e) {
    const status = e?.response?.status;
    const errorText = e?.response?.data?.error || "续费失败";
    if (status === 409) {
      Modal.confirm({
        title: "已有待处理续费订单",
        content: errorText,
        okText: "去订单列表",
        cancelText: "我知道了",
        onOk: () => router.push("/console/orders")
      });
      return;
    }
    message.error(errorText);
  } finally {
    renewing.value = false;
  }
};

const submitEmergencyRenew = (record) => {
  if (!record?.id) return;
  Modal.confirm({
    title: "紧急续费确认",
    content: "紧急续费将按系统策略续费固定天数，确认继续？",
    okText: "确认",
    cancelText: "取消",
    async onOk() {
      try {
        await emergencyRenewVps(record.id);
        message.success("紧急续费已提交");
        await store.fetchVps();
      } catch (err) {
        message.error(err.response?.data?.error || "紧急续费失败");
      }
    }
  });
};

const openResize = (record) => {
  if (isExpired(record)) {
    message.warning("已到期实例不支持升降配");
    return;
  }
  activeRecord.value = record;
  resizeForm.add_cores = currentAddons.value.add_cores;
  resizeForm.add_mem_gb = currentAddons.value.add_mem_gb;
  resizeForm.add_disk_gb = currentAddons.value.add_disk_gb;
  resizeForm.add_bw_mbps = currentAddons.value.add_bw_mbps;
  resizeForm.target_package_id = currentPackage.value?.id ?? null;
  resizeForm.reset_addons = false;
  resizeForm.schedule_mode = "now";
  resizeForm.scheduled_at = null;
  resizeQuote.value = null;
  resizeQuoteError.value = "";
  resizeOpen.value = true;
  scheduleResizeQuote();
};

const resizeQuoteAmount = computed(() => {
  const raw = resizeQuote.value?.charge_amount ?? resizeQuote.value?.chargeAmount ?? 0;
  return Number(raw || 0);
});

const buildResizePayload = () => {
  const spec = resizeForm.reset_addons
    ? { add_cores: 0, add_mem_gb: 0, add_disk_gb: 0, add_bw_mbps: 0 }
    : {
        add_cores: resizeForm.add_cores,
        add_mem_gb: resizeForm.add_mem_gb,
        add_disk_gb: resizeForm.add_disk_gb,
        add_bw_mbps: resizeForm.add_bw_mbps
      };
  const payload = {
    target_package_id: resizeForm.target_package_id,
    reset_addons: resizeForm.reset_addons,
    spec
  };
  if (resizeForm.schedule_mode === "later" && resizeForm.scheduled_at) {
    const scheduled = dayjs(resizeForm.scheduled_at);
    if (scheduled.isValid()) {
      payload.scheduled_at = scheduled.toISOString();
    }
  }
  return payload;
};

const buildResizeQuotePayload = () => {
  const spec = resizeForm.reset_addons
    ? { add_cores: 0, add_mem_gb: 0, add_disk_gb: 0, add_bw_mbps: 0 }
    : {
        add_cores: resizeForm.add_cores,
        add_mem_gb: resizeForm.add_mem_gb,
        add_disk_gb: resizeForm.add_disk_gb,
        add_bw_mbps: resizeForm.add_bw_mbps
      };
  return {
    target_package_id: resizeForm.target_package_id,
    reset_addons: resizeForm.reset_addons,
    spec
  };
};

const fetchResizeQuote = async () => {
  if (!resizeEnabled.value) {
    resizeQuote.value = null;
    resizeQuoteError.value = "升降配功能已关闭";
    return;
  }
  if (!resizeForm.target_package_id || isSameTargetSelection.value) {
    resizeQuote.value = null;
    resizeQuoteError.value = "";
    return;
  }
  resizeQuoteLoading.value = true;
  resizeQuoteError.value = "";
  try {
    const res = await quoteVpsResizeOrder(activeRecord.value.id, buildResizeQuotePayload());
    resizeQuote.value = res.data?.quote ?? res.data;
  } catch (e) {
    const status = e?.response?.status;
    const errorText = e?.response?.data?.error || "升降配失败";
    resizeQuote.value = null;
    if (status === 409) {
      resizeQuoteError.value = "已有进行中的升降配任务/订单";
      return;
    }
    resizeQuoteError.value = errorText;
  } finally {
    resizeQuoteLoading.value = false;
  }
};

let resizeQuoteTimer;
const scheduleResizeQuote = () => {
  if (resizeQuoteTimer) clearTimeout(resizeQuoteTimer);
  resizeQuoteTimer = setTimeout(() => {
    if (!activeRecord.value) return;
    void fetchResizeQuote();
  }, 300);
};

const submitResize = async () => {
  if (!activeRecord.value) return;
  if (isExpired(activeRecord.value)) {
    message.warning("已到期实例不支持升降配");
    return;
  }
  if (!resizeEnabled.value) {
    message.error("升降配功能已关闭");
    return;
  }
  if (!resizeForm.target_package_id) {
    message.warning("暂无可用套餐");
    return;
  }
  if (isSameTargetSelection.value) {
    message.warning("不能选择当前套餐");
    return;
  }
  if (resizeForm.schedule_mode === "later") {
    if (!resizeForm.scheduled_at) {
      message.warning("请选择执行时间");
      return;
    }
    const scheduled = dayjs(resizeForm.scheduled_at);
    if (!scheduled.isValid()) {
      message.warning("执行时间格式不正确");
      return;
    }
    if (scheduled.isBefore(dayjs())) {
      message.warning("执行时间需要晚于当前时间");
      return;
    }
  }
  resizing.value = true;
  try {
    const payload = buildResizePayload();
    await createVpsResizeOrder(activeRecord.value.id, payload);
    message.success("已生成改配订单");
    resizeOpen.value = false;
  } catch (e) {
    const status = e?.response?.status;
    const errorText = e?.response?.data?.error || "升降配失败";
    if (status === 409) {
      Modal.confirm({
        title: "已有进行中的升降配任务/订单",
        content: errorText,
        okText: "去订单列表",
        cancelText: "我知道了",
        onOk: () => router.push("/console/orders")
      });
    } else {
      message.error(errorText);
    }
  } finally {
    resizing.value = false;
  }
};

const openRefund = (record) => {
  activeRecord.value = record;
  refundReason.value = "";
  refundOpen.value = true;
};

const submitRefund = async () => {
  if (refunding.value) return;
  if (!refundReason.value.trim()) {
    message.warning("请填写退款原因");
    return;
  }
  if (String(refundReason.value || "").length > INPUT_LIMITS.REFUND_REASON) {
    message.warning(`退款原因长度不能超过 ${INPUT_LIMITS.REFUND_REASON} 个字符`);
    return;
  }
  refunding.value = true;
  try {
    const res = await requestVpsRefund(activeRecord.value.id, { reason: refundReason.value });
    const orderId = res?.data?.order?.id ?? res?.data?.order?.ID;
    if (orderId) {
      message.success("已提交退款申请，订单ID: " + orderId);
    } else {
      message.success("已提交退款申请");
    }
    refundOpen.value = false;
  } catch (e) {
    message.error(e?.response?.data?.error || e?.response?.data?.message || e?.message || "提交失败");
  } finally {
    refunding.value = false;
  }
};

const mobileActionsOpen = ref(false);
const mobileActionRecord = ref(null);

const showMobileActions = (record) => {
  mobileActionRecord.value = record;
  mobileActionsOpen.value = true;
};

const handleMobileAction = (action) => {
  const record = mobileActionRecord.value;
  if (!record) return;
  mobileActionsOpen.value = false;

    switch (action) {
      case "detail":
        goDetail(record);
        break;
      case "panel":
        openPanel(record);
        break;
      case "vnc":
        openVnc(record);
        break;
      case "start":
        start(record);
        break;
      case "shutdown":
        shutdown(record);
        break;
      case "reboot":
        reboot(record);
        break;
      case "renew":
        openRenew(record);
        break;
      case "urgent-renew":
        submitEmergencyRenew(record);
        break;
      case "resize":
        openResize(record);
        break;
      case "refresh":
        refresh(record);
        break;
      case "refund":
      openRefund(record);
      break;
  }
};

watch(
  () => [
    resizeForm.target_package_id,
    resizeForm.add_cores,
    resizeForm.add_mem_gb,
    resizeForm.add_disk_gb,
    resizeForm.add_bw_mbps,
    resizeForm.reset_addons
  ],
  () => {
    if (!resizeOpen.value) return;
    scheduleResizeQuote();
  }
);

watch(
  () => resizeOpen.value,
  (open) => {
    if (open) return;
    if (resizeQuoteTimer) clearTimeout(resizeQuoteTimer);
    resizeQuoteTimer = null;
    resizeQuote.value = null;
    resizeQuoteError.value = "";
  }
);

fetchData();
if (!catalog.packages.length || !catalog.planGroups.length) {
  catalog.fetchCatalog();
}
</script>
<style scoped>
.instance-toolbar,.stats-container{display:flex;gap:12px;align-items:center;margin-bottom:14px;background:var(--xh-surface);padding:16px;border-radius:3px;flex-wrap:wrap}
.instance-toolbar .t-radio-group{margin-left:auto}
.instance-pagination{margin-top:14px}
.stats-container{display:grid;grid-template-columns:repeat(4,minmax(0,1fr))}
.stat-card{display:flex;gap:16px;justify-content:center;align-items:center}
.stat-card + .stat-card{border-left:1px solid var(--xh-line)}
.stat-icon-wrapper{font-size:22px;color:#1268ee}
.stat-running .stat-icon-wrapper{color:#078c6a}
.stat-expiring .stat-icon-wrapper{color:#d46b08}
.stat-stopped .stat-icon-wrapper{color:#75859d}
.stat-label{color:var(--text-secondary);font-size:13px}
.stat-value{font-size:23px;font-weight:600}
.instance-tools{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:8px}
.vps-list-page :deep(.filter-bar){display:flex;align-items:center;gap:8px;flex-wrap:wrap}
.vps-list-page :deep(.status-tabs){max-width:100%;overflow-x:auto}
.vps-list-page :deep(.card){margin-bottom:12px}
/* Table Styles */
:deep(.t-table) {
  background: transparent;
}

:deep(.t-table__content) {
  border-radius: 12px;
  overflow: hidden;
}

:deep(thead > tr > th) {
  background: linear-gradient(180deg, #fafbfc 0%, #f5f7fa 100%);
  font-weight: 600;
  font-size: 13px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  padding: 16px;
  border-bottom: 2px solid #e8ecf1;
}

:deep(tbody > tr) {
  transition: all 0.2s ease;
}

:deep(tbody > tr:hover) {
  background: #f8fafd !important;
  transform: scale(1.002);
}

:deep(tbody > tr > td) {
  padding: 14px 16px;
  border-bottom: 1px solid #f0f2f5;
}

/* Name Cell */
.name-cell {
  display: flex;
  align-items: center;
  gap: 12px;
}

.name-icon {
  font-size: 22px;
  color: var(--primary);
  padding: 6px;
  background: linear-gradient(135deg, #e6f4ff 0%, #bae0ff 100%);
  border-radius: 8px;
}

.name-text {
  font-weight: 600;
  color: var(--text);
  font-size: 14px;
}

.name-id {
  font-size: 11px;
  color: var(--text3);
  font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, monospace;
  margin-top: 2px;
}

/* Expiring Status */
.expiring {
  color: #ff4d4f;
  font-weight: 600;
  animation: pulse-warning 2s ease-in-out infinite;
}

@keyframes pulse-warning {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.7; }
}

.destroy-hint {
  font-size: 11px;
  color: #ff4d4f;
  background: #fff1f0;
  padding: 2px 8px;
  border-radius: 4px;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-weight: 500;
}

/* Mobile Cards */
.vps-mobile-list {
 display:grid;grid-template-columns:repeat(auto-fit,minmax(min(310px,100%),1fr));gap:14px;
}
.vps-mobile-card {
 min-width:0;cursor:pointer;border:1px solid var(--xh-line);border-radius:4px;background:var(--xh-surface);
}
.vps-mobile-card:hover {border-color:#85b9ff;box-shadow:0 4px 18px #165bb414}
.vps-card-title {min-width:0}
.vps-mobile-list .vps-info-value,.vps-mobile-list .vps-spec-tag {min-width:0;white-space:normal;overflow-wrap:anywhere}
.vps-card-name {text-overflow:ellipsis;overflow:hidden;white-space:nowrap}
.vps-card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 16px 12px;
  background: linear-gradient(180deg, #fafbfc 0%, #ffffff 100%);
  border-bottom: 1px solid #f0f2f5;
}

.vps-card-title {
  display: flex;
  align-items: center;
  gap: 10px;
}

.vps-card-icon {
  font-size: 24px;
  color: var(--primary);
}

.vps-card-name {
  font-weight: 600;
  font-size: 15px;
  color: var(--text);
}

.vps-card-body {
  padding: 12px 16px;
}

.vps-info-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 0;
  border-bottom: 1px solid #f5f7fa;
}

.vps-info-row:last-child {
  border-bottom: none;
}

.vps-info-label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--text3);
  font-weight: 500;
}

.info-icon {
  font-size: 14px;
  color: var(--text2);
}

.info-icon.warning {
  color: #ff4d4f;
}

.vps-info-value {
  font-size: 13px;
  color: var(--text);
  font-weight: 500;
}

.vps-spec-tag {
  font-weight: 500;
  border-radius: 6px;
}

.vps-destroy-row {
  background: #fff1f0;
  margin: 8px -16px -12px;
  padding: 10px 16px !important;
  border-radius: 0 0 12px 12px;
  border-bottom: none !important;
}

.vps-card-actions {
  display: flex;
  border-top: 1px solid #f0f2f5;
  background: #fafbfc;
}

.vps-action-btn {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 14px;
  color: var(--text2);
  font-size: 18px;
  transition: all 0.2s ease;
  border-right: 1px solid #f0f2f5;
}

.vps-action-btn:last-child {
  border-right: none;
}

.vps-action-btn:hover {
  background: #e6f7ff;
  color: var(--primary);
}

.vps-action-urgent {
  color: #ff4d4f;
}

.vps-action-urgent:hover {
  background: #fff1f0;
  color: #cf1322;
}

.urgent-renew-btn {
  height: 28px;
  padding: 0 10px;
}

.vps-action-more:hover {
  background: #f0f2f5;
  color: var(--text);
}

/* Action Grid in Drawer */
.action-grid-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 16px;
  background: linear-gradient(135deg, #f7f8fa 0%, #f0f2f5 100%);
  border-radius: 12px;
  cursor: pointer;
  font-size: 12px;
  font-weight: 500;
  color: var(--text2);
  transition: all 0.3s ease;
  border: 1px solid transparent;
}

.action-grid-item:hover {
  background: linear-gradient(135deg, #e6f7ff 0%, #bae0ff 100%);
  color: var(--primary);
  border-color: #91caff;
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(22, 119, 255, 0.15);
}

.action-grid-item.danger {
  color: #ff4d4f;
}

.action-grid-item.danger:hover {
  background: linear-gradient(135deg, #fff1f0 0%, #ffccc7 100%);
  border-color: #ff7875;
  box-shadow: 0 4px 12px rgba(255, 77, 79, 0.15);
}

.action-icon {
  font-size: 22px;
}

.action-icon.start {
  color: #52c41a;
}

.action-icon.stop {
  color: #8c8c8c;
}

.action-icon.reboot {
  color: #faad14;
}

.action-icon.renew {
  color: #1677ff;
}

.action-icon.resize {
  color: #722ed1;
}

/* Modal Styles */
:deep(.t-dialog) {
  border-radius: 16px;
  overflow: hidden;
}

:deep(.t-dialog__header) {
  background: linear-gradient(135deg, #f7f8fa 0%, #f0f2f5 100%);
  border-bottom: 1px solid #e8ecf1;
  padding: 20px 24px;
}

:deep(.t-dialog__header-content) {
  font-weight: 600;
  font-size: 16px;
  color: var(--text);
}

:deep(.t-dialog__body) {
  padding: 24px;
}

:deep(.t-dialog__footer) {
  border-top: 1px solid #f0f2f5;
  padding: 16px 24px;
}

/* Responsive */
@media(max-width:767px){
 .instance-toolbar{padding:12px}
 .instance-toolbar .t-radio-group {display:none}
 .stats-container{padding:10px 2px;gap:0}
 .stat-card {text-align:center}
 .stat-icon-wrapper{display:none}
 .stat-value{font-size:18px}
 .stat-label{font-size:12px}
 .instance-tools .action-grid-item{padding:12px 0}
}
</style>
