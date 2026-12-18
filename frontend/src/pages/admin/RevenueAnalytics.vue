<template>
  <div class="page admin-page">
    <div class="page-header">
      <div>
        <div class="page-title">收入统计<InfoHint label="统计口径" text="按订单确认收入统计，可按商品、地区和用户查看明细。" /></div>
      </div>
      <t-space>
        <StatusLabel v-if="viewport.md" color="processing">口径：订单确认收入</StatusLabel>
        <t-button theme="default" variant="outline" :loading="exporting" @click="onExportAudit">{{ viewport.md ? "导出审计 CSV" : "导出 CSV" }}</t-button>
        <t-button theme="default" variant="outline" :loading="store.loading || userRankLoading" @click="reloadAll"><template #icon><RefreshIcon /></template>刷新</t-button>
      </t-space>
    </div>

    <NoticeBox
      v-if="!canView"
      theme="warning"

      title="当前账号缺少收入统计权限"
      style="margin-bottom: 12px"
    />

    <template v-else>
      <t-card :bordered="false" class="filter-card">
        <t-row :gutter="[12, 12]" align="middle">
          <t-col flex="auto">
            <t-space wrap class="revenue-filters">
              <t-select
                v-model="query.goods_type_id"
                style="width: 180px"
                placeholder="选择类型"
                :options="goodsTypeOptions"
                filterable

                clearable
                @change="onGoodsTypeChange"
              />

              <t-select
                v-model="query.region_id"
                style="width: 180px"
                placeholder="选择地区"
                :options="regionOptions"
                :disabled="!query.goods_type_id"
                filterable

                clearable
                @change="onRegionChange"
              />

              <t-select
                v-model="query.line_id"
                style="width: 180px"
                placeholder="选择线路"
                :options="lineOptions"
                :disabled="!query.region_id"
                filterable

                clearable
                @change="onLineChange"
              />

              <t-select
                v-model="query.package_id"
                style="width: 220px"
                placeholder="选择套餐"
                :options="packageOptions"
                :disabled="!query.line_id"
                filterable

                clearable
                @change="onPackageChange"
              />

              <t-input-number
                v-model="query.user_id" theme="normal"
                style="width: 160px"
                :min="1"
                :decimal-places="0"
                placeholder="用户ID"
                @change="onUserFilterChange"
              />

              <CalendarField kind="range" v-model="rangeValue" @change="onRangeChange" />
            </t-space>
          </t-col>
          <t-col>
            <t-space>
              <t-button theme="primary" variant="base"  :loading="store.loading" @click="reloadAll">查询</t-button>
              <t-button theme="default" variant="outline" @click="onResetFilters">重置</t-button>
            </t-space>
          </t-col>
        </t-row>

        <t-divider style="margin: 12px 0" />

        <t-row justify="space-between" align="middle" :gutter="[12, 8]">
          <t-col :xs="12" :md="7" :lg="6">
            <t-space wrap>
              <span class="subtle">快捷时间：</span>
              <ChoiceBar v-model="quickRangeKey" :options="quickRangeOptions" @change="onQuickRangeChange" />
            </t-space>
          </t-col>
          <t-col v-if="hasActiveFilters" :xs="12" :md="5" :lg="6">
            <t-space wrap class="active-filters">
              <span class="subtle">当前筛选：</span>
              <StatusLabel v-if="query.goods_type_id" color="blue">类型: {{ lookupLabel(goodsTypeOptions, query.goods_type_id) }}</StatusLabel>
              <StatusLabel v-if="query.region_id" color="geekblue">地区: {{ lookupLabel(regionOptions, query.region_id) }}</StatusLabel>
              <StatusLabel v-if="query.line_id" color="cyan">线路: {{ lookupLabel(lineOptions, query.line_id) }}</StatusLabel>
              <StatusLabel v-if="query.package_id" color="purple">套餐: {{ lookupLabel(packageOptions, query.package_id) }}</StatusLabel>
              <StatusLabel v-if="query.user_id" color="green">用户: {{ query.user_id }}</StatusLabel>
            </t-space>
          </t-col>
        </t-row>
      </t-card>

      <t-row :gutter="16" class="analytics-row analytics-row-kpi">
        <t-col :xs="12" :sm="6" :lg="3">
          <t-card :bordered="false" :loading="store.loading" class="kpi-card kpi-card-revenue">
            <MetricValue title="总收入" :value="Number(centsToYuan(overview.summary?.total_revenue_cents))" prefix="¥" :decimal-places="2" />
            <div class="kpi-sub-row">
              <span class="subtle">订单数：{{ overview.summary?.order_count || 0 }}</span>
              <StatusLabel :color="periodCompare.color">{{ periodCompare.tag }}</StatusLabel>
            </div>
          </t-card>
        </t-col>
        <t-col :xs="12" :sm="6" :lg="3">
          <t-card :bordered="false" :loading="store.loading" class="kpi-card kpi-card-mom">
            <MetricValue title="环比变化" :value="periodCompare.percentText || '0.00%'" />
            <div class="kpi-trend-row" :class="periodCompare.className">
              <ArrowUpOutlined v-if="periodCompare.className === 'compare-up'" />
              <ArrowDownOutlined v-else-if="periodCompare.className === 'compare-down'" />
              <MinusOutlined v-else />
              <span>{{ periodCompare.tag }}</span>
            </div>
            <div class="compare-line" :class="periodCompare.className">
              {{ periodCompare.text }}
            </div>
          </t-card>
        </t-col>
        <t-col :xs="12" :sm="6" :lg="3">
          <t-card :bordered="false" :loading="store.loading" class="kpi-card kpi-card-yoy">
            <MetricValue title="同比" :value="formatRatio(overview.summary?.yoy_ratio, overview.summary?.yoy_comparable)" />
            <div class="kpi-dual-row">
              <span :class="ratioClass(overview.summary?.yoy_ratio, overview.summary?.yoy_comparable)">
                <ArrowUpOutlined v-if="ratioArrow(overview.summary?.yoy_ratio, overview.summary?.yoy_comparable) === 'up'" />
                <ArrowDownOutlined v-else-if="ratioArrow(overview.summary?.yoy_ratio, overview.summary?.yoy_comparable) === 'down'" />
                <MinusOutlined v-else />
                同比
              </span>
              <span :class="ratioClass(overview.summary?.mom_ratio, overview.summary?.mom_comparable)">
                <ArrowUpOutlined v-if="ratioArrow(overview.summary?.mom_ratio, overview.summary?.mom_comparable) === 'up'" />
                <ArrowDownOutlined v-else-if="ratioArrow(overview.summary?.mom_ratio, overview.summary?.mom_comparable) === 'down'" />
                <MinusOutlined v-else />
                环比
              </span>
            </div>
          </t-card>
        </t-col>
        <t-col :xs="12" :sm="6" :lg="3">
          <t-card :bordered="false" :loading="store.loading" class="kpi-card kpi-card-net">
            <template #title>
              <t-space :size="6">
                <span>当前页明细净额</span>
                <t-tooltip content="仅统计当前明细表这一页（非全量筛选结果）">
                  <InfoCircleOutlined class="kpi-help-icon" />
                </t-tooltip>
              </t-space>
            </template>
            <MetricValue :value="Number(centsToYuan(detailInsight.net_cents))" prefix="¥" :decimal-places="2" />
            <div class="kpi-trend-row" :class="netTrend.className">
              <ArrowUpOutlined v-if="netTrend.arrow === 'up'" />
              <ArrowDownOutlined v-else-if="netTrend.arrow === 'down'" />
              <MinusOutlined v-else />
              <span>{{ netTrend.text }}</span>
            </div>
            <div class="subtle">退款订单：{{ detailInsight.refund_count }}，活跃用户：{{ detailInsight.user_count }}</div>
          </t-card>
        </t-col>
      </t-row>

      <t-row :gutter="16" class="analytics-row">
        <t-col :xs="12" :lg="6">
          <t-card :bordered="false" title="收入占比（可点下钻）" class="chart-card">
            <PieChart :data="shareChartData" @slice-click="onShareSliceClick" />
            <div class="share-leader-board">
              <div class="leader-title">结构贡献 Top3</div>
              <div v-for="it in shareLeaders" :key="it.dimension_id" class="leader-item">
                <div class="leader-name">{{ it.dimension_name }}</div>
                <div class="leader-values">
                  <span>¥{{ centsToYuan(it.revenue_cents) }}</span>
                  <span>{{ (Number(it.ratio || 0) * 100).toFixed(2) }}%</span>
                </div>
                <t-progress :percentage="Number((Number(it.ratio || 0) * 100).toFixed(2))" size="small" :label="false" />
              </div>
            </div>
          </t-card>
        </t-col>
        <t-col :xs="12" :lg="6">
          <t-card :bordered="false" title="收入趋势" class="chart-card">
            <LineChart
              :data="trendChartData"
              :y-axis-value-formatter="formatTrendYValue"
              :tooltip-value-formatter="formatTrendTooltipValue"
            />
            <t-row :gutter="12" class="trend-insight-row">
              <t-col :span="4">
                <MetricValue title="峰值日" :value="trendInsight.peakLabel" />
                <div class="subtle">¥{{ trendInsight.peakAmount }}</div>
              </t-col>
              <t-col :span="4">
                <MetricValue title="低谷日" :value="trendInsight.lowLabel" />
                <div class="subtle">¥{{ trendInsight.lowAmount }}</div>
              </t-col>
              <t-col :span="4">
                <MetricValue title="最新日" :value="trendInsight.latestLabel" />
                <div class="subtle">¥{{ trendInsight.latestAmount }}</div>
              </t-col>
            </t-row>
          </t-card>
        </t-col>
      </t-row>

      <t-row :gutter="16" class="analytics-row data-row">
        <t-col :xs="12" :lg="4">
          <t-card :bordered="false" :loading="store.loading || userRankLoading" class="top-card">
            <t-tabs v-model="leftPanelTab" size="small">
              <t-tab-panel key="dimension" value="dimension" label="维度Top5">
                <RecordsList :data-source="topList" size="small" :locale="{ emptyText: '暂无数据' }">
                  <template #renderItem="{ item }">
                    <t-list-item class="drill-item" @click="onDrillDown(item)">
                      <div class="top-item-left">
                        <StatusLabel :color="item.rank <= 3 ? 'gold' : 'default'">#{{ item.rank }}</StatusLabel>
                        <span>{{ item.dimension_name }}</span>
                      </div>
                      <div class="top-item-right">
                        <strong>¥{{ centsToYuan(item.revenue_cents) }}</strong>
                        <span class="subtle">{{ ((Number(item.ratio || 0) * 100) || 0).toFixed(2) }}%</span>
                      </div>
                    </t-list-item>
                  </template>
                </RecordsList>
              </t-tab-panel>
              <t-tab-panel key="user" value="user" label="用户消费榜">
                <RecordsList :data-source="userRankList" size="small" :locale="{ emptyText: '当前筛选下无用户消费数据' }">
                  <template #renderItem="{ item }">
                    <t-list-item class="drill-item" @click="openUserFinance(item.user_id)">
                      <div class="top-item-left">
                        <StatusLabel :color="item.rank <= 3 ? 'gold' : 'default'">#{{ item.rank }}</StatusLabel>
                        <t-avatar size="22px" :image="userAvatar(item.user_id)">{{ String(item.user_id || "").slice(-2) }}</t-avatar>
                        <span>{{ formatUserLabel(item.user_id) }}</span>
                      </div>
                      <div class="top-item-right">
                        <strong>¥{{ centsToYuan(item.revenue_cents) }}</strong>
                        <span class="subtle">{{ item.order_count }} 单</span>
                      </div>
                    </t-list-item>
                  </template>
                </RecordsList>
              </t-tab-panel>
            </t-tabs>
          </t-card>
        </t-col>
        <t-col :xs="12" :lg="8">
          <t-card :bordered="false" title="明细表" :loading="store.loading" class="detail-card">
            <RecordTable
              :data-source="details"
              :columns="columns"
              :pagination="pagination"
              :scroll="{ x: 980 }"
              size="middle"
              row-key="payment_id"
              @change="onTableChange"
            >
              <template #bodyCell="{ column, text, record }">
                <template v-if="column.key === 'order_no'">
                  <t-typography-text class="order-no-text" :copyable="!!text">{{ text || "-" }}</t-typography-text>
                </template>
                <template v-else-if="column.key === 'user_id'">
                  <t-space size="small">
                    <t-avatar size="22px" :image="userAvatar(Number(text || 0))">{{ String(text || "").slice(-2) }}</t-avatar>
                    <t-button theme="primary" variant="text"  size="small" @click="openUserFinance(Number(text || 0))">{{ formatUserLabel(Number(text || 0)) }}</t-button>
                  </t-space>
                </template>
                <template v-else-if="column.key === 'amount_cents'">
                  <span :class="amountClass(Number(text || 0))">
                    {{ amountPrefix(Number(text || 0)) }}¥{{ centsToYuan(Math.abs(Number(text || 0))) }}
                  </span>
                </template>
                <template v-else-if="column.key === 'status'">
                  <StatusLabel :color="statusMeta(record.status).badge" :text="statusMeta(record.status).text" />
                </template>
                <template v-else-if="column.key === 'paid_at'">
                  <span class="subtle">{{ formatDateTime(String(text || '')) }}</span>
                </template>
              </template>
            </RecordTable>
          </t-card>
        </t-col>
      </t-row>

      <t-drawer v-if="userFinanceOpen" :close-btn="true" :footer="false"
        v-model:visible="userFinanceOpen"
        size="760px"
        :header="`用户财务详情 #${selectedUserId || '-'}`"
        @close="onCloseUserFinance"
      >
        <t-loading :loading="userFinanceLoading">
          <t-descriptions :column="viewport.md ? 2 : 1" bordered size="small">
            <t-descriptions-item label="用户">
              <t-space size="small">
                <t-avatar size="24px" :image="userAvatar(selectedUserId)">{{ String(selectedUserId || "").slice(-2) }}</t-avatar>
                <span>{{ formatUserLabel(selectedUserId) }}</span>
              </t-space>
            </t-descriptions-item>
            <t-descriptions-item label="邮箱">{{ userFinanceProfile?.email || "-" }}</t-descriptions-item>
            <t-descriptions-item label="总收入贡献">¥{{ centsToYuan(userFinanceSummary.total_revenue_cents) }}</t-descriptions-item>
            <t-descriptions-item label="订单数">{{ userFinanceSummary.order_count }}</t-descriptions-item>
            <t-descriptions-item label="净收入订单">{{ userFinanceSummary.positive_order_count }}</t-descriptions-item>
            <t-descriptions-item label="退款/负数订单">{{ userFinanceSummary.negative_order_count }}</t-descriptions-item>
            <t-descriptions-item label="客单价">¥{{ centsToYuan(userFinanceSummary.avg_order_cents) }}</t-descriptions-item>
            <t-descriptions-item label="最近支付时间">{{ userFinanceSummary.last_paid_at || "-" }}</t-descriptions-item>
          </t-descriptions>

          <t-divider />

          <t-space style="margin-bottom: 12px">
            <t-button theme="primary" variant="base"  @click="applyUserFilterFromDrawer">按此用户筛选主视图</t-button>
          </t-space>

          <RecordTable
            :data-source="userFinanceRows"
            :columns="columns"
            :pagination="false"
            :scroll="{ x: 980 }"
            size="small"
            row-key="payment_id"
          >
            <template #bodyCell="{ column, text, record }">
              <template v-if="column.key === 'order_no'">
                <t-typography-text class="order-no-text" :copyable="!!text">{{ text || "-" }}</t-typography-text>
              </template>
              <template v-else-if="column.key === 'user_id'">
                <t-space size="small">
                  <t-avatar size="20px" :image="userAvatar(Number(text || 0))">{{ String(text || "").slice(-2) }}</t-avatar>
                  <span>{{ formatUserLabel(Number(text || 0)) }}</span>
                </t-space>
              </template>
              <template v-else-if="column.key === 'amount_cents'">
                <span :class="amountClass(Number(text || 0))">
                  {{ amountPrefix(Number(text || 0)) }}¥{{ centsToYuan(Math.abs(Number(text || 0))) }}
                </span>
              </template>
              <template v-else-if="column.key === 'status'">
                <StatusLabel :color="statusMeta(record.status).badge" :text="statusMeta(record.status).text" />
              </template>
              <template v-else-if="column.key === 'paid_at'">
                <span class="subtle">{{ formatDateTime(String(text || '')) }}</span>
              </template>
            </template>
          </RecordTable>
        </t-loading>
      </t-drawer>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import dayjs, { Dayjs } from "dayjs";
