<script setup>
import AdminUserIdentity from '@/components/AdminUserIdentity.vue';
import { computed, inject, onMounted, onBeforeUnmount, ref, watch } from 'vue';
import {
  RefreshIcon,
  WalletIcon,
  TaskIcon,
  ServerIcon,
  UsergroupIcon,
  ChevronRightIcon,
} from 'tdesign-icons-vue-next';

import { Tag as TTag } from 'tdesign-vue-next';
import dayjs from 'dayjs';
import { message, useBreakpoints } from '@/ui/feedback';
import {
  getAdminDashboardOverview,
  getAdminDashboardRevenue,
  getAdminDashboardVpsStatus,
  getServerStatus,
  listAdminUsers,
  listAdminOrders,
  listAdminVps,
} from '@/services/admin';

let echarts;
const chartError = ref(false);
const { buildAdminUrl, hasPermission, review, support, refreshQueues } = inject('adminConsole');
const screens = useBreakpoints(),
  mobile = computed(() => !screens.value.md);
const loading = ref(false),
  updated = ref(),
  period = ref(7),
  metric = ref(0),
  by = ref(hasPermission('vps.list') ? '地域' : '状态'),
  queue = ref(0),
  chart = ref();
const overview = ref({}),
  unit = ref(null),
  orders = ref([]),
  servers = ref([]),
  userTotal = ref(null),
  status = ref([]),
  monthly = ref([]);
const date = (value) => dayjs(value).format('YYYY-MM-DD');
const currency = (value) =>
  '¥' + Number(value).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const orderStates = {
  pending_payment: '待支付',
  pending_review: '待审核',
  approved: '已审核',
  confirmed: '已确认',
  completed: '已完成',
  rejected: '已拒绝',
  failed: '失败',
  cancelled: '已取消',
  provisioning: '开通中',
};
const instanceStates = {
  running: '运行中',
  stopped: '已停机',
  locked: '已锁定',
  provisioning: '开通中',
  failed: '失败',
  expired_locked: '到期锁定',
  deleted: '已删除',
};
const health = computed(() =>
  [
    ['CPU', unit.value?.cpu_usage_percent],
    ['内存', unit.value?.mem_usage_percent],
    ['磁盘', unit.value?.disk_usage_percent],
  ].map(([label, n]) => [label, Math.max(0, Math.min(100, Math.round(Number(n || 0) * 100) / 100))]),
);
const score = computed(() => {
  const { pending_review = 0, total_orders = 0, expiring_soon = 0, vps_count = 0 } = overview.value;
  const [[, cpu], [, mem], [, disk]] = health.value;
  return Math.max(
    0,
    Math.round(
      100 -
        Math.min(30, (pending_review * 120) / (total_orders || 1)) -
        Math.min(20, (expiring_soon * 90) / (vps_count || 1)) -
        Math.max(0, cpu - 75) * 0.8 -
        Math.max(0, mem - 80) * 0.8 -
        Math.max(0, disk - 85) * 1.2,
    ),
  );
});
const soon = computed(() =>
  servers.value
    .filter(
      (x) =>
        x.expire_at &&
        dayjs(x.expire_at).valueOf() >= Date.now() &&
        dayjs(x.expire_at).valueOf() <= Date.now() + 7 * 86400000,
    )
    .sort((a, b) => Date.parse(a.expire_at) - Date.parse(b.expire_at)),
);
const colors = ['#1465ed', '#00a891', '#7856e9', '#f58a24', '#659bfa', '#ef6a67'];
function spark(list) {
  const height = Math.max(1, Math.max(...list) - Math.min(...list));
  const pts = list.map((v, i) => [(100 * i) / (list.length - 1), 31 - ((v - Math.min(...list)) * 26) / height]);
  return pts.reduce(
    (s, [x, y], i) =>
      i
        ? s +
          ' C' +
          (x + pts[i - 1][0]) / 2 +
          ' ' +
          pts[i - 1][1] +
          ' ' +
          (x + pts[i - 1][0]) / 2 +
          ' ' +
          y +
          ' ' +
          x +
          ' ' +
          y
        : 'M0 ' + y,
    '',
  );
}

