<script setup>
import AccountAvatar from '@/components/AccountAvatar.vue';
import ConsoleLayout from '@/components/ConsoleLayout.vue';
import { ref, computed, watch, provide, onMounted, onUnmounted } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import {
  DashboardIcon,
  ServerIcon,
  CartIcon,
  TaskIcon,
  WalletIcon,
  TicketIcon,
  UserIcon,
  SecuredIcon,
  KeyIcon,
  MenuIcon,
  HomeIcon,
  SearchIcon,
  NotificationIcon,
  ChevronDownIcon,
  LogoutIcon,
  ShopIcon,
  ArrowLeftIcon,
  RefreshIcon,
  CloseIcon,
  BookIcon,
} from 'tdesign-icons-vue-next';
import { useOverview, money } from '@/web/desk/useOverview';
import { useSiteStore } from '@/stores/site';
import { useAuthStore } from '@/stores/auth';
import { getMe } from '@/services/user';
import { message } from '@/ui/feedback';
const site = useSiteStore();
const auth = useAuthStore();
const canManage = computed(() => !!auth.token && auth.profile?.role === 'admin' && auth.profile?.status === 'active');
const checking = ref(false);
async function enterAdmin() {
  if (!canManage.value || checking.value) return;
  const session = auth.token;
  checking.value = true;
  try {
    const { data } = await getMe();
    if (session !== auth.token || !route.path.startsWith('/console')) return;
    auth.profile = data;
    if (!canManage.value || !/^[a-zA-Z0-9]+$/.test(data.admin_path || '')) {
      message.warning('当前账号没有管理后台访问权限');
      return;
    }
    close();
    await router.push('/' + data.admin_path + '/login');
  } finally {
    checking.value = false;
  }
}
const overview = useOverview();
const { db, openNotice, selectedNotice, noticeAction, readAll } = overview;
provide('overview', overview);
function logout() {
  auth.logout();
  router.replace('/login');
}
function searchShortcut(e) {
  if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
    e.preventDefault();
    popup.value = 'search';
    searchBox.value?.focus();
  }
}
onMounted(() => document.addEventListener('keydown', searchShortcut));
onUnmounted(() => document.removeEventListener('keydown', searchShortcut));
import '@/web/desk/base.css';
import '@/web/desk/console.css';
import '@/web/desk/workbench.css';
import '@/web/desk/mobile.css';
const route = useRoute(),
  router = useRouter(),
  page = computed(() => route.path.split('/')[2] || ''),
  id = computed(() => Number(route.params.id));
const tabs = [
  ['', '总览', DashboardIcon],
  ['vps', '云服务器', ServerIcon],
  ['tickets', '工单', TicketIcon],
  ['billing', '费用', WalletIcon],
  ['profile', '我的', UserIcon],
];
const selectedTab = computed(
  () =>
    ({ 'api-keys': 'profile', realname: 'profile', orders: 'billing', buy: 'vps', cart: 'billing' })[
      page.value
    ] ?? page.value,
);
const groups = [
  [['', '控制台总览', DashboardIcon]],
  [
    ['vps', '云服务器', ServerIcon],
    ['buy', '选购云服务器', ShopIcon],
    ['cart', '购物车', CartIcon],
  ],
  [
    ['orders', '订单管理', TaskIcon],
    ['billing', '费用中心', WalletIcon],
    ['tickets', '我的工单', TicketIcon],
  ],
  [
    ['profile', '账号信息', UserIcon],
    ['realname', '实名认证', SecuredIcon],
    ['api-keys', 'API 密钥管理', KeyIcon],
  ],
];
const links = groups.flat(),
  current = computed(() => links.find((x) => x[0] === page.value) || links[0]);
const folded = ref(false);
const drawer = ref(false),
  popup = ref(''),
  query = ref(''),
  searchBox = ref();
