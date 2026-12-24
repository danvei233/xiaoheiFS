<template>
  <div class="plugins-page">
    <!-- payment-method toggles are host-managed -->
    <div class="page-header">
      <div class="page-title">插件管理<InfoHint label="页面说明" text="管理支付、短信、实名认证及自动化插件的配置与运行状态。" /></div>
      <div class="page-header-actions">
        <t-button theme="default" variant="outline" @click="fetchData" :loading="loading">刷新</t-button>
        <t-button theme="default" variant="outline" @click="openDiscover" :loading="discoverLoading">发现磁盘插件</t-button>
        <FilePicker :upload-file="onInstallUpload"  accept=".zip,.tar.gz,.tgz">
          <t-button theme="primary" variant="base" >安装插件</t-button>
        </FilePicker>
      </div>
    </div>

    <t-card :bordered="false" class="card">
      <div class="filters">
        <ChoiceBar v-model="category" :options="categoryOptions" />
        <SearchField v-model="keyword" placeholder="搜索插件名或标识" style="width: min(260px, 100%)" clearable />
      </div>

      <div v-if="mobile" class="mobile-list">
 <t-loading v-if="loading&&!items.length" text="正在读取已安装插件" />
 <t-empty v-else-if="!filtered.length" description="没有匹配的插件"/>
 <article v-for="record in filtered" :key="rowKey(record)">
 <div class="top">
 <button class="identity" @click="details(record)">
 <img v-if="catalogItem(record)?.Icon" :src="'data:image/png;base64,'+catalogItem(record)?.Icon" alt=""/>
 <span v-else class="fallback">{{title(record)?.slice(0,1)}}</span>
 <span>{{title(record)}}<small>{{categories[record.category]||record.category}} · v{{record.version}} · {{instance(record)}}</small></span>
 </button>
 <t-switch :value="!!record.enabled" :loading="busyKey===rowKey(record)" @change="(v:boolean)=>toggleEnabled(record,v)"/>
 </div>
 <div class="badges"><StatusLabel :color="signatureColor(record.signature_status)">{{signatureLabel(record.signature_status)}}</StatusLabel>
 <StatusLabel :color="record.enabled?healthColor(record.health_status):'default'">{{health(record)}}</StatusLabel>
 <t-link v-if="catalogItem(record)" theme="primary" @click="details(record)">商店详情 ›</t-link></div>
 <div class="actions">
 <t-link v-if="record.category !== 'automation'" theme="primary" @click="openConfig(record)">配置</t-link>
 <t-link v-if="record.category==='payment'" theme="primary" @click="openPaymentMethods(record)">支付方式</t-link>
 <t-link theme="primary" @click="openManifest(record)">能力详情</t-link>
 <t-dropdown v-if="canAddInstance(record)" :options="[{content:'添加实例',value:'add'},{content:'卸载',value:'remove'}]" @click="(v:any)=>v.value==='add'?openCreateInstance(record):removeTarget=record"><t-link>更多 ▾</t-link></t-dropdown>
 <t-link v-else theme="danger" @click="removeTarget=record">卸载</t-link>
 </div>
 </article>
 <t-dialog :visible="!!removeTarget" header="确认卸载插件" width="90vw" @close="removeTarget=null" @confirm="confirmRemove">确认卸载 {{title(removeTarget)}} 吗？</t-dialog>
 </div>
 <RecordTable v-else
        table-layout="fixed"
        :scroll="{ x: 1390 }"
        :columns="columns"
        :data-source="filtered"
        :loading="loading"
        :row-key="rowKey"
        :pagination="false"
      >
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'plugin'">
            <div class="plugin-cell">
              <button class="identity" @click="details(record)">
 <img v-if="catalogItem(record)?.Icon" :src="'data:image/png;base64,'+catalogItem(record)?.Icon" alt=""/>
 <span v-else class="fallback">{{title(record)?.slice(0,1)}}</span>
 {{title(record)}} <small v-if="catalogItem(record)">商店详情 ›</small>
 </button>
              <div class="plugin-meta">
                <span class="mono" :title="rowKey(record)">{{ record.category }}/{{ record.plugin_id }}/{{ record.instance_id || "default" }}</span>
                <StatusLabel color="default" class="mono">v{{ record.version || "-" }}</StatusLabel>
              </div>
            </div>
          </template>

          <template v-else-if="column.key === 'category'">{{categories[record.category]||record.category}}</template>
 <template v-else-if="column.key === 'signature'">
            <StatusLabel :color="signatureColor(record.signature_status)">
              {{ signatureLabel(record.signature_status) }}
            </StatusLabel>
          </template>

          <template v-else-if="column.key === 'instance_id'">
            <span>{{instance(record)}}</span>
          </template>

          <template v-else-if="column.key === 'enabled'">
            <t-switch
              :value="!!record.enabled"
              :loading="busyKey === `${record.category}/${record.plugin_id}/${record.instance_id || 'default'}`"
              @change="(checked:boolean)=>toggleEnabled(record, checked)"
            />
          </template>

          <template v-else-if="column.key === 'health'">
            <div class="health-cell">
              <StatusLabel :color="healthColor(record.health_status)">
                {{ health(record) }}
              </StatusLabel>
              <div class="health-subtle">
                <span v-if="record.last_health_at">最后：{{ formatTime(record.last_health_at) }}</span>
                <span v-else>暂无心跳</span>
                <span v-if="record.health_message" class="health-msg">· {{ record.health_message }}</span>
              </div>
            </div>
          </template>

          <template v-else-if="column.key === 'capabilities'">
            <div class="caps">
              <StatusLabel v-if="record.manifest?.capabilities?.payment" color="blue">
                支付方式 {{ (record.manifest.capabilities.payment.methods || []).length }}
              </StatusLabel>
              <StatusLabel v-if="record.manifest?.capabilities?.sms" color="cyan">短信</StatusLabel>
              <StatusLabel v-if="record.manifest?.capabilities?.kyc" color="purple">实名认证</StatusLabel>
              <StatusLabel v-if="record.manifest?.capabilities?.automation" color="gold">
                自动化功能 {{ (record.manifest.capabilities.automation.features || []).length }}
              </StatusLabel>
              <t-button theme="primary" variant="text"  size="small" @click="openManifest(record)">详情</t-button>
            </div>
          </template>

          <template v-else-if="column.key === 'actions'">
            <t-space :size="2">
              <t-button v-if="canAddInstance(record)" theme="primary" variant="text" size="small" @click="openCreateInstance(record)">添加实例</t-button>
              <t-button theme="primary" variant="text"
                v-if="String(record.category || '') === 'payment'"

                size="small"
                @click="openPaymentMethods(record)"
              >
                支付方式
              </t-button>
              <t-button v-if="record.category !== 'automation'" theme="primary" variant="text" size="small" @click="openConfig(record)">配置</t-button>
              <t-popconfirm content="确定要卸载该插件吗？" @confirm="uninstall(record)">
                <t-button theme="danger" variant="text"   size="small">卸载</t-button>
              </t-popconfirm>
            </t-space>
          </template>
        </template>
      </RecordTable>
    </t-card>

    <!-- Install: admin password (for untrusted/unsigned) -->
    <t-dialog v-model:visible="adminPwdOpen" header="安装确认（非官方签名）" :confirm-loading="installing" @confirm="confirmInstall">
      <NoticeBox
        theme="warning"

        title="该插件未通过官方签名校验，继续安装存在风险。"
        style="margin-bottom: 12px"
      />
      <t-form :data="{ adminPassword }" reset-type="initial" label-align="top">
        <t-form-item label="管理员密码">
          <t-input type="password" v-model="adminPassword" placeholder="请输入管理员密码确认安装" />
        </t-form-item>
      </t-form>
    </t-dialog>

    <!-- Discover modal -->
    <t-dialog v-model:visible="discoverOpen" header="发现磁盘插件（未导入）" width="860px" @confirm="discoverOpen=false">
      <NoticeBox
        theme="info"

        title="这些插件目录已存在于服务端 ./plugins 下，但尚未导入数据库。"
        style="margin-bottom: 12px"
      />
      <RecordTable :scroll="{ x: 980 }" :columns="discoverColumns" :data-source="discovered" :loading="discoverLoading" :pagination="false" :row-key="rowKey">
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'plugin'">
            <div class="plugin-cell">
              <div class="plugin-name">{{ record.name || record.plugin_id }}</div>
              <div class="plugin-meta">
                <span class="mono" :title="rowKey(record)">{{ record.category }}/{{ record.plugin_id }}</span>
                <StatusLabel color="default" class="mono">v{{ record.version || "-" }}</StatusLabel>
              </div>
            </div>
          </template>
          <template v-else-if="column.key === 'signature'">
            <StatusLabel :color="signatureColor(record.signature_status)">{{ signatureLabel(record.signature_status) }}</StatusLabel>
          </template>
          <template v-else-if="column.key === 'platform'">
            <StatusLabel :color="record.entry?.entry_supported ? 'green' : 'red'">
              {{ record.entry?.platform || "-" }}
            </StatusLabel>
            <div class="health-subtle" v-if="!record.entry?.entry_supported">
              支持：{{ (record.entry?.supported_platforms || []).join(", ") || "-" }}
            </div>
          </template>
          <template v-else-if="column.key === 'actions'">
            <t-button theme="primary" variant="text"

              size="small"
              :loading="importBusyKey === `${record.category}/${record.plugin_id}`"
              @click="startImport(record)"
            >
              导入
            </t-button>
          </template>
        </template>
      </RecordTable>
    </t-dialog>

    <!-- Import: admin password (for untrusted/unsigned) -->
    <t-dialog v-model:visible="importPwdOpen" header="导入确认（非官方签名）" :confirm-loading="importing" @confirm="confirmImport">
      <NoticeBox
        theme="warning"

        title="该插件未通过官方签名校验，继续导入存在风险。"
        style="margin-bottom: 12px"
      />
      <t-form :data="{ importAdminPassword }" reset-type="initial" label-align="top">
        <t-form-item label="管理员密码">
          <t-input type="password" v-model="importAdminPassword" placeholder="请输入管理员密码确认导入" />
        </t-form-item>
      </t-form>
    </t-dialog>

    <!-- Create instance -->
    <t-dialog v-model:visible="instanceOpen" header="添加实例" :confirm-loading="instanceCreating" @confirm="confirmCreateInstance">
      <t-form :data="{ instanceId }" reset-type="initial" label-align="top">
        <t-form-item label="实例 ID（可选）">
          <t-input v-model="instanceId" placeholder="留空自动生成" />
        </t-form-item>
      </t-form>
    </t-dialog>

    <!-- Config modal -->
    <t-dialog v-model:visible="configOpen" :header="`配置：${current?.name || current?.plugin_id || ''}`" width="760px" @confirm="saveConfig" :confirm-btn="{ loading: saving, disabled: schemaLoading || !!schemaError || pendingConfirmation }">
      <NoticeBox v-if="schemaError" theme="error"  :title="schemaError" style="margin-bottom: 12px" />
      <t-loading :loading="schemaLoading">
        <JsonSchemaForm v-if="schemaObj" v-model:modelValue="configModel" :schema="schemaObj" :uiSchema="uiObj" />
        <t-divider />
        <t-collapse>
          <t-collapse-panel key="raw" value="raw" header="查看原始 JSON（调试用）">
            <t-textarea :value="prettyConfig" :autosize="{minRows:10,maxRows:Math.max(12,10)}" readonly />
          </t-collapse-panel>
        </t-collapse>
      </t-loading>
    </t-dialog>

    <!-- Manifest drawer -->
    <t-drawer :close-btn="true" :footer="false" v-model:visible="manifestOpen" header="插件能力" size="min(520px, 96vw)">
      <t-descriptions bordered size="small" :column="1">
        <t-descriptions-item label="插件标识">{{ current?.plugin_id }}</t-descriptions-item>
        <t-descriptions-item label="类型">{{ categories[current?.category||""]||current?.category }}</t-descriptions-item>
        <t-descriptions-item label="名称">{{ title(current) }}</t-descriptions-item>
        <t-descriptions-item label="版本">{{ current?.version }}</t-descriptions-item>
        <t-descriptions-item label="签名">{{ signatureLabel(current?.signature_status) }}</t-descriptions-item>
      </t-descriptions>
      <t-divider />
      <PluginCapabilities :data="current?.manifest?.capabilities"/>
      <t-link v-if="catalogItem(current)" theme="primary" @click="details(current)">查看商店介绍 ›</t-link>
    </t-drawer>

    <!-- Payment methods -->
    <t-dialog v-model:visible="methodsOpen" header="支付方式" width="560px" :footer="false">
      <NoticeBox
        theme="info"

        title="这里控制渠道总开关。订单支付和钱包充值可在「平台配置 → 支付设置」分别开关。"
        style="margin-bottom: 12px"
      />
      <t-loading :loading="methodsLoading">
        <RecordTable :scroll="{ x: 680 }" :columns="methodsColumns" :data-source="methodItems" :pagination="false" row-key="method">
          <template #bodyCell="{ column, record }">
            <template v-if="column.key === 'method'">{{ paymentLabel(current?.plugin_id + '.' + record.method, record.method) }}</template>
            <template v-if="column.key === 'enabled'">
              <t-switch
                :value="!!record.enabled"
                :loading="methodBusyKey === record.method"
                @change="(checked:boolean)=>toggleMethod(record.method, checked)"
              />
            </template>
          </template>
        </RecordTable>
      </t-loading>
    </t-dialog>
  </div>
