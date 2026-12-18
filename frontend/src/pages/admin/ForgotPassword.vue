<template>
  <AccessLayout title="找回密码" admin description="输入邮箱地址，接收重置密码的链接">
    <t-form
      reset-type="initial"
      :data="form"
      :label-width="0"
      @submit="({ validateResult }) => validateResult === true && handleSubmit()"
    >
      <t-form-item
        label="邮箱"
        name="email"
        :rules="[{ required: true, email: true, message: '请输入有效的邮箱' }]"
      >
        <t-input v-model="form.email" placeholder="请输入邮箱" size="large" name="email" autocomplete="email">
          <template #prefix-icon><MailIcon /></template>
        </t-input>
      </t-form-item>
      <TButton theme="primary" type="submit" size="large" :loading="loading" block>发送重置邮件</TButton>
    </t-form>

    <router-link class="access-direct" :to="buildAdminUrl('login')">返回登录</router-link>
  </AccessLayout>
</template>

<script setup>
import { MailIcon } from "tdesign-icons-vue-next";
import AccessLayout from "@/components/AccessLayout.vue";
import { Button as TButton } from "tdesign-vue-next";
import { reactive, ref } from "vue";
import { forgotPassword } from "@/services/user";
import { message } from "@/ui/feedback";
import { useRouter } from "vue-router";
import { buildAdminUrl } from "@/services/adminPath";

const router = useRouter();
const loading = ref(false);

const form = reactive({
  email: ""
});

const handleSubmit = async () => {
  loading.value = true;
  try {
    await forgotPassword(form.email);
    message.success("重置邮件已发送，请查收邮箱");
    router.push(buildAdminUrl("login"));
  } catch (e) {
    message.error(e.response?.data?.error || "发送失败，请检查邮箱是否正确");
  } finally {
    loading.value = false;
  }
};
</script>
