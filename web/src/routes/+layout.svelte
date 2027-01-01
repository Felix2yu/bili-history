<script lang="ts">
  import '../assets/css/main.css';
  import { onMount } from 'svelte';
  import { registerServiceWorker } from '~/lib/pwa.svelte';
  import { useDarkMode } from '~/stores/darkMode.svelte';
  import MainLayout from '~/components/layout/MainLayout.svelte';
  import VantHost from '~/lib/VantHost.svelte';
  import ConfirmHost from '~/components/ConfirmHost.svelte';
  import PwaUpdatePrompt from '~/components/PwaUpdatePrompt.svelte';
  import PwaInstallPrompt from '~/components/PwaInstallPrompt.svelte';

  let { children } = $props();

  const appearanceStore = useDarkMode();

  onMount(() => {
    registerServiceWorker();
    void appearanceStore.initDarkMode();
  });
</script>

<div class="overflow-x-hidden">
  <MainLayout>
    {@render children?.()}
  </MainLayout>
  <PwaUpdatePrompt />
  <PwaInstallPrompt />
  <ConfirmHost />
  <VantHost />
</div>
