<template>
  <div class="page tasks">
    <div class="page-header">
      <div class="page-title">自动化任务<InfoHint label="任务说明" text="核对只查询上游执行结果，不会重新提交操作。耗时从创建时算起，包含排队时间。" /></div>
      <div class="page-header-actions">
        <t-button theme="default" variant="outline" :loading="loading" @click="fetchRows()">
          <template #icon><RefreshIcon /></template>刷新
        </t-button>
      </div>
    </div>
    <ProTable :columns="columns" :data-source="rows" row-key="uid" :loading="loading" :cards="!screens.lg"
      :pagination="pager" @change="changePage">
      <template #before>
        <form class="filters" @submit.prevent="search">
          <t-select v-model="filters.kind" placeholder="任务类型" :options="kinds" clearable @change="search" />
          <t-select v-model="filters.status" placeholder="执行状态" :options="states" clearable @change="search" />
          <t-input v-for="(label,key) in ids" :key="key" v-model="filters[key]" :placeholder="label" clearable />
          <div class="controls"><t-button type="submit">查询</t-button>
            <t-button theme="default" variant="outline" @click="reset">重置</t-button></div>
        </form>
      </template>
      <template #bodyCell="{column,record:r}">
        <div v-if="column.key==='action'" class="operation">{{ taskNames[r.action] || r.action }}<small>{{ kindName(r) }} #{{ r.id }}</small></div>
        <AdminUserIdentity v-else-if="column.key==='user_id'" :id="r.user_id" />
        <div v-else-if="column.key==='vps_id'">实例 {{ r.vps_id || '—' }}<small>订单 {{ r.order_id || '—' }}</small></div>
        <div v-else-if="column.key==='upstream_task_id'">
          {{ r.upstream_task_id }}<InfoHint v-if="r.controller || r.request_id" label="查看主控与请求号" :text="trace(r)" />
        </div>
        <div v-else-if="column.key==='status'">
          <t-tag :theme="taskStates[r.status]?.[1]" variant="light">{{ taskStates[r.status]?.[0] || r.status }}</t-tag>
          <small v-if="r.last_error">{{ r.last_error }}</small>
        </div>
        <div v-else-if="column.key==='created_at'">{{ date(r.created_at) }}<small>{{ duration(r) }} · {{ r.attempts }} 次检查</small></div>
        <template v-else-if="column.key==='controls'">
          <t-link v-if="canCheck(r)" theme="primary" :disabled="!!busy" @click="recheck(r)">重新核对</t-link>
          <span v-else>—</span>
        </template>
      </template>
      <template #mobile>
        <article v-for="r in rows" :key="r.uid">
          <header><strong>{{ taskNames[r.action] || r.action }}</strong>
            <t-tag :theme="taskStates[r.status]?.[1]" variant="light">{{ taskStates[r.status]?.[0] || r.status }}</t-tag></header>
          <small>{{ kindName(r) }} #{{ r.id }} · {{ date(r.created_at) }}</small>
          <div class="owner"><AdminUserIdentity :id="r.user_id"/><span>实例 {{ r.vps_id || '—' }} · 订单 {{ r.order_id || '—' }}</span></div>
          <small>上游任务 {{ r.upstream_task_id }}<InfoHint v-if="r.controller || r.request_id" label="查看主控与请求号" :text="trace(r)" /> · {{ r.attempts }} 次检查 · {{ duration(r) }}</small>
          <footer v-if="r.last_error || canCheck(r)"><span>{{ r.last_error }}</span>
            <t-link v-if="canCheck(r)" theme="primary" :disabled="!!busy" @click="recheck(r)">重新核对</t-link></footer>
        </article>
      </template>
    </ProTable>
  </div>
</template>

<script setup>
import { inject, onMounted, onBeforeUnmount, reactive, ref } from 'vue';
import { RefreshIcon } from 'tdesign-icons-vue-next';
import dayjs from 'dayjs';
import { message, useBreakpoints } from '@/ui/feedback';
import ProTable from '@/components/ProTable.vue';
import InfoHint from '@/components/InfoHint.vue';
import AdminUserIdentity from '@/components/AdminUserIdentity.vue';
import { taskNames, taskStates, taskKey, taskActive } from '@/components/instances/taskStatus';
import { listAutomationTasks, recheckAutomationTask } from '@/services/admin';

