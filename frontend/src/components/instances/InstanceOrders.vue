<script setup>
import InfoHint from '@/components/InfoHint.vue';
import { computed, ref, reactive, onBeforeUnmount, watch } from 'vue';
import { useRouter } from 'vue-router';
import dayjs from 'dayjs';
import { INPUT_LIMITS } from '@/constants/inputLimits';
import { message, Modal } from '@/ui/feedback';
import { useCatalogStore } from '@/stores/catalog';
import { useSiteStore } from '@/stores/site';
import {
  createVpsRenewOrder,
  createVpsResizeOrder,
  quoteVpsResizeOrder,
  requestVpsRefund,
} from '@/services/user';
import { isExpired as hasExpired, supports, allowResize } from './instance';
const props = defineProps({ monthly: Boolean });
const emit = defineEmits(['submitted']);
const router = useRouter(),
  site = useSiteStore(),
  catalog = useCatalogStore();
const detail = ref(null);
const specObj = computed(() => detail.value || {});
const isExpired = computed(() => hasExpired(detail.value));
const resizeEnabled = computed(() => allowResize(detail.value, site.settings));
const refundEnabled = computed(() => supports(detail.value, 'refund'));
function open(v, action) {
  detail.value = v;
  if (action === '续费') openRenew();
  if (action === '升降配') openResize();
  if (action === '申请退款') openRefund();
}
defineExpose({ open });

const refundOpen = ref(false);
const refundReason = ref('');
const refunding = ref(false);
const renewOpen = ref(false);
const renewing = ref(false);
const renewForm = reactive({ cycleId: null, cycleQty: 1 });
const resizeOpen = ref(false);
const resizing = ref(false);
const resizeQuote = ref(null);
const resizeQuoteLoading = ref(false);
const resizeQuoteError = ref('');
const resizeForm = reactive({
  add_cores: 0,
  add_mem_gb: 0,
  add_disk_gb: 0,
  add_bw_mbps: 0,
  target_package_id: null,
  reset_addons: false,
  schedule_mode: 'now',
  scheduled_at: null,
});

const currentAddons = computed(() => {
  const spec = detail.value?.spec;
  return {
    add_cores: Number(spec?.add_cores ?? spec?.AddCores ?? 0),
    add_mem_gb: Number(spec?.add_mem_gb ?? spec?.AddMemGB ?? 0),
    add_disk_gb: Number(spec?.add_disk_gb ?? spec?.AddDiskGB ?? 0),
    add_bw_mbps: Number(spec?.add_bw_mbps ?? spec?.AddBWMbps ?? 0),
  };
});

const currentPackage = computed(() => {
  const pkgId = detail.value?.package_id;
  if (!pkgId) return null;
  return catalog.packages.find((pkg) => String(pkg.id) === String(pkgId)) || null;
});

const currentPlanGroup = computed(() => {
  if (!currentPackage.value) return null;
  const groupId =
    currentPackage.value.plan_group_id ??
    currentPackage.value.planGroupId ??
    currentPackage.value.PlanGroupID;
  return catalog.planGroups.find((g) => String(g.id) === String(groupId)) || null;
});

const packageOptions = computed(() => {
  if (!currentPlanGroup.value) return [];
  const groupId = currentPlanGroup.value.id ?? currentPlanGroup.value.ID;
  return catalog.packages
    .filter((pkg) => {
      const pkgGroup = pkg.plan_group_id ?? pkg.planGroupId ?? pkg.PlanGroupID;
      if (String(pkgGroup) !== String(groupId)) return false;
      if (pkg.active === false || pkg.visible === false) return false;
      return true;
    })
    .sort((a, b) => Number(a.monthly_price || 0) - Number(b.monthly_price || 0));
});

const currentDiskGB = computed(() => Number(specObj.value.disk_gb || 0));

