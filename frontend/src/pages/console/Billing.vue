<template>
  <div class="yc-stack">
    <div class="yc-card">
      <div class="yc-title">
        <h2>我的钱包</h2>
        <router-link to="/console/orders">订单管理</router-link>
      </div>
      <div class="yc-funds">
        <div>可用余额（元）<strong>{{ money(wallet.balance) }}</strong></div>
        <div>本月消费（元）<strong>{{ money(expense) }}</strong></div>
      </div>
    </div>
    <section class="yc-card">
      <div class="yc-tabs">
        <button v-for="t in ['收支明细', '充值', '钱包订单']" :class="{ on: t === tab }" :key="t"
          :aria-pressed="t === tab" @click="tab = t">{{ t }}</button>
        <button @click="withdrawModalVisible = true">提现</button>
        <button class="yc-link refresh-wallet" :disabled="loading" aria-label="刷新钱包" title="刷新钱包" @click="fetchAll">
          <RefreshIcon />
        </button>
      </div>
      <template v-if="tab === '充值'">
        <div class="yc-configrow">
          <span>充值账号<InfoHint label="充值说明" text="请核对充值账号和金额，下一步选择支付方式。" /></span>
          <div>{{ auth.profile?.username }}　ID {{ auth.profile?.id ?? wallet.user_id ?? '—' }}</div>
        </div>
        <div class="yc-configrow">
          <span>充值金额</span>
          <div class="yc-options">
            <button v-for="x in [50, 100, 200, 500, 1000]" :class="{ on: recharge.amount === x }"
              @click="recharge.amount = x" :key="x">¥ {{ x }}</button>
          </div>
        </div>
        <div class="yc-configrow">
          <span>自定义金额</span>
          <div>
            <input aria-label="自定义金额" type="number" min="0.01" step=".01" v-model.number="recharge.amount" />
            元 <small v-if="!validAmount(recharge.amount)">请输入至少 0.01 元，最多保留两位小数</small>
          </div>
        </div>
        <div class="yc-configrow">
          <span></span>
          <div><t-button :disabled="!validAmount(recharge.amount)" @click="openRechargeModal">立即充值</t-button></div>
        </div>
      </template>
      <template v-else-if="tab === '收支明细'">
        <div class="yc-overflow">
          <table class="p-ledger">
            <thead>
              <tr><th>交易时间</th><th>类型</th><th>关联订单</th><th>变动金额（元）</th></tr>
            </thead>
            <tbody>
              <tr v-for="x in ledger" :key="x.id">
                <td>{{ formatTime(x.created_at) }}</td>
                <td>{{ transactionName(x) }}</td>
                <td>
                  <router-link v-if="x.ref_id && ['order','resize_refund','vps_refund'].includes(x.ref_type)"
                    class="yc-link" :to="'/console/orders/' + x.ref_id">#{{ x.ref_id }}</router-link>
                  <span v-else-if="x.ref_type === 'wallet_order'">钱包订单 #{{ x.ref_id }}</span>
                  <span v-else>—</span>
                </td>
                <td :class="{ 'yc-green': x.amount > 0 }">{{ x.amount > 0 ? '+' : '' }}{{ money(x.amount) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-if="!ledger.length" class="yc-empty">{{ loading ? '正在加载…' : ledgerError ? '流水加载失败，请刷新重试' : '暂无收支明细' }}</div>
        <t-pagination v-if="ledgerTotal > 10" class="yc-muted" :current="ledgerPage" :page-size="10"
          :total="ledgerTotal" :disabled="loading" :theme="screens.md ? 'default' : 'simple'"
          :total-content="screens.md" :show-page-size="false" @change="loadPage" />
      </template>
      <template v-else>
        <div class="yc-tools yc-dim">
          <span>本月充值 ¥{{ money(monthStats.recharge) }}</span>
          <span>本月提现 ¥{{ money(monthStats.withdraw) }}</span>
          <span>本月待处理 {{ monthStats.pending }} 笔</span>
          <span>本月共 {{ monthStats.total }} 笔</span>
        </div>
        <div class="yc-tools">
          <select v-model="filterStatus" aria-label="订单状态" @change="current = 1">
            <option value="">全部状态</option>
            <option value="pending_review">待处理</option>
            <option value="approved">已通过</option>
            <option value="rejected">已拒绝</option>
          </select>
          <select v-model="filterType" aria-label="订单类型" @change="current = 1">
            <option value="">全部类型</option>
            <option v-for="(label, key) in typeLabels" :key="key" :value="key">{{ label }}</option>
          </select>
        </div>
        <div class="yc-overflow">
          <table class="yc-order-table">
            <thead>
              <tr><th>订单编号</th><th>类型 / 备注</th><th>金额</th><th>状态</th><th>创建时间</th><th>操作</th></tr>
            </thead>
            <tbody>
              <tr v-for="x in visibleOrders" :key="x.id">
                <td>#{{ x.id }}</td>
                <td class="wallet-note">{{ typeLabels[x.type] || x.type }}<small>{{ x.note }}</small></td>
                <td>{{ x.type === 'withdraw' ? '-' : '+' }}¥{{ money(x.amount) }}</td>
                <td>
                  <OrderState :status="canPay(x) ? 'pending_payment' : x.status" />
                  <small v-if="x.review_reason">{{ x.review_reason }}</small>
                </td>
                <td>{{ formatTime(x.created_at) }}</td>
                <td>
                  <template v-if="canCancel(x)">
                    <button class="yc-link" v-if="canPay(x)" :disabled="!!payingId" @click="continuePay(x)">继续支付</button>
                    <t-popconfirm :content="'确认取消该' + typeLabels[x.type] + '订单？'" @confirm="cancelPendingOrder(x)">
                      <button class="yc-link" :disabled="payingId === x.id">取消</button>
                    </t-popconfirm>
                  </template>
                  <span v-else>—</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-if="!visibleOrders.length" class="yc-empty">{{ loading ? '正在加载…' : orderError ? '订单加载失败，请刷新重试' : '暂无相关订单' }}</div>
        <t-pagination v-if="filteredOrders.length > 10" class="yc-muted" :current="current" :page-size="pageSize"
          :total="filteredOrders.length" :theme="screens.md ? 'default' : 'simple'" :show-page-size="screens.md"
          :total-content="screens.md" @change="changePage" />
      </template>
      <router-link v-if="returnOrder" class="yc-more" :to="'/console/orders/' + returnOrder">返回订单继续支付</router-link>
    </section>
    <!-- Recharge Modal -->
    <t-dialog
      v-model:visible="rechargeModalVisible"
      header="账户充值" confirm-btn="确认充值"
      :width="440"
      :confirm-loading="rechargeLoading"
      @confirm="submitRecharge"
      @close="resetRechargeForm"
    >
      <NoticeBox
        :title='recharge.method === "approval" ? "充值将在审核通过后到账" : "提交后请按支付渠道提示完成付款"'
        theme="info"
        class="modal-alert"
      />
      <t-form reset-type="initial" ref="rechargeFormRef" :data="recharge" label-align="top" class="modal-form">
        <t-form-item label="支付方式" name="method" :rules="[{ required: true, message: '请选择支付方式' }]">
          <t-select
            v-model="recharge.method"
            placeholder="请选择支付方式"
            style="width: 100%"
            :disabled="rechargeLoading"
            :options="rechargeMethodOptions"
          />
        </t-form-item>
        <t-form-item v-if="needsOpenId(recharge.method)" name="openid" label="微信 OpenID"
          :rules="[{ required: true, message: '请输入微信 OpenID' }]">
          <t-input v-model="recharge.openid" :maxlength="128" placeholder="输入该公众号下的微信 OpenID" />
        </t-form-item>
        <t-form-item label="充值金额" name="amount" :rules="[{ required: true, message: '请输入充值金额' }]">
          <t-input-number
            v-model="recharge.amount"
            :min="0.01"
            :decimal-places="2"
            :step="1"
            placeholder="请输入充值金额"
            style="width: 100%"
          >
            <template #label>¥</template>
          </t-input-number>
        </t-form-item>
        <t-form-item label="备注" name="note">
          <t-textarea
            v-model="recharge.note"
            placeholder="选填，可填写付款信息"
            :autosize="{minRows:3,maxRows:12}"
            :maxlength="200"
            show-limit-number
          />
        </t-form-item>
      </t-form>
    </t-dialog>
    <t-dialog :visible="!!resumeOrder" header="继续微信支付" confirm-btn="继续支付" :width="400"
      :confirm-loading="!!payingId" @close="resetResume" @confirm="continuePay(resumeOrder, resumeOpenId)">
      <t-input v-model="resumeOpenId" :maxlength="128" placeholder="输入该公众号下的微信 OpenID" />
    </t-dialog>
    <!-- Withdraw Modal -->
    <t-dialog
      v-model:visible="withdrawModalVisible"
      header="申请提现" confirm-btn="提交申请"
      :width="440"
      :confirm-loading="withdrawLoading"
      @confirm="submitWithdraw"
      @close="resetWithdrawForm"
    >
      <NoticeBox
        title="提现将在审核通过后打款"
        theme="warning"
        class="modal-alert"
      />
      <div class="balance-info">
        <span>可用余额：</span>
        <span class="balance-amount">{{ formatMoney(wallet.balance) }}</span>
      </div>
      <t-form reset-type="initial" ref="withdrawFormRef" :data="withdraw" label-align="top" class="modal-form">
        <t-form-item label="提现金额" name="amount" :rules="[{ required: true, message: '请输入提现金额' }]">
          <t-input-number
            v-model="withdraw.amount"
            :min="0.01"
            :max="wallet.balance"
            :decimal-places="2"
            :step="1"
            placeholder="请输入提现金额"
            style="width: 100%"
          >
            <template #label>¥</template>
          </t-input-number>
        </t-form-item>
        <t-form-item label="收款方式" name="note" :rules="[{ required: true, message: '请填写收款方式' }]">
          <t-textarea
            v-model="withdraw.note"
            placeholder="请填写收款方式（微信/支付宝/银行卡等）"
            :autosize="{minRows:3,maxRows:12}"
            :maxlength="200"
            show-limit-number
          />
        </t-form-item>
      </t-form>
    </t-dialog>
    <ProviderPayment ref="providerPayment" @settled="fetchAll" />
  </div>
</template>

<script setup>
import InfoHint from '@/components/InfoHint.vue';
import { computed, inject, onMounted, reactive, ref, watch } from "vue";
import { useRoute } from "vue-router";
import dayjs from "dayjs";
import { RefreshIcon } from "tdesign-icons-vue-next";
import { useAuthStore } from "@/stores/auth";
import { message, useBreakpoints } from "@/ui/feedback";
import {
  cancelWalletOrder, createWalletRecharge, createWalletWithdraw, getWallet, listPaymentProviders,
  listWalletOrders, listWalletTransactions, payWalletOrder
} from "@/services/user";
import OrderState from "./OrderState.vue";
import ProviderPayment from "./ProviderPayment.vue";

const auth = useAuthStore();
const screens = useBreakpoints();
const route = useRoute();
const overview = inject("overview", null);
const tab = ref(route.query.tab === "recharge" ? "充值" : "收支明细");
watch(() => route.query.tab, value => {
  tab.value = value === "recharge" ? "充值" : "收支明细";
});
const returnOrder = computed(() => /^[1-9]\d*$/.test(route.query.order) ? route.query.order : "");
const loading = ref(false);
const wallet = ref({});
const orders = ref([]);
const ledger = ref([]);
const ledgerPage = ref(1);
const ledgerTotal = ref(0);
const expense = ref(null);
const ledgerError = ref(false);
const orderError = ref(false);
const filterStatus = ref("");
const filterType = ref("");
const current = ref(1);
const pageSize = ref(10);
const providerPayment = ref();
const payingId = ref(null);

const rechargeLoading = ref(false);
const withdrawLoading = ref(false);
const rechargeModalVisible = ref(false);
const withdrawModalVisible = ref(false);
const rechargeFormRef = ref();
const withdrawFormRef = ref();
const rechargeMethods = ref([]);
const recharge = reactive({ method: "approval", amount: 100, note: "", openid: "" });
const resumeOrder = ref(null);
const resumeOpenId = ref("");
const needsOpenId = method => /(^|\.)wechat_jsapi$/.test(method);
const withdraw = reactive({ amount: null, note: "" });
const rechargeMethodOptions = computed(() => rechargeMethods.value.map(item => ({
  label: item.name || item.key,
  value: item.key
})));

const validAmount = value => Number.isFinite(value) && value >= 0.01 &&
  Math.abs(value * 100 - Math.round(value * 100)) < 1e-6;
const money = value => value == null ? "—" : Number(value).toFixed(2);
const formatMoney = value => "¥" + money(value);
const formatTime = value => value ? dayjs(value).format("YYYY-MM-DD HH:mm:ss") : "—";
const typeLabels = { recharge: "充值", withdraw: "提现", refund: "退款" };
function transactionName(x) {
  const labels = { order: "余额支付", resize_refund: "变配退款", vps_refund: "实例退款", admin_adjust: "余额调整" };
  return labels[x.ref_type] || typeLabels[x.note] || x.note || (x.amount > 0 ? "收入" : "支出");
}

const monthStats = computed(() => {
  const items = orders.value.filter(o => dayjs(o.created_at).isSame(dayjs(), "month"));
  const sum = type => items.filter(o => o.type === type && o.status === "approved")
    .reduce((total, o) => total + Number(o.amount), 0);
  return {
    recharge: sum("recharge"),
    withdraw: sum("withdraw"),
    pending: items.filter(o => o.status === "pending" || o.status === "pending_review").length,
    total: items.length
  };
});

const filteredOrders = computed(() => orders.value.filter(o =>
  (!filterStatus.value || o.status === filterStatus.value) && (!filterType.value || o.type === filterType.value)
));
const visibleOrders = computed(() => filteredOrders.value.slice((current.value - 1) * pageSize.value, current.value * pageSize.value));
function changePage(page) {
  current.value = page.current;
  pageSize.value = page.pageSize;
}

function canPay(record) {
  const method = record.meta?.payment_method;
  return record.type === "recharge" && record.status === "pending_review" &&
    !!method && !["approval", "balance"].includes(method);
}
const canCancel = x => x.status === "pending_review" && ["recharge", "refund"].includes(x.type);

function openWalletPayment(record, method, extra, payment) {
  if (!record?.id || !payment) {
    message.warning("未获取到支付信息，请从钱包订单继续支付");
    return;
  }
  providerPayment.value?.open({
    scene: "wallet", id: record.id, amount: record.amount,
    number: "#" + record.id,
    label: rechargeMethods.value.find(item => item.key === method)?.name || method,
    renew: async () => (await payWalletOrder(record.id, { method, extra })).data.payment
  }, payment);
}

function resetResume() {
  resumeOrder.value = null;
  resumeOpenId.value = "";
}

async function continuePay(record, openid) {
  if (!record || payingId.value || !canPay(record)) return;
  const method = record.meta.payment_method;
  if (needsOpenId(method) && !openid?.trim()) {
    if (resumeOrder.value) message.warning("请输入微信 OpenID");
    resumeOrder.value = record;
    return;
  }
  const extra = needsOpenId(method) ? { openid: openid.trim() } : {};
  payingId.value = record.id;
  try {
    const res = await payWalletOrder(record.id, { method, extra });
    resetResume();
    openWalletPayment(record, method, extra, res.data?.payment);
  } catch (error) {
    message.error(error.response?.data?.error || "拉起支付失败");
  } finally {
    payingId.value = null;
  }
}

async function cancelPendingOrder(record) {
  try {
    await cancelWalletOrder(record.id, { reason: "user_cancel" });
    message.success("已取消");
    fetchAll();
  } catch (error) {
    message.error(error.response?.data?.error || "取消失败");
  }
}

async function loadPage({ current }) {
  loading.value = true;
  ledgerError.value = false;
  try {
    const { data } = await listWalletTransactions({ limit: 10, offset: (current - 1) * 10 });
    ledger.value = data.items || [];
    ledgerTotal.value = data.total ?? ledger.value.length;
    ledgerPage.value = current;
  } catch {
    ledgerError.value = true;
    ledger.value = [];
  } finally {
    loading.value = false;
  }
}

// Both endpoints return newest first. Count order debits only, excluding withdrawals.
async function loadLedger() {
  const start = dayjs().startOf("month");
  let offset = 0;
  let cents = 0;
  while (true) {
    const { data } = await listWalletTransactions({ limit: 100, offset });
    const items = data.items || [];
    if (!offset) {
      ledger.value = items.slice(0, 10);
      ledgerTotal.value = data.total ?? items.length;
      ledgerPage.value = 1;
    }
    for (const item of items) {
      if (dayjs(item.created_at).isBefore(start)) return cents / 100;
      if (item.ref_type === "order" && item.amount < 0) cents += Math.round(-item.amount * 100);
    }
    offset += items.length;
    if (!items.length || offset >= ledgerTotal.value) return cents / 100;
  }
}

async function loadOrders() {
  // Wallet orders have no server-side status/type filters.
  const result = [];
  while (true) {
    const { data } = await listWalletOrders({ limit: 100, offset: result.length });
    const items = data.items || [];
    result.push(...items);
    if (!items.length || result.length >= (data.total ?? items.length)) break;
  }
  orders.value = result;
  current.value = 1;
}

async function fetchAll() {
  loading.value = true;
  ledgerError.value = orderError.value = false;
  await Promise.allSettled([
    getWallet().then(({ data }) => {
      wallet.value = data.wallet || data;
      if (overview) overview.db.balance = wallet.value.balance;
    }),
    loadLedger().then(total => { expense.value = total; }).catch(() => {
      expense.value = null;
      ledgerError.value = true;
    }),
    loadOrders().catch(() => { orderError.value = true; }),
    fetchRechargeMethods()
  ]);
  loading.value = false;
}

function showRequests() {
  filterStatus.value = filterType.value = "";
  current.value = 1;
  tab.value = "钱包订单";
  fetchAll();
}

function openRechargeModal() {
  fetchRechargeMethods();
  rechargeModalVisible.value = true;
}

function resetRechargeForm() {
  recharge.openid = "";
  rechargeFormRef.value?.clearValidate();
}

const fetchRechargeMethods = async () => {
  try {
    const res = await listPaymentProviders({ scene: "wallet" });
    const methods = (res.data?.items || [])
      .filter((x) => {
        const key = String(x?.key || "").trim();
        if (!key) return false;
        if (key === "balance") return false;
        return x?.enabled !== false;
      })
      .map((x) => ({ key: x.key, name: x.name }));
    if (!methods.find((m) => m.key === "approval")) {
      methods.unshift({ key: "approval", name: "人工审核" });
    }
    rechargeMethods.value = methods;
  } catch {
    rechargeMethods.value = [{ key: "approval", name: "人工审核" }];
  }
  if (!rechargeMethods.value.find((m) => m.key === recharge.method)) {
    recharge.method = rechargeMethods.value[0]?.key || "";
  }
};

function resetWithdrawForm() {
  withdraw.amount = null;
  withdraw.note = "";
  withdrawFormRef.value?.clearValidate();
}

async function submitRecharge() {
  if (await rechargeFormRef.value?.validate() !== true || rechargeLoading.value) return;
  if (!validAmount(recharge.amount) || !recharge.method) {
    message.warning("请确认充值金额和支付方式");
    return;
  }
  rechargeLoading.value = true;
  try {
    const { method, amount, note, openid } = recharge;
    const extra = needsOpenId(method) ? { openid: openid.trim() } : {};
    if (needsOpenId(method) && !extra.openid) {
      message.warning("请输入微信 OpenID");
      return;
    }
    const res = await createWalletRecharge({ method, amount, note, meta: {}, extra });
    if (method === "approval") message.success("充值订单已创建");
    rechargeModalVisible.value = false;
    Object.assign(recharge, { method: "approval", amount: 100, note: "" });
    resetRechargeForm();
    showRequests();
    if (method !== "approval") openWalletPayment(res.data?.order, method, extra, res.data?.payment);
  } catch (error) {
    // The recharge can already exist when the provider fails to return a checkout.
    const created = error.response?.data?.order;
    if (created?.id) {
      rechargeModalVisible.value = false;
      resetRechargeForm();
      showRequests();
      message.warning(`充值单 #${created.id} 已创建，请在钱包订单中核对状态，勿重复充值。`);
    } else {
      message.error(error.response?.data?.error || "充值失败");
    }
  } finally {
    rechargeLoading.value = false;
  }
}

const submitWithdraw = async () => {
  if (withdrawLoading.value) return;
  try {
    if (await withdrawFormRef.value?.validate() !== true || withdrawLoading.value) return;
  } catch { return; }

  if (!validAmount(withdraw.amount)) {
    message.warning("请填写有效的提现金额");
    return;
  }

  if (wallet.value.balance == null || withdraw.amount > wallet.value.balance) {
    message.warning("提现金额不能超过可用余额");
    return;
  }

  withdrawLoading.value = true;
  try {
    await createWalletWithdraw({ amount: withdraw.amount, note: withdraw.note, meta: { channel: "manual" } });
    message.success("提现订单已提交");
    withdrawModalVisible.value = false;
    resetWithdrawForm();
    showRequests();
  } catch (error) {
    message.error(error.response?.data?.error || "提现失败");
  } finally {
    withdrawLoading.value = false;
  }
};

onMounted(fetchAll);
</script>

<style scoped>
.refresh-wallet { margin-left: auto; }
.wallet-note { max-width: 240px; white-space: normal; }
.wallet-note small:empty { display: none; }
.yc-order-table button + button { margin-left: 12px; }
.modal-alert, .balance-info { margin-bottom: 14px; }
@media (max-width: 420px) {
  .yc-tabs { gap: 14px; }
}
</style>
