<template>
  <div class="done">
    <t-loading v-if="waiting" size="44px" />
    <CheckCircleFilledIcon v-else-if="ready" size="52px" style="color:#00a870" />
    <ErrorCircleIcon v-else size="52px" style="color:#df7d00" />
    <h1>{{ ready ? '安装完成' : waiting ? '正在启动服务' : '服务尚未就绪' }}</h1>
    <p class="hint">{{ ready ? '请保存管理后台地址，使用刚创建的账号登录。' : waiting ? '正在加载站点配置，请稍候。' : '配置已保存，请检查服务日志后重新检测。' }}</p>
    <div v-if="ready" class="url">{{ origin }}{{ login }}</div>
    <div class="actions" v-if="ready">
      <t-button theme="default" variant="outline" href="/">访问首页</t-button>
      <t-button :href="login">登录管理后台</t-button>
    </div>
    <t-button v-else-if="!waiting" @click="check">重新检测</t-button>
  </div>
</template>
<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref } from 'vue';
import { CheckCircleFilledIcon, ErrorCircleIcon } from 'tdesign-icons-vue-next';
import { getInstallStatus } from '@/services/user';
import { useInstallStore } from '@/stores/install';
const props = defineProps<{ adminPath:string }>();
const origin = window.location.origin;
const login = '/' + props.adminPath + '/login';
const store = useInstallStore();
const waiting = ref(true), ready = ref(false);
let stopped = false;
async function check() {
  waiting.value = true;
  const deadline = Date.now() + 90000;
  while (!stopped && Date.now() < deadline) {
    const result = await getInstallStatus().catch(() => null);
    if (result?.data.installed && result.data.ready !== false) {
      store.installed = ready.value = true;
      try { localStorage.setItem('admin_path_cache', props.adminPath); } catch { /* storage disabled */ }
      break;
    }
    await new Promise(resolve => setTimeout(resolve, 1000));
  }
  waiting.value = false;
}
onMounted(check);
onBeforeUnmount(() => { stopped = true; });
</script>
<style scoped>
.done{text-align:center;padding:12px 0}
.done h1{margin:14px 0 6px}
.done .url{padding:14px;background:#f3f6fb;overflow-wrap:anywhere;color:#0052d9}
.done .actions{justify-content:center;flex-wrap:wrap}
</style>
