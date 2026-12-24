<template>
  <div class="yc-stack account-page">
    <section class="yc-card account-profile">
      <div class="yc-title">
        <h2>基本信息</h2>
        <button class="yc-link" @click="openProtectedFlow('edit')"><EditIcon /> 编辑</button>
      </div>
      <div class="identity">
        <AccountAvatar :account="profile" size="64px" />
        <div>
          <h3>{{ profile?.username || "—" }}</h3>
          <span>账号 ID　{{ profile?.id || "—" }}</span>
        </div>
      </div>
      <dl class="facts">
        <div><dt>认证状态</dt><dd>
          <router-link :class="realname?.verified ? 'yc-green' : 'yc-link'" to="/console/realname">
            <SecuredIcon /> {{ realnameTag }} ›
          </router-link>
        </dd></div>
        <div><dt>QQ 号码</dt><dd>{{ profile?.qq || "—" }}</dd></div>
        <div><dt>账号状态</dt><dd>{{ profile?.status === "active" ? "正常" : profile?.status || "—" }}</dd></div>
        <div><dt>账号角色</dt><dd>{{ ({admin: "管理员", user: "用户"})[profile?.role] || profile?.role || "—" }}</dd></div>
        <div><dt>用户组</dt><dd>
          <b :style="{ color: myTier.group_color || undefined }">
            <component v-if="tierIconComp" :is="tierIconComp" /> {{ myTier.group_name || "—" }}
          </b>
        </dd></div>
        <div><dt>用户组到期</dt><dd>{{ formatTime(myTier.expire_at) }}</dd></div>
        <div><dt>注册时间</dt><dd>{{ formatTime(profile?.created_at) }}</dd></div>
        <div><dt>钱包余额</dt><dd><router-link class="yc-link" to="/console/billing">{{ balanceText }}</router-link></dd></div>
      </dl>
    </section>
    <section class="yc-card account-security">
      <div class="yc-title">
        <h2>登录与安全<InfoHint label="两步验证说明" :text="twoFAEnabled
          ? '已启用两步验证，修改安全设置时需要验证器中的动态验证码。'
          : '建议启用两步验证，保护账号和云资源安全。'" /></h2>
      </div>
      <div class="security-list">
        <div>
          <MailIcon /><span>登录邮箱</span>
          <small>{{ securityContacts.email_bound ? securityContacts.email_masked || "已绑定" : "未绑定" }}</small>
          <button class="yc-link" @click="openProtectedFlow('email')">{{ securityContacts.email_bound ? "换绑" : "绑定" }}</button>
        </div>
        <div>
          <MobileIcon /><span>手机号码</span>
          <small>{{ securityContacts.phone_bound ? securityContacts.phone_masked || "已绑定" : "未绑定" }}</small>
          <button class="yc-link" @click="openProtectedFlow('phone')">{{ securityContacts.phone_bound ? "换绑" : "绑定" }}</button>
        </div>
        <div>
          <LockOnIcon /><span>登录密码</span>
          <small>••••••••</small>
          <button class="yc-link" @click="openProtectedFlow('password')">修改密码</button>
        </div>
        <div>
          <SecuredIcon /><span>两步验证</span>
          <small :class="{ 'yc-green': twoFAEnabled }">{{ twoFAEnabled ? "已启用" : "未启用" }}</small>
          <button class="yc-link" @click="openProtectedFlow('twofa')">{{ twoFAEnabled ? "更换验证器" : "启用" }}</button>
        </div>
        <div>
          <KeyIcon /><span>API 密钥</span>
          <small>{{ keySummary }}</small>
          <router-link to="/console/api-keys" class="yc-link">管理密钥</router-link>
        </div>
      </div>
    </section>

    <t-dialog
      placement="center"
      v-model:visible="editModalVisible"
      header="编辑个人资料"
      :width="500"
      @confirm="handleSubmit"
      @close="resetForm"
      :confirm-loading="submitting"
    >
      <t-form reset-type="initial" ref="formRef" label-align="top" :data="form" :rules="rules">
        <t-form-item label="用户名" name="username">
          <t-input v-model="form.username" placeholder="请输入用户名" :maxlength="INPUT_LIMITS.USERNAME">
            <template #prefixIcon>
              <UserIcon />
            </template>
          </t-input>
        </t-form-item>
        <t-form-item label="QQ号码" name="qq">
          <t-input v-model="form.qq" placeholder="请输入QQ号码" :maxlength="INPUT_LIMITS.QQ">
            <template #prefixIcon>
              <LogoQqIcon />
            </template>
          </t-input>
        </t-form-item>
      </t-form>
    </t-dialog>

    <t-dialog
      placement="center"
      v-model:visible="passwordModalVisible"
      header="修改登录密码"
      :width="460"
      @confirm="submitPasswordChange"
      @close="resetPasswordForm"
      :confirm-loading="securityLoading.password"
    >
      <t-form
        reset-type="initial"
        ref="passwordFormRef"
        label-align="top"
        :data="securityForm"
        :rules="passwordRules"
      >
        <t-form-item label="当前密码" name="current_password">
          <t-input
            type="password"
            v-model="securityForm.current_password"
            placeholder="请输入当前密码"
            :maxlength="INPUT_LIMITS.PASSWORD"
          />
        </t-form-item>
        <t-form-item label="新密码" name="new_password">
          <t-input
            type="password"
            v-model="securityForm.new_password"
            placeholder="请输入新密码"
            :maxlength="INPUT_LIMITS.PASSWORD"
          />
        </t-form-item>
        <t-form-item label="确认新密码" name="confirm_new_password">
          <t-input
            type="password"
            v-model="securityForm.confirm_new_password"
            placeholder="请再次输入新密码"
            :maxlength="INPUT_LIMITS.PASSWORD"
          />
        </t-form-item>
      </t-form>
      <div class="subtle">
        忘记当前密码？
        <router-link to="/forgot-password">通过找回密码重置</router-link>
      </div>
    </t-dialog>

    <t-dialog
      placement="center"
      v-model:visible="securityModalVisible"
      :header="securityModalTitle"
      :width="500"
      :footer="false"
    >
      <div v-if="securityModalType === 'twofa'" class="yc-form">
        <NoticeBox
          :theme="twoFAEnabled ? 'success' : 'info'"
          :title="twoFAEnabled ? '当前已启用 2FA' : '当前未启用 2FA'"
          :description="
            twoFAEnabled
              ? '换绑流程：验证当前 2FA 后生成新绑定信息，再用新设备验证码确认。'
              : '首次绑定流程：验证登录密码后生成绑定信息，再输入验证码确认。'
          "
        />
        <div class="yc-form">
          <t-input
            type="password"
            v-if="!twoFAEnabled"
            v-model="securityForm.twofa_password"
            placeholder="当前登录密码"
            :maxlength="INPUT_LIMITS.PASSWORD"
          />
          <t-input
            v-else
            v-model="securityForm.twofa_current_code"
            placeholder="当前 2FA 验证码（6 位）"
            :maxlength="6"
          />
          <t-button
            theme="primary"
            variant="base"
            :disabled="!canSubmitTwoFASetup"
            :loading="securityLoading.setup"
            @click="submitTwoFASetup"
          >
            {{ twoFAEnabled ? "重新生成绑定信息" : "生成绑定信息" }}
          </t-button>
        </div>
        <div v-if="twoFASecret" class="twofa-setup">
          <div class="twofa-qr">
            <img v-if="twoFAQRCode" :src="twoFAQRCode" alt="2FA QRCode" />
            <div v-else class="twofa-qr-placeholder">二维码生成失败</div>
          </div>
          <div class="twofa-meta">
            <div class="twofa-meta-title">请用 Google / Microsoft Authenticator 扫码</div>
            <div class="twofa-meta-subtitle">请勿将二维码分享给他人。</div>
          </div>
        </div>
        <div v-if="twoFASecret" class="confirm-row">
          <t-input v-model="securityForm.twofa_code" placeholder="输入验证器中的 6 位验证码" :maxlength="6" />
          <t-button
            theme="primary"
            variant="base"
            :disabled="!canSubmitTwoFAConfirm"
            :loading="securityLoading.confirm"
            @click="submitTwoFAConfirm"
          >
            完成绑定
          </t-button>
        </div>
      </div>

      <div v-else-if="securityModalType === 'email'" class="yc-form">
        <NoticeBox
          :theme="securityContacts.email_bound ? 'success' : 'info'"
          :title="
            securityContacts.email_bound ? `当前绑定：${securityContacts.email_masked || '-'}` : '当前未绑定邮箱'
          "
          description="先完成一次身份校验，再发送邮箱验证码并确认绑定。"
        />
        <div class="yc-form">
          <t-input
            v-model="securityForm.bind_email_value"
            placeholder="请输入要绑定的新邮箱"
            :maxlength="INPUT_LIMITS.EMAIL"
          />
          <NoticeBox v-if="twoFAEnabled" theme="success" title="已完成 2FA 身份校验，可继续绑定流程" />
          <t-input
            type="password"
            v-else
            v-model="securityForm.bind_email_password"
            placeholder="当前登录密码"
            :maxlength="INPUT_LIMITS.PASSWORD"
          />
          <t-input v-model="securityForm.bind_email_code" placeholder="输入邮箱验证码（4-8 位）" :maxlength="8" />
          <div class="confirm-row">
            <t-button
              theme="default"
              variant="outline"
              :disabled="!canSendEmailCode"
              :loading="securityLoading.emailSend"
              @click="sendEmailBindCode"
            >
              {{ emailCodeCooldown > 0 ? `${emailCodeCooldown}s 后重发` : "发送验证码" }}
            </t-button>
            <t-button
              theme="primary"
              variant="base"
              :disabled="!canConfirmEmailBind"
              :loading="securityLoading.emailConfirm"
              @click="submitEmailBind"
            >
              确认绑定
            </t-button>
          </div>
        </div>
      </div>

      <div v-else class="yc-form">
        <NoticeBox
          :theme="securityContacts.phone_bound ? 'success' : 'info'"
          :title="
            securityContacts.phone_bound ? `当前绑定：${securityContacts.phone_masked || '-'}` : '当前未绑定手机号'
          "
          description="先完成一次身份校验，再发送短信验证码并确认绑定。"
        />
        <div class="yc-form">
          <t-input
            v-model="securityForm.bind_phone_value"
            placeholder="请输入要绑定的新手机号"
            :maxlength="INPUT_LIMITS.PHONE"
          />
          <NoticeBox v-if="twoFAEnabled" theme="success" title="已完成 2FA 身份校验，可继续绑定流程" />
          <t-input
            type="password"
            v-else
            v-model="securityForm.bind_phone_password"
            placeholder="当前登录密码"
            :maxlength="INPUT_LIMITS.PASSWORD"
          />
          <t-input v-model="securityForm.bind_phone_code" placeholder="输入短信验证码（4-8 位）" :maxlength="8" />
          <div class="confirm-row">
            <t-button
              theme="default"
              variant="outline"
              :disabled="!canSendPhoneCode"
              :loading="securityLoading.phoneSend"
              @click="sendPhoneBindCode"
            >
              {{ phoneCodeCooldown > 0 ? `${phoneCodeCooldown}s 后重发` : "发送验证码" }}
            </t-button>
            <t-button
              theme="primary"
              variant="base"
              :disabled="!canConfirmPhoneBind"
              :loading="securityLoading.phoneConfirm"
              @click="submitPhoneBind"
            >
              确认绑定
            </t-button>
          </div>
        </div>
      </div>
    </t-dialog>

    <t-dialog
      placement="center"
      v-model:visible="precheckVisible"
      :header="precheckTitle"
      :confirm-loading="precheckLoading"
      confirm-btn="继续"
      cancel-btn="取消"
      @confirm="submitPrecheck"
      @close="resetPrecheck"
    >
      <NoticeBox
        theme="info"
        title="两步验证"
        description="请输入当前验证器中的 6 位动态验证码。"
        class="modal-alert"
      />
      <t-input v-model="precheckCode" :maxlength="6" placeholder="请输入 6 位 2FA 验证码" />
    </t-dialog>
  </div>
