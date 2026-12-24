<template>
  <NotFound v-if="locked" />
  <main v-else class="installer">
    <header><img :src="brand" alt="" />小黑财务<span>安装向导</span></header>
    <div class="workspace">
      <t-steps :current="step" readonly layout="horizontal" theme="default">
        <t-step-item v-for="title in steps" :key="title" :title="title" />
      </t-steps>
      <section>
        <DbStep v-if="step === 0" @next="step++" />
        <SiteStep v-else-if="step === 1" @next="step++" @back="step--" />
        <AdminStep v-else-if="step === 2" @next="finish" @back="step--" />
        <DoneStep v-else :admin-path="path" />
      </section>
    </div>
  </main>
</template>

<script setup lang="ts">
import { ref, onBeforeUnmount } from 'vue';
import { useInstallStore } from '@/stores/install';
import { useInstallWizardStore } from '@/stores/installWizard';
import brand from '@/assets/brand/default-favicon.svg';
import NotFound from '@/pages/public/NotFound.vue';
import DbStep from './DbStep.vue';
import SiteStep from './SiteStep.vue';
import AdminStep from './AdminStep.vue';
import DoneStep from './DoneStep.vue';

const wizard = useInstallWizardStore();
const locked = useInstallStore().installed;
const steps = ['数据库', '站点信息', '管理员', '完成'];
const step = ref(0);
const path = ref('');
try { sessionStorage.removeItem('install_wizard_v1'); } catch { /* storage disabled */ }
function finish() {
  path.value = wizard.adminPath;
  wizard.$reset();
  step.value = 3;
}
onBeforeUnmount(() => wizard.$reset());
</script>

<style scoped>
.installer{min-height:100vh;background:#f3f5f8;color:#16243b;--td-radius-default:0;--td-radius-medium:0;--td-brand-color:#006eff}
.installer header{height:64px;display:flex;align-items:center;gap:10px;padding:0 5vw;background:white;border-bottom:1px solid #e1e6ee;font-size:21px;font-weight:600}
.installer header img{width:36px}
.installer header span{font-weight:400;margin-left:10px;padding-left:20px;border-left:1px solid #dce1ea;font-size:16px}
.workspace{width:min(840px,94vw);margin:auto;padding:48px 0 64px}
.workspace>.t-steps{width:92%;margin:0 auto 32px}
.workspace section{background:white;border:1px solid #e7ebf1;box-shadow:0 6px 24px #233e6507;padding:36px 52px}
.workspace :deep(h1){font-size:22px;font-weight:600;line-height:32px;margin:0 0 26px}
.workspace :deep(.fields){display:grid;grid-template-columns:1fr 1fr;gap:20px}
.workspace :deep(label){display:grid;min-width:0;gap:8px;font-size:14px;text-align:left}
.workspace :deep(.wide){grid-column:1/-1}
.workspace :deep(.row){display:flex;align-items:center;gap:10px;min-width:0}
.workspace :deep(.row .t-input__wrap){flex:1;min-width:0}
.workspace :deep(.actions){margin-top:32px;padding-top:24px;border-top:1px solid #e7ebf1;display:flex;gap:12px;justify-content:flex-end}
.workspace :deep(.t-button){min-width:96px;border-radius:0}
.workspace :deep(.t-input){height:40px;border-radius:0}
.workspace :deep(.hint){font-size:13px;color:#637187;line-height:1.7;overflow-wrap:anywhere}
.workspace :deep(.error){color:#bc2e24;font-size:14px;margin:16px 0 0}
@media(max-width:640px){
  .installer header{height:54px;font-size:18px}
  .workspace{padding-top:24px}
  .workspace section{padding:22px 16px}
  .workspace>.t-steps{width:100%;margin-bottom:20px}
  .workspace :deep(.t-steps-item__title){font-size:12px;white-space:nowrap}
  .workspace :deep(.t-steps-item__inner){flex-direction:column;align-items:center}
  .workspace :deep(.fields){grid-template-columns:minmax(0,1fr);gap:16px}
  .workspace :deep(h1){font-size:19px;margin-bottom:18px}
}
</style>
