<template>
  <div class="page">
    <div class="page-header">
      <div>
        <div class="page-title">用户等级<InfoHint label="页面说明" text="管理用户组、优惠策略与自动审批条件" /></div>
      </div>
      <t-space>
        <t-button theme="default" variant="outline" @click="rebuildAll">重建全部缓存</t-button>
        <t-button theme="primary" variant="base"  @click="openCreateGroup">创建用户组</t-button>
      </t-space>
    </div>

    <t-card title="用户组">
      <RecordTable :columns="groupColumns" :data-source="groups" :pagination="false" row-key="id" :loading="loading.groups">
        <template #bodyCell="{ column, record }">
          <template v-if="column.key === 'name'">
            <t-space>
              <span class="dot" :style="{ backgroundColor: record.color || '#1677ff' }"></span>
              <span>{{ record.name }}</span>
            </t-space>
          </template>
          <template v-else-if="column.key === 'icon'">
            <t-space class="tier-icon-row">
              <component :is="getIconComponent(record.icon)" class="tier-icon" />
              <span>{{ iconLabelByValue(record.icon) }}</span>
            </t-space>
          </template>
          <template v-else-if="column.key === 'auto_approve_enabled'">
            <StatusLabel :color="record.auto_approve_enabled ? 'green' : 'default'">{{ record.auto_approve_enabled ? "开启" : "关闭" }}</StatusLabel>
          </template>
          <template v-else-if="column.key === 'is_default'">
            <StatusLabel :color="record.is_default ? 'blue' : 'default'">{{ record.is_default ? "默认组" : "-" }}</StatusLabel>
          </template>
          <template v-else-if="column.key === 'action'">
            <t-space>
              <t-button theme="primary" variant="text"  @click="selectGroup(record)">管理规则</t-button>
              <t-button theme="primary" variant="text"  @click="openEditGroup(record)">编辑</t-button>
              <t-button theme="primary" variant="text"  @click="rebuildGroup(record)">重建缓存</t-button>
              <t-button theme="danger" variant="text"   :disabled="record.is_default" @click="removeGroup(record)">删除</t-button>
            </t-space>
          </template>
        </template>
      </RecordTable>
    </t-card>

    <t-card class="rule-card" :title="`规则配置${selectedGroup ? ` - ${selectedGroup.name}` : ''}`">
      <t-empty v-if="!selectedGroup" description="请选择一个用户组管理规则" />
      <template v-else>
        <t-tabs v-model="activeTab">
          <t-tab-panel key="discount" value="discount" label="优惠策略">
            <div class="toolbar">
              <t-button theme="primary" variant="base"  :disabled="selectedGroup?.is_default" @click="openCreateDiscount">新增优惠规则</t-button>
            </div>
            <RecordTable
              :columns="discountColumns"
              :data-source="discountRules"
              :pagination="false"
              row-key="id"
              :loading="loading.discounts"
            >
              <template #bodyCell="{ column, record }">
                <template v-if="column.key === 'discount_permille'">
                  {{ renderPermille(record.discount_permille) }}
                </template>
                <template v-else-if="column.key === 'action'">
                  <t-space>
                    <t-button theme="primary" variant="text"  :disabled="selectedGroup?.is_default" @click="openEditDiscount(record)">编辑</t-button>
                    <t-button theme="danger" variant="text"   :disabled="selectedGroup?.is_default" @click="removeDiscount(record)">删除</t-button>
                  </t-space>
                </template>
              </template>
            </RecordTable>
          </t-tab-panel>
          <t-tab-panel key="auto" value="auto" label="自动审批条件">
            <div class="toolbar">
              <t-button theme="primary" variant="base"  :disabled="selectedGroup?.is_default" @click="openCreateAuto">新增审批条件</t-button>
            </div>
            <RecordTable :columns="autoColumns" :data-source="autoRules" :pagination="false" row-key="id" :loading="loading.autoRules">
              <template #bodyCell="{ column, record }">
                <template v-if="column.key === 'conditions_json'">
                  {{ renderAutoConditions(record.conditions_json) }}
                </template>
                <template v-else-if="column.key === 'action'">
                  <t-space>
                    <t-button theme="primary" variant="text"  :disabled="selectedGroup?.is_default" @click="openEditAuto(record)">编辑</t-button>
                    <t-button theme="danger" variant="text"   :disabled="selectedGroup?.is_default" @click="removeAuto(record)">删除</t-button>
                  </t-space>
                </template>
              </template>
            </RecordTable>
          </t-tab-panel>
        </t-tabs>
      </template>
    </t-card>

    <t-dialog v-model:visible="groupModal.open" :header="groupModal.editing ? '编辑用户组' : '创建用户组'" @confirm="saveGroup">
      <t-form :data="groupForm" reset-type="initial" label-align="top">
        <t-form-item name="name" label="名称">
          <t-input v-model="groupForm.name" />
        </t-form-item>
        <t-form-item name="color" label="颜色">
          <div class="color-picker-row">
            <input v-model="groupForm.color" class="color-picker-input" type="color" />
            <StatusLabel>{{ groupForm.color || "#1677ff" }}</StatusLabel>
          </div>
        </t-form-item>
        <t-form-item label="图标">
          <t-select v-model="groupForm.icon"  filterable>
            <t-option v-for="it in iconOptions" :key="it.value" :value="it.value" :label="it.label">
              <t-space class="tier-icon-row">
                <component :is="it.component" class="tier-icon" />
                <span>{{ it.label }}</span>
              </t-space>
            </t-option>
          </t-select>
        </t-form-item>
        <t-form-item name="priority" label="优先级">
          <t-input-number v-model="groupForm.priority" style="width: 100%" :min="1" />
        </t-form-item>
        <t-form-item name="auto_approve_enabled" label="自动审批开关">
          <t-switch v-model="groupForm.auto_approve_enabled" />
        </t-form-item>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="discountModal.open" :header="discountModal.editing ? '编辑优惠规则' : '新增优惠规则'" width="720px" @confirm="saveDiscount">
      <t-form :data="discountForm" reset-type="initial" label-align="top">
        <t-form-item name="scope" label="对象范围">
          <t-select v-model="discountForm.scope" @change="onDiscountScopeChange">
            <t-option label="全部(不含附加项)" value="all">全部(不含附加项)</t-option>
            <t-option label="全部附加项" value="all_addons">全部附加项</t-option>
            <t-option label="类型" value="goods_type">类型</t-option>
            <t-option label="类型-地区" value="goods_type_region">类型-地区</t-option>
            <t-option label="类型-地区-线路" value="plan_group">类型-地区-线路</t-option>
            <t-option label="套餐" value="package">套餐</t-option>
            <t-option label="附加项配置" value="addon_config">附加项配置</t-option>
          </t-select>
        </t-form-item>
        <NoticeBox
          theme="info"

          class="discount-help"
          title="折扣说明"
          description="折扣字段是减免值(‰)。计算公式：最终价 = 原价 × (1 - 折扣/10000)。示例：原价10元，填0=10元，填1000=9元，填2000=8元。"
        />
        <t-row v-if="needsTargetSelection" :gutter="12">
          <t-col :span="3" v-if="needGoodsType">
            <t-form-item name="goods_type_id" label="类型">
              <t-select
                v-model="discountForm.goods_type_id"
                placeholder="请选择类型"
                :options="goodsTypeOptions"
                clearable
                filterable

                @change="onDiscountGoodsTypeChange"
              />
            </t-form-item>
          </t-col>
          <t-col :span="3" v-if="needRegion">
            <t-form-item name="region_id" label="地区">
              <t-select
                v-model="discountForm.region_id"
                placeholder="请选择地区"
                :options="regionOptions"
                clearable
                filterable

                :disabled="!discountForm.goods_type_id"
                @change="onDiscountRegionChange"
              />
            </t-form-item>
          </t-col>
          <t-col :span="3" v-if="needPlanGroup">
            <t-form-item name="plan_group_id" label="线路">
              <t-select
                v-model="discountForm.plan_group_id"
                placeholder="请选择线路"
                :options="planGroupOptions"
                clearable
                filterable

                :disabled="!discountForm.goods_type_id"
                @change="onDiscountPlanGroupChange"
              />
            </t-form-item>
          </t-col>
          <t-col :span="3" v-if="needPackage">
            <t-form-item name="package_id" label="套餐">
              <t-select
                v-model="discountForm.package_id"
                placeholder="请选择套餐"
                :options="packageOptions"
                clearable
                filterable

                :disabled="!discountForm.plan_group_id"
              />
            </t-form-item>
          </t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="4"><t-form-item name="discount_permille" label="折扣(‰)"><t-input-number v-model="discountForm.discount_permille" style="width: 100%" :min="0" :max="10000" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="fixed_price" label="固定价格(分,套餐)"><t-input-number v-model="discountForm.fixed_price" style="width: 100%" :min="0" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="add_core_permille" label="核心附加折扣(‰)"><t-input-number v-model="discountForm.add_core_permille" style="width: 100%" :min="0" :max="10000" /></t-form-item></t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="4"><t-form-item name="add_mem_permille" label="内存附加折扣(‰)"><t-input-number v-model="discountForm.add_mem_permille" style="width: 100%" :min="0" :max="10000" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="add_disk_permille" label="磁盘附加折扣(‰)"><t-input-number v-model="discountForm.add_disk_permille" style="width: 100%" :min="0" :max="10000" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="add_bw_permille" label="带宽附加折扣(‰)"><t-input-number v-model="discountForm.add_bw_permille" style="width: 100%" :min="0" :max="10000" /></t-form-item></t-col>
        </t-row>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="autoModal.open" :header="autoModal.editing ? '编辑自动审批条件' : '新增自动审批条件'" width="680px" @confirm="saveAuto">
      <t-form :data="autoForm" reset-type="initial" label-align="top">
        <t-row :gutter="12">
          <t-col :span="6"><t-form-item name="duration_days" label="时长(天,-1无限)"><t-input-number v-model="autoForm.duration_days" style="width: 100%" :min="-1" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="sort_order" label="排序"><t-input-number v-model="autoForm.sort_order" style="width: 100%" :min="0" /></t-form-item></t-col>
        </t-row>
        <t-form-item label="审批条件">
          <div class="auto-hint">同一条规则内为 AND；不同规则记录之间为 OR。</div>
          <div class="auto-condition-list">
            <div v-for="(item, idx) in autoFormConditions" :key="idx" class="auto-condition-row">
              <t-select
                v-model="item.metric"
                class="auto-select"
                :options="metricOptions"
                placeholder="条件数"
              />
              <t-select
                v-model="item.operator"
                class="auto-select auto-operator"
                :options="operatorOptions"
                placeholder="算符"
              />
              <t-input-number
                v-model="item.value"
                class="auto-input"
                placeholder="目标数"
                style="width: 100%"
              />
              <t-button theme="danger" variant="outline"  @click="removeAutoCondition(idx)">删除</t-button>
            </div>
            <t-button theme="default" variant="outline" @click="addAutoCondition">添加条件</t-button>
          </div>
        </t-form-item>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup>