</template>

<script setup>
import AccountAvatar from '@/components/AccountAvatar.vue';
import InfoHint from '@/components/InfoHint.vue';
import { validationRule } from "@/ui/contracts";
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from "vue";
import dayjs from "dayjs";
import QRCode from "qrcode";
import {
  EditIcon, MailIcon, LockOnIcon, MobileIcon, KeyIcon,
  SecuredIcon,
  UserIcon,
  LogoQqIcon,
  ActivityIcon,
  GiftIcon,
  HeartIcon,
  StarIcon,
  MemberIcon,
  RocketIcon,
  CertificateIcon
} from "tdesign-icons-vue-next";
import { useAuthStore } from "@/stores/auth";
import {
  changeMyPassword,
  confirmMyEmailBind,
  confirmMyPhoneBind,
  confirmTwoFA,
  getMySecurityContacts,
  getMyUserTier,
  getRealNameStatus,
  getTwoFAStatus,
  getWallet,
  listUserApiKeys,
  sendMyEmailBindCode,
  sendMyPhoneBindCode,
  verifyMyEmailBind2FA,
  verifyMyPhoneBind2FA,
  setupTwoFA
} from "@/services/user";
import { normalizeWallet } from "@/utils/wallet";
import { message } from "@/ui/feedback";
import { INPUT_LIMITS } from "@/constants/inputLimits";

