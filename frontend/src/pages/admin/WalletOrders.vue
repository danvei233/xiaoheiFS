<template>
  <div class="wallet-orders-page">
    <div class="page-header">
      <div>
        <div class="page-title">钱包订单<InfoHint label="页面说明" text="充值与提现申请的审核记录" /></div>
      </div>
      <t-space>
        <t-button theme="default" variant="outline" @click="resetFilters">重置筛选</t-button>
        <t-button theme="primary" variant="base"  @click="fetchData" :loading="loading">
          <template #icon><ReloadOutlined /></template>
          刷新
        </t-button>
      </t-space>
    </div>

    <t-card :bordered="false" class="filter-card">
      <t-space wrap size="large">
        <div class="filter-item">
          <span class="filter-label">状态</span>
          <t-select
            v-model="filters.status"
            placeholder="全部"
            style="width: 140px"
            clearable
            @change="handleFilterChange"
          >
            <t-option label="全部" value="">全部</t-option>
            <t-option label="待审核" value="pending_review">待审核</t-option>
            <t-option label="已通过" value="approved">已通过</t-option>
            <t-option label="已拒绝" value="rejected">已拒绝</t-option>
          </t-select>
        </div>
        <div class="filter-item">
          <span class="filter-label">用户</span>
          <t-input
            v-model="filters.user_id"
            placeholder="输入用户 ID"
            style="width: 160px"
            @enter="handleFilterChange"
            @blur="handleFilterChange"
          />
        </div>
      </t-space>
    </t-card>

    <t-card :bordered="false" class="table-card">
      <ProTable
        :columns="columns"
        :data-source="orders"
        :loading="loading"
        :pagination="pagination"
        @change="handleTableChange"
        row-key="id"
      >
        <template #bodyCell="{ column, record }">
          <AdminUserIdentity v-if="column.key === 'user_id'" :id="record.user_id" />
          <template v-else-if="column.key === 'type'">
            <StatusLabel :color="record.type === 'recharge' ? 'green' : record.type === 'withdraw' ? 'orange' : 'blue'">
              {{ getTypeText(record.type) }}
            </StatusLabel>
          </template>
          <template v-else-if="column.key === 'status'">
            <StatusLabel :color="getStatusColor(record.status)">
              {{ getStatusText(record.status) }}
            </StatusLabel>
          </template>
          <template v-else-if="column.key === 'amount'">
            <span :style="{ color: record.type === 'withdraw' ? '#ff4d4f' : '#52c41a' }">
              {{ record.type === 'withdraw' ? '-' : '+' }}￥{{ formatAmount(record.amount) }}
            </span>
          </template>
          <template v-else-if="column.key === 'created_at'">
            {{ formatDate(record.created_at) }}
          </template>
          <template v-else-if="column.key === 'actions'">
            <t-space>
              <t-button theme="primary" variant="text"
                v-if="record.status === 'pending_review'"

                size="small"
                @click="handleApprove(record)"
              >
                通过
              </t-button>
              <t-button theme="danger" variant="text"
                v-if="record.status === 'pending_review'"


                size="small"
                @click="handleReject(record)"
              >
                拒绝
              </t-button>
              <t-typography-text v-else theme="secondary">-</t-typography-text>
            </t-space>
          </template>
        </template>
      </ProTable>
    </t-card>

    <t-dialog
      v-model:visible="rejectModalVisible"
      header="拒绝订单"
      @confirm="confirmReject"
      :confirm-loading="rejecting"
    >
      <t-form :data="{ rejectReason }" reset-type="initial" label-align="top">
        <t-form-item label="拒绝原因">
          <t-textarea v-model="rejectReason" placeholder="请输入拒绝原因" :autosize="{minRows:3,maxRows:Math.max(12,3)}" :maxlength="INPUT_LIMITS.REVIEW_REASON" show-limit-number />
        </t-form-item>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup lang="ts">
import InfoHint from '@/components/InfoHint.vue';
import AdminUserIdentity from '@/components/AdminUserIdentity.vue';
import { ref, reactive, onMounted } from "vue";
import { message } from "@/ui/feedback";
import { RefreshIcon as ReloadOutlined } from "tdesign-icons-vue-next";
import ProTable from "@/components/ProTable.vue";
import { listAdminWalletOrders, approveAdminWalletOrder, rejectAdminWalletOrder } from "@/services/admin";
import { INPUT_LIMITS } from "@/constants/inputLimits";

