<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import { Button as TButton } from 'tdesign-vue-next';
import { PauseIcon, PlayIcon } from 'tdesign-icons-vue-next';
import HeroCloud from './HeroCloud.vue';
import { heroSlides } from './cms';
import { banners, products } from './content';
const props = defineProps<{ c: Record<string, any> }>();
const emit = defineEmits(['go', 'show']);
const go = (path: string) => emit('go', path);
const show = (product: unknown) => emit('show', product);
const slide = ref(0),
  route = useRoute();
const slides = computed(() => heroSlides(banners, props.c));
const banner = computed(() => slides.value[slide.value]);
watch(
  () => route.query.scene,
  (scene) => {
    slide.value = scene === 'chip' ? 1 : scene === 'earth' ? 2 : 0;
  },
  { immediate: true },
);
const paused = ref(matchMedia('(prefers-reduced-motion: reduce)').matches);
let startPoint: Touch | null;
function touchStart(e: TouchEvent) {
  startPoint = e.touches.length === 1 ? e.touches[0] : null;
}
function touchEnd(e: TouchEvent) {
  if (!startPoint || e.touches.length) return;
  const dx = e.changedTouches[0].clientX - startPoint.clientX;
  const dy = e.changedTouches[0].clientY - startPoint.clientY;
  startPoint = null;
  if (Math.abs(dx) > 55 && Math.abs(dx) > Math.abs(dy) * 1.5)
    slide.value = (slide.value + (dx < 0 ? 1 : -1) + banners.length) % banners.length;
}
</script>
<template>
  <section :class="'hero scene' + slide" @touchstart.passive="touchStart" @touchend.passive="touchEnd">
    <HeroCloud :key="slide" :slide="slide" :paused="paused" />
    <div class="wrap hero-inner">
      <div class="hero-copy" :key="slide" aria-live="polite">
        <small v-if="!slide && (c.badge || c.kicker)" class="eyebrow">{{ c.badge || c.kicker }}</small>
        <h1>{{ banner.title }}</h1>
        <p>{{ banner.text }}</p>
        <div class="actions">
          <TButton theme="primary" @click="go(banner.action)">{{ banner.cta }}</TButton>
          <TButton
            theme="default"
            variant="outline"
            @click="banner.more ? go(banner.more) : show(products[banner.detail])"
            >{{ banner.moreLabel || '了解详情' }}</TButton
          >
        </div>
      </div>
      <div class="switches" role="group" aria-label="切换推荐内容">
        <button
          v-for="(b, i) in slides"
          :key="i"
          :aria-label="b.title"
          :aria-pressed="slide === i"
          @click="slide = i"
        >
          <i></i>
        </button>
        <button class="motion" :aria-label="paused ? '播放动画' : '暂停动画'" @click="paused = !paused">
          <component :is="paused ? PlayIcon : PauseIcon" />
        </button>
      </div>
    </div>
  </section>
</template>
