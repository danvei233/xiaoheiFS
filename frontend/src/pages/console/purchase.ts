import type { BillingCycle, CartItem, GoodsType, Line, Package, Region } from '../../services/types';

const tiers = [
  ['basic', '基础型'],
  ['standard', '标准型'],
  ['performance', '高性能型'],
  ['enterprise', '企业型'],
];

export function soldOut(row: Package | Line) {
  return row.capacity_remaining === 0;
}

// Product links carry a tier, while each line has its own real package IDs.
export function preferredPackage(packages: Package[], requested: string) {
  const tier = tiers.findIndex(([key]) => key === requested);
  const match = packages.find(
    (p) => String(p.id) === requested || (tier >= 0 && p.name?.includes(tiers[tier][1])),
  );
  const candidate = match ?? packages[tier];
  return candidate && !soldOut(candidate) ? candidate : packages.find((p) => !soldOut(p));
}

export function cycleLimits(cycle?: BillingCycle) {
  const min = Math.max(1, cycle?.min_qty || 1);
  const max = cycle?.max_qty > 0 ? cycle.max_qty : Math.max(min, 12);
  return { min, max };
}

export function preferredCycle(cycles: BillingCycle[], months: number) {
  function supports(cycle: BillingCycle) {
    const qty = months / cycle.months;
    const { min, max } = cycleLimits(cycle);
    return Number.isInteger(qty) && qty >= min && qty <= max;
  }
  const cycle = cycles.filter(supports).sort((a, b) => b.months - a.months)[0];
  if (cycle) return { cycle, qty: months / cycle.months };
  return { cycle: cycles[0], qty: cycleLimits(cycles[0]).min };
}

// The server permits zero or a multiple of the step within [min, max].
// The slider's first position is always zero, even when the minimum is positive.
export function addonRange(min: number, max: number, step: number, fallback: number) {
  const unit = Math.max(1, step || 1);
  const start = Math.max(1, Math.ceil((min || 0) / unit));
  const end = Math.floor((max > 0 ? max : fallback) / unit);
  const steps = min === -1 || max === -1 ? 0 : Math.max(0, end - start + 1);
  const amount = (position: number) => (position > 0 ? (start + position - 1) * unit : 0);
  function position(value: number) {
    if (value === 0) return 0;
    const index = value / unit - start + 1;
    return Number.isInteger(index) && index > 0 && index <= steps ? index : null;
  }
  return { steps, amount, position };
}

export function purchaseTotal(monthly: number, multiplier: number, qty: number) {
  // Match the server's per-instance rounding before applying the quantity.
  return (Math.round(Math.round(monthly * 100) * multiplier) * qty) / 100;
}

export function cartTotal(items: CartItem[]) {
  // CartItem.amount is already the subtotal for all instances in this row.
  return items.reduce((sum, item) => sum + Math.round((item.amount || 0) * 100), 0) / 100;
}

export function money(value: number) {
  return Number(value ?? 0).toFixed(2);
}

export function orderPath(data: { order?: { id?: number; ID?: number }; id?: number; ID?: number }) {
  const id = data.order?.id ?? data.order?.ID ?? data.id ?? data.ID;
  return id ? `/console/orders/${id}` : '/console/orders';
}

export const resources = [
  { key: 'core', field: 'add_cores', name: 'CPU 核心', unit: '核', max: 64 },
  { key: 'mem', field: 'add_mem_gb', name: '内存', unit: 'GB', max: 256 },
  { key: 'disk', field: 'add_disk_gb', name: '磁盘空间', unit: 'GB', max: 2000 },
  { key: 'bw', field: 'add_bw_mbps', name: '带宽', unit: 'Mbps', max: 1000 },
] as const;

export function resourceRange(line: Line, resource: (typeof resources)[number]) {
  const { key, max } = resource;
  return addonRange(line[`add_${key}_min`], line[`add_${key}_max`], line[`add_${key}_step`], max);
}

// The SQLite install seed and pre-category catalogs use type 0 for the
// built-in VPS lines. Never infer a category for a disabled or missing positive ID.
export function catalogTypes(types: GoodsType[], regions: Region[]): GoodsType[] {
  if (!types.length && regions.some((r) => r.active !== false && r.goods_type_id === 0)) {
    return [{ id: 0, name: '云服务器', active: true }];
  }
  return types.filter((type) => type.active !== false);
}
