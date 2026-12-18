<template>
  <t-popconfirm :content="title" @confirm="$emit('confirm')">
    <slot />
  </t-popconfirm>
</template>

<script setup>
defineProps({
  title: { type: String, default: "确认操作?" }
});

defineEmits(["confirm"]);
</script>
