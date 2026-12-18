<template>
  <t-config-provider  >
    <ConsoleFrame
      admin
      :brand="brandTitle"
      :title="breadcrumb"
      :collapsed="collapsed"
      :mobile="isMobile"
      @toggle="toggleMenu"
    >
      <template #nav
        ><t-menu

          :collapsed="collapsed"
          theme="dark"
          :value="selectedKey"
          :expanded="openKeys" @expand="keys => openKeys = keys"
          @change="key => onMenu({key})"
        >
          <AdminMenuNode v-for="node in visibleMenuTree" :key="node.key" :node="node" />
        </t-menu>
      </template>
      <template #actions
        ><div v-if="!isMobile" class="header-search-wrapper">
          <t-auto-complete
            v-model="searchValue"
            class="header-search"
            placeholder="搜索功能..."
            :options="searchOptions"
            @select="handleSelect"
            :filterable="false"
            @enter="handleEnterSearch"
          >
            <template #prefixIcon><SearchOutlined /></template>
          </t-auto-complete>
        </div>
        <t-space :size="12">
          <router-link class="xh-user-link" to="/console">用户控制台</router-link>
          <t-tooltip content="帮助中心">
            <t-button theme="default" variant="text"  shape="circle" @click="goHelp">
              <QuestionCircleOutlined />
            </t-button>
          </t-tooltip>
          <ActionMenu>
            <div class="user-info">
              <t-avatar size="small" :src="adminAvatar" style="background-color: #1268ee">
                <UserOutlined />
              </t-avatar>
              <span class="user-name">{{ adminName }}</span>
            </div>
            <template #content>
              <div>
                <t-button variant="text" theme="default" @click="goToProfile">个人资料</t-button>
                <t-button variant="text" theme="default" @click="logout">退出登录</t-button>
              </div>
            </template>
          </ActionMenu>
        </t-space>
      </template>
      <slot v-if="ready && !mfaModalOpen" />
      <t-empty v-else-if="failed && !mfaModalOpen" theme="warning" title="无法获取管理员资料">
        <template #default><t-button theme="default" variant="outline" @click="loadProfile">重试</t-button></template>
      </t-empty>
      <t-skeleton v-else animation="gradient" />
    </ConsoleFrame>
    <t-drawer :footer="false" :header="false"
      v-model:visible="drawerOpen"
      placement="left"
      size="230px"



      :z-index="1001"
      class="xh-drawer"
    >
      <div class="drawer-content">
        <t-menu

          theme="dark"
          :value="selectedKey"
          :expanded="openKeys" @expand="keys => openKeys = keys"
          @change="key => onMenu({key})"
          class="drawer-menu"
        >
          <AdminMenuNode v-for="node in visibleMenuTree" :key="node.key" :node="node" variant="drawer" />
        </t-menu>
      </div>
    </t-drawer>

    <t-dialog
      :visible="mfaModalOpen"
      :header="null"
      :close-btn="false"
      :close-on-overlay-click="false" :close-on-esc-keydown="false"
      :footer="false"
      width="460px"
      dialog-class-name="admin-mfa-modal-wrap"
      class="admin-mfa-modal"
    >
      <div class="mfa-modal-head">
        <div class="mfa-modal-badge">
          <SafetyCertificateOutlined />
        </div>
        <div class="mfa-modal-copy">
          <div class="mfa-modal-title">{{ mfaTitle }}</div>
          <div class="mfa-modal-subtitle">
            {{
              admin.mfaBindRequired ? '首次使用需完成绑定后继续管理操作' : '输入动态验证码以恢复后台敏感操作权限'
            }}
          </div>
        </div>
      </div>
      <NoticeBox
        v-if="admin.mfaBindRequired"
        theme="warning"

        title="需要绑定 2FA 才能继续使用后台功能"
        class="mfa-alert"
      />
      <NoticeBox v-else theme="info"  title="请输入 2FA 验证码以解锁后台操作" class="mfa-alert" />
      <t-form :data="mfaForm" reset-type="initial" label-align="top" class="mfa-form">
        <t-form-item name="password" v-if="admin.mfaBindRequired" label="登录密码">
          <t-input type="password" v-model="mfaForm.password" placeholder="用于生成绑定信息" class="mfa-input" />
        </t-form-item>
        <t-form-item v-if="admin.mfaBindRequired" label="生成绑定信息">
          <t-button theme="default" variant="outline"  :loading="mfaLoading.setup" block class="mfa-setup-btn" @click="handleSetup2FA">
            生成 2FA 绑定信息
          </t-button>
        </t-form-item>
        <div v-if="mfaSecret" class="twofa-setup">
          <div class="twofa-qr">
            <img v-if="mfaQRCode" :src="mfaQRCode" alt="2FA QRCode" />
          </div>
          <div class="twofa-meta">
            <div class="twofa-label">手动密钥</div>
            <div class="twofa-secret">{{ mfaSecret }}</div>
          </div>
        </div>
        <t-form-item name="totpCode" label="2FA 验证码">
          <t-input
            v-model="mfaForm.totpCode"
            placeholder="请输入 6 位验证码"
            maxlength="6"
            inputmode="numeric"
            class="mfa-code-input"
            @change="handleTotpInput"
          />
        </t-form-item>
        <div class="mfa-helper">验证码每 30 秒更新，请使用最新口令。</div>
        <t-button theme="primary" variant="base"

          block
          class="mfa-confirm-btn"
          :loading="mfaLoading.confirm"
          @click="handleConfirmOrUnlock"
        >
          {{ admin.mfaBindRequired ? '完成绑定并解锁' : '解锁' }}
        </t-button>
      </t-form>
    </t-dialog>
  </t-config-provider>
