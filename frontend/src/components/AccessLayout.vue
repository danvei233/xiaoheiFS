<script setup lang="ts">
import { ArrowLeftIcon, SecuredIcon } from "tdesign-icons-vue-next";
import { useSiteStore } from "@/stores/site";
import { buildAdminUrl } from "@/services/adminPath";
import SiteLogoMedia from "@/components/brand/SiteLogoMedia.vue";

defineProps<{ title: string; admin?: boolean; description?: string }>();
const site = useSiteStore();
</script>

<template>
  <div class="access">
    <div class="access-nav">
      <router-link class="brand" to="/">
        <SiteLogoMedia :size="42" :src="site.logoUrl || '/mark.svg'" />
        <strong>{{ site.siteName }}</strong>
      </router-link>
      <div>
        <router-link to="/docs">文档中心</router-link>
        <router-link to="/">
          <ArrowLeftIcon />
          返回首页
        </router-link>
      </div>
    </div>
    <main class="access-body">
      <div class="access-words">
        <h1>{{ admin ? "运营管理后台" : "一站式云资源管理" }}</h1>
        <p>{{ admin ? "集中管理用户、订单和云资源。" : "从选购到运维，随时掌握云服务器的运行状态。" }}</p>
      </div>
      <section class="access-panel">
        <h2>{{ title }}</h2>
        <p v-if="description" class="access-note">
          <SecuredIcon />
          {{ description }}
        </p>
        <slot />
      </section>
    </main>
    <footer class="access-foot">
      {{ site.settings.copyright_text || site.siteName }}　·　
      <router-link v-if="admin" to="/login">用户登录</router-link>
      <router-link v-else :to="buildAdminUrl('login')">管理员入口</router-link>
    </footer>
  </div>
</template>

