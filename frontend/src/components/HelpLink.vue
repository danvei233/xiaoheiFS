<script setup lang="ts">
defineProps<{ admin?: boolean }>();
</script>

<template>
  <a v-if="admin" href="https://danvei233.github.io/xiaoheiFS/guide/" target="_blank" rel="noopener noreferrer">
    <slot />
  </a>
  <router-link v-else to="/docs"><slot /></router-link>
</template>
