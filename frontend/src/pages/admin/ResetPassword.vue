<template>
  <AccessLayout title="重置密码" admin>
    <t-form reset-type="initial" :data="form" label-align="top" @submit="({ validateResult }) => validateResult === true && handleSubmit()">
      <t-form-item label="新密码" name="new_password" :rules="[{ required: true, min: 6, message: '密码至少6位' }]">
        <t-input type="password" v-model="form.new_password" placeholder="请输入新密码" size="large" />
      </t-form-item>
      <t-form-item
        label="确认密码"
        name="confirm_password"
        :rules="[
          { required: true, message: '请确认新密码' },
          { validator: validationRule(validateConfirmPassword) }
        ]"
      >
        <t-input type="password" v-model="form.confirm_password" placeholder="请再次输入新密码" size="large" />
      </t-form-item>
      <t-form-item>
        <TButton theme="primary" type="submit" size="large" :loading="loading" block>
          重置密码
        </TButton>
      </t-form-item>
    </t-form>

    <div class="auth-footer">
      <a href="#" @click.prevent="goToLogin">返回登录</a>
    </div>
  </AccessLayout>
</template>

<script setup>
import { validationRule } from "@/ui/contracts";
import AccessLayout from "@/components/AccessLayout.vue";
import { Button as TButton } from "tdesign-vue-next";
import { reactive, ref, onMounted } from "vue";
import { resetPassword } from "@/services/user";
import { message } from "@/ui/feedback";
import { useRouter, useRoute } from "vue-router";
import { buildAdminUrl } from "@/services/adminPath";

const router = useRouter();
const route = useRoute();
const loading = ref(false);
const token = ref("");

const form = reactive({
  new_password: "",
  confirm_password: ""
});

const validateConfirmPassword = async (_rule, value) => {
  if (value !== form.new_password) {
    return Promise.reject("两次输入的密码不一致");
  }
  return Promise.resolve();
};

const handleSubmit = async () => {
  if (!token.value) {
    message.error("无效的重置令牌");
    return;
  }

  loading.value = true;
  try {
    await resetPassword(token.value, form.new_password);
    message.success("密码已重置，请使用新密码登录");
    router.push(buildAdminUrl("login"));
  } catch (e) {
    message.error(e.response?.data?.error || "重置失败，令牌可能已过期");
  } finally {
    loading.value = false;
  }
};

const goToLogin = () => {
  router.push(buildAdminUrl("login"));
};

onMounted(() => {
  token.value = route.query.token || "";
  if (!token.value) {
    message.error("缺少重置令牌");
  }
});
</script>
