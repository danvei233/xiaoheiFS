<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, onMounted, onUnmounted, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { RefreshIcon, SearchIcon, ArrowLeftIcon, CheckCircleFilledIcon } from 'tdesign-icons-vue-next';
import { MessagePlugin } from 'tdesign-vue-next';
import { readmeImage } from './readmeImage';
import { forSession } from './pluginCache';
import OperationVerify from './OperationVerify.vue';
import PluginCapabilities from './PluginCapabilities.vue';
import { http } from '@/services/http';
import { useAdminAuthStore } from '@/stores/adminAuth';
import { categories, modes, size, formatDate, rating } from './market';
import type { Item, Plan, View, Job, Settings, Review } from './market';
const Installed = defineAsyncComponent(() => import('./Plugins.vue'));
const Reviews = defineAsyncComponent(() => import('./MarketReviews.vue'));
const theme = document.documentElement.getAttribute('theme-mode');
const dark = ref(theme === 'dark' || localStorage.getItem('console_theme_mode') === 'dark');
function applyTheme() {
  document.documentElement.setAttribute('theme-mode', dark.value ? 'dark' : 'light');
}
function toggleTheme() {
  dark.value = !dark.value;
  localStorage.setItem('console_theme_mode', dark.value ? 'dark' : 'light');
  applyTheme();
}
const route = useRoute(),
  router = useRouter(),
  auth = useAdminAuthStore();
const base = '/admin/api/v1/plugin-market/';
const primary = computed(() => auth.profile?.permissions?.includes('*'));
const cache = forSession(auth.token);
const verified = ref(false),
  verifyAttempt = ref(0);
const view = ref<View>(),
  settings = ref<Settings>(),
  loading = ref(false),
  err = ref(''),
  offline = ref(false);
let reviewRevision = 0;
const reviews = ref<Record<string, Review[]>>({});
const tab = computed(() => String(route.query.tab || 'market'));
const detail = computed(() => view.value?.Items.find((p) => p.ID === route.query.plugin));
const active = ref('intro'),
  version = ref(''),
  readme = ref('');
const selected = computed(() => detail.value?.Versions.find((v) => v.Version === version.value));
const asset = computed(() => selected.value?.Platforms[view.value!.Platform]);
const updates = computed(() => view.value?.Items.filter((p) => p.Update) || []);
const failures = computed(() => view.value?.Items.filter((p) => p.Warning) || []);
const jobs = ref<Job[]>([]);
const checking = ref(false);
const queued = (id?: string) => jobs.value.some(j => !j.Ended && j.Plugin === id);
const remaining = computed(() => jobs.value.filter(j => !j.Ended).length);
const notifyProgress = () => window.dispatchEvent(new Event('plugin-task-change'));
const running = computed(() => jobs.value.find((j) => !j.Ended));
const search = ref(String(route.query.q || '')),
  category = ref(String(route.query.category || '')),
  filter = ref(String(route.query.filter || '')),
  order = ref('relevance'),
  page = ref(Number(route.query.page) || 1);
const visible = computed(() => {
  const list = tab.value === 'updates' ? updates.value : view.value?.Items || [];
  const term = search.value.toLowerCase().trim();
  const score = (p: Item) => Number(p.Title.toLowerCase().includes(term)) * 2 + Number(p.ID.includes(term));
  return list
    .filter(
      (p) =>
        (!category.value || p.Category === category.value) &&
        (!filter.value ||
          (
            {
              installed: p.Current,
              available: !p.Current,
              compatible: p.Latest,
              official: p.Publisher === 'xiaohei',
              alert: p.Warning,
            } as Record<string, unknown>
          )[filter.value]) &&
        [p.Title, p.Summary, p.ID, p.Author, p.Category, categories[p.Category], ...(p.Keywords || [])]
          .join(' ')
          .toLowerCase()
          .includes(term),
    )
    .sort((a, b) =>
      order.value === 'recent'
        ? b.Versions.at(-1)!.Published.localeCompare(a.Versions.at(-1)!.Published)
        : order.value === 'rating'
          ? (parseFloat(rating(reviews.value[b.ID])) || 0) - (parseFloat(rating(reviews.value[a.ID])) || 0)
          : score(b) - score(a),
    );
});
watch([search, category, filter, order, tab], () => (page.value = 1));
const policy = ref(''),
  source = ref(''),
  plan = ref<Plan>(),
  dialog = ref(false),
  action = ref(''),
  code = ref(''),
  confirmText = ref(''),
  pending = ref(false),
  failure = ref('');
const payload = ref<Record<string, unknown>>({});
const modesOnce = [{ value: '', label: '沿用偏好' }, ...modes];
const options = (ids: string[]) =>
  Array.from(new Set(ids)).map((value) => ({
    value,
    label: value === 'cnb' ? '腾讯 CNB' : value === 'github' ? 'GitHub' : value,
  }));
