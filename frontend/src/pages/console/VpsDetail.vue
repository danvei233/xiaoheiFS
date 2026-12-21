<script setup>
import InfoHint from '@/components/InfoHint.vue';
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import {
  ServerIcon,
  FileCopyIcon,
  ChevronDownIcon,
  DesktopIcon,
  RefreshIcon,
  TerminalIcon,
  BrowseIcon,
  BrowseOffIcon,
  ControlPlatformIcon,
  PoweroffIcon,
  ChevronRightIcon,
} from 'tdesign-icons-vue-next';
import TButton from 'tdesign-vue-next/es/button/index.mjs';
import TDropdown from 'tdesign-vue-next/es/dropdown/index.mjs';
import TDialog from 'tdesign-vue-next/es/dialog/index.mjs';
import InstanceMonitor from '@/components/instances/InstanceMonitor.vue';
import TaskProgress from '@/components/instances/TaskProgress.vue';
import { taskNames, taskStates } from '@/components/instances/taskStatus';
import InstanceResources from '@/components/instances/InstanceResources.vue';

import InstanceOrders from '@/components/instances/InstanceOrders.vue';
import {
  instance,
  labels,
  copy,
  daysLeft,
  formatTime,
  supports,
  allowResize,
  isExpired,
  confirmPower,
  consoleAction,
  openConsole,
  emergencyRenewEligible,
  submitEmergencyRenew,
} from '@/components/instances/instance';
import { useCatalogStore } from '@/stores/catalog';
import { useSiteStore } from '@/stores/site';
import {
  resetVpsOS,
  resetVpsOsPassword,
  listSystemImages,
  getVpsMonitor,
  getVpsDetail,
  refreshVps,
} from '@/services/user';
import { INPUT_LIMITS } from '@/constants/inputLimits';
import { message } from '@/ui/feedback';

const route = useRoute(),
  router = useRouter(),
  catalog = useCatalogStore(),
  site = useSiteStore();
const id = route.params.id;
const tab = ref('overview'),
  dialog = ref(''),
  orders = ref(),
  visible = ref(false),
  panelVisible = ref(false),
  create = ref(false);
const raw = ref(null),
  loading = ref(true),
  failure = ref(''),
  refreshing = ref(false);