</template>

<script setup lang="ts">
import { paymentLabel } from "@/utils/paymentMethod";
import InfoHint from '@/components/InfoHint.vue';
import { buildAdminUrl } from "@/services/adminPath";
import { useRouter } from "vue-router";
import { categories } from './market'
import type { Item } from './market'
import PluginCapabilities from './PluginCapabilities.vue'
import { forSession } from './pluginCache'
import { useAdminAuthStore } from '@/stores/adminAuth'
import { computed, ref, onUnmounted } from "vue";
import { message } from "@/ui/feedback";
import type { UploadRequestOption } from "@/ui/contracts";
import { clearConfirmations, confirmationPending } from "@/utils/automationOptions";
import JsonSchemaForm from "@/components/forms/JsonSchemaForm.vue";
import {
  createAdminPluginInstance,
  discoverAdminPlugins,
  deleteAdminPluginInstance,
  disableAdminPluginInstance,
  enableAdminPluginInstance,
  getAdminPluginInstanceConfig,
  getAdminPluginInstanceConfigSchema,
  importAdminPluginFromDisk,
  installAdminPlugin,
  listAdminPluginPaymentMethods,
  listAdminPlugins,
  updateAdminPluginPaymentMethod,
  updateAdminPluginInstanceConfig
} from "@/services/admin";
import type { PluginDiscoverItem, PluginListItem, PluginPaymentMethodItem } from "@/services/types";

