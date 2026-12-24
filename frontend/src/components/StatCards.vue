<template>
  <t-row :gutter="16">
    <t-col v-for="item in items" :key="item.title" :xs="12" :md="3">
      <t-card class="card" :bordered="false">
        <MetricValue :title="item.title" :value="item.value" />
      </t-card>
    </t-col>
  </t-row>
</template>

<script setup>
defineProps({
  items: { type: Array, default: () => [] }
});
</script>