const formatTime = (value) => {
  if (!value) return "-";
  return dayjs(value).format("YYYY-MM-DD HH:mm:ss");
};

const extractPayload = (res) => {
  const body = res?.data;
  if (body && typeof body === "object" && body.data && typeof body.data === "object") {
    return body.data;
  }
  return body || {};
};

const auth = useAuthStore();
const profile = computed(() => auth.profile);
const wallet = ref(null);
const keySummary = ref("");
const realname = ref(null);
const myTier = ref({
  group_id: 0,
  group_name: "",
  group_color: "",
  group_icon: "",
  expire_at: ""
});

const tierIconComp = computed(() => {
  const icon = String(myTier.value?.group_icon || "")
    .trim()
    .toLowerCase();
  if (!icon) return null;
  const icons = new Map([
    ["fire", ActivityIcon],
    ["gift", GiftIcon],
    ["heart", HeartIcon],
    ["star", StarIcon],
    ["crown", MemberIcon],
    ["rocket", RocketIcon],
    ["thunder", ActivityIcon],
    ["trophy", CertificateIcon]
  ]);
  return icons.get(icon) || SecuredIcon;
});
const editModalVisible = ref(false);
const passwordModalVisible = ref(false);
const securityModalVisible = ref(false);
const securityModalType = ref("twofa");
const precheckVisible = ref(false);
const precheckTarget = ref("");
const precheckCode = ref("");
const precheckLoading = ref(false);
const submitting = ref(false);
const formRef = ref();
const passwordFormRef = ref();
const form = reactive({
  username: "",
  qq: ""
});
const securityForm = reactive({
  current_password: "",
  new_password: "",
  confirm_new_password: "",
  password_totp: "",
  profile_totp: "",
  twofa_password: "",
  twofa_current_code: "",
  twofa_code: "",
  bind_email_value: "",
  bind_email_code: "",
  bind_email_password: "",
  bind_email_totp: "",
  bind_email_ticket: "",
  bind_phone_value: "",
  bind_phone_code: "",
  bind_phone_password: "",
  bind_phone_totp: "",
  bind_phone_ticket: ""
});
const securityLoading = reactive({
  password: false,
  setup: false,
  confirm: false,
  emailSend: false,
  emailConfirm: false,
  phoneSend: false,
  phoneConfirm: false
});
const securityContacts = reactive({
  email_bound: false,
  phone_bound: false,
  email_masked: "",
  phone_masked: ""
});
const twoFAEnabled = ref(false);
const twoFASecret = ref("");
const twoFAUrl = ref("");
const twoFAQRCode = ref("");
const emailCodeCooldown = ref(0);
const phoneCodeCooldown = ref(0);
const emailCodeSent = ref(false);
const phoneCodeSent = ref(false);
let emailCodeTimer = null;
let phoneCodeTimer = null;

