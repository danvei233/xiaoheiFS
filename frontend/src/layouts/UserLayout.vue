<template>
  <t-config-provider


  >
    <ConsoleFrame
      :brand="brandName"
      :title="breadcrumb"
      :collapsed="collapsed"
      :mobile="isMobile"
      @toggle="isMobile ? (mobileDrawerOpen = true) : (collapsed = !collapsed)"
    >
      <template #nav
        ><nav class="sidebar-nav">
          <div v-for="group in menuGroups" :key="group.title" class="menu-group">
            <div v-if="!collapsed && group.title" class="menu-group-title">
              <span>{{ group.title }}</span>
            </div>
            <div class="menu-items">
              <router-link
                v-for="item in group.items"
                :key="item.key"
                :to="item.key"
                class="menu-item"
                :title="item.label"
                :class="{ 'menu-item-active': isActive(item.key) }"
              >
                <component :is="item.icon" class="menu-icon" />
                <transition name="fade-slide">
                  <span v-if="!collapsed" class="menu-label">{{ item.label }}</span>
                </transition>
                <transition name="fade-slide">
                  <span v-if="!collapsed && item.badge" class="menu-badge">{{ item.badge }}</span>
                </transition>
              </router-link>
            </div>
          </div>
        </nav>
      </template>
      <template #actions
        ><div class="header-search">
          <SearchOutlined class="search-icon" />
          <input
            v-model="searchValue"
            type="text"
            placeholder="搜索功能、页面..."
            @focus="showSearchResults = true"
            @blur="handleSearchBlur"
          />
          <kbd v-if="!searchValue" class="search-hint">⌘K</kbd>
          <transition name="dropdown">
            <div v-if="showSearchResults && (searchValue || searchOptions.length)" class="search-results">
              <div v-if="!searchOptions.length" class="search-empty">未找到相关内容</div>
              <a
                v-for="opt in searchOptions"
                :key="opt.value"
                href="#"
                class="search-item"
                @click.prevent="navigateTo(opt.value)"
              >
                <component :is="getIconForRoute(opt.value)" class="search-item-icon" />
                <div class="search-item-content">
                  <div class="search-item-label">{{ opt.label }}</div>
                  <div class="search-item-path">{{ opt.value }}</div>
                </div>
              </a>
            </div>
          </transition>
        </div>

        <div class="xh-shortcuts">
          <router-link to="/docs">文档</router-link>
          <router-link to="/console/tickets">工单</router-link>
          <router-link to="/console/billing">费用</router-link>
          <router-link to="/console/cart" aria-label="购物车"><ShoppingCartOutlined /></router-link>
        </div>
        <!-- Theme Toggle -->
        <button
          class="icon-btn theme-toggle-btn"
          @click="toggleTheme"
          aria-label="切换主题"
          :title="isDarkMode ? '切换到亮色模式' : '切换到暗色模式'"
        >
          <BulbOutlined />
        </button>

        <!-- Notifications -->
        <ActionMenu  placement="bottom-right">
          <button class="icon-btn" aria-label="通知" @click="fetchNotifications">
            <t-badge :count="unreadCount" >
              <BellOutlined />
            </t-badge>
          </button>
          <template #content>
            <div class="notif-dropdown">
              <div class="notif-header">
                <h3>消息中心</h3>
                <t-button theme="primary" variant="text"  size="small" @click.stop="markAllRead">全部已读</t-button>
              </div>
              <t-tabs v-model="notifTab" size="small" @change="fetchNotifications">
                <t-tab-panel key="unread" label="未读" />
                <t-tab-panel key="read" label="已读" />
                <t-tab-panel key="all" label="全部" />
              </t-tabs>
              <div class="notif-list">
                <t-loading :loading="notifLoading">
                  <div v-if="!notifications.length" class="notif-empty">暂无消息</div>
                  <div v-for="item in notifications" :key="item.id" class="notif-item" @click="markRead(item)">
                    <div class="notif-icon">
                      <NotificationOutlined />
                    </div>
                    <div class="notif-content">
                      <div class="notif-title-row">
                        <span class="notif-item-title">{{ item.title || item.type }}</span>
                        <span class="notif-time">{{ formatTime(item.created_at) }}</span>
                      </div>
                      <div class="notif-text">{{ item.content }}</div>
                    </div>
                  </div>
                </t-loading>
              </div>
            </div>
          </template>
        </ActionMenu>

        <!-- Help -->
        <t-tooltip content="帮助中心">
          <button class="icon-btn" @click="goHelp">
            <QuestionCircleOutlined />
          </button>
        </t-tooltip>

        <!-- Divider -->
        <div class="header-divider"></div>

        <!-- User Menu -->
        <ActionMenu>
          <button class="user-btn">
            <t-avatar size="32px" :src="userAvatar">
              <UserOutlined />
            </t-avatar>
            <span class="user-btn-name">{{ displayName }}</span>
            <DownOutlined class="dropdown-arrow" />
          </button>
          <template #content>
            <div>
              <t-button variant="text" theme="default" @click="goProfile">
                <UserOutlined />
                <span>个人信息</span>
              </t-button>
              <t-divider />
              <t-button variant="text" theme="default" @click="logout">
                <LogoutOutlined />
                <span>退出登录</span>
              </t-button>
            </div>
          </template>
        </ActionMenu>
      </template>
      <router-view />
    </ConsoleFrame>
    <t-drawer :footer="false" :header="false"
      v-model:visible="mobileDrawerOpen"
      placement="left"
      :size="280"


      class="xh-drawer"
    >
      <div class="mobile-drawer-content">
        <div class="mobile-drawer-header">
          <div class="brand-logo">
            <SiteLogoMedia :size="32" />
          </div>
          <h2>{{ brandName }}</h2>
        </div>
        <nav class="mobile-nav">
          <div v-for="group in menuGroups" :key="group.title" class="mobile-menu-group">
            <div v-if="group.title" class="mobile-group-title">{{ group.title }}</div>
            <router-link
              v-for="item in group.items"
              :key="item.key"
              :to="item.key"
              class="mobile-menu-item"
              :class="{ 'mobile-menu-item-active': isActive(item.key) }"
              @click="mobileDrawerOpen = false"
            >
              <component :is="item.icon" class="mobile-menu-icon" />
              <span>{{ item.label }}</span>
              <span v-if="item.badge" class="mobile-menu-badge">{{ item.badge }}</span>
            </router-link>
          </div>
        </nav>
      </div>
    </t-drawer>
  </t-config-provider>
