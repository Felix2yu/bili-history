<script>
  import { toStyle } from '~/utils/dom';
  import { formatDurationShort } from '~/utils/format';
  import { normalizeImageUrl } from '~/utils/imageUrl';
  import HtmlHeatmap from './HtmlHeatmap.svelte';
  import { getChartColor, DEVICE_COLORS, DURATION_COLORS } from '~/utils/chartColors';
  import { escapeHtml } from '~/utils/escapeHtml';

  let { viewingData, behaviorData = null } = $props();

  let viewingBehaviorData = $derived(behaviorData || null);

  const formatInsightText = (text) => {
    if (!text) return '';
    return escapeHtml(text).replace(
      /(\d+(\.\d+)?)/g,
      '<span class="text-accent font-semibold">$1</span>'
    );
  };

  let deviceEntries = $derived.by(() => {
    if (!viewingData?.device_distribution) return [];
    return Object.entries(viewingData.device_distribution).sort((a, b) => b[1] - a[1]);
  });

  const getDeviceColor = (device) => {
    return DEVICE_COLORS[device] || '#9CA3AF';
  };

  let maxWeekdayCount = $derived.by(() => {
    if (!viewingData?.weekday_distribution?.length) return 1;
    return Math.max(...viewingData.weekday_distribution.map((d) => d.count), 1);
  });
</script>

