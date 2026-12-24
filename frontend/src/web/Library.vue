<script setup>
import { computed, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import TInput from 'tdesign-vue-next/es/input/index.mjs';
import TButton from 'tdesign-vue-next/es/button/index.mjs';
import {
  SearchIcon,
  BookIcon,
  ArticleIcon,
  NotificationIcon,
  ServiceIcon,
  FileCopyIcon,
  HelpCircleIcon,
  GiftIcon,
  ChevronDownIcon,
} from 'tdesign-icons-vue-next';
import { useSiteStore } from '@/stores/site';
import { siteLink, list } from '@/components/portal/cms';
const site = useSiteStore();
const props = defineProps(['articles', 'blocks', 'loading', 'failed']);
const section = (type) => props.blocks?.find((b) => b.type === type)?.content;
const shown = (type) => !props.blocks || !!section(type);
import { imageURL } from './article';
import './article.css';
import { sections, faq as initialFAQ } from './records';
const emit = defineEmits(['go']);
const route = useRoute(),
  category = route.meta.page,
  slug = route.params.item;
const [defaultTitle, defaultDesc, icon] = sections[category];
const hero = computed(() => section(category === 'help' ? 'help_hero' : 'hero'));
const title = computed(() =>
  hero.value?.title_main
    ? hero.value.title_main + (hero.value.title_gradient || '')
    : hero.value?.title || defaultTitle,
);
const desc = computed(() => hero.value?.subtitle || defaultDesc);
const icons = {
  docs: BookIcon,
  help: HelpCircleIcon,
  announcements: NotificationIcon,
  activities: GiftIcon,
  tutorials: ArticleIcon,
};
const actions = computed(() => {
  const cards = list(section('help_actions')?.cards);
  return cards.length
    ? cards
        .filter((c) => siteLink(c.url))
        .map((c) => [
          c.title,
          siteLink(c.url),
          { tickets: ServiceIcon, announcements: NotificationIcon, tutorials: ArticleIcon }[c.key] ||
            BookIcon,
        ])
    : [
        ['产品文档', '/docs', BookIcon],
        ['入门教程', '/tutorials', ArticleIcon],
        ['提交工单', '/console/tickets', ServiceIcon],
      ];
});
const posts = computed(() => props.articles.filter((a) => a.category === category));
const post = computed(() => posts.value.find((a) => a.id === slug));
const idx = computed(() => posts.value.indexOf(post.value));
const faq = computed(() => {
  const cms = section('help_faq');
  if (!Array.isArray(cms?.faqs)) return initialFAQ;
  return cms.faqs.map((f) => [
    cms.categories?.find((c) => c.key === f.category)?.label || f.category,
    f.question,
    f.answer,
    siteLink(f.url) || '/docs',
  ]);
});
const help = category === 'help',
  events = category === 'activities',
  isNews = category === 'announcements';
const term = ref(String(route.query.q || '')),
  filter = ref('全部'),
  sort = ref('default'),
  feedback = ref('复制链接'),
  limit = ref(5);
const tags = computed(() => [
  '全部',
  ...new Set(help ? faq.value.map((f) => f[0]) : posts.value.map((p) => p.tag)),
]);
const results = computed(() => {
  const q = term.value.trim().toLowerCase();
  const match = (tag, content) =>
    (filter.value === '全部' || tag === filter.value) && content.toLowerCase().includes(q);
  if (help) return faq.value.filter((f) => match(f[0], f.join('')));
  const items = posts.value.filter((p) =>
    match(p.tag, p.title + (p.summary || '') + p.tag + (p.html || '') + p.parts.flat().join('')),
  );
  if (sort.value === 'title') items.sort((a, b) => a.title.localeCompare(b.title, 'zh-CN'));
  return items;
});
watch([term, filter], () => (limit.value = 5));
async function copy() {
  try {
    await navigator.clipboard.writeText(location.href);
    feedback.value = '已复制';
  } catch {
    feedback.value = '请复制地址栏链接';
  }
}
function scrollToSection(id) {
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth' });
}
function reset() {
  term.value = '';
  filter.value = '全部';
}
const related = computed(() =>
  props.articles
    .filter((a) => a !== post.value && a.category !== 'activities' && a.category !== 'announcements')
    .sort((a, b) => Number(b.tag === post.value?.tag) - Number(a.tag === post.value?.tag))
    .slice(0, 3),
);
watch(
  [post, title, () => site.siteName],
  () => {
    document.title = [post.value?.title, title.value, site.siteName].filter(Boolean).join(' - ');
  },
  { immediate: true },
);
</script>
<template>
  <main class="sub knowledge">
    <template v-if="!slug">
      <section v-if="shown(help ? 'help_hero' : 'hero')" class="subhero resource-top">
        <div class="wrap">
          <i class="sprite" :style="{ '--col': icon }"></i>
          <h1>{{ title }}</h1>
          <p>{{ desc }}</p>
          <div class="finder">
            <TInput
              v-model="term"
              :placeholder="
                help
                  ? hero?.search_placeholder || '搜索常见问题'
                  : '搜索' + (isNews ? '公告' : title.slice(0, 2)) + '关键词'
              "
              clearable
              @enter="scrollToSection('results')"
              @change="filter = '全部'"
            /><TButton aria-label="搜索内容" @click="scrollToSection('results')"><SearchIcon /></TButton>
          </div>
        </div>
      </section>
      <div class="section-nav">
        <div class="wrap">
          <RouterLink
            v-for="([label], key) in sections"
            :key="key"
            :to="'/' + key"
            :class="{ on: key === category }"
            ><component :is="icons[key]" />{{ label }}</RouterLink
          >
        </div>
      </div>
      <div class="wrap library-layout" v-if="help || shown('posts')">
        <div class="featured-post" v-if="posts.length && !term && !help && !events">
          <div>
            <span>{{ isNews ? '产品动态' : '精选推荐' }}</span>
            <h3>{{ posts[0].title }}</h3>
            <p>{{ posts[0].summary }}</p>
            <RouterLink :to="posts[0].url">阅读全文</RouterLink>
          </div>
          <div class="cover" :class="category"></div>
        </div>
        <div v-if="events && !term" class="promotions">
          <RouterLink v-for="(a, i) in posts" :key="a.id" :to="a.url"
            ><i class="sprite" :class="{ row2: i === 1 }" :style="{ '--col': [0, 4, 1][i % 3] % 4 }"></i
            ><strong>{{ a.title }}</strong
            ><span>{{ a.summary }}</span
            ><b>查看专题</b></RouterLink
          >
        </div>
        <div v-if="help && shown('help_actions')" class="help-bar">
          <button v-for="[label, url, icon] in actions" :key="url" @click="emit('go', url)">
            <component :is="icon" />{{ label }}
          </button>
        </div>
        <div class="split" id="results" v-if="!help || shown('help_faq')">
          <aside>
            <h3>{{ help ? '问题分类' : '内容分类' }}</h3>
            <button v-for="tag in tags" :key="tag" :class="{ on: tag === filter }" @click="filter = tag">
              {{ tag }}
            </button>
          </aside>
          <div>
            <div class="result">
              <h3 class="marker">
                {{
                  help
                    ? section('help_faq')?.title || '常见问题'
                    : term
                      ? '搜索结果'
                      : events
                        ? '活动详情'
                        : isNews
                          ? '公告列表'
                          : category === 'docs'
                            ? '产品文档'
                            : '教程列表'
                }}<small>{{ results.length }} {{ help ? '条' : '篇' }}</small>
              </h3>
              <select v-if="!help" v-model="sort" aria-label="文章排序">
                <option value="default">推荐排序</option>
                <option value="title">标题排序</option>
              </select>
            </div>
            <p class="notice" v-if="!help && loading">加载中…</p>
            <p class="notice" v-else-if="failed.includes(category)">内容加载失败，请刷新重试</p>
            <div v-else-if="!results.length" class="empty-state">
              没有找到相关内容。<button @click="reset">清除筛选</button>
            </div>
            <template v-else-if="help">
              <details v-for="[tag, q, answer, url] in results" :key="q">
                <summary>{{ q }}<ChevronDownIcon /></summary>
                <p>{{ answer }} <RouterLink :to="url">了解详情</RouterLink></p>
              </details>
            </template>
            <template v-else>
              <RouterLink v-for="a in results.slice(0, limit)" :key="a.id" class="entry" :to="a.url"
                ><div>
                  <b>{{ a.title }}</b
                  ><small>{{ a.summary }}</small>
                </div>
                <span>{{ a.tag }}</span></RouterLink
              >
              <TButton
                v-if="limit < results.length"
                class="load"
                theme="default"
                variant="outline"
                @click="limit += 5"
                >加载更多</TButton
              >
            </template>
          </div>
        </div>
      </div>
    </template>
    <template v-else-if="post">
      <div class="crumbs wrap">
        <RouterLink to="/">首页</RouterLink> / <RouterLink :to="'/' + category">{{ title }}</RouterLink> /
        {{ post.title }}
      </div>
      <div class="reader wrap">
        <aside>
          <h3>{{ title }}</h3>
          <RouterLink v-for="p in posts" :key="p.id" :to="p.url" :class="{ on: p === post }">{{
            p.title
          }}</RouterLink>
        </aside>
        <div class="prose">
          <h1>{{ post.title }}</h1>
          <div class="byline">
            {{ post.tag }} · {{ site.siteName }}<button @click="copy"><FileCopyIcon />{{ feedback }}</button>
          </div>
          <p class="intro">{{ post.summary }}</p>
          <img v-if="imageURL(post.cover_url)" class="story-cover" :src="post.cover_url" alt="" />
          <div v-if="post.html" class="story-text" v-html="post.html" />
          <TButton v-if="events" @click="emit('go', slug === 'renew' ? '/console/vps' : '/products')">{{
            slug === 'renew' ? '管理我的实例' : '选择套餐'
          }}</TButton>
          <div class="prev-next">
            <RouterLink v-if="idx > 0" :to="posts[idx - 1].url"
              ><small>上一篇</small>{{ posts[idx - 1].title }}</RouterLink
            ><RouterLink v-if="idx + 1 < posts.length" :to="posts[idx + 1].url"
              ><small>下一篇</small>{{ posts[idx + 1].title }}</RouterLink
            >
          </div>
          <h3>相关文档</h3>
          <RouterLink class="related" v-for="a in related" :key="a.id" :to="a.url">{{ a.title }}</RouterLink>
        </div>
        <div class="toc" v-if="post.parts.length">
          <b>本文目录</b
          ><button v-for="([heading], i) in post.parts" :key="i" @click="scrollToSection('p' + i)">
            {{ heading }}
          </button>
        </div>
      </div></template
    >
    <div v-else-if="loading" class="empty-state">加载中…</div>
    <div v-else-if="failed.includes(category)" class="empty-state">内容加载失败，请刷新重试</div>
    <div v-else class="empty-state">
      未找到这篇文章。<RouterLink :to="'/' + category">返回{{ title }}</RouterLink>
    </div>
    <div class="band" v-if="!help || shown('help_contact')">
      <div class="wrap">
        <h3>{{ section('help_contact')?.title || '还有其他问题？' }}</h3>
        <TButton @click="emit('go', siteLink(section('help_contact')?.cta_url) || '/console/tickets')">{{
          section('help_contact')?.cta_button_text || '提交工单'
        }}</TButton>
      </div>
    </div>
  </main>
</template>
