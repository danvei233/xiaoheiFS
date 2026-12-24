<script setup>
defineProps({ detail: Boolean });
</script>

<template>
  <main class="docs-skeleton" role="status" aria-label="正在加载文档" aria-busy="true">
    <div v-if="detail" class="wrap trail" aria-hidden="true"><i /></div>
    <div v-else class="subhero" aria-hidden="true">
      <div class="wrap">
        <i class="heading" />
        <i style="width: 55%" />
        <i class="search" />
      </div>
    </div>
    <div class="wrap columns" :class="{ detail }" aria-hidden="true">
      <div class="side">
        <i class="label" />
        <i v-for="width in [87, 68, 76, 91, 60, 81]" :key="width" :style="{ width: width + '%' }" />
      </div>
      <div v-if="detail">
        <i class="heading" />
        <i class="meta" />
        <i class="intro" />
        <div v-for="n in 3" :key="n" class="paragraph">
          <i class="label" :style="{ width: 28 + n * 6 + '%' }" />
          <i /><i style="width: 94%" /><i :style="{ width: 77 - n * 9 + '%' }" />
        </div>
      </div>
      <div v-else>
        <i class="label" />
        <div v-for="width in [48, 36, 57, 41, 52, 39]" :key="width" class="row">
          <i :style="{ width: width + '%' }" /><i :style="{ width: 118 - width + '%' }" />
        </div>
      </div>
      <div v-if="detail" class="outline">
        <i class="label" /><i /><i style="width: 75%" /><i style="width: 89%" />
      </div>
    </div>
  </main>
</template>

<style scoped>
.docs-skeleton { min-height: calc(100dvh - var(--bar)); background: white; }
.columns { display: grid; grid-template-columns: 19% 1fr; gap: 3.25%; padding: 64px 0; }
.detail { grid-template-columns: 21% 1fr 15%; gap: 3%; padding-top: 18px; }
.docs-skeleton i {
  display: block;
  height: 14px;
  border-radius: 4px;
  background: linear-gradient(105deg, #e3e7ed 34%, #f8fafc 50%, #e3e7ed 66%) 100% 0 / 250% 100%;
  background-attachment: fixed;
}
@media (prefers-reduced-motion: no-preference) {
  .docs-skeleton i { animation: silver 1.65s linear infinite; }
}
@keyframes silver { to { background-position: 0 0; } }
.trail { padding: 34px 0; }
.trail i { width: min(80%, 270px); }
.subhero .wrap { padding: 54px 0; }
i.heading { height: 34px; width: 65%; margin-bottom: 22px; }
.subhero .heading { width: 158px; }
i.search { margin-top: 30px; height: 44px; width: min(100%, 520px); }
i.label { height: 20px; width: 52%; }
i.meta { width: 32%; }
i.intro { margin: 32px 0; height: 62px; }
.side i, .outline i { margin-bottom: 28px; }
.paragraph { margin: 36px 0; }
.paragraph i + i { margin-top: 18px; }
.row { padding: 26px 0; border-bottom: 1px solid #edf0f4; }
.row i:first-child { height: 18px; margin-bottom: 14px; }
@media (max-width: 1050px) {
  .detail { grid-template-columns: 26% 1fr; }
  .outline { display: none; }
}
@media (max-width: 850px) {
  .columns { display: block; }
  .side { display: none; }
  i.heading { height: 26px; }
  .docs-skeleton i { background-attachment: scroll; }
}
</style>
