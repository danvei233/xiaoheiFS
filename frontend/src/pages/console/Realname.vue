<template>
  <div class="yc-stack">
    <div v-if="!realname" class="yc-dim">{{ loading ? "正在加载认证信息…" : "认证信息加载失败" }}</div>
    <section class="yc-card">
      <div class="yc-title">
        <h2>
          <SecuredIcon :class="{ 'yc-green': isVerified }" />
          {{ realname ? statusTitle : "实名认证" }}
          <InfoHint v-if="realname" label="认证说明" :text="statusDescription" />
        </h2>
        <router-link to="/console/profile">账号信息</router-link>
      </div>
      <div class="yc-info" v-if="verification">
        <div>
          <span>真实姓名</span>
          {{ maskName(verification.real_name) }}
        </div>
        <div>
          <span>认证类型</span>
          个人认证
        </div>
        <div>
          <span>证件号码</span>
          {{ maskIdNumber(verification.id_number) }}
        </div>
        <div>
          <span>认证状态</span>
          {{ isVerified ? "已通过" : statusTitle }}
        </div>
        <div>
          <span>提交时间</span>
          {{ formatDate(verification.created_at) }}
        </div>
        <div v-if="verification.verified_at">
          <span>审核时间</span>
          {{ formatDate(verification.verified_at) }}
        </div>
        <div v-if="verification.status === 'failed' && verification.reason">
          <span>拒绝原因</span>
          {{ verification.reason }}
        </div>
      </div>
      <div v-if="!isVerified && isEnabled" class="yc-stack">
        <t-steps readonly :current="currentStep" size="small" class="verification-steps">
          <t-step-item title="填写信息" />
          <t-step-item title="提交审核" />
          <t-step-item title="等待结果" />
          <t-step-item title="认证完成" />
        </t-steps>
        <div class="yc-row">
          <t-button
            v-if="verification?.status === 'pending' && verification.redirect_url"
            @click="continueFaceVerification(verification.redirect_url)"
          >
            继续人脸认证
          </t-button>
          <t-button v-else @click="showVerifyModal" :loading="submitting">
            {{ verification ? "重新认证" : "立即认证" }}
          </t-button>
          <button v-if="verification?.status === 'pending'" class="yc-link" @click="fetchData">刷新状态</button>
        </div>
      </div>
      <button v-if="!realname && !loading" class="yc-link" @click="fetchData">重新加载</button>
    </section>

    <t-dialog
      placement="center"
      v-model:visible="verifyModalVisible"
      header="实名认证"
      @confirm="handleSubmit"
      @close="resetForm"
      :confirm-loading="submitting"
      width="440px"
    >
      <p>请核对本人信息，提交后无法修改。</p>
      <t-form reset-type="initial" ref="formRef" :data="form" :rules="rules" label-align="top" class="verify-form">
        <t-form-item label="真实姓名" name="real_name">
          <t-input v-model="form.real_name" placeholder="请输入真实姓名" :maxlength="20" size="large" />
        </t-form-item>
        <t-form-item label="身份证号码" name="id_number">
          <t-input v-model="form.id_number" placeholder="请输入18位身份证号码" size="large" :maxlength="18" />
        </t-form-item>
      </t-form>
    </t-dialog>

    <t-dialog
      placement="center"
      v-model:visible="faceModalVisible"
      header="手机扫码完成人脸认证"
      :footer="false"
      width="420px"
      @close="closeFaceModal"
    >
      <div class="yc-form">
        <NoticeBox
          theme="info"
          title="请使用手机扫码"
          description="电脑端不直接拉起人脸认证，请使用手机浏览器/微信扫码后按页面提示完成认证。"
        />
        <div class="face-qr-wrap">
          <img v-if="faceQRDataURL" :src="faceQRDataURL" alt="face-qrcode" />
          <t-empty v-else description="二维码生成失败" />
        </div>
        <div class="face-actions">
          <t-button theme="default" variant="outline" @click="copyFaceURL" :disabled="!faceRedirectURL">
            复制链接
          </t-button>
          <t-button theme="default" variant="outline" @click="openFaceURL" :disabled="!faceRedirectURL">
            在当前设备打开
          </t-button>
          <t-button theme="primary" variant="base" @click="refreshFaceStatus">我已完成，刷新状态</t-button>
        </div>
      </div>
    </t-dialog>
  </div>
</template>

<script setup lang="ts">
import InfoHint from '@/components/InfoHint.vue';
import { ref, computed, onBeforeUnmount, onMounted } from "vue";
import { message } from "@/ui/feedback";
import type { FormInstance } from "tdesign-vue-next";
import QRCode from "qrcode";
import { SecuredIcon } from "tdesign-icons-vue-next";
import type { RealNameStatusResponse } from "@/services/types";
import { getRealNameStatus, submitRealNameVerification } from "@/services/user";

const realname = ref<RealNameStatusResponse | null>(null);
const loading = ref(true);
const submitting = ref(false);
const verifyModalVisible = ref(false);
const faceModalVisible = ref(false);
const faceQRDataURL = ref("");
const faceRedirectURL = ref("");
let facePollingTimer: ReturnType<typeof setInterval> | null = null;
const formRef = ref<FormInstance>();

const form = ref({
  real_name: "",
  id_number: ""
});

const rules = {
  real_name: [
    { required: true, message: "请输入真实姓名", trigger: "blur" },
    { min: 2, max: 20, message: "姓名长度应为2-20个字符", trigger: "blur" }
  ],
  id_number: [
    { required: true, message: "请输入身份证号码", trigger: "blur" },
    {
      pattern: /^[1-9]\d{5}(18|19|20)\d{2}(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])\d{3}[\dXx]$/,
      message: "请输入正确的身份证号码",
      trigger: "blur"
    }
  ]
};