import { message, useBreakpoints } from "@/ui/feedback";
import type { TablePaginationConfig } from "@/ui/contracts";
import InfoHint from "@/components/InfoHint.vue";
import { RefreshIcon, ArrowDownIcon as ArrowDownOutlined, ArrowUpIcon as ArrowUpOutlined, InfoCircleIcon as InfoCircleOutlined, MinusIcon as MinusOutlined } from "tdesign-icons-vue-next";
import PieChart from "@/components/Charts/PieChart.vue";
import LineChart from "@/components/Charts/LineChart.vue";
import { useRevenueAnalyticsStore } from "@/stores/revenueAnalytics";
import { useAdminAuthStore } from "@/stores/adminAuth";
import {
  exportRevenueAnalyticsAudit,
  getAdminUserDetail,
  listUserIdentities,
  getRevenueAnalyticsDetails,
  listGoodsTypes,
  listPackages,
  listPlanGroups,
  listRegions
} from "@/services/admin";
import type { Line, Package, RevenueAnalyticsDetailRecord, RevenueAnalyticsLevel, RevenueAnalyticsQuery } from "@/services/types";

const viewport = useBreakpoints();
const store = useRevenueAnalyticsStore();
const adminAuth = useAdminAuthStore();

const defaultRange = (): [Dayjs, Dayjs] => [dayjs().subtract(1, "month").startOf("day"), dayjs().endOf("day")];
const rangeValue = ref<[Dayjs, Dayjs]>(defaultRange());
const quickRangeOptions = [
  { label: "今天", value: "today" },
  { label: "近7天", value: "7d" },
  { label: "近30天", value: "30d" },
  { label: "本月", value: "month" }
];
const quickRangeKey = ref<string>("30d");
const regionRows = ref<any[]>([]);
const lineRows = ref<Line[]>([]);
const packageRows = ref<Package[]>([]);
const leftPanelTab = ref<"dimension" | "user">("dimension");
const userRankLoading = ref(false);
const userRankList = ref<Array<{ rank: number; user_id: number; revenue_cents: number; order_count: number }>>([]);
const userFinanceOpen = ref(false);
const userFinanceLoading = ref(false);
const exporting = ref(false);
const selectedUserId = ref<number>();
const userFinanceProfile = ref<any>(null);
const userFinanceRows = ref<RevenueAnalyticsDetailRecord[]>([]);
const userMetaMap = ref<Record<number, { username?: string; avatar?: string; email?: string }>>({});
const userFinanceSummary = ref({
  total_revenue_cents: 0,
  order_count: 0,
  positive_order_count: 0,
  negative_order_count: 0,
  avg_order_cents: 0,
  last_paid_at: ""
});

