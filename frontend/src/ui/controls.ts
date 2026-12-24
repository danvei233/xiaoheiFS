import { defineComponent, h, ref } from 'vue';
import { Tag, Input, List, Empty, Statistic, Upload, RadioGroup, RadioButton, Alert } from 'tdesign-vue-next';
import { SearchIcon } from 'tdesign-icons-vue-next';

export const StatusLabel = defineComponent({
  props: { color: String, text: String },
  setup(props, { slots }) {
    return () => {
      const tones = {
        green: 'success',
        success: 'success',
        cyan: 'success',
        gold: 'warning',
        orange: 'warning',
        warning: 'warning',
        red: 'danger',
        danger: 'danger',
        error: 'danger',
        blue: 'primary',
        processing: 'primary',
        purple: 'primary',
        geekblue: 'primary',
        volcano: 'danger',
      } as const;
      const theme = tones[props.color as keyof typeof tones] || 'default';
      const style = props.color?.startsWith('#') ? { color: props.color } : {};
      return h(Tag, { theme, style, variant: 'light', size: 'small' }, props.text ? () => props.text : slots);
    };
  },
});
export const NoticeBox = defineComponent({
  props: ['title', 'description', 'theme'],
  setup(p, { slots }) {
    return () =>
      h(
        Alert,
        { theme: p.theme || 'info' },
        {
          ...(slots.icon ? { icon: slots.icon } : {}),
          ...(p.description || slots.description
            ? { title: slots.title || (() => p.title), message: slots.description || (() => p.description) }
            : { message: slots.title || slots.default || (() => p.title) }),
        },
      );
  },
});
export const SearchField = defineComponent({
  props: ['modelValue'],
  emits: ['update:modelValue', 'search'],
  setup(p, { emit }) {
    const search = () => emit('search', p.modelValue);
    return () =>
      h(Input, {
        value: p.modelValue,
        clearable: true,
        onChange: (v: string) => emit('update:modelValue', v),
        onEnter: search,
        onClear: () => queueMicrotask(search),
        suffixIcon: () => h(SearchIcon, { style: { cursor: 'pointer' }, onClick: search }),
      });
  },
});
export const MetricValue = defineComponent({
  props: ['title', 'value', 'prefix', 'suffix', 'decimalPlaces'],
  setup(p) {
    return () =>
      typeof p.value === 'number'
        ? h(Statistic, { ...p })
        : h('div', [
            h('div', { class: 'subtle' }, p.title),
            h('strong', { style: 'font-size:20px;line-height:36px' }, [p.prefix, String(p.value ?? '—'), p.suffix]),
          ]);
  },
});
export const RecordsList = defineComponent({
  props: ['dataSource', 'locale'],
  setup(p, { slots }) {
    return () =>
      p.dataSource?.length
        ? h(List, {}, () => p.dataSource.map((item: any, index: number) => slots.renderItem?.({ item, index })))
        : h(Empty, { description: p.locale?.emptyText || '暂无记录' });
  },
});
export const RecordSummary = defineComponent({
  setup(_, { slots }) {
    return () =>
      h('div', { class: 'xh-list-meta' }, [
        slots.avatar?.(),
        h('div', [slots.title?.(), h('div', { class: 'subtle' }, slots.description?.())]),
      ]);
  },
});
export const FilePicker = defineComponent({
  props: ['uploadFile', 'accept'],
  setup(p, { slots }) {
    const pending = ref(false);
    async function select(files: any[]) {
      const file = files[0]?.raw ?? files[0];
      if (!file || pending.value) return;
      pending.value = true;
      try {
        await p.uploadFile({ file });
      } finally {
        pending.value = false;
      }
    }
    return () =>
      h(
        Upload,
        {
          value: [],
          autoUpload: false,
          allowUploadDuplicateFile: true,
          disabled: pending.value,
          accept: p.accept,
          onSelectChange: select,
        },
        { trigger: slots.default },
      );
  },
});
export const ChoiceBar = defineComponent({
  props: ['options', 'modelValue'],
  emits: ['update:modelValue', 'change'],
  setup(p, { emit }) {
    return () =>
      h(
        RadioGroup,
        {
          variant: 'outline',
          value: p.modelValue,
          onChange: (v: any) => {
            emit('update:modelValue', v);
            emit('change', v);
          },
        },
        () =>
          p.options?.map((opt: any) =>
            h(
              RadioButton,
              { key: opt.value ?? opt, value: opt.value ?? opt, disabled: opt.disabled },
              () => opt.label ?? opt,
            ),
          ),
      );
  },
});