const getResizeTargetPackage = () => {
  if (!resizeForm.target_package_id) return currentPackage.value;
  return (
    packageOptions.value.find((pkg) => String(pkg.id) === String(resizeForm.target_package_id)) ||
    currentPackage.value
  );
};

const formatResizePackageLabel = (pkg) => {
  const cpu = Number(pkg?.cores ?? pkg?.cpu ?? pkg?.CPU ?? pkg?.Cores ?? 0);
  const mem = Number(pkg?.memory_gb ?? pkg?.mem_gb ?? pkg?.MemoryGB ?? 0);
  return `${pkg?.name || '-'}（${cpu}核${mem}G）`;
};

const normalizeAddonRule = (minRaw, maxRaw, stepRaw, fallbackMax) => {
  const min = Number(minRaw ?? 0);
  const max = Number(maxRaw ?? 0);
  const step = Math.max(1, Number(stepRaw ?? 1));
  if (min === -1 || max === -1) {
    return { disabled: true, min: 0, max: 0, step: 1 };
  }
  const effectiveMin = min > 0 ? min : 0;
  const effectiveMax = max > 0 ? max : fallbackMax;
  return {
    disabled: false,
    min: effectiveMin,
    max: Math.max(effectiveMin, effectiveMax),
    step,
  };
};

const buildResizeAddonRule = (targetPkg) => {
  const group =
    catalog.lines.find((line) => String(line.id) === String(currentPlanGroup.value?.id)) ||
    currentPlanGroup.value ||
    {};
  const coreRule = normalizeAddonRule(group.add_core_min, group.add_core_max, group.add_core_step, 64);
  const memRule = normalizeAddonRule(group.add_mem_min, group.add_mem_max, group.add_mem_step, 256);
  const bwRule = normalizeAddonRule(group.add_bw_min, group.add_bw_max, group.add_bw_step, 1000);
  const diskRuleBase = normalizeAddonRule(group.add_disk_min, group.add_disk_max, group.add_disk_step, 2000);

  let diskMin = diskRuleBase.min;
  let diskImpossible = false;
  if (!diskRuleBase.disabled && targetPkg) {
    const pkgDisk = Number(targetPkg.disk_gb ?? targetPkg.DiskGB ?? 0);
    const required = detail.value?.capabilities?.automation?.features?.includes("disk_shrink") ? 0 : Math.max(0, currentDiskGB.value - pkgDisk);
    diskMin = Math.max(diskMin, required);
  } else if (diskRuleBase.disabled && targetPkg) {
    const pkgDisk = Number(targetPkg.disk_gb ?? targetPkg.DiskGB ?? 0);
    if (!detail.value?.capabilities?.automation?.features?.includes("disk_shrink") && pkgDisk < currentDiskGB.value) {
      diskImpossible = true;
    }
  }
  const diskRule = {
    disabled: diskRuleBase.disabled,
    min: diskRuleBase.disabled ? 0 : diskMin,
    max: diskRuleBase.max,
    step: diskRuleBase.step,
    impossible: diskImpossible,
  };
  if (detail.value?.capabilities?.automation?.features?.includes('disk_fixed') && targetPkg) {
    const extra = currentDiskGB.value - Number(targetPkg.disk_gb ?? targetPkg.DiskGB ?? 0);
    if (extra < diskRule.min || extra > diskRule.max || (diskRule.disabled && extra !== 0)) diskRule.impossible = true;
    diskRule.min = diskRule.max = Math.max(0, extra);
  }
  if (!diskRule.disabled && diskRule.min > diskRule.max) {
    diskRule.impossible = true;
    diskRule.max = diskRule.min;
  }
  return {
    add_cores: coreRule,
    add_mem_gb: memRule,
    add_disk_gb: diskRule,
    add_bw_mbps: bwRule,
  };
};

const resizeAddonRule = computed(() => buildResizeAddonRule(getResizeTargetPackage()));

const isResizePackageDisabled = (pkg) => {
  if (!pkg) return true;
  const rule = buildResizeAddonRule(pkg);
  return rule.add_disk_gb.impossible;
};

