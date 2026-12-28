<script setup>
import HelpLink from "@/components/HelpLink.vue";
import AdminAppApproval from '@/components/AdminAppApproval.vue';
import AccountAvatar from '@/components/AccountAvatar.vue';
import ConsoleLayout from '@/components/ConsoleLayout.vue';
import {
  listAdminOrders,
  listUserIdentities,
  listAdminTickets,
  admin2FAUnlock,
  adminSetupTwoFA,
  adminConfirmTwoFA,
} from '@/services/admin';
import { http } from '@/services/http';
import QRCode from 'qrcode';
import { useSystemUpdate } from '@/stores/systemUpdate';
import { computed, provide, ref, shallowReactive, watch, onMounted, onUnmounted } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { useAdminAuthStore } from '@/stores/adminAuth';
import { useSiteStore } from '@/stores/site';

import { message, useBreakpoints } from '@/ui/feedback';
import {
  ActivityIcon,
  BugIcon,
  CartIcon,
  ChartLineIcon,
  ChatIcon,
  ChevronDownIcon,
  CloseIcon,
  CloudUploadIcon,
  CreditcardIcon,
  DashboardIcon,
  FileSearchIcon,
  FileIcon,
  HelpCircleIcon,
  HomeIcon,
  JumpIcon,
  KeyIcon,
  LayersIcon,
  LinkIcon,
  LogoutIcon,
  MailIcon,
  MenuFoldIcon,
  MenuIcon,
  MenuUnfoldIcon,
  NotificationIcon,
  SearchIcon,
  SecuredIcon,
  ServerIcon,
  ServiceIcon,
  SettingIcon,
  TaskIcon,
  TimeIcon,
  ToolsIcon,
  UserIcon,
  UsergroupIcon,
  ViewModuleIcon,
  WalletIcon,
} from 'tdesign-icons-vue-next';
const admin = useAdminAuthStore(),
  site = useSiteStore(),
  router = useRouter(),
  route = useRoute();
// 获取当前管理端路径
const getCurrentAdminPath = () => {
  const pathSegments = route.path.split('/').filter(Boolean);
  return pathSegments[0] || 'admin';
};

// 构建管理端URL
const buildAdminUrl = (subPath) => {
  const adminPath = getCurrentAdminPath();
  return `/${adminPath}${subPath}`;
};

const updates = useSystemUpdate();
const isPrimary = computed(() => admin.profile?.permissions?.includes('*'));
let unsubscribeUpdates;
onUnmounted(() => unsubscribeUpdates?.());
const grantedPerms = computed(() => admin.profile?.permissions || []);
const hasPermission = (required) => {
  const requiredPerm = String(required || '').trim();
  if (!requiredPerm) return true;

  const perms = grantedPerms.value;
  if (!Array.isArray(perms) || perms.length === 0) return false;

  for (const p of perms) {
    if (p === '*' || p === requiredPerm) return true;
    if (typeof p === 'string' && p.endsWith('*')) {
      const prefix = p.slice(0, -1);
      if (requiredPerm.startsWith(prefix)) return true;
    }
  }
  return false;
};

const hasAnyPermission = (requirements) => {
  if (!requirements || requirements.length === 0) return true;
  return requirements.some((r) => hasPermission(r));
};

