<template>
  <t-card v-if="canView" title="异常收款" :bordered="false" class="payment-exceptions">
    <template #actions>
      <t-button variant="outline" :disabled="loading || submitting" @click="load(offset)">刷新</t-button>
    </template>
    <p>请逐笔核对渠道流水。这里只处理异常收款，业务退款仍在原业务页面操作。</p>
    <p v-if="failed" role="alert">加载异常收款失败，请刷新重试。</p>
    <RecordTable v-else :columns="columns" :data-source="rows" :loading="loading" :pagination="false" row-key="id">
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'scene'">
          {{ record.scene === 'wallet' ? '钱包充值' : '订单支付' }} #{{ record.target_id }}
          <small>{{ paymentLabel(record.method) }}</small>
        </template>
        <template v-else-if="column.key === 'trade_no'">
          {{ record.trade_no || '—' }}<small>商户单号 {{ record.merchant_no || '—' }}</small>
        </template>
        <template v-else-if="column.key === 'amount_cents'">{{ money(record.amount_cents) }}</template>
        <template v-else-if="column.key === 'reason'">{{ reasons[record.reason] || record.reason }}</template>
        <template v-else-if="column.key === 'created_at'">{{ dayjs.unix(record.created_at).format("YYYY-MM-DD HH:mm:ss") }}</template>
        <template v-else-if="column.key === 'status'">
          {{ states[record.status] || record.status }}
          <small v-if="record.refund_no">退款单号 {{ record.refund_no }}</small>
          <small v-if="record.admin_id">操作员 #{{ record.admin_id }}</small>
        </template>
        <template v-else-if="column.key === 'actions'">
          <t-button v-if="canEdit && refundAllowed(record, record.trade_no)" theme="danger" variant="text"
            :disabled="loading || submitting" @click="confirm(record)">原路退款</t-button>
          <span v-else>—</span>
        </template>
      </template>
      <template #emptyText>暂无异常收款</template>
    </RecordTable>
    <div v-if="offset || rows.length === limit" class="paging">
      <t-button variant="outline" :disabled="!offset || loading || submitting" @click="load(offset - limit)">上一页</t-button>
      第 {{ offset / limit + 1 }} 页
      <t-button variant="outline" :disabled="rows.length < limit || loading || submitting" @click="load(offset + limit)">下一页</t-button>
    </div>
    <t-dialog :visible="!!selected" header="确认退回异常收款" :footer="false" :close-on-overlay-click="false"
      :close-on-esc-keydown="!submitting" :close-btn="!submitting" @close="cancel">
      <template v-if="selected">
        <NoticeBox theme="warning" title="此操作将向支付渠道发起全额原路退款，提交后无法撤销。请先核实已收款且未曾退款。" />
        <p>退款金额 <strong>{{ money(selected.amount_cents) }}</strong></p>
        <p>渠道交易号 {{ selected.trade_no }}</p>
        <t-input v-model="confirmation" placeholder="输入完整渠道交易号确认退款" :disabled="submitting" />
        <div class="paging">
          <t-button variant="outline" :disabled="submitting" @click="cancel">取消</t-button>
          <t-button theme="danger" :loading="submitting" :disabled="!valid" @click="refund">确认原路退款</t-button>
        </div>
      </template>
    </t-dialog>
  </t-card>
</template>

<script setup lang="ts">
import { computed, inject, onMounted, ref } from "vue";
import dayjs from "dayjs";
import { listPaymentExceptions, refundPaymentException } from "@/services/admin";
import type { PaymentException } from "@/services/types";
import { message } from "@/ui/feedback";
import { paymentLabel } from "@/utils/paymentMethod";
import { refundAllowed } from "./paymentException";

const admin = inject<{ hasPermission: (key: string) => boolean }>("adminConsole");
const canView = computed(() => admin?.hasPermission("payment.list"));
const canEdit = computed(() => canView.value && admin?.hasPermission("payment.update"));
const reasons = {
  amount_mismatch: "金额不符", late_payment: "逾期到账", duplicate_payment: "重复付款",
  trade_mismatch: "交易号不符", approval_unknown: "审批结果待核实", unconfirmed: "收款待确认"
};
const states = { manual: "待人工核实", refunding: "退款中", refunded: "已退款", refund_unknown: "退款结果待核实" };
const columns = [
  { title: "关联单据 / 渠道", key: "scene" }, { title: "渠道交易号", key: "trade_no" },
  { title: "金额", key: "amount_cents", width: 110 }, { title: "原因", key: "reason" },
  { title: "记录时间", key: "created_at" }, { title: "处理状态", key: "status" },
  { title: "操作", key: "actions", width: 112 }
];
const money = (cents: number) => "¥" + (cents / 100).toFixed(2);
const limit = 20;
const offset = ref(0);
const rows = ref<PaymentException[]>([]);
const loading = ref(false);
const failed = ref(false);
const selected = ref<PaymentException>();
const confirmation = ref("");
const submitting = ref(false);
const valid = computed(() => canEdit.value && selected.value && refundAllowed(selected.value, confirmation.value));

async function load(next: number) {
  if (!canView.value || loading.value) return;
  loading.value = true;
  try {
    const { data } = await listPaymentExceptions({ limit, offset: next });
    rows.value = data.items || [];
    offset.value = next;
    failed.value = false;
  } catch {
    failed.value = true;
  } finally {
    loading.value = false;
  }
}

function confirm(record: PaymentException) {
  selected.value = record;
  confirmation.value = "";
}

function cancel() {
  if (submitting.value) return;
  selected.value = undefined;
  confirmation.value = "";
}

async function refund() {
  if (submitting.value || !selected.value || !valid.value) return;
  submitting.value = true;
  try {
    await refundPaymentException(selected.value.id, confirmation.value);
    message.info("退款请求已提交，请核对处理状态。");
  } catch {
    message.warning("未能确认退款结果，请核对支付渠道流水，勿重复提交。");
  } finally {
    submitting.value = false;
    cancel();
    await load(offset.value);
  }
}

onMounted(() => load(0));
</script>

<style scoped>
.payment-exceptions { margin-top: 20px; overflow-wrap: anywhere; }
small { display: block; color: var(--td-text-color-secondary); }
.paging { display: flex; align-items: center; justify-content: flex-end; gap: 12px; margin-top: 16px; }
p { margin-block: 8px; overflow-wrap: anywhere; }
</style>
