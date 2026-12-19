<template>
  <div class="page orders-page">
    <div class="page-header">
      <div class="page-title">订单审核<span class="count">共 {{ pagination.total }} 条</span></div>
      <div class="page-header-actions">
        <t-button theme="default" variant="outline" :loading="loading" @click="fetchData">
          <template #icon><RefreshIcon /></template>刷新
        </t-button>
        <t-button theme="default" variant="outline" @click="exportCsv">
          <template #icon><DownloadIcon /></template>{{ selected.length && viewport.lg ? '导出所选' : '导出 CSV' }}
        </t-button>
      </div>
    </div>
    <ProTable :columns="columns" :data-source="dataSource" :loading="loading" :pagination="pagination"
      :row-selection="selection" :cards="!viewport.lg" @change="onTableChange">
      <template #before>
        <t-tabs class="order-tabs" :value="filters.status" @change="changeStatus">
          <t-tab-panel v-for="tab in statusTabs" :key="tab.value" :value="tab.value" :label="tab.label" />
        </t-tabs>
      </template>
      <template #summary>
        <div class="filters">
          <SearchField v-model="filters.keyword" placeholder="本页搜索订单号或 ID" @search="fetchData" />
          <CalendarField v-model="filters.range" kind="range" @change="fetchData" />
          <div class="filter-buttons">
            <t-popup v-model:visible="advanced" trigger="click" placement="bottom-left">
              <t-button theme="default" variant="outline">
                <template #icon><FilterIcon /></template>高级筛选{{ filters.user_id || filters.order_no ? ' ·' : '' }}
              </t-button>
              <template #content>
                <div class="advanced">
                  <t-input v-model="filters.user_id" placeholder="用户 ID" clearable @enter="search" />
                  <t-input v-model="filters.order_no" placeholder="本页订单号" clearable @enter="search" />
                  <t-button @click="search">筛选</t-button>
                </div>
              </template>
            </t-popup>
            <t-button theme="primary" variant="text" @click="reset">重置</t-button>
          </div>
        </div>
      </template>
      <template #bodyCell="{ column, record }">
        <div v-if="column.key === 'id'" class="order-ref">
          <button class="order-link" @click="openDetail(record)">{{ record.order_no || '查看订单' }}</button>
          <small>{{ orderType(record) }} · ID {{ record.id }}</small>
        </div>
        <AdminUserIdentity v-else-if="column.key === 'user_id'" :id="record.user_id" />
        <OrderStatusBadge v-else-if="column.key === 'status'" :status="record.status" />
        <strong v-else-if="column.key === 'total_amount'" class="money">{{ money(record) }}</strong>
        <time v-else-if="column.key === 'created_at'">{{ formatDateTime(record.created_at) }}</time>
        <OrderActions v-else-if="column.key === 'action'" :record="record" :actions="actionsFor(record)" @detail="openDetail" @approve="approve"
          @reject="reject" @remove="removeOrder" @retry="retry" />
      </template>
      <template #mobile>
        <article v-for="item in dataSource" :key="item.id" class="order-mobile">
          <div class="spread">
            <button class="order-link" @click="openDetail(item)">{{ item.order_no || '#' + item.id }}</button>
            <OrderStatusBadge :status="item.status" />
          </div>
          <div class="spread">
            <AdminUserIdentity :id="item.user_id" />
            <strong class="money">{{ money(item) }}</strong>
          </div>
          <div class="spread">
            <small>{{ orderType(item) }} · ID {{ item.id }}<br>{{ formatDateTime(item.created_at) }}</small>
            <OrderActions :record="item" :actions="actionsFor(item)" @detail="openDetail" @approve="approve" @reject="reject" @remove="removeOrder" @retry="retry" />
          </div>
        </article>
      </template>
    </ProTable>

    <t-drawer v-model:visible="detailOpen" :size="viewport.md ? '680px' : '100%'" header="订单详情" @close="stopPolling">
      <div v-if="order" class="order-sheet">
        <section class="order-overview">
          <div>
            <div class="ref-line">
              <h2>{{ order.order_no || '#' + order.id }}</h2>
              <button v-if="order.order_no" class="copy" aria-label="复制订单号" title="复制订单号" @click="copy(order.order_no)"><CopyIcon /></button>
            </div>
            <span>{{ orderType(order) }} · ID {{ order.id }}</span>
          </div>
          <div class="order-overview-total"><strong>{{ money(order) }}</strong><OrderStatusBadge :status="order.status" /></div>
        </section>
        <dl class="order-meta">
          <div><dt>下单用户</dt><dd><AdminUserIdentity :id="order.user_id" /></dd></div>
          <div><dt>创建时间</dt><dd>{{ formatDateTime(order.created_at) }}</dd></div>
          <div v-if="order.approved_by"><dt>审核人</dt><dd>管理员 #{{ order.approved_by }}</dd></div>
          <div v-if="order.approved_at"><dt>审核时间</dt><dd>{{ formatDateTime(order.approved_at) }}</dd></div>
          <div v-if="order.rejected_reason" class="rejection"><dt>驳回原因</dt><dd>{{ order.rejected_reason }}</dd></div>
        </dl>

        <section class="detail-group">
          <h3>付款信息</h3>
          <div v-for="pay in detailPayments" :key="pay.id" class="entry">
            <div class="spread">
              <b>{{ paymentMethods[pay.method] || pay.method || '未指定方式' }}</b>
              <strong class="money">{{ money(pay) }}</strong>
              <StatusLabel :color="getPaymentStatusColor(pay.status)">{{ getPaymentStatusText(pay.status) }}</StatusLabel>
            </div>
            <div v-if="pay.trade_no" class="trade">
              <span>交易号</span><span>{{ pay.trade_no }}</span>
              <button class="copy" aria-label="复制交易号" title="复制交易号" @click="copy(pay.trade_no)"><CopyIcon /></button>
            </div>
            <p v-if="pay.note">备注　{{ pay.note }}</p>
          </div>
          <p v-if="!detailPayments.length">暂无付款记录</p>
        </section>

        <section class="detail-group">
          <h3>订单项 <small>{{ detailItems.length }}</small></h3>
          <div v-for="item in detailItems" :key="item.id" class="entry">
            <div class="spread">
              <b>{{ actionNames[item.action] || item.action || orderType(order) }} × {{ item.qty ?? 1 }}</b>
              <strong class="money">{{ money(item) }}</strong>
              <OrderStatusBadge :status="item.status" />
            </div>
            <p>{{ itemDescription(item) }}</p>
          </div>
          <p v-if="!detailItems.length">暂无订单项</p>
        </section>

        <section class="detail-group">
          <h3>处理记录</h3>
          <ol class="history">
            <li v-for="ev in detailEvents" :key="ev.id">
              <div class="spread"><b>{{ eventLabel(ev) }}</b><time>{{ formatDateTime(ev.created_at) }}</time></div>
              <template v-if="ev.data">
                <p v-if="ev.data.admin_id">管理员 #{{ ev.data.admin_id }}</p>
                <AdminUserIdentity v-else-if="ev.data.user_id" :id="ev.data.user_id" />
                <p v-if="ev.data.reason">原因　{{ ev.data.reason }}</p>
                <p v-if="ev.data.message">{{ ev.data.message }}</p>
                <details v-if="hasMoreData(ev.data)"><summary>查看详情</summary><pre>{{ formatEventData(ev.data) }}</pre></details>
              </template>
            </li>
          </ol>
          <p v-if="!detailEvents.length">暂无处理记录</p>
        </section>
      </div>

      <template #footer>
        <div v-if="order" class="order-footer">
          <t-button v-if="hasPermission('order.delete')" class="remove" theme="danger" variant="text" @click="removeOrder(order)">删除订单</t-button>
          <t-button theme="default" variant="outline" @click="closeDetail">关闭</t-button>
          <t-button v-if="canRetry(order)" theme="default" variant="outline" @click="retry(order)">重试开通</t-button>
          <t-button v-if="canReject(order)" theme="danger" variant="outline" @click="reject(order)">驳回</t-button>
          <t-button v-if="canApprove(order)" @click="approve(order)">通过</t-button>
        </div>
      </template>
    </t-drawer>
    <t-dialog v-model:visible="rejectOpen" header="驳回订单" @confirm="submitReject">
      <p class="reject-id">{{ rejectTarget?.order_no }}</p>
      <t-textarea v-model="rejectReason" :autosize="{minRows:3,maxRows:12}" placeholder="请输入驳回原因" :maxlength="INPUT_LIMITS.REVIEW_REASON" show-limit-number />
    </t-dialog>
  </div>