const v = computed(() => raw.value && instance(raw.value, catalog));
const running = computed(() => v.value?.status === 'running');
const canStart = computed(() => ['stopped', 'error'].includes(v.value?.status));
const locked = computed(() => v.value?.locked);
const windows = computed(() => /windows/i.test(v.value?.system));
const protocol = computed(() => (windows.value ? 'RDP' : 'SSH'));
const user = computed(() => (windows.value ? 'Administrator' : 'root'));
const ticket = '/console/tickets?new=1&vps=' + id;
const days = computed(() => daysLeft(v.value));
const eligible = computed(() => emergencyRenewEligible(v.value, site.settings));
const resize = computed(() => allowResize(v.value, site.settings) && !isExpired(v.value));
const access = computed(() => v.value?.access_info || {});
const credentials = computed(() => {
  const a = access.value;
  const ip = String(v.value?.ip || '');
  const inline = /^([^:]+|\[[^\]]+\]):(\d+)$/.exec(ip);
  const host = inline?.[1] || ip;
  const port = a.remote_port || a.port || a.ssh_port || a.Port || inline?.[2] || (windows.value ? 3389 : 22);
  const address = host
    ? (host.includes(':') && !host.startsWith('[') ? '[' + host + ']' : host) + ':' + port
    : '';
  return {
    address,
    password: a.os_password || a.password || a.pass || a.Password || '',
    panel: a.panel_password || a.panelPassword || '',
    command: windows.value
      ? 'mstsc.exe /v:' + address
      : 'ssh root@' + host.replace(/^\[|\]$/g, '') + ' -p ' + port,
  };
});
const sections = [
  ['overview', '概览'],
  ['monitor', '实时监控'],
  ['firewall', '防火墙'],
  ['port_mapping', '端口映射'],
  ['snapshot', '快照'],
  ['backup', '备份'],
  ['logs', '操作记录'],
];
const tabs = computed(() =>
  sections.filter(([key]) => ['overview', 'monitor', 'logs'].includes(key) || supports(v.value, key)),
);
watch(
  tabs,
  (items) => {
    if (!items.some(([key]) => key === tab.value)) tab.value = 'overview';
  },
  { flush: 'sync' },
);
const unsupported = computed(() =>
  [...sections.slice(2, 6), ['resize', '变更配置'], ['refund', '退款']].filter(
    ([key]) => !supports(v.value, key),
  ),
);
const logs = ref([]), tasks = ref([]), progress = ref(), resources = ref();
const historyRows = computed(() => [
  ...tasks.value.map(row => ({
    name: (taskNames[row.action] || row.action) + ' · ' + (taskStates[row.status]?.[0] || row.status),
    time: row.created_at,
  })),
  ...logs.value,
].sort((a,b) => new Date(b.time) - new Date(a.time)));
async function settled() {
  resources.value?.reload();
  try {
    const { data } = await getVpsDetail(id);
    if (!disposed) raw.value = data;
  } catch { /* Keep the last successful response. */ }
}
function record(name) {
  progress.value?.reload();
  if (!Object.values(taskNames).includes(name)) logs.value.unshift({ name, time: Date.now() });
}
const menu = computed(() =>
  [
    running.value ? '关机' : canStart.value && '开机',
    supports(v.value, 'reinstall') && '重装系统',
    supports(v.value, 'reset_password') && '重置密码',
    resize.value && '变更配置',
    eligible.value && '紧急续费',
    supports(v.value, 'refund') && '申请退款',
    '刷新状态',
    '提交工单',
  ]
    .filter(Boolean)
    .map((content) => ({
      content,
      value: content,
      disabled: locked.value && !['刷新状态', '提交工单', '申请退款', '紧急续费'].includes(content),
    })),
);
const connections = computed(() => [
  [
    TerminalIcon,
    windows.value ? '远程桌面 RDP' : '本地 SSH',
    windows.value ? '使用远程桌面客户端登录' : '使用终端连接 Linux 实例',
    '连接信息',
  ],
  supports(v.value, 'vnc') && [DesktopIcon, 'VNC 控制台', '查看启动画面，排查系统故障', '打开 VNC'],
  supports(v.value, 'panel_login') && [ControlPlatformIcon, '实例面板', '通过服务商面板管理实例', '打开面板'],
].filter(Boolean));

const info = computed(() => [
  ['地域与线路', [v.value.region, v.value.line].filter(Boolean).join(' / ')],
  ['操作系统', v.value.system, supports(v.value, 'reinstall') ? '重装系统' : ''],
  [
    '实例规格',
    (v.value.package_name ? v.value.package_name + ' · ' : '') +
      v.value.cpu +
      ' 核 ' +
      v.value.memory_gb +
      ' GB',
    resize.value ? '变更配置' : '',
  ],
  ['系统盘', v.value.disk_gb + ' GB'],
  ['公网带宽', (v.value.bandwidth_mbps ?? '-') + ' Mbps'],
  ['公网 IP', v.value.ip || '-', v.value.ip ? '复制' : ''],
]);
function hidePasswords() {
  visible.value = panelVisible.value = false;
}
watch(
  tab,
  () => {
    hidePasswords();
    create.value = false;
  },
  { flush: 'sync' },
);
watch(
  () => v.value?.status,
  () => {
    hidePasswords();
    if (!running.value) dialog.value = '';
  },
);
function choose(action) {
  if (action === '提交工单') return router.push(ticket);
  if (action === '刷新状态') return refresh();
  if (action === '复制') return copy(v.value.ip);
  if (action === '申请退款' || action === '续费') return orders.value.open(v.value, action);
  if (action === '紧急续费')
    return submitEmergencyRenew(v.value, (name) => {
      record(name);
      refresh();
    });
  if (locked.value) return message.warning('实例已锁定，请提交工单');
  if (action === '变更配置') return orders.value.open(v.value, '升降配');
  if (action === '打开 VNC' || action === '打开面板')
    return openConsole(v.value, action === '打开 VNC' ? 'vnc' : 'panel');
  if (['开机', '关机', '重启'].includes(action))
    return confirmPower(v.value, action, (name) => {
      record(name);
      tick();
    });
  if (action === '重装系统' || action === '重置密码') return openSystem(action);
  dialog.value = action;
}
const systemAction = ref(''),
  password = ref(''),
  images = ref([]),
  imageId = ref(null),
  saving = ref(false);