const available = computed(() =>
  options(
    [...(asset.value?.Sources || []), ...(settings.value?.Mirrors || [])]
      .filter((s) => s.enabled)
      .map((s) => s.source_id),
  ),
);
const sources = computed(() =>
  options(['cnb', 'github', ...(settings.value?.Mirrors || []).filter((s) => s.enabled).map((s) => s.source_id)]),
);
const pref = computed(() => settings.value?.Preferences[detail.value?.ID || '']);
const disabled = computed(
  () =>
    !!(version.value.includes('-') && view.value?.Config.Channel !== 'beta') ||
    (['only', 'prefer'].includes(policy.value) && !available.value.some((o) => o.value === source.value)) ||
    !asset.value ||
    detail.value?.Withdrawn ||
    !!detail.value?.Revoked[version.value] ||
    pref.value?.Locked ||
    !detail.value?.Latest ||
    queued(detail.value?.ID),
);
const signature = (s: string) =>
  ({
    official: '官方已验证',
    local: '开发者已验证',
    unsigned: '未签名',
    untrusted: '未知密钥',
    invalid: '签名无效',
    modified: '内容被修改',
  })[s] || '未验证';
const reason = (e: any) => e.response?.data?.error || '请求未完成，请稍后重试';
const panels = [
  ['intro', '详细介绍'],
  ['access', '功能与权限'],
  ['versions', '版本管理'],
  ['reviews', '评价与讨论'],
];
const menu = computed(() => [
  ['market', '插件市场'],
  ['installed', '已安装'],
  ['updates', '可用更新 (' + updates.value.length + ')'],
  ['jobs', '任务记录'],
  ['sources', '源与信任'],
]);
function setTab(name: string) {
  router.push({ query: { tab: name } });
}
let scroll: Element | null = null,
  pos = 0,
  fromList = false;
function open(p: Item) {
  scroll = document.querySelector('.market')?.parentElement || null;
  while (scroll && scroll.scrollHeight <= scroll.clientHeight) scroll = scroll.parentElement;
  pos = scroll?.scrollTop || 0;
  fromList = true;
  router.push({
    query: {
      tab: tab.value,
      plugin: p.ID,
      q: search.value,
      category: category.value,
      filter: filter.value,
      page: page.value,
    },
  });
}
function reset() {
  if (!view.value) return;
  const cfg = structuredClone(JSON.parse(JSON.stringify(view.value.Config)));
  cfg.Mirrors ??= [];
  cfg.Preferences ??= {};
  if (detail.value) cfg.Preferences[detail.value.ID] ??= { Mode: '', Source: '' };
  settings.value = cfg;
}
watch([() => detail.value?.ID, tab], async () => {
  reset();
  active.value = 'intro';
  policy.value = '';
  source.value = '';
  version.value = detail.value?.Latest || detail.value?.Newest || detail.value?.Versions.at(-1)?.Version || '';
  await nextTick();
  if (scroll) scroll.scrollTop = detail.value ? 0 : pos;
});
watch(selected, async (v) => {
  readme.value = '';
  source.value = '';
  policy.value = '';
  const item = detail.value;
  if (!v || !item) return;
  const [{ marked }, { default: purify }] = await Promise.all([import('marked'), import('dompurify')]);
  const raw = await marked.parse(v.Readme || '暂无介绍');
  // Parse into an inert template so untrusted image URLs never reach the live page.
  const template = document.createElement('template');
  template.innerHTML = raw;
  template.content.querySelectorAll('img').forEach((img) => {
    const url = readmeImage(img.getAttribute('src')?.trim() || '', item.Repo, v.Commit, item.Category, item.plugin_id);
    if (!url) {
      img.replaceWith(document.createTextNode(img.alt || '图片来源不受支持'));
      return;
    }
    img.removeAttribute('srcset');
    img.src = url;
  });
  const doc = purify.sanitize(template.innerHTML, {
    ALLOWED_TAGS: [
      'h1',
      'h2',
      'h3',
      'h4',
      'p',
      'br',
      'em',
      'strong',
      'code',
      'pre',
      'ol',
      'ul',
      'li',
      'table',
      'thead',
      'tbody',
      'th',
      'tr',
      'td',
      'blockquote',
      'a',
      'hr',
      'del',
      'img',
    ],
    ALLOWED_ATTR: ['href', 'src', 'alt'],
    ALLOWED_URI_REGEXP: /^https:\/\//i,
    RETURN_DOM: true,
  });
  doc.querySelectorAll('img').forEach((img) => {
    const url = readmeImage(img.getAttribute('src') || '', item.Repo, v.Commit, item.Category, item.plugin_id);
    if (!url) {
      img.replaceWith(document.createTextNode(img.alt || '图片来源不受支持'));
      return;
    }
    img.loading = 'lazy';
    img.decoding = 'async';
    img.referrerPolicy = 'no-referrer';
    img.alt ||= '插件介绍图片';
    const existing = img.closest('a');
    if (existing?.hasAttribute('href')) return;
    const link = existing || document.createElement('a');
    if (!existing) {
      img.replaceWith(link);
      link.append(img);
    }
    link.href = url;
    link.title = '查看原图';
  });
  doc.querySelectorAll('a').forEach((a) => {
    a.rel = 'noreferrer noopener';
    a.target = '_blank';
  });
  if (v === selected.value) readme.value = doc.innerHTML;
});
let timer: number | undefined,
  stopped = false;
