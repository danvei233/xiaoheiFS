<template>
  <div class="cms-nav-items-page">
    <div class="page-header">
      <div class="title-wrap">
        <h1 class="page-title">主页顶栏</h1>
        <div class="page-subtitle">设置门户顶部导航的名称、链接和显示顺序</div>
      </div>

      <t-space>
        <t-button theme="default" variant="outline" @click="resetToDefault" :disabled="loading || saving">
          恢复默认
        </t-button>
        <t-button theme="default" variant="outline" @click="fetchData" :loading="loading">
          刷新
        </t-button>
        <t-button theme="primary" variant="base"  @click="save" :loading="saving">
          保存
        </t-button>
      </t-space>
    </div>

    <t-row :gutter="16">
      <t-col :xs="12" :lg="4">
        <t-card :bordered="false" class="card">
          <template #title>
            <div class="card-title">
              <span>预览</span>
              <StatusLabel color="blue">{{ previewLang }}</StatusLabel>
            </div>
          </template>

          <div class="preview-shell">
            <div class="preview-brand">
              <div class="preview-logo"><SiteLogoMedia :size="26"/></div>
              <div class="preview-name">{{ site.siteName }}</div>
            </div>
            <div class="preview-links">
              <div class="preview-link is-fixed">首页</div>
              <div
                v-for="item in previewItems"
                :key="item.id"
                class="preview-link"
                :class="{ disabled: item.enabled === false }"
                :title="item.url"
              >
                <span class="label">{{ item.label || "未命名" }}</span>
                <span class="hint">{{ item.target === '_blank' ? "新窗口" : "本页" }}</span>
              </div>
              <div v-if="previewItems.length === 0" class="preview-empty">
                暂无导航项（不包含固定的“首页”）
              </div>
            </div>
          </div>

          <t-divider style="margin: 16px 0" />

          <t-form :data="{ previewLang }" reset-type="initial" label-align="top">
            <t-form-item label="预览语言">
              <t-select v-model="previewLang" :options="langOptions" style="width: 100%" />
            </t-form-item>
            <t-form-item label="说明">
              <div class="help">
                首页固定显示。列表为空时使用默认菜单，关闭所有开关可只显示首页。<br />
                - 语言会按 <code>lang</code> 精确匹配；为空则对所有语言生效。
              </div>
            </t-form-item>
          </t-form>
        </t-card>

        <t-card :bordered="false" class="card json-card" title="高级：JSON">
          <t-textarea
            v-model="rawJson"
            :autosize="{minRows:10,maxRows:Math.max(12,10)}"
            placeholder='[{"label":"产品","url":"/products","target":"_self","lang":"zh-CN"}]'
          />
          <div class="json-actions">
            <t-button theme="default" variant="outline" @click="applyRawJson" :disabled="saving || loading">应用 JSON 到表格</t-button>
            <t-button theme="default" variant="outline" @click="syncRawJson" :disabled="saving || loading">从表格生成 JSON</t-button>
          </div>
        </t-card>
      </t-col>

      <t-col :xs="12" :lg="8">
        <t-card :bordered="false" class="card">
          <template #title>
            <div class="card-title">
              <span>导航项</span>
              <t-space size="small">
                <t-button theme="default" variant="dashed"  @click="addItem">
                  新增
                </t-button>
                <t-button theme="default" variant="outline" @click="syncRawJson">
                  生成 JSON
                </t-button>
              </t-space>
            </div>
          </template>

          <RecordTable
            :data-source="items"
            :columns="columns" :scroll="{x:1150}"
            :pagination="false"
            :row-key="(r) => r.id"
            size="middle"
            class="nav-table"
          >
            <template #bodyCell="{ column, record, index }">
              <template v-if="column.key === 'sort'">
                <t-space>
                  <t-button theme="default" variant="outline" size="small" @click="moveUp(index)" :disabled="index === 0">上移</t-button>
                  <t-button theme="default" variant="outline" size="small" @click="moveDown(index)" :disabled="index === items.length - 1">下移</t-button>
                </t-space>
              </template>

              <template v-else-if="column.key === 'label'">
                <t-input v-model="record.label" placeholder="例如：产品" />
              </template>

              <template v-else-if="column.key === 'url'">
                <t-input v-model="record.url" placeholder="/products 或 https://..." />
              </template>

              <template v-else-if="column.key === 'target'">
                <t-select
                  v-model="record.target"
                  style="width: 110px"
                  :options="[
                    { label: '本页', value: '_self' },
                    { label: '新窗口', value: '_blank' }
                  ]"
                />
              </template>

              <template v-else-if="column.key === 'lang'">
                <t-select
                  v-model="record.lang"
                  clearable
                  style="width: 120px"
                  :options="langOptionsWithAll"
                  placeholder="全部语言"
                />
              </template>

              <template v-else-if="column.key === 'enabled'">
                <t-switch v-model="record.enabled" />
              </template>

              <template v-else-if="column.key === 'actions'">
                <t-space>
                  <t-button theme="default" variant="outline" size="small" @click="duplicate(record)">复制</t-button>
                  <t-button theme="danger" variant="outline" size="small"  @click="remove(record.id)">删除</t-button>
                </t-space>
              </template>
            </template>
          </RecordTable>

          <div class="table-foot">
            <div class="foot-left">
              <span class="muted">保存后，前台将从 <code>/api/v1/site/settings</code> 读取并渲染。</span>
            </div>
            <div class="foot-right">
              <t-space>
                <t-button theme="default" variant="outline" @click="addItem">新增</t-button>
                <t-button theme="primary" variant="base"  @click="save" :loading="saving">保存</t-button>
              </t-space>
            </div>
          </div>
        </t-card>
      </t-col>
    </t-row>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { message, Modal } from "@/ui/feedback";
