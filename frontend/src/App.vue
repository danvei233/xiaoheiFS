<template>
  <Maintenance v-if="site.maintenanceMode" :message="site.maintenanceMessage" />
  <router-view v-else v-slot="{ Component, route }">
    <div v-if="pending" class="route-progress" role="status" aria-label="页面加载中"></div>
      <ErrorBoundary>
        <component :is="Component" :key="route.matched[0]?.path || route.path" />
      </ErrorBoundary>

  </router-view>
</template>

<script setup lang="ts">
import { useRouter } from "vue-router";
import { ref, onMounted, watch } from "vue";
import Maintenance from "@/pages/public/Maintenance.vue";
import ErrorBoundary from "@/components/ErrorBoundary.vue";
import { useSiteStore } from "@/stores/site";
import defaultFaviconUrl from "@/assets/brand/default-favicon.svg";

const site = useSiteStore();
const pending = ref(true);
const router = useRouter();
let destination = "";
router.beforeEach(to => { destination = to.fullPath; pending.value = true; });
router.afterEach(to => { if (to.fullPath === destination) pending.value = false; });
router.onError(() => { pending.value = false; });
router.isReady().then(() => { pending.value = false; });

site.setLang();
onMounted(async () => {
  // The bootstrap server exposes install APIs only.
  if (!/^\/install\/?$/.test(location.pathname)) await site.fetchSettings();
});

const setFavicon = (href?: string) => {
  const url = (href || "").trim() || defaultFaviconUrl;
  let link = document.querySelector("link[rel~='icon']") as HTMLLinkElement | null;
  if (!link) {
    link = document.createElement("link");
    link.rel = "icon";
    document.head.appendChild(link);
  }
  link.href = url;
};

watch(
  () => site.siteName,
  (name) => {
    if (name) {
      document.title = name;
    }
  },
  { immediate: true }
);

watch(
  () => site.faviconUrl,
  (url) => setFavicon(url),
  { immediate: true }
);
</script>

<style scoped>
.route-progress {position:fixed; inset:0 0 auto; height:3px; overflow:hidden; z-index:9999; background:#dceaff}
.route-progress::before {content:"";display:block;width:42%;height:100%;background:#0052d9; animation:route-load 1.1s ease-in-out infinite}
@keyframes route-load {from{transform:translateX(-100%)}to{transform:translateX(240%)}}
@media(prefers-reduced-motion:reduce){.route-progress::before{animation:none}}
</style>