import InfoHint from '@/components/InfoHint.vue';
import { computed, reactive, ref } from "vue";
import { message, Modal } from "@/ui/feedback";
import { MemberIcon as CrownOutlined, ActivityIcon as FireOutlined, GiftIcon as GiftOutlined, HeartIcon as HeartOutlined, RocketIcon as RocketOutlined, SecuredIcon as SafetyCertificateOutlined, StarIcon as StarOutlined, ActivityIcon as ThunderboltOutlined, CertificateIcon as TrophyOutlined } from "tdesign-icons-vue-next";
import {
  createUserTierAutoRule,
  createUserTierDiscountRule,
  createUserTierGroup,
  deleteUserTierAutoRule,
  deleteUserTierDiscountRule,
  deleteUserTierGroup,
  listUserTierAutoRules,
  listUserTierDiscountRules,
  listUserTierGroups,
  listGoodsTypes,
  listRegions,
  listPlanGroups,
  listPackages,
  rebuildUserTierCaches,
  updateUserTierAutoRule,
  updateUserTierDiscountRule,
  updateUserTierGroup
} from "@/services/admin";

const loading = reactive({
  groups: false,
  discounts: false,
  autoRules: false
});
const groups = ref([]);
const selectedGroup = ref(null);
const activeTab = ref("discount");
const discountRules = ref([]);
const autoRules = ref([]);
const goodsTypes = ref([]);
const regions = ref([]);
const planGroups = ref([]);
const packages = ref([]);

