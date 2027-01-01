<script>
  import { onMount, untrack } from 'svelte';
  import { showNotify } from '~/lib/vant-shim.svelte';
  import VanPopup from '~/lib/VantPopup.svelte';
  import { toClass, toStyle } from '~/utils/dom';
  let {
    business = '',
    businessLabel = '',
    date = '',
    category = '',
    total: _total = 0,
    pageSize: _pageSize = 30,
    onUpdateBusiness = undefined,
    onUpdateBusinessLabel = undefined,
    onUpdateDate = undefined,
    onUpdateCategory = undefined,
    onUpdateCategoryType = undefined,
    onUpdatePage = undefined
  } = $props();

  // 底部弹出筛选栏的显示状态
  let showFilterPopup = $state(false);

  // 供父组件控制的弹窗开关
  const openFilterPopup = () => {
    showFilterPopup = true;
  };

  const closeFilterPopup = () => {
    showFilterPopup = false;
  };

  // 活跃筛选数量
  let activeFilterCount = $derived.by(() => {
    let count = 0;
    if (business) count++;
    if (date) count++;
    if (category) count++;
    return count;
  });

  // 清除全部筛选
  const clearAllFilters = () => {
    if (business) clearBusiness();
    if (date) clearDate();
    if (category) clearCategory();
  };

  // 日期选择相关
  let startDate = $state('');
  let endDate = $state('');

  // 视频分区选择相关
  let videoCategories = $state([]);
  let activeMainCategory = $state(0);

  // 获取视频分类
  const fetchVideoCategories = async () => {
    try {
      const { getVideoCategories } = await import('~/utils/api');
      const response = await getVideoCategories();
      if (response.data.status === 'success') {
        videoCategories = response.data.data.map((category) => ({
          text: category.name,
          type: 'main',
          children: category.sub_categories.map((sub) => ({
            text: sub.name,
            id: sub.tid,
            type: 'sub'
          }))
        }));
      }
    } catch (error) {
      console.error('获取视频分类失败:', error);
    }
  };

  // 选择视频分区
  const selectVideoCategory = (item) => {
    const isMainName = videoCategories.some(
      (cat) => cat.text === item.text && item.type === 'main'
    );

    let categoryText = '';
    let categoryType = ''; // main 或 sub
    if (item.type === 'main' || (item.type === 'sub' && isMainName)) {
      categoryText = item.text;
      categoryType = 'main';
    } else if (item.type === 'sub') {
      categoryText = item.text;
      categoryType = 'sub';
    }

    onUpdateCategory?.(categoryText);
    onUpdateCategoryType?.(categoryType);
    onUpdatePage?.(1);

    showNotify({
      type: 'success',
      message: `已筛选分区: ${categoryText || '全部'}`,
      duration: 1000
    });
  };

  // 监听日期属性变化，解析为开始和结束日期
  const watch0Source = () => date;
  let watch0Prev;
  let watch0Ready = false;
  $effect(() => {
    const watch0Next = watch0Source();
    if (!watch0Ready) {
      watch0Ready = true;
      watch0Prev = watch0Next;
      untrack(() =>
        ((newDate) => {
          if (newDate) {
            const dates = newDate.split(' 至 ');
            if (dates.length === 2) {
              startDate = formatDateForInput(dates[0]);
              endDate = formatDateForInput(dates[1]);
            }
          } else {
            startDate = '';
            endDate = '';
          }
        })(watch0Next)
      );
      return;
    }
    if (Object.is(watch0Next, watch0Prev)) return;
    watch0Prev = watch0Next;
    untrack(() =>
      ((newDate) => {
        if (newDate) {
          const dates = newDate.split(' 至 ');
          if (dates.length === 2) {
            startDate = formatDateForInput(dates[0]);
            endDate = formatDateForInput(dates[1]);
          }
        } else {
          startDate = '';
          endDate = '';
        }
      })(watch0Next)
    );
  });

  // 格式化日期为输入框格式 (YYYY-MM-DD)
  const formatDateForInput = (dateStr) => {
    try {
      const parts = dateStr.split('/');
      if (parts.length === 3) {
        return `${parts[0]}-${parts[1].padStart(2, '0')}-${parts[2].padStart(2, '0')}`;
      }
      return '';
    } catch {
      return '';
    }
  };

  // 格式化日期为显示格式 (YYYY-MM-DD)
  const formatDateForDisplay = (dateStr) => {
    try {
      const date = new Date(dateStr);
      if (isNaN(date.getTime())) return '';
      const pad = (n) => String(n).padStart(2, '0');
      return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
    } catch (e) {
      console.error('日期格式化错误:', e);
      return '';
    }
  };

  // 业务类型映射表
  const businessTypeMap = {
    '': '全部'
  };

  // 从弹出窗口选择业务类型
  const selectBusinessFromPopup = (type) => {
    onUpdateBusiness?.(type);
    onUpdateBusinessLabel?.(businessTypeMap[type]);
    onUpdatePage?.(1);

    showNotify({
      type: 'success',
      message: `已切换到${businessTypeMap[type]}`,
      duration: 1000
    });
  };

  // 应用日期筛选
  const applyDateFilter = () => {
    if (startDate && endDate) {
      const formattedStartDate = formatDateForDisplay(startDate);
      const formattedEndDate = formatDateForDisplay(endDate);

      if (formattedStartDate && formattedEndDate) {
        const dateRange = `${formattedStartDate} 至 ${formattedEndDate}`;
        onUpdateDate?.(dateRange);
        onUpdatePage?.(1);

        showNotify({
          type: 'success',
          message: `已筛选日期: ${dateRange}`,
          duration: 1000
        });
      } else {
        showNotify({
          type: 'warning',
          message: '日期格式无效',
          duration: 2000
        });
      }
    } else if (!startDate && !endDate) {
      onUpdateDate?.('');
      onUpdatePage?.(1);
    } else {
      showNotify({
        type: 'warning',
        message: '请同时设置开始和结束日期',
        duration: 2000
      });
    }
  };

  // 处理日期变化
  const onDateChange = () => {
    applyDateFilter();
  };

  // 清除分区
  const clearCategory = () => {
    onUpdateCategory?.('');
    onUpdatePage?.(1);

    showNotify({
      type: 'success',
      message: '已清除分区筛选',
      duration: 1000
    });
  };

  // 清除日期
  const clearDate = () => {
    onUpdateDate?.('');
    onUpdatePage?.(1);

    showNotify({
      type: 'success',
      message: '已清除日期筛选',
      duration: 1000
    });
  };

  // 清除业务类型
  const clearBusiness = () => {
    onUpdateBusiness?.('');
    onUpdateBusinessLabel?.('');
    onUpdatePage?.(1);

    showNotify({
      type: 'success',
      message: '已清除业务类型筛选',
      duration: 1000
    });
  };

  // 组件挂载时获取视频分类
  onMount(() => {
    fetchVideoCategories();
  });

  // 暴露控制方法，便于导航栏触发筛选面板
  export { openFilterPopup, closeFilterPopup };
