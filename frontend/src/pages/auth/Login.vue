<template>
  <AccessLayout :title="`欢迎登录${site.siteName}`" description="请使用本站账号登录，妥善保管登录凭证">
    <t-form
      reset-type="initial"
      :data="form"
      :label-width="0"
      @submit="({ validateResult }) => validateResult === true && onSubmit()"
    >
      <div class="access-switch">
        <button
          v-for="(label, mode) in { account: '账号登录', phone: '手机号登录' }"
          :key="mode"
          type="button"
          :class="{ chosen: loginMode === mode }"
          :aria-pressed="loginMode === mode"
          @click="loginMode = mode"
        >
          {{ label }}
        </button>
      </div>
      <t-form-item
        v-if="loginMode === 'account'"
        label="账号"
        name="username"
        :rules="[{ required: true, message: '请输入账号' }]"
      >
        <t-input
          v-model="form.username"
          placeholder="请输入用户名或邮箱"
          size="large"
          clearable
          name="username"
          aria-label="用户名或邮箱"
          autocomplete="username"
          :maxlength="INPUT_LIMITS.EMAIL"
        >
          <template #prefix-icon><UserIcon /></template>
        </t-input>
      </t-form-item>

      <t-form-item
        v-else
        label="手机号"
        name="phone"
        :rules="[
          { required: true, message: '请输入手机号' },
          { validator: validationRule(validatePhoneLogin), trigger: 'blur' }
        ]"
      >
        <t-input
          v-model="form.phone"
          placeholder="请输入手机号"
          type="tel"
          size="large"
          clearable
          name="phone"
          aria-label="手机号"
          autocomplete="tel"
          :maxlength="INPUT_LIMITS.PHONE"
        >
          <template #prefix-icon><MobileIcon /></template>
        </t-input>
      </t-form-item>

      <t-form-item label="密码" name="password" :rules="[{ required: true, message: '请输入密码' }]">
        <t-input
          type="password"
          v-model="form.password"
          placeholder="请输入密码"
          size="large"
          name="password"
          aria-label="密码"
          autocomplete="current-password"
          :maxlength="INPUT_LIMITS.PASSWORD"
        >
          <template #prefix-icon><LockOnIcon /></template>
        </t-input>
      </t-form-item>

      <t-form-item
        v-if="settings.login_captcha_enabled"
        :label="settings.captcha_provider === 'geetest' ? '行为验证码' : '图形验证码'"
        name="captcha_code"
        :rules="settings.captcha_provider === 'geetest' ? [] : [{ required: true, message: '请输入验证码' }]"
      >
        <div v-if="settings.captcha_provider !== 'geetest'" class="access-code">
          <t-input v-model="form.captcha_code" placeholder="请输入图形验证码" size="large" />
          <button type="button" class="captcha-img" aria-label="刷新验证码" @click="refreshCaptcha">
            <img v-if="captchaImage" :src="captchaImage" alt="图形验证码" />
            <span v-else>点击刷新</span>
          </button>
        </div>
        <div v-else class="access-code">
          <t-button
            theme="default"
            variant="outline"
            type="button"
            @click="verifyGeeTest"
            :disabled="!geetest.ready"
            :loading="geetest.loading"
            block
          >
            {{ geetest.passed ? "已通过验证，点击重试" : "点击完成极验验证" }}
          </t-button>
        </div>
      </t-form-item>

      <div class="access-links">
        <router-link to="/forgot-password">忘记密码？</router-link>
        <router-link v-if="settings.register_enabled !== false" to="/register">免费注册</router-link>
      </div>

      <TButton theme="primary" type="submit" block size="large" :loading="auth.loading">登录</TButton>
    </t-form>
  </AccessLayout>
</template>