const daily = computed(() => overview.value.series || []);
const cards = computed(() => {
  const recent = daily.value.slice(-12);
  const count = (items) => recent.map(({ date }) => items.filter((x) => x.created_at?.startsWith(date)).length);
  const buyers = recent.map(
    ({ date }) =>
      new Set(orders.value.filter((x) => x.created_at?.startsWith(date)).map((x) => x.user_id)).size,
  );
  const { revenue, total_orders, pending_review, vps_count } = overview.value;
  const running =
    status.value.find((x) => x.status === 'running')?.count ??
    servers.value.filter((x) => x.status === 'running').length;
  return [
    [
      '累计收入',
      revenue == null ? '—' : currency(revenue / 100),
      '今日收入',
      recent.length ? currency(recent.at(-1).amount / 100) : '—',
      WalletIcon,
      'revenue-analytics',
      recent.map((x) => x.amount / 100),
      '近 12 天收入',
      hasPermission('dashboard.revenue') || hasPermission('dashboard.revenue_analytics_overview'),
    ],
    [
      '订单总量',
      total_orders,
      '待审核',
      (pending_review ?? '—') + ' 单',
      TaskIcon,
      'orders',
      count(orders.value),
      '近 12 天订单量',
      hasPermission('order.list'),
    ],
    [
      'VPS 实例',
      vps_count,
      '运行中',
      status.value.length || hasPermission('vps.list') ? running + ' 台' : '—',
      ServerIcon,
      'vps',
      count(servers.value),
      '近 12 天新增实例',
      hasPermission('vps.list'),
    ],
    [
      '注册用户',
      userTotal.value,
      '今日下单',
      hasPermission('order.list') && buyers.length ? buyers.at(-1) + ' 人' : '—',
      UsergroupIcon,
      'users',
      buyers,
      '近 12 天下单用户',
      hasPermission('user.list'),
    ],
  ].map(([name, value, note, amount, icon, to, list, title, allowed], i) => ({
    name,
    value: value ?? '—',
    note,
    amount,
    icon,
    to: allowed ? buildAdminUrl('/' + to) : undefined,
    line: list.length > 1 ? spark(list) : '',
    title,
    color: colors[i],
  }));
});
function group(items, key) {
  const obj = Object.create(null);
  for (const item of items) {
    const k = key(item) || '其他';
    obj[k] = (obj[k] || 0) + 1;
  }
  return Object.entries(obj)
    .sort((a, b) => b[1] - a[1])
    .map(([name, value], i) => ({ name, value, itemStyle: { color: colors[i % colors.length] } }));
}

const parts = computed(() => {
  if (by.value === '地域') return group(servers.value, (v) => v.region);
  if (!status.value.length) return group(servers.value, (v) => instanceStates[v.status] || v.status);
  return status.value.map((item, i) => ({
    name: instanceStates[item.status] || item.status,
    value: item.count,
    itemStyle: { color: colors[i % colors.length] },
  }));
});
const total = computed(() => parts.value.reduce((n, x) => n + x.value, 0));
const ring = computed(() => {
  let n = 0;
  const stops = parts.value.map(({ value, itemStyle }) => {
    let start = n;
    n += (value * 100) / total.value;
    return (
      itemStyle.color +
      ' ' +
      start +
      '% ' +
      Math.max(start, n - 0.55) +
      '%,white ' +
      Math.max(start, n - 0.55) +
      '% ' +
      n +
      '%'
    );
  });
  return n ? 'conic-gradient(' + stops.join(',') + ')' : '#eff2f6';
});