const normalizePackageSpec = (pkg) => ({
  cpu: Number(pkg?.cores ?? pkg?.cpu ?? pkg?.CPU ?? pkg?.Cores ?? 0),
  memory_gb: Number(pkg?.memory_gb ?? pkg?.mem_gb ?? pkg?.MemoryGB ?? 0),
  disk_gb: Number(pkg?.disk_gb ?? pkg?.DiskGB ?? 0),
  bandwidth_mbps: Number(pkg?.bandwidth_mbps ?? pkg?.BandwidthMB ?? pkg?.bandwidth ?? 0),
});

const currentSpecForCompare = computed(() => {
  const fallback = {
    cpu: Number(specObj.value.cpu || 0),
    memory_gb: Number(specObj.value.memory_gb || 0),
    disk_gb: Number(specObj.value.disk_gb || 0),
    bandwidth_mbps: Number(specObj.value.bandwidth_mbps || 0),
  };
  if (!currentPackage.value) return fallback;
  const fromPackage = normalizePackageSpec(currentPackage.value);
  const hasSpec = Object.values(fromPackage).some((val) => Number(val) > 0);
  return hasSpec ? fromPackage : fallback;
});

const isSamePackageOption = (pkg) => {
  if (!pkg) return false;
  if (currentPackage.value?.id && String(pkg.id) === String(currentPackage.value.id)) return true;
  const pkgProduct = pkg.product_id ?? pkg.ProductID;
  const currentProduct = currentPackage.value?.product_id ?? currentPackage.value?.ProductID;
  if (pkgProduct && currentProduct && String(pkgProduct) === String(currentProduct)) return true;
  const pkgSpec = normalizePackageSpec(pkg);
  const currentSpec = currentSpecForCompare.value;
  return (
    pkgSpec.cpu === currentSpec.cpu &&
    pkgSpec.memory_gb === currentSpec.memory_gb &&
    pkgSpec.disk_gb === currentSpec.disk_gb &&
    pkgSpec.bandwidth_mbps === currentSpec.bandwidth_mbps
  );
};

const isSameAddonsSelection = computed(() => {
  const current = currentAddons.value;
  return (
    Number(resizeForm.add_cores || 0) === Number(current.add_cores || 0) &&
    Number(resizeForm.add_mem_gb || 0) === Number(current.add_mem_gb || 0) &&
    Number(resizeForm.add_disk_gb || 0) === Number(current.add_disk_gb || 0) &&
    Number(resizeForm.add_bw_mbps || 0) === Number(current.add_bw_mbps || 0)
  );
});

const isSameTargetSelection = computed(() => {
  if (!resizeForm.target_package_id) return false;
  const target = packageOptions.value.find((pkg) => String(pkg.id) === String(resizeForm.target_package_id));
  return target ? isSamePackageOption(target) && isSameAddonsSelection.value : false;
});

const resizeQuoteAmount = computed(() => {
  const raw = resizeQuote.value?.charge_amount ?? resizeQuote.value?.chargeAmount ?? 0;
  return Number(raw || 0);
});

const addonMin = computed(() => ({
  add_cores: resizeAddonRule.value.add_cores.min,
  add_mem_gb: resizeAddonRule.value.add_mem_gb.min,
  add_disk_gb: resizeAddonRule.value.add_disk_gb.min,
  add_bw_mbps: resizeAddonRule.value.add_bw_mbps.min,
}));

const addonMax = computed(() => {
  return {
    add_cores: resizeAddonRule.value.add_cores.max,
    add_mem_gb: resizeAddonRule.value.add_mem_gb.max,
    add_disk_gb: resizeAddonRule.value.add_disk_gb.max,
    add_bw_mbps: resizeAddonRule.value.add_bw_mbps.max,
  };
});

