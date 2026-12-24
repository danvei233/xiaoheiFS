<template>
  <div class="yc-stack">
    <section v-if="order" class="yc-card">
      <div class="yc-title">
        <h2>{{ actionLabels[orderItems[0]?.action] || '' }}订单 #{{ id }}</h2>
        <OrderState :status="order.status" />
      </div>
      <div class="yc-overflow">
        <table class="yc-items">
          <thead>
            <tr><th>套餐</th><th>地域 / 线路</th><th>系统镜像</th><th>时长</th><th>数量</th><th>小计</th></tr>
          </thead>
          <tbody>
            <tr v-for="x in orderItems" :key="x.id">
              <td class="order-plan">
                {{ x.pkg?.name || (x.package_id ? '套餐 #' + x.package_id : actionLabels[x.action]) }}
                <small v-if="x.specText && x.specText !== '-'">{{ x.specText }}</small>
                <small>明细 #{{ x.id }}<template v-if="x.pkg">　套餐 #{{ x.package_id }}</template></small>
              </td>
              <td>{{ x.region?.name || '—' }} / {{ x.line?.name || '—' }}</td>
              <td>{{ x.system?.name || (x.system_id ? '系统 #' + x.system_id : '—') }}
                <small v-if="x.system">系统 #{{ x.system_id }}</small>
              </td>
              <td>{{ x.duration }}</td>
              <td>{{ x.qty }} 台</td>
              <td>{{ fmtMoney(x.amount) }}<small><OrderState :status="x.status" /></small></td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="!orderItems.length" class="yc-empty">暂无订单明细</div>
      <template v-for="x in orderItems" :key="x.id">
        <small v-for="line in x.specDetail" :key="line">{{ line }}</small>
      </template>
      <div class="yc-checkout p-paybar">
        <div>
          {{ instanceId ? actionLabels[orderItems[0].action] + '实例 #' + instanceId : '合计' }}
          <small v-if="balance != null">可用余额 {{ fmtMoney(balance) }}</small>
          <small v-if="order.coupon_discount">已优惠 {{ fmtMoney(order.coupon_discount) }}</small>
        </div>
        <strong>{{ fmtMoney(order.total_amount) }}</strong>
        <button v-if="canCancel" @click="cancelCurrent">取消订单</button>
        <template v-if="order.status === 'pending_payment'">
          <router-link v-if="insufficient && hasOtherMethod" class="yc-link" :to="rechargePath">去充值</router-link>
          <t-button v-if="insufficient && !hasOtherMethod" @click="router.push(rechargePath)">余额不足，去充值</t-button>
          <t-button v-else :disabled="!providers.length || paying" @click="showPaymentModal">
            {{ balance != null && !hasOtherMethod ? '余额支付' : '立即支付' }}
          </t-button>
        </template>
      </div>
      <div v-if="order.status === 'pending_review'" class="yc-notice">等待管理员审核。{{ order.pending_reason }}</div>
      <div v-else-if="order.status === 'rejected'" class="yc-notice">订单已驳回　{{ order.rejected_reason }}</div>
      <div v-else-if="order.status === 'active'" class="yc-notice yc-wrap">
        <CheckCircleIcon /> 订单已完成
        <router-link v-for="n in instanceIds" :key="n" class="yc-link" :to="'/console/vps/' + n">查看实例 #{{ n }}</router-link>
      </div>
      <div v-else-if="order.status === 'pending_payment' && !providers.length && !loading" class="yc-notice">
        暂无可用支付方式，请刷新订单或联系支持。
      </div>
      <div class="yc-row yc-muted yc-wrap">
        <span>订单号 {{ order.order_no || '—' }}</span>
        <span>创建时间 {{ formatOrderTime(order.created_at) }}</span>
        <button class="yc-link" :disabled="refreshing" @click="refresh">刷新订单</button>
      </div>
    </section>
    <section v-else class="yc-card">
      <div v-if="loading" class="yc-empty">正在加载订单…</div>
      <div v-else class="yc-empty">订单不存在或加载失败　<button class="yc-link" @click="load">重试</button></div>
    </section>

    <section v-if="order" class="yc-card">
      <div class="yc-title"><h2>开通进度</h2></div>
      <t-steps v-if="stepIndex >= 0" readonly :layout="screens.md ? 'horizontal' : 'vertical'" :current="stepIndex" size="small">
        <t-step-item v-for="title in ['草稿','待支付','待审核','已通过','开通中','已完成']" :key="title" :title="title" />
      </t-steps>
      <OrderState v-else :status="order.status" />
      <details v-if="events.length" class="yc-muted" :open="isProvisioning">
        <summary>开通事件（{{ events.length }}）</summary>
        <div class="order-events">
          <div v-for="(ev, index) in events" :key="index">{{ ev }}</div>
        </div>
      </details>
      <div v-if="vpsInfo" class="yc-muted">
        <div class="yc-title">
          <h2>VPS 信息</h2>
          <button class="yc-link" @click="copyVpsInfo">复制全部</button>
        </div>
        <div class="yc-row" v-for="(val, key) in vpsInfo" :key="key">
          <span>{{ key }}</span><t-typography-text copyable>{{ val }}</t-typography-text>
        </div>
      </div>
    </section>

    <section v-if="order" class="yc-card">
      <div class="yc-title"><h2>历史付款</h2></div>
      <div v-if="orderPayments.length" class="yc-overflow">
        <table class="yc-order-table">
          <thead>
            <tr><th>方式</th><th>交易号</th><th>金额</th><th>状态</th><th>时间</th></tr>
          </thead>
          <tbody>
            <tr v-for="payment in orderPayments" :key="payment.id">
              <td>{{ paymentLabel(payment.method, providers.find(p => p.key === payment.method)?.name) }}</td>
              <td>{{ payment.trade_no || '—' }}</td>
              <td>{{ fmtMoney(payment.amount) }}</td>
              <td><OrderState :status="payment.status" /></td>
              <td>{{ formatOrderTime(payment.created_at) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else class="yc-dim">暂无付款记录</div>
    </section>

    <!-- Payment Modal -->
    <t-dialog
      v-model:visible="paymentModalVisible"
      :header="'发起支付　' + fmtMoney(order?.total_amount)"
      :width="540"
      @close="closePaymentModal"
      :footer="false"
    >
      <t-form reset-type="initial" label-align="top" :data="formModel" ref="paymentFormRef" @submit="({ validateResult }) => validateResult === true && submitPayment()">
        <t-form-item label="付款方式" name="method" :rules="[{ required: true, message: '请选择付款方式' }]">
          <t-select v-model="formModel.method" placeholder="请选择付款方式" :disabled="paying">
            <t-option :label="item.name || item.key" v-for="item in providers" :key="item.key" :value="item.key">
              <template #default>
                <span style="display: inline-flex; align-items: center; gap: 8px;">
                  <CreditCardOutlined />
                  {{ item.name || item.key }}
                </span>
              </template>
            </t-option>
          </t-select>
        </t-form-item>

        <NoticeBox
          v-if="selectedProvider?.key === 'balance'"
          theme="info"
          class="payment-alert"
          :title="`钱包余额：¥${selectedProvider?.balance ?? '-'}`"
        >
          <template #icon><WalletOutlined /></template>
        </NoticeBox>

        <NoticeBox
          v-if="paymentHint"
          theme="success"
          class="payment-alert"
          :title="paymentHint"
        >
          <template #icon><InfoCircleOutlined /></template>
        </NoticeBox>

        <NoticeBox
          v-if="selectedInstructions"
          theme="warning"
          class="payment-alert"
          :title="selectedInstructions"
        >
          <template #icon><BellOutlined /></template>
        </NoticeBox>

        <!-- Approval Payment Form -->
        <template v-if="selectedProvider?.key === 'approval'">
          <t-divider class="form-divider">
            <DollarOutlined class="divider-icon" />
            人工付款信息
          </t-divider>
          <t-form-item label="付款金额" name="amount" :rules="[{ required: true, message: '请输入金额' }]">
            <t-input-number v-model="formModel.amount" :min="0" :decimal-places="2" style="width: 100%" :label="h(DollarOutlined)" />
          </t-form-item>
          <t-form-item label="交易号">
            <t-input v-model="formModel.trade_no" placeholder="请输入交易号" :maxlength="INPUT_LIMITS.PAYMENT_TRADE_NO" />
          </t-form-item>
          <t-form-item label="截图 URL">
            <t-input v-model="formModel.screenshot_url" placeholder="请输入付款截图链接" :maxlength="INPUT_LIMITS.URL" />
          </t-form-item>
          <t-form-item label="备注">
            <t-textarea v-model="formModel.note" :autosize="{minRows:3,maxRows:12}" placeholder="请输入备注信息" :maxlength="INPUT_LIMITS.PAYMENT_NOTE" show-limit-number />
          </t-form-item>
          <t-button theme="primary" variant="base" type="submit" :loading="paying" block class="submit-btn">
            <CheckOutlined />
            提交付款信息
          </t-button>
        </template>

        <!-- Dynamic Schema Form -->
        <template v-else>
          <t-divider class="form-divider">
            <PayCircleOutlined class="divider-icon" />
            支付信息
          </t-divider>
          <template v-for="field in schemaFields" :key="field.key">
            <t-form-item
              :label="field.label"
              :name="field.key"
              :rules="field.required ? [{ required: true, message: `请输入${field.label}` }] : []"
            >
              <t-input
                v-if="field.type === 'text'"
                v-model="formModel[field.key]"
                :placeholder="field.placeholder"
              />
              <t-input type="password"
                v-else-if="field.type === 'password'"
                v-model="formModel[field.key]"
                :placeholder="field.placeholder"
              />
              <t-input-number
                v-else-if="field.type === 'number'"
                v-model="formModel[field.key]"
                :placeholder="field.placeholder"
                style="width: 100%"
              />
              <t-switch v-else-if="field.type === 'boolean'" v-model="formModel[field.key]" />
              <t-textarea
                v-else-if="field.type === 'textarea'"
                v-model="formModel[field.key]"
                :placeholder="field.placeholder"
                :autosize="{minRows:3,maxRows:12}"
              />
              <t-select v-else-if="field.type === 'select'" v-model="formModel[field.key]" :placeholder="field.placeholder">
                <t-option :label="String(opt.label)" v-for="opt in field.options || []" :key="opt.value" :value="opt.value">
                  {{ opt.label }}
                </t-option>
              </t-select>
              <t-input v-else v-model="formModel[field.key]" :placeholder="field.placeholder" />
            </t-form-item>
          </template>
          <t-button theme="primary" variant="base" type="submit" :loading="paying" block class="submit-btn">
            <PayCircleOutlined />
            发起支付
          </t-button>
        </template>
      </t-form>
    </t-dialog>

    <ProviderPayment ref="providerPayment" @settled="store.fetchOrderDetail(id)" />
  </div>
</template>

<script setup>
import { paymentLabel } from "@/utils/paymentMethod";
import { computed, inject, onMounted, onBeforeUnmount, reactive, ref, watch, h } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useOrdersStore } from "@/stores/orders";
import { useCatalogStore } from "@/stores/catalog";
import { useAuthStore } from "@/stores/auth";
import { submitOrderPayment, listPaymentProviders, createOrderPayment, cancelOrder, listVps } from "@/services/user";
import dayjs from "dayjs";
import OrderState from "./OrderState.vue";
import { message, Modal, useBreakpoints } from "@/ui/feedback";
import { INPUT_LIMITS } from "@/constants/inputLimits";
import ProviderPayment from "./ProviderPayment.vue";
import { createSseConnection } from "@/services/sse";
import {
  WalletIcon as PayCircleOutlined, CheckCircleIcon, CreditcardIcon as CreditCardOutlined,
  WalletIcon as WalletOutlined, InfoCircleIcon as InfoCircleOutlined,
  NotificationIcon as BellOutlined, MoneyIcon as DollarOutlined, CheckIcon as CheckOutlined
} from "tdesign-icons-vue-next";

const loading = ref(true);
const refreshing = ref(false);
const providerPayment = ref();
const overview = inject("overview", null);
const instanceIds = ref([]);
const actionLabels = { create: "新购", resize: "变配", renew: "续费", emergency_renew: "紧急续费", refund: "退款" };

const route = useRoute();
const router = useRouter();
const store = useOrdersStore();
const auth = useAuthStore();
const catalog = useCatalogStore();
const id = route.params.id;

const ready = ref(false);
const order = computed(() => {
  if (!ready.value) return null;
  const row = store.currentOrder;
  if (!row || String(row.id ?? row.ID) !== String(id)) return null;
  return {
    id: row.id ?? row.ID,
    order_no: row.order_no ?? row.OrderNo,
    status: row.status ?? row.Status,
    total_amount: row.total_amount ?? row.TotalAmount,
    coupon_discount: row.coupon_discount ?? row.CouponDiscount,
    rejected_reason: row.rejected_reason ?? row.RejectedReason,
    pending_reason: row.pending_reason ?? row.PendingReason,
    created_at: row.created_at ?? row.CreatedAt
  };
});

const canCancel = computed(() => {
  const status = order.value?.status || "";
  return status === "pending_payment" || status === "pending_review";
});

const orderItems = computed(() => !order.value ? [] : store.orderItems.map(row => {
  const raw = row.spec ?? row.Spec;
  const spec = (typeof raw === "string" ? tryParseJson(raw) : raw) || {};
  const action = row.action ?? row.Action;
  const packageId = row.package_id || row.PackageID || spec.target_package_id;
  const systemId = row.system_id ?? row.SystemID;
  const pkg = findPackage(packageId);
  const line = catalog.planGroups.find(g => g.id === pkg?.plan_group_id) ||
    catalog.lines.find(g => g.id === pkg?.plan_group_id);
  const region = catalog.regions.find(r => r.id === line?.region_id);
  const system = catalog.systemImages.find(s => s.id === systemId);
  const months = spec.duration_months || row.duration_months || row.DurationMonths;
  const duration = action === "resize" ? "本周期剩余时长" : months ? months + " 个月" :
    spec.renew_days ? spec.renew_days + " 天" : "—";
  return {
    id: row.id ?? row.ID,
    package_id: packageId,
    system_id: systemId,
    pkg, line, region, system, action, spec, duration,
    specText: formatSpec(spec, row),
    specDetail: formatSpecDetail(spec, row),
    qty: row.qty ?? row.Qty,
    amount: row.amount ?? row.Amount,
    status: row.status ?? row.Status
  };
}));
const instanceId = computed(() => orderItems.value[0]?.spec.vps_id);

const orderPayments = computed(() =>
  store.orderPayments.map((row) => ({
    id: row.id ?? row.ID,
    method: row.method ?? row.Method,
    amount: row.amount ?? row.Amount,
    trade_no: row.trade_no ?? row.TradeNo,
    status: row.status ?? row.Status,
    created_at: row.created_at ?? row.CreatedAt
  }))
);

const screens = useBreakpoints();
const formatOrderTime = (raw) => raw && dayjs(raw).isValid() ? dayjs(raw).format("YYYY-MM-DD HH:mm:ss") : raw || "-";

const findPackage = (packageId) => {
  if (!packageId) return null;
  return catalog.packages.find((pkg) => String(pkg.id) === String(packageId)) || null;
};

const formatSpec = (spec, row) => {
  const payload = typeof spec === "string" ? tryParseJson(spec) : spec || {};
  const action = String(row?.action ?? row?.Action ?? "");
  if (action === "resize") {
    const currentCpu = toNum(payload?.current_cpu);
    const currentMem = toNum(payload?.current_mem_gb);
    const currentDisk = toNum(payload?.current_disk_gb);
    const currentBw = toNum(payload?.current_bw_mbps);
    const targetCpu = toNum(payload?.target_cpu);
    const targetMem = toNum(payload?.target_mem_gb);
    const targetDisk = toNum(payload?.target_disk_gb);
    const targetBw = toNum(payload?.target_bw_mbps);
    if (targetCpu || targetMem || targetDisk || targetBw || currentCpu || currentMem || currentDisk || currentBw) {
      const summary = [];
      summary.push(`CPU ${fmtPair(currentCpu, targetCpu)}`);
      summary.push(`内存 ${fmtPair(currentMem, targetMem)}G`);
      summary.push(`磁盘 ${fmtPair(currentDisk, targetDisk)}G`);
      summary.push(`带宽 ${fmtPair(currentBw, targetBw)}M`);
      return summary.join(" / ");
    }
  }
  const pkg = findPackage(row?.package_id ?? row?.PackageID);
  const baseCores = Number(pkg?.cores ?? 0);
  const baseMem = Number(pkg?.memory_gb ?? 0);
  const baseDisk = Number(pkg?.disk_gb ?? 0);
  const baseBw = Number(pkg?.bandwidth_mbps ?? 0);
  const addCores = Number(payload?.add_cores ?? 0);
  const addMem = Number(payload?.add_mem_gb ?? 0);
  const addDisk = Number(payload?.add_disk_gb ?? 0);
  const addBw = Number(payload?.add_bw_mbps ?? 0);
  const totalCores = baseCores + addCores;
  const totalMem = baseMem + addMem;
  const totalDisk = baseDisk + addDisk;
  const totalBw = baseBw + addBw;
  const parts = [];
  if (totalCores || totalMem || totalDisk || totalBw || baseCores || baseMem || baseDisk || baseBw) {
    parts.push(`CPU ${totalCores}`);
    parts.push(`内存 ${totalMem}G`);
    parts.push(`磁盘 ${totalDisk}G`);
    parts.push(`带宽 ${totalBw}M`);
  }
  return parts.length ? parts.join(" / ") : "-";
};

const formatSpecDetail = (spec, row) => {
  const payload = typeof spec === "string" ? tryParseJson(spec) : spec || {};
  const action = String(row?.action ?? row?.Action ?? "");
  if (action !== "resize") return [];

  const currentCpu = toNum(payload?.current_cpu);
  const currentMem = toNum(payload?.current_mem_gb);
  const currentDisk = toNum(payload?.current_disk_gb);
  const currentBw = toNum(payload?.current_bw_mbps);
  const targetCpu = toNum(payload?.target_cpu);
  const targetMem = toNum(payload?.target_mem_gb);
  const targetDisk = toNum(payload?.target_disk_gb);
  const targetBw = toNum(payload?.target_bw_mbps);
  const currentPkg = toNum(payload?.current_package_id);
  const targetPkg = toNum(payload?.target_package_id);
  const currentMonthly = Number(payload?.current_monthly || 0);
  const targetMonthly = Number(payload?.target_monthly || 0);
  const chargeAmount = Number(payload?.charge_amount || 0);
  const refundAmount = Number(payload?.refund_amount || 0);
  const refundToWallet = !!payload?.refund_to_wallet;

  const lines = [];
  lines.push(
    `原配置：CPU ${showNum(currentCpu)}核 / 内存 ${showNum(currentMem)}G / 磁盘 ${showNum(currentDisk)}G / 带宽 ${showNum(currentBw)}M` +
      (currentPkg ? ` / 套餐ID ${currentPkg}` : "")
  );
  lines.push(
    `新配置：CPU ${showNum(targetCpu)}核 / 内存 ${showNum(targetMem)}G / 磁盘 ${showNum(targetDisk)}G / 带宽 ${showNum(targetBw)}M` +
      (targetPkg ? ` / 套餐ID ${targetPkg}` : "")
  );

  const changes = [];
  pushDelta(changes, "CPU", currentCpu, targetCpu, "核");
  pushDelta(changes, "内存", currentMem, targetMem, "G");
  pushDelta(changes, "磁盘", currentDisk, targetDisk, "G");
  pushDelta(changes, "带宽", currentBw, targetBw, "M");
  if (currentMonthly || targetMonthly) {
    changes.push(`月费 ${fmtMoney(currentMonthly)} -> ${fmtMoney(targetMonthly)}`);
  }
  if (chargeAmount > 0) {
    changes.push(`补差价 ${fmtMoney(chargeAmount)}`);
  } else if (refundAmount > 0) {
    changes.push(`退款 ${fmtMoney(refundAmount)}${refundToWallet ? "（退回钱包）" : ""}`);
  }
  lines.push(`变动说明：${changes.length ? changes.join("，") : "无配置变化"}`);
  return lines;
};

const toNum = (val) => {
  const n = Number(val);
  return Number.isFinite(n) ? n : 0;
};

const showNum = (val) => (Number.isFinite(Number(val)) ? Number(val) : 0);

const fmtPair = (from, to) => {
  if (!from && !to) return "-";
  return `${showNum(from)} -> ${showNum(to)}`;
};

const fmtMoney = (val) => `¥${Number(val || 0).toFixed(2)}`;

const pushDelta = (out, label, from, to, unit) => {
  if (!Number.isFinite(from) || !Number.isFinite(to)) return;
  const diff = to - from;
  if (diff === 0) {
    out.push(`${label} 无变化`);
    return;
  }
  const sign = diff > 0 ? "+" : "";
  out.push(`${label} ${sign}${diff}${unit}`);
};

const tryParseJson = (text) => {
  try {
    return JSON.parse(text);
  } catch {
    return {};
  }
};

const stepIndex = computed(() => {
  const status = order.value?.status || "";
  const steps = ["draft", "pending_payment", "pending_review", "approved", "provisioning", "active"];
  return steps.indexOf(status);
});

const isProvisioning = computed(() => {
  if ((order.value?.status || "") === "provisioning") return true;
  return orderItems.value.some((item) => (item.status || "") === "provisioning");
});

const instanceCount = computed(() =>
  orderItems.value.reduce((sum, item) => sum + Math.max(0, Number(item.qty || 0)), 0)
);

// Unified form model for validation
const formModel = reactive({
  method: "",
  amount: 0,
  trade_no: "",
  note: "",
  screenshot_url: ""
});

const providers = ref([]);
const paying = ref(false);
const paymentHint = ref("");
const paymentFormRef = ref();
const paymentModalVisible = ref(false);

const balance = computed(() => providers.value.find(p => p.key === "balance")?.balance);
const hasOtherMethod = computed(() => providers.value.some(p => p.key !== "balance"));
const insufficient = computed(() => balance.value != null && balance.value < order.value?.total_amount);
const rechargePath = "/console/billing?tab=recharge&order=" + id;

const syncPayAmountFromOrder = () => {
  const raw = order.value?.total_amount ?? order.value?.totalAmount;
  if (raw === undefined || raw === null || raw === "") return;
  const amount = Number(raw);
  if (!Number.isFinite(amount)) return;
  formModel.amount = amount;
};

watch(
  () => order.value?.total_amount ?? order.value?.totalAmount,
  () => {
    syncPayAmountFromOrder();
  },
  { immediate: true }
);

const showPaymentModal = () => {
  syncPayAmountFromOrder();
  paymentModalVisible.value = true;
};

const closePaymentModal = () => {
  paymentModalVisible.value = false;
  paymentHint.value = "";
  if ("openid" in formModel) formModel.openid = "";
};

const normalizeSchemaFields = (schemaJson) => {
  if (!schemaJson) return [];
  try {
    const parsed = typeof schemaJson === "string" ? JSON.parse(schemaJson) : schemaJson;
    if (Array.isArray(parsed)) return parsed;
    if (Array.isArray(parsed.fields)) return parsed.fields;
    if (parsed && typeof parsed === "object") {
      const props = parsed.properties || {};
      const required = new Set(parsed.required || []);
      return Object.keys(props).map((key) => {
        const prop = props[key] || {};
        const enumValues = Array.isArray(prop.enum) ? prop.enum : null;
        const type = enumValues
          ? "select"
          : prop.format === "password"
            ? "password"
            : prop.format === "textarea"
              ? "textarea"
              : prop.type === "number" || prop.type === "integer"
                ? "number"
                : prop.type === "boolean"
                  ? "boolean"
                  : "text";
        return {
          key,
          label: prop.title || prop.label || key,
          type,
          required: required.has(key),
          placeholder: prop.description || prop.placeholder || "",
          default: prop.default,
          options: enumValues
            ? enumValues.map((value) => ({
                label: String(value),
                value
              }))
            : []
        };
      });
    }
    return [];
  } catch {
    return [];
  }
};

const selectedProvider = computed(() => providers.value.find((item) => item.key === formModel.method));
const schemaFields = computed(() => {
  const provider = selectedProvider.value;
  if (!provider?.schema_json) return [];
  if (["approval", "balance", "custom", "yipay"].includes(provider.key || "")) return [];
  return normalizeSchemaFields(provider.schema_json);
});
const selectedInstructions = computed(() => {
  const configJson = selectedProvider.value?.config_json;
  if (!configJson) return "";
  try {
    const parsed = JSON.parse(configJson);
    return parsed.instructions || parsed.notice || "";
  } catch {
    return "";
  }
});

watch(
  () => formModel.method,
  (val, oldVal) => {
    if (!val) return;
    paymentHint.value = "";
    // Clean up previous schema fields from formModel
    if (oldVal) {
      const oldProvider = providers.value.find(p => p.key === oldVal);
      if (oldProvider?.schema_json && !["approval", "balance", "custom", "yipay"].includes(oldVal)) {
        const oldFields = normalizeSchemaFields(oldProvider.schema_json);
        oldFields.forEach(field => {
          delete formModel[field.key];
        });
      }
    }
    if (val === "approval") syncPayAmountFromOrder();
    // Initialize new schema fields
    schemaFields.value.forEach((field) => {
      if (formModel[field.key] === undefined) {
        if (field.type === "boolean") {
          formModel[field.key] = field.default ?? false;
        } else {
          formModel[field.key] = field.default ?? "";
        }
      }
    });
  }
);

const submitPayment = async () => {
  if (paying.value || order.value?.status !== "pending_payment") return;
  if (formModel.method === "balance" && insufficient.value) {
    message.warning("余额不足，请先充值或更换支付方式");
    return;
  }
  // Validate form before submission
  try {
    if (await paymentFormRef.value?.validate() !== true || paying.value) return;
  } catch (e) {
    return;
  }

  if (!formModel.method) {
    message.warning("请选择付款方式");
    return;
  }
  if (String(formModel.method || "").length > INPUT_LIMITS.PAYMENT_METHOD) {
    message.error(`付款方式长度不能超过 ${INPUT_LIMITS.PAYMENT_METHOD} 个字符`);
    return;
  }
  if (String(formModel.trade_no || "").length > INPUT_LIMITS.PAYMENT_TRADE_NO) {
    message.error(`交易号长度不能超过 ${INPUT_LIMITS.PAYMENT_TRADE_NO} 个字符`);
    return;
  }
  if (String(formModel.screenshot_url || "").length > INPUT_LIMITS.URL) {
    message.error(`截图链接长度不能超过 ${INPUT_LIMITS.URL} 个字符`);
    return;
  }
  if (String(formModel.note || "").length > INPUT_LIMITS.PAYMENT_NOTE) {
    message.error(`备注长度不能超过 ${INPUT_LIMITS.PAYMENT_NOTE} 个字符`);
    return;
  }
  paying.value = true;
  try {
    if (formModel.method === "approval") {
      await submitOrderPayment(id, { ...formModel, amount: Number(formModel.amount || 0) }, `pay-${Date.now()}`);
      message.success("已提交付款信息");
      closePaymentModal();
      await store.fetchOrderDetail(id);
      return;
    }
    const payload = { method: formModel.method, extra: {} };
    if (schemaFields.value.some(field => field.key === "openid")) {
      payload.extra.openid = String(formModel.openid || "").trim();
      if (!payload.extra.openid) {
        message.warning("请输入微信 OpenID");
        return;
      }
    }
    const res = await createOrderPayment(id, payload);
    const result = res.data || {};
    if (result.extra?.instructions) {
      paymentHint.value = result.extra.instructions;
    }

    if (disposed) return;
    if (result.paid) {
      if (formModel.method === "balance" && result.balance != null) {
        selectedProvider.value.balance = result.balance;
        if (overview) overview.db.balance = result.balance;
      }
      message.success("支付完成");
      closePaymentModal();
      await store.fetchOrderDetail(id);
      return;
    }
    if (result.status === "manual") {
      message.info("该方式需要人工处理，请按提示完成支付");
      return;
    }
    providerPayment.value.open({
      scene: "order", id, number: order.value.order_no || "#" + id,
      amount: order.value.total_amount, label: selectedProvider.value?.name || payload.method,
      renew: async () => (await createOrderPayment(id, payload)).data
    }, result);
    closePaymentModal();
  } catch (e) {
    message.error(e.response?.data?.error || "发起支付失败");
  } finally {
    paying.value = false;
  }
};

const events = ref([]);
let disposed = false;
let sse;
let pollingTimer;
let vpsRetryTimer;
const hasAutoNavigated = ref(false);

const getBase = () => import.meta.env.VITE_API_BASE || "";

const startSse = () => {
  if (disposed || !auth.token) return;
  sse?.close();
  sse = createSseConnection(`${getBase()}/api/v1/orders/${id}/events`, {
    headers: { Authorization: `Bearer ${auth.token}` },
    onMessage: (msg) => {
      if (msg.data) {
        events.value.unshift(msg.data);
      }
    }
  });
};

const parseVpsInfo = (text) => {
  // The event stream contains JSON status updates as well as access details.
  if (text.trim().startsWith("{")) {
    const payload = tryParseJson(text);
    const info = payload?.access_info || payload?.vps_info;
    return info && typeof info === "object" ? info : null;
  }
  const info = {};
  const lines = text.split(/\n|\r/).map((line) => line.trim()).filter(Boolean);
  lines.forEach((line) => {
    if (line.includes(":")) {
      const [key, ...rest] = line.split(":");
      info[key.trim()] = rest.join(":").trim();
    } else if (line.includes("=")) {
      const [key, ...rest] = line.split("=");
      info[key.trim()] = rest.join("=").trim();
    }
  });
  return Object.keys(info).length ? info : null;
};

const vpsInfo = computed(() => {
  for (const ev of events.value) {
    const parsed = parseVpsInfo(ev);
    if (parsed) return parsed;
  }
  return null;
});

const copyToClipboard = async (text) => {
  if (navigator?.clipboard?.writeText) {
    await navigator.clipboard.writeText(text);
    return;
  }
  const textarea = document.createElement("textarea");
  textarea.value = text;
  textarea.setAttribute("readonly", "readonly");
  textarea.style.position = "fixed";
  textarea.style.left = "-9999px";
  document.body.appendChild(textarea);
  textarea.select();
  const ok = document.execCommand("copy");
  document.body.removeChild(textarea);
  if (!ok) {
    throw new Error("copy failed");
  }
};

const copyVpsInfo = async () => {
  if (!vpsInfo.value) return;
  const text = Object.entries(vpsInfo.value)
    .map(([k, v]) => `${k}: ${v}`)
    .join("\n");
  try {
    await copyToClipboard(text);
    message.success("已复制 VPS 信息");
  } catch {
    message.error("当前环境不支持复制，请手动复制");
  }
};

const stopPolling = () => {
  if (pollingTimer) {
    clearInterval(pollingTimer);
    pollingTimer = undefined;
  }
};

const startPolling = () => {
  if (pollingTimer) return;
  pollingTimer = setInterval(async () => {
    try {
      await store.fetchOrderDetail(id);
    } catch {
      // ignore transient errors; next tick will retry
    }
  }, 3000);
};

const stopVpsRetry = () => {
  if (vpsRetryTimer) {
    clearInterval(vpsRetryTimer);
    vpsRetryTimer = undefined;
  }
};

const tryAutoNavigateToVps = async () => {
  if (hasAutoNavigated.value) return;
  if (instanceCount.value !== 1) return;
  const orderItemId = orderItems.value[0]?.id;
  if (!orderItemId) return;

  try {
    const res = await listVps();
    const items = res.data?.items || [];
    const vps = items.find((row) => String(row.order_item_id) === String(orderItemId));
    const vpsId = vps?.id;
    if (!vpsId || disposed) return;
    hasAutoNavigated.value = true;
    stopPolling();
    stopVpsRetry();
    await router.push(`/console/vps/${vpsId}`);
  } catch {
    // ignore and retry if scheduled
  }
};

async function loadProviders() {
  const res = await listPaymentProviders({ scene: "order" });
  providers.value = (res.data?.items || []).map(p => ({ ...p, name: paymentLabel(p.key, p.name) }));
  if (!providers.value.some(p => p.key === formModel.method)) {
    formModel.method = providers.value[0]?.key || "";
  }
}

async function load() {
  loading.value = true;
  await Promise.allSettled([
    loadProviders(),
    catalog.packages.length ? null : catalog.fetchCatalog(),
    store.fetchOrderDetail(id).then(() => {
      ready.value = true;
      startSse();
    })
  ]);
  loading.value = false;
}

onMounted(load);

watch(
  () => isProvisioning.value,
  (val) => {
    if (val) startPolling();
    else stopPolling();
  },
  { immediate: true }
);

watch(
  () => order.value?.status,
  async (status, prev) => {
    if (hasAutoNavigated.value) return;
    if (status === "active" && (prev !== "provisioning" || instanceCount.value !== 1)) {
      if (instanceId.value && orderItems.value[0].action !== "refund") {
        instanceIds.value = [instanceId.value];
      } else if (orderItems.value.some(x => x.action === "create")) {
        const ids = new Set(orderItems.value.map(x => x.id));
        const res = await listVps().catch(() => null);
        instanceIds.value = (res?.data?.items || []).filter(x => ids.has(x.order_item_id)).map(x => x.id);
      }
    }
    if (prev === "provisioning" && status === "active") {
      await tryAutoNavigateToVps();
      if (!disposed && !hasAutoNavigated.value && instanceCount.value === 1) {
        stopVpsRetry();
        let attempts = 0;
        vpsRetryTimer = setInterval(async () => {
          attempts += 1;
          await tryAutoNavigateToVps();
          if (hasAutoNavigated.value || attempts >= 20) {
            stopVpsRetry();
          }
        }, 3000);
      }
    }
  }
);

const refresh = async () => {
  refreshing.value = true;
  await Promise.allSettled([store.refreshOrder(id), loadProviders()]);
  refreshing.value = false;
};

const cancelCurrent = async () => {
  if (!canCancel.value) return;
  Modal.confirm({
    title: "撤销订单",
    content: "撤销后订单将变为已取消，无法继续支付。确认撤销吗？",
    okText: "确认撤销",
    cancelText: "暂不撤销",
    onOk: async () => {
      await cancelOrder(id);
      message.success("订单已撤销");
      await store.fetchOrderDetail(id);
    }
  });
};

onBeforeUnmount(() => {
  disposed = true;
  sse?.close();
  stopPolling();
  stopVpsRetry();
});

</script>

<style scoped>
.order-plan { white-space: normal; max-width: 300px; }
.order-events { max-height: 260px; overflow: auto; white-space: pre-wrap; }
.order-events > div { border-bottom: 1px solid var(--line); padding: 8px 0; }
.payment-alert { margin-bottom: 14px; }
.yc-muted .yc-link { margin-left: auto; }
@media (max-width: 700px) {
  .yc-order-table td:nth-child(2) { max-width: 36vw; }
  .yc-order-table td:last-child { grid-column: 1 / -1; }
}
</style>