</template>
<script setup>

import ConsoleFrame from '@/components/ConsoleFrame.vue';
import { computed, ref, onMounted, onUnmounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useAuthStore } from '@/stores/auth';
import { useSiteStore } from '@/stores/site';
import { useCartStore } from '@/stores/cart';
import { useAppStore } from '@/stores/app';
import SiteLogoMedia from '@/components/brand/SiteLogoMedia.vue';
import {
  listNotifications,
  getUnreadCount,
  markNotificationRead,
  markAllNotificationsRead,
} from '@/services/user';
import { useBreakpoints } from "@/ui/feedback";
import { NotificationIcon as BellOutlined, HelpCircleIcon as QuestionCircleOutlined, UserIcon as UserOutlined, SearchIcon as SearchOutlined, LightbulbIcon as BulbOutlined, DashboardIcon as DashboardOutlined, ServerIcon as CloudServerOutlined, CartIcon as ShoppingCartOutlined, ApiIcon as ApiOutlined, File1Icon as FileTextOutlined, ServiceIcon as CustomerServiceOutlined, SecuredIcon as SafetyCertificateOutlined, WalletIcon as WalletOutlined, LogoutIcon as LogoutOutlined, ChevronDownIcon as DownOutlined, NotificationIcon as NotificationOutlined, SettingIcon as SettingOutlined } from "tdesign-icons-vue-next";

