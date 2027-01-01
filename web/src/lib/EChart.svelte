<script>
  import { onMount } from 'svelte';
  import { init } from 'echarts/core';

  let {
    option = {},
    autoresize = false,
    class: className = 'h-full w-full',
    style = ''
  } = $props();

  let root;
  let chart = null;
  let resizeObserver = null;

  export function getEl() {
    return root;
  }

  function applyOption(nextOption) {
    if (!chart) return;
    if (!nextOption || Object.keys(nextOption).length === 0) {
      chart.clear();
      return;
    }
    chart.setOption(nextOption, { notMerge: true });
  }

  function resize() {
    if (chart && root && root.clientWidth > 0 && root.clientHeight > 0) {
      chart.resize();
    }
  }

  onMount(() => {
    if (!root) return;
    chart = init(root);
    applyOption(option);

    if (autoresize) {
      if (typeof ResizeObserver !== 'undefined') {
        resizeObserver = new ResizeObserver(() => resize());
        resizeObserver.observe(root);
      }
      window.addEventListener('resize', resize);
    }

    return () => {
      resizeObserver?.disconnect();
      resizeObserver = null;
      window.removeEventListener('resize', resize);
      chart?.dispose();
      chart = null;
    };
  });

  $effect(() => {
    const currentOption = option;
    if (chart) applyOption(currentOption);
  });

  $effect(() => {
    if (chart && autoresize) {
      void className;
      resize();
    }
  });
</script>

<div bind:this={root} class={className} {style}></div>
