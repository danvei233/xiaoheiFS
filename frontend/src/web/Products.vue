<script setup>
import { ref, computed } from 'vue';
import { useRoute } from 'vue-router';
import TInput from 'tdesign-vue-next/es/input/index.mjs';
import TButton from 'tdesign-vue-next/es/button/index.mjs';
import {
  SearchIcon,
  ServerIcon,
  InternetIcon,
  ControlPlatformIcon,
  CpuIcon,
  ServiceIcon,
  BookIcon,
  LayersIcon,
  CheckCircleFilledIcon,
} from 'tdesign-icons-vue-next';
import { list, siteLink } from '@/components/portal/cms';
import { plans as examples, productIds } from './catalog';
import { products } from './content';
const emit = defineEmits(['go']);
const props = defineProps(['blocks', 'articles', 'loading', 'failed']);
const section = (type) => props.blocks?.find((b) => b.type === type)?.content;
const shown = (type) => !!item || !props.blocks || !!section(type);
const item = useRoute().params.item;
const plans = computed(() => {
  const rows = list(section('pricing')?.products);
  if (!rows.length) return examples;
  return rows.map((row, i) => {
    const original = examples[i] || examples[0];
    const number = (v, fallback) => {
      const n = parseFloat(String(v ?? '').replace(/^[¥￥]/, ''));
      return Number.isFinite(n) && n >= 0 ? n : fallback;
    };
    const plan = {
      ...original,
      id: examples[i]?.id || 'plan-' + (i + 1),
      name: row.name || original.name,
      desc: row.description || original.desc,
      price: number(row.price, original.price),
    };
    const spec = list(row.resources);
    ['cpu', 'ram', 'disk', 'band'].forEach((key, n) => (plan[key] = number(spec[n]?.value, original[key])));
    return plan;
  });
});
const choices = computed(() => {
  const rows = list(section('calculator')?.scenarios);
  return rows.length
    ? rows.map((x, i) => ({ plan: plans.value[x.plan ?? i], label: x.name })).filter((x) => x.plan)
    : plans.value.map((plan) => ({ plan, label: plan.use }));
});
const focus = computed(() => plans.value.find((p) => p.id === item));
const idx = productIds.indexOf(item);
const current = computed(() => focus.value || products[idx]);
const choice = ref(item || 'standard');
const chosen = computed(
  () => plans.value.find((p) => p.id === choice.value) || plans.value[1] || plans.value[0],
);
const query = ref(''),
  category = ref('全部产品'),
  months = ref(1),
  count = ref(1);