</template>

<script setup>

import ConsoleFrame from '@/components/ConsoleFrame.vue';
import { computed, ref, onMounted, onUnmounted, nextTick, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useAdminAuthStore } from '@/stores/adminAuth';
import { useSiteStore } from '@/stores/site';
import { admin2FAUnlock } from '@/services/admin';
import { adminSetupTwoFA, adminConfirmTwoFA } from '@/services/admin';

import AdminMenuNode from '@/components/admin/AdminMenuNode.vue';
import { message, useBreakpoints } from "@/ui/feedback";
import QRCode from 'qrcode';
import { NotificationIcon as BellOutlined, HelpCircleIcon as QuestionCircleOutlined, UserIcon as UserOutlined, SearchIcon as SearchOutlined, DashboardIcon as DashboardOutlined, ServerIcon as CloudServerOutlined, CartIcon as ShoppingCartOutlined, WalletIcon as WalletOutlined, UsergroupIcon as TeamOutlined, ViewModuleIcon as AppstoreOutlined, File1Icon as FileTextOutlined, LayoutIcon as LayoutOutlined, CloudUploadIcon as CloudUploadOutlined, ApiIcon as ApiOutlined, MailIcon as MailOutlined, ChatMessageIcon as MessageOutlined, KeyIcon as KeyOutlined, LinkIcon as LinkOutlined, SettingIcon as SettingOutlined, ServiceIcon as CustomerServiceOutlined, CreditcardIcon as CreditCardOutlined, MoneyIcon as DollarOutlined, ToolsIcon as ToolOutlined, MenuIcon as MenuOutlined, SecuredIcon as SafetyCertificateOutlined, FileSearchIcon as FileSearchOutlined, BugIcon as BugOutlined, TimeIcon as ClockCircleOutlined } from "tdesign-icons-vue-next";

const route = useRoute();
const router = useRouter();
const admin = useAdminAuthStore();
const site = useSiteStore();
const screens = useBreakpoints();

const collapsed = ref(false);
const drawerOpen = ref(false);
const searchValue = ref('');

