<script lang="ts">
  import type { Snippet } from 'svelte';
  let {
    show = false,
    position = 'center',
    round = false,
    zIndex = 2000,
    class: className = '',
    style = '',
    onUpdateShow,
    children
  }: {
    show?: boolean;
    position?: string;
    round?: boolean;
    zIndex?: number;
    class?: string;
    style?: string;
    onUpdateShow?: (value: boolean) => void;
    getContainer?: string;
    teleport?: string;
    children?: Snippet;
  } = $props();

  function close() {
    onUpdateShow?.(false);
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === 'Escape') close();
  }
</script>

<svelte:window onkeydown={show ? handleKeydown : undefined} />

{#if show}
  <div
    class="fixed inset-0 bg-black/50"
    style={`z-index: ${zIndex}`}
    role="presentation"
    data-vant-popup-overlay
    onclick={close}
  ></div>
  <div
    class="fixed bg-white shadow-2xl dark:bg-slate-900 {position === 'bottom'
      ? 'inset-x-0 bottom-0 max-h-[90vh] w-full'
      : position === 'top'
        ? 'inset-x-0 top-0 max-h-[90vh] w-full'
        : 'top-1/2 left-1/2 max-h-[85vh] w-[calc(100vw-2rem)] max-w-md -translate-x-1/2 -translate-y-1/2'} {round
      ? position === 'bottom'
        ? 'rounded-t-2xl'
        : position === 'top'
          ? 'rounded-b-2xl'
          : 'rounded-2xl'
      : ''} {className}"
    style={`z-index: ${zIndex + 1}; ${style}`}
    role="dialog"
    aria-modal="true"
    data-vant-popup
  >
    {@render children?.()}
  </div>
{/if}
