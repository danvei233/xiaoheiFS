<script setup lang="ts">
import { computed } from 'vue';
import { fragments } from './reviewMedia';
const props = defineProps<{ body: string }>();
const parts = computed(() => fragments(props.body, window.location.origin));
</script>
<template>
  <div class="review-text">
    <template v-for="(part, index) in parts" :key="index"
      ><span v-if="part.text">{{ part.text }}</span
      ><a v-else-if="part.image" :href="part.image" target="_blank" rel="noreferrer noopener"
        ><img :src="part.image" alt="评论图片 · 点击查看原图" loading="lazy" referrerpolicy="no-referrer" /></a
      ><a v-else :href="part.external" target="_blank" rel="noreferrer noopener">查看外部图片 ↗</a></template
    >
  </div>
</template>
<style scoped>
.review-text {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  line-height: 1.7;
  margin: 10px 0;
}
.review-text img {
  display: block;
  max-width: min(100%, 144px);
  max-height: 128px;
  object-fit: contain;
  margin: 8px 0;
}
@media (max-width: 600px) {
  .review-text img {
    max-width: min(100%, 104px);
    max-height: 96px;
  }
}
.review-text a {
  color: var(--td-brand-color);
}
</style>