import { v4 as uuidv4 } from "uuid";
import { listSettings, updateSetting } from "@/services/admin";

type NavItemTarget = "_self" | "_blank";

type NavItem = {
  id: string;
  label: string;
  url: string;
  target: NavItemTarget;
  lang?: string;
  enabled: boolean;
};

import { useSiteStore } from "@/stores/site";
import SiteLogoMedia from "@/components/brand/SiteLogoMedia.vue";
const site = useSiteStore();
const SETTING_KEY = "site_nav_items";

const loading = ref(false);
const saving = ref(false);

const items = ref<NavItem[]>([]);
const rawJson = ref("");

const siteLanguages = ["zh-CN", "en-US"];
const previewLang = ref(siteLanguages[0]);

const langOptions = siteLanguages.map((l) => ({ label: l, value: l }));
const langOptionsWithAll = [{ label: "全部", value: "" }, ...langOptions].map((o) => ({
  label: o.label,
  value: o.value || undefined
}));

const defaultItems: NavItem[] = [
  { id: uuidv4(), label: "产品", url: "/products", target: "_self", lang: "zh-CN", enabled: true },
  { id: uuidv4(), label: "活动", url: "/activities", target: "_self", lang: "zh-CN", enabled: true },
  { id: uuidv4(), label: "文档", url: "/docs", target: "_self", lang: "zh-CN", enabled: true },
  { id: uuidv4(), label: "帮助", url: "/help", target: "_self", lang: "zh-CN", enabled: true },
  { id: uuidv4(), label: "Products", url: "/products", target: "_self", lang: "en-US", enabled: true },
  { id: uuidv4(), label: "Activities", url: "/activities", target: "_self", lang: "en-US", enabled: true },
  { id: uuidv4(), label: "Docs", url: "/docs", target: "_self", lang: "en-US", enabled: true },
  { id: uuidv4(), label: "Help", url: "/help", target: "_self", lang: "en-US", enabled: true }
];

const sanitize = (input: any): NavItem[] => {
  const arr = Array.isArray(input) ? input : [];
  return arr
    .map((x: any) => {
      const id = String(x?.id || uuidv4());
      const label = String(x?.label || "").trim();
      const url = String(x?.url || "").trim();
      const target = (String(x?.target || "_self") as NavItemTarget) === "_blank" ? "_blank" : "_self";
      const lang = x?.lang ? String(x.lang).trim() : undefined;
      const enabled = x?.enabled === false ? false : true;
      return { id, label, url, target, lang: lang || undefined, enabled };
    })
    .filter((x: NavItem) => x.label || x.url);
};

const previewItems = computed(() => {
  const lang = previewLang.value;
  return items.value.filter((x) => x.enabled !== false && (!x.lang || x.lang === lang));
});

const columns = [
  { title: "排序", key: "sort", width: 160 },
  { title: "名称", key: "label" },
  { title: "链接", key: "url" },
  { title: "打开方式", key: "target", width: 140 },
  { title: "语言", key: "lang", width: 140 },
  { title: "启用", key: "enabled", width: 90 },
  { title: "操作", key: "actions", width: 160 }
];