const loading = ref(false);
const rejecting = ref(false);
const rejectModalVisible = ref(false);
const rejectReason = ref("");
const currentOrder = ref<any>(null);

const orders = ref<any[]>([]);

const filters = reactive({
  status: "",
  user_id: ""
});

const pagination = reactive({
  current: 1,
  pageSize: 20,
  total: 0
});

const columns = [
  { title: "ID", dataIndex: "id", key: "id", width: 80 },
  { title: "用户", dataIndex: "user_id", key: "user_id", width: 168 },
  { title: "类型", dataIndex: "type", key: "type", width: 110 },
  { title: "金额", dataIndex: "amount", key: "amount", width: 140 },
  { title: "备注", dataIndex: "note", key: "note", ellipsis: true },
  { title: "状态", dataIndex: "status", key: "status", width: 120 },
  { title: "创建时间", dataIndex: "created_at", key: "created_at", width: 180 },
  { title: "操作", key: "actions", width: 140, fixed: "right" }
];

const formatAmount = (amount: number) => Number(amount || 0).toFixed(2);

const getTypeText = (type: string) => {
  switch (type) {
    case "recharge":
      return "充值";
    case "withdraw":
      return "提现";
    case "refund":
      return "退款";
    default:
      return type || "-";
  }
};

const getStatusColor = (status: string) => {
  switch (status) {
    case "pending_review":
      return "orange";
    case "approved":
      return "success";
    case "rejected":
      return "error";
    default:
      return "default";
  }
};

const getStatusText = (status: string) => {
  switch (status) {
    case "pending_review":
      return "待审核";
    case "approved":
      return "已通过";
    case "rejected":
      return "已拒绝";
    default:
      return status || "-";
  }
};

const formatDate = (date: string) => {
  if (!date) return "-";
  return new Date(date).toLocaleString("zh-CN");
};

const fetchData = async () => {
  loading.value = true;
  try {
    const params: any = {
      limit: pagination.pageSize,
      offset: (pagination.current - 1) * pagination.pageSize
    };
    if (filters.status) params.status = filters.status;
    if (filters.user_id) params.user_id = filters.user_id;
    const res = await listAdminWalletOrders(params);
    orders.value = res.data?.items || [];
    pagination.total = res.data?.total || 0;
  } finally {
    loading.value = false;
  }
};

const handleTableChange = (pag: any) => {
  pagination.current = pag.current;
  fetchData();
};

const handleFilterChange = () => {
  pagination.current = 1;
  fetchData();
};

const resetFilters = () => {
  filters.status = "";
  filters.user_id = "";
  pagination.current = 1;
  fetchData();
};

const handleApprove = async (record: any) => {
  try {
    await approveAdminWalletOrder(record.id);
    message.success("操作成功");
    fetchData();
  } catch (error: any) {
    message.error(error.response?.data?.error || "操作失败");
  }
};

const handleReject = (record: any) => {
  currentOrder.value = record;
  rejectReason.value = "";
  rejectModalVisible.value = true;
};

const confirmReject = async () => {
  rejecting.value = true;
  try {
    if (String(rejectReason.value || "").length > INPUT_LIMITS.REVIEW_REASON) {
      message.error(`拒绝原因长度不能超过 ${INPUT_LIMITS.REVIEW_REASON} 个字符`);
      return;
    }
    await rejectAdminWalletOrder(currentOrder.value.id, { reason: rejectReason.value });
    message.success("操作成功");
    rejectModalVisible.value = false;
    fetchData();
  } catch (error: any) {
    message.error(error.response?.data?.error || "操作失败");
  } finally {
    rejecting.value = false;
  }
};

onMounted(() => {
  fetchData();
});
</script>

<style scoped>
.wallet-orders-page {
  padding: 24px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.page-title {
  font-size: 20px;
  font-weight: 600;
  margin: 0 0 4px;
}

.page-subtitle {
  color: #8c8c8c;
  font-size: 13px;
}

.filter-card {
  margin-bottom: 16px;
}

.filter-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.filter-label {
  color: #8c8c8c;
  font-size: 13px;
}
</style>
