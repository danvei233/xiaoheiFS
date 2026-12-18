<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { CartIcon } from 'tdesign-icons-vue-next';
import { useCatalogStore } from '@/stores/catalog';
import { useCartStore } from '@/stores/cart';
import { listSystemImages, createOrder } from '@/services/user';
import type { CouponPreviewResponse, SystemImage } from '@/services/types';
import { message } from '@/ui/feedback';
import SystemIcon from '@/components/instances/SystemIcon.vue';
import CouponField from './CouponField.vue';
import {
  resources,
  resourceRange,
  catalogTypes,
  cycleLimits,
  money,
  orderPath,
  preferredCycle,
  preferredPackage,
  purchaseTotal,
  soldOut,
} from './purchase';

const catalog = useCatalogStore();
const cart = useCartStore();
const router = useRouter();
const route = useRoute();

const goodsTypeId = ref<number>();
const regionId = ref<number>();
const planGroupId = ref<number>();
const packageId = ref<number>();
const systemId = ref<number>();
const billingCycleId = ref<number>();
const cycleQty = ref(1);
const qty = ref(1);
const couponCode = ref('');
const couponLoading = ref(false);
const couponPreview = ref<CouponPreviewResponse>();
const pending = ref('');
const loadFailed = ref(false);

const goodsTypes = computed(() => catalogTypes(catalog.goodsTypes, catalog.regions));
const regions = computed(() =>
  catalog.regions.filter((r) => r.active !== false && r.goods_type_id === goodsTypeId.value),
);
const planGroups = computed(() =>
  catalog.planGroups.filter(
    (g) =>
      g.active !== false &&
      g.visible !== false &&
      g.goods_type_id === goodsTypeId.value &&
      g.region_id === regionId.value,
  ),
);
const packages = computed(() =>
  catalog.packages.filter(
    (p) => p.active !== false && p.visible !== false && p.plan_group_id === planGroupId.value,
  ),
);
const billingCycles = computed(() => catalog.billingCycles.filter((c) => c.active !== false));
const region = computed(() => regions.value.find((r) => r.id === regionId.value));
const group = computed(() => planGroups.value.find((g) => g.id === planGroupId.value));
const selectedPackage = computed(() => packages.value.find((p) => p.id === packageId.value));
const cycle = computed(() => billingCycles.value.find((c) => c.id === billingCycleId.value));
const limits = computed(() => cycleLimits(cycle.value));
const validCycles = computed(
  () =>
    Number.isInteger(cycleQty.value) &&
    cycleQty.value >= limits.value.min &&
    cycleQty.value <= limits.value.max,
);
const months = computed(() => (cycle.value?.months ?? 1) * cycleQty.value);
const multiplier = computed(() => (cycle.value?.multiplier ?? 1) * cycleQty.value);

watch(
  goodsTypes,
  (rows) => {
    if (!rows.some((r) => r.id === goodsTypeId.value)) goodsTypeId.value = rows[0]?.id;
  },
  { immediate: true },
);
watch(
  regions,
  (rows) => {
    if (!region.value) regionId.value = rows[0]?.id;
  },
  { immediate: true },
);
watch(
  planGroups,
  (rows) => {
    if (!group.value || soldOut(group.value)) planGroupId.value = rows.find((g) => !soldOut(g))?.id;
  },
  { immediate: true },
);
watch(
  [packages, () => route.query.plan],
  ([rows, plan]) => {
    packageId.value = preferredPackage(rows, String(plan || 'standard'))?.id;
  },
  { immediate: true },
);
watch(
  [billingCycles, () => route.query.months],
  ([rows, duration]) => {
    const preferred = preferredCycle(rows, Number(duration || 1));
    billingCycleId.value = preferred.cycle?.id;
    cycleQty.value = preferred.qty;
  },
  { immediate: true },
);
watch(
  () => route.query.count,
  (value) => {
    const count = Number(value);
    qty.value = Number.isInteger(count) && count >= 1 && count <= 10 ? count : 1;
  },
  { immediate: true },
);