const query = computed({
  get: () => store.query,
  set: (v) => store.setQuery(v)
});

const inferLevelFromSelection = (): RevenueAnalyticsLevel => {
  if (!query.value.goods_type_id) return "overall";
  if (query.value.package_id) return "package";
  if (query.value.line_id) return "line";
  if (query.value.region_id) return "region";
  return "goods_type";
};

const syncInferredLevel = () => {
  store.setQuery({ level: inferLevelFromSelection() });
};

const hasPermission = (required: string): boolean => {
  const requiredPerm = String(required || "").trim();
  if (!requiredPerm) return true;
  const perms = Array.isArray(adminAuth.profile?.permissions) ? adminAuth.profile.permissions : [];
  if (!perms.length) return false;
  for (const p of perms) {
    if (p === "*" || p === requiredPerm) return true;
    if (typeof p === "string" && p.endsWith("*")) {
      const prefix = p.slice(0, -1);
      if (requiredPerm.startsWith(prefix)) return true;
    }
  }
  return false;
};

const canView = computed(() => hasPermission("dashboard.revenue") || hasPermission("dashboard.revenue_analytics_overview"));

const goodsTypeOptions = ref<Array<{ label: string; value: number }>>([]);
const regionOptions = computed(() =>
  regionRows.value.map((it: any) => ({ label: String(it.name || it.Name || `地区-${it.id || it.ID}`), value: Number(it.id || it.ID) }))
);
const lineOptions = computed(() => {
  const uniq = new Map<number, { label: string; value: number }>();
  for (const row of lineRows.value) {
    const lineID = Number(row.line_id || 0);
    if (!lineID || uniq.has(lineID)) continue;
    uniq.set(lineID, { label: `${row.name || "线路"} (${lineID})`, value: lineID });
  }
  return Array.from(uniq.values());
});
const packageOptions = computed(() => {
  const lineId = Number(query.value.line_id || 0);
  if (!lineId) return [];
  return packageRows.value
    .filter((pkg: Package) => {
      const plan = lineRows.value.find((ln: Line) => Number(ln.id) === Number(pkg.plan_group_id));
      return Number(plan?.line_id || 0) === lineId;
    })
    .map((pkg: Package) => ({ label: String(pkg.name || `套餐-${pkg.id}`), value: Number(pkg.id) }));
});

