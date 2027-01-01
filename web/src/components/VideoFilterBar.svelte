<script>
  import { onDestroy, onMount } from 'svelte';
  import { toClass } from '~/utils/dom';
  let {
    sortOptions = [],
    sortKey = '',
    sortOrder = 'desc',
    showCategoryFilter = true,
    showOwnerFilter = true,
    selectedCategory = '',
    selectedOwner = '',
    allCategories = [],
    allOwners = [],
    topCount = 10,
    extra,
    onUpdateSortKey = undefined,
    onUpdateSortOrder = undefined,
    onUpdateSelectedCategory = undefined,
    onUpdateSelectedOwner = undefined,
    onSortChange = undefined,
    onCategoryChange = undefined,
    onOwnerChange = undefined
  } = $props();

  let showCatDropdown = $state(false);
  let showOwnerDropdown = $state(false);
  let catDropdownRef = $state.raw(null);
  let ownerDropdownRef = $state.raw(null);

  let topCategories = $derived(allCategories.slice(0, topCount));
  let restCategories = $derived(allCategories.slice(topCount));
  let topOwners = $derived(allOwners.slice(0, topCount));
  let restOwners = $derived(allOwners.slice(topCount));

  const handleToggleSort = (key) => {
    let newOrder;
    if (sortKey === key) {
      newOrder = sortOrder === 'desc' ? 'asc' : 'desc';
    } else {
      newOrder = key === 'owner_name' ? 'asc' : 'desc';
    }
    onUpdateSortKey?.(key);
    onUpdateSortOrder?.(newOrder);
    onSortChange?.({ key, order: newOrder });
  };

  const handleSelectCategory = (val) => {
    onUpdateSelectedCategory?.(val);
    onCategoryChange?.(val);
  };

  const handleSelectOwner = (val) => {
    onUpdateSelectedOwner?.(val);
    onOwnerChange?.(val);
  };

  const handleClickOutside = (e) => {
    if (ownerDropdownRef && !ownerDropdownRef.contains(e.target)) {
      showOwnerDropdown = false;
    }
    if (catDropdownRef && !catDropdownRef.contains(e.target)) {
      showCatDropdown = false;
    }
  };

  onMount(() => {
    document.addEventListener('click', handleClickOutside);
  });

  onDestroy(() => {
    document.removeEventListener('click', handleClickOutside);
  });
</script>

