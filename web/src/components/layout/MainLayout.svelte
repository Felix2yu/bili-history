<script lang="ts">
  import { onMount } from 'svelte';
  import { uiState } from '~/stores/ui.svelte';
  import Sidebar from '~/components/Sidebar.svelte';
  import MobileTabBar from '~/components/layout/MobileTabBar.svelte';
  import DataSyncManager from '~/components/DataSyncManager.svelte';

  let { children } = $props();

  let showDataSyncModal = $state(false);
  let currentSyncTab = $state('integrity');

  const handleSyncComplete = (result: unknown) => {
    console.log('同步完成:', result);
  };
  const handleCheckComplete = (result: unknown) => {
    console.log('完整性检查完成:', result);
  };

  const handleOpenDataSyncManager = (event: Event) => {
    const detail = (event as CustomEvent<{ tab?: string }>).detail;
    if (detail && detail.tab) {
      currentSyncTab = detail.tab;
    }
    showDataSyncModal = true;
  };

  onMount(() => {
    window.addEventListener('open-data-sync-manager', handleOpenDataSyncManager);
    return () => {
      window.removeEventListener('open-data-sync-manager', handleOpenDataSyncManager);
    };
  });
</script>

<div class="flex h-screen overflow-hidden">
  <!-- Desktop Sidebar (permanent) -->
  <aside class="glass-sidebar z-40 hidden h-full w-60 flex-shrink-0 flex-col md:flex">
    <Sidebar />
  </aside>

  <!-- Main content area -->
  <main class="h-full min-w-0 flex-1 overflow-x-hidden overflow-y-auto pb-16 md:pb-0">
    {@render children?.()}
  </main>

  <!-- Mobile bottom tab bar -->
  <MobileTabBar />

  <!-- Mobile drawer sidebar -->
  {#if uiState.showSidebar}
    <div
      class="fixed inset-0 z-[55] bg-black/30 backdrop-blur-sm transition-opacity duration-200 md:hidden"
      onclick={() => (uiState.showSidebar = false)}
      role="presentation"
    />
    <div
      class="glass-sidebar slide-drawer fixed top-0 bottom-0 left-0 z-[60] flex w-64 flex-col md:hidden"
    >
      <Sidebar compact onNavigate={() => (uiState.showSidebar = false)} />
    </div>
  {/if}

  <!-- DataSyncManager modal -->
  <DataSyncManager
    showModal={showDataSyncModal}
    initialTab={currentSyncTab}
    onUpdateShowModal={(value: boolean) => (showDataSyncModal = value)}
    onSyncComplete={handleSyncComplete}
    onCheckComplete={handleCheckComplete}
  />
</div>

<style>
  .slide-drawer {
    animation: slide-drawer-in 0.3s cubic-bezier(0.16, 1, 0.3, 1);
  }

  @keyframes slide-drawer-in {
    from {
      transform: translateX(-100%);
    }
    to {
      transform: translateX(0);
    }
  }
</style>
