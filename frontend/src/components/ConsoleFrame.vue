<script setup lang="ts">
import HelpLink from "@/components/HelpLink.vue";
import { Layout as TLayout, Header as THeader, Aside as TAside, Content as TContent } from 'tdesign-vue-next';
import { MenuFoldIcon, MenuUnfoldIcon, BookOpenIcon } from 'tdesign-icons-vue-next';
import { useRoute } from 'vue-router';
import SiteLogoMedia from '@/components/brand/SiteLogoMedia.vue';
import '@/styles/console-frame.css';

defineProps<{ brand: string; title: string; admin?: boolean; collapsed: boolean; mobile: boolean }>();
defineEmits<{ toggle: [] }>();
const route = useRoute();
</script>
<template>
  <TLayout class="xh-console" :class="{ 'xh-folded': collapsed, 'xh-admin': admin }">
    <THeader class="xh-top" height="54px">
      <button
        type="button"
        class="xh-trigger"
        :aria-label="mobile || collapsed ? '展开导航' : '收起导航'"
        @click="$emit('toggle')"
      >
        <MenuUnfoldIcon v-if="mobile || collapsed" /><MenuFoldIcon v-else />
      </button>
      <router-link class="xh-brand" to="/"
        ><SiteLogoMedia :size="30" /><strong>{{ brand }}</strong></router-link
      >
      <span class="xh-area">{{ admin ? '管理后台' : '控制台' }}</span>
      <slot name="actions" />
    </THeader>
    <TLayout class="xh-workspace">
      <TAside class="xh-side" v-if="!mobile" :width="collapsed ? '72px' : '204px'"><slot name="nav" /></TAside>
      <TContent class="xh-main">
        <div class="xh-title">
          <strong>{{ title }}</strong
          ><HelpLink :admin="admin"><BookOpenIcon /> 帮助文档</HelpLink>
        </div>
        <div class="xh-scroll" :key="route.path">
          <div class="xh-page"><slot /></div>
        </div>
      </TContent>
    </TLayout>
  </TLayout>
</template>
