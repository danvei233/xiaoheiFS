<script setup lang="ts">
import { computed, ref, watch } from 'vue';

const props = defineProps<{ user: string; compact?: boolean }>();
const failed = ref(false);
const avatar = computed(() =>
  /^[a-z0-9][a-z0-9-]{0,38}$/i.test(props.user)
    ? 'https://avatars.githubusercontent.com/' + props.user + '?s=72'
    : '',
);
watch(avatar, () => (failed.value = false));
</script>
<template>
  <div class="review-author" :class="{ compact }">
    <img
      v-if="avatar && !failed"
      :src="avatar"
      alt=""
      loading="lazy"
      referrerpolicy="no-referrer"
      @error="failed = true"
    />
    <span v-else aria-hidden="true">{{ user.charAt(0).toUpperCase() || '?' }}</span>
    <div>
      <b>{{ user }}</b>
      <slot />
    </div>
  </div>
</template>
<style scoped>
.review-author {
  --size: 34px;
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}
.compact {
  --size: 24px;
  gap: 8px;
}
img,
span {
  width: var(--size);
  height: var(--size);
  flex: none;
  border-radius: 50%;
  object-fit: cover;
}
span {
  display: grid;
  place-items: center;
  background: var(--td-brand-color-light);
  color: var(--td-brand-color);
}
</style>