{#if viewingData}
  <div class="space-y-6 md:space-y-8">
    <div class="text-center">
      <h3 class="text-2xl font-bold text-gray-900 md:text-3xl dark:text-white">年度观看数据</h3>
      <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">{viewingData.year}年数据概览</p>
    </div>
    <div class="grid grid-cols-2 gap-3 md:grid-cols-4 md:gap-4">
      <div
        class="relative overflow-hidden rounded-2xl border border-rose-100 bg-rose-50 p-4 md:p-5 dark:border-rose-900/30 dark:from-rose-900/20 dark:to-rose-900/10"
      >
        <div
          class="absolute -top-3 -right-3 h-16 w-16 rounded-full bg-rose-200/50 dark:bg-rose-800/30"
        ></div>
        <div class="relative">
          <div class="mb-2 flex items-center justify-between">
            <div class="flex h-9 w-9 items-center justify-center rounded-xl bg-rose-500">
              <svg
                class="h-4 w-4 text-white"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="2"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M15 10l4.553-2.276A1 1 0 0121 8.618v6.764a1 1 0 01-1.447.894L15 14M5 18h8a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v8a2 2 0 002 2z"
                ></path>
              </svg>
            </div>
          </div>
          <div class="text-2xl font-bold text-rose-600 md:text-3xl dark:text-rose-400">
            {viewingData.total_videos || 0}
          </div>
          <div class="mt-0.5 text-[0.6875rem] text-rose-500/70 md:text-xs dark:text-rose-400/70">
            观看视频数
          </div>
        </div>
      </div>
      <div
        class="relative overflow-hidden rounded-2xl border border-amber-100 bg-amber-50 p-4 md:p-5 dark:border-amber-900/30 dark:from-amber-900/20 dark:to-amber-900/10"
      >
        <div
          class="absolute -top-3 -right-3 h-16 w-16 rounded-full bg-amber-200/50 dark:bg-amber-800/30"
        ></div>
        <div class="relative">
          <div class="mb-2 flex items-center justify-between">
            <div class="flex h-9 w-9 items-center justify-center rounded-xl bg-amber-500">
              <svg
                class="h-4 w-4 text-white"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="2"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
                ></path>
              </svg>
            </div>
          </div>
          <div class="text-2xl font-bold text-amber-600 md:text-3xl dark:text-amber-400">
            {formatDurationShort(viewingData.total_duration || 0)}
          </div>
          <div class="mt-0.5 text-[0.6875rem] text-amber-500/70 md:text-xs dark:text-amber-400/70">
            总观看时长
          </div>
        </div>
      </div>
      <div
        class="relative overflow-hidden rounded-2xl border border-emerald-100 bg-emerald-50 p-4 md:p-5 dark:border-emerald-900/30 dark:from-emerald-900/20 dark:to-emerald-900/10"
      >
        <div
          class="absolute -top-3 -right-3 h-16 w-16 rounded-full bg-emerald-200/50 dark:bg-emerald-800/30"
        ></div>
        <div class="relative">
          <div class="mb-2 flex items-center justify-between">
            <div class="flex h-9 w-9 items-center justify-center rounded-xl bg-emerald-500">
              <svg
                class="h-4 w-4 text-white"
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
          </div>
          <div class="text-2xl font-bold text-emerald-600 md:text-3xl dark:text-emerald-400">
            {viewingData.active_days || 0}
          </div>
          <div
            class="mt-0.5 text-[0.6875rem] text-emerald-500/70 md:text-xs dark:text-emerald-400/70"
          >
            活跃天数
          </div>
        </div>
      </div>
      <div
        class="relative overflow-hidden rounded-2xl border border-sky-100 bg-sky-50 p-4 md:p-5 dark:border-sky-900/30 dark:from-sky-900/20 dark:to-sky-900/10"
      >
        <div
          class="absolute -top-3 -right-3 h-16 w-16 rounded-full bg-sky-200/50 dark:bg-sky-800/30"
        ></div>
        <div class="relative">
          <div class="mb-2 flex items-center justify-between">
            <div class="flex h-9 w-9 items-center justify-center rounded-xl bg-sky-500">
              <svg
                class="h-4 w-4 text-white"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="2"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"
                ></path>
              </svg>
            </div>
          </div>
          <div class="text-2xl font-bold text-sky-600 md:text-3xl dark:text-sky-400">
            {viewingData.unique_authors || 0}
          </div>
          <div class="mt-0.5 text-[0.6875rem] text-sky-500/70 md:text-xs dark:text-sky-400/70">
            UP主数量
          </div>
        </div>
      </div>
    </div>
    <div
      class="rounded-2xl border border-gray-100 bg-white/80 p-5 shadow-sm backdrop-blur-sm dark:border-gray-700/50 dark:bg-gray-800/80"
    >
      <div class="mb-3 flex items-center gap-2">
        <div class="flex h-8 w-8 items-center justify-center rounded-lg bg-accent/10">
          <svg
            class="h-4 w-4 text-accent"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
            stroke-width="2"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              d="M9.663 17h4.673M12 3v1m6.364 1.636l-.707.707M21 12h-1M4 12H3m3.343-5.657l-.707-.707m2.828 9.9a5 5 0 117.072 0l-.548.547A3.374 3.374 0 0014 18.469V19a2 2 0 11-4 0v-.531c0-.895-.356-1.754-.988-2.386l-.548-.547z"
            ></path>
          </svg>
        </div>
        <h4 class="text-sm font-semibold text-gray-900 dark:text-white">数据洞察</h4>
      </div>
      <div class="space-y-2 text-sm text-gray-600 dark:text-gray-300">
        {#if viewingData?.insights?.overall_activity}
          <div>{@html formatInsightText(viewingData.insights.overall_activity)}</div>
        {/if}
        <div>
          {#if viewingBehaviorData?.report?.total_summary}
            <span>{@html formatInsightText(viewingBehaviorData.report.total_summary)}</span>
          {/if}{#if viewingBehaviorData?.report?.total_summary && viewingBehaviorData?.report?.category_summary}
            <span>, </span>
          {/if}{#if viewingBehaviorData?.report?.category_summary}
            <span>{@html formatInsightText(viewingBehaviorData.report.category_summary)}</span>
          {/if}{#if (viewingBehaviorData?.report?.total_summary || viewingBehaviorData?.report?.category_summary) && viewingBehaviorData?.report?.device_summary}
            <span>, </span>
          {/if}{#if viewingBehaviorData?.report?.device_summary}
            <span>{@html formatInsightText(viewingBehaviorData.report.device_summary)}</span>
          {/if}{#if (viewingBehaviorData?.report?.total_summary || viewingBehaviorData?.report?.category_summary || viewingBehaviorData?.report?.device_summary) && viewingBehaviorData?.report?.up_summary}
            <span>, </span>
          {/if}{#if viewingBehaviorData?.report?.up_summary}
            <span>{@html formatInsightText(viewingBehaviorData.report.up_summary)}</span>
          {/if}{#if (viewingBehaviorData?.report?.total_summary || viewingBehaviorData?.report?.category_summary || viewingBehaviorData?.report?.device_summary || viewingBehaviorData?.report?.up_summary) && viewingBehaviorData?.report?.time_slot_summary}
            <span>, </span>
          {/if}{#if viewingBehaviorData?.report?.time_slot_summary}
            <span>{@html formatInsightText(viewingBehaviorData.report.time_slot_summary)}</span>
          {/if}{#if (viewingBehaviorData?.report?.total_summary || viewingBehaviorData?.report?.category_summary || viewingBehaviorData?.report?.device_summary || viewingBehaviorData?.report?.up_summary || viewingBehaviorData?.report?.time_slot_summary) && viewingBehaviorData?.report?.late_night_summary}
            <span>, </span>
          {/if}{#if viewingBehaviorData?.report?.late_night_summary}
            <span>{@html formatInsightText(viewingBehaviorData.report.late_night_summary)}</span>
          {/if}
        </div>
      </div>
    </div>
    <div class="grid grid-cols-1 gap-4 md:gap-5 lg:grid-cols-2">
      {#if viewingData.tag_ranking?.length}
        <div
          class="rounded-2xl border border-gray-100 bg-white/80 p-5 shadow-sm backdrop-blur-sm dark:border-gray-700/50 dark:bg-gray-800/80"
        >
          <h4
            class="mb-4 flex items-center gap-2 text-sm font-semibold text-gray-900 dark:text-white"
          >
            <div
              class="flex h-8 w-8 items-center justify-center rounded-lg bg-rose-100 dark:bg-rose-900/30"
            >
              <svg
                class="h-4 w-4 text-rose-500"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="2"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M7 7h.01M7 3h5c.512 0 1.024.195 1.414.586l7 7a2 2 0 010 2.828l-7 7a2 2 0 01-2.828 0l-7-7A2 2 0 013 12V7a4 4 0 014-4z"
                ></path>
              </svg>
            </div>
            常看分区
          </h4>
          <div class="space-y-2.5">
            {#each viewingData.tag_ranking.slice(0, 6) as tag, index (tag.tag_name)}
              <div class="flex items-center gap-3">
                <span
                  style={toStyle({ backgroundColor: getChartColor(index) })}
                  class="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg text-xs font-bold text-white"
                >
                  {index + 1}
                </span>
                <div class="min-w-0 flex-1">
                  <div class="mb-1 flex items-center justify-between">
                    <span class="truncate text-sm text-gray-700 dark:text-gray-300">
                      {tag.tag_name}
                    </span><span class="ml-2 shrink-0 text-xs text-gray-500 dark:text-gray-400">
                      {tag.count}次
                    </span>
                  </div>
                  <div class="h-2 overflow-hidden rounded-full bg-gray-100 dark:bg-gray-700">
                    <div
                      style={toStyle({
                        width: `${(tag.count / viewingData.tag_ranking[0].count) * 100}%`,
                        backgroundColor: getChartColor(index)
                      })}
                      class="h-full rounded-full transition-all duration-500"
                    ></div>
                  </div>
                </div>
              </div>
            {/each}
          </div>
        </div>
      {/if}{#if viewingData.author_ranking?.length}
        <div
          class="rounded-2xl border border-gray-100 bg-white/80 p-5 shadow-sm backdrop-blur-sm dark:border-gray-700/50 dark:bg-gray-800/80"
        >
          <h4
            class="mb-4 flex items-center gap-2 text-sm font-semibold text-gray-900 dark:text-white"
          >
            <div
              class="flex h-8 w-8 items-center justify-center rounded-lg bg-sky-100 dark:bg-sky-900/30"
            >
              <svg
                class="h-4 w-4 text-sky-500"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
                stroke-width="2"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"
                ></path>
              </svg>
            </div>
            常看UP主
          </h4>
          <div class="space-y-2.5">
            {#each viewingData.author_ranking.slice(0, 5) as author, index (author.author_mid)}
              <div class="flex items-center gap-3">
                <span
                  style={toStyle({ backgroundColor: getChartColor(index + 2) })}
                  class="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg text-xs font-bold text-white"
                >
                  {index + 1}
                </span>
                <div class="min-w-0 flex-1">
                  <div class="mb-1 flex items-center justify-between">
                    <span class="truncate text-sm text-gray-700 dark:text-gray-300">
                      {author.author_name}
                    </span><span class="ml-2 shrink-0 text-xs text-gray-500 dark:text-gray-400">
                      {author.count}次
                    </span>
                  </div>
                  <div class="h-2 overflow-hidden rounded-full bg-gray-100 dark:bg-gray-700">
                    <div
                      style={toStyle({
                        width: `${(author.count / viewingData.author_ranking[0].count) * 100}%`,
                        backgroundColor: getChartColor(index + 2)
                      })}
                      class="h-full rounded-full transition-all duration-500"
                    ></div>
                  </div>
                </div>
              </div>
            {/each}
          </div>
        </div>
      {/if}
    </div>
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-3 md:gap-5">
      {#if deviceEntries.length}
        <div
          class="rounded-2xl border border-gray-100 bg-white/80 p-5 shadow-sm backdrop-blur-sm dark:border-gray-700/50 dark:bg-gray-800/80"
        >
          <h4 class="mb-4 text-sm font-semibold text-gray-900 dark:text-white">设备分布</h4>
          <div class="space-y-2.5">
            {#each deviceEntries as [device, count] (device)}
              <div class="flex items-center gap-2.5">
                <div
                  style={toStyle({ backgroundColor: getDeviceColor(device) })}
                  class="h-3 w-3 shrink-0 rounded-full"
                ></div>
                <span class="flex-1 text-sm text-gray-700 dark:text-gray-300">{device}</span><span
                  class="text-xs font-semibold text-gray-600 dark:text-gray-400"
                >
                  {count}
                </span>
              </div>
            {/each}
          </div>
        </div>
      {/if}{#if viewingData.title_keywords?.length}
        <div
          class="rounded-2xl border border-gray-100 bg-white/80 p-5 shadow-sm backdrop-blur-sm dark:border-gray-700/50 dark:bg-gray-800/80"
        >
          <h4 class="mb-4 text-sm font-semibold text-gray-900 dark:text-white">标题热词</h4>
          <div class="flex flex-wrap gap-1.5">
            {#each viewingData.title_keywords.slice(0, 15) as kw, index (kw.word)}
              <span
                style={toStyle({
                  backgroundColor: getChartColor(index) + '20',
                  color: getChartColor(index)
                })}
                class="inline-flex items-center rounded-full px-2.5 py-1 text-[0.6875rem] font-medium"
              >
                {kw.word} <span class="ml-1 text-[0.625rem] opacity-60">{kw.count}</span>
              </span>
            {/each}
          </div>
        </div>
      {/if}{#if viewingData.duration_preference}
        <div
          class="rounded-2xl border border-gray-100 bg-white/80 p-5 shadow-sm backdrop-blur-sm dark:border-gray-700/50 dark:bg-gray-800/80"
        >
          <h4 class="mb-4 text-sm font-semibold text-gray-900 dark:text-white">时长偏好</h4>
          <div class="mb-3 flex h-5 overflow-hidden rounded-full">
            <div
              style={toStyle({
                width: `${viewingData.duration_preference.short_ratio * 100}%`,
                backgroundColor: DURATION_COLORS['短视频']
              })}
              class="transition-all"
              title="短视频"
            ></div>
            <div
              style={toStyle({
                width: `${viewingData.duration_preference.mid_ratio * 100}%`,
                backgroundColor: DURATION_COLORS['中等视频']
              })}
              class="transition-all"
              title="中视频"
            ></div>
            <div
              style={toStyle({
                width: `${viewingData.duration_preference.long_ratio * 100}%`,
                backgroundColor: DURATION_COLORS['长视频']
              })}
              class="transition-all"
              title="长视频"
            ></div>
          </div>
          <div class="space-y-1.5">
            <div class="flex items-center justify-between text-[0.6875rem]">
              <span class="flex items-center gap-1.5 text-gray-600 dark:text-gray-400">
                <span
                  style={toStyle({ backgroundColor: DURATION_COLORS['短视频'] })}
                  class="inline-block h-2.5 w-2.5 rounded-full"
                ></span>短视频(&lt;5min)
              </span><span class="font-semibold text-gray-700 dark:text-gray-300">
                {viewingData.duration_preference.short}
              </span>
            </div>
            <div class="flex items-center justify-between text-[0.6875rem]">
              <span class="flex items-center gap-1.5 text-gray-600 dark:text-gray-400">
                <span
                  style={toStyle({ backgroundColor: DURATION_COLORS['中等视频'] })}
                  class="inline-block h-2.5 w-2.5 rounded-full"
                ></span>中视频(5-20min)
              </span><span class="font-semibold text-gray-700 dark:text-gray-300">
                {viewingData.duration_preference.mid}
              </span>
            </div>
            <div class="flex items-center justify-between text-[0.6875rem]">
              <span class="flex items-center gap-1.5 text-gray-600 dark:text-gray-400">
                <span
                  style={toStyle({ backgroundColor: DURATION_COLORS['长视频'] })}
                  class="inline-block h-2.5 w-2.5 rounded-full"
                ></span>长视频(>20min)
              </span><span class="font-semibold text-gray-700 dark:text-gray-300">
                {viewingData.duration_preference.long}
              </span>
            </div>
          </div>
        </div>
      {/if}
    </div>
    {#if viewingData.weekday_distribution?.length}
      <div
        class="rounded-2xl border border-gray-100 bg-white/80 p-5 shadow-sm backdrop-blur-sm dark:border-gray-700/50 dark:bg-gray-800/80"
      >
        <h4
          class="mb-4 flex items-center gap-2 text-sm font-semibold text-gray-900 dark:text-white"
        >
          <div
            class="flex h-8 w-8 items-center justify-center rounded-lg bg-purple-100 dark:bg-purple-900/30"
          >
            <svg
              class="h-4 w-4 text-purple-500"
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
          周内分布
        </h4>
        <div class="space-y-2">
          {#each viewingData.weekday_distribution as day, index (day.name)}
            <div class="flex items-center gap-3">
              <span class="w-10 shrink-0 text-right text-xs text-gray-500 dark:text-gray-400">
                {day.name}
              </span>
              <div class="h-6 flex-1 overflow-hidden rounded-lg bg-gray-100 dark:bg-gray-700">
                <div
                  style={toStyle({
                    width: `${Math.max((day.count / maxWeekdayCount) * 100, 8)}%`,
                    backgroundColor: getChartColor(index % 7)
                  })}
                  class="flex h-full items-center justify-end rounded-lg pr-2 transition-all duration-500"
                >
                  {#if day.count > 0}
                    <span class="text-[0.625rem] font-semibold text-white">{day.count}</span>
                  {/if}
                </div>
              </div>
            </div>
          {/each}
        </div>
      </div>
    {/if}{#if viewingData.top_videos?.length}
      <div
        class="rounded-2xl border border-gray-100 bg-white/80 p-5 shadow-sm backdrop-blur-sm dark:border-gray-700/50 dark:bg-gray-800/80"
      >
        <h4
          class="mb-4 flex items-center gap-2 text-sm font-semibold text-gray-900 dark:text-white"
        >
          <div
            class="flex h-8 w-8 items-center justify-center rounded-lg bg-amber-100 dark:bg-amber-900/30"
          >
            <svg
              class="h-4 w-4 text-amber-500"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
              stroke-width="2"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
              ></path>
            </svg>
          </div>
          最长观看
        </h4>
        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {#each viewingData.top_videos as video, index (video.bvid)}
            <div
              class="flex items-center gap-3 rounded-xl border border-gray-100 p-3 transition-colors hover:bg-gray-50 dark:border-gray-700/30 dark:hover:bg-gray-700/50"
            >
              <span
                style={toStyle({ backgroundColor: getChartColor(index) })}
                class="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg text-xs font-bold text-white"
              >
                {index + 1}
              </span>{#if video.cover}
                <img
                  class="h-10 w-16 flex-shrink-0 rounded-lg object-cover"
                  src={normalizeImageUrl(video.cover)}
                  loading="lazy"
                />
              {/if}
              <div class="min-w-0 flex-1">
                <div class="truncate text-sm font-medium text-gray-700 dark:text-gray-300">
                  {video.title}
                </div>
                <div class="text-xs text-gray-400 dark:text-gray-500">{video.author_name}</div>
              </div>
              <div class="flex-shrink-0 text-right">
                <div style={toStyle({ color: getChartColor(index) })} class="text-sm font-bold">
                  {formatDurationShort(video.duration)}
                </div>
              </div>
            </div>
          {/each}
        </div>
      </div>
    {/if}
    <div
      class="rounded-2xl border border-gray-100 bg-white/80 p-5 shadow-sm backdrop-blur-sm dark:border-gray-700/50 dark:bg-gray-800/80"
    >
      <h4 class="mb-4 flex items-center gap-2 text-sm font-semibold text-gray-900 dark:text-white">
        <div
          class="flex h-8 w-8 items-center justify-center rounded-lg bg-teal-100 dark:bg-teal-900/30"
        >
          <svg
            class="h-4 w-4 text-teal-500"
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
        年度观看热力图
      </h4>
      <HtmlHeatmap year={viewingData?.year} />
    </div>
  </div>
{/if}
