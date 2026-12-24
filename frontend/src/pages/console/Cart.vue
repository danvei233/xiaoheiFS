<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import { useCartStore } from '@/stores/cart';
import { useCatalogStore } from '@/stores/catalog';
import { createOrderFromCartWithCoupon, getWallet } from '@/services/user';
import type { CartItem, CouponPreviewResponse } from '@/services/types';
import { normalizeWallet } from '@/utils/wallet';
import { message } from '@/ui/feedback';
import CartEditor from './CartEditor.vue';
import CouponField from './CouponField.vue';
import { cartTotal, money, orderPath } from './purchase';

const editing = ref<CartItem>();
const cart = useCartStore();
const catalog = useCatalogStore();
const router = useRouter();
const submitting = ref(false);
const updating = ref(false);
const loadFailed = ref(false);
const balance = ref<number>();
const couponCode = ref('');
const couponLoading = ref(false);
const couponPreview = ref<CouponPreviewResponse>();
const busy = computed(() => cart.loading || updating.value || submitting.value);
const items = computed(() =>
  cart.items.map((item: CartItem) => {
    const pkg = catalog.packages.find((p) => p.id === item.package_id);
    const line = catalog.planGroups.find((g) => g.id === pkg?.plan_group_id);
    const region = catalog.regions.find((r) => r.id === line?.region_id);
    const system = catalog.systemImages.find((s) => s.id === item.system_id);
    const cycle = catalog.billingCycles.find((c) => c.id === item.spec?.billing_cycle_id);
    const months = item.spec?.duration_months || (cycle?.months || 1) * (item.spec?.cycle_qty || 1);
    return { ...item, pkg, line, region, system, months };
  }),
);
const totalItems = computed(() => cart.items.reduce((sum, item) => sum + item.qty, 0));
const payableTotal = computed(() => couponPreview.value?.final_total ?? cartTotal(cart.items));

async function refresh() {
  if (busy.value) return;
  loadFailed.value = false;
  try {
    await cart.fetchCart();
  } catch {
    loadFailed.value = true;
  }
}

async function changeItem(item: CartItem, event?: Event) {
  if (busy.value) return;
  updating.value = true;
  const select = event?.target as HTMLSelectElement;
  try {
    if (select) {
      await cart.updateItem(item.id, { spec: item.spec, qty: Number(select.value) });
    } else {
      await cart.removeItem(item.id);
    }
  } catch {
    if (select) select.value = String(item.qty);
    await cart.fetchCart().catch(() => {
      loadFailed.value = true;
    });
  } finally {
    updating.value = false;
  }
}

async function submitOrder() {
  if (busy.value || couponLoading.value || !cart.items.length || loadFailed.value) return;
  submitting.value = true;
  try {
    const coupon = couponCode.value.trim();
    const { data } = await createOrderFromCartWithCoupon(
      coupon ? { coupon_code: coupon } : undefined,
      `order-${Date.now()}`,
    );
    message.success('订单已创建');
    cart.clear();
    await router.push(orderPath(data));
    await cart.fetchCart();
  } catch {
    // The shared request interceptor displays the server's reason.
  } finally {
    submitting.value = false;
  }
}

onMounted(() => {
  refresh();
  if (!catalog.packages.length) catalog.fetchCatalog().catch(() => {});
  getWallet()
    .then(({ data }) => {
      balance.value = normalizeWallet(data).balance;
    })
    .catch(() => {});
});
</script>

<template>
  <section class="yc-card">
    <div class="yc-title">
      <h2>已选配置</h2>
      <div class="yc-row">
        <button class="yc-link" :disabled="busy" @click="refresh">刷新</button>
        <router-link to="/console/buy">继续选购</router-link>
      </div>
    </div>
    <div v-if="loadFailed" class="yc-empty">
      购物车加载失败　<button class="yc-link" @click="refresh">重试</button>
    </div>
    <div v-else-if="cart.loading && !items.length" class="yc-empty">正在加载购物车…</div>
    <div v-else-if="!items.length" class="yc-empty">
      购物车为空　<router-link to="/console/buy" class="yc-link">选购云服务器</router-link>
    </div>
    <template v-else>
      <div class="yc-overflow">
        <table class="yc-items">
          <thead>
            <tr>
              <th>套餐</th>
              <th>地域 / 线路</th>
              <th>系统镜像</th>
              <th>时长</th>
              <th>数量</th>
              <th>小计</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="x in items" :key="x.id">
              <td>
                {{ x.pkg?.name || `套餐 #${x.package_id}` }}
                <small v-if="x.pkg">
                  {{ x.pkg.cores + (x.spec?.add_cores || 0) }} 核
                  {{ x.pkg.memory_gb + (x.spec?.add_mem_gb || 0) }} GB 内存
                  {{ x.pkg.disk_gb + (x.spec?.add_disk_gb || 0) }} GB 磁盘
                  {{ x.pkg.bandwidth_mbps + (x.spec?.add_bw_mbps || 0) }} Mbps
                </small>
              </td>
              <td>{{ x.region?.name || '—' }} / {{ x.line?.name || '—' }}</td>
              <td>{{ x.system?.name || `系统 #${x.system_id}` }}</td>
              <td>{{ x.months }} 个月</td>
              <td>
                <select :value="x.qty" :disabled="busy" aria-label="数量" @change="changeItem(x, $event)">
                  <option v-for="n in 99" :value="n" :key="n">{{ n }} 台</option>
                </select>
              </td>
              <td>¥{{ money(x.amount) }}</td>
              <td>
                <button
                  class="yc-link edit-config"
                  :disabled="busy || !x.pkg || !x.line"
                  @click="editing = x"
                >
                  修改配置
                </button>
                <TPopconfirm
                  content="确定要移除这个商品吗？"
                  confirm-btn="确定"
                  cancel-btn="取消"
                  @confirm="changeItem(x)"
                >
                  <button class="yc-link" :disabled="busy">移除</button>
                </TPopconfirm>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <CartEditor v-if="editing" :item="editing" @close="editing = undefined" />
      <CouponField
        v-model:code="couponCode"
        v-model:preview="couponPreview"
        v-model:loading="couponLoading"
        :items="cart.items"
        cart
        :disabled="busy"
      />
      <div class="yc-checkout p-paybar">
        <div>
          合计 {{ totalItems }} 台
          <small v-if="balance != null">可用余额 ¥{{ money(balance) }}</small>
        </div>
        <strong aria-live="polite">¥{{ money(payableTotal) }}</strong>
        <TButton :loading="submitting" :disabled="busy || couponLoading" @click="submitOrder"
          >提交订单</TButton
        >
      </div>
    </template>
  </section>
</template>

<style scoped>
.edit-config {
  margin-right: 12px;
}
.edit-config:disabled {
  color: #a1a9b6;
  cursor: not-allowed;
}
</style>
