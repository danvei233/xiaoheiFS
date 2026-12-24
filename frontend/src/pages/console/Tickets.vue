<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import dayjs from 'dayjs';
import { FilterIcon, SearchIcon, AddIcon, RefreshIcon } from 'tdesign-icons-vue-next';
import { listTickets, getTicketDetail, listVps, createTicket } from '@/services/user';
import type { Ticket, VPSInstance } from '@/services/types';
import { INPUT_LIMITS } from '@/constants/inputLimits';
import { message } from '@/ui/feedback';
import { vpsSpec } from '@/utils/vpsSpec';

const route = useRoute();
const router = useRouter();
const labels: Record<string, string> = {
  open: '已提交',
  waiting_user: '待我回复',
  waiting_admin: '待客服回复',
  closed: '已关闭',
};
const stats = [['', '全部工单'], ...Object.entries(labels)];
const ranges = [
  [1, '今天'],
  [7, '近 7 天'],
  [30, '近 30 天'],
  [0, '全部'],
] as const;
const tickets = ref<Ticket[]>([]);
const loading = ref(false);
const failed = ref(false);
const keyword = ref('');
const status = ref('');
const filters = ref(false);
const duration = ref(0);
const start = ref('');
const end = ref('');
const index = ref(1);
const pageSize = ref(10);
const resourceNames = ref<Record<number, string>>({});
const date = (time?: string, short = false) =>
  time ? dayjs(time).format(short ? 'YYYY-MM-DD' : 'YYYY-MM-DD HH:mm') : '—';

const candidates = computed(() =>
  tickets.value.filter((ticket) => {
    const day = date(ticket.created_at, true);
    return (
      (!status.value ||
        (status.value === 'active' ? ticket.status !== 'closed' : ticket.status === status.value)) &&
      (!start.value || day >= start.value) &&
      (!end.value || day <= end.value)
    );
  }),
);
const filtered = computed(() => {
  const q = keyword.value.trim().toLowerCase();
  if (!q) return candidates.value;
  return candidates.value.filter((t) =>
    [`#${t.id}`, t.subject, resourceNames.value[t.id]].join(' ').toLowerCase().includes(q),
  );
});
const visible = computed(() =>
  filtered.value.slice((index.value - 1) * pageSize.value, index.value * pageSize.value),
);
watch([keyword, status, start, end, pageSize], () => {
  index.value = 1;
});
function setRange(n: number) {
  duration.value = n;
  start.value = n
    ? dayjs()
        .subtract(n - 1, 'day')
        .format('YYYY-MM-DD')
    : '';
  end.value = n ? dayjs().format('YYYY-MM-DD') : '';
}
function reset() {
  setRange(0);
  status.value = '';
  keyword.value = '';
}

// User ticket lists support status and pagination only. Apply date and text filters across all pages.
let generation = 0;
onBeforeUnmount(() => {
  generation++;
});
async function refresh() {
  const id = ++generation;
  loading.value = true;
  failed.value = false;
  const rows: Ticket[] = [];
  try {
    while (id === generation) {
      const { data } = await listTickets({ limit: 100, offset: rows.length });
      if (!data.items?.length) break;
      rows.push(...data.items);
      if (rows.length >= (data.total ?? rows.length)) break;
    }
    if (id !== generation) return;
    index.value = 1;
    resourceNames.value = {};
    tickets.value = rows;
  } catch {
    if (id === generation) failed.value = true;
  } finally {
    if (id === generation) loading.value = false;
  }
}
onMounted(refresh);

// The list returns resource counts. Read names only for linked tickets on screen or included in a search.
const searching = ref(false);
const incomplete = ref(false);
watch(
  () => (keyword.value.trim() ? candidates.value : visible.value),
  async (rows, _, onCleanup) => {
    let cancelled = false;
    onCleanup(() => {
      cancelled = true;
    });
    const queue = rows.filter((t) => t.resource_count && resourceNames.value[t.id] === undefined);
    searching.value = !!keyword.value.trim() && !!queue.length;
    incomplete.value = false;
    async function loadNames() {
      while (!cancelled && queue.length) {
        const row = queue.shift();
        try {
          const { data } = await getTicketDetail(row.id);
          if (!cancelled)
            resourceNames.value[row.id] = (data.resources || [])
              .map((r) => r.resource_name || `VPS-${r.resource_id}`)
              .join('、');
        } catch {
          if (!cancelled) incomplete.value = true;
        }
      }
    }
    await Promise.all([loadNames(), loadNames(), loadNames()]);
    if (!cancelled) searching.value = false;
  },
);

