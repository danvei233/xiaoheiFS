<script setup>
import { ref, computed } from 'vue';
import { useRoute } from 'vue-router';
import TButton from 'tdesign-vue-next/es/button/index.mjs';
import { CheckCircleFilledIcon } from 'tdesign-icons-vue-next';
import { useSiteStore } from '@/stores/site';
const site = useSiteStore();
import { plans, topics } from './catalog';
defineProps(['blocks', 'articles', 'loading', 'failed']);
const emit = defineEmits(['go']);
const route = useRoute();
const init = topics.find((t) => t.id === route.params.item);
const selected = ref(init || topics[0]);
const group = ref(0);
const choices = computed(() =>
  group.value === 0 ? topics : topics.filter((t) => [0, 1, 3].includes(t.index) === (group.value === 1)),
);
function filter(i) {
  group.value = i;
  selected.value = choices.value[0];
}
function jump() {
  document.getElementById('all').scrollIntoView({ behavior: 'smooth' });
}
</script>
<template>
  <main class="sub">
    <section class="subhero globe">
      <div class="wrap">
        <h1>{{ site.siteName.replace(/互联$/, '') }}解决方案</h1>
        <p>从个人建站到企业应用，了解不同业务场景的配置需求和部署步骤。</p>
        <div class="actions">
          <TButton @click="jump">查看全部方案</TButton
          ><TButton variant="outline" theme="default" @click="emit('go', '/console/tickets')"
            >方案咨询</TButton
          >
        </div>
      </div>
    </section>
    <section class="wrap section-pad" v-if="!init">
      <h2>热门场景解决方案</h2>
      <div class="mosaic">
        <RouterLink v-for="s in topics" :key="s.id" :to="'/solutions/' + s.id"
          ><i :style="{ '--x': s.index % 2, '--y': Math.floor(s.index / 2) }" /><strong>{{ s.name }}</strong
          ><span>{{ s.summary }}</span></RouterLink
        >
      </div>
    </section>
    <section class="tinted section-pad" id="all">
      <div class="wrap">
        <h2>{{ init ? '场景部署指南' : '全部解决方案' }}</h2>
        <div class="choice">
          <button
            v-for="(label, i) in ['全部场景', '行业方案', '通用方案']"
            :key="i"
            :class="{ on: i === group }"
            @click="filter(i)"
          >
            {{ label }}
          </button>
        </div>
        <div class="split guide">
          <aside>
            <button v-for="s in choices" :key="s.id" :class="{ on: selected === s }" @click="selected = s">
              {{ s.name }}
            </button>
          </aside>
          <div class="guide-content" :key="selected.id">
            <h3>{{ selected.name }}</h3>
            <p>{{ selected.desc }}</p>
            <h4>部署建议</h4>
            <div class="step" v-for="step in selected.steps" :key="step">
              <CheckCircleFilledIcon />{{ step }}
            </div>
            <div class="pick-plan">
              <div v-if="plans[selected.plan]">
                <b>推荐配置 · {{ plans[selected.plan].name }}</b
                ><small
                  >{{ plans[selected.plan].cpu }} 核 CPU　{{ plans[selected.plan].ram }} GB 内存　{{
                    plans[selected.plan].band
                  }}
                  Mbps 带宽</small
                >
              </div>
              <b v-else>推荐产品 · GPU 实例</b
              ><TButton @click="emit('go', '/products/' + (plans[selected.plan]?.id || 'gpu'))"
                >查看产品</TButton
              >
            </div>
          </div>
        </div>
      </div>
    </section>
    <section class="band">
      <div class="wrap">
        <h3>方案与架构咨询</h3>
        <TButton @click="emit('go', '/console/tickets')">联系我们</TButton>
      </div>
    </section>
  </main>
</template>