const addonStep = computed(() => {
  return {
    add_cores: resizeAddonRule.value.add_cores.step,
    add_mem_gb: resizeAddonRule.value.add_mem_gb.step,
    add_disk_gb: resizeAddonRule.value.add_disk_gb.step,
    add_bw_mbps: resizeAddonRule.value.add_bw_mbps.step,
  };
});

const addonDisabled = computed(() => ({
  add_cores: resizeAddonRule.value.add_cores.disabled,
  add_mem_gb: resizeAddonRule.value.add_mem_gb.disabled,
  add_disk_gb: resizeAddonRule.value.add_disk_gb.disabled,
  add_bw_mbps: resizeAddonRule.value.add_bw_mbps.disabled,
}));

const billingCycles = computed(() =>
  catalog.billingCycles.length
    ? catalog.billingCycles.filter((cycle) => cycle.active !== false)
    : [{ id: 1, name: '按月', months: 1, multiplier: 1 }],
);

const selectedRenewCycle = computed(() => billingCycles.value.find((c) => c.id === renewForm.cycleId));

const renewMonths = computed(() => {
  if (props.monthly) return renewForm.cycleQty;
  const months = Number(selectedRenewCycle.value?.months || 1);
  const qty = Number(renewForm.cycleQty || 0);
  return months * qty;
});

const openRenew = () => {
  renewForm.cycleQty = 1;
  renewForm.cycleId = billingCycles.value[0]?.id ?? null;
  renewOpen.value = true;
};

const submitRenew = async () => {
  if (renewing.value || !renewMonths.value) return;
  renewing.value = true;
  try {
    const response = await createVpsRenewOrder(detail.value.id, { duration_months: renewMonths.value });
    message.success('已生成续费订单');
    renewOpen.value = false;
    emit('submitted', '生成续费订单');
    const order = response.data?.order ?? response.data;
    if (order?.id) router.push('/console/orders/' + order.id);
  } catch (err) {
    const status = err?.response?.status;
    const errorText = err?.response?.data?.error || err?.response?.data?.message || '操作失败';
    if (status === 409) {
      Modal.confirm({
        title: '已有待处理续费订单',
        content: errorText,
        okText: '去订单列表处理',
        cancelText: '我知道了',
        onOk: () => router.push('/console/orders'),
      });
    } else {
      message.error(errorText);
    }
  } finally {
    renewing.value = false;
  }
};

const openResize = () => {
  if (isExpired.value) {
    message.warning('已到期实例不支持升降配');
    return;
  }
  resizeForm.add_cores = currentAddons.value.add_cores;
  resizeForm.add_mem_gb = currentAddons.value.add_mem_gb;
  resizeForm.add_disk_gb = currentAddons.value.add_disk_gb;
  resizeForm.add_bw_mbps = currentAddons.value.add_bw_mbps;
  resizeForm.target_package_id = currentPackage.value?.id ?? null;
  resizeForm.reset_addons = false;
  resizeForm.schedule_mode = 'now';
  resizeForm.scheduled_at = null;
  normalizeResizeAddons();
  resizeQuote.value = null;
  resizeQuoteError.value = '';
  resizeOpen.value = true;
  scheduleResizeQuote();
};

const closeResize = () => {
  quoteVersion++;
  if (resizeQuoteTimer) {
    clearTimeout(resizeQuoteTimer);
    resizeQuoteTimer = null;
  }
  resizeOpen.value = false;
};

const clampAddonValue = (value, min, max, step) => {
  const safeStep = Math.max(1, Number(step || 1));
  const safeMin = Number(min || 0);
  const safeMax = Math.max(safeMin, Number(max || safeMin));
  let next = Number(value || 0);
  if (!Number.isFinite(next)) next = safeMin;
  next = Math.max(safeMin, Math.min(safeMax, next));
  next = safeMin + Math.round((next - safeMin) / safeStep) * safeStep;
  if (next > safeMax) next = safeMax;
  if (next < safeMin) next = safeMin;
  return next;
};