<div class="border-b border-gray-200 px-4 py-3 dark:border-gray-700">
  <div class="flex flex-wrap items-center gap-3">
    {#if sortOptions && sortOptions.length > 0}
      <div class="flex items-center space-x-2">
        <span class="text-xs text-gray-500 dark:text-gray-400">
          排序:
        </span>{#each sortOptions as opt (opt.key)}
          <button
            class={toClass(
              'rounded-md px-2 py-1 text-xs transition-colors',
              sortKey === opt.key
                ? 'bg-accent/10 font-medium text-accent'
                : 'text-gray-600 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-700'
            )}
            onclick={(_e) => {
              handleToggleSort(opt.key);
            }}
          >
            {opt.label}
            {#if sortKey === opt.key}
              <span class="ml-0.5">{sortOrder === 'desc' ? '↓' : '↑'}</span>
            {/if}
          </button>
        {/each}
      </div>
    {/if}{#if showCategoryFilter && allCategories.length > 0}
      <div class="h-4 w-px bg-gray-200 dark:bg-gray-700"></div>
    {/if}{#if showCategoryFilter && allCategories.length > 0}
      <div class="flex flex-wrap items-center space-x-2">
        <span class="text-xs text-gray-500 dark:text-gray-400">分区:</span><button
          class={toClass(
            'rounded-md px-2 py-1 text-xs transition-colors',
            selectedCategory === ''
              ? 'bg-accent/10 font-medium text-accent'
              : 'text-gray-600 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-700'
          )}
          onclick={(_e) => {
            handleSelectCategory('');
          }}
        >
          全部
        </button>{#each topCategories as cat (cat.tname)}
          <button
            class={toClass(
              'rounded-md px-2 py-1 text-xs transition-colors',
              selectedCategory === cat.tname
                ? 'bg-accent/10 font-medium text-accent'
                : 'text-gray-600 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-700'
            )}
            onclick={(_e) => {
              handleSelectCategory(cat.tname);
            }}
          >
            {cat.tname} ({cat.count})
          </button>
        {/each}{#if topCategories.length < allCategories.length}
          <div class="relative" bind:this={catDropdownRef}>
            <button
              class="rounded-md px-2 py-1 text-xs text-gray-600 transition-colors hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-700"
              onclick={(e) => {
                e.stopPropagation();
                showCatDropdown = !showCatDropdown;
              }}
            >
              更多...
            </button>{#if showCatDropdown}
              <div
                class="absolute top-full left-0 z-10 mt-1 max-h-60 min-w-[180px] overflow-y-auto rounded-lg border border-gray-200 bg-white p-2 shadow-lg dark:border-gray-700 dark:bg-gray-800"
              >
                {#each restCategories as cat (cat.tname)}
                  <button
                    class={toClass(
                      'w-full rounded px-2 py-1 text-left text-xs transition-colors',
                      selectedCategory === cat.tname
                        ? 'bg-accent/10 text-accent'
                        : 'text-gray-600 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-700'
                    )}
                    onclick={(_e) => {
                      handleSelectCategory(cat.tname);
                      showCatDropdown = false;
                    }}
                  >
                    {cat.tname} ({cat.count})
                  </button>
                {/each}
              </div>
            {/if}
          </div>
        {/if}
      </div>
    {/if}{#if showOwnerFilter && allOwners.length > 0}
      <div class="h-4 w-px bg-gray-200 dark:bg-gray-700"></div>
    {/if}{#if showOwnerFilter && allOwners.length > 0}
      <div class="flex flex-wrap items-center space-x-2">
        <span class="text-xs text-gray-500 dark:text-gray-400">UP主:</span><button
          class={toClass(
            'rounded-md px-2 py-1 text-xs transition-colors',
            selectedOwner === ''
              ? 'bg-accent/10 font-medium text-accent'
              : 'text-gray-600 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-700'
          )}
          onclick={(_e) => {
            handleSelectOwner('');
          }}
        >
          全部
        </button>{#each topOwners as owner (owner.name)}
          <button
            class={toClass(
              'max-w-[120px] truncate rounded-md px-2 py-1 text-xs transition-colors',
              selectedOwner === owner.name
                ? 'bg-accent/10 font-medium text-accent'
                : 'text-gray-600 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-700'
            )}
            title={owner.name}
            onclick={(_e) => {
              handleSelectOwner(owner.name);
            }}
          >
            {owner.name} ({owner.count})
          </button>
        {/each}{#if topOwners.length < allOwners.length}
          <div class="relative" bind:this={ownerDropdownRef}>
            <button
              class="rounded-md px-2 py-1 text-xs text-gray-600 transition-colors hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-700"
              onclick={(e) => {
                e.stopPropagation();
                showOwnerDropdown = !showOwnerDropdown;
              }}
            >
              更多...
            </button>{#if showOwnerDropdown}
              <div
                class="absolute top-full left-0 z-10 mt-1 max-h-60 min-w-[180px] overflow-y-auto rounded-lg border border-gray-200 bg-white p-2 shadow-lg dark:border-gray-700 dark:bg-gray-800"
              >
                {#each restOwners as owner (owner.name)}
                  <button
                    class={toClass(
                      'w-full rounded px-2 py-1 text-left text-xs transition-colors',
                      selectedOwner === owner.name
                        ? 'bg-accent/10 text-accent'
                        : 'text-gray-600 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-700'
                    )}
                    onclick={(_e) => {
                      handleSelectOwner(owner.name);
                      showOwnerDropdown = false;
                    }}
                  >
                    {owner.name} ({owner.count})
                  </button>
                {/each}
              </div>
            {/if}
          </div>
        {/if}
      </div>
    {/if}{@render extra?.()}
  </div>
</div>