// 获取当前管理端路径
const getCurrentAdminPath = () => {
  const pathSegments = route.path.split('/').filter(Boolean);
  return pathSegments[0] || 'admin';
};

// 构建管理端URL
const buildAdminUrl = (subPath) => {
  const adminPath = getCurrentAdminPath();
  return `/${adminPath}${subPath}`;
};

const grantedPerms = computed(() => admin.profile?.permissions || []);
const hasPermission = (required) => {
  const requiredPerm = String(required || '').trim();
  if (!requiredPerm) return true;

  const perms = grantedPerms.value;
  if (!Array.isArray(perms) || perms.length === 0) return false;

  for (const p of perms) {
    if (p === '*' || p === requiredPerm) return true;
    if (typeof p === 'string' && p.endsWith('*')) {
      const prefix = p.slice(0, -1);
      if (requiredPerm.startsWith(prefix)) return true;
    }
  }
  return false;
};

const hasAnyPermission = (requirements) => {
  if (!requirements || requirements.length === 0) return true;
  return requirements.some((r) => hasPermission(r));
};

const menuTree = computed(() => {
  const adminPath = getCurrentAdminPath();
  return [
    { key: `/${adminPath}/console`, label: '总览', icon: DashboardOutlined, requireAny: ['dashboard.overview'] },
    {
      key: `/${adminPath}/revenue-analytics`,
      label: '收入统计',
      icon: DollarOutlined,
      requireAny: ['dashboard.revenue_analytics_overview', 'dashboard.revenue'],
    },
    {
      key: 'group-trade',
      label: '交易与资源',
      icon: ShoppingCartOutlined,
      children: [
        { key: `/${adminPath}/orders`, label: '订单审核', icon: ShoppingCartOutlined, requireAny: ['order.list'] },
        {
          key: `/${adminPath}/wallet/orders`,
          label: '钱包订单',
          icon: WalletOutlined,
          requireAny: ['wallet_order.list'],
        },
        { key: `/${adminPath}/vps`, label: 'VPS 管理', icon: CloudServerOutlined, requireAny: ['vps.list'] },
        { key: `/${adminPath}/probes`, label: '探针监控', icon: ApiOutlined, requireAny: ['probe.list'] },
        {
          key: `/${adminPath}/catalog`,
          label: '售卖目录',
          icon: AppstoreOutlined,
          requireAny: [
            'regions.list',
            'plan_group.list',
            'line.list',
            'packages.list',
            'system_image.list',
            'billing_cycle.list',
          ],
        },
      ],
    },
    {
      key: 'group-support',
      label: '用户与客服',
      icon: TeamOutlined,
      children: [
        { key: `/${adminPath}/users`, label: '用户管理', icon: TeamOutlined, requireAny: ['user.list'] },
        {
          key: `/${adminPath}/user-tiers`,
          label: '用户等级',
          icon: SafetyCertificateOutlined,
          requireAny: ['user.list'],
        },
        { key: `/${adminPath}/coupons`, label: '优惠码', icon: DollarOutlined, requireAny: ['settings.view'] },
        {
          key: `/${adminPath}/tickets`,
          label: '工单管理',
          icon: CustomerServiceOutlined,
          requireAny: ['tickets.list'],
        },
        {
          key: `/${adminPath}/realname/providers`,
          label: '实名供应商',
          icon: AppstoreOutlined,
          requireAny: ['realname.list'],
        },
        {
          key: `/${adminPath}/realname/config`,
          label: '实名认证配置',
          icon: SafetyCertificateOutlined,
          requireAny: ['realname.view'],
        },
        {
          key: `/${adminPath}/realname/records`,
          label: '实名认证记录',
          icon: FileSearchOutlined,
          requireAny: ['realname.list'],
        },
      ],
    },
    {
      key: 'group-cms',
      label: '内容运营',
      icon: FileTextOutlined,
      children: [
        {
          key: `/${adminPath}/cms/categories`,
          label: '文章分类',
          icon: AppstoreOutlined,
          requireAny: ['cms_category.list'],
        },
        {
          key: `/${adminPath}/cms/posts`,
          label: '文章内容',
          icon: FileTextOutlined,
          requireAny: ['cms_post.list'],
        },
        {
          key: `/${adminPath}/cms/blocks`,
          label: '页面模块',
          icon: LayoutOutlined,
          requireAny: ['cms_block.list'],
        },
        {
          key: `/${adminPath}/cms/nav-items`,
          label: '导航菜单',
          icon: MenuOutlined,
          requireAny: ['settings.view'],
        },
        {
          key: `/${adminPath}/cms/uploads`,
          label: '媒体资源',
          icon: CloudUploadOutlined,
          requireAny: ['upload.list'],
        },
      ],
    },
    {
      key: 'group-platform',
      label: '平台配置',
      icon: SettingOutlined,
      children: [
        {
          key: `/${adminPath}/settings/site`,
          label: '站点设置',
          icon: SettingOutlined,
          requireAny: ['settings.view'],
        },
        {
          key: `/${adminPath}/settings/auth`,
          label: '登录与注册',
          icon: SafetyCertificateOutlined,
          requireAny: ['settings.view'],
        },
        {
          key: `/${adminPath}/settings/pricing`,
          label: '价格与退款',
          icon: DollarOutlined,
          requireAny: ['settings.view'],
        },
        {
          key: `/${adminPath}/settings/payments`,
          label: '支付设置',
          icon: CreditCardOutlined,
          requireAny: ['payment.list'],
        },
        {
          key: `/${adminPath}/settings/lifecycle`,
          label: '生命周期',
          icon: ClockCircleOutlined,
          requireAny: ['settings.view'],
        },
        {
          key: `/${adminPath}/settings/plugins`,
          label: '插件管理',
          icon: ToolOutlined,
          requireAny: ['plugin.list'],
        },
        {
          key: `/${adminPath}/settings/webhook`,
          label: 'Webhook',
          icon: LinkOutlined,
          requireAny: ['robot.view'],
        },
        {
          key: `/${adminPath}/scheduled-tasks`,
          label: '计划任务',
          icon: ClockCircleOutlined,
          requireAny: ['scheduled_tasks.list'],
        },
      ],
    },
    {
      key: 'group-notify',
      label: '通知与集成',
      icon: MessageOutlined,
      children: [
        {
          key: `/${adminPath}/settings/email`,
          label: '邮件与模板',
          icon: MailOutlined,
          requireAny: ['smtp.view', 'email_template.list'],
        },
        {
          key: `/${adminPath}/settings/sms`,
          label: '短信设置',
          icon: MessageOutlined,
          requireAny: ['sms.view', 'sms_template.list'],
        },
        {
          key: `/${adminPath}/settings/fcm`,
          label: 'FCM 推送',
          icon: BellOutlined,
          requireAny: ['settings.view'],
        },
      ],
    },
    {
      key: 'group-security',
      label: '安全与审计',
      icon: KeyOutlined,
      children: [
        { key: `/${adminPath}/admins`, label: '管理员列表', icon: UserOutlined, requireAny: ['admin.list'] },
        {
          key: `/${adminPath}/permission-groups`,
          label: '权限组',
          icon: KeyOutlined,
          requireAny: ['permission_group.list'],
        },
        {
          key: `/${adminPath}/settings/apikey`,
          label: 'API Keys',
          icon: KeyOutlined,
          requireAny: ['api_key.list'],
        },
        {
          key: `/${adminPath}/settings/captcha`,
          label: '验证码设置',
          icon: SafetyCertificateOutlined,
          requireAny: ['settings.view'],
        },
        { key: `/${adminPath}/audit`, label: '审计日志', icon: SettingOutlined, requireAny: ['audit_log.view'] },
        {
          key: `/${adminPath}/debug`,
          label: '调试中心',
          icon: BugOutlined,
          requireAny: ['debug.view', 'debug.list'],
        },
      ],
    },
    { key: `/${adminPath}/profile`, label: '个人资料', icon: UserOutlined },
  ];
});