const groupColumns = [
  { title: "名称", key: "name" },
  { title: "图标", dataIndex: "icon", key: "icon", width: 130 },
  { title: "优先级", dataIndex: "priority", key: "priority", width: 90 },
  { title: "自动审批", key: "auto_approve_enabled", width: 100 },
  { title: "默认组", key: "is_default", width: 90 },
  { title: "操作", key: "action", width: 280 }
];

const discountColumns = [
  { title: "范围", dataIndex: "scope", key: "scope" },
  { title: "折扣", dataIndex: "discount_permille", key: "discount_permille", width: 110 },
  { title: "固定价(分)", dataIndex: "fixed_price", key: "fixed_price", width: 120 },
  { title: "类型/地区/线路/套餐", key: "obj", customRender: ({ record }) => renderRuleTarget(record) },
  { title: "操作", key: "action", width: 140 }
];

const autoColumns = [
  { title: "排序", dataIndex: "sort_order", key: "sort_order", width: 90 },
  { title: "时长(天)", dataIndex: "duration_days", key: "duration_days", width: 110 },
  { title: "条件(JSON)", dataIndex: "conditions_json", key: "conditions_json" },
  { title: "操作", key: "action", width: 140 }
];

const groupModal = reactive({ open: false, editing: null });
const discountModal = reactive({ open: false, editing: null });
const autoModal = reactive({ open: false, editing: null });