const overview = computed(() => store.overview || {});
const details = computed(() => store.details || []);
const topList = computed(() => store.top || []);
const hasActiveFilters = computed(() => !!(query.value.goods_type_id || query.value.region_id || query.value.line_id || query.value.package_id || query.value.user_id));
const detailInsight = computed(() => {
  const rows = details.value || [];
  let net = 0;
  let refund = 0;
  const users = new Set<number>();
  for (const row of rows) {
    const amount = Number(row.amount_cents || 0);
    net += amount;
    if (amount < 0) refund += 1;
    const uid = Number(row.user_id || 0);
    if (uid > 0) users.add(uid);
  }
  return {
    net_cents: net,
    refund_count: refund,
    user_count: users.size
  };
});
const shareLeaders = computed(() => {
  const items = overview.value.share_items || [];
  return items.slice(0, 3);
});
const trendInsight = computed(() => {
  const items = (store.trend || []).map((it: any) => ({
    label: String(it.bucket || "-"),
    value: Number(it.revenue_cents || 0) / 100
  }));
  if (!items.length) {
    return { peakLabel: "-", peakAmount: "0.00", lowLabel: "-", lowAmount: "0.00", latestLabel: "-", latestAmount: "0.00" };
  }
  let peak = items[0];
  let low = items[0];
  for (const it of items) {
    if (it.value > peak.value) peak = it;
    if (it.value < low.value) low = it;
  }
  const latest = items[items.length - 1];
  return {
    peakLabel: peak.label,
    peakAmount: peak.value.toFixed(2),
    lowLabel: low.label,
    lowAmount: low.value.toFixed(2),
    latestLabel: latest.label,
    latestAmount: latest.value.toFixed(2)
  };
});
const periodCompare = computed(() => {
  const current = Number(overview.value.summary?.total_revenue_cents || 0);
  const ratio = overview.value.summary?.mom_ratio;
  const comparable = !!overview.value.summary?.mom_comparable && ratio != null;
  if (!comparable || ratio == null || ratio <= -1) {
    return { color: "default", tag: "不可比", className: "compare-neutral", text: "暂无可比数据", percentText: "" };
  }
  const previous = current / (1 + ratio);
  const delta = current - previous;
  const up = delta >= 0;
  return {
    color: up ? "success" : "error",
    tag: up ? "增长" : "下降",
    className: up ? "compare-up" : "compare-down",
    text: `${up ? "增长" : "下降"} ¥${(Math.abs(delta) / 100).toFixed(2)}`,
    percentText: `${up ? "+" : "-"}${Math.abs(ratio * 100).toFixed(2)}%`
  };
});
const netTrend = computed(() => {
  const net = Number(detailInsight.value.net_cents || 0);
  if (net > 0) return { arrow: "up", className: "compare-up", text: "净流入" as const };
  if (net < 0) return { arrow: "down", className: "compare-down", text: "净流出" as const };
  return { arrow: "flat", className: "compare-neutral", text: "收支持平" as const };
});

