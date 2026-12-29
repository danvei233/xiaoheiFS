<script setup lang="ts">
import { portProtocols, protocolLabel } from '@/components/instances/portProtocols';
import { computed } from 'vue';
const props = defineProps<{ data: unknown }>();
const labels: Record<string, string> = {
  provider_schema: '套餐高级参数',
  disk_shrink: '允许磁盘缩容',
  payment: '支付',
  automation: '云服务器管理',
  kyc: '实名认证',
  sms: '短信服务',
  send: '发送短信',
  start: '发起认证',
  query_result: '查询认证结果',
  close: '关闭支付单',
  query: '主动查单',
  refund: '退款',
  catalog_sync: '同步售卖目录',
  lifecycle: '实例生命周期管理',
  panel_login: '登录上游面板',
  vnc: 'VNC 远程控制',
  reinstall: '重装系统',
  reset_password: '重置密码',
  resize: '升降配',
  port_mapping: '端口映射',
  backup: '备份',
  snapshot: '快照',
  firewall: '防火墙',
  alipay: '支付宝',
  wxpay: '微信支付',
  qqpay: 'QQ 钱包',
  mock: '模拟支付',
  alipay_wap: '支付宝手机网站',
  alipay_page: '支付宝电脑网站',
  alipay_precreate: '支付宝扫码',
  wechat_native: '微信扫码',
  wechat_h5: '微信手机网页',
  wechat_jsapi: '微信内支付',
};
const label = (k: string) => labels[k] || k.replaceAll('_', ' ');
const groups = computed(() =>
  Object.entries((props.data || {}) as Record<string, any>).map(([key, group]) => {
    const available: string[] = [],
      limits: Record<string, string> = {};
    for (const [k, v] of Object.entries(group || {})) {
      if (k === 'port_mapping_protocols') continue;
      if (Array.isArray(v)) available.push(...v.filter((x) => typeof x === 'string'));
      if (v === true) available.push(k);
      if (v === false) limits[k] = '当前版本不支持';
      if (k === 'not_supported_reasons' && v)
        for (const [reason, detail] of Object.entries(v)) {
          limits[reason] = String(detail).startsWith('mofang openapi has no unified')
            ? '魔方财务未提供统一接口'
            : String(detail);
        }
    }
    const protocols = portProtocols(group?.port_mapping_protocols).map(protocolLabel);
    return { key, available, limits, protocols };
  }),
);
</script>
<template>
  <section v-for="group in groups" :key="group.key" class="features">
    <h4>{{ label(group.key) }} · 支持 {{ group.available.length }} 项</h4>
    <ul>
      <li v-for="k in group.available" :key="k">{{ label(k) }}</li>
    </ul>
    <p v-if="group.protocols.length"><b>端口映射协议</b> · {{ group.protocols.join('、') }}</p>
    <p v-for="(reason, k) in group.limits" :key="k">
      <b>{{ label(k) }}</b> · {{ reason }}
    </p>
  </section>
  <p v-if="!groups.length">此版本未声明接口能力</p>
</template>
<style scoped>
.features {
  overflow-wrap: anywhere;
}
ul {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(124px, 100%), 1fr));
  gap: 8px;
  list-style: none;
  padding: 0;
}
li {
  background: var(--td-bg-color-secondarycontainer);
  padding: 7px 9px;
  font-size: 13px;
}
li::before {
  content: '✓';
  color: var(--td-success-color);
  padding-right: 6px;
}
p {
  color: var(--td-text-color-secondary);
  font-size: 13px;
}
</style>
