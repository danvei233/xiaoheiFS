<script setup>
import SystemIcon from '@/components/instances/SystemIcon.vue';
import { computed, ref, watch, onMounted, onBeforeUnmount } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import {
  FilterIcon,
  RefreshIcon,
  DownloadIcon,
  AddIcon,
  SearchIcon,
  ViewModuleIcon,
  ViewListIcon,
  FileCopyIcon,
  EllipsisIcon,
  ChevronRightIcon,
  ChevronDownIcon,
  TimeIcon,
  InfoCircleIcon,
  CloseIcon,
  ServerIcon,
  DesktopIcon,
  CloudIcon,
  CodeIcon,
  BookIcon,
} from 'tdesign-icons-vue-next';
import TButton from 'tdesign-vue-next/es/button/index.mjs';
import TInput from 'tdesign-vue-next/es/input/index.mjs';

import { Dropdown as TDropdown } from 'tdesign-vue-next';
import { getVpsMonitor } from '@/services/user';
import { useVpsStore } from '@/stores/vps';
import { useCatalogStore } from '@/stores/catalog';
import { useSiteStore } from '@/stores/site';
import { message } from '@/ui/feedback';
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
  isExpiring,
  confirmPower,
  consoleAction,
  openConsole,
  emergencyRenewEligible,
  submitEmergencyRenew,
} from '@/components/instances/instance';
const store = useVpsStore(),
  catalog = useCatalogStore(),
  site = useSiteStore();
const orders = ref();
const expiryDays = ref(null);
const page = ref(1),
  pageSize = ref(10);
const failure = ref(false);
async function fetchData() {
  failure.value = false;
  try {
    await store.fetchVps();
  } catch {
    failure.value = true;
  }
}
fetchData();
if (!catalog.packages.length || !catalog.systemImages.length)
  catalog.fetchCatalog().catch(() => message.warning('套餐信息加载失败'));
const router = useRouter(),
  route = useRoute(),
  status = ref(route.query.status || ''),
  area = ref(''),
  search = ref(''),
  list = ref(false),
  sort = ref('default'),
  menu = ref(null),
  notice = ref(true),
  filters = ref(false),
  guide = ref(!window.matchMedia('(max-width: 700px)').matches),
  scene = ref(0);
const scenes = [
  {
    name: '网站搭建',
    intro: '准备 Web 服务、配置域名解析，并在上线前逐项检查网站的访问情况。',
    items: [
      ['创建云服务器', ServerIcon, '/tutorials/create'],
      ['远程登录', DesktopIcon, '/tutorials/connect'],
      ['上线检查', CodeIcon, '/tutorials/site'],
    ],
  },
  {
    name: '日常运维',
    intro: '管理系统镜像和实例状态，重装系统前先检查备份是否可用。',
    items: [
      ['电源管理', ServerIcon, '/docs/instance'],
      ['镜像与重装', CloudIcon, '/docs/images'],
      ['验证备份', BookIcon, '/tutorials/backup'],
    ],
  },
];