<script setup>
import { UserIcon, MobileIcon, LockOnIcon } from "tdesign-icons-vue-next";
import { useSiteStore } from "@/stores/site";
import { validationRule } from "@/ui/contracts";
import AccessLayout from "@/components/AccessLayout.vue";
import { Button as TButton } from "tdesign-vue-next";
import { reactive, ref, onMounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import { message } from "@/ui/feedback";
import { useAuthStore } from "@/stores/auth";
import { getAuthSettings, getCaptcha } from "@/services/user";
import { INPUT_LIMITS } from "@/constants/inputLimits";

const form = reactive({
  username: "",
  phone: "",
  password: "",
  captcha_code: ""
});
const loginMode = ref("account");

const auth = useAuthStore();
const site = useSiteStore();
const router = useRouter();
const route = useRoute();

const settings = reactive({
  login_captcha_enabled: false,
  captcha_provider: "image"
});

const captchaId = ref("");
const captchaImage = ref("");
const geetest = reactive({
  widget: null,
  ready: false,
  loading: false,
  passed: false,
  lot_number: "",
  captcha_output: "",
  pass_token: "",
  gen_time: ""
});

const resetGeeTestResult = () => {
  geetest.passed = false;
  geetest.lot_number = "";
  geetest.captcha_output = "";
  geetest.pass_token = "";
  geetest.gen_time = "";
};

const ensureGeeTestScript = async () => {
  if (window.initGeetest4) return;
  await new Promise((resolve, reject) => {
    const existed = document.querySelector("script[data-geetest='gt4']");
    if (existed) {
      existed.addEventListener("load", resolve, { once: true });
      existed.addEventListener("error", reject, { once: true });
      return;
    }
    const script = document.createElement("script");
    script.src = "https://static.geetest.com/v4/gt4.js";
    script.async = true;
    script.defer = true;
    script.dataset.geetest = "gt4";
    script.onload = resolve;
    script.onerror = reject;
    document.head.appendChild(script);
  });
};

const initGeeTest = async (captchaID) => {
  resetGeeTestResult();
  geetest.ready = false;
  geetest.widget = null;
  if (!captchaID) return;
  await ensureGeeTestScript();
  await new Promise((resolve, reject) => {
    window.initGeetest4({ captchaId: captchaID, product: "bind", language: "zho" }, (captchaObj) => {
      geetest.widget = captchaObj;
      geetest.ready = true;
      captchaObj.onSuccess(() => {
        const result = captchaObj.getValidate ? captchaObj.getValidate() : null;
        geetest.lot_number = String(result?.lot_number || "");
        geetest.captcha_output = String(result?.captcha_output || "");
        geetest.pass_token = String(result?.pass_token || "");
        geetest.gen_time = String(result?.gen_time || "");
        geetest.passed = Boolean(
          geetest.lot_number && geetest.captcha_output && geetest.pass_token && geetest.gen_time
        );
      });
      captchaObj.onError(() => {
        resetGeeTestResult();
        message.error("极验初始化失败");
      });
      resolve(true);
    });
  }).catch(() => {
    message.error("极验脚本加载失败");
  });
};

const verifyGeeTest = async () => {
  if (!geetest.widget || !geetest.ready) {
    message.warning("极验尚未就绪，请稍后");
    return;
  }
  geetest.loading = true;
  try {
    resetGeeTestResult();
    geetest.widget.showCaptcha();
  } finally {
    geetest.loading = false;
  }
};

const refreshCaptcha = async () => {
  if (!settings.login_captcha_enabled) return;
  form.captcha_code = "";
  const res = await getCaptcha();
  const provider = String(res.data?.captcha_provider || settings.captcha_provider || "image").toLowerCase();
  settings.captcha_provider = provider === "geetest" ? "geetest" : "image";
  captchaId.value = String(res.data?.captcha_id || "");
  if (settings.captcha_provider === "geetest") {
    captchaImage.value = "";
    await initGeeTest(captchaId.value);
    return;
  }
  const base64 = String(res.data?.image_base64 || "");
  captchaImage.value = base64 ? `data:image/png;base64,${base64}` : "";
  resetGeeTestResult();
};

const loadSettings = async () => {
  try {
    const res = await getAuthSettings();
    Object.assign(settings, res.data || {});
  } catch (error) {
    console.error("Failed to fetch auth settings:", error);
  } finally {
    refreshCaptcha();
  }
};

const validatePhoneLogin = () => {
  const value = String(form.phone || "").trim();
  if (!value) return Promise.resolve();
  if (!/^[0-9+\-\s]{6,20}$/.test(value)) return Promise.reject("请输入有效手机号");
  return Promise.resolve();
};

const onSubmit = async () => {
  try {
    const loginAccount =
      loginMode.value === "phone" ? String(form.phone || "").trim() : String(form.username || "").trim();
    if (loginMode.value === "phone") {
      if (loginAccount.length > INPUT_LIMITS.PHONE) {
        message.error(`手机号长度不能超过 ${INPUT_LIMITS.PHONE} 个字符`);
        return;
      }
    } else {
      if (loginAccount.length > INPUT_LIMITS.EMAIL) {
        message.error(`账号长度不能超过 ${INPUT_LIMITS.EMAIL} 个字符`);
        return;
      }
    }
    if (String(form.password || "").length > INPUT_LIMITS.PASSWORD) {
      message.error(`密码长度不能超过 ${INPUT_LIMITS.PASSWORD} 个字符`);
      return;
    }
    if (settings.login_captcha_enabled && settings.captcha_provider === "geetest" && !geetest.passed) {
      message.warning("请先完成极验验证");
      return;
    }
    const token = await auth.login({
      username: loginAccount,
      password: form.password,
      captcha_id: captchaId.value,
      captcha_code: form.captcha_code,
      lot_number: geetest.lot_number,
      captcha_output: geetest.captcha_output,
      pass_token: geetest.pass_token,
      gen_time: geetest.gen_time
    });
    if (!token) {
      message.error("登录失败");
      await refreshCaptcha();
      return;
    }
    await auth.fetchMe();
    message.success("登录成功");
    const target = String(route.query.redirect || "");
    router.replace(/^\/console(?:[/?#]|$)/.test(target) && !target.includes("\\") ? target : "/console");
  } catch (error) {
    const msg = error?.response?.data?.error || error?.response?.data?.message || error?.message || "登录失败";
    message.error(msg);
    if (settings.login_captcha_enabled) {
      refreshCaptcha();
    }
  }
};

onMounted(() => {
  loadSettings();
});
</script>
