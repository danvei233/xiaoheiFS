<script setup>
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';
const props = defineProps({ paused: Boolean, slide: Number });
const chip = props.slide === 1,
  earth = props.slide === 2;
const host = ref(),
  stage = ref(),
  canvas = ref();
const live = ref(false),
  animating = ref(false);
const abort = new AbortController();
let renderer,
  resize,
  observe,
  section,
  frame,
  previous = 0;
let time = 0,
  inView = true,
  x = 0,
  y = 0,
  targetX = 0,
  targetY = 0;

function parallax() {
  if (renderer || earth || !animating.value) return;
  stage.value.style.setProperty('--dx', targetX * 1.4 + '%');
  stage.value.style.setProperty('--dy', targetY * 1.2 + '%');
}
function aim(e) {
  if (!animating.value || e.pointerType === 'touch') return;
  const bounds = stage.value.getBoundingClientRect();
  targetX = Math.max(-1, Math.min(1, ((e.clientX - bounds.left) * 2) / bounds.width - 1));
  targetY = Math.max(-1, Math.min(1, ((e.clientY - bounds.top) * 2) / bounds.height - 1));
  parallax();
}
function center() {
  targetX = targetY = 0;
  parallax();
}
function showLayers() {
  cancelAnimationFrame(frame);
  live.value = false;
  renderer?.dispose();
  renderer = null;
}
function tick(now) {
  if (!renderer || !animating.value) return;
  frame = requestAnimationFrame(tick);
  const elapsed = (now - previous) / 1000;
  if (elapsed < 1 / 32) return;
  previous = now;
  time += Math.min(0.06, elapsed);
  x += (targetX - x) * 0.094;
  y += (targetY - y) * 0.094;
  renderer.draw(time, x, y);
}
function motion() {
  cancelAnimationFrame(frame);
  animating.value = inView && !document.hidden && !props.paused;
  if (animating.value && renderer) frame = requestAnimationFrame(tick);
}
function fit() {
  if (!host.value) return;
  const w = Math.min(host.value.clientHeight * 1.275, host.value.clientWidth * 1.12);
  stage.value.style.width = w + 'px';
  if (w > 0 && renderer) {
    renderer.resize(w);
    renderer.draw(time, x, y);
  }
}
watch(() => props.paused, motion);
onMounted(async () => {
  const { signal } = abort;
  section = host.value.parentElement;
  section.addEventListener('pointermove', aim, { passive: true, signal });
  section.addEventListener('pointerleave', center, { signal });
  document.addEventListener('visibilitychange', motion, { signal });
  canvas.value.addEventListener('webglcontextlost', showLayers, { signal });
  resize = new ResizeObserver(fit);
  resize.observe(host.value);
  observe = new IntersectionObserver(([entry]) => {
    inView = entry.isIntersecting;
    motion();
  });
  observe.observe(host.value);
  fit();
  motion();
  try {
    if (earth) {
      const { globe } = await import('./earth');
      if (signal.aborted) return;
      renderer = globe(canvas.value);
      fit();
      live.value = true;
      motion();
      return;
    }
    const gl = canvas.value.getContext('webgl2', {
      antialias: true,
      alpha: true,
      powerPreference: 'low-power',
    });
    if (!gl) return;
    const layers = [...stage.value.querySelectorAll('img')];
    const [{ studio }, mesh] = await Promise.all([
      import('./ribbon.js'),
      fetch(chip ? '/hero/silicon.bin' : '/hero/ribbon.bin', { signal }).then((r) => r.arrayBuffer()),
      ...layers.map((img) => img.decode()),
    ]);
    if (signal.aborted || gl.isContextLost()) return;
    renderer = studio(canvas.value, gl, mesh, layers, chip);
    fit();
    live.value = true;
    motion();
  } catch {
    showLayers();
  }
});
onBeforeUnmount(() => {
  abort.abort();
  resize?.disconnect();
  observe?.disconnect();
  showLayers();
});
</script>

<template>
  <div ref="host" class="art-stage ready lens-stage" aria-hidden="true">
    <div ref="stage" class="lens" :class="{ live, chip, earth, moving: animating }">
      <div class="cast"></div>
      <template v-if="earth">
        <img class="dock" src="/hero/dock.webp" alt="" />
        <div v-if="!live" class="loading-globe"></div>
      </template>
      <template v-else-if="chip">
        <svg class="traces" viewBox="0 0 900 720" fill="none" stroke-linecap="round">
          <g v-for="k in [0, 1]" :key="k" :transform="k ? 'rotate(180 450 360)' : ''">
            <path
              v-for="(d, i) in [
                'M306 249 203 213 127 239 43 211',
                'M290 260 202 231 124 258 26 225',
                'M246 295 147 262 60 291',
                'M248 430 85 500 17 477',
                'M286 447 120 520 120 570 46 601',
                'M369 487 177 579 177 622 89 664',
              ]"
              :key="d"
              :d="d"
              stroke="#fff"
              stroke-width="2"
              :style="{ '--i': i }"
            />
          </g>
        </svg>
        <div class="floating-core">
          <img class="die" src="/hero/core.webp" alt="" />
        </div>
        <img class="board" src="/hero/board.webp" alt="" />
      </template>
      <template v-else>
        <img class="ribbon" src="/hero/cloud.webp" fetchpriority="high" alt="" />
        <img class="platform" src="/hero/base.webp" fetchpriority="high" alt="" />
        <img class="facets" src="/hero/nodes.webp" alt="" />
      </template>
      <canvas ref="canvas"></canvas>
    </div>
  </div>