const props=defineProps<{catalog?:Item[]}>()
const emit=defineEmits<{details:[Item];diskChange:[]}>()
const cache=forSession(useAdminAuthStore().token)
const match=window.matchMedia('(max-width: 760px)')
const mobile=ref(match.matches)
const resize=()=>mobile.value=match.matches
match.addEventListener('change',resize)
onUnmounted(()=>match.removeEventListener('change',resize))
const catalogItem=(r:any)=>props.catalog?.find(p=>p.plugin_id===r?.plugin_id&&p.Category===r?.category)
const title=(r:any)=>catalogItem(r)?.Title||r?.name||r?.plugin_id
function details(r:any){const item=catalogItem(r);if(item)emit('details',item);else openManifest(r)}
const instance=(r:any)=>!r.instance_id||r.instance_id==='default'?'默认实例':r.instance_id
const health=(r:any)=>!r.enabled?'已停用':({ok:'运行正常',degraded:'运行异常',error:'故障',unknown:'状态未知'} as Record<string,string>)[String(r.health_status).replace(/^HEALTH_STATUS_/,'').toLowerCase()]||'等待检测'
const router = useRouter();
const removeTarget=ref<PluginListItem|null>(null)
function confirmRemove(){if(removeTarget.value)uninstall(removeTarget.value);removeTarget.value=null}
const loading = ref(false);
const installing = ref(false);
const saving = ref(false);
const busyKey = ref("");

