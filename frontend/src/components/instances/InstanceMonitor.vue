<script setup>
import InfoHint from '@/components/InfoHint.vue';
import { computed, ref, watch } from 'vue';
import { ChevronRightIcon, RefreshIcon } from 'tdesign-icons-vue-next';

const props = defineProps(['v', 'compact', 'samples', 'live', 'failure', 'busy']);
defineEmits(['monitor', 'update:live', 'tick']);
const data = [
  ['CPU 使用率', '%', [0], ['CPU'], '#1265ed'],
  ['内存使用率', '%', [1], ['内存'], '#ef9418'],
  ['网络吞吐', 'Mbps', [2, 3], ['入站', '出站'], '#00a68a'],
  ['磁盘使用率', '%', [4], ['系统盘'], '#775ce0'],
];
const range = ref(300),
  cursor = ref(null);
const timeline = computed(() => {
  const end = props.samples.at(-1)?.at;
  const points = props.samples.filter((p) => end - p.at <= range.value * 1000);
  if (points.length <= 61) return points;
  return Array.from({ length: 61 }, (_, i) => points[Math.round(((points.length - 1) * i) / 60)]);
});
const last = computed(() => timeline.value.length - 1);
const selected = computed(() => Math.min(cursor.value ?? last.value, last.value));
const x = (i) => (last.value > 0 ? (600 * i) / last.value : 300);
const charts = computed(() =>
  data.map(([name, unit, indices, labels, color], j) => {
    const maxBand = Number(props.v.bandwidth_mbps);
    const ceiling =
      j === 2
        ? Math.max(maxBand || 1, ...timeline.value.map((p) => Math.ceil(Math.max(p.values[2], p.values[3]))))
        : 100;
    const series = indices.map((idx, i) => {
      const values = timeline.value.map((p) => p.values[idx]);
      return {
        color: i ? '#0064ea' : color,
        label: labels[i],
        values,
        points: values.map((v, n) => v == null ? '' :
          (values[n - 1] == null ? 'M' : 'L') + x(n) + ',' + (144 - (144 * v) / ceiling)).join(' '),
      };
    });
    const current = series[0].values.at(-1);
    const pct = j === 2 ? (maxBand > 0 && current != null ? (100 * current) / maxBand : null) : current;
    return { name, unit, ceiling, color, series, pct };
  }),
);
const ticks = computed(() => [
  ...new Set([0, Math.round(last.value / 3), Math.round((last.value * 2) / 3), last.value]),
]);
watch(range, () => (cursor.value = null));
function hover(e) {
  const box = e.currentTarget.getBoundingClientRect();
  cursor.value = Math.max(
    0,
    Math.min(last.value, Math.round(((e.clientX - box.left) * last.value) / box.width)),
  );
}
</script>
<template>
  <section class="yc-card" v-if="compact">
    <div class="yc-title">
      <h2>资源监控<InfoHint v-if="failure" warning label="监控异常说明" :text="failure" /></h2>
      <button class="yc-link" @click="$emit('monitor')">查看监控 <ChevronRightIcon /></button>
    </div>
    <div class="gauges">
      <div v-for="(c, i) in charts.slice(0, 3)" :key="c.name" :style="{ '--tone': c.color }">
        <div class="gauge">
          <svg viewBox="0 0 110 110">
            <circle cx="55" cy="55" r="49" fill="none" stroke="currentColor" opacity=".12" stroke-width="9" />
            <circle
              cx="55"
              cy="55"
              r="49"
              fill="none"
              stroke="currentColor"
              stroke-linecap="round"
              stroke-width="9"
              transform="rotate(-90 55 55)"
              pathLength="100"
              :stroke-dasharray="Math.min(c.pct || 0, 100) + ' 100'"
              :opacity="c.pct ? 1 : 0"
            />
          </svg>
          <strong>{{ c.pct == null ? '–' : Math.round(c.pct) }}<span v-if="c.pct != null">%</span></strong>
        </div>
        <div>{{ i === 2 ? '入站带宽使用率' : c.name }}</div>
        <div class="bars" v-if="c.pct != null">
          <i
            v-for="(value, j) in c.series[0].values.slice(-24)"
            :key="j"
            :style="{ height: Math.max(6, (value / c.ceiling) * 155) + '%' }"
          ></i>
        </div>
        <small>{{ [v.cpu + ' 核', v.memory_gb + ' GB', (v.bandwidth_mbps ?? '-') + ' Mbps'][i] }}</small>
      </div>
    </div>
  </section>
  <template v-else>
    <section class="yc-card toolbar">
      <h2>实时监控<InfoHint v-if="failure" warning label="监控异常说明" :text="failure" /></h2>
      <select v-model="range" aria-label="时间范围">
        <option
          v-for="[n, t] in [
            [300, '近 5 分钟'],
            [3600, '近 1 小时'],
            [86400, '近 24 小时'],
          ]"
          :key="n"
          :value="n"
        >
          {{ t }}
        </option>
      </select>
      <span v-if="timeline.length">最近采样 · {{ timeline[last].time }}</span>
      <label
        ><input type="checkbox" :checked="live" @change="$emit('update:live', $event.target.checked)" /> 每 5
        秒刷新</label
      >
      <button class="yc-link" aria-label="刷新监控" :disabled="busy" @click="$emit('tick')">
        <RefreshIcon />
      </button>
    </section>
    <div v-if="!timeline.length" class="yc-card yc-empty">暂无监控数据</div>
    <div v-else class="charts">
      <section class="yc-card" v-for="c in charts" :key="c.name">
        <div class="yc-title">
          <h2>{{ c.name }}</h2>
          <small>{{ c.unit }}</small>
        </div>
        <div class="legend">
          <span v-for="s in c.series" :key="s.label" :style="{ color: s.color }"
            >{{ s.label }} <b>{{ s.values[selected] ?? '未上报' }}</b></span
          ><small>{{ timeline[selected].time }}</small>
        </div>
        <div class="yc-empty" v-if="c.series.every(s => s.values.every(v => v == null))">上游未上报这项指标</div>
        <div v-else class="plot" @pointermove="hover" @pointerdown="hover" @pointerleave="cursor = null">
          <div v-for="n in 5" :key="n" class="gridline" :style="{ top: 25 * (n - 1) + '%' }">
            <small>{{ ((5 - n) * c.ceiling) / 4 }}</small>
          </div>
          <svg viewBox="0 0 600 144" preserveAspectRatio="none">
            <g v-for="s in c.series" :key="s.label">
              <circle
                v-if="last === 0 && s.values[0] != null"
                cx="300"
                :cy="144 - (144 * s.values[0]) / c.ceiling"
                :fill="s.color"
                r="4"
              />
              <path v-else-if="s.values.every(v => v != null)" :d="s.points + ' L600,144 L0,144 Z'" :fill="s.color" opacity=".06" />
              <path
                :d="s.points"
                :stroke="s.color"
                stroke-width="2"
                vector-effect="non-scaling-stroke"
                fill="none"
              />
            </g>
            <path
              v-if="cursor !== null"
              :d="'M' + x(selected) + ' 0v144'"
              stroke="#7a8aa0"
              stroke-dasharray="4 4"
            />
          </svg>
        </div>
        <div class="ticks">
          <small v-for="i in ticks" :key="i">{{ timeline[i].time }}</small>
        </div>
      </section>
    </div>
  </template>
