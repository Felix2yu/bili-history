<script>
  let {
    show = false,
    title = '',
    width = 320,
    showCancelButton = false,
    confirmButtonText = '确认',
    cancelButtonText = '取消',
    class: className = '',
    onConfirm = undefined,
    onCancel = undefined,
    onUpdateShow = undefined,
    children
  } = $props();

  function close() {
    onUpdateShow?.(false);
    onCancel?.();
  }

  function confirm() {
    onConfirm?.();
  }

  function handleKeydown(event) {
    if (event.key === 'Escape') close();
  }
</script>

<svelte:window onkeydown={show ? handleKeydown : undefined} />

{#if show}
  <div class="fixed inset-0 z-[3000] flex items-center justify-center p-4" data-vant-dialog>
    <div class="absolute inset-0 bg-black/50" role="presentation" onclick={close}></div>
    <div
      class="relative z-10 overflow-hidden rounded-xl bg-white shadow-xl dark:bg-gray-800 {className}"
      style={`width: ${typeof width === 'number' ? `${width}px` : width}; max-width: calc(100vw - 2rem);`}
      role="dialog"
      aria-modal="true"
      aria-label={title}
    >
      {#if title}
        <div
          class="border-b border-gray-100 px-5 py-3.5 text-center text-base font-semibold text-gray-900 dark:border-gray-700 dark:text-gray-100"
        >
          {title}
        </div>
      {/if}
      <div class="bg-white text-sm text-gray-700 dark:bg-gray-800 dark:text-gray-200">
        {@render children?.()}
      </div>
      <div class="flex border-t border-gray-100 dark:border-gray-700">
        {#if showCancelButton}
          <button
            type="button"
            class="flex-1 border-r border-gray-100 px-4 py-3 text-sm font-medium text-gray-600 transition hover:bg-gray-50 dark:border-gray-700 dark:text-gray-300 dark:hover:bg-gray-700/50"
            onclick={close}
          >
            {cancelButtonText}
          </button>
        {/if}
        <button
          type="button"
          class="flex-1 px-4 py-3 text-sm font-medium text-accent transition hover:bg-gray-50 dark:hover:bg-gray-700/50"
          onclick={confirm}
        >
          {confirmButtonText}
        </button>
      </div>
    </div>
  </div>
{/if}