const menuTree = computed(() => {
  const adminPath = getCurrentAdminPath();
  return [
    {
      key: `/${adminPath}/console`,
      label: '运营总览',
      icon: DashboardIcon,
      requireAny: ['dashboard.overview'],
    },
    {
      key: `/${adminPath}/revenue-analytics`,
      label: '收入统计',
      icon: ChartLineIcon,
      requireAny: ['dashboard.revenue_analytics_overview', 'dashboard.revenue'],
    },
    {
      key: 'group-trade',
      label: '交易与资源',
      icon: CartIcon,
      children: [
        { key: `/${adminPath}/orders`, label: '订单审核', icon: TaskIcon, requireAny: ['order.list'] },
        {
          key: `/${adminPath}/wallet/orders`,
          label: '钱包订单',
          icon: WalletIcon,
          requireAny: ['wallet_order.list'],
        },
        { key: `/${adminPath}/vps`, label: 'VPS 管理', icon: ServerIcon, requireAny: ['vps.list'] },
        { key: `/${adminPath}/probes`, label: '探针监控', icon: ActivityIcon, requireAny: ['probe.list'] },
        {
          key: `/${adminPath}/catalog`,
          label: '售卖目录',
          icon: ViewModuleIcon,
          requireAny: [
            'regions.list',
            'plan_group.list',
            'line.list',
            'packages.list',
            'system_image.list',
            'billing_cycle.list',
          ],
        },
        {
          key: `/${adminPath}/systems`,
          label: '系统镜像',
          icon: LayersIcon,
          requireAny: ['system_image.list'],
        },
      ],
    },
    {
      key: 'group-support',
      label: '用户与客服',
      icon: UsergroupIcon,
      children: [
        { key: `/${adminPath}/users`, label: '用户管理', icon: UsergroupIcon, requireAny: ['user.list'] },
        { key: `/${adminPath}/user-tiers`, label: '用户等级', icon: SecuredIcon, requireAny: ['user.list'] },
        { key: `/${adminPath}/coupons`, label: '优惠码', icon: ChartLineIcon, requireAny: ['settings.view'] },
        { key: `/${adminPath}/tickets`, label: '工单管理', icon: ServiceIcon, requireAny: ['tickets.list'] },
        {
          key: `/${adminPath}/realname/providers`,
          label: '实名供应商',
          icon: ViewModuleIcon,
          requireAny: ['realname.list'],
        },
        {
          key: `/${adminPath}/realname/config`,
          label: '实名认证配置',
          icon: SecuredIcon,
          requireAny: ['realname.view'],
        },
        {
          key: `/${adminPath}/realname/records`,
          label: '实名认证记录',
          icon: FileSearchIcon,
          requireAny: ['realname.list'],
        },
      ],
    },
    {
      key: 'group-cms',
      label: '内容运营',
      icon: FileIcon,
      children: [
        {
          key: `/${adminPath}/cms/categories`,
          label: '文章分类',
          icon: ViewModuleIcon,
          requireAny: ['cms_category.list'],
        },
        { key: `/${adminPath}/cms/posts`, label: '文章内容', icon: FileIcon, requireAny: ['cms_post.list'] },
        {
          key: `/${adminPath}/cms/blocks`,
          label: '页面模块',
          icon: LayersIcon,
          requireAny: ['cms_block.list'],
        },
        {
          key: `/${adminPath}/cms/nav-items`,
          label: '导航菜单',
          icon: MenuIcon,
          requireAny: ['settings.view'],
        },
        {
          key: `/${adminPath}/cms/uploads`,
          label: '媒体资源',
          icon: CloudUploadIcon,
          requireAny: ['upload.list'],
        },
      ],
    },
    {
      key: 'group-platform',
      label: '平台配置',
      icon: SettingIcon,
      children: [
        {
          key: `/${adminPath}/settings/update`, label: '系统更新', icon: SettingIcon, requireAny: ['*'],
        },
        {
          key: `/${adminPath}/settings/site`,
          label: '站点设置',
          icon: SettingIcon,
          requireAny: ['settings.view'],
        },
        {
          key: `/${adminPath}/settings/auth`,
          label: '登录与注册',
          icon: SecuredIcon,
          requireAny: ['settings.view'],
        },
        {
          key: `/${adminPath}/settings/pricing`,
          label: '价格与退款',
          icon: ChartLineIcon,
          requireAny: ['settings.view'],
        },
        {
          key: `/${adminPath}/settings/payments`,
          label: '支付设置',
          icon: CreditcardIcon,
          requireAny: ['payment.list'],
        },
        {
          key: `/${adminPath}/settings/lifecycle`,
          label: '生命周期',
          icon: TimeIcon,
          requireAny: ['settings.view'],
        },
        {
          key: `/${adminPath}/settings/plugins`,
          label: '插件中心',
          icon: ToolsIcon,
          requireAny: ['plugin.list'],
        },
        { key: `/${adminPath}/settings/webhook`, label: 'Webhook', icon: LinkIcon, requireAny: ['robot.view'] },
        {
          key: `/${adminPath}/scheduled-tasks`,
          label: '计划任务',
          icon: TimeIcon,
          requireAny: ['scheduled_tasks.list'],
        },
      ],
    },
    {
      key: 'group-notify',
      label: '通知与集成',
      icon: ChatIcon,
      children: [
        {
          key: `/${adminPath}/settings/email`,
          label: '邮件与模板',
          icon: MailIcon,
          requireAny: ['smtp.view', 'email_template.list'],
        },
        {
          key: `/${adminPath}/settings/sms`,
          label: '短信设置',
          icon: ChatIcon,
          requireAny: ['sms.view', 'sms_template.list'],
        },
        {
          key: `/${adminPath}/settings/fcm`,
          label: 'FCM 推送',
          icon: NotificationIcon,
          requireAny: ['settings.view'],
        },
      ],
    },
    {
      key: 'group-security',
      label: '安全与审计',
      icon: KeyIcon,
      children: [
        { key: `/${adminPath}/admins`, label: '管理员列表', icon: UserIcon, requireAny: ['admin.list'] },
        {
          key: `/${adminPath}/permission-groups`,
          label: '权限组',
          icon: KeyIcon,
          requireAny: ['permission_group.list'],
        },
        {
          key: `/${adminPath}/settings/apikey`,
          label: 'API Keys',
          icon: KeyIcon,
          requireAny: ['api_key.list'],
        },
        {
          key: `/${adminPath}/settings/captcha`,
          label: '验证码设置',
          icon: SecuredIcon,
          requireAny: ['settings.view'],
        },
        { key: `/${adminPath}/audit`, label: '审计日志', icon: SettingIcon, requireAny: ['audit_log.view'] },
        { key: `/${adminPath}/automation-tasks`, label: "自动化任务", icon: ActivityIcon, requireAny: ["audit_log.view"] },
        {
          key: `/${adminPath}/debug`,
          label: '调试中心',
          icon: BugIcon,
          requireAny: ['debug.view', 'debug.list'],
        },
      ],
    },
    { key: `/${adminPath}/profile`, label: '个人资料', icon: UserIcon },
  ];
});

