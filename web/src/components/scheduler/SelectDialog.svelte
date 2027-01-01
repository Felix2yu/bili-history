<script>
  import { untrack } from 'svelte';
  import { toClass } from '~/utils/dom';
  let {
    show = false,
    title,
    items = [],
    groupBy = 'tags',
    selected = null,
    multiple = false,
    showMethodFilter = false,
    searchPlaceholder = '搜索...',
    descriptionField = 'description',
    onUpdateShow = undefined,
    onSelect = undefined,
    onUpdateSelected = undefined
  } = $props();

  let searchQuery = $state('');
  let methodFilter = $state('ALL');
  let expandedGroups = $state({});
  let selectedItems = $state(multiple ? [] : null);

  const watch0Source = () => selected;
  let watch0Prev;
  let watch0Ready = false;
  $effect(() => {
    const watch0Next = watch0Source();
    if (!watch0Ready) {
      watch0Ready = true;
      watch0Prev = watch0Next;
      untrack(() =>
        ((newVal) => {
          selectedItems = multiple ? (Array.isArray(newVal) ? newVal : []) : newVal;
        })(watch0Next)
      );
      return;
    }
    if (Object.is(watch0Next, watch0Prev)) return;
    watch0Prev = watch0Next;
    untrack(() =>
      ((newVal) => {
        selectedItems = multiple ? (Array.isArray(newVal) ? newVal : []) : newVal;
      })(watch0Next)
    );
  });

  const formatTaskItem = (task) => {
    const descField = descriptionField;
    const formattedTask = {
      id: task.id || task.operationId || task.path,
      path: task.path || '',
      name: task.name || task.summary || task.path,
      description: task[descField] || task.description || task.path,
      method: task.method || 'GET',
      tags: Array.isArray(task.tags) ? task.tags : [],
      enabled: task.enabled,
      execution: task.execution || {},
      config: task.config || {},
      parent_id: task.parent_id,
      sub_tasks: task.sub_tasks || [],
      sequence_number: task.sequence_number
    };
    return formattedTask;
  };

  let filteredGroupedItems = $derived.by(() => {
    let filtered = items.map(formatTaskItem);

    if (searchQuery) {
      const query = searchQuery.toLowerCase();
      filtered = filtered.filter(
        (item) =>
          (item.name && item.name.toLowerCase().includes(query)) ||
          (item.description && item.description.toLowerCase().includes(query)) ||
          (item.path && item.path.toLowerCase().includes(query))
      );
    }

    if (showMethodFilter && methodFilter !== 'ALL') {
      filtered = filtered.filter((item) => item.method === methodFilter);
    }

    const grouped = {};
    filtered.forEach((item) => {
      if (groupBy === 'tags' && Array.isArray(item.tags) && item.tags.length > 0) {
        item.tags.forEach((tag) => {
          if (!grouped[tag]) {
            grouped[tag] = [];
          }
          grouped[tag].push(item);
        });
      } else {
        const group = item[groupBy] || '未分类';
        if (!grouped[group]) {
          grouped[group] = [];
        }
        grouped[group].push(item);
      }
    });

    return grouped;
  });

  const toggleGroup = (group) => {
    expandedGroups[group] = !expandedGroups[group];
  };

  const resetSearch = () => {
    searchQuery = '';
    methodFilter = 'ALL';
    Object.keys(filteredGroupedItems).forEach((group) => {
      expandedGroups[group] = true;
    });
  };

  const selectItem = (item) => {
    if (multiple) {
      const index = selectedItems.indexOf(item.id);
      if (index === -1) {
        selectedItems.push(item.id);
      } else {
        selectedItems.splice(index, 1);
      }
    } else {
      selectedItems = item.id;
      onUpdateShow?.(false);
    }
    onSelect?.(item);
    onUpdateSelected?.(selectedItems);
  };

  const isSelected = (item) => {
    if (multiple) {
      return selectedItems.includes(item.id);
    }
    return selectedItems === item.id;
  };

  const watch1Source = () => show;
  let watch1Prev;
  let watch1Ready = false;
  $effect(() => {
    const watch1Next = watch1Source();
    if (!watch1Ready) {
      watch1Ready = true;
      watch1Prev = watch1Next;
      return;
    }
    if (Object.is(watch1Next, watch1Prev)) return;
    watch1Prev = watch1Next;
    untrack(() =>
      ((newVal) => {
        if (newVal) {
          resetSearch();
        }
      })(watch1Next)
    );
  });
</script>

