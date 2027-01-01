<script>
  import { onDestroy, onMount, tick, untrack } from 'svelte';
  import Navbar from '../Navbar.svelte';
  import HistoryContent from '../HistoryContent.svelte';
  import DatePagination from '../DatePagination.svelte';
  import Settings from '../Settings.svelte';
  import Remarks from './Remarks.svelte';
  import { getHistoryDates } from '~/utils/api';
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  let { defaultShowRemarks = false } = $props();

  let currentContent = $state('history');

  function todayStr() {
    const now = new Date();
    return `${now.getFullYear()}${String(now.getMonth() + 1).padStart(2, '0')}${String(now.getDate()).padStart(2, '0')}`;
  }

  let currentDate = $state(page.params.date || todayStr());
  let selectedYear = $state(new Date().getFullYear());
  let show = $state(false);
  let showBottom = $state(false);
  let date = $state('');
  let total = $state(0);
  let recordCount = $state(0);
  let category = $state('');
  let categoryType = $state('');
  let layout = $state(localStorage.getItem('defaultLayout') || 'grid');
  let isBatchMode = $state(false);
  let showRemarks = $state(defaultShowRemarks);
  let business = $state('');
  let businessLabel = $state('');
  let availableDates = $state([]);

  let historyContentRef = $state.raw(null);

  const refreshData = async () => {
    try {
      if (historyContentRef?.fetchHistoryByDateRange) {
        await historyContentRef.fetchHistoryByDateRange();
      }
      loadAvailableDates();
    } catch (error) {
      console.error('刷新数据失败:', error);
    }
  };

  const loadAvailableDates = async () => {
    try {
      const res = await getHistoryDates();
      if (res.data && res.data.status === 'success') {
        availableDates = res.data.data || [];
      }
    } catch (e) {
      console.error('加载日期列表失败:', e);
    }
  };

  const handleDateChange = (newDate) => {
    void goto(`/date/${newDate}`);
  };

  const watch0Source = () => page.url.pathname;
  let watch0Prev;
  let watch0Ready = false;
  $effect(() => {
    const watch0Next = watch0Source();
    if (!watch0Ready) {
      watch0Ready = true;
      watch0Prev = watch0Next;
      untrack(() =>
        ((path) => {
          if (path === '/settings') {
            currentContent = 'settings';
            showRemarks = false;
          } else if (path === '/remarks') {
            currentContent = 'history';
            showRemarks = true;
          } else {
            currentContent = 'history';
            showRemarks = false;
          }
        })(watch0Next)
      );
      return;
    }
    if (Object.is(watch0Next, watch0Prev)) return;
    watch0Prev = watch0Next;
    untrack(() =>
      ((path) => {
        if (path === '/settings') {
          currentContent = 'settings';
          showRemarks = false;
        } else if (path === '/remarks') {
          currentContent = 'history';
          showRemarks = true;
        } else {
          currentContent = 'history';
          showRemarks = false;
        }
      })(watch0Next)
    );
  });

  const watch1Source = () => [page.params.date, page.url.pathname];
  let watch1Prev;
  let watch1Ready = false;
  $effect(() => {
    const watch1Next = watch1Source();
    if (!watch1Ready) {
      watch1Ready = true;
      watch1Prev = watch1Next;
      untrack(() =>
        (([newDate, path], [, oldPath]) => {
          if (path === '/') {
            const today = todayStr();
            if (currentDate !== today) {
              currentDate = today;
              void goto(`/date/${today}`, { replaceState: true });
              return;
            }
          } else if (newDate && newDate !== currentDate) {
            currentDate = newDate;
          }

          // 路由变化时由 HistoryContent 的 watch(currentDate) 触发刷新
          // 仅在组件已挂载后且非首次加载时手动刷新
          if (historyContentRef?.fetchHistoryByDateRange && oldPath !== undefined) {
            void tick().then(() => {
              historyContentRef?.fetchHistoryByDateRange();
            });
          }
        })(watch1Next, [])
      );
      return;
    }
    const watch1Old = watch1Prev;
    watch1Prev = watch1Next;
    untrack(() =>
      (([newDate, path], [, oldPath]) => {
        if (path === '/') {
          const today = todayStr();
          if (currentDate !== today) {
            currentDate = today;
            void goto(`/date/${today}`, { replaceState: true });
            return;
          }
        } else if (newDate && newDate !== currentDate) {
          currentDate = newDate;
        }

        // 路由变化时由 HistoryContent 的 watch(currentDate) 触发刷新
        // 仅在组件已挂载后且非首次加载时手动刷新
        if (historyContentRef?.fetchHistoryByDateRange && oldPath !== undefined) {
          void tick().then(() => {
            historyContentRef?.fetchHistoryByDateRange();
          });
        }
      })(watch1Next, watch1Old)
    );
  });

  onMount(() => {
    if (defaultShowRemarks || page.url.pathname === '/remarks') {
      showRemarks = true;
    }
    loadAvailableDates();
    window.addEventListener('layout-setting-changed', handleLayoutSettingChanged);
  });

  onDestroy(() => {
    window.removeEventListener('layout-setting-changed', handleLayoutSettingChanged);
  });

  const handleLayoutSettingChanged = (event) => {
    if (event.detail && typeof event.detail.layout === 'string') {
      layout = event.detail.layout;
    }
  };

  const watch2Source = () => layout;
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
      ((newLayout) => {
        localStorage.setItem('defaultLayout', newLayout);
        try {
          window.dispatchEvent(
            new CustomEvent('layout-changed', { detail: { layout: newLayout } })
          );
        } catch (error) {
          console.error('触发布局变更事件失败:', error);
        }
      })(watch2Next)
    );
  });
