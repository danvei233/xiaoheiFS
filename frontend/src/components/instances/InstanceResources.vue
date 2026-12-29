<script setup>
import { mappingPayload, portProtocols, protocolLabel } from './portProtocols';
import { mappedAddress } from './telemetry';
import InfoHint from '@/components/InfoHint.vue';
import { computed, ref, onMounted, onBeforeUnmount } from 'vue';
import TButton from 'tdesign-vue-next/es/button/index.mjs';
import TDialog from 'tdesign-vue-next/es/dialog/index.mjs';
import TInput from 'tdesign-vue-next/es/input/index.mjs';
import { AddIcon, SearchIcon } from 'tdesign-icons-vue-next';

import { message } from '@/ui/feedback';
import { INPUT_LIMITS } from '@/constants/inputLimits';
import { formatTime } from './instance';
import {
  getVpsSnapshots,
  createVpsSnapshot,
  deleteVpsSnapshot,
  restoreVpsSnapshot,
  getVpsBackups,
  createVpsBackup,
  deleteVpsBackup,
  restoreVpsBackup,
  getVpsFirewallRules,
  addVpsFirewallRule,
  deleteVpsFirewallRule,
  getVpsPortMappings,
  getVpsPortCandidates,
  addVpsPortMapping,
  deleteVpsPortMapping,
} from '@/services/user';
const props = defineProps(['v', 'kind', 'title', 'logs', 'create']);
const emit = defineEmits(['submitted','uncertain']);
const k = props.kind,
  fw = k === 'firewall',
  ports = k === 'port_mapping',
  disk = ['snapshot', 'backup'].includes(k),
  id = props.v.id;
const records = ref([]),
  loading = ref(false),
  saving = ref(false),
  failure = ref('');
const query = ref(''),
  dialog = ref(''),
  row = ref({}),
  error = ref('');
const protocols = computed(() => portProtocols(props.v.capabilities?.automation?.port_mapping_protocols));
const fields = computed(() => fw
  ? ['方向', '协议', '策略', '端口', 'IP 地址', '优先级']
  : ports
    ? ['服务名称', '外网地址', '外网端口', '内网端口', ...(protocols.value.length ? ['协议'] : []), '类型']
    : disk
      ? [props.title + ' ID', '名称', '状态', '创建时间']
      : ['操作内容', '操作时间']);
const snapshotBackupStateMeta = (state) => {
  switch (Number(state)) {
    case 1:
      return { label: '创建中', badge: 'processing' };
    case 2:
      return { label: '创建成功', badge: 'success' };
    case 3:
      return { label: '创建失败', badge: 'error' };
    case 4:
      return { label: '恢复中', badge: 'processing' };
    case 5:
      return { label: '删除中', badge: 'warning' };
    default:
      return { label: '未知', badge: 'default' };
  }
};

const normalizeFirewallRule = (item) => ({
  id: item.id ?? item.ID ?? item.rule_id ?? item.RuleID ?? item.firewall_id ?? item.FirewallID,
  direction: item.direction ?? item.Direction ?? '',
  protocol: item.protocol ?? item.Protocol ?? '',
  port: item.port ?? item.Port ?? item.start_port ?? item.StartPort ?? '',
  ip: item.ip ?? item.IP ?? item.start_ip ?? item.StartIP ?? '',
  method: item.method ?? item.Method ?? '',
  priority: item.priority ?? item.Priority ?? 0,
  raw: item,
});

const normalizePortMapping = (item) => ({
  id: item.id ?? item.ID ?? item.port_id ?? item.PortID,
  name: item.name ?? item.Name ?? item.remark ?? '',
  protocol: item.protocol ?? item.Protocol,
  sport: item.sport ?? item.Sport ?? item.source_port ?? item.SourcePort ?? '',
  dport: item.dport ?? item.Dport ?? item.target_port ?? item.TargetPort ?? '',
  api_url: item.api_url ?? item.apiUrl ?? item.ApiUrl ?? '',
  sys: item.sys ?? item.Sys ?? 0,
  raw: item,
});

