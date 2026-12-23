<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { Item, Review } from './market';
import { rating } from './market';
const props = defineProps<{ item: Item; rows: Review[]; version: string }>();
const star = ref(-1),
  version = ref(''),
  order = ref('new'),
  page = ref(1),
  my = ref(0),
  body = ref(''),
  copied = ref('');
const versions = computed(() => Array.from(new Set(props.rows.map((r) => r.version).filter(Boolean))));
const matching = computed(() => props.rows.filter((r) => !version.value || version.value === r.version));
const results = computed(() =>
  matching.value
    .filter((r) => star.value === -1 || r.stars === star.value || (star.value === -2 && r.stars >= 1 && r.stars <= 2))
    .sort(
      (a, b) =>
        (order.value === 'high' ? b.stars - a.stars : order.value === 'low' ? a.stars - b.stars : 0) ||
        b.time.localeCompare(a.time),
    ),
);
const discussion = computed(() =>
  props.item.Discussion ? 'https://github.com/XiaoheiCloud/xiaoheiFS-Registry/discussions/' + props.item.Discussion : '',
);
watch([version, order, star], () => (page.value = 1));
async function copy() {
  const text = '/rate ' + my.value + '\nversion: ' + props.version + '\n' + body.value.trim();
  try {
    await navigator.clipboard.writeText(text);
    copied.value = '已复制，请在对应公开讨论中确认发布。';
  } catch {
    copied.value = text;
  }
}
</script>
<template>
  <div class="reviews">
    <h3>{{ rating(rows) }} · {{ rows.length }} 条评价与讨论</h3>
    <div class="distribution">
      <button v-for="n in [5, 4, 3, 2, 1]" :key="n" :aria-pressed="star === n" @click="star = n">
        {{ n }} 星
        <progress
          :value="matching.filter((r) => r.stars === n).length"
          :max="matching.filter((r) => r.stars).length || 1"
        />{{ matching.filter((r) => r.stars === n).length }} 人
      </button>
    </div>
    <div class="line">
      <t-select
        v-model="star"
        style="width: 148px"
        :options="[
          { value: -1, label: '全部评价与讨论' },
          ...[5, 4, 3, 2, 1].map((n) => ({ value: n, label: n + ' 星' })),
          { value: -2, label: '仅看差评' },
          { value: 0, label: '未评分讨论' },
        ]"
      />
      <t-select
        v-model="version"
        style="width: 138px"
        :options="[{ value: '', label: '全部版本' }, ...versions.map((v) => ({ value: v, label: v }))]"
      />
      <t-select
        v-model="order"
        style="width: 110px"
        :options="[
          { value: 'new', label: '最新' },
          { value: 'high', label: '最高分' },
          { value: 'low', label: '最低分' },
        ]"
      />
      <t-link
        theme="primary"
        @click="
          star = -1;
          version = '';
          order = 'new';
        "
        >重置</t-link
      >
    </div>
    <p v-if="!results.length">暂无符合条件的评价或讨论</p>
    <article v-for="r in results.slice((page - 1) * 8, page * 8)" :key="r.url">
      <strong>{{ r.user }} · {{ r.stars ? r.stars + ' 星' : '讨论' }}</strong> {{ r.version }} ·
      {{ r.time.slice(0, 10) }}
      <a v-if="r.url.startsWith('https://github.com/')" :href="r.url" rel="noreferrer" target="_blank">原帖</a>
      <p>{{ r.body }}</p>
      <blockquote v-for="(reply, i) in r.replies" :key="i">{{ reply.user }} · {{ reply.body }}</blockquote>
    </article>
    <t-pagination
      v-if="results.length > 8"
      v-model:current="page"
      :total="results.length"
      :page-size="8"
      :show-page-size="false"
    />
    <h3>评价 v{{ props.version }}</h3>
    <t-rate v-model="my" :allow-half="false" />
    <t-textarea v-model="body" :maxlength="1500" placeholder="请勿填写站点地址、密钥或客户信息，讨论内容将公开。" />
    <div class="line">
      <t-button :disabled="!my || !body.trim()" @click="copy">复制评价</t-button>
      <a v-if="discussion" :href="discussion" target="_blank" rel="noreferrer">前往 GitHub 发布或编辑</a>
      <span v-else>此插件尚未关联公开讨论，暂不能发布。</span>
    </div>
    <pre v-if="copied">{{ copied }}</pre>
  </div>
</template>
<style scoped>
.distribution {
  max-width: 380px;
  margin: 12px 0;
}
.distribution button {
  display: grid;
  grid-template-columns: 50px 1fr 60px;
  align-items: center;
  border: 0;
  background: none;
  cursor: pointer;
  color: inherit;
  width: 100%;
  padding: 4px;
}
.distribution button[aria-pressed='true'] {
  background: var(--td-brand-color-light);
  color: var(--td-brand-color);
}
progress {
  width: 100%;
  height: 8px;
  accent-color: var(--td-brand-color);
}
.line {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin: 14px 0;
}
article {
  border-bottom: 1px solid var(--td-component-stroke);
  padding: 14px 0;
}
p,
pre {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
</style>