const images = ref<SystemImage[]>([]);
const loadingImages = ref(false);
const imageRetry = ref(0);
const system = computed(() => images.value.find((s) => s.id === systemId.value));
watch(
  [planGroupId, imageRetry],
  async ([id], _previous, onCleanup) => {
    let stale = false;
    onCleanup(() => {
      stale = true;
    });
    systemId.value = undefined;
    images.value = [];
    const lineId = group.value?.line_id;
    loadingImages.value = Boolean(id && lineId);
    if (!loadingImages.value) return;
    try {
      const { data } = await listSystemImages({ plan_group_id: id, line_id: lineId });
      if (stale) return;
      images.value = (data.items || []).filter((s) => s.enabled !== false);
      systemId.value = images.value[0]?.id;
    } catch {
      // A retry is available in the image selector.
    } finally {
      if (!stale) loadingImages.value = false;
    }
  },
  { immediate: true },
);

const positions = reactive({ core: 0, mem: 0, disk: 0, bw: 0 });
watch(planGroupId, () => {
  for (const resource of resources) positions[resource.key] = 0;
});
const addons = computed(() => {
  // The catalog's line records include the administrator's min/max/step settings.
  const line = catalog.lines.find((l) => l.id === planGroupId.value) ?? group.value ?? {};
  return resources.map((resource) => {
    const { key, unit } = resource;
    const range = resourceRange(line, resource);
    const amount = range.amount(Math.min(positions[key], range.steps));
    return {
      ...resource,
      amount,
      steps: range.steps,
      price: amount * Number(line[`unit_${key}`] || 0),
      marks: { 0: '0', [range.steps]: `${range.amount(range.steps)} ${unit}` },
    };
  });
});
const basePrice = computed(() => Number(selectedPackage.value?.monthly_price || 0));
const addonPrice = computed(() => addons.value.reduce((sum, addon) => sum + addon.price, 0));
const total = computed(
  () =>
    couponPreview.value?.final_total ??
    purchaseTotal(basePrice.value + addonPrice.value, multiplier.value, qty.value),
);
const available = computed(() =>
  [group.value, selectedPackage.value].reduce((limit, row) => {
    const remaining = row?.capacity_remaining;
    return remaining >= 0 ? Math.min(limit, remaining) : limit;
  }, 10),
);
const canCheckout = computed(
  () =>
    !catalog.loading &&
    !loadFailed.value &&
    !!selectedPackage.value &&
    !!system.value &&
    validCycles.value &&
    qty.value <= available.value,
);
const items = computed(() => [
  {
    package_id: packageId.value,
    system_id: systemId.value,
    qty: qty.value,
    spec: {
      ...Object.fromEntries(addons.value.map((a) => [a.field, a.amount])),
      billing_cycle_id: billingCycleId.value,
      cycle_qty: cycleQty.value,
      duration_months: months.value,
    },
  },
]);

async function checkout(action: 'cart' | 'order') {
  if (!canCheckout.value || pending.value || couponLoading.value) return;
  pending.value = action;
  try {
    if (action === 'cart') {
      await cart.addItem(items.value[0]);
      message.success('已加入购物车');
      await router.push('/console/cart');
    } else {
      const { data } = await createOrder(
        {
          coupon_code: couponCode.value.trim() || undefined,
          items: items.value,
        },
        `order-${Date.now()}`,
      );
      message.success('订单已创建');
      await router.push(orderPath(data));
    }
  } catch {
    // The request interceptor displays the API error. Keep the current selections.
  } finally {
    pending.value = '';
  }
}

async function loadCatalog() {
  loadFailed.value = false;
  try {
    await catalog.fetchCatalog();
  } catch {
    loadFailed.value = true;
  }
}
onMounted(loadCatalog);
</script>