</template>

<script setup>
import OrderActions from "@/components/admin/OrderActions.vue";
import { CopyIcon, FilterIcon, RefreshIcon, DownloadIcon } from "tdesign-icons-vue-next";
import AdminUserIdentity from '@/components/AdminUserIdentity.vue';
import { matchesRecord } from "@/components/admin/filters";
import { reactive, ref, computed, inject, onUnmounted, watch } from "vue";
import { useRoute } from "vue-router";
import ProTable from "@/components/ProTable.vue";
import OrderStatusBadge from "@/components/OrderStatusBadge.vue";
import { listAdminOrders, approveAdminOrder, rejectAdminOrder, retryAdminOrder, deleteAdminOrder, getAdminOrderDetail } from "@/services/admin";
import { message, Modal, useBreakpoints } from "@/ui/feedback";
import dayjs from "dayjs";
import { INPUT_LIMITS } from "@/constants/inputLimits";

const viewport = useBreakpoints();
const { hasPermission, refreshQueues } = inject("adminConsole");
const initialFilters = () => ({ keyword: "", status: "all", range: [], user_id: "", order_no: "" });
const filters = reactive(initialFilters());
const advanced = ref(false);
const statusTabs = [
  { label: "全部", value: "all" },
  { label: "待审核", value: "pending_review" },
  { label: "待支付", value: "pending_payment" },
  { label: "开通中", value: "provisioning" },
  { label: "已完成", value: "active" },
  { label: "失败", value: "failed" },
  { label: "已驳回", value: "rejected" },
  { label: "已取消", value: "canceled" },
  { label: "已通过", value: "approved" },
  { label: "草稿", value: "draft" }
];

