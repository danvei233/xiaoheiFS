<template>
  <AccessLayout title="重置密码">
    <p>请通过“找回密码”流程完成身份验证后再重置密码。</p>
    <TButton theme="primary" @click="goForgot">前往找回密码</TButton>

    <div class="auth-footer"><router-link to="/login">返回登录</router-link></div>
  </AccessLayout>
</template>

<script setup lang="ts">
import AccessLayout from "@/components/AccessLayout.vue";
import { Button as TButton } from "tdesign-vue-next";
import { useRouter } from "vue-router";
const router = useRouter();
const goForgot = () => router.replace("/forgot-password");
</script>