<template>
  <div class="yc-stack">
    <section class="yc-card yc-config">
      <div class="yc-title">
        <h2>基础配置</h2>
        <router-link to="/docs/start">选购指南</router-link>
      </div>
      <div v-if="catalog.loading && !goodsTypes.length" class="yc-empty">正在加载商品…</div>
      <div v-else-if="loadFailed || !goodsTypes.length" class="yc-empty">
        {{ loadFailed ? '商品加载失败' : '暂无可用商品' }}
        <button class="yc-link" @click="loadCatalog">重新加载</button>
      </div>
      <template v-else>
        <div v-if="goodsTypes.length > 1" class="yc-configrow">
          <span>商品类型</span>
          <div class="yc-options">
            <button
              v-for="x in goodsTypes"
              :key="x.id"
              :class="{ on: x.id === goodsTypeId }"
              @click="goodsTypeId = x.id"
            >
              {{ x.name }}
            </button>
          </div>
        </div>
        <div class="yc-configrow">
          <span>地域</span>
          <div class="yc-options">
            <button
              v-for="x in regions"
              :key="x.id"
              :class="{ on: x.id === regionId }"
              @click="regionId = x.id"
            >
              {{ x.name }}
            </button>
            <small v-if="!regions.length">暂无可用地域</small>
          </div>
        </div>
        <div class="yc-configrow">
          <span>线路</span>
          <div class="yc-options">
            <button
              v-for="x in planGroups"
              :key="x.id"
              :class="{ on: x.id === planGroupId }"
              :disabled="soldOut(x)"
              @click="planGroupId = x.id"
            >
              {{ x.name }}
              <template v-if="soldOut(x)">（售罄）</template>
              <template v-else-if="x.capacity_remaining > 0">（余 {{ x.capacity_remaining }}）</template>
            </button>
            <small v-if="!planGroups.length">暂无可用线路</small>
          </div>
        </div>
        <div class="yc-configrow">
          <span>实例套餐</span>
          <div class="yc-overflow">
            <table v-if="packages.length" class="yc-specs">
              <thead>
                <tr>
                  <th>规格</th>
                  <th>vCPU</th>
                  <th>内存</th>
                  <th>系统盘</th>
                  <th>带宽</th>
                  <th>月费</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="x in packages"
                  :key="x.id"
                  :class="{ selected: packageId === x.id, unavailable: soldOut(x) }"
                  @click="!soldOut(x) && (packageId = x.id)"
                >
                  <td>
                    <label>
                      <input
                        type="radio"
                        v-model="packageId"
                        name="package"
                        :value="x.id"
                        :disabled="soldOut(x)"
                      />
                      {{ x.name }}{{ soldOut(x) ? '（售罄）' : '' }}
                    </label>
                    <small v-if="x.cpu_model || x.port_num"
                      >{{ x.cpu_model }} {{ x.port_num ? x.port_num + ' 端口' : '' }}</small
                    >
                  </td>
                  <td>{{ x.cores }} 核</td>
                  <td>{{ x.memory_gb }} GB</td>
                  <td>{{ x.disk_gb }} GB</td>
                  <td>{{ x.bandwidth_mbps }} Mbps</td>
                  <td class="yc-orange">¥{{ x.monthly_price }} / 月</td>
                </tr>
              </tbody>
            </table>
            <small v-else>暂无可用套餐</small>
          </div>
        </div>
        <template v-if="selectedPackage">
          <div class="yc-configrow">
            <span>系统镜像</span>
            <div v-if="loadingImages" class="yc-dim">正在加载系统镜像…</div>
            <div v-else-if="!images.length" class="yc-dim">
              暂无可用镜像　<button class="yc-link" @click="imageRetry++">重新加载</button>
            </div>
            <div v-else class="yc-options image-options">
              <button
                v-for="x in images"
                :key="x.id"
                :class="{ on: x.id === systemId }"
                :aria-pressed="x.id === systemId"
                @click="systemId = x.id"
              >
                <SystemIcon :name="x.name" :type="x.type" />
                <span>{{ x.name }}</span>
              </button>
            </div>
          </div>
          <div class="yc-configrow">
            <span>购买时长</span>
            <div class="yc-options duration-options">
              <button
                v-for="x in billingCycles"
                :key="x.id"
                :class="{ on: x.id === billingCycleId }"
                :title="x.name"
                @click="
                  billingCycleId = x.id;
                  cycleQty = cycleLimits(x).min;
                "
              >
                {{ x.months }} 个月
                <template v-if="billingCycles.some((c) => c.id !== x.id && c.months === x.months)"
                  >（{{ x.name }}）</template
                >
              </button>
              <button v-if="!billingCycles.length" class="on" disabled>1 个月</button>
            </div>
          </div>
          <div class="yc-configrow">
            <span>购买数量</span>
            <div class="yc-row yc-wrap">
              <select v-model="qty" aria-label="购买数量">
                <option v-for="n in 10" :value="n" :key="n" :disabled="n > available">{{ n }} 台</option>
              </select>
              <span v-if="qty > available" class="yc-orange">当前余量 {{ available }} 台，请调整数量</span>
              <label v-if="cycle && limits.max > limits.min" class="yc-row">
                <span class="yc-dim">周期数量</span>
                <input type="number" v-model.number="cycleQty" :min="limits.min" :max="limits.max" step="1" />
              </label>
              <span v-if="!validCycles" class="yc-orange"
                >请输入 {{ limits.min }} 至 {{ limits.max }} 的整数</span
              >
              <small v-else-if="cycle">{{ cycle.name }} × {{ cycleQty }}，共 {{ months }} 个月</small>
            </div>
          </div>
          <div v-if="addons.some((a) => a.steps)" class="yc-configrow">
            <span>附加配置</span>
            <div class="addon-options">
              <div v-for="a in addons" :key="a.key">
                <div class="yc-row">
                  {{ a.name }}
                  <span v-if="!a.steps" class="yc-dim">已禁用</span>
                  <span v-else-if="a.amount" class="yc-orange"
                    >+{{ a.amount }} {{ a.unit }} · +¥{{ money(a.price) }}/月</span
                  >
                  <span v-else class="yc-dim">不添加</span>
                </div>
                <TSlider
                  v-model="positions[a.key]"
                  :max="a.steps || 1"
                  :disabled="!a.steps"
                  :marks="a.steps ? a.marks : undefined"
                  :label="() => a.amount + ' ' + a.unit"
                  :aria-label="a.name"
                />
              </div>
            </div>
          </div>
          <CouponField
            v-model:code="couponCode"
            v-model:preview="couponPreview"
            v-model:loading="couponLoading"
            :items="items"
            :disabled="!canCheckout || !!pending"
          />
        </template>
      </template>
    </section>
    <div class="yc-card yc-checkout p-checkout">
      <div>
        <b v-if="selectedPackage">{{ selectedPackage.name }}　{{ region?.name }}　{{ system?.name }}</b>
        <b v-else>请选择实例套餐</b>
        <small v-if="selectedPackage && validCycles">
          ¥{{ money(basePrice) }} / 月
          <template v-if="addonPrice"> + 附加项 ¥{{ money(addonPrice) }} / 月</template>
          × {{ multiplier }}{{ multiplier === months ? ' 个月' : ' 倍' }} × {{ qty }} 台
        </small>
      </div>
      <strong aria-live="polite">{{ selectedPackage && validCycles ? '¥' + money(total) : '—' }}</strong>
      <TButton
        variant="outline"
        :disabled="!canCheckout || !!pending || couponLoading"
        :loading="pending === 'cart'"
        @click="checkout('cart')"
        ><CartIcon /> 加入购物车</TButton
      >
      <TButton
        :disabled="!canCheckout || !!pending || couponLoading"
        :loading="pending === 'order'"
        @click="checkout('order')"
        >提交订单</TButton
      >
    </div>
  </div>
</template>

<style scoped>
.image-options button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
}
.image-options .system-icon { width: 19px; }
.image-options button span:last-child { min-width: 0; overflow-wrap: anywhere; }

.yc-options button:disabled:not(.on),
.yc-specs tr.unavailable {
  opacity: 0.55;
  cursor: not-allowed;
}
.yc-configrow label input[type='number'] {
  width: 84px;
}
.addon-options {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 260px), 1fr));
  gap: 30px 50px;
  padding: 0 20px 20px 8px;
}
.addon-options .yc-row {
  flex-wrap: wrap;
  justify-content: space-between;
  font-size: 13px;
  gap: 4px;
}
@media (max-width: 700px) {
  .yc-config .yc-configrow .image-options {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .yc-config .yc-configrow .duration-options {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
  .yc-config .yc-specs td:first-child {
    white-space: normal;
  }
}
</style>
