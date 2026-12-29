<script setup lang="ts">
import {computed} from 'vue';
const props=defineProps<{caps:any}>();
const names:Record<string,string>={port_mapping:'端口映射',firewall:'防火墙',snapshot:'快照',backup:'备份',vnc:'VNC 控制台',panel_login:'面板登录',reset_password:'重置密码',reinstall:'重装系统'};
const features=computed<string[]>(()=>props.caps.automation?.features?.filter((k:string)=>Object.hasOwn(names,k))||[]);
const protocols=computed<string[]>(()=>props.caps.automation?.port_mapping_protocols||[]);
function set(k:string,v:boolean,key='disabled'){
  const list=new Set(props.caps[key]); if(v)list.delete(k);else list.add(k);
  props.caps[key]=Array.from(list);
}
const blocked=(k:string)=>props.caps.disabled.includes(k)||props.caps.provider?.disabled?.includes(k);
const locked=(k:string)=>blocked('port_mapping')||props.caps.provider?.disabled_protocols?.includes(k)||k==='tcp+udp'&&['tcp','udp'].some(p=>props.caps.disabled_protocols.includes(p)||props.caps.provider?.disabled_protocols?.includes(p));
</script>
<template>
  <section v-if="features.length" class="gates">
    <strong>高级设置 · 用户可用功能</strong>
    <p>仅对当前商品类型生效。关闭功能会隐藏入口并拒绝对应请求，已有规则保留。</p>
    <template v-for="k in features" :key="k">
      <div class="gate">{{names[k]}}<t-switch :value="!blocked(k)" :disabled="caps.provider?.disabled?.includes(k)" @change="set(k,Boolean($event))" /></div>
      <div v-if="k==='port_mapping' && protocols.length" class="protocols">
        <t-checkbox v-for="p in protocols" :key="p" :checked="!locked(p)&&!caps.disabled_protocols.includes(p)" :disabled="locked(p)" @change="set(p,Boolean($event),'disabled_protocols')">{{p.toUpperCase()}}</t-checkbox>
      </div>
    </template>
  </section>
</template>
<style scoped>
.gates{margin-bottom:20px}.gate,.protocols{display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:8px;padding:8px 0}
.gate{border-top:1px solid var(--td-component-stroke)}.protocols{justify-content:flex-start;gap:14px}p{font-size:12px;color:var(--td-text-color-secondary)}
</style>
