<template>
  <t-dialog v-model:visible="visible" :header="'同步差异 · '+target.name" width="min(920px,96vw)"
    :close-on-overlay-click="false" :close-btn="!writing" :close-on-esc-keydown="!writing">
    <div class="sync-content">
      <div class="controls">
        <t-radio-group v-model="mode" variant="default-filled" :disabled="busy" @change="refresh">
          <t-radio-button value="merge">智能合并</t-radio-button>
          <t-radio-button value="new">只新增</t-radio-button>
          <t-radio-button value="force">优先上游</t-radio-button>
        </t-radio-group>
        <t-button variant="outline" theme="default" :disabled="busy || !scopes.length" @click="refresh">重新计算</t-button>
      </div>
      <t-checkbox-group v-if="!target.line" v-model="scopes" class="scopes" :disabled="busy" @change="refresh">
        <t-checkbox v-for="(name,key) in labels" :key="key" :value="key">{{ name }}</t-checkbox>
      </t-checkbox-group>
      <div class="tip">手动售价始终保留。零价套餐不导入。勾选本地改过的字段会使它恢复跟随上游。</div>
      <t-alert v-if="error" theme="error" :message="error" />
      <div v-else-if="busy && !writing" class="wait"><t-loading text="正在比对本地和上游目录" /></div>
      <div v-else-if="!rows.length" class="wait">{{ scopes.length ? '所选范围内没有差异' : '请至少选择一个同步范围' }}</div>
      <template v-else>
        <div class="summary">
          <span>已选 <b>{{ selected.size }}</b> / {{ available.length }} 项 <small v-if="rows.length>available.length"> · 跳过 {{rows.length-available.length}} 项</small></span>
          <t-button variant="text" size="small" :disabled="busy" @click="reset">恢复推荐</t-button>
        </div>
        <div class="tree">
          <template v-for="node in tree" :key="node.key">
            <div v-if="node.row" class="change" :style="{ '--depth':node.depth }">
              <t-checkbox :checked="selected.has(node.row.key)" :disabled="busy||node.row.disabled" @change="toggle(node.items,Boolean($event))">{{ node.row.field }}</t-checkbox>
              <div class="values"><span>{{ node.row.before || '—' }}</span><span class="arrow">→</span><span>{{ node.row.after || '—' }}</span>
                <small v-if="node.row.reason">{{ node.row.reason }}</small>
              </div>
            </div>
            <div v-else class="group" :class="{root:!node.depth}" :style="{ '--depth':node.depth }">
              <t-checkbox :disabled="busy||!node.items.length" :checked="all(node.items)" :indeterminate="partial(node.items)"
                @change="toggle(node.items,Boolean($event))">{{ node.label }}</t-checkbox>
              <t-button size="small" theme="default" variant="text" @click="fold(node.key)">{{ collapsed.has(node.key) ? '展开' : '收起' }}</t-button>
            </div>
          </template>
        </div>
      </template>
      <t-checkbox v-if="mode==='force'" v-model="confirm" :disabled="busy">确认用所选上游值替换本地设置</t-checkbox>
    </div>
    <template #footer>
      <div class="actions">
        <t-popconfirm v-if="result?.undo && !target.line" content="撤销整个商品类型最近一次同步？新增条目保留并停用，新增镜像仅解除关联。" @confirm="submit('undo')">
          <t-button variant="text" theme="danger" :disabled="busy">撤销上次同步</t-button>
        </t-popconfirm>
        <t-button theme="default" variant="outline" :disabled="writing" @click="visible=false">取消</t-button>
        <t-button :disabled="busy||!selected.size||!!error||(mode==='force'&&!confirm)" :loading="writing" @click="submit('apply')">应用所选 ({{ selected.size }})</t-button>
      </div>
    </template>
  </t-dialog>
</template>
<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { reviewCatalog, type CatalogChange, type CatalogReview } from '@/services/admin'
import { message } from '@/ui/feedback'