const isProtectedPortMapping = (record) => {
  const rawName = String(record?.name ?? '').trim();
  if (!rawName) return false;
  const normalizedName = rawName.toLowerCase();
  return normalizedName === 'ssh' || rawName === '远程桌面';
};

const normalizeSnapshotItem = (item) => {
  const id =
    item.id ??
    item.ID ??
    item.snapshot_id ??
    item.snapshotId ??
    item.sid ??
    item.SID ??
    item.virtuals_id ??
    item.virtualsId;
  const state = item.state ?? item.State ?? 0;
  const stateMeta = snapshotBackupStateMeta(state);
  return {
    id,
    name: item.name ?? item.Name ?? (id ? `snapshot-${id}` : 'snapshot'),
    state,
    state_label: stateMeta.label,
    state_badge: stateMeta.badge,
    created_at: item.created_at ?? item.create_time ?? item.createdAt ?? item.createTime ?? '',
    raw: item,
  };
};

const normalizeBackupItem = (item) => {
  const id =
    item.id ??
    item.ID ??
    item.backup_id ??
    item.backupId ??
    item.bid ??
    item.BID ??
    item.virtuals_id ??
    item.virtualsId;
  const state = item.state ?? item.State ?? 0;
  const stateMeta = snapshotBackupStateMeta(state);
  return {
    id,
    name: item.name ?? item.Name ?? (id ? `backup-${id}` : 'backup'),
    state,
    state_label: stateMeta.label,
    state_badge: stateMeta.badge,
    created_at: item.created_at ?? item.create_time ?? item.createdAt ?? item.createTime ?? '',
    raw: item,
  };
};

const operations = {
  firewall: [getVpsFirewallRules, normalizeFirewallRule, addVpsFirewallRule, deleteVpsFirewallRule],
  port_mapping: [getVpsPortMappings, normalizePortMapping, addVpsPortMapping, deleteVpsPortMapping],
  backup: [getVpsBackups, normalizeBackupItem, createVpsBackup, deleteVpsBackup, restoreVpsBackup],
  snapshot: [
    getVpsSnapshots,
    normalizeSnapshotItem,
    createVpsSnapshot,
    deleteVpsSnapshot,
    restoreVpsSnapshot,
  ],
};
const [list, normalize, createResource, remove, restore] = operations[k] || [];
function readOnly(r) {
  return props.v.locked || !r.id || (ports && (Number(r.sys) === 2 || isProtectedPortMapping(r)));
}
function cells(r) {
  if (fw)
    return [
      r.direction === 'In' ? '入站' : r.direction === 'Out' ? '出站' : r.direction,
      String(r.protocol).toUpperCase(),
      r.method === 'allowed' ? '允许' : r.method === 'denied' ? '拒绝' : r.method,
      r.port,
      r.ip,
      r.priority,
    ];
  if (ports)
    return [
      r.name || '未命名',
      mappedAddress(r.api_url, props.v.ip, r.sport),
      r.sport,
      r.dport,
      ...(protocols.value.length ? [protocolLabel(r.protocol)] : []),
      Number(r.sys) === 2 ? '系统创建' : '自定义',
    ];
  if (disk) return [r.id, r.name, r.state_label, formatTime(r.created_at)];
  return [r.name, formatTime(r.time)];
}
const rows = computed(() =>
  (k === 'logs' ? props.logs : records.value)
    .map((r) => ({ r, values: cells(r) }))
    .filter((x) => x.values.join(' ').toLowerCase().includes(query.value.trim().toLowerCase())),
);
async function reload() {
  if (!list) return;
  loading.value = true;
  failure.value = '';
  try {
    const res = await list(id);
    const data = res.data?.items ?? res.data?.data ?? res.data;
    records.value = Array.isArray(data) ? data.map(normalize) : [];
    if (fw) records.value.sort((a, b) => a.priority - b.priority);
  } catch (err) {
    failure.value = '资源列表加载失败，请点击刷新重试。';
  } finally {
    loading.value = false;
  }
}
const portCandidates = ref([]);
let timer,
  version = 0;