const groupForm = reactive({ name: "", color: "#1677ff", icon: "badge", priority: 10, auto_approve_enabled: true });
const discountForm = reactive({
  scope: "all",
  goods_type_id: 0,
  region_id: 0,
  plan_group_id: 0,
  package_id: 0,
  discount_permille: 1000,
  fixed_price: null,
  add_core_permille: 1000,
  add_mem_permille: 1000,
  add_disk_permille: 1000,
  add_bw_permille: 1000
});
const autoForm = reactive({ duration_days: -1, sort_order: 10, conditions_json: "[]" });
const autoFormConditions = ref([]);
const iconOptions = [
  { value: "badge", label: "认证徽章", component: SafetyCertificateOutlined },
  { value: "star", label: "星标", component: StarOutlined },
  { value: "crown", label: "皇冠", component: CrownOutlined },
  { value: "rocket", label: "火箭", component: RocketOutlined },
  { value: "trophy", label: "奖杯", component: TrophyOutlined },
  { value: "fire", label: "火焰", component: FireOutlined },
  { value: "thunder", label: "闪电", component: ThunderboltOutlined },
  { value: "gift", label: "礼物", component: GiftOutlined },
  { value: "heart", label: "爱心", component: HeartOutlined }
];

const renderPermille = (permille) => `${Number(permille || 0) / 10}%`;
const readItems = (res) => res?.data?.items || res?.items || [];
const metricOptions = [
  { label: "注册时长(月)", value: "register_months" },
  { label: "用户钱包余额(元)", value: "wallet_balance" }
];
const operatorOptions = [
  { label: "大于", value: "gt" },
  { label: "小于", value: "lt" },
  { label: "等于", value: "eq" }
];
const isValidMetric = (v) => metricOptions.some((it) => it.value === v);
const isValidOperator = (v) => operatorOptions.some((it) => it.value === v);
const parseConditionsJSON = (raw) => {
  const text = String(raw || "").trim();
  if (!text) {
    return [];
  }
  try {
    const parsed = JSON.parse(text);
    if (!Array.isArray(parsed)) {
      return [];
    }
    return parsed
      .map((it) => ({
        metric: String(it?.metric || "").trim(),
        operator: String(it?.operator || "").trim(),
        value: Number(it?.value ?? 0)
      }))
      .filter((it) => isValidMetric(it.metric) && isValidOperator(it.operator) && Number.isFinite(it.value));
  } catch (_) {
    return [];
  }
};
const addAutoCondition = () => {
  autoFormConditions.value.push({ metric: "register_months", operator: "gt", value: 0 });
};
const removeAutoCondition = (idx) => {
  autoFormConditions.value.splice(idx, 1);
};
const metricLabel = (metric) => {
  const found = metricOptions.find((it) => it.value === metric);
  return found?.label || metric || "-";
};
const operatorLabel = (operator) => {
  const found = operatorOptions.find((it) => it.value === operator);
  return found?.label || operator || "-";
};
const renderAutoConditions = (raw) => {
  const conditions = parseConditionsJSON(raw);
  if (!conditions.length) {
    return "任意";
  }
  return conditions.map((it) => `${metricLabel(it.metric)} ${operatorLabel(it.operator)} ${it.value}`).join(" AND ");
};
const toNumber = (v) => {
  const n = Number(v);
  return Number.isFinite(n) ? n : 0;
};
const normalizeScope = (scope) => {
  if (scope === "goods_type_region_plan_group") {
    return "plan_group";
  }
  return scope || "all";
};
const normalizeGoodsType = (row) => ({
  id: Number(row?.id ?? row?.ID ?? 0) || 0,
  code: row?.code ?? row?.Code ?? "",
  name: row?.name ?? row?.Name ?? ""
});
const normalizeRegion = (row) => ({
  id: Number(row?.id ?? row?.ID ?? 0) || 0,
  goods_type_id: Number(row?.goods_type_id ?? row?.GoodsTypeID ?? 0) || 0,
  name: row?.name ?? row?.Name ?? ""
});
const normalizePlanGroup = (row) => ({
  id: Number(row?.id ?? row?.ID ?? 0) || 0,
  goods_type_id: Number(row?.goods_type_id ?? row?.GoodsTypeID ?? 0) || 0,
  region_id: Number(row?.region_id ?? row?.RegionID ?? 0) || 0,
  name: row?.name ?? row?.Name ?? ""
});
const normalizePackage = (row) => ({
  id: Number(row?.id ?? row?.ID ?? 0) || 0,
  goods_type_id: Number(row?.goods_type_id ?? row?.GoodsTypeID ?? 0) || 0,
  plan_group_id: Number(row?.plan_group_id ?? row?.PlanGroupID ?? 0) || 0,
  name: row?.name ?? row?.Name ?? ""
});

