<template>
  <!-- WeChat QR Code Modal (wechat_native) -->
  <t-dialog v-model:visible="wechatQrOpen" header="微信扫码支付" :footer="false" :width="420">
    <div style="display:flex; flex-direction:column; align-items:center; gap: 12px;">
      <t-loading :loading="wechatQrLoading">
        <img v-if="wechatQrDataUrl" :src="wechatQrDataUrl" alt="wechat-qrcode" style="width: 260px; height: 260px;" />
      </t-loading>
      <div style="color: rgba(0,0,0,0.65); font-size: 12px; text-align:center;">
        请使用微信扫描二维码完成支付；支付完成后返回此页刷新查看结果。
      </div>
      <t-typography-text v-if="wechatQrUrl" copyable>{{ wechatQrUrl }}</t-typography-text>
    </div>
  </t-dialog>

  <!-- WeChat JSAPI Modal (wechat_jsapi) -->
  <t-dialog v-model:visible="wechatJsapiOpen" header="微信支付（JSAPI）" :footer="false" :width="560">
    <NoticeBox
      theme="info"
      title="JSAPI 仅在微信内置浏览器可直接调起；如果你在普通浏览器中，请复制参数并在微信内打开页面发起支付。"
      style="margin-bottom: 12px"
    />
    <t-button theme="primary" variant="base"  :disabled="!wechatJsapiParams" @click="invokeWeChatJsapi" style="margin-bottom: 12px;">
      在微信内调起支付
    </t-button>
    <t-textarea :value="wechatJsapiParamsJson" :autosize="{minRows:10,maxRows:Math.max(12,10)}" readonly />
  </t-dialog>
</template>

<script setup>
import { computed, ref } from "vue";
import { message } from "@/ui/feedback";
import QRCode from "qrcode";

// WeChat payment UX helpers (for plugin methods wechatpay_v3.wechat_native / wechat_jsapi)
const wechatQrOpen = ref(false);
const wechatQrLoading = ref(false);
const wechatQrUrl = ref("");
const wechatQrDataUrl = ref("");

const wechatJsapiOpen = ref(false);
const wechatJsapiParams = ref(null);
const wechatJsapiParamsJson = computed(() => {
  try {
    return wechatJsapiParams.value ? JSON.stringify(wechatJsapiParams.value, null, 2) : "";
  } catch {
    return "";
  }
});

const openWeChatQr = async (codeUrl) => {
  const url = String(codeUrl || "");
  if (!url) return;
  wechatQrOpen.value = true;
  wechatQrUrl.value = url;
  wechatQrLoading.value = true;
  try {
    wechatQrDataUrl.value = await QRCode.toDataURL(url, { width: 260, margin: 1 });
  } catch {
    wechatQrDataUrl.value = "";
  } finally {
    wechatQrLoading.value = false;
  }
};

const openWeChatJsapi = (paramsJson) => {
  try {
    const parsed = JSON.parse(String(paramsJson || ""));
    wechatJsapiParams.value = parsed;
  } catch {
    wechatJsapiParams.value = null;
  }
  wechatJsapiOpen.value = true;
};

const invokeWeChatJsapi = async () => {
  const params = wechatJsapiParams.value;
  if (!params) return;
  const bridge = window.WeixinJSBridge;
  if (!bridge || typeof bridge.invoke !== "function") {
    message.warning("当前环境不支持 JSAPI，请在微信内打开此页面");
    return;
  }
  try {
    await new Promise((resolve, reject) => {
      bridge.invoke("getBrandWCPayRequest", params, (res) => {
        const msg = String(res?.err_msg || res?.errMsg || "");
        if (msg === "get_brand_wcpay_request:ok") return resolve(true);
        reject(new Error(msg || "pay failed"));
      });
    });
    message.success("已发起支付，请在微信中完成付款");
    wechatJsapiOpen.value = false;
  } catch (e) {
    message.error(e?.message || "微信支付发起失败");
  }
};

// A redirect, payment app, QR code or browser form can be issued for either kind of order.
async function open(result) {
  if (!result || result.paid) return false;
  const payKind = String(result.extra?.pay_kind || "");
  if (payKind === "qr") {
    const url = String(result.extra?.code_url || result.pay_url || "");
    if (url) {
      await openWeChatQr(url);
      message.info("请扫码完成支付");
      return true;
    }
  }
  if (payKind === "jsapi") {
    const paramsJson = String(result.extra?.jsapi_params_json || "");
    if (paramsJson) {
      openWeChatJsapi(paramsJson);
      return true;
    }
  }
  if (payKind === "form") {
    const formHtml = String(result.extra?.form_html || "");
    if (formHtml) {
      const w = window.open("", "_blank");
      if (!w) {
        message.warning("浏览器拦截了弹窗，请允许弹窗后重试");
        return null;
      }
      w.opener = null;
      w.document.open();
      w.document.write(formHtml);
      w.document.close();
      message.info("已打开支付页面，请完成支付");
      return true;
    }
  }
  if (payKind === "urlscheme") {
    const scheme = String(result.extra?.urlscheme || "");
    if (/^(?:javascript|data|vbscript|file):/i.test(scheme.replace(/\s/g, ""))) {
      message.warning("无效的支付应用链接");
      return null;
    }
    if (scheme) {
      window.location.href = scheme;
      message.info("正在拉起支付应用，请完成支付");
      return true;
    }
  }
  if (payKind === "redirect" || result.pay_url || result.payURL) {
    const url = String(result.extra?.pay_url || result.pay_url || result.payURL || "");
    if (url) {
      if (!/^https?:$/.test(new URL(url, window.location.href).protocol)) {
        message.warning("无效的支付链接");
        return null;
      }
      const popup = window.open(url, "_blank");
      if (!popup) {
        message.warning("浏览器拦截了弹窗，请允许弹窗后重试");
        return null;
      }
      popup.opener = null;
      message.info("已打开支付页面，请完成支付");
      return true;
    }
  }
  return false;
}

defineExpose({ open });
</script>
