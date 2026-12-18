<template>
  <div class="cms-posts-page">
    <div class="page-header">
      <h1 class="page-title">文章管理</h1>
      <t-button theme="primary" variant="base"  @click="openCreateModal">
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
          <t-select
            v-model="filters.category_id"
            placeholder="分类筛选"
            style="width: 150px"
            clearable
            @change="handleFilterChange"
          >
            <t-option label="全部分类" value="">全部分类</t-option>
            <t-option :label="String(cat.name)" v-for="cat in categories" :key="cat.id" :value="cat.id">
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
            <t-option label="全部" value="">全部</t-option>
            <t-option label="草稿" value="draft">草稿</t-option>
            <t-option label="已发布" value="published">已发布</t-option>
          </t-select>
        </template>

        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'title'">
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
              <t-button theme="primary" variant="text"  size="small" @click="openEditModal(record)">
                编辑
              </t-button>
              <t-popconfirm
                content="确定要删除此文章吗？"
                @confirm="handleDelete(record)"
              >
                <t-button theme="danger" variant="text"   size="small">
                  删除
                </t-button>
              </t-popconfirm>
            </t-space>
          </template>
        </template>
      </ProTable>


    <!-- Create/Edit Modal -->
    <t-dialog
      v-model:visible="modalVisible"
      :header="isEditing ? '编辑文章' : '新建文章'"
      @confirm="handleSubmit"
      :confirm-loading="submitting"
      width="min(96vw,960px)" :destroy-on-close="true"
    >
      <t-form reset-type="initial" :data="form" label-align="top">
        <t-row :gutter="16">
          <t-col :xs="12" :md="6">
            <t-form-item label="标题">
              <t-input v-model="form.title" />
            </t-form-item>
          </t-col>
          <t-col :xs="12" :md="6">
            <t-form-item label="分类">
              <t-select v-model="form.category_id">
                <t-option :label="String(cat.name)" v-for="cat in categories" :key="cat.id" :value="cat.id">
                  {{ cat.name }}
                </t-option>
              </t-select>
            </t-form-item>
          </t-col>
        </t-row>

        <t-form-item label="Slug">
          <t-input v-model="form.slug" placeholder="url-friendly-identifier" />
        </t-form-item>

        <t-form-item label="摘要">
          <t-textarea v-model="form.summary" :autosize="{minRows:2,maxRows:Math.max(12,2)}" />
        </t-form-item>

        <t-form-item label="封面图URL">
          <t-input v-model="form.cover_url">
            <template #suffix><t-button theme="primary" variant="text"  size="small" @click="writer?.pickCover()">选择封面</t-button></template>
          </t-input>
        </t-form-item>

        <t-row :gutter="16">
          <t-col :xs="12" :md="4">
            <t-form-item label="语言">
              <t-select v-model="form.lang">
                <t-option label="简体中文" value="zh-CN">简体中文</t-option>
                <t-option label="English" value="en-US">English</t-option>
              </t-select>
            </t-form-item>
          </t-col>
          <t-col :xs="12" :md="4">
            <t-form-item label="状态">
              <t-select v-model="form.status">
                <t-option label="草稿" value="draft">草稿</t-option>
                <t-option label="发布" value="published">发布</t-option>
              </t-select>
            </t-form-item>
          </t-col>
          <t-col :xs="12" :md="4">
            <t-form-item label="排序">
              <t-input-number v-model="form.sort_order" :min="0" style="width: 100%" />
            </t-form-item>
          </t-col>
        </t-row>

        <t-form-item label="置顶">
          <t-switch v-model="form.pinned" />
        </t-form-item>

        <t-form-item label="内容">
          <ArticleEditor v-if="modalVisible" ref="writer" v-model="form.content_html" :title="form.title"
            :summary="form.summary" :cover="form.cover_url" @cover="form.cover_url = $event" />
        </t-form-item>

        <t-form-item v-if="form.status === 'published'" label="发布时间">
          <CalendarField
            v-model="publishedAtDate"
            show-time
            format="YYYY-MM-DD HH:mm:ss"
            style="width: 100%"
          />
        </t-form-item>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, defineAsyncComponent } from "vue";