const goodsTypeNameMap = computed(() => {
  const map = new Map();
  goodsTypes.value.forEach((item) => map.set(Number(item.id), item.name || `#${item.id}`));
  return map;
});
const regionNameMap = computed(() => {
  const map = new Map();
  regions.value.forEach((item) => map.set(Number(item.id), item.name || `#${item.id}`));
  return map;
});
const planGroupNameMap = computed(() => {
  const map = new Map();
  planGroups.value.forEach((item) => map.set(Number(item.id), item.name || `#${item.id}`));
  return map;
});
const packageNameMap = computed(() => {
  const map = new Map();
  packages.value.forEach((item) => map.set(Number(item.id), item.name || `#${item.id}`));
  return map;
});

const goodsTypeOptions = computed(() =>
  goodsTypes.value.map((item) => ({ label: item.name || `#${item.id}`, value: Number(item.id) }))
);
const regionOptions = computed(() => {
  const goodsTypeID = toNumber(discountForm.goods_type_id);
  return regions.value
    .filter((item) => !goodsTypeID || Number(item.goods_type_id) === goodsTypeID)
    .map((item) => ({ label: item.name || `#${item.id}`, value: Number(item.id) }));
});
const planGroupOptions = computed(() => {
  const goodsTypeID = toNumber(discountForm.goods_type_id);
  const regionID = toNumber(discountForm.region_id);
  return planGroups.value
    .filter((item) => !goodsTypeID || Number(item.goods_type_id) === goodsTypeID)
    .filter((item) => !regionID || Number(item.region_id) === regionID)
    .map((item) => ({ label: item.name || `#${item.id}`, value: Number(item.id) }));
});
const packageOptions = computed(() => {
  const goodsTypeID = toNumber(discountForm.goods_type_id);
  const planGroupID = toNumber(discountForm.plan_group_id);
  return packages.value
    .filter((item) => !goodsTypeID || Number(item.goods_type_id) === goodsTypeID)
    .filter((item) => !planGroupID || Number(item.plan_group_id) === planGroupID)
    .map((item) => ({ label: item.name || `#${item.id}`, value: Number(item.id) }));
});

const needGoodsType = computed(() =>
  ["goods_type", "goods_type_region", "plan_group", "addon_config", "package"].includes(discountForm.scope)
);
const needRegion = computed(() =>
  ["goods_type_region", "plan_group", "addon_config", "package"].includes(discountForm.scope)
);
const needPlanGroup = computed(() => ["plan_group", "addon_config", "package"].includes(discountForm.scope));
const needPackage = computed(() => discountForm.scope === "package");
const needsTargetSelection = computed(() => needGoodsType.value || needRegion.value || needPlanGroup.value || needPackage.value);

