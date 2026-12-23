import axios from "axios";
import { message, Modal } from "@/ui/feedback";
import { NotifyPlugin } from "tdesign-vue-next";
import { useAuthStore } from "@/stores/auth";
import { useAdminAuthStore } from "@/stores/adminAuth";
import { useAppStore } from "@/stores/app";
import { buildAdminUrl } from "./adminPath";
import { navigateReplace } from "@/services/navigate";

const apiBase = import.meta.env.VITE_API_BASE || "";

export const http = axios.create({
  baseURL: apiBase,
  timeout: 20000
});

let realnameModalOpen = false;

const isAuthLoginRequest = (url: string): boolean => {
  if (!url) return false;
  return url.includes("/api/v1/auth/login") || url.includes("/admin/api/v1/auth/login");
};

http.interceptors.request.use((config) => {
  const user = useAuthStore();
  const admin = useAdminAuthStore();
  const app = useAppStore();
  if (config.url?.startsWith("/api") && user.token) {
    config.headers = config.headers || {};
    config.headers.Authorization = `Bearer ${user.token}`;
  }
  if (config.url?.startsWith("/admin/api") && admin.token) {
    config.headers = config.headers || {};
    config.headers.Authorization = `Bearer ${admin.token}`;
  }
  if (config.headers && "X-Use-Api-Key" in config.headers) {
    if (app.adminApiKey) {
      config.headers["X-API-Key"] = app.adminApiKey;
    }
    delete config.headers["X-Use-Api-Key"];
  }
  return config;
});

http.interceptors.response.use(
  (res) => res,
  (error) => {
    const status = error?.response?.status;
    const errCode = error?.response?.data?.code;
    const url = error?.config?.url || "";
    // Components may also use the response in a dialog or validation message.
    const data = error?.response?.data;
    const isTechnical = (text: unknown) => typeof text === "string" &&
      /http_trace|rpc error|https?:\/\/|dial tcp|unexpected eof|context deadline exceeded|sqlstate|authorization:|api_?key[:=]|^service unavailable$|<html/i.test(text);
    const fallback = "服务暂不可用，请稍后重试";
    if (data && typeof data === "object") {
      for (const field of ["error", "message"]) {
        if (isTechnical(data[field])) data[field] = fallback;
      }
    }
    const detail = data?.error || data?.message || error?.message;
    const msg = typeof detail !== "string" || isTechnical(detail) ? fallback : detail;
    if (url === "/admin/api/v1/plugin-market/summary" && status !== 401) return Promise.reject(error);
    if (url === "/admin/api/v1/system-update/status" && (!status || status >= 500)) return Promise.reject(error);
    // The catalog editor handles optional selector failures inline and keeps manual input available.
    if (status === 400 && /^\/admin\/api\/v1\/goods-types\/\d+\/automation-options$/.test(url)) {
      return Promise.reject(error);
    }
    if (url.startsWith("/admin/api/v1/auth/approval/")) return Promise.reject(error);
    // The cashier reports polling failures inline and cancels queries on close.
    if (status !== 401 && /^\/api\/v1\/payments\/(order|wallet)\/\d+\/status$/.test(url)) return Promise.reject(error);
    // Polling failures are shown on demand next to the monitoring title.
    if (status !== 401 && /^\/api\/v1\/vps\/\d+\/monitor$/.test(url)) return Promise.reject(error);
    const current = `${window.location.pathname}${window.location.search}${window.location.hash}`;
    if (status === 403 && url.startsWith("/admin/") && (errCode === "admin_2fa_required" || errCode === "admin_2fa_bind_required")) {
      const admin = useAdminAuthStore();
      admin.setMfaGateState({
        mfaRequired: errCode === "admin_2fa_required",
        mfaBindRequired: errCode === "admin_2fa_bind_required",
        mfaUnlocked: false
      });
      return Promise.reject(error);
    }
    // Probe polling reports stale data inline, without repeated error toasts.
    if (status !== 401 && error?.config?.params?._t && /^\/admin\/api\/v1\/probes\/\d+(?:\/sla)?$/.test(url)) {
      return Promise.reject(error);
    }
    if (status === 401) {
      if (isAuthLoginRequest(url)) {
        return Promise.reject(error);
      }
      const atAdmin = window.location.pathname === buildAdminUrl() || window.location.pathname.startsWith(buildAdminUrl() + "/");
      if (url.startsWith("/admin/")) {
        const admin = useAdminAuthStore();
        admin.logout();
        if (atAdmin) {
          navigateReplace(`${buildAdminUrl("login")}?redirect=${encodeURIComponent(current)}`);
        }
      } else {
        const user = useAuthStore();
        user.logout();
        if (!atAdmin) {
          navigateReplace(`/login?redirect=${encodeURIComponent(current)}`);
        }
      }
      message.error("鉴权失败，请重新登录");
    } else if (status === 403 && url.startsWith("/api") && msg.toLowerCase().includes("real name required")) {
      if (!realnameModalOpen) {
        realnameModalOpen = true;
        Modal.confirm({
          title: "需要实名认证",
          content: "该操作需要完成实名认证，是否前往认证页面？",
          okText: "去认证",
          cancelText: "稍后再说",
          onOk: () => {
            navigateReplace("/console/realname");
          },
          onCancel: () => {
            realnameModalOpen = false;
          },
          afterClose: () => {
            realnameModalOpen = false;
          }
        });
      }
    } else if (status >= 500) {
      NotifyPlugin.error({ title: "服务端错误", content: msg });
    } else {
      message.error(msg);
    }
    return Promise.reject(error);
  }
);

export const withApiKey = (headers: Record<string, string> = {}) => ({
  headers: {
    ...headers,
    "X-Use-Api-Key": "1"
  }
});
