import { computed, onMounted, reactive, ref } from 'vue';
import { useAuthStore } from '@/stores/auth';
import { useCartStore } from '@/stores/cart';
import {
  getDashboard,
  getWallet,
  getRealNameStatus,
  listNotifications,
  markNotificationRead,
  markAllNotificationsRead,
  listVps,
  listTickets,
  listOrders,
} from '@/services/user';
import { normalizeWallet } from '@/utils/wallet';
import { vpsSpec } from '@/utils/vpsSpec';
import { message } from '@/ui/feedback';

export const money = (n) => (n == null ? '—' : Number(n).toFixed(2));
export const date = (t) => (t ? new Date(t).toLocaleDateString('zh-CN') : '—');
export const region = (v) => v.region || v.region_name || '—';
export const planOf = (v) => ({ cpu: vpsSpec(v).cpu, ram: vpsSpec(v).memory_gb });
export const labels = {
  running: '运行中',
  locked: '已锁定',
  stopped: '已关机',
  suspended: '已暂停',
  expired: '已过期',
  provisioning: '开通中',
  pending: '待处理',
  open: '已提交',
  waiting_user: '待我回复',
  waiting_admin: '待客服回复',
  closed: '已关闭',
};

export function useOverview() {
  const auth = useAuthStore(),
    cart = useCartStore();
  const expense = ref(null);
  const db = reactive({
    name: computed(() => auth.profile?.username || '用户'),
    cart: computed(() => cart.items),
    id: computed(() => auth.profile?.id),
    verified: false,
    balance: null,
    notices: [],
    vps: [],
    tickets: [],
    pending: 0,
  });
  const activeTickets = computed(() => db.tickets.filter((t) => t.status !== 'closed'));
  const expiring = computed(() =>
    db.vps.filter((v) => v.expires >= Date.now() && v.expires < Date.now() + 7 * 86400000),
  );
  const pending = computed(() => db.pending);
  async function read(item) {
    if (item.read) return;
    await markNotificationRead(item.id);
    item.read = true;
  }
  async function readAll() {
    await markAllNotificationsRead();
    db.notices.forEach((n) => (n.read = true));
  }
  async function refresh() {
    const requests = await Promise.allSettled([
      listVps().then(
        ({ data }) =>
          (db.vps = (data.items || []).map((v) => ({
            ...v,
            ip: v.access_info?.remote_ip || v.access_info?.ip || v.ip || '',
            expires: Date.parse(v.expire_at),
          }))),
      ),
      listTickets({ limit: 100, offset: 0 }).then(({ data }) => (db.tickets = data.items || [])),
      getWallet().then(({ data }) => (db.balance = normalizeWallet(data).balance)),
      listNotifications({ limit: 20, offset: 0 }).then(
        ({ data }) =>
          (db.notices = (data.items || []).map((n) => ({
            ...n,
            read: n.status === 'read' || !!n.read_at,
            url: /ticket/.test(n.type)
              ? '/console/tickets'
              : /order/.test(n.type)
                ? '/console/orders'
                : /vps/.test(n.type)
                  ? '/console/vps'
                  : '/announcements',
          }))),
      ),
      getRealNameStatus().then(
        ({ data }) => (db.verified = data.verified || data.verification?.status === 'verified'),
      ),
      listOrders({ status: 'pending_payment', limit: 1, offset: 0 }).then(
        ({ data }) => (db.pending = data.total ?? data.items?.length ?? 0),
      ),
      getDashboard().then(({ data }) => (expense.value = data.spend_30d ?? 0)),
    ]);
    if (requests.some((r) => r.status === 'rejected')) message.warning('部分控制台数据加载失败，请刷新重试');
  }
  onMounted(() => {
    if (!auth.profile && auth.token) auth.fetchMe().catch(() => {});
    if (!cart.loading) cart.fetchCart().catch(() => {});
    refresh();
  });
  return { db, read, readAll, refresh, activeTickets, expiring, pending, expense };
}