async function openSystem(action) {
  if (action === '重装系统') {
    try {
      const line_id = v.value.line_id;
      const res = await listSystemImages(line_id ? { line_id } : undefined);
      images.value = (res.data?.items || [])
        .filter((row) => (row.enabled ?? row.Enabled) !== false)
        .map((row) => ({
          id: row.image_id ?? row.ImageID ?? row.id ?? row.ID,
          name: row.name ?? row.Name,
          type: row.type ?? row.Type,
        }))
        .filter((item) => item.id);
      if (!images.value.length) return message.warning('当前线路暂无可用镜像');
      imageId.value = images.value[0].id;
    } catch (err) {
      return message.error(err.response?.data?.error || '获取镜像失败');
    }
  }
  hidePasswords();
  password.value = action === '重装系统' ? credentials.value.password : '';
  systemAction.value = action;
}
function generatePassword() {
  const groups = ['abcdefghjkmnpqrstuvwxyz', 'ABCDEFGHJKMNPQRSTUVWXYZ', '23456789', '!@#$%^&*'];
  const random = (n) => crypto.getRandomValues(new Uint32Array(1))[0] % n;
  const pick = (s) => s[random(s.length)];
  const chars = groups.map(pick);
  while (chars.length < 12) chars.push(pick(groups.join('')));
  for (let i = chars.length - 1; i > 0; i--) {
    const j = random(i + 1);
    [chars[i], chars[j]] = [chars[j], chars[i]];
  }
  password.value = chars.join('');
}
async function saveSystem() {
  const action = systemAction.value,
    reinstall = action === '重装系统';
  if (saving.value || locked.value) return;
  if (reinstall && !imageId.value) return message.warning('请选择系统镜像');
  if (!password.value.trim() || password.value.length > INPUT_LIMITS.PASSWORD)
    return message.warning('请输入有效的新系统密码');
  saving.value = true;
  try {
    const payload = { password: password.value.trim() };
    if (reinstall) await resetVpsOS(id, { template_id: imageId.value, ...payload });
    else {
      await resetVpsOsPassword(id, payload);
      raw.value.access_info = { ...access.value, os_password: payload.password };
    }
    message.success(reinstall ? '已放入重装队列' : '系统密码已更新');
    record(action);
    systemAction.value = password.value = '';
    hidePasswords();
  } catch (err) {
    message.error(err.response?.data?.error || action + '失败');
  } finally {
    saving.value = false;
  }
}
const samples = ref([]),
  live = ref(true),
  monitorError = ref(''),
  monitorBusy = ref(false);
let timer,
  disposed = false;
