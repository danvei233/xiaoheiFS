<template>
  <div class="cms-nav-items-page page">
    <div class="page-header">
      <div>
        <h1 class="page-title">导航菜单<InfoHint label="页面说明" text="管理官网顶部链接，首页始终保留在第一位。" /></h1>
      </div>
      <t-space break-line>
        <t-button variant="outline" theme="default" @click="resetToDefault">恢复默认</t-button>
        <t-button variant="outline" theme="default" :loading="loading" @click="fetchData">刷新</t-button>
        <t-button theme="primary" :loading="saving" :disabled="loading" @click="save">保存更改</t-button>
      </t-space>
    </div>
    <t-card :bordered="false">
      <div class="nav-tools">
        <h2>顶栏预览</h2>
        <t-radio-group variant="default-filled" theme="button" v-model="previewLang" :options="langOptions" />
      </div>
      <div class="nav-sample">
        <strong><img :src="site.logoUrl || '/mark.svg'" alt="" />{{ site.siteName }}</strong>
        <span class="fixed-home">首页</span
        ><span v-for="item in previewItems" :key="item.id" :title="item.url"
          >{{ item.label || '未命名' }}<JumpIcon v-if="item.target === '_blank'"
        /></span>
      </div>
    </t-card>
    <t-card :bordered="false">
      <div class="nav-tools">
        <h2>
          导航项 <small>{{ items.length }}</small>
        </h2>
        <t-space
          ><t-button
            variant="outline"
            theme="default"
            @click="
              syncRawJson();
              advanced = true;
            "
            >编辑 JSON</t-button
          >
          <t-button @click="addItem">＋ 新增导航</t-button></t-space
        >
      </div>
      <div class="nav-row labels">
        <span>排序</span><span>名称</span><span>链接</span><span>打开方式</span><span>语言</span
        ><span>启用</span><span>操作</span>
      </div>
      <div class="nav-row" v-for="(record, index) in items" :key="record.id">
        <div class="reorder">
          <span>{{ index + 1 }}</span>
          <t-button size="small" variant="text" title="上移" :disabled="!index" @click="moveUp(index)"
            ><ChevronUpIcon
          /></t-button>
          <t-button
            size="small"
            variant="text"
            title="下移"
            :disabled="index === items.length - 1"
            @click="moveDown(index)"
            ><ChevronDownIcon
          /></t-button>
        </div>
        <label><b>名称</b><t-input v-model="record.label" placeholder="导航名称" /></label>
        <label
          ><b>链接</b
          ><t-input
            v-model="record.url"
            placeholder="/products 或 https://…"
            :status="record.url && !validLink(record.url) ? 'error' : 'default'"
        /></label>
        <label><b>打开方式</b><t-select v-model="record.target" :options="targets" /></label>
        <label
          ><b>语言</b><t-select v-model="record.lang" :options="langOptionsWithAll" placeholder="全部语言"
        /></label>
        <div><b>启用</b><t-switch v-model="record.enabled" /></div>
        <div class="row-actions">
          <t-button variant="text" theme="primary" @click="duplicate(record)">复制</t-button>
          <t-popconfirm content="删除此导航项？" @confirm="remove(record.id)"
            ><t-button variant="text" theme="danger">删除</t-button></t-popconfirm
          >
        </div>
      </div>
      <t-empty v-if="!items.length" description="未设置时使用默认导航" />
      <p class="subtle">全部语言的链接会出现在两种预览中。保存后，官网会根据当前语言显示导航。</p>
    </t-card>
    <t-dialog
      v-model:visible="advanced"
      header="编辑导航 JSON"
      width="720px"
      confirm-btn="应用到表格"
      @confirm="applyRawJson"
    >
      <t-textarea v-model="rawJson" :autosize="{ minRows: 10, maxRows: 18 }" />
    </t-dialog>
  </div>
</template>

<script setup lang="ts">
import InfoHint from '@/components/InfoHint.vue';
import { JumpIcon, ChevronUpIcon, ChevronDownIcon } from 'tdesign-icons-vue-next';
import { defaults, validLink, menuFor } from '@/web/navigation';
import { computed, onMounted, ref, nextTick } from 'vue';
import { message, Modal } from '@/ui/feedback';
import { v4 as uuidv4 } from 'uuid';
import { listSettings, updateSetting } from '@/services/admin';

type NavItemTarget = '_self' | '_blank';

type NavItem = {
  id: string;
  label: string;
  url: string;
  target: NavItemTarget;
  lang?: string;
  enabled: boolean;
};

import { useSiteStore } from '@/stores/site';
const site = useSiteStore();
const SETTING_KEY = 'site_nav_items';

const loading = ref(false);
const saving = ref(false);

const items = ref<NavItem[]>([]);
const rawJson = ref('');

const siteLanguages = ['zh-CN', 'en-US'];
const previewLang = ref(siteLanguages[0]);

const advanced = ref(false);
const targets = [
  { label: '本页', value: '_self' },
  { label: '新窗口', value: '_blank' },
];
const langOptions = [
  { label: '简体中文', value: 'zh-CN' },
  { label: 'English', value: 'en-US' },
];
const langOptionsWithAll = [{ label: '全部语言', value: '' }, ...langOptions];
const defaultItems = defaults.map((x) => ({ ...x, id: uuidv4() }));
const sanitize = (input: any): NavItem[] => {
  if (!Array.isArray(input)) throw Error();
  const ids = new Set<string>();
  return input.map((x) => {
    if (!x || typeof x.label !== 'string' || !x.label.trim() || !validLink(x.url?.trim())) throw Error();
    const id = String(x.id || uuidv4());
    if (ids.has(id)) throw Error();
    ids.add(id);
    return {
      id,
      label: x.label.trim(),
      url: x.url.trim(),
      target: x.target === '_blank' ? '_blank' : '_self',
      lang: x.lang || '',
      enabled: x.enabled !== false,
    };
  });
};
const previewItems = computed(() => menuFor(items.value, previewLang.value));