const { hasPermission } = inject('adminConsole');
const screens = useBreakpoints();
const columns = [
  ['任务', 'action', 138], ['用户','user_id',166], ['关联对象', 'vps_id',114],
  ['上游任务 ID','upstream_task_id',136], ['执行状态','status',192],
  ['创建时间 / 耗时','created_at',178], ['操作','controls',102],
].map(([title,key,width])=>({title,key,dataIndex:key,width}));
const kinds = [{label:'订单开通',value:'provision'},{label:'订单改配',value:'resize'},{label:'实例操作',value:'operation'}];
const states = Object.entries(taskStates).map(([value,[label]])=>({value,label}));
const ids = { vps_id:'实例 ID', order_id:'订单 ID', user_id:'用户 ID' };
const trace = r => [r.controller && '主控 '+r.controller, r.request_id && '请求号 '+r.request_id].filter(Boolean).join(' · ');
const kindName = r => kinds.find(k=>k.value===r.kind)?.label;
const date = time => dayjs(time).format('YYYY-MM-DD HH:mm:ss');
function duration(r) {
  const end = taskActive(r) ? Date.now() : Date.parse(r.updated_at);
  const seconds = Math.max(0,Math.floor((end-Date.parse(r.created_at))/1000));
  if (seconds<60) return seconds+' 秒';
  if (seconds<3600) return Math.floor(seconds/60)+' 分 '+seconds%60+' 秒';
  return Math.floor(seconds/3600)+' 小时 '+Math.floor(seconds%3600/60)+' 分';
}
const filters=ref({}),rows=ref([]),busy=ref(''),loading=ref(false);
const pager=reactive({current:1,pageSize:20,total:0,showSizeChanger:true});
let params={},request=0,timer;
async function fetchRows(silent=false) {
  const current=++request;
  if(!silent) loading.value=true;
  try {
    const {data}=await listAutomationTasks({...params,limit:pager.pageSize,offset:(pager.current-1)*pager.pageSize});
    if(current!==request) return;
    rows.value=(data.items||[]).map(row=>({...row,uid:taskKey(row),upstream_task_id:row.upstream_task_id||'—'}));
    pager.total=data.total;
  } catch {
    if(!silent) message.error('读取任务失败，请稍后重试');
  } finally { if(current===request) loading.value=false; }
}
function search(){
  const next={};
  for(const [key,value] of Object.entries(filters.value)){
    if(!value) continue;
    if(key in ids && !/^[1-9]\d*$/.test(value)) return message.warning('请输入正确的'+ids[key]);
    next[key]=value;
  }
  params=next;
  pager.current=1;
  fetchRows();
}
function reset(){filters.value={};search();}
function changePage({current,pageSize}){Object.assign(pager,{current,pageSize});fetchRows();}
function canCheck(r){return hasPermission('vps.update') && ['verifying','unknown'].includes(r.status);}
async function recheck(row){
  if(busy.value) return;
  busy.value=row.uid;
  try {
    await recheckAutomationTask(row.kind,row.id);
    message.success('已安排核对');
    await fetchRows(true);
  } catch {message.error('未能安排核对，请刷新任务状态');}
  finally {busy.value='';}
}
onMounted(()=>{
  fetchRows();
  timer=setInterval(()=>{if(!document.hidden && !loading.value && rows.value.some(taskActive)) fetchRows(true);},8000);
});
onBeforeUnmount(()=>{request++;clearInterval(timer);});
</script>

<style scoped>
.filters{display:grid;grid-template-columns:repeat(2,minmax(115px,160px)) repeat(3,minmax(94px,134px)) auto;gap:10px;margin-bottom:18px}
.controls,article header,article footer,.owner{display:flex;gap:10px;align-items:center}
.tasks small{display:block;color:#66758b;font-size:12px;line-height:1.55;margin-top:4px;overflow-wrap:anywhere}
.tasks article{border-bottom:1px solid #e7ebf1;padding:16px 0;font-size:14px}
article header,article footer,.owner{justify-content:space-between}
.owner,article footer{margin-top:12px;flex-wrap:wrap;font-size:13px}
article footer{color:#647287}
@media(max-width:1180px){.filters{grid-template-columns:repeat(3,minmax(0,1fr))}}
@media(max-width:680px){.filters{grid-template-columns:repeat(2,minmax(0,1fr));gap:8px}.controls>*{flex:1;min-width:0;padding-inline:4px}}
</style>