const filterMenuTree = (nodes) => {
  const out = [];
  for (const node of nodes || []) {
    const children = Array.isArray(node.children) ? filterMenuTree(node.children) : [];
    const isLeaf = !node.children || node.children.length === 0;
    const allowed = hasAnyPermission(node.requireAny);

    if (isLeaf) {
      if (allowed) out.push(node);
      continue;
    }
    if (children.length > 0) out.push({ ...node, children });
  }
  return out;
};

const visibleMenuTree = computed(() => filterMenuTree(menuTree.value));

const flattenMenuLeaves = (nodes) => {
  const out = [];
  for (const node of nodes || []) {
    if (node.children && node.children.length) {
      out.push(...flattenMenuLeaves(node.children));
      continue;
    }
    if (typeof node.key === 'string' && node.key.startsWith('/')) out.push(node);
  }
  return out;
};

const searchOptions = computed(() => {
  const keyword = searchValue.value.trim().toLowerCase();
  const leaves = flattenMenuLeaves(visibleMenuTree.value);
  const filtered = keyword ? leaves.filter((item) => item.label.toLowerCase().includes(keyword)) : leaves;
  return filtered.map((item) => ({ value: item.key, label: item.label }));
});

const isMobile = computed(() => !screens.value?.lg);

const selectedKey = computed(() => {
  const adminPath = getCurrentAdminPath();
  const currentPath = route.path;

  if (currentPath.includes('/settings')) return currentPath;
  if (currentPath.includes('/cms')) return currentPath;
  if (currentPath.includes('/tickets')) return `/${adminPath}/tickets`;
  if (currentPath.includes('/probes')) return `/${adminPath}/probes`;
  if (currentPath.includes('/audit')) return `/${adminPath}/audit`;
  if (currentPath.includes('/debug')) return `/${adminPath}/debug`;
  if (currentPath.includes('/console')) return `/${adminPath}/console`;
  if (currentPath.includes('/revenue-analytics')) return `/${adminPath}/revenue-analytics`;
  if (currentPath === `/${adminPath}`) return `/${adminPath}/console`;
  return currentPath;
});