function schedule() {
  window.clearTimeout(timer);
  if (!stopped && (running.value || checking.value))
    timer = window.setTimeout(async () => {
      try {
        const {data} = await http.get(base + 'jobs');
        if (stopped) return;
        const pendingIDs = new Set(jobs.value.filter(j => !j.Ended).map(j => j.ID));
        const checked = checking.value && !data.checking;
        checking.value = !!data.checking;
        jobs.value = data.jobs || [];
        const done = jobs.value.filter(j => j.Ended && pendingIDs.has(j.ID));
        for (const j of done) {
          if (j.Error) MessagePlugin.error(j.Plugin + ' · ' + j.Error);
          else MessagePlugin.info(j.Plugin + ' · ' + j.Phase);
        }
        if (checked || done.length) {
          notifyProgress();
          cache.checked = 0;
          await refresh();
        }
      } catch {
        err.value = '读取任务进度失败，将自动重试';
      } finally {
        schedule();
      }
    }, 1300);
}
async function refresh(check = false) {
  if (loading.value || !primary.value) return;
  loading.value = true;
  err.value = '';
  try {
    if (check) {
      await http.post(base + 'check?async=1');
      checking.value = true;
      notifyProgress();
      schedule();
      return;
    }
    const { data } = await http.get<View>(base + 'status', { timeout: 30000 });
    cache.view = data;
    cache.checked = Date.now();
    cache.installed = undefined;
    view.value = data;
    jobs.value = data.Jobs || [];
    checking.value = !!data.Checking;
    offline.value = !!data.CheckFailed;
    reset();
    schedule();
    const revision = reviewRevision;
    http
      .get(base + 'reviews')
      .then(({ data }) => {
        if (revision !== reviewRevision) return;
        cache.reviews = data || {};
        reviews.value = cache.reviews;
      })
      .catch(() => {});
  } catch (e) {
    err.value = reason(e);
  } finally {
    loading.value = false;
  }
}
function setReviews(id: string, rows: Review[]) {
  reviewRevision++;
  cache.reviews = { ...cache.reviews, [id]: rows };
  reviews.value = cache.reviews;
}
function loadCached() {
  if (!primary.value) return;
  if (cache.view) {
    view.value = cache.view;
    reviews.value = cache.reviews;
    jobs.value = cache.view.Jobs || [];
    checking.value = !!cache.view.Checking;
    reset();
    schedule();
    if (Date.now() - cache.checked < 60000) return;
  }
  refresh();
}
watch(primary, (ok) => {
  if (ok) loadCached();
});
onMounted(() => {
  applyTheme();
  loadCached();
});
onUnmounted(() => {
  stopped = true;
  window.clearTimeout(timer);
  if (theme) document.documentElement.setAttribute('theme-mode', theme);
  else document.documentElement.removeAttribute('theme-mode');
});
function ask(type: string, values: Record<string, unknown> = {}) {
  verified.value = false;
  payload.value = values;
  action.value = type;
  code.value = '';
  confirmText.value = '';
  failure.value = '';
  dialog.value = true;
}
async function preview(p: Item, v: string, backup = '') {
  pending.value = true;
  try {
    const { data } = await http.post<Plan>(base + 'plan', {
      id: p.ID,
      version: v,
      backup,
      mode: backup ? '' : policy.value,
      source: source.value,
    });
    plan.value = data;
    ask('install', { token: data.Token });
  } catch (e) {
    MessagePlugin.error(reason(e));
  } finally {
    pending.value = false;
  }
}
async function submit() {
  pending.value = true;
  failure.value = '';
  try {
    const { data } = await http.post(base + 'action', {
      ...payload.value,
      action: action.value,
      code: code.value,
      confirmation: confirmText.value,
    });
    cache.checked = 0;
    cache.installed = undefined;
    dialog.value = false;
    if (action.value === 'install') {
      if (!jobs.value.some(j => j.ID === data.job.ID)) jobs.value.push(data.job);
      notifyProgress();
      schedule();
    } else {
      MessagePlugin.success('操作已受理');
      await refresh();
    }
  } catch (e) {
    verified.value = false;
    verifyAttempt.value++;
    failure.value = reason(e);
  } finally {
    pending.value = false;
    code.value = '';
  }
}
const locked = (p: Item) => view.value?.Config.Preferences?.[p.ID]?.Locked;
</script>
<template>
  <Installed v-if="!primary" />
  <section v-else class="market" :class="{ night: dark }">
    <div class="bar">
      <div class="line">
        <h1>插件中心</h1>
        <t-link theme="primary" @click="toggleTheme">{{ dark ? '浅色' : '深色' }}</t-link>
      </div>
      <div class="line">
        <span v-if="view" class="muted">{{ view.Platform }} · {{ formatDate(view.LastCheck) }}</span>
        <t-button theme="default" variant="outline" :loading="checking || loading" @click="refresh(true)"
          ><template #icon><RefreshIcon /></template>{{ checking ? '正在检查' : '检查更新' }}</t-button
        >
      </div>
    </div>
    <t-alert
      v-if="err || offline"
      theme="warning"
      :message="err || '暂未取得最新目录，当前显示可信缓存。请检查源与信任设置。'"
    />
    <t-alert
      v-if="view && view.Expires * 1000 <= Date.now()"
      theme="error"
      message="安全信息已过期，请联网刷新后再安装或启动插件。"
    />
    <t-alert
      v-if="failures.length"
      theme="error"
      :message="failures.map((p) => p.Title + ' · ' + p.Warning).join(' / ')"
    />
    <div v-if="running" class="box">
      <div class="bar">
        <strong>{{ running.Plugin }} · {{ running.Phase }} · {{ running.Source }}</strong
        ><t-link theme="primary" @click="setTab('jobs')">查看任务（{{ remaining }}）</t-link>
      </div>
      <t-progress :percentage="running.Size ? Math.floor((100 * running.Bytes) / running.Size) : 0" />
    </div>
    <nav v-if="!detail">
      <button v-for="[id, title] in menu" :key="id" :aria-pressed="tab === id" @click="setTab(id)">{{ title }}</button>
    </nav>
    <Installed v-if="tab === 'installed' && !detail" :catalog="view?.Items" @details="open" @disk-change="refresh()" />
    <template v-else-if="view && settings">
      <template v-if="detail && selected && pref">
        <t-link theme="primary" @click="fromList ? router.back() : setTab(tab)"><ArrowLeftIcon />返回列表</t-link>
        <div class="box hero">
          <img :src="'data:image/png;base64,' + detail.Icon" alt="" />
          <div class="grow">
            <h2>{{ detail.Title }}</h2>
            <div class="line">
              {{ detail.Author }} · {{ detail.Publisher === 'xiaohei' ? '官方' : '社区' }} ·
              {{ rating(reviews[detail.ID]) }}
            </div>
            <p>{{ detail.Summary }}</p>
          </div>
          <div class="line">
            <t-select
              v-model="version"
              style="width: 150px"
              :options="[...detail.Versions].reverse().map((v) => ({ label: 'v' + v.Version, value: v.Version }))"
            />
            <t-button :disabled="disabled" :loading="pending" @click="preview(detail, version)">{{
              detail.Current === version ? '重新安装' : detail.Current ? '切换版本' : '安装插件'
            }}</t-button>
          </div>
        </div>
        <div class="columns">
          <div class="box">
            <nav>
              <button v-for="[key, name] in panels" :key="key" :aria-pressed="active === key" @click="active = key">
                {{ name }}
              </button>
            </nav>
            <div v-if="active === 'intro'" class="markdown" v-html="readme"></div>
            <template v-if="active === 'access'">
              <h3>权限声明</h3>
              <p>{{ detail.Permissions.join('、') }}</p>
              <p class="muted">原生进程按主控系统账号权限运行，权限声明不提供沙箱隔离。</p>
              <h3>此版本的接口能力</h3>
              <PluginCapabilities :data="selected.Capabilities" />
            </template>
            <template v-if="active === 'versions'">
              <h3>版本与更新日志</h3>
              <div v-for="v in [...detail.Versions].reverse()" :key="v.Version" class="record">
                <div class="bar">
                  <b>v{{ v.Version }} · {{ v.Published }}</b
                  ><t-link theme="primary" @click="version = v.Version">选择版本</t-link>
                </div>
                {{ v.Notes }}
                <p v-if="detail.Revoked[v.Version]" class="danger">{{ detail.Revoked[v.Version] }}</p>
              </div>
              <h3>本地备份</h3>
              <p v-if="!detail.Backups?.length">暂无备份</p>
              <div v-for="b in detail.Backups" :key="b.ID" class="bar record">
                v{{ b.Version }} · {{ formatDate(b.Date) }}
                <t-button
                  theme="default"
                  :disabled="!!detail.Revoked[b.Version] || pref.Locked"
                  @click="preview(detail, b.Version, b.ID)"
                  >回滚</t-button
                >
              </div>
              <h3>更新偏好</h3>
              <div class="line">
                <t-checkbox v-model="pref.Locked">锁定当前版本</t-checkbox
                ><t-checkbox :checked="pref.Skip === version" @change="(x) => (pref!.Skip = x ? version : '')"
                  >跳过 v{{ version }}</t-checkbox
                >
              </div>
              <div class="line">
                <t-select v-model="pref.Mode" :options="modesOnce" /><t-select
                  v-if="['prefer', 'only'].includes(pref.Mode)"
                  v-model="pref.Source"
                  :options="available"
                  placeholder="下载源"
                />
              </div>
              <t-button @click="ask('settings', { settings })">保存插件偏好</t-button>
            </template>
            <Reviews
              @published="setReviews"
              :key="detail.ID"
              v-if="active === 'reviews'"
              :rows="reviews[detail.ID] || []"
              :item="detail"
              :version="version"
            />
          </div>
          <aside class="box">
            <h3>安装信息</h3>
            <p v-if="disabled" class="danger">
              {{
                detail.Revoked[version] ||
                (pref.Locked ? '此插件已锁定' : queued(detail.ID) ? '该插件正在处理' : '无兼容安装包或已下架')
              }}
            </p>
            <dl>
              <dt>当前版本</dt>
              <dd>{{ detail.Current || '未安装' }} {{ detail.Current ? signature(detail.Signature) : '' }}</dd>
              <dt>兼容版本</dt>
              <dd>{{ detail.Latest || '无' }} · 最新 {{ detail.Newest || '无' }}</dd>
              <dt>主程序</dt>
              <dd>{{ detail.Host }} · 协议 v{{ detail.Protocol }}</dd>
              <dt>平台</dt>
              <dd>{{ view.Platform }}</dd>
              <dt>安装包</dt>
              <dd>{{ asset ? size(asset.Size) : '无' }}</dd>
              <dt>可用源</dt>
              <dd>{{ available.map((s) => s.label).join('、') || '无' }}</dd>
              <dt>许可证</dt>
              <dd>{{ detail.License }} · 免费</dd>
              <dt>插件 ID</dt>
              <dd>{{ detail.ID }}</dd>
              <dt>发布日期</dt>
              <dd>{{ selected.Published }}</dd>
              <dt>签名密钥</dt>
              <dd>{{ asset?.key_id }}</dd>
            </dl>
            <h3>本次下载</h3>
            <t-select v-model="policy" :options="modesOnce" />
            <t-select
              v-if="['only', 'prefer'].includes(policy)"
              v-model="source"
              :options="available"
              placeholder="选择下载源"
            />
            <p class="muted">{{ detail.external_cost }}</p>
            <details>
              <summary>SHA256</summary>
              <code>{{ asset?.SHA256 }}</code>
            </details>
            <div class="line">
              <a :href="detail.Repo + '/tree/' + selected.Commit" rel="noreferrer" target="_blank">查看源码</a
              ><a :href="detail.Repo + '/issues'" rel="noreferrer" target="_blank">反馈问题</a>
            </div>
          </aside>
        </div>
      </template>
      <div v-else-if="tab === 'sources'" class="columns">
        <div class="box">
          <h2>源与信任</h2>
          <div class="form">
            <label>市场索引</label
            ><t-select
              v-model="settings.Index"
              :options="[{ label: '自动选择', value: 'auto' }, ...options(['cnb', 'github'])]"
            />
            <label>插件渠道</label
            ><t-radio-group v-model="settings.Channel" variant="default-filled"
              ><t-radio-button value="release">正式版</t-radio-button
              ><t-radio-button value="beta">含 Beta</t-radio-button></t-radio-group
            >
            <label>下载策略</label><t-select v-model="settings.Mode" :options="modes" />
            <template v-if="settings.Mode !== 'auto'"
              ><label>下载源</label><t-select v-model="settings.Source" :options="sources"
            /></template>
            <label>保留备份数</label><t-input-number v-model="settings.Keep" :min="1" :max="10" />
          </div>
          <h3>自定义 HTTPS 镜像</h3>
          <div v-for="(s, i) in settings.Mirrors" :key="i" class="line">
            <t-input v-model="s.source_id" placeholder="标识，如 mirror_1" /><t-input
              v-model="s.url"
              placeholder="https://镜像域名/目录"
            /><t-input-number v-model="s.priority" :min="0" placeholder="优先级" />
            <t-switch v-model="s.enabled" /><t-link theme="danger" @click="settings.Mirrors.splice(i, 1)">移除</t-link>
          </div>
          <t-button
            theme="default"
            variant="outline"
            @click="settings.Mirrors.push({ source_id: '', url: '', priority: 20, enabled: true })"
            >添加镜像</t-button
          >
          <h3>本地插件</h3>
          <t-checkbox v-model="settings.AllowLocal">允许逐个授权未签名插件</t-checkbox>
          <p class="muted">先保存开关，再按文件摘要单独授权。关闭后清除全部本地授权。</p>
          <div v-for="l in view.Local" :key="l.ID" class="record">
            {{ l.ID }} · v{{ l.Version }} <code>{{ l.Hash }}</code>
            <t-button
              theme="default"
              :disabled="!view.Config.AllowLocal || l.Status === 'approved'"
              @click="ask('trust', { id: l.ID, hash: l.Hash })"
              >{{ l.Status === 'approved' ? '已授权' : '核对风险' }}</t-button
            >
          </div>
          <t-button @click="ask('settings', { settings })">保存设置</t-button>
        </div>
        <aside class="box">
          <h3>同步状态</h3>
          <p>每 6 小时检查版本，每 15 分钟核对撤销信息。仅提醒，手动安装。</p>
          <p>当前主控 {{ view.Host }}</p>
          <p>目录序号 {{ view.Sequence }}</p>
          <p>撤销序号 {{ view.Security }}</p>
          <p>有效期至 {{ formatDate(view.Expires) }}</p>
          <div v-for="n in view.Network" :key="n.Source" class="record">
            <b>{{ n.Source }} · {{ n.Latency }} ms</b>
            <p :class="{ danger: n.Error }">{{ n.Error || '连接正常' }}</p>
          </div>
        </aside>
      </div>
      <div v-else-if="tab === 'jobs'" class="box">
        <t-empty v-if="!jobs.length" description="暂无安装任务" />
        <div v-for="j in jobs" :key="j.ID" class="record">
          <div class="bar">
            <b>{{ j.Plugin }} · v{{ j.Version }}</b
            >{{ j.Phase }} · {{ j.Source || '本机' }} · {{ formatDate(j.Started) }}
            <t-button
              v-if="!j.Ended"
              theme="default"
              :disabled="j.Phase === '切换'"
              @click="ask('cancel', { token: j.ID })"
              >取消任务</t-button
            >
            <t-link
              v-if="j.Error && view.Items.some(p => p.ID === j.Plugin)"
              theme="primary"
              @click="preview(view.Items.find((p) => p.ID === j.Plugin)!, j.Version)"
              >重新预览</t-link
            >
          </div>
          <p v-if="j.Error" class="danger">{{ j.Error }}</p>
          <p v-for="reason in j.Failures" :key="reason">{{ reason }}</p>
        </div>
      </div>
      <template v-else>
        <div class="box tools">
          <div class="bar">
            <div class="line">
              <button
                v-for="(name, key) in { '': '全部', ...categories }"
                :key="key"
                :aria-pressed="category === key"
                @click="category = String(key)"
              >
                {{ name }}
              </button>
            </div>
            <t-input v-model="search" clearable placeholder="搜索名称、作者、功能或 ID"
              ><template #prefix-icon><SearchIcon /></template
            ></t-input>
          </div>
          <div class="line">
            <t-select
              v-model="filter"
              :options="[
                { value: '', label: '全部插件' },
                { value: 'installed', label: '已安装' },
                { value: 'available', label: '未安装' },
                { value: 'compatible', label: '兼容主控' },
                { value: 'official', label: '仅官方' },
                { value: 'alert', label: '需要处理' },
              ]"
            />
            <t-select
              v-model="order"
              :options="[
                { value: 'relevance', label: '综合排序' },
                { value: 'rating', label: '按评分' },
                { value: 'recent', label: '最近发布' },
              ]"
            /><span class="muted">共 {{ visible.length }} 个</span>
          </div>
        </div>
        <div class="cards">
          <article v-for="p in visible.slice((page - 1) * 12, page * 12)" :key="p.ID" class="box">
            <div class="line">
              <img :src="'data:image/png;base64,' + p.Icon" alt="" />
              <div class="grow">
                <button class="title" @click="open(p)">{{ p.Title }}</button>
                <div class="line muted">
                  {{ p.Author }}
                  <span v-if="p.Publisher === 'xiaohei'" class="verified"><CheckCircleFilledIcon /> 官方</span> ·
                  {{ categories[p.Category] || p.Category }}
                </div>
              </div>
            </div>
            <p class="desc">{{ p.Summary }}</p>
            <div class="badges">
              <span>开源免费</span><span>v{{ p.Latest || p.Newest }}</span
              ><span>{{ rating(reviews[p.ID]) }}</span>
            </div>
            <div class="bar">
              <t-link theme="primary" @click="open(p)">查看详情</t-link>
              <t-button
                :theme="p.Current && !p.Update ? 'default' : 'primary'"
                :disabled="queued(p.ID) || !p.Latest || p.Withdrawn || locked(p)"
                @click="p.Current && !p.Update && p.Current !== p.Latest ? open(p) : preview(p, p.Latest)"
              >
                {{
                  locked(p)
                    ? '已锁定'
                    : !p.Latest
                      ? '暂无兼容版'
                      : p.Update
                        ? '更新'
                        : p.Current
                          ? p.Warning
                            ? '修复'
                            : p.Current === p.Latest
                              ? '重装'
                              : '选择版本'
                          : '安装'
                }}</t-button
              >
            </div>
          </article>
        </div>
        <t-empty
          v-if="!visible.length"
          class="box"
          :description="tab === 'updates' ? '没有符合条件的更新' : '没有找到匹配的插件'"
        />
        <t-pagination
          v-if="visible.length > 12"
          v-model:current="page"
          :total="visible.length"
          :page-size="12"
          :show-page-size="false"
        />
      </template>
    </template>
    <t-loading v-else-if="loading" text="读取插件目录" />
    <t-dialog
      v-model:visible="dialog"
      width="min(520px, 94vw)"
      :header="
        ({ install: '确认安装计划', trust: '授权本地插件', settings: '确认修改设置', cancel: '取消任务' } as any)[
          action
        ]
      "
      :confirm-btn="{ loading: pending, disabled: !verified && !/^\d{6}$/.test(code) }"
      @confirm="submit"
    >
      <template v-if="action === 'install' && plan">
        <h3>{{ plan.Action }} {{ plan.ID }} · {{ plan.Current || '未安装' }} → {{ plan.Version }}</h3>
        <p>
          {{ plan.Platform }} · {{ size(plan.Size) }} ·
          {{ plan.Sources?.map((s) => s.source_id).join(' → ') || '本地' }}
        </p>
        <p>涉及 {{ plan.Instances }} 个实例，{{ plan.Active }} 个已启用。切换期间将短暂停止服务，新安装默认停用。</p>
        <p>作者密钥 {{ plan.Signature }} · 计划有效至 {{ formatDate(plan.Until) }}</p>
        <code style="overflow-wrap: anywhere">{{ plan.Digest }}</code>
      </template>
      <template v-if="action === 'trust'"
        ><p>{{ payload.id }} 将以主控权限运行。请完整输入下方文字</p>
        <p>我接受运行此未签名插件的风险</p>
        <t-input v-model="confirmText"
      /></template>
      <OperationVerify v-if="dialog" :key="verifyAttempt" v-model="code" v-model:verified="verified" />
      <p v-if="failure" style="color: var(--td-error-color)">{{ failure }}</p>
    </t-dialog>
  </section>