const screens = useBreakpoints(),
  mobile = computed(() => !screens.value.md),
  open = ref(false),
  fold = ref(false),
  expanded = ref(['group-trade']),
  query = ref(''),
  searching = ref(false),
  account = ref(false);
const allowed = (item) => hasAnyPermission(item.requireAny);
const nav = computed(() =>
  menuTree.value
    .filter(allowed)
    .map((x) => (x.children ? { ...x, children: x.children.filter(allowed) } : x))
    .filter((x) => !x.children || x.children.length),
);
const links = computed(() => nav.value.flatMap((x) => x.children || [x]));
const active = computed(() => route.path.replace(/\/\d+$/, ''));
const results = computed(() =>
  links.value
    .filter((x) => (x.label + x.key).toLowerCase().includes(query.value.trim().toLowerCase()))
    .slice(0, 9),
);
function toggle(key) {
  expanded.value = expanded.value.includes(key)
    ? expanded.value.filter((k) => k !== key)
    : [...expanded.value, key];
}
function close() {
  open.value = false;
  searching.value = false;
  account.value = false;
  query.value = '';
}
watch(
  [() => route.path, nav],
  () => {
    close();
    const parent = nav.value.find((g) => g.children?.some((x) => x.key === active.value));
    if (parent && !expanded.value.includes(parent.key)) toggle(parent.key);
  },
  { immediate: true },
);
function visit(key) {
  close();
  if (key) router.push(key);
}
function escape(e) {
  if (e.key === 'Escape') close();
}
onMounted(() => window.addEventListener('keydown', escape));
onUnmounted(() => window.removeEventListener('keydown', escape));
const adminName = computed(() => admin.profile?.username || '管理员');
const mfaForm = ref({
  password: '',
  totpCode: '',
});
const mfaSecret = ref('');
const mfaQRCode = ref('');
const mfaLoading = ref({
  setup: false,
  confirm: false,
});

const mfaModalOpen = computed(() => (admin.mfaBindRequired || admin.mfaRequired) && !admin.mfaUnlocked);
const mfaTitle = computed(() => (admin.mfaBindRequired ? '管理员 2FA 绑定' : '管理员 2FA 解锁'));

const resetMfaForm = () => {
  mfaForm.value.password = '';
  mfaForm.value.totpCode = '';
  mfaSecret.value = '';
  mfaQRCode.value = '';
};

