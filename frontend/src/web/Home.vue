<script setup>
import { useRoute, useRouter } from 'vue-router';
import HeroCloud from './HeroCloud.vue';
import { plans, topics, productIds } from './catalog';
import { PauseIcon, PlayIcon } from 'tdesign-icons-vue-next';
import { ref, computed, watch, nextTick, onMounted, onBeforeUnmount, defineAsyncComponent } from 'vue';
import TButton from 'tdesign-vue-next/es/button/index.mjs';
import TInput from 'tdesign-vue-next/es/input/index.mjs';
import TDialog from 'tdesign-vue-next/es/dialog/index.mjs';
import { Tabs as TTabs, TabPanel as TTabPanel } from 'tdesign-vue-next/es/tabs/index.mjs';
import {
  SearchIcon,
  ChevronDownIcon,
  ViewListIcon,
  CloseIcon,
  ServerIcon,
  CpuIcon,
  InternetIcon,
  CodeIcon,
  DesktopIcon,
  CheckCircleFilledIcon,
  ArticleIcon,
  HelpCircleIcon,
  NotificationIcon,
  ServiceIcon,
  BacktopIcon,
  AppIcon,
  LayersIcon,
} from 'tdesign-icons-vue-next';
import { banners, products, shortcuts, solutions, resources, groups } from './content';
const slide = ref(0),
  selected = ref(0),
  popup = ref(''),
  keyword = ref(''),
  menu = ref(false);
const route = useRoute(),
  router = useRouter();
watch(
  () => route.query.scene,
  (scene) => {
    slide.value = scene === 'chip' ? 1 : scene === 'earth' ? 2 : 0;
  },
  { immediate: true },
);
const paused = ref(matchMedia('(prefers-reduced-motion: reduce)').matches);
const active = computed(() =>
  route.path === '/'
    ? 'home'
    : route.meta.page
      ? route.meta.page === 'activities'
        ? '/activities'
        : 'support'
      : route.path.split('/')[1],
);
watch(
  () => route.fullPath,
  () => {
    close();
    visible.value = false;
    keyword.value = '';
    nextTick(onScroll);
  },
);
const visible = ref(false),
  detail = ref(0),
  scrolled = ref(false),
  searchBar = ref(null);
const banner = computed(() => heroSlides(banners, customHero.value || {})[slide.value]),
  solution = computed(() => solutions[selected.value]);
const productIcons = [ServerIcon, CpuIcon, LayersIcon, InternetIcon],
  docIcons = [ArticleIcon, HelpCircleIcon, NotificationIcon, ServiceIcon];
const solutionIcons = [InternetIcon, CodeIcon, DesktopIcon, CpuIcon];
import { validLink, defaults, menuFor } from './navigation';
import { usePortal } from './cms';
import { useSiteStore } from '@/stores/site';
import { useAuthStore } from '@/stores/auth';
import { siteLink, parseJson, list, strings, heroSlides } from '@/components/portal/cms';
import baseStyles from './style.css?inline';
import portalStyles from './portal.css?inline';
import mobileStyles from './phone.css?inline';
// Activate the reference reset only on public pages, including teleported menus.
const sheet = document.createElement('style');
sheet.textContent = baseStyles + portalStyles + mobileStyles;
document.head.appendChild(sheet);
onBeforeUnmount(() => sheet.remove());
const site = useSiteStore(),
  auth = useAuthStore();
const { articles, footer, blocks, loading, failed, fetchingBlocks } = usePortal();
const waiting = computed(() => fetchingBlocks.value || (loading.value && !!route.meta.page && route.meta.page !== 'help'));
const registrations = computed(() =>
  list(footer.value?.beian_info).length
    ? list(footer.value.beian_info)
    : list(parseJson(site.settings.beian_info_list, [])),
);
const footerGroups = computed(() =>
  Array.isArray(footer.value?.sections)
    ? list(footer.value.sections).map((s) => [
        s.title,
        list(s.links)
          .filter((l) => siteLink(l.url))
          .map((l) => [l.label, l.url]),
      ])
    : groups.map(([title, links]) => [title === '云寻互联' ? site.siteName : title, links]),
);
const homeRows = computed(
  () =>
    blocks.value ?? ['hero', 'features', 'products', 'cta'].map((type) => ({ type, id: type, content: {} })),
);
const publishedBlocks = computed(() =>
  route.params.item
    ? []
    : (blocks.value || []).filter(
        (b) =>
          b.type === 'custom_html' ||
          b.type === 'stats' ||
          (b.type === 'resources' && b.content.items?.length),
      ),
);
const customHero = computed(() => homeRows.value.find((b) => b.type === 'hero')?.content);

