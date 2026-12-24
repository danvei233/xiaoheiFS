<template>
  <div class="captcha-settings-page">
    <div class="page-header">
      <div>
        <div class="page-kicker">SECURITY</div>
        <h1 class="page-title">验证码设置<InfoHint label="页面说明" text="独立管理登录/注册验证码与极验方案。" /></h1>
      </div>
      <t-button theme="primary" variant="base"  :loading="saving" @click="handleSave">保存设置</t-button>
    </div>

    <t-row :gutter="[18, 18]">
      <t-col :xs="12" :lg="6">
        <t-card :bordered="false" class="section-card">
          <div class="section-title">基础开关</div>
          <t-form :data="form" reset-type="initial" label-align="top">
            <t-form-item name="register_captcha_enabled" label="注册启用验证码">
              <t-switch v-model="form.register_captcha_enabled" />
            </t-form-item>
            <t-form-item name="login_captcha_enabled" label="登录启用验证码">
              <t-switch v-model="form.login_captcha_enabled" />
            </t-form-item>
            <t-form-item name="auth_captcha_provider" label="验证码方案">
              <t-radio-group v-model="form.auth_captcha_provider">
                <t-radio value="image">图形验证码</t-radio>
                <t-radio value="geetest">极验（GeeTest）</t-radio>
              </t-radio-group>
            </t-form-item>
            <NoticeBox theme="info"  title="切换到极验后，登录/注册会改为极验行为验证。" />
          </t-form>
        </t-card>
      </t-col>

      <t-col :xs="12" :lg="6">
        <t-card :bordered="false" class="section-card">
          <div class="section-title">图形验证码参数</div>
          <t-form :data="form" reset-type="initial" label-align="top">
            <t-row :gutter="12">
              <t-col :span="6">
                <t-form-item name="auth_captcha_code_len" label="长度">
                  <t-input-number v-model="form.auth_captcha_code_len" :min="4" :max="12" style="width: 100%" />
                </t-form-item>
              </t-col>
              <t-col :span="6">
                <t-form-item name="auth_captcha_code_complexity" label="复杂度">
                  <t-select v-model="form.auth_captcha_code_complexity" :options="codeComplexityOptions" />
                </t-form-item>
              </t-col>
            </t-row>
          </t-form>
        </t-card>

        <t-card :bordered="false" class="section-card">
          <div class="section-title">极验参数</div>
          <t-form :data="form" reset-type="initial" label-align="top">
            <t-form-item name="auth_geetest_captcha_id" label="Captcha ID">
              <t-input v-model="form.auth_geetest_captcha_id" placeholder="请输入极验 captcha_id" />
            </t-form-item>
            <t-form-item name="auth_geetest_captcha_key" label="Captcha Key">
              <t-input type="password" v-model="form.auth_geetest_captcha_key" placeholder="请输入极验 captcha_key" />
            </t-form-item>
            <t-form-item name="auth_geetest_api_server" label="API Server">
              <t-input v-model="form.auth_geetest_api_server" placeholder="https://gcaptcha4.geetest.com" />
            </t-form-item>
          </t-form>
        </t-card>
      </t-col>
    </t-row>
  </div>
</template>

<script setup lang="ts">
import InfoHint from '@/components/InfoHint.vue';
import { onMounted, reactive, ref } from "vue";
import { message } from "@/ui/feedback";
import { listSettings, updateSetting } from "@/services/admin";

const saving = ref(false);

const form = reactive({
  register_captcha_enabled: true,
  login_captcha_enabled: false,
  auth_captcha_provider: "image",
  auth_captcha_code_len: 5,
  auth_captcha_code_complexity: "alnum",
  auth_geetest_captcha_id: "",
  auth_geetest_captcha_key: "",
  auth_geetest_api_server: "https://gcaptcha4.geetest.com"
});

const codeComplexityOptions = [
  { label: "纯数字", value: "digits" },
  { label: "纯字母(大写)", value: "letters" },
  { label: "字母+数字", value: "alnum" }
];

