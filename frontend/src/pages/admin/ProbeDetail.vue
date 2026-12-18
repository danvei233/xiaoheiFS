<template>
  <div class="probe-detail-page">
    <div class="page-header">
      <t-breadcrumb>
        <t-breadcrumb-item @click="$router.push(buildAdminUrl('probes'))" class="clickable">探针列表</t-breadcrumb-item>
        <t-breadcrumb-item>{{ probe?.name || '详情' }}</t-breadcrumb-item>
      </t-breadcrumb>
    </div>

    <t-card :bordered="false" class="header-card">
      <template #actions>
        <t-space>
          <StatusLabel color="blue">
            <template #icon><ClockCircleOutlined /></template>
            自动刷新 5s
          </StatusLabel>
          <t-button theme="default" variant="outline" @click="refreshAll(true)" :loading="loading">
            <template #icon><ReloadOutlined /></template>
            手动刷新
          </t-button>
        </t-space>
      </template>

      <t-row :gutter="24" align="middle">
        <t-col :span="8">
          <div class="probe-title">
            <div class="name">{{ probe?.name || '-' }}</div>
            <div class="meta">
              <StatusLabel :color="probe?.status === 'online' ? 'success' : 'default'" size="small">
                {{ probe?.status === 'online' ? '在线' : '离线' }}
              </StatusLabel>
              <span class="subtle">ID: {{ probe?.id || '-' }}</span>
              <span class="subtle">Agent: {{ probe?.agent_id || '-' }}</span>
            </div>
          </div>
        </t-col>
        <t-col :span="4">
          <div class="last-refresh">
            <ClockCircleOutlined class="icon" />
            <span>上次刷新：{{ formatDate(lastRefreshAt) }}</span>
          </div>
        </t-col>
      </t-row>
    </t-card>

    <t-row :gutter="16" class="metrics-row">
      <t-col :span="3">
        <t-card :bordered="false" class="metric-card">
          <template #title>
            <span class="metric-title"><DesktopOutlined /> 系统运行时长</span>
          </template>
          <div class="metric-value">{{ formatUptime(snapshot?.system?.uptime) }}</div>
          <div class="metric-label">持续运行中</div>
        </t-card>
      </t-col>
      <t-col :span="3">
        <t-card :bordered="false" class="metric-card">
          <template #title>
            <span class="metric-title"><HeartOutlined /> 7天 SLA</span>
          </template>
          <div class="metric-value">{{ Number(sla?.uptime_percent || 0).toFixed(2) }}%</div>
          <div class="metric-label">在线 {{ sla?.online_seconds || 0 }} 秒</div>
        </t-card>
      </t-col>
      <t-col :span="3">
        <t-card :bordered="false" class="metric-card">
          <template #title>
            <span class="metric-title"><ClockCircleOutlined /> 最后心跳</span>
          </template>
          <div class="metric-value small">{{ formatDateShort(probe?.last_heartbeat_at) }}</div>
          <div class="metric-label">{{ fromNow(probe?.last_heartbeat_at) }}</div>
        </t-card>
      </t-col>
      <t-col :span="3">
        <t-card :bordered="false" class="metric-card">
          <template #title>
            <span class="metric-title"><CloudOutlined /> 最后快照</span>
          </template>
          <div class="metric-value small">{{ formatDateShort(probe?.last_snapshot_at) }}</div>
          <div class="metric-label">{{ fromNow(probe?.last_snapshot_at) }}</div>
        </t-card>
      </t-col>
    </t-row>

    <t-row :gutter="16" class="charts-row">
      <t-col :span="3">
        <t-card :bordered="false" title="CPU 使用率" size="small">
          <GaugeChart :value="snapshot?.cpu?.usage_percent || 0" max="100" />
          <div class="info-text">型号：{{ snapshot?.cpu?.model || '-' }}</div>
          <div class="info-text">核心：{{ snapshot?.cpu?.cores || '-' }}</div>
        </t-card>
      </t-col>
      <t-col :span="3">
        <t-card :bordered="false" title="内存使用率" size="small">
          <GaugeChart :value="snapshot?.memory?.usage_percent || 0" max="100" />
          <div class="info-text">总量：{{ formatBytes(snapshot?.memory?.total) }}</div>
          <div class="info-text">已用：{{ formatBytes(snapshot?.memory?.used) }}</div>
        </t-card>
      </t-col>
      <t-col :span="3" v-for="(disk, idx) in topDisks" :key="disk.mount">
        <t-card :bordered="false" :title="`磁盘: ${disk.mount}`" size="small">
          <RingProgress :value="disk.usage_percent" :subtitle="`${formatBytes(disk.used)} / ${formatBytes(disk.total)}`" />
          <div class="info-text small">{{ disk.fs || '-' }}</div>
        </t-card>
      </t-col>
    </t-row>

    <t-row :gutter="16" style="margin-top: 16px">
      <t-col :span="6">
        <t-card :bordered="false" title="系统信息" size="small">
          <t-descriptions :column="viewport.md ? 2 : 1" size="small">
            <t-descriptions-item label="主机名">{{ stringVal(snapshot?.system?.hostname) }}</t-descriptions-item>
            <t-descriptions-item label="平台">{{ stringVal(snapshot?.system?.platform) }}</t-descriptions-item>
            <t-descriptions-item label="内核">{{ stringVal(snapshot?.system?.kernel) }}</t-descriptions-item>
            <t-descriptions-item label="OS 类型">{{ stringVal(probe?.os_type) }}</t-descriptions-item>
          </t-descriptions>
        </t-card>
      </t-col>
      <t-col :span="6">
        <t-card :bordered="false" title="磁盘详情" size="small">
          <RecordTable
            size="small"
            :pagination="false"
            :data-source="diskRows"
            :columns="diskColumns"
            :row-key="(_, idx) => idx"
            :scroll="{ y: 200 }"
          />
        </t-card>
      </t-col>
    </t-row>

    <t-row :gutter="16" style="margin-top: 16px" v-if="portRows.length > 0">
      <t-col :span="12">
        <t-card :bordered="false" title="端口监听" size="small">
          <RecordTable
            size="small"
            :pagination="{ pageSize: 10, size: 'small' }"
            :data-source="portRows"
            :columns="portColumns"
            :scroll="{ x: 600 }"
          />
        </t-card>
      </t-col>
    </t-row>

    <t-row :gutter="16" style="margin-top: 16px">
      <t-col :span="12">
        <t-card :bordered="false" title="日志查看" size="small">
          <template #actions>
            <Space>
              <span class="subtle">会话状态：</span>
              <StatusTag :status="logRunning ? 'running' : 'stopped'" />
              <Badge :count="logLines.length" :numberStyle="{ backgroundColor: '#1890ff' }" />
            </Space>
          </template>

          <div class="log-controls">
            <Space wrap>
              <t-select v-model="logForm.source" style="width: 200px" size="small" :options="sourceOptions" />
              <t-input v-model="logForm.keyword" placeholder="关键字过滤（可空）" style="width: 180px" size="small" clearable />
              <t-input-number v-model="logForm.lines" :min="50" :max="2000" style="width: 110px" size="small" />
              <t-switch :label="[' 跟随',' 一次性']" v-model="logForm.follow"   size="small" />
              <t-switch :label="[' 自动滚动',' 手动滚动']" v-model="autoScroll"   size="small" />
              <t-button theme="primary" variant="base"  size="small" @click="startLog" :loading="logLoading">
                <template #icon><PlayCircleOutlined v-if="!logRunning" /><PauseCircleOutlined v-else /></template>
                {{ logRunning ? '重新开始' : '开始' }}
              </t-button>
              <t-button theme="default" variant="outline" size="small" @click="stopLog" :disabled="!logRunning">
                <template #icon><StopOutlined /></template>
                停止
              </t-button>
              <t-button theme="default" variant="outline" size="small" @click="clearLog">
                <template #icon><ClearOutlined /></template>
                清空
              </t-button>
            </Space>
          </div>

          <div class="log-box" ref="logBoxRef">
            <template v-if="logLines.length">
              <div v-for="(line, idx) in logLines" :key="idx" class="log-line" :class="logLevelClass(line)">
                {{ line || ' ' }}
              </div>
            </template>
            <div v-else class="log-placeholder">
              <FileTextOutlined class="placeholder-icon" />
              <span>暂无日志输出，点击"开始"按钮获取日志</span>
            </div>
          </div>
        </t-card>
      </t-col>
    </t-row>
  </div>
