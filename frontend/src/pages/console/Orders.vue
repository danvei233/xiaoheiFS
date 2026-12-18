<template>
  <section class="yc-card">
    <div class="yc-tabs order-tabs">
      <button v-for="(label, value) in tabs" :key="value" :class="{ on: status === value }"
        :aria-pressed="status === value" @click="selectStatus(value)">
        {{ label }}
      </button>
      <button class="yc-link" aria-label="刷新订单" title="刷新订单" :disabled="store.loading" @click="fetchData">
        <RefreshIcon />
      </button>
    </div>
    <div class="yc-overflow" :aria-busy="store.loading">
      <table class="yc-order-table">
        <thead>
          <tr>
            <th>订单编号</th>
            <th>类型</th>
            <th>金额</th>
            <th>状态</th>
            <th>创建时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody v-if="!failed">
          <tr v-for="o in orders" :key="o.id" @click="router.push('/console/orders/' + o.id)">
            <td>#{{ o.id }}<small v-if="o.order_no">{{ o.order_no }}</small></td>
            <td>{{ orderType(o.order_no) }}</td>
            <td>¥{{ Number(o.total_amount).toFixed(2) }}</td>
            <td><OrderState :status="o.status" /></td>
            <td>{{ dayjs(o.created_at).format('YYYY-MM-DD HH:mm:ss') }}</td>
            <td>
              <router-link class="yc-link" :to="'/console/orders/' + o.id" @click.stop>
                {{ o.status === 'pending_payment' ? '去支付' : '查看详情' }}
              </router-link>
              <button v-if="['pending_payment', 'pending_review'].includes(o.status)"
                class="yc-link" @click.stop="cancelItem(o)">撤销</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="failed" class="yc-empty">订单加载失败　<button class="yc-link" @click="fetchData">重试</button></div>
    <div v-else-if="!orders.length" class="yc-empty">{{ store.loading ? '正在加载订单…' : '没有该状态的订单' }}</div>
    <t-pagination v-if="!failed && (store.total > 10 || pageSize > 10)" class="yc-muted"
      :current="current" :page-size="pageSize" :total="store.total" :disabled="store.loading"
      :theme="screens.md ? 'default' : 'simple'" :total-content="screens.md" :show-page-size="screens.md"
      :show-jumper="screens.lg" @change="changePage" />
  </section>
</template>

<script setup>
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import dayjs from "dayjs";
import { RefreshIcon } from "tdesign-icons-vue-next";
import { useOrdersStore } from "@/stores/orders";
import { cancelOrder } from "@/services/user";
import { message, Modal, useBreakpoints } from "@/ui/feedback";
import OrderState from "./OrderState.vue";

const tabs = {
  all: "全部订单",
  pending_payment: "待支付",
  pending_review: "待审核",
  provisioning: "开通中",
  active: "已完成",
  rejected: "已驳回",
  canceled: "已取消",
  failed: "失败",
  approved: "已通过",
  draft: "草稿"
};

const router = useRouter();
const store = useOrdersStore();
const screens = useBreakpoints();
const route = useRoute();
const initialStatus = route.query.status;
const status = ref(Object.hasOwn(tabs, initialStatus) ? initialStatus : "all");
const current = ref(1);
const pageSize = ref(10);
const failed = ref(false);
const orders = computed(() => store.items.map(row => ({
  id: row.id ?? row.ID,
  order_no: row.order_no ?? row.OrderNo,
  status: row.status ?? row.Status,
  total_amount: row.total_amount ?? row.TotalAmount,
  created_at: row.created_at ?? row.CreatedAt
})));

// The list API returns the generated order number. Item actions are only included in detail.
function orderType(orderNo) {
  const kind = { ORD: "新购", UPG: "变配", REN: "续费", EMR: "紧急续费", REF: "退款" };
  const action = kind[orderNo?.split("-")[0]];
  return action ? "云服务器" + action : "云服务器";
}

async function fetchData() {
  try {
    await store.fetchOrders({
      status: status.value === "all" ? undefined : status.value,
      limit: pageSize.value,
      offset: (current.value - 1) * pageSize.value
    });
    failed.value = false;
    if (current.value > 1 && !store.items.length && (current.value - 1) * pageSize.value >= store.total) {
      current.value = Math.max(1, Math.ceil(store.total / pageSize.value));
      await fetchData();
    }
  } catch {
    failed.value = true;
  }
}

function changePage(page) {
  current.value = page.current;
  pageSize.value = page.pageSize;
  fetchData();
}

function selectStatus(value) {
  if (value === status.value || store.loading) return;
  status.value = value;
  current.value = 1;
  fetchData();
}

function cancelItem(record) {
  Modal.confirm({
    title: "撤销订单 #" + record.id,
    content: "撤销后订单将变为已取消，无法继续支付。确认撤销吗？",
    okText: "确认撤销",
    okType: "danger",
    cancelText: "暂不撤销",
    onOk: async () => {
      await cancelOrder(record.id);
      message.success("订单已撤销");
      await fetchData();
    }
  });
}

watch(() => route.query.status, value => selectStatus(Object.hasOwn(tabs, value) ? value : "all"));
fetchData();
</script>

<style scoped>
.order-tabs { gap: 16px; }
.order-tabs .yc-link { margin-left: auto; }
.yc-order-table button { margin-left: 12px; }
</style>
