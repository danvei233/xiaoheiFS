<script setup lang="ts">
import { computed } from 'vue';
const props=defineProps<{ instance?:boolean; schema:any; values:Record<string,any>; unavailable:boolean; disk:number; bandwidth:number; ports:number }>();
const changes:Record<string,string>={ fixed:'固定', increase_only:'只可增加', decrease_only:'只可减少', free:'自由增减' };
const fields=computed<any[]>(()=>props.schema?.fields || []);
const groups=computed(()=>Array.from(new Set(fields.value.map(f=>f.group||'其他'))).map(name=>({
  name,fields:fields.value.filter(f=>(f.group||'其他')===name)
})));
function valid(f:any,v:any) {
  if (!f) return false;
  if (f.type==='boolean'||f.type==='string') return typeof v===f.type;
  if (f.type==='select') return f.options?.includes(v);
  return Number.isFinite(v) && (f.type!=='integer'||Number.isInteger(v)) && v>=(f.min??-Infinity) && v<=(f.max??Infinity);
}
const retired=computed(()=>Object.keys(props.values).filter(key=>!valid(fields.value.find(f=>f.key===key),props.values[key])));
const inherited=(f:any)=>f.default??({inbound_mbps:props.bandwidth,outbound_mbps:props.bandwidth,port_count:props.ports,system_disk_size:props.disk} as any)[f.key]??'上游默认';
function setValue(key:string,value:any) {
  if(value==null||value==='') delete props.values[key];
  else props.values[key]=value;
}
</script>
<template>
  <section v-if="unavailable||groups.length||retired.length" class="advanced">
    <h3>高级设置</h3>
    <p v-if="unavailable">暂时无法读取插件声明，已有参数将保留。请检查商品类型连接和插件状态。</p>
    <template v-else>
      <p>{{ instance?'按实例当前参数同步，固定项不可修改。':'留空沿用默认值。修改套餐不会更改已开通的实例。' }}</p>
      <div v-for="group in groups" :key="group.name">
        <h4>{{group.name}}</h4>
        <div class="field-grid">
          <div v-for="f in group.fields" :key="f.key" class="field">
            <div class="label">{{f.name}} <t-tag size="small" variant="light">{{changes[f.change]}}</t-tag></div>
            <span v-if="instance && f.change==='fixed'">{{ values[f.key] ?? '沿用原配置' }}</span>
            <t-switch v-else-if="f.type==='boolean'" :value="values[f.key]??f.default??false" @change="setValue(f.key,$event)" />
            <t-select v-else-if="f.type==='select'" clearable :options="f.options.map((v:string)=>({label:v,value:v}))" :value="values[f.key]" @change="setValue(f.key,$event)" />
            <t-input v-else-if="f.type==='string'" clearable :value="values[f.key]" @change="setValue(f.key,$event)" />
            <t-input-number v-else theme="normal" style="width:100%" :value="retired.includes(f.key)?undefined:values[f.key]" :min="f.min" :max="f.max" :decimal-places="f.type==='integer'?0:undefined" :placeholder="'默认 '+inherited(f)" @change="setValue(f.key,$event)" />
            <p>{{f.description}}</p>
            <p v-if="f.key==='system_disk_size' && values[f.key]" role="status">{{values[f.key]>disk?'系统盘超出总容量':'数据盘 '+(disk-values[f.key])+' GB'}}</p>
            <t-link v-if="values[f.key]!=null&&(!instance||f.change!=='fixed')"  theme="primary" @click="setValue(f.key,null)">恢复默认</t-link>
          </div>
        </div>
      </div>
      <div v-if="retired.length">
        <h4>已无效 · 不下发给插件</h4>
        <div v-for="k in retired" :key="k" class="label">{{k}} · {{values[k]}} <t-link theme="danger" @click="setValue(k,null)">删除</t-link></div>
      </div>
    </template>
  </section>
</template>
<style scoped>
.advanced{margin:16px 0 22px;padding:16px;background:var(--td-bg-color-secondarycontainer);border-radius:var(--td-radius-medium)}
h3,h4{margin:0 0 8px}h4{margin-top:18px;border-bottom:1px solid var(--td-component-stroke);padding-bottom:8px}
.field-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(188px,100%),1fr));gap:16px}
.field{min-width:0}.label{display:flex;justify-content:space-between;align-items:center;gap:6px;overflow-wrap:anywhere;margin:6px 0}
p{color:var(--td-text-color-secondary);font-size:12px;line-height:1.6;margin:5px 0}
</style>
