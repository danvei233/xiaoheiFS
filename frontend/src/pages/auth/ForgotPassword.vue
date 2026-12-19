<template>
  <AccessLayout title="重置登录密码" description="请先验证账号身份，再设置新密码">
    <t-steps readonly :current="step - 1" size="small">
      <t-step-item title="账号" />
      <t-step-item title="验证" />
      <t-step-item title="新密码" />
    </t-steps>

    <div v-if="step === 1">
      <t-form
        reset-type="initial"
        ref="step1Ref"
        :label-width="0"
        :data="step1Form"
        :rules="step1Rules"
        @submit="({ validateResult }) => validateResult === true && loadOptions()"
      >
        <t-form-item label="账户名/邮箱/手机号" name="account">
          <t-input
            v-model="step1Form.account"
            placeholder="请输入用户名、邮箱或手机号"
            autocomplete="username"
            clearable
            size="large"
            :maxlength="INPUT_LIMITS.EMAIL"
          >
            <template #prefix-icon><UserIcon /></template>
          </t-input>
        </t-form-item>
        <TButton theme="primary" type="submit" :loading="loading" block>下一步</TButton>
      </t-form>
    </div>

    <div v-else-if="step === 2">
      <t-form
        reset-type="initial"
        ref="step2Ref"
        :label-width="0"
        :data="step2Form"
        :rules="step2Rules"
        @submit="({ validateResult }) => validateResult === true && verifyCode()"
      >
        <t-form-item label="重置方式">
          <t-radio-group v-model="step2Form.channel">
            <t-radio v-for="item in channels" :key="item" :value="item">
              {{ item === "email" ? "邮箱" : "手机号" }}
            </t-radio>
          </t-radio-group>
        </t-form-item>
        <NoticeBox
          v-if="step2Form.channel === 'sms' && smsRequiresPhoneFull"
          theme="info"
          :title="`您的手机号是${maskedPhone || '已绑定号码'}，请补全后发送验证码`"
        />
        <t-form-item
          v-if="step2Form.channel === 'sms' && smsRequiresPhoneFull"
          label="完整手机号（用于校验）"
          name="phone_full"
        >
          <t-input v-model="step2Form.phone_full" placeholder="请输入完整手机号" :maxlength="INPUT_LIMITS.PHONE" />
        </t-form-item>
        <t-form-item label="验证码" name="code">
          <div class="access-code">
            <t-input
              v-model="step2Form.code"
              size="large"
              placeholder="验证码"
              autocomplete="one-time-code"
              :maxlength="12"
            />
            <t-button type="button" variant="outline" @click="sendCode" :loading="sending">{{ sendText }}</t-button>
          </div>
        </t-form-item>
        <TButton theme="primary" type="submit" block :loading="loading">验证并继续</TButton>
      </t-form>
    </div>

    <div v-else>
      <t-form
        reset-type="initial"
        ref="step3Ref"
        :label-width="0"
        :data="step3Form"
        :rules="step3Rules"
        @submit="({ validateResult }) => validateResult === true && submitReset()"
      >
        <t-form-item label="新密码" name="new_password">
          <t-input
            type="password"
            v-model="step3Form.new_password"
            :maxlength="INPUT_LIMITS.PASSWORD"
            placeholder="请输入新密码"
            size="large"
            name="new_password"
            autocomplete="new-password"
          >
            <template #prefix-icon><LockOnIcon /></template>
          </t-input>
        </t-form-item>
        <t-form-item label="确认密码" name="confirm_password">
          <t-input
            type="password"
            v-model="step3Form.confirm_password"
            :maxlength="INPUT_LIMITS.PASSWORD"
            placeholder="请再次输入新密码"
            size="large"
            name="confirm_password"
            autocomplete="new-password"
          >
            <template #prefix-icon><LockOnIcon /></template>
          </t-input>
        </t-form-item>
        <TButton theme="primary" type="submit" :loading="loading" block>重置密码</TButton>
      </t-form>
    </div>

    <router-link class="access-direct" to="/login">返回登录</router-link>
  </AccessLayout>
</template>

<script setup lang="ts">
import { UserIcon, LockOnIcon } from "tdesign-icons-vue-next";
import { validationRule } from "@/ui/contracts";
import AccessLayout from "@/components/AccessLayout.vue";
import { Button as TButton } from "tdesign-vue-next";
import { computed, reactive, ref } from "vue";
import { message } from "@/ui/feedback";
import { useRouter } from "vue-router";
import {
  confirmPasswordReset,
  getPasswordResetOptions,
  sendPasswordResetCode,
  verifyPasswordResetCode
} from "@/services/user";
import { INPUT_LIMITS } from "@/constants/inputLimits";