const shareChartData = computed(() => {
  const items = overview.value.share_items || [];
  return items.map((it: any) => ({
    name: it.dimension_name,
    value: Number(it.revenue_cents || 0),
    dimension_id: Number(it.dimension_id || 0)
  }));
});

const trendChartData = computed(() => {
  const items = store.trend || [];
  return {
    labels: items.map((it: any) => it.bucket || ""),
    values: items.map((it: any) => Number(it.revenue_cents || 0) / 100)
  };
});

const columns = [
  { title: "支付ID", dataIndex: "payment_id", key: "payment_id", width: 110 },
  { title: "订单号", dataIndex: "order_no", key: "order_no", width: 220, ellipsis: true },
  { title: "用户", dataIndex: "user_id", key: "user_id", width: 220 },
  { title: "金额", dataIndex: "amount_cents", key: "amount_cents", width: 140 },
  { title: "状态", dataIndex: "status", key: "status", width: 120 },
  { title: "支付时间", dataIndex: "paid_at", key: "paid_at", width: 210 }
];

const pagination = computed<TablePaginationConfig>(() => ({
  current: Number(store.query.page || 1),
  pageSize: Number(store.query.page_size || 20),
  total: Number(store.detailTotal || 0),
  showSizeChanger: true
}));

const centsToYuan = (val?: number) => (Number(val || 0) / 100).toFixed(2);
const formatTrendYValue = (value?: number) => `¥${Number(value || 0).toFixed(2)}`;
const formatTrendTooltipValue = (value?: number) => `¥${Number(value || 0).toFixed(2)}`;
const formatDateTime = (value: string) => {
  if (!value) return "-";
  const d = dayjs(value);
  return d.isValid() ? d.format("YYYY-MM-DD HH:mm:ss") : value;
};
const amountClass = (value: number) => {
  if (value > 0) return "amount-up";
  if (value < 0) return "amount-down";
  return "amount-neutral";
};
const amountPrefix = (value: number) => {
  if (value > 0) return "+";
  if (value < 0) return "-";
  return "";
};
const setUserMeta = (id: number, payload: any) => {
  if (!id) return;
  const existing = userMetaMap.value[id] || {};
  userMetaMap.value[id] = {
    username: String(payload?.username || payload?.Username || existing.username || "").trim(),
    avatar: String(payload?.avatar || payload?.avatar_url || payload?.AvatarURL || existing.avatar || "").trim(),
    email: String(payload?.email || payload?.Email || existing.email || "").trim()
  };
};
const ensureUserMeta = async (ids: number[]) => {
  const unique = Array.from(new Set(ids.map((v) => Number(v || 0)).filter((v) => v > 0)));
  const missing = unique.filter((id) => !userMetaMap.value[id]?.username && !userMetaMap.value[id]?.avatar);
  if (!hasPermission("user.list")) return;
  for (let i = 0; i < missing.length; i += 100) {
    try {
      const { data } = await listUserIdentities(missing.slice(i, i + 100));
      data.items.forEach(user => setUserMeta(Number(user.id), user));
    } catch {
      // Keep the financial totals available when a lookup fails.
    }
  }
};
const formatUserLabel = (id?: number) => {
  const uid = Number(id || 0);
  if (!uid) return "未知用户";
  const username = userMetaMap.value[uid]?.username;
  return username || `ID ${uid}`;
};
const userAvatar = (id?: number) => {
  const uid = Number(id || 0);
  if (!uid) return "";
  return userMetaMap.value[uid]?.avatar || "";
};
const statusMeta = (status: string) => {
  const s = String(status || "").toLowerCase();
  if (s === "approved" || s === "active") return { badge: "success" as const, text: "已完成" };
  if (s === "pending_payment") return { badge: "processing" as const, text: "待支付" };
  if (s === "pending_review") return { badge: "warning" as const, text: "待审核" };
  if (s === "canceled") return { badge: "default" as const, text: "已取消" };
  if (s === "failed" || s === "rejected") return { badge: "error" as const, text: "失败" };
  return { badge: "default" as const, text: s || "-" };
};
const lookupLabel = (source: Array<{ label: string; value: number }>, value: number | undefined) => {
  const id = Number(value || 0);
  if (!id) return "-";
  return source.find((it) => Number(it.value) === id)?.label || String(id);
};
const detectQuickRangeKey = (from: Dayjs, to: Dayjs) => {
  const now = dayjs();
  if (from.isSame(now.startOf("day")) && to.isSame(now.endOf("day"))) return "today";
  if (from.isSame(now.subtract(6, "day").startOf("day")) && to.isSame(now.endOf("day"))) return "7d";
  if (from.isSame(now.subtract(1, "month").startOf("day")) && to.isSame(now.endOf("day"))) return "30d";
  if (from.isSame(now.startOf("month")) && to.isSame(now.endOf("day"))) return "month";
  return "30d";
};

