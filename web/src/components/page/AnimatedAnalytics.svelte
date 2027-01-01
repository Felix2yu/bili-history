<script>
  import { onMount, untrack } from 'svelte';
  import { getViewingBundle } from '~/utils/api';
  import OverviewPage from '../analytics/pages/OverviewPage.svelte';
  import StreakPage from '../analytics/pages/StreakPage.svelte';
  import TimeAnalysisPage from '../analytics/pages/TimeAnalysisPage.svelte';
  import RewatchPage from '../analytics/pages/RewatchPage.svelte';
  import OverallCompletionPage from '../analytics/pages/OverallCompletionPage.svelte';
  import AuthorCompletionPage from '../analytics/pages/AuthorCompletionPage.svelte';
  import TagsPage from '../analytics/pages/TagsPage.svelte';
  import TimeDistributionPage from '../analytics/pages/TimeDistributionPage.svelte';
  import MonthlyPage from '../analytics/pages/MonthlyPage.svelte';
  import DurationAnalysisPage from '../analytics/pages/DurationAnalysisPage.svelte';
  import LikesAnalysisPage from '../analytics/pages/LikesAnalysisPage.svelte';
  import FavoritesAnalysisPage from '../analytics/pages/FavoritesAnalysisPage.svelte';
  import WatchLaterAnalysisPage from '../analytics/pages/WatchLaterAnalysisPage.svelte';
  import AnalyticsLayout from '../analytics/layout/AnalyticsLayout.svelte';
  import { CanvasRenderer } from 'echarts/renderers';
  import { LineChart, BarChart, PieChart } from 'echarts/charts';
  import {
    GridComponent,
    TooltipComponent,
    LegendComponent,
    TitleComponent
  } from 'echarts/components';
  import { use } from 'echarts/core';
  import { toClass } from '~/utils/dom';
  // 注册必要的组件
  use([
    CanvasRenderer,
    LineChart,
    BarChart,
    PieChart,
    GridComponent,
    TooltipComponent,
    LegendComponent,
    TitleComponent
  ]);

  // 状态
  let selectedYear = $state(new Date().getFullYear());
  let availableYears = $state([]);
  let loading = $state(false);
  let monthlyStatsData = $state(null);
  let weeklyStatsData = $state(null);
  let timeSlotsData = $state(null);
  let continuityData = $state(null);
  let watchCountsData = $state(null);
  let completionRatesData = $state(null);
  let authorCompletionData = $state(null);
  let tagAnalysisData = $state(null);
  let durationAnalysisData = $state(null);
  let viewingData = $state(null);
  let viewingOverviewData = $state(null);
  let likesAnalysisData = $state(null);
  let favoritesAnalysisData = $state(null);
  let watchLaterAnalysisData = $state(null);

  // 加载所有数据
  //
  // 之前是 12 个接口并发（其中一个 monthly-stats 还因为取年份的顺序被请求两次），
  // 每个接口都要扫一遍当年的年份表。现在后端把全部模块聚合成
  // GET /viewing/overview?year=，前端只发一次请求。
  const loadAllData = async (forceRefresh = false) => {
    if (loading) return;
    loading = true;

    try {
      const response = await getViewingBundle(selectedYear, !forceRefresh);
      if (response.data?.status !== 'success') {
        console.error('加载分析数据失败:', response.data?.message);
        return;
      }

      const bundle = response.data.data || {};
      if (!availableYears.length || forceRefresh) {
        availableYears = bundle.available_years || [];
        if (availableYears.length && !availableYears.includes(selectedYear)) {
          selectedYear = availableYears[0];
        }
      }

      monthlyStatsData = bundle.monthly_stats;
      viewingData = bundle.monthly_stats;
      weeklyStatsData = bundle.weekly_stats;
      timeSlotsData = bundle.time_slots;
      continuityData = bundle.continuity;
      viewingOverviewData = bundle.overview;
      watchCountsData = bundle.watch_counts;
      completionRatesData = bundle.completion_rates;
      authorCompletionData = bundle.author_completion;
      tagAnalysisData = bundle.tag_analysis;
      durationAnalysisData = bundle.duration_analysis;
      likesAnalysisData = bundle.likes_analysis;
      favoritesAnalysisData = bundle.favorites_analysis;
      watchLaterAnalysisData = bundle.watchlater_analysis;

      if (bundle.errors) {
        console.error('部分分析模块加载失败:', bundle.errors);
      }
    } catch (error) {
      console.error('加载数据失败:', error);
    } finally {
      loading = false;
    }
  };

  // 强制刷新
  const handleForceRefresh = async () => {
    if (loading) return;
    // 清空所有数据
    monthlyStatsData = null;
    weeklyStatsData = null;
    timeSlotsData = null;
    continuityData = null;
    watchCountsData = null;
    completionRatesData = null;
    authorCompletionData = null;
    tagAnalysisData = null;
    durationAnalysisData = null;
    viewingData = null;
    viewingOverviewData = null;
    likesAnalysisData = null;
    favoritesAnalysisData = null;
    watchLaterAnalysisData = null;
    await loadAllData(true);
  };

  // 监听年份变化
  const watch0Source = () => selectedYear;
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
      (async (newYear) => {
        if (newYear) {
          await loadAllData(true);
        }
      })(watch0Next)
    );
  });

  // 初始化加载
  onMount(async () => {
    await loadAllData();
  });
