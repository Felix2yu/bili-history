<script>
  import { onMount } from 'svelte';
  import SearchBar from './SearchBar.svelte';
  import FilterDropdown from './FilterDropdown.svelte';
  import { showNotify } from '~/lib/vant-shim.svelte';
  import { getSyncConfig } from '~/utils/api';
  import { toClass } from '~/utils/dom';
  import { goto } from '$app/navigation';
  import { toggleSidebar } from '~/stores/ui.svelte';
  let {
    date = '',
    total = 0,
    category = '',
    layout = 'list',
    isBatchMode = false,
    businessLabel = '',
    business = '',
    onClickDate = undefined,
    onClickCategory = undefined,
    onChangeLayout = undefined,
    onUpdateDate = undefined,
    onUpdateCategory = undefined,
    onUpdateCategoryType = undefined,
    onUpdateBusiness = undefined,
    onUpdateBusinessLabel = undefined,
    onRefreshData = undefined,
    onToggleBatchMode = undefined
  } = $props();

  let isUpdating = $state(false);
  let syncDeleted = $state(false);
  let filterDropdownRef = $state.raw(null);

  let isFilterActive = $derived(Boolean(date || category || business));

  // Fetch sync config from backend on mount
  onMount(async () => {
    try {
      const response = await getSyncConfig();
      if (response.data && response.data.success) {
        syncDeleted = response.data.sync_deleted;
      }
    } catch (error) {
      console.error('获取同步配置失败:', error);
    }
  });

  const openFilterPanel = () => {
    if (filterDropdownRef?.openFilterPopup) {
      filterDropdownRef.openFilterPopup();
    }
  };

  const handleUpdate = async () => {
    if (isUpdating) return;
    isUpdating = true;
    try {
      onRefreshData?.();
    } catch (error) {
      console.error('更新失败:', error);
      showNotify({
        type: 'danger',
        message: error.response?.data?.message || error.message || '更新失败，请稍后重试',
        duration: 3500
      });
    } finally {
      setTimeout(() => {
        isUpdating = false;
      }, 2000);
    }
  };
</script>

<div class="sticky top-0 z-40 pt-[env(safe-area-inset-top)]">
  <nav class="glass border-b border-glass-border">
    <div class="mx-auto max-w-[1800px] transition-all duration-300 ease-in-out">
      <div class="flex items-center justify-between gap-3 px-3 py-2.5">
        <div class="flex items-center gap-1.5">
          <button
            class="glass-icon-btn md:hidden"
            title="菜单"
            onclick={() => {
              toggleSidebar();
            }}
          >
            <svg
              class="h-4 w-4"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="2"
            >
              <path stroke-linecap="round" stroke-linejoin="round" d="M4 6h16M4 12h16M4 18h16"
              ></path>
            </svg>
          </button><button
            class={toClass('glass-icon-btn', { active: isUpdating })}
            disabled={isUpdating}
            title={syncDeleted ? '当前模式：同步已删除记录' : '当前模式：不同步已删除记录'}
            onclick={(e, ...rest) => {
              handleUpdate(e, ...rest);
            }}
          >
            {#if isUpdating}
              <svg class="h-4 w-4 animate-spin" fill="none" viewBox="0 0 24 24">
                <circle
                  class="opacity-25"
                  cx="12"
                  cy="12"
                  r="10"
                  stroke="currentColor"
                  stroke-width="4"
                ></circle><path
                  class="opacity-75"
                  fill="currentColor"
                  d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                ></path>
              </svg>
            {:else}
              <svg
                class="h-4 w-4"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="2"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
                ></path>
              </svg>
            {/if}
          </button>
        </div>
        <div class="mx-2 max-w-xl flex-1"><SearchBar /></div>
        <div class="flex items-center gap-1.5">
          <button
            class={toClass('glass-icon-btn hidden sm:flex', { active: layout === 'grid' })}
            title={layout === 'list' ? '网格视图' : '列表视图'}
            onclick={(_e) => {
              onChangeLayout?.(layout === 'list' ? 'grid' : 'list');
            }}
          >
            <svg
              class="h-4 w-4"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="2"
            >
              {#if layout === 'list'}
                <path stroke-linecap="round" stroke-linejoin="round" d="M4 6h16M4 12h16M4 18h16"
                ></path>
              {:else}
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M4 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2V6zM14 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2V6zM4 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2v-2zM14 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z"
                ></path>
              {/if}
            </svg>
          </button><button
            class={toClass('glass-icon-btn', { active: isFilterActive })}
            title={isFilterActive ? '筛选中' : '筛选'}
            onclick={(e, ...rest) => {
              openFilterPanel(e, ...rest);
            }}
          >
            <svg
              class="h-4 w-4"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="2"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M3 4a1 1 0 011-1h16a1 1 0 011 1v2.586a1 1 0 01-.293.707l-6.414 6.414a1 1 0 00-.293.707V17l-4 4v-6.586a1 1 0 00-.293-.707L3.293 7.293A1 1 0 013 6.586V4z"
              ></path>
            </svg>
          </button><button
            class={toClass('glass-icon-btn', { active: isBatchMode })}
            title={isBatchMode ? '点击取消' : '批量操作'}
            onclick={(_e) => {
              onToggleBatchMode?.();
            }}
          >
            <svg
              class="h-4 w-4"
              fill="none"
              viewBox="0 0 24 24"
              stroke={isBatchMode ? 'var(--accent)' : 'currentColor'}
              stroke-width="2"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M4 5a1 1 0 011-1h14a1 1 0 011 1v2a1 1 0 01-1 1H5a1 1 0 01-1-1V5zM4 13a1 1 0 011-1h6a1 1 0 011 1v6a1 1 0 01-1 1H5a1 1 0 01-1-1v-6zM16 13a1 1 0 011-1h2a1 1 0 011 1v6a1 1 0 01-1 1h-2a1 1 0 01-1-1v-6z"
              ></path>
            </svg>
          </button><button
            class="glass-icon-btn flex sm:hidden"
            title="设置"
            onclick={(_e) => {
              void goto('/settings');
            }}
          >
            <svg
              class="h-4 w-4"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="2"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"
              ></path><path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"
              ></path>
            </svg>
          </button>
        </div>
      </div>
      <div class="mx-auto max-w-[1800px] transition-all duration-300 ease-in-out">
        <FilterDropdown
          bind:this={filterDropdownRef}
          {business}
          {businessLabel}
          {date}
          {category}
          {total}
          onUpdateBusiness={(e) => {
            onUpdateBusiness?.(e);
          }}
          onUpdateBusinessLabel={(e) => {
            onUpdateBusinessLabel?.(e);
          }}
          onUpdateDate={(e) => {
            onUpdateDate?.(e);
          }}
          onUpdateCategory={(e) => {
            onUpdateCategory?.(e);
          }}
          onUpdateCategoryType={(e) => {
            onUpdateCategoryType?.(e);
          }}
          onClickDate={(_e) => {
            onClickDate?.();
          }}
          onClickCategory={(_e) => {
            onClickCategory?.();
          }}
          onRefreshData={(_e) => {
            onRefreshData?.();
          }}
        />
      </div>
    </div>
  </nav>
</div>