const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const phonePattern = /^[0-9+\-\s]{6,20}$/;
const otpPattern = /^\d{6}$/;

const rules = {
  username: [
    { required: true, message: "请输入用户名", trigger: "blur" },
    {
      min: 2,
      max: INPUT_LIMITS.USERNAME,
      message: `用户名长度应为2-${INPUT_LIMITS.USERNAME}个字符`,
      trigger: "blur"
    }
  ],
  qq: []
};

const passwordRules = {
  current_password: [{ required: true, message: "请输入当前密码", trigger: "blur" }],
  new_password: [
    { required: true, message: "请输入新密码", trigger: "blur" },
    { min: 6, max: INPUT_LIMITS.PASSWORD, message: `密码长度应为6-${INPUT_LIMITS.PASSWORD}位`, trigger: "blur" }
  ],
  confirm_new_password: [
    {
      validator: validationRule((_rule, value) => {
        if (String(value || "") !== String(securityForm.new_password || "")) {
          return Promise.reject("两次输入密码不一致");
        }
        return Promise.resolve();
      }),
      trigger: "blur"
    }
  ]
};

const normalizedTwoFACurrentCode = computed(() => String(securityForm.twofa_current_code || "").trim());
const normalizedTwoFAConfirmCode = computed(() => String(securityForm.twofa_code || "").trim());
const normalizedProfileTotp = computed(() => String(securityForm.profile_totp || "").trim());
const normalizedPasswordTotp = computed(() => String(securityForm.password_totp || "").trim());
const normalizedEmail = computed(() => String(securityForm.bind_email_value || "").trim());
const normalizedPhone = computed(() => String(securityForm.bind_phone_value || "").trim());
const normalizedEmailCode = computed(() => String(securityForm.bind_email_code || "").trim());
const normalizedPhoneCode = computed(() => String(securityForm.bind_phone_code || "").trim());

const isEmailValid = computed(() => emailPattern.test(normalizedEmail.value));
const isPhoneValid = computed(() => phonePattern.test(normalizedPhone.value));
const emailTicketReady = computed(() => String(securityForm.bind_email_ticket || "").trim().length > 0);
const phoneTicketReady = computed(() => String(securityForm.bind_phone_ticket || "").trim().length > 0);

const canSubmitTwoFASetup = computed(() => {
  if (securityLoading.setup) return false;
  if (twoFAEnabled.value) return otpPattern.test(normalizedTwoFACurrentCode.value);
  return String(securityForm.twofa_password || "").trim().length > 0;
});

const canSubmitTwoFAConfirm = computed(() => {
  if (!twoFASecret.value || !twoFAQRCode.value || securityLoading.confirm) return false;
  return otpPattern.test(normalizedTwoFAConfirmCode.value);
});

const canSendEmailCode = computed(() => {
  if (securityLoading.emailSend || emailCodeCooldown.value > 0) return false;
  if (!isEmailValid.value) return false;
  if (twoFAEnabled.value) return emailTicketReady.value;
  return String(securityForm.bind_email_password || "").trim().length > 0;
});

const canSendPhoneCode = computed(() => {
  if (securityLoading.phoneSend || phoneCodeCooldown.value > 0) return false;
  if (!isPhoneValid.value) return false;
  if (twoFAEnabled.value) return phoneTicketReady.value;
  return String(securityForm.bind_phone_password || "").trim().length > 0;
});

const canConfirmEmailBind = computed(() => {
  if (securityLoading.emailConfirm) return false;
  if (!emailCodeSent.value) return false;
  if (!isEmailValid.value) return false;
  return /^[0-9A-Za-z]{4,8}$/.test(normalizedEmailCode.value);
});

const canConfirmPhoneBind = computed(() => {
  if (securityLoading.phoneConfirm) return false;
  if (!phoneCodeSent.value) return false;
  if (!isPhoneValid.value) return false;
  return /^[0-9A-Za-z]{4,8}$/.test(normalizedPhoneCode.value);
});

const stopEmailCooldown = () => {
  if (!emailCodeTimer) return;
  clearInterval(emailCodeTimer);
  emailCodeTimer = null;
};

const stopPhoneCooldown = () => {
  if (!phoneCodeTimer) return;
  clearInterval(phoneCodeTimer);
  phoneCodeTimer = null;
};

const startEmailCooldown = (seconds = 60) => {
  stopEmailCooldown();
  emailCodeCooldown.value = seconds;
  emailCodeTimer = setInterval(() => {
    if (emailCodeCooldown.value <= 1) {
      emailCodeCooldown.value = 0;
      stopEmailCooldown();
      return;
    }
    emailCodeCooldown.value -= 1;
  }, 1000);
};

