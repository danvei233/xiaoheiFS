<script setup>
import serverImage from '@/assets/services/vps.webp';
import taskImage from '@/assets/services/orders.webp';
import walletImage from '@/assets/services/billing.webp';
import ticketImage from '@/assets/services/tickets.webp';
import keyImage from '@/assets/services/api-keys.webp';
import cartImage from '@/assets/services/cart.webp';
import { computed, ref, onMounted } from 'vue';
import {
  ChevronRightIcon,
  BrowseIcon,
  BrowseOffIcon,
  NotificationIcon,
  CloseIcon,
  AddIcon,
  SecuredIcon,
} from 'tdesign-icons-vue-next';
import { inject } from 'vue';
import { money, labels, region, date, planOf } from '@/web/desk/useOverview';
const { db, activeTickets, expiring, pending, expense, read, refresh } = inject('overview');
onMounted(() => {
  if (db.balance != null) refresh();
});
import TButton from 'tdesign-vue-next/es/button/index.mjs';
const hide = ref(false),
  notice = ref(true);
const run = computed(() => db.vps.filter((v) => v.status === 'running').length);
const shortcuts = [
  ['vps', '云服务器', serverImage],
  ['orders', '订单管理', taskImage],
  ['billing', '费用中心', walletImage],
  ['tickets', '我的工单', ticketImage],
  ['api-keys', 'API 密钥', keyImage],
  ['cart', '购物车', cartImage],
];
</script>
<template>
  <div class="yc-welcome">
    <div class="yc-row">
      <h1>欢迎回来，{{ db.name }}</h1>
    </div>
    <div class="yc-row yc-dim">
      账号 ID　{{ db.id ?? '—' }}
      <router-link to="/console/realname" :class="db.verified ? 'yc-green' : 'yc-link'"
        ><SecuredIcon /> {{ db.verified ? '个人已认证' : '未认证' }}</router-link
      >
    </div>
  </div>
  <div class="yc-stack">
    <div class="yc-notice" v-if="notice && db.notices.length">
      <NotificationIcon /><router-link :to="db.notices[0].url" @click="read(db.notices[0])"
        >{{ db.notices[0].title }} <span class="yc-link">查看详情 <ChevronRightIcon /></span></router-link
      ><button aria-label="关闭通知" @click="notice = false"><CloseIcon /></button>
    </div>
    <div class="yc-overview">
      <section class="yc-card">
        <div class="yc-title">
          <h2>账户概览</h2>
          <router-link to="/console/billing">费用中心 <ChevronRightIcon /></router-link>
        </div>
        <div class="yc-funds">
          <div>
            <div>
              可用余额（元）<button aria-label="切换余额显示" @click="hide = !hide">
                <component :is="hide ? BrowseOffIcon : BrowseIcon" />
              </button>
            </div>
            <div class="yc-row">
              <strong>{{ hide ? '****' : money(db.balance) }}</strong
              ><TButton @click="$router.push('/console/billing?tab=recharge')">充值</TButton>
            </div>
          </div>
          <div>
            <div>近 30 天消费（元）</div>
            <strong>{{ hide ? '****' : money(expense) }}</strong>
          </div>
        </div>
        <div class="yc-tasks">
          <router-link
            v-for="[t, n, p] in [
              ['待支付订单', pending, 'orders?status=pending_payment'],
              ['即将到期', expiring.length, 'vps?status=expiring'],
              ['未结工单', activeTickets.length, 'tickets?status=active'],
            ]"
            :key="p"
            :to="'/console/' + p"
            >{{ t }} <b>{{ n }}</b
            ><ChevronRightIcon
          /></router-link>
        </div>
      </section>
      <section class="yc-card">
        <div class="yc-title">
          <h2>常用服务</h2>
          <router-link to="/products">全部产品 <ChevronRightIcon /></router-link>
        </div>
        <div class="yc-short">
          <router-link v-for="[path, label, image] in shortcuts" :key="path" :to="'/console/' + path">
            <img :src="image" alt="" width="44" height="44" />
            {{ label }}
          </router-link>
        </div>
      </section>
    </div>
    <div class="yc-split">
      <section class="yc-card">
        <div class="yc-title">
          <h2>
            云服务器 <span class="yc-dim"> {{ db.vps.length }} 台</span>
          </h2>
          <TButton @click="$router.push('/console/buy')"><AddIcon /> 新建实例</TButton>
        </div>
        <div class="yc-row yc-legend">
          <span class="yc-status running">运行中　{{ run }}</span
          ><span class="yc-status stopped"
            >已关机　{{ db.vps.filter((v) => v.status === 'stopped').length }}</span
          ><span class="yc-status waiting_user">即将到期　{{ expiring.length }}</span>
        </div>
        <div class="yc-meter"><div :style="{ width: (run / (db.vps.length || 1)) * 100 + '%' }"></div></div>
        <div class="yc-overflow">
          <table class="yc-overview-table">
            <thead>
              <tr>
                <th>实例名称 / IP</th>
                <th>地域</th>
                <th>配置</th>
                <th>状态</th>
                <th>到期时间</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="v in db.vps.slice(0, 5)" :key="v.id" @click="$router.push('/console/vps/' + v.id)">
                <td>
                  <router-link class="yc-link" :to="'/console/vps/' + v.id">{{ v.name }}</router-link
                  ><small>{{ v.ip }}</small>
                </td>
                <td>{{ region(v) }}</td>
                <td>{{ planOf(v).cpu }} 核 {{ planOf(v).ram }} GB</td>
                <td>
                  <span class="yc-status" :class="v.status">{{ labels[v.status] || v.status }}</span>
                </td>
                <td :class="{ 'yc-orange': expiring.includes(v) }">{{ date(v.expires, true) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <router-link class="yc-more" to="/console/vps">管理全部实例 <ChevronRightIcon /></router-link>
      </section>
      <div class="yc-stack">
        <section class="yc-card">
          <div class="yc-title">
            <h2>近期工单</h2>
            <router-link to="/console/tickets">全部 <ChevronRightIcon /></router-link>
          </div>
          <router-link
            class="yc-record"
            v-for="t in [...db.tickets]
              .sort((a, b) => Date.parse(b.updated_at) - Date.parse(a.updated_at))
              .slice(0, 3)"
            :key="t.id"
            :to="'/console/tickets/' + t.id"
            ><span>{{ t.subject }}</span
            ><span class="yc-status" :class="t.status">{{ labels[t.status] || t.status }}</span></router-link
          >
        </section>
        <section class="yc-card">
          <div class="yc-title"><h2>帮助与支持</h2></div>
          <router-link
            class="yc-support"
            v-for="[i, t, url] in [
              [2, '云服务器入门', '/docs/start'],
              [1, '远程连接教程', '/tutorials/connect'],
              [3, '提交新工单', '/console/tickets?new=1'],
            ]"
            :key="url"
            :to="url"
            ><i class="sprite" :style="{ '--col': i }" />{{ t }}<ChevronRightIcon
          /></router-link>
        </section>
      </div>
    </div>
  </div>
</template>
