<template>
  <div class="page">
    <div class="page-header">
      <div>
        <div class="page-title">邮件与模板<InfoHint label="页面说明" text="SMTP 配置与模板管理" /></div>
      </div>
      <div class="page-header-actions">
        <t-button theme="primary" variant="base"  @click="save">保存配置</t-button>
      </div>
    </div>

    <t-card class="card">
      <t-form :data="form" reset-type="initial" label-align="top">
        <t-row :gutter="12">
          <t-col :span="6"><t-form-item name="smtp_host" label="SMTP Host"><t-input v-model="form.smtp_host" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="smtp_port" label="SMTP Port"><t-input v-model="form.smtp_port" /></t-form-item></t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="6"><t-form-item name="smtp_user" label="SMTP User"><t-input v-model="form.smtp_user" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="smtp_pass" label="SMTP Pass"><t-input type="password" v-model="form.smtp_pass" /></t-form-item></t-col>
        </t-row>
        <t-form-item name="smtp_from" label="SMTP From"><t-input v-model="form.smtp_from" /></t-form-item>
        <t-row :gutter="12">
          <t-col :span="6"><t-form-item name="smtp_enabled" label="启用 SMTP"><t-switch v-model="form.smtp_enabled" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="email_enabled" label="启用邮件"><t-switch v-model="form.email_enabled" /></t-form-item></t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="6"><t-form-item name="email_expire_enabled" label="到期提醒邮件"><t-switch v-model="form.email_expire_enabled" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="expire_reminder_days" label="到期提醒天数"><t-input-number v-model="form.expire_reminder_days" :min="0" :decimal-places="0" /></t-form-item></t-col>
        </t-row>
        <t-divider />
        <t-form-item label="SMTP 测试">
          <div class="test-row">
            <t-input v-model="smtpTestTo" placeholder="接收人邮箱" />
            <t-button theme="primary" variant="base"  @click="sendSmtpTest">测试发送</t-button>
          </div>
          <div class="subtle" style="margin-top: 6px">
            未启用模板时将发送默认文案；如有启用模板，将优先发送列表中的第一个启用模板。
          </div>
        </t-form-item>
      </t-form>
    </t-card>

    <t-card class="card" style="margin-top: 16px">
      <div class="page-header" style="margin-bottom: 12px">
        <div class="section-title">邮件模板</div>
        <t-button theme="primary" variant="base"  @click="openTemplate">新增模板</t-button>
      </div>
      <RecordTable :columns="columns" :data-source="templates" row-key="id" :pagination="false">
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'enabled'">
            <StatusLabel :color="record.enabled ? 'green' : 'red'">{{ record.enabled ? '启用' : '停用' }}</StatusLabel>
          </template>
          <template v-else-if="column.key === 'action'">
            <t-space>
              <t-button theme="default" variant="outline" size="small" @click="openTemplate(record)">编辑</t-button>
              <t-button theme="danger" variant="outline" size="small"  @click="removeTemplate(record)">删除</t-button>
            </t-space>
          </template>
        </template>
      </RecordTable>
    </t-card>

    <t-dialog v-model:visible="templateOpen" header="邮件模板" width="80vw" :style="{ maxWidth: '1000px' }" @confirm="saveTemplate">
      <t-form :data="templateForm" reset-type="initial" label-align="top">
        <div class="template-toolbar">
          <t-space>
            <t-select v-model="defaultTemplateKey" clearable placeholder="默认模板" style="width: 220px">
              <t-option :label="String(item.label)" v-for="item in defaultTemplateOptions" :key="item.key" :value="item.key">
                {{ item.label }}
              </t-option>
            </t-select>
            <t-button theme="default" variant="outline" @click="applyDefaultTemplate">填充默认</t-button>
          </t-space>
          <t-space>
            <t-button theme="default" variant="outline" @click="openPreview">预览</t-button>
            <t-button theme="primary" variant="text"  size="small" @click="openHelp">
              <template #icon><span style="font-size: 14px;">?</span></template>
              帮助
            </t-button>
          </t-space>
        </div>
        <t-row :gutter="12">
          <t-col :span="8"><t-form-item name="name" label="名称"><t-input v-model="templateForm.name" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="enabled" label="启用"><t-switch v-model="templateForm.enabled" /></t-form-item></t-col>
        </t-row>
        <t-form-item name="subject" label="主题"><t-input v-model="templateForm.subject" /></t-form-item>
        <t-form-item name="body" label="内容">
          <RichTextEditor v-model="templateForm.body" :height="400" />
        </t-form-item>
        <t-collapse :borderless="true">
          <t-collapse-panel key="vars" value="vars" header="模板变量与 Mock 数据">
            <NoticeBox theme="info" >
              <template #title>变量示例</template>
              <template #description>
                <div class="template-vars">
                  <div><code v-pre>{{ .site_name }}</code>：{{ mockData.site_name }}</div>
                  <div><code v-pre>{{ .code }}</code>：{{ mockData.code }}</div>
                  <div><code v-pre>{{ .user.id }}</code>：{{ mockData.user.id }}</div>
                  <div><code v-pre>{{ .user.username }}</code>：{{ mockData.user.username }}</div>
                  <div><code v-pre>{{ .user.email }}</code>：{{ mockData.user.email }}</div>
                  <div><code v-pre>{{ .user.qq }}</code>：{{ mockData.user.qq }}</div>
                  <div><code v-pre>{{ .order.no }}</code>：{{ mockData.order.no }}</div>
                  <div><code v-pre>{{ .vps.name }}</code>：{{ mockData.vps.name }}</div>
                  <div><code v-pre>{{ .vps.expire_at }}</code>：{{ mockData.vps.expire_at }}</div>
                  <div><code v-pre>{{ .message }}</code>：{{ mockData.message }}</div>
                </div>
              </template>
            </NoticeBox>
            <div style="margin-top: 12px">
              <div class="subtle">渲染数据：</div>
              <pre class="mock-data">{{ mockDataJson }}</pre>
            </div>
          </t-collapse-panel>
          <t-collapse-panel key="test" value="test" header="模板测试">
            <div class="test-row">
              <t-input v-model="templateTestTo" placeholder="test@example.com" />
              <t-button theme="primary" variant="base"  @click="sendTest">发送测试</t-button>
            </div>
            <div class="subtle" style="margin-top: 6px">测试会使用上方模板内容 + mock 数据渲染变量</div>
          </t-collapse-panel>
        </t-collapse>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="previewOpen" header="模板预览" width="80vw" :style="{ maxWidth: '760px' }" :footer="false">
      <div class="preview-block">
        <div class="preview-title">主题</div>
        <div class="preview-subject">{{ previewSubject }}</div>
      </div>
      <div class="preview-block">
        <div class="preview-title">正文</div>
        <iframe v-if="previewIsHtml" class="preview-body" title="邮件正文预览" sandbox="" :srcdoc="previewBody" />
        <pre v-else class="preview-text">{{ previewBody }}</pre>
      </div>
      <t-divider />
      <details><summary>示例数据</summary><pre class="mock-data">{{ mockDataJson }}</pre></details>
    </t-dialog>
  </div>
