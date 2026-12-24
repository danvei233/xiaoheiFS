<template>
  <div class="cms-posts-page">
    <div class="page-header">
      <h1 class="page-title">文章内容</h1>
      <t-button theme="primary" variant="base" @click="openCreateModal">
        <template #icon><PlusOutlined /></template>
        新建文章
      </t-button>
    </div>

    <ProTable
      :columns="columns"
      :data-source="posts"
      :loading="loading"
      :pagination="pagination"
      @change="handleTableChange"
      row-key="id"
    >
      <template #toolbar>
        <t-input
          v-model="keyword"
          placeholder="搜索文章"
          clearable
          @enter="handleFilterChange"
          @clear="handleFilterChange"
          style="width: 165px"
        />
        <t-select
          v-model="filters.category_id"
          placeholder="分类筛选"
          style="width: 150px"
          clearable
          @change="handleFilterChange"
        >
          <t-option value="" label="全部分类">全部分类</t-option>
          <t-option v-for="cat in categories" :key="cat.id" :value="cat.id" :label="cat.name">
            {{ cat.name }}
          </t-option>
        </t-select>
        <t-select
          v-model="filters.status"
          placeholder="状态筛选"
          style="width: 120px"
          clearable
          @change="handleFilterChange"
        >
          <t-option value="" label="全部">全部</t-option>
          <t-option value="draft" label="草稿">草稿</t-option>
          <t-option value="published" label="已发布">已发布</t-option>
        </t-select>
      </template>

      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'category_id'">{{
          categories.find((c) => c.id === record.category_id)?.name || '未分类'
        }}</template>
        <template v-else-if="column.key === 'title'">
          <div class="post-title-cell">
            <StatusLabel v-if="record.pinned" color="red" size="small">置顶</StatusLabel>
            {{ record.title }}
          </div>
        </template>
        <template v-else-if="column.key === 'status'">
          <StatusLabel :color="record.status === 'published' ? 'success' : 'default'">
            {{ record.status === 'published' ? '已发布' : '草稿' }}
          </StatusLabel>
        </template>
        <template v-else-if="column.key === 'published_at'">
          {{ formatDate(record.published_at) }}
        </template>
        <template v-else-if="column.key === 'actions'">
          <t-space>
            <t-button theme="primary" variant="text" size="small" @click="openEditModal(record)">
              编辑
            </t-button>
            <t-popconfirm content="确定要删除此文章吗？" @confirm="handleDelete(record)">
              <t-button theme="danger" variant="text" size="small"> 删除 </t-button>
            </t-popconfirm>
          </t-space>
        </template>
      </template>
    </ProTable>

    <!-- Create/Edit Modal -->
    <t-dialog
      v-model:visible="modalVisible"
      @close="backup"
      :header="isEditing ? '编辑文章' : '新建文章'"
      @confirm="handleSubmit"
      :confirm-loading="submitting"
      placement="center"
      width="min(1200px, 96vw)"
      :destroy-on-close="true"
      :close-on-overlay-click="false"
      :confirm-btn="form.status === 'published' ? '保存并发布' : '保存草稿'"
    >
      <div v-if="modalVisible" class="write-grid">
        <div>
          <div v-if="draft" class="recover">
            检测到本标签页未保存的内容 <t-button variant="text" @click="recover">恢复</t-button
            ><t-button theme="default" variant="text" @click="discard">忽略</t-button>
          </div>
          <t-input v-model="form.title" size="large" placeholder="请输入文章标题" :maxlength="120" />
          <ArticleEditor
            ref="writer"
            :key="revision"
            v-model="form.content_html"
            :title="form.title"
            :summary="form.summary"
            :cover="form.cover_url"
            @cover="(v) => (form.cover_url = v)"
          />
          <div class="draft-note">{{ note }}</div>
        </div>
        <t-form :data="form" label-align="top">
          <div class="pair">
            <t-form-item label="分类">
              <t-select
                v-model="form.category_id"
                :options="categories.map((c) => ({ value: c.id, label: c.name }))"
              />
            </t-form-item>
            <t-form-item label="状态"
              ><t-select
                v-model="form.status"
                :options="[
                  { label: '草稿', value: 'draft' },
                  { label: '发布', value: 'published' },
                ]"
            /></t-form-item>
          </div>
          <t-form-item v-if="form.status === 'published'" label="发布时间"
            ><CalendarField
              v-model="publishedAtDate"
              show-time
              format="YYYY-MM-DD HH:mm:ss"
              style="width: 100%"
          /></t-form-item>
          <t-form-item label="摘要"
            ><t-textarea
              v-model="form.summary"
              :autosize="{ minRows: 2, maxRows: 4 }"
              placeholder="简要介绍文章内容"
          /></t-form-item>
          <t-form-item label="封面图片"
            ><t-input v-model="form.cover_url" clearable placeholder="图片地址" /><t-button
              variant="text"
              @click="writer?.pickCover()"
              >从媒体库选择</t-button
            ><img v-if="imageURL(form.cover_url)" :src="form.cover_url" alt="" class="thumb"
          /></t-form-item>
          <t-form-item label="文章标识"
            ><t-input v-model="form.slug" placeholder="例如 vps-guide"
          /></t-form-item>
          <div class="pair">
            <t-form-item label="语言"
              ><t-select
                v-model="form.lang"
                :options="[
                  { label: '简体中文', value: 'zh-CN' },
                  { label: 'English', value: 'en-US' },
                ]"
            /></t-form-item>
            <t-form-item label="排序"
              ><t-input-number theme="normal" v-model="form.sort_order" :min="0"
            /></t-form-item>
          </div>
          <t-switch v-model="form.pinned" />　置顶文章
        </t-form>
      </div>
    </t-dialog>
  </div>
