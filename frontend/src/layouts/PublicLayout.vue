<script setup lang="ts">
import { ref, computed, watch, nextTick, onMounted, onBeforeUnmount } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { Button as TButton, Input as TInput } from 'tdesign-vue-next';
import {
  SearchIcon,
  ChevronDownIcon,
  ViewListIcon,
  CloseIcon,
  ServerIcon,
  CpuIcon,
  InternetIcon,
  ArticleIcon,
  HelpCircleIcon,
  NotificationIcon,
  ServiceIcon,
  BacktopIcon,
  LayersIcon,
} from 'tdesign-icons-vue-next';
import { useSiteStore } from '@/stores/site';
import { useAuthStore } from '@/stores/auth';
import SiteLogoMedia from '@/components/brand/SiteLogoMedia.vue';
import { getCmsPosts, getCmsBlocks } from '@/services/user';
import { siteLink, list, parseJson, published, strings } from '@/components/portal/cms';
import { products, groups, resources } from '@/components/portal/content';
import '@/styles/portal.css';

const site = useSiteStore(),
  auth = useAuthStore();
const route = useRoute(),
  router = useRouter();
const menu = ref(false),
  popup = ref(''),
  keyword = ref(''),
  scrolled = ref(false),
  searchBar = ref<{ focus: () => void }>();