const all = computed(() => store.items.map((row) => instance(row, catalog)));
const expiring = computed(() => all.value.filter(isExpiring));
const regions = computed(() => [...new Set(all.value.map((v) => v.region))]);
const states = computed(() => [
  ...new Set([
    'running',
    'stopped',
    'locked',
    'expired_locked',
    'provisioning',
    'reinstalling',
    'reinstall_failed',
    'failed',
    'deleting',
    ...all.value.map((v) => v.status).filter(Boolean),
  ]),
]);
const matches = computed(() => {
  const words = search.value.trim().toLowerCase().split(/\s+/);
  const result = all.value.filter((v) => {
    const fields = [v.name, v.ip, v.id, v.region, v.system, v.line].join(' ').toLowerCase();
    return (
      (!area.value || v.region === area.value) &&
      (!status.value || (status.value === 'expiring' ? isExpiring(v) : v.status === status.value)) &&
      (expiryDays.value == null || expiryDays.value === '' || daysLeft(v) <= Number(expiryDays.value)) &&
      words.every((word) => fields.includes(word))
    );
  });
  if (sort.value === 'expires') result.sort((a, b) => Date.parse(a.expire_at) - Date.parse(b.expire_at));
  if (sort.value === 'name') result.sort((a, b) => a.name.localeCompare(b.name));
  return result;
});
watch([area, status, search, sort, expiryDays, pageSize], () => (page.value = 1));
watch(
  () => route.query.status,
  (value) => (status.value = value || ''),
);
watch(
  matches,
  (items) => (page.value = Math.min(page.value, Math.max(1, Math.ceil(items.length / pageSize.value)))),
);
const servers = computed(() =>
  matches.value.slice((page.value - 1) * pageSize.value, page.value * pageSize.value),
);
const grouped = ref(false);
const groups = computed(() =>
  !grouped.value
    ? [{ name: area.value || '全部实例', items: servers.value }]
    : regions.value
        .map((name) => ({ name, items: servers.value.filter((v) => v.region === name) }))
        .filter((g) => g.items.length),
);
function reset() {
  area.value = '';
  status.value = '';
  search.value = '';
  expiryDays.value = null;
  sort.value = 'default';
}
function close() {
  menu.value = null;
}
const notices = ref({});
const checked = new Map();
let timer, disposed = false, checking = false;
async function pollProvisioning() {
  if (disposed || checking || document.hidden || store.loading) return;
  const pending = all.value.filter(v => ['pending', 'provisioning', 'reinstalling'].includes(v.status));
  if (!pending.length) return;
  checking = true;
  try {
    // The normal path only reads local state. Bound slow upstream checks to one
    // overdue instance at a time and skip known missing hosts between checks.
    const row = pending.find(v => v.status === 'provisioning'
      && Date.now() - Date.parse(v.created_at) > 90000
      && Date.now() - (checked.get(v.id) || 0) > 60000);
    if (row) {
      checked.set(row.id, Date.now());
      void getVpsMonitor(row.id).then(({ data }) => {
        if (!disposed) notices.value[row.id] = data.upstream_notice || '';
      }).catch(() => {});
    }
    await store.fetchVps();
  } catch {
    // Keep the last successful list while the server is restarting.
  } finally {
    checking = false;
  }
}
onMounted(() => {
  document.addEventListener('click', close);
  document.addEventListener('visibilitychange', pollProvisioning);
  timer = setInterval(pollProvisioning, 5000);
});
onBeforeUnmount(() => {
  disposed = true;
  clearInterval(timer);
  document.removeEventListener('click', close);
  document.removeEventListener('visibilitychange', pollProvisioning);
});
function more(v) {
  menu.value = menu.value === v.id ? null : v.id;
}
function connect(v) {
  router.push('/console/vps/' + v.id + '?connect=1');
}