const formatRatio = (ratio?: number | null, comparable?: boolean) => {
  if (!comparable || ratio == null) return "不可比";
  return `${(ratio * 100).toFixed(2)}%`;
};
const ratioArrow = (ratio?: number | null, comparable?: boolean) => {
  if (!comparable || ratio == null) return "flat";
  if (ratio > 0) return "up";
  if (ratio < 0) return "down";
  return "flat";
};
const ratioClass = (ratio?: number | null, comparable?: boolean) => {
  const flag = ratioArrow(ratio, comparable);
  if (flag === "up") return "compare-up";
  if (flag === "down") return "compare-down";
  return "compare-neutral";
};

const ensureQueryValid = (silent = false) => {
  const level = inferLevelFromSelection();
  if (level === "overall") return true;
  if (level === "region" && !query.value.region_id) {
    if (!silent) message.warning("当前层级为地区，请选择地区");
    return false;
  }
  if (level === "line" && (!query.value.region_id || !query.value.line_id)) {
    if (!silent) message.warning("当前层级为线路，请先选择地区和线路");
    return false;
  }
  if (level === "package" && (!query.value.region_id || !query.value.line_id || !query.value.package_id)) {
    if (!silent) message.warning("当前层级为套餐，请先选择地区、线路和套餐");
    return false;
  }
  return true;
};

const loadGoodsTypes = async () => {
  const res = await listGoodsTypes();
  const items = res.data?.items || [];
  goodsTypeOptions.value = items.map((it: any) => ({ label: String(it.name || it.Name || "类型"), value: Number(it.id || it.ID) }));
};

const loadRegions = async () => {
  if (!query.value.goods_type_id) {
    regionRows.value = [];
    return;
  }
  const res = await listRegions({ goods_type_id: query.value.goods_type_id });
  regionRows.value = res.data?.items || [];
};

const loadLines = async () => {
  if (!query.value.goods_type_id || !query.value.region_id) {
    lineRows.value = [];
    return;
  }
  const res = await listPlanGroups({
    goods_type_id: query.value.goods_type_id,
    region_id: query.value.region_id
  });
  lineRows.value = (res.data?.items || []) as Line[];
};

const loadPackages = async () => {
  if (!query.value.goods_type_id || !query.value.region_id) {
    packageRows.value = [];
    return;
  }
  const res = await listPackages({ goods_type_id: query.value.goods_type_id });
  packageRows.value = (res.data?.items || []) as Package[];
};

const onGoodsTypeChange = async (value?: number) => {
  store.setQuery({
    goods_type_id: Number(value || 0) || undefined,
    region_id: undefined,
    line_id: undefined,
    package_id: undefined
  });
  syncInferredLevel();
  await loadRegions();
  lineRows.value = [];
  packageRows.value = [];
};

const onRegionChange = async (value?: number) => {
  store.setQuery({
    region_id: Number(value || 0) || undefined,
    line_id: undefined,
    package_id: undefined
  });
  syncInferredLevel();
  await loadLines();
  await loadPackages();
};

const onLineChange = async (value?: number) => {
  store.setQuery({
    line_id: Number(value || 0) || undefined,
    package_id: undefined
  });
  syncInferredLevel();
  await loadPackages();
};

const onPackageChange = (value?: number) => {
  store.setQuery({ package_id: Number(value || 0) || undefined });
  syncInferredLevel();
};

const onUserFilterChange = (value?: number | null) => {
  store.setQuery({ user_id: Number(value || 0) || undefined, page: 1 });
};

const fetchAllDetailRows = async (extra: Partial<RevenueAnalyticsQuery> = {}) => {
  const base = {
    ...store.query,
    page: 1,
    page_size: 200,
    sort_field: "paid_at" as const,
    sort_order: "desc" as const,
    ...extra
  };
  const rows: RevenueAnalyticsDetailRecord[] = [];
  let page = 1;
  let total = 0;
  const pageSize = Number(base.page_size || 200);
  for (;;) {
    const res = await getRevenueAnalyticsDetails({ ...base, page });
    const items = (res.data?.items || []) as RevenueAnalyticsDetailRecord[];
    total = Number(res.data?.total || 0);
    rows.push(...items);
    if (items.length < pageSize || rows.length >= total || page >= 50) {
      break;
    }
    page += 1;
  }
  return rows;
};

const refreshUserRanking = async () => {
  userRankLoading.value = true;
  try {
    const rows = await fetchAllDetailRows({ user_id: undefined });
    const agg = new Map<number, { revenue_cents: number; orders: Set<number> }>();
    for (const row of rows) {
      const uid = Number(row.user_id || 0);
      if (!uid) continue;
      if (!agg.has(uid)) {
        agg.set(uid, { revenue_cents: 0, orders: new Set<number>() });
      }
      const item = agg.get(uid)!;
      item.revenue_cents += Number(row.amount_cents || 0);
      if (row.order_id) item.orders.add(Number(row.order_id));
    }
    const ranked = Array.from(agg.entries())
      .map(([userID, item]) => ({
        user_id: userID,
        revenue_cents: item.revenue_cents,
        order_count: item.orders.size
      }))
      .sort((a, b) => b.revenue_cents - a.revenue_cents)
      .slice(0, 20)
      .map((it, idx) => ({ ...it, rank: idx + 1 }));
    userRankList.value = ranked;
    await ensureUserMeta(ranked.map((it) => it.user_id));
  } finally {
    userRankLoading.value = false;
  }
};