const startPhoneCooldown = (seconds = 60) => {
  stopPhoneCooldown();
  phoneCodeCooldown.value = seconds;
  phoneCodeTimer = setInterval(() => {
    if (phoneCodeCooldown.value <= 1) {
      phoneCodeCooldown.value = 0;
      stopPhoneCooldown();
      return;
    }
    phoneCodeCooldown.value -= 1;
  }, 1000);
};

const resetTwoFAState = () => {
  securityForm.twofa_password = "";
  securityForm.twofa_current_code = "";
  securityForm.twofa_code = "";
  twoFASecret.value = "";
  twoFAUrl.value = "";
  twoFAQRCode.value = "";
};

const resetEmailBindState = () => {
  securityForm.bind_email_value = "";
  securityForm.bind_email_code = "";
  securityForm.bind_email_password = "";
  securityForm.bind_email_totp = "";
  securityForm.bind_email_ticket = "";
  emailCodeSent.value = false;
  emailCodeCooldown.value = 0;
  stopEmailCooldown();
};

const resetPhoneBindState = () => {
  securityForm.bind_phone_value = "";
  securityForm.bind_phone_code = "";
  securityForm.bind_phone_password = "";
  securityForm.bind_phone_totp = "";
  securityForm.bind_phone_ticket = "";
  phoneCodeSent.value = false;
  phoneCodeCooldown.value = 0;
  stopPhoneCooldown();
};

onMounted(() => {
  if (auth.token) {
    auth.fetchMe().catch(() => {});
  } else if (!auth.profile) {
    auth.fetchMe().catch(() => {});
  }
  fetchExtras();
  fetchTwoFAStatus();
  fetchSecurityContacts();
});

onBeforeUnmount(() => {
  stopEmailCooldown();
  stopPhoneCooldown();
});

watch(
  profile,
  (val) => {
    if (!val) return;
    form.username = val.username || "";
    form.qq = val.qq || "";
  },
  { immediate: true }
);

const openEditModal = () => {
  form.username = profile.value?.username || "";
  form.qq = profile.value?.qq || "";
  editModalVisible.value = true;
};

const resetForm = () => {
  securityForm.profile_totp = "";
  formRef.value?.clearValidate();
};

const openPasswordModal = () => {
  securityForm.current_password = "";
  securityForm.new_password = "";
  securityForm.confirm_new_password = "";
  passwordModalVisible.value = true;
};

const resetPasswordForm = () => {
  securityForm.current_password = "";
  securityForm.new_password = "";
  securityForm.confirm_new_password = "";
  securityForm.password_totp = "";
  passwordFormRef.value?.clearValidate();
};

const openSecurityModal = async (type, options = {}) => {
  const keepTicket = !!options.keepTicket;
  securityModalType.value = type;
  securityModalVisible.value = true;
  if (type === "twofa") {
    resetTwoFAState();
    return;
  }
  if (type === "email") {
    const ticket = keepTicket ? String(securityForm.bind_email_ticket || "").trim() : "";
    resetEmailBindState();
    if (ticket) securityForm.bind_email_ticket = ticket;
    await Promise.all([fetchTwoFAStatus(), fetchSecurityContacts()]);
    return;
  }
  const ticket = keepTicket ? String(securityForm.bind_phone_ticket || "").trim() : "";
  resetPhoneBindState();
  if (ticket) securityForm.bind_phone_ticket = ticket;
  await Promise.all([fetchTwoFAStatus(), fetchSecurityContacts()]);
};

const precheckTitle = computed(() => {
  if (precheckTarget.value === "edit") return "验证 2FA 后编辑资料";
  if (precheckTarget.value === "password") return "验证 2FA 后修改密码";
  if (precheckTarget.value === "email") return "验证 2FA 后绑定邮箱";
  if (precheckTarget.value === "phone") return "验证 2FA 后绑定手机";
  return "验证 2FA 后进入设置";
});

const resetPrecheck = () => {
  precheckCode.value = "";
  precheckLoading.value = false;
  precheckVisible.value = false;
  precheckTarget.value = "";
};

const openProtectedFlow = async (target) => {
  await fetchTwoFAStatus();
  if (target === "twofa") return openSecurityModal(target);
  if (!twoFAEnabled.value) {
    if (target === "edit") return openEditModal();
    if (target === "password") return openPasswordModal();
    if (target === "email" || target === "phone") return openSecurityModal(target);
    return;
  }
  precheckTarget.value = target;
  precheckCode.value = "";
  precheckVisible.value = true;
};

