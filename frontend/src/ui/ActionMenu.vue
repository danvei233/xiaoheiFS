<script setup>
import { ref } from 'vue';
const visible = ref(false);
function closeAction(event) {
  if (event.target.closest('button:not(:disabled), a[href]')) visible.value = false;
}
</script>
<template>
  <t-popup v-model:visible="visible" trigger="click" placement="bottom-right" :show-arrow="false">
    <slot />
    <template #content
      ><div class="xh-menu-panel" @click="closeAction"><slot name="content" /></div
    ></template>
  </t-popup>
</template>