const onRangeChange = (vals: [Dayjs, Dayjs] | null) => {
  if (!vals || vals.length !== 2) return;
  quickRangeKey.value = detectQuickRangeKey(vals[0].startOf("day"), vals[1].endOf("day"));
  store.setQuery({
    from_at: vals[0].startOf("day").toISOString(),
    to_at: vals[1].endOf("day").toISOString()
  });
};

const applyQuickRange = (key: string) => {
  const now = dayjs();
  let from = now.startOf("day");
  let to = now.endOf("day");
  if (key === "7d") {
    from = now.subtract(6, "day").startOf("day");
  } else if (key === "30d") {
    from = now.subtract(1, "month").startOf("day");
  } else if (key === "month") {
    from = now.startOf("month");
  }
  rangeValue.value = [from, to];
  store.setQuery({ from_at: from.toISOString(), to_at: to.toISOString(), page: 1 });
};

const onQuickRangeChange = async (key: string | number) => {
  applyQuickRange(String(key));
  await reloadAll();
};

const onTableChange = (pager: TablePaginationConfig) => {
  store.setQuery({ page: Number(pager.current || 1), page_size: Number(pager.pageSize || 20) });
  void store.fetchDetails();
};

const resolveExportFilename = (headers: Record<string, any>) => {
  const fallback = `revenue_analytics_audit_${dayjs().format("YYYYMMDD_HHmmss")}.csv`;
  const cd = String(headers?.["content-disposition"] || headers?.["Content-Disposition"] || "");
  if (!cd) return fallback;
  const utf8Match = cd.match(/filename\*=UTF-8''([^;]+)/i);
  if (utf8Match?.[1]) {
    return decodeURIComponent(utf8Match[1]).replace(/^["']|["']$/g, "");
  }
  const simpleMatch = cd.match(/filename="?([^"]+)"?/i);
  if (!simpleMatch?.[1]) return fallback;
  return simpleMatch[1].trim();
};

const onExportAudit = async () => {
  if (!ensureQueryValid(false)) return;
  syncInferredLevel();
  exporting.value = true;
  try {
    const res = await exportRevenueAnalyticsAudit({
      ...store.query,
      level: inferLevelFromSelection()
    });
    const blob = res.data instanceof Blob ? res.data : new Blob([res.data], { type: "text/csv;charset=utf-8" });
    const url = window.URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = resolveExportFilename(res.headers || {});
    document.body.appendChild(link);
    link.click();
    link.remove();
    window.URL.revokeObjectURL(url);
    message.success("审计导出已开始");
  } catch (err: any) {
    const text = err?.response?.data?.error || err?.message || "导出失败";
    message.error(String(text));
  } finally {
    exporting.value = false;
  }
};

const reloadAll = async () => {
  if (!ensureQueryValid(false)) return;
  syncInferredLevel();
  store.setQuery({ page: 1 });
  await Promise.all([store.fetchAll(), refreshUserRanking()]);
};

const onDrillDown = async (item: any) => {
  const id = Number(item?.dimension_id || 0);
  if (!id) return;
  const current = inferLevelFromSelection();
  if (current === "overall") {
    await onGoodsTypeChange(id);
  } else if (current === "goods_type") {
    await onRegionChange(id);
  } else if (current === "region") {
    await onLineChange(id);
  } else if (current === "line") {
    onPackageChange(id);
  } else {
    return;
  }
  syncInferredLevel();

  if (ensureQueryValid(true)) {
    await store.fetchAll();
  }
};

const onShareSliceClick = async (item: any) => {
  await onDrillDown(item);
};

const summarizeUserFinance = (rows: RevenueAnalyticsDetailRecord[]) => {
  const orderMap = new Map<number, number>();
  let lastPaid = "";
  for (const row of rows) {
    const orderID = Number(row.order_id || 0);
    const amount = Number(row.amount_cents || 0);
    if (orderID > 0) {
      orderMap.set(orderID, (orderMap.get(orderID) || 0) + amount);
    }
    const paidAt = String(row.paid_at || "");
    if (paidAt && (!lastPaid || dayjs(paidAt).isAfter(lastPaid))) {
      lastPaid = paidAt;
    }
  }
  const orderTotals = Array.from(orderMap.values());
  const total = orderTotals.reduce((sum, v) => sum + v, 0);
  const positive = orderTotals.filter((v) => v > 0).length;
  const negative = orderTotals.filter((v) => v < 0).length;
  return {
    total_revenue_cents: total,
    order_count: orderTotals.length,
    positive_order_count: positive,
    negative_order_count: negative,
    avg_order_cents: orderTotals.length > 0 ? Math.trunc(total / orderTotals.length) : 0,
    last_paid_at: lastPaid ? formatDateTime(lastPaid) : ""
  };
};

const openUserFinance = async (userID: number) => {
  const id = Number(userID || 0);
  if (!id) return;
  userFinanceOpen.value = true;
  userFinanceLoading.value = true;
  selectedUserId.value = id;
  try {
    const [userRes, rows] = await Promise.all([
      getAdminUserDetail(id).catch(() => ({ data: null })),
      fetchAllDetailRows({ user_id: id })
    ]);
    userFinanceProfile.value = userRes.data || null;
    setUserMeta(id, userFinanceProfile.value || {});
    userFinanceRows.value = rows.slice(0, 100);
    userFinanceSummary.value = summarizeUserFinance(rows);
    await ensureUserMeta(rows.map((it) => Number(it.user_id || 0)));
  } finally {
    userFinanceLoading.value = false;
  }
};

const onCloseUserFinance = () => {
  userFinanceProfile.value = null;
  userFinanceRows.value = [];
  selectedUserId.value = undefined;
};

const applyUserFilterFromDrawer = async () => {
  if (!selectedUserId.value) return;
  store.setQuery({ user_id: selectedUserId.value, page: 1 });
  userFinanceOpen.value = false;
  await reloadAll();
};

const onResetFilters = async () => {
  const [from, to] = defaultRange();
  rangeValue.value = [from, to];
  quickRangeKey.value = "30d";
  store.setQuery({
    goods_type_id: undefined,
    region_id: undefined,
    line_id: undefined,
    package_id: undefined,
    user_id: undefined,
    from_at: from.toISOString(),
    to_at: to.toISOString(),
    page: 1
  });
  regionRows.value = [];
  lineRows.value = [];
  packageRows.value = [];
  await reloadAll();
};

onMounted(async () => {
  const from = dayjs(query.value.from_at || defaultRange()[0]).startOf("day");
  const to = dayjs(query.value.to_at || defaultRange()[1]).endOf("day");
  rangeValue.value = [from, to];
  quickRangeKey.value = detectQuickRangeKey(from, to);
  store.setQuery({ from_at: from.toISOString(), to_at: to.toISOString() });

  await loadGoodsTypes();
  await loadRegions();
  if (query.value.region_id) {
    await loadLines();
    await loadPackages();
  }
  syncInferredLevel();
  if (ensureQueryValid(true)) {
    await Promise.all([store.fetchAll(), refreshUserRanking()]);
  }
});

watch(
  details,
  async (rows) => {
    await ensureUserMeta((rows || []).map((it) => Number(it.user_id || 0)));
  },
  { immediate: true }
);
</script>

<style scoped>
.analytics-row {
  margin-top: 16px;
}

.kpi {
  font-size: 28px;
  font-weight: 700;
  line-height: 1.2;
}

.kpi-sub-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 8px;
}