</template>

<style scoped>
.lens-stage {
  display: grid;
  place-items: center;
  background: radial-gradient(ellipse at 50% 50%, #fff9, transparent 64%);
}
.lens-stage:before,
.lens-stage:after {
  z-index: -1;
}
.lens {
  position: absolute;
  width: 85%;
  aspect-ratio: 1.25;
}
.lens img,
.lens canvas,
.cast {
  position: absolute;
  display: block;
  pointer-events: none;
}
.lens img {
  height: auto;
}
.lens canvas,
.facets {
  inset: 0;
  width: 100%;
}
.lens:not(.live) canvas,
.live:not(.earth) img {
  visibility: hidden;
}
.lens.chip {
  scale: 1.076;
}
.board,
.die,
.traces {
  inset: 0;
  width: 100%;
  position: absolute;
}
.floating-core {
  position: absolute;
  inset: 0;
  z-index: 1;
  animation: float-lens 4.4s ease-in-out infinite;
}
.lens:not(.live) :is(.floating-core, .ribbon) {
  translate: var(--dx, 0%) var(--dy, 0%);
  transition: translate 0.45s ease-out;
}
.lens:not(.live) .floating-core:after {
  content: '';
  position: absolute;
  inset: 0;
  mask: url(/hero/core.webp) center/100% no-repeat;
  background: linear-gradient(110deg, transparent 44%, #d4fbff57 50%, transparent 56%) 0 0/300% 100%;
  animation: die-shine 5.2s ease-in-out infinite;
}
@keyframes die-shine {
  0%,
  18% {
    background-position: 95% 0;
  }
  72%,
  100% {
    background-position: 5% 0;
  }
}
.lens:not(.moving) .floating-core,
.lens:not(.live):not(.moving) .floating-core:after,
.live .floating-core {
  animation-play-state: paused;
}
.earth {
  transform: translateY(-3.6%);
}

.traces {
  mask-image: radial-gradient(ellipse, #000 28%, transparent 75%);
  opacity: 0.85;
}
.traces path {
  stroke-dasharray: 5 10 118 4 27 20;
  animation: flow 5s linear infinite;
  animation-delay: calc(-0.71s * var(--i));
}
@keyframes flow {
  to {
    stroke-dashoffset: -184;
  }
}
.chip .cast {
  inset: 73% 14% 8%;
  transform: rotate(4deg);
}
.earth .cast {
  inset: 80% 15% 0;
  transform: none;
}
.dock {
  width: 57%;
  top: 70.5%;
  left: 21.5%;
}
.loading-globe {
  position: absolute;
  inset: 11% 24% 24%;
  border-radius: 50%;
  background: radial-gradient(circle at 38% 25%, #adf4ff, #227dff 57%, #1444c4 82%);
  box-shadow: inset 0 0 24px #91faff;
}
.lens:not(.moving) .traces path {
  animation-play-state: paused;
}
@media (prefers-reduced-motion: no-preference) {
  .lens {
    animation: arrive 0.36s ease-out;
  }
}
@keyframes arrive {
  from {
    opacity: 0.2;
    translate: 0 8px;
  }
}
.ribbon {
  width: 62.428%;
  left: 18.786%;
  top: 2.23%;
  z-index: 1;
  animation: float-lens 4.8s ease-in-out infinite;
}
.platform {
  width: 69.364%;
  left: 15.318%;
  top: 50.86%;
}
.facets {
  animation: float-facets 6s ease-in-out infinite;
}
.cast {
  inset: 77% 12% 3%;
  background: radial-gradient(ellipse at 48% 40%, #206acf64, #488bee32 44%, transparent 70%);
  transform: rotate(6deg);
  filter: blur(5px);
}
.lens:not(.moving) img,
.live img {
  animation-play-state: paused;
}
@keyframes float-lens {
  0%,
  100% {
    transform: translateY(0);
  }
  50% {
    transform: translateY(-3%);
  }
}
@keyframes float-facets {
  0%,
  100% {
    transform: translateY(-1%);
  }
  50% {
    transform: translateY(2%);
  }
}
</style>

<style>
.art-stage {
  height: 100%;
  width: 53%;
  top: 0;
  left: 45.5%;
  position: absolute;
  opacity: 0;
  transition: opacity 0.4s;
  pointer-events: none;
  isolation: isolate;
}
.art-stage.ready {
  opacity: 1;
}
.art-stage canvas {
  display: block;
  width: 100%;
  height: 100%;
  position: relative;
  z-index: 1;
}
.art-stage:before,
.art-stage:after {
  position: absolute;
  content: '';
  inset: 45% -40% -69% -52%;
  border-radius: 50%;
  transform: rotate(-13deg);
  border-top: 2px solid #ffffffc7;
  box-shadow: 0 -18px 36px #ecf9ff91;
  background: linear-gradient(#ffffff60, transparent 20%);
}
.art-stage:after {
  inset: 60% -35% -65% -32%;
  transform: rotate(-20deg);
  border-top: 1px solid white;
}
@media (min-width: 1650px) {
  .art-stage {
    left: calc(23.5% + 370px);
  }
}
@media (max-width: 700px) {
  .art-stage {
    height: 53%;
    top: auto;
    bottom: 0;
    left: 0;
    width: 100%;
  }
}
</style>