const BlockSurface = defineAsyncComponent(() => import('./BlockSurface.vue'));
const navigation = computed(() => {
  let items = defaults;
  try {
    const raw = parseJson(site.settings.site_nav_items, []);
    if (raw.length) items = raw.filter((i) => i?.label && validLink(i.url));
  } catch {}
  const mapped = { '/products': 'products', '/docs': 'support', '/solutions': 'solutions' };
  return [
    ['首页', 'home', '_self', 'home'],
    ...menuFor(items, site.cmsLang).map((i) => [i.label, mapped[i.url] || i.url, i.target, i.id || i.url]),
  ];
});
function follow(target, mode) {
  const url =
    { home: '/', products: '/products', support: '/docs', solutions: '/solutions' }[target] || target;
  if (!validLink(url)) return;
  close();
  if (mode === '_blank') window.open(url, '_blank', 'noopener,noreferrer');
  else if (url.startsWith('/')) go(url);
  else window.location.assign(url);
}
const menuList = computed(() =>
  popup.value === 'products' ? products.map((p, i) => [p.name, p.text, i]) : resources,
);
const entries = computed(() => [
  ...products.map((p, i) => [p.name, p.text, i]),
  ...topics.map((s) => [s.name, s.summary, '/solutions/' + s.id]),
  ...plans.map((p) => [p.name, p.use, '/products/' + p.id]),
  ...articles.value.map((a) => [a.title, a.summary + a.tag, a.url]),
  ['产品中心', '产品选购与对比', '/products'],
  ['文档中心', '产品文档与支持', '/docs'],
  ['解决方案', '场景与行业', '/solutions'],
  ['帮助中心', '常见问题', '/help'],
  ...resources,
  ...groups.slice(2).flatMap((g) => g[1].map(([name, key]) => [name, site.siteName, key])),
  ['快速上云', '选购云服务器', 'buy'],
]);
const matches = computed(() =>
  entries.value
    .filter(([name, desc]) => (name + desc).toLowerCase().includes(keyword.value.trim().toLowerCase()))
    .slice(0, 7),
);
function openProduct() {
  visible.value = false;
  go(detail.value);
}
function toggleMenu() {
  menu.value = !menu.value;
  popup.value = '';
}
function close() {
  popup.value = '';
  menu.value = false;
}
function show(id) {
  close();
  detail.value = id;
  visible.value = true;
}
function go(path) {
  close();
  if (typeof path === 'number') path = '/products/' + productIds[path];
  if (path === 'buy') path = '/console/buy';
  const url =
    {
      home: '/',
      products: '/products',
      solutions: '/solutions',
      support: '/docs',
      '#products': '/products',
    }[path] || path;
  if (/^https?:/i.test(url) && siteLink(url)) return window.location.assign(url);
  if (!validLink(url)) return;
  if (route.fullPath === url) window.scrollTo({ top: 0, behavior: 'smooth' });
  else router.push(url);
}
function toggle(name) {
  popup.value = popup.value === name ? '' : name;
  menu.value = false;
}
function openSearch() {
  popup.value = 'search';
  menu.value = false;
  nextTick(() => searchBar.value?.focus());
}

function onScroll() {
  scrolled.value = window.scrollY > 320;
}
function backTop() {
  window.scrollTo({ top: 0, behavior: 'smooth' });
}
function escape(event) {
  if (event.key === 'Escape') close();
}
function outside(e) {
  if (!e.target.closest('header')) close();
}
let startPoint;
function touchStart(e) {
  startPoint = e.touches.length === 1 ? e.touches[0] : null;
}
function touchEnd(e) {
  if (!startPoint || e.touches.length) return;
  const dx = e.changedTouches[0].clientX - startPoint.clientX;
  const dy = e.changedTouches[0].clientY - startPoint.clientY;
  startPoint = null;
  if (Math.abs(dx) > 55 && Math.abs(dx) > Math.abs(dy) * 1.5)
    slide.value = (slide.value + (dx < 0 ? 1 : -1) + banners.length) % banners.length;
}
onMounted(() => {
  window.addEventListener('scroll', onScroll, { passive: true });
  document.addEventListener('keydown', escape);
  document.addEventListener('pointerdown', outside);
  onScroll();
});
onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll);
  document.removeEventListener('keydown', escape);
  document.removeEventListener('pointerdown', outside);
});
</script>

