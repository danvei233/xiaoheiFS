<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import dayjs from 'dayjs';
import {
  CheckCircleFilledIcon,
  ServerIcon,
  ChevronRightIcon,
  ServiceIcon,
  UserIcon,
  BookIcon,
  ArrowUpDown1Icon,
  TimeIcon,
} from 'tdesign-icons-vue-next';
import { getTicketDetail, addTicketMessage, closeTicket, getCmsPosts } from '@/services/user';
import type { Ticket, TicketMessage, TicketResource } from '@/services/types';
import { useAuthStore } from '@/stores/auth';
import { INPUT_LIMITS } from '@/constants/inputLimits';
import { message } from '@/ui/feedback';

const route = useRoute();
const auth = useAuthStore();
const ticket = ref<Ticket>();
const messages = ref<TicketMessage[]>([]);
const resources = ref<TicketResource[]>([]);
const loading = ref(false);
const reverse = ref(false);
const content = ref('');
const closing = ref(false);
const saving = ref(false);
const replyBox = ref<HTMLTextAreaElement>();
const labels: Record<string, string> = {
  open: '已提交',
  waiting_user: '待我回复',
  waiting_admin: '待客服回复',
  closed: '已结单',
};
const name = computed(
  () => auth.profile?.username || messages.value.find((m) => m.sender_role === 'user')?.sender_name || '您',
);
const seconds = (time?: string) => (time ? dayjs(time).format('YYYY-MM-DD HH:mm:ss') : '—');
function jumpToReply() {
  replyBox.value?.focus();
  replyBox.value?.scrollIntoView({ block: 'center' });
}
const history = computed(() => {
  const steps: { title: string; time: string; messages: TicketMessage[] }[] = [];
  function append(title: string, time: string, msg?: TicketMessage) {
    let stage = steps[steps.length - 1];
    if (!stage || stage.title !== title) {
      stage = { title, time, messages: [] };
      steps.push(stage);
    }
    if (msg) stage.messages.push(msg);
  }
  const t = ticket.value;
  if (!t) return [];
  messages.value.forEach((m, i, all) => {
    const staff = m.sender_role === 'admin';
    const ask = staff && i === all.length - 1 && t.status === 'waiting_user';
    append(i === 0 ? '已建单' : ask ? '待补充' : staff ? '处理中' : '已补充', m.created_at, m);
  });
  if (t.status === 'closed') append('已结单', t.updated_at);
  if (t.status === 'waiting_admin') append('待客服回复', t.updated_at);
  if (t.status === 'waiting_user' && steps[steps.length - 1]?.title !== '待补充')
    append('待补充', t.updated_at);
  const ordered = steps.map((s, i) => ({
    ...s,
    pending: i === steps.length - 1 && t.status !== 'closed',
    messages: reverse.value ? s.messages.slice().reverse() : s.messages,
  }));
  return reverse.value ? ordered.reverse() : ordered;
});

async function fetchTicket() {
  const id = String(route.params.id);
  loading.value = true;
  try {
    const { data } = await getTicketDetail(id);
    if (route.params.id !== id) return;
    ticket.value = data.ticket;
    messages.value = data.messages || [];
    resources.value = data.resources || [];
  } catch {
    if (route.params.id === id) ticket.value = undefined;
  } finally {
    if (route.params.id === id) loading.value = false;
  }
}
watch(
  () => route.params.id,
  () => {
    ticket.value = undefined;
    content.value = '';
    closing.value = false;
    reverse.value = false;
    fetchTicket();
  },
  { immediate: true },
);

async function send() {
  if (!content.value.trim() || saving.value || !ticket.value || ticket.value.status === 'closed') return;
  const id = String(route.params.id);
  saving.value = true;
  try {
    await addTicketMessage(id, { content: content.value.trim() });
    if (route.params.id !== id) return;
    content.value = '';
    message.success('已提交回复');
    await fetchTicket();
  } catch {
    // Keep the message editable after the HTTP interceptor reports a failed POST.
  } finally {
    saving.value = false;
  }
}
async function confirmClose() {
  if (saving.value || !ticket.value || ticket.value.status === 'closed') return;
  const id = String(route.params.id);
  saving.value = true;
  try {
    await closeTicket(id);
    if (route.params.id !== id) return;
    closing.value = false;
    message.success('工单已关闭');
    await fetchTicket();
  } catch {
    closing.value = false;
  } finally {
    saving.value = false;
  }
}

type Article = { url: string; title: string; summary: string };
const guideIndex = ref(0);
const guides = ref<Article[]>([]);
const practices = ref<Article[]>([]);
const guide = computed(() => guides.value[guideIndex.value]);
async function loadArticles(category: 'docs' | 'tutorials') {
  try {
    const { data } = await getCmsPosts({ category_key: category, lang: 'zh-CN', limit: 20, offset: 0 });
    return (data.items || [])
      .filter((a) => a.title && a.slug)
      .map((a) => ({
        url: '/' + category + '/' + encodeURIComponent(a.slug),
        title: a.title,
        summary: a.summary || '',
      }));
  } catch {
    return [];
  }
}
onMounted(async () => {
  const [docs, tutorials] = await Promise.all([loadArticles('docs'), loadArticles('tutorials')]);
  const articles = [...docs, ...tutorials];
  const pick = (urls: string[], fallback: Article[]) => {
    const matches = urls.map((url) => articles.find((a) => a.url === url)).filter(Boolean);
    return [...matches, ...fallback.filter((a) => !matches.includes(a))].slice(0, 3);
  };
  guides.value = pick(['/docs/instance', '/docs/bandwidth', '/tutorials/backup'], docs);
  if (!guides.value.length)
    guides.value = [{ url: '/docs', title: '文档中心', summary: '查看产品文档与使用指南' }];
  practices.value = pick(['/tutorials/connect', '/docs/bandwidth', '/docs/orders'], tutorials);
});
</script>

