<script setup>
import { ref, onBeforeUnmount } from "vue";
import { useRoute } from "vue-router";
import QRCode from "qrcode";
import { QrcodeIcon, MobileIcon } from "tdesign-icons-vue-next";
import { adminLogin, startAdminApproval, pollAdminApproval } from "@/services/admin";
import { useAdminAuthStore } from "@/stores/adminAuth";

const props = defineProps({ unlock: Boolean, credentials: Object, disabled: Boolean });
const emit = defineEmits(["approved"]);
const route = useRoute();
const admin = useAdminAuthStore();
const method = ref("");
const qr = ref("");
const number = ref("");
const note = ref("");
const remaining = ref(0);
const state = ref("");
let challenge, timer, countdown;
let generation = 0;

function stop() {
  generation++;
  clearTimeout(timer);
  clearInterval(countdown);
  if (challenge) {
    pollAdminApproval({ ...challenge, cancel: true }).catch(() => {});
    challenge = null;
  }
}
function reset() {
  stop();
  state.value = method.value = qr.value = number.value = note.value = "";
}
onBeforeUnmount(stop);

async function start(kind) {
  reset();
  if (kind === "push" && !props.unlock && (!props.credentials?.username.trim() || !props.credentials?.password)) {
    note.value = "请先填写管理员账号和密码，再请求 App 确认。";
    return;
  }
  const current = generation;
  const admin_path = route.path.split("/").filter(Boolean)[0] || "admin";
  const originalToken = admin.token;
  method.value = kind;
  state.value = "starting";
  try {
    const { data } = props.unlock || kind === "qr"
      ? await startAdminApproval(props.unlock, { admin_path, method: kind })
      : await adminLogin({ ...props.credentials, admin_path, app_approval: true });
    if (!data?.poll_token || !data.id) throw new Error();
    const auth = { id: data.id, poll_token: data.poll_token };
    if (current !== generation) {
      pollAdminApproval({ ...auth, cancel: true }).catch(() => {});
      return;
    }
    challenge = auth;
    const image = kind === "qr" ? await QRCode.toDataURL("xiaoheifs://admin-login/" + data.id, { width: 188, margin: 2 }) : "";
    if (current !== generation) return;
    qr.value = image;
    number.value = data.number;
    state.value = "pending";
    const deadline = data.expires_at * 1000;
    const tick = () => {
      remaining.value = Math.max(0, Math.ceil((deadline - Date.now()) / 1000));
      if (!remaining.value) finish("登录请求已过期，请重新发起。");
    };
    countdown = setInterval(tick, 1000);
    tick();
    async function poll() {
      if (generation !== current) return;
      if (originalToken !== admin.token) return reset();
      try {
        const { data: result } = await pollAdminApproval(auth);
        if (current !== generation || originalToken !== admin.token) return;
        note.value = "";
        if (result.status === "approved" && result.access_token && result.mfa_unlocked) {
          challenge = null;
          stop();
          admin.acceptLogin(result);
          emit("approved");
          return;
        }
        if (result.status === "denied") return finish("已在管理员 App 中拒绝登录。");
        if (!["pending", "scanned"].includes(result.status)) return finish("登录请求已失效，请重新发起。");
        state.value = result.status;
      } catch (error) {
        if (current !== generation) return;
        if (error.response?.status === 403) return finish("登录请求已失效，请重新发起。");
        note.value = "网络连接异常，正在重试…";
      }
      timer = setTimeout(poll, 1700);
    }
    timer = setTimeout(poll, 1000);
  } catch (error) {
    if (current !== generation) return;
    const code = error.response?.status;
    reset();
    note.value = code === 429 ? "请求过于频繁，请稍后再试。" : code === 401 ? "账号或密码错误" : "无法发起确认，请检查管理路径和登录状态。";
  }
}
function finish(text) {
  stop();
  state.value = "done";
  note.value = text;
}
</script>

<template>
  <div v-if="!state">
    <slot />
    <div class="approval-actions">
      <t-button variant="text" theme="primary" :disabled="disabled" @click="start('push')">
        <template #icon><MobileIcon /></template>App 确认{{ unlock ? '' : '登录' }}
      </t-button>
      <t-button variant="text" theme="primary" :disabled="disabled" @click="start('qr')">
        <template #icon><QrcodeIcon /></template>扫码{{ unlock ? '验证' : '登录' }}
      </t-button>
    </div>
    <p v-if="note" role="alert" class="approval-note">{{ note }}</p>
  </div>
  <div v-else class="approval" aria-live="polite">
    <t-loading v-if="state === 'starting'" text="正在发起确认…" />
    <template v-else-if="state !== 'done'">
      <img v-if="qr && state !== 'scanned'" :src="qr" alt="管理员 App 登录二维码" />
      <b>{{ state === 'scanned' ? '已扫码，请在手机上确认' : qr ? '打开管理员 App 首页，点击扫一扫' : '打开管理员 App，查看登录请求' }}</b>
      <span>核对两端数字一致后再同意</span>
      <strong>{{ number }}</strong>
      <span>{{ remaining }} 秒后失效</span>
    </template>
    <p v-if="note" class="approval-note">{{ note }}</p>
    <t-button v-if="state === 'done'" theme="primary" @click="start(method)">重新发起</t-button>
    <t-button variant="text" theme="primary" @click="reset">{{ unlock ? '返回验证码验证' : '返回密码登录' }}</t-button>
  </div>
</template>

<style scoped>
.approval-actions {display:flex;justify-content:space-between;gap:4px;flex-wrap:wrap;margin-top:14px}
.approval {display:flex;flex-direction:column;gap:10px;align-items:center;text-align:center;padding:10px 0;color:var(--td-text-color-secondary)}
.approval b {font-size:16px;color:var(--td-text-color-primary)}
.approval strong {font-size:30px;letter-spacing:6px;line-height:1.2;color:var(--td-brand-color)}
.approval-note {color:var(--td-warning-color);font-size:13px;margin:6px 0}
</style>