</script>

<div class="relative min-h-screen overflow-hidden">
  <div class="pointer-events-none absolute inset-0 overflow-hidden">
    <div class="absolute -top-32 -right-20 h-96 w-96 rounded-full bg-accent/5 blur-3xl"></div>
    <div class="absolute top-1/4 -left-32 h-80 w-80 rounded-full bg-accent/3 blur-3xl"></div>
  </div>
  <div class="relative z-10">
    {#if currentContent === 'history' && !showRemarks}
      <Navbar
        {date}
        {category}
        {business}
        {businessLabel}
        {total}
        {layout}
        {isBatchMode}
        {showRemarks}
        onUpdateDate={(v) => (date = v)}
        onUpdateCategory={(v) => (category = v)}
        onUpdateBusiness={(v) => (business = v)}
        onUpdateBusinessLabel={(v) => (businessLabel = v)}
        onRefreshData={(e, ...rest) => {
          refreshData(e, ...rest);
        }}
        onClickDate={(_e) => {
          show = true;
        }}
        onChangeLayout={(e) => {
          layout = e;
        }}
        onToggleBatchMode={(_e) => {
          isBatchMode = !isBatchMode;
        }}
        onToggleRemarks={(_e) => {
          showRemarks = !showRemarks;
        }}
      />
    {/if}{#if currentContent === 'history' && !showRemarks}
      <div
        class="mx-auto max-w-[1800px] px-3 py-4 transition-all duration-300 ease-in-out sm:px-4 md:py-6 lg:px-8"
      >
        <div
          class="relative overflow-hidden rounded-2xl border border-gray-100 bg-white/70 shadow-sm backdrop-blur-md dark:border-gray-700/50 dark:bg-gray-800/60"
        >
          <div class="absolute inset-0 bg-accent/[0.03]"></div>
          <div
            class="absolute -top-10 -right-10 h-40 w-40 rounded-full bg-accent/10 blur-2xl"
          ></div>
          <div
            class="absolute -bottom-10 -left-10 h-32 w-32 rounded-full bg-accent/5 blur-2xl"
          ></div>
          <div class="relative p-3 md:p-4">
            <div class="flex items-center justify-between gap-2 md:gap-4">
              <div class="flex min-w-0 items-center gap-2 md:gap-3">
                <div
                  class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-accent shadow-md shadow-accent/20 md:h-10 md:w-10"
                >
                  <svg
                    class="h-4 w-4 text-white md:h-5 md:w-5"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"
                    ></path>
                  </svg>
                </div>
                <div class="min-w-0">
                  <div
                    class="text-[0.625rem] font-medium tracking-wider text-gray-500 uppercase md:text-xs dark:text-gray-400"
                  >
                    今日浏览
                  </div>
                  <div class="truncate text-sm font-bold text-gray-900 md:text-lg dark:text-white">
                    {currentDate.slice(0, 4)}年{Number(currentDate.slice(4, 6))}月{Number(
                      currentDate.slice(6, 8)
                    )}日
                  </div>
                </div>
              </div>
              <DatePagination
                {currentDate}
                {availableDates}
                {recordCount}
                compact={true}
                onDateChange={(e, ...rest) => {
                  handleDateChange(e, ...rest);
                }}
              />
              <div class="flex shrink-0 items-center gap-3 md:gap-4">
                <div class="text-right">
                  <div class="text-[0.625rem] text-gray-500 md:text-xs dark:text-gray-400">
                    当前筛选
                  </div>
                  <div class="text-sm font-bold text-accent md:text-base">
                    {total}
                    <span
                      class="text-[0.625rem] font-normal text-gray-500 md:text-xs dark:text-gray-400"
                    >
                      条
                    </span>
                  </div>
                </div>
                <div class="hidden h-8 w-px bg-gray-200 md:block dark:bg-gray-700/50"></div>
                <div class="hidden text-right md:block">
                  <div class="text-[0.625rem] text-gray-500 md:text-xs dark:text-gray-400">
                    今日总计
                  </div>
                  <div class="text-sm font-bold text-gray-900 md:text-base dark:text-white">
                    {recordCount}
                    <span
                      class="text-[0.625rem] font-normal text-gray-500 md:text-xs dark:text-gray-400"
                    >
                      条
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    {/if}
    <div class="mx-auto max-w-[1800px] px-3 pb-6 sm:px-4 md:pb-8 lg:px-8">
      <div class="transition-all duration-300 ease-in-out">
        <div>
          {#if currentContent === 'history' && !showRemarks}
            <HistoryContent
              bind:this={historyContentRef}
              {show}
              {showBottom}
              {selectedYear}
              {currentDate}
              page={1}
              pageSize={30}
              {layout}
              {date}
              {category}
              {categoryType}
              {business}
              {isBatchMode}
              onUpdateShow={(v) => (show = v)}
              onUpdateTotalPages={() => {}}
              onUpdateTotal={(e) => {
                total = e;
              }}
              onUpdateRecordCount={(e) => {
                recordCount = e;
              }}
              onUpdateDate={(e) => {
                date = e;
              }}
              onUpdateCategoryType={(e) => {
                categoryType = e;
              }}
            />
          {:else if showRemarks}
            <Remarks />
          {:else if currentContent === 'settings'}
            <Settings />
          {/if}
        </div>
      </div>
    </div>
  </div>
</div>

<style>
  @keyframes bounce-x {
    0%,
    100% {
      transform: translateX(0);
    }
    50% {
      transform: translateX(4px);
    }
  }
  .animate-bounce-x {
    animation: bounce-x 1.5s infinite;
  }
</style>