const isEnabled = computed(() => realname.value?.enabled);
const isVerified = computed(() => realname.value?.verified);
const verification = computed(() => realname.value?.verification);
const currentStep = computed(() => {
  if (isVerified.value) return 3;
  if (verification.value?.status === "pending") return 2;
  return 0;
});

const statusTitle = computed(() => {
  if (isVerified.value) return "已完成个人实名认证";
  if (!isEnabled.value) return "功能未启用";
  if (verification.value?.status === "failed") return "认证未通过";
  if (verification.value?.status === "pending") return "审核中";
  return "尚未完成实名认证";
});

const statusDescription = computed(() => {
  if (!isEnabled.value) return "当前系统未启用实名认证功能";
  if (isVerified.value) return "认证信息已脱敏显示。如需更正，请联系客服。";
  if (verification.value?.status === "failed") return "认证未通过，请核对信息后重新提交。";
  if (verification.value?.status === "pending") return "您的实名认证正在审核中，请耐心等待";
  return "请使用本人真实姓名和身份证号码进行认证。";
});

const maskName = (name?: string) => {
  if (!name) return "";
  if (name.length <= 2) return name.charAt(0) + "*";
  return name.charAt(0) + "*".repeat(name.length - 2) + name.charAt(name.length - 1);
};

const maskIdNumber = (idNumber?: string) => {
  if (!idNumber || idNumber.length < 8) return "—";
  return idNumber.substring(0, 4) + "********" + idNumber.substring(idNumber.length - 4);
};

const formatDate = (date?: string) => {
  if (!date) return "-";
  return new Date(date).toLocaleString("zh-CN");
};

const showVerifyModal = () => {
  verifyModalVisible.value = true;
};

const resetForm = () => {
  form.value = { real_name: "", id_number: "" };
  formRef.value?.clearValidate();
};

const handleSubmit = async () => {
  try {
    if ((await formRef.value?.validate()) !== true) return;
  } catch {
    return;
  }

  submitting.value = true;
  try {
    const res = await submitRealNameVerification(form.value);
    const redirectURL = String(res?.data?.redirect_url || "").trim();
    verifyModalVisible.value = false;
    resetForm();
    if (redirectURL) {
      await continueFaceVerification(redirectURL);
      await fetchData();
      return;
    }
    await fetchData();
    if (isVerified.value) message.success("实名认证已完成");
    else if (verification.value?.status === "pending") message.info("提交成功，请等待审核");
  } catch (error: any) {
    message.error(error.response?.data?.error || "提交失败");
  } finally {
    submitting.value = false;
  }
};

const fetchData = async () => {
  loading.value = true;
  try {
    const res = await getRealNameStatus();
    realname.value = res.data;
  } catch {
    clearFacePolling();
  } finally {
    loading.value = false;
  }
};

const isMobileUA = () => {
  if (typeof navigator === "undefined") return false;
  return /Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Windows Phone|Mobile/i.test(navigator.userAgent || "");
};

const clearFacePolling = () => {
  if (facePollingTimer) {
    clearInterval(facePollingTimer);
    facePollingTimer = null;
  }
};

const startFacePolling = () => {
  clearFacePolling();
  facePollingTimer = setInterval(async () => {
    await fetchData();
    const st = String(realname.value?.verification?.status || "").toLowerCase();
    if (st === "verified" || st === "failed") {
      closeFaceModal();
      if (st === "verified") message.success("实名认证已完成");
      else message.error(verification.value?.reason || "实名认证失败");
    }
  }, 3000);
};

const continueFaceVerification = async (url: string) => {
  if (!/^https?:\/\//i.test(url)) {
    message.error("认证链接无效");
    return;
  }
  if (isMobileUA()) {
    window.location.assign(url);
    return;
  }
  await openFaceModal(url);
};

const openFaceModal = async (url: string) => {
  faceRedirectURL.value = url;
  try {
    faceQRDataURL.value = await QRCode.toDataURL(url, { width: 220, margin: 1 });
  } catch {
    faceQRDataURL.value = "";
  }
  faceModalVisible.value = true;
  startFacePolling();
};

const closeFaceModal = () => {
  faceModalVisible.value = false;
  faceQRDataURL.value = "";
  faceRedirectURL.value = "";
  clearFacePolling();
};

const copyFaceURL = async () => {
  if (!faceRedirectURL.value) return;
  try {
    await navigator.clipboard.writeText(faceRedirectURL.value);
    message.success("链接已复制");
  } catch {
    message.error("复制失败");
  }
};

const openFaceURL = () => {
  if (!faceRedirectURL.value) return;
  window.open(faceRedirectURL.value, "_blank", "noopener,noreferrer");
};

const refreshFaceStatus = async () => {
  await fetchData();
  const st = String(realname.value?.verification?.status || "").toLowerCase();
  if (st === "verified") {
    closeFaceModal();
    message.success("实名认证已完成");
    return;
  }
  if (st === "failed") {
    closeFaceModal();
    message.error(realname.value?.verification?.reason || "实名认证失败");
    return;
  }
  message.info("状态仍在审核中，请稍后再试");
};

onMounted(() => {
  fetchData();
});

onBeforeUnmount(() => {
  clearFacePolling();
});
</script>

<style scoped>
.verification-steps {
  max-width: 700px;
  margin-top: 16px;
}
.face-qr-wrap {
  text-align: center;
}
.face-qr-wrap img {
  max-width: 100%;
}
.face-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  justify-content: center;
}
@media (max-width: 600px) {
  .verification-steps {
    display: none;
  }
}
</style>