const handleSetup2FA = async () => {
  if (!admin.mfaBindRequired || mfaLoading.value.setup) return;
  mfaLoading.value.setup = true;
  try {
    const password = String(mfaForm.value.password || '').trim();
    const res = await adminSetupTwoFA({ password: password || undefined });
    mfaSecret.value = String(res.data?.secret || '');
    const url = String(res.data?.otpauth_url || '');
    if (!mfaSecret.value || !url) {
      message.error('生成绑定信息失败');
      resetMfaForm();
      return;
    }
    mfaQRCode.value = await QRCode.toDataURL(url, { width: 200, margin: 1 });
  } catch (error) {
    message.error(error?.response?.data?.error || '生成绑定信息失败');
  } finally {
    mfaLoading.value.setup = false;
  }
};

const handleConfirmOrUnlock = async () => {
  if (mfaLoading.value.confirm) return;
  const code = String(mfaForm.value.totpCode || '').trim();
  if (!/^\d{6}$/.test(code)) {
    message.warning('请输入 6 位 2FA 验证码');
    return;
  }
  mfaLoading.value.confirm = true;
  try {
    if (admin.mfaBindRequired) {
      if (!mfaSecret.value) {
        message.warning('请先生成绑定信息');
        return;
      }
      await adminConfirmTwoFA({ code });
    }
    const res = await admin2FAUnlock({ totp_code: code });
    const token = res.data?.access_token || '';
    if (token) {
      admin.setToken(token);
    }
    admin.setMfaGateState({
      mfaRequired: false,
      mfaBindRequired: false,
      mfaUnlocked: true,
      totpEnabled: true,
    });
    await loadProfile();
    resetMfaForm();
    message.success('2FA 已解锁');
  } catch (error) {
    message.error(error?.response?.data?.error || '2FA 校验失败');
  } finally {
    mfaLoading.value.confirm = false;
  }
};

const handleTotpInput = () => {
  const code = String(mfaForm.value.totpCode || '').trim();
  if (/^\d{6}$/.test(code)) {
    handleConfirmOrUnlock();
  }
};

const logout = () => {
  admin.logout();
  const adminPath = getCurrentAdminPath();
  router.replace(`/${adminPath}/login`);
};

// Only mount protected pages after the server has confirmed this session.
const ready = ref(false);
const failed = ref(false);
async function loadProfile() {
  failed.value = false;
  try {
    await admin.fetchProfile();
    if (isPrimary.value && !unsubscribeUpdates) unsubscribeUpdates = updates.subscribe();
    ready.value = true;
  } catch {
    failed.value = !mfaModalOpen.value;
  }
}
onMounted(() => {
  document.body.classList.add('admin-theme');
  if (!mfaModalOpen.value && admin.token) {
    loadProfile();
  }
});

watch(
  () => mfaModalOpen.value,
  (open) => {
    if (open) {
      ready.value = false;
      resetMfaForm();
    }
  },
);

onUnmounted(() => {
  document.body.classList.remove('admin-theme');
});

