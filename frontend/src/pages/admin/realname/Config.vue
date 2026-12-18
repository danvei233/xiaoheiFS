<template>
  <div class="realname-config-page">
    <div class="page-header">
      <h1 class="page-title">实名认证设置</h1>
      <t-button theme="primary" variant="base"  @click="handleSave" :loading="saving">
        保存更改
      </t-button>
    </div>

    <t-card :bordered="false">
      <t-form reset-type="initial" :data="form" label-align="top">
        <t-form-item label="启用实名认证">
          <t-switch v-model="form.enabled" />
          <span style="margin-left: 8px">开启后用户需要进行实名认证才能使用某些功能</span>
        </t-form-item>

        <t-form-item label="认证服务商">
          <t-select v-model="form.provider" placeholder="选择服务商">
            <t-option :label="String(providerLabel(provider))"
              v-for="provider in providerOptions"
              :key="provider.key"
              :value="provider.key"
            >
              {{ providerLabel(provider) }}
            </t-option>
          </t-select>
          <div class="form-tip">建议选择完整 key（含 instance_id）的服务商，避免多实例同名选错。</div>
        </t-form-item>

        <t-form-item label="限制的操作">
          <t-checkbox-group v-model="form.block_actions">
            <t-checkbox value="purchase_vps">购买VPS</t-checkbox>
            <t-checkbox value="renew_vps">续费VPS</t-checkbox>
            <t-checkbox value="resize_vps">扩容VPS</t-checkbox>
          </t-checkbox-group>
          <div class="form-tip">选择需要实名认证后才能进行的操作</div>
        </t-form-item>

      </t-form>
    </t-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from "vue";
import { message } from "@/ui/feedback";
import { getRealNameConfig, updateRealNameConfig, listRealNameProviders } from "@/services/admin";

const saving = ref(false);
const providerOptions = ref<any[]>([]);

const form = reactive({
  enabled: false,
  provider: "",
  block_actions: [] as string[]
});

const fetchData = async () => {
  try {
    const [configRes, providersRes] = await Promise.all([
      getRealNameConfig(),
      listRealNameProviders()
    ]);

    const config = configRes.data || {};
    form.enabled = config.enabled || false;
    form.provider = config.provider || "";
    form.block_actions = config.block_actions || [];

    providerOptions.value = providersRes.data?.items || [];
  } catch (error) {
    console.error("Failed to fetch config:", error);
  }
};

const handleSave = async () => {
  saving.value = true;
  try {
    await updateRealNameConfig({
      enabled: form.enabled,
      provider: form.provider,
      block_actions: form.block_actions
    });
    message.success("保存成功");
  } catch (error: any) {
    message.error(error.response?.data?.error || "保存失败");
  } finally {
    saving.value = false;
  }
};

const providerLabel = (provider: any) => {
  const name = String(provider?.name || "");
  const key = String(provider?.key || "");
  if (!key) return name || "-";
  if (!name) return key;
  return `${name} (${key})`;
};

onMounted(() => {
  fetchData();
});
</script>

<style scoped>
.realname-config-page {
  padding: 24px;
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

.form-tip {
  color: var(--text2);
  font-size: 12px;
  margin-top: 4px;
}
</style>
