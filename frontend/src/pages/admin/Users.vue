<template>
  <div class="page">
    <div class="page-header">
      <div>
        <div class="page-title">用户管理<InfoHint label="页面说明" text="管理用户账号与状态" /></div>
      </div>
      <div class="page-header-actions">
        <t-button theme="primary" variant="base"  @click="openCreate">创建用户</t-button>
      </div>
    </div>

    <FilterBar
      :filters="filters"
      @update:filters="value => Object.assign(filters, value)"
      placeholder="本页关键词搜索"
      :status-options="statusOptions"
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
        <template v-if="column.key === 'avatar'">
          <AccountAvatar :account="record" />
        </template>
        <template v-else-if="column.key === 'status'">
          <StatusTag :status="record.status" />
        </template>
        <template v-else-if="column.key === 'action'">
          <t-space>
            <t-button theme="primary" variant="text"  @click="openDetail(record)">详情</t-button>
            <t-button theme="primary" variant="text"  @click="openEdit(record)">编辑</t-button>
            <t-button theme="primary" variant="text"  @click="loginAsUser(record)">以此用户登录</t-button>
            <t-button theme="primary" variant="text"  @click="toggle(record)">禁用/启用</t-button>
            <t-button theme="danger" variant="text"   @click="openReset(record)">重置密码</t-button>
          </t-space>
        </template>
      </template>
    </ProTable>

    <t-dialog v-model:visible="createOpen" header="创建用户" @confirm="create">
      <t-form :data="createForm" reset-type="initial" label-align="top">
        <t-form-item name="username" label="用户名">
          <t-input v-model="createForm.username" :maxlength="INPUT_LIMITS.USERNAME" />
        </t-form-item>
        <t-form-item name="email" label="邮箱">
          <t-input v-model="createForm.email" :maxlength="INPUT_LIMITS.EMAIL" />
        </t-form-item>
        <t-form-item name="password" label="密码">
          <t-input type="password" v-model="createForm.password" :maxlength="INPUT_LIMITS.PASSWORD" />
        </t-form-item>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="resetOpen" header="重置密码" @confirm="submitReset">
      <t-input type="password" v-model="resetPassword" placeholder="输入新密码" :maxlength="INPUT_LIMITS.PASSWORD" />
    </t-dialog>

    <t-dialog v-model:visible="editOpen" header="编辑用户" @confirm="submitEdit">
      <t-form :data="editForm" reset-type="initial" label-align="top">
        <t-form-item name="username" label="用户名">
          <t-input v-model="editForm.username" :maxlength="INPUT_LIMITS.USERNAME" />
        </t-form-item>
        <t-form-item name="email" label="邮箱">
          <t-input v-model="editForm.email" :maxlength="INPUT_LIMITS.EMAIL" />
        </t-form-item>
        <t-form-item name="qq" label="QQ">
          <t-input v-model="editForm.qq" :maxlength="INPUT_LIMITS.QQ" />
        </t-form-item>
        <t-form-item name="avatar" label="头像 URL">
          <t-input v-model="editForm.avatar" placeholder="可选" :maxlength="INPUT_LIMITS.URL" />
        </t-form-item>
        <t-form-item name="status" label="状态">
          <t-select v-model="editForm.status">
            <t-option label="active" value="active">active</t-option>
            <t-option label="blocked" value="blocked">blocked</t-option>
          </t-select>
        </t-form-item>
        <t-form-item label="用户组">
          <t-select v-model="editForm.user_tier_group_id" clearable placeholder="请选择用户组">
            <t-option :label="String(g.name)" v-for="g in tierGroups" :key="g.id" :value="g.id">
              {{ g.name }}
            </t-option>
          </t-select>
        </t-form-item>
        <t-form-item name="user_tier_expire_at" label="用户组到期时间">
          <CalendarField
            v-model="editForm.user_tier_expire_at"
            show-time
            style="width: 100%"
            placeholder="为空表示无限"
          />
        </t-form-item>
        <t-divider />
        <t-form-item label="实名认证状态">
          <t-space align="start" :size="12">
            <t-select v-model="realnameStatus" placeholder="选择实名状态" style="width: 160px">
              <t-option label="待审核" value="pending">待审核</t-option>
              <t-option label="已通过" value="verified">已通过</t-option>
              <t-option label="未通过" value="failed">未通过</t-option>
            </t-select>
            <t-input v-model="realnameReason" placeholder="审核备注（可选）" style="width: 220px" :maxlength="INPUT_LIMITS.REVIEW_REASON" />
            <t-button theme="primary" variant="base"

              :loading="realnameUpdating"
              :disabled="!realnameRecord"
              @click="submitRealnameStatus(editForm.id)"
            >
              更新实名状态
            </t-button>
          </t-space>
        </t-form-item>
      </t-form>
    </t-dialog>

    <t-drawer :close-btn="true" :footer="false" v-model:visible="detailOpen" size="720px" header="用户详情">
      <t-space style="margin-bottom: 12px">
        <t-button theme="primary" variant="base"  @click="loginAsUser(detail)" :disabled="detail?.status !== 'active'">以此用户登录</t-button>
      </t-space>
      <t-descriptions :column="viewport.md ? 2 : 1" bordered>
        <t-descriptions-item label="用户 ID">{{ detail?.id || '-' }}</t-descriptions-item>
        <t-descriptions-item label="用户名">{{ detail?.username || '-' }}</t-descriptions-item>
        <t-descriptions-item label="邮箱">{{ detail?.email || '-' }}</t-descriptions-item>
        <t-descriptions-item label="状态">{{ detail?.status || '-' }}</t-descriptions-item>
        <t-descriptions-item label="用户组">{{ groupNameById(detail?.user_tier_group_id) }}</t-descriptions-item>
        <t-descriptions-item label="到期时间">{{ formatDate(detail?.user_tier_expire_at) }}</t-descriptions-item>
      </t-descriptions>

      <t-divider />

      <div class="section-title">实名认证</div>
      <t-space align="start" :size="12" style="margin-bottom: 12px">
        <t-select v-model="realnameStatus" placeholder="选择实名状态" style="width: 160px">
          <t-option label="待审核" value="pending">待审核</t-option>
          <t-option label="已通过" value="verified">已通过</t-option>
          <t-option label="未通过" value="failed">未通过</t-option>
        </t-select>
        <t-input
          v-model="realnameReason"
          placeholder="审核备注（可选）"
          style="width: 260px"
          :maxlength="INPUT_LIMITS.REVIEW_REASON"
        />
        <t-button theme="primary" variant="base"  :loading="realnameUpdating" :disabled="!realnameRecord" @click="submitRealnameStatus(detail?.id)">
          更新实名状态
        </t-button>
      </t-space>
      <div class="subtle" v-if="!realnameRecord">暂无实名认证记录，无法修改状态</div>

      <t-divider />

      <div class="section-title">钱包余额</div>
      <div class="subtle">￥{{ formatAmount(walletInfo?.balance) }}</div>

      <t-divider />

      <div class="section-title">订单记录</div>
      <RecordTable
        :columns="orderColumns"
        :data-source="orderRecords"
        :pagination="false"
        size="small"
        row-key="id"
        :loading="detailLoading"
      />

      <t-divider />

      <div class="section-title">钱包记录</div>
      <RecordTable
        :columns="walletTxColumns"
        :data-source="walletTransactions"
        :pagination="false"
        size="small"
        row-key="id"
        :loading="detailLoading"
      />
    </t-drawer>
  </div>
