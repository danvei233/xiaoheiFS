<script setup lang="ts">
import { computed, ref, watch, onMounted, onBeforeUnmount } from 'vue';
import type { Item, Review } from './market';
import { findThread, publish } from './githubDiscussion';
import { displayedStars, rating } from './market';
import { http } from '@/services/http';
import { defaultImageRepo, imageRepository, checkRepository, imageUrl, uploadImage } from './reviewImages';
import { useAdminAuthStore } from '@/stores/adminAuth';
import { credentialOwner, unlockCredential, forgetCredential, saveCredential } from './reviewVault';
import ReviewAuthor from './ReviewAuthor.vue';
import ReviewBody from './ReviewBody.vue';
import { attachmentUrl } from './reviewMedia';
import { ImageIcon, RefreshIcon } from 'tdesign-icons-vue-next';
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
const emit = defineEmits<{ published: [string, Review[]] }>();
const admin = useAdminAuthStore();
const identity = String(admin.profile?.id || '');
const saved = ref(''),
  remember = ref(true),
  picker = ref<HTMLInputElement>(),
  preview = ref(false);
const loading = ref(false),
  syncNote = ref(''),
  storing = ref(false);
type ReviewImage =
  | { preview: string; url: string; file?: undefined }
  | { preview: string; file: File; path: string; repo?: string; url?: string };
const files = ref<ReviewImage[]>([]);
const showImages = ref(false);
const hasUploads = computed(() => files.value.some(f => f.file));
const imageRepo = ref(defaultImageRepo);
const imageToken = ref('');
const repoPreference = 'xhfs-review-repo-' + identity;
try {
  if (identity) imageRepo.value = localStorage.getItem(repoPreference) || defaultImageRepo;
} catch { /* Browser storage is optional. */ }
let stopped = false,
  timer: number | undefined,
  revision = 0;