const results = computed(() =>
  [
    ...links.map(([p, t]) => [t, path(p)]),
    ...db.vps.map((x) => [x.name + ' · ' + x.ip, path('vps/' + x.id)]),
    ...db.tickets.map((x) => [x.subject, path('tickets/' + x.id)]),
  ]
    .filter((x) => x[0].toLowerCase().includes(query.value.trim().toLowerCase()))
    .slice(0, 8),
);
function tabTap(p) {
  if (route.fullPath === path(p)) window.scrollTo({ top: 0, behavior: 'smooth' });
}
function path(p) {
  return '/console' + (p ? '/' + p : '');
}
function toggle(p) {
  drawer.value = false;
  popup.value = popup.value === p ? '' : p;
}
function close() {
  popup.value = '';
  drawer.value = false;
}
function menu() {
  if (window.innerWidth <= 900) drawer.value = !drawer.value;
  else folded.value = !folded.value;
  popup.value = '';
}
watch(
  () => route.fullPath,
  () => {
    close();
    query.value = '';
    selectedNotice.value = null;
    document.title = current.value[1] + ' - ' + site.siteName;
  },
  { immediate: true },
);
watch(page, (value) => {
  if (!value) overview.refresh();
});
</script>
<template>
  <ConsoleLayout
    class="yc workbench"
    :data-page="page || 'overview'"
    :data-detail="!!id"
    :class="{ folded, drawer }"
    @click="close"
    @keydown.esc="close"
  >
    <template #header>
      <button class="yc-icon" aria-label="切换导航" :aria-expanded="drawer" @click="menu">
        <MenuIcon />
      </button>
      <router-link to="/" class="yc-brand"
        ><img :src="site.logoUrl || '/mark.svg'" alt="" />{{ site.siteName }}</router-link
      >
      <router-link class="yc-desktop" to="/console"><HomeIcon /> 控制台</router-link>
      <div class="yc-search" :class="{ opened: popup === 'search' }">
        <button
          aria-label="搜索控制台"
          @click="
            drawer = false;
            popup = 'search';
            searchBox.focus();
          "
        >
          <SearchIcon /></button
        ><input
          ref="searchBox"
          placeholder="搜索功能、实例、工单"
          v-model="query"
          @focus="
            drawer = false;
            popup = 'search';
          "
          @click="popup = 'search'"
          @keydown.enter="results[0] && (router.push(results[0][1]), close())"
        /><button aria-label="关闭搜索" v-if="popup === 'search'" @click="close"><CloseIcon /></button>
        <div v-if="popup === 'search'" class="yc-pop">
          <small>{{ query ? '搜索结果' : '常用功能' }}</small
          ><router-link v-for="[t, url] in results" :to="url" :key="url" @click="close">{{ t }}</router-link>
          <p v-if="!results.length">未找到相关内容</p>
        </div>
      </div>
      <router-link class="yc-desktop" to="/docs">文档</router-link
      ><router-link class="yc-desktop" to="/console/tickets">工单</router-link
      ><router-link class="yc-desktop" to="/console/billing">费用</router-link>
      <router-link class="yc-icon" aria-label="购物车" to="/console/cart"
        ><CartIcon /><i v-if="db.cart.length"
      /></router-link>
      <button class="yc-icon" aria-label="消息通知" @click="toggle('news')">
        <NotificationIcon /><i v-if="db.notices.some((n) => !n.read)" />
      </button>
      <button class="yc-user" @click="toggle('user')" aria-label="账号菜单">
        <AccountAvatar :account="auth.profile" />
        <span class="yc-desktop">{{ db.name }}</span
        ><ChevronDownIcon />
      </button>
      <div v-if="popup === 'news'" class="yc-pop yc-right">
        <div class="yc-row"><b>消息中心</b><button class="yc-link" @click="readAll">全部已读</button></div>
        <p v-if="!db.notices.length">暂无消息</p>
        <button
          v-for="n in db.notices"
          :key="n.id"
          :class="{ 'yc-dim': n.read }"
          @click="close(); openNotice(n)"
        >{{ n.title }}</button>
      </div>
      <div v-if="popup === 'user'" class="yc-pop yc-right">
        <div class="yc-row">
          <b>{{ db.name }}</b
          ><span class="yc-tag">用户账号</span>
        </div>
        <small>账号 ID　{{ db.id || '—' }}</small>
        <div class="yc-balance">
          可用余额　¥{{ money(db.balance) }}
          <button
            class="yc-link"
            @click="
              router.push('/console/billing?tab=recharge');
              close();
            "
          >
            充值
          </button>
        </div>
        <router-link v-for="[p, t, I] in groups[3]" :to="path(p)" :key="p" @click="close"
          ><component :is="I" />{{ t }}</router-link
        >
        <button v-if="canManage" :disabled="checking" @click="enterAdmin"><SecuredIcon />管理后台</button>
        <button @click="logout"><LogoutIcon />退出登录</button>
      </div>
    </template>
    <template #overlay><div class="yc-shade" v-if="drawer"></div></template>
    <template #sidebar>
      <div v-for="(g, i) in groups" :key="i">
        <router-link
          v-for="[p, t, I] in g"
          :key="p"
          :to="path(p)"
          :title="t"
          :aria-label="t"
          @click="close"
          :class="{ selected: p === page }"
          ><component :is="I" /><span>{{ t }}</span></router-link
        >
      </div>
      <div class="yc-end">
        <button v-if="canManage" :disabled="checking" title="管理后台" @click="enterAdmin"
          ><SecuredIcon /><span>管理后台</span></button
        ><router-link to="/docs" title="帮助文档"><BookIcon /><span>帮助文档</span></router-link
        ><button @click="logout" title="退出登录"><LogoutIcon /><span>退出登录</span></button>
      </div>
    </template>
    <template #default>
      <div v-if="page" class="yc-heading">
        <button v-if="id" class="yc-icon" aria-label="返回列表" @click="router.push(path(page))">
          <ArrowLeftIcon />
        </button>
        <h1>
          {{
            id
              ? { vps: '实例详情', tickets: '工单号：' + id, orders: '订单详情' }[page] || current[1]
              : current[1]
          }}
        </h1>
        <router-link
          :to="page === 'tickets' ? '/docs/ticket' : page === 'vps' ? '/docs/instance' : '/docs'"
          class="yc-rightlink"
          ><BookIcon /> 帮助文档</router-link
        >
      </div>
      <div class="yc-body">
        <router-view :key="route.path" />
      </div>
      <div class="yc-foot">{{ site.settings.copyright_text || site.siteName }}</div>
    </template>
    <template #extras>
      <div v-if="page !== 'buy' && !drawer && !popup" class="p-tabs" role="navigation" aria-label="常用功能">
        <router-link
          v-for="[pathName, label, icon] in tabs"
          :key="pathName"
          :to="path(pathName)"
          :class="{ chosen: selectedTab === pathName }"
          @click="tabTap(pathName)"
        >
          <component :is="icon" /><span>{{ label }}</span>
        </router-link>
      </div>
    </template>
  </ConsoleLayout>
  <t-dialog
    :visible="!!selectedNotice"
    header="消息详情"
    width="min(440px, 92vw)"
    :footer="false"
    @close="selectedNotice = null"
  >
    <div v-if="selectedNotice" class="notice-detail">
      <strong>{{ selectedNotice.title }}</strong>
      <time v-if="selectedNotice.created_at">{{ new Date(selectedNotice.created_at).toLocaleString('zh-CN') }}</time>
      <div>{{ selectedNotice.content || '暂无更多内容' }}</div>
      <router-link v-if="noticeAction" :to="noticeAction[1]" @click="selectedNotice = null">
        {{ noticeAction[0] }} →
      </router-link>
    </div>
  </t-dialog>
</template>

<style scoped>
.notice-detail { display: grid; gap: 12px; overflow-wrap: anywhere; }
.notice-detail time { color: var(--td-text-color-secondary); font-size: 12px; }
.notice-detail div { max-height: 48dvh; overflow-y: auto; white-space: pre-wrap; }
.notice-detail a { color: var(--td-brand-color); justify-self: end; }
</style>
