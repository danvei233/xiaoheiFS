<script setup>
import { Layout, Header, Aside, Content } from 'tdesign-vue-next/es/layout/index.mjs';
defineProps({ admin: Boolean });
</script>
<template>
  <Layout class="cloud-shell">
    <Header class="shell-header" :class="admin ? 'ops-top' : 'yc-top'" @click.stop
      ><slot name="header"
    /></Header>
    <slot name="overlay" />
    <Aside class="shell-aside" :class="admin ? 'ops-aside' : 'yc-side'"><slot name="sidebar" /></Aside>
    <Content class="shell-content" :class="admin ? 'ops-main' : 'yc-main'"><slot /></Content>
    <slot name="extras" />
  </Layout>
</template>
<style>
.t-layout.cloud-shell {
  --chrome: #202124;
  --nav-active: #1168ee;
  --nav-hover: #30333a;
  --top: 54px;
  --blue: #0052d9;
  --td-brand-color: var(--blue);
  display: block;
  min-height: 100dvh;
  background: #f3f5f8;
  color: #192438;
  font:
    14px/1.55 'PingFang SC',
    'Microsoft YaHei',
    'Noto Sans CJK SC',
    Arial,
    sans-serif;
}
.cloud-shell .shell-header,
.cloud-shell .shell-aside {
  position: fixed;
  background: var(--chrome);
  color: #edf2fc;
}
.cloud-shell .shell-header {
  height: var(--top);
  box-shadow: none;
}
.cloud-shell .shell-aside {
  top: var(--top);
  scrollbar-width: thin;
  scrollbar-color: #52555e transparent;
}
.cloud-shell .shell-content {
  min-width: 0;
}
.cloud-shell .shell-aside :is(a, button) {
  transition:
    background-color 0.14s,
    color 0.14s;
  border-radius: var(--xh-button-radius);
}
.cloud-shell .shell-aside :is(a, button):hover {
  background: var(--nav-hover);
  color: #fff;
}
.cloud-shell .shell-aside :is(a.selected, a.current),
.cloud-shell .ops-aside nav a.current {
  background: var(--nav-active);
  color: white;
}
.cloud-shell .ops-search .t-input,
.cloud-shell .yc-search:not(.opened) {
  background: #313134;
  border-color: #39393c;
}
@media (min-width: 1271px) {
  .cloud-shell.ops {
    --side: 198px;
  }
}
@media (max-width: 767px) {
  .cloud-shell.ops .ops-search {
    background: var(--chrome);
  }
}
@media (prefers-reduced-motion: no-preference) {
  .cloud-shell .yc-body,
  .cloud-shell .ops-main > div:not(.t-alert),
  .auth-page {
    animation: cloud-enter 0.19s cubic-bezier(0.2, 0.7, 0.3, 1);
  }
  .cloud-shell
    :is(
      .ops-results,
      .ops-sub,
      .yc-pop,
      .mobile-record:first-child,
      .t-tab-panel:not([hidden]),
      .yc-shade,
      .ops-mask
    ) {
    animation: cloud-reveal 0.15s ease-out;
  }
  .cloud-shell :is(.yc-card, .ov-box, .vm-box, .t-card) {
    transition:
      border-color 0.16s,
      box-shadow 0.16s;
  }
  .cloud-shell :is(.t-button, .yc-icon, .ops-trigger):active {
    scale: 0.975;
  }
  .cloud-shell :is(.t-button, .yc-icon, .ops-trigger) {
    transition:
      scale 0.12s,
      background-color 0.15s,
      color 0.15s,
      border-color 0.15s;
  }
  .cloud-shell :is(.yc-tabs, .p-tabs) a {
    transition: color 0.15s;
  }
  .cloud-shell .p-tabs .chosen svg {
    animation: cloud-icon 0.2s ease-out;
  }
}
@keyframes cloud-icon {
  from {
    transform: scale(0.8);
  }
}
@keyframes cloud-enter {
  from {
    opacity: 0.48;
    translate: 0 6px;
  }
  to {
    opacity: 1;
    translate: 0 0;
  }
}
@keyframes cloud-reveal {
  from {
    opacity: 0.25;
  }
}
@media (prefers-reduced-motion: reduce) {
  .cloud-shell *,
  .cloud-shell *::before,
  .cloud-shell *::after {
    transition-duration: 0s !important;
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
  }
}
</style>
