export const uiState = $state({ showSidebar: false });

export function toggleSidebar(): void {
  uiState.showSidebar = !uiState.showSidebar;
}

export function closeSidebar(): void {
  uiState.showSidebar = false;
}