<template>
  <div v-if="!ticket" class="yc-card">
    <div v-if="loading" role="status">正在加载工单…</div>
    <div v-else role="alert">
      无法获取工单。<button class="yc-link" @click="fetchTicket">重试</button>　
      <router-link class="yc-link" to="/console/tickets">返回列表</router-link>
    </div>
  </div>
  <div v-else class="case-view">
    <section class="case-file">
      <div class="case-meta">
        <span class="case-badge" :class="ticket.status">{{ labels[ticket.status] || ticket.status }}</span>
        <span
          >提单人 <b>{{ name }}</b></span
        ><span
          >账号 ID <b>{{ ticket.user_id }}</b></span
        >
        <div class="case-tools">
          <button class="case-btn p-only" v-if="ticket.status !== 'closed'" @click="jumpToReply">回复</button>
          <button
            class="case-btn"
            v-if="ticket.status !== 'closed'"
            :disabled="saving"
            @click="closing = true"
          >
            关闭工单
          </button>
          <router-link class="case-btn" v-else to="/console/tickets?new=1">新建工单</router-link>
          <button class="case-sort" @click="reverse = !reverse">
            {{ reverse ? '倒序查看' : '正序查看' }} <ArrowUpDown1Icon />
          </button>
        </div>
      </div>
      <div class="case-title">{{ ticket.subject }}</div>
      <div class="case-flow">
        <div class="case-stage" v-for="s in history" :key="s.time + '-' + s.title">
          <div class="case-step">
            <TimeIcon v-if="s.pending" /><CheckCircleFilledIcon v-else />{{ s.title
            }}<time v-if="!s.messages.length">{{ seconds(s.time) }}</time>
          </div>
          <div v-for="m in s.messages" class="case-msg" :key="m.id">
            <span class="case-face" :class="{ agent: m.sender_role === 'admin' }"
              ><ServiceIcon v-if="m.sender_role === 'admin'" /><UserIcon v-else
            /></span>
            <div class="case-by">
              <span>{{ m.sender_role === 'admin' ? '技术支持' : m.sender_name || name }}</span
              ><time>{{ seconds(m.created_at) }}</time>
            </div>
            <div class="case-text">{{ m.content }}</div>
          </div>
          <div v-if="s.title === '已结单'" class="case-closed">工单已关闭，感谢您的反馈。</div>
        </div>
      </div>
      <div id="reply" class="case-reply" v-if="ticket.status !== 'closed'">
        <textarea
          ref="replyBox"
          rows="4"
          v-model="content"
          :maxlength="INPUT_LIMITS.TICKET_CONTENT"
          :disabled="saving"
          placeholder="补充问题细节，请勿发送密码或密钥"
        ></textarea>
        <div>
          <TButton @click="send" :loading="saving && !closing" :disabled="!content.trim() || saving"
            >回复工单</TButton
          >
          <small>{{ content.length }} / {{ INPUT_LIMITS.TICKET_CONTENT }}</small>
        </div>
      </div>
    </section>
    <div class="case-rail">
      <section v-if="resources.length">
        <h2><ServerIcon /> 关联资源</h2>
        <router-link
          v-for="r in resources"
          :key="r.resource_id"
          class="case-resource"
          :to="'/console/vps/' + r.resource_id"
          >{{ r.resource_name || 'VPS-' + r.resource_id }} <ChevronRightIcon
        /></router-link>
      </section>
      <section v-if="guide" class="case-guide">
        <h2><BookIcon /> 运维指南</h2>
        <router-link class="case-banner" :key="guide.url" :to="guide.url" :class="'guide-' + guideIndex">
          <b>{{ guide.title }}</b
          ><span>{{ guide.summary }}</span
          ><em>查看文档 <ChevronRightIcon /></em>
        </router-link>
        <div class="case-dots">
          <button
            v-for="(g, i) in guides"
            :key="g.url"
            :class="{ chosen: guideIndex === i }"
            :aria-label="g.title"
            @click="guideIndex = i"
          ></button>
        </div>
      </section>
      <section v-if="practices.length" class="case-reading">
        <h2>
          最佳实践 <router-link to="/docs">更多 <ChevronRightIcon /></router-link>
        </h2>
        <router-link v-for="(a, i) in practices" :key="a.url" :to="a.url" class="case-story"
          ><span class="case-pic" :class="'pic-' + i"></span>
          <div>
            <b>{{ a.title }}</b
            ><span>{{ a.summary }}</span>
          </div></router-link
        >
      </section>
    </div>
  </div>
  <TDialog
    v-model:visible="closing"
    header="关闭工单"
    confirm-btn="确认关闭"
    :confirm-loading="saving"
    :close-btn="!saving"
    :close-on-overlay-click="!saving"
    :cancel-btn="{ content: '取消', disabled: saving }"
    :close-on-esc-keydown="!saving"
    @confirm="confirmClose"
  >
    关闭后无法继续回复，确认问题已经解决？
  </TDialog>
</template>
<style scoped>
.case-title,
.case-resource,
.case-banner,
.case-story,
.case-meta {
  overflow-wrap: anywhere;
}
</style>