// Read the server-side cache only. The sidebar never fetches a registry.
const pluginNotice = ref(null)
let noticeUntil = 0
let pluginTimer;
let noticeGeneration = 0;
async function refreshPluginNotice() {
  if (!isPrimary.value) return;
  const revision = ++noticeGeneration;
  window.clearTimeout(pluginTimer);
  try {
    const {data} = await http.get('/admin/api/v1/plugin-market/summary');
    if (revision === noticeGeneration) pluginNotice.value = data;
  } catch {
    // The previous count remains visible during a temporary network outage.
  }
  if (revision === noticeGeneration && (pluginNotice.value?.Active || pluginNotice.value?.Checking))
    pluginTimer = window.setTimeout(refreshPluginNotice, 4000);
}
onMounted(() => window.addEventListener('plugin-task-change',refreshPluginNotice));
onUnmounted(() => {
  noticeGeneration++;
  window.clearTimeout(pluginTimer);
  window.removeEventListener('plugin-task-change',refreshPluginNotice);
});
const review = ref(null);
const support = ref(null);
let refreshId = 0;
async function refreshQueues() {
  const id = ++refreshId;
  if (isPrimary.value && Date.now() > noticeUntil) {
    noticeUntil = Date.now() + 5 * 60_000;
    void refreshPluginNotice()
  }
  const items = async (get, status) => (await get({ limit: 5, offset: 0, status })).data;
  await Promise.allSettled([
    hasPermission('order.list') &&
      items(listAdminOrders, 'pending_review').then((data) => {
        if (id === refreshId) review.value = data;
      }),
    hasPermission('tickets.list') &&
      Promise.all(['open', 'waiting_admin'].map((status) => items(listAdminTickets, status))).then((rows) => {
        if (id === refreshId)
          support.value = {
            total: rows.reduce((count, row) => count + Number(row.total || 0), 0),
            items: rows
              .flatMap((row) => row.items || [])
              .sort((a, b) => Date.parse(b.updated_at) - Date.parse(a.updated_at))
              .slice(0, 5),
          };
      }),
  ]);
}
watch([ready, active], ([loaded]) => {
  if (!loaded || mfaModalOpen.value) {
    ++refreshId;
    review.value = null;
    support.value = null;
  } else if (active.value !== buildAdminUrl('/console')) {
    refreshQueues();
  }
});
// Collect the identities rendered in this tick, including repeated rows and dialogs.
const identities = shallowReactive(new Map());
const pending = new Set();
let generation = 0;
watch([() => route.path, () => admin.profile?.id, () => hasPermission('user.list')], () => {
  generation++;
  identities.clear();
  pending.clear();
}, { flush: 'sync' });
function requestIdentity(id) {
  if (identities.has(id)) return;
  identities.set(id, null);
  pending.add(id);
  if (pending.size > 1) return;
  const current = generation;
  queueMicrotask(async () => {
    if (current !== generation) return;
    const ids = Array.from(pending);
    pending.clear();
    for (let i = 0; i < ids.length; i += 100) {
      if (current !== generation) return;
      const batch = ids.slice(i, i + 100);
      try {
        const { data } = await listUserIdentities(batch);
        if (current !== generation) return;
        for (const user of data.items) identities.set(user.id, user);
      } catch {
        if (current === generation) batch.forEach(id => identities.delete(id));
      }
    }
  });
}
provide('adminConsole', { identities, requestIdentity, hasPermission, buildAdminUrl, review, support, refreshQueues });
</script>
<template>
  <ConsoleLayout admin class="ops" :class="{ 'show-menu': open, 'hide-menu': fold && !mobile }">
    <template #header>
      <button class="ops-trigger" aria-label="切换导航" @click="mobile ? (open = !open) : (fold = !fold)">
        <component :is="mobile ? MenuIcon : fold ? MenuUnfoldIcon : MenuFoldIcon" />
      </button>
      <router-link class="ops-brand" to="/"
        ><img :src="site.logoUrl || '/mark.svg'" alt="" /><span>{{ site.siteName }}</span></router-link
      >
      <router-link v-if="isPrimary" class="ops-update" :to="buildAdminUrl('/settings/update')" aria-label="系统更新">
        <i v-if="updates.state?.Available" />{{ updates.state?.Available ? '发现新版本' : updates.state?.Current || '系统更新' }}
      </router-link>
      <router-link v-else class="ops-label" :to="buildAdminUrl('/console')">管理后台</router-link>
      <div v-if="!mobile || searching" class="ops-search">
        <t-input
          :autofocus="mobile"
          v-model="query"
          placeholder="搜索管理功能"
          clearable
          @focus="
            account = false;
            searching = true;
          "
          @enter="visit(results[0]?.key)"
        >
          <template #prefix-icon><SearchIcon /></template>
        </t-input>
        <div v-if="searching" class="ops-results" @click="close">
          <router-link v-for="x in results" :key="x.key" :to="x.key"
            ><component :is="x.icon" />{{ x.label }}</router-link
          >
          <t-empty v-if="!results.length" description="未找到相关功能" />
        </div>
      </div>
      <div class="ops-actions">
        <button
          v-if="mobile"
          aria-label="搜索"
          @click="
            account = false;
            searching = !searching;
          "
        >
          <component :is="searching ? CloseIcon : SearchIcon" />
        </button>
        <template v-else
          ><router-link to="/console">用户控制台 <JumpIcon /></router-link
          ><HelpLink admin>帮助文档</HelpLink></template
        >
        <router-link v-if="isPrimary && (pluginNotice?.Active || pluginNotice?.Checking)" :to="buildAdminUrl('/settings/plugins') + '?tab=jobs'" aria-live="polite" title="查看插件任务">
          {{ pluginNotice.Active ? '插件任务 ' + pluginNotice.Active : '检查中' }}
        </router-link>
        <router-link v-if="hasPermission('tickets.list')" :to="buildAdminUrl('/tickets')" title="待回复工单"
          ><t-badge :count="support?.total" size="small"><NotificationIcon size="19px" /></t-badge
        ></router-link>
        <button
          class="ops-user"
          aria-label="账户菜单"
          @click="
            searching = false;
            account = !account;
          "
        >
          <AccountAvatar :account="admin.profile" />
          <template v-if="!mobile">{{ adminName }} <ChevronDownIcon /></template>
        </button>
      </div>
      <div class="ops-results ops-account" v-if="account" @click="close">
        <router-link :to="buildAdminUrl('/profile')"><UserIcon />个人资料</router-link
        ><router-link to="/console"><JumpIcon />用户控制台</router-link
        ><HelpLink admin><HelpCircleIcon />帮助文档</HelpLink
        ><router-link to="/"><HomeIcon />返回官网</router-link>
        <button @click="logout"><LogoutIcon />退出登录</button>
      </div>
    </template>
    <template #overlay>
      <div
        v-if="!ready && !failed && !mfaModalOpen"
        class="switch-line"
        role="progressbar"
        aria-label="正在加载页面"
      />
      <div v-if="account || searching" class="ops-cover" @click="close" />
      <div v-if="open && mobile" class="ops-mask" @click="close" />
    </template>
    <template #sidebar>
      <nav>
        <template v-for="g in nav" :key="g.key">
          <template v-if="g.children">
            <button :aria-expanded="expanded.includes(g.key)" @click="toggle(g.key)">
              <component :is="g.icon" />{{ g.label
              }}<ChevronDownIcon class="chev" :class="{ up: expanded.includes(g.key) }" />
            </button>
            <div class="ops-sub" v-show="expanded.includes(g.key)">
              <router-link
                v-for="x in g.children"
                :key="x.key"
                :to="x.key"
                :class="{ current: active === x.key }"
                @click="close"
              >
                {{ x.label
                }}<small v-if="x.key.endsWith('/tickets') && support?.total">{{ support?.total }}</small
                ><small v-else-if="x.key === buildAdminUrl('/orders') && review?.total">{{
                  review?.total
                }}</small>
                <small v-else-if="x.key.endsWith('/settings/plugins') && (pluginNotice?.Revoked || pluginNotice?.Expired)" title="有撤销或安全信息过期，请查看插件中心">!</small>
                <small v-else-if="x.key.endsWith('/settings/plugins') && pluginNotice?.Updates">{{pluginNotice.Updates}}</small>
              </router-link>
            </div>
          </template>
          <router-link v-else :to="g.key" :class="{ current: active === g.key }" @click="close"
            ><component :is="g.icon" />{{ g.label }}</router-link
          >
        </template>
      </nav>
      <div class="ops-foot"><span />xiaoheiFS <small>管理后台</small></div>
    </template>
    <template #default>
      <slot v-if="ready && !mfaModalOpen" />
      <t-empty v-else-if="failed && !mfaModalOpen" type="fail" title="无法获取管理员资料">
        <template #action
          ><t-button theme="default" variant="outline" @click="loadProfile">重试</t-button></template
        >
      </t-empty>
      <t-skeleton v-else animation="gradient" />
    </template>
  </ConsoleLayout>
  <t-dialog
    :visible="mfaModalOpen"
    :header="null"
    :close-btn="false"
    :close-on-overlay-click="false"
    :close-on-esc-keydown="false"
    :footer="false"
    width="460px"
    class="admin-mfa-modal"
  >
    <div class="mfa-modal-head">
      <div class="mfa-modal-badge">
        <SecuredIcon />
      </div>
      <div class="mfa-modal-copy">
        <div class="mfa-modal-title">{{ mfaTitle }}</div>
        <div class="mfa-modal-subtitle">
          {{
            admin.mfaBindRequired ? '首次使用需完成绑定后继续管理操作' : '可使用动态验证码或管理员 App 验证'
          }}
        </div>
      </div>
    </div>
    <NoticeBox
      v-if="admin.mfaBindRequired"
      theme="warning"
      title="需要绑定 2FA 才能继续使用后台功能"
      class="mfa-alert"
    />
    <component
      :is="admin.mfaBindRequired ? 'div' : AdminAppApproval"
      v-if="mfaModalOpen"
      unlock
      :disabled="mfaLoading.confirm"
      @approved="resetMfaForm(); loadProfile()"
    >
    <t-form :data="mfaForm" reset-type="initial" label-align="top" class="mfa-form">
      <t-form-item name="password" v-if="admin.mfaBindRequired" label="登录密码">
        <t-input type="password" v-model="mfaForm.password" placeholder="用于生成绑定信息" class="mfa-input" />
      </t-form-item>
      <t-form-item v-if="admin.mfaBindRequired" label="生成绑定信息">
        <t-button
          theme="default"
          variant="outline"
          :loading="mfaLoading.setup"
          block
          class="mfa-setup-btn"
          @click="handleSetup2FA"
        >
          生成 2FA 绑定信息
        </t-button>
      </t-form-item>
      <div v-if="mfaSecret" class="twofa-setup">
        <div class="twofa-qr">
          <img v-if="mfaQRCode" :src="mfaQRCode" alt="2FA QRCode" />
        </div>
        <div class="twofa-meta">
          <div class="twofa-label">手动密钥</div>
          <div class="twofa-secret">{{ mfaSecret }}</div>
        </div>
      </div>
      <t-form-item name="totpCode" label="2FA 验证码">
        <t-input
          v-model="mfaForm.totpCode"
          placeholder="请输入 6 位验证码"
          :maxlength="6"
          inputmode="numeric"
          class="mfa-code-input"
          @change="handleTotpInput"
        />
      </t-form-item>
      <div class="mfa-helper">验证码每 30 秒更新，请使用最新口令。</div>
      <t-button
        theme="primary"
        variant="base"
        block
        class="mfa-confirm-btn"
        :loading="mfaLoading.confirm"
        @click="handleConfirmOrUnlock"
      >
        {{ admin.mfaBindRequired ? '完成绑定并解锁' : '解锁' }}
      </t-button>
    </t-form>
    </component>
  </t-dialog>
