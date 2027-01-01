<script>
  import { onMount, untrack } from 'svelte';
  import { getAvailableYears } from '~/utils/api';
  import { toClass } from '~/utils/dom';
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  let {
    initialYear = new Date().getFullYear(),
    initialKeyword = '',
    initialSearchType = 'all',
    onYearChange = undefined,
    onSearch = undefined
  } = $props();

  let searchQuery = $state(initialKeyword);
  let searchType = $state(initialSearchType);
  let showTypeDropdown = $state(false);
  let inputRef = $state.raw(null);

  const searchTypeOptions = [
    { value: 'all', label: '全部' },
    { value: 'title', label: '标题' },
    { value: 'author', label: 'UP主' },
    { value: 'tag', label: '分区' },
    { value: 'remark', label: '备注' }
  ];

  const getTypeLabel = (value) => {
    const option = searchTypeOptions.find((opt) => opt.value === value);
    return option ? option.label : '全部';
  };

  const onSearchTypeChange = (value) => {
    searchType = value;
    showTypeDropdown = false;
    if (page.url.pathname.startsWith('/search/') && searchQuery.trim()) {
      handleSearch();
    }
  };

  let selectedYear = $state(initialYear);
  let availableYears = $state([initialYear]);

  let getPlaceholder = $derived.by(() => {
    switch (searchType) {
      case 'title':
        return '视频标题/oid';
      case 'author':
        return 'UP主名称';
      case 'tag':
        return '分区名称';
      case 'remark':
        return '备注内容';
      default:
        return '输入关键词搜索';
    }
  });

  const fetchAvailableYears = async () => {
    try {
      const response = await getAvailableYears();
      if (response.data.status === 'success') {
        availableYears = response.data.data;
        if (!availableYears.includes(selectedYear)) {
          selectedYear = availableYears[0];
          onYearChange?.(selectedYear);
        }
      }
    } catch (error) {
      console.error('获取可用年份失败:', error);
    }
  };

  const handleSearch = () => {
    if (searchQuery.trim()) {
      if (page.url.pathname.startsWith('/search/')) {
        onSearch?.({ keyword: searchQuery.trim(), type: searchType });
      } else {
        void goto(`/search/${encodeURIComponent(searchQuery.trim())}?type=${searchType}`);
        searchQuery = '';
      }
    }
  };

  const watch0Source = () => initialKeyword;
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
      ((newKeyword) => {
        searchQuery = newKeyword;
      })(watch0Next)
    );
  });
  const watch1Source = () => initialYear;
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
      ((newYear) => {
        if (newYear !== selectedYear) selectedYear = newYear;
      })(watch1Next)
    );
  });
  const watch2Source = () => initialSearchType;
  let watch2Prev;
  let watch2Ready = false;
  $effect(() => {
    const watch2Next = watch2Source();
    if (!watch2Ready) {
      watch2Ready = true;
      watch2Prev = watch2Next;
      return;
    }
    if (Object.is(watch2Next, watch2Prev)) return;
    watch2Prev = watch2Next;
    untrack(() =>
      ((newType) => {
        if (newType !== searchType) searchType = newType;
      })(watch2Next)
    );
  });

  onMount(async () => {
    await fetchAvailableYears();
  });
</script>

<div class="relative mx-auto max-w-xl">
  <div class="glass-input flex h-9 w-full items-center gap-2 rounded-full pl-3">
    <svg
      class="h-4 w-4 flex-shrink-0 text-gray-400 dark:text-gray-500"
      fill="none"
      viewBox="0 0 24 24"
      stroke="currentColor"
      stroke-width="2"
    >
      <path
        stroke-linecap="round"
        stroke-linejoin="round"
        d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
      ></path>
    </svg>
    <div class="relative flex-shrink-0">
      <button
        class="flex items-center gap-1 rounded-lg px-2 py-1 text-xs font-medium whitespace-nowrap text-accent transition-colors hover:bg-accent/10"
        onclick={(_e) => {
          showTypeDropdown = !showTypeDropdown;
        }}
      >
        {getTypeLabel(searchType)}
        <svg
          class={toClass('h-3 w-3 transition-transform', { 'rotate-180': showTypeDropdown })}
          fill="none"
          viewBox="0 0 24 24"
          stroke="currentColor"
          stroke-width="2"
        >
          <path stroke-linecap="round" stroke-linejoin="round" d="M19 9l-7 7-7-7"></path>
        </svg>
      </button>{#if showTypeDropdown}
        <div class="glass-card absolute top-full left-0 z-50 mt-1 min-w-[100px] rounded-xl py-1">
          {#each searchTypeOptions as option (option.value)}
            <button
              class={toClass(
                'w-full px-3 py-2 text-left text-sm transition-colors hover:bg-accent/10',
                searchType === option.value
                  ? 'font-medium text-accent'
                  : 'text-gray-700 dark:text-gray-300'
              )}
              onclick={(_e) => {
                onSearchTypeChange(option.value);
              }}
            >
              {option.label}
            </button>
          {/each}
        </div>
      {/if}
    </div>
    <div class="h-4 w-px flex-shrink-0 bg-gray-200 dark:bg-gray-600"></div>
    <input
      class="h-full min-w-0 flex-1 border-none bg-transparent text-sm text-gray-700 placeholder-gray-400 focus:outline-none dark:text-gray-200 dark:placeholder-gray-500"
      bind:this={inputRef}
      bind:value={searchQuery}
      type="search"
      placeholder={getPlaceholder}
      onkeyup={(e, ...rest) => {
        if (e.key !== 'Enter') return;
        handleSearch(e, ...rest);
      }}
      onfocus={(_e) => {
        showTypeDropdown = false;
      }}
    />
  </div>
  {#if showTypeDropdown}
    <div
      class="fixed inset-0 z-40"
      onclick={(_e) => {
        showTypeDropdown = false;
      }}
    ></div>
  {/if}
</div>

<style>
  input[type='search']::-webkit-search-decoration,
  input[type='search']::-webkit-search-cancel-button,
  input[type='search']::-webkit-search-results-button,
  input[type='search']::-webkit-search-results-decoration {
    display: none;
  }
  input:focus {
    box-shadow: none !important;
    outline: none !important;
  }
</style>
