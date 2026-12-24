<template>
  <AccessLayout title="管理员登录" admin description="请使用管理员账号登录">
    <AdminAppApproval :credentials="form" :disabled="admin.loading" @approved="enterAdmin">
    <t-form
      reset-type="initial"
      :data="form"
      :label-width="0"
      @submit="({ validateResult }) => validateResult === true && onSubmit()"
    >
      <t-form-item label="用户名" name="username" :rules="[{ required: true, message: '请输入用户名' }]">
        <t-input
          v-model="form.username"
          placeholder="请输入用户名"
          size="large"
          name="username"
          autocomplete="username"
        >
          <template #prefix-icon><UserIcon /></template>
        </t-input>
      </t-form-item>
      <t-form-item label="密码" name="password" :rules="[{ required: true, message: '请输入密码' }]">
        <t-input
          type="password"
          v-model="form.password"
          placeholder="请输入密码"
          size="large"
          name="password"
          autocomplete="current-password"
        >
          <template #prefix-icon><LockOnIcon /></template>
        </t-input>
      </t-form-item>
      <div class="access-links">
        <router-link :to="buildAdminUrl('forgot-password')">忘记密码？</router-link>
        <router-link to="/login">用户登录</router-link>
      </div>
      <TButton theme="primary" type="submit" block :loading="admin.loading">登录</TButton>
    </t-form>
    </AdminAppApproval>
  </AccessLayout>
</template>

<script setup>
import { LockOnIcon, UserIcon } from "tdesign-icons-vue-next";
import AdminAppApproval from "@/components/AdminAppApproval.vue";
import AccessLayout from "@/components/AccessLayout.vue";
import { Button as TButton } from "tdesign-vue-next";
import { reactive } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useAdminAuthStore } from "@/stores/adminAuth";
import { message } from "@/ui/feedback";
import { buildAdminUrl } from "@/services/adminPath";

const form = reactive({
  username: "",
  password: ""
});

const admin = useAdminAuthStore();
const router = useRouter();
const route = useRoute();

// 获取当前管理端路径
const getCurrentAdminPath = () => {
  const pathSegments = route.path.split("/").filter(Boolean);
  return pathSegments[0] || "admin";
};

const enterAdmin = async () => {
  const adminPath = getCurrentAdminPath();
    // 使用当前的管理端路径构建跳转URL
    const target = String(route.query.redirect || "");
    const root = "/" + adminPath + "/";
    const redirectPath = target.startsWith(root) && !target.includes("\\") ? target : root + "console";

    // 保留登录返回的双重验证状态。
    await router.replace(redirectPath);
};

const onSubmit = async () => {
  try {
    // 获取当前管理端路径并传递给登录接口
    const adminPath = getCurrentAdminPath();
    const token = await admin.login({
      ...form,
      admin_path: adminPath
    });
    if (!token) {
      message.error("登录失败");
      return;
    }

    await enterAdmin();
  } catch (error) {
    const errorMsg = error?.response?.data?.error || error?.response?.data?.message || error?.message;

    // 处理路径验证相关错误
    if (errorMsg?.includes("admin path")) {
      message.error("管理路径验证失败，请检查访问地址");
    } else if (error?.response?.status === 403) {
      message.error("访问被拒绝，请确认管理路径正确");
    } else {
      message.error(errorMsg || "登录失败");
    }
  }
};
</script>
