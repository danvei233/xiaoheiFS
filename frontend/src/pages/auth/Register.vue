<template>
  <AccessLayout :title="`注册${site.siteName}账号`" :description="passwordHint">
    <NoticeBox v-if="!settings.register_enabled" theme="warning" title="当前已关闭注册" />
    <t-form
      reset-type="initial"
      :data="form"
      :label-width="0"
      @submit="({ validateResult }) => validateResult === true && onSubmit()"
      class="register-form"
    >
      <div class="access-switch" v-if="showChannelTabs">
        <button
          v-for="(label, channel) in { email: '邮箱注册', sms: '手机号注册' }"
          :key="channel"
          type="button"
          :class="{ chosen: verifyChannel === channel }"
          :aria-pressed="verifyChannel === channel"
          @click="verifyChannel = channel"
        >
          {{ label }}
        </button>
      </div>
      <t-form-item
        label="用户名"
        name="username"
        :rules="[{ required: isRequired('username'), message: '请输入用户名' }]"
      >
        <t-input
          v-model="form.username"
          name="username"
          aria-label="用户名"
          autocomplete="username"
          :maxlength="INPUT_LIMITS.USERNAME"
          placeholder="请输入用户名"
          size="large"
        >
          <template #prefixIcon>
            <UserOutlined />
          </template>
        </t-input>
      </t-form-item>
      <t-form-item
        v-if="showEmailField"
        :label="requireEmail ? '邮箱' : '邮箱（选填）'"
        name="email"
        :rules="[{ required: requireEmail, message: '请输入邮箱' }]"
      >
        <t-input
          v-model="form.email"
          name="email"
          aria-label="邮箱"
          autocomplete="email"
          :maxlength="INPUT_LIMITS.EMAIL"
          :placeholder="requireEmail ? '请输入邮箱地址' : '请输入邮箱地址（选填）'"
          size="large"
        >
          <template #prefixIcon>
            <MailOutlined />
          </template>
        </t-input>
      </t-form-item>
      <t-form-item
        v-if="showField('qq')"
        label="QQ"
        name="qq"
        :rules="[{ required: isRequired('qq'), message: '请输入QQ' }]"
      >
        <t-input
          v-model="form.qq"
          name="qq"
          aria-label="QQ 号码"
          autocomplete="off"
          :maxlength="INPUT_LIMITS.QQ"
          :placeholder="isRequired('qq') ? '请输入 QQ 号' : '请输入 QQ 号（选填）'"
          size="large"
        >
          <template #prefixIcon>
            <QqOutlined />
          </template>
        </t-input>
      </t-form-item>
      <t-form-item
        v-if="showPhoneField"
        label="手机号"
        name="phone"
        :rules="[{ required: isRequired('phone') || verifyChannel === 'sms', message: '请输入手机号' }]"
      >
        <t-input
          v-model="form.phone"
          name="phone"
          aria-label="手机号"
          autocomplete="tel"
          :maxlength="INPUT_LIMITS.PHONE"
          placeholder="请输入手机号"
          size="large"
        >
          <template #prefixIcon>
            <PhoneOutlined />
          </template>
        </t-input>
      </t-form-item>
      <t-form-item
        label="密码"
        name="password"
        :rules="[{ required: isRequired('password'), message: '请输入密码' }]"
      >
        <t-input
          type="password"
          v-model="form.password"
          name="password"
          aria-label="登录密码"
          autocomplete="new-password"
          :maxlength="INPUT_LIMITS.PASSWORD"
          placeholder="请设置登录密码"
          size="large"
        >
          <template #prefixIcon>
            <LockOutlined />
          </template>
        </t-input>
      </t-form-item>
      <t-form-item
        v-if="settings.register_captcha_enabled"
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
      <t-form-item
        v-if="verifyChannels.length > 0"
        :label="verifyChannel === 'email' ? '邮箱验证码' : '短信验证码'"
        name="verify_code"
        :rules="[{ required: true, message: '请输入验证码' }]"
      >
        <div class="access-code">
          <t-input
            v-model="form.verify_code"
            :placeholder="verifyChannel === 'email' ? '邮箱验证码' : '短信验证码'"
            autocomplete="one-time-code"
            size="large"
          />
          <t-button
            theme="default"
            variant="outline"
            :disabled="sendCooling || !canSendCode"
            type="button"
            @click="sendCode"
            size="large"
            class="verify-btn"
          >
            {{ sendCooling ? `${sendCount}s` : "获取验证码" }}
          </t-button>
        </div>
      </t-form-item>
      <TButton
        theme="primary"
        type="submit"
        block
        :loading="loading"
        size="large"
        class="submit-btn"
        :disabled="!settings.register_enabled"
      >
        立即注册
      </TButton>
    </t-form>
    <router-link to="/login" class="access-direct">返回登录</router-link>
  </AccessLayout>
