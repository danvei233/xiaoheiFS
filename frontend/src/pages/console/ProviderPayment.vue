<template>
  <t-dialog :visible="!!session" header="收银台" :footer="false" :width="448" placement="center"
    :close-on-overlay-click="false" @close="close">
    <section v-if="session" class="cashier">
      <div class="summary">
        <div>
          <span>{{ wallet ? '钱包充值' : '订单支付' }}</span>
          <strong><small>¥</small>{{ Number(session.amount).toFixed(2) }}</strong>
        </div>
        <div v-if="deadline && active" class="countdown" :class="{ urgent: deadline - now <= 60000 }">
          <TimeIcon /> 剩余 {{ timeLeft(deadline, now) }}
        </div>
      </div>

      <div class="stage">
        <template v-if="phase === 'paid'">
          <CheckCircleIcon class="symbol success" />
          <h3>{{ wallet ? '充值成功' : '支付成功' }}</h3>
        </template>
        <template v-else-if="renewable">
          <TimeIcon class="symbol" />
          <h3>{{ phase === 'expired' ? '支付已过期' : '支付已关闭' }}</h3>
          <p>刷新后继续支付原订单。若已扣款，请先查询结果。</p>
          <t-button :loading="renewing" :disabled="checking" @click="check('renew')">
            <RefreshIcon />刷新支付信息
          </t-button>
        </template>
        <template v-else-if="phase !== 'pending' || !action">
          <ErrorCircleIcon class="symbol" />
          <h3>{{ stateText }}</h3>
          <p>若已扣款，请勿重复付款。</p>
        </template>
        <template v-else-if="action.kind === 'qr'">
          <div class="qr">
            <img v-if="qr" :src="qr" alt="支付二维码" />
            <span v-else-if="qrError">二维码生成失败</span>
            <t-loading v-else />
          </div>
          <h3><ScanIcon /> 请使用{{ scanApp }}扫码支付</h3>
          <a v-if="mobileLink" :href="mobileLink" target="_blank" rel="noopener noreferrer"
            @click="guardLaunch">在本机打开支付链接 <JumpIcon /></a>
        </template>
        <template v-else>
          <component :is="webTarget ? JumpIcon : MobileIcon" class="symbol" />
          <h3>{{ webTarget ? '前往支付页面' : '打开支付应用' }}</h3>
          <p v-if="webTarget">即将前往 {{ webTarget }}，付款后请返回本页。</p>
          <p v-else-if="action.kind === 'jsapi'">请在微信内打开此页面，确认后发起支付。</p>
          <p v-else>请在手机上打开对应的支付应用完成付款。</p>
          <form v-if="action.kind === 'form'" method="post" :action="action.url" target="_blank"
            rel="noopener noreferrer" @submit="guardLaunch">
            <input v-for="(value, name) in action.fields" :key="name" type="hidden" :name="name" :value="value" />
            <t-button type="submit" :disabled="launching">前往支付</t-button>
          </form>
          <t-button v-else-if="action.kind === 'jsapi'" :disabled="launching" @click="invokeWechat">微信支付</t-button>
          <a v-else class="launch" :href="action.url" :target="webTarget ? '_blank' : '_self'"
            rel="noopener noreferrer" :aria-disabled="launching" @click="guardLaunch">
            {{ webTarget ? '前往支付' : '打开支付应用' }}
          </a>
        </template>
      </div>

      <dl>
        <div><dt>支付方式</dt><dd>{{ session.label }}</dd></div>
        <div><dt>{{ wallet && merchant ? '商户单号' : '订单号' }}</dt><dd>{{ wallet && merchant ? merchant : session.number }}</dd></div>
      </dl>
      <p v-if="notice" class="notice" role="status">{{ notice }}</p>
      <t-button v-if="finished" block @click="close">完成</t-button>
      <div v-else class="result">
        <span>{{ active ? '自动查询支付结果' : '已完成付款？' }}</span>
        <t-button theme="primary" variant="text" :loading="checking" :disabled="renewing"
          @click="check('manual')">查询支付结果</t-button>
      </div>
    </section>
  </t-dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, shallowRef } from "vue";
import DOMPurify from "dompurify";
import QRCode from "qrcode";
import { CheckCircleIcon, ErrorCircleIcon, JumpIcon, MobileIcon, RefreshIcon, ScanIcon, TimeIcon } from "tdesign-icons-vue-next";
import { getPaymentStatus } from "@/services/user";
import type { PaymentCreateResult } from "@/services/types";
import { paymentAction, paymentDeadline, paymentPhase, timeLeft } from "./payment";

type Session = {
  scene: "wallet" | "order";
  id: number | string;
  number: string;
  label: string;
  amount: number;
  renew: () => Promise<PaymentCreateResult>;
};

