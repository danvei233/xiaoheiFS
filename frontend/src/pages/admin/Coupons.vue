<template>
  <div class="coupon-page">
    <t-card :bordered="false" class="panel">
      <t-tabs v-model="activeTab">
        <t-tab-panel key="groups" value="groups" label="商品组">
          <div class="toolbar">
            <t-button theme="primary" variant="base"  @click="openGroup()">新增商品组</t-button>
          </div>
          <RecordTable :columns="groupColumns" :data-source="groups" row-key="id" :pagination="false">
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'rules'">
                {{ (record.rules || []).length }} 条
              </template>
              <template v-else-if="column.key === 'rule_preview'">
                {{ renderRulePreview(record.rules || []) }}
              </template>
              <template v-else-if="column.key === 'actions'">
                <t-space>
                  <t-button theme="primary" variant="text"  @click="openGroup(record)">编辑</t-button>
                  <t-button theme="danger" variant="text"   @click="removeGroup(record)">删除</t-button>
                </t-space>
              </template>
            </template>
          </RecordTable>
        </t-tab-panel>

        <t-tab-panel key="coupons" value="coupons" label="优惠码">
          <div class="toolbar">
            <t-space>
              <t-button theme="primary" variant="base"  @click="openCoupon()">新增优惠码</t-button>
              <t-button theme="default" variant="outline" @click="batchOpen = true">批量生成</t-button>
            </t-space>
          </div>
          <RecordTable :columns="couponColumns" :data-source="coupons" row-key="id" :pagination="false">
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'discount'">{{ ((record.discount_permille || 0) / 10).toFixed(1) }}%</template>
              <template v-else-if="column.key === 'actions'">
                <t-space>
                  <t-button theme="primary" variant="text"  @click="openCoupon(record)">编辑</t-button>
                  <t-button theme="danger" variant="text"   @click="removeCoupon(record)">删除</t-button>
                </t-space>
              </template>
            </template>
          </RecordTable>
          <t-pagination v-if="couponTotal > couponSize" :current="couponPage" :total="couponTotal"
            :page-size="couponSize" :show-page-size="false" @current-change="fetchCoupons" />
        </t-tab-panel>
      </t-tabs>
    </t-card>

    <t-dialog v-model:visible="groupOpen" :header="groupForm.id ? '编辑商品组' : '新增商品组'" width="980px" @confirm="saveGroup">
      <t-form :data="groupForm" reset-type="initial" label-align="top">
        <t-form-item name="name" label="名称">
          <t-input v-model="groupForm.name" />
        </t-form-item>

        <div class="rule-header">
          <span>商品策略</span>
          <t-button theme="default" variant="outline" size="small" @click="addRule">新增策略</t-button>
        </div>

        <div v-for="(rule, idx) in groupForm.rules" :key="`rule-${idx}`" class="rule-card">
          <div class="rule-card-header">
            <span>策略 {{ idx + 1 }}</span>
            <t-button theme="danger" variant="outline" size="small"  @click="removeRule(idx)" :disabled="groupForm.rules.length <= 1">删除</t-button>
          </div>
          <t-row :gutter="10">
            <t-col :span="4">
              <t-form-item label="范围">
                <t-select v-model="rule.scope" :options="scopeOptions" />
              </t-form-item>
            </t-col>
            <t-col :span="4">
              <t-form-item label="类型">
                <t-select
                  v-model="rule.goods_type_id"
                  clearable
                  :options="goodsTypeOptions"
                  :disabled="!needGoodsType(rule.scope)"
                />
              </t-form-item>
            </t-col>
            <t-col :span="4">
              <t-form-item label="地区">
                <t-select
                  v-model="rule.region_id"
                  clearable
                  :options="regionOptions(rule)"
                  :disabled="!needRegion(rule.scope)"
                />
              </t-form-item>
            </t-col>
            <t-col :span="6">
              <t-form-item label="线路">
                <t-select
                  v-model="rule.plan_group_id"
                  clearable
                  :options="planGroupOptions(rule)"
                  :disabled="!needPlanGroup(rule.scope)"
                />
              </t-form-item>
            </t-col>
            <t-col :span="6">
              <t-form-item label="套餐">
                <t-select
                  v-model="rule.package_id"
                  clearable
                  :options="packageOptions(rule)"
                  :disabled="!needPackage(rule.scope)"
                />
              </t-form-item>
            </t-col>
          </t-row>

          <t-row :gutter="10" v-if="rule.scope === 'addon_config'">
            <t-col :span="3"><t-form-item label="附加CPU"><t-switch v-model="rule.addon_core_enabled" /></t-form-item></t-col>
            <t-col :span="3"><t-form-item label="附加内存"><t-switch v-model="rule.addon_mem_enabled" /></t-form-item></t-col>
            <t-col :span="3"><t-form-item label="附加磁盘"><t-switch v-model="rule.addon_disk_enabled" /></t-form-item></t-col>
            <t-col :span="3"><t-form-item label="附加带宽"><t-switch v-model="rule.addon_bw_enabled" /></t-form-item></t-col>
          </t-row>
        </div>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="couponOpen" :header="couponForm.id ? '编辑优惠码' : '新增优惠码'" @confirm="saveCoupon">
      <t-form :data="couponForm" reset-type="initial" label-align="top">
        <t-row :gutter="10">
          <t-col :span="6"><t-form-item name="code" label="优惠码"><t-input v-model="couponForm.code" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="discount_permille" label="减免（‰，100 即九折）"><t-input-number v-model="couponForm.discount_permille" style="width:100%" :min="1" :max="1000" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="product_group_id" label="商品组"><t-select v-model="couponForm.product_group_id" :options="groupOptions" /></t-form-item></t-col>
          <t-col :span="3"><t-form-item name="total_limit" label="总次数(-1无限)"><t-input-number v-model="couponForm.total_limit" style="width:100%" /></t-form-item></t-col>
          <t-col :span="3"><t-form-item name="per_user_limit" label="单用户(-1无限)"><t-input-number v-model="couponForm.per_user_limit" style="width:100%" /></t-form-item></t-col>
          <t-col :span="3"><t-form-item name="new_user_only" label="仅新用户"><t-switch v-model="couponForm.new_user_only" /></t-form-item></t-col>
          <t-col :span="3"><t-form-item name="active" label="启用"><t-switch v-model="couponForm.active" /></t-form-item></t-col>
        </t-row>
      </t-form>
    </t-dialog>

    <t-dialog v-model:visible="batchOpen" header="批量生成优惠码" @confirm="saveBatch">
      <t-form :data="batchForm" reset-type="initial" label-align="top">
        <t-row :gutter="10">
          <t-col :span="4"><t-form-item name="prefix" label="前缀"><t-input v-model="batchForm.prefix" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="count" label="数量"><t-input-number v-model="batchForm.count" style="width:100%" :min="1" :max="1000" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="length" label="随机长度"><t-input-number v-model="batchForm.length" style="width:100%" :min="4" :max="16" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="discount_permille" label="减免（‰，100 即九折）"><t-input-number v-model="batchForm.discount_permille" style="width:100%" :min="1" :max="1000" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="product_group_id" label="商品组"><t-select v-model="batchForm.product_group_id" :options="groupOptions" /></t-form-item></t-col>
        </t-row>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from "vue";