async function tick() {
  if (monitorBusy.value || !raw.value || disposed) return;
  monitorBusy.value = true;
  try {
    const { data } = await getVpsMonitor(id);
    for (const key of ['status', 'automation_state', 'access_info', 'spec']) {
      if (data[key] != null) raw.value[key] = data[key];
    }
    if (data.monitor_error) {
      monitorError.value = '监控数据暂不可用，请稍后重试。';
      return;
    }
    monitorError.value = '';
    const mbps = (bytes) => Number(((Number(bytes || 0) * 8) / 1000000).toFixed(3));
    const at = Date.now();
    const values = [
      Number(data.cpu),
      Number(data.memory),
      mbps(data.bytes_in ?? data.in_bytes ?? data.rx_bytes ?? data.in),
      mbps(data.bytes_out ?? data.out_bytes ?? data.tx_bytes ?? data.out),
      Number(data.storage),
    ];
    if (!values.every(Number.isFinite)) {
      monitorError.value = '监控数据不完整';
      return;
    }
    samples.value.push({ at, time: new Date(at).toTimeString().slice(0, 8), values });
    while (samples.value[0].at < at - 86400000) samples.value.shift();
  } catch {
    monitorError.value = '监控数据暂不可用';
  } finally {
    monitorBusy.value = false;
  }
}
watch(live, (enabled) => {
  if (enabled) tick();
});
async function refresh() {
  if (refreshing.value) return;
  refreshing.value = true;
  try {
    progress.value?.reload();
    await refreshVps(id);
    raw.value = (await getVpsDetail(id)).data;
    await tick();
    message.success('已刷新');
  } catch (err) {
    message.error(err.response?.data?.error || '刷新失败');
  } finally {
    refreshing.value = false;
  }
}
async function load() {
  loading.value = true;
  failure.value = '';
  try {
    const [response] = await Promise.all([
      getVpsDetail(id),
      !catalog.systemImages.length || !catalog.packages.length || !catalog.planGroups.length
        ? catalog.fetchCatalog().catch(() => message.warning('套餐信息加载失败'))
        : null,
      site.fetchSettings().catch(() => message.warning('站点配置加载失败')),
    ]);
    if (disposed) return;
    raw.value = response.data;
    if (v.value.created_at) logs.value = [{ name: '创建实例', time: v.value.created_at }];
    const selected = route.query.tab === 'port' ? 'port_mapping' : route.query.tab;
    tab.value = tabs.value.find(([k]) => k === selected)?.[0] || 'overview';
    tick();
    timer = setInterval(() => {
      if (live.value && !document.hidden) tick();
    }, 5000);
    if (route.query.connect === '1' && running.value) dialog.value = '远程登录';
    if (route.query.action === 'reinstall' && !locked.value && supports(v.value, 'reinstall'))
      openSystem('重装系统');
    if (route.query.action === 'create' && tab.value === 'snapshot') create.value = true;
  } catch (err) {
    failure.value = err.response?.status === 404 ? '实例不存在' : '实例加载失败';
  } finally {
    loading.value = false;
  }
}
onMounted(load);
onBeforeUnmount(() => {
  disposed = true;
  clearInterval(timer);
});
</script>
<template>
  <div class="yc-card" v-if="loading"><t-skeleton animation="gradient" /></div>
  <div class="yc-card" v-else-if="failure || !v">
    {{ failure || '实例不存在' }}　<button class="yc-link" @click="load">重试</button>　<router-link
      class="yc-link"
      to="/console/vps"
      >返回实例列表</router-link
    >
  </div>
  <div v-else class="yc-stack instance">
    <TaskProgress ref="progress" :id="id" @updated="tasks = $event" @settled="settled" />
    <section class="yc-card instance-head">
      <div class="instance-summary">
        <div class="instance-ident">
          <span class="instance-symbol"><ServerIcon /></span>
          <div>
            <div class="instance-name">
              <h2>{{ v.name }}</h2>
              <span class="yc-status" :class="v.status">{{ labels[v.status] || v.status || '未知' }}</span>
            </div>
            <small
              >实例 ID　{{ v.id }}
              <button title="复制实例 ID" @click="copy(v.id, '实例 ID')"><FileCopyIcon /></button>
              <span class="divider" /> {{ v.region }}</small
            >
          </div>
        </div>
        <div class="instance-actions">
          <TButton v-if="consoleAction(v)" class="panel-entry" theme="primary" variant="outline"
            :disabled="locked" @click="choose(consoleAction(v) === 'VNC' ? '打开 VNC' : '打开面板')"
          ><ControlPlatformIcon />{{ consoleAction(v) }}</TButton>
          <TButton :disabled="!running && !canStart" @click="choose(running ? '远程登录' : '开机')"
            ><component :is="running ? DesktopIcon : PoweroffIcon" />{{
              running ? '远程登录' : '开机'
            }}</TButton
          >
          <TButton v-if="running" theme="default" variant="outline" @click="choose('重启')"
            ><RefreshIcon />重启</TButton
          >
          <TButton theme="default" variant="outline" @click="choose('续费')">续费</TButton>
          <TDropdown :options="menu" trigger="click" placement="bottom-right" @click="(d) => choose(d.value)">
            <TButton theme="default" variant="outline">更多操作<ChevronDownIcon /></TButton>
          </TDropdown>
        </div>
      </div>
      <div role="navigation" class="yc-tabs" aria-label="实例管理">
        <button
          v-for="[key, label] in tabs"
          :key="key"
          :class="{ on: tab === key }"
          :aria-current="tab === key ? 'page' : undefined"
          @click="
            tab = key;
            $event.target.scrollIntoView({ block: 'nearest', inline: 'nearest' });
          "
        >
          {{ label }}
        </button>
      </div>
    </section>
    <div v-if="tab === 'overview'" class="instance-grid">
      <section class="yc-card basic">
        <div class="yc-title">
          <h2>实例信息</h2>
          <router-link :to="ticket">提交工单 <ChevronRightIcon /></router-link>
        </div>
        <div class="specs">
          <dl>
            <div v-for="[label, value, action] in info" :key="label">
              <dt>{{ label }}</dt>
              <dd>
                {{ value }}
                <button class="yc-link" v-if="action" :title="action" @click="choose(action)">
                  <FileCopyIcon v-if="action === '复制'" /><template v-else>{{
                    action === '重装系统' ? '重装' : action
                  }}</template>
                </button>
              </dd>
            </div>
          </dl>
          <div class="art"><img src="/hero/base.webp" alt="" /><img src="/hero/cloud.webp" alt="" /></div>
        </div>
      </section>
      <InstanceMonitor
        :samples="samples"
        :failure="monitorError"
        v-model:live="live"
        :busy="monitorBusy"
        @tick="tick"
        :v="v"
        :compact="true"
        @monitor="tab = 'monitor'"
      />
      <section class="yc-card">
        <div class="yc-title">
          <h2>远程登录</h2>
          <router-link to="/tutorials/connect">连接指南 <ChevronRightIcon /></router-link>
        </div>
        <div v-for="[icon, title, desc, action] in connections" :key="title" class="connect">
          <component :is="icon" />
          <div>
            <b>{{ title }}</b><InfoHint :label="title + '说明'" :text="desc" />
          </div>
          <TButton
            theme="primary"
            variant="outline"
            :disabled="
              locked ||
              (action === '连接信息' && !running) ||
              (action === '打开 VNC' && !supports(v, 'vnc')) ||
              (action === '打开面板' && !supports(v, 'panel_login'))
            "
            @click="choose(action)"
            >{{ action }}</TButton
          >
        </div>
      </section>
      <section class="yc-card">
        <div class="yc-title">
          <h2>登录信息</h2>
          <button
            class="yc-link"
            v-if="supports(v, 'reset_password')"
            :disabled="locked"
            @click="choose('重置密码')"
          >
            重置密码
          </button>
        </div>
        <dl class="instance-credentials">
          <div>
            <dt>连接方式</dt>
            <dd>{{ windows ? '远程桌面（RDP）' : 'SSH' }}</dd>
          </div>
          <div
            v-for="[name, value, secret, shown] in [
              ['远程地址', credentials.address],
              ['系统用户', user],
              ['系统密码', credentials.password, true, visible],
              ['面板用户', v.name],
              ['面板密码', credentials.panel, true, panelVisible],
            ]"
            :key="name"
          >
            <dt>{{ name }}</dt>
            <dd>
              {{ !value ? '-' : secret && !shown ? '••••••••' : value }}
              <button
                v-if="secret && value"
                :disabled="locked"
                :title="(shown ? '隐藏' : '显示') + name"
                @click="name === '系统密码' ? (visible = !visible) : (panelVisible = !panelVisible)"
              >
                <component :is="shown ? BrowseOffIcon : BrowseIcon" />
              </button>
              <button
                v-if="value"
                :title="'复制' + name"
                :disabled="locked && secret"
                @click="copy(value, name)"
              >
                <FileCopyIcon />
              </button>
            </dd>
          </div>
        </dl>
      </section>
      <section class="yc-card fees">
        <div class="yc-title">
          <h2>计费信息</h2>
          <button class="yc-link" @click="choose('续费')">立即续费 <ChevronRightIcon /></button>
        </div>
        <dl>
          <div>
            <dt>计费方式</dt>
            <dd>包年包月 · ¥{{ v.monthly_price == null ? '–' : Number(v.monthly_price).toFixed(2) }} / 月</dd>
          </div>
          <div>
            <dt>创建时间</dt>
            <dd>{{ formatTime(v.created_at) }}</dd>
          </div>
          <div>
            <dt>到期时间</dt>
            <dd>
              {{ formatTime(v.expire_at) }}
              <span v-if="Number.isFinite(days)" :class="days <= 7 ? 'yc-orange' : 'yc-green'">{{
                days > 0 ? '剩余 ' + days + ' 天' : '已到期'
              }}</span>
            </dd>
          </div>
          <div v-if="v.destroy_in_days != null">
            <dt>自动删除</dt>
            <dd class="yc-orange">
              {{ v.destroy_in_days > 0 ? v.destroy_in_days + ' 天后' : '已到自动删除时间' }}
            </dd>
          </div>
        </dl>
      </section>
      <section class="yc-card">
        <div class="yc-title">
          <h2>近期操作<InfoHint label="近期操作说明" text="显示实例创建时间和本次访问提交的操作。" /></h2>
          <button class="yc-link" @click="tab = 'logs'">全部记录 <ChevronRightIcon /></button>
        </div>
        <div v-for="(log, i) in logs.slice(0, 3)" :key="i" class="log">
          <span>{{ log.name }}</span
          ><small>{{ formatTime(log.time) }}</small>
        </div>
      </section>
    </div>
    <InstanceMonitor
      :samples="samples"
      :failure="monitorError"
      v-model:live="live"
      :busy="monitorBusy"
      @tick="tick"
      v-else-if="tab === 'monitor'"
      :v="v"
    />
    <InstanceResources
      v-else
      ref="resources"
      :logs="historyRows"
      :create="create"
      @submitted="record"
      @uncertain="progress?.reload()"
      :key="tab"
      :kind="tab"
      :v="v"
      :title="tabs.find((t) => t[0] === tab)[1]"
    />

    <details v-if="unsupported.length" class="yc-card limits">
      <summary>当前实例不支持的功能</summary>
      <p v-for="[key, label] in unsupported" :key="key">
        {{ label }}　{{ v.capabilities?.automation?.not_supported_reasons?.[key] || '当前实例不支持该功能' }}
      </p>
    </details>
    <InstanceOrders ref="orders" @submitted="record" />
    <TDialog
      :visible="!!dialog"
      :header="dialog + ' · ' + v.name"
      confirm-btn="连接指南"
      cancel-btn="关闭"
      @close="dialog = ''"
      @confirm="router.push('/tutorials/connect')"
    >
      <div class="yc-form">
        <template v-if="v.ip">
          <b>{{ protocol }}　{{ user }}@{{ v.ip }}</b>
          <div class="instance-command">
            <code>{{ credentials.command }}</code
            ><button class="yc-link" title="复制命令" @click="copy(credentials.command, '命令')">
              <FileCopyIcon />
            </button>
          </div>
        </template>
        <span v-else>暂无远程地址</span>
        <button v-if="supports(v, 'vnc')" class="yc-link" @click="choose('打开 VNC')">
          使用 VNC 排查连接问题
        </button>
      </div>
    </TDialog>
    <TDialog
      :visible="!!systemAction"
      :header="systemAction + ' · ' + v.name"
      :confirm-loading="saving"
      :confirm-btn="'确认' + systemAction"
      @close="systemAction = password = ''"
      @confirm="saveSystem"
    >
      <div class="yc-form">
        <template v-if="systemAction === '重装系统'">
          <span class="yc-orange">重装会清空系统盘数据，请先备份重要数据。</span>
          <label
            >系统镜像<select v-model="imageId">
              <option v-for="img in images" :key="img.id" :value="img.id">
                {{ img.name }} {{ img.type }}
              </option>
            </select></label
          >
        </template>
        <label
          >新系统密码
          <div class="password-controls">
            <t-input
              v-model="password"
              type="password"
              autocomplete="new-password"
              placeholder="请输入新系统密码"
              :maxlength="INPUT_LIMITS.PASSWORD"
            />
            <TButton theme="default" variant="outline" @click="generatePassword"
              ><RefreshIcon /> 随机</TButton
            >
          </div>
        </label>
      </div>
    </TDialog>
  </div>