const instanceOpen = ref(false);
const instanceCreating = ref(false);
const instanceId = ref("");
const instanceTarget = ref<PluginListItem | null>(null);

const items = ref<PluginListItem[]>(cache.installed||[]);
const category = ref<string>("all");
const keyword = ref<string>("");

const categoryOptions = [
  { label: "全部", value: "all" },
  { label: "支付", value: "payment" },
  { label: "短信", value: "sms" },
  { label: "实名认证", value: "kyc" },
  { label: "自动化", value: "automation" }
];

const rowKey = (r: any) => `${r.category}/${r.plugin_id}/${r.instance_id || "default"}`;

const columns = [
  { title: "插件", key: "plugin", width: 320 },
  { title: "类型", dataIndex: "category", key: "category", width: 110 },
  { title: "实例", dataIndex: "instance_id", key: "instance_id", width: 140 },
  { title: "签名", key: "signature", width: 120 },
  { title: "启用", key: "enabled", width: 90 },
  { title: "健康", key: "health", width: 158 },
  { title: "能力", key: "capabilities", width: 172 },
  { title: "操作", key: "actions", width: 280, fixed: "right" }
];

const filtered = computed(() => {
  const kw = keyword.value.trim().toLowerCase();
  return (items.value || []).filter((it) => {
    if (category.value !== "all" && String(it.category || "") !== category.value) return false;
    if (!kw) return true;
    const hay = `${title(it)} ${it.name || ""} ${it.plugin_id || ""} ${it.category || ""} ${it.instance_id || ""}`.toLowerCase();
    return hay.includes(kw);
  });
});

