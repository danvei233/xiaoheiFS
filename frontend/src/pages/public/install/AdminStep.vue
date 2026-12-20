<template>
  <form @submit.prevent="finish">
    <h1>创建管理员</h1>
    <div class="fields">
      <label class="wide">管理员账号<t-input v-model="w.adminUser" autocomplete="username" :disabled="busy" /></label>
      <label>登录密码<t-input v-model="password" type="password" placeholder="至少 6 位" autocomplete="new-password" :disabled="busy" /></label>
      <label>确认密码<t-input v-model="confirm" type="password" placeholder="再次输入登录密码" autocomplete="new-password" :disabled="busy" /></label>
      <div class="wide">
        <label for="admin-path">管理后台路径</label>
        <div class="row" style="margin:8px 0">
          <t-input id="admin-path" v-model="w.adminPath" placeholder="仅限字母和数字" :disabled="busy" />
          <t-button type="button" theme="default" variant="outline" :disabled="busy" @click="randomPath">随机生成</t-button>
        </div>
        <span class="hint">{{ w.siteUrl }}/{{ w.adminPath }}/login</span>
      </div>
    </div>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <div class="actions">
      <t-button type="button" variant="outline" theme="default" :disabled="busy" @click="emit('back')">上一步</t-button>
      <t-button type="submit" :loading="busy">{{ busy ? '正在安装' : '开始安装' }}</t-button>
    </div>
  </form>
</template>
<script setup lang="ts">
import { ref } from 'vue';
import { useInstallWizardStore } from '@/stores/installWizard';
import { runInstall, getInstallStatus } from '@/services/user';
import { http } from '@/services/http';
const w = useInstallWizardStore();
const emit = defineEmits(['next','back']);
const password = ref(''), confirm = ref(''), error = ref('');
const busy = ref(false);
function randomPath() {
  w.adminPath = Array.from(crypto.getRandomValues(new Uint8Array(8)), n => n.toString(16).padStart(2, '0')).join('');
}
if (!w.adminPath) randomPath();

async function finish() {
  if (busy.value) return;
  w.adminPath = w.adminPath.trim();
  w.adminUser = w.adminUser.trim();
  if (!w.adminUser) { error.value = '请输入管理员账号'; return; }
  if ([...password.value].length < 6 || new TextEncoder().encode(password.value).length > 72) {
    error.value = '密码至少 6 个字符，最多 72 字节'; return;
  }
  if (confirm.value !== password.value) { error.value = '两次输入的密码不一致'; return; }
  if (!/^[a-zA-Z0-9]+$/.test(w.adminPath)) { error.value = '管理后台路径仅限字母和数字'; return; }
  error.value = '';
  busy.value = true;
  try {
    await http.post('/api/v1/install/validate-admin-path', { path:w.adminPath });
  } catch {
    error.value = '请更换后台路径，或使用随机生成的路径';
    busy.value = false;
    return;
  }
  try {
    await runInstall({
      db:w.db, site:{ name:w.siteName, url:w.siteUrl, admin_path:w.adminPath },
      admin:{ username:w.adminUser, password:password.value }
    });
    emit('next');
  } catch {
    const status = await getInstallStatus().catch(() => null);
    if (status?.data.installed) emit('next');
    else error.value = '安装未完成，请检查数据库权限和配置目录写入权限';
  } finally { busy.value = false; }
}
</script>