const emit = defineEmits(["settled"]);
const session = shallowRef<Session>();
const action = shallowRef<ReturnType<typeof paymentAction>>();
const phase = ref<ReturnType<typeof paymentPhase>>("pending");
const deadline = ref<number | null>(null);
const now = ref(Date.now());
const merchant = ref("");
const qr = ref("");
const qrError = ref(false);
const notice = ref("");
const checking = ref(false);
const renewing = ref(false);
const launching = ref(false);
const wallet = computed(() => session.value?.scene === "wallet");
const active = computed(() => ["pending", "creating"].includes(phase.value));
const renewable = computed(() => ["expired", "closed"].includes(phase.value));
const finished = computed(() => ["paid", "review", "failed"].includes(phase.value));
const stateText = computed(() => ({
  creating: "正在准备支付信息", review: "支付结果待人工核实", failed: "支付失败",
  unknown: "暂时无法确认支付状态", pending: "支付信息缺失或不安全"
}[phase.value]));
const webTarget = computed(() => {
  const item = action.value;
  return item?.kind === "redirect" || item?.kind === "form" ? new URL(item.url).host : "";
});
const scanApp = computed(() => {
  const item = action.value;
  if (item?.kind === "qr" && item.code.startsWith("weixin://")) return "微信";
  if (/支付宝|alipay/i.test(session.value?.label || "")) return "支付宝";
  if (/微信|wechat/i.test(session.value?.label || "")) return "微信";
  return "支付应用";
});
const mobileLink = computed(() => {
  const item = action.value;
  return item?.kind === "qr" && item.code.startsWith("https://") ? item.code : "";
});
let timer: number;
let launchTimer: number;
let nextPoll = 0;
let query: AbortController | undefined;

// Old EZPay responses contain a complete page with an auto-submit script.
// Extract only one inert form's action and hidden values. Vue builds a new form.
function legacyForm(html: string) {
  const fragment = DOMPurify.sanitize(html, {
    RETURN_DOM_FRAGMENT: true, SANITIZE_NAMED_PROPS: true, ALLOWED_TAGS: ["form", "input"],
    ALLOWED_ATTR: ["action", "method", "name", "value", "type"]
  });
  const forms = fragment.querySelectorAll("form");
  if (forms.length !== 1) return null;
  const fields: Record<string, string> = Object.create(null);
  for (const input of forms[0].querySelectorAll("input")) {
    // DOMPurify prefixes names to keep fields such as EZPay's "name" inert.
    const key = input.name.replace(/^user-content-/, "");
    if (input.type !== "hidden" || !key || key in fields) return null;
    fields[key] = input.value;
  }
  return { action: forms[0].getAttribute("action") || "", method: forms[0].method, fields };
}

function close() {
  window.clearInterval(timer);
  window.clearTimeout(launchTimer);
  query?.abort();
  session.value = undefined;
  action.value = null;
  qr.value = notice.value = "";
  checking.value = renewing.value = launching.value = false;
}

function setPhase(value: typeof phase.value) {
  phase.value = value;
  if (!active.value) {
    window.clearInterval(timer);
    notice.value = "";
  }
  if (finished.value) {
    action.value = null;
    qr.value = "";
    emit("settled");
  }
}

function tick() {
  now.value = Date.now();
  if (deadline.value && now.value >= deadline.value) setPhase("expired");
  else if (now.value >= nextPoll && !document.hidden) check("auto");
}

function open(context: Session, result: PaymentCreateResult) {
  close();
  session.value = context;
  merchant.value = result.merchant_no || "";
  const item = paymentAction(result, legacyForm);
  action.value = item;
  deadline.value = paymentDeadline(result);
  qrError.value = false;
  setPhase(paymentPhase({ ...result, status: result.status || "pending" }));
  if (!active.value) return;
  nextPoll = Date.now() + 4000;
  timer = window.setInterval(tick, 1000);
  tick();
  if (item?.kind === "qr" && active.value) {
    QRCode.toDataURL(item.code, { width: 440, margin: 4 }).then((data: string) => {
      if (item === action.value) qr.value = data;
    }).catch(() => { if (item === action.value) qrError.value = true; });
  }
}