.filter-card :deep(.t-radio-group) {
  background: #f7f9fc;
}

.filter-card :deep(.t-card__body) {
  padding: 16px 20px;
}

.active-filters {
  justify-content: flex-end;
}

.compare-line {
  margin-top: 8px;
  font-size: 13px;
}
.kpi-trend-row {
  margin-top: 8px;
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
}

.kpi-dual-row {
  margin-top: 10px;
  display: flex;
  gap: 12px;
  font-size: 12px;
}

.kpi-help-icon {
  color: #94a3b8;
  font-size: 14px;
}

.compare-up {
  color: #389e0d;
}

.compare-down {
  color: #cf1322;
}

.compare-neutral {
  color: #6b7280;
}

.top-item-left {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.top-item-right {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  line-height: 1.3;
}

.amount-up {
  color: #389e0d;
  font-weight: 600;
}

.amount-down {
  color: #cf1322;
  font-weight: 600;
}

.amount-neutral {
  color: #4b5563;
  font-weight: 600;
}

.drill-item {
  cursor: pointer;
  transition: all 0.2s ease;
}

.drill-item:hover {
  background: #f5f8ff;
  transform: translateX(2px);
}

.analytics-row-kpi .t-col,
.analytics-row .t-col,
.data-row .t-col {
  display: flex;
}

.kpi-card,
.chart-card,
.top-card,
.detail-card {
  width: 100%;
}

.kpi-card {
  min-height: 192px;
  border: 1px solid #f0f3f8;
  border-radius: 0;
}
.kpi-card-revenue {
  background: linear-gradient(135deg, #f0f7ff 0%, #ffffff 58%);
}
.kpi-card-mom {
  background: linear-gradient(135deg, #f4fbf5 0%, #ffffff 58%);
}
.kpi-card-yoy {
  background: linear-gradient(135deg, #fff6ee 0%, #ffffff 58%);
}
.kpi-card-net {
  background: linear-gradient(135deg, #f5f3ff 0%, #ffffff 58%);
}

.chart-card {
  min-height: 388px;
  border: 1px solid #f0f3f8;
  border-radius: 0;
}

.top-card,
.detail-card {
  min-height: 420px;
  border: 1px solid #f0f3f8;
  border-radius: 0;
}

.kpi-card :deep(.t-card__body) {
  padding-top: 18px;
}

.top-card :deep(.t-card__body) {
  padding-bottom: 8px;
}

.detail-card :deep(.t-table) {
  min-height: 320px;
}

.detail-card :deep(thead > tr > th),
.detail-card :deep(tbody > tr > td) {
  white-space: nowrap;
}

.order-no-text {
  font-family: "SFMono-Regular", Consolas, "Liberation Mono", Menlo, monospace;
}

.share-leader-board {
  margin-top: 12px;
  padding: 10px 12px;
  background: #fafcff;
  border: 1px solid #eef3fb;
  border-radius: 0;
}

.leader-title {
  font-size: 13px;
  font-weight: 600;
  color: #1f2937;
  margin-bottom: 8px;
}

.leader-item + .leader-item {
  margin-top: 8px;
}

.leader-name {
  font-size: 13px;
  color: #334155;
}

.leader-values {
  margin: 2px 0 4px;
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: #6b7280;
}

.trend-insight-row {
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid #f1f5f9;
}

@media (max-width: 768px) {
  .filter-card :deep(.t-card__body) { padding: 12px; }
  .filter-card :deep(.revenue-filters) {
    display: grid;
    width: 100%;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px !important;
  }
  .revenue-filters :deep(.t-space-item:nth-last-child(-n+2)) {
    grid-column: 1 / -1;
  }
  .revenue-filters :deep(.t-space-item > *) { width: 100% !important; min-width: 0; }

  .kpi {
    font-size: 24px;
  }

  .active-filters {
    justify-content: flex-start;
  }

  .kpi-card,
  .chart-card,
  .top-card,
  .detail-card {
    min-height: 0;
  }
}
</style>
