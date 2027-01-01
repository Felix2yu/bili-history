<script>
  let { type: _type = 'spinner', color = 'currentColor', size = 30, children } = $props();

  const sizeValue = $derived(typeof size === 'number' ? `${size}px` : String(size));
</script>

<div
  class="inline-flex flex-col items-center justify-center gap-2"
  role="status"
  aria-live="polite"
>
  <span
    class="inline-block animate-spin rounded-full border-2 border-current border-t-transparent"
    style={`width: ${sizeValue}; height: ${sizeValue}; color: ${color}`}
    aria-hidden="true"
  ></span>
  {#if children}
    <span class="text-sm text-gray-500 dark:text-gray-400">{@render children()}</span>
  {/if}
</div>
