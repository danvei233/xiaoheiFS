<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount } from 'vue';
import QRCode from 'qrcode';
import { http } from '@/services/http';
const code = defineModel<string>({ required: true });
const verified = defineModel<boolean>('verified', { required: true });
const base = '/admin/api/v1/operation-auth/';
const mode = ref('totp'),
  qr = ref(''),
  number = ref(''),
  note = ref(''),
  checking = ref(true);
let generation = 0,
  timer: number | undefined,
  pending: { id: string; poll_token: string } | undefined;
function cancel() {
  generation++;
  clearTimeout(timer);
  if (pending) http.post(base + 'result', { ...pending, cancel: true }).catch(() => {});
  pending = undefined;
}
onBeforeUnmount(cancel);
function accept(data: any) {
  if (!data.native && !data.expires_at) return;
  verified.value = true;
  if (!data.native)
    timer = window.setTimeout(
      () => {
        verified.value = false;
        mode.value = 'totp';
        note.value = '授权到期，请重新验证';
      },
      Math.max(0, data.expires_at * 1000 - Date.now()),
    );
}
onMounted(async () => {
  verified.value = false;
  try {
    const { data } = await http.get(base + 'status');
    if (!generation && data.verified) accept(data);
  } catch {
    note.value = '暂时无法读取授权状态，请重新验证';
  } finally {
    checking.value = false;
  }
});
async function start(method: string) {
  cancel();
  const seq = generation;
  mode.value = method;
  code.value = note.value = number.value = qr.value = '';
  if (method === 'totp') return;
  note.value = '正在发起请求…';
  try {
    const { data } = await http.post(base + 'start', { method });
    const auth = { id: data.id, poll_token: data.poll_token };
    if (seq !== generation) {
      await http.post(base + 'result', { ...auth, cancel: true });
      return;
    }
    pending = auth;
    const image =
      method === 'qr' ? await QRCode.toDataURL('xiaoheifs://admin-login/' + data.id, { width: 170, margin: 2 }) : '';
    if (seq !== generation) return;
    qr.value = image;
    number.value = data.number;
    note.value = '请打开管理员 App，核对数字并确认授权';
    const poll = async () => {
      if (seq !== generation) return;
      if (Date.now() >= data.expires_at * 1000) {
        cancel();
        qr.value = number.value = '';
        note.value = '已过期，请重新发起';
        return;
      }
      try {
        const { data: result } = await http.post(base + 'result', auth);
        if (seq !== generation) return;
        if (!['pending', 'scanned'].includes(result.status)) {
          pending = undefined;
          qr.value = number.value = '';
          if (result.status === 'approved' && result.expires_at) {
            accept(result);
            return;
          }
          note.value = result.status === 'denied' ? '已拒绝授权' : '请求失效，请重新发起';
          return;
        }
        if (result.status === 'scanned') note.value = '已扫码，请在 App 中确认';
      } catch (e: any) {
        if (seq !== generation) return;
        if (e.response?.status === 403) {
          note.value = '授权已失效，请重新发起';
          return;
        }
        note.value = '连接中断，正在重试…';
      }
      timer = window.setTimeout(poll, 1800);
    };
    timer = window.setTimeout(poll, 1200);
  } catch (e: any) {
    if (seq === generation) note.value = e.response?.data?.error || '无法发起请求，请稍后重试';
  }
}
</script>
<template>
  <section class="verification">
    <p v-if="checking">正在检查验证状态…</p>
    <t-alert v-else-if="verified" theme="success" message="已验证，可直接确认操作" />
    <template v-else>
      <div class="options">
        <t-button
          v-for="[value, label] in [
            ['totp', '动态码'],
            ['push', '手机确认'],
            ['qr', '扫码'],
          ]"
          :key="value"
          :variant="mode === value ? 'base' : 'outline'"
          @click="start(value)"
          >{{ label }}</t-button
        >
      </div>
      <t-input
        v-if="mode === 'totp'"
        v-model="code"
        :maxlength="6"
        inputmode="numeric"
        autocomplete="one-time-code"
        placeholder="请输入 6 位动态验证码"
      />
      <img v-if="qr" :src="qr" alt="管理员 App 操作授权码" />
      <strong v-if="number">{{ number }}</strong>
      <p v-if="note">{{ note }}</p>
    </template>
    <small>仅限当前会话的插件和系统更新操作。每次成功操作后，30 分钟内无需重复验证。</small>
  </section>
</template>
<style scoped>
.verification {
  padding-top: 12px;
  text-align: center;
}
.options {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 6px;
  margin-bottom: 12px;
}
.options button {
  padding: 0 4px;
}
strong {
  display: block;
  font-size: 22px;
  letter-spacing: 5px;
}
small {
  display: block;
  text-align: left;
  margin-top: 10px;
  color: var(--td-text-color-secondary);
}
</style>