</script>

<div>
  <AnalyticsLayout>
    <div class="mb-6">
      <div
        class="rounded-t-xl border-b border-white/10 bg-white/5 backdrop-blur-md dark:border-gray-800/50 dark:bg-black/5"
      >
        <div class="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
          <div class="flex h-14 items-center justify-between">
            <h1 class="text-2xl font-bold text-accent">{selectedYear}年度回顾</h1>
            <div class="flex items-center space-x-4">
              <select
                class="w-24 rounded-lg border border-white/20 bg-white/10 px-3 py-1 text-gray-800 backdrop-blur transition-colors duration-200 focus:border-transparent focus:ring-2 focus:ring-accent dark:border-gray-700 dark:text-white"
                bind:value={selectedYear}
                disabled={loading}
              >
                {#each availableYears as year (year)}
                  <option value={year}>{year}年 </option>
                {/each}
              </select><button
                class="inline-flex items-center text-gray-600 transition-colors duration-200 hover:text-accent disabled:cursor-not-allowed disabled:opacity-50 dark:text-gray-300 dark:hover:text-accent"
                disabled={loading}
                onclick={(e, ...rest) => {
                  handleForceRefresh(e, ...rest);
                }}
              >
                <svg
                  class={toClass('h-5 w-5', { 'animate-spin': loading })}
                  xmlns="http://www.w3.org/2000/svg"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                >
                  {#if loading}
                    <circle
                      class="opacity-25"
                      cx="12"
                      cy="12"
                      r="10"
                      stroke="currentColor"
                      stroke-width="4"
                    ></circle>
                  {/if}{#if loading}
                    <path
                      class="opacity-75"
                      fill="currentColor"
                      d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                    ></path>
                  {/if}{#if !loading}
                    <path
                      stroke="currentColor"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
                    ></path>
                  {/if}
                </svg><span class="ml-2">{loading ? '加载中' : '强制刷新'}</span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
    {#if loading}
      <div
        class="fixed inset-0 z-50 flex items-center justify-center bg-white/80 backdrop-blur-sm dark:bg-gray-900/80"
      >
        <div class="text-center">
          <svg
            class="mx-auto mb-4 h-12 w-12 animate-spin text-accent"
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
          >
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"
            ></circle><path
              class="opacity-75"
              fill="currentColor"
              d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
            ></path>
          </svg>
          <div class="space-y-2">
            <p class="text-lg font-medium text-gray-800 dark:text-gray-200">
              正在分析{selectedYear}年的观看数据
            </p>
            <p class="text-sm text-gray-600 dark:text-gray-400">
              {loading && viewingData === null
                ? '正在聚合年度数据，首次计算需要几秒'
                : '正在从缓存加载数据'}
            </p>
          </div>
        </div>
      </div>
    {/if}
    <div class="space-y-10">
      <OverviewPage
        viewingData={monthlyStatsData}
        behaviorData={viewingOverviewData}
      /><TimeAnalysisPage viewingData={timeSlotsData} {selectedYear} /><TimeDistributionPage
        viewingData={weeklyStatsData}
      /><MonthlyPage viewingData={monthlyStatsData} /><StreakPage
        viewingData={continuityData}
        {selectedYear}
      /><RewatchPage viewingData={watchCountsData} /><OverallCompletionPage
        viewingData={completionRatesData}
      /><AuthorCompletionPage viewingData={authorCompletionData} /><TagsPage
        viewingData={tagAnalysisData}
      /><DurationAnalysisPage viewingData={durationAnalysisData} /><LikesAnalysisPage
        viewingData={likesAnalysisData}
      /><FavoritesAnalysisPage viewingData={favoritesAnalysisData} /><WatchLaterAnalysisPage
        viewingData={watchLaterAnalysisData}
      />
    </div>
  </AnalyticsLayout>
</div>

<style>
  /* 过渡效果 */
  select {
    appearance: none;
    background-image: url("data:image/svg+xml,%3csvg xmlns='http://www.w3.org/2000/svg' fill='none' viewBox='0 0 20 20'%3e%3cpath stroke='%23fb7299' stroke-linecap='round' stroke-linejoin='round' stroke-width='1.5' d='M6 8l4 4 4-4'/%3e%3c/svg%3e");
    background-position: right 0.5rem center;
    background-repeat: no-repeat;
    background-size: 1.5em 1.5em;
    padding-right: 2.5rem;
  }

  select:focus {
    outline: none;
    box-shadow: 0 0 0 2px rgba(251, 114, 153, 0.2);
  }
</style>
