<template>
  <div class="probe-page">
    <section class="panel">
      <header class="heading">
        <div class="node">
          <router-link :to="buildAdminUrl('probes')" aria-label="返回探针列表"><ArrowLeftIcon /></router-link>
          <h1>{{ probe?.name || '探针详情' }}</h1>
          <t-tag v-if="probe" :theme="online ? 'success' : 'default'" variant="light">{{ online ? '在线' : '离线' }}</t-tag>
        </div>
        <div class="actions">
          <span v-if="refreshError" role="status" class="warning">{{ refreshError }}</span>
          <span v-else-if="lastRefreshAt" class="updated">{{ lastRefreshAt }} 更新</span>
          <label><t-switch v-model="autoRefresh" size="small" />每 5 秒刷新</label>
          <t-button theme="default" variant="outline" :loading="loading" @click="refreshAll(true)">
            <template #icon><RefreshIcon /></template>刷新
          </t-button>
        </div>
      </header>
      <div v-if="probe" class="metrics">
        <div><span><DesktopIcon />系统运行时长</span><strong>{{ formatUptime(snapshot.system?.uptime) }}</strong></div>
        <div><span><CloudIcon />近 7 天可用率</span>
          <strong :title="sla ? '在线 ' + formatUptime(sla.online_seconds) : ''">{{ percent(sla?.uptime_percent, 2) }}</strong>
        </div>
        <div><span><HeartIcon />最后心跳</span><strong :title="formatDate(probe.last_heartbeat_at)">{{ formatDateShort(probe.last_heartbeat_at) }}</strong></div>
        <div><span><TimeIcon />最后快照</span><strong :title="formatDate(probe.last_snapshot_at)">{{ formatDateShort(probe.last_snapshot_at) }}</strong></div>
      </div>
    </section>

    <template v-if="probe">
      <t-tabs v-model="tab" class="probe-tabs">
        <t-tab-panel value="overview" label="资源概览" />
        <t-tab-panel value="ports" label="端口监听" />
        <t-tab-panel value="logs" label="运行日志" />
      </t-tabs>
      <div v-if="tab === 'overview'" class="overview">
        <section class="panel">
          <h2>资源使用</h2>
          <div v-for="item in resources" :key="item.name" class="resource">
            <div class="spread"><b>{{ item.name }}</b><b>{{ percent(item.usage) }}</b></div>
            <t-progress :percentage="barValue(item.usage)" :color="usageColor(item.usage)" :label="false" />
            <span>{{ item.detail }}</span>
          </div>
        </section>
        <section class="panel">
          <h2>系统信息</h2>
          <dl>
            <dt>主机名</dt><dd>{{ stringVal(snapshot.system?.hostname) }}</dd>
            <dt>操作系统</dt><dd>{{ [snapshot.system?.platform, probe.os_type].filter(Boolean).join(' · ') || '—' }}</dd>
            <dt>内核版本</dt><dd>{{ stringVal(snapshot.system?.kernel) }}</dd>
            <dt>探针 ID</dt><dd>{{ probe.id }}</dd>
            <dt>Agent ID</dt><dd>{{ stringVal(probe.agent_id) }}</dd>
            <template v-if="probe.tags?.length"><dt>标签</dt><dd>{{ probe.tags.join('、') }}</dd></template>
          </dl>
        </section>
        <section class="panel disks">
          <h2>磁盘使用</h2>
          <div v-if="diskRows.length" class="records">
            <div v-for="disk in diskRows" :key="disk.mount" class="disk">
              <b>{{ stringVal(disk.mount) }}</b><span>{{ stringVal(disk.fs) }}</span>
              <span>{{ capacity(disk) }}</span>
              <div class="bar">
                <t-progress :percentage="barValue(disk.usage_percent)" :color="usageColor(disk.usage_percent)" :label="false" />
                <b>{{ percent(disk.usage_percent) }}</b>
              </div>
            </div>
          </div>
          <div v-else class="empty">暂无磁盘数据</div>
        </section>
      </div>

      <section v-if="tab === 'ports'" class="panel">
        <div class="spread port-tools">
          <h2>端口列表 <small>共 {{ filteredPorts.length }} 项</small></h2>
          <t-input v-model="portSearch" placeholder="搜索端口、协议或进程" clearable>
            <template #prefix-icon><SearchIcon /></template>
          </t-input>
        </div>
        <div class="records">
          <table>
            <thead><tr><th>端口</th><th>协议</th><th>状态</th><th>进程</th></tr></thead>
            <tbody>
              <tr v-for="(port, index) in filteredPorts" :key="index">
                <td>{{ port.port }}</td><td>{{ port.proto }}</td>
                <td><span :class="{ listening: port.listen }">{{ port.listen ? '监听' : '未监听' }}</span></td>
                <td>{{ stringVal(port.process_name) }}</td>
              </tr>
            </tbody>
          </table>
          <div v-if="!filteredPorts.length" class="empty">{{ portSearch ? '没有匹配的端口' : '暂无端口数据' }}</div>
        </div>
      </section>

      <section v-show="tab === 'logs'" class="panel logs">
        <div class="log-filters">
          <label>日志来源<t-select v-model="logForm.source" :options="sourceOptions" :placeholder="sourceOptions[0].label" /></label>
          <label>关键词<t-input v-model="logForm.keyword" placeholder="筛选日志内容" clearable /></label>
          <label>读取行数<t-input-number v-model="logForm.lines" :min="50" :max="2000" :decimal-places="0" /></label>
        </div>
        <div class="spread log-tools">
          <div class="actions">
            <label><t-switch v-model="logForm.follow" size="small" />持续跟随</label>
            <label><t-switch v-model="autoScroll" size="small" />自动滚动</label>
          </div>
          <div class="actions">
            <t-button :loading="logLoading" @click="startLog">{{ logRunning ? '重新开始' : '开始' }}</t-button>
            <t-button theme="default" variant="outline" :disabled="!logRunning && !logLoading" @click="stopLog">停止</t-button>
            <t-button theme="default" variant="outline" :disabled="!logLines.length" @click="clearLog">清空</t-button>
          </div>
        </div>
        <div class="spread log-status">
          <span>{{ logLoading ? '正在连接' : logRunning ? '正在读取' : '已停止' }}</span>
          <span>{{ logLines.length }} 行</span>
        </div>
        <div class="log-box" ref="logBoxRef">
          <div v-for="(line, index) in logLines" :key="index" class="log-line" :class="logLevelClass(line)">{{ line || ' ' }}</div>
          <div v-if="!logLines.length" class="empty">{{ logRunning || logLoading ? '等待日志输出' : '点击「开始」读取日志' }}</div>
        </div>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { adminPage } from "@/router/adminPage";