<template>
  <header>
    <div class="nav-shell">
      <a class="brand" href="/" @click.prevent="go('home')"
        ><img :src="site.logoUrl || '/mark.svg'" alt="" />{{ site.siteName }}</a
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
            <button v-for="[name, desc, key] in matches" :key="name" @click="go(key)">
              <SearchIcon />{{ name }}
            </button>
            <div v-if="!matches.length" class="empty">没有找到相关内容，试试“云服务器”或“工单”。</div>
          </div>
        </div>
        <button aria-label="搜索" class="search-mobile" @click="popup === 'search' ? close() : openSearch()">
          <component :is="popup === 'search' ? CloseIcon : SearchIcon" />
        </button>
        <button class="console" @click="go('/console')">控制台</button>
        <button class="login" v-if="!auth.token" @click="go('/login')">登录</button>
        <TButton class="signup" v-if="!auth.token" theme="primary" @click="go('/register')">免费注册</TButton>
        <button class="hamburger" aria-label="导航菜单" :aria-expanded="menu" @click="toggleMenu">
          <component :is="menu ? CloseIcon : ViewListIcon" />
        </button>
      </div>
    </div>
    <div v-if="popup === 'products' || popup === 'support'" class="mega">
      <div class="wrap">
        <div class="mega-title">
          <b>{{ popup === 'products' ? '云产品' : '文档与支持' }}</b
          ><button @click="go(popup === 'products' ? '/products' : '/help')">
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
        {{ name }}</button
      ><button @click="go('/help')">帮助中心</button><button @click="go('/tutorials')">教程学院</button
      ><button @click="go('/announcements')">服务公告</button><button @click="go('/console')">控制台</button
      ><button @click="go('/console/tickets')">我的工单</button>
      <div class="phone-access">
        <TButton variant="outline" @click="go('/login')">登录</TButton
        ><TButton @click="go('/register')">免费注册</TButton>
      </div>
    </div>
  </header>
  <main v-if="waiting" class="portal-loading" aria-busy="true" role="status">
    <t-loading size="32px" text="正在加载内容…" />
  </main>
  <main v-else-if="route.path === '/'">
    <template v-for="{ id, type, content: c } in homeRows" :key="id">
      <section
        id="home"
        v-if="type === 'hero'"
        :class="'hero scene' + slide"
        @touchstart.passive="touchStart"
        @touchend.passive="touchEnd"
      >
        <HeroCloud :key="slide" :slide="slide" :paused="paused" />
        <div class="wrap hero-inner">
          <div class="hero-copy" :key="slide" aria-live="polite">
            <h1>{{ banner.title }}</h1>
            <p>{{ banner.text }}</p>
            <div class="actions">
              <TButton theme="primary" @click="go(banner.action)">{{ banner.cta }}</TButton>
              <TButton
                theme="default"
                variant="outline"
                @click="banner.more ? go(banner.more) : show(banner.detail)"
                >{{ banner.moreLabel || '了解详情' }}</TButton
              >
            </div>
          </div>
          <div class="switches" role="group" aria-label="切换推荐内容">
            <button
              v-for="(b, i) in banners"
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
      <div class="quick" v-if="type === 'features'">
        <div class="wrap quick-row">
          <button
            v-for="([name, desc, key], index) in list(c.items).length
              ? list(c.items).map((item, i) => [
                  item.title,
                  item.description,
                  siteLink(item.url) || shortcuts[i % 4][2],
                ])
              : shortcuts"
            :key="name"
            @click="go(key)"
          >
            <i class="sprite" :style="{ '--col': index }"></i>
            <span
              ><strong>{{ name }}</strong
              ><small>{{ desc }}</small></span
            >
          </button>
        </div>
      </div>
      <section class="wrap block" id="products" v-if="type === 'products'">
        <div class="heading">
          <h2>{{ c.title || '热门云产品' }}</h2>
          <button @click="go('/products')"><AppIcon />全部产品</button>
        </div>
        <div class="products">
          <article
            v-for="(p, i) in list(c.items).length ? list(c.items) : products.slice(0, 3)"
            :key="p.name || p.title"
          >
            <i class="sprite row2" :style="{ '--col': i }"></i>
            <h3>
              {{ p.title || p.name }}<em v-if="p.tag">{{ p.tag }}</em>
            </h3>
            <p>
              {{ p.description || p.text }} <strong v-if="p.price">¥{{ p.price }}</strong>
            </p>
            <div class="features">
              <span v-for="point in strings(p.points || p.tags)" :key="point">{{ point }}</span>
            </div>
            <div class="product-links">
              <TButton theme="primary" variant="outline" @click="go(siteLink(p.cta_url) || 'buy')">{{
                p.cta_text || '立即选购'
              }}</TButton
              ><button v-if="i < products.length" @click="show(i)">查看详情</button>
            </div>
          </article>
        </div>
      </section>
      <template v-if="type === 'cta'">
        <section id="solutions" class="solutions block">
          <div class="wrap">
            <div class="heading">
              <h2>场景解决方案</h2>
              <button @click="go('/solutions')"><AppIcon />全部解决方案</button>
            </div>
            <TTabs v-model="selected" class="scene-tabs">
              <TTabPanel v-for="(s, i) in solutions" :key="i" :value="i">
                <template #label><component :is="solutionIcons[i]" />{{ s.name }}</template>
              </TTabPanel>
            </TTabs>
            <div class="scene-content" :key="selected">
              <div class="scene-text">
                <h3>{{ solution.title }}</h3>
                <p>{{ solution.text }}</p>
                <div v-for="item in solution.items" :key="item" class="step">
                  <CheckCircleFilledIcon />{{ item }}
                </div>
                <TButton theme="primary" @click="show(solution.product)"
                  >了解{{ products[solution.product].name }}</TButton
                >
              </div>
              <div class="visual" aria-hidden="true">
                <div class="orbit"></div>
                <div class="orbit two"></div>
                <i class="sprite row2" :style="{ '--col': solution.art - 4 }"></i>
              </div>
            </div>
          </div>
        </section>
        <section id="support" class="wrap block">
          <div class="heading">
            <h2>文档与支持</h2>
            <button @click="go('/help')"><HelpCircleIcon />帮助中心</button>
          </div>
          <div class="resources">
            <button v-for="([name, desc, key], i) in resources" :key="name" @click="go(key)">
              <component :is="docIcons[i]" /><strong>{{ name }}</strong
              ><small>{{ desc }}</small>
            </button>
          </div>
        </section>
        <section class="start">
          <div class="wrap">
            <div>
              <h2>{{ c.title || '开启你的第一台云服务器' }}</h2>
              <p v-if="c.desc">{{ c.desc }}</p>
            </div>
            <TButton @click="go(siteLink(c.button_link) || '/register')">{{
              c.button_text || '免费注册'
            }}</TButton>
          </div>
        </section>
      </template>
    </template>
  </main>
  <router-view v-slot="{ Component }"
    ><component
      :is="Component"
      v-if="!waiting && route.path !== '/'"
      :key="route.path"
      :articles="articles"
      :blocks="blocks"
      :loading="loading"
      :failed="failed"
      @go="go"
  /></router-view>
  <div class="wrap" v-for="block in publishedBlocks" :key="block.id">
    <BlockSurface :articles="articles" :block="block" :content="block.content" />
  </div>
  <footer v-if="footer && !waiting">
    <div class="wrap">
      <div class="footer-main">
        <div>
          <a class="brand" href="/" @click.prevent="go('home')"
            ><img :src="site.logoUrl || '/mark.svg'" alt="" />{{ site.siteName }}</a
          >
          <p v-if="footer.description">{{ footer.description }}</p>
          <span v-for="badge in strings(footer.badges)" :key="badge">{{ badge }} </span>
          <a
            v-for="link in list(footer.social_links).filter((x) => siteLink(x.url))"
            :key="link.key"
            :href="siteLink(link.url)"
            rel="noopener noreferrer"
            >{{ link.key }}</a
          >
        </div>
        <div v-for="[group, links] in footerGroups" :key="group">
          <b>{{ group }}</b
          ><button v-for="[text, key] in links" :key="text" @click="go(key)">{{ text }}</button>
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
          >{{ r.number }}</a
        >
      </div>
    </div>
  </footer>
  <button v-if="scrolled" class="back" aria-label="回到顶部" @click="backTop"><BacktopIcon /></button>
  <TDialog
    v-model:visible="visible"
    :header="products[detail].name"
    width="min(510px, 92vw)"
    :footer="false"
    :close-on-overlay-click="true"
  >
    <div class="detail">
      <i class="sprite row2" :style="{ '--col': detail }"></i>
      <p>{{ products[detail].desc }}</p>
    </div>
    <div class="modal-actions">
      <TButton variant="outline" theme="default" @click="visible = false">关闭</TButton
      ><TButton theme="primary" @click="openProduct">查看产品</TButton>
    </div>
  </TDialog>
</template>