const renderRuleTarget = (record) => {
  const gtID = Number(record.goods_type_id || 0);
  const regionID = Number(record.region_id || 0);
  const planID = Number(record.plan_group_id || 0);
  const pkgID = Number(record.package_id || 0);
  const gt = gtID > 0 ? goodsTypeNameMap.value.get(gtID) || `#${gtID}` : "-";
  const region = regionID > 0 ? regionNameMap.value.get(regionID) || `#${regionID}` : "-";
  const plan = planID > 0 ? planGroupNameMap.value.get(planID) || `#${planID}` : "-";
  const pkg = pkgID > 0 ? packageNameMap.value.get(pkgID) || `#${pkgID}` : "-";
  return `${gt}/${region}/${plan}/${pkg}`;
};
const getIconComponent = (name) => {
  const key = String(name || "").trim().toLowerCase();
  const found = iconOptions.find((it) => it.value === key);
  return found?.component || SafetyCertificateOutlined;
};
const iconLabelByValue = (name) => {
  const key = String(name || "").trim().toLowerCase();
  const found = iconOptions.find((it) => it.value === key);
  return found?.label || key || "-";
};

const loadGoodsTypes = async () => {
  const res = await listGoodsTypes();
  goodsTypes.value = readItems(res).map(normalizeGoodsType).filter((item) => item.id > 0);
};
const loadRegions = async (goodsTypeId) => {
  const params = goodsTypeId ? { goods_type_id: goodsTypeId } : undefined;
  const res = await listRegions(params);
  regions.value = readItems(res).map(normalizeRegion).filter((item) => item.id > 0);
};
const loadPlanGroups = async (goodsTypeId, regionId) => {
  const params = goodsTypeId ? { goods_type_id: goodsTypeId } : undefined;
  const res = await listPlanGroups(params);
  const items = readItems(res).map(normalizePlanGroup).filter((item) => item.id > 0);
  planGroups.value = regionId ? items.filter((it) => Number(it.region_id) === Number(regionId)) : items;
};
const loadPackages = async (goodsTypeId, planGroupId) => {
  const params = {};
  if (goodsTypeId) {
    params.goods_type_id = goodsTypeId;
  }
  if (planGroupId) {
    params.plan_group_id = planGroupId;
  }
  const res = await listPackages(Object.keys(params).length ? params : undefined);
  packages.value = readItems(res).map(normalizePackage).filter((item) => item.id > 0);
};

const normalizeDiscountTargetByScope = () => {
  if (!needGoodsType.value) {
    discountForm.goods_type_id = 0;
  }
  if (!needRegion.value) {
    discountForm.region_id = 0;
  }
  if (!needPlanGroup.value) {
    discountForm.plan_group_id = 0;
  }
  if (!needPackage.value) {
    discountForm.package_id = 0;
  }
};

const onDiscountScopeChange = async () => {
  normalizeDiscountTargetByScope();
  if (needGoodsType.value && goodsTypes.value.length === 0) {
    await loadGoodsTypes();
  }
  if (needRegion.value) {
    await loadRegions(discountForm.goods_type_id);
  } else {
    regions.value = [];
  }
  if (needPlanGroup.value) {
    await loadPlanGroups(discountForm.goods_type_id, discountForm.region_id);
  } else {
    planGroups.value = [];
  }
  if (needPackage.value) {
    await loadPackages(discountForm.goods_type_id, discountForm.plan_group_id);
  } else {
    packages.value = [];
  }
};

const onDiscountGoodsTypeChange = async () => {
  discountForm.region_id = 0;
  discountForm.plan_group_id = 0;
  discountForm.package_id = 0;
  await Promise.all([
    needRegion.value ? loadRegions(discountForm.goods_type_id) : Promise.resolve()
  ]);
  planGroups.value = [];
  packages.value = [];
};

const onDiscountRegionChange = async () => {
  discountForm.plan_group_id = 0;
  discountForm.package_id = 0;
  if (needPlanGroup.value) {
    await loadPlanGroups(discountForm.goods_type_id, discountForm.region_id);
  }
  packages.value = [];
};

const onDiscountPlanGroupChange = async () => {
  discountForm.package_id = 0;
  if (needPackage.value) {
    await loadPackages(discountForm.goods_type_id, discountForm.plan_group_id);
  }
};

const fetchGroups = async () => {
  loading.groups = true;
  try {
    const res = await listUserTierGroups();
    groups.value = res.data?.items || [];
    if (!selectedGroup.value && groups.value.length) {
      selectGroup(groups.value[0]);
    } else if (selectedGroup.value) {
      const next = groups.value.find((g) => g.id === selectedGroup.value.id);
      selectedGroup.value = next || null;
    }
  } finally {
    loading.groups = false;
  }
};

