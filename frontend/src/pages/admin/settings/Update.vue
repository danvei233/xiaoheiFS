<script setup lang="ts">
import OperationVerify from './OperationVerify.vue'
import { computed, reactive, ref, watch } from 'vue';
import { marked } from 'marked';
import DOMPurify from 'dompurify';
import { useSystemUpdate, type UpdateSettings } from '@/stores/systemUpdate';

import { useAdminAuthStore } from '@/stores/adminAuth';

const identity = useAdminAuthStore();
const store = useSystemUpdate();
const s = computed(() => store.state);
const options = reactive<UpdateSettings>({ source: 'auto', channel: 'release', auto: true });
const source: Record<string,string> = { auto:'自动（优先 CNB）', cnb:'腾讯 CNB', github:'GitHub' };
const states: Record<string,string> = { preparing:'准备更新', download:'下载安装包', verify:'校验文件和签名', extract:'解压程序', backup:'备份并替换程序', restarting:'正在重启，等待服务恢复', restoring:'正在恢复旧版', restored:'已恢复旧版', success:'成功', failed:'失败' };
const format = (value?:string) => value && !value.startsWith('0001') ? new Date(value).toLocaleString() : '暂无';
const size = (n?:number) => n ? (n / 1048576).toFixed(2) + ' MB' : '暂无';
const locked = computed(() => store.busy || store.offline || s.value?.Running || s.value?.Checking);
const notes = computed(() => DOMPurify.sanitize(marked.parse(s.value?.Latest?.Notes || '暂无更新日志', {async:false}), {
  ALLOWED_TAGS: ['p','br','strong','em','del','code','pre','blockquote','ul','ol','li','h1','h2','h3','h4','a','table','th','td','tr','tbody','thead','hr'],
  ALLOWED_ATTR: ['href'], ALLOWED_URI_REGEXP: /^https:\/\//i
}));
watch(() => JSON.stringify(s.value?.Settings), () => Object.assign(options,s.value?.Settings), {immediate:true});
const verified=ref(false), verifyAttempt=ref(0);
const confirm = ref(false), code = ref(''), tag = ref(''), backup = ref('');
const action = ref<'settings'|'install'|'rollback'>('settings');
const title = computed(() => action.value === 'settings' ? '保存更新设置' : (action.value === 'rollback' ? '回滚至 ' : '更新至 ') + tag.value);
function open(a: typeof action.value, version = '', id = '') {
  verified.value=false;code.value='';action.value=a;tag.value=version;backup.value=id;confirm.value=true;
}
async function submit() {
  if (locked.value || !verified.value && !/^\d{6}$/.test(code.value)) return;
  const data= action.value==='settings' ? {settings:{...options}} : {tag:tag.value,backup:backup.value};
  if(await store.run(action.value,{...data,code:code.value}))confirm.value=false; else {verified.value=false;verifyAttempt.value++}
  code.value='';
}
</script>
<template>
  <div v-if="identity.profile?.permissions?.includes('*')" class="page update-page">
    <div class="page-header">
      <div class="page-title">系统更新</div>
      <t-button variant="outline" :loading="s?.Checking" :disabled="locked" @click="store.run('check')">检查更新</t-button>
    </div>
    <t-alert v-if="store.error" theme="error" :message="store.error" />
    <t-alert v-if="store.offline" theme="info" message="正在等待服务恢复，将自动重新连接。请勿重复更新。" />
    <template v-if="s">
      <t-card class="card">
        <div class="overview">
          <div><small>当前版本 · {{ s.Settings.channel === 'beta' ? 'Beta' : 'Release' }}</small><strong>{{ s.Current }}</strong>{{ s.OS }} / {{ s.Arch }}</div>
          <div><small>最新版本</small><strong>{{ s.Latest?.Tag || '暂无' }}</strong>{{ format(s.Latest?.Published) }}</div>
          <div><small>安装包 · {{ size(s.Latest?.Size) }}</small><p>{{ s.Latest?.Sources?.map(x=>source[x]).join(' / ') || '暂无可用下载源' }}</p></div>
          <t-button :disabled="locked || !!s.Blocked || !s.Available || !s.Latest?.Sources?.length" @click="open('install',s.Latest?.Tag)">立即更新</t-button>
        </div>
        <t-alert v-if="s.Blocked" theme="warning" :message="s.Blocked" />
        <t-alert v-if="s.Hint" theme="info" :message="s.Hint" />
        <section v-if="s.Job && (s.Running || s.Job.Error || s.Job.State==='restarting')">
          <p>{{ states[s.Job.State] }} · {{ s.Job.To }} {{ source[s.Job.Source] }}</p>
          <t-progress v-if="s.Job.State==='download' && s.Total" :percentage="Math.min(100,Math.floor(s.Received*100/s.Total))" />
          <t-alert v-if="s.Job.Error" theme="warning" :message="s.Job.Error" />
        </section>
      </t-card>
      <div class="grid">
        <t-card title="更新设置" class="card">
          <t-form label-align="top" :data="options">
            <t-form-item label="更新源"><t-select v-model="options.source" :options="Object.entries(source).map(([value,label])=>({value,label}))" /></t-form-item>
            <t-form-item label="更新渠道">
              <t-radio-group v-model="options.channel" variant="default-filled">
                <t-radio-button value="release">Release 正式版</t-radio-button><t-radio-button value="beta">Beta 测试版</t-radio-button>
              </t-radio-group>
            </t-form-item>
            <t-form-item><t-switch v-model="options.auto" /><span>启动时及每 6 小时自动检查</span></t-form-item>
            <t-button :disabled="locked" @click="open('settings')">保存设置</t-button>
          </t-form>
          <p>只检查，不自动安装或降级。所有安装包必须通过签名校验。</p>
          <small>上次检测 · {{ format(s.Checked) }}</small>
          <div class="row" v-for="item in s.Sources" :key="item.Name">
            {{ source[item.Name] }}<t-tag :theme="item.OK?'success':'warning'">{{ item.OK?'已连接':item.Error }} · {{ item.Millis }} ms</t-tag>
          </div>
        </t-card>
        <t-card title="更新日志" class="card"><article class="notes" v-html="notes" /></t-card>
      </div>
      <t-card title="更新历史" class="card">
        <t-empty v-if="!s.History.length" description="暂无更新记录" />
        <div class="row" v-for="job in s.History" :key="job.ID">
          <div>{{ job.Rollback?'回滚':'更新' }} · {{ job.From }} → {{ job.To }}
            <small>{{ format(job.Started) }} · 管理员 #{{ job.Admin }} {{ source[job.Source] || '' }}</small>
            <small v-if="job.Error">{{ job.Error }}</small>
          </div>
          <t-tag>{{ states[job.State] }}</t-tag>
          <t-button v-if="s.Rollbacks?.some(x=>x.ID===job.ID)" size="small" variant="outline" :disabled="locked || !!s.Blocked" @click="open('rollback',job.From,job.ID)">回滚到 {{ job.From }}</t-button>
        </div>
      </t-card>
    </template>
    <t-dialog v-model:visible="confirm" width="min(440px,94vw)" :header="title" :confirm-btn="{loading:store.busy,disabled:locked || !verified && !/^\d{6}$/.test(code)}" @confirm="submit" @close="code=''">
      <p v-if="action!=='settings'">操作将短暂中断服务。请先备份数据库并确认迁移兼容。回滚只恢复程序和内置前端，不会还原数据库。</p>
      <OperationVerify v-if="confirm" :key="verifyAttempt" v-model="code" v-model:verified="verified" />
    </t-dialog>
  </div>
  <t-alert v-else theme="warning" message="仅主管理员可进行系统更新" />