async function check(mode: "auto" | "manual" | "renew") {
  const context = session.value;
  if (!context || checking.value || renewing.value || finished.value) return;
  checking.value = mode !== "renew";
  renewing.value = mode === "renew";
  const controller = new AbortController();
  query = controller;
  let delay = 4000;
  try {
    const { data } = await getPaymentStatus(context.scene, context.id, controller.signal);
    if (controller.signal.aborted) return;
    notice.value = "";
    const expires = paymentDeadline(data);
    if (expires && (!deadline.value || expires < deadline.value)) deadline.value = expires;
    const status = paymentPhase(data);
    if (status !== "paid" && merchant.value && data.merchant_no && merchant.value !== data.merchant_no) {
      setPhase("unknown");
      notice.value = "支付信息已更新，请返回订单重新打开收银台。";
      return;
    }
    if (status !== "pending" || !renewable.value) {
      const restart = !active.value && ["pending", "creating"].includes(status);
      setPhase(status);
      if (restart) timer = window.setInterval(tick, 1000);
    }
    if (renewing.value && renewable.value && ["expired", "closed", "pending"].includes(status)) {
      const result = await context.renew();
      if (!controller.signal.aborted) {
        if (result) open(context, result);
        else notice.value = "未获取到支付信息，请稍后重试。";
      }
    } else if (mode === "manual" && status === "pending") {
      notice.value = "尚未收到付款确认。若已扣款，请勿重复付款。";
    }
  } catch {
    if (controller.signal.aborted) return;
    delay = 10000;
    notice.value = renewing.value ? "未能刷新支付信息，请稍后重试。" : "暂时无法查询支付结果，请稍后重试。";
  } finally {
    if (!controller.signal.aborted) {
      nextPoll = Date.now() + delay;
      checking.value = renewing.value = false;
    }
  }
}

function guardLaunch(event: Event) {
  if (launching.value || phase.value !== "pending" || (deadline.value && Date.now() >= deadline.value)) {
    event.preventDefault();
    return false;
  }
  launching.value = true;
  launchTimer = window.setTimeout(() => { launching.value = false; }, 2500);
  return true;
}

function invokeWechat(event: Event) {
  const item = action.value;
  if (item?.kind !== "jsapi" || !guardLaunch(event)) return;
  const bridge = (window as any).WeixinJSBridge;
  if (!bridge?.invoke) {
    notice.value = "当前浏览器无法调起微信支付，请在微信内打开。";
    return;
  }
  try {
    bridge.invoke("getBrandWCPayRequest", item.params, (res: { err_msg?: string; errMsg?: string }) => {
      if (item !== action.value) return;
      const msg = res?.err_msg || res?.errMsg;
      if (msg === "get_brand_wcpay_request:ok") check("manual");
      else notice.value = msg?.endsWith(":cancel") ? "已取消微信支付。" : "微信支付未完成，请稍后重试。";
    });
  } catch {
    notice.value = "无法调起微信支付，请稍后重试。";
  }
}

onBeforeUnmount(close);
defineExpose({ open });
</script>

<style scoped>
.cashier { display: grid; gap: 18px; font-variant-numeric: tabular-nums; color: var(--td-text-color-primary); overflow-wrap: anywhere; }
.summary, dl div, .result { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
.summary { padding: 16px 18px; background: var(--td-bg-color-secondarycontainer); flex-wrap: wrap; }
.summary span, .stage p, dt, .result span { color: var(--td-text-color-secondary); }
.summary strong { display: block; font-size: 32px; line-height: 1.25; margin-top: 4px; font-weight: 600; }
.summary small { display: inline; color: inherit; font-size: 20px; margin-right: 3px; }
.countdown, h3, .stage a { display: inline-flex; align-items: center; gap: 6px; }
.countdown, .stage a, h3 .t-icon { color: var(--td-brand-color); }
.urgent, .notice { color: var(--td-warning-color-active); }
.stage { display: flex; flex-direction: column; align-items: center; gap: 12px; padding-block: 4px; text-align: center; }
h3 { font-size: 16px; line-height: 24px; font-weight: 600; }
h3, p, dl, dd { margin: 0; }
.stage .symbol { font-size: 44px; color: var(--td-brand-color); }
.stage .success { color: var(--td-success-color); }
.stage .launch { padding-inline: 24px; color: white; background: var(--td-brand-color); text-decoration: none; }
.stage .launch[aria-disabled="true"] { opacity: .55; }
.cashier .t-button, .stage .launch { min-height: 40px; }
.qr { display: grid; place-items: center; width: min(212px, 100%); aspect-ratio: 1; background: white; border: 1px solid #e6e9ef; }
.qr img { width: 100%; }
dl { display: grid; gap: 8px; }
dd { text-align: right; }
dt { flex-shrink: 0; }
.result { border-top: 1px solid var(--td-component-stroke); padding-top: 12px; flex-wrap: wrap; font-size: 13px; }
@media (max-width: 480px) {
  .cashier { gap: 14px; }
  .summary { padding: 12px; }
  .summary strong { font-size: 27px; }
  .qr { width: min(190px, 100%); }
  .cashier .t-button, .stage .launch { min-height: 44px; }
}
</style>
