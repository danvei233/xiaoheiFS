<template>
  <form @submit.prevent="next">
    <h1>设置站点信息</h1>
    <div class="fields">
      <label class="wide">站点名称<t-input v-model="w.siteName" maxlength="80" placeholder="显示在首页与控制台的名称" /></label>
      <label class="wide">站点地址<t-input v-model="w.siteUrl" placeholder="https://example.com" />
        <span class="hint">用于生成站内链接和邮件中的访问地址。</span>
      </label>
    </div>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <div class="actions">
      <t-button type="button" variant="outline" theme="default" @click="emit('back')">上一步</t-button>
      <t-button type="submit">下一步</t-button>
    </div>
  </form>
</template>
<script setup lang="ts">
import { ref } from 'vue';
import { useInstallWizardStore } from '@/stores/installWizard';
const w = useInstallWizardStore();
const emit = defineEmits(['next','back']);
const error = ref('');
function next() {
  w.siteName = w.siteName.trim();
  if (!w.siteName) { error.value = '请输入站点名称'; return; }
  try {
    const url = new URL(w.siteUrl.trim());
    if (!['https:', 'http:'].includes(url.protocol) || url.username || url.password || url.search || url.hash) throw Error();
    w.siteUrl = url.href.replace(/\/$/, '');
  } catch { error.value = '请填写以 https:// 或 http:// 开头的站点地址'; return; }
  emit('next');
}
</script>
