<script setup lang="ts">
import { onBeforeUnmount, watch } from 'vue';
import { previewCoupon } from '@/services/user';
import type { CartItem, CouponPreviewResponse } from '@/services/types';
import { message } from '@/ui/feedback';
import { money } from './purchase';

const props = defineProps<{ items: CartItem[]; cart?: boolean; disabled?: boolean }>();
const code = defineModel<string>('code', { required: true });
const loading = defineModel<boolean>('loading', { required: true });
const preview = defineModel<CouponPreviewResponse>('preview');

let revision = 0;
watch([code, () => props.items], () => {
  revision++;
  preview.value = undefined;
}, { deep: true, flush: 'sync' });

onBeforeUnmount(() => {
  revision++;
  loading.value = false;
  preview.value = undefined;
});

async function apply() {
  if (loading.value || props.disabled) return;
  const coupon_code = code.value.trim();
  if (!coupon_code) return message.warning('请先输入优惠码');
  const current = revision;
  loading.value = true;
  try {
    const response = await previewCoupon({
      coupon_code,
      items: props.cart ? undefined : props.items,
    });
    if (current !== revision) return;
    preview.value = response.data;
    message.success('优惠码已应用');
  } catch {
    // The API interceptor reports the error, and an old discount must never remain visible.
    if (current === revision) preview.value = undefined;
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <div class="yc-configrow">
    <span>优惠码</span>
    <div>
      <div class="yc-row">
        <TInput
          v-model="code"
          placeholder="可选，输入优惠码"
          :maxlength="64"
          :disabled="disabled"
          clearable
          @enter="apply"
        />
        <TButton variant="outline" :loading="loading" :disabled="disabled" @click="apply">使用</TButton>
      </div>
      <small v-if="preview" aria-live="polite">
        原价 ¥{{ money(preview.original_total) }}　优惠 ¥{{ money(preview.discount) }}　
        应付 ¥{{ money(preview.final_total) }}
      </small>
    </div>
  </div>
</template>

<style scoped>
.yc-row {
  max-width: 340px;
  gap: 8px;
}
.yc-row :deep(.t-input__wrap) {
  min-width: 0;
}
</style>
