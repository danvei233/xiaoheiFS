import type { PaymentCreateResult } from "../../services/types";

type Fields = Record<string, string>;
type Form = { action: string; method: string; fields: Fields };
type Action =
  | { kind: "qr"; code: string }
  | { kind: "redirect" | "urlscheme"; url: string }
  | { kind: "form"; url: string; fields: Fields }
  | { kind: "jsapi"; params: Fields };

function json(value: unknown) {
  try {
    return typeof value === "string" ? JSON.parse(value) : value;
  } catch {
    return null;
  }
}

// The backend validates provider origins. Never resolve a relative URL against the console.
function httpsURL(value: unknown) {
  if (typeof value !== "string" || !/^https:\/\//i.test(value) || /[\s\\]/.test(value)) return "";
  try {
    const url = new URL(value);
    return url.username || url.password ? "" : url.href;
  } catch {
    return "";
  }
}

function appURL(value: unknown) {
  if (typeof value !== "string" || /[\s\\]/.test(value)) return "";
  return /^(?:weixin:\/\/(?:wxpay\/bizpayurl|dl\/business|wap\/pay)|alipays?:\/\/platformapi\/startapp)\/?\?/i.test(value) ? value : "";
}

/** Resolve a provider response without running its markup or accepting arbitrary app protocols. */
export function paymentAction(result: PaymentCreateResult, parseLegacy?: (html: string) => Form | null): Action | null {
  const extra = result.extra || {};
  const url = result.pay_url || extra.pay_url;
  const code = extra.qr_code || extra.code_url;
  const kind = extra.pay_kind || extra.pay_type || (code ? "qr" : "redirect");
  if (kind === "qr" || kind === "qrcode") {
    const text = httpsURL(code || url) || appURL(code || url);
    return text ? { kind: "qr", code: text } : null;
  }
  if (kind === "redirect") {
    const target = httpsURL(url);
    return target ? { kind: "redirect", url: target } : null;
  }
  if (kind === "urlscheme") {
    const target = appURL(extra.urlscheme || url);
    return target ? { kind: "urlscheme", url: target } : null;
  }
  if (kind === "jsapi") {
    const input = json(extra.jsapi || extra.jsapi_params_json);
    const keys = ["appId", "timeStamp", "nonceStr", "package", "signType", "paySign"];
    if (!keys.every(key => typeof input?.[key] === "string" && input[key])) return null;
    const params = Object.fromEntries(keys.map(key => [key, input[key]]));
    return { kind: "jsapi", params };
  }
  if (kind === "form") {
    const form = extra.form ? json(extra.form)
      : typeof extra.form_html === "string" ? parseLegacy?.(extra.form_html) : null;
    const target = httpsURL(form?.action);
    if (!target || !/^post$/i.test(form.method) || !form.fields || typeof form.fields !== "object" || Array.isArray(form.fields)) return null;
    const entries = Object.entries(form.fields);
    if (!entries.length || entries.some(([key, value]) => typeof value !== "string" ||
      !/^[a-zA-Z][\w.-]*$/.test(key) || /^(submit|action|method|target|enctype|constructor|prototype)$/i.test(key))) return null;
    return { kind: "form", url: target, fields: form.fields };
  }
  return null;
}

/** Only the server can confirm that the payment has settled. */
export function paymentPhase(result: PaymentCreateResult) {
  if (result.paid === true) return "paid";
  switch (result.status) {
    case "paid": case "review": case "closed": case "expired": case "failed":
    case "creating": case "pending": return result.status;
    case "pending_payment": return "pending";
    default: return "unknown";
  }
}

/** Return a millisecond timestamp, or null for legacy providers without a deadline. */
export function paymentDeadline(result: PaymentCreateResult) {
  const seconds = Number(result.expires_at || result.extra?.expires_at);
  return Number.isSafeInteger(seconds) && seconds > 0 ? seconds * 1000 : null;
}

/** Recalculate from the absolute deadline on every tick, including after backgrounding. */
export function timeLeft(deadline: number, now: number) {
  const seconds = Math.max(0, Math.ceil((deadline - now) / 1000));
  return [Math.floor(seconds / 60), seconds % 60].map(value => String(value).padStart(2, "0")).join(":");
}
