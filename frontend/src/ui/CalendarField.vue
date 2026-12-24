<script setup>
import { computed } from 'vue';
import dayjs from 'dayjs';
import { DatePicker, DateRangePicker, TimePicker } from 'tdesign-vue-next';
const props = defineProps({
  modelValue: [Object, Array, String, Number],
  kind: { type: String, default: 'date' },
  showTime: Boolean,
  format: String,
  disabledDate: Function,
  disabledTime: Function,
});
const emit = defineEmits(['update:modelValue', 'change']);
const format = computed(
  () => props.format || (props.kind === 'time' ? 'HH:mm' : props.showTime ? 'YYYY-MM-DD HH:mm:ss' : 'YYYY-MM-DD'),
);
function map(v, fn) {
  return Array.isArray(v) ? v.map(fn) : v ? fn(v) : undefined;
}
const value = computed(() => map(props.modelValue, (x) => (dayjs.isDayjs(x) ? x.format(format.value) : x)));
function update(v) {
  const next = map(v, (x) => dayjs(props.kind === 'time' ? '2000-01-01 ' + x : x));
  emit('update:modelValue', next);
  emit('change', next);
}
function disableTime(date) {
  const limits = props.disabledTime?.(date);
  return { hour: limits?.disabledHours?.() || [], minute: limits?.disabledMinutes?.(date?.getHours()) || [] };
}
</script>
<template>
  <component
    :is="kind === 'time' ? TimePicker : kind === 'range' ? DateRangePicker : DatePicker"
    :value="value"
    :format="format"
    clearable
    :enable-time-picker="showTime"
    :disable-date="disabledDate"
    :disable-time="disabledTime ? disableTime : undefined"
    @change="update"
  />
</template>