const selected = ref([]);
const selection = computed(() => viewport.value.lg ? {
  selectedRowKeys: selected.value,
  onChange: keys => { selected.value = keys; }
} : undefined);
const search = () => {
  advanced.value = false;
  pagination.current = 1;
  fetchData();
};
const reset = () => {
  Object.assign(filters, initialFilters());
  search();
};
const changeStatus = status => {
  filters.status = status;
  search();
};

const loading = ref(false);
const dataSource = ref([]);
const pagination = reactive({ current: 1, pageSize: 20, total: 0, showSizeChanger: true });
const columns = [
  { title: "订单号 / ID", dataIndex: "id", key: "id", sorter: true, width: 154 },
  { title: "下单用户", dataIndex: "user_id", key: "user_id", width: 134 },
  { title: "订单状态", dataIndex: "status", key: "status", width: 82 },
  { title: "订单金额", dataIndex: "total_amount", key: "total_amount", width: 84 },
  { title: "创建时间", dataIndex: "created_at", key: "created_at", sorter: true, width: 118 },
  { title: "操作", key: "action", width: 114, fixed: "right" }
];

const normalizeOrder = (row) => ({
  id: row.id ?? row.ID,
  user_id: row.user_id ?? row.UserID,
  order_no: row.order_no ?? row.OrderNo,
  status: row.status ?? row.Status,
  can_review: row.can_review ?? row.CanReview,
  currency: row.currency ?? row.Currency ?? "CNY",
  total_amount: row.total_amount ?? row.TotalAmount,
  created_at: row.created_at ?? row.CreatedAt
});

let listRequest = 0;
const fetchData = async () => {
  const request = ++listRequest;
  loading.value = true;
  try {
    const res = await listAdminOrders({
      limit: pagination.pageSize,
      offset: (pagination.current - 1) * pagination.pageSize,
      status: filters.status === "all" ? undefined : filters.status,
      user_id: filters.user_id || undefined,
      order_no: filters.order_no || undefined
    });
    if (request !== listRequest) return;
    selected.value = [];
    const payload = res.data || {};
    let items = (payload.items || []).map(normalizeOrder);
    items = items.filter(item => matchesRecord(filters, [item.id,item.order_no,item.user_id], item.created_at)
      && String(item.order_no || "").includes(filters.order_no.trim()));
    dataSource.value = items;
    pagination.total = payload.total || items.length;
  } finally {
    if (request === listRequest) loading.value = false;
  }
};