const catalog = computed(() => [
  [
    '计算服务',
    products
      .slice(0, 3)
      .map((p, i) => [p.name, p.text, '/products/' + productIds[i], [ServerIcon, CpuIcon, LayersIcon][i]]),
  ],
  [
    '实例套餐',
    plans.value.map((p) => [
      p.name,
      p.cpu + ' 核 ' + p.ram + ' GB · ' + p.use,
      '/products/' + p.id,
      ServerIcon,
    ]),
  ],
  [
    '网络与镜像',
    [
      ['地域与线路', products[3].text, '/products/network', InternetIcon],
      ['系统镜像', '查看镜像选择与重装注意事项', '/docs/images', LayersIcon],
      ['公网带宽', '根据业务流量选择带宽规格', '/docs/bandwidth', InternetIcon],
    ],
  ],
  [
    '管理与支持',
    [
      ['实例管理', '管理开关机、重启和重装操作', '/docs/instance', ControlPlatformIcon],
      ['订单与续费', '查询订单、支付及到期时间', '/docs/orders', BookIcon],
      ['技术支持', '查看常见问题或提交工单', '/help', ServiceIcon],
    ],
  ],
]);
const filtered = computed(() =>
  catalog.value
    .filter(([type]) => query.value.trim() || category.value === '全部产品' || category.value === type)
    .map(([title, items]) => [
      title,
      items.filter(([a, b]) => (title + a + b).toLowerCase().includes(query.value.trim().toLowerCase())),
    ])
    .filter(([, list]) => list.length),
);
const jump = (id) => document.getElementById(id)?.scrollIntoView({ behavior: 'smooth' });
function find(q) {
  query.value = q;
  category.value = '全部产品';
  jump('directory');
}
const facts = [
  ['处理器', 'cpu', ' 核'],
  ['内存', 'ram', ' GB'],
  ['存储', 'disk', ' GB'],
  ['带宽', 'band', ' Mbps'],
  ['示例月价', 'price', ' 元'],
];
</script>
<template>
  <main class="sub product-page">
    <section v-if="shown('hero')" class="subhero chip" :class="{ lift: !current }">
      <div class="wrap">
        <div v-if="current" class="crumbs">
          <RouterLink to="/products">产品中心</RouterLink> / {{ current.name }}
        </div>
        <h1>{{ current?.name || section('hero')?.title || section('hero')?.title_main || '云产品中心' }}</h1>
        <p>
          {{
            current?.desc ||
            section('hero')?.subtitle ||
            '从云服务器到网络与镜像，按业务需求选择合适的云资源。'
          }}
        </p>
        <template v-if="!current">
          <div class="finder">
            <TInput
              v-model="query"
              placeholder="搜索产品名称或使用场景"
              clearable
              @enter="find(query)"
            /><TButton aria-label="搜索产品" @click="find(query)"><SearchIcon /></TButton>
          </div>
          <div class="hotwords">
            热门搜索
            <button
              v-for="word in ['云服务器', '弹性计算', '游戏服务器', '带宽']"
              :key="word"
              @click="find(word)"
            >
              {{ word }}
            </button>
          </div>
        </template>
        <div class="actions" v-else>
          <TButton
            @click="emit('go', '/console/buy?plan=' + chosen.id + '&months=' + months + '&count=' + count)"
            >前往选购</TButton
          ><TButton theme="default" variant="outline" @click="emit('go', '/docs')">产品文档</TButton>
        </div>
      </div>
    </section>
    <div v-if="!current" class="wrap featured">
      <div class="promos">
        <RouterLink to="/tutorials/create"
          >上云入门指南<small>从选配到首次登录</small><i class="sprite" style="--col: 1"
        /></RouterLink>
        <button @click="jump('pick')">
          智能选型<small>按使用场景推荐配置</small><i class="sprite row2" style="--col: 0" />
        </button>
      </div>
      <div class="hotplans" v-if="shown('pricing')">
        <h3 class="marker">热门套餐 <small>示例月价，实际价格以选购页为准</small></h3>
        <div class="four">
          <RouterLink v-for="p in plans" :key="p.id" :to="'/products/' + p.id"
            ><b>{{ p.name }}</b
            ><small>{{ p.cpu }} 核 {{ p.ram }} GB · {{ p.band }} Mbps</small><strong>¥{{ p.price }}</strong> /
            月</RouterLink
          >
        </div>
        <div class="hotfoot">
          <RouterLink to="/announcements">服务公告</RouterLink
          ><RouterLink to="/docs/orders">订单与续费说明</RouterLink
          ><button @click="jump('compare')">对比全部配置</button>
        </div>
      </div>
    </div>
    <section class="wrap section-pad" v-if="!current" id="directory">
      <h2>产品与服务</h2>
      <div class="split">
        <aside>
          <h3>产品类目</h3>
          <button
            v-for="cat in ['全部产品', ...catalog.map((a) => a[0])]"
            :key="cat"
            :class="{ on: category === cat }"
            @click="
              category = cat;
              query = '';
            "
          >
            {{ cat }}
          </button>
        </aside>
        <div>
          <div v-if="query" class="result">
            搜索「{{ query }}」<button @click="query = ''">清除搜索</button>
          </div>
          <div class="cat" v-for="[title, items] in filtered" :key="title">
            <h3 class="marker">{{ title }}</h3>
            <div class="catalog">
              <RouterLink v-for="[name, desc, url, icon] in items" :key="url" :to="url"
                ><b><component :is="icon" />{{ name }}</b
                ><small>{{ desc }}</small></RouterLink
              >
            </div>
          </div>
          <p v-if="!filtered.length" class="empty-state">没有匹配的产品，请试试“云服务器”。</p>
        </div>
      </div>
    </section>
    <div v-else-if="!focus" class="wrap section-pad">
      <h2>产品特点</h2>
      <div class="catalog">
        <div v-for="(point, i) in current.points" :key="point">
          <b><CheckCircleFilledIcon />{{ point }}</b
          ><small>{{
            [
              [
                '根据应用依赖选择系统版本，减少环境配置工作。',
                '结合访问峰值，选择合适的公网带宽。',
                '通过控制台查看运行状态并管理电源。',
              ],
              [
                '根据实际负载选择处理器、内存及存储。',
                '业务高峰前检查可升级的实例规格。',
                '按业务覆盖区域规划实例部署位置。',
              ],
              [
                '适用于可拆分成大量并行任务的工作负载。',
                '根据模型参数量、精度和批量大小选择显存。',
                '使用 GPU 加速支持硬件渲染的软件。',
              ],
              [
                '按用户所在区域选择部署位置。',
                '先测试时延和丢包，再选择线路。',
                '根据同时在线人数评估峰值流量。',
              ],
            ][idx][i]
          }}</small>
        </div>
      </div>
    </div>
    <section id="pick" class="tinted section-pad" v-if="idx < 2 && shown('calculator')">
      <div class="wrap">
        <h2>{{ focus ? '套餐配置与估算' : section('calculator')?.title || '按场景选择配置' }}</h2>
        <p v-if="section('calculator')?.desc">{{ section('calculator').desc }}</p>
        <div class="choice">
          <button
            v-for="({ plan, label }, n) in choices"
            :key="n"
            :class="{ on: chosen === plan }"
            @click="choice = plan.id"
          >
            {{ label }}
          </button>
        </div>
        <div class="estimator">
          <div>
            <h3>{{ chosen.name }}云服务器</h3>
            <p>{{ chosen.desc }}</p>
            <div class="specs">
              <div v-for="[key, field, unit] in facts.slice(0, 4)" :key="key">
                {{ key }}<b>{{ chosen[field] }}{{ unit }}</b>
              </div>
            </div>
          </div>
          <div>
            <div class="selects">
              <label
                >时长<select v-model="months">
                  <option v-for="n in [1, 3, 6, 12]" :value="n" :key="n">{{ n }} 个月</option>
                </select></label
              ><label
                >数量<select v-model="count">
                  <option v-for="n in 10" :value="n" :key="n">{{ n }} 台</option>
                </select></label
              >
            </div>
            <div class="total">
              预估费用 <strong>¥{{ Number((chosen.price * months * count).toFixed(2)) }}</strong>
            </div>
            <small>按示例月价估算，实际费用以订单为准。</small
            ><TButton
              @click="emit('go', '/console/buy?plan=' + chosen.id + '&months=' + months + '&count=' + count)"
              >前往选购</TButton
            >
          </div>
        </div>
      </div>
    </section>
    <section class="wrap section-pad" id="compare" v-if="idx < 2 && shown('comparison')">
      <h2>{{ section('comparison')?.title || '套餐配置对比' }}</h2>
      <div class="table-scroll">
        <table>
          <thead>
            <tr>
              <th>配置项</th>
              <th v-for="p in plans" :key="p.id">
                <RouterLink :to="'/products/' + p.id">{{ p.name }}</RouterLink>
              </th>
            </tr>
          </thead>
          <tbody v-if="list(section('comparison')?.rows).length">
            <tr v-for="(r, i) in list(section('comparison').rows)" :key="i">
              <td>{{ r.feature }}</td>
              <td v-for="(p, n) in plans" :key="p.id" :class="{ highlight: p === chosen }">
                {{ r.values?.[n] || '—' }}
              </td>
            </tr>
          </tbody>
          <tbody v-else>
            <tr v-for="[key, field, unit] in facts" :key="key">
              <td>{{ key }}</td>
              <td v-for="p in plans" :key="p.id" :class="{ highlight: p === chosen }">
                {{ p[field] }}{{ unit }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
    <div class="band" v-if="shown('cta')">
      <div class="wrap">
        <h3>{{ section('cta')?.title || '需要选型建议？' }}</h3>
        <TButton @click="emit('go', siteLink(section('cta')?.contact_link) || '/console/tickets')">{{
          section('cta')?.contact_text || '联系技术支持'
        }}</TButton>
      </div>
    </div>
  </main>
</template>
