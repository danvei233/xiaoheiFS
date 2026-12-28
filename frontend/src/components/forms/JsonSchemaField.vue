<template>
  <template v-if="isObject">
    <t-card size="small" class="object-card">
      <template #title>
        <div class="object-title">
          <span>{{ title }}</span>
          <span v-if="description" class="object-desc">{{ description }}</span>
        </div>
      </template>
      <div class="object-grid">
        <JsonSchemaField
          v-for="key in orderedKeys"
          :key="key"
          :schema="schema.properties[key]"
          :path="[...path, key]"
          :model="model"
          :required="requiredKeys.includes(key)"
          :ui="ui?.[key]"
        />
      </div>
    </t-card>
  </template>

  <template v-else>
    <t-form-item :name="path.join('.')" :label="title" :required-mark="required" :help="description" class="field-item">
      <NodeImageFilter v-if="path.length === 1 && path[0] === 'image_nodes' && schema.type === 'string' && schema.title === '按节点筛选系统镜像'" :value="value" @change="setValue" />
      <div v-else-if="schema['x-confirm-for']" class="risk-confirm">
        <div class="risk-statement">{{ schema['x-confirm-text'] }}</div>
        <t-textarea
          :aria-label="title"
          :value="value || ''"
          :autosize="{ minRows: 2, maxRows: 5 }"
          placeholder="请逐字输入上方声明，包含标点"
          :status="value && value !== schema['x-confirm-text'] ? 'error' : 'default'"
          @change="(v: string) => setValue(v)"
        />
        <span aria-live="polite" :class="{ matched: value === schema['x-confirm-text'] }">
          {{ value === schema['x-confirm-text'] ? '声明已匹配' : '完整匹配后才能保存，空格和换行也会影响校验。' }}
        </span>
      </div>
      <t-select
        v-else-if="hasEnum"
        :value="value"
        @change="(v:any)=>setValue(v)"
        clearable
        :placeholder="placeholder"
      >
        <t-option :label="String(enumLabel(idx, opt))" v-for="(opt, idx) in schema.enum" :key="String(opt)" :value="opt">
          {{ enumLabel(idx, opt) }}
        </t-option>
      </t-select>

      <t-switch
        v-else-if="isBoolean"
        :value="Boolean(value)"
        @change="(v:boolean)=>setValue(v)"
      />

      <t-input-number
        v-else-if="isNumber"
        :value="value"
        @change="(v:any)=>setValue(v)"
        style="width: 100%"
        :placeholder="placeholder"
      />

      <t-textarea
        v-else-if="schema.type === 'object' && !schema.properties"
        :value="typeof value === 'string' ? value : JSON.stringify(value ?? {}, null, 2)"
        :autosize="{ minRows: 2, maxRows: 8 }"
        placeholder="请输入 JSON 对象"
        @change="(text: string) => setValue(text)"
      />

      <t-input
        v-else
        :value="value"
        @change="(v:string)=>setValue(v)"
        :type="isSecret ? 'password' : 'text'"
        :placeholder="placeholder"
        autocomplete="off"
      />
    </t-form-item>
  </template>
</template>

<script setup lang="ts">
import NodeImageFilter from "./NodeImageFilter.vue";
import { computed } from "vue";

const props = defineProps<{
  schema: any;
  path: string[];
  model: Record<string, any>;
  required?: boolean;
  ui?: any;
}>();

const title = computed(() => String(props.schema?.title || props.path[props.path.length - 1] || ""));
const description = computed(() => String(props.schema?.description || ""));

const requiredKeys = computed(() => (Array.isArray(props.schema?.required) ? props.schema.required.map(String) : []));
const orderedKeys = computed(() => {
  const keys = Object.keys(props.schema?.properties || {});
  const uiOrder: any[] = props.ui?.["ui:order"] || props.schema?.["ui:order"] || [];
  if (!Array.isArray(uiOrder) || uiOrder.length === 0) return keys;
  const out: string[] = [];
  for (const it of uiOrder) {
    if (it === "*") {
      for (const k of keys) if (!out.includes(k)) out.push(k);
      continue;
    }
    const k = String(it);
    if (keys.includes(k) && !out.includes(k)) out.push(k);
  }
  for (const k of keys) if (!out.includes(k)) out.push(k);
  return out;
});

const isObject = computed(() => String(props.schema?.type || "") === "object" && !!props.schema?.properties);
const hasEnum = computed(() => Array.isArray(props.schema?.enum) && props.schema.enum.length > 0);
const isBoolean = computed(() => String(props.schema?.type || "") === "boolean");
const isNumber = computed(() => ["number", "integer"].includes(String(props.schema?.type || "")));
const isSecret = computed(() => {
  const format = String(props.schema?.format || "").trim().toLowerCase();
  if (format === "password") return true;
  if (props.schema?.["x-secret"] === true) return true;
  return false;
});

const placeholder = computed(() => {
  if (isSecret.value) return "留空表示不修改";
  return String(props.schema?.placeholder || props.schema?.description || "");
});

const getPathValue = (root: any, path: string[]) => {
  let cur = root;
  for (const key of path) {
    if (cur == null || typeof cur !== "object") return undefined;
    cur = cur[key];
  }
  return cur;
};

const setPathValue = (root: any, path: string[], v: any) => {
  if (!root || typeof root !== "object") return;
  let cur = root;
  for (let i = 0; i < path.length - 1; i++) {
    const key = path[i];
    if (cur[key] == null || typeof cur[key] !== "object") cur[key] = {};
    cur = cur[key];
  }
  cur[path[path.length - 1]] = v;
};

const value = computed(() => getPathValue(props.model, props.path));

const setValue = (v: any) => {
  // Keep empty-string for secrets so the backend can preserve old values ("留空表示不修改").
  if (isSecret.value && (v === undefined || v === null)) v = "";
  setPathValue(props.model, props.path, v);
};

const enumLabel = (idx: number, opt: any) => {
  const names = Array.isArray(props.schema?.enumNames) ? props.schema.enumNames : [];
  const title = names[idx];
  if (title != null && String(title).trim() !== "") return String(title);
  return String(opt);
};
</script>

<style scoped>
.risk-confirm { width: 100%; display: grid; gap: 8px; font-size: 12px; color: var(--td-text-color-secondary); }
.risk-statement { border-left: 3px solid var(--td-warning-color); background: var(--td-warning-color-1); padding: 10px 12px; font-size: 14px; line-height: 1.6; color: var(--td-text-color-primary); }
.risk-confirm .matched { color: var(--td-success-color); }
.object-card {
  border-radius: 10px;
  border: 1px solid rgba(0, 0, 0, 0.06);
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.94), rgba(255, 255, 255, 0.9));
}
.object-title {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.object-desc {
  font-size: 12px;
  color: rgba(0, 0, 0, 0.45);
}
.object-grid {
  display: grid;
  grid-template-columns: 1fr;
  gap: 8px;
}
.field-item :deep(.t-form__label > label) {
  font-weight: 600;
}
</style>