const onTableChange = (pager) => {
  pagination.current = pager.current;
  pagination.pageSize = pager.pageSize;
  fetchData();
};

const exportCsv = () => {
  const rows = selected.value.length && viewport.value.lg ? dataSource.value.filter(row => selected.value.includes(row.id)) : dataSource.value;
  const csv = "id,status,total_amount\n" + rows.map((i) => `${i.id},${i.status},${i.total_amount}`).join("\n");
  const blob = new Blob([csv], { type: "text/csv;charset=utf-8;" });
  const link = document.createElement("a");
  link.href = URL.createObjectURL(blob);
  link.download = "admin-orders.csv";
  link.click();
  URL.revokeObjectURL(link.href);
};

const approve = (record) => {
  if (!record?.id) return;
  Modal.confirm({
    title: "确认通过该订单？",
    content: record.order_no,
    onOk: async () => {
      await approveAdminOrder(record.id);
      message.success("已通过");
      refreshOrder(record.id);
    }
  });
};

const rejectOpen = ref(false);
const rejectReason = ref("");
const rejectTarget = ref(null);

const reject = (record) => {
  if (!record?.id) return;
  rejectTarget.value = record;
  rejectReason.value = "";
  rejectOpen.value = true;
};

const submitReject = async () => {
  if (!rejectTarget.value?.id) return;
  if (String(rejectReason.value || "").length > INPUT_LIMITS.REVIEW_REASON) {
    message.error(`驳回原因长度不能超过 ${INPUT_LIMITS.REVIEW_REASON} 个字符`);
    return;
  }
  await rejectAdminOrder(rejectTarget.value.id, { reason: rejectReason.value || "manual" });
  message.success("已驳回");
  rejectOpen.value = false;
  refreshOrder(rejectTarget.value.id);
};

const retry = async (record) => {
  if (!record?.id) return;
  await retryAdminOrder(record.id);
  message.success("已触发重试");
  refreshOrder(record.id);
};

const canRetry = (record) => {
  const raw = record?.status ?? record?.Status ?? "";
  const status = String(raw).trim().toLowerCase();
  return hasPermission("order.approve") && ["approved", "provisioning", "failed"].includes(status);
};

const removeOrder = (record) => {
  if (!record?.id) return;
  Modal.confirm({
    title: "确认删除该订单？",
    content: `订单 ${record.order_no} 及关联记录将被删除，删除后无法恢复。`,
    okText: "删除",
    okType: "danger",
    onOk: async () => {
      await deleteAdminOrder(record.id);
      message.success("订单已删除");
      if (detail.value?.order?.id === record.id) {
        detailOpen.value = false;
        stopPolling();
      }
      fetchData();
      refreshQueues();
    }
  });
};

const detailOpen = ref(false);
const detail = ref({});

const detailItems = computed(() => detail.value?.items || []);
const detailPayments = computed(() => detail.value?.payments || []);
const detailEvents = computed(() => {
  const events = detail.value?.events || detail.value?.logs || [];
  return events.map(ev => {
    // 解析 data 字段（可能是 JSON 字符串或已经是对象）
    let parsedData = ev.data;
    if (typeof ev.data === 'string') {
      try {
        parsedData = JSON.parse(ev.data);
      } catch (e) {
        parsedData = {};
      }
    }
    return {
      ...ev,
      data: parsedData
    };
  });
});

const order = computed(() => detail.value.order);
const orderType = row => ({ REN: "续费", ORD: "新购", UPG: "升降配", EMR: "紧急续费", REF: "退款" })[row.order_no?.split("-")[0]] || "订单";
const actionNames = { create: "新购", renew: "续费", resize: "升降配", emergency_renew: "紧急续费", refund: "退款" };
const paymentMethods = { approval: "人工审核", wallet: "余额支付", balance: "余额支付", alipay: "支付宝", wechat: "微信支付", wxpay: "微信支付", manual: "线下支付" };

