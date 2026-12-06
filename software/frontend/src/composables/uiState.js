// Gemeinsamer UI-State (Sidebar, Theme) — wird vom nativen Menü (menu:* Events) gesteuert.
import { reactive } from 'vue';

export const uiState = reactive({
  sidebarCollapsed: false,
  theme: 'light', // 'light' | 'dark'
});

export function applyTheme(theme) {
  uiState.theme = theme;
  document.documentElement.dataset.theme = theme;
}

export function toggleSidebar() {
  uiState.sidebarCollapsed = !uiState.sidebarCollapsed;
}

export function toggleTheme() {
  applyTheme(uiState.theme === 'dark' ? 'light' : 'dark');
}