</template>

<script setup>
import AccountAvatar from '@/components/AccountAvatar.vue';
import InfoHint from '@/components/InfoHint.vue';
import { matchesRecord } from "@/components/admin/filters";
import { reactive, ref } from "vue";

import dayjs from "dayjs";
import { useRouter } from "vue-router";
import { useAuthStore } from "@/stores/auth";
import FilterBar from "@/components/FilterBar.vue";
import ProTable from "@/components/ProTable.vue";
import StatusTag from "@/components/StatusTag.vue";
import {
  listAdminUsers,
  updateUserStatus,
  createAdminUser,
  resetUserPassword,
  getAdminUserDetail,
  updateAdminUser,
  updateAdminUserRealNameStatus,
  adminImpersonateUser,
  listAdminOrders,
  listRealNameRecords,
  listUserTierGroups,
  setAdminUserTier,
  getAdminWalletInfo,
  listAdminWalletTransactions
} from "@/services/admin";
import { message, useBreakpoints } from "@/ui/feedback";
import { INPUT_LIMITS } from "@/constants/inputLimits";

const viewport = useBreakpoints();
const router = useRouter();
const auth = useAuthStore();

const filters = reactive({ keyword: "", status: undefined, range: [] });
const statusOptions = [
  { label: "active", value: "active" },
  { label: "blocked", value: "blocked" }
];