const openKeys = ref([]);
watch(
  [selectedKey, visibleMenuTree, collapsed, isMobile],
  () => {
    if (collapsed.value && !isMobile.value) return;
    const parent = visibleMenuTree.value.find((item) =>
      item.children?.some((child) => child.key === selectedKey.value),
    );
    if (parent && !openKeys.value.includes(parent.key)) openKeys.value.push(parent.key);
  },
  { immediate: true },
);
const labelMap = computed(() => {
  const out = {};
  for (const node of flattenMenuLeaves(menuTree.value)) {
    out[node.key] = node.label;
  }
  return out;
});

const breadcrumb = computed(() => labelMap.value[selectedKey.value] || '总览');
const brandTitle = computed(() => site.siteName || '运营管理后台');
const adminName = computed(() => admin.profile?.username || '管理员');
const adminAvatar = computed(() => {
  const qq = admin.profile?.qq;
  if (!qq) return '';
  return `https://q1.qlogo.cn/g?b=qq&nk=${qq}&s=100`;
});

const mfaForm = ref({
  password: '',
  totpCode: '',
});
const mfaSecret = ref('');
const mfaQRCode = ref('');
const mfaLoading = ref({
  setup: false,
  confirm: false,
});

const mfaModalOpen = computed(() => (admin.mfaBindRequired || admin.mfaRequired) && !admin.mfaUnlocked);
const mfaTitle = computed(() => (admin.mfaBindRequired ? '管理员 2FA 绑定' : '管理员 2FA 解锁'));

