<script setup lang="ts">
import { InfoCircleIcon, ErrorCircleIcon } from 'tdesign-icons-vue-next';
defineProps<{ text: string; label: string; warning?: boolean }>();
</script>

<template>
  <t-popup trigger="click" placement="top" show-arrow destroy-on-close
    :content="text" :overlay-inner-style="{ maxWidth: 'min(270px, 80vw)', whiteSpace: 'normal', overflowWrap: 'anywhere' }">
    <button class="info-hint" type="button" :aria-label="label" :class="{ warning }">
      <ErrorCircleIcon v-if="warning" />
      <InfoCircleIcon v-else />
    </button>
  </t-popup>
</template>

<style scoped>
button.info-hint {
  display: inline-grid;
  place-items: center;
  vertical-align: middle;
  width: 28px;
  height: 28px;
  background: transparent;
  border: 0;
  padding: 0;
  cursor: pointer;
  font-size: 15px;
  color: var(--td-text-color-secondary);
}
button.info-hint:is(:hover, :focus-visible) { color: var(--td-brand-color); }
button.info-hint.warning { color: var(--td-warning-color); }
</style>
