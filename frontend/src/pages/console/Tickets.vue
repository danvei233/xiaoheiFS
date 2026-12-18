<template>
  <div class="tickets-page">
    <nav aria-label="工单状态" class="ticket-stats">
      <button
        type="button"
        v-for="item in tabOptions"
        :key="item.value"
        :aria-pressed="activeTab === item.value"
        @click="handleTabChange(item.value)"
      >
        <strong>{{ counts[item.value] ?? '—' }}</strong>
        {{ item.label }}
      </button>
    </nav>
    <section class="ticket-panel">
      <div class="ticket-toolbar">
        <TButton theme="primary" @click="showCreateModal"
          ><template #icon><PlusIcon /></template>提交工单</TButton
        >
        <TButton variant="outline" theme="default" :loading="loading" @click="refreshList"
          ><template #icon><RefreshIcon /></template>刷新</TButton
        >
      </div>
      <TTable v-if="!mobile" row-key="id" :columns="columns" :data="tickets" :loading="loading" hover>
        <template #id="{ row }">#{{ row.id }}</template>
        <template #subject="{ row }"
          ><router-link :to="'/console/tickets/' + row.id">{{ row.subject }}</router-link></template
        >
        <template #status="{ row }"
          ><span class="ticket-status" :data-status="row.status">{{ statusText(row.status) }}</span></template
        >
        <template #resources="{ row }">{{ row.resource_count || '—' }}</template>
        <template #created_at="{ row }">{{ formatDate(row.created_at) }}</template>
        <template #updated_at="{ row }">{{ formatDate(row.last_reply_at || row.updated_at) }}</template>
        <template #action="{ row }"
          ><router-link :to="'/console/tickets/' + row.id">查看详情</router-link></template
        >
      </TTable>
      <div v-else>
        <t-skeleton v-if="loading" animation="gradient" />
        <t-empty v-else-if="!tickets.length" description="暂无工单" />
        <router-link
          v-else
          class="ticket-item"
          v-for="row in tickets"
          :key="row.id"
          :to="'/console/tickets/' + row.id"
        >
          <div>
            #{{ row.id }} <span class="ticket-status" :data-status="row.status">{{ statusText(row.status) }}</span>
          </div>
          <b>{{ row.subject }}</b>
          <small>最近更新　{{ formatDate(row.last_reply_at || row.updated_at) }}</small>
        </router-link>
      </div>
      <div class="ticket-footer">
        <span>共 {{ pagination.total }} 条记录</span>
        <t-pagination
          v-if="pagination.total > pagination.pageSize || pagination.pageSize > 10"
          :current="pagination.current"
          :total="pagination.total"
          :page-size="pagination.pageSize"
          :theme="mobile ? 'simple' : 'default'" :total-content="false"
          :show-page-size="!mobile"
          @change="handleTableChange"
        />
      </div>
    </section>

    <!-- Create Modal -->
    <t-dialog
      v-model:visible="createModalVisible"
      header="新建工单"
      :confirm-loading="creating"
      @confirm="handleCreate"
      @close="resetForm"
      width="540px"
    >
      <t-form reset-type="initial" ref="formRef" :data="form" label-align="top">
        <t-form-item label="标题" name="subject" :rules="[{ required: true, message: '请输入工单标题' }]">
          <t-input
            v-model="form.subject"
            placeholder="简要描述您的问题"
            size="large"
            :maxlength="INPUT_LIMITS.TICKET_SUBJECT"
            show-limit-number
          />
        </t-form-item>

        <t-form-item label="描述" name="content" :rules="[{ required: true, message: '请输入问题描述' }]">
          <t-textarea
            v-model="form.content"
            placeholder="详细描述您的问题"
            :autosize="{minRows:5,maxRows:Math.max(12,5)}"
            :maxlength="INPUT_LIMITS.TICKET_CONTENT"
            show-limit-number
          />
        </t-form-item>

        <t-form-item label="关联资源" name="resources">
          <t-select
            v-model="form.resources"
            multiple
            placeholder="选择相关 VPS 实例"
            :filter="filterOption"
            filterable
            clearable
            size="large"
          >
            <t-option v-for="{label, region, cpu, memory, disk, bandwidth, value} in vpsOptions" :key="value" :value="value" :label="label" style="height:auto;line-height:22px">
              <div class="vps-option">
                <div class="vps-option-header">
                  <span class="vps-option-name">{{ label }}</span>
                  <StatusLabel size="small">{{ region }}</StatusLabel>
                </div>
                <div class="vps-option-specs">
                  <span>{{ cpu }}核</span>
                  <span>{{ memory }}GB</span>
                  <span>{{ disk }}GB</span>
                  <span>{{ bandwidth }}Mbps</span>
                </div>
              </div>
            </t-option>
          </t-select>
        </t-form-item>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue';