</template>

<script setup>
import { useSiteStore } from "@/stores/site";
import AccessLayout from "@/components/AccessLayout.vue";
import { Button as TButton } from "tdesign-vue-next";
import { reactive, ref, onMounted, onBeforeUnmount, computed, watch } from "vue";
import { message } from "@/ui/feedback";
import {
  UserIcon as UserOutlined,
  MailIcon as MailOutlined,
  LockOnIcon as LockOutlined,
  CallIcon as PhoneOutlined,
  LogoQqIcon as QqOutlined
} from "tdesign-icons-vue-next";
import { getCaptcha, userRegister, getAuthSettings, requestRegisterCode } from "@/services/user";
import { useRouter } from "vue-router";
import { INPUT_LIMITS } from "@/constants/inputLimits";

const router = useRouter();
const site = useSiteStore();

const loading = ref(false);
const captchaId = ref("");
const captchaImage = ref("");
const sendCooling = ref(false);
const sendCount = ref(60);
let sendTimer;

const form = reactive({
  username: "",
  email: "",
  qq: "",
  phone: "",
  password: "",
  captcha_code: "",
  verify_code: ""
});

const settings = reactive({
  register_enabled: true,
  register_required_fields: ["username", "password"],
  register_email_required: true,
  register_verify_type: "none",
  register_verify_channels: [],
  register_captcha_enabled: true,
  captcha_provider: "image"
});
const passwordHint = computed(() => {
  const types = [
    settings.password_require_upper && "大写字母",
    settings.password_require_lower && "小写字母",
    settings.password_require_number && "数字",
    settings.password_require_symbol && "特殊字符"
  ].filter(Boolean);
  const length = settings.password_min_len;
  if (!length) return "请设置安全的登录密码";
  return `密码至少 ${length} 位${types.length ? "，需含" + types.join("、") : ""}`;
});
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
const verifyChannels = computed(() => {
  let list = Array.isArray(settings.register_verify_channels) ? [...settings.register_verify_channels] : [];
  if (list.length === 0 && (settings.register_verify_type === "email" || settings.register_verify_type === "sms")) {
    list = [settings.register_verify_type];
  }
  return list;
});
const verifyChannel = ref("email");
const showChannelTabs = computed(
  () => verifyChannels.value.includes("email") && verifyChannels.value.includes("sms")
);

const requiredSet = computed(
  () => new Set((settings.register_required_fields || []).map((v) => String(v).toLowerCase()))
);
const isRequired = (field) => requiredSet.value.has(String(field).toLowerCase());
const showField = (field) => isRequired(field) || field === "qq";
const showEmailField = computed(() => verifyChannel.value === "email");
const requireEmail = computed(
  () => showEmailField.value && (settings.register_email_required || verifyChannels.value.includes("email"))
);
const showPhoneField = computed(() => verifyChannel.value === "sms" || isRequired("phone"));