import { message, Modal } from "@/ui/feedback";
import {
  listCouponGroups,
  createCouponGroup,
  updateCouponGroup,
  deleteCouponGroup,
  listCoupons,
  createCoupon,
  updateCoupon,
  deleteCoupon,
  batchGenerateCoupons,
  listGoodsTypes,
  listRegions,
  listPlanGroups,
  listPackages
} from "@/services/admin";

const activeTab = ref("groups");
const groups = ref([]);
const coupons = ref([]);
const goodsTypes = ref([]);
const regions = ref([]);
const planGroups = ref([]);
const packages = ref([]);

const scopeOptions = [
  { label: "全部(不含附加)", value: "all" },
  { label: "全部附加项", value: "all_addons" },
  { label: "类型", value: "goods_type" },
  { label: "类型-地区", value: "goods_type_region" },
  { label: "类型-地区-线路", value: "plan_group" },
  { label: "类型-地区-线路-套餐", value: "package" },
  { label: "附加项配置(在线路下)", value: "addon_config" }
];

const groupColumns = [
  { title: "ID", dataIndex: "id", width: 80 },
  { title: "名称", dataIndex: "name", width: 220 },
  { title: "策略数", key: "rules", width: 100 },
  { title: "策略预览", key: "rule_preview" },
  { title: "操作", key: "actions", width: 150 }
];
const couponColumns = [
  { title: "ID", dataIndex: "id", width: 80 },
  { title: "优惠码", dataIndex: "code", width: 180 },
  { title: "减免比例", key: "discount", width: 120 },
  { title: "商品组", dataIndex: "product_group_id", width: 120 },
  { title: "策略", key: "policy", customRender: ({ record }) => `总:${record.total_limit} 单:${record.per_user_limit}` },
  { title: "操作", key: "actions", width: 150 }
];