</template>

<script setup>
import InfoHint from '@/components/InfoHint.vue';
import { computed, onMounted, reactive, ref } from "vue";
import RichTextEditor from "@/components/RichTextEditor/RichTextEditor.vue";
import {
  listSettings,
  updateSetting,
  listEmailTemplates,
  upsertEmailTemplate,
  updateEmailTemplate,
  deleteEmailTemplate,
  getSmtpConfig,
  updateSmtpConfig,
  testSmtpConfig
} from "@/services/admin";
import { message, Modal } from "@/ui/feedback";

const form = reactive({
  smtp_host: "",
  smtp_port: "",
  smtp_user: "",
  smtp_pass: "",
  smtp_from: "",
  smtp_enabled: false,
  email_enabled: false,
  email_expire_enabled: false,
  expire_reminder_days: 7,
});

const templates = ref([]);
const templateOpen = ref(false);
const templateForm = reactive({ id: null, name: "", subject: "", body: "", enabled: true });
const templateTestTo = ref("");
const smtpTestTo = ref("");
const previewOpen = ref(false);
const previewSubject = ref("");
const previewBody = ref("");
const previewIsHtml = ref(false);
const defaultTemplateKey = ref(null);


const columns = [
  { title: "模板 ID", dataIndex: "id", key: "id" },
  { title: "名称", dataIndex: "name", key: "name" },
  { title: "主题", dataIndex: "subject", key: "subject" },
  { title: "启用", dataIndex: "enabled", key: "enabled" },
  { title: "操作", key: "action" }
];


const defaults = ref([]);
const defaultTemplateOptions = computed(() => defaults.value.map(item => ({
  key: item.name,
  label: item.subject.replace(/^【.*?】/, "")
})));