const parseBool = (value: unknown, def = false) => {
  if (value === undefined || value === null || value === "") return def;
  return value === true || value === "true" || value === "1" || value === 1;
};

const parseIntValue = (value: unknown, def = 0) => {
  if (value === undefined || value === null || value === "") return def;
  const n = Number(value);
  return Number.isFinite(n) ? Math.floor(n) : def;
};

const normalizeComplexity = (value: unknown, def: "digits" | "letters" | "alnum") => {
  const v = String(value || "").trim().toLowerCase();
  if (v === "digits" || v === "letters" || v === "alnum") return v as "digits" | "letters" | "alnum";
  return def;
};

const normalizeProvider = (value: unknown) => {
  const v = String(value || "").trim().toLowerCase();
  return v === "geetest" ? "geetest" : "image";
};

const fetchData = async () => {
  try {
    const res = await listSettings();
    const items = res.data?.items || [];
    const map = new Map<string, unknown>();
    items.forEach((item: any) => {
      map.set(item.key, item.value_json ?? item.value ?? "");
    });
    form.register_captcha_enabled = parseBool(map.get("auth_register_captcha_enabled"), true);
    form.login_captcha_enabled = parseBool(map.get("auth_login_captcha_enabled"), false);
    form.auth_captcha_provider = normalizeProvider(map.get("auth_captcha_provider"));
    form.auth_captcha_code_len = parseIntValue(map.get("auth_captcha_code_len"), 5);
    form.auth_captcha_code_complexity = normalizeComplexity(map.get("auth_captcha_code_complexity"), "alnum");
    form.auth_geetest_captcha_id = String(map.get("auth_geetest_captcha_id") || "");
    form.auth_geetest_captcha_key = String(map.get("auth_geetest_captcha_key") || "");
    form.auth_geetest_api_server = String(map.get("auth_geetest_api_server") || "https://gcaptcha4.geetest.com");
  } catch (error) {
    console.error("Failed to fetch captcha settings:", error);
  }
};

const handleSave = async () => {
  saving.value = true;
  try {
    const items = [
      { key: "auth_register_captcha_enabled", value: form.register_captcha_enabled ? "true" : "false" },
      { key: "auth_login_captcha_enabled", value: form.login_captcha_enabled ? "true" : "false" },
      { key: "auth_captcha_provider", value: normalizeProvider(form.auth_captcha_provider) },
      { key: "auth_captcha_code_len", value: String(form.auth_captcha_code_len || 5) },
      { key: "auth_captcha_code_complexity", value: normalizeComplexity(form.auth_captcha_code_complexity, "alnum") },
      { key: "auth_geetest_captcha_id", value: String(form.auth_geetest_captcha_id || "").trim() },
      { key: "auth_geetest_captcha_key", value: String(form.auth_geetest_captcha_key || "").trim() },
      { key: "auth_geetest_api_server", value: String(form.auth_geetest_api_server || "https://gcaptcha4.geetest.com").trim() }
    ];
    await updateSetting({ items });
    message.success("保存成功");
  } catch (error: any) {
    message.error(error?.response?.data?.error || "保存失败");
  } finally {
    saving.value = false;
  }
};

onMounted(fetchData);
</script>

<style scoped>
.captcha-settings-page {
  padding: 24px;
  background: radial-gradient(circle at top left, rgba(14, 165, 233, 0.08), transparent 45%);
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;
}

.page-kicker {
  text-transform: uppercase;
  font-size: 12px;
  letter-spacing: 0.18em;
  color: rgba(15, 23, 42, 0.45);
}

.page-title {
  margin: 4px 0;
  font-size: 22px;
  font-weight: 700;
}

.page-subtitle {
  margin: 0;
  color: rgba(15, 23, 42, 0.55);
}

.section-card {
  border-radius: 0;
  box-shadow: 0 12px 30px rgba(15, 23, 42, 0.08);
  padding: 6px 6px 10px;
}

.section-card + .section-card {
  margin-top: 18px;
}

.section-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 12px;
}
</style>