function searchPorts(keywords = '') {
  clearTimeout(timer);
  const current = ++version;
  timer = setTimeout(async () => {
    try {
      const res = await getVpsPortCandidates(id, { keywords });
      const items = res.data?.data ?? res.data;
      if (current === version) portCandidates.value = Array.isArray(items) ? items : [];
    } catch {
      if (current === version) portCandidates.value = [];
    }
  }, 300);
}
onBeforeUnmount(() => clearTimeout(timer));
onMounted(() => {
  reload();
  if (props.create && disk && !props.v.locked) open('创建');
});
function open(a, r) {
  error.value = '';
  row.value =
    r ||
    (fw
      ? { direction: 'In', protocol: 'tcp', method: 'allowed', port: '', priority: 100, ip: '0.0.0.0' }
      : { name: '', sport: '', dport: '', protocol: protocols.value[0] });
  if (ports && a === '添加') {
    portCandidates.value = [];
    searchPorts();
  }
  dialog.value = a;
}

async function save() {
  if (props.v.locked || saving.value) return;
  const action = dialog.value,
    item = row.value;
  if (action === '添加') {
    if (fw && (!item.port.trim() || !item.ip.trim())) {
      error.value = '请输入端口和 IP 地址';
      return;
    }
    if (ports) {
      if (item.protocol ? !protocols.value.includes(item.protocol) : protocols.value.length > 0) {
        error.value = '可用协议已变化，请重新打开添加窗口';
        return;
      }
      const valid = (value) => /^[0-9]+$/.test(value) && Number(value) >= 1 && Number(value) <= 65535;
      if (!valid(item.dport.trim())) {
        error.value = '内网端口请输入 1 到 65535 的整数';
        return;
      }
      if (item.sport.trim() && !valid(item.sport.trim())) {
        error.value = '外网端口请输入 1 到 65535 的整数，或留空自动分配';
        return;
      }
    }
  }
  saving.value = true;
  error.value = '';
  try {
    if (action === '删除') await remove(id, item.id);
    else if (action === '恢复') await restore(id, item.id);
    else if (disk) await createResource(id);
    else if (fw) await createResource(id, { ...item, priority: Number(item.priority) });
    else await createResource(id, mappingPayload(item));
    emit('submitted', action + props.title);
    message.success(action + props.title + '请求已提交');
    query.value = dialog.value = '';
    await reload();
  } catch (err) {
    emit('uncertain');
  } finally {
    saving.value = false;
  }
}
defineExpose({ reload });
</script>
<template>
  <section class="yc-card">
    <div class="yc-title">
      <h2>
        {{ title }} <small>{{ rows.length }} 条</small>
        <InfoHint v-if="failure" warning label="资源加载异常说明" :text="failure" />
        <InfoHint v-else-if="!list" label="操作记录说明" text="显示实例创建时间和本次访问提交的操作。" />
      </h2>
      <router-link class="yc-link" :to="disk ? '/tutorials/backup' : '/console/tickets?new=1&vps=' + v.id">{{
        disk ? '备份指南' : '提交工单'
      }}</router-link>
    </div>
    <div class="yc-tools">
      <TButton v-if="k !== 'logs'" :disabled="v.locked" @click="open(disk ? '创建' : '添加')"
        ><AddIcon />{{ disk ? '创建' : '添加' }}{{ fw ? '规则' : title }}</TButton
      >
      <TInput v-model="query" clearable :placeholder="ports ? '搜索服务、地址或端口' : '搜索' + title"
        ><template #prefix-icon><SearchIcon /></template
      ></TInput>
      <button v-if="list" class="yc-link" :disabled="loading" @click="reload">刷新</button>
    </div>
    <div v-if="loading" class="yc-empty">加载中…</div>
    <div v-else class="yc-overflow">
      <table class="vr-table">
        <thead>
          <tr>
            <th v-for="f in fields" :key="f">{{ f }}</th>
            <th v-if="k !== 'logs'">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="({ r, values }, i) in rows" :key="r.id || i">
            <td v-for="(value, j) in values" :key="j" :data-label="fields[j]">
              <span :class="fw && j === 2 ? (r.method === 'allowed' ? 'yc-green' : 'yc-orange') : ''">{{
                value
              }}</span>
            </td>
            <td v-if="k !== 'logs'" data-label="操作">
              <span v-if="readOnly(r)">只读</span
              ><span v-else>
                <button class="yc-link" v-if="disk" @click="open('恢复', r)">恢复</button>
                <button class="yc-link" @click="open('删除', r)">删除</button></span
              >
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="!loading && !failure && !rows.length" class="yc-empty">
      {{ query ? '没有匹配的记录' : '暂无' + title }}
    </div>
    <TDialog
      :visible="!!dialog"
      :header="dialog + title + (fw ? '规则' : '')"
      :confirm-loading="saving"
      :confirm-btn="'确认' + dialog"
      @close="dialog = ''"
      @confirm="save"
    >
      <div class="yc-form" v-if="dialog === '添加'">
        <template v-if="fw">
          <label
            >方向<select v-model="row.direction">
              <option value="In">入站</option>
              <option value="Out">出站</option>
            </select></label
          >
          <label
            >协议<select v-model="row.protocol">
              <option value="tcp">TCP</option>
              <option value="udp">UDP</option>
              <option value="all">全部</option>
            </select></label
          >
          <label
            >策略<select v-model="row.method">
              <option value="allowed">允许</option>
              <option value="denied">拒绝</option>
            </select></label
          >
          <label>端口<TInput v-model="row.port" placeholder="22 或 8000-8080" /></label>
          <label>IPv4 地址或网段<TInput v-model="row.ip" /></label>
          <label>优先级<t-input-number v-model="row.priority" :min="1" :max="65535" /></label>
        </template>
        <template v-else>
          <label
            >服务名称<TInput
              v-model="row.name"
              :maxlength="INPUT_LIMITS.PORT_MAPPING_NAME"
              placeholder="可选"
          /></label>
          <label v-if="protocols.length">协议
            <select v-model="row.protocol" aria-label="端口协议">
              <option v-for="protocol in protocols" :key="protocol" :value="protocol">{{ protocolLabel(protocol) }}</option>
            </select>
          </label>
          <label
            >外网端口<TInput v-model="row.sport" placeholder="留空自动分配" @change="searchPorts"
          /></label>
          <div class="port-list" v-if="portCandidates.length">
            可用端口
            <button
              v-for="item in portCandidates"
              :key="item"
              class="yc-link"
              @click="row.sport = String(item)"
            >
              {{ item }}
            </button>
          </div>
          <label>内网端口<TInput v-model="row.dport" placeholder="实例内部服务端口" /></label>
        </template>
      </div>
      <div v-else-if="dialog" class="yc-form">
        <b>{{ v.name }} · {{ dialog === '创建' ? v.system : cells(row).join(' / ') }}</b>
        {{
          dialog === '恢复'
            ? '将用此' + title + '覆盖当前数据，操作不可撤销。'
            : dialog === '删除'
              ? '删除后无法撤销。'
              : '确认创建此实例的' + title + '吗？'
        }}
      </div>
      <div v-if="error" role="alert" class="yc-orange">{{ error }}</div>
    </TDialog>
  </section>
</template>
<style scoped>
.port-list {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  max-height: 110px;
  overflow: auto;
}
.port-list button {
  margin: 0 5px;
  color: var(--td-brand-color);
  border: 0;
  cursor: pointer;
  background: none;
}
small {
  color: #758097;
  font-size: 13px;
  font-weight: 400;
  margin-left: 8px;
}
button + button {
  margin-left: 18px;
}
@media (max-width: 800px) {
  .yc .vr-table :is(tbody, tr, td) {
    display: block;
    white-space: normal;
  }
  .yc .vr-table thead {
    display: none;
  }
  .yc .vr-table tr {
    border-top: 1px solid var(--line);
    padding: 10px 0;
  }
  .yc .vr-table td {
    display: flex;
    justify-content: space-between;
    gap: 14px;
    border: 0;
    padding: 4px 0;
    text-align: right;
  }
  .vr-table td:before {
    content: attr(data-label);
    color: #707d92;
    flex: none;
  }
}
</style>
