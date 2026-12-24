<script setup lang="ts">
import { computed } from 'vue';
import { LogoWindowsFilledIcon, ServerIcon } from 'tdesign-icons-vue-next';

const props = defineProps<{ name?: string; type?: string }>();
const os = computed(() => {
  const text = [props.name, props.type].join(' ').toLowerCase();
  if (/windows|win(?:server|[0-9])/.test(text)) return 'windows';
  if (/cent\s*os/.test(text)) return 'centos';
  return ['ubuntu', 'debian', 'alpine'].find(key => text.includes(key)) || 'other';
});
</script>
<template>
  <span aria-hidden="true" class="system-icon" :data-os="os">
    <svg v-if="os === 'ubuntu'" viewBox="0 0 40 40" aria-hidden="true">
      <circle cx="20" cy="20" r="19" fill="#ec561b" />
      <g v-for="d in [0, 120, 240]" :key="d" :transform="'rotate(' + d + ' 20 20)'">
        <path
          d="M 11.78,18.6 A 8.34,8.34 0 0 1 22.9,12.18"
          stroke="white"
          stroke-width="3.5"
          fill="none"
        />
        <circle cx="13.6" cy="8.9" r="3" fill="white" />
      </g>
    </svg>
    <svg v-else-if="os === 'debian'" viewBox="0 0 40 40">
      <path
        d="M20 38C12 34 3 27 5 16C7 4 19 0 28 5C38 11 35 24 26 26C17 29 11 19 17 14C20 11 25 12 26 16C22 12 17 16 18 20C19 25 27 24 29 19C33 8 16 4 11 15C8 23 13 32 20 38"
        fill="#cb1451"
      />
    </svg>
    <svg v-else-if="os === 'alpine'" viewBox="0 0 40 40">
      <circle cx="20" cy="20" r="19" fill="#0ca37a" />
      <path
        fill="#fff"
        d="M3 27L19 11L28 20L24 24L19 19L7 31ZM18 29L26 21L31 26L27 30L26 29L22 33Z"
      />
    </svg>
    <svg v-else-if="os === 'centos'" viewBox="0 0 40 40">
      <g v-for="(color,i) in ['#932279','#efa724','#26257c','#78a32a']" :key="color"
         :transform="'rotate(' + i*90 + ' 20 20)'" :fill="color" stroke="#fff" stroke-width="1">
        <path d="M10 10 20 0 30 10 20 20Z" />
        <path d="M5 5H19V19H5Z" fill-opacity=".85" />
      </g>
    </svg>
    <LogoWindowsFilledIcon v-else-if="os === 'windows'" />
    <ServerIcon v-else />
  </span>
</template>
<style scoped>
.system-icon { display: inline-grid; place-items: center; flex: none; color: #087ed1; }
.system-icon > svg { display: block; width: 100%; height: auto; }
</style>