const fetchData = async () => {
  loading.value = true;
  try {
    const res = await listSettings();
    const list = res.data?.items || [];
    const found = list.find((x: any) => x?.key === SETTING_KEY);
    if (!found?.value || found.value === '[]') {
      items.value = sanitize(defaultItems);
      syncRawJson();
      return;
    }
    try {
      const parsed = JSON.parse(String(found.value));
      items.value = sanitize(parsed);
      syncRawJson();
    } catch {
      advanced.value = true;
      items.value = [];
      rawJson.value = String(found.value);
      message.error('site_nav_items 不是合法 JSON：已载入原始内容，请修正后点“应用 JSON 到表格”');
    }
  } catch (e: any) {
    message.error(e?.response?.data?.error || '加载失败');
  } finally {
    loading.value = false;
  }
};

const syncRawJson = () => {
  rawJson.value = JSON.stringify(
    items.value.map((x) => ({
      id: x.id,
      label: x.label?.trim(),
      url: x.url?.trim(),
      target: x.target,
      lang: x.lang || undefined,
      enabled: x.enabled !== false,
    })),
    null,
    2,
  );
};

const applyRawJson = () => {
  try {
    const parsed = JSON.parse(rawJson.value || '[]');
    items.value = sanitize(parsed);
    advanced.value = false;
    message.success('已应用 JSON');
  } catch {
    message.error('请检查 JSON 数组、名称、链接和重复的 ID');
  }
};

const addItem = () => {
  items.value.push({
    id: uuidv4(),
    label: '',
    url: '',
    target: '_self',
    lang: previewLang.value,
    enabled: true,
  });
  nextTick(() => document.querySelector('.nav-row:last-of-type input')?.focus());
};

const remove = (id: string) => {
  items.value = items.value.filter((x) => x.id !== id);
  syncRawJson();
};

const duplicate = (src: NavItem) => {
  items.value.push({ ...src, id: uuidv4() });
  syncRawJson();
};

const moveUp = (index: number) => {
  if (index <= 0) return;
  const next = [...items.value];
  const [item] = next.splice(index, 1);
  next.splice(index - 1, 0, item);
  items.value = next;
  syncRawJson();
};

const moveDown = (index: number) => {
  if (index >= items.value.length - 1) return;
  const next = [...items.value];
  const [item] = next.splice(index, 1);
  next.splice(index + 1, 0, item);
  items.value = next;
  syncRawJson();
};

const resetToDefault = () => {
  Modal.confirm({
    title: '恢复默认导航？',
    content: '将用默认模板覆盖当前表格内容（未保存的修改会丢失）。',
    okText: '恢复',
    cancelText: '取消',
    onOk: () => {
      items.value = sanitize(defaultItems);
      syncRawJson();
      message.success('已恢复默认（别忘了点保存）');
    },
  });
};

const save = async () => {
  const bad = items.value.findIndex((x) => !x.label.trim() || !validLink(x.url.trim()));
  if (bad >= 0) return message.error('第 ' + (bad + 1) + ' 行需填写名称和有效的站内路径或 HTTP(S) 链接');
  saving.value = true;
  try {
    const toSave = sanitize(items.value).map((x) => ({
      id: x.id,
      label: x.label.trim(),
      url: x.url.trim(),
      target: x.target,
      lang: x.lang || undefined,
      enabled: x.enabled !== false,
    }));
    await updateSetting({ key: SETTING_KEY, value: JSON.stringify(toSave) });
    await site.fetchSettings();
    message.success('保存成功');
    syncRawJson();
  } catch (e: any) {
    message.error(e?.response?.data?.error || '保存失败');
  } finally {
    saving.value = false;
  }
};

onMounted(() => {
  fetchData();
});
</script>

<style scoped>
.nav-tools,
.nav-sample,
.nav-sample strong,
.reorder,
.row-actions {
  display: flex;
  align-items: center;
}
.nav-tools {
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 16px;
}
.nav-tools h2 {
  font-size: 16px;
  font-weight: 600;
}
.nav-tools small,
.reorder span {
  color: var(--muted);
  font-weight: 400;
}
.nav-sample {
  border: 1px solid #dce6f4;
  gap: 16px 28px;
  flex-wrap: wrap;
  background: linear-gradient(90deg, #f4f8ff, #fff);
  padding: 14px 20px;
  overflow-wrap: anywhere;
}
.nav-sample strong {
  font-size: 17px;
  gap: 8px;
}
.nav-sample img {
  width: 32px;
}
.fixed-home {
  color: #0052d9;
}
.nav-row {
  display: grid;
  align-items: center;
  grid-template-columns: 78px minmax(90px, 1fr) minmax(146px, 2fr) 104px 118px 42px 105px;
  gap: 12px;
  border-bottom: 1px solid var(--border);
  padding: 12px 8px;
  font-size: 13px;
}
.nav-row > * {
  min-width: 0;
}
.nav-row:hover,
.labels {
  background: #f6f8fb;
}
.labels {
  color: #526175;
}
.nav-row b {
  display: none;
  font-weight: 400;
}
.reorder span {
  min-width: 22px;
}
.subtle:last-child {
  margin-top: 8px;
}
@media (max-width: 1110px) {
  .nav-row {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    padding: 12px 0;
  }
  .labels {
    display: none;
  }
  .nav-row b {
    display: block;
    color: var(--muted);
    margin-bottom: 4px;
  }
  .nav-row label:nth-child(3) {
    grid-column: 1/-1;
  }
  .row-actions {
    justify-content: flex-end;
  }
}
</style>