</script>

<div class="relative">
  <VanPopup
    style={toStyle({ height: '80%', maxHeight: '640px' })}
    class="flex flex-col overflow-hidden"
    show={showFilterPopup}
    onUpdateShow={(v) => (showFilterPopup = v)}
    position="bottom"
    round
    z-index={2000}
    get-container="body"
    teleport="body"
  >
    <div
      class="sticky top-0 z-10 flex shrink-0 items-center justify-between border-b border-gray-100/80 bg-white/95 px-5 py-3.5 backdrop-blur-sm dark:border-gray-800/80 dark:bg-gray-900/95"
    >
      <div class="flex items-center gap-2">
        <div class="h-4 w-1 rounded-full bg-accent"></div>
        <span class="text-sm font-semibold text-gray-800 dark:text-gray-100">
          高级筛选
        </span>{#if activeFilterCount > 0}
          <span
            class="inline-flex h-[18px] min-w-[18px] items-center justify-center rounded-full bg-accent px-1 text-[0.625rem] font-bold text-white"
          >
            {activeFilterCount}
          </span>
        {/if}
      </div>
      <button
        class="flex h-8 w-8 items-center justify-center rounded-full bg-gray-100/80 transition-colors duration-200 hover:bg-gray-200 active:scale-95 dark:bg-gray-800/80 dark:hover:bg-gray-700"
        onclick={(e, ...rest) => {
          closeFilterPopup(e, ...rest);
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
    <div class="w-full flex-1 overflow-y-auto px-5 py-4">
      {#if activeFilterCount > 0}
        <div class="mb-4 animate-fade-in">
          <div class="mb-2 flex items-center justify-between">
            <span class="text-[0.6875rem] font-medium text-gray-500 dark:text-gray-400">
              当前筛选
            </span><button
              class="text-[0.6875rem] font-medium text-accent transition-all duration-200 hover:text-accent/80 active:scale-95"
              onclick={(e, ...rest) => {
                clearAllFilters(e, ...rest);
              }}
            >
              清除全部
            </button>
          </div>
          <div class="flex flex-wrap gap-1.5">
            {#if business}
              <span
                class="inline-flex cursor-pointer items-center gap-1 rounded-full bg-accent/8 px-2.5 py-1 text-[0.6875rem] font-medium text-accent transition-colors duration-200 hover:bg-accent/15 active:scale-95 dark:bg-accent/15 dark:hover:bg-accent/25"
                onclick={(e, ...rest) => {
                  clearBusiness(e, ...rest);
                }}
              >
                {businessLabel || '条目类型'}
                <svg
                  class="h-3 w-3 opacity-60"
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
              </span>
            {/if}{#if date}
              <span
                class="inline-flex cursor-pointer items-center gap-1 rounded-full bg-accent/8 px-2.5 py-1 text-[0.6875rem] font-medium text-accent transition-colors duration-200 hover:bg-accent/15 active:scale-95 dark:bg-accent/15 dark:hover:bg-accent/25"
                onclick={(e, ...rest) => {
                  clearDate(e, ...rest);
                }}
              >
                日期区间 <svg
                  class="h-3 w-3 opacity-60"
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
              </span>
            {/if}{#if category}
              <span
                class="inline-flex cursor-pointer items-center gap-1 rounded-full bg-accent/8 px-2.5 py-1 text-[0.6875rem] font-medium text-accent transition-colors duration-200 hover:bg-accent/15 active:scale-95 dark:bg-accent/15 dark:hover:bg-accent/25"
                onclick={(e, ...rest) => {
                  clearCategory(e, ...rest);
                }}
              >
                {category}
                <svg
                  class="h-3 w-3 opacity-60"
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
              </span>
            {/if}
          </div>
        </div>
      {/if}
      <div class="mb-5">
        <div class="mb-2.5 flex items-center justify-between">
          <h4
            class="flex items-center gap-1.5 text-[0.8125rem] font-semibold text-gray-800 dark:text-gray-200"
          >
            <svg
              class="h-3.5 w-3.5 text-accent"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M7 7h.01M7 3h5c.512 0 1.024.195 1.414.586l7 7a2 2 0 010 2.828l-7 7a2 2 0 01-2.828 0l-7-7A2 2 0 013 12V7a4 4 0 014-4z"
              ></path>
            </svg> 条目类型
          </h4>
          {#if business}
            <button
              class="text-[0.6875rem] font-medium text-accent transition-all duration-200 active:scale-95"
              onclick={(e, ...rest) => {
                clearBusiness(e, ...rest);
              }}
            >
              重置
            </button>
          {/if}
        </div>
        <div class="flex flex-wrap gap-2">
          {#each Object.entries(businessTypeMap) as [type, label] (type)}
            <div
              class={toClass(
                'flex cursor-pointer items-center justify-center rounded-full border px-3.5 py-1.5 transition-all duration-200 active:scale-95',
                business === type
                  ? 'border-accent bg-accent text-white shadow-sm shadow-accent/20'
                  : 'border-gray-200/60 bg-white/50 text-gray-600 hover:border-gray-300 hover:bg-white/80 dark:border-gray-700/60 dark:bg-gray-800/50 dark:text-gray-400 dark:hover:border-gray-600 dark:hover:bg-gray-700/50'
              )}
              onclick={(_e) => {
                selectBusinessFromPopup(type);
              }}
            >
              <span class="text-[0.75rem] font-medium">{label}</span>
            </div>
          {/each}
        </div>
      </div>
      <div class="mb-5 h-px bg-gray-100 dark:bg-gray-800/80"></div>
      <div class="mb-5">
        <div class="mb-2.5 flex items-center justify-between">
          <h4
            class="flex items-center gap-1.5 text-[0.8125rem] font-semibold text-gray-800 dark:text-gray-200"
          >
            <svg
              class="h-3.5 w-3.5 text-accent"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"
              ></path>
            </svg> 日期区间
          </h4>
          {#if date}
            <button
              class="text-[0.6875rem] font-medium text-accent transition-all duration-200 active:scale-95"
              onclick={(e, ...rest) => {
                clearDate(e, ...rest);
              }}
            >
              重置
            </button>
          {/if}
        </div>
        <div class="flex items-center gap-2">
          <div class="flex-1">
            <label class="mb-1 block pl-1 text-[0.625rem] text-gray-500 dark:text-gray-400">
              开始日期
            </label><input
              class="w-full cursor-pointer rounded-xl border border-gray-200/60 bg-white/50 px-3 py-2 text-[0.75rem] text-gray-800 backdrop-blur-sm transition-all duration-200 focus:border-accent focus:ring-2 focus:ring-accent/30 focus:outline-none dark:border-gray-700/60 dark:bg-gray-800/50 dark:text-gray-200"
              bind:value={startDate}
              type="date"
              max={endDate || undefined}
              onchange={(e, ...rest) => {
                onDateChange(e, ...rest);
              }}
            />
          </div>
          <div class="mt-5 flex-none">
            <span class="text-[0.75rem] font-semibold text-accent/60">至</span>
          </div>
          <div class="flex-1">
            <label class="mb-1 block pl-1 text-[0.625rem] text-gray-500 dark:text-gray-400">
              结束日期
            </label><input
              class="w-full cursor-pointer rounded-xl border border-gray-200/60 bg-white/50 px-3 py-2 text-[0.75rem] text-gray-800 backdrop-blur-sm transition-all duration-200 focus:border-accent focus:ring-2 focus:ring-accent/30 focus:outline-none dark:border-gray-700/60 dark:bg-gray-800/50 dark:text-gray-200"
              bind:value={endDate}
              type="date"
              min={startDate || undefined}
              onchange={(e, ...rest) => {
                onDateChange(e, ...rest);
              }}
            />
          </div>
        </div>
      </div>
      <div class="mb-5 h-px bg-gray-100 dark:bg-gray-800/80"></div>
      <div class="pb-4">
        <div class="mb-2.5 flex items-center justify-between">
          <h4
            class="flex items-center gap-1.5 text-[0.8125rem] font-semibold text-gray-800 dark:text-gray-200"
          >
            <svg
              class="h-3.5 w-3.5 text-accent"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10"
              ></path>
            </svg> 视频分区
          </h4>
          {#if category}
            <button
              class="text-[0.6875rem] font-medium text-accent transition-all duration-200 active:scale-95"
              onclick={(e, ...rest) => {
                clearCategory(e, ...rest);
              }}
            >
              重置
            </button>
          {/if}
        </div>
        <div
          class="overflow-hidden rounded-2xl border border-gray-200/60 bg-white/50 shadow-sm backdrop-blur-sm dark:border-gray-700/60 dark:bg-gray-800/50"
        >
          <div class="flex h-[200px] flex-row md:h-[240px]">
            <div
              class="w-2/5 scrollbar-thin overflow-y-auto border-r border-gray-100/80 bg-gray-50/50 dark:border-gray-800/60 dark:bg-gray-800/30"
            >
              {#each videoCategories as categoryItem, index (categoryItem.text)}
                <div
                  class={toClass(
                    'relative cursor-pointer truncate px-3 py-2.5 text-[0.75rem] transition-all duration-200',
                    activeMainCategory === index
                      ? 'bg-white font-medium text-accent shadow-sm dark:bg-gray-900'
                      : 'text-gray-600 hover:bg-white/50 hover:text-gray-900 dark:text-gray-400 dark:hover:bg-gray-700/30 dark:hover:text-gray-200'
                  )}
                  onclick={(_e) => {
                    activeMainCategory = index;
                  }}
                >
                  {#if activeMainCategory === index}
                    <div
                      class="absolute top-1 bottom-1 left-0 w-[3px] rounded-r-full bg-accent"
                    ></div>
                  {/if}<span class="block truncate pl-1">{categoryItem.text}</span>
                </div>
              {/each}
            </div>
            <div class="w-3/5 scrollbar-thin overflow-y-auto p-2.5 pl-3">
              <div class="grid grid-cols-2 gap-1.5">
                <div
                  class={toClass(
                    'cursor-pointer truncate rounded-full border px-2 py-1.5 text-center text-[0.6875rem] transition-all duration-200 active:scale-95',
                    category === videoCategories[activeMainCategory]?.text
                      ? 'border-accent bg-accent font-medium text-white shadow-sm shadow-accent/20'
                      : 'border-gray-200/60 bg-white/50 text-gray-700 hover:border-gray-300 hover:bg-white/80 dark:border-gray-700/60 dark:bg-gray-800/50 dark:text-gray-300 dark:hover:border-gray-600 dark:hover:bg-gray-700/50'
                  )}
                  onclick={(_e) => {
                    selectVideoCategory({
                      text: videoCategories[activeMainCategory]?.text,
                      type: 'main'
                    });
                  }}
                >
                  全部 {videoCategories[activeMainCategory]?.text || '频道'}
                </div>
                {#each videoCategories[activeMainCategory]?.children as subCategory (subCategory.id)}
                  <div
                    class={toClass(
                      'cursor-pointer truncate rounded-full border px-2 py-1.5 text-center text-[0.6875rem] transition-all duration-200 active:scale-95',
                      category === subCategory.text
                        ? 'border-accent bg-accent font-medium text-white shadow-sm shadow-accent/20'
                        : 'border-gray-200/60 bg-white/50 text-gray-700 hover:border-gray-300 hover:bg-white/80 dark:border-gray-700/60 dark:bg-gray-800/50 dark:text-gray-300 dark:hover:border-gray-600 dark:hover:bg-gray-700/50'
                    )}
                    onclick={(_e) => {
                      selectVideoCategory(subCategory);
                    }}
                  >
                    {subCategory.text}
                  </div>
                {/each}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </VanPopup>
</div>

<style>
  /* 确保日期输入框在移动设备上正常工作 */
  input[type='date'] {
    -webkit-appearance: none;
    appearance: none;
    position: relative;
  }

  input[type='date']::-webkit-calendar-picker-indicator {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    width: 100%;
    height: 100%;
    opacity: 0;
    cursor: pointer;
  }

  /* 自定义滚动条 */
  .scrollbar-thin::-webkit-scrollbar {
    width: 4px;
  }

  .scrollbar-thin::-webkit-scrollbar-track {
    background: transparent;
  }

  .scrollbar-thin::-webkit-scrollbar-thumb {
    background: rgba(0, 0, 0, 0.1);
    border-radius: 2px;
  }

  .dark .scrollbar-thin::-webkit-scrollbar-thumb {
    background: rgba(255, 255, 255, 0.1);
  }
</style>