import { buildAdminUrl } from "@/services/adminPath";
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from "vue";
import { message } from "@/ui/feedback";
import { useRoute } from "vue-router";
import { useAdminAuthStore } from "@/stores/adminAuth";
import { createAdminProbeLogSession, getAdminProbeDetail, getAdminProbeSla } from "@/services/admin";
import { createSseConnection } from "@/services/sse";
import { TimeIcon, RefreshIcon, DesktopIcon, HeartIcon, CloudIcon, ArrowLeftIcon, SearchIcon } from "tdesign-icons-vue-next";

const tab = ref("overview");
const autoRefresh = ref(true);
const online = ref(false);
const portSearch = ref("");
const apiBase = import.meta.env.VITE_API_BASE || "";
const route = useRoute();
const adminAuth = useAdminAuthStore();
const id = computed(() => adminPage(route.path).id);

const loading = ref(false);
const logLoading = ref(false);
const logRunning = ref(false);
const probe = ref<any>(null);
const sla = ref<any>(null);
const refreshError = ref("");
const lastRefreshAt = ref("");
const logLines = ref<string[]>([]);
const autoScroll = ref(true);
const logBoxRef = ref<HTMLElement | null>(null);
const MAX_LOG_LINES = 4000;
let refreshTimer: number | null = null;
let refreshInFlight = false;

const logForm = reactive({
  source: "",
  keyword: "",
  lines: 300,
  follow: true
});

const sourceOptions = [
  { label: "文件日志（按系统设置）", value: "" },
  { label: "Linux Journal(system)", value: "journal:system" },
  { label: "Linux Journal(pveproxy)", value: "journal:pveproxy" },
  { label: "Windows 系统关键日志", value: "eventlog:System:important" },
  { label: "Windows 系统全部日志", value: "eventlog:System:full" },
  { label: "Windows 开关机/崩溃", value: "eventlog:System:power" },
  { label: "Windows 应用关键日志", value: "eventlog:Application:important" },
  { label: "Windows Hyper-V 关键日志", value: "eventlog:Hyper-V-Worker:important" }
];

