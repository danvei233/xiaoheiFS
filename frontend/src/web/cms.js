import { computed, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import { getCmsBlocks, getCmsPosts } from '@/services/user';
import { useSiteStore } from '@/stores/site';
import { parseJson } from '@/components/portal/cms';
import { cleanArticle } from './article';
import { articleTags } from './records';

export const categories = ['docs', 'tutorials', 'activities', 'announcements'];

// Keep published articles in the CMS, including their order and any operator edits.
async function readCategory(category, lang) {
  const posts = [];
  for (;;) {
    const { data } = await getCmsPosts({ category_key: category, lang, limit: 100, offset: posts.length });
    const rows = data.items || [];
    posts.push(...rows);
    if (!rows.length || posts.length >= data.total || !data.total) break;
  }
  return posts.map((post) => {
    const id = post.slug;
    const html = cleanArticle(post.content_html);
    const body = document.createElement('div');
    body.innerHTML = html;
    const parts = Array.from(body.querySelectorAll('h2'), (h, i) => {
      h.id = 'p' + i;
      return [h.textContent];
    });
    return {
      ...post,
      category,
      id,
      html: body.innerHTML,
      parts,
      tag: articleTags[id] || '其他',
      url: '/' + category + '/' + encodeURIComponent(id),
    };
  });
}

export function usePortal() {
  const route = useRoute();
  const site = useSiteStore();
  const page = computed(() => route.path.split('/')[1] || 'home');
  const articles = ref([]);
  const loading = ref(true);
  const failed = ref([]);
  const blocks = ref(null);
  const fetchingBlocks = ref(true);
  const footer = ref({});
  // The reference library is Chinese. Prefer explicitly localized posts when available.
  watch(
    () => site.cmsLang,
    async (lang, _, onCleanup) => {
      let stale = false;
      onCleanup(() => {
        stale = true;
      });
      loading.value = true;
      const results = await Promise.allSettled(
        categories.map(async (category) => {
          const rows = await readCategory(category, lang);
          return rows.length || lang === 'zh-CN' ? rows : readCategory(category, 'zh-CN');
        }),
      );
      if (stale) return;
      articles.value = results.flatMap((r) => (r.status === 'fulfilled' ? r.value : []));
      failed.value = categories.filter((_, i) => results[i].status === 'rejected');
      loading.value = false;
    },
    { immediate: true },
  );

  async function readBlocks(page, lang) {
    const { data } = await getCmsBlocks({ page, lang });
    return (data.items || [])
      .filter((b) => b.visible !== false)
      .sort((a, b) => a.sort_order - b.sort_order)
      .map((b) => ({ ...b, content: parseJson(b.content_json, {}) }));
  }
  watch(
    [page, () => site.cmsLang],
    async ([name, lang], _, onCleanup) => {
      let stale = false;
      onCleanup(() => {
        stale = true;
      });
      fetchingBlocks.value = true;
      blocks.value = null;
      const rows = await readBlocks(name, lang).catch(() => null);
      if (!stale) { blocks.value = rows; fetchingBlocks.value = false; }
    },
    { immediate: true },
  );
  watch(
    () => site.cmsLang,
    async (lang, _, onCleanup) => {
      let stale = false;
      onCleanup(() => {
        stale = true;
      });
      const rows = await readBlocks('footer', lang).catch(() => null);
      if (!stale) footer.value = rows ? rows.find((b) => b.type === 'footer')?.content : {};
    },
    { immediate: true },
  );
  return { articles, blocks, footer, loading, failed, fetchingBlocks };
}