function money(row) {
  const amount = row.total_amount ?? row.amount;
  if (amount == null || !Number.isFinite(Number(amount))) return "—";
  const currency = row.currency || order.value?.currency || "CNY";
  return (currency === "CNY" ? "¥" : currency + " ") + Number(amount).toFixed(2);
}
function itemDescription(item) {
  const spec = item.spec || {};
  const parts = ["明细 ID " + item.id];
  if (spec.vps_id) parts.push("实例 #" + spec.vps_id);
  if (item.package_id) parts.push("套餐 #" + item.package_id);
  if (item.system_id) parts.push("系统 #" + item.system_id);
  const months = spec.duration_months || item.duration_months;
  if (months > 0) parts.push(months + " 个月");
  else if (spec.renew_days > 0) parts.push(spec.renew_days + " 天");
  return parts.join(" · ");
}
async function copy(value) {
  try {
    await navigator.clipboard.writeText(String(value));
    message.success("已复制");
  } catch {
    message.warning("浏览器未允许复制，请手动选择文本");
  }
}

let poller;
let detailRequest = 0;
const loadDetail = async (id) => {
  if (!id) return false;
  const request = ++detailRequest;
  const res = await getAdminOrderDetail(id);
  if (request !== detailRequest || disposed) return false;
  detail.value = res.data || {};
  return !!order.value;
};
const refreshOrder = id => {
  fetchData();
  refreshQueues();
  if (detailOpen.value && order.value?.id === id) loadDetail(id);
};
const closeDetail = () => {
  detailOpen.value = false;
  stopPolling();
};

const startPolling = (id) => {
  stopPolling();
  poller = setInterval(() => loadDetail(id), 5000);
};

const stopPolling = () => {
  detailRequest++;
  if (poller) clearInterval(poller);
};

const openDetail = async (record) => {
  stopPolling();
  if (!await loadDetail(record.id)) return;
  detailOpen.value = true;
  startPolling(record.id);
};

let disposed = false;
onUnmounted(() => {
  disposed = true;
  stopPolling();
});
const route = useRoute();
watch(() => route.query.id, id => {
  if (typeof id === "string" && /^[1-9]\d*$/.test(id)) {
    openDetail({id}).catch(() => message.error("无法加载订单详情"));
  }
}, {immediate:true});

// 格式化时间
const formatDateTime = (dateStr) => {
  if (!dateStr) return '-';
  return dayjs(dateStr).format('YYYY-MM-DD HH:mm:ss');
};

// 支付状态
const getPaymentStatusColor = (status) => {
  const colors = {
    pending: 'default',
    pending_review: 'orange',
    approved: 'green',
    rejected: 'red',
    paid: 'success'
  };
  return colors[status] || 'default';
};

const getPaymentStatusText = (status) => {
  const texts = {
    pending: '待支付',
    pending_payment: '待支付',
    canceled: '已取消',
    failed: '支付失败',
    refunded: '已退款',
    pending_review: '待审核',
    approved: '已通过',
    rejected: '已驳回',
    paid: '已支付'
  };
  return texts[status] || status;
};

// 事件类型映射
const eventTypeMap = {
  order_created: "订单创建", order_paid: "订单支付", order_approved: "审核通过", order_rejected: "订单驳回",
  provisioning_started: "开始开通", provisioning_progress: "开通进度更新", provisioning_completed: "开通完成",
  provisioning_failed: "开通失败", payment_created: "发起支付", payment_approved: "付款审核通过",
  payment_rejected: "付款被驳回", status_changed: "状态变更", order_pending_payment: "等待付款",
  order_pending_review: "等待审核", order_provisioning: "开始开通", order_completed: "订单完成",
  order_canceled: "订单取消", order_failed: "订单失败", order_item_active: "订单项已生效",
  order_item_failed: "订单项处理失败", order_mark_paid: "已确认收款"
};
function eventLabel({ type, data }) {
  const key = type?.replaceAll(".", "_");
  if (key === "order_completed" && data?.status === "failed") return "订单处理失败";
  return eventTypeMap[key] || type || "状态变更";
}