const mockData = reactive({
  site_name: "云控制台", code: "038216", token: "demo-reset-token",
  time: "", city: "上海", ip: "192.0.2.1", old_email: "old@example.com", new_email: "new@example.com",
  user: { id: 1001, username: "demo_user", email: "demo@example.com", qq: "123456" },
  order: { no: "ORD-20240501-0001" },
  vps: { name: "vps-001", expire_at: "2024-12-31" },
  message: "This is a mock message.",
  now: ""
});

const mockDataJson = computed(() => JSON.stringify(mockData, null, 2));

const refreshMockData = () => {
  mockData.now = new Date().toISOString();
  mockData.time = new Date().toLocaleString("zh-CN");
  mockData.vps.expire_at = new Date(Date.now() + 7 * 86400000).toLocaleString("zh-CN");
};

const isHtmlContent = (value) => /<\/?[a-z][\s\S]*>/i.test(String(value || ""));

const resolvePath = (obj, path) =>
  path.split(".").reduce((acc, key) => (acc && acc[key] !== undefined ? acc[key] : undefined), obj);

const renderWithMock = (input) => {
  if (!input) return "";
  const text = String(input);
  return text.replace(/{{\s*\.?([a-zA-Z0-9_.]+)\s*}}/g, (_match, key) => {
    const val = resolvePath(mockData, key);
    return val === undefined || val === null ? "" : String(val);
  });
};

const applyDefaultTemplate = () => {
  const match = defaults.value.find((item) => item.name === defaultTemplateKey.value);
  if (!match) {
    message.warning("请选择默认模板");
    return;
  }
  if (!templateForm.name) templateForm.name = match.name;
  templateForm.subject = match.subject;
  templateForm.body = match.body;
};

const openHelp = () => {
  Modal.info({
    title: "编辑器使用帮助",
    width: 600,
    content: `
      <div style="line-height: 1.8;">
        <h4>编辑模式切换</h4>
        <p>点击工具栏右上角的 <code>&lt;/&gt;</code> 按钮可在可视化模式和 HTML 源码模式之间切换。</p>

        <h4>插入模板变量</h4>
        <p>点击工具栏的 <code>插入变量</code> 按钮，从下拉菜单中选择要插入的变量（如 {{.user.username}}）。</p>

        <h4>模板变量保护</h4>
        <p>插入的变量会被自动保护，整体可删除但不可修改内容。变量会以渐变色背景显示。</p>

        <h4>快捷键</h4>
        <ul>
          <li><code>Ctrl+B</code> - 加粗</li>
          <li><code>Ctrl+I</code> - 斜体</li>
          <li><code>Ctrl+U</code> - 下划线</li>
          <li><code>Ctrl+Z</code> - 撤销</li>
          <li><code>Ctrl+Y</code> - 重做</li>
          <li><code>Ctrl+Shift+S</code> - 切换编辑模式</li>
          <li><code>Esc</code> - 退出全屏</li>
        </ul>

        <h4>右键菜单</h4>
        <p>在编辑器中右键可快速访问撤销、重做、剪切、复制、粘贴和清除格式等功能。</p>
      </div>
    `,
  });
};

const openPreview = () => {
  refreshMockData();
  previewSubject.value = renderWithMock(templateForm.subject) || "(无主题)";
  previewBody.value = renderWithMock(templateForm.body) || "(无内容)";
  previewIsHtml.value = isHtmlContent(previewBody.value);
  previewOpen.value = true;
};

const sendTest = async () => {
  if (!templateTestTo.value) {
    message.error("请输入测试收件人");
    return;
  }
  if (!templateForm.body) {
    message.error("模板内容不能为空");
    return;
  }
  refreshMockData();
  const variables = JSON.parse(JSON.stringify(mockData));
  await testSmtpConfig({
    to: templateTestTo.value,
    subject: templateForm.subject,
    body: templateForm.body,
    variables,
    html: isHtmlContent(templateForm.body)
  });
  message.success("已发送测试邮件");
};

const sendSmtpTest = async () => {
  if (!smtpTestTo.value) {
    message.error("请输入接收人邮箱");
    return;
  }
  refreshMockData();
  const variables = JSON.parse(JSON.stringify(mockData));
  const enabledTemplate = templates.value.find((item) => item.enabled ?? item.Enabled);
  if (enabledTemplate?.name || enabledTemplate?.Name) {
    await testSmtpConfig({
      to: smtpTestTo.value,
      template_name: enabledTemplate.name ?? enabledTemplate.Name,
      variables
    });
  } else {
    await testSmtpConfig({
      to: smtpTestTo.value,
      subject: "SMTP Test",
      body: "如果您收到此邮件，则说明邮箱成功配置！",
      variables,
      html: false
    });
  }
  message.success("测试邮件已发送");
};

