// Older servers and historical transactions may only provide a method key.
const methodLabels: Record<string, string> = {
  approval: "人工审核", balance: "余额支付", wallet: "余额支付", manual: "线下支付",
  alipay: "支付宝", wxpay: "微信支付", wechat: "微信支付", qqpay: "QQ 钱包",
  "ezpay.alipay": "支付宝（易支付）", "ezpay.wxpay": "微信支付（易支付）", "ezpay.qqpay": "QQ 钱包（易支付）",
  "alipay_open.alipay_page": "支付宝（电脑网站）", "alipay_open.alipay_wap": "支付宝（手机网站）",
  "alipay_open.alipay_precreate": "支付宝扫码", "wechatpay_v3.wechat_native": "微信扫码",
  "wechatpay_v3.wechat_jsapi": "微信内支付", "wechatpay_v3.wechat_h5": "微信支付（手机网站）"
};

export function paymentLabel(key = "", name = "") {
  return (Object.hasOwn(methodLabels, key) && methodLabels[key]) || name || key || "未指定方式";
}

export function walletMethods(items: Array<{ key?: string; name?: string; enabled?: boolean }>) {
  return items.flatMap(({ key, name, enabled }) =>
    !key || key === "balance" || enabled === false ? [] : [{ key, name: paymentLabel(key, name) }]);
}