const snapshot = computed(() => probe.value?.snapshot || {});
const tryParseJSON = (raw: unknown) => {
  if (typeof raw !== "string") return raw;
  const text = raw.trim();
  if (!text) return undefined;
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
};
const normalizeProbePayload = (raw: any) => {
  if (!raw || typeof raw !== "object") return null;
  const out = { ...raw };
  const parsedSnapshot = tryParseJSON(out.snapshot) ?? tryParseJSON(out.last_snapshot_json);
  if (parsedSnapshot && typeof parsedSnapshot === "object") {
    out.snapshot = parsedSnapshot;
  }
  return out;
};
const formatDate = (v?: string) => (v ? new Date(v).toLocaleString("zh-CN") : "-");
const formatDateShort = (v?: string) => (v ? new Date(v).toLocaleString("zh-CN", { month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit" }) : "-");
const isNumber = (v: unknown) => v != null && v !== "" && Number.isFinite(Number(v));
const percent = (v: unknown, places = 1) => isNumber(v) ? Number(v).toFixed(places) + "%" : "—";
const barValue = (v: unknown) => isNumber(v) ? Math.min(100, Math.max(0, Number(v))) : 0;
const usageColor = (v: number) => v >= 90 ? "#d54941" : v >= 80 ? "#ed7b2f" : "#0052d9";
const stringVal = (v: unknown) => (v == null || String(v).trim() === "" ? "—" : String(v));
const formatUptime = (v: unknown) => {
  if (!isNumber(v)) return "—";
  const s = Number(v);
  if (s < 60) return s + "秒";
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (d > 0) return `${d}天 ${h}小时`;
  return `${h}小时 ${m}分`;
};
const formatBytes = (v: unknown) => {
  if (!isNumber(v)) return "—";
  const n = Number(v);
  if (!n) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let size = n;
  let i = 0;
  while (size >= 1024 && i < units.length - 1) {
    size /= 1024;
    i += 1;
  }
  return `${size.toFixed(i === 0 ? 0 : 2)} ${units[i]}`;
};

const diskRows = computed(() => (Array.isArray(snapshot.value?.disks) ? snapshot.value.disks : []));
const capacity = (item: any) => isNumber(item?.total) ? formatBytes(item.used) + " / " + formatBytes(item.total) : "—";
const resources = computed(() => {
  const { cpu, memory } = snapshot.value;
  return [
    { name: "CPU 使用率", usage: cpu?.usage_percent, detail: [cpu?.cores && cpu.cores + " 核", cpu?.model].filter(Boolean).join(" · ") || "—" },
    { name: "内存使用率", usage: memory?.usage_percent, detail: capacity(memory) }
  ];
});
const portRows = computed(() => (Array.isArray(snapshot.value?.ports) ? snapshot.value.ports : []));

const filteredPorts = computed(() => {
  const search = portSearch.value.trim().toLowerCase();
  return search ? portRows.value.filter((p: any) =>
    [p.port, p.proto, p.process_name].some(v => String(v ?? "").toLowerCase().includes(search))
  ) : portRows.value;
});

let logSession = 0;
let streamConn: { close: () => void } | null = null;

const refreshAll = async (forceSnapshot = false) => {
  if (refreshInFlight || !id.value) return;
  refreshInFlight = true;
  loading.value = forceSnapshot || !probe.value;
  const probeID = id.value;
  try {
    const ts = Date.now();
    const [detail, stats] = await Promise.allSettled([
      getAdminProbeDetail(probeID, { _t: ts, refresh: forceSnapshot ? 1 : 0 }),
      getAdminProbeSla(probeID, { days: 7, _t: ts })
    ]);
    if (probeID !== id.value) return;
    if (detail.status !== "fulfilled" || !detail.value.data?.probe) {
      refreshError.value = probe.value ? "刷新失败，显示上次数据" : "暂时无法加载探针";
      return;
    }
    probe.value = normalizeProbePayload(detail.value.data.probe);
    online.value = detail.value.data.online ?? (probe.value.status === "online");
    sla.value = stats.status === "fulfilled" ? stats.value.data?.sla : null;
    if (forceSnapshot && !online.value) message.warning("探针离线，无法获取新快照");
    lastRefreshAt.value = new Date().toLocaleTimeString("zh-CN");
    refreshError.value = stats.status === "rejected" ? "可用率暂时无法更新" : "";
  } finally {
    loading.value = false;
    refreshInFlight = false;
  }
};

const stopLog = () => {
  logSession++;
  if (streamConn) {
    streamConn.close();
    streamConn = null;
  }
  logRunning.value = false;
  logLoading.value = false;
};

const clearLog = () => {
  logLines.value = [];
};

const scrollLogToBottom = () => {
  if (!autoScroll.value || !logBoxRef.value) return;
  logBoxRef.value.scrollTop = logBoxRef.value.scrollHeight;
};

const appendLog = async (raw: string) => {
  const text = String(raw || "");
  if (!text) return;
  const incoming = text
    .replace(/\r\n/g, "\n")
    .split("\n")
    .map((line) => normalizeDotNetDate(line));
  logLines.value.push(...incoming);
  if (logLines.value.length > MAX_LOG_LINES) {
    logLines.value = logLines.value.slice(logLines.value.length - MAX_LOG_LINES);
  }
  await nextTick();
  scrollLogToBottom();
};

const normalizeDotNetDate = (line: string) =>
  line.replace(/\/Date\((\d+)(?:[+-]\d+)?\)\//g, (_, msRaw: string) => {
    const ms = Number(msRaw);
    if (!Number.isFinite(ms)) return _;
    return new Date(ms).toLocaleString("zh-CN");
  });

const logLevelClass = (line: string) => {
  const s = String(line || "").toLowerCase();
  if (s.includes("[error]") || s.includes("[critical]") || s.includes("[fail]")) return "is-error";
  if (s.includes("[warning]") || s.includes("[warn]")) return "is-warning";
  if (s.includes("[info]")) return "is-info";
  if (s.includes("[debug]")) return "is-debug";
  return "";
};

const startLog = async () => {
  stopLog();
  const session = logSession;
  logLoading.value = true;
  clearLog();
  try {
    const res = await createAdminProbeLogSession(id.value, {
      source: logForm.source,
      keyword: logForm.keyword,
      lines: logForm.lines,
      follow: logForm.follow
    });
    if (session !== logSession) return;
    const streamPath = String(res.data?.stream_path || "");
    if (!streamPath) throw new Error("日志会话不可用");
    const url = `${apiBase}${streamPath}`;
    logRunning.value = true;
    streamConn = createSseConnection(url, {
      headers: { Authorization: `Bearer ${adminAuth.token}` },
      onMessage: async (msg) => {
        if (session !== logSession || !msg.data) return;
        try {
          const parsed = JSON.parse(msg.data);
          if (parsed.type === "log_chunk" && parsed.data != null) {
            await appendLog(String(parsed.data));
          }
          if (parsed.type === "log_end") {
            stopLog();
          }
        } catch {
          await appendLog(msg.data);
        }
      },
      onError: () => {
        if (session === logSession) {
          stopLog();
          message.warning("日志连接中断，请重新连接");
        }
      }
    });
    logLoading.value = false;
  } catch (e: any) {
    if (session !== logSession) return;
    logLoading.value = false;
    message.error(e?.message || "启动日志失败");
    return;
  }
};

onMounted(() => {
  refreshAll(false);
  refreshTimer = window.setInterval(() => {
    if (autoRefresh.value) refreshAll(false);
  }, 5000);
});

watch(
  () => autoScroll.value && tab.value === "logs",
  async (enabled) => {
    if (!enabled) return;
    await nextTick();
    scrollLogToBottom();
  }
);

onBeforeUnmount(() => {
  stopLog();
  if (refreshTimer != null) {
    window.clearInterval(refreshTimer);
    refreshTimer = null;
  }
});
</script>

<style scoped>
.probe-page {
  display: grid;
  gap: 16px;
  grid-template-columns: minmax(0, 1fr);
  color: #17233a;
  font-size: 14px;
  line-height: 1.5;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
  container-type: inline-size;
}
.panel { padding: 22px 24px; background: white; min-width: 0; }
.heading, .spread, .node, .actions, .actions label, .metrics span, .bar {
  display: flex;
  align-items: center;
  gap: 12px;
}
.heading, .spread { justify-content: space-between; flex-wrap: wrap; }
.node { min-width: 0; }
.node a { display: inline-flex; font-size: 20px; color: #526075; }
.node a:hover { color: #0052d9; }
h1, h2 { font-weight: 600; margin: 0; color: #17233a; }
h1 { font-size: 20px; }
h2 { font-size: 16px; margin-bottom: 16px; }
.actions { flex-wrap: wrap; gap: 16px; }
.actions label, .metrics span { gap: 8px; color: #58667b; font-weight: 400; }
.updated, .warning, small { font-weight: normal; color: #69788c; font-size: 13px; }
.warning { color: #ad5000; }
.metrics { display: grid; grid-template-columns: repeat(4, 1fr); margin-top: 20px; border-top: 1px solid #e9edf3; padding-top: 20px; }
.metrics > div + div { border-left: 1px solid #e9edf3; padding-left: 12%; }
.metrics .t-icon { color: #0052d9; font-size: 17px; }
.metrics strong { display: block; font-size: 21px; font-weight: 600; margin-top: 6px; }
.probe-tabs :deep(.t-tabs__content) { display: none; }
.overview { display: grid; gap: 16px; grid-template-columns: repeat(2,minmax(0,1fr)); }
.resource + .resource { margin-top: 22px; }
.resource span, .disk span, dt { color: #64738a; }
.bar :deep(.t-progress) { flex: 1; min-width: 0; }
.resource :deep(.t-progress) { display: block; margin: 9px 0 6px; }
.resource b, .disk b { font-weight: 500; }
dl { display: grid; grid-template-columns: 84px minmax(0,1fr); gap: 13px 12px; margin: 0; }
dd { margin: 0; }
.disks { grid-column: 1 / -1; }
.records { overflow: auto; max-height: 460px; }
.disk { display: grid; grid-template-columns: 1.5fr 1fr 2fr 3fr; align-items: center; gap: 16px; padding: 13px 0; }
.disk + .disk { border-top: 1px solid #edf0f5; }
.bar b { text-align: right; min-width: 58px; }
.port-tools { margin-bottom: 16px; }
.port-tools h2 { margin: 0; }
.port-tools small { margin-left: 8px; }
.port-tools :deep(.t-input__wrap) { max-width: 300px; }
table { width: 100%; table-layout: fixed; border-spacing: 0; }
th, td { padding: 12px; text-align: left; border-bottom: 1px solid #ebeff5; }
th { position: sticky; top: 0; background: #f5f7fa; font-weight: 500; }
.listening { color: #07835e; }
.empty { padding: 52px 0; text-align: center; color: #8594aa; }
.log-filters { display: grid; grid-template-columns: minmax(0,1fr) minmax(0,1fr) 170px; gap: 16px; }
.log-filters label { display: grid; gap: 6px; grid-template-columns: minmax(0,1fr); }
.log-filters :deep(.t-input-number) { width: 100%; }
.log-tools { margin: 20px 0 16px; }
.log-status { background: #23324a; color: #dae4f3; font-size: 13px; padding: 10px 16px; }
.log-box {
  background: #111c2e;
  color: #e2eaf8;
  padding: 14px 16px;
  height: clamp(260px, 42vh, 640px);
  overflow: auto;
  font: 13px/1.7 Consolas, monospace;
  white-space: pre-wrap;
}
.is-error { color: #ff9999; }
.is-warning { color: #ffd17a; }
.is-info { color: #85cdfa; }
.is-debug { color: #a3afc1; }
@container (max-width: 850px) {
  .metrics strong { font-size: 17px; }
  .metrics > div + div { padding-left: 8%; }
  .updated { display: none; }
  .disk { grid-template-columns: 1fr 1fr auto; gap: 6px; }
  .bar { grid-column: 1 / -1; }
  .bar b { font-size: 13px; }
}
@container (max-width: 700px) {
  .panel { padding: 16px; }
  .heading .actions { width: 100%; justify-content: space-between; }
  .warning { width: 100%; }
  h1 { font-size: 17px; }
  .metrics { grid-template-columns: repeat(2,1fr); row-gap: 16px; padding-top: 14px; margin-top: 14px; }
  .metrics > div:nth-child(odd) { padding-left: 0; border-left: 0; }
  .metrics span { font-size: 13px; gap: 4px; }
  .metrics strong { font-size: 16px; margin-top: 4px; }
  .overview, .log-filters { grid-template-columns: minmax(0,1fr); gap: 12px; }
  .probe-tabs :deep(.t-tabs__nav-item) { padding: 0 12px; }
  .disk { grid-template-columns: 1fr auto; }
  .disk span:last-of-type { grid-column: 1 / -1; font-size: 13px; }
  .port-tools :deep(.t-input__wrap) { max-width: none; }
  th,td { padding: 10px 4px; font-size: 13px; }
  th:nth-child(-n+3) { width: 22%; }
  .actions { gap: 8px; }
  .log-tools .actions { width: 100%; justify-content: space-between; }
  .log-tools .t-button { padding-inline: 8px; flex: 1; }
  .log-box { padding: 10px; }
}
@container (max-width: 340px) {
  .panel { padding: 12px; }
  .metrics strong { font-size: 14px; }
  .probe-tabs :deep(.t-tabs__nav-item) { padding: 0 8px; font-size: 13px; }
}
</style>
