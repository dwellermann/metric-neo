// Globaler Message-Service (ersetzt naive-ui useMessage).
// Gerendert von <WMessageHost /> in App.vue.
import { reactive } from 'vue';

let nextId = 1;
export const messageQueue = reactive([]);

function push(type, text, timeout = 4000) {
  const id = nextId++;
  messageQueue.push({ id, type, text });
  if (timeout > 0) {
    setTimeout(() => dismiss(id), timeout);
  }
  return id;
}

export function dismiss(id) {
  const i = messageQueue.findIndex((m) => m.id === id);
  if (i !== -1) messageQueue.splice(i, 1);
}

export function useMessage() {
  return {
    success: (text, timeout) => push('success', text, timeout),
    error: (text, timeout) => push('error', text, timeout ?? 6000),
    warning: (text, timeout) => push('warning', text, timeout),
    info: (text, timeout) => push('info', text, timeout),
    dismiss,
  };
}