const opened = ref(false);
const creating = ref(false);
const subject = ref('');
const content = ref('');
const selected = ref<number[]>([]);
const servers = ref<VPSInstance[]>([]);
const serverFilter = ref('');
const loadingServers = ref(false);
const serversFailed = ref(false);
const options = computed(() =>
  servers.value.map((v) => {
    const access = v.access_info || {};
    const ip = access.remote_ip || access.ip || access.public_ip || access.ipv4 || access.Ip || '';
    const { cpu, memory_gb, disk_gb, bandwidth_mbps } = vpsSpec({ ...v });
    const specs = [
      v.region,
      cpu && cpu + '核',
      memory_gb && memory_gb + 'GB 内存',
      disk_gb && disk_gb + 'GB 硬盘',
      bandwidth_mbps && bandwidth_mbps + 'Mbps',
    ]
      .filter(Boolean)
      .join(' · ');
    return { id: v.id, name: v.name || `VPS-${v.id}`, ip, specs };
  }),
);
const serverMatches = computed(() =>
  options.value.filter((v) =>
    [v.name, v.id, v.ip, v.specs].join(' ').toLowerCase().includes(serverFilter.value.trim().toLowerCase()),
  ),
);
let serverRequest = 0;
async function showCreate() {
  const id = ++serverRequest;
  opened.value = true;
  loadingServers.value = true;
  serversFailed.value = false;
  servers.value = [];
  selected.value = [];
  try {
    const { data } = await listVps();
    if (id !== serverRequest) return;
    servers.value = data.items || [];
    const vpsId = Number(route.query.vps);
    selected.value = servers.value.some((v) => v.id === vpsId) ? [vpsId] : [];
  } catch {
    if (id === serverRequest) serversFailed.value = true;
  } finally {
    if (id === serverRequest) loadingServers.value = false;
  }
}
watch(
  () => route.query.status,
  (value) => {
    status.value =
      typeof value === 'string' && (value === 'active' || Object.keys(labels).includes(value)) ? value : '';
  },
  { immediate: true },
);
watch(
  [() => route.query.new, () => route.query.vps],
  ([create, vps]) => {
    if (create || vps) showCreate();
    else if (opened.value && !creating.value) dismiss();
  },
  { immediate: true },
);
function dismiss() {
  serverRequest++;
  opened.value = false;
  subject.value = content.value = serverFilter.value = '';
  selected.value = [];
  if (route.query.new || route.query.vps) {
    const { new: _, vps, ...query } = route.query;
    router.replace({ path: '/console/tickets', query });
  }
}
async function create() {
  if (creating.value || loadingServers.value || !subject.value.trim() || !content.value.trim()) return;
  creating.value = true;
  try {
    const resources = options.value
      .filter((v) => selected.value.includes(v.id))
      .map((v) => ({ resource_type: 'vps', resource_id: v.id, resource_name: v.name }));
    const { data } = await createTicket({
      subject: subject.value.trim(),
      content: content.value.trim(),
      resources,
    });
    opened.value = false;
    message.success('工单已提交');
    const path = '/console/tickets/' + data.ticket.id;
    if (route.query.new || route.query.vps) await router.replace(path);
    else await router.push(path);
  } catch {
    // The HTTP interceptor reports the error. Keep the draft for a retry.
  } finally {
    creating.value = false;
  }
}
</script>
<template>
  <div class="yc-stack case-list">
    <div class="yc-stats yc-card" aria-label="工单状态">
      <button
        v-for="[s, t] in stats"
        :key="s"
        :class="{ on: s === status }"
        :aria-pressed="s === status"
        @click="status = s"
      >
        <strong>{{ loading || failed ? '—' : tickets.filter((x) => !s || x.status === s).length }}</strong
        >{{ t }}
      </button>
    </div>
    <section class="yc-card">
      <div class="yc-tools case-filter" :class="{ expanded: filters }">
        <button
          class="p-only p-filter"
          :class="{ applied: status || start || end }"
          :aria-expanded="filters"
          @click="filters = !filters"
        >
          <FilterIcon />{{ filters ? '收起' : '筛选' }}
        </button>
        <div class="yc-options">
          <button v-for="[n, t] in ranges" :key="n" :class="{ on: duration === n }" @click="setRange(n)">
            {{ t }}
          </button>
        </div>
        <div class="yc-row">
          <input type="date" aria-label="开始日期" :max="end" v-model="start" @change="duration = -1" />
          至
          <input type="date" aria-label="结束日期" :min="start" v-model="end" @change="duration = -1" />
        </div>

        <TButton @click="showCreate"><AddIcon /> 提交工单</TButton
        ><select v-model="status" aria-label="工单状态">
          <option v-for="[s, t] in [...stats, ['active', '未结工单']]" :key="s" :value="s">
            {{ t }}
          </option></select
        ><TInput clearable v-model="keyword" placeholder="工单号、标题或关联实例"
          ><template #prefix-icon><SearchIcon /></template></TInput
        ><button class="yc-link" @click="reset">重置</button>
      </div>
      <div class="yc-overflow">
        <table class="yc-ticket-table">
          <thead>
            <tr>
              <th>工单号</th>
              <th>问题描述</th>
              <th>状态</th>
              <th>关联实例</th>
              <th>提交时间</th>
              <th>最近更新</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="t in visible" :key="t.id" @click="router.push('/console/tickets/' + t.id)">
              <td>#{{ t.id }}</td>
              <td class="yc-limit">
                <router-link @click.stop :to="'/console/tickets/' + t.id">{{ t.subject }}</router-link>
              </td>
              <td>
                <span class="yc-status" :class="t.status">{{ labels[t.status] || t.status }}</span>
              </td>
              <td class="yc-limit" :title="resourceNames[t.id]">
                {{ resourceNames[t.id] || (t.resource_count ? t.resource_count + ' 个实例' : '—') }}
              </td>
              <td>{{ date(t.created_at) }}</td>
              <td>{{ date(t.updated_at) }}</td>
              <td>
                <router-link @click.stop class="yc-link" :to="'/console/tickets/' + t.id"
                  >查看详情</router-link
                >
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="loading || searching" role="status" class="yc-empty">
        正在加载{{ searching ? '关联实例' : '工单' }}…
      </div>
      <div v-else-if="failed || incomplete" role="alert" class="yc-empty">
        {{ failed ? '获取工单失败' : '部分关联实例未能加载' }}　<button class="yc-link" @click="refresh">
          重试
        </button>
      </div>
      <div class="yc-empty" v-else-if="!filtered.length">
        没有匹配的工单　<button class="yc-link" @click="reset">清空筛选</button>
      </div>
      <div class="yc-record">
        <small
          >共 {{ filtered.length }} 条记录　<button
            class="yc-link"
            aria-label="刷新"
            title="刷新"
            :disabled="loading"
            @click="refresh"
          >
            <RefreshIcon /></button
        ></small>
        <div v-if="filtered.length > 10" class="yc-row">
          <select v-model.number="pageSize" aria-label="每页条数">
            <option v-for="size in [10, 20, 50, 100]" :value="size" :key="size">{{ size }} 条/页</option>
          </select>
          <button :disabled="index === 1" class="yc-link" @click="index--">上一页</button>{{ index }} /
          {{ Math.ceil(filtered.length / pageSize)
          }}<button class="yc-link" :disabled="index * pageSize >= filtered.length" @click="index++">
            下一页
          </button>
        </div>
      </div>
    </section>
  </div>
  <TDialog
    v-model:visible="opened"
    header="提交工单"
    :confirm-btn="{ content: '提交工单', disabled: !subject.trim() || !content.trim() || loadingServers }"
    :confirm-loading="creating"
    :close-btn="!creating"
    :cancel-btn="{ content: '取消', disabled: creating }"
    :close-on-esc-keydown="!creating"
    :close-on-overlay-click="false"
    @confirm="create"
    @close="dismiss"
  >
    <div class="yc-form">
      <label
        >问题标题
        <TInput
          v-model="subject"
          :disabled="creating"
          :maxlength="INPUT_LIMITS.TICKET_SUBJECT"
          placeholder="请简要描述遇到的问题"
        />
      </label>
      <label
        >问题描述
        <textarea
          v-model="content"
          :disabled="creating"
          rows="5"
          :maxlength="INPUT_LIMITS.TICKET_CONTENT"
          placeholder="请描述问题发生的时间、现象与操作步骤，请勿发送密码或密钥"
        ></textarea>
      </label>
      <div>
        关联云服务器（选填）<small v-if="selected.length"> 已选 {{ selected.length }} 台</small>
      </div>
      <div v-if="loadingServers">正在加载实例…</div>
      <div v-else-if="serversFailed">
        实例加载失败　<button class="yc-link" @click="showCreate">重试</button>
      </div>
      <div v-else-if="!options.length">暂无可关联的实例</div>
      <template v-else>
        <TInput v-model="serverFilter" clearable placeholder="搜索实例名称、IP 或地域" />
        <div class="yc-checks">
          <label v-for="v in serverMatches" :key="v.id">
            <input type="checkbox" :disabled="creating" :value="v.id" v-model="selected" />{{ v.name }}　{{
              v.ip
            }}
            <small v-if="v.specs">{{ v.specs }}</small>
          </label>
          <span v-if="!serverMatches.length">没有匹配的实例</span>
        </div>
      </template>
    </div>
  </TDialog>
</template>
<style scoped>
.yc-checks label {
  overflow-wrap: anywhere;
}
.yc-checks small {
  display: block;
  padding-left: 21px;
  color: var(--td-text-color-secondary);
}
.yc-record, .yc-record .yc-row {
  flex-wrap: wrap;
  row-gap: 8px;
}
</style>