const resetResizeAddonsToMin = () => {
  resizeForm.add_cores = addonMin.value.add_cores;
  resizeForm.add_mem_gb = addonMin.value.add_mem_gb;
  resizeForm.add_disk_gb = addonMin.value.add_disk_gb;
  resizeForm.add_bw_mbps = addonMin.value.add_bw_mbps;
};

const normalizeResizeAddons = () => {
  resizeForm.add_cores = clampAddonValue(
    resizeForm.add_cores,
    addonMin.value.add_cores,
    addonMax.value.add_cores,
    addonStep.value.add_cores,
  );
  resizeForm.add_mem_gb = clampAddonValue(
    resizeForm.add_mem_gb,
    addonMin.value.add_mem_gb,
    addonMax.value.add_mem_gb,
    addonStep.value.add_mem_gb,
  );
  resizeForm.add_disk_gb = clampAddonValue(
    resizeForm.add_disk_gb,
    addonMin.value.add_disk_gb,
    addonMax.value.add_disk_gb,
    addonStep.value.add_disk_gb,
  );
  resizeForm.add_bw_mbps = clampAddonValue(
    resizeForm.add_bw_mbps,
    addonMin.value.add_bw_mbps,
    addonMax.value.add_bw_mbps,
    addonStep.value.add_bw_mbps,
  );
};

const buildResizeQuotePayload = () => {
  const minSpec = {
    add_cores: addonMin.value.add_cores,
    add_mem_gb: addonMin.value.add_mem_gb,
    add_disk_gb: addonMin.value.add_disk_gb,
    add_bw_mbps: addonMin.value.add_bw_mbps,
  };
  const spec = resizeForm.reset_addons
    ? minSpec
    : {
        add_cores: resizeForm.add_cores,
        add_mem_gb: resizeForm.add_mem_gb,
        add_disk_gb: resizeForm.add_disk_gb,
        add_bw_mbps: resizeForm.add_bw_mbps,
      };
  return {
    target_package_id: resizeForm.target_package_id,
    reset_addons: resizeForm.reset_addons,
    spec,
  };
};

const onPackageChange = () => {
  // 套餐改变后立即重置到新下限，避免出现非法缩容配置。
  resetResizeAddonsToMin();
  resizeForm.reset_addons = false;
  resizeForm.schedule_mode = 'now';
  resizeForm.scheduled_at = null;
};

const onResetAddonsChange = (e) => {
  if (e) {
    resetResizeAddonsToMin();
  }
};

const disabledDate = (current) => {
  // 禁用今天之前的日期
  return current && current < dayjs().startOf('day');
};

const disabledTime = (current) => {
  if (!current || !dayjs(current).isSame(dayjs(), 'day')) {
    return {};
  }
  // 如果是今天，禁用当前时间之前的小时和分钟
  const now = dayjs();
  return {
    disabledHours: () => {
      const hours = [];
      for (let i = 0; i < now.hour(); i++) {
        hours.push(i);
      }
      return hours;
    },
    disabledMinutes: (selectedHour) => {
      if (selectedHour !== now.hour()) return [];
      const minutes = [];
      for (let i = 0; i < now.minute(); i++) {
        minutes.push(i);
      }
      return minutes;
    },
    disabledSeconds: () => [],
  };
};