import { useRouter } from 'vue-router';
import { message, useBreakpoints } from "@/ui/feedback";
import { Button as TButton, Table as TTable } from 'tdesign-vue-next';
import { PlusIcon, RefreshIcon } from 'tdesign-icons-vue-next';
import { listTickets, createTicket, listVps } from '@/services/user';
import { INPUT_LIMITS } from '@/constants/inputLimits';

const router = useRouter();
const formRef = ref();

const loading = ref(false);
const creating = ref(false);
const createModalVisible = ref(false);
const activeTab = ref('all');

const tickets = ref<any[]>([]);
const vpsList = ref<any[]>([]);

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
});

const form = ref({
  subject: '',
  content: '',
  resources: [] as number[],
});

const screens = useBreakpoints();
const mobile = computed(() => !screens.value?.md);
const columns = [
  { colKey: 'id', title: '工单号', width: 95 },
  { colKey: 'subject', title: '问题描述', minWidth: 175, ellipsis: true },
  { colKey: 'status', title: '状态', width: 120 },
  { colKey: 'resources', title: '关联资源数', width: 108 },
  { colKey: 'created_at', title: '提交时间', width: 162 },
  { colKey: 'updated_at', title: '最近更新', width: 162 },
  { colKey: 'actions', title: '操作', width: 94 },
];
const tabOptions = [
  { label: '全部工单', value: 'all' },
  { label: '已提交', value: 'open' },
  { label: '待我回复', value: 'waiting_user' },
  { label: '待客服回复', value: 'waiting_admin' },
  { label: '已关闭', value: 'closed' },
];
const counts = reactive<Record<string, number>>({});
const statusText = (status: string) => tabOptions.find((item) => item.value === status)?.label || status;

const vpsOptions = computed(() =>
  vpsList.value.map((v) => ({
    label: v.name,
    value: v.id,
    region: v.region || '-',
    cpu: v.cpu || 0,
    memory: v.memory_gb || 0,
    disk: v.disk_gb || 0,
    bandwidth: v.bandwidth_mbps || 0,
  })),
);

const filterOption = (input: string, option: any) => {
  const searchText = input.toLowerCase();
  option = vpsOptions.value.find(item=>item.value===option.value) || option;
  return option.label?.toLowerCase().includes(searchText) || option.region?.toLowerCase().includes(searchText);
};

const formatDate = (date: string) => {
  if (!date) return '-';
  return new Date(date).toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  });
};

let requestId = 0;
const fetchTickets = async () => {
  const id = ++requestId;
  const status = activeTab.value;
  loading.value = true;
  try {
    const res = await listTickets({
      limit: pagination.pageSize,
      offset: (pagination.current - 1) * pagination.pageSize,
      status: status === 'all' ? undefined : status,
    });
    if (id !== requestId) return;
    tickets.value = res.data?.items || [];
    pagination.total = res.data?.total || 0;
    counts[status] = pagination.total;
  } catch {
    if (id === requestId) {
      tickets.value = [];
      pagination.total = 0;
      message.error('获取工单失败，请刷新重试');
    }
  } finally {
    if (id === requestId) loading.value = false;
  }
};
// The API returns a per-filter total. Do not infer this from one page of tickets.
let refreshId = 0;
const refreshList = () => {
  const id = ++refreshId;
  const active = activeTab.value;
  fetchTickets();
  for (const { value } of tabOptions) {
    if (value === active) continue;
    delete counts[value];
    listTickets({ status: value === 'all' ? undefined : value, limit: 1, offset: 0 })
      .then(({ data }) => {
        if (id === refreshId && activeTab.value !== value) counts[value] = data.total;
      })
      .catch(() => {
        /* unknown counts stay blank; the list remains usable */
      });
  }
};
const fetchVps = async () => {
  try {
    const res = await listVps();
    vpsList.value = res.data?.items || [];
  } catch (error) {
    console.error('Failed to fetch VPS list:', error);
  }
};

const handleTabChange = (value: string) => {
  activeTab.value = value;
  pagination.current = 1;
  fetchTickets();
};

const handleTableChange = (pag: any) => {
  pagination.current = pag.current;
  pagination.pageSize = pag.pageSize;
  fetchTickets();
};

const showCreateModal = () => {
  fetchVps();
  createModalVisible.value = true;
};

const resetForm = () => {
  form.value = { subject: '', content: '', resources: [] };
  formRef.value?.reset();
};