const pending = new Map<string, { row: Review; until: number }>();
function keep(row: Review) {
  pending.set(row.url, { row, until: Date.now() + 180000 });
}
async function reload() {
  if (loading.value || busy.value || stopped || document.hidden) return;
  const seq = revision;
  loading.value = true;
  try {
    const { data } = await http.post('/admin/api/v1/plugin-market/reviews/refresh', {}, { timeout: 16000 });
    if (stopped || revision !== seq) return;
    if (!data.fresh) {
      syncNote.value = '同步失败，正在显示缓存';
      return;
    }
    const rows: Review[] = data.reviews?.[props.item.ID] || [];
    for (const [url, entry] of pending) {
      const i = rows.findIndex((r) => r.url === url);
      if (
        Date.now() > entry.until ||
        (i >= 0 &&
          Date.parse(rows[i].time) >= Date.parse(entry.row.time) &&
          rows[i].replies.length >= entry.row.replies.length)
      ) {
        pending.delete(url);
      } else if (i >= 0) rows[i] = entry.row;
      else rows.unshift(entry.row);
    }
    emit('published', props.item.ID, rows);
    syncNote.value = '已同步 · ' + new Date().toLocaleTimeString('zh-CN', { hour12: false });
  } catch {
    syncNote.value = '同步失败，正在显示缓存';
  } finally {
    loading.value = false;
  }
}
onMounted(async () => {
  reload();
  timer = window.setInterval(reload, 60000);
  document.addEventListener('visibilitychange', reload);
  if (secure && identity)
    try {
      saved.value = (await credentialOwner(identity)) || '';
    } catch {
      remember.value = false;
    }
});
onBeforeUnmount(() => {
  stopped = true;
  clearInterval(timer);
  document.removeEventListener('visibilitychange', reload);
  token.value = '';
  imageToken.value = '';
  files.value.forEach((f) => { if (f.file) URL.revokeObjectURL(f.preview); });
});
async function forget() {
  try {
    await forgetCredential(identity);
    saved.value = '';
    imageToken.value = '';
    token.value = '';
    note.value = '已清除此浏览器保存的令牌';
  } catch {
    note.value = '清除失败，请检查浏览器存储设置';
  }
}
async function store(key: string, account: string) {
  if (!remember.value || !identity || saved.value) return '';
  try {
    await saveCredential(identity, key, account);
    saved.value = account;
    return '';
  } catch {
    return ' 当前浏览器无法保存令牌。';
  }
}
async function save() {
  if (!token.value.trim() || storing.value) return;
  storing.value = true;
  try {
    const key = token.value.trim();
    const thread = await findThread(key, props.item.Discussion, '', false);
    if (stopped) return;
    const error = await store(key, thread.viewer);
    if (!error) {
      token.value = '';
      note.value = '已验证并保存 ' + thread.viewer + ' 的令牌';
    } else note.value = error;
  } catch {
    note.value = '无法验证令牌，请检查 GitHub 账号及讨论权限';
  } finally {
    storing.value = false;
  }
}
function addFiles(list: FileList | null) {
  if (!list || busy.value) return;
  for (const file of Array.from(list)) {
    if (files.value.length >= 4) {
      note.value = '每条最多 4 张图片';
      break;
    }
    if (!/^image\/(png|jpeg|webp|gif)$/.test(file.type) || file.size > 5 * 1024 * 1024 || !file.size) {
      note.value = '请选择 5 MB 以内的 PNG、JPEG、WebP 或 GIF 图片';
      continue;
    }
    showImages.value = true;
    const path = 'reviews/' + crypto.randomUUID() + '.' + file.type.slice(6);
    files.value.push({ file, path, preview: URL.createObjectURL(file) });
  }
  if (picker.value) picker.value.value = '';
}
function removeFile(index: number) {
  const [file] = files.value.splice(index, 1);
  if (file.file) URL.revokeObjectURL(file.preview);
  if (!hasUploads.value) imageToken.value = '';
}
function paste(event: ClipboardEvent) {
  if (busy.value) return;
  const url = attachmentUrl(event.clipboardData?.getData('text/plain') || '');
  if (url) {
    event.preventDefault();
    if (files.value.length >= 4) note.value = '每条最多 4 张图片';
    else if (files.value.some(f => f.url === url)) note.value = '这张图片已经添加';
    else {
      files.value.push({ preview: url, url });
      note.value = '';
    }
    return;
  }
  const list = event.clipboardData?.files;
  if (list?.length) {
    event.preventDefault();
    addFiles(list);
  }
}
const ready = computed(
  () =>
    !!(saved.value || token.value.trim()) &&
    !!(body.value.trim() || files.value.length) &&
    (kind.value !== 'rating' || !!my.value) &&
    !storing.value &&
    !busy.value,
);

function respond(row?: Review) {
  reply.value = row;
  if (row) kind.value = 'comment';
  editor.value?.scrollIntoView({ block: 'center' });
}

