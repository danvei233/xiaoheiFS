<template>
  <span class="yc-status" :class="status">{{ labels[status] || status || '—' }}</span>
</template>

<script setup>
defineProps({ status: String });

const labels = {
  draft: "草稿",
  pending: "待处理",
  pending_payment: "待支付",
  pending_review: "待审核",
  approved: "已通过",
  provisioning: "开通中",
  active: "已完成",
  rejected: "已驳回",
  canceled: "已取消",
  failed: "失败"
};
</script>