const formatEventData = (data) => {
  if (!data) return '';
  if (typeof data === 'string') {
    try {
      data = JSON.parse(data);
    } catch {
      return data;
    }
  }
  // 格式化 JSON 数据，使其更易读
  const formatted = {};
  for (const [key, value] of Object.entries(data)) {
    if (key === 'admin_id') {
      formatted[key] = `管理员(${value})`;
    } else if (key === 'user_id') {
      formatted[key] = `用户(${value})`;
    } else if (key === 'reason') {
      formatted['原因'] = value;
    } else if (key === 'message') {
      formatted['消息'] = value;
    } else if (key === 'from_status' || key === 'to_status') {
      formatted[key === 'from_status' ? '原状态' : '新状态'] = value;
    } else {
      formatted[key] = value;
    }
  }
  return JSON.stringify(formatted, null, 2);
};

const hasMoreData = (data) => {
  if (!data) return false;
  const keys = Object.keys(data);
  const commonKeys = ['admin_id', 'user_id', 'reason', 'message'];
  if (statusTabs.some(tab => tab.value === data.status) || data.status === "completed") commonKeys.push("status");
  return keys.some(key => !commonKeys.includes(key));
};

const isReviewLocked = (record) => {
  if (record?.can_review !== undefined || record?.CanReview !== undefined) {
    return !(record?.can_review ?? record?.CanReview);
  }
  const raw = record?.status ?? record?.Status ?? "";
  const status = String(raw).trim().toLowerCase();
  return !["pending_review", "pending-review", "pending review"].includes(status);
};

const canApprove = record => !isReviewLocked(record) && hasPermission("order.approve");
const canReject = record => !isReviewLocked(record) && hasPermission("order.reject");
const actionsFor = record => ({
  approve: canApprove(record),
  reject: canReject(record),
  remove: hasPermission("order.delete"),
  retry: canRetry(record)
});

fetchData();
</script>