const resetMfaForm = () => {
  mfaForm.value.password = '';
  mfaForm.value.totpCode = '';
  mfaSecret.value = '';
  mfaQRCode.value = '';
};

const handleSetup2FA = async () => {
  if (!admin.mfaBindRequired || mfaLoading.value.setup) return;
  mfaLoading.value.setup = true;
  try {
    const password = String(mfaForm.value.password || '').trim();
    const res = await adminSetupTwoFA({ password: password || undefined });
    mfaSecret.value = String(res.data?.secret || '');
    const url = String(res.data?.otpauth_url || '');
    if (!mfaSecret.value || !url) {
      message.error('生成绑定信息失败');
      resetMfaForm();
      return;
    }
    mfaQRCode.value = await QRCode.toDataURL(url, { width: 200, margin: 1 });
  } catch (error) {
    message.error(error?.response?.data?.error || '生成绑定信息失败');
  } finally {
    mfaLoading.value.setup = false;
  }
};

const handleConfirmOrUnlock = async () => {
  if (mfaLoading.value.confirm) return;
  const code = String(mfaForm.value.totpCode || '').trim();
  if (!/^\d{6}$/.test(code)) {
    message.warning('请输入 6 位 2FA 验证码');
    return;
  }
  mfaLoading.value.confirm = true;
  try {
    if (admin.mfaBindRequired) {
      if (!mfaSecret.value) {
        message.warning('请先生成绑定信息');
        return;
      }
      await adminConfirmTwoFA({ code });
    }
    const res = await admin2FAUnlock({ totp_code: code });
    const token = res.data?.access_token || '';
    if (token) {
      admin.setToken(token);
    }
    admin.setMfaGateState({
      mfaRequired: false,
      mfaBindRequired: false,
      mfaUnlocked: true,
      totpEnabled: true,
    });
    await loadProfile();
    resetMfaForm();
    message.success('2FA 已解锁');
  } catch (error) {
    message.error(error?.response?.data?.error || '2FA 校验失败');
  } finally {
    mfaLoading.value.confirm = false;
  }
};

const handleTotpInput = () => {
  const code = String(mfaForm.value.totpCode || '').trim();
  if (/^\d{6}$/.test(code)) {
    handleConfirmOrUnlock();
  }
};

const onMenu = async ({ key }) => {
  const target = String(key);
  if (target === route.path) {
    if (isMobile.value) {
      drawerOpen.value = false;
    }
    return;
  }
  if (isMobile.value) {
    drawerOpen.value = false;
    await nextTick();
  }
  router.push(target);
};

const toggleMenu = () => {
  if (isMobile.value) {
    drawerOpen.value = true;
  } else {
    collapsed.value = !collapsed.value;
  }
};

const logout = () => {
  admin.logout();
  const adminPath = getCurrentAdminPath();
  router.replace(`/${adminPath}/login`);
};

const goToProfile = () => {
  const adminPath = getCurrentAdminPath();
  router.push(`/${adminPath}/profile`);
};

const handleEnterSearch = () => {
  const keyword = searchValue.value.trim();
  if (!keyword) {
    return;
  }
  const options = searchOptions.value;
  const target = options.find((item) => item.label.toLowerCase() === keyword.toLowerCase()) || options[0];
  if (target?.value) {
    router.push(String(target.value));
    searchValue.value = '';
  }
};

const handleSelect = (value) => {
  if (value) {
    router.push(String(value));
    searchValue.value = '';
  }
};

const goHelp = () => {
  router.push('/help');
};

// Only mount protected pages after the server has confirmed this session.
const ready = ref(false);
const failed = ref(false);
async function loadProfile() {
  failed.value = false;
  try {
    await admin.fetchProfile();
    ready.value = true;
  } catch {
    failed.value = !mfaModalOpen.value;
  }
}
onMounted(() => {
  document.body.classList.add('admin-theme');
  if (!mfaModalOpen.value && admin.token) {
    loadProfile();
  }
});