const loading = ref(false);
const dataSource = ref([]);
const pagination = reactive({ current: 1, pageSize: 20, total: 0, showSizeChanger: true });

const createOpen = ref(false);
const resetOpen = ref(false);
const editOpen = ref(false);
const detailOpen = ref(false);
const createForm = reactive({ username: "", email: "", password: "" });
const resetPassword = ref("");
const activeRecord = ref(null);
const detail = ref(null);
const detailLoading = ref(false);
const tierGroups = ref([]);
const walletInfo = ref(null);
const orderRecords = ref([]);
const walletTransactions = ref([]);
const realnameRecord = ref(null);
const realnameStatus = ref("");
const realnameReason = ref("");
const realnameUpdating = ref(false);
const editForm = reactive({
  id: null,
  username: "",
  email: "",
  qq: "",
  avatar: "",
  status: "active",
  user_tier_group_id: undefined,
  user_tier_expire_at: null
});

const columns = [
  { title: "用户 ID", dataIndex: "id", key: "id", width: 80 },
  { title: "头像", key: "avatar", width: 60 },
  { title: "用户名", dataIndex: "username", key: "username" },
  { title: "邮箱", dataIndex: "email", key: "email" },
  { title: "用户组", dataIndex: "user_tier_group_name", key: "user_tier_group_name", width: 120 },
  { title: "状态", dataIndex: "status", key: "status", width: 90 },
  { title: "注册时间", dataIndex: "created_at", key: "created_at", width: 170 },
  { title: "操作", key: "action", width: 320, fixed: "right" }
];

const normalize = (row) => ({
  id: row.id ?? row.ID,
  username: row.username ?? row.Username,
  email: row.email ?? row.Email,
  qq: row.qq ?? row.QQ,
  avatar_url: row.avatar_url ?? row.AvatarURL,
  avatar: row.avatar ?? row.Avatar ?? row.avatar_url ?? row.AvatarURL ?? "",
  status: row.status ?? row.Status,
  role: row.role ?? row.Role,
  created_at: row.created_at ?? row.CreatedAt,
  user_tier_group_id: row.user_tier_group_id ?? row.UserTierGroupID,
  user_tier_expire_at: row.user_tier_expire_at ?? row.UserTierExpireAt,
  user_tier_group_name: "-"
});

const groupNameById = (id) => {
  const hit = tierGroups.value.find((i) => Number(i.id) === Number(id));
  return hit?.name || "-";
};

const attachTierName = (list) => (list || []).map((item) => ({
  ...item,
  user_tier_group_name: groupNameById(item.user_tier_group_id)
}));

const formatAmount = (value) => Number(value || 0).toFixed(2);

const formatDate = (value) => {
  if (!value) return "-";
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString("zh-CN");
};

const orderColumns = [
  {
    title: "订单号",
    dataIndex: "order_no",
    key: "order_no",
    width: 140,
    customRender: ({ record }) => record.order_no || record.id || "-"
  },
  { title: "状态", dataIndex: "status", key: "status", width: 120 },
  {
    title: "金额",
    dataIndex: "total_amount",
    key: "total_amount",
    width: 120,
    customRender: ({ text }) => `￥${formatAmount(text)}`
  },
  {
    title: "创建时间",
    dataIndex: "created_at",
    key: "created_at",
    width: 180,
    customRender: ({ text }) => formatDate(text)
  }
];

const walletTxColumns = [
  { title: "类型", dataIndex: "type", key: "type", width: 120 },
  {
    title: "金额",
    dataIndex: "amount",
    key: "amount",
    width: 120,
    customRender: ({ text }) => `￥${formatAmount(text)}`
  },
  { title: "备注", dataIndex: "note", key: "note" },
  {
    title: "时间",
    dataIndex: "created_at",
    key: "created_at",
    width: 180,
    customRender: ({ text }) => formatDate(text)
  }
];