const route = useRoute();
const router = useRouter();
const auth = useAuthStore();
const site = useSiteStore();
const cart = useCartStore();
const app = useAppStore();
const screens = useBreakpoints();

const collapsed = ref(false);
const mobileDrawerOpen = ref(false);
const searchValue = ref('');
const showSearchResults = ref(false);
const notifTab = ref('unread');
const notifications = ref([]);
const notifLoading = ref(false);
const unreadCount = ref(0);

const isMobile = computed(() => !screens.value?.lg);

const menuGroups = computed(() => [
  {
    title: '',
    items: [{ key: '/console', label: '总览', icon: DashboardOutlined }],
  },
  {
    title: '云服务',
    items: [
      { key: '/console/vps', label: '云服务器', icon: CloudServerOutlined },
      { key: '/console/buy', label: '选购云服务器', icon: ShoppingCartOutlined },
    ],
  },
  {
    title: '订单与财务',
    items: [
      {
        key: '/console/cart',
        label: '购物车',
        icon: ShoppingCartOutlined,
        badge: cartCount.value > 0 ? cartCount.value : null,
      },
      { key: '/console/orders', label: '订单管理', icon: FileTextOutlined },
      { key: '/console/billing', label: '钱包充值', icon: WalletOutlined },
      { key: '/console/api-keys', label: 'API 管理', icon: ApiOutlined },
    ],
  },
  {
    title: '支持与设置',
    items: [
      { key: '/console/tickets', label: '工单中心', icon: CustomerServiceOutlined },
      { key: '/console/realname', label: '实名认证', icon: SafetyCertificateOutlined },
      { key: '/console/profile', label: '个人设置', icon: SettingOutlined },
    ],
  },
]);

const cartCount = computed(() => cart.items?.length || 0);

const links = computed(() => menuGroups.value.flatMap((group) => group.items));
const isActive = (path) => selectedKey.value === path;
const selectedKey = computed(() => {
  const root = route.path.split('/').slice(0, 3).join('/');
  return links.value.some((item) => item.key === root) ? root : '/console';
});
const breadcrumb = computed(() => links.value.find((item) => item.key === selectedKey.value)?.label || '总览');

const displayName = computed(() => auth.profile?.username || '用户');
const brandName = computed(() => site.siteName || '控制台');
const userAvatar = computed(() => {
  const qq = auth.profile?.qq;
  if (!qq) return '';
  return `https://q1.qlogo.cn/g?b=qq&nk=${qq}&s=100`;
});

// Theme
const isDarkMode = computed(() => app.isDarkMode);

const toggleTheme = () => {
  app.toggleConsoleTheme();
};

const searchOptions = computed(() => {
  const keyword = searchValue.value.trim().toLowerCase();
  const allItems = links.value;
  const filtered = keyword ? allItems.filter((item) => item.label.toLowerCase().includes(keyword)) : allItems;
  return filtered.map((item) => ({ label: item.label, value: item.key }));
});

const getIconForRoute = (route) => {
  const item = menuGroups.value.flatMap((g) => g.items).find((i) => i.key === route);
  return item?.icon || DashboardOutlined;
};

const navigateTo = (path) => {
  router.push(path);
  searchValue.value = '';
  showSearchResults.value = false;
};

const handleSearchBlur = () => {
  setTimeout(() => {
    showSearchResults.value = false;
  }, 200);
};

const logout = () => {
  auth.logout();
  router.replace('/login');
};

const goProfile = () => router.push('/console/profile');
const goHelp = () => router.push('/help');

const fetchUnreadCount = async () => {
  const res = await getUnreadCount();
  unreadCount.value = res.data?.unread || 0;
};

