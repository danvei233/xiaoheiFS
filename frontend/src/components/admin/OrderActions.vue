<script setup>
import { ChevronDownIcon } from 'tdesign-icons-vue-next';

defineProps({ record: Object, actions: Object });
defineEmits(['detail', 'approve', 'reject', 'remove', 'retry']);
</script>

<template>
  <div class="order-actions">
    <t-button theme="primary" variant="text" @click="$emit('detail', record)">详情</t-button>
    <ActionMenu v-if="actions.approve || actions.reject || actions.remove || actions.retry">
      <t-button theme="primary" variant="text">更多<ChevronDownIcon /></t-button>
      <template #content>
        <t-button v-if="actions.approve" variant="text" @click="$emit('approve', record)">通过</t-button>
        <t-button v-if="actions.reject" theme="default" variant="text" @click="$emit('reject', record)">驳回</t-button>
        <t-button v-if="actions.retry" theme="default" variant="text" @click="$emit('retry', record)">重试开通</t-button>
        <t-button v-if="actions.remove" theme="danger" variant="text" @click="$emit('remove', record)">删除订单</t-button>
      </template>
    </ActionMenu>
  </div>
</template>

<style scoped>
.order-actions { display: inline-flex; align-items: center; gap: 6px; white-space: nowrap; }
.order-actions :deep(.t-button) { padding-inline: 4px; }
.order-actions :deep(.t-icon) { margin-left: 3px; font-size: 14px; }
</style>
