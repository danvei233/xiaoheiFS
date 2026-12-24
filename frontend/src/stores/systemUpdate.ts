import { defineStore } from 'pinia';
import { ref, watch } from 'vue';
import { http } from '@/services/http';
import { useAdminAuthStore } from '@/stores/adminAuth';

export interface UpdateSettings {
  source: 'auto' | 'github' | 'cnb';
  channel: 'release' | 'beta';
  auto: boolean;
}
interface Job {
  ID: string; From: string; To: string; State: string; Source: string;
  Error: string; Started: string; Admin: number; Rollback: boolean;
}
interface Snapshot {
  Current: string; OS: string; Arch: string; Blocked: string; Hint: string;
  Settings: UpdateSettings; Checked: string; Available: boolean; Checking: boolean; Running: boolean;
  Latest?: { Tag: string; Notes: string; Published: string; Size: number; Sources: string[] };
  Sources: { Name: string; OK: boolean; Millis: number; Error: string }[];
  Job?: Job; Received: number; Total: number; History: Job[]; Rollbacks: Job[];
}
const endpoint = '/admin/api/v1/system-update/';
export const useSystemUpdate = defineStore('systemUpdate', () => {
  const state = ref<Snapshot>();
  const offline = ref(false);
  const busy = ref(false);
  const error = ref('');
  let timer: number | undefined;
  let listeners = 0;
  let pending = '';
  let generation = 0;
  const auth = useAdminAuthStore();
  watch(() => auth.token, () => {
    generation++;
    window.clearTimeout(timer);
    pending = '';
    state.value = undefined;
    error.value = '';
    offline.value = false;
    if (listeners && auth.token) schedule(0);
  });
  function schedule(ms: number) {
    window.clearTimeout(timer);
    if (listeners) timer = window.setTimeout(refresh, ms);
  }
  async function refresh() {
    if (busy.value || !auth.token) return;
    const rev = generation;
    try {
      const { data } = await http.get<Snapshot>(endpoint + 'status', { timeout: 6000 });
      if (generation !== rev) return;
      state.value = data;
      if (!data.Running && data.Job?.ID === pending && ['failed', 'restored'].includes(data.Job.State)) pending = '';
      offline.value = false;
      error.value = '';
      if (pending && data.Job?.ID === pending && !data.Running && data.Job.State === 'success' && data.Current === data.Job.To) {
        pending = '';
        location.reload();
        return;
      }
      schedule(data.Checking || data.Running || data.Job?.State === 'restarting' ? 1200 : 60000);
    } catch (e: any) {
      if (generation !== rev) return;
      offline.value = !!pending || !!state.value?.Running;
      error.value = offline.value ? '' : e.response?.data?.error || '暂时无法获取更新状态';
      schedule(offline.value ? 2200 : 30000);
    }
  }
  function subscribe() {
    listeners++;
    if (listeners === 1) {
      if (!state.value || state.value.Running) refresh();
      else schedule(30000);
    }
    return () => { if (!--listeners) window.clearTimeout(timer); };
  }
  async function run(action: 'check' | 'settings' | 'install' | 'rollback', body: Record<string,unknown> = {}) {
    if (busy.value) return false;
    const rev = ++generation;
    busy.value = true;
    try {
      const { data } = await http.post<Snapshot>(endpoint + (action === 'check' ? 'check' : 'action'), { action, ...body });
      if (rev !== generation) return false;
      state.value = data;
      if (action === 'install' || action === 'rollback') pending = data.Job?.ID || '';
      error.value = '';
      return true;
    } catch (e: any) {
      if (rev !== generation) return false;
      error.value = e.response?.data?.error || '请求未确认，请检查更新历史后再试';
      return false;
    } finally {
      busy.value = false;
      schedule(1200);
    }
  }
  return { state, error, busy, offline, refresh, run, subscribe };
});