</template>
<style scoped>
.instance {
  container-type: inline-size;
}
.yc .instance-head {
  padding-bottom: 0;
}
.instance-head .yc-tabs {
  margin: 23px 0 0;
  border: 0;
  gap: 30px;
}
.instance-head .yc-tabs button {
  font-size: 14px;
  padding-bottom: 12px;
  transition: color 0.16s;
}
.instance-head .yc-tabs button:hover {
  color: var(--blue);
}
.instance-summary,
.instance-ident,
.instance-actions,
.instance-name,
.connect,
.log,
.instance-command {
  display: flex;
  align-items: center;
  gap: 12px;
}
.instance-summary,
.log,
.instance-command {
  justify-content: space-between;
}
.instance-summary {
  flex-wrap: wrap;
  gap: 18px;
}
.instance-actions {
  flex-wrap: wrap;
  gap: 9px;
}
.instance-symbol,
.connect > .t-icon {
  display: grid;
  place-items: center;
  background: #edf5ff;
  color: var(--blue);
  border-radius: 4px;
}
.instance-symbol {
  height: 48px;
  width: 48px;
  flex: none;
  font-size: 24px;
}
.instance-name h2 {
  font-size: 20px;
}
.instance-name {
  margin-bottom: 3px;
}
small,
dt,
.instance-credentials button,
dd button[title='复制'] {
  color: #687488;
  font-size: 13px;
}
small .divider {
  display: inline-block;
  height: 11px;
  border-left: 1px solid #d5dbe6;
  margin: 0 10px;
}
.instance-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.17fr) minmax(0, 1fr);
  gap: var(--gap);
}
.instance-grid > section,
.instance > section {
  animation: showPanel 0.2s ease-out;
}
@keyframes showPanel {
  from {
    opacity: 0.5;
    transform: translateY(4px);
  }
}
@media (prefers-reduced-motion: reduce) {
  .instance-grid > section,
  .instance > section {
    animation: none;
  }
}
.instance :deep(.yc-title) {
  margin-bottom: 14px;
}
.instance :deep(.yc-title h2) {
  font-size: 16px;
}
.instance :deep(.yc-title .yc-link),
.instance .yc-title a,
.instance dd button {
  font-size: 13px;
}
.specs {
  display: flex;
  align-items: center;
}
dl,
dd {
  margin: 0;
}
dl {
  flex: 1;
  min-width: 0;
}
dl > div {
  display: flex;
  align-items: center;
  min-height: 34px;
  font-size: 14px;
}
dt {
  width: 94px;
  flex: none;
}
dd {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  min-width: 0;
}
.art {
  width: min(32%, 210px);
  aspect-ratio: 1.22;
  position: relative;
  flex: none;
  background: radial-gradient(ellipse closest-side at 50% 77%, #acd2ff70, transparent);
}
.art img {
  width: 100%;
  position: absolute;
  left: 0;
  top: 54%;
}
.art img + img {
  width: 88%;
  top: 0;
  left: 6%;
}
.connect {
  min-height: 68px;
}
.connect + .connect,
.instance-credentials > div + div,
.log + .log {
  border-top: 1px solid #edf0f5;
}
.connect > .t-icon {
  font-size: 21px;
  width: 36px;
  height: 36px;
  padding: 7px;
  flex: none;
}
.yc .connect .t-button {
  margin-left: auto;
  min-width: 90px;
  padding-inline: 9px;
  font-size: 13px;
  height: 31px;
  border-color: #bad5ff;
}
.instance-credentials > div {
  min-height: 51px;
  justify-content: space-between;
}
.instance-credentials button {
  padding: 3px;
}
.instance-credentials button:hover,
small button:hover {
  color: var(--blue);
}
.log {
  min-height: 34px;
  font-size: 13px;
}
.log small {
  flex: none;
}
.instance-command {
  background: #f2f6fc;
  padding: 12px;
}

.password-controls {
  display: flex;
  gap: 8px;
}
.limits {
  font-size: 13px;
  color: #687488;
}
.limits summary {
  cursor: pointer;
}
.instance-name,
dd,
.instance-command {
  overflow-wrap: anywhere;
}
.instance-credentials > div {
  min-height: 38px;
}
.instance-command button,
.yc-form > .yc-link {
  background: none;
  border: 0;
  color: var(--td-brand-color);
  cursor: pointer;
}
@container (max-width:960px) {
  .art {
    display: none;
  }
  .instance-grid {
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  }
  .instance-actions :deep(.t-button) {
    padding-inline: 11px;
  }
  dt {
    width: 82px;
  }
}
@container (max-width:760px) {
  .instance-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .art {
    display: block;
  }
  .instance-head .yc-tabs {
    gap: 23px;
  }
  .instance-actions {
    width: 100%;
  }
}
@container (max-width:540px) {
  .art {
    display: none;
  }
  .instance-actions {
    gap: 6px;
  }
  .yc .instance-actions :deep(.t-button) {
    flex: 1;
    font-size: 13px;
    padding: 0 8px;
  }
  .yc .instance-actions :deep(.t-button.panel-entry) {
    flex: 1 0 100%;
  }
  .instance-actions :deep(.t-icon:not(.t-icon-chevron-down)) {
    display: none;
  }
  .instance-head .yc-tabs {
    margin-top: 18px;
    gap: 20px;
  }
  .connect {
    gap: 8px;
  }
  .connect > .t-icon {
    width: 29px;
    height: 29px;
    padding: 5px;
  }
  dl > div {
    font-size: 13px;
  }
  .instance-name h2 {
    font-size: 18px;
  }
  .instance-credentials > div {
    min-height: 43px;
  }
  .yc .connect .t-button {
    min-width: 78px;
  }
  .instance-summary {
    gap: 14px;
  }
}
@container (max-width:340px) {
  .connect > .t-icon {
    display: none;
  }
  .yc .instance-actions :deep(.t-button) {
    padding-inline: 5px;
    font-size: 12px;
  }
  .instance-actions :deep(.t-icon) {
    display: none;
  }
  dt {
    width: 73px;
  }
}
@container (max-width: 540px) {
  .instance-head .yc-tabs {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 0 4px;
    margin: 12px -6px 0;
    padding-bottom: 7px;
  }
  .instance-head .yc-tabs button {
    padding: 0;
    font-size: 13px;
    min-height: 36px;
  }
  .instance-head .yc-tabs button.on {
    background: #eff6ff;
  }
}
</style>
