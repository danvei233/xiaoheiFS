<template>
  <div class="admin-ticket-detail-page">
    <!-- Page Header -->
    <div class="page-header">
      <div class="header-main">
        <div class="title-section">
          <router-link class="back" :to="buildAdminUrl('tickets')"
            ><ArrowRightOutlined /> 工单管理</router-link
          >
          <h1 class="ticket-title">{{ ticket?.subject || '工单详情' }}</h1>
          <div class="title-meta-row">
            <div :class="['status-badge', `status-${ticket?.status}`]">
              <span class="status-dot"></span>
              <span class="status-text">{{ getStatusText(ticket?.status) }}</span>
            </div>
            <div class="ticket-meta">
              <span class="meta-item">
                <span class="meta-label">工单编号</span>
                <span class="meta-value mono">#{{ ticket?.id }}</span>
              </span>
              <span class="meta-separator">•</span>
              <span class="meta-item">
                <span class="meta-label">用户</span>
                <span class="meta-value mono"><AdminUserIdentity :id="ticket?.user_id" /></span>
              </span>
              <span class="meta-separator">•</span>
              <span class="meta-item">
                <span class="meta-label">创建于</span>
                <span class="meta-value">{{ formatRelativeTime(ticket?.created_at) }}</span>
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content Grid -->
    <div class="content-grid" v-if="ticket || loading">
      <!-- Messages Panel -->
      <div class="messages-panel">
        <t-loading :loading="loading" size="large">
          <div class="messages-container">
            <div class="thread-head">
              <h3>处理记录</h3>
              <t-button theme="primary" variant="text" size="small" @click="reverse = !reverse">{{
                reverse ? '正序查看' : '倒序查看'
              }}</t-button>
            </div>
            <!-- Messages -->
            <div v-if="messages.length > 0" class="messages-list">
              <div
                v-for="msg in orderedMessages"
                :key="msg.id"
                :class="['message-item', msg.sender_role === 'admin' ? 'message-admin' : 'message-user']"
              >
                <div class="step">
                  <CheckCircleOutlined />{{
                    msg.id === messages[0]?.id
                      ? '已建单'
                      : msg.sender_role === 'admin'
                        ? '管理员回复'
                        : '用户补充'
                  }}
                </div>
                <div class="message-main">
                  <div class="message-avatar">
                    <t-avatar
                      size="28px"
                      :image="getUserAvatar(msg)"
                      :class="msg.sender_role === 'admin' ? 'avatar-admin' : 'avatar-user'"
                    >
                      <template #icon>
                        <UserOutlined v-if="msg.sender_role !== 'admin'" />
                        <span v-else>A</span>
                      </template>
                    </t-avatar>
                  </div>
                  <div class="message-body">
                    <div class="message-meta">
                      <div class="sender-info">
                        <span class="sender-name">
                          {{
                            msg.sender_role === 'admin'
                              ? msg.sender_name || '管理员'
                              : msg.sender_name || '用户'
                          }}
                        </span>
                        <span v-if="msg.sender_qq" class="sender-qq-badge">
                          <span class="qq-icon">QQ</span>
                          {{ msg.sender_qq }}
                        </span>
                      </div>
                      <span class="message-time">{{ formatFullDate(msg.created_at) }}</span>
                    </div>
                    <div class="message-content">
                      {{ msg.content }}
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div v-else class="empty-state">
              <div class="empty-icon">
                <MessageOutlined />
              </div>
              <h3 class="empty-title">暂无消息</h3>
              <p class="empty-description">工单还没有消息记录</p>
            </div>
          </div>

          <!-- Reply Section -->
          <div v-if="ticket && ticket.status !== 'closed'" class="reply-section">
            <div class="reply-header">
              <span class="reply-title">回复工单</span>
              <span class="reply-hint">Ctrl + Enter 发送，Enter 换行</span>
            </div>
            <div
              class="reply-input-wrapper"
              @keydown.ctrl.enter.prevent="handleReply"
              @keydown.meta.enter.prevent="handleReply"
            >
              <t-textarea
                v-model="replyContent"
                placeholder="输入您的回复内容..."
                :autosize="{ minRows: 4, maxRows: 12 }"
                :maxlength="INPUT_LIMITS.TICKET_CONTENT"
                :disabled="replying"
                show-limit-number
                class="reply-textarea"
              />
            </div>
            <div class="reply-footer">
              <div class="status-selector">
                <span class="selector-label">更新状态</span>
                <t-select v-model="newStatus" :disabled="replying" class="status-select">
                  <t-option value="open" label="待处理">
                    <div class="select-option">
                      <span class="option-dot dot-open"></span>
                      <span>待处理</span>
                    </div>
                  </t-option>
                  <t-option value="waiting_user" label="待用户回复">
                    <div class="select-option">
                      <span class="option-dot dot-waiting"></span>
                      <span>待用户回复</span>
                    </div>
                  </t-option>
                  <t-option value="closed" label="关闭工单">
                    <div class="select-option">
                      <span class="option-dot dot-closed"></span>
                      <span>关闭工单</span>
                    </div>
                  </t-option>
                </t-select>
              </div>
              <t-button
                theme="primary"
                variant="base"
                @click="handleReply"
                :loading="replying"
                :disabled="!replyContent.trim()"
                class="send-btn"
              >
                <SendOutlined />
                <span>发送回复</span>
              </t-button>
            </div>
          </div>

          <!-- Closed Notice -->
          <div v-else-if="ticket" class="closed-notice">
            <CheckCircleOutlined class="closed-icon" />
            <div class="closed-content">
              <span class="closed-title">工单已关闭</span>
              <span class="closed-description">如需重新处理，请更改工单状态</span>
            </div>
            <t-button
              theme="primary"
              variant="base"
              @click="reopenTicket"
              :loading="replying"
              class="reopen-btn"
            >
              重新打开工单
            </t-button>
          </div>
        </t-loading>
      </div>

      <!-- Sidebar -->
      <div class="sidebar">
        <!-- Ticket Info -->
        <div class="sidebar-section">
          <div class="section-header">
            <h3 class="section-title">工单信息</h3>
          </div>
          <div class="section-body">
            <div class="info-row">
              <span class="info-label">工单编号</span>
              <span class="info-value mono">{{ ticket?.id }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">用户</span>
              <span class="info-value mono"><AdminUserIdentity :id="ticket?.user_id" /></span>
            </div>
            <div class="info-row">
              <span class="info-label">当前状态</span>
              <span :class="['info-status', `status-${ticket?.status}`]">
                {{ getStatusText(ticket?.status) }}
              </span>
            </div>
            <div class="info-row">
              <span class="info-label">创建时间</span>
              <span class="info-value">{{ formatFullDate(ticket?.created_at) }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">最后更新</span>
              <span class="info-value">{{ formatFullDate(ticket?.updated_at) }}</span>
            </div>
          </div>
        </div>

        <!-- Resources -->
        <div class="sidebar-section" v-if="resources.length > 0">
          <div class="section-header">
            <h3 class="section-title">相关资源</h3>
          </div>
          <div class="section-body">
            <router-link
              v-for="item in resources"
              :key="item.resource_id"
              :to="buildAdminUrl(`vps?id=${item.resource_id}`)"
              class="resource-link"
            >
              <div class="resource-icon">
                <CloudServerOutlined />
              </div>
              <div class="resource-info">
                <span class="resource-name">{{ item.resource_name || 'VPS-' + item.resource_id }}</span>
                <span class="resource-type">{{ item.resource_type?.toUpperCase() }}</span>
              </div>
              <ArrowRightOutlined class="resource-arrow" />
            </router-link>
          </div>
        </div>
      </div>
    </div>
    <div v-else role="alert">
      工单加载失败　<t-button theme="primary" variant="text" @click="fetchData">重试</t-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import AdminUserIdentity from '@/components/AdminUserIdentity.vue';
import { adminPage } from '@/router/adminPage';
import { buildAdminUrl } from '@/services/adminPath';
import { ref, computed, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { message } from '@/ui/feedback';
import {
  ArrowRightIcon as ArrowRightOutlined,
  ChatMessageIcon as MessageOutlined,
  CheckCircleIcon as CheckCircleOutlined,
  ServerIcon as CloudServerOutlined,
  SendIcon as SendOutlined,
  UserIcon as UserOutlined,
} from 'tdesign-icons-vue-next';
import { getAdminTicketDetail, addAdminTicketMessage, updateAdminTicket } from '@/services/admin';
import type { Ticket, TicketMessage, TicketResource } from '@/services/types';
import { INPUT_LIMITS } from '@/constants/inputLimits';

const route = useRoute();
const router = useRouter();

const ticketId = adminPage(route.path).id;
const reverse = ref(false);
const loading = ref(true);
const replying = ref(false);
const ticket = ref<Ticket>();
const messages = ref<TicketMessage[]>([]);
const orderedMessages = computed(() => (reverse.value ? messages.value.slice().reverse() : messages.value));
const resources = ref<TicketResource[]>([]);
const replyContent = ref('');
const newStatus = ref('waiting_user');

const getStatusText = (status: string) => {
  switch (status) {
    case 'open':
      return '待处理';
    case 'waiting_user':
      return '待用户回复';
    case 'waiting_admin':
      return '待管理员回复';
    case 'closed':
      return '已关闭';
    default:
      return status;
  }
};

const formatFullDate = (date: string) => {
  if (!date) return '-';
  const d = new Date(date);
  const year = d.getFullYear();
  const month = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  const hours = String(d.getHours()).padStart(2, '0');
  const minutes = String(d.getMinutes()).padStart(2, '0');
  return `${year}-${month}-${day} ${hours}:${minutes}`;
};

const formatRelativeTime = (date: string) => {
  if (!date) return '-';
  const now = new Date();
  const then = new Date(date);
  const diff = now.getTime() - then.getTime();
  const seconds = Math.floor(diff / 1000);
  const minutes = Math.floor(seconds / 60);
  const hours = Math.floor(minutes / 60);
  const days = Math.floor(hours / 24);

  if (days > 7) {
    return formatFullDate(date);
  } else if (days > 0) {
    return `${days}天前`;
  } else if (hours > 0) {
    return `${hours}小时前`;
  } else if (minutes > 0) {
    return `${minutes}分钟前`;
  } else {
    return '刚刚';
  }
};

const getUserAvatar = (msg: TicketMessage) => {
  if (msg.sender_role === 'admin' || !msg.sender_qq) {
    return undefined;
  }
  return `https://q1.qlogo.cn/g?b=qq&nk=${msg.sender_qq}&s=100`;
};

const fetchData = async () => {
  loading.value = true;
  try {
    const res = await getAdminTicketDetail(ticketId);
    ticket.value = res.data.ticket;
    messages.value = res.data.messages || [];
    resources.value = res.data.resources || [];
    newStatus.value = ticket.value.status === 'closed' ? 'closed' : 'waiting_user';
  } catch (error: any) {
    ticket.value = undefined;
    if (error?.response?.status === 404) {
      message.error('工单不存在或已被删除');
      router.push(buildAdminUrl('tickets'));
    } else {
      message.error(error?.response?.data?.error || '加载工单失败');
    }
  } finally {
    loading.value = false;
  }
};

async function reopenTicket() {
  if (!ticket.value || replying.value) return;
  replying.value = true;
  try {
    await updateAdminTicket(ticketId, { status: 'open' });
    message.success('工单已重新打开');
    await fetchData();
  } catch {
    // The HTTP interceptor reports the error and leaves the reopen control available.
  } finally {
    replying.value = false;
  }
}

async function handleReply() {
  const content = replyContent.value.trim();
  if (replying.value || !ticket.value || ticket.value.status === 'closed' || !content) return;
  if (content.length > INPUT_LIMITS.TICKET_CONTENT) {
    message.error(`回复长度不能超过 ${INPUT_LIMITS.TICKET_CONTENT} 个字符`);
    return;
  }
  const status = newStatus.value;
  replying.value = true;
  try {
    await addAdminTicketMessage(ticketId, { content });
    // Posting and changing state are distinct writes. Do not resend a delivered reply if PATCH fails.
    replyContent.value = '';
    if (status !== ticket.value.status) {
      try {
        await updateAdminTicket(ticketId, { status });
      } catch {
        message.warning('回复已发送，工单状态更新失败');
        await fetchData();
        return;
      }
    }
    message.success('回复成功');
    await fetchData();
  } catch {
    // Keep the draft on a failed POST.
  } finally {
    replying.value = false;
  }
}

onMounted(fetchData);
</script>
<style scoped>
.title-section,
.ticket-meta,
.title-meta-row,
.meta-item,
.status-badge,
.thread-head,
.message-meta,
.message-main,
.sender-info,
.reply-header,
.reply-footer,
.status-selector,
.info-row,
.resource-link,
.closed-notice,
.step,
.back {
  display: flex;
  align-items: center;
  gap: 10px;
}
.title-section,
.ticket-meta,
.title-meta-row,
.message-meta,
.reply-header,
.reply-footer,
.closed-notice {
  flex-wrap: wrap;
}
.back {
  gap: 5px;
  font-size: 13px;
}
.back .t-icon {
  transform: rotate(180deg);
}
.ticket-title {
  font-size: 20px;
  font-weight: 600;
  line-height: 32px;
}
.title-meta-row {
  width: 100%;
  gap: 16px;
}
.ticket-meta,
.message-meta,
.reply-hint,
.info-row,
.resource-type,
.closed-description {
  font-size: 13px;
  color: var(--muted);
}
.meta-value,
.info-value {
  color: #243449;
}
.meta-separator {
  opacity: 0.36;
}
.status-badge,
.info-status {
  background: #edf4ff;
  color: var(--blue);
  padding: 2px 8px;
  font-size: 12px;
  border-radius: 3px;
}
.status-closed {
  color: #087958;
  background: #e4f8f0;
}
.content-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 296px;
  gap: var(--gap);
  align-items: start;
}
.messages-panel,
.sidebar-section {
  background: white;
  border: 1px solid var(--border);
  border-radius: 4px;
}
.messages-container,
.reply-section,
.sidebar-section,
.closed-notice {
  padding: 20px 24px;
}
.thread-head,
.message-meta,
.reply-header,
.reply-footer,
.info-row {
  justify-content: space-between;
}
.thread-head h3,
.reply-title,
.section-title {
  font-size: 16px;
  font-weight: 600;
}
.thread-head,
.section-header {
  padding-bottom: 14px;
  border-bottom: 1px solid var(--border);
  margin-bottom: 16px;
}
.message-item {
  position: relative;
  padding: 0 0 23px 25px;
}
.message-item:not(:last-child):before {
  position: absolute;
  content: '';
  top: 15px;
  bottom: -9px;
  left: 8px;
  width: 1px;
  background: #dce5f5;
}
.step {
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 12px;
}
.step .t-icon {
  position: absolute;
  left: 0;
  color: var(--blue);
  background: #fff;
  font-size: 18px;
}
.message-main {
  align-items: flex-start;
}
.message-body {
  flex: 1;
  min-width: 0;
}
.message-meta {
  margin: 3px 0 6px;
}
.sender-name {
  color: #43546d;
  font-weight: 500;
}
.message-time {
  font-size: 12px;
}
.message-content {
  white-space: pre-wrap;
  line-height: 1.75;
  color: #233147;
  overflow-wrap: anywhere;
}
.message-item:last-child {
  padding-bottom: 2px;
}
.avatar-admin {
  background: var(--blue);
  color: white;
}
.avatar-user {
  background: #eaf1ff;
  color: var(--blue);
}
.reply-section,
.closed-notice {
  border-top: 1px solid var(--border);
}
.reply-input-wrapper {
  margin: 13px 0;
}
.status-select {
  width: 142px;
}
.selector-label {
  font-size: 13px;
}
.send-btn .t-icon {
  margin-right: 7px;
}
.info-row {
  margin-top: 15px;
}
.sidebar-section + .sidebar-section {
  margin-top: var(--gap);
}
.resource-link {
  padding: 11px 10px;
  background: #f5f8fd;
}
.resource-icon {
  font-size: 20px;
}
.resource-name {
  display: block;
  font-weight: 500;
}
.resource-arrow {
  margin-left: auto;
}
.empty-state {
  padding: 20px;
  text-align: center;
}
.closed-description {
  display: block;
}
.closed-icon {
  color: #07a17e;
  font-size: 23px;
}
.reopen-btn {
  margin-left: auto;
}
@media (max-width: 1050px) {
  .content-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .sidebar {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
  }
  .sidebar-section + .sidebar-section {
    margin: 0;
  }
}
@media (max-width: 767px) {
  .back {
    width: 100%;
  }
  .sidebar {
    grid-template-columns: 1fr;
  }
  .ticket-title {
    font-size: 18px;
  }
  .messages-container,
  .reply-section,
  .sidebar-section,
  .closed-notice {
    padding: 14px;
  }
  .message-item {
    padding-left: 23px;
  }
  .message-main {
    gap: 7px;
  }
  .message-meta {
    gap: 4px;
  }
  .reply-hint,
  .ticket-meta .meta-item:last-child,
  .meta-separator {
    display: none;
  }
  .status-select {
    width: 116px;
  }
  .ticket-meta,
  .message-meta {
    font-size: 12px;
  }
  .status-selector {
    gap: 4px;
  }
  .reply-footer {
    gap: 4px;
  }
  .selector-label {
    font-size: 12px;
  }
  .send-btn {
    padding: 0 8px;
  }
}
.ticket-title,
.resource-info,
.sender-info {
  overflow-wrap: anywhere;
  min-width: 0;
}
.messages-panel,
.sidebar-section {
  min-width: 0;
}
.sender-info {
  flex-wrap: wrap;
}
</style>
