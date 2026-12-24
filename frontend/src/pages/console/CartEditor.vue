<script setup lang="ts">
import { computed, reactive, ref } from 'vue';
import { useCatalogStore } from '@/stores/catalog';
import { useCartStore } from '@/stores/cart';
import type { CartItem, Line, Package } from '@/services/types';
import { cycleLimits, money, purchaseTotal, resourceRange, resources } from './purchase';
import { message } from '@/ui/feedback';

const props = defineProps<{ item: CartItem & { pkg: Package; line: Line; months: number } }>();
const emit = defineEmits(['close']);
const catalog = useCatalogStore();
const cart = useCartStore();
const saving = ref(false);
const { item } = props;
const qty = ref(item.qty || 1);
const line = catalog.lines.find((l) => l.id === item.line.id) ?? item.line;
const cycles = catalog.billingCycles.filter((c) => c.active !== false);
const cycleID = ref(item.spec?.billing_cycle_id || undefined);
const cycle = computed(() => cycles.find((c) => c.id === cycleID.value));
const duration = ref(item.spec?.cycle_qty || 1);
const limits = computed(() => cycleLimits(cycle.value));
const months = computed(() => (cycle.value ? duration.value * cycle.value.months : item.months));
const inputs = reactive(
  resources.map((resource) => {
    const range = resourceRange(line, resource);
    const initial = item.spec?.[resource.field] || 0;
    const position = range.position(initial);
    return { ...resource, range, initial, position: position ?? 0, incompatible: position === null };
  }),
);
const specification = computed(() => ({
  ...item.spec,
  ...Object.fromEntries(inputs.map((a) => [a.field, a.range.amount(a.position)])),
  billing_cycle_id: cycleID.value,
  cycle_qty: duration.value,
  duration_months: months.value,
}));
const estimate = computed(() => {
  const addons = inputs.reduce(
    (sum, a) => sum + a.range.amount(a.position) * Number(line[`unit_${a.key}`] || 0),
    0,
  );
  return purchaseTotal(
    Number(item.pkg.monthly_price || 0) + addons,
    cycle.value ? cycle.value.multiplier * duration.value : months.value,
    qty.value,
  );
});
const valid = computed(
  () =>
    Number.isInteger(qty.value) &&
    qty.value >= 1 &&
    qty.value <= 99 &&
    (!cycleID.value || !!cycle.value) &&
    Number.isInteger(duration.value) &&
    duration.value >= limits.value.min &&
    duration.value <= limits.value.max &&
    inputs.every((a) => !a.incompatible),
);
async function save() {
  if (!valid.value || saving.value) return;
  saving.value = true;
  try {
    await cart.updateItem(item.id, { spec: specification.value, qty: qty.value });
    message.success('购物车配置已更新');
    emit('close');
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <t-dialog
    visible
    header="修改配置"
    width="min(590px, 94vw)"
    :close-on-overlay-click="false"
    :confirm-btn="{ content: '保存配置', disabled: !valid, loading: saving }"
    @close="!saving && emit('close')"
    @confirm="save"
  >
    <div class="cart-options">
      <strong>{{ item.pkg.name }} · {{ line.name }}</strong>
      <div v-for="a in inputs" :key="a.field" class="option">
        <div>
          {{ a.name }}
          <span v-if="a.incompatible"
            >原配置 +{{ a.initial }} {{ a.unit }} 已超出当前规则
            <t-button variant="text" size="small" @click="a.incompatible = false">重置</t-button></span
          >
          <span v-else-if="!a.range.steps">不可扩容</span>
          <b v-else>+{{ a.range.amount(a.position) }} {{ a.unit }}</b>
        </div>
        <t-slider
          v-model="a.position"
          :max="a.range.steps || 1"
          :disabled="saving || !a.range.steps || a.incompatible"
          :label="() => a.range.amount(a.position) + ' ' + a.unit"
        />
      </div>
      <div class="controls">
        <label v-if="cycles.length"
          >计费周期
          <t-select
            v-model="cycleID"
            :disabled="saving"
            placeholder="原购买时长"
            @change="duration = limits.min"
          >
            <t-option v-for="c in cycles" :key="c.id" :label="c.name || c.months + ' 个月'" :value="c.id" />
          </t-select>
        </label>
        <label v-if="cycle"
          >周期数<t-input-number v-model="duration" :disabled="saving" :min="limits.min" :max="limits.max"
        /></label>
        <label>数量<t-input-number v-model="qty" :disabled="saving" :min="1" :max="99" /></label>
      </div>
      <p v-if="valid">
        共 {{ months }} 个月，预计小计 <b>¥{{ money(estimate) }}</b
        >，以保存后报价为准
      </p>
      <p v-else>请确认扩容选项、计费周期及数量</p>
    </div>
  </t-dialog>
</template>

<style scoped>
.cart-options {
  max-height: 60dvh;
  overflow: auto;
  padding: 0 10px 6px;
}
.option {
  margin-top: 16px;
}
.option > div {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.option b {
  color: #0052d9;
}
.option :deep(.t-slider) {
  margin: 6px 7px 0;
}
.controls {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  margin: 18px 0;
}
.controls label {
  flex: 1;
  min-width: 128px;
  line-height: 2;
}
.controls :deep(.t-input-number) {
  width: 100%;
}
.cart-options p b {
  color: #e37318;
}
</style>
