<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { Item, Review } from './market';
import { findThread, publish } from './githubDiscussion';
import { rating } from './market';
const props = defineProps<{ item: Item; rows: Review[]; version: string }>();
const star = ref(-1),
  version = ref(''),
  order = ref('new'),
  page = ref(1),
  my = ref(0),
  body = ref(''),
  token = ref(''),
  busy = ref(false),
  note = ref(''),
  reply = ref<Review>(),
  kind = ref('comment');
const secure = window.isSecureContext;
const editor = ref<HTMLElement>();
const emit = defineEmits<{ published: [Review[]] }>();
function respond(row?: Review) {
  reply.value = row;
  if (row) kind.value = 'comment';
  editor.value?.scrollIntoView({ block: 'center' });
}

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
  props.item.Discussion
    ? 'https://github.com/XiaoheiCloud/xiaoheiFS-Registry/discussions/' + props.item.Discussion
    : '',
);
watch([version, order, star], () => (page.value = 1));
async function post() {
  if (busy.value || !discussion.value || !body.value.trim() || !token.value.trim()) return;
  const rating = kind.value === 'rating' && !reply.value;
  const key = token.value.trim();
  token.value = '';
  note.value = '';
  busy.value = true;
  const text = body.value.trim();
  try {
    if (!rating && text.startsWith('/rate')) throw Error('如需评分，请切换为评价模式');
    const thread = await findThread(key, props.item.Discussion, reply.value?.url || '', rating);
    const action = reply.value ? '回复' : rating && thread.parent ? '更新已有评分' : '发布';
    if (
      !window.confirm(
        '以 GitHub 用户 ' +
          thread.viewer +
          ' 公开' +
          action +
          '到「' +
          props.item.Title +
          '」？请确保没有包含任何敏感信息。',
      )
    )
      return;
    const message = rating ? '/rate ' + my.value + '\nversion: ' + props.version + '\n' + text : text;
    const result = await publish(key, thread, message, !!reply.value);
    const user = result.author.login;
    const rows = props.rows.slice();
    if (reply.value) {
      const i = rows.findIndex((r) => r.url === reply.value?.url);
      if (i >= 0) rows[i] = { ...rows[i], replies: [...rows[i].replies, { user, body: text }] };
    } else {
      const i = rows.findIndex((r) => r.url === result.url);
      const replies = i >= 0 ? rows.splice(i, 1)[0].replies : [];
      rows.unshift({
        user,
        body: text,
        time: result.updatedAt,
        url: result.url,
        stars: rating ? my.value : 0,
        version: rating ? props.version : '',
        replies,
      });
    }
    emit('published', rows);
    body.value = '';
    reply.value = undefined;
    my.value = 0;
    star.value = -1;
    version.value = '';
    order.value = 'new';
    page.value = 1;
    note.value = '已公开发布。其他站点将在同步后看到内容。';
  } catch (e) {
    note.value = e instanceof TypeError ? '网络异常，请先打开原帖核对发布结果，避免重复提交。' : (e as Error).message;
  } finally {
    busy.value = false;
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
      <t-link v-if="discussion" theme="primary" :disabled="busy" @click="respond(r)">回复</t-link>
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
    <section v-if="discussion" ref="editor">
      <div class="line">
        <h3>{{ reply ? '回复 ' + reply.user : '参与讨论' }}</h3>
        <t-link v-if="reply" :disabled="busy" @click="respond()">取消回复</t-link>
        <a :href="discussion" target="_blank" rel="noreferrer">在 GitHub 直接评论 ↗</a>
      </div>
      <template v-if="secure">
        <div v-if="!reply" class="line">
          <t-radio-group v-model="kind" :disabled="busy" variant="default-filled">
            <t-radio-button value="comment">讨论</t-radio-button
            ><t-radio-button value="rating">评价 v{{ props.version }}</t-radio-button>
          </t-radio-group>
          <t-rate v-if="kind === 'rating'" v-model="my" :disabled="busy" :allow-half="false" />
        </div>
        <t-textarea
          v-model="body"
          :disabled="busy"
          :maxlength="reply ? 1200 : 1500"
          placeholder="内容将公开，请勿填写密钥、站点地址或客户信息。"
        />
        <p>
          从这里发布需要自己的 GitHub 讨论读写权限。令牌仅由浏览器直连
          GitHub，每次发送后清空。也可用上方链接在原帖评论。
        </p>
        <t-input
          type="password"
          v-model="token"
          :disabled="busy"
          autocomplete="off"
          placeholder="个人 GitHub 令牌，仅限讨论权限"
        />
        <div class="line">
          <t-button
            :loading="busy"
            :disabled="!token.trim() || !body.trim() || (kind === 'rating' && !my)"
            @click="post"
            >{{ reply ? '发布回复' : kind === 'rating' ? '发布评价' : '发表评论' }}</t-button
          >
          <span role="status">{{ note }}</span>
        </div>
      </template>
      <p v-else>请通过 HTTPS 访问管理台，或使用上方链接直接参与讨论。</p>
    </section>
    <p v-else>此插件尚未关联公开讨论。</p>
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
.reviews {
  min-width: 0;
  overflow-wrap: anywhere;
}
.reviews a {
  color: var(--td-brand-color);
  margin-right: 8px;
}
blockquote {
  margin: 8px 0;
  padding: 8px 12px;
  border-left: 2px solid var(--td-component-stroke);
  background: var(--td-bg-color-secondarycontainer);
}
@media (max-width: 600px) {
  .line :deep(.t-select__wrap) {
    width: 100% !important;
  }
}
</style>
