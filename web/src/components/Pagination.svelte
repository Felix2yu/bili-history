<script>
  import { untrack } from 'svelte';
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  let pageInput = $state.raw(null);
  let {
    currentPage,
    totalPages,
    pageSize = 0,
    useRouting = false,
    onPageChange = undefined,
    onUpdatePageSize = undefined
  } = $props();

  let currentPageInput = $state(currentPage.toString());
  let pageSizeInput = $state(pageSize > 0 ? pageSize.toString() : '');
  let showPageSizeControl = $state(pageSize > 0);

  const watch0Source = () => currentPage;
  let watch0Prev;
  let watch0Ready = false;
  $effect(() => {
    const watch0Next = watch0Source();
    if (!watch0Ready) {
      watch0Ready = true;
      watch0Prev = watch0Next;
      return;
    }
    if (Object.is(watch0Next, watch0Prev)) return;
    watch0Prev = watch0Next;
    untrack(() =>
      ((newPage) => {
        currentPageInput = newPage.toString();
      })(watch0Next)
    );
  });
  const watch1Source = () => pageSize;
  let watch1Prev;
  let watch1Ready = false;
  $effect(() => {
    const watch1Next = watch1Source();
    if (!watch1Ready) {
      watch1Ready = true;
      watch1Prev = watch1Next;
      untrack(() =>
        ((newPageSize) => {
          showPageSizeControl = newPageSize > 0;
          pageSizeInput = newPageSize > 0 ? newPageSize.toString() : '';
        })(watch1Next)
      );
      return;
    }
    if (Object.is(watch1Next, watch1Prev)) return;
    watch1Prev = watch1Next;
    untrack(() =>
      ((newPageSize) => {
        showPageSizeControl = newPageSize > 0;
        pageSizeInput = newPageSize > 0 ? newPageSize.toString() : '';
      })(watch1Next)
    );
  });

  const handlePageChange = (newPage) => {
    if (newPage >= 1 && newPage <= totalPages) {
      if (useRouting) {
        if (page.url.pathname.startsWith('/search/')) {
          void goto(
            newPage === 1
              ? `/search/${page.params.keyword}`
              : `/search/${page.params.keyword}/page/${newPage}`
          );
        } else {
          void goto(newPage === 1 ? '/' : `/page/${newPage}`);
        }
      } else {
        onPageChange?.(newPage);
      }
    }
  };

  const handleFocus = (event) => {
    event.target.select();
  };

  const handleJumpPage = () => {
    const targetPage = parseInt(currentPageInput);
    if (!isNaN(targetPage) && targetPage >= 1 && targetPage <= totalPages) {
      if (targetPage !== currentPage) handlePageChange(targetPage);
    } else {
      currentPageInput = currentPage.toString();
    }
  };

  const normalizePageSize = (value) => {
    if (isNaN(value) || value < 10) return 10;
    if (value > 100) return 100;
    return value;
  };

  const updatePageSize = (value) => {
    const normalizedValue = normalizePageSize(value);
    pageSizeInput = normalizedValue.toString();
    onUpdatePageSize?.(normalizedValue);
  };

  const handlePageSizeChange = () => {
    const value = parseInt(pageSizeInput, 10);
    if (!isNaN(value) && value >= 10 && value <= 100) onUpdatePageSize?.(value);
  };

  const handlePageSizeBlur = () => {
    const value = parseInt(pageSizeInput, 10);
    updatePageSize(value);
  };
</script>

<div class="mx-auto max-w-4xl">
  <div class="glass-card flex items-center justify-between gap-2 px-4 py-3">
    <button
      class="flex shrink-0 items-center gap-1 rounded-xl px-3 py-2 text-sm text-gray-600 transition-all duration-200 hover:bg-accent/10 hover:text-accent disabled:cursor-not-allowed disabled:opacity-30 dark:text-gray-400"
      disabled={currentPage === 1}
      onclick={(_e) => {
        handlePageChange(currentPage - 1);
      }}
    >
      <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
        <path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7"></path>
      </svg><span class="hidden sm:inline">上一页</span>
    </button>
    <div class="flex min-w-0 flex-1 items-center justify-center gap-3 sm:gap-4">
      {#if showPageSizeControl}
        <div class="flex shrink-0 items-center gap-1.5 text-xs text-gray-500 dark:text-gray-400">
          <span>每页</span><input
            class="glass-input h-7 w-14 [appearance:textfield] rounded-lg px-2 text-center text-xs text-gray-700 dark:text-gray-300 [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none"
            value={pageSizeInput}
            type="number"
            min="10"
            max="100"
            oninput={(e, ...rest) => {
              ((e) => {
                pageSizeInput = e.currentTarget.value;
              })(e, ...rest);
              ((e, ...rest) => {
                handlePageSizeChange(e, ...rest);
              })(e, ...rest);
            }}
            onblur={(e, ...rest) => {
              handlePageSizeBlur(e, ...rest);
            }}
          /><span>条</span>
        </div>
      {/if}
      <div class="flex shrink-0 items-center gap-1.5 text-gray-700 dark:text-gray-300">
        <input
          class="glass-input h-8 w-14 [appearance:textfield] rounded-lg px-2 text-center text-sm text-gray-700 dark:text-gray-300 [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none"
          bind:this={pageInput}
          bind:value={currentPageInput}
          type="number"
          min="1"
          max={totalPages}
          onkeyup={(e, ...rest) => {
            if (e.key !== 'Enter') return;
            handleJumpPage(e, ...rest);
          }}
          onblur={(e, ...rest) => {
            handleJumpPage(e, ...rest);
          }}
          onfocus={(e, ...rest) => {
            handleFocus(e, ...rest);
          }}
        /><span class="text-gray-400 dark:text-gray-500">/ {totalPages}</span>
      </div>
    </div>
    <button
      class="flex shrink-0 items-center gap-1 rounded-xl px-3 py-2 text-sm text-gray-600 transition-all duration-200 hover:bg-accent/10 hover:text-accent disabled:cursor-not-allowed disabled:opacity-30 dark:text-gray-400"
      disabled={currentPage === totalPages}
      onclick={(_e) => {
        handlePageChange(currentPage + 1);
      }}
    >
      <span class="hidden sm:inline">下一页</span><svg
        class="h-4 w-4"
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
        stroke-width="2"
      >
        <path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7"></path>
      </svg>
    </button>
  </div>
</div>
