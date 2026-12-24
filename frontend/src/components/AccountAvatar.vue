<script setup>
import { avatarSource } from '@/utils/accountAvatar';
defineProps({ account: Object, size: { type: String, default: '32px' } });
</script>

<template>
  <t-avatar class="account-avatar" :size="size" :image="avatarSource(account)" hide-on-load-failed>
    {{ account?.username?.trim().slice(0, 1).toUpperCase() || 'U' }}
  </t-avatar>
</template>

<style scoped>
.account-avatar { flex: none; background: #e8f1ff; color: #0052d9; font-weight: 500; }
.account-avatar :deep(img) { object-fit: cover; }
</style>
