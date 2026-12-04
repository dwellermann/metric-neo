// Globaler Confirm-Dialog (ersetzt naive-ui useDialog().warning).
// Gerendert von <WConfirmHost /> in App.vue.
// API kompatibel zu naive: dialog.warning({ title, content, positiveText, negativeText, onPositiveClick, onNegativeClick })
import { reactive } from 'vue';

export const confirmState = reactive({
  open: false,
  title: '',
  content: '',
  positiveText: 'OK',
  negativeText: 'Cancel',
  onPositiveClick: null,
  onNegativeClick: null,
});

export function useDialog() {
  return {
    warning(options) {
      confirmState.title = options.title || '';
      confirmState.content = options.content || '';
      confirmState.positiveText = options.positiveText || 'OK';
      confirmState.negativeText = options.negativeText || 'Cancel';
      confirmState.onPositiveClick = options.onPositiveClick || null;
      confirmState.onNegativeClick = options.onNegativeClick || null;
      confirmState.open = true;
      return {
        dismiss: () => { confirmState.open = false; },
      };
    },
  };
}

export function confirmResolve(positive) {
  const cb = positive ? confirmState.onPositiveClick : confirmState.onNegativeClick;
  confirmState.open = false;
  if (cb) cb();
}