const versions = computed(() => Array.from(new Set(props.rows.map((r) => r.version).filter(Boolean))));
const matching = computed(() => props.rows.filter((r) => !version.value || version.value === r.version));
const results = computed(() =>
  matching.value
    .filter((r) => {
      const score = displayedStars(r);
      return star.value === -1 || score === star.value || (star.value === -2 && score >= 1 && score <= 2);
    })
    .sort(
      (a, b) =>
        (order.value === 'high' ? displayedStars(b) - displayedStars(a) : order.value === 'low' ? displayedStars(a) - displayedStars(b) : 0) ||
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
  if (!ready.value || !discussion.value) return;
  const rating = kind.value === 'rating' && !reply.value;
  revision++;
  note.value = '';
  busy.value = true;
  let text = body.value.trim();
  const target = reply.value,
    targetVersion = props.version;
  try {
    const key = saved.value ? await unlockCredential(identity) : token.value.trim();
    if (!key) throw Error('请重新填写 GitHub 令牌');
    if (!rating && text.startsWith('/rate')) throw Error('如需评分，请切换为评价模式');
    const thread = await findThread(key, props.item.Discussion, reply.value?.url || '', rating);
    if (stopped) return;
    if (saved.value && thread.viewer !== saved.value) throw Error('账号发生变化，请忘记令牌后重新验证');
    const repo = hasUploads.value ? imageRepository(thread.viewer, imageRepo.value) : '';
    const prefix = rating ? '/rate ' + my.value + '\nversion: ' + targetVersion + '\n' : '';
    const compose = () => (text + files.value.map(f =>
      '\n\n![图片](' + (!f.file || (f.repo === repo && f.url) ? f.url : imageUrl(repo, f.path, '0'.repeat(40))) + ')',
    ).join('')).trim();
    if ((prefix + compose()).length > (target ? 1200 : 3500))
      throw Error('图片链接和正文过长，请减少图片或缩短正文');
    const action = reply.value ? '回复' : rating && thread.parent ? '更新已有评分' : '发布';
    if (
      !window.confirm(
        '以 GitHub 用户 ' +
          thread.viewer +
          ' 公开' +
          action +
          '到「' +
          props.item.Title +
          '」？' +
          (repo ? '图片将公开保存到 GitHub 仓库 ' + repo + '/reviews，删除评论不会删除图片。' : '') +
          '请确保没有包含任何敏感信息。',
      )
    )
      return;
    const warning = await store(key, thread.viewer);
    if (saved.value) token.value = '';
    if (repo && files.value.some(f => f.file && (!f.url || f.repo !== repo))) {
      const uploadKey = imageToken.value.trim() || key;
      await checkRepository(uploadKey, repo);
      for (const f of files.value) {
        if (stopped) return;
        if (!f.file || (f.url && f.repo === repo)) continue;
        f.url = await uploadImage(uploadKey, repo, f.path, f.file);
        f.repo = repo;
      }
      try {
        if (identity) localStorage.setItem(repoPreference, imageRepo.value.trim());
      } catch { /* Publish even when storage is unavailable. */ }
    }
    if (stopped) return;
    text = compose();
    const message = prefix + text;
    const result = await publish(key, thread, message, !!reply.value);
    const user = result.author.login;
    const rows = props.rows.slice();
    if (reply.value) {
      const i = rows.findIndex((r) => r.url === reply.value?.url);
      if (i >= 0) {
        rows[i] = { ...rows[i], replies: [...rows[i].replies, { user, body: text }] };
        keep(rows[i]);
      }
    } else {
      const i = rows.findIndex((r) => r.url === result.url);
      const replies = i >= 0 ? rows.splice(i, 1)[0].replies : [];
      rows.unshift({
        user,
        body: text,
        time: result.updatedAt,
        url: result.url,
        stars: rating && !thread.owner ? my.value : 0,
        owner_stars: rating && thread.owner ? my.value : 0,
        version: rating ? targetVersion : '',
        replies,
      });
      keep(rows[0]);
    }
    emit('published', props.item.ID, rows);
    token.value = '';
    while (files.value.length) removeFile(0);
    preview.value = false;
    showImages.value = false;
    body.value = '';
    reply.value = undefined;
    my.value = 0;
    star.value = -1;
    version.value = '';
    order.value = 'new';
    page.value = 1;
    note.value = '已公开发布。其他站点将在同步后看到内容。' + warning;
  } catch (e) {
    note.value = e instanceof TypeError ? '网络异常，请先打开原帖核对发布结果，避免重复提交。' : (e as Error).message;
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <div class="reviews">
    <div class="line">
      <h3>{{ rating(rows) }} · {{ rows.length }} 条评价与讨论</h3>
      <t-button size="small" variant="outline" @click="reload" :disabled="busy" :loading="loading"
        ><template #icon><RefreshIcon /></template>刷新评论</t-button
      >
      <small role="status">{{ syncNote }}</small>
    </div>
    <div class="distribution">
      <button v-for="n in [5, 4, 3, 2, 1]" :key="n" :aria-pressed="star === n" @click="star = n">
        {{ n }} 星
        <progress
          :value="matching.filter((r) => displayedStars(r) === n).length"
          :max="matching.filter(displayedStars).length || 1"
        />{{ matching.filter((r) => displayedStars(r) === n).length }} 人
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
      <ReviewAuthor :user="r.user">
        <span v-if="r.owner_stars" class="owner">维护者 · 不计入均分</span>
        <div class="score">
          <span v-if="displayedStars(r)">{{ displayedStars(r) }} 星</span>
          <span v-if="r.version">v{{ r.version }}</span>
          <time>{{ new Date(r.time).toLocaleString('zh-CN', { hour12: false }) }}</time>
        </div>
      </ReviewAuthor>
      <ReviewBody :body="r.body" />
      <div class="line">
        <span v-if="r.upvotes">赞同 {{ r.upvotes }}</span>
        <t-link v-if="discussion && secure" theme="primary" :disabled="busy" @click="respond(r)">回复</t-link>
        <a
          v-if="discussion && r.url.startsWith(discussion + '#discussioncomment-')"
          :href="r.url"
          rel="noreferrer"
          target="_blank"
          >GitHub 原帖 ↗</a
        >
      </div>
      <blockquote v-for="(entry, i) in r.replies" :key="i">
        <ReviewAuthor :user="entry.user" compact />
        <ReviewBody :body="entry.body" />
      </blockquote>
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
        <div class="composer" @paste="paste">
          <div class="toolbar">
            <button :aria-pressed="!preview" @click="preview = false">撰写</button>
            <button :aria-pressed="preview" @click="preview = true">预览</button>
            <input
              type="file"
              ref="picker"
              accept="image/png,image/jpeg,image/gif,image/webp"
              multiple
              hidden
              @change="addFiles(($event.target as HTMLInputElement).files)"
            />
            <t-button
              variant="text"
              size="small"
              theme="primary"
              :disabled="busy || files.length >= 4"
              :aria-expanded="showImages" @click="showImages = !showImages"
              ><template #icon><ImageIcon /></template>添加图片</t-button
            >
          </div>
          <div v-if="showImages" class="attachment-help">
            <a :href="discussion" target="_blank" rel="noreferrer">在 GitHub 原帖添加附件 ↗</a>
            <small>在原帖点 Add files，选图后复制生成的整段代码，回到这里粘贴到正文。无需先发布。</small>
            <t-link theme="primary" :disabled="busy || files.length >= 4" @click="picker?.click()">
              从设备选图，直传个人 GitHub 仓库
            </t-link>
          </div>
          <div v-if="preview" class="preview">
            <ReviewBody v-if="body" :body="body" />
            <span v-else-if="!files.length">还没有内容</span>
          </div>
          <t-textarea
            v-else
            v-model="body"
            :disabled="busy"
            :maxlength="reply ? 1200 : 1500"
            placeholder="写下使用体验，也可粘贴 GitHub 附件链接或图片代码。请勿包含密钥或客户信息。"
          />
          <div v-if="files.length" class="pictures" :class="{ preview }">
            <div v-for="(f, i) in files" :key="f.preview">
              <img :src="f.preview" alt="待发布的图片" referrerpolicy="no-referrer" /><button
                v-if="!preview"
                :disabled="busy"
                @click="removeFile(i)"
                aria-label="移除图片"
              >
                ×
              </button>
            </div>
          </div>
        </div>
        <small>默认使用 GitHub 附件，最多 4 张。设备选图每张不超过 5 MB。</small>
        <div v-if="hasUploads" class="gallery">
          <div class="line">
            <b>个人 GitHub 图床</b>
            <a :href="'https://github.com/new?name=' + encodeURIComponent(imageRepo.trim() || defaultImageRepo)"
              target="_blank" rel="noreferrer">新建仓库 ↗</a>
          </div>
          <t-input v-model="imageRepo" :disabled="busy" :maxlength="100"
            :placeholder="defaultImageRepo" :label="(saved || '个人账号') + ' / '" />
          <t-input v-model="imageToken" type="password" autocomplete="off" :disabled="busy"
            placeholder="图床专用令牌（可选，留空使用讨论令牌）" />
          <small>请使用自己账号下的公开仓库，图床令牌需有该仓库的 Contents 读写权限。
            只有讨论权限时，可在 GitHub 原帖上传后把图片标记粘贴到正文。</small>
        </div>
        <div class="line" v-if="saved">
          <b>GitHub · {{ saved }}</b
          ><t-link theme="primary" :disabled="busy" @click="forget">忘记令牌</t-link>
        </div>
        <template v-else>
          <div class="line">
            <t-input
              type="password"
              v-model="token"
              :disabled="busy || storing"
              autocomplete="off"
              placeholder="GitHub 讨论令牌"
            />
            <t-checkbox v-model="remember" :disabled="busy || storing || !identity">在此浏览器记住令牌</t-checkbox>
            <t-link
              v-if="remember && identity"
              :disabled="!token.trim() || busy || storing"
              theme="primary"
              @click="save"
              >{{ storing ? '正在验证…' : '验证并保存' }}</t-link
            >
          </div>
          <small>令牌仅用于直连 GitHub，在此浏览器加密保存。共用设备请取消勾选。</small>
        </template>
        <div class="line">
          <t-button :loading="busy" :disabled="!ready" @click="post">{{
            reply ? '发布回复' : kind === 'rating' ? '发布评价' : '发表评论'
          }}</t-button>
          <span role="status">{{ note }}</span>
        </div>
      </template>
      <p v-else>请通过 HTTPS 访问管理台，或使用上方链接直接参与讨论。</p>
    </section>
    <p v-else>此插件尚未关联公开讨论。</p>
  </div>
</template>
<style scoped>
.attachment-help {
  display: grid;
  gap: 6px;
  padding: 12px;
  border-bottom: 1px solid var(--td-component-stroke);
}
.gallery {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 8px;
  margin-top: 10px;
  padding: 12px;
  border: 1px solid var(--td-component-stroke);
}
.gallery .line {
  margin: 0;
  justify-content: space-between;
}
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
.toolbar,
.pictures {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.score,
small {
  font-size: 12px;
  color: var(--td-text-color-secondary);
}
.owner {
  margin-left: 8px;
  color: var(--td-brand-color);
  font-size: 12px;
}
.score span:first-child {
  color: var(--td-warning-color);
}
.score span {
  margin-right: 6px;
}
.composer {
  border: 1px solid var(--td-component-stroke);
  margin-bottom: 8px;
}
.toolbar {
  background: var(--td-bg-color-secondarycontainer);
  padding: 6px;
  gap: 6px;
}
.toolbar > button:not(.t-button) {
  padding: 5px 9px;
  cursor: pointer;
  color: inherit;
  background: none;
  border: 0;
}
.toolbar > button[aria-pressed='true'] {
  background: var(--td-bg-color-container);
  color: var(--td-brand-color);
}
.toolbar :deep(.t-button) {
  margin-left: auto;
}
.composer :deep(.t-textarea__inner) {
  min-height: 110px;
  border: 0;
}
.preview {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  padding: 12px;
}
.pictures {
  padding: 10px;
}
.pictures div {
  position: relative;
  max-width: 100%;
}
.pictures img {
  width: 76px;
  height: 76px;
  object-fit: cover;
}
.pictures.preview img {
  width: auto;
  height: auto;
  max-width: min(100%, 128px);
  max-height: 112px;
}
.pictures button {
  position: absolute;
  top: 0;
  right: 0;
  color: white;
  background: #323944;
  border: none;
  cursor: pointer;
  width: 24px;
  height: 24px;
}
</style>