const submitPrecheck = async () => {
  const code = String(precheckCode.value || "").trim();
  if (!otpPattern.test(code)) {
    message.warning("请输入 6 位 2FA 验证码");
    return;
  }
  precheckLoading.value = true;
  try {
    if (precheckTarget.value === "email") {
      const res = await verifyMyEmailBind2FA({ totp_code: code });
      const d = extractPayload(res);
      securityForm.bind_email_ticket = String(d.security_ticket || "").trim();
      if (!securityForm.bind_email_ticket) {
        message.error("2FA 校验失败");
        return;
      }
    } else if (precheckTarget.value === "phone") {
      const res = await verifyMyPhoneBind2FA({ totp_code: code });
      const d = extractPayload(res);
      securityForm.bind_phone_ticket = String(d.security_ticket || "").trim();
      if (!securityForm.bind_phone_ticket) {
        message.error("2FA 校验失败");
        return;
      }
    } else if (precheckTarget.value === "edit") {
      securityForm.profile_totp = code;
    } else if (precheckTarget.value === "password") {
      securityForm.password_totp = code;
    }

    const target = precheckTarget.value;
    precheckVisible.value = false;
    precheckCode.value = "";
    precheckTarget.value = "";
    if (target === "email" || target === "phone") message.success("2FA 验证通过");

    if (target === "edit") return openEditModal();
    if (target === "password") return openPasswordModal();
    if (target === "email" || target === "phone") return openSecurityModal(target, { keepTicket: true });
  } catch (e) {
    message.error(e?.response?.data?.error || "2FA 校验失败");
  } finally {
    precheckLoading.value = false;
  }
};

watch(securityModalVisible, (open) => {
  if (open) return;
  resetTwoFAState();
  resetEmailBindState();
  resetPhoneBindState();
});

const handleSubmit = async () => {
  try {
    if ((await formRef.value?.validate()) !== true) return;
  } catch {
    return;
  }

  const currentUsername = String(profile.value?.username || "").trim();
  const nextUsername = String(form.username || "").trim();
  const sensitiveChanged = nextUsername && nextUsername !== currentUsername;
  if (twoFAEnabled.value && sensitiveChanged && !otpPattern.test(normalizedProfileTotp.value)) {
    message.warning("已启用2FA，修改账号需输入6位验证码");
    return;
  }

  submitting.value = true;
  try {
    const payload = {
      username: form.username,
      qq: form.qq,
      totp_code: twoFAEnabled.value && sensitiveChanged ? normalizedProfileTotp.value : undefined
    };
    await auth.updateProfile(payload);
    editModalVisible.value = false;
    resetForm();
    message.success("资料已更新");
  } catch (error) {
    // error handled by store
  } finally {
    submitting.value = false;
  }
};

const fetchExtras = () =>
  Promise.allSettled([
    getWallet().then(({ data }) => {
      wallet.value = normalizeWallet(data);
    }),
    getRealNameStatus().then(({ data }) => {
      realname.value = data;
    }),
    getMyUserTier().then(({ data }) => {
      if (data) myTier.value = data;
    }),
    listUserApiKeys({ limit: 100, offset: 0 }).then(({ data }) => {
      const keys = data?.items || [];
      keySummary.value =
        data?.total > keys.length
          ? `共 ${data.total} 个`
          : `${keys.filter((key) => key.status === "active").length} 个已启用`;
    })
  ]);

const fetchTwoFAStatus = async () => {
  try {
    const res = await getTwoFAStatus();
    const d = extractPayload(res);
    if (typeof d.enabled !== "undefined") {
      twoFAEnabled.value = !!d.enabled;
      return;
    }
    if (typeof d.totp_enabled !== "undefined") {
      twoFAEnabled.value = !!d.totp_enabled;
    }
  } catch {
    const profileTotp = (auth.profile || {})?.totp_enabled;
    if (typeof profileTotp !== "undefined") {
      twoFAEnabled.value = !!profileTotp;
      return;
    }
    const fromProfile = Boolean((auth.profile || {})?.totp_enabled);
    if (fromProfile) {
      twoFAEnabled.value = true;
    }
  }
};

const fetchSecurityContacts = async () => {
  try {
    const res = await getMySecurityContacts();
    const d = extractPayload(res);
    securityContacts.email_bound = !!d.email_bound;
    securityContacts.phone_bound = !!d.phone_bound;
    securityContacts.email_masked = String(d.email_masked || "");
    securityContacts.phone_masked = String(d.phone_masked || "");
    if (typeof d.totp_enabled !== "undefined") {
      twoFAEnabled.value = !!d.totp_enabled;
    }
  } catch {
    const profileEmailBound = (auth.profile || {})?.email_bound;
    const profilePhoneBound = (auth.profile || {})?.phone_bound;
    const profileEmailMasked = String((auth.profile || {})?.email_masked || "").trim();
    const profilePhoneMasked = String((auth.profile || {})?.phone_masked || "").trim();
    if (typeof profileEmailBound !== "undefined") {
      securityContacts.email_bound = !!profileEmailBound;
    }
    if (typeof profilePhoneBound !== "undefined") {
      securityContacts.phone_bound = !!profilePhoneBound;
    }
    if (!securityContacts.email_masked && profileEmailMasked) {
      securityContacts.email_masked = profileEmailMasked;
    }
    if (!securityContacts.phone_masked && profilePhoneMasked) {
      securityContacts.phone_masked = profilePhoneMasked;
    }

    const profileEmail = String((auth.profile || {})?.email || "").trim();
    const profilePhone = String((auth.profile || {})?.phone || "").trim();
    if (!securityContacts.email_masked && profileEmail) {
      securityContacts.email_masked = profileEmail;
    }
    if (!securityContacts.phone_masked && profilePhone) {
      securityContacts.phone_masked = profilePhone;
    }
    if (!securityContacts.email_bound && profileEmail) {
      securityContacts.email_bound = true;
    }
    if (!securityContacts.phone_bound && profilePhone) {
      securityContacts.phone_bound = true;
    }
  }
};