const emit = defineEmits(['completed'])
const labels = { regions:'地区', lines:'线路', images:'系统镜像', products:'套餐', prices:'跟价', stock:'库存' }
const visible=ref(false), busy=ref(false), writing=ref(false), confirm=ref(false)
const target=ref({id:0,name:'',line:0})
const scopes=ref<string[]>([]), mode=ref('merge'), error=ref('')
const result=ref<CatalogReview>()
const rows=computed(()=>result.value?.changes || [])
const available=computed(()=>rows.value.filter(r=>!r.disabled))
const selected=ref(new Set<string>()), collapsed=ref(new Set<string>())
const reset=()=>{selected.value=new Set(available.value.filter(r=>r.checked).map(r=>r.key))}
const all=(items:CatalogChange[])=>!!items.length&&items.every(r=>selected.value.has(r.key))
const partial=(items:CatalogChange[])=>!all(items)&&items.some(r=>selected.value.has(r.key))
function toggle(items:CatalogChange[],on:boolean){
  const byKey=new Map(available.value.map(r=>[r.key,r]))
  function add(key:string){
    if(selected.value.has(key)||!byKey.has(key))return
    selected.value.add(key)
    byKey.get(key)?.requires?.forEach(add)
  }
  for(const r of items) on?add(r.key):selected.value.delete(r.key)
  if(!on) for(const r of available.value) if(r.requires?.some(key=>!selected.value.has(key)))selected.value.delete(r.key)
}
function fold(k:string){if(collapsed.value.has(k))collapsed.value.delete(k);else collapsed.value.add(k)}
type Node={key:string;label:string;depth:number;items:CatalogChange[];row?:CatalogChange}
const tree=computed(()=>{
  const nodes:Node[]=[]
  function group(items:CatalogChange[],depth:number,path:string){
    const field=(['region','line','product'] as const)[depth]
    const groups=new Map<string,CatalogChange[]>()
    for(const r of items){
      const label=field&&r[field]
      if(!label)nodes.push({key:r.key,label:r.field,row:r,depth,items:[r]})
      else {if(!groups.has(label))groups.set(label,[]);groups.get(label)!.push(r)}
    }
    for(const [label,list] of groups){
      const key=JSON.stringify([path,label])
      nodes.push({key,label,depth,items:list.filter(r=>!r.disabled)})
      if(!collapsed.value.has(key))group(list,depth+1,key)
    }
  }
  group(rows.value,0,'')
  return nodes
})
let generation=0
async function refresh(){
  const id=++generation
  result.value=undefined;error.value='';confirm.value=false;selected.value.clear();collapsed.value.clear()
  await nextTick()
  if(!scopes.value.length){busy.value=false;return}
  busy.value=true
  try{
    const {data}=await reviewCatalog(target.value.id,{action:'preview',scopes:scopes.value,mode:mode.value,line_id:target.value.line})
    if(id===generation){result.value=data;reset()}
  }catch(e:any){if(id===generation)error.value=e.response?.data?.error||'计算差异失败，请重新计算'}
  finally{if(id===generation)busy.value=false}
}
function open(id:number,name:string,line=0){
  if(writing.value)return
  target.value={id,name,line}
  scopes.value=line?['images']:['regions','lines','images']
  mode.value='merge';visible.value=true
  refresh()
}
async function submit(action:'apply'|'undo'){
  if(busy.value||!result.value)return
  busy.value=writing.value=true
  try {
    const {data}=await reviewCatalog(target.value.id,{action,mode:mode.value,scopes:scopes.value,line_id:target.value.line,
      revision:action==='undo'?result.value.undo:result.value.revision,selected:action==='apply'?[...selected.value]:[],confirm:action==='undo'||confirm.value})
    visible.value=false
    message.success((action==='undo'?'已撤销 ':'已同步 ')+data.applied+' 项变更')
    emit('completed')
  }catch(e:any){error.value=e.response?.data?.error||'同步未确认，请重新计算后核对结果'}
  finally{busy.value=writing.value=false}
}
defineExpose({open})
</script>
<style scoped>
.sync-content{display:flex;flex-direction:column;gap:14px;max-height:min(68dvh,calc(100dvh - 205px));color:var(--td-text-color-primary)}
.controls,.summary,.actions,.group{display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap}
.scopes{display:flex;gap:10px 22px;flex-wrap:wrap}
.scopes :deep(.t-checkbox){margin:0}
.tip,small,.wait{font-size:13px;color:var(--td-text-color-secondary)}
.wait{text-align:center;padding:48px 0}
.summary b,.arrow{color:var(--td-brand-color)}
.tree{overflow:auto;min-height:100px;border:1px solid var(--td-component-stroke)}
.group,.change{padding:10px 14px 10px calc(12px + var(--depth)*18px);border-bottom:1px solid var(--td-component-stroke);overflow-wrap:anywhere}
.group{font-weight:600;background:var(--td-bg-color-secondarycontainer)}
.root{background:var(--td-brand-color-light);color:var(--td-brand-color)}
.change{display:grid;grid-template-columns:175px 1fr;align-items:center;gap:8px}
.values{display:grid;grid-template-columns:1fr 20px 1fr;gap:4px;align-items:center}
.values span:first-child{color:var(--td-text-color-secondary)}
.values small{grid-column:1/-1}
.actions{justify-content:flex-end;width:100%}
.actions :deep(.t-button--variant-text){margin-right:auto}
.sync-content :deep(.t-checkbox__label){white-space:normal;overflow-wrap:anywhere}
@media(max-width:620px){
 .sync-content{gap:8px;max-height:min(61dvh,calc(100dvh - 215px));overflow:auto}
 .group,.change{padding:8px 6px 8px calc(5px + var(--depth)*7px)}
 .change{grid-template-columns:1fr}
 .values{font-size:13px;margin-left:20px}
 .controls :deep(.t-radio-button),.actions :deep(.t-button){padding:0 6px}
 .tip{font-size:12px}
 .scopes{gap:8px 12px}
 .tree{min-height:160px}
}
</style>