<style scoped>
.orders-page { font-variant-numeric: tabular-nums; }
.count { margin-left: 12px; font-size: 13px; color: #6a7790; font-weight: 400; }
.order-tabs { margin: -12px 0 18px; }
.order-tabs :deep(.t-tabs__content) { display: none; }
.order-tabs :deep(.t-tabs__nav-item) { padding-inline: 17px; }
.filters, .filter-buttons, .spread, .ref-line, .order-overview, .order-footer, .trade {
  display: flex;
  align-items: center;
  gap: 10px;
}
.filters { flex-wrap: wrap; min-width: 0; }
.filters > :deep(.t-input__wrap) { width: 225px; }
.filters > :deep(.t-date-range-picker) { width: 260px; }
.advanced { display: grid; width: min(244px, 72vw); padding: 8px; gap: 12px; }
.order-ref { display: grid; justify-items: start; gap: 2px; }
.order-link, .copy { background: transparent; border: 0; padding: 0; color: #0052d9; cursor: pointer; text-align: left; font: inherit; overflow-wrap: anywhere; }
.order-link:hover { text-decoration: underline; }
.money { font-weight: 600; color: #14233c; white-space: nowrap; }
small, .order-sheet time { color: #6a7890; font-size: 12px; font-weight: 400; }
.orders-page :deep(.t-table td) { padding-block: 11px; }
.orders-page :deep(.t-table time) { font-size: 13px; color: #465772; }
.spread, .order-overview { justify-content: space-between; }
.spread { flex-wrap: wrap; row-gap: 4px; }
.order-mobile { display: grid; gap: 12px; padding: 16px 0; border-top: 1px solid #e5eaf2; }
.order-mobile .order-link { flex: 1; font-weight: 500; }
.order-mobile :deep(.customer) { min-width: 0; max-width: 68%; }
.order-mobile small { line-height: 1.7; }

.order-sheet { padding: 4px 8px 10px; color: #17253e; font-size: 14px; line-height: 1.55; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.order-overview { background: #f1f6ff; padding: 18px 20px; border-left: 3px solid #0052d9; gap: 16px; }
.order-overview > div { min-width: 0; }
.order-overview h2, .order-overview-total strong { margin: 0; font-weight: 600; font-size: 19px; color: #132541; }
.ref-line { gap: 6px; }
.copy { flex: none; display: inline-flex; color: #607794; padding: 4px; font-size: 16px; }
.copy:hover { color: #0052d9; }
.order-overview > div:first-child > span { display: block; margin-top: 4px; color: #566982; font-size: 13px; }
.order-overview-total { display: grid; justify-items: end; flex-shrink: 0; gap: 4px; }
.order-meta { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px 24px; margin: 20px 0; }
.order-meta > div { display: grid; grid-template-columns: 70px minmax(0,1fr); align-items: center; gap: 6px; }
.order-meta dt, .trade span:first-child, .order-sheet p { color: #65738a; }
.order-meta dd { margin: 0; }
.rejection { grid-column: 1 / -1; color: #c33234; }
.detail-group { padding: 20px 0; border-top: 1px solid #e5eaf2; }
.order-sheet h3 { margin: 0 0 14px; font-size: 16px; font-weight: 600; }
.order-sheet h3 small { margin-left: 4px; }
.order-sheet b { font-weight: 500; }
.entry { padding: 13px 16px; background: #f6f8fb; }
.entry + .entry { margin-top: 8px; }
.entry .money { margin-left: auto; }
.trade, .order-sheet p { font-size: 13px; margin: 6px 0 0; }
.trade { gap: 6px; }
.trade span:first-child { flex: none; margin-right: 5px; }
.history { margin: 0 0 0 5px; padding: 0; list-style: none; }
.history li { position: relative; padding: 0 0 16px 20px; }
.history li:not(:last-child)::after { content: ''; position: absolute; top: 13px; bottom: -8px; left: 0; border-left: 1px solid #dbe3ef; }
.history li::before { content: ''; position: absolute; top: 7px; left: -4px; width: 9px; height: 9px; border-radius: 50%; background: #a8bbd4; }
.history li:last-child::before { background: #0052d9; box-shadow: 0 0 0 4px #eaf2ff; }
.history summary { width: fit-content; color: #0052d9; font-size: 13px; cursor: pointer; margin-top: 5px; }
.history pre { white-space: pre-wrap; background: #f5f7fb; padding: 12px; margin: 6px 0 0; font-size: 12px; }
.order-footer { width: 100%; flex-wrap: wrap; justify-content: flex-end; }
.order-footer .remove { margin-right: auto; padding-inline: 0; }
.reject-id { margin: 0 0 12px; overflow-wrap: anywhere; }
@media (min-width: 992px) and (max-width: 1180px) {
  .orders-page :deep(.t-table :is(td, th)) { padding-inline: 6px; }
}
@media (max-width: 1100px) {
  .filters { flex: 1; }
  .filters > :deep(.t-input__wrap) { flex: 1; min-width: 150px; }
}
@media (max-width: 767px) {
  .orders-page .count { font-size: 12px; margin-left: 6px; }
  .order-tabs { margin: -6px 0 14px; }
  .order-tabs :deep(.t-tabs__nav-item) { padding-inline: 12px; }
  .filters { display: grid; grid-template-columns: minmax(0, 1fr) auto; width: 100%; gap: 10px 6px; }
  .filters > :deep(.t-input__wrap) { min-width: 0; width: 100%; }
  .filters > :deep(.t-date-range-picker) { grid-row: 2; grid-column: 1 / -1; width: 100%; }
  .filter-buttons { gap: 5px; }
  .filter-buttons .t-button, .order-footer .t-button { padding-inline: 8px; }
  .filter-buttons .t-button:last-child, .order-footer .remove { padding-inline: 0; }
  .order-sheet { padding: 0; }
  .order-overview { padding: 14px; display: grid; grid-template-columns: minmax(0, 1fr); gap: 8px; }
  .order-overview-total { display: flex; justify-content: space-between; }
  .order-overview h2 { font-size: 16px; }
  .order-meta { grid-template-columns: minmax(0, 1fr); gap: 12px; margin: 16px 0; }
  .order-meta > div { grid-template-columns: 82px minmax(0,1fr); }
  .entry { padding: 12px; }
  .detail-group { padding: 16px 0; }
  .order-footer { gap: 6px; }
}
</style>