</template>

<script setup lang="ts">
import { cleanArticle, imageURL } from '@/web/article';
const ArticleEditor = defineAsyncComponent({
  loader: () => import('@/components/cms/ArticleEditor.vue'),
  loadingComponent: defineComponent(() => () => h('div', { class: 'writer-loading' }, '正在加载编辑器…')),
  errorComponent: defineComponent(
    () => () => h('div', { class: 'writer-loading' }, '编辑器加载失败，请重新打开文章。'),
  ),
  delay: 100,
});
import {
  ref,
  reactive,
  onMounted,
  onBeforeUnmount,
  watch,
  defineAsyncComponent,
  defineComponent,
  h,
} from 'vue';
import { message } from '@/ui/feedback';
import { AddIcon as PlusOutlined } from 'tdesign-icons-vue-next';
import type { Dayjs } from 'dayjs';
import dayjs from 'dayjs';
import ProTable from '@/components/ProTable.vue';
import {
  listCmsPosts,
  listCmsCategories,
  createCmsPost,
  updateCmsPost,
  deleteCmsPost,
} from '@/services/admin';

const loading = ref(false);
const submitting = ref(false);
const modalVisible = ref(false);
const isEditing = ref(false);
const posts = ref<any[]>([]);
const categories = ref<any[]>([]);
const publishedAtDate = ref<Dayjs>();

const writer = ref(),
  revision = ref(0),
  keyword = ref(''),
  draft = ref(null),
  note = ref('');
const filters = reactive({
  category_id: undefined,
  status: '',
});

const pagination = reactive({
  current: 1,
  pageSize: 20,
  total: 0,
});

const form = reactive({
  id: undefined,
  category_id: undefined,
  title: '',
  slug: '',
  summary: '',
  content_html: '',
  cover_url: '',
  lang: 'zh-CN',
  status: 'draft',
  pinned: false,
  sort_order: 0,
  published_at: undefined,
});

let original = '',
  timer;
import { useAdminAuthStore } from '@/stores/adminAuth';
const admin = useAdminAuthStore();
const draftKey = () => 'yx.cms.edit.' + admin.profile?.id + '.' + (form.id || 'new');
const snapshot = () => JSON.stringify({ ...form, published_at: publishedAtDate.value?.toISOString() });
function prepare() {
  revision.value++;
  original = snapshot();
  note.value = '';
  draft.value = null;
  try {
    draft.value = JSON.parse(sessionStorage.getItem(draftKey()) || 'null');
  } catch {}
  modalVisible.value = true;
}
function discard() {
  draft.value = null;
  try {
    sessionStorage.removeItem(draftKey());
  } catch {}
}
function recover() {
  Object.assign(form, draft.value);
  publishedAtDate.value = form.published_at ? dayjs(form.published_at) : undefined;
  revision.value++;
  draft.value = null;
  note.value = '已恢复未保存的版本';
}
function backup() {
  if (!modalVisible.value || draft.value || submitting.value) return;
  try {
    const raw = snapshot();
    if (raw === original) {
      discard();
      note.value = '';
      return;
    }
    sessionStorage.setItem(draftKey(), raw);
    note.value = '已自动暂存到本标签页';
  } catch {
    note.value = '本地空间不足，未能暂存';
  }
}
watch([form, publishedAtDate], () => {
  clearTimeout(timer);
  if (modalVisible.value) timer = setTimeout(backup, 400);
});
watch(modalVisible, (on) => {
  if (!on) clearTimeout(timer);
});
onMounted(() => window.addEventListener('pagehide', backup));
onBeforeUnmount(() => {
  backup();
  clearTimeout(timer);
  window.removeEventListener('pagehide', backup);
});
const columns = [
  { title: 'ID', dataIndex: 'id', key: 'id', width: 80 },
  { title: '标题', dataIndex: 'title', key: 'title', ellipsis: true },
  { title: '分类', dataIndex: 'category_id', key: 'category_id', width: 100 },
  { title: '状态', dataIndex: 'status', key: 'status', width: 100 },
  { title: '发布时间', dataIndex: 'published_at', key: 'published_at', width: 180 },
  { title: '操作', key: 'actions', width: 150, fixed: 'right' },
];

const formatDate = (date: string) => {
  if (!date) return '-';
  return new Date(date).toLocaleString('zh-CN');
};