function expiry(v) {
  if (!v.expire_at) return '暂无到期时间';
  const days = daysLeft(v);
  return (
    (days <= 0 ? '已到期　' : days <= 7 ? days + ' 天后到期　' : '') +
    formatTime(v.expire_at, true) +
    (days > 7 ? ' 到期' : '')
  );
}
function actions(v) {
  return [
    '管理实例',
    supports(v, 'panel_login') && supports(v, 'vnc') && 'VNC',
    v.status === 'running' && '重启',
    v.status === 'running' && '关机',
    ['stopped', 'error'].includes(v.status) && '开机',
    supports(v, 'reinstall') && '重装系统',
    supports(v, 'snapshot') && '创建快照',
    emergencyRenewEligible(v, site.settings) && '紧急续费',
    allowResize(v, site.settings) && '升降配',
    '刷新状态',
    supports(v, 'refund') && '申请退款',
    '提交工单',
  ]
    .filter(Boolean)
    .map((content) => ({
      content,
      value: content,
      disabled:
        (v.locked && ['VNC', '重启', '关机', '开机', '重装系统', '创建快照'].includes(content)) ||
        (content === '升降配' && isExpired(v)),
    }));
}
async function choose(v, action) {
  const path = '/console/vps/' + v.id;
  switch (action) {
    case '管理实例':
      return router.push(path);
    case '管理面板':
      return openConsole(v, 'panel');
    case 'VNC':
      return openConsole(v, 'vnc');
    case '重装系统':
      return router.push(path + '?action=reinstall');
    case '创建快照':
      return router.push(path + '?tab=snapshot&action=create');
    case '提交工单':
      return router.push('/console/tickets?new=1&vps=' + v.id);
    case '紧急续费':
      return submitEmergencyRenew(v, fetchData);
    case '升降配':
    case '续费':
    case '申请退款':
      return orders.value.open(v, action);
    case '刷新状态':
      try {
        await store.refresh(v.id);
        message.success('已刷新');
      } catch (err) {
        message.error(err?.response?.data?.error || '刷新失败');
      }
      return;
    default:
      return confirmPower(v, action, fetchData);
  }
}
const exportCsv = () => {
  const csv = 'id,name,status\n' + matches.value.map((i) => `${i.id},${i.name},${i.status}`).join('\n');
  const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' });
  const link = document.createElement('a');
  link.href = URL.createObjectURL(blob);
  link.download = 'vps.csv';
  link.click();
  URL.revokeObjectURL(link.href);
};
</script>
<template>
  <div class="fleet" @keydown.esc="close">
    <section v-if="guide" class="fleet-guide">
      <div>
        <div class="fleet-topic">
          <h2>{{ scenes[scene].name }}</h2>
          <button class="yc-link" @click="scene = 1 - scene">切换场景</button>
        </div>
        <div class="fleet-desc">{{ scenes[scene].intro }}</div>
        <div class="fleet-picks">
          <router-link v-for="[t, I, url] in scenes[scene].items" :key="url" :to="url"
            ><component :is="I" />{{ t }}</router-link
          >
        </div>
      </div>
      <div>
        <b>最佳实践教程</b><router-link to="/tutorials/create">创建第一台云服务器</router-link
        ><router-link to="/tutorials/connect">远程登录实例</router-link
        ><router-link to="/tutorials/backup">重装前验证备份</router-link>
      </div>
      <div>
        <b>常见问题</b><router-link to="/docs/bandwidth">如何选择公网带宽？</router-link
        ><router-link to="/docs/instance">怎样开关机与重启？</router-link
        ><router-link to="/docs/orders">如何查询续费记录？</router-link>
      </div>
      <button class="fleet-dismiss" aria-label="收起使用指南" @click="guide = false">
        <CloseIcon />
      </button>
    </section>
    <div class="fleet-alert" v-if="notice && expiring.length">
      <InfoCircleIcon /><span>有 {{ expiring.length }} 台云服务器将在 7 天内到期，请及时续费。</span
      ><button
        @click="
          reset();
          status = 'expiring';
        "
      >
        查看实例 <ChevronRightIcon /></button
      ><button aria-label="关闭提醒" @click="notice = false"><CloseIcon /></button>
    </div>
    <div class="fleet-toolbar" :class="{ expanded: filters }">
      <button
        class="p-only p-filter"
        :class="{ applied: area || status || expiryDays != null || sort !== 'default' }"
        :aria-expanded="filters"
        @click="filters = !filters"
      >
        <FilterIcon />{{ filters ? '收起' : '筛选' }}
      </button>
      <TButton @click="router.push('/console/buy')"><AddIcon /> 新建</TButton>
      <select aria-label="筛选地域" v-model="area">
        <option value="">全部地域</option>
        <option v-for="r in regions" :key="r">{{ r }}</option>
      </select>
      <select aria-label="筛选状态" v-model="status">
        <option value="">全部状态</option>
        <option v-for="key in states" :value="key" :key="key">{{ labels[key] || key }}</option>
        <option value="expiring">7 天内到期</option>
      </select>
      <button
        v-if="!guide"
        class="yc-link"
        @click="
          guide = true;
          filters = false;
        "
      >
        使用指南
      </button>
      <TInput v-model="search" placeholder="搜索实例名、IP、编号或系统" clearable
        ><template #prefix-icon><SearchIcon /></template
      ></TInput>
      <select v-model="sort" aria-label="实例排序">
        <option value="default">默认排序</option>
        <option value="expires">到期时间</option>
        <option value="name">实例名称</option>
      </select>
      <div class="yc-options">
        <button
          aria-label="更多筛选"
          title="更多筛选"
          :class="{ on: filters || expiryDays != null }"
          class="advanced"
          @click="filters = !filters"
        >
          <FilterIcon />
        </button>
        <button :class="{ on: !list }" aria-label="卡片视图" title="卡片视图" @click="list = false">
          <ViewModuleIcon /></button
        ><button :class="{ on: list }" aria-label="列表视图" title="列表视图" @click="list = true">
          <ViewListIcon />
        </button>
      </div>
    </div>
    <div class="yc-tools" v-if="filters">
      <t-input-number v-model="expiryDays" :min="0" :decimal-places="0" placeholder="到期天数" clearable>
        <template #suffix>天内到期</template>
      </t-input-number>
      <button class="yc-link" @click="reset">重置</button>
      <button class="yc-link" @click="fetchData"><RefreshIcon /> 刷新</button>
      <button class="yc-link" @click="exportCsv"><DownloadIcon /> 导出 CSV</button>
    </div>
    <div v-if="failure" class="yc-empty yc-card">
      实例加载失败　<button class="yc-link" @click="fetchData">重试</button>
    </div>
    <div v-else-if="store.loading && !all.length" class="yc-card"><t-skeleton animation="gradient" /></div>
    <div v-else-if="!servers.length" class="yc-empty yc-card">
      没有匹配的实例　<button class="yc-link" @click="reset">清空筛选</button>
    </div>
    <div v-else-if="list" class="yc-overflow fleet-table">
      <table>
        <thead>
          <tr>
            <th>实例名称 / IPv4</th>
            <th>地域 / 线路</th>
            <th>系统镜像</th>
            <th>配置</th>
            <th>状态</th>
            <th>到期时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="v in servers" :key="v.id">
            <td>
              <router-link class="yc-link" :to="'/console/vps/' + v.id">{{ v.name }}</router-link
              ><small
                >{{ v.ip || '-' }}
                <button v-if="v.ip" @click="copy(v.ip)" aria-label="复制 IP"><FileCopyIcon /></button
              ></small>
            </td>
            <td>
              {{ v.region }}<small>{{ v.line }}</small>
            </td>
            <td>{{ v.system }}</td>
            <td>
              {{ v.cpu }} 核 / {{ v.memory_gb }} GB<small
                >{{ v.disk_gb }} GB 磁盘 · {{ v.bandwidth_mbps ?? '-' }} Mbps</small
              >
            </td>
            <td>
              <span class="yc-status" :class="v.status">{{ (v.status === 'provisioning' && notices[v.id]) || labels[v.status] || v.status || '未知' }}</span>
            </td>
            <td :class="{ 'yc-orange': expiring.includes(v) }">
              {{ formatTime(v.expire_at, true)
              }}<small v-if="v.destroy_in_days != null" class="yc-orange">{{
                v.destroy_in_days > 0 ? v.destroy_in_days + ' 天后自动删除' : '已到自动删除时间'
              }}</small>
            </td>
            <td>
              <router-link class="yc-link" :to="'/console/vps/' + v.id">管理</router-link>　<button v-if="consoleAction(v)" class="yc-link panel-entry" :disabled="v.locked"
                @click="choose(v, consoleAction(v))">{{ consoleAction(v) }}</button> <button
                class="yc-link"
                @click="choose(v, '续费')"
              >
                续费</button
              >　
              <TDropdown
                :options="actions(v)"
                trigger="click"
                placement="bottom-right"
                @click="(d) => choose(v, d.value)"
              >
                <button class="yc-link" :aria-label="v.name + ' 更多操作'"><EllipsisIcon /></button>
              </TDropdown>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <template v-else>
      <section class="fleet-group" v-for="g in groups" :key="g.name">
        <h2>
          {{ g.name }} <small>{{ g.items.length }} 台</small
          ><button v-if="g === groups[0] && !area" class="fleet-groupby" @click="grouped = !grouped">
            {{ grouped ? '合并展示' : '按地域分组' }} <ChevronDownIcon />
          </button>
        </h2>
        <div class="fleet-grid">
          <div v-for="v in g.items" :key="v.id" class="vm-box" :class="{ raised: menu === v.id }">
            <div class="vm-head">
              <SystemIcon class="vm-os" :name="v.system" />
              <div class="vm-identity">
                <router-link :to="'/console/vps/' + v.id">{{ v.name }}</router-link
                ><span class="yc-status" :class="v.status">{{ (v.status === 'provisioning' && notices[v.id]) || labels[v.status] || v.status || '未知' }}</span>
              </div>
              <button v-if="v.status === 'running'" class="case-btn" @click="connect(v)">连接</button
              ><button
                v-else-if="['stopped', 'error'].includes(v.status)"
                class="case-btn"
                @click="choose(v, '开机')"
              >
                开机
              </button>
              <button
                class="case-btn vm-more"
                :aria-expanded="menu === v.id"
                :aria-label="v.name + ' 更多操作'"
                @click.stop="more(v)"
              >
                <EllipsisIcon />
              </button>
              <div v-if="menu === v.id" class="vm-menu">
                <button
                  v-for="a in actions(v)"
                  :key="a.value"
                  :disabled="a.disabled"
                  @click="choose(v, a.value)"
                >
                  {{ a.content }}
                </button>
              </div>
            </div>
            <div class="vm-system">
              <span>{{ v.system }}</span
              ><span v-if="!grouped && !area">{{ v.region }}</span
              ><span v-if="v.line">{{ v.line }}</span>
            </div>
            <div class="vm-spec">
              <span
                ><b>{{ v.cpu }}</b> 核</span
              ><span
                ><b>{{ v.memory_gb }}</b> GB 内存</span
              ><span
                ><b>{{ v.disk_gb }}</b> GB 磁盘</span
              ><span
                ><b>{{ v.bandwidth_mbps ?? '-' }}</b> Mbps</span
              >
            </div>
            <div class="vm-ip">
              <span>IP</span> {{ v.ip || '-' }}
              <button v-if="v.ip" @click="copy(v.ip)" aria-label="复制 IP"><FileCopyIcon /></button
              ><router-link :to="'/console/vps/' + v.id">管理 <ChevronRightIcon /></router-link>
            </div>
            <div class="vm-exp" :class="{ soon: expiring.includes(v) }">
              <TimeIcon /><span
                >{{ expiry(v)
                }}<small v-if="v.destroy_in_days != null" class="yc-orange">{{
                  v.destroy_in_days > 0 ? v.destroy_in_days + ' 天后自动删除' : '已到自动删除时间'
                }}</small></span
              ><button v-if="consoleAction(v)" class="yc-link panel-entry" :disabled="v.locked"
                @click="choose(v, consoleAction(v))">{{ consoleAction(v) }}</button><button @click="choose(v, '续费')">续费 <ChevronRightIcon /></button>
            </div>
          </div>
        </div>
      </section>
    </template>
    <t-pagination
      v-if="matches.length > 10"
      class="pagination"
      v-model:current="page"
      v-model:page-size="pageSize"
      :total="matches.length"
      :page-size-options="[10, 20, 50, 100]"
    />
    <InstanceOrders ref="orders" monthly />
  </div>
</template>
<style scoped>
.vm-menu {
  max-height: min(320px, 58vh);
  overflow: auto;
}
.vm-system span {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
}
.vm-exp .panel-entry {
  margin-left: auto;
}
.vm-exp .panel-entry + button {
  margin-left: 4px;
}
td .panel-entry {
  margin-right: 12px;
}
.panel-entry:disabled {
  opacity: .5;
  cursor: not-allowed;
}
.vm-exp small {
  display: block;
}
.pagination {
  margin-top: 18px;
  flex-wrap: wrap;
}
@media (max-width: 700px) {
  .advanced {
    display: none;
  }
}
</style>