const queues = computed(() =>
  [
    {
      name: '待审核订单',
      path: '/orders',
      labels: ['订单号', '创建时间', '订单金额'],
      action: '审核',
      permission: 'order.list',
      count: review.value?.total,
      rows: review.value?.items?.map((x) => ({
        id: x.id,
        user: x.user_id,
        name: x.order_no || x.id,
        detail: date(x.created_at),
        value: currency(x.total_amount),
      })),
    },
    {
      name: '待回复工单',
      path: '/tickets',
      labels: ['工单号', '工单主题', '工单状态'],
      action: '回复',
      permission: 'tickets.list',
      count: support.value?.total,
      rows: support.value?.items?.map((x) => ({
        id: x.id,
        user: x.user_id,
        name: x.id,
        detail: x.subject,
        value: x.status === 'open' ? '待处理' : '等待回复',
      })),
    },
    {
      name: '即将到期',
      path: '/vps',
      labels: ['实例名称', '所在地域', '到期时间'],
      action: '管理',
      permission: 'vps.list',
      count: soon.value.length,
      rows: soon.value
        .slice(0, 5)
        .map((x) => ({
          id: x.id,
          user: x.user_id,
          name: x.name || x.id,
          detail: x.region,
          value: date(x.expire_at),
        })),
    },
  ].filter((q) => hasPermission(q.permission)),
);
const selected = computed(() => queues.value[queue.value]);
function detailUrl(id) {
  const path = buildAdminUrl(selected.value.path);
  return selected.value.path === '/tickets' ? path + '/' + id : { path, query: { id } };
}
function data(offset) {
  const n = period.value;
  if (metric.value === 2) {
    const format = n === 6 ? 'YYYY-MM' : 'YYYY-MM-DD';
    const counts = new Map();
    const now = Date.now();
    for (const server of servers.value) {
      if (!server.expire_at) continue;
      const date = dayjs(server.expire_at);
      if (!date.isValid() || date.valueOf() < now) continue;
      const key = date.format(format);
      counts.set(key, (counts.get(key) || 0) + 1);
    }
    return Array.from({ length: n }, (_, i) => {
      const key = dayjs()
        .add(i, n === 6 ? 'month' : 'day')
        .format(format);
      return { label: n === 6 ? key : key.slice(5).replace('-', '/'), value: counts.get(key) || 0 };
    });
  }
  // Reports are in cents. Order DTOs already contain yuan.
  const source = n === 6 ? monthly.value : daily.value;
  return source
    .slice(-n - offset, offset ? -offset : undefined)
    .map((x) => ({ label: n === 6 ? x.date : x.date.slice(5).replace('-', '/'), value: x.amount / 100 }));
}
const emptyChart = computed(
  () =>
    !loading.value &&
    (metric.value === 1
      ? !orders.value.length
      : metric.value === 2
        ? !servers.value.length
        : period.value === 6
          ? !monthly.value.length
          : !daily.value.length),
);
let instance, observer;
function paint() {
  if (!instance) return;
  const textStyle = { color: '#65748a', fontSize: 12 },
    revenue = metric.value === 0;
  const items = metric.value === 1 ? [] : data(0);
  const option =
    metric.value === 1
      ? {
          tooltip: { trigger: 'item' },
          legend: { bottom: 0, icon: 'circle', textStyle },
          series: [
            {
              type: 'pie',
              radius: ['43%', '72%'],
              center: ['50%', '44%'],
              label: { show: !mobile.value, formatter: '{b}  {c}' },
              data: group(orders.value, (o) => orderStates[o.status] || o.status),
            },
          ],
        }
      : {
          grid: { top: 46, bottom: 8, left: 3, right: 18, containLabel: true },
          legend: { left: 0, top: 1, itemWidth: 15, itemHeight: 8, itemGap: 24, textStyle },
          tooltip: {
            trigger: 'axis',
            confine: true,
            valueFormatter: (v) => (revenue ? currency(v) : v + ' 台'),
          },
          xAxis: {
            type: 'category',
            boundaryGap: false,
            data: items.map((x) => x.label),
            axisLine: { show: false },
            axisTick: { show: false },
            axisLabel: { ...textStyle, margin: 13, hideOverlap: true },
          },
          yAxis: {
            type: 'value',
            minInterval: 1,
            splitNumber: 4,
            axisLabel: { ...textStyle, formatter: (v) => (revenue ? '¥' : '') + v.toLocaleString() },
            splitLine: { lineStyle: { type: 'dashed', color: '#e6ebf2' } },
          },
          series: (revenue && period.value === 7 && daily.value.length >= 14
            ? [items, data(period.value)]
            : [items]
          ).map((arr, i) => ({
            name: i ? '上一周期' : revenue ? '本期收入' : '到期实例',
            type: 'line',
            data: arr.map((x) => x.value),
            smooth: 0.32,
            showSymbol: period.value !== 30,
            symbolSize: 6,
            symbol: 'emptyCircle',
            itemStyle: { color: i ? '#7dc8bc' : '#1465ed' },
            lineStyle: { type: i ? 'dashed' : 'solid', width: i ? 2 : 2.6 },
            areaStyle: i
              ? undefined
              : {
                  color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
                    { offset: 0, color: 'rgba(20,101,237,.27)' },
                    { offset: 1, color: 'rgba(20,101,237,.01)' },
                  ]),
                },
          })),
        };
  instance.setOption({ ...option, animationDuration: 400 }, true);
}