let quoteVersion = 0;
const fetchResizeQuote = async (version) => {
  if (!resizeEnabled.value) {
    resizeQuote.value = null;
    resizeQuoteError.value = '升降配功能已关闭';
    return;
  }
  if (!resizeForm.target_package_id || isSameTargetSelection.value) {
    resizeQuote.value = null;
    resizeQuoteError.value = '';
    return;
  }
  const targetPkg = packageOptions.value.find(
    (pkg) => String(pkg.id) === String(resizeForm.target_package_id),
  );
  if (isResizePackageDisabled(targetPkg)) {
    resizeQuote.value = null;
    resizeQuoteError.value = '目标套餐无法满足当前磁盘容量';
    return;
  }
  resizeQuoteLoading.value = true;
  resizeQuoteError.value = '';
  try {
    const res = await quoteVpsResizeOrder(detail.value.id, buildResizeQuotePayload());
    if (version === quoteVersion) resizeQuote.value = res.data?.quote ?? res.data;
  } catch (err) {
    if (version !== quoteVersion) return;
    const status = err?.response?.status;
    const errorText = err?.response?.data?.error || err?.response?.data?.message || '操作失败';
    resizeQuote.value = null;
    if (status === 409) {
      resizeQuoteError.value = '已有进行中的升降配任务/订单';
      return;
    }
    resizeQuoteError.value = errorText;
  } finally {
    if (version === quoteVersion) resizeQuoteLoading.value = false;
  }
};

let resizeQuoteTimer;
const scheduleResizeQuote = () => {
  quoteVersion++;
  resizeQuote.value = null;
  resizeQuoteLoading.value = false;
  if (resizeQuoteTimer) {
    clearTimeout(resizeQuoteTimer);
  }
  resizeQuoteTimer = setTimeout(() => {
    void fetchResizeQuote(quoteVersion);
  }, 300);
};

const submitResize = async () => {
  if (resizing.value) return;
  if (isExpired.value) {
    message.warning('已到期实例不支持升降配');
    return;
  }
  if (!resizeEnabled.value) {
    message.error('升降配功能已关闭');
    return;
  }
  if (!resizeForm.target_package_id) {
    message.warning('请选择目标套餐');
    return;
  }
  const targetPkg = packageOptions.value.find(
    (pkg) => String(pkg.id) === String(resizeForm.target_package_id),
  );
  if (isResizePackageDisabled(targetPkg)) {
    message.warning('目标套餐无法满足当前磁盘容量，无法切换');
    return;
  }
  if (isSameTargetSelection.value) {
    message.warning('不能选择当前套餐');
    return;
  }
  if (resizeForm.schedule_mode === 'scheduled' && !resizeForm.scheduled_at) {
    message.warning('请选择执行时间');
    return;
  }
  resizing.value = true;
  try {
    const payload = buildResizeQuotePayload();
    // 如果选择定时执行，添加 scheduled_at 参数
    if (resizeForm.schedule_mode === 'scheduled' && resizeForm.scheduled_at) {
      const scheduled = dayjs(resizeForm.scheduled_at);
      if (!scheduled.isValid() || !scheduled.isAfter(dayjs())) {
        message.warning('执行时间需要晚于当前时间');
        return;
      }
      payload.scheduled_at = scheduled.toISOString();
    }
    const res = await createVpsResizeOrder(detail.value.id, payload);
    const order = res.data?.order ?? res.data;
    const successMsg =
      resizeForm.schedule_mode === 'scheduled' ? '已生成升降配订单，将在指定时间执行' : '已生成升降配订单';
    message.success(successMsg);
    resizeOpen.value = false;
    emit('submitted', '生成变配订单');
    if (order?.id) {
      router.push(`/console/orders/${order.id}`);
    }
  } catch (err) {
    const status = err?.response?.status;
    const errorText = err?.response?.data?.error || err?.response?.data?.message || '操作失败';
    if (status === 409) {
      const data = err?.response?.data || {};
      const orderId = data.order?.id || data.order_id || data.orderId;
      Modal.confirm({
        title: '已有进行中的升降配任务/订单',
        content: errorText,
        okText: orderId ? '去订单详情' : '去订单列表',
        cancelText: '我知道了',
        onOk: () => {
          if (orderId) {
            router.push(`/console/orders/${orderId}`);
          } else {
            router.push('/console/orders');
          }
        },
      });
      return;
    }
    message.error(errorText);
  } finally {
    resizing.value = false;
  }
};

