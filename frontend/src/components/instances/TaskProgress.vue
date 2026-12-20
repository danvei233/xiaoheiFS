<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { RefreshIcon } from 'tdesign-icons-vue-next';
import { getVpsTasks } from '@/services/user';
import { taskNames, taskStates, taskActive, taskKey } from './taskStatus';
import { formatTime } from './instance';

const props = defineProps({ id: { type: [Number,String], required: true } });
const emit = defineEmits(['updated','settled']);
const rows = ref([]), busy = ref(false), failed = ref(false);
const visible = computed(() => rows.value.filter(r => taskActive(r) || r.status === 'unknown' ||
  (r === rows.value[0] && Date.now() - Date.parse(r.updated_at) < 3600000)));
let timer, disposed = false, queued = false;
async function reload() {
  if (busy.value) { queued = true; return; }
  busy.value = true;
  try {
    const { data } = await getVpsTasks(props.id);
    if (disposed) return;
    const next = data.items || [];
    const changed = next.some(row => {
      const old = rows.value.find(prev => taskKey(row) === taskKey(prev));
      return old && old.status !== row.status && ['done','failed'].includes(row.status);
    });
    rows.value = next;
    failed.value = false;
    emit('updated',next);
    if (changed) emit('settled');
  } catch {
    failed.value = true;
  } finally {
    busy.value = false;
    if (queued && !disposed) { queued = false; reload(); }
  }
}
onMounted(() => {
  reload();
  timer = setInterval(() => {
    if (!document.hidden && !busy.value && (failed.value || rows.value.some(taskActive))) reload();
  }, 8000);
});
onBeforeUnmount(() => { disposed = true; clearInterval(timer); });
defineExpose({reload});
</script>
<template>
  <section v-if="visible.length || failed" class="yc-card progress" aria-live="polite">
    <button type="button" aria-label="刷新任务" :disabled="busy" @click="reload"><RefreshIcon />刷新</button>
    <div v-if="failed" class="result">任务状态暂时无法获取</div>
    <div v-for="row in visible" :key="taskKey(row)" class="result" :class="row.status">
      <span class="mark" :class="{ spin: taskActive(row) }" />
      <strong>{{ taskNames[row.action] || row.action }}</strong>
      <span>{{ taskStates[row.status]?.[0] || row.status }}</span>
      <small>{{ row.last_error || formatTime(row.updated_at) }}</small>
    </div>
  </section>
</template>
<style scoped>
.progress{padding:14px 20px;font-size:14px}
.progress button{float:right;display:flex;align-items:center;gap:4px;color:#0052d9;cursor:pointer;padding:2px 0;border:0;background:none}
.result{display:flex;align-items:center;flex-wrap:wrap;gap:6px 12px;color:#0052d9;min-height:24px;margin-right:66px}
.result + .result{margin-top:10px}
.result strong{font-weight:500;color:#18263b}
.result small{color:#627189;font-size:13px}
.done{color:#00875a}.failed{color:#c13832}.unknown{color:#ad5800}
.mark{width:8px;height:8px;border-radius:50%;background:currentColor}
.spin{width:14px;height:14px;background:none;border:2px solid #dceaff;border-top-color:currentColor;animation:turn 1s linear infinite}
@keyframes turn{to{transform:rotate(360deg)}}
@media(prefers-reduced-motion:reduce){.spin{animation:none}}
@media(max-width:680px){.progress{padding:12px}.result{gap:4px 8px}.result small{flex-basis:100%;padding-left:22px}}
</style>
