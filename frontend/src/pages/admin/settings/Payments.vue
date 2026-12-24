<template>
  <div class="payments-settings-page">
    <div class="page-header">
      <h1 class="page-title">支付设置</h1>
    </div>

    <t-card :bordered="false">
      <NoticeBox theme="info" title="请先在插件管理中配置并启用支付插件。渠道总开关和对应场景都打开后，用户才能使用该方式。关闭渠道会保留场景设置。" />
      <RecordTable
        :columns="columns"
        :data-source="rows"
        :loading="loading"
        :row-key="rowKey"
        :pagination="false"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'channel_enabled'">
            <t-switch :value="record.channel_enabled" :disabled="!!saving" :loading="saving === record.key + ':channel'"
              :label="['开启', '关闭']" @change="(checked: boolean) => handleToggle(record, 'channel', checked)" />
          </template>
          <template v-if="column.key === 'effective'">
            <StatusLabel :color="record.channel_enabled && (record.order_enabled || record.wallet_enabled) ? 'green' : 'default'">
              {{ statusText(record) }}
            </StatusLabel>
          </template>
          <template v-if="column.key === 'order_enabled'">
            <t-switch
              :value="record.order_enabled"
              :disabled="!!saving" :loading="saving === record.key + ':order'"
              @change="(checked: boolean) => handleToggle(record, 'order', checked)"
            />
          </template>
          <template v-if="column.key === 'wallet_enabled'">
            <span v-if="record.key === 'balance'">不适用</span>
            <t-switch v-else
              :value="record.wallet_enabled"
              :disabled="!!saving" :loading="saving === record.key + ':wallet'"
              @change="(checked: boolean) => handleToggle(record, 'wallet', checked)"
            />
          </template>
        </template>
      </RecordTable>
    </t-card>
    <PaymentExceptions />
  </div>
</template>

<script setup lang="ts">
import PaymentExceptions from "./PaymentExceptions.vue";
import { ref, onMounted } from "vue";
import { message } from "@/ui/feedback";
import { listAdminPaymentProviders, updateAdminPaymentProvider } from "@/services/admin";
import { paymentLabel } from "@/utils/paymentMethod";

type RowItem = {
  key: string;
  name: string;
  channel_enabled: boolean;
  order_enabled: boolean;
  wallet_enabled: boolean;
};
const loading = ref(false);
const saving = ref("");
const rows = ref<RowItem[]>([]);
const columns = [
  { title: "支付方式", dataIndex: "name", key: "name" },
  { title: "渠道总开关", key: "channel_enabled", width: 130 },
  { title: "订单支付", key: "order_enabled", width: 110 },
  { title: "钱包充值", key: "wallet_enabled", width: 110 },
  { title: "用户端可用场景", key: "effective", width: 170 }
];
const rowKey = (r: RowItem) => r.key;

function statusText(row: RowItem) {
  if (!row.channel_enabled) return "渠道已关闭";
  return [row.order_enabled && "订单", row.wallet_enabled && "充值"].filter(Boolean).join("、") || "未启用场景";
}

async function fetchData() {
  loading.value = true;
  try {
    const { data } = await listAdminPaymentProviders({ include_disabled: true, include_legacy: false });
    rows.value = (data.items || []).flatMap((p) => {
      const key = p.key;
      if (!key || (!key.includes(".") && !["balance", "approval"].includes(key))) return [];
      return [{
        key, name: paymentLabel(key, p.name), channel_enabled: !!p.channel_enabled,
        order_enabled: !!p.order_enabled, wallet_enabled: key !== "balance" && !!p.wallet_enabled
      }];
    });
  } catch {
    message.error("支付方式加载失败，请刷新重试");
  } finally {
    loading.value = false;
  }
}

async function handleToggle(row: RowItem, scope: "channel" | "order" | "wallet", enabled: boolean) {
  if (saving.value) return;
  saving.value = row.key + ":" + scope;
  try {
    await updateAdminPaymentProvider(row.key, scope === "channel" ? { enabled } : { scene: scope, enabled });
    row[`${scope}_enabled` as const] = enabled;
    message.success(row.name + " · " + statusText(row));
  } catch (error: any) {
    message.error(error.response?.data?.error || "保存失败，请刷新后核对");
  } finally {
    saving.value = "";
  }
}

onMounted(fetchData);
</script>

<style scoped>
.payments-settings-page {
  padding: clamp(0px, 1vw, 16px);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.page-title {
  font-size: 20px;
  font-weight: 600;
  margin: 0;
}
</style>
