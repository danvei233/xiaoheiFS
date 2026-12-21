import dayjs from 'dayjs';
import { message, Modal } from '@/ui/feedback';
import { vpsSpec } from '@/utils/vpsSpec';
import { getVpsVnc, getVpsPanel, startVps, rebootVps, shutdownVps, emergencyRenewVps } from '@/services/user';

export const labels = {
  running: '运行中',
  stopped: '已关机',
  locked: '锁定',
  expired_locked: '已到期',
  provisioning: '开通中',
  reinstalling: '重装系统中',
  reinstall_failed: '重装系统失败',
  failed: '创建失败',
  deleting: '删除中',
  normal: '正常',
  active: '已开通',
  abuse: '滥用',
  fraud: '欺诈',
  error: '异常',
  pending: '创建中',
};

const parseJson = (input) => {
  if (!input) return {};
  if (typeof input === 'string') {
    try {
      return JSON.parse(input);
    } catch {
      return {};
    }
  }
  return input;
};

const statusFromAutomation = (state) => {
  switch (Number(state)) {
    case 1:
    case 13:
      return 'provisioning';
    case 2:
      return 'running';
    case 3:
      return 'stopped';
    case 4:
      return 'reinstalling';
    case 5:
      return 'reinstall_failed';
    case 10:
      return 'locked';
    case 11:
      return 'failed';
    case 12:
      return 'deleting';
    default:
      return '';
  }
};

export const isExpired = (row) => {
  const expireAt = row?.expire_at ?? row?.ExpireAt;
  if (!expireAt) return false;
  const expire = new Date(expireAt).getTime();
  if (Number.isNaN(expire)) return false;
  return expire <= Date.now();
};

const shouldShowExpiredLocked = (row, status) => {
  if (!isExpired(row)) return false;
  return status === 'locked' || status === 'expired_locked';
};

const normalizeAutomationFeature = (value) => {
  const v = String(value || '')
    .trim()
    .toLowerCase();
  switch (v) {
    case 'upgrade':
    case 'downgrade':
      return 'resize';
    case 'refund_request':
      return 'refund';
    default:
      return v;
  }
};

export function supports(v, ...keys) {
  const features = v?.capabilities?.automation?.features;
  return !Array.isArray(features) || features.some((f) => keys.includes(normalizeAutomationFeature(f)));
}

export const allowResize = (v, settings) =>
  !['false', '0', 'off', 'no'].includes(String(settings?.resize_enabled).toLowerCase()) &&
  supports(v, 'resize');

export function instance(row, catalog) {
  const access =
    parseJson(row.access_info ?? row.AccessInfo ?? row.access_info_json ?? row.AccessInfoJSON) || {};
  const spec = parseJson(row.spec ?? row.Spec ?? row.spec_json ?? row.SpecJSON) || {};
  const system_id = row.system_id ?? row.SystemID ?? spec.system_id;
  const find = (items, id, key = 'id') => id && items.find((x) => String(x[key]) === String(id));
  const image = find(catalog.systemImages, system_id) || find(catalog.systemImages, system_id, 'image_id');
  const system = String(
    spec.system_name ||
      spec.os_name ||
      spec.os ||
      spec.image_name ||
      image?.name ||
      (system_id ? '系统 ID ' + system_id : '-'),
  );
  const baseStatus =
    statusFromAutomation(row.automation_state ?? row.AutomationState) ||
    String(row.status ?? row.Status ?? '').toLowerCase();
  const status = shouldShowExpiredLocked(row, baseStatus) ? 'expired_locked' : baseStatus;
  const id = row.id ?? row.ID;
  const package_id = row.package_id ?? row.PackageID;
  const pkg = find(catalog.packages, package_id);
  const group = find(catalog.planGroups, pkg?.plan_group_id);
  const line_id = row.line_id || row.LineID || group?.line_id;
  const line =
    row.line ||
    row.Line ||
    row.line_name ||
    row.LineName ||
    access.line ||
    group?.name ||
    find(catalog.lines, line_id)?.name ||
    '';
  const region =
    row.region || row.Region || find(catalog.regions, row.region_id || group?.region_id)?.name || '-';
  return {
    id,
    name: row.name || row.Name || '实例 ' + id,
    status,
    region,
    line,
    line_id,
    package_id,
    spec,
    system,
    system_id,
    package_name: row.package_name || row.PackageName || pkg?.name,
    locked: ['locked', 'expired_locked'].includes(status),
    ...vpsSpec(row),
    ip: access.remote_ip || access.ip || access.public_ip || access.ipv4 || access.Ip || '',
    access_info: access,
    expire_at: row.expire_at ?? row.ExpireAt,
    created_at: row.created_at ?? row.CreatedAt,
    destroy_in_days: row.destroy_in_days ?? row.DestroyInDays,
    last_emergency_renew_at: row.last_emergency_renew_at ?? row.LastEmergencyRenewAt,
    monthly_price: row.monthly_price ?? row.MonthlyPrice,
    capabilities: row.capabilities ?? row.Capabilities,
  };
}