async function listAll(get) {
  const rows = [];
  while (rows.length < 10000) {
    const { data } = await get({ limit: 500, offset: rows.length });
    const items = data.items || [];
    rows.push(...items);
    if (items.length < 500 || rows.length >= data.total) break;
  }
  return rows;
}
async function refresh() {
  if (loading.value) return;
  loading.value = true;
  try {
    const responses = await Promise.allSettled([
      refreshQueues(),
      getAdminDashboardOverview().then(({ data }) => {
        overview.value = data;
        updated.value = new Date();
      }),
      hasPermission('dashboard.revenue') &&
        getAdminDashboardRevenue({ period: 'month' }).then(({ data }) => (monthly.value = data.items || [])),
      getAdminDashboardVpsStatus().then(({ data }) => (status.value = data.items || [])),
      hasPermission('server.status') && getServerStatus().then(({ data }) => (unit.value = data)),
      hasPermission('order.list') && listAll(listAdminOrders).then((data) => (orders.value = data)),
      hasPermission('vps.list') && listAll(listAdminVps).then((data) => (servers.value = data)),
      hasPermission('user.list') &&
        listAdminUsers({ limit: 1, offset: 0 }).then(({ data }) => (userTotal.value = data.total)),
    ]);
    if (responses.some((x) => x.status === 'rejected')) message.warning('部分运营数据加载失败，请刷新重试');
  } finally {
    loading.value = false;
  }
}
watch([metric, period, mobile, orders, servers, daily, monthly], paint);
onMounted(refresh);
onMounted(async () => {
  try {
    const lib = await import('@/lib/echarts');
    if (!chart.value) return;
    echarts = lib.echarts;
    instance = echarts.init(chart.value);
    paint();
    observer = new ResizeObserver(() => {
      if (
        chart.value?.clientWidth &&
        (instance.getWidth() !== chart.value.clientWidth || instance.getHeight() !== chart.value.clientHeight)
      )
        instance.resize();
    });
    observer.observe(chart.value);
  } catch {
    chartError.value = true;
  }
});
onBeforeUnmount(() => {
  observer?.disconnect();
  instance?.dispose();
});
</script>
<template>
  <div class="overview">
    <div class="page-header">
      <div class="ov-title">
        <h1>运营总览</h1>
        <t-tag theme="primary" variant="light" size="small">{{
          loading ? '更新中' : updated ? '已更新' : '暂无数据'
        }}</t-tag>
      </div>
      <t-space align="center"
        ><span v-if="!mobile && updated" class="subtle"
          >更新于 {{ new Date(updated).toLocaleTimeString('zh-CN', { hour12: false }) }}</span
        ><t-button variant="outline" theme="default" @click="refresh" :loading="loading"
          ><template #icon><RefreshIcon /></template>刷新</t-button
        ></t-space
      >
    </div>
    <div class="ov-kpis">
      <component
        :is="item.to ? 'router-link' : 'div'"
        class="kpi ov-box"
        v-for="(item, i) in cards"
        :key="i"
        :to="item.to"
        :style="{ '--accent': item.color }"
      >
        <div>
          <i><component :is="item.icon" /></i>{{ item.name }}
        </div>
        <strong>{{ item.value }}</strong>
        <small
          >{{ item.note }} <b>{{ item.amount }}</b></small
        >
        <svg v-if="item.line" viewBox="0 0 100 40" preserveAspectRatio="none">
          <title>{{ item.title }}</title>
          <defs>
            <linearGradient :id="'fill' + i" x1="0" y1="0" x2="0" y2="1">
              <stop stop-color="currentColor" stop-opacity=".25" />
              <stop offset="1" stop-color="currentColor" stop-opacity="0" />
            </linearGradient>
          </defs>
          <path :d="item.line + ' L100 40H0Z'" :fill="'url(#fill' + i + ')'" />
          <path :d="item.line" fill="none" stroke="currentColor" stroke-width="1.8" />
        </svg>
      </component>
    </div>
    <div class="ov-panels">
      <section class="ov-box">
        <div class="ov-head">
          <div class="ov-tabs">
            <button
              v-for="(label, i) in ['收入趋势', '订单状态', '到期趋势']"
              :key="i"
              :class="{ on: metric === i }"
              @click="metric = i"
            >
              {{ label }}
            </button>
          </div>
          <t-radio-group
            v-if="metric !== 1"
            v-model="period"
            variant="default-filled"
            theme="button"
            size="small"
            ><t-radio-button
              v-for="n in [7, 30, 6]"
              :disabled="n === 6 && metric === 0 && !hasPermission('dashboard.revenue')"
              :value="n"
              :key="n"
              >{{ metric === 0 ? '近' : '未来' }}{{ n }}{{ n === 6 ? '月' : '天' }}</t-radio-button
            ></t-radio-group
          >
        </div>
        <div v-if="chartError" class="ov-chart">图表暂时无法加载，请刷新重试。</div>
        <div v-else class="ov-chart">
          <div class="ov-chart" v-show="!emptyChart" ref="chart" />
          <t-empty v-if="emptyChart" description="暂无趋势数据" />
        </div>
      </section>
      <section class="ov-box">
        <div class="ov-head">
          <h2>实例分布</h2>
          <t-radio-group
            size="small"
            theme="button"
            variant="default-filled"
            v-model="by"
            :options="hasPermission('vps.list') ? ['地域', '状态'] : ['状态']"
          />
        </div>
        <div class="ov-pie">
          <div class="ov-ring" :style="{ background: ring }">
            <div>
              <b>{{ total }}</b
              >实例总数
            </div>
          </div>
          <div v-if="total" class="ov-legend">
            <div v-for="part in parts" :key="part.name">
              <i :style="{ background: part.itemStyle.color }" />{{ part.name }}<b>{{ part.value }} 台</b
              ><span>{{ ((100 * part.value) / total).toFixed(1) }}%</span>
            </div>
          </div>
        </div>
      </section>

      <section class="ov-box">
        <template v-if="selected">
          <div class="ov-head">
            <div class="ov-tabs">
              <button v-for="(q, i) in queues" :key="q.path" :class="{ on: queue === i }" @click="queue = i">
                {{ q.name }} <em>{{ q.count ?? '—' }}</em>
              </button>
            </div>
            <router-link :to="buildAdminUrl(selected.path)">查看全部 <ChevronRightIcon /></router-link>
          </div>
          <table class="ov-tasks">
            <thead>
              <tr>
                <th>{{ selected.labels[0] }}</th>
                <th>用户</th>
                <th>{{ selected.labels[1] }}</th>
                <th>{{ selected.labels[2] }}</th>
                <th>操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="x in selected.rows" :key="x.id">
                <td>{{ x.name }}</td>
                <td><AdminUserIdentity :id="x.user" /></td>
                <td>{{ x.detail }}</td>
                <td>{{ x.value }}</td>
                <td>
                  <router-link :to="detailUrl(x.id)">{{ selected.action }}</router-link>
                </td>
              </tr>
            </tbody>
          </table>
          <t-empty
            v-if="!loading && !selected.rows?.length"
            :description="selected.rows ? '暂无待办事项' : '暂无可用数据'"
          /> </template
        ><t-empty v-else description="暂无可查看的待办事项" />
      </section>
      <section class="ov-box">
        <div class="ov-head">
          <h2>服务器状态</h2>
          <router-link v-if="hasPermission('probe.list')" :to="buildAdminUrl('/probes')"
            >探针监控 <ChevronRightIcon
          /></router-link>
        </div>
        <template v-if="unit"
          ><div class="ov-host">
            <i />{{ unit.hostname }} · {{ unit.platform }}<b v-if="updated">健康度 {{ score }}</b>
          </div>
          <div class="ov-meter" v-for="([label, value], i) in health" :key="label">
            {{ label
            }}<t-progress :percentage="value" :label="false" :stroke-width="6" :color="colors[i]" /><span
              >{{ value }}%</span
            >
          </div>
          <div class="ov-note" :title="[unit.os, unit.kernel_version].join(' · ')">
            {{ unit.cpu_model }} · {{ unit.cpu_cores }} 核　已运行
            {{ Math.floor((unit.uptime_seconds ?? 0) / 86400) }} 天
            {{ Math.floor((unit.uptime_seconds ?? 0) / 3600) % 24 }} 小时
          </div> </template
        ><t-empty v-else-if="!loading" description="暂无服务器状态" />
      </section>
    </div>

    <section v-if="queues.length || health[2][1] >= 85" class="ov-box ov-alerts">
      <h2>运营提醒</h2>
      <router-link v-for="q in queues" :key="q.path" :to="buildAdminUrl(q.path)"
        ><t-tag
          size="small"
          :theme="q.count == null ? 'default' : q.count >= 10 ? 'danger' : q.count ? 'warning' : 'success'"
          >{{ q.count == null ? '暂无数据' : q.count >= 10 ? '重点关注' : q.count ? '待处理' : '正常' }}</t-tag
        >{{ q.path === '/vps' ? '7 天内到期实例' : q.name }} · {{ q.count ?? '—' }} <ChevronRightIcon
      /></router-link>
      <span v-if="health[2][1] >= 85"
        ><t-tag size="small" theme="danger">重点关注</t-tag>磁盘使用率 {{ health[2][1] }}%</span
      >
    </section>
  </div>
</template>