const fetchData = async () => {
  loading.value = true;
  try {
    const res = await listAdminUsers({
      limit: pagination.pageSize,
      offset: (pagination.current - 1) * pagination.pageSize
    });
    const payload = res.data || {};
    dataSource.value = attachTierName((payload.items || []).map(normalize).filter((item) => item.role !== "admin"
      && matchesRecord(filters, [item.id,item.username,item.email,item.qq,item.phone], item.created_at)));
    if (filters.status) {
      dataSource.value = dataSource.value.filter((item) => item.status === filters.status);
    }
    pagination.total = payload.total || dataSource.value.length;
  } finally {
    loading.value = false;
  }
};

const onTableChange = (pager) => {
  pagination.current = pager.current;
  pagination.pageSize = pager.pageSize;
  fetchData();
};

const exportCsv = () => {
  const csv = "id,email,status\n" + dataSource.value.map((i) => `${i.id},${i.email},${i.status}`).join("\n");
  const blob = new Blob([csv], { type: "text/csv;charset=utf-8;" });
  const link = document.createElement("a");
  link.href = URL.createObjectURL(blob);
  link.download = "users.csv";
  link.click();
};

const toggle = async (record) => {
  if (record.role === "admin") {
    message.warning("管理员账号不支持在此处修改");
    return;
  }
  const status = record.status === "active" ? "blocked" : "active";
  await updateUserStatus(record.id, { status });
  message.success("已更新状态");
  fetchData();
};

const openCreate = () => {
  createForm.username = "";
  createForm.email = "";
  createForm.password = "";
  createOpen.value = true;
};

const create = async () => {
  if (String(createForm.username || "").length > INPUT_LIMITS.USERNAME) {
    message.error(`用户名长度不能超过 ${INPUT_LIMITS.USERNAME} 个字符`);
    return;
  }
  if (String(createForm.email || "").length > INPUT_LIMITS.EMAIL) {
    message.error(`邮箱长度不能超过 ${INPUT_LIMITS.EMAIL} 个字符`);
    return;
  }
  if (String(createForm.password || "").length > INPUT_LIMITS.PASSWORD) {
    message.error(`密码长度不能超过 ${INPUT_LIMITS.PASSWORD} 个字符`);
    return;
  }
  await createAdminUser({ ...createForm });
  message.success("用户已创建");
  createOpen.value = false;
  fetchData();
};

const openReset = (record) => {
  activeRecord.value = record;
  resetPassword.value = "";
  resetOpen.value = true;
};

const submitReset = async () => {
  if (!activeRecord.value) return;
  if (String(resetPassword.value || "").length > INPUT_LIMITS.PASSWORD) {
    message.error(`密码长度不能超过 ${INPUT_LIMITS.PASSWORD} 个字符`);
    return;
  }
  await resetUserPassword(activeRecord.value.id, { password: resetPassword.value });
  message.success("已重置密码");
  resetOpen.value = false;
};

const fetchUserExtras = async (userId) => {
  detailLoading.value = true;
  walletInfo.value = null;
  orderRecords.value = [];
  walletTransactions.value = [];
  realnameRecord.value = null;
  try {
    const [walletRes, ordersRes, walletTxRes, realnameRes] = await Promise.all([
      getAdminWalletInfo(userId),
      listAdminOrders({ user_id: userId, limit: 20, offset: 0 }),
      listAdminWalletTransactions(userId, { limit: 20, offset: 0 }),
      listRealNameRecords({ user_id: userId, limit: 1, offset: 0 })
    ]);
    walletInfo.value = walletRes.data?.wallet || null;
    orderRecords.value = ordersRes.data?.items || [];
    walletTransactions.value = walletTxRes.data?.items || [];
    realnameRecord.value = realnameRes.data?.items?.[0] || null;
    realnameStatus.value = realnameRecord.value?.status || "";
    realnameReason.value = realnameRecord.value?.reason || "";
  } catch (e) {
    message.error(e.response?.data?.error || "获取用户信息失败");
  } finally {
    detailLoading.value = false;
  }
};