const submitPasswordChange = async () => {
  try {
    if ((await passwordFormRef.value?.validate()) !== true) return;
  } catch {
    return;
  }
  if (twoFAEnabled.value && !otpPattern.test(normalizedPasswordTotp.value)) {
    message.warning("已启用2FA，修改密码需输入6位验证码");
    return;
  }
  securityLoading.password = true;
  try {
    await changeMyPassword({
      current_password: securityForm.current_password,
      new_password: securityForm.new_password,
      totp_code: twoFAEnabled.value ? normalizedPasswordTotp.value : undefined
    });
    resetPasswordForm();
    passwordModalVisible.value = false;
    message.success("密码已更新");
  } catch (e) {
    message.error(e?.response?.data?.error || "更新失败");
  } finally {
    securityLoading.password = false;
  }
};

const submitTwoFASetup = async () => {
  if (!canSubmitTwoFASetup.value) {
    message.warning(twoFAEnabled.value ? "请输入 6 位当前 2FA 验证码" : "请输入当前登录密码");
    return;
  }
  securityLoading.setup = true;
  try {
    const res = await setupTwoFA({
      password: twoFAEnabled.value ? undefined : String(securityForm.twofa_password || "").trim(),
      current_code: twoFAEnabled.value ? normalizedTwoFACurrentCode.value : undefined
    });
    const d = extractPayload(res);
    twoFASecret.value = String(d.secret || "");
    twoFAUrl.value = String(d.otpauth_url || "");
    if (!twoFASecret.value) {
      message.error("未获取到2FA信息");
      return;
    }
    if (twoFAUrl.value) {
      try {
        twoFAQRCode.value = await QRCode.toDataURL(twoFAUrl.value, {
          width: 180,
          margin: 1
        });
      } catch {
        twoFAQRCode.value = "";
        twoFASecret.value = "";
        twoFAUrl.value = "";
        message.error("二维码生成失败，请重试");
        return;
      }
    }
    if (!twoFAQRCode.value) {
      twoFASecret.value = "";
      twoFAUrl.value = "";
      message.error("二维码生成失败，请重试");
      return;
    }
    message.success("已生成，请使用验证器添加后输入验证码确认");
  } catch (e) {
    const raw = String(e?.response?.data?.error || "").toLowerCase();
    if (raw.includes("unauthorized")) {
      message.error(twoFAEnabled.value ? "当前 2FA 验证码错误" : "登录密码错误");
    } else {
      message.error(e?.response?.data?.error || "生成失败");
    }
  } finally {
    securityLoading.setup = false;
  }
};

const submitTwoFAConfirm = async () => {
  if (!canSubmitTwoFAConfirm.value) {
    message.warning("请输入 6 位验证码完成确认");
    return;
  }
  securityLoading.confirm = true;
  try {
    await confirmTwoFA({ code: normalizedTwoFAConfirmCode.value });
    securityForm.twofa_code = "";
    twoFASecret.value = "";
    twoFAUrl.value = "";
    twoFAQRCode.value = "";
    await fetchTwoFAStatus();
    securityModalVisible.value = false;
    message.success("两步验证已启用");
  } catch (e) {
    const raw = String(e?.response?.data?.error || "").toLowerCase();
    if (raw.includes("unauthorized")) {
      message.error("验证码错误，请检查验证器时间后重试");
    } else {
      message.error(e?.response?.data?.error || "确认失败");
    }
  } finally {
    securityLoading.confirm = false;
  }
};

const sendEmailBindCode = async () => {
  if (!isEmailValid.value) {
    message.warning("请输入有效邮箱地址");
    return;
  }
  if (twoFAEnabled.value && !emailTicketReady.value) {
    message.warning("请先完成 2FA 校验");
    return;
  }
  if (!twoFAEnabled.value && !String(securityForm.bind_email_password || "").trim()) {
    message.warning("请输入当前登录密码");
    return;
  }
  securityLoading.emailSend = true;
  try {
    await sendMyEmailBindCode({
      value: normalizedEmail.value,
      current_password: twoFAEnabled.value ? undefined : String(securityForm.bind_email_password || "").trim(),
      security_ticket: twoFAEnabled.value ? String(securityForm.bind_email_ticket || "").trim() : undefined
    });
    emailCodeSent.value = true;
    startEmailCooldown();
    message.success("邮箱验证码已发送");
  } catch (e) {
    message.error(e?.response?.data?.error || "发送失败");
  } finally {
    securityLoading.emailSend = false;
  }
};

const submitEmailBind = async () => {
  if (!canConfirmEmailBind.value) {
    message.warning("请输入邮箱和有效验证码后再提交");
    return;
  }
  securityLoading.emailConfirm = true;
  try {
    await confirmMyEmailBind({
      value: normalizedEmail.value,
      code: normalizedEmailCode.value,
      security_ticket: twoFAEnabled.value ? String(securityForm.bind_email_ticket || "").trim() : undefined
    });
    resetEmailBindState();
    securityModalVisible.value = false;
    message.success("邮箱绑定已更新");
    await Promise.all([auth.fetchMe(), fetchSecurityContacts()]);
  } catch (e) {
    message.error(e?.response?.data?.error || "提交失败");
  } finally {
    securityLoading.emailConfirm = false;
  }
};