const fetchDiscounts = async () => {
  if (!selectedGroup.value?.id) return;
  loading.discounts = true;
  try {
    const res = await listUserTierDiscountRules(selectedGroup.value.id);
    discountRules.value = res.data?.items || [];
  } finally {
    loading.discounts = false;
  }
};

const fetchAutoRules = async () => {
  if (!selectedGroup.value?.id) return;
  loading.autoRules = true;
  try {
    const res = await listUserTierAutoRules(selectedGroup.value.id);
    autoRules.value = res.data?.items || [];
  } finally {
    loading.autoRules = false;
  }
};

const selectGroup = async (group) => {
  selectedGroup.value = group;
  await Promise.all([fetchDiscounts(), fetchAutoRules()]);
};

const openCreateGroup = () => {
  Object.assign(groupForm, { name: "", color: "#1677ff", icon: "badge", priority: 10, auto_approve_enabled: true });
  groupModal.editing = null;
  groupModal.open = true;
};

const openEditGroup = (record) => {
  Object.assign(groupForm, {
    name: record.name || "",
    color: record.color || "#1677ff",
    icon: record.icon || "badge",
    priority: record.priority || 10,
    auto_approve_enabled: !!record.auto_approve_enabled
  });
  groupModal.editing = record;
  groupModal.open = true;
};

const saveGroup = async () => {
  try {
    if (groupModal.editing?.id) {
      await updateUserTierGroup(groupModal.editing.id, { ...groupForm });
      message.success("用户组已更新");
    } else {
      await createUserTierGroup({ ...groupForm });
      message.success("用户组已创建");
    }
    groupModal.open = false;
    await fetchGroups();
  } catch (e) {
    message.error(e.response?.data?.error || "保存失败");
  }
};

const removeGroup = (record) => {
  Modal.confirm({
    title: "确认删除",
    content: `确定删除用户组 ${record.name} 吗？`,
    onOk: async () => {
      try {
        await deleteUserTierGroup(record.id);
        message.success("已删除");
        await fetchGroups();
      } catch (e) {
        message.error(e.response?.data?.error || "删除失败");
      }
    }
  });
};

const rebuildAll = async () => {
  await rebuildUserTierCaches();
  message.success("已触发全量缓存重建");
};

const rebuildGroup = async (record) => {
  await rebuildUserTierCaches(record.id);
  message.success("已触发分组缓存重建");
};

const openCreateDiscount = () => {
  Object.assign(discountForm, {
    scope: "all",
    goods_type_id: 0,
    region_id: 0,
    plan_group_id: 0,
    package_id: 0,
    discount_permille: 1000,
    fixed_price: null,
    add_core_permille: 1000,
    add_mem_permille: 1000,
    add_disk_permille: 1000,
    add_bw_permille: 1000
  });
  regions.value = [];
  planGroups.value = [];
  packages.value = [];
  discountModal.editing = null;
  discountModal.open = true;
};

const openEditDiscount = async (record) => {
  Object.assign(discountForm, {
    scope: normalizeScope(record.scope),
    goods_type_id: record.goods_type_id || 0,
    region_id: record.region_id || 0,
    plan_group_id: record.plan_group_id || 0,
    package_id: record.package_id || 0,
    discount_permille: record.discount_permille ?? 1000,
    fixed_price: record.fixed_price ?? null,
    add_core_permille: record.add_core_permille ?? 1000,
    add_mem_permille: record.add_mem_permille ?? 1000,
    add_disk_permille: record.add_disk_permille ?? 1000,
    add_bw_permille: record.add_bw_permille ?? 1000
  });
  await onDiscountScopeChange();
  if (needPlanGroup.value) {
    await loadPlanGroups(discountForm.goods_type_id, discountForm.region_id);
  }
  if (needPackage.value) {
    await loadPackages(discountForm.goods_type_id, discountForm.plan_group_id);
  }
  discountModal.editing = record;
  discountModal.open = true;
};