const groupOpen = ref(false);
const couponOpen = ref(false);
const batchOpen = ref(false);

const createEmptyRule = () => ({
  scope: "all",
  goods_type_id: undefined,
  region_id: undefined,
  plan_group_id: undefined,
  package_id: undefined,
  addon_core_enabled: false,
  addon_mem_enabled: false,
  addon_disk_enabled: false,
  addon_bw_enabled: false
});

const groupForm = reactive({
  id: null,
  name: "",
  rules: [createEmptyRule()]
});

const couponForm = reactive({
  id: null,
  code: "",
  discount_permille: 100,
  product_group_id: undefined,
  total_limit: -1,
  per_user_limit: -1,
  new_user_only: false,
  active: true,
  note: ""
});

const batchForm = reactive({
  prefix: "CP",
  count: 20,
  length: 8,
  discount_permille: 100,
  product_group_id: undefined,
  total_limit: -1,
  per_user_limit: -1,
  new_user_only: false,
  active: true,
  note: ""
});

const groupOptions = computed(() => (groups.value || []).map((g) => ({ label: `${g.name} (#${g.id})`, value: g.id })));
const goodsTypeOptions = computed(() => (goodsTypes.value || []).map((item) => ({ label: item.name, value: item.id })));

const needGoodsType = (scope) => ["goods_type", "goods_type_region", "plan_group", "package", "addon_config"].includes(scope);
const needRegion = (scope) => ["goods_type_region", "plan_group"].includes(scope);
const needPlanGroup = (scope) => ["plan_group", "package", "addon_config"].includes(scope);
const needPackage = (scope) => scope === "package";

const regionOptions = (rule) => {
  const gid = Number(rule.goods_type_id || 0);
  return (regions.value || [])
    .filter((item) => !gid || Number(item.goods_type_id) === gid)
    .map((item) => ({ label: item.name, value: item.id }));
};

const planGroupOptions = (rule) => {
  const gid = Number(rule.goods_type_id || 0);
  const rid = Number(rule.region_id || 0);
  return (planGroups.value || [])
    .filter((item) => (!gid || Number(item.goods_type_id) === gid) && (!rid || Number(item.region_id) === rid))
    .map((item) => ({ label: item.name, value: item.id }));
};

const packageOptions = (rule) => {
  const pid = Number(rule.plan_group_id || 0);
  return (packages.value || [])
    .filter((item) => !pid || Number(item.plan_group_id) === pid)
    .map((item) => ({ label: item.name, value: item.id }));
};

const scopeLabel = (scope) => scopeOptions.find((item) => item.value === scope)?.label || scope || "-";

const renderRulePreview = (rules) => {
  if (!rules.length) return "-";
  const first = rules[0];
  const text = scopeLabel(first.scope);
  if (rules.length === 1) return text;
  return `${text} 等 ${rules.length} 条`;
};

const normalizeRule = (rule) => {
  const out = { ...createEmptyRule(), ...(rule || {}) };
  if (!needGoodsType(out.scope)) out.goods_type_id = undefined;
  if (!needRegion(out.scope)) out.region_id = undefined;
  if (!needPlanGroup(out.scope)) out.plan_group_id = undefined;
  if (!needPackage(out.scope)) out.package_id = undefined;
  if (out.scope !== "addon_config") {
    out.addon_core_enabled = false;
    out.addon_mem_enabled = false;
    out.addon_disk_enabled = false;
    out.addon_bw_enabled = false;
  }
  return out;
};

const normalizeRules = (rules) => {
  const list = Array.isArray(rules) ? rules.map(normalizeRule) : [];
  return list.length ? list : [createEmptyRule()];
};

const validateRule = (rule) => {
  if (needGoodsType(rule.scope) && !Number(rule.goods_type_id || 0)) return "请选择类型";
  if (needRegion(rule.scope) && !Number(rule.region_id || 0)) return "请选择地区";
  if (needPlanGroup(rule.scope) && !Number(rule.plan_group_id || 0)) return "请选择线路";
  if (needPackage(rule.scope) && !Number(rule.package_id || 0)) return "请选择套餐";
  return "";
};