const fetchData = async () => {
  loading.value = true;
  try {
    const res = await listAdminPlugins();
    items.value = (res.data?.items || []) as PluginListItem[];
    cache.installed=items.value;cache.listed=Date.now()
  } catch (e: any) {
    message.error(e?.response?.data?.error || "加载失败");
  } finally {
    loading.value = false;
  }
};
if(!cache.installed||Date.now()-cache.listed>30000)fetchData();

const signatureLabel = (s: any) => {
  if (s === "official") return "官方已验证";
  if (s === "unsigned") return "未签名";
  if (s === "untrusted") return "未知密钥";
  if (s === "local") return "开发者签名";
  if (s === "modified") return "内容被修改";
  if (s === "invalid") return "签名无效";
  return s || "-";
};
const signatureColor = (s: any) => {
  if (s === "official") return "green";
  if (s === "unsigned") return "orange";
  if (s === "untrusted") return "red";
  return "blue";
};
const healthColor = (s: any) => {
  const v = String(s || "").toLowerCase().replace(/^health_status_/,"");
  if (!v) return "default";
  if (v === "ok") return "green";
  if (v === "degraded") return "orange";
  if (v === "error") return "red";
  return "blue";
};
const formatTime = (iso: string) => {
  try {
    const d = new Date(iso);
    return d.toLocaleString();
  } catch {
    return iso;
  }
};

const toggleEnabled = async (record: any, checked: boolean) => {
  const key = `${record.category}/${record.plugin_id}/${record.instance_id || "default"}`;
  busyKey.value = key;
  try {
    if (checked) await enableAdminPluginInstance(record.category, record.plugin_id, record.instance_id || "default");
    else await disableAdminPluginInstance(record.category, record.plugin_id, record.instance_id || "default");
    record.enabled = checked;
    message.success("操作成功");
  } catch (e: any) {
    const data = e?.response?.data || {};
    const code = String(data?.code || "");
    const missing = Array.isArray(data?.missing_fields) ? data.missing_fields.filter(Boolean) : [];
    if (checked && code === "missing_required_config") {
      const hint = missing.length > 0 ? ` 缺少配置: ${missing.join(", ")}` : "";
      message.error(`${String(data?.error || "插件配置不完整")}。${hint}`.trim());
      if (String(record.category || "") === "automation") {
        router.push(buildAdminUrl("catalog"));
      }
    } else {
      message.error(data?.error || "操作失败");
    }
  } finally {
    busyKey.value = "";
  }
};