const saveDiscount = async () => {
  try {
    if (!selectedGroup.value?.id) return;
    if (selectedGroup.value?.is_default) {
      message.error("默认组不允许配置规则");
      return;
    }
    if (needGoodsType.value && !toNumber(discountForm.goods_type_id)) {
      message.error("请选择类型");
      return;
    }
    if (needRegion.value && !toNumber(discountForm.region_id)) {
      message.error("请选择地区");
      return;
    }
    if (needPlanGroup.value && !toNumber(discountForm.plan_group_id)) {
      message.error("请选择线路");
      return;
    }
    if (needPackage.value && !toNumber(discountForm.package_id)) {
      message.error("请选择套餐");
      return;
    }
    normalizeDiscountTargetByScope();
    const payload = { ...discountForm, scope: normalizeScope(discountForm.scope) };
    if (discountModal.editing?.id) {
      await updateUserTierDiscountRule(selectedGroup.value.id, discountModal.editing.id, payload);
      message.success("优惠规则已更新");
    } else {
      await createUserTierDiscountRule(selectedGroup.value.id, payload);
      message.success("优惠规则已创建");
    }
    discountModal.open = false;
    await fetchDiscounts();
  } catch (e) {
    message.error(e.response?.data?.error || "保存失败");
  }
};

const removeDiscount = (record) => {
  Modal.confirm({
    title: "确认删除",
    content: "确定删除该优惠规则吗？",
    onOk: async () => {
      try {
        await deleteUserTierDiscountRule(selectedGroup.value.id, record.id);
        message.success("已删除");
        await fetchDiscounts();
      } catch (e) {
        message.error(e.response?.data?.error || "删除失败");
      }
    }
  });
};

const openCreateAuto = () => {
  Object.assign(autoForm, { duration_days: -1, sort_order: 10, conditions_json: "[]" });
  autoFormConditions.value = [{ metric: "register_months", operator: "gt", value: 0 }];
  autoModal.editing = null;
  autoModal.open = true;
};

const openEditAuto = (record) => {
  const conditions = parseConditionsJSON(record.conditions_json);
  Object.assign(autoForm, {
    duration_days: record.duration_days ?? -1,
    sort_order: record.sort_order ?? 10,
    conditions_json: record.conditions_json || "[]"
  });
  autoFormConditions.value = conditions;
  autoModal.editing = record;
  autoModal.open = true;
};

const saveAuto = async () => {
  try {
    if (!selectedGroup.value?.id) return;
    if (selectedGroup.value?.is_default) {
      message.error("默认组不允许配置审批规则");
      return;
    }
    const conditions = autoFormConditions.value.map((it) => ({
      metric: String(it.metric || "").trim(),
      operator: String(it.operator || "").trim(),
      value: Number(it.value)
    }));
    const invalid = conditions.some(
      (it) => !isValidMetric(it.metric) || !isValidOperator(it.operator) || !Number.isFinite(it.value)
    );
    if (invalid) {
      message.error("审批条件存在无效项");
      return;
    }
    autoForm.conditions_json = JSON.stringify(conditions);
    if (autoModal.editing?.id) {
      await updateUserTierAutoRule(selectedGroup.value.id, autoModal.editing.id, { ...autoForm });
      message.success("审批规则已更新");
    } else {
      await createUserTierAutoRule(selectedGroup.value.id, { ...autoForm });
      message.success("审批规则已创建");
    }
    autoModal.open = false;
    await fetchAutoRules();
  } catch (e) {
    message.error(e.response?.data?.error || "保存失败");
  }
};

const removeAuto = (record) => {
  Modal.confirm({
    title: "确认删除",
    content: "确定删除该审批规则吗？",
    onOk: async () => {
      try {
        await deleteUserTierAutoRule(selectedGroup.value.id, record.id);
        message.success("已删除");
        await fetchAutoRules();
      } catch (e) {
        message.error(e.response?.data?.error || "删除失败");
      }
    }
  });
};

fetchGroups();
loadGoodsTypes();
</script>

<style scoped>
.rule-card {
  margin-top: 16px;
}

.toolbar {
  margin-bottom: 12px;
}

.discount-help {
  margin-bottom: 12px;
}

.dot {
  width: 10px;
  height: 10px;
  border-radius: 999px;
  display: inline-block;
}

.tier-icon-row {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.tier-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  line-height: 1;
}

.color-picker-row {
  display: inline-flex;
  align-items: center;
  gap: 10px;
}

.color-picker-input {
  width: 44px;
  height: 32px;
  padding: 0;
  border: none;
  background: transparent;
  cursor: pointer;
}

.auto-hint {
  margin-bottom: 8px;
  color: rgba(0, 0, 0, 0.45);
}

.auto-condition-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.auto-condition-row {
  display: grid;
  grid-template-columns: 1fr 120px 1fr auto;
  gap: 8px;
  align-items: center;
}

.auto-select {
  width: 100%;
}

.auto-operator {
  min-width: 120px;
}

.auto-input {
  width: 100%;
}
</style>