</template>
<style scoped>
.update-page{display:grid;gap:16px;color:var(--td-text-color-primary);grid-template-columns:minmax(0,1fr)}
.update-page .card{margin:0;min-width:0}
.card p{margin:12px 0;line-height:1.65}
.card :deep(.t-form-item){margin-bottom:20px}
.grid,.overview{display:grid;gap:20px;grid-template-columns:minmax(290px,1fr) minmax(0,1.6fr)}
.overview{grid-template-columns:repeat(3,minmax(0,1fr)) auto;align-items:center}
strong{display:block;font-size:24px;margin:6px 0;overflow-wrap:anywhere}
small{display:block;color:var(--td-text-color-secondary);font-size:13px}
.row{display:flex;align-items:center;gap:12px;justify-content:space-between;padding:14px 0;border-bottom:1px solid var(--td-component-stroke);flex-wrap:wrap}
.notes{max-height:480px;overflow:auto;overflow-wrap:anywhere;line-height:1.75}
.notes :deep(pre){white-space:pre-wrap}
.notes :deep(a){color:var(--td-brand-color)}
.update-page :deep(.t-switch){margin-right:10px}
.update-page :deep(.t-alert){margin-top:12px}
@media(max-width:900px){.grid{grid-template-columns:minmax(0,1fr)}.overview{grid-template-columns:1fr 1fr}}
@media(max-width:480px){.overview{grid-template-columns:minmax(0,1fr)}}
@media(max-width:640px){.update-page>.page-header{display:grid;grid-template-columns:1fr auto;align-items:center;text-align:left;gap:6px}}
</style>