const router = useRouter();
const step = ref(1);
const loading = ref(false);
const sending = ref(false);
const step1Ref = ref();
const step2Ref = ref();
const step3Ref = ref();
const step1Form = reactive({
  account: ""
});
const channels = ref<Array<"email" | "sms">>([]);
const maskedPhone = ref("");
const smsRequiresPhoneFull = ref(false);
const step2Form = reactive({
  channel: "email" as "email" | "sms",
  code: "",
  phone_full: ""
});
const resetTicket = ref("");
const step3Form = reactive({
  new_password: "",
  confirm_password: ""
});
const sendText = computed(() => (step2Form.channel === "email" ? "发送邮箱验证码" : "发送短信验证码"));

const step1Rules = {
  account: [
    {
      validator: validationRule(() => {
        const value = String(step1Form.account || "").trim();
        if (!value) return Promise.reject("请输入账户名/邮箱/手机号");
        if (value.length > INPUT_LIMITS.EMAIL)
          return Promise.reject(`输入长度不能超过 ${INPUT_LIMITS.EMAIL} 个字符`);
        return Promise.resolve();
      }),
      trigger: "blur"
    }
  ]
};
const step2Rules = {
  phone_full: [
    {
      validator: validationRule(() => {
        if (step2Form.channel !== "sms" || !smsRequiresPhoneFull.value) return Promise.resolve();
        const v = String(step2Form.phone_full || "").trim();
        if (!v) return Promise.reject("请输入完整手机号");
        if (!/^[0-9+\-\s]{6,20}$/.test(v)) return Promise.reject("请输入有效手机号");
        return Promise.resolve();
      }),
      trigger: "blur"
    }
  ],
  code: [
    { required: true, message: "请输入验证码", trigger: "blur" },
    { min: 4, max: 12, message: "验证码长度应为 4-12 位", trigger: "blur" }
  ]
};
const step3Rules = {
  new_password: [
    { required: true, message: "请输入新密码", trigger: "blur" },
    { min: 6, max: INPUT_LIMITS.PASSWORD, message: `密码长度应为 6-${INPUT_LIMITS.PASSWORD} 位`, trigger: "blur" }
  ],
  confirm_password: [
    { required: true, message: "请再次输入密码", trigger: "blur" },
    {
      validator: validationRule(() => {
        if (step3Form.confirm_password !== step3Form.new_password) return Promise.reject("两次输入密码不一致");
        return Promise.resolve();
      }),
      trigger: "blur"
    }
  ]
};

const loadOptions = async () => {
  try {
    if ((await step1Ref.value?.validate()) !== true) return;
  } catch {
    return;
  }
  loading.value = true;
  try {
    const res = await getPasswordResetOptions(step1Form.account.trim());
    const list = (res.data?.channels || []) as Array<"email" | "sms">;
    if (!list.length) {
      message.error("当前账号未绑定可用的找回方式");
      return;
    }
    channels.value = list;
    step2Form.channel = list[0];
    step2Form.code = "";
    step2Form.phone_full = "";
    maskedPhone.value = String(res.data?.masked_phone || "");
    smsRequiresPhoneFull.value = !!res.data?.sms_requires_phone_full;
    step.value = 2;
  } catch (e: any) {
    message.error(e?.response?.data?.error || "账号不存在或不可重置");
  } finally {
    loading.value = false;
  }
};

const sendCode = async () => {
  if (step2Form.channel === "sms" && smsRequiresPhoneFull.value) {
    try {
      if ((await step2Ref.value?.validate({ fields: ["phone_full"] })) !== true) return;
    } catch {
      return;
    }
  }
  sending.value = true;
  try {
    await sendPasswordResetCode({
      account: step1Form.account.trim(),
      channel: step2Form.channel,
      phone_full: step2Form.phone_full.trim() || undefined
    });
    message.success("验证码已发送");
  } catch (e: any) {
    message.error(e?.response?.data?.error || "发送失败");
  } finally {
    sending.value = false;
  }
};

const verifyCode = async () => {
  try {
    if ((await step2Ref.value?.validate()) !== true) return;
  } catch {
    return;
  }
  loading.value = true;
  try {
    const res = await verifyPasswordResetCode({
      account: step1Form.account.trim(),
      channel: step2Form.channel,
      code: step2Form.code.trim()
    });
    resetTicket.value = String(res.data?.reset_ticket || "");
    if (!resetTicket.value) {
      message.error("获取重置票据失败");
      return;
    }
    step.value = 3;
  } catch (e: any) {
    message.error(e?.response?.data?.error || "验证码错误");
  } finally {
    loading.value = false;
  }
};

const submitReset = async () => {
  try {
    if ((await step3Ref.value?.validate()) !== true) return;
  } catch {
    return;
  }
  loading.value = true;
  try {
    await confirmPasswordReset({ reset_ticket: resetTicket.value, new_password: step3Form.new_password });
    message.success("密码重置成功，请登录");
    router.replace("/login");
  } catch (e: any) {
    message.error(e?.response?.data?.error || "重置失败");
  } finally {
    loading.value = false;
  }
};
</script>