</template>
<style scoped>
.gauges,
.charts {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  text-align: center;
}
.gauges {
  padding: 9px 0 0;
  font-size: 13px;
}
.gauge {
  position: relative;
  width: min(84%, 106px);
  margin: 0 auto 13px;
  color: var(--tone);
}
.gauge svg,
.plot svg {
  display: block;
  width: 100%;
  height: 100%;
}
.gauge svg {
  height: auto;
}
circle {
  transition: stroke-dasharray 0.5s;
}
.gauge strong {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #152039;
  font-size: clamp(18px, 1.6vw, 25px);
  font-weight: 600;
}
.gauge span {
  font-size: 0.64em;
  margin: 5px 0 0 2px;
}
.bars {
  height: 23px;
  display: flex;
  gap: 2px;
  align-items: end;
  width: min(82%, 100px);
  margin: 10px auto 5px;
  overflow: hidden;
}
.bars i {
  background: var(--tone);
  opacity: 0.63;
  flex: 1;
  transition: height 0.45s;
}
small,
.toolbar {
  color: #67768c;
  font-size: 13px;
}
.charts {
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--gap);
  text-align: left;
}
.toolbar,
.legend,
.ticks {
  display: flex;
  align-items: center;
  gap: 14px;
  flex-wrap: wrap;
}
.toolbar h2 {
  margin-right: auto;
}
.plot {
  height: 160px;
  position: relative;
  margin: 25px 0 12px 38px;
  cursor: crosshair;
}
.gridline {
  border-top: 1px dashed #e2e7f0;
  position: absolute;
  width: 100%;
  z-index: 0;
}
.gridline small {
  white-space: nowrap;
  position: absolute;
  right: calc(100% + 7px);
  top: -10px;
}
.ticks {
  justify-content: space-between;
  gap: 0;
  margin-left: 32px;
}
.ticks small,
.gridline small {
  white-space: nowrap;
  font-size: 11px;
}
.plot svg {
  position: relative;
  overflow: visible;
}
.legend small {
  margin-left: auto;
}
@media (max-width: 1020px) {
  .charts {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (max-width: 550px) {
  .gauges {
    font-size: 12px;
    gap: 3px;
    padding-top: 0;
  }
  .bars {
    gap: 1px;
  }
  .toolbar {
    gap: 9px;
  }
  .toolbar span {
    order: 4;
    width: 100%;
  }
  .toolbar h2 {
    width: 100%;
  }
  .ticks small {
    font-size: 10px;
  }
}
</style>
