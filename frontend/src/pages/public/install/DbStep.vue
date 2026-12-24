<template>
  <form @submit.prevent="next">
    <h1>连接数据库</h1>
    <div class="fields">
      <div class="wide engines" role="group" aria-label="数据库类型">
        <t-button v-for="(name, key) in engines" :key="key" type="button" variant="outline"
          :theme="w.dbType === key ? 'primary' : 'default'" :aria-pressed="w.dbType === key"
          :disabled="busy" @click="w.dbType = key; error = ''">{{ name }}</t-button>
      </div>
      <label v-if="w.dbType === 'sqlite'" class="wide">数据库文件
        <t-input v-model="w.sqlitePath" :disabled="busy" placeholder="./data/app.db" />
        <span class="hint">相对路径以配置文件所在目录为准，请确保服务有写入权限。</span>
      </label>
      <template v-else>
        <label>主机地址<t-input v-model="form.host" :disabled="busy" placeholder="127.0.0.1" /></label>
        <label>端口<t-input-number v-model="form.port" theme="normal" :min="1" :max="65535" :decimal-places="0" :disabled="busy" style="width:100%" /></label>
        <label>用户名<t-input v-model="form.user" :disabled="busy" autocomplete="off" /></label>
        <label>密码<t-input v-model="form.pass" type="password" :disabled="busy" autocomplete="new-password" /></label>
        <label class="wide">数据库名<t-input v-model="form.dbName" placeholder="请输入已创建的空数据库名" :disabled="busy" /></label>
        <label class="wide">连接参数<t-input v-model="form.params" :disabled="busy" clearable /></label>
      </template>
    </div>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <div class="actions"><t-button type="submit" :loading="busy">检测连接并继续</t-button></div>
  </form>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue';
import { checkInstallDB } from '@/services/user';
import { useInstallWizardStore, type Driver } from '@/stores/installWizard';
const engines: Record<Driver,string> = { mysql:'MySQL', postgres:'PostgreSQL', sqlite:'SQLite' };
const emit = defineEmits(['next']);
const w = useInstallWizardStore();
const form = computed(() => w.dbType === 'postgres' ? w.postgres : w.mysql);
const busy = ref(false), error = ref('');
async function next() {
  if (busy.value) return;
  const { host, port, user, dbName } = form.value;
  if (w.dbType === 'sqlite' ? !w.sqlitePath.trim() : !host.trim() || !user.trim() || !dbName.trim() || !Number.isInteger(port) || port < 1 || port > 65535) {
    error.value = '请填写完整的数据库连接信息';
    return;
  }
  busy.value = true;
  error.value = '';
  try {
    const { data } = await checkInstallDB({ db:w.db });
    if (data.ok) emit('next');
    else error.value = '连接失败，请检查数据库配置';
  } catch { error.value = '连接失败，请检查数据库地址、账号及读写权限'; }
  finally { busy.value = false; }
}
</script>
<style scoped>
.engines{display:flex}
.engines .t-button{flex:1;height:44px;min-width:0;padding:0 5px}
.engines .t-button + .t-button{margin-left:-1px}
.engines [aria-pressed=true]{position:relative;z-index:1;background:#f0f6ff}
</style>
