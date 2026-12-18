<script setup>
import { computed, ref } from 'vue';
import {
  ServerIcon,
  SecuredIcon,
  InternetIcon,
  ChartLineIcon,
  LayersIcon,
  SettingIcon,
} from 'tdesign-icons-vue-next';
import { validLink } from './navigation';

const props = defineProps({ block: Object, content: Object, preview: Boolean, articles: Array });
const c = computed(() => props.content || {});
const icons = [ServerIcon, SecuredIcon, InternetIcon, ChartLineIcon, LayersIcon, SettingIcon];
const group = ref('all'),
  chosen = ref(0);
const cards = computed(
  () =>
    c.value.items ||
    c.value.products ||
    c.value.scenarios ||
    c.value.cards ||
    c.value.channels ||
    c.value.sections ||
    [],
);
const stories = computed(() => (props.articles || []).filter((x) => x.category === props.block.page));
function href(path) {
  if (props.preview || !validLink(path)) return;
  return path;
}
</script>
<template>
  <div class="block-frame">
    <iframe
      v-if="block.type === 'custom_html'"
      sandbox=""
      referrerpolicy="no-referrer"
      title="自定义模块"
      :srcdoc="block.custom_html || '<p>暂无内容</p>'"
    />
    <section v-else class="surface" :class="block.type">
      <div class="intro">
        <span v-if="c.badge">{{ c.badge }}</span>
        <h2>
          {{ c.title1 || c.title_main || c.title || block.title
          }}<em>{{ c.title_gradient || c.typewriter_words?.[0] }}</em>
        </h2>
        <p>{{ c.desc || c.description || c.subtitle || block.subtitle }}</p>
        <div v-if="c.search_placeholder" class="lookup">{{ c.search_placeholder }}</div>
        <a v-if="c.primary_button_text" :href="href(c.primary_button_link)">{{ c.primary_button_text }}</a>
        <a v-if="c.secondary_button_text" :href="href(c.secondary_button_link)">{{
          c.secondary_button_text
        }}</a>
        <a v-if="c.button_text || c.contact_text" :href="href(c.button_link || c.contact_link)">{{
          c.button_text || c.contact_text
        }}</a>
        <div class="highlights" v-if="c.features || c.badges">
          <span v-for="x in c.features || c.badges">{{ x }}</span>
        </div>
      </div>
      <div v-if="c.stats || c.quick_stats" class="highlights">
        <span v-for="s in c.stats || c.quick_stats"
          ><strong>{{ s.value }}{{ s.suffix }}</strong> {{ s.label }}</span
        >
      </div>
      <div class="feature-grid" v-if="cards.length">
        <article
          v-for="(item, i) in cards"
          :key="i"
          :class="{ chosen: c.scenarios && i === chosen }"
          @click="chosen = i"
        >
          <component v-if="!c.sections" :is="icons[i % icons.length]" />
          <h3>{{ item.title || item.name || item.label }}</h3>
          <p>{{ item.description || item.desc || item.subtitle || item.value }}</p>
          <strong v-if="item.price">¥ {{ item.price }}</strong>
          <p v-if="c.scenarios && i === chosen">{{ item.recommended }}</p>
          <p v-for="r in item.resources">{{ r.label }}　{{ r.value }}</p>
          <p v-for="v in item.features">{{ v }}</p>
          <a v-for="l in item.links" :href="href(l.url)">{{ l.label }}</a>
          <a v-if="item.cta || item.url" :href="href(item.url || '/console/buy')"
            >{{ item.cta || '查看详情' }} ›</a
          >
        </article>
      </div>
      <div v-if="c.faqs">
        <div class="highlights">
          <button v-for="x in c.categories" @click="group = x.key" :class="{ chosen: group === x.key }">
            {{ x.label }}
          </button>
        </div>
        <details v-for="x in c.faqs.filter((f) => group === 'all' || f.category === group)">
          <summary>{{ x.question }}</summary>
          <p>{{ x.answer }}</p>
        </details>
      </div>
      <div v-if="c.rows" class="compare">
        <table>
          <tbody>
            <tr v-for="x in c.rows">
              <th>{{ x.feature }}</th>
              <td v-for="v in x.values">{{ v }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="block.type === 'posts'">
        <a v-for="x in stories" :href="href(x.url)">{{ x.title }}</a>
        <p v-if="!stories.length">暂无已发布文章</p>
      </div>
      <div class="intro" v-if="c.cta_title">
        <h2>{{ c.cta_title }}</h2>
        <p>{{ c.cta_desc }}</p>
        <a :href="href(c.cta_url)">{{ c.cta_button_text }}</a>
      </div>
    </section>
  </div>
</template>
<style scoped>
.block-frame {
  container-type: inline-size;
  min-width: 0;
  color: #152342;
  background: white;
  overflow-wrap: anywhere;
  text-align: left;
}
iframe {
  width: 100%;
  border: none;
  min-height: 340px;
}
.surface {
  padding: clamp(18px, 4cqw, 40px);
  background: linear-gradient(#edf5ff, #fff);
  font:
    14px/1.6 system-ui,
    sans-serif;
}
.intro {
  text-align: center;
  margin: 0 auto 20px;
}
.intro span,
.surface em,
.surface strong,
.surface .chosen,
.surface a {
  color: #0052d9;
  font-style: normal;
}
.surface h2 {
  font-size: clamp(21px, 4cqw, 32px);
  line-height: 1.35;
  margin: 7px 0;
}
.surface h3 {
  font-size: 16px;
  font-weight: 600;
  margin: 7px 0;
}
.surface p {
  font-size: 14px;
  color: #59687f;
  margin: 5px 0;
  line-height: 1.7;
}
.surface a {
  display: block;
  margin-top: 9px;
}
.surface .intro a {
  display: inline-block;
  color: white;
  background: #0052d9;
  padding: 8px 18px;
  margin: 12px 6px 0;
}
.surface .intro a + a {
  color: #0052d9;
  background: white;
}
.feature-grid {
  display: grid;
  gap: 14px;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, clamp(180px, 29cqw, 310px)), 1fr));
}
article,
.lookup {
  border: 1px solid #e3eaf4;
  padding: 18px;
  background: white;
  border-radius: 5px;
}
.lookup {
  padding: 10px;
  color: #778398;
}
.surface svg {
  width: 27px;
  height: 27px;
  display: block;
  color: #0762ea;
}
.highlights {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  justify-content: center;
  margin: 16px 0;
}
details {
  padding: 14px;
  border-bottom: 1px solid #e5edf6;
}
summary,
.calculator article {
  cursor: pointer;
}
article.chosen {
  border-color: #0052d9;
}
.compare {
  overflow: auto;
}
table {
  border-collapse: collapse;
  width: 100%;
  white-space: nowrap;
}
th,
td {
  border-bottom: 1px solid #e5edf6;
  padding: 10px;
  text-align: left;
}
@container (max-width:440px) {
  .feature-grid {
    grid-template-columns: 1fr;
  }
}
</style>
