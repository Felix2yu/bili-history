<script>
  let {
    percentage = 0,
    showPivot = true,
    strokeWidth = 4,
    color = 'var(--accent)',
    class: className = '',
    style = ''
  } = $props();

  const clamped = $derived(Math.min(100, Math.max(0, Number(percentage) || 0)));
</script>

<div class="flex w-full items-center gap-2 {className}" {style}>
  <div
    class="w-full overflow-hidden rounded-full bg-gray-200 dark:bg-gray-700"
    style={`height: ${Number(strokeWidth) || 4}px`}
    role="progressbar"
    aria-valuemin="0"
    aria-valuemax="100"
    aria-valuenow={Math.round(clamped)}
  >
    <div
      class="h-full rounded-full transition-[width] duration-200"
      style={`width: ${clamped}%; background-color: ${color}`}
    ></div>
  </div>
  {#if showPivot}
    <span class="shrink-0 text-xs text-gray-500 dark:text-gray-400">{Math.round(clamped)}%</span>
  {/if}
</div>
