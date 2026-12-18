import { computed, onUnmounted, ref } from 'vue';
import { DialogPlugin, MessagePlugin } from 'tdesign-vue-next';

export const message = MessagePlugin;

// All remote actions keep their dialog open on a rejected request.
function actionDialog(options: any, info = false) {
  let busy = false;
  let closed = false;
  function finish(cancelled: boolean) {
    if (closed) return;
    closed = true;
    if (cancelled) options.onCancel?.();
    box.destroy();
    options.afterClose?.();
  }
  const box = DialogPlugin[info ? 'alert' : 'confirm']({
    header: options.title || '确认操作',
    body:
      typeof options.content === 'function' || typeof options.content === 'string'
        ? options.content
        : () => options.content,
    confirmBtn: { content: options.okText || '确定', theme: options.okType === 'danger' ? 'danger' : 'primary' },
    cancelBtn: info ? null : options.cancelText || '取消',
    closeOnOverlayClick: false,
    onConfirm: async () => {
      if (busy) return;
      busy = true;
      box.update({ confirmLoading: true });
      try {
        if ((await options.onOk?.()) !== false) return finish(false);
      } catch (error) {
        message.error(error instanceof Error ? error.message : '操作失败');
      } finally {
        busy = false;
        if (!closed) box.update({ confirmLoading: false });
      }
    },
    onClose: () => {
      if (!busy) finish(true);
    },
  });
  return box;
}
export const Modal = {
  confirm: (options: any) => actionDialog(options),
  info: (options: any) => actionDialog(options, true),
};

export function useBreakpoints() {
  const width = ref(window.innerWidth);
  const update = () => {
    width.value = window.innerWidth;
  };
  window.addEventListener('resize', update);
  onUnmounted(() => window.removeEventListener('resize', update));
  return computed(() => ({ md: width.value >= 768, lg: width.value >= 992 }));
}
