<template>
  <div class="admin-tickets-page">
    <div class="page-header">
      <div>
        <div class="page-title">工单管理<InfoHint label="页面说明" text="处理用户提交的技术支持与咨询工单" /></div>
      </div>
      <t-space>
        <t-button theme="default" variant="outline" @click="resetFilters">重置筛选</t-button>
        <t-button theme="primary" variant="base" @click="fetchData" :loading="loading">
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
            <t-option label="待处理" value="open">待处理</t-option>
            <t-option label="待用户回复" value="waiting_user">待用户回复</t-option>
            <t-option label="待管理员回复" value="waiting_admin">待管理员回复</t-option>
            <t-option label="已关闭" value="closed">已关闭</t-option>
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
        <div class="filter-item">
          <span class="filter-label">关键词</span>
          <t-input
            v-model="filters.q"
            placeholder="搜索工单标题"
            style="width: 200px"
            @enter="handleFilterChange"
            @blur="handleFilterChange"
          >
            <template #prefixIcon><SearchOutlined /></template>
          </t-input>
        </div>
      </t-space>
    </t-card>

    <div class="table-card">
      <ProTable
        :columns="columns"
        :data-source="tickets"
        :loading="loading"
        :pagination="pagination"
        @change="handleTableChange"
        row-key="id"
      >
        <template #bodyCell="{ column, record }">
          <AdminUserIdentity v-if="column.key === 'user_id'" :id="record.user_id" />
          <template v-else-if="column.key === 'subject'">
            <router-link :to="buildAdminUrl(`tickets/${record.id}`)" class="subject-link">
              <CommentOutlined class="subject-icon" />
              <span>{{ record.subject }}</span>
            </router-link>
          </template>
          <template v-else-if="column.key === 'status'">
            <StatusLabel :color="getStatusColor(record.status)" class="status-tag">
              <component :is="getStatusIcon(record.status)" class="status-icon" />
              {{ getStatusText(record.status) }}
            </StatusLabel>
          </template>
          <template v-else-if="column.key === 'created_at'">
            <div class="time-cell">
              <CalendarOutlined class="time-icon" />
              <span>{{ formatDate(record.created_at) }}</span>
            </div>
          </template>
          <template v-else-if="column.key === 'updated_at'">
            <div class="time-cell">
              <ClockCircleOutlined class="time-icon" />
              <span>{{ formatDate(record.last_reply_at || record.updated_at) }}</span>
            </div>
          </template>
          <template v-else-if="column.key === 'actions'">
            <t-button theme="primary" variant="text" size="small" @click="goToDetail(record.id)">
              查看详情 <ArrowRightOutlined />
            </t-button>
          </template>
        </template>
      </ProTable>
    </div>
  </div>
</template>

<script setup lang="ts">
import InfoHint from '@/components/InfoHint.vue';
import AdminUserIdentity from '@/components/AdminUserIdentity.vue';
import { buildAdminUrl } from "@/services/adminPath";
import { ref, reactive, onMounted } from "vue";
import { useRouter } from "vue-router";
import {
  RefreshIcon as ReloadOutlined,
  SearchIcon as SearchOutlined,
  ChatIcon as CommentOutlined,
  TimeIcon as ClockCircleOutlined,
  CalendarIcon as CalendarOutlined,
  ArrowRightIcon as ArrowRightOutlined,
  CheckCircleIcon as CheckCircleOutlined,
  ErrorCircleIcon as ExclamationCircleOutlined
} from "tdesign-icons-vue-next";
import ProTable from "@/components/ProTable.vue";
import { listAdminTickets } from "@/services/admin";
import type { Ticket } from "@/services/types";

const router = useRouter();

const loading = ref(false);
const tickets = ref<Ticket[]>([]);

const filters = reactive({
  status: "",
  user_id: "",
  q: ""
});

const pagination = reactive({
  current: 1,
  pageSize: 20,
  total: 0
});

const columns = [
  { title: "ID", dataIndex: "id", key: "id", width: 80 },
  { title: "用户", dataIndex: "user_id", key: "user_id", width: 168 },
  { title: "工单标题", dataIndex: "subject", key: "subject", ellipsis: true },
  { title: "状态", dataIndex: "status", key: "status", width: 142 },
  { title: "创建时间", dataIndex: "created_at", key: "created_at", width: 180 },
  { title: "最后回复", dataIndex: "updated_at", key: "updated_at", width: 180 },
  { title: "操作", key: "actions", width: 118 }
];

const getStatusColor = (status: string) => {
  switch (status) {
    case "open": return "blue";
    case "waiting_user": return "orange";
    case "waiting_admin": return "purple";
    case "closed": return "default";
    default: return "default";
  }
};

const getStatusIcon = (status: string) => {
  switch (status) {
    case "open": return ExclamationCircleOutlined;
    case "waiting_user": return ClockCircleOutlined;
    case "waiting_admin": return ReloadOutlined;
    case "closed": return CheckCircleOutlined;
    default: return ExclamationCircleOutlined;
  }
};

const getStatusText = (status: string) => {
  switch (status) {
    case "open": return "待处理";
    case "waiting_user": return "待用户回复";
    case "waiting_admin": return "待管理员回复";
    case "closed": return "已关闭";
    default: return status;
  }
};

const formatDate = (date: string) => {
  if (!date) return "-";
  return new Date(date).toLocaleString("zh-CN");
};

const resetFilters = () => {
  filters.status = "";
  filters.user_id = "";
  filters.q = "";
  pagination.current = 1;
  fetchData();
};

const goToDetail = (id: number) => {
  router.push(buildAdminUrl(`tickets/${id}`));
};

let request = 0;
const fetchData = async () => {
  const id = ++request;
  loading.value = true;
  try {
    const params: Record<string, unknown> = {
      limit: pagination.pageSize,
      offset: (pagination.current - 1) * pagination.pageSize
    };
    if (filters.status) params.status = filters.status;
    if (filters.user_id) params.user_id = filters.user_id;
    if (filters.q) params.q = filters.q;
    const res = await listAdminTickets(params);
    if (id !== request) return;
    tickets.value = res.data?.items || [];
    pagination.total = res.data?.total || 0;
  } catch {
    if (id !== request) return;
    tickets.value = [];
    pagination.total = 0;
  } finally {
    if (id === request) loading.value = false;
  }
};

const handleTableChange = (pag: { current: number; pageSize: number }) => {
  pagination.current = pag.current;
  pagination.pageSize = pag.pageSize;
  fetchData();
};

const handleFilterChange = () => {
  pagination.current = 1;
  fetchData();
};

onMounted(() => {
  fetchData();
});
</script>

<style scoped>
.admin-tickets-page {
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
  white-space: nowrap;
  color: #8c8c8c;
  font-size: 13px;
}

.subject-link {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--blue);
  text-decoration: none;
  font-weight: 500;
  transition: all 0.2s ease;
}

.subject-link span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.subject-link:hover {
  text-decoration: none;
  color: #1677ff;
  transform: translateX(2px);
}

.subject-icon {
  font-size: 14px;
  color: #1677ff;
}

.status-tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
}

.status-icon {
  font-size: 11px;
}

.time-cell {
  display: flex;
  align-items: center;
  gap: 6px;
  color: #595959;
  font-size: 13px;
}

.time-icon {
  font-size: 12px;
  color: #8c8c8c;
}

.table-card :deep(.t-table) {
  font-size: 13px;
}

.table-card :deep(thead > tr > th) {
  font-weight: 600;
  background: #fafafa;
}

.table-card :deep(tbody > tr:hover) {
  background: #f5f7fa;
}
</style>