const canSendCode = computed(() => {
  if (verifyChannel.value === "email") {
    return String(form.email || "").trim().length > 0;
  }
  if (verifyChannel.value === "sms") {
    return String(form.phone || "").trim().length > 0;
  }
  return false;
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
  await new Promise((resolve) => {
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
  if (!settings.register_captcha_enabled) return;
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
    if (verifyChannels.value.length > 0 && !verifyChannels.value.includes(verifyChannel.value)) {
      verifyChannel.value = verifyChannels.value[0];
    }
  } catch (error) {
    console.error("Failed to fetch auth settings:", error);
  } finally {
    refreshCaptcha();
  }
};

watch(verifyChannel, () => {
  form.verify_code = "";
});

const sendCode = async () => {
  if (!canSendCode.value || sendCooling.value) return;
  if (settings.register_captcha_enabled && settings.captcha_provider === "geetest" && !geetest.passed) {
    message.warning("请先完成极验验证");
    return;
  }
  sendCooling.value = true;
  sendCount.value = 60;
  try {
    await requestRegisterCode({
      channel: verifyChannel.value,
      email: verifyChannel.value === "email" ? form.email : "",
      phone: verifyChannel.value === "sms" ? form.phone : "",
      captcha_id: captchaId.value,
      captcha_code: form.captcha_code,
      lot_number: geetest.lot_number,
      captcha_output: geetest.captcha_output,
      pass_token: geetest.pass_token,
      gen_time: geetest.gen_time
    });
    message.success("验证码已发送");
    form.captcha_code = "";
    await refreshCaptcha();
    sendTimer = setInterval(() => {
      sendCount.value -= 1;
      if (sendCount.value <= 0) {
        clearInterval(sendTimer);
        sendTimer = null;
        sendCooling.value = false;
      }
    }, 1000);
  } catch (error) {
    message.error("发送失败，请稍后重试");
    sendCooling.value = false;
    await refreshCaptcha();
  }
};

const onSubmit = async () => {
  loading.value = true;
  try {
    if (!settings.register_enabled) {
      message.warning("当前已关闭注册");
      return;
    }
    if (String(form.username || "").length > INPUT_LIMITS.USERNAME) {
      message.error(`用户名长度不能超过 ${INPUT_LIMITS.USERNAME} 个字符`);
      return;
    }
    if (String(form.email || "").length > INPUT_LIMITS.EMAIL) {
      message.error(`邮箱长度不能超过 ${INPUT_LIMITS.EMAIL} 个字符`);
      return;
    }
    if (String(form.qq || "").length > INPUT_LIMITS.QQ) {
      message.error(`QQ 长度不能超过 ${INPUT_LIMITS.QQ} 个字符`);
      return;
    }
    if (String(form.phone || "").length > INPUT_LIMITS.PHONE) {
      message.error(`手机号长度不能超过 ${INPUT_LIMITS.PHONE} 个字符`);
      return;
    }
    if (String(form.password || "").length > INPUT_LIMITS.PASSWORD) {
      message.error(`密码长度不能超过 ${INPUT_LIMITS.PASSWORD} 个字符`);
      return;
    }
    if (settings.register_captcha_enabled && settings.captcha_provider === "geetest" && !geetest.passed) {
      message.warning("请先完成极验验证");
      return;
    }
    await userRegister({
      username: form.username,
      email: verifyChannel.value === "email" ? form.email : "",
      qq: form.qq,
      phone: showPhoneField.value ? form.phone : "",
      password: form.password,
      verify_channel: verifyChannel.value,
      captcha_id: captchaId.value,
      captcha_code: form.captcha_code,
      lot_number: geetest.lot_number,
      captcha_output: geetest.captcha_output,
      pass_token: geetest.pass_token,
      gen_time: geetest.gen_time,
      verify_code: form.verify_code
    });
    message.success("注册成功，请登录");
    router.replace("/login");
  } catch {
    form.captcha_code = "";
    await refreshCaptcha();
  } finally {
    loading.value = false;
  }
};

onMounted(loadSettings);
onBeforeUnmount(() => clearInterval(sendTimer));
</script>