<style scoped>
.access {
  --blue: #0062f5;
  --td-brand-color: var(--blue);
  --td-brand-color-hover: #217aff;
  --td-brand-color-active: #004ac9;
  --td-font-family: "PingFang SC", "Microsoft YaHei", "Noto Sans CJK SC", system-ui, sans-serif;
  min-height: 100dvh;
  display: flex;
  flex-direction: column;
  background: #edf5ff url("/access.webp") center center/cover no-repeat;
  color: #13203b;
  font: 14px/1.5 var(--td-font-family);
  -webkit-text-size-adjust: 100%;
}
.access-nav,
.access-nav > div,
.brand,
.access-panel :deep(.access-links),
.access-panel :deep(.access-code),
.access-panel :deep(.access-switch) {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
}
.access-nav {
  height: 74px;
  flex: none;
  padding: 0 5%;
  background: #ffffffdc;
  border-bottom: 1px solid #dce7fa;
  white-space: nowrap;
}
.brand {
  min-width: 0;
  gap: 8px;
  font-size: 22px;
  line-height: 1;
  letter-spacing: -0.6px;
  color: #101b33;
}
.brand strong {
  font-weight: 750;
  text-overflow: ellipsis;
  overflow: hidden;
}
.brand :deep(.site-logo-media) {
  flex: none;
}
.access a:hover,
.access-panel :deep(a:hover),
.access-panel :deep(.access-switch button:hover) {
  color: var(--blue);
}
.access-body {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 30px;
  width: min(84%, 1340px);
  margin: auto;
  padding: 48px 0;
}
.access-words {
  align-self: flex-start;
  margin-top: clamp(8px, 5vh, 65px);
}
.access h1,
.access h2 {
  margin: 0;
  color: #122343;
  font-weight: 600;
  line-height: 1.4;
  letter-spacing: 0;
  overflow-wrap: anywhere;
}
.access h1 {
  font-size: clamp(30px, 3vw, 49px);
}
.access-words p {
  font-size: 17px;
  color: #466080;
  margin: 14px 0 0;
}
.access h2 {
  font-size: 25px;
}
.access-panel {
  --access-gap: 20px;
  background: #fff;
  border-radius: 9px;
  padding: 42px;
  width: min(440px, 100%);
  box-shadow: 0 14px 52px #174c941c;
  display: grid;
  gap: var(--access-gap);
  grid-template-columns: 100%;
}
.access-panel :deep(.t-form) {
  display: grid;
  gap: var(--access-gap);
  grid-template-columns: 100%;
}
.access-panel :deep(.t-form__item) {
  margin: 0;
}
.access-panel :deep(.t-form__item .t-input__extra) {
  position: static;
  margin: 4px 0 0;
}
.access-panel :deep(.t-input),
.access-panel :deep(.t-button) {
  height: 46px;
  font-size: 15px;
}
.access-panel :deep(.t-button) {
  padding: 0 24px;
  border-radius: 3px;
}
.access-panel :deep(.t-button--theme-primary.t-button--variant-base:not(:disabled)) {
  background: linear-gradient(110deg, #0055ef, #0876ff);
  box-shadow: none;
  border: none;
}
.access-panel :deep(.t-button--theme-primary.t-button--variant-base:not(:disabled):hover) {
  background: #0052df;
}
.access-panel :deep(.access-switch) {
  border-bottom: 1px solid #e1e7ef;
  gap: 0;
  margin-bottom: 6px;
}
.access-panel :deep(.access-switch button) {
  padding: 0 0 14px;
  flex: 1;
  font-size: 16px;
  cursor: pointer;
  color: #13203b;
  background: none;
  border: 0;
  border-bottom: 2px solid transparent;
}
.access-panel :deep(.access-switch button.chosen) {
  color: var(--blue);
  border-color: currentColor;
  font-weight: 600;
}
.access-note {
  color: #607089;
  font-size: 13px;
  margin: -10px 0 0;
  display: flex;
  align-items: center;
  gap: 6px;
}
.access-panel :deep(.access-links),
.access-panel :deep(.access-direct) {
  color: var(--blue);
  text-align: center;
}
.access-panel :deep(.access-links a:first-child:not(:hover)),
.access-foot {
  color: #53647d;
}
.access-foot {
  text-align: center;
  font-size: 13px;
  padding: 24px;
}
.access-panel :deep(.access-code) {
  width: 100%;
}
.access-panel :deep(.access-code .t-input__wrap) {
  min-width: 0;
}
.access-panel :deep(.access-code .t-button) {
  flex-shrink: 0;
}
.access-panel :deep(.captcha-img) {
  flex: 0 0 112px;
  cursor: pointer;
  text-align: center;
  padding: 0;
  border: none;
  background: none;
}
.access-panel :deep(.captcha-img img) {
  display: block;
  width: 100%;
  height: 46px;
  object-fit: contain;
}
@media (max-width: 900px) {
  .access {
    background-position: 24% 0;
    background-size: auto 540px;
    background-color: #e0edff;
  }
  .access-body {
    flex-direction: column;
    padding: clamp(150px, 27vh, 270px) 0 12px;
    width: 92%;
  }
  .access-words,
  .access-nav > div a:first-child {
    display: none;
  }
  .access-panel {
    --access-gap: 17px;
    padding: 30px 24px;
  }
  .access-nav {
    height: 60px;
  }
  .brand {
    font-size: 18px;
    gap: 6px;
  }
  .brand :deep(.site-logo-media) {
    max-width: 34px;
    max-height: 34px;
  }
  .access h2 {
    font-size: 22px;
  }
}
@media (max-width: 700px) {
  .access-body {
    justify-content: flex-start;
    padding: clamp(120px, 22svh, 200px) 0 6px;
  }
  .access-panel {
    --access-gap: 16px;
    padding: 26px 22px 22px;
    border-radius: 13px;
  }
  .access-nav {
    height: 54px;
  }
  .access {
    background-size: auto 425px;
    background-position: 11% -85px;
    background-color: #e1efff;
  }
  .access-panel :deep(.access-code) {
    gap: 10px;
  }
  .access-panel :deep(.access-code .t-button) {
    padding: 0 13px;
  }
  .access-foot {
    font-size: 12px;
    padding: 18px 10px calc(18px + env(safe-area-inset-bottom));
  }
  .access-panel :deep(.access-direct) {
    padding: 5px 0;
  }
  .access-panel :deep(.access-links) {
    min-height: 32px;
  }
}
@media (max-width: 359px) {
  .access-panel {
    padding: 22px 16px;
  }
  .access-note {
    font-size: 12px;
  }
}
@media (max-height: 500px) and (max-width: 940px) {
  .access-body {
    padding: 16px 0;
  }
  .access-panel {
    --access-gap: 13px;
  }
}
</style>