const canAddInstance = (record: PluginListItem) => ["sms", "kyc"].includes(record.category || "");
const openCreateInstance = (record: PluginListItem) => {
  if (!canAddInstance(record)) return;
  instanceTarget.value = record;
  instanceId.value = "";
  instanceOpen.value = true;
};

const confirmCreateInstance = async () => {
  if (!instanceTarget.value || !canAddInstance(instanceTarget.value)) return;
  instanceCreating.value = true;
  try {
    await createAdminPluginInstance(String(instanceTarget.value.category || ""), String(instanceTarget.value.plugin_id || ""), {
      instance_id: instanceId.value.trim()
    });
    message.success("已保存");
    instanceOpen.value = false;
    await fetchData();
  } catch (e: any) {
    message.error(e?.response?.data?.error || "failed");
  } finally {
    instanceCreating.value = false;
  }
};

// Install flow
const pendingFile = ref<File | null>(null);
const adminPwdOpen = ref(false);
const adminPassword = ref("");

const tryInstall = async (file: File, pwd?: string) => {
  installing.value = true;
  try {
    await installAdminPlugin(file, pwd);
    message.success("安装成功");emit("diskChange");
    adminPwdOpen.value = false;
    adminPassword.value = "";
    pendingFile.value = null;
    fetchData();
    return true;
  } catch (e: any) {
    const status = e?.response?.status;
    const err = e?.response?.data?.error || "安装失败";
    if (status === 403 && String(err).includes("admin_password")) {
      pendingFile.value = file;
      adminPwdOpen.value = true;
      return false;
    }
    message.error(err);
    return false;
  } finally {
    installing.value = false;
  }
};

const onInstallUpload = async (opt: UploadRequestOption) => {
  const file = opt.file as File;
  const ok = await tryInstall(file);
  if (ok) opt.onSuccess?.({}, file as any);
  else opt.onError?.(new Error("install failed"));
};

const confirmInstall = async () => {
  if (!pendingFile.value) return;
  const pwd = adminPassword.value.trim();
  if (!pwd) {
    message.error("请输入管理员密码");
    return;
  }
  await tryInstall(pendingFile.value, pwd);
};

// Discover / import from disk
const discoverOpen = ref(false);
const discoverLoading = ref(false);
const discovered = ref<PluginDiscoverItem[]>([]);
const importBusyKey = ref("");
const importing = ref(false);
const importPwdOpen = ref(false);
const importAdminPassword = ref("");
const importTarget = ref<PluginDiscoverItem | null>(null);

const discoverColumns = [
  { title: "插件", key: "plugin", width: 320 },
  { title: "类型", dataIndex: "category", key: "category", width: 110 },
  { title: "签名", key: "signature", width: 120 },
  { title: "平台", key: "platform", width: 220 },
  { title: "操作", key: "actions", width: 120 }
];

const openDiscover = async () => {
  discoverOpen.value = true;
  discoverLoading.value = true;
  try {
    const res = await discoverAdminPlugins();
    discovered.value = (res.data?.items || []) as PluginDiscoverItem[];
  } catch (e: any) {
    message.error(e?.response?.data?.error || "发现失败");
  } finally {
    discoverLoading.value = false;
  }
};

const doImport = async (item: PluginDiscoverItem, pwd?: string) => {
  const key = `${item.category}/${item.plugin_id}`;
  importBusyKey.value = key;
  importing.value = true;
  try {
    await importAdminPluginFromDisk(String(item.category || ""), String(item.plugin_id || ""), pwd);
    message.success("导入成功");emit("diskChange");
    await openDiscover();
    await fetchData();
  } catch (e: any) {
    const status = e?.response?.status;
    const err = e?.response?.data?.error || "导入失败";
    if (status === 403 && String(err).includes("admin_password")) {
      importTarget.value = item;
      importPwdOpen.value = true;
      return;
    }
    message.error(err);
  } finally {
    importBusyKey.value = "";
    importing.value = false;
  }
};