</template>

<script setup lang="ts">
import { adminPage } from "@/router/adminPage";
import { buildAdminUrl } from "@/services/adminPath";
import { computed, h, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from "vue";
import { message, useBreakpoints } from "@/ui/feedback";
import { Badge, Space } from "tdesign-vue-next";
import { StatusLabel as Tag } from "@/ui/controls";
import { useRoute } from "vue-router";
import { useAdminAuthStore } from "@/stores/adminAuth";
import { createAdminProbeLogSession, getAdminProbeDetail, getAdminProbeSla } from "@/services/admin";
import { createSseConnection } from "@/services/sse";
import { TimeIcon as ClockCircleOutlined, RefreshIcon as ReloadOutlined, DesktopIcon as DesktopOutlined, HeartIcon as HeartOutlined, CloudIcon as CloudOutlined, PlayCircleIcon as PlayCircleOutlined, PauseCircleIcon as PauseCircleOutlined, StopIcon as StopOutlined, ClearIcon as ClearOutlined, File1Icon as FileTextOutlined } from "tdesign-icons-vue-next";
import GaugeChart from "@/components/Charts/GaugeChart.vue";
import RingProgress from "@/components/Charts/RingProgress.vue";
import StatusTag from "@/components/StatusTag.vue";

const viewport = useBreakpoints();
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
const fromNow = (v?: string) => {
  if (!v) return "-";
  const diff = Date.now() - new Date(v).getTime();
  const sec = Math.floor(diff / 1000);
  const min = Math.floor(sec / 60);
  const hour = Math.floor(min / 60);
  const day = Math.floor(hour / 24);
  if (day > 0) return `${day}天前`;
  if (hour > 0) return `${hour}小时前`;
  if (min > 0) return `${min}分钟前`;
  return `${sec}秒前`;
};
const numberVal = (v: unknown) => {
  const n = Number(v);
  return Number.isFinite(n) ? n : 0;
};
const stringVal = (v: unknown) => (v == null || String(v).trim() === "" ? "-" : String(v));
const formatUptime = (v: unknown) => {
  const s = numberVal(v);
  if (!s) return "-";
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (d > 0) return `${d}天 ${h}小时`;
  return `${h}小时 ${m}分`;
};
const formatBytes = (v: unknown) => {
  const n = numberVal(v);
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
const topDisks = computed(() => diskRows.value.slice(0, 2));
const portRows = computed(() => (Array.isArray(snapshot.value?.ports) ? snapshot.value.ports : []));

const diskColumns = [
  { title: "挂载点", dataIndex: "mount", key: "mount", width: 100 },
  { title: "文件系统", dataIndex: "fs", key: "fs", width: 90 },
  { title: "总量", key: "total", customRender: ({ record }: any) => formatBytes(record.total) },
  { title: "使用率", key: "usage_percent", customRender: ({ record }: any) => {
    const v = numberVal(record.usage_percent);
    const color = v < 60 ? "success" : v < 85 ? "warning" : "error";
    return h(Tag, { color, style: "margin:0" }, { default: () => `${v.toFixed(1)}%` });
  } }
];
const portColumns = [
  { title: "端口", dataIndex: "port", key: "port", width: 90 },
  { title: "协议", dataIndex: "proto", key: "proto", width: 80 },
  { title: "状态", key: "listen", width: 80, customRender: ({ record }: any) => {
    const color = record.listen ? "success" : "default";
    const text = record.listen ? "监听" : "未监听";
    return h(Tag, { color, style: "margin:0" }, { default: () => text });
  }},
  { title: "进程", dataIndex: "process_name", key: "process_name" }
];

let streamConn: { close: () => void } | null = null;

const refreshAll = async (forceSnapshot = false) => {
  if (refreshInFlight || !id.value) return;
  refreshInFlight = true;
  loading.value = true;
  try {
    const ts = Date.now();
    const [detailRes, slaRes] = await Promise.all([
      getAdminProbeDetail(id.value, { _t: ts, refresh: forceSnapshot ? 1 : 0 }),
      getAdminProbeSla(id.value, { days: 7, _t: ts })
    ]);
    probe.value = normalizeProbePayload(detailRes.data?.probe || null);
    sla.value = slaRes.data?.sla || null;
    if (forceSnapshot && detailRes.data?.online === false) {
      message.warning("探针离线，手动刷新无法触发新快照");
    }
    lastRefreshAt.value = new Date().toISOString();
    refreshError.value = "";
  } catch (e: any) {
    refreshError.value = e?.message || "请求失败";
    message.error(`刷新失败: ${refreshError.value}`);
  } finally {
    loading.value = false;
    refreshInFlight = false;
  }
};

const stopLog = () => {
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
  logLoading.value = true;
  clearLog();
  try {
    const res = await createAdminProbeLogSession(id.value, {
      source: logForm.source,
      keyword: logForm.keyword,
      lines: logForm.lines,
      follow: logForm.follow
    });
    const streamPath = String(res.data?.stream_path || "");
    if (!streamPath) throw new Error("no stream path");
    const url = `${apiBase}${streamPath}`;
    logRunning.value = true;
    streamConn = createSseConnection(url, {
      headers: { Authorization: `Bearer ${adminAuth.token}` },
      onMessage: async (msg) => {
        if (!msg.data) return;
        try {
          const parsed = JSON.parse(msg.data);
          if (parsed.type === "log_chunk" && parsed.data != null) {
            await appendLog(String(parsed.data));
          }
          if (parsed.type === "log_end") {
            logRunning.value = false;
          }
        } catch {
          await appendLog(msg.data);
        }
      },
      onError: () => {
        if (logRunning.value) {
          message.warning("日志连接中断，请重新连接");
        }
      }
    });
    logLoading.value = false;
  } catch (e: any) {
    logLoading.value = false;
    message.error(e?.message || "启动日志失败");
    return;
  }
};

onMounted(() => {
  refreshAll(false);
  refreshTimer = window.setInterval(() => {
    refreshAll(false);
  }, 5000);
});

watch(
  () => autoScroll.value,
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
.probe-detail-page {
  padding: 16px;
  min-height: calc(100vh - 64px);
  background: #f0f2f5;
}

.page-header {
  margin-bottom: 16px;
}

.clickable {
  cursor: pointer;
}

.clickable:hover {
  color: #1677ff;
}

.header-card {
  margin-bottom: 16px;
}

.probe-title .name {
  font-size: 22px;
  font-weight: 600;
  color: #1f2937;
  margin-bottom: 8px;
}

.probe-title .meta .subtle {
  color: #6b7280;
  margin: 0 8px;
}

.last-refresh {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 6px;
  color: #6b7280;
  font-size: 13px;
}

.last-refresh .icon {
  font-size: 14px;
}

.metrics-row {
  margin-bottom: 16px;
}

.metric-card :deep(.t-card__title) {
  .metric-title {
    font-size: 13px;
    color: #6b7280;
    display: flex;
    align-items: center;
    gap: 6px;
  }
}

.metric-card .metric-value {
  font-size: 28px;
  font-weight: 600;
  color: #1f2937;
  margin: 8px 0 4px;
}

.metric-card .metric-value.small {
  font-size: 20px;
}

.metric-card .metric-label {
  font-size: 13px;
  color: #6b7280;
}

.charts-row {
  margin-bottom: 16px;
}

.charts-row :deep(.t-card) {
  height: 100%;
}

.info-text {
  margin-top: 8px;
  font-size: 12px;
  color: #6b7280;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.info-text.small {
  margin-top: 4px;
}

.log-controls {
  margin-bottom: 12px;
  padding: 12px;
  background: #f8fafc;
  border-radius: 6px;
}

.log-box {
  min-height: 300px;
  max-height: 450px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-word;
  background: #0f172a;
  border-radius: 8px;
  padding: 12px;
  font-family: "JetBrains Mono", "Fira Code", "Consolas", "Courier New", monospace;
  font-size: 13px;
  line-height: 1.6;
}

.log-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 300px;
  color: #475569;
}

.log-placeholder .placeholder-icon {
  font-size: 48px;
  margin-bottom: 12px;
  color: #334155;
}

.log-line {
  color: #e2e8f0;
  padding: 2px 0;
  border-bottom: 1px solid rgba(148, 163, 184, 0.1);
}

.log-line:last-child {
  border-bottom: none;
}

.log-line.is-error {
  color: #f87171;
  background: rgba(239, 68, 68, 0.1);
  padding: 4px 8px;
  border-radius: 4px;
  margin: 2px -4px;
}

.log-line.is-warning {
  color: #fbbf24;
}

.log-line.is-info {
  color: #60a5fa;
}

.log-line.is-debug {
  color: #9ca3af;
}

.subtle {
  color: #6b7280;
}
</style>
