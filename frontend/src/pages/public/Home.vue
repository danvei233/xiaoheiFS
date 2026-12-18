<script setup lang="ts">
import { useSiteStore } from '@/stores/site';
const site = useSiteStore();
import { computed, ref, shallowRef, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { Button as TButton, Dialog as TDialog, Tabs as TTabs, TabPanel as TTabPanel } from 'tdesign-vue-next';
import {
  InternetIcon,
  CodeIcon,
  DesktopIcon,
  CpuIcon,
  CheckCircleFilledIcon,
  ArticleIcon,
  HelpCircleIcon,
  NotificationIcon,
  ServiceIcon,
  AppIcon,
} from 'tdesign-icons-vue-next';
import DOMPurify from 'dompurify';
import PortalHero from '@/components/portal/PortalHero.vue';
import { published, siteLink, list, strings } from '@/components/portal/cms';
import { products, shortcuts, solutions, resources } from '@/components/portal/content';
import { getCmsBlocks } from '@/services/user';
import { useAuthStore } from '@/stores/auth';

const auth = useAuthStore(),
  router = useRouter();
const selected = ref(0);
const solution = computed(() => solutions[selected.value]);
const solutionIcons = [InternetIcon, CodeIcon, DesktopIcon, CpuIcon];
const docIcons = [ArticleIcon, HelpCircleIcon, NotificationIcon, ServiceIcon];
const visible = ref(false),
  detail = shallowRef<Record<string, any>>(products[0]);
function show(item: Record<string, any>) {
  if (props.previewBlock) return;
  detail.value = item;
  visible.value = true;
}
function go(path: string) {
  if (props.previewBlock) return;
  visible.value = false;
  const url = siteLink(path);
  if (!url) return;
  if (url.startsWith('http')) window.location.assign(url);
  else router.push(url);
}
function cards(c: Record<string, any>) {
  if (!Array.isArray(c.items)) return products.slice(0, 3);
  return list(c.items).map((p) => ({
    ...p,
    name: p.title || p.name,
    text: p.description || p.text,
    points: strings(p.points || p.tags),
    cta_url: siteLink(p.cta_url),
  }));
}
const props = defineProps<{previewBlock?: import('@/services/types').CMSBlock}>();
const serverBlocks = shallowRef<ReturnType<typeof published>>();
const blocks = computed(()=>props.previewBlock ? published([props.previewBlock],[]) : serverBlocks.value);
onMounted(async () => {
  if (props.previewBlock) return;
  try {
    const { data } = await getCmsBlocks({ page: 'home', lang: site.cmsLang });
    serverBlocks.value = published(data.items || [], []);
  } catch {
    serverBlocks.value = published(undefined, ['hero', 'features', 'products', 'cta']);
  }
});
</script>
<template>
  <main class="portal-home">
    <div v-if="!blocks" class="hero" aria-label="加载首页" aria-busy="true"></div>
    <template v-for="{ id, type, content: c } in blocks" :key="id">
      <template v-if="type === 'hero'">
        <PortalHero :c="c" @go="go" @show="show" />
        <div class="wrap highlights" v-if="list(c.cards).length || strings(c.typewriter_words).length">
          <span v-for="word in strings(c.typewriter_words)" :key="word">{{ word }}</span>
          <div v-for="item in list(c.cards)" :key="item.title">
            <b>{{ item.title }}</b>
            <p>{{ item.desc }}</p>
          </div>
        </div>
      </template>
      <div
        v-if="(type === 'stats' || type === 'hero') && list(c.stats || c.items).length"
        class="wrap highlights"
      >
        <div v-for="stat in list(c.stats || c.items)" :key="stat.label">
          <b>{{ stat.value }}{{ stat.suffix }}</b>
          <p>{{ stat.label }}</p>
        </div>
      </div>
      <template v-if="type === 'features'">
        <div class="quick">
          <div class="wrap quick-row">
            <button v-for="([name, desc, key], index) in shortcuts" :key="name" @click="go(key)">
              <i class="sprite" :style="{ '--col': index }"></i>
              <span
                ><strong>{{ name }}</strong
                ><small>{{ desc }}</small></span
              >
            </button>
          </div>
        </div>

        <section class="wrap block" v-if="c.title || c.desc || list(c.items).length">
          <small class="eyebrow" v-if="c.badge">{{ c.badge }}</small>
          <h2>{{ c.title }}</h2>
          <p>{{ c.desc }}</p>
          <div class="highlights">
            <div v-for="(item, i) in list(c.items)" :key="i">
              <i class="sprite" :style="{ '--col': i % 4 }"></i>
              <h3>{{ item.title }}</h3>
              <p>{{ item.description }}</p>
            </div>
          </div>
        </section>
      </template>
      <template v-else-if="type === 'products'">
        <section class="wrap block" id="products">
          <small class="eyebrow" v-if="c.badge">{{ c.badge }}</small>
          <div class="heading">
            <h2>{{ c.title || '热门云产品' }}</h2>
            <button @click="go('/products')"><AppIcon />全部产品</button>
          </div>
          <div class="products">
            <article v-for="(p, i) in cards(c)" :key="i">
              <i class="sprite row2" :style="{ '--col': i % 4 }"></i>
              <h3>
                {{ p.name }}<em v-if="p.tag">{{ p.tag }}</em>
              </h3>
              <p>{{ p.text }}</p>
              <b v-if="p.price != null && p.price !== ''">{{
                /^\d+(\.\d+)?$/.test(String(p.price)) ? '￥' + p.price + (p.unit || '/月起') : p.price
              }}</b>
              <div class="features">
                <span v-for="point in p.points" :key="point">{{ point }}</span>
              </div>
              <div class="product-links">
                <TButton theme="primary" variant="outline" @click="go(p.cta_url || '/console/buy')">{{
                  p.cta_text || '立即选购'
                }}</TButton><button @click="show(p)">查看详情</button>
              </div>
            </article>
          </div>
        </section>
        <section id="solutions" class="solutions block">
          <div class="wrap">
            <div class="heading">
              <h2>场景解决方案</h2>
              <button @click="go('/products')"><AppIcon />查看产品</button>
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
                <TButton theme="primary" @click="show(products[solution.product])"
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
      </template>
      <section v-else-if="type === 'cta'" class="start">
        <div class="wrap">
          <div>
            <h2>{{ c.title || '开启你的第一台云服务器' }}</h2>
            <p v-if="c.desc">{{ c.desc }}</p>
            <small>{{ strings(c.features).join('　·　') }}</small>
          </div>
          <TButton @click="go(siteLink(c.button_link) || (auth.token ? '/console/buy' : '/register'))">{{
            c.button_text || (auth.token ? '立即选购' : '免费注册')
          }}</TButton>
        </div>
      </section>
      <section
        v-else-if="type === 'html' || type === 'custom_html'"
        class="wrap block"
        v-html="
          DOMPurify.sanitize(String(c.html || ''), {
            USE_PROFILES: { html: true },
            FORBID_TAGS: ['style', 'form'],
            FORBID_ATTR: ['style'],
          })
        "
      ></section>
    </template>
    <TDialog
      v-model:visible="visible"
      :header="detail.name"
      width="min(510px, 92vw)"
      :footer="false"
      :close-on-overlay-click="true"
    >
      <div class="detail xh-portal">
        <i class="sprite row2" :style="{ '--col': Math.max(0, products.indexOf(detail)) }"></i>
        <p>{{ detail.desc || detail.text }}</p>
      </div>
      <div class="modal-actions xh-portal">
        <TButton variant="outline" theme="default" @click="visible = false">关闭</TButton
        ><TButton theme="primary" @click="go('/products')">查看产品</TButton>
      </div>
    </TDialog>
  </main>
</template>