const fetchData = async () => {
  loading.value = true;
  try {
    const res = await listSettings();
    const list = res.data?.items || [];
    const found = list.find((x: any) => x?.key === SETTING_KEY);
    if (!found?.value) {
      items.value = sanitize(defaultItems);
      syncRawJson();
      return;
    }
    try {
      const parsed = JSON.parse(String(found.value));
      items.value = sanitize(Array.isArray(parsed) && !parsed.length ? defaultItems : parsed);
      syncRawJson();
    } catch {
      items.value = [];
      rawJson.value = String(found.value);
      message.error("site_nav_items 不是合法 JSON：已载入原始内容，请修正后点“应用 JSON 到表格”");
    }
  } catch (e: any) {
    message.error(e?.response?.data?.error || "加载失败");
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
      enabled: x.enabled !== false
    })),
    null,
    2
  );
};

const applyRawJson = () => {
  try {
    const parsed = JSON.parse(rawJson.value || "[]");
    items.value = sanitize(parsed);
    message.success("已应用 JSON");
  } catch {
    message.error("JSON 解析失败");
  }
};

const addItem = () => {
  items.value.push({
    id: uuidv4(),
    label: "",
    url: "",
    target: "_self",
    lang: previewLang.value,
    enabled: true
  });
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
    title: "恢复默认导航？",
    content: "将用默认模板覆盖当前表格内容（未保存的修改会丢失）。",
    okText: "恢复",
    cancelText: "取消",
    onOk: () => {
      items.value = sanitize(defaultItems);
      syncRawJson();
      message.success("已恢复默认（别忘了点保存）");
    }
  });
};

const save = async () => {
  saving.value = true;
  try {
    const toSave = sanitize(items.value).map((x) => ({
      id: x.id,
      label: x.label.trim(),
      url: x.url.trim(),
      target: x.target,
      lang: x.lang || undefined,
      enabled: x.enabled !== false
    }));
    await updateSetting({ key: SETTING_KEY, value: JSON.stringify(toSave) });
    await site.fetchSettings();
    message.success("保存成功");
    syncRawJson();
  } catch (e: any) {
    message.error(e?.response?.data?.error || "保存失败");
  } finally {
    saving.value = false;
  }
};

onMounted(() => {
  fetchData();
});
</script>

<style scoped>
.cms-nav-items-page {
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

.title-wrap {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.page-subtitle {
  color: #566680;
  font-size: 12px;
}

.page-subtitle code {
  padding: 2px 6px;
  border: 1px solid #dce3ec;
  border-radius: 8px;
  background: #fff;
}

.card {
  border-radius: 4px;
  border: 1px solid #dce3ec;
  background: #fff;
  margin-bottom:16px;
}

.card-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.preview-shell {
  border: 1px solid #dce3ec;
  border-radius: 4px;
  overflow: hidden;
  background: #f4f8ff;
}

.preview-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 14px;
  border-bottom: 1px solid #dce3ec;
}

.preview-logo {
  width: 30px;
  height: 30px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  color: #0ea5e9;
  background: rgba(14, 165, 233, 0.08);
  border: 1px solid rgba(14, 165, 233, 0.35);
  font-weight: 800;
}

.preview-name {
  font-weight: 700;
  color: #182339;
  letter-spacing: 0.2px;
}

.preview-links {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  padding: 12px 14px 14px;
}

.preview-link {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 999px;
  border: 1px solid #dce3ec;
  background: #fff;
  color: #182339;
  font-size: 12px;
}

.preview-link.is-fixed {
  border-color: rgba(14, 165, 233, 0.45);
  background: rgba(14, 165, 233, 0.08);
}

.preview-link .hint {
  color: #566680;
  font-size: 11px;
}

.preview-link.disabled {
  opacity: 0.5;
  filter: grayscale(0.3);
}

.preview-empty {
  color: #566680;
  font-size: 12px;
  padding: 6px 2px 0;
}

.help {
  color: #566680;
  font-size: 12px;
  line-height: 1.6;
}

.json-actions {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  margin-top: 10px;
}

.nav-table :deep(.t-table) {
  background: transparent;
}

.table-foot {
  margin-top: 14px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
}

.muted {
  color: #566680;
  font-size: 12px;
}
.page-header,.json-actions,.card-title,.table-foot { flex-wrap: wrap; gap:10px }
</style>