const openDetail = async (record) => {
  if (record.role === "admin") {
    message.warning("管理员账号不支持在此处查看");
    return;
  }
  detailOpen.value = true;
  const res = await getAdminUserDetail(record.id);
  detail.value = res.data || null;
  await fetchUserExtras(record.id);
};

const openEdit = async (record) => {
  activeRecord.value = record;
  if (record.role === "admin") {
    message.warning("管理员账号不支持在此处修改");
    return;
  }
  editForm.id = record.id;
  editForm.username = record.username || "";
  editForm.email = record.email || "";
  editForm.qq = record.qq || "";
  editForm.avatar = record.avatar || "";
  editForm.status = record.status || "active";
  editForm.user_tier_group_id = record.user_tier_group_id ?? undefined;
  editForm.user_tier_expire_at = record.user_tier_expire_at ? dayjs(record.user_tier_expire_at) : null;
  editOpen.value = true;
  await fetchUserExtras(record.id);
};

const loginAsUser = async (record) => {
  if (!record?.id) return;
  if (record.role === "admin") {
    message.warning("管理员账号不支持模拟登录");
    return;
  }
  try {
    const res = await adminImpersonateUser(record.id);
    const token = res.data?.access_token;
    if (!token) {
      message.error("未获取到用户令牌");
      return;
    }
    auth.token = token;
    auth.profile = res.data?.user || null;
    localStorage.setItem("user_token", token);
    message.success("已切换到该用户");
    await router.push({ name: "console-dashboard" });
  } catch (e) {
    message.error(e.response?.data?.error || "模拟登录失败");
  }
};

const submitRealnameStatus = async (userId) => {
  const targetId = userId || detail.value?.id || editForm.id;
  if (!targetId) return;
  realnameUpdating.value = true;
  try {
    if (String(realnameReason.value || "").length > INPUT_LIMITS.REVIEW_REASON) {
      message.error(`审核备注长度不能超过 ${INPUT_LIMITS.REVIEW_REASON} 个字符`);
      return;
    }
    await updateAdminUserRealNameStatus(targetId, {
      status: realnameStatus.value,
      reason: realnameReason.value
    });
    message.success("实名状态已更新");
    await fetchUserExtras(targetId);
  } catch (e) {
    message.error(e.response?.data?.error || "更新实名状态失败");
  } finally {
    realnameUpdating.value = false;
  }
};

const submitEdit = async () => {
  if (!editForm.id) return;
  if (String(editForm.username || "").length > INPUT_LIMITS.USERNAME) {
    message.error(`用户名长度不能超过 ${INPUT_LIMITS.USERNAME} 个字符`);
    return;
  }
  if (String(editForm.email || "").length > INPUT_LIMITS.EMAIL) {
    message.error(`邮箱长度不能超过 ${INPUT_LIMITS.EMAIL} 个字符`);
    return;
  }
  if (String(editForm.qq || "").length > INPUT_LIMITS.QQ) {
    message.error(`QQ 长度不能超过 ${INPUT_LIMITS.QQ} 个字符`);
    return;
  }
  if (String(editForm.avatar || "").length > INPUT_LIMITS.URL) {
    message.error(`头像 URL 长度不能超过 ${INPUT_LIMITS.URL} 个字符`);
    return;
  }
  await updateAdminUser(editForm.id, {
    username: editForm.username,
    email: editForm.email,
    qq: editForm.qq,
    // The API may return a generated QQ URL. Only persist an explicit edit.
    avatar: editForm.avatar === activeRecord.value?.avatar ? undefined : editForm.avatar,
    status: editForm.status
  });
  await setAdminUserTier(editForm.id, {
    group_id: Number(editForm.user_tier_group_id || 0),
    expire_at: editForm.user_tier_expire_at ? editForm.user_tier_expire_at.toDate().toISOString() : ""
  });
  message.success("已更新用户资料");
  editOpen.value = false;
  fetchData();
};

const fetchTierGroups = async () => {
  const res = await listUserTierGroups();
  tierGroups.value = res.data?.items || [];
};

const init = async () => {
  await fetchTierGroups();
  await fetchData();
};

init();
</script>