watch(
  () => mfaModalOpen.value,
  (open) => {
    if (open) {
      ready.value = false;
      resetMfaForm();
    }
  },
);

onUnmounted(() => {
  document.body.classList.remove('admin-theme');
});
</script>

<style scoped>
.twofa-setup {
  display: flex;
  gap: 16px;
  align-items: center;
  margin-bottom: 16px;
}

.twofa-qr img {
  width: 140px;
  height: 140px;
  border-radius: 8px;
  border: 1px solid rgba(0, 0, 0, 0.08);
}

.twofa-meta {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.twofa-label {
  font-size: 12px;
  color: rgba(15, 23, 42, 0.6);
}

.twofa-secret {
  font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, monospace;
  font-size: 13px;
  padding: 6px 10px;
  background: #f5f7fb;
  border-radius: 6px;
  word-break: break-all;
}

:deep(.admin-mfa-modal-wrap .t-dialog) {
  border-radius: 18px;
  padding: 0;
  overflow: hidden;
  border: 1px solid #d7e3f8;
  background:
    radial-gradient(120% 100% at 100% -10%, rgba(22, 119, 255, 0.15) 0%, rgba(22, 119, 255, 0) 60%),
    linear-gradient(180deg, #f9fcff 0%, #ffffff 56%, #f7faff 100%);
  box-shadow: 0 20px 42px rgba(12, 39, 80, 0.24);
}

:deep(.admin-mfa-modal-wrap .t-dialog__body) {
  padding: 24px;
}

.mfa-modal-head {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  margin-bottom: 14px;
}

.mfa-modal-badge {
  width: 38px;
  height: 38px;
  border-radius: 12px;
  background: linear-gradient(135deg, #1677ff 0%, #3a95ff 100%);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  box-shadow: 0 8px 20px rgba(22, 119, 255, 0.32);
}

.mfa-modal-copy {
  min-width: 0;
}

.mfa-modal-title {
  color: #1f2937;
  font-size: 30px;
  line-height: 1.1;
  font-weight: 700;
  margin-bottom: 6px;
}

.mfa-modal-subtitle {
  color: #5b6b85;
  font-size: 13px;
  line-height: 1.6;
}

.mfa-alert {
  margin-bottom: 16px;
  border-radius: 12px;
}

.mfa-form :deep(.t-form__label > label) {
  color: #334155;
  font-weight: 600;
}

.mfa-form :deep(.t-input),
.mfa-form :deep(.t-input) {
  border-radius: 10px;
  min-height: 42px;
  border-color: #cdd8ea;
  background: #ffffff;
}

.mfa-form :deep(.t-input:hover),
.mfa-form :deep(.t-input:hover) {
  border-color: #9cb4db;
}

.mfa-form :deep(.t-input:focus),
.mfa-form :deep(.t-input--focused),
.mfa-form :deep(.t-input--focused) {
  border-color: #1677ff;
  box-shadow: 0 0 0 3px rgba(22, 119, 255, 0.12);
}

.mfa-code-input {
  font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, monospace;
  letter-spacing: 6px;
  text-align: center;
  font-size: 20px;
  font-weight: 700;
}

.mfa-helper {
  margin-top: -4px;
  margin-bottom: 14px;
  color: #64748b;
  font-size: 12px;
}

.mfa-setup-btn {
  border-radius: 10px;
  height: 40px;
}

.mfa-confirm-btn {
  border-radius: 10px;
  height: 44px;
  font-size: 17px;
  font-weight: 700;
  letter-spacing: 3px;
}

@media (max-width: 640px) {
  :deep(.admin-mfa-modal-wrap .t-dialog) {
    max-width: calc(100vw - 20px);
  }

  :deep(.admin-mfa-modal-wrap .t-dialog__body) {
    padding: 18px;
  }

  .mfa-modal-title {
    font-size: 24px;
  }

  .mfa-code-input {
    letter-spacing: 4px;
    font-size: 18px;
  }
}
</style>