export const formatTime = (date, short = false) =>
  date && dayjs(date).isValid() ? dayjs(date).format(short ? 'YYYY-MM-DD' : 'YYYY-MM-DD HH:mm') : '-';
export const daysLeft = (v) =>
  v?.expire_at ? Math.ceil((Date.parse(v.expire_at) - Date.now()) / 86400000) : NaN;
export const isExpiring = (v) => daysLeft(v) > 0 && daysLeft(v) <= 7;
export async function copy(text, label = 'IP 地址') {
  try {
    await navigator.clipboard.writeText(String(text));
    message.success('已复制' + label);
  } catch {
    message.warning('请选中文本手动复制');
  }
}
export function consoleAction(v) {
  if (supports(v, 'panel_login')) return '管理面板';
  return supports(v, 'vnc') ? 'VNC' : '';
}

export async function openConsole(v, mode) {
  if (v.locked || !supports(v, mode === 'panel' ? 'panel_login' : 'vnc')) return;
  // Open on the click gesture so mobile browsers allow the new tab.
  const tab = window.open('about:blank', '_blank');
  if (!tab) return message.warning('请允许打开新窗口后重试');
  tab.opener = null;
  tab.document.title = '正在连接实例';
  tab.document.body.textContent = '正在连接实例…';
  try {
    const { data } = await (mode === 'panel' ? getVpsPanel : getVpsVnc)(v.id);
    const target = new URL(data.url);
    if (!['https:', 'http:'].includes(target.protocol) || target.username || target.password) {
      throw new Error('Invalid console link');
    }
    if (!tab.closed) tab.location.replace(target.href);
  } catch {
    tab.close();
    message.error('暂时无法连接实例，请刷新状态后重试');
  }
}
export function confirmPower(v, action, done) {
  const execute = { 开机: startVps, 重启: rebootVps, 关机: shutdownVps }[action];
  if (!execute || v.locked) return;
  Modal.confirm({
    title: action + ' · ' + v.name,
    content: '确认' + action + '吗？' + (action !== '开机' ? '实例上的服务将中断。' : ''),
    okText: '确认' + action,
    async onOk() {
      await execute(v.id);
      message.success('已触发' + action);
      done(action);
    },
  });
}

function renewPolicy(settings = {}) {
  const enabledValue = settings.emergency_renew_enabled;
  const enabled =
    enabledValue === undefined ||
    enabledValue === null ||
    (typeof enabledValue === 'string'
      ? enabledValue.toLowerCase() !== 'false' && enabledValue !== '0'
      : enabledValue !== false);
  let windowDays = Number.parseInt(settings.emergency_renew_window_days ?? '7', 10);
  let intervalHours = Number.parseInt(settings.emergency_renew_interval_hours ?? '720', 10);
  if (!Number.isFinite(windowDays)) windowDays = 7;
  if (!Number.isFinite(intervalHours)) intervalHours = 720;
  if (windowDays < 0) windowDays = 0;
  if (intervalHours <= 0) intervalHours = 24;
  return {
    enabled,
    windowDays,
    intervalHours,
  };
}

export function emergencyRenewEligible(record, settings) {
  const policy = renewPolicy(settings);
  if (!record?.expire_at) return false;
  if (!policy.enabled) return false;
  const now = dayjs();
  const expire = dayjs(record.expire_at);
  if (!expire.isValid() || expire.isBefore(now)) return false;
  const windowDays = policy.windowDays;
  if (windowDays > 0) {
    const windowStart = expire.subtract(windowDays, 'day');
    if (now.isBefore(windowStart)) return false;
  }
  if (record.last_emergency_renew_at) {
    const lastAt = dayjs(record.last_emergency_renew_at);
    const intervalHours = policy.intervalHours;
    if (intervalHours > 0 && now.diff(lastAt, 'hour', true) < intervalHours) return false;
  }
  return true;
}

export function submitEmergencyRenew(record, done) {
  if (!record?.id) return;
  Modal.confirm({
    title: '紧急续费确认',
    content: '紧急续费将按系统策略续费固定天数，确认继续？',
    okText: '确认',
    cancelText: '取消',
    async onOk() {
      try {
        await emergencyRenewVps(record.id);
        message.success('紧急续费已提交');
        done('紧急续费');
      } catch (err) {
        message.error(err.response?.data?.error || '紧急续费失败');
      }
    },
  });
}