const fetchNotifications = async () => {
  notifLoading.value = true;
  try {
    const status = notifTab.value === 'all' ? undefined : notifTab.value;
    const res = await listNotifications({ status, limit: 20, offset: 0 });
    notifications.value = res.data?.items || [];
  } finally {
    notifLoading.value = false;
  }
};

const markRead = async (item) => {
  if (!item?.id) return;
  await markNotificationRead(item.id);
  await fetchUnreadCount();
  await fetchNotifications();
};

const markAllRead = async () => {
  await markAllNotificationsRead();
  await fetchUnreadCount();
  await fetchNotifications();
};

const formatTime = (value) => {
  if (!value) return '';
  const dt = new Date(value);
  if (Number.isNaN(dt.getTime())) return value;
  return dt.toLocaleString('zh-CN', { hour12: false });
};

// Keyboard shortcut for search
const handleKeydown = (e) => {
  if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
    e.preventDefault();
    document.querySelector('.header-search input')?.focus();
  }
  if (e.key === 'Escape') {
    showSearchResults.value = false;
  }
};

onMounted(() => {
  app.initConsoleTheme();
  if (!auth.profile && auth.token) {
    auth.fetchMe();
  }
  if (auth.token) {
    fetchUnreadCount();
  }
  document.addEventListener('keydown', handleKeydown);
});

onUnmounted(() => {
  document.documentElement.classList.remove('console-dark');
  document.documentElement.removeAttribute('theme-mode');
  document.removeEventListener('keydown', handleKeydown);
});
</script>

<style>
@import '@/styles/console-dark.css';
</style>

<style scoped>
.search-results {
  position: absolute;
  top: calc(100% + 8px);
  left: 0;
  right: 0;
  background: var(--card, #fff);
  border-radius: 4px;
  box-shadow: var(--shadow-lg);
  border: 1px solid var(--border);
  overflow: hidden;
  z-index: 100;
}

.search-empty {
  padding: 24px;
  text-align: center;
  color: var(--text-tertiary);
  font-size: 14px;
}

.search-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  text-decoration: none;
  transition: all 0.15s ease;
}

.search-item:hover {
  background: var(--bg-secondary);
}

.search-item-icon {
  font-size: 16px;
  color: var(--text-secondary);
}

.search-item-content {
  flex: 1;
}

.search-item-label {
  font-size: 14px;
  font-weight: 500;
  color: var(--text-primary);
}

.search-item-path {
  font-size: 12px;
  color: var(--text-tertiary);
  margin-top: 2px;
}

.notif-dropdown {
  width: min(380px, calc(100vw - 24px));
  background: var(--card, #fff);
  border-radius: 4px;
  box-shadow: var(--shadow-lg);
  overflow: hidden;
}

.notif-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 16px 12px;
  border-bottom: 1px solid var(--border);
}

.notif-header h3 {
  font-size: 15px;
  font-weight: 700;
  margin: 0;
  color: var(--text-primary);
}

.notif-dropdown :deep(.t-tabs) {
  padding: 0 16px;
  margin-bottom: 0;
}

.notif-dropdown :deep(.t-tabs__nav) {
  margin-bottom: 12px;
}

.notif-list {
  max-height: 400px;
  overflow-y: auto;
  padding: 0 16px 16px;
}

.notif-empty {
  padding: 40px 20px;
  text-align: center;
  color: var(--text-tertiary);
  font-size: 14px;
}

.notif-item {
  display: flex;
  gap: 12px;
  padding: 12px;
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.notif-item:hover {
  background: var(--bg-secondary);
}

.notif-icon {
  width: 36px;
  height: 36px;
  background: var(--primary-gradient-subtle);
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--primary);
  flex-shrink: 0;
}

.notif-content {
  flex: 1;
  min-width: 0;
}

.notif-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 4px;
}

.notif-item-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
}

.notif-time {
  font-size: 12px;
  color: var(--text-tertiary);
  white-space: nowrap;
}

.notif-text {
  font-size: 13px;
  color: var(--text-secondary);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
