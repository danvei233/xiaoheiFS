<template>
  <div class="yc-stack">
    <div class="yc-notice">
      <InfoCircleIcon />
      密钥仅在创建时展示一次，请妥善保管，不要在客户端或公开代码中使用。
    </div>
    <section class="yc-card">
      <div class="yc-title">
        <h2>我的 API 密钥</h2>
        <t-button @click="ask('创建密钥')">
          <AddIcon />
          创建密钥
        </t-button>
      </div>
      <div class="yc-overflow" :aria-busy="loading">
        <table class="p-keys">
          <thead>
            <tr>
              <th>密钥名称</th>
              <th>AccessKey ID</th>
              <th>创建时间</th>
              <th>状态</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="key in rows" :key="key.id">
              <td>
                {{ key.name }}
                <small>ID {{ key.id }}</small>
              </td>
              <td>
                {{ key.akid }}
                <button class="yc-link" aria-label="复制 AccessKey ID" @click="copyText(key.akid)">
                  <CopyIcon />
                </button>
              </td>
              <td>
                {{ formatTime(key.created_at) }}
                <small>最近使用　{{ key.last_used_at ? formatTime(key.last_used_at) : "—" }}</small>
              </td>
              <td>
                <span class="yc-status" :class="key.status">
                  {{ key.status === "active" ? "已启用" : "已停用" }}
                </span>
              </td>
              <td>
                <button class="yc-link" @click="ask(key.status === 'active' ? '停用密钥' : '启用密钥', key)">
                  {{ key.status === "active" ? "停用" : "启用" }}
                </button>

                <button class="yc-link" @click="ask('删除密钥', key)">删除</button>
              </td>
            </tr>
          </tbody>
        </table>
        <p v-if="loading" class="yc-empty">正在加载…</p>
        <p v-else-if="failed" class="yc-empty">
          密钥加载失败　
          <button class="yc-link" @click="fetchData">重试</button>
        </p>
        <p v-else-if="!rows.length" class="yc-empty">暂无 API 密钥</p>
      </div>
      <t-pagination
        v-if="total > limit"
        :total="total"
        :current="page"
        :page-size="limit"
        :show-page-size="false"
        size="small"
        @current-change="changePage"
      />
    </section>
    <details class="yc-card">
      <summary>签名鉴权规范与 Node.js 示例</summary>
      <p>签名请求头为 X-AKID、X-Timestamp、X-Nonce 和 X-Signature，允许的时间偏差为 ±300 秒。</p>
      <pre>{{ signSnippet }}</pre>
    </details>
    <t-dialog
      :visible="!!action"
      :header="action"
      placement="center"
      :confirm-loading="saving"
      :close-on-overlay-click="!saving && !secret"
      :close-on-esc-keydown="!saving && !secret"
      :close-btn="!saving && !secret"
      :cancel-btn="secret ? null : { content: '取消', disabled: saving }"
      :confirm-btn="{
        content: secret ? '已保存' : '确定',
        disabled: action === '创建密钥' && !name.trim(),
        theme: action === '删除密钥' ? 'danger' : 'primary'
      }"
      @close="close"
      @confirm="save"
    >
      <div class="yc-form">
        <t-input
          v-if="action === '创建密钥'"
          v-model="name"
          placeholder="请输入密钥名称"
          :maxlength="64"
          @enter="save"
        />
        <template v-else-if="secret">
          <div>关闭后将无法再次查看此密钥，请立即复制并妥善保存。</div>
          <label>
            AccessKey ID
            <div class="key-copy">
              <t-input readonly :value="akid" />
              <t-button variant="outline" @click="copyText(akid)">复制 ID</t-button>
            </div>
          </label>
          <label>
            Key
            <div class="key-copy">
              <t-input readonly :value="secret" />
              <t-button @click="copyText(secret)">复制 Key</t-button>
            </div>
          </label>
        </template>
        <template v-else-if="target">
          确认{{ action }}「{{ target.name }}」吗？{{ action === "删除密钥" ? "删除后无法恢复。" : "" }}
        </template>
      </div>
    </t-dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from "vue";