const startImport = async (item: PluginDiscoverItem) => {
  if (item.signature_status !== "official") {
    importTarget.value = item;
    importPwdOpen.value = true;
    return;
  }
  await doImport(item);
};

const confirmImport = async () => {
  if (!importTarget.value) return;
  const pwd = importAdminPassword.value.trim();
  if (!pwd) {
    message.error("请输入管理员密码");
    return;
  }
  importPwdOpen.value = false;
  const item = importTarget.value;
  importAdminPassword.value = "";
  importTarget.value = null;
  await doImport(item, pwd);
};

const uninstall = async (record: any) => {
  try {
    await deleteAdminPluginInstance(record.category, record.plugin_id, record.instance_id || "default");
    message.success("卸载成功");emit("diskChange");
    fetchData();
  } catch (e: any) {
    message.error(e?.response?.data?.error || "卸载失败");
  }
};

// Config flow
const configOpen = ref(false);
const schemaLoading = ref(false);
const schemaError = ref("");
const current = ref<PluginListItem | null>(null);
const schemaObj = ref<any>(null);
const uiObj = ref<any>(null);
const configModel = ref<Record<string, any>>({});

const prettyConfig = computed(() => {
  try {
    return JSON.stringify(configModel.value || {}, null, 2);
  } catch {
    return String(configModel.value || "");
  }
});

const safeJson = (s: string) => {
  try {
    return JSON.parse(String(s || "{}"));
  } catch {
    return null;
  }
};

const openConfig = async (record: PluginListItem) => {
  if (record.category === "automation") return;
  current.value = record;
  configOpen.value = true;
  schemaLoading.value = true;
  schemaError.value = "";
  schemaObj.value = null;
  uiObj.value = null;
  configModel.value = {};
  try {
    const [schemaRes, cfgRes] = await Promise.all([
      getAdminPluginInstanceConfigSchema(record.category || "", record.plugin_id || "", record.instance_id || "default"),
      getAdminPluginInstanceConfig(record.category || "", record.plugin_id || "", record.instance_id || "default")
    ]);
    const sj = safeJson(schemaRes.data?.json_schema || "{}");
    const uj = safeJson(schemaRes.data?.ui_schema || "{}") || {};
    const cfg = safeJson(cfgRes.data?.config_json || "{}") || {};
    if (!sj || String(sj.type || "") !== "object") {
      schemaError.value = "插件 schema 无法解析或不是 object 类型";
    } else {
      schemaObj.value = sj;
      uiObj.value = uj;
    }
    configModel.value = clearConfirmations(sj?.properties, cfg);
  } catch (e: any) {
    schemaError.value = e?.response?.data?.error || "加载配置失败";
  } finally {
    schemaLoading.value = false;
  }
};

const pendingConfirmation = computed(() => confirmationPending(schemaObj.value?.properties, configModel.value));
const saveConfig = async () => {
  if (!current.value || schemaLoading.value || schemaError.value || pendingConfirmation.value || saving.value) return;
  saving.value = true;
  try {
    const payload = JSON.stringify(configModel.value || {});
    await updateAdminPluginInstanceConfig(
      current.value.category || "",
      current.value.plugin_id || "",
      current.value.instance_id || "default",
      payload
    );
    message.success("保存成功");
    configOpen.value = false;
    fetchData();
  } catch (e: any) {
    message.error(e?.response?.data?.error || "保存失败");
  } finally {
    saving.value = false;
  }
};

// Manifest drawer
const manifestOpen = ref(false);
const openManifest = (record: PluginListItem) => {
  current.value = record;
  manifestOpen.value = true;
};
// Payment method toggles (host-managed)
const methodsOpen = ref(false);
const methodsLoading = ref(false);
const methodBusyKey = ref("");
const methodItems = ref<PluginPaymentMethodItem[]>([]);