</template>
<style scoped>
:global(.cloud-shell.ops:has(.ops-main > .market.night)) {
  background: #16191e;
}
.market.night {
  background: #16191e;
  --td-brand-color: #70acff;
  --td-brand-color-light: #193559;
  --td-bg-color-container: #22252b;
  --td-bg-color-secondarycontainer: #33383f;
  --td-text-color-primary: #f1f4f8;
  --td-text-color-secondary: #b4bfcd;
  --td-component-stroke: #363d45;
}
.market.night .box {
  background: #22252b;
  color: #f1f4f8;
}
.market.night :deep(.t-link--theme-primary) {
  color: #70acff;
}

.market {
  color: var(--td-text-color-primary);
  display: grid;
  gap: 16px;
  grid-template-columns: minmax(0, 1fr);
  font-size: 14px;
}
.box,
nav {
  background: var(--td-bg-color-container);
  min-width: 0;
}
.box {
  padding: 22px;
  overflow-wrap: anywhere;
}
h1,
h2,
h3 {
  font-weight: 600;
  line-height: 1.5;
  margin: 0;
}
h1 {
  font-size: 22px;
}
h2 {
  font-size: 19px;
}
h3 {
  font-size: 16px;
  margin: 20px 0 12px;
}
h3:first-child {
  margin-top: 0;
}
.bar,
.line,
.hero,
.badges,
.verified {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  min-width: 0;
}
.bar {
  justify-content: space-between;
}
.grow {
  flex: 1;
  min-width: 120px;
}
.hero {
  gap: 18px;
}
.line {
  gap: 8px;
}
nav {
  display: flex;
  gap: 26px;
  padding: 0 20px;
  overflow: auto;
  border-bottom: 1px solid var(--td-component-stroke);
}
button:not(.t-button) {
  appearance: none;
  background: none;
  border: 0;
  padding: 0;
  font: inherit;
  color: inherit;
  cursor: pointer;
}
nav button:not(.t-button) {
  padding: 14px 0;
  white-space: nowrap;
  border-bottom: 3px solid transparent;
}
nav button[aria-pressed='true']:not(.t-button) {
  color: var(--td-brand-color);
  border-bottom-color: currentColor;
  font-weight: 600;
}
.tools button:not(.t-button) {
  padding: 6px 12px;
}
.tools button[aria-pressed='true']:not(.t-button) {
  background: var(--td-brand-color-light);
  color: var(--td-brand-color);
}
.tools > .line,
.box > .line + .line,
aside .line {
  margin-top: 14px;
}
.tools :deep(.t-input__wrap) {
  width: min(100%, 320px);
}
.line :deep(.t-select__wrap) {
  max-width: 180px;
}
.line :deep(.t-input__wrap) {
  width: min(220px, 100%);
}
.cards {
  display: grid;
  gap: 16px;
  grid-template-columns: repeat(auto-fill, minmax(min(354px, 100%), 1fr));
}
article {
  display: flex;
  flex-direction: column;
  border: 1px solid var(--td-component-stroke);
}
article:hover {
  border-color: var(--td-brand-color-focus);
  box-shadow: var(--td-shadow-1);
}
img {
  width: 52px;
  height: 52px;
  object-fit: contain;
  margin-right: 6px;
}
.hero img {
  width: 76px;
  height: 76px;
}
button.title:not(.t-button) {
  font-weight: 600;
  font-size: 17px;
  text-align: left;
  margin-bottom: 5px;
}
button.title:hover,
.verified,
a {
  color: var(--td-brand-color);
}
.verified {
  gap: 3px;
}
.danger {
  color: var(--td-error-color);
}
.muted,
.badges,
dt {
  font-size: 13px;
  color: var(--td-text-color-secondary);
}
p {
  margin: 12px 0;
  line-height: 1.75;
  color: var(--td-text-color-secondary);
}
.desc {
  flex: 1;
  margin: 16px 0;
}
.badges {
  gap: 6px;
  margin-bottom: 18px;
}
.badges span {
  background: var(--td-bg-color-secondarycontainer);
  padding: 2px 7px;
}
.columns {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 330px;
  gap: 16px;
  align-items: start;
}
.box nav {
  padding: 0;
  margin: -10px 0 18px;
}
dl,
.form {
  display: grid;
  grid-template-columns: 80px minmax(0, 1fr);
  gap: 12px 10px;
  align-items: center;
}
.form {
  max-width: 480px;
  margin: 22px 0;
}
dd {
  margin: 0;
}
.record {
  border-top: 1px solid var(--td-component-stroke);
  padding: 16px 0;
}
.markdown {
  line-height: 1.85;
  overflow: auto;
}
.markdown :deep(img) {
  display: block;
  width: auto;
  height: auto;
  max-width: min(100%, 640px);
  max-height: min(40vh, 320px);
  margin: 10px 0;
  object-fit: contain;
  cursor: zoom-in;
}
.markdown :deep(h1) {
  font-size: 20px;
}
.markdown :deep(h2) {
  font-size: 17px;
  margin: 24px 0 8px;
}
.markdown :deep(table) {
  border-collapse: collapse;
  width: 100%;
}
.markdown :deep(td),
.markdown :deep(th) {
  padding: 8px 12px;
  border: 1px solid var(--td-component-stroke);
  text-align: left;
}
pre,
.markdown :deep(pre) {
  background: var(--td-bg-color-secondarycontainer);
  padding: 16px;
  overflow: auto;
  max-width: 100%;
}
code {
  overflow-wrap: anywhere;
  display: block;
  margin: 8px 0;
}
@media (max-width: 960px) {
  .columns {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (max-width: 620px) {
  .market > .bar:first-child {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 4px;
  }
  .market > .bar:first-child .muted {
    display: none;
  }
  .market h1 {
    font-size: 19px;
    white-space: nowrap;
  }
  .market > .bar:first-child .line {
    gap: 6px;
  }
  .market > .bar:first-child :deep(.t-button) {
    padding: 0 9px;
  }
  .box {
    min-width: 0;
    overflow-wrap: anywhere;
    padding: 14px;
  }
  .market,
  .cards {
    gap: 10px;
  }
  nav {
    justify-content: space-between;
    padding: 0 9px;
    gap: 10px;
    font-size: 13px;
  }
  .tools button:not(.t-button) {
    padding: 5px;
  }
  .tools .line {
    gap: 5px;
  }
  .tools :deep(.t-input__wrap) {
    width: 100%;
  }
  .hero img {
    width: 54px;
    height: 54px;
  }
  .tools .line :deep(.t-select__wrap) {
    width: 128px;
  }
  .box nav {
    margin-top: -6px;
  }
  .market :deep(.t-pagination) {
    flex-wrap: wrap;
  }
}
</style>