watch(
  () => [
    addonMin.value.add_cores,
    addonMin.value.add_mem_gb,
    addonMin.value.add_disk_gb,
    addonMin.value.add_bw_mbps,
    addonMax.value.add_cores,
    addonMax.value.add_mem_gb,
    addonMax.value.add_disk_gb,
    addonMax.value.add_bw_mbps,
    addonStep.value.add_cores,
    addonStep.value.add_mem_gb,
    addonStep.value.add_disk_gb,
    addonStep.value.add_bw_mbps,
  ],
  () => {
    if (!resizeOpen.value) return;
    normalizeResizeAddons();
  },
);

watch(
  () => [
    resizeForm.target_package_id,
    resizeForm.add_cores,
    resizeForm.add_mem_gb,
    resizeForm.add_disk_gb,
    resizeForm.add_bw_mbps,
    resizeForm.reset_addons,
  ],
  () => {
    if (!resizeOpen.value) return;
    scheduleResizeQuote();
  },
);

const openRefund = () => {
  if (!refundEnabled.value) {
    message.error('当前实例不支持退款');
    return;
  }
  refundReason.value = '';
  refundOpen.value = true;
};

const submitRefund = async () => {
  if (refunding.value) return;
  if (!refundReason.value.trim()) {
    message.error('请填写退款原因');
    return;
  }
  if (String(refundReason.value || '').length > INPUT_LIMITS.REFUND_REASON) {
    message.error(`退款原因长度不能超过 ${INPUT_LIMITS.REFUND_REASON} 个字符`);
    return;
  }
  refunding.value = true;
  try {
    const res = await requestVpsRefund(detail.value.id, { reason: refundReason.value });
    const orderId = res?.data?.order?.id ?? res?.data?.order?.ID;
    if (orderId) {
      message.success('已提交退款申请，订单ID: ' + orderId + '，请到余额/账户查看');
    } else {
      message.success('已提交退款申请');
    }
    refundOpen.value = false;
    emit('submitted', '申请退款');
  } catch (err) {
    message.error(err?.response?.data?.error || err?.response?.data?.message || '提交失败');
  } finally {
    refunding.value = false;
  }
};

