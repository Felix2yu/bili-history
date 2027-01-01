<script>
  import { onMount, untrack } from 'svelte';
  import { getWeeklyReport, getMonthlyReport } from '~/utils/api';
  import { formatDurationShort } from '~/utils/format';
  import ReportSummary from '~/components/ReportSummary.svelte';
  import ReportVideoCard from '~/components/ReportVideoCard.svelte';
  import AnimatedAnalytics from '~/components/page/AnimatedAnalytics.svelte';
  import { toClass } from '~/utils/dom';
  import { page } from '$app/state';
  import VantLoading from '~/lib/VantLoading.svelte';
  const tabs = [
    { key: 'yearly', label: '年度', desc: '全年观看数据总览与分析' },
    { key: 'monthly', label: '月度', desc: '按月查看观看记录与统计' },
    { key: 'weekly', label: '周度', desc: '按周查看观看记录与统计' }
  ];

  // 如果有 query 参数，直接跳过选择弹窗
  const hasInitialTab = !!page.url.searchParams.get('tab');
  let showSelector = $state(!hasInitialTab);
  let activeTab = $state(
    hasInitialTab
      ? page.url.searchParams.get('tab') === 'monthly'
        ? 'monthly'
        : page.url.searchParams.get('tab') === 'weekly'
          ? 'weekly'
          : 'yearly'
      : ''
  );
  let currentYear = $state(new Date().getFullYear());
  let currentWeek = $state(getCurrentWeek());
  let currentMonth = $state(new Date().getMonth() + 1);
  let reportData = $state(null);
  let loading = $state(false);
  let error = $state(null);

  // ISO 8601 周计算：周一开始，周日结束
  function getCurrentWeek() {
    const now = new Date();
    const jan1 = new Date(now.getFullYear(), 0, 1);
    // 找到1月1日之后的第一个周一
    const dayOfWeek = jan1.getDay() || 7; // 转换为 1=周一 ... 7=周日
    const firstMonday = new Date(jan1);
    if (dayOfWeek > 1) {
      firstMonday.setDate(jan1.getDate() + (8 - dayOfWeek));
    }
    // 如果当前日期在第一个周一之前，属于上一年的最后一周
    if (now < firstMonday) {
      // 计算上一年最后一周
      const prevJan1 = new Date(now.getFullYear() - 1, 0, 1);
      const prevDayOfWeek = prevJan1.getDay() || 7;
      const prevFirstMonday = new Date(prevJan1);
      if (prevDayOfWeek > 1) {
        prevFirstMonday.setDate(prevJan1.getDate() + (8 - prevDayOfWeek));
      }
      const dec31 = new Date(now.getFullYear() - 1, 11, 31);
      const diffDays = Math.floor((dec31 - prevFirstMonday) / 86400000);
      return Math.max(1, Math.floor(diffDays / 7) + 1);
    }
    const diffDays = Math.floor((now - firstMonday) / 86400000);
    return Math.max(1, Math.floor(diffDays / 7) + 1);
  }

  function switchTab(key) {
    if (key === activeTab) return;
    activeTab = key;
    reportData = null;
  }

  let groupedVideos = $derived.by(() => {
    if (!reportData?.videos) return {};
    const groups = {};
    for (const video of reportData.videos) {
      const date = new Date(video.view_at * 1000);
      const key = `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
      if (!groups[key]) groups[key] = [];
      groups[key].push(video);
    }
    return groups;
  });

  function formatDateGroup(dateStr) {
    const date = new Date(dateStr + 'T00:00:00');
    const weekdays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'];
    const month = date.getMonth() + 1;
    const day = date.getDate();
    const weekday = weekdays[date.getDay()];
    return `${month}月${day}日 ${weekday}`;
  }

  function formatDayDuration(dateStr) {
    const group = groupedVideos[dateStr];
    if (!group) return '';
    const total = group.reduce((sum, v) => sum + (v.duration > 0 ? v.duration : 0), 0);
    return formatDurationShort(total);
  }

  async function fetchReport() {
    if (activeTab === 'yearly' || !activeTab) return;
    loading = true;
    error = null;
    reportData = null;

    try {
      let response;
      if (activeTab === 'weekly') {
        response = await getWeeklyReport(currentYear, currentWeek);
      } else {
        response = await getMonthlyReport(currentYear, currentMonth);
      }

      if (response.data?.status === 'success') {
        reportData = response.data.data;
      } else {
        error = response.data?.message || '获取数据失败';
      }
    } catch (err) {
      error = err.message || '网络错误';
    } finally {
      loading = false;
    }
  }

  function navigateTime(direction) {
    if (activeTab === 'weekly') {
      currentWeek += direction;
      if (currentWeek > 53) {
        currentWeek = 1;
        currentYear++;
      } else if (currentWeek < 1) {
        currentWeek = 53;
        currentYear--;
      }
    } else {
      currentMonth += direction;
      if (currentMonth > 12) {
        currentMonth = 1;
        currentYear++;
      } else if (currentMonth < 1) {
        currentMonth = 12;
        currentYear--;
      }
    }
  }

  const watch0Source = () => [activeTab, currentYear, currentWeek, currentMonth];
  let watch0Ready = false;
  $effect(() => {
    watch0Source();
    if (!watch0Ready) {
      watch0Ready = true;
      return;
    }
    untrack(() =>
      (() => {
        fetchReport();
      })()
    );
  });

  onMount(() => {
    fetchReport();
  });
</script>

<div class="mx-auto max-w-[1600px] space-y-6 px-2 py-6 sm:px-4 lg:px-6">
  <h2 class="text-center text-2xl font-bold text-accent">数据概览</h2>
  <div class="flex justify-center">
    <div class="inline-flex rounded-xl bg-gray-100 p-1 dark:bg-gray-800">
      {#each tabs as tab (tab.key)}
        <button
          class={toClass(
            'rounded-lg px-5 py-2 text-sm font-medium transition-all duration-200',
            activeTab === tab.key
              ? 'bg-white text-accent shadow-sm dark:bg-gray-700'
              : 'text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300'
          )}
          onclick={(_e) => {
            switchTab(tab.key);
          }}
        >
          {tab.label}
        </button>
      {/each}
    </div>
  </div>
  {#if showSelector}
    <div class="fixed inset-0 z-50 flex items-center justify-center">
      <div
        class="absolute inset-0 bg-black/40 backdrop-blur-sm"
        onclick={() => {
          showSelector = false;
        }}
      ></div>
      <div
        class="relative mx-4 w-full max-w-sm space-y-6 rounded-2xl bg-white p-8 shadow-2xl dark:bg-gray-800"
      >
        <h3 class="text-center text-xl font-bold text-accent">选择概览类型</h3>
        <div class="space-y-3">
          {#each tabs as tab (tab.key)}
            <button
              class="flex w-full items-center gap-4 rounded-xl border-2 border-gray-200 p-4 transition-all duration-200 hover:border-accent/50 hover:bg-gray-50 dark:border-gray-700 dark:hover:bg-gray-700/50"
              onclick={(_e) => {
                activeTab = tab.key;
                showSelector = false;
              }}
            >
              <div
                class="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-full bg-gray-100 text-gray-500 dark:bg-gray-700"
              >
                {#if tab.key === 'yearly'}
                  <svg
                    class="h-5 w-5"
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
                {:else if tab.key === 'monthly'}
                  <svg
                    class="h-5 w-5"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z"
                    ></path>
                  </svg>
                {:else}
                  <svg
                    class="h-5 w-5"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"
                    ></path>
                  </svg>
                {/if}
              </div>
              <div class="flex-1 text-left">
                <div class="font-medium text-gray-800 dark:text-gray-200">{tab.label}</div>
                <div class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{tab.desc}</div>
              </div>
            </button>
          {/each}
        </div>
      </div>
    </div>
  {/if}{#if activeTab === 'yearly'}
    <AnimatedAnalytics />
  {:else}
    <div class="flex items-center justify-center gap-4">
      <button
        class="glass-icon-btn"
        disabled={loading}
        onclick={(_e) => {
          navigateTime(-1);
        }}
      >
        <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
          <path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7"></path>
        </svg>
      </button>
      <div class="min-w-[200px] text-center">
        {#if activeTab === 'weekly'}
          <div class="text-lg font-semibold text-gray-800 dark:text-gray-200">
            {currentYear} 第 {currentWeek} 周
          </div>
        {:else}
          <div class="text-lg font-semibold text-gray-800 dark:text-gray-200">
            {currentYear}年{currentMonth}月
          </div>
        {/if}{#if reportData}
          <div class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
            {#if activeTab === 'weekly'}
              {reportData.start_date} ~ {reportData.end_date}
            {:else}
              共 {reportData.summary?.unique_days || 0} 天有观看记录
            {/if}
          </div>
        {/if}
      </div>
      <button
        class="glass-icon-btn"
        disabled={loading}
        onclick={(_e) => {
          navigateTime(1);
        }}
      >
        <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
          <path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7"></path>
        </svg>
      </button>
    </div>
    {#if loading}
      <div class="flex justify-center py-16">
        <VantLoading type="spinner" color="var(--accent)" size="36">加载中...</VantLoading>
      </div>
    {:else if reportData && reportData.videos?.length === 0}
      <div class="py-16 text-center">
        <div class="mb-2 text-lg text-gray-400 dark:text-gray-500">
          该{activeTab === 'weekly' ? '周' : '月'}暂无观看记录
        </div>
        <div class="text-sm text-gray-400 dark:text-gray-500">试试切换到其他时间</div>
      </div>
    {:else if reportData && reportData.videos?.length > 0}
      <ReportSummary summary={reportData.summary} />
      <div class="space-y-6">
        {#each Object.entries(groupedVideos) as [date, group] (date)}
          <div class="space-y-3">
            <div class="flex items-center gap-2">
              <div class="h-px flex-1 bg-gray-200 dark:bg-gray-700"></div>
              <span class="text-sm font-medium whitespace-nowrap text-gray-500 dark:text-gray-400">
                {formatDateGroup(date)}
                <span class="ml-1 text-xs text-gray-400 dark:text-gray-500">
                  ({group.length}个视频 · {formatDayDuration(date)})
                </span>
              </span>
              <div class="h-px flex-1 bg-gray-200 dark:bg-gray-700"></div>
            </div>
            <div
              style="grid-template-columns: repeat(auto-fill, minmax(350px, 1fr))"
              class="grid gap-3"
            >
              {#each group as video (`${video.bvid}-${video.view_at}`)}
                <ReportVideoCard {video} />
              {/each}
            </div>
          </div>
        {/each}
      </div>
    {:else if error}
      <div class="py-16 text-center">
        <div class="mb-2 text-lg text-red-500">加载失败</div>
        <div class="text-sm text-gray-500">{error}</div>
      </div>
    {/if}
  {/if}
</div>

<style>
  .glass-icon-btn {
    display: flex;
    height: 2.5rem;
    width: 2.5rem;
    align-items: center;
    justify-content: center;
    border-radius: 9999px;
    border: 1px solid rgb(229 231 235 / 0.5);
    background-color: rgb(255 255 255 / 0.8);
    color: rgb(75 85 99);
    transition: all 0.2s;
  }

  .glass-icon-btn:hover {
    background-color: #fff;
    color: var(--accent);
  }

  .glass-icon-btn:disabled {
    cursor: not-allowed;
    opacity: 0.5;
  }

  :global(.dark) .glass-icon-btn {
    border-color: rgb(55 65 81 / 0.5);
    background-color: rgb(31 41 55 / 0.8);
    color: rgb(156 163 175);
  }

  :global(.dark) .glass-icon-btn:hover {
    background-color: rgb(55 65 81);
  }
</style>