const loadSettings = async () => {
  const [settingsRes, smtpRes] = await Promise.all([listSettings(), getSmtpConfig()]);
  const items = settingsRes.data?.items || [];
  const map = new Map(items.map((i) => [i.key ?? i.Key, i.value ?? i.Value ?? i.ValueJSON]));
  mockData.site_name = map.get("site_name") || "云控制台";
  const smtp = smtpRes.data || {};
  const smtpHost = smtp.host ?? map.get("smtp_host");
  const smtpPort = smtp.port ?? map.get("smtp_port");
  const smtpUser = smtp.user ?? map.get("smtp_user");
  const smtpPass = smtp.pass ?? map.get("smtp_pass");
  const smtpFrom = smtp.from ?? map.get("smtp_from");
  form.smtp_host = smtpHost || "";
  form.smtp_port = smtpPort || "";
  form.smtp_user = smtpUser || "";
  form.smtp_pass = smtpPass || "";
  form.smtp_from = smtpFrom || "";
  const settingSmtpEnabled = map.get("smtp_enabled") === "true" || map.get("smtp_enabled") === true;
  form.smtp_enabled = smtp.enabled !== undefined && smtp.enabled !== null ? smtp.enabled : settingSmtpEnabled;
  form.email_enabled = map.get("email_enabled") === "true" || map.get("email_enabled") === true;
  form.email_expire_enabled = map.get("email_expire_enabled") === "true" || map.get("email_expire_enabled") === true;
  form.expire_reminder_days = Number(map.get("expire_reminder_days") || 7);
};

const save = async () => {
  await updateSmtpConfig({
    host: form.smtp_host,
    port: form.smtp_port,
    user: form.smtp_user,
    pass: form.smtp_pass,
    from: form.smtp_from,
    enabled: form.smtp_enabled
  });
  await updateSetting({ key: "email_enabled", value: String(form.email_enabled) });
  await updateSetting({ key: "email_expire_enabled", value: String(form.email_expire_enabled) });
  await updateSetting({ key: "expire_reminder_days", value: String(form.expire_reminder_days) });
  message.success("已保存配置");
};

const loadTemplates = async () => {
  const res = await listEmailTemplates();
  templates.value = res.data?.items || [];
  defaults.value = res.data?.defaults || [];
};

const openTemplate = (record) => {
  if (record) {
    templateForm.id = record.id ?? record.ID ?? null;
    templateForm.name = record.name ?? record.Name ?? "";
    templateForm.subject = record.subject ?? record.Subject ?? "";
    templateForm.body = record.body ?? record.Body ?? record.content ?? record.Content ?? "";
    templateForm.enabled = record.enabled ?? record.Enabled ?? true;
  } else {
    Object.assign(templateForm, { id: null, name: "", subject: "", body: "", enabled: true });
  }
  defaultTemplateKey.value = defaults.value.find(t => t.name === templateForm.name)?.name || null;
  templateTestTo.value = "";

  templateOpen.value = true;
};

const saveTemplate = async () => {
  const payload = {
    name: templateForm.name,
    subject: templateForm.subject,
    body: templateForm.body,
    enabled: templateForm.enabled
  };
  if (templateForm.id) {
    await updateEmailTemplate(templateForm.id, payload);
  } else {
    await upsertEmailTemplate(payload);
  }
  message.success("模板已保存");
  templateOpen.value = false;
  loadTemplates();
};

const removeTemplate = (record) => {
  Modal.confirm({
    title: "确认删除该模板?",
    onOk: async () => {
      await deleteEmailTemplate(record.id);
      message.success("已删除");
      loadTemplates();
    }
  });
};

onMounted(() => {
  loadSettings();
  loadTemplates();
});
</script>

<style scoped>
.template-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  gap: 8px;
  flex-wrap: wrap;
}

.template-vars {
  display: grid;
  gap: 4px;
}

.test-row {
  display: flex;
  gap: 12px;
}

.test-row :deep(.t-input) {
  flex: 1;
}

.preview-block {
  margin-bottom: 16px;
}

.preview-title {
  font-weight: 600;
  margin-bottom: 6px;
}

.preview-subject {
  padding: 8px 12px;
  background: #f5f6f8;
  border-radius: 0;
}

.preview-body {
  width: 100%;
  height: min(540px, 56vh);
  border: 0;
  background: #fff;
}

.preview-text,
.mock-data {
  width: 100%;
  height: min(540px, 56vh);
  border: 0;
  background: #fff;
  white-space: pre-wrap;
}
</style>