const methodsColumns = [
  { title: "支付方式", dataIndex: "method", key: "method" },
  { title: "启用", key: "enabled", width: 120 }
];

const openPaymentMethods = async (record: PluginListItem) => {
  if (String(record.category || "") !== "payment") return;
  current.value = record;
  methodsOpen.value = true;
  methodsLoading.value = true;
  try {
    const res = await listAdminPluginPaymentMethods({
      category: String(record.category || "payment"),
      plugin_id: String(record.plugin_id || ""),
      instance_id: String(record.instance_id || "default")
    });
    methodItems.value = (res.data?.items || []) as PluginPaymentMethodItem[];
  } catch (e: any) {
    message.error(e?.response?.data?.error || "加载失败");
  } finally {
    methodsLoading.value = false;
  }
};

const toggleMethod = async (method: string, enabled: boolean) => {
  const rec = current.value;
  if (!rec) return;
  methodBusyKey.value = method;
  try {
    await updateAdminPluginPaymentMethod({
      category: String(rec.category || "payment"),
      plugin_id: String(rec.plugin_id || ""),
      instance_id: String(rec.instance_id || "default"),
      method,
      enabled
    });
    const it = methodItems.value.find((x) => x.method === method);
    if (it) it.enabled = enabled;
    message.success("已保存");
  } catch (e: any) {
    message.error(e?.response?.data?.error || "failed");
  } finally {
    methodBusyKey.value = "";
  }
};
</script>

<style scoped>
.filters {
  display:flex;
  align-items:center;
  gap:10px;
  flex-wrap:wrap;
}
.filters { justify-content:space-between; margin-bottom:16px }

.filters :deep(.t-radio-group) { max-width:100%; overflow-x:auto }
.plugin-meta span:first-child {
  flex:1; min-width:0; overflow:hidden; white-space:nowrap; text-overflow:ellipsis;
}
.plugin-name { overflow-wrap:anywhere }
.plugin-cell, .plugin-meta { min-width: 0; max-width: 100% }
.plugin-meta { font-size: 12px; }
.plugin-cell {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.plugin-name {
  font-weight: 700;
}
.plugin-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  color: rgba(0, 0, 0, 0.55);
}
.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;
}
.health-cell {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.health-subtle {
  font-size: 12px;
  color: rgba(0, 0, 0, 0.45);
  line-height: 1.2;
}
.health-msg {
  color: rgba(0, 0, 0, 0.55);
}
.caps {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.identity{border:0;background:transparent;display:flex;align-items:center;gap:10px;color:inherit;cursor:pointer;text-align:left;font:inherit;font-weight:600;padding:0;overflow-wrap:anywhere}
.identity img,.fallback{height:36px;width:36px;flex:none}
.fallback{display:grid;place-items:center;background:var(--td-brand-color-light);color:var(--td-brand-color)}
.identity small{color:var(--td-brand-color);font-size:12px;font-weight:400;display:block}
.mobile-list article{padding:16px 0;border-top:1px solid var(--td-component-stroke)}
.top,.actions,.badges{display:flex;align-items:center;gap:10px;justify-content:space-between}
.badges,.actions{flex-wrap:wrap;margin-top:12px;justify-content:flex-start}
.badges :deep(.t-link),.actions :deep(.t-link:last-child){margin-left:auto}
.mobile-list small{color:var(--td-text-color-secondary);margin-top:4px}
@media(max-width:760px){
 .plugins-page .page-header{display:block;margin:0 0 10px}
 .plugins-page .page-header .page-title{display:none}
 .plugins-page .page-header-actions{display:flex;flex-wrap:nowrap;gap:6px;justify-content:flex-end}
 .plugins-page .page-header-actions :deep(.t-button){font-size:13px;padding:0 9px}
 .filters{display:grid;grid-template-columns:minmax(0,1fr);gap:10px}
 .filters :deep(.t-radio-group){flex-wrap:nowrap;white-space:nowrap;display:flex}
 .filters :deep(.t-radio-button){padding:0 7px;flex:1 0 auto;font-size:13px}
 .plugins-page :deep(.t-card__body){padding:12px 14px 0}
}
</style>