onBeforeUnmount(closeResize);
const fields = [
  ['add_cores', 'CPU 核心', '核'],
  ['add_mem_gb', '内存', 'GB'],
  ['add_disk_gb', '系统盘', 'GB'],
  ['add_bw_mbps', '带宽', 'Mbps'],
];
</script>
<template>
  <t-dialog
    v-model:visible="renewOpen"
    :header="'续费 · ' + detail?.name"
    :confirm-loading="renewing"
    :confirm-btn="{ content: '生成续费订单', disabled: !renewMonths || (!monthly && !selectedRenewCycle) }"
    @confirm="submitRenew"
  >
    <div class="yc-form">
      <label v-if="!monthly"
        >续费周期
        <select v-model="renewForm.cycleId">
          <option v-for="cycle in billingCycles" :key="cycle.id" :value="cycle.id">
            {{ cycle.name }}（{{ cycle.months }} 个月）{{
              cycle.multiplier > 1 ? cycle.multiplier + ' 倍' : ''
            }}
          </option>
        </select>
      </label>
      <label
        >{{ monthly ? '续费时长' : '购买数量' }}
        <t-input-number v-model="renewForm.cycleQty" :min="1" :max="monthly ? 120 : 24" :decimal-places="0">
          <template #suffix>{{ monthly ? '个月' : '个周期' }}</template>
        </t-input-number>
      </label>
      <div>
        续费 {{ renewMonths }} 个月
        <b v-if="detail?.monthly_price != null"
          >　预计合计 ¥{{ (Number(detail.monthly_price) * renewMonths).toFixed(2) }}</b
        >
        <InfoHint label="续费金额说明" text="实际金额以订单为准。" />
      </div>
    </div>
  </t-dialog>
  <t-dialog
    v-model:visible="resizeOpen"
    :header="'变更配置 · ' + detail?.name"
    :width="540"
    :confirm-loading="resizing"
    @close="closeResize"
    @confirm="submitResize"
    :confirm-btn="{
      content: '生成变配订单',
      disabled:
        !resizeEnabled ||
        isExpired ||
        isSameTargetSelection ||
        !resizeForm.target_package_id ||
        resizeQuoteLoading,
    }"
  >
    <div class="yc-form">
      <div>
        当前套餐　{{ detail?.package_name || detail?.package_id || '-' }} · ¥{{
          Number(detail?.monthly_price || 0).toFixed(2)
        }}
        / 月
      </div>
      <label
        >目标套餐
        <select v-model="resizeForm.target_package_id" :disabled="!resizeEnabled" @change="onPackageChange">
          <option v-if="!packageOptions.length" :value="null">暂无可用套餐</option>
          <option
            v-for="pkg in packageOptions"
            :key="pkg.id"
            :value="pkg.id"
            :disabled="isResizePackageDisabled(pkg)"
          >
            {{ formatResizePackageLabel(pkg) }} · {{ pkg.disk_gb }} GB · ¥{{
              Number(pkg.monthly_price).toFixed(2)
            }}
            / 月
          </option>
        </select>
      </label>
      <t-checkbox v-model="resizeForm.reset_addons" @change="onResetAddonsChange"
        >重置所有附加项到下限</t-checkbox
      >
      <div class="addons">
        <label v-for="[key, name, unit] in fields" :key="key"
          >{{ name }}附加
          <t-input-number
            v-model="resizeForm[key]"
            :min="addonMin[key]"
            :max="addonMax[key]"
            :step="addonStep[key]"
            :disabled="resizeForm.reset_addons || addonDisabled[key]"
            ><template #suffix>{{ unit }}</template></t-input-number
          >
        </label>
      </div>
      <label
        >执行时间
        <select v-model="resizeForm.schedule_mode">
          <option value="now">立即执行</option>
          <option value="scheduled">指定时间</option>
        </select>
      </label>
      <CalendarField
        v-if="resizeForm.schedule_mode === 'scheduled'"
        v-model="resizeForm.scheduled_at"
        show-time
        format="YYYY-MM-DD HH:mm:ss"
        :disabled-date="disabledDate"
        :disabled-time="disabledTime"
        placeholder="选择执行时间"
      />
      <span v-if="!resizeEnabled">升降配功能已关闭</span>
      <span v-else-if="isSameTargetSelection">请选择其他套餐或修改附加项。</span>
      <span v-else-if="resizeQuoteLoading">正在计算价格…</span>
      <InfoHint v-else-if="resizeQuoteError" warning label="报价异常说明" :text="resizeQuoteError" />
      <b v-else-if="resizeQuote"
        >{{ resizeQuoteAmount < 0 ? '本周期差额' : '本周期需支付' }} ¥{{ resizeQuoteAmount.toFixed(2) }}</b
      >
    </div>
  </t-dialog>
  <t-dialog
    v-model:visible="refundOpen"
    :header="'申请退款 · ' + detail?.name"
    :confirm-loading="refunding"
    confirm-btn="提交申请"
    @confirm="submitRefund"
  >
    <div class="yc-form">
      <span class="yc-orange">退款审核通过后，实例将被释放，数据将无法恢复。请先备份重要数据。</span>
      <label
        >退款原因<textarea
          v-model="refundReason"
          rows="4"
          :maxlength="INPUT_LIMITS.REFUND_REASON"
          required
          placeholder="请详细说明退款原因"
        />
      </label>
    </div>
  </t-dialog>
</template>
<style scoped>
.addons {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(168px, 1fr));
  gap: 12px;
}
.addons label {
  display: grid;
  gap: 7px;
}
.yc-form :deep(.t-input-number),
.yc-form :deep(.t-date-picker) {
  width: 100%;
}
</style>