const ArticleEditor = defineAsyncComponent(()=>import("@/components/cms/ArticleEditor.vue"));
const writer = ref();
import { message } from "@/ui/feedback";
import { PlusIcon as PlusOutlined } from "tdesign-icons-vue-next";
import type { Dayjs } from "dayjs";
import dayjs from "dayjs";
import ProTable from "@/components/ProTable.vue";
import {
  listCmsPosts,
  listCmsCategories,
  createCmsPost,
  updateCmsPost,
  deleteCmsPost
} from "@/services/admin";

const loading = ref(false);
const submitting = ref(false);
const modalVisible = ref(false);
const isEditing = ref(false);
const posts = ref<any[]>([]);
const categories = ref<any[]>([]);
const publishedAtDate = ref<Dayjs>();

const filters = reactive({
  category_id: undefined,
  status: ""
});

const pagination = reactive({
  current: 1,
  pageSize: 20,
  total: 0
});

const form = reactive({
  id: undefined,
  category_id: undefined,
  title: "",
  slug: "",
  summary: "",
  content_html: "",
  cover_url: "",
  lang: "zh-CN",
  status: "draft",
  pinned: false,
  sort_order: 0,
  published_at: undefined
});

const columns = [
  { title: "ID", dataIndex: "id", key: "id", width: 80 },
  { title: "标题", dataIndex: "title", key: "title", ellipsis: true },
  { title: "分类", dataIndex: "category_id", key: "category_id", width: 100 },
  { title: "状态", dataIndex: "status", key: "status", width: 100 },
  { title: "发布时间", dataIndex: "published_at", key: "published_at", width: 180 },
  { title: "操作", key: "actions", width: 150, fixed: "right" }
];

const formatDate = (date: string) => {
  if (!date) return "-";
  return new Date(date).toLocaleString("zh-CN");
};

const fetchPosts = async () => {
  loading.value = true;
  try {
    const params: any = {
      limit: pagination.pageSize,
      offset: (pagination.current - 1) * pagination.pageSize
    };
    if (filters.category_id) params.category_id = filters.category_id;
    if (filters.status) params.status = filters.status;
    const res = await listCmsPosts(params);
    posts.value = res.data?.items || [];
    pagination.total = res.data?.total || 0;
  } finally {
    loading.value = false;
  }
};

const fetchCategories = async () => {
  try {
    const res = await listCmsCategories();
    categories.value = res.data?.items || [];
  } catch (error) {
    console.error("Failed to fetch categories:", error);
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
  Object.assign(form, {
    id: undefined,
    category_id: undefined,
    title: "",
    slug: "",
    summary: "",
    content_html: "",
    cover_url: "",
    lang: "zh-CN",
    status: "draft",
    pinned: false,
    sort_order: 0,
    published_at: undefined
  });
  publishedAtDate.value = undefined;
  modalVisible.value = true;
};

const openEditModal = (record: any) => {
  isEditing.value = true;
  Object.assign(form, record);
  publishedAtDate.value = record.published_at ? dayjs(record.published_at) : undefined;
  modalVisible.value = true;
};

const handleSubmit = async () => {
  if (writer.value?.uploading) return message.warning("请等待图片上传完成");
  if (!form.title || !form.category_id) {
    message.error("请填写标题和选择分类");
    return;
  }

  submitting.value = true;
  try {
    const payload: any = {
      category_id: form.category_id,
      title: form.title,
      slug: form.slug,
      summary: form.summary,
      content_html: form.content_html,
      cover_url: form.cover_url,
      lang: form.lang,
      status: form.status,
      pinned: form.pinned,
      sort_order: form.sort_order
    };

    if (form.status === "published" && publishedAtDate.value) {
      payload.published_at = publishedAtDate.value.toISOString();
    }

    if (isEditing.value) {
      await updateCmsPost(form.id, payload);
    } else {
      await createCmsPost(payload);
    }

    message.success(isEditing.value ? "更新成功" : "创建成功");
    modalVisible.value = false;
    fetchPosts();
  } catch (error: any) {
    message.error(error.response?.data?.error || "操作失败");
  } finally {
    submitting.value = false;
  }
};

const handleDelete = async (record: any) => {
  try {
    await deleteCmsPost(record.id);
    message.success("删除成功");
    fetchPosts();
  } catch (error: any) {
    message.error(error.response?.data?.error || "删除失败");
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
</style>