const sendPhoneBindCode = async () => {
  if (!isPhoneValid.value) {
    message.warning("请输入有效手机号");
    return;
  }
  if (twoFAEnabled.value && !phoneTicketReady.value) {
    message.warning("请先完成 2FA 校验");
    return;
  }
  if (!twoFAEnabled.value && !String(securityForm.bind_phone_password || "").trim()) {
    message.warning("请输入当前登录密码");
    return;
  }
  securityLoading.phoneSend = true;
  try {
    await sendMyPhoneBindCode({
      value: normalizedPhone.value,
      current_password: twoFAEnabled.value ? undefined : String(securityForm.bind_phone_password || "").trim(),
      security_ticket: twoFAEnabled.value ? String(securityForm.bind_phone_ticket || "").trim() : undefined
    });
    phoneCodeSent.value = true;
    startPhoneCooldown();
    message.success("短信验证码已发送");
  } catch (e) {
    message.error(e?.response?.data?.error || "发送失败");
  } finally {
    securityLoading.phoneSend = false;
  }
};

const submitPhoneBind = async () => {
  if (!canConfirmPhoneBind.value) {
    message.warning("请输入手机号和有效验证码后再提交");
    return;
  }
  securityLoading.phoneConfirm = true;
  try {
    await confirmMyPhoneBind({
      value: normalizedPhone.value,
      code: normalizedPhoneCode.value,
      security_ticket: twoFAEnabled.value ? String(securityForm.bind_phone_ticket || "").trim() : undefined
    });
    resetPhoneBindState();
    securityModalVisible.value = false;
    message.success("手机号绑定已更新");
    await Promise.all([auth.fetchMe(), fetchSecurityContacts()]);
  } catch (e) {
    message.error(e?.response?.data?.error || "提交失败");
  } finally {
    securityLoading.phoneConfirm = false;
  }
};

const balanceText = computed(() => {
  if (!wallet.value) return "—";
  const value = Number(wallet.value.balance ?? 0);
  const currency = wallet.value?.currency || "CNY";
  if (Number.isNaN(value)) return "-";
  const prefix = currency === "CNY" ? "¥" : `${currency} `;
  return `${prefix}${value.toFixed(2)}`;
});

const realnameTag = computed(() => {
  if (!realname.value) return "—";
  if (realname.value.verified) return "个人已认证";
  if (!realname.value.enabled) return "未启用";
  const status = realname.value?.verification?.status;
  if (status === "pending") return "审核中";
  if (status === "failed") return "未通过";
  return "未认证";
});

const securityModalTitle = computed(() => {
  if (securityModalType.value === "email") return "邮箱绑定 / 换绑";
  if (securityModalType.value === "phone") return "手机绑定 / 换绑";
  return "双因素认证（2FA）";
});
</script>

<style scoped>
.account-page { grid-template-columns: minmax(318px, 35fr) minmax(0, 65fr); }
.identity { display: flex; align-items: center; gap: 18px; padding: 4px 0 22px; border-bottom: 1px solid var(--line); }
.identity > div, .facts dd, .security-list small { min-width: 0; overflow-wrap: anywhere; }
.identity h3 { font-size: 20px; line-height: 1.4; margin: 0 0 5px; font-weight: 600; }
.identity span, .facts dt { color: #65748b; }
.facts { margin: 16px 0 0; display: grid; gap: 14px; }
.facts div { display: flex; justify-content: space-between; gap: 12px; }
.facts dt { flex: none; }
.facts dd { margin: 0; text-align: right; }
.account-security { display: flex; flex-direction: column; container-type: inline-size; }
.account-security .yc-title { margin-bottom: 0; }
.security-list { display: grid; grid-template-rows: repeat(5, 1fr); flex: 1; }
.security-list > div {
  display: grid;
  grid-template-columns: 38px minmax(82px, 20%) 1fr auto;
  align-items: center;
  gap: 14px;
  padding: 18px 0;
}
.security-list > div + div { border-top: 1px solid var(--line); }
.security-list > div > .t-icon { background: #eff5ff; color: var(--blue); padding: 9px; width: 38px; height: 38px; }
.security-list small { color: #63728a; font-size: 14px; }
.security-list small.yc-green { color: #07835e; }
.security-list .yc-link { padding: 8px 0; }
@container (max-width: 520px) {
  .security-list > div { grid-template-columns: 34px 1fr auto; gap: 2px 10px; padding: 14px 0; }
  .security-list > div > .t-icon { grid-row: 1 / 3; width: 34px; height: 34px; padding: 7px; }
  .security-list small { grid-column: 2; font-size: 13px; }
  .security-list .yc-link { grid-area: 1 / 3 / 3; }
}
@media (max-width: 900px) {
  .account-page { grid-template-columns: minmax(0, 1fr); }
  .identity { padding: 0 0 16px; }
  .facts { gap: 10px; }
}
.subtle,
.twofa-meta-subtitle {
  color: #748098;
  font-size: 13px;
}
.subtle a {
  color: var(--td-brand-color);
}
.modal-alert {
  margin-bottom: 16px;
}
.twofa-setup {
  text-align: center;
}
.confirm-row {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  flex-wrap: wrap;
}
.confirm-row :deep(.t-input__wrap) {
  flex: 1 1 190px;
  min-width: 0;
}
</style>
