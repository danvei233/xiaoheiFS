<script setup lang="ts">
import { Card as TCard } from 'tdesign-vue-next';
import { useSiteStore } from '@/stores/site';
import SiteLogoMedia from '@/components/brand/SiteLogoMedia.vue';
defineProps<{ title: string; admin?: boolean; description?: string }>();
const site = useSiteStore();
</script>
<template>
  <div class="xh-access">
    <header>
      <router-link class="access-brand" to="/"
        ><SiteLogoMedia :size="32" /><strong>{{ site.siteName }}</strong></router-link
      >
      <nav>
        <router-link to="/">首页</router-link><router-link to="/docs">文档</router-link
        ><router-link to="/help">帮助中心</router-link>
      </nav>
    </header>
    <main>
      <section class="intro">
        <h1>{{ admin ? '运营管理后台' : site.siteName }}</h1>
        <p>{{ admin ? '集中管理用户、订单和云资源' : '从选购到运维，在控制台管理你的云服务器' }}</p>
      </section>
      <TCard class="access-panel" :bordered="false">
        <h2>{{ title }}</h2>
        <p v-if="description">{{ description }}</p>
        <a-config-provider :theme="{ token: { borderRadius: 4, colorPrimary: '#0052d9', controlHeight: 38 } }"
          ><slot
        /></a-config-provider>
      </TCard>
    </main>
    <footer>{{ site.settings.copyright_text || site.siteName }}</footer>
  </div>
</template>
<style scoped>
.xh-access {
  min-height: 100vh;
  min-height: 100dvh;
  display: flex;
  flex-direction: column;
  background: #edf5ff url('/access.webp') center/cover no-repeat;
  color: #122343;
  --td-brand-color: #0052d9;
}
header,
main,
nav,
.access-brand {
  display: flex;
  align-items: center;
  gap: 24px;
}
header,
main {
  justify-content: space-between;
}
header {
  min-height: 68px;
  padding: 0 5%;
  background: #ffffffed;
  border-bottom: 1px solid #dce7fa;
}
.access-brand {
  font-size: 20px;
  gap: 10px;
  min-width: 0;
}
.access-brand strong {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
nav {
  white-space: nowrap;
}
a:hover {
  color: #0052d9;
}
main {
  flex: 1;
  width: min(84%, 1300px);
  margin: auto;
  padding: 48px 0;
}
.intro {
  align-self: flex-start;
  margin-top: 6vh;
  max-width: 50%;
  overflow-wrap: anywhere;
}
h1 {
  font-size: clamp(30px, 3vw, 48px);
  font-weight: 600;
  line-height: 1.4;
}
.intro p {
  font-size: 17px;
  color: #466080;
}
.access-panel {
  width: 442px;
  max-width: 100%;
  border-radius: 8px;
  box-shadow: 0 14px 44px #1947991a;
}
.access-panel :deep(.t-card__body) {
  padding: 34px 38px;
}
h2 {
  font-size: 24px;
  font-weight: 600;
  margin: 0 0 22px;
}
.access-panel p {
  margin: -12px 0 20px;
  color: #667894;
}
.access-panel :deep(a) {
  color: #0052d9;
}
.access-panel :deep(.ant-form-item) {
  margin-bottom: 18px;
}
.access-panel :deep(.t-button) {
  border-radius: 4px;
  min-height: 40px;
}
.access-panel :deep(.actions-row),
.access-panel :deep(.captcha-row),
.access-panel :deep(.captcha),
.access-panel :deep(.captcha-geetest),
.access-panel :deep(.verify-code) {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.access-panel :deep(.captcha-img) {
  flex: 0 0 112px;
  cursor: pointer;
  text-align: center;
}
.access-panel :deep(.captcha-img img) {
  width: 100%;
  height: 40px;
  object-fit: contain;
}
.access-panel :deep(.actions-row) {
  margin-bottom: 20px;
}
.access-panel :deep(.auth-footer) {
  text-align: center;
  margin-top: 18px;
}
footer {
  text-align: center;
  color: #526582;
  padding: 20px 0;
}
@media (max-width: 860px) {
  .intro {
    display: none;
  }
  main {
    width: calc(100% - 28px);
    justify-content: center;
    padding: 22px 0;
  }
  header {
    gap: 12px;
    min-height: 56px;
  }
  nav {
    gap: 12px;
  }
  nav a:first-child {
    display: none;
  }
  .access-brand {
    font-size: 17px;
  }
  .access-panel :deep(.t-card__body) {
    padding: 26px 20px;
  }
}
@media (prefers-reduced-motion: no-preference) {
  .access-panel {
    animation: access-enter 0.22s ease-out;
  }
  @keyframes access-enter {
    from {
      transform: translateY(7px);
      opacity: 0.5;
    }
  }
}
</style>