let generation = 0;
const fetchPosts = async () => {
  const request = ++generation;
  loading.value = true;
  try {
    const params: any = {
      limit: pagination.pageSize,
      offset: (pagination.current - 1) * pagination.pageSize,
    };
    const q = keyword.value.trim().toLowerCase();
    if (filters.category_id) params.category_id = filters.category_id;
    if (filters.status) params.status = filters.status;
    if (!q) {
      const { data } = await listCmsPosts(params);
      if (request !== generation) return;
      posts.value = data.items || [];
      pagination.total = data.total || 0;
      return;
    }
    // The API filters by category and status only. Search across pages.
    const found = [];
    let offset = 0;
    for (;;) {
      const { data } = await listCmsPosts({ ...params, limit: 100, offset });
      if (request !== generation) return;
      const rows = data.items || [];
      found.push(
        ...rows.filter((row) => [row.title, row.slug, row.summary].join(' ').toLowerCase().includes(q)),
      );
      offset += rows.length;
      if (!rows.length || offset >= data.total || !data.total) break;
    }
    posts.value = found.slice(params.offset, params.offset + params.limit);
    pagination.total = found.length;
  } finally {
    if (request === generation) loading.value = false;
  }
};

const fetchCategories = async () => {
  try {
    const res = await listCmsCategories();
    categories.value = res.data?.items || [];
  } catch (error) {
    console.error('Failed to fetch categories:', error);
  }
};

const handleTableChange = (pag: any) => {
  pagination.current = pag.current;
  pagination.pageSize = pag.pageSize;
  fetchPosts();
};

const handleFilterChange = () => {
  pagination.current = 1;
  fetchPosts();
};

const openCreateModal = () => {
  isEditing.value = false;
  for (const key of Object.keys(form)) delete form[key];
  Object.assign(form, {
    id: undefined,
    category_id: undefined,
    title: '',
    slug: '',
    summary: '',
    content_html: '',
    cover_url: '',
    lang: 'zh-CN',
    status: 'draft',
    pinned: false,
    sort_order: 0,
    published_at: undefined,
  });
  publishedAtDate.value = undefined;
  prepare();
};

const openEditModal = (record: any) => {
  isEditing.value = true;
  publishedAtDate.value = undefined;
  for (const key of Object.keys(form)) delete form[key];
  Object.assign(
    form,
    { cover_url: '', summary: '', slug: '', pinned: false, sort_order: 0, content_html: '' },
    record,
  );
  if (record.published_at) {
    publishedAtDate.value = dayjs(record.published_at);
  }
  prepare();
};

const handleSubmit = async () => {
  if (submitting.value) return;
  if (writer.value?.uploading) return message.warning('请等待图片上传完成');
  if (form.cover_url && !imageURL(form.cover_url)) return message.error('封面图片地址无效');
  if (
    form.status === 'published' &&
    !cleanArticle(form.content_html)
      .replace(/<(?!img)[^>]+>/g, '')
      .trim()
  )
    return message.error('请先填写文章正文');
  if (!form.title.trim() || !form.category_id) {
    message.error('请填写标题和选择分类');
    return;
  }

  submitting.value = true;
  try {
    const payload: any = {
      category_id: form.category_id,
      title: form.title,
      slug: form.slug,
      summary: form.summary,
      content_html: cleanArticle(form.content_html),
      cover_url: form.cover_url,
      lang: form.lang,
      status: form.status,
      pinned: form.pinned,
      sort_order: form.sort_order,
    };

    payload.published_at =
      form.status === 'published' ? (publishedAtDate.value || dayjs()).toISOString() : null;

    if (isEditing.value) {
      await updateCmsPost(form.id, payload);
    } else {
      await createCmsPost(payload);
    }

    discard();
    message.success(isEditing.value ? '更新成功' : '创建成功');
    modalVisible.value = false;
    fetchPosts();
  } catch (error: any) {
    message.error(error.response?.data?.error || '操作失败');
  } finally {
    submitting.value = false;
  }
};

const handleDelete = async (record: any) => {
  try {
    await deleteCmsPost(record.id);
    message.success('删除成功');
    fetchPosts();
  } catch (error: any) {
    message.error(error.response?.data?.error || '删除失败');
  }
};

onMounted(() => {
  fetchPosts();
  fetchCategories();
});
</script>

<style scoped>
.cms-posts-page {
  padding: 24px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.page-title {
  font-size: 20px;
  font-weight: 600;
  margin: 0;
}

.post-title-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}
.writer-loading {
  padding: 60px;
  text-align: center;
  background: #f6f8fb;
  color: var(--muted);
}
.write-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(260px, 28%);
  gap: 22px;
}
.write-grid > * {
  min-width: 0;
}
.write-grid .pair {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}
.write-grid :deep(.t-form__item) {
  margin-bottom: 12px;
}
.writer {
  margin-top: 14px;
}
.recover {
  background: #edf5ff;
  padding: 6px 12px;
  margin-bottom: 12px;
}
.thumb {
  max-width: 100%;
  max-height: 80px;
}
.draft-note {
  color: #667386;
  font-size: 12px;
  margin: 6px 0;
}
@media (max-width: 850px) {
  .write-grid {
    display: block;
  }
}
</style>