{#if show}
  <div class="fixed inset-0 z-[10000] flex items-center justify-center">
    <div
      class="absolute inset-0 bg-black/50"
      onclick={(_e) => {
        onUpdateShow?.(false);
      }}
    ></div>
    <div
      class="relative flex max-h-[80vh] w-[90%] max-w-lg flex-col overflow-hidden rounded-xl bg-white shadow-2xl dark:bg-gray-800"
    >
      <div
        class="flex flex-shrink-0 items-center justify-between border-b border-gray-100 px-4 py-3 dark:border-gray-700"
      >
        <span class="text-sm font-medium text-gray-900 dark:text-gray-100">{title}</span><button
          class="rounded-lg p-1 transition-colors hover:bg-gray-100 dark:hover:bg-gray-700"
          onclick={(_e) => {
            onUpdateShow?.(false);
          }}
        >
          <svg
            class="h-4 w-4 text-gray-500 dark:text-gray-400"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M6 18L18 6M6 6l12 12"
            ></path>
          </svg>
        </button>
      </div>
      <div class="flex flex-1 flex-col overflow-hidden p-4">
        <div class="mb-4 flex flex-shrink-0 items-center space-x-2">
          <div class="relative flex-1">
            <input
              class="w-full rounded-md border border-gray-300 bg-white py-1.5 pr-3 pl-8 text-sm text-gray-900 focus:border-accent focus:ring-1 focus:ring-accent focus:outline-none dark:border-gray-600 dark:bg-gray-800 dark:text-gray-200"
              bind:value={searchQuery}
              type="text"
              placeholder={searchPlaceholder}
            /><svg
              class="absolute top-2 left-2.5 h-4 w-4 text-gray-400"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
              ></path>
            </svg>{#if searchQuery}
              <button
                class="absolute top-2 right-2 text-gray-400 hover:text-gray-600 dark:text-gray-500 dark:hover:text-gray-300"
                onclick={(e, ...rest) => {
                  resetSearch(e, ...rest);
                }}
              >
                <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M6 18L18 6M6 6l12 12"
                  ></path>
                </svg>
              </button>
            {/if}
          </div>
          {#if showMethodFilter}
            <select
              class="rounded-md border border-gray-300 bg-white py-1.5 pr-8 pl-2 text-sm text-gray-900 focus:border-accent focus:ring-1 focus:ring-accent focus:outline-none dark:border-gray-600 dark:bg-gray-800 dark:text-gray-200"
              bind:value={methodFilter}
            >
              <option value="ALL">全部</option><option value="GET">GET</option><option value="POST">
                POST
              </option><option value="PUT">PUT</option><option value="DELETE">DELETE</option>
            </select>
          {/if}
        </div>
        <div class="custom-scrollbar flex-1 overflow-y-auto pr-2">
          {#each Object.entries(filteredGroupedItems) as [group, groupItems] (group)}
            <div class="mb-4">
              <div
                class="mb-2 flex cursor-pointer items-center justify-between rounded-lg bg-gray-100 p-2 hover:bg-gray-200 dark:bg-gray-800 dark:hover:bg-gray-700"
                onclick={(_e) => {
                  toggleGroup(group);
                }}
              >
                <div class="flex items-center space-x-2">
                  <span class="text-sm font-medium text-gray-800 dark:text-gray-100">
                    {group || '未分类'}
                  </span><span class="text-xs text-gray-600 dark:text-gray-400">
                    ({groupItems.length}个)
                  </span>
                </div>
                <svg
                  class={toClass(
                    'h-4 w-4 transform text-gray-600 transition-transform duration-200',
                    { 'rotate-90': expandedGroups[group] }
                  )}
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M9 5l7 7-7 7"
                  ></path>
                </svg>
              </div>
              <div
                style:display={expandedGroups[group] ? undefined : 'none'}
                class="space-y-1 border-l-2 border-gray-100 pl-2 dark:border-gray-700"
              >
                {#each groupItems as item (item.id)}
                  <div
                    class={toClass(
                      'cursor-pointer rounded-md p-2 transition-colors hover:bg-gray-50 dark:hover:bg-gray-700',
                      { 'bg-accent/10 hover:bg-accent/20': isSelected(item) }
                    )}
                    onclick={(_e) => {
                      selectItem(item);
                    }}
                  >
                    <div class="flex items-start justify-between">
                      <div class="flex-1">
                        <div class="text-sm font-medium text-gray-900 dark:text-gray-100">
                          {item.name || ''}
                        </div>
                        <div class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
                          {item.description || ''}
                        </div>
                      </div>
                      {#if item.method}
                        <div class="ml-3">
                          <span
                            class={toClass('rounded-full px-2 py-0.5 text-xs font-medium', {
                              'bg-blue-100 text-blue-800': item.method === 'GET',
                              'bg-green-100 text-green-800': item.method === 'POST',
                              'bg-yellow-100 text-yellow-800': item.method === 'PUT',
                              'bg-red-100 text-red-800': item.method === 'DELETE'
                            })}
                          >
                            {item.method}
                          </span>
                        </div>
                      {/if}
                    </div>
                  </div>
                {/each}
              </div>
            </div>
          {/each}
        </div>
      </div>
    </div>
  </div>
{/if}

<style>
  .fade-enter-active,
  .fade-leave-active {
    transition: opacity 0.2s ease;
  }

  .fade-enter-from,
  .fade-leave-to {
    opacity: 0;
  }

  .custom-scrollbar {
    scrollbar-width: thin;
    scrollbar-color: var(--accent) #f3f4f6;
  }

  .custom-scrollbar::-webkit-scrollbar {
    width: 4px;
  }

  .custom-scrollbar::-webkit-scrollbar-track {
    background: #f3f4f6;
    border-radius: 2px;
  }

  .custom-scrollbar::-webkit-scrollbar-thumb {
    background-color: var(--accent);
    border-radius: 2px;
  }
</style>