const productIcons = [ServerIcon, CpuIcon, LayersIcon, InternetIcon];
const docIcons = [ArticleIcon, HelpCircleIcon, NotificationIcon, ServiceIcon];
const aliases: Record<string, string> = { '/': 'home', '/products': 'products', '/docs': 'support' };
const active = computed(() => aliases[route.path] || route.path);
const navigation = computed(() => [
  [site.currentLang === 'en-US' ? 'Home' : '首页', 'home', '_self', 'home'],
  ...site.headerNavItems
    .filter((i) => i.label && siteLink(i.url) && i.url !== '/')
    .map((i, index) => [i.label, aliases[i.url] || i.url, i.target || '_self', String(index)]),
]);
function go(path: string | number) {
  close();
  const url = typeof path === 'number' ? '/products' : siteLink(path);
  if (!url) return;
  if (url.startsWith('http')) window.location.assign(url);
  else if (route.fullPath === url) backTop();
  else router.push(url);
}
function follow(target: string, mode: string) {
  const url = siteLink(Object.keys(aliases).find((k) => aliases[k] === target) || target);
  if (!url) return;
  if (mode === '_blank') {
    close();
    window.open(url, '_blank', 'noopener,noreferrer');
  } else go(url);
}
const productMenu = products.map((p: { name: string; text: string }) => [p.name, p.text, '/products']);
const menuList = computed(() => (popup.value === 'products' ? productMenu : resources));
const docs = ref<string[][]>([]);
const matches = computed(() =>
  [
    ...productMenu,
    ...resources,
    ['选购云服务器', '快速上云', '/console/buy'],
    ['帮助中心', '常见问题', '/help'],
    ...docs.value,
  ]
    .filter(([name, desc]) => (name + desc).toLowerCase().includes(keyword.value.trim().toLowerCase()))
    .slice(0, 7),
);
let indexed = false;
function openSearch() {
  popup.value = 'search';
  menu.value = false;
  nextTick(() => searchBar.value?.focus());
  if (indexed) return;
  indexed = true;
  getCmsPosts({ category_key: 'docs', lang: site.cmsLang, limit: 100, offset: 0 })
    .then(({ data }) => {
      docs.value = (data.items || [])
        .filter((p) => p.slug && p.title)
        .map((p) => [p.title!, p.summary || '', '/docs/' + encodeURIComponent(p.slug!)]);
    })
    .catch(() => {
      indexed = false;
    });
}
const footer = ref<Record<string, any>>();
const sections = computed(() =>
  Array.isArray(footer.value?.sections)
    ? list(footer.value?.sections).map((s) => [
        s.title,
        list(s.links)
          .filter((l) => siteLink(l.url))
          .map((l) => [l.label, l.url]),
      ])
    : groups,
);
const registrations = computed(() =>
  list(footer.value?.beian_info).length
    ? list(footer.value?.beian_info)
    : list(parseJson(site.settings.beian_info_list, [])),
);
function toggleMenu() {
  menu.value = !menu.value;
  popup.value = '';
}
function toggle(name: string) {
  popup.value = popup.value === name ? '' : name;
  menu.value = false;
}
function close() {
  popup.value = '';
  menu.value = false;
}
watch(
  () => route.fullPath,
  () => {
    close();
    keyword.value = '';
    nextTick(onScroll);
  },
);
function onScroll() {
  scrolled.value = window.scrollY > 320;
}
function backTop() {
  window.scrollTo({ top: 0, behavior: 'smooth' });
}
function escape(event: KeyboardEvent) {
  if (event.key === 'Escape') close();
}
function outside(e: PointerEvent) {
  if (!(e.target instanceof Element && e.target.closest('.nav-shell, .mobile-nav, .mega'))) close();
}
onMounted(() => {
  window.addEventListener('scroll', onScroll, { passive: true });
  document.addEventListener('keydown', escape);
  document.addEventListener('pointerdown', outside);
  onScroll();
  getCmsBlocks({ page: 'footer', lang: site.cmsLang })
    .then(({ data }) => {
      footer.value = published(data.items || [], []).find((b) => b.type === 'footer')?.content;
    })
    .catch(() => {
      footer.value = {};
    });
});
onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll);
  document.removeEventListener('keydown', escape);
  document.removeEventListener('pointerdown', outside);
});
</script>
<template>
  <div class="xh-portal">
    <header>
      <div class="nav-shell">
        <router-link to="/" class="brand"
          ><SiteLogoMedia :size="34" /><span>{{ site.siteName }}</span></router-link
        >
        <nav aria-label="主导航">
          <div
            class="nav-group"
            v-for="[label, target, mode, uid] in navigation"
            :key="uid"
            :class="{
              current: popup === 'products' || popup === 'support' ? popup === target : active === target,
            }"
          >
            <button @click="follow(target, mode)">{{ label }}</button>
            <button
              v-if="['products', 'support'].includes(target)"
              class="drop"
              :aria-label="label + '菜单'"
              :aria-expanded="popup === target"
              @click="toggle(target)"
            >
              <ChevronDownIcon :class="{ flip: popup === target }" />
            </button>
          </div>
        </nav>
        <div class="nav-right">
          <div class="search" :class="{ opened: popup === 'search' }">
            <TInput
              ref="searchBar"
              v-model="keyword"
              placeholder="搜索产品与文档"
              clearable
              @focus="openSearch"
              @click="openSearch"
              @enter="matches.length && go(matches[0][2])"
            >
              <template #prefix-icon><SearchIcon /></template>
            </TInput>
            <div v-if="popup === 'search'" class="suggest">
              <div class="muted">{{ keyword.trim() ? '搜索结果' : '热门搜索' }}</div>
              <button v-for="[name, , key] in matches" :key="key + name" @click="go(key)">
                <SearchIcon />{{ name }}
              </button>
              <div v-if="!matches.length" class="empty">没有找到相关内容，试试“云服务器”或“工单”。</div>
            </div>
          </div>
          <button
            aria-label="搜索"
            class="search-mobile"
            @click="popup === 'search' ? close() : openSearch()"
          >
            <component :is="popup === 'search' ? CloseIcon : SearchIcon" />
          </button>
          <button class="console" :class="{ signed: auth.token }" @click="go('/console')">控制台</button>
          <button v-if="!auth.token" class="login" @click="go('/login')">登录</button>
          <TButton v-if="!auth.token" class="signup" theme="primary" @click="go('/register')"
            >免费注册</TButton
          >
          <button class="hamburger" aria-label="导航菜单" :aria-expanded="menu" @click="toggleMenu">
            <component :is="menu ? CloseIcon : ViewListIcon" />
          </button>
        </div>
      </div>
      <div v-if="popup === 'products' || popup === 'support'" class="mega">
        <div class="wrap">
          <div class="mega-title">
            <b>{{ popup === 'products' ? '云产品' : '文档与支持' }}</b><button
              @click="go(popup === 'products' ? '/products' : '/help')"
            >
              {{ popup === 'products' ? '全部产品' : '帮助中心' }}
            </button>
          </div>
          <div class="mega-grid">
            <button v-for="([name, desc, key], idx) in menuList" :key="name" @click="go(key)">
              <component :is="(popup === 'products' ? productIcons : docIcons)[idx]" /><strong>{{
                name
              }}</strong
              ><small>{{ desc }}</small>
            </button>
          </div>
        </div>
      </div>
      <button
        v-if="menu || popup === 'search'"
        aria-label="收起面板"
        class="phone-cover"
        @click="close"
      ></button>
      <div v-if="menu" class="mobile-nav">
        <button
          v-for="[name, path, mode, uid] in navigation"
          :key="uid"
          :class="{ isActive: active === path }"
          @click="follow(path, mode)"
        >
          {{ name }}</button><button @click="go('/help')">帮助中心</button
        ><button @click="go('/tutorials')">教程学院</button
        ><button @click="go('/announcements')">服务公告</button><button @click="go('/console')">控制台</button
        ><button @click="go('/console/tickets')">我的工单</button>
        <div v-if="!auth.token" class="phone-access">
          <TButton variant="outline" @click="go('/login')">登录</TButton
          ><TButton @click="go('/register')">免费注册</TButton>
        </div>
      </div>
    </header>

    <router-view :key="route.path" />
    <footer v-if="footer">
      <div class="wrap">
        <div class="footer-main">
          <div>
            <router-link to="/" class="brand"
              ><SiteLogoMedia :size="34" /><span>{{ site.siteName }}</span></router-link
            >
            <p v-if="footer.description">{{ footer.description }}</p>
            <span v-for="item in strings(footer.badges)" :key="item">{{ item }} </span>
            <template v-for="item in list(footer.social_links)" :key="item.key">
              <a
                v-if="siteLink(item.url)"
                :href="siteLink(item.url)"
                target="_blank"
                rel="noopener noreferrer"
                >{{ item.key }}</a
              >
            </template>
          </div>
          <div v-for="[group, links] in sections" :key="group">
            <b>{{ group }}</b><button v-for="[text, key] in links" :key="text" @click="go(key)">
              {{ text }}
            </button>
          </div>
        </div>
        <div class="end">
          {{ site.settings.copyright_text || '© ' + new Date().getFullYear() + ' ' + site.siteName }}
          <a
            v-for="r in registrations"
            :key="r.number"
            :href="siteLink(r.link_url) || undefined"
            target="_blank"
            rel="noopener noreferrer"
            ><img v-if="siteLink(r.icon_url)" :src="siteLink(r.icon_url)" alt="" width="16" height="16" />
            {{ r.number }}</a
          >
        </div>
      </div>
    </footer>
    <button v-if="scrolled" class="back" aria-label="回到顶部" @click="backTop"><BacktopIcon /></button>
  </div>
</template>