import { AddIcon, InfoCircleIcon, CopyIcon } from "tdesign-icons-vue-next";
import { message } from "@/ui/feedback";
import { createUserApiKey, deleteUserApiKey, listUserApiKeys, updateUserApiKeyStatus } from "@/services/user";

const rows = ref([]);
const loading = ref(false);
const failed = ref(false);
const saving = ref(false);
const action = ref("");
const target = ref(null);
const name = ref("");
const akid = ref("");
const secret = ref("");
const page = ref(1);
const total = ref(0);
const limit = 20;

const signSnippet = computed(
  () => `import crypto from "crypto";

const method = "POST";
const path = "/api/v1/open/orders/instant/create";
const query = "";
const ts = new Date().toISOString(); // RFC3339
const nonce = crypto.randomUUID().replace(/-/g, "");
const body = JSON.stringify({
  items: [{ package_id: 1, system_id: 1, qty: 1 }]
});

const bodyHash = crypto.createHash("sha256").update(body).digest("hex");
const canonical = [method.toUpperCase(), path, query, ts, nonce, bodyHash].join("\\n");
const sig = crypto.createHmac("sha256", process.env.OPEN_KEY)
                .update(canonical)
                .digest("hex");`
);

const formatTime = (v) => {
  const d = new Date(v);
  if (Number.isNaN(d.getTime())) return String(v || "");
  return d.toLocaleString("zh-CN", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit"
  });
};

const fetchData = async () => {
  loading.value = true;
  failed.value = false;
  try {
    const { data } = await listUserApiKeys({ limit, offset: (page.value - 1) * limit });
    rows.value = data?.items || [];
    total.value = data?.total || rows.value.length;
  } catch {
    rows.value = [];
    failed.value = true;
  } finally {
    loading.value = false;
  }
};

const changePage = (next) => {
  if (loading.value) return;
  page.value = next;
  fetchData();
};

function ask(type, key = null) {
  action.value = type;
  target.value = key;
  name.value = "";
}

function close() {
  if (saving.value) return;
  action.value = "";
  target.value = null;
  akid.value = "";
  secret.value = "";
}

async function save() {
  if (saving.value || !action.value) return;
  if (secret.value) return close();
  if (!target.value && !name.value.trim()) return;
  saving.value = true;
  try {
    if (action.value === "创建密钥") {
      const { data } = await createUserApiKey({ name: name.value.trim(), scopes: [] });
      akid.value = data.item?.akid || "";
      secret.value = data.key || data.secret || "";
      action.value = secret.value ? "保存密钥" : "";
      if (!secret.value) message.error("未收到密钥，请停用新密钥后重新创建。");
      page.value = 1;
    } else {
      if (action.value === "删除密钥") {
        await deleteUserApiKey(target.value.id);
        if (rows.value.length === 1 && page.value > 1) page.value--;
        message.success("密钥已删除");
      } else {
        const status = target.value.status === "active" ? "disabled" : "active";
        await updateUserApiKeyStatus(target.value.id, { status });
        message.success(status === "active" ? "密钥已启用" : "密钥已停用");
      }
      action.value = "";
      target.value = null;
    }
    await fetchData();
  } catch {
    // The HTTP interceptor displays the error. Keep the dialog open for retry.
  } finally {
    saving.value = false;
  }
}

async function copyText(value) {
  try {
    await navigator.clipboard.writeText(value);
    message.success("已复制到剪贴板");
  } catch {
    message.warning("复制失败，请选中内容手动复制");
  }
}

onMounted(fetchData);
</script>

<style scoped>
.p-keys .yc-link + .yc-link {
  margin-left: 14px;
}
.p-keys small {
  display: block;
  font-size: 12px;
  color: #748098;
  font-weight: 400;
}
summary {
  cursor: pointer;
}
pre {
  overflow: auto;
  padding: 16px;
  background: #f5f7fa;
}
.key-copy {
  display: flex;
  gap: 8px;
}
.key-copy :deep(.t-input__wrap) {
  min-width: 0;
}
.key-copy :deep(.t-button) {
  flex: none;
}
</style>