const handleCreate = async () => {
  try {
    if (await formRef.value?.validate() !== true) return;
  } catch {
    return;
  }

  creating.value = true;
  try {
    if (String(form.value.subject || '').length > INPUT_LIMITS.TICKET_SUBJECT) {
      message.error(`工单标题长度不能超过 ${INPUT_LIMITS.TICKET_SUBJECT} 个字符`);
      return;
    }
    if (String(form.value.content || '').length > INPUT_LIMITS.TICKET_CONTENT) {
      message.error(`工单内容长度不能超过 ${INPUT_LIMITS.TICKET_CONTENT} 个字符`);
      return;
    }
    const payload: any = {
      subject: form.value.subject,
      content: form.value.content,
    };
    if (form.value.resources.length > 0) {
      const nameMap = new Map(vpsList.value.map((item: any) => [item.id, item.name]));
      payload.resources = form.value.resources.map((id) => ({
        resource_type: 'vps',
        resource_id: id,
        resource_name: nameMap.get(id) || `VPS-${id}`,
      }));
    }
    const res = await createTicket(payload);
    message.success('工单创建成功');
    createModalVisible.value = false;
    resetForm();
    router.push(`/console/tickets/${res.data.ticket.id}`);
  } catch (error: any) {
    message.error(error.response?.data?.error || '创建失败');
  } finally {
    creating.value = false;
  }
};

onMounted(refreshList);
</script>

<style scoped>
.ticket-stats,
.ticket-panel {
  background: var(--xh-surface);
  border-radius: 3px;
}
.ticket-stats {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  margin-bottom: 16px;
}
.ticket-stats button {
  font: inherit;
  border: 0;
  border-bottom: 3px solid transparent;
  padding: 19px 0;
  background: transparent;
  color: var(--xh-text);
  cursor: pointer;
  position: relative;
}
.ticket-stats button + button:before {
  content: '';
  position: absolute;
  top: 24%;
  height: 52%;
  left: 0;
  border-left: 1px solid var(--xh-line);
}
.ticket-stats button:hover,
.ticket-stats button[aria-pressed='true'] {
  color: #1268ee;
  background: linear-gradient(transparent, #1268ee09);
}
.ticket-stats button[aria-pressed='true'] {
  border-color: #1268ee;
}
.ticket-stats button[aria-pressed='true']:after {
  content: '';
  position: absolute;
  bottom: 0;
  left: calc(50% - 5px);
  border: 5px solid transparent;
  border-bottom-color: #1268ee;
}
.ticket-stats strong {
  display: block;
  font:
    bold 28px/1.5 Arial,
    sans-serif;
}
.ticket-panel {
  padding: 22px;
  --td-bg-color-container: var(--xh-surface);
  --td-text-color-primary: var(--xh-text);
  --td-bg-color-secondarycontainer: var(--xh-bg);
  --td-border-level-1-color: var(--xh-line);
}
.ticket-panel :deep(.t-table th) {
  background: var(--xh-bg);
  color: var(--xh-text);
}
.ticket-panel :deep(.t-table td) {
  height: 48px;
}
.ticket-panel a {
  color: #005ddd;
}
.ticket-toolbar,
.ticket-footer,
.ticket-item div {
  display: flex;
  align-items: center;
  gap: 12px;
  justify-content: space-between;
}
.ticket-toolbar {
  margin-bottom: 18px;
}
.ticket-footer {
  margin-top: 14px;
  font-size: 13px;
  opacity: 0.8;
  flex-wrap: wrap;
}
.ticket-status {
  color: #1268ee;
}
.ticket-status:before {
  content: '';
  display: inline-block;
  width: 7px;
  height: 7px;
  background: currentColor;
  border-radius: 50%;
  margin-right: 6px;
  vertical-align: 2px;
}
.ticket-status[data-status='waiting_user'] {
  color: #d56b00;
}
.ticket-status[data-status='closed'] {
  color: #8591a5;
}
.ticket-panel .ticket-item {
  display: block;
  padding: 14px 0;
  border-bottom: 1px solid var(--xh-line);
  color: var(--xh-text);
  font-size: 13px;
}
.ticket-item b {
  display: block;
  font-size: 15px;
  margin: 7px 0;
  overflow-wrap: anywhere;
}
.ticket-item small {
  font-size: 12px;
  opacity: 0.72;
}
@media (max-width: 650px) {
  .ticket-stats button {
    font-size: 12px;
    padding: 12px 0;
  }
  .ticket-stats strong {
    font-size: 21px;
  }
  .ticket-panel {
    padding: 14px;
  }
  .ticket-toolbar {
    margin-bottom: 4px;
  }
  .ticket-stats {
    margin-bottom: 10px;
    overflow-x: auto;
    grid-template-columns: repeat(5, minmax(64px, 1fr));
  }
}
.vps-option {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 4px 0;
}

.vps-option-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.vps-option-name {
  font-weight: 500;
  color: var(--text-primary);
  font-size: 14px;
}

.vps-option-specs {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: var(--text-secondary);
}

/* Modal Form */
:deep(.t-form__item) {
  margin-bottom: 20px;
}

:deep(.t-form__label > label) {
  font-weight: 500;
}

/* Responsive */
</style>