const couponPage = ref(1);
const couponSize = 50;
const couponTotal = ref(0);
let couponRequest = 0;
const fetchCoupons = async (page = couponPage.value) => {
  const request = ++couponRequest;
  const { data } = await listCoupons({ limit: couponSize, offset: (page - 1) * couponSize });
  if (request !== couponRequest) return;
  const total = Number(data?.total || 0);
  const last = Math.max(1, Math.ceil(total / couponSize));
  if (page > last) return fetchCoupons(last);
  couponTotal.value = total;
  couponPage.value = page;
  coupons.value = data?.items || [];
};

const fetchAll = async () => {
  const [g, gt, r, pg, p] = await Promise.all([
    listCouponGroups(),
    listGoodsTypes(),
    listRegions({ limit: 1000, offset: 0 }),
    listPlanGroups({ limit: 2000, offset: 0 }),
    listPackages({ limit: 3000, offset: 0 }),
    fetchCoupons()
  ]);
  groups.value = (g.data?.items || []).map((item) => ({ ...item, rules: normalizeRules(item.rules) }));
  goodsTypes.value = gt.data?.items || [];
  regions.value = r.data?.items || [];
  planGroups.value = pg.data?.items || [];
  packages.value = p.data?.items || [];
};

const addRule = () => {
  groupForm.rules.push(createEmptyRule());
};

const removeRule = (idx) => {
  if (groupForm.rules.length <= 1) return;
  groupForm.rules.splice(idx, 1);
};

const openGroup = (record) => {
  if (!record) {
    Object.assign(groupForm, { id: null, name: "", rules: [createEmptyRule()] });
  } else {
    Object.assign(groupForm, {
      id: record.id,
      name: record.name || "",
      rules: normalizeRules(record.rules)
    });
  }
  groupOpen.value = true;
};

const saveGroup = async () => {
  const rules = normalizeRules(groupForm.rules);
  for (const rule of rules) {
    const errText = validateRule(rule);
    if (errText) {
      message.error(errText);
      return;
    }
  }
  const payload = {
    id: groupForm.id,
    name: (groupForm.name || "").trim(),
    rules
  };
  if (!payload.name) {
    message.error("请输入商品组名称");
    return;
  }
  if (groupForm.id) await updateCouponGroup(groupForm.id, payload);
  else await createCouponGroup(payload);
  groupOpen.value = false;
  message.success("保存成功");
  await fetchAll();
};

const removeGroup = (record) =>
  Modal.confirm({
    title: "确认删除商品组？",
    onOk: async () => {
      await deleteCouponGroup(record.id);
      message.success("删除成功");
      await fetchAll();
    }
  });

const openCoupon = (record) => {
  Object.assign(couponForm, { starts_at: null, ends_at: null }, record || {
    id: null,
    code: "",
    discount_permille: 100,
    product_group_id: undefined,
    total_limit: -1,
    per_user_limit: -1,
    new_user_only: false,
    active: true,
    note: ""
  });
  couponOpen.value = true;
};

const saveCoupon = async () => {
  const payload = { ...couponForm };
  const editing = !!couponForm.id;
  if (editing) await updateCoupon(couponForm.id, payload);
  else await createCoupon(payload);
  couponOpen.value = false;
  message.success("保存成功");
  await fetchCoupons(editing ? couponPage.value : 1);
};

const removeCoupon = (record) =>
  Modal.confirm({
    title: "确认删除优惠码？",
    onOk: async () => {
      await deleteCoupon(record.id);
      message.success("删除成功");
      await fetchCoupons();
    }
  });

const saveBatch = async () => {
  await batchGenerateCoupons({ ...batchForm });
  batchOpen.value = false;
  message.success("批量生成完成");
  await fetchCoupons(1);
};

onMounted(fetchAll);
</script>

<style scoped>
.coupon-page { padding: 4px; }
.panel { border-radius: 0; }
.toolbar { margin-bottom: 12px; display: flex; justify-content: flex-end; }
.rule-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  font-weight: 600;
}
.rule-card {
  border: 1px solid var(--border, #e5e7eb);
  border-radius: 0;
  padding: 12px;
  margin-bottom: 10px;
}
.rule-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}
</style>
