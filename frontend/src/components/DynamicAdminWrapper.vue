<template>
  <AdminLayout>
    <component :is="pageComponent" :key="route.path" />
  </AdminLayout>
</template>
<script setup lang="ts">
import { computed, defineAsyncComponent, h, type Component } from 'vue';
import { useRoute } from 'vue-router';
import AdminLayout from '@/layouts/AdminLayout.vue';
import { adminPage } from '@/router/adminPage';
const route = useRoute();
const routeMap: Record<string, () => Promise<any>> = {
  '': () => import('@/pages/admin/Dashboard.vue'),
  console: () => import('@/pages/admin/Dashboard.vue'),
  'revenue-analytics': () => import('@/pages/admin/RevenueAnalytics.vue'),
  orders: () => import('@/pages/admin/Orders.vue'),
  'wallet/orders': () => import('@/pages/admin/WalletOrders.vue'),
  vps: () => import('@/pages/admin/Vps.vue'),
  probes: () => import('@/pages/admin/Probes.vue'),
  users: () => import('@/pages/admin/Users.vue'),
  'user-tiers': () => import('@/pages/admin/UserTiers.vue'),
  coupons: () => import('@/pages/admin/Coupons.vue'),
  admins: () => import('@/pages/admin/Admins.vue'),
  'permission-groups': () => import('@/pages/admin/PermissionGroups.vue'),
  profile: () => import('@/pages/admin/Profile.vue'),
  catalog: () => import('@/pages/admin/Catalog.vue'),
  systems: () => import('@/pages/admin/Systems.vue'),
  'settings/update': () => import('@/pages/admin/settings/Update.vue'),
  'settings/site': () => import('@/pages/admin/settings/Site.vue'),
  'settings/auth': () => import('@/pages/admin/settings/Auth.vue'),
  'settings/captcha': () => import('@/pages/admin/settings/Captcha.vue'),
  'settings/email': () => import('@/pages/admin/settings/Email.vue'),
  'settings/sms': () => import('@/pages/admin/settings/SMS.vue'),
  'settings/apikey': () => import('@/pages/admin/settings/ApiKey.vue'),
  'settings/webhook': () => import('@/pages/admin/settings/Webhook.vue'),
  'settings/payments': () => import('@/pages/admin/settings/Payments.vue'),
  'settings/fcm': () => import('@/pages/admin/settings/Fcm.vue'),
  'settings/pricing': () => import('@/pages/admin/settings/Pricing.vue'),
  'settings/lifecycle': () => import('@/pages/admin/settings/Lifecycle.vue'),
  'settings/plugins': () => import('@/pages/admin/settings/PluginCenter.vue'),
  'realname/providers': () => import('@/pages/admin/realname/Providers.vue'),
  'realname/config': () => import('@/pages/admin/realname/Config.vue'),
  'realname/records': () => import('@/pages/admin/realname/Records.vue'),
  'scheduled-tasks': () => import('@/pages/admin/ScheduledTasks.vue'),
  debug: () => import('@/pages/admin/Debug.vue'),
  'automation-tasks': () => import('@/pages/admin/AutomationTasks.vue'),
  audit: () => import('@/pages/admin/Audit.vue'),
  tickets: () => import('@/pages/admin/Tickets.vue'),
  'cms/categories': () => import('@/pages/admin/cms/Categories.vue'),
  'cms/posts': () => import('@/pages/admin/cms/Posts.vue'),
  'cms/blocks': () => import('@/pages/admin/cms/Blocks.vue'),
  'cms/nav-items': () => import('@/pages/admin/cms/NavItems.vue'),
  'cms/uploads': () => import('@/pages/admin/cms/Uploads.vue'),
  'tickets/:id': () => import('@/pages/admin/TicketDetail.vue'),
  'probes/:id': () => import('@/pages/admin/ProbeDetail.vue'),
  '404': () => import('@/pages/public/NotFound.vue'),
};

// Cache definitions, never mounted pages or user data.
const pages = new Map<string, Component>();
const pageComponent = computed(() => {
  const path = adminPage(route.path).key;
  const key = Object.prototype.hasOwnProperty.call(routeMap, path) ? path : '404';
  if (!pages.has(key))
    pages.set(
      key,
      defineAsyncComponent({
        loader: routeMap[key],
        delay: 150,
        loadingComponent: () => h('div', { role: 'status' }, '正在加载…'),
      }),
    );
  return pages.get(key);
});
</script>
