<script lang="ts">
  import {
    closeImagePreview,
    dialogState,
    imagePreviewState,
    notifyState,
    resolveDialog,
    stepImagePreview,
    toastState,
    triggerNotify
  } from '~/lib/vant-shim.svelte';

  type NotifyTone = 'primary' | 'success' | 'warning' | 'danger' | string;

  function notifyClass(type: NotifyTone): string {
    switch (type) {
      case 'success':
        return 'bg-emerald-500 text-white';
      case 'warning':
        return 'bg-amber-500 text-white';
      case 'danger':
        return 'bg-rose-500 text-white';
      default:
        return 'bg-sky-500 text-white';
    }
  }

  function handleKeydown(event: KeyboardEvent) {
    if (imagePreviewState.open) {
      if (event.key === 'Escape') {
        event.preventDefault();
        closeImagePreview();
      } else if (event.key === 'ArrowLeft') {
        event.preventDefault();
        stepImagePreview(-1);
      } else if (event.key === 'ArrowRight') {
        event.preventDefault();
        stepImagePreview(1);
      }
      return;
    }
    if (dialogState.current && event.key === 'Escape') {
      event.preventDefault();
      resolveDialog(dialogState.current.showCancelButton ? 'cancel' : 'confirm');
    }
  }

  let touchStartX = 0;

  function onPreviewTouchStart(event: TouchEvent) {
    touchStartX = event.touches[0]?.clientX ?? 0;
  }

  function onPreviewTouchEnd(event: TouchEvent) {
    const endX = event.changedTouches[0]?.clientX ?? touchStartX;
    const delta = endX - touchStartX;
    if (Math.abs(delta) > 40) stepImagePreview(delta > 0 ? -1 : 1);
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<!-- Notify 顶部/底部通知条 -->
{#if notifyState.items.length > 0}
  <div
    class="pointer-events-none fixed inset-x-0 z-[3100] flex flex-col items-center gap-2 px-4"
    class:top-4={notifyState.items.every((item) => item.position === 'top')}
  >
    {#each notifyState.items as item (item.id)}
      <div
        class="pointer-events-auto max-w-[calc(100vw-2rem)]"
        class:mt-auto={item.position === 'bottom'}
      >
        <button
          type="button"
          class="flex items-center gap-2 rounded-xl px-4 py-2.5 text-sm font-medium shadow-lg shadow-black/15 backdrop-blur-md transition hover:brightness-105 {notifyClass(
            item.type
          )}"
          style={item.background
            ? `background: ${item.background}; color: ${item.color || '#fff'}`
            : item.color
              ? `color: ${item.color}`
              : undefined}
          data-vant-notify
          onclick={() => triggerNotify(item.id)}
        >
          <span class="h-2 w-2 shrink-0 rounded-full bg-current opacity-80" />
          <span class="leading-5 break-words whitespace-pre-wrap">{item.message}</span>
        </button>
      </div>
    {/each}
  </div>
{/if}

<!-- Toast -->
{#if toastState.toast}
  <div
    class="pointer-events-none fixed inset-0 z-[3150] flex justify-center px-4"
    class:items-start={toastState.toast.position === 'top'}
    class:items-center={toastState.toast.position === 'middle'}
    class:items-end={toastState.toast.position === 'bottom'}
    class:pb-24={toastState.toast.position === 'bottom'}
    class:pt-20={toastState.toast.position === 'top'}
  >
    <div
      class="flex max-w-[80vw] flex-col items-center gap-2 rounded-xl bg-slate-900/88 px-4 py-3 text-sm text-white shadow-xl backdrop-blur-md"
      data-vant-toast
      role="status"
    >
      {#if toastState.toast.loading}
        <span
          class="h-5 w-5 animate-spin rounded-full border-2 border-white/30 border-t-white"
          aria-hidden="true"
        ></span>
      {/if}
      {#if toastState.toast.message}
        <span class="leading-5 break-words whitespace-pre-wrap">{toastState.toast.message}</span>
      {/if}
    </div>
  </div>
{/if}

<!-- Dialog -->
{#if dialogState.current}
  {@const dialog = dialogState.current}
  <div
    class="fixed inset-0 z-[3200] flex items-center justify-center bg-slate-950/50 p-4 backdrop-blur-[2px]"
    role="presentation"
    data-vant-dialog-overlay
  >
    <div
      class="w-full max-w-md overflow-hidden rounded-2xl bg-white text-slate-900 shadow-2xl dark:bg-slate-900 dark:text-slate-100"
      role="alertdialog"
      aria-modal="true"
      data-vant-dialog
    >
      {#if dialog.title}
        <div class="px-5 pt-5 text-center text-base leading-6 font-semibold">
          {dialog.title}
        </div>
      {/if}
      <div
        class="px-5 py-4 text-sm leading-6 whitespace-pre-line text-slate-600 dark:text-slate-300"
        class:text-center={!dialog.messageAlign || dialog.messageAlign === 'center'}
        class:text-left={dialog.messageAlign === 'left'}
        class:text-right={dialog.messageAlign === 'right'}
      >
        {dialog.message}
      </div>
      <div
        class="flex gap-2 border-t border-slate-100 px-4 py-3 dark:border-slate-800"
        class:justify-end={!dialog.showCancelButton}
      >
        {#if dialog.showCancelButton}
          <button
            type="button"
            class="inline-flex min-h-10 flex-1 items-center justify-center rounded-xl border border-slate-200 bg-white px-4 text-sm font-medium text-slate-700 transition hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
            data-vant-dialog-cancel
            onclick={() => resolveDialog('cancel')}
          >
            {dialog.cancelButtonText}
          </button>
        {/if}
        <button
          type="button"
          class="inline-flex min-h-10 items-center justify-center rounded-xl px-4 text-sm font-medium text-white transition hover:brightness-105"
          class:flex-1={dialog.showCancelButton}
          style={`background-color: ${dialog.confirmButtonColor || 'var(--accent, #fb7299)'}`}
          data-vant-dialog-confirm
          onclick={() => resolveDialog('confirm')}
        >
          {dialog.confirmButtonText}
        </button>
      </div>
    </div>
  </div>
{/if}

<!-- ImagePreview -->
{#if imagePreviewState.open && imagePreviewState.images.length > 0}
  {@const current = imagePreviewState.images[imagePreviewState.index]}
  <div
    class="fixed inset-0 z-[3300] flex items-center justify-center bg-black/92"
    role="dialog"
    aria-modal="true"
    data-image-preview
    ontouchstart={onPreviewTouchStart}
    ontouchend={onPreviewTouchEnd}
  >
    <div class="absolute inset-x-0 top-0 z-10 flex items-center justify-between p-4 text-white">
      <span class="rounded-full bg-black/40 px-3 py-1 text-xs">
        {imagePreviewState.index + 1} / {imagePreviewState.images.length}
      </span>
      <button
        type="button"
        class="flex h-9 w-9 items-center justify-center rounded-full bg-black/40 text-lg transition hover:bg-black/60"
        aria-label="关闭预览"
        onclick={closeImagePreview}
      >
        ✕
      </button>
    </div>

    {#if imagePreviewState.images.length > 1}
      <button
        type="button"
        class="absolute left-3 z-10 flex h-10 w-10 items-center justify-center rounded-full bg-black/40 text-xl text-white transition hover:bg-black/60"
        aria-label="上一张"
        onclick={() => stepImagePreview(-1)}
      >
        ‹
      </button>
    {/if}

    <img
      src={current?.url}
      alt={current?.alt ?? '预览图片'}
      class="max-h-[86vh] max-w-[92vw] object-contain select-none"
      draggable="false"
    />

    {#if imagePreviewState.images.length > 1}
      <button
        type="button"
        class="absolute right-3 z-10 flex h-10 w-10 items-center justify-center rounded-full bg-black/40 text-xl text-white transition hover:bg-black/60"
        aria-label="下一张"
        onclick={() => stepImagePreview(1)}
      >
        ›
      </button>
    {/if}
  </div>
{/if}