</template>
<style scoped>
.twofa-setup {
  display: flex;
  gap: 16px;
  align-items: center;
  margin-bottom: 16px;
}

.twofa-qr img {
  width: 140px;
  height: 140px;
  border-radius: 8px;
  border: 1px solid rgba(0, 0, 0, 0.08);
}

.twofa-meta {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.twofa-label {
  font-size: 12px;
  color: rgba(15, 23, 42, 0.6);
}

.twofa-secret {
  font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, monospace;
  font-size: 13px;
  padding: 6px 10px;
  background: #f5f7fb;
  border-radius: 6px;
  word-break: break-all;
}

.mfa-modal-head {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 14px;
}
.mfa-modal-badge {
  font-size: 28px;
  color: var(--td-brand-color);
}
.mfa-modal-title {
  font-size: 20px;
  font-weight: 600;
  color: var(--ink);
}
.mfa-modal-subtitle,
.mfa-helper {
  font-size: 13px;
  color: var(--muted);
}
.mfa-alert,
.mfa-helper {
  margin-bottom: 16px;
}
.mfa-code-input :deep(input) {
  font: 600 18px monospace;
  letter-spacing: 4px;
}
@media (max-width: 480px) {
  .twofa-setup {
    flex-direction: column;
  }
  .twofa-meta {
    max-width: 100%;
  }
}
</style>

<style scoped>
.ops-update { display:inline-flex; align-items:center; color:#fff; font-size:13px; gap:6px; white-space:nowrap; padding:6px; }
.ops-update i { width:7px; height:7px; border-radius:50%; background:#ff5959; }
@media(max-width:600px){
  .ops-update { font-size:11px; padding:2px; max-width:108px; overflow:hidden; }
  .ops-update i { flex:none; }
}
</style>
